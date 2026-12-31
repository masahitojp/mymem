package p241

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p240"
	"sync/atomic"
	p "unsafe"
)

func Fn98(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, b, q, r, s, t, w, x, y, g, z, A, d, C i
	var D, E, h, F, k, e i
	var l, G, f j
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n != 0 {
		e = c
		goto a
	}
	Fn605(m, l0+2312)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	if b == 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 284, 4)))
	s = *I(p.Add(a, v(u(b))+276))
	t = *I(p.Add(a, v(u(b))+272))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 376, 4)))
	Fn97(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+924))
	base.MemoryFill(m, y, i(0), i(384))
	g = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 376, 4))) = w
	z = *I(p.Add(a, v(u(l0))+60))
	if z == 0 {
		goto f
	}
	*I(p.Add(a, v(u(g))+256)) = 255
f:
	l = 0
	if l0 == 0 {
		f = l
		goto c
	}
	A = *I(p.Add(a, u(l0)))
	if A != 0 {
		f = l
		goto c
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	f = G
c:
	d = *I(p.Add(a, v(u(l0))+924))
	if f&4096 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 280, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 284, 4))) = r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 276, 4))) = s
	*I(p.Add(a, v(u(d))+272)) = t
e:
	C = Fn148(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		e = c
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if h != 131071 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+36)) = 65277
d:
	e = 1
a:
	return e
b:
	return 0
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1985, 1))))
	if F&128 != 0 {
		k = 256
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2012, 4))) = k
		*I(p.Add(a, v(u(l0))+36)) = k
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = h
	goto d
}
func Fn1106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, n, o, b, q, r, s, h, t, j, f, w, g, x i
	var y, z, A, B, C, D, e, E, F, G, c i
	_, _ = C, E
	k = m.G0
	d = k - 80
	m.G0 = d
	if l1 == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l != 0 {
		goto f
	}
e:
	n = Fn1274(m, l0, 878768, 4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.G0 = d + 80
	return c
f:
	b = Fn1105(m, d, 80, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b < 80 {
		goto g
	}
	if b != 2147483647 {
		goto h
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523129, 191, 788051)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 231, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = -1
	goto b
a:
	return 0
d:
	E = Fn1274(m, l0, e, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == d {
		c = b
		goto b
	}
	Fn3734(m, e, 523129, 206)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = b
	goto b
i:
	C = Fn1105(m, f, j, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = f
	goto d
g:
	if 0 < b {
		e = d
		goto d
	}
	g = Fn1274(m, l0, 1018164, 9)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g < 1 {
		c = g
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+16))
	z = *I(p.Add(a, v(u(l1))+12))
	A = Fn1255(m, l0, y, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = A + g
	goto b
h:
	j = b + 1
	f = Fn3730(m, j, 523129, 194)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	goto c
	goto c
}
func Fn1272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, q, r, x, y, z, d, s, A, B, C, D, e, E, F i
	var G, t, H, K, b, L, f, g, h, k, l, N, O, w, P, c i
	var Q, R j
	if l0 != 0 {
		goto e
	}
	f = 786690
	g = 267
c:
	h = f
	k = g
	l = -1
d:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 531277, k, 261646)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 32, h, w, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = l
b:
	return c
e:
	n = -2
	o = 121
	q = 271
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if r == 0 {
		h = o
		k = q
		l = n
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if x == 0 {
		h = o
		k = q
		l = n
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if y != 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 0 {
		goto g
	}
f:
	d = 0
	s = Fn1261(m, l0, 2, l1, l2, d, d, 1, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if s < 1 {
		c = s
		goto b
	}
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if B != 0 {
		goto h
	}
	f = 120
	g = 279
	goto c
a:
	return 0
h:
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	e = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e < 1 {
		goto i
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	R = j(*U(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))))
	*J(p.Add(a, v(u(l0))+56)) = Q + R
i:
	F = *I(p.Add(a, v(u(l0))+8))
	if F != 0 {
		goto j
	}
	G = *I(p.Add(a, v(u(l0))+12))
	if G == 0 {
		b = e
		goto k
	}
j:
	t = 0
	H = Fn1261(m, l0, 130, l1, l2, t, t, e, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = H
k:
	if b < 1 {
		c = b
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if u(L) <= u(l2) {
		c = b
		goto b
	}
	f = 786691
	g = 294
	goto c
}
func Fn1313(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, q, h, j, r, k, s, t, l, w, x, y, z, A i
	var f, C, D, g, E, c, F, G, H, J, n, K, L, d i
	_, _ = G, K
	o = m.G0
	b = o - 16
	m.G0 = b
	e = Fn3746(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 98
	j = Fn9470(m, l1, h)
	a = m.M
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if r == h {
		goto c
	}
	k = 0
d:
	if e != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 529692, 67, 408379)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	l = m.G4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn2574(m, 2, w, 1425404, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l)))
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y&-17 != 44 {
		goto f
	}
	Fn2573(m, 529692, 75, 408379)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 32, 128, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = f
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	k = j
	goto d
e:
	c = Fn1259(m, 9376888)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	G = Fn9373(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	goto b
f:
	Fn2573(m, 529692, 77, 408379)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 32, 524290, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = g
	goto b
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = J & -1
	if k != 0 {
		goto h
	}
	n = 17
i:
	K = Fn1277(m, c, 106, n, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = c
	goto b
h:
	n = 1
	goto i
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, w, x, j, b, c, y, k, z, l, A, B, n, C, o, D i
	var E, q, F, r, s, e, d, G, f, H, J, g, K, L, N, t i
	var O i
	h = 0
	w = m.G0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = w - 16
	if l0 != 0 {
		c = -1
	} else {
		c = h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	y = *I(p.Add(a, v(u(b))+12))
	k = y & (x ^ j)
	*I(p.Add(a, v(u(l1))+4)) = j ^ k
	z = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = z ^ k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = c
	B = *I(p.Add(a, v(u(b))+12))
	n = B & (A ^ l)
	*I(p.Add(a, v(u(l1))+12)) = l ^ n
	C = *I(p.Add(a, v(u(l2))+12))
	*I(p.Add(a, v(u(l2))+12)) = C ^ n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, v(u(b))+12)) = c
	E = *I(p.Add(a, v(u(b))+12))
	q = (D ^ o) & E & 4
	*I(p.Add(a, v(u(l1))+16)) = o ^ q
	F = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = F ^ q
	r = 0
	if r < l3 {
		s = l3
	} else {
		s = r
	}
	e = s
	d = h
	for {
		if e == 0 {
			break
		}
		G = *I(p.Add(a, u(l2)))
		f = G + d
		H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		J = *I(p.Add(a, u(l1)))
		g = J + d
		K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, v(u(b))+12)) = c
		L = *I(p.Add(a, v(u(b))+12))
		N = *I(p.Add(a, u(g)))
		t = L & (H ^ K)
		*I(p.Add(a, u(g))) = N ^ t
		O = *I(p.Add(a, u(f)))
		*I(p.Add(a, u(f))) = O ^ t
		e = e + -1
		d = d + 4
		continue
		break
	}
	return
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, c, b, d, O, P, r, Q, R, s, T, t, U, w, V, x i
	var y, f, z, A, C, D, E, n, o, F, G, H, J, K, k, l i
	var g, e, h, j, W, L, X, q i
	N = m.G0
	c = N - 16
	m.G0 = c
	b = l0
	d = l1
g:
	if d != 0 {
		goto j
	}
	q = 1
h:
	m.G0 = c + 16
	return q
k:
	q = L
	goto h
j:
	switch l2 + -4097 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	case 3:
		goto n
	}
	x = 1
	if x <= d {
		goto o
	}
	e = 0
b:
	if 0 <= e {
		goto p
	}
	q = -1
	goto h
c:
	if l3 == 0 {
		b = h
		d = j
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	L = m.T0[l3].(func(*base.Module, i, i) i)(m, W, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto q
	}
	if 0 < L {
		b = h
		d = j
		goto g
	}
	goto k
n:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = R << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = s
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	t = T<<16 | s
	*I(p.Add(a, v(u(c))+12)) = t
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	w = U<<8 | t
	*I(p.Add(a, v(u(c))+12)) = w
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	*I(p.Add(a, v(u(c))+12)) = w | V
	h = b + 4
	j = d + -4
	goto c
m:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	r = P << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*I(p.Add(a, v(u(c))+12)) = r | Q
	h = b + 2
	j = d + -2
	goto c
l:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = O
	h = b + 1
	j = d + -1
	goto c
p:
	h = b + e
	j = d - e
	goto c
o:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	f = y & 255
	if -1 < y {
		k = x
		l = f
		goto d
	}
	if f&224 != 192 {
		goto r
	}
	if d == 1 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if z&192 == 128 {
		goto s
	}
	e = -3
	goto b
e:
	e = -1
	goto b
f:
	e = -4
	goto b
a:
	e = g
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = l
	g = k
	goto a
r:
	if f&240 != 224 {
		goto t
	}
	if u(d) < 3 {
		goto e
	}
	C = -3
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if D&192 != 128 {
		g = C
		goto a
	}
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if -65 < E {
		g = C
		goto a
	}
	n = D<<6&4032 | f<<12&61440
	if u(n) < 2048 {
		goto f
	}
	if n&63488 == 55296 {
		goto i
	}
	k = 3
	l = n | E&63
	goto d
s:
	A = f << 6 & 1984
	if u(A) < 128 {
		goto f
	}
	k = 2
	l = z&63 | A
	goto d
u:
	if u(d) < 4 {
		goto e
	}
	o = -3
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if F&192 != 128 {
		g = o
		goto a
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	if -65 < G {
		g = o
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	if -65 < H {
		g = o
		goto a
	}
	J = F<<12&258048 | f<<18&1835008
	if u(J+-1114112) < 4293918720 {
		goto f
	}
	K = 63
	k = 4
	l = G&K<<6 | H&K | J
	goto d
i:
	e = -2
	goto b
t:
	if f&248 == 240 {
		goto u
	}
	goto i
q:
	return 0
}
func Fn1582(m *base.Module, l0 int32) {
	a := m.M
	var o, e, q, r, s, t, h, b, w, x, y, j, z, A, l, f i
	var c, g, B, C, D, d, E, F, G, H, J, K, L, n, N, O i
	var P, Q, R, S, T, V i
	_, _, _, _, _ = t, y, H, J, Q
	o = m.G0
	e = o - 16
	m.G0 = e
	q = Fn1583(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636716, 4)))
	t = Fn9546(m, s+36)
	a = m.M
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(17636720), i(0), 4)))))
	b = Fn4777(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b
	if b != 0 {
		goto g
	}
	x = *I(p.Add(a, k[0]))
	y = Fn9550(m, x+36)
	a = m.M
e:
	m.G0 = e + 16
	return
a:
	return
g:
	j = Fn4780(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	l = -1
i:
	f = l
b:
	if f < 1 {
		goto j
	}
	c = f + -1
	g = 0
	if b == g {
		d = g
		goto c
	}
	if c < 0 {
		d = g
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if B <= c {
		d = 0
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c<<2)), 0, 4)))
	d = D
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if 0 < E {
		goto k
	}
	if l0 != 0 {
		goto f
	}
	F = *I(p.Add(a, u(d)))
	if F == 0 {
		f = c
		goto b
	}
f:
	if b == 0 {
		goto d
	}
	if c < 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if G <= c {
		goto d
	}
	H = Fn4787(m, b, c)
	a = m.M
d:
	J = Fn4792(m, j, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = c
	goto b
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = A
	goto i
j:
	if b != 0 {
		goto l
	}
	n = -1
m:
	if n != 0 {
		goto n
	}
	Fn4778(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+12)) = 0
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(17636720), i(0), 4))), u(O))
	P = *I(p.Add(a, k[0]))
	Q = Fn9550(m, P+36)
	a = m.M
	R = *I(p.Add(a, k[0]))
	Fn4018(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn4778(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn4796(m, j, 462)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
k:
	if l0 == 0 {
		f = c
		goto b
	}
	goto f
l:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = L
	goto m
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, f, o, b, q, g, r, h, s, j, l, t, c, w, x i
	var y, d i
	e = Fn3147(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if e < 1 {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if l0 != 1 {
		goto f
	}
	if f == 2 {
		goto g
	}
f:
	if l0 != 8 {
		goto b
	}
	if f != 1 {
		goto b
	}
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	b = -24
h:
	if b == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	if o == q {
		goto i
	}
	b = b + 8
	goto h
d:
	return 0
a:
	return d
c:
	return 0
b:
	h = Fn3145(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if h < 1 {
		d = h
		goto a
	}
	j = *I(p.Add(a, v(u(l2))+4))
	if l0 != 7 {
		goto j
	}
	if j == 2 {
		goto k
	}
j:
	l = 1
	if l0 != 2 {
		d = l
		goto a
	}
	if j != 1 {
		d = l
		goto a
	}
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	c = -24
l:
	if c == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	x = Fn9471(m, t, w)
	a = m.M
	if x == 0 {
		goto e
	}
	c = c + 8
	goto l
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[2]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4))) = g
	r = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, v(u(l2))+20)) = r
	goto b
e:
	if l0 == 2 {
		goto m
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	*I(p.Add(a, v(u(l2))+20)) = y
m:
	*I(p.Add(a, v(u(l2))+24)) = 0
	d = 1
	goto a
	goto e
}
func Fn4110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, o, c, e, n, g, h, f, d, q, r, s, t, w, x, y i
	var z, A, k i
	var C, D, E, F j
	l = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if l4&7 != 0 {
		k = l
		goto a
	}
	if u(l4+2147483639) < 2147483663 {
		k = l
		goto a
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = C
	e = l4 + -8
	if e == 0 {
		goto b
	}
	base.MemoryCopy(m, l2, l3+8, e)
b:
	n = i(u(e)>>3) * 6
	g = 0
c:
	if g == 6 {
		goto d
	}
	h = 0
	f = l4 + l2 + -16
	d = n
e:
	if u(e) <= u(h) {
		goto f
	}
	q = i(*B(p.Add(a, v(u(c))+7)))
	r = q ^ d
	*B(p.Add(a, v(u(c))+7)) = b(r)
	if u(d) < 256 {
		goto g
	}
	s = i(*B(p.Add(a, v(u(c))+6)))
	t = s ^ i(u(d)>>8)
	*B(p.Add(a, v(u(c))+6)) = b(t)
	w = i(*B(p.Add(a, v(u(c))+5)))
	x = w ^ i(u(d)>>16)
	*B(p.Add(a, v(u(c))+5)) = b(x)
	y = i(*B(p.Add(a, v(u(c))+4)))
	z = y ^ i(u(d)>>24)
	*B(p.Add(a, v(u(c))+4)) = b(z)
g:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	m.T0[l5].(func(*base.Module, i, i, i))(m, c, c, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	E = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(f))) = E
	h = h + 8
	f = f + -8
	d = d + -1
	goto e
a:
	m.G0 = c + 16
	return k
d:
	F = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = F
	k = e
	goto a
f:
	n = d
	g = g + 1
	goto c
h:
	return 0
}
func Fn4112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, L, b, N, O, h, P, Q, c, k, l, n, o, R, S, C i
	var q, r, s, t, T, U, D, f, E, F, G, e, H, w, x, y i
	var z, V, W, K, d, X, g i
	var Y, Z j
	A = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	if u(l4) < 16 {
		g = A
		goto b
	}
	if l4&-2147483641 != 0 {
		g = A
		goto b
	}
	if l4 != 16 {
		goto f
	}
	m.T0[l5].(func(*base.Module, i, i, i))(m, l3, b, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Y
	Z = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = Z
	Fn3737(m, b, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	c = 8
g:
	if l1 != 0 {
		goto h
	}
	k = b + 24
	l = 9518072
	n = 4
	o = 0
i:
	if n == 0 {
		goto j
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	C = 1
	k = k + C
	l = l + C
	n = n + -1
	o = R ^ S | o
	goto i
b:
	m.G0 = b + 32
	return g
a:
	Fn3737(m, l2, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	g = 0
	goto b
f:
	h = l4 + -8
	P = Fn4110(m, l0, b+24, l2, l3, l4, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if h != P {
		d = h
		goto a
	}
	c = h
	goto g
c:
	return 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	E = 24
	F = 65280
	G = 8
	e = f<<(uint(E)%32) | f&F<<(uint(G)%32) | (i(u(f)>>(uint(G)%32))&F | i(u(f)>>(uint(E)%32)))
	if u(e) <= u(l4+-16) {
		d = c
		goto a
	}
	H = -8
	if u(l4&H+H) < u(e) {
		d = c
		goto a
	}
	w = l2 + e
	x = 17638385
	y = c - e
	z = 0
k:
	if y == 0 {
		goto e
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	K = 1
	w = w + K
	x = x + K
	y = y + -1
	z = V ^ W | z
	goto k
h:
	q = b + 24
	r = l1
	s = 4
	t = 0
l:
	if s == 0 {
		goto m
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	D = 1
	q = q + D
	r = r + D
	s = s + -1
	t = T ^ U | t
	goto l
j:
	if o&255 == 0 {
		goto d
	}
	d = c
	goto a
m:
	if t&255 != 0 {
		d = c
		goto a
	}
	goto d
e:
	if z&255 == 0 {
		g = e
		goto b
	}
	d = c
	goto a
	goto e
}
func Fn4211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, o, q, r, s, t, j, F, c, f, G, w, d, x i
	var y, I, z, J, g, A, C, D, K, E, L, e, N i
	if l3 == 0 {
		c = l1
		goto b
	}
	if u(l1) < 4 {
		c = l1
		goto b
	}
	k = l0
	l = 9582241
	n = 3
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if o != q {
		goto e
	}
	r = 1
	s = n + -1
	if s != 0 {
		k = k + r
		l = l + r
		n = s
		goto d
	}
	t = 0
f:
	if t != 0 {
		c = l1
		goto b
	}
	j = l1 + -3
	if j == 0 {
		goto g
	}
	base.MemoryCopy(m, l0, l0+3, j)
g:
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 1))) = b(F)
	c = j
b:
	if l2&2 == 0 {
		goto h
	}
	f = c
i:
	if f < 0 {
		w = -1
		goto j
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	if G <= 32 {
		goto k
	}
	w = f
j:
	e = w + 1
a:
	N = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 2))) = h(N)
	return e + 1
e:
	t = o - q
	goto f
h:
	if l2&4 == 0 {
		goto l
	}
	d = 0
m:
	if c == d {
		goto c
	}
	x = l0 + d
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if 127 < u(y) {
		z = 0
		goto n
	}
	I = i(*H(p.Add(a, base.MemoryEA(m, v(u(y<<1)), 9500240, 2))))
	z = base.B2i32(1024&I != 0)
n:
	if z == 0 {
		e = d
		goto a
	}
	J = i(*B(p.Add(a, u(x))))
	switch J + -10 {
	case 0, 3:
		e = d
		goto a
	default:
	}
	d = d + 1
	goto m
k:
	f = f + -1
	goto i
c:
	e = c
	goto a
l:
	g = 0
o:
	if c == g {
		goto c
	}
	A = l0 + g
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	switch C + -10 {
	case 0, 3:
		e = g
		goto a
	default:
	}
	D = base.I32_extend8_s(C)
	if 127 < u(D) {
		E = 0
		goto p
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(D<<1)), 9500240, 2))))
	E = base.B2i32(64&K != 0)
p:
	if E == 0 {
		goto q
	}
	L = 32
	*B(p.Add(a, u(A))) = b(L)
q:
	g = g + 1
	goto o
}
func Fn5827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, h, k, l, n, c, o, q, r, e, s, t, w, f, x, y i
	var z, A, C, D, E, F, g i
	var G j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	h = d&254 | l6
	*B(p.Add(a, v(u(l0))+408)) = b(h)
	if l1 != 0 {
		goto d
	}
	if l3 != 0 {
		goto d
	}
	if d&24 == 0 {
		goto b
	}
d:
	k = *I(p.Add(a, v(u(l0))+8))
	l = *I(p.Add(a, v(u(l0))+20))
	Fn3736(m, k, l, 521775, 107)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+8)) = c
	if l1 == c {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+24))
	if l2 == o {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 521775, 114, 85443)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 105, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	return g
b:
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = 0
		goto e
	}
	E = Fn5834(m, l0, l5)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		g = E
		goto e
	}
a:
	return 0
c:
	if l3 == 0 {
		goto b
	}
	if l4 == 12 {
		goto g
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 521775, 121, 85443)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 109, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
f:
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+28, l1, l2)
	goto c
g:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, v(u(l0))+140)) = G
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 4))) = y
	goto b
}
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, d, x, H, e, y, J, K, z, L, N, r, f, A, O i
	var g, P, B, Q, R, s, h, C, S, j, D, T, U, E, V, W i
	var t, k, F, X, l, Y, Z, aa, w, n, G, ab, o, ac, ad, ae i
	var af, c i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	q = 0
	if l1 == q {
		e = q
		goto c
	}
	d = l1
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		e = q
		goto c
	}
	H = Fn9471(m, 428624, x)
	a = m.M
	if H != 0 {
		goto k
	}
	e = d
c:
	if e == 0 {
		goto l
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if y != -1 {
		z = y
		goto m
	}
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 36, 4)))
	z = i(u(K)>>12) & 1
m:
	L = Fn3825(m, e, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		c = b
		goto a
	}
l:
	r = 0
	if l1 == r {
		g = r
		goto d
	}
	f = l1
n:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A == 0 {
		g = r
		goto d
	}
	O = Fn9471(m, 390032, A)
	a = m.M
	if O != 0 {
		goto o
	}
	g = f
d:
	if g == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	switch P {
	case 0:
		B = 9359917
		goto f
	case 1:
		goto p
	default:
		c = b
	}
a:
	return c
k:
	d = d + 20
	goto j
b:
	return 0
e:
	s = 0
	if l1 == s {
		j = s
		goto g
	}
	h = l1
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if C == 0 {
		j = s
		goto g
	}
	S = Fn9471(m, 66015, C)
	a = m.M
	if S != 0 {
		goto r
	}
	j = h
g:
	if j == 0 {
		goto s
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if D != 0 {
		goto t
	}
	E = 9359917
u:
	V = Fn3859(m, j, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		c = b
		goto a
	}
s:
	t = 0
	if l1 == t {
		l = t
		goto h
	}
	k = l1
v:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if F == 0 {
		l = t
		goto h
	}
	X = Fn9471(m, 294011, F)
	a = m.M
	if X != 0 {
		goto w
	}
	l = k
h:
	if l == 0 {
		goto x
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Z = Fn3848(m, l, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		c = b
		goto a
	}
x:
	w = 0
	if l1 == w {
		o = w
		goto i
	}
	n = l1
y:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if G == 0 {
		o = w
		goto i
	}
	ab = Fn9471(m, 300084, G)
	a = m.M
	if ab != 0 {
		goto z
	}
	o = n
i:
	if o == 0 {
		goto A
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ae = Fn3869(m, o, ac, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		c = b
		goto a
	}
A:
	c = 1
	goto a
o:
	f = f + 20
	goto n
f:
	Q = Fn3859(m, g, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		c = b
		goto a
	}
	goto e
p:
	B = 905926
	goto f
r:
	h = h + 20
	goto q
t:
	T = Fn2817(m, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	E = T
	goto u
w:
	k = k + 20
	goto v
z:
	n = n + 20
	goto y
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, G, r, g, s, H, c, t, h, j, w, x, e, k, l, J i
	var K, L, y, z, N, A, C, D, E, f, n, o, O, P, Q, F i
	var R, S, T, U, d i
	q = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if G == -1 {
		d = q
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	g = 0
	if r == g {
		c = g
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if s == 0 {
		c = g
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	c = H
b:
	if c == 0 {
		d = q
		goto a
	}
	if l2 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
f:
	t = 1
	if l1 == 0 {
		d = t
		goto a
	}
	h = l0 + 100
	j = *I(p.Add(a, v(u(l0))+132))
	if c != j {
		goto g
	}
	w = 0
	if w < c {
		goto h
	}
	x = w
i:
	e = h
	k = x
	l = l1
j:
	if k == 0 {
		goto c
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-96)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	L = J ^ K
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(L)
	y = 1
	e = e + y
	k = k + -1
	l = l + y
	goto j
a:
	return d
c:
	R = *I(p.Add(a, u(l0)))
	S = Fn2805(m, R, l1, l1, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	if 0 < S {
		d = t
		goto a
	}
	Fn3737(m, l1, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	d = 0
	goto a
g:
	z = h + j
	N = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(N)
	A = c - j
	if A < 2 {
		goto e
	}
	C = A + -1
	if C == 0 {
		goto e
	}
	base.MemoryFill(m, z+1, i(0), C)
e:
	D = 0
	if D < c {
		goto k
	}
	E = D
l:
	f = h
	n = E
	o = l1
m:
	if n == 0 {
		goto c
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+-64)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	Q = O ^ P
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(Q)
	F = 1
	f = f + F
	n = n + -1
	o = o + F
	goto m
h:
	x = c
	goto i
k:
	E = c
	goto l
d:
	return 0
}
func Fn7620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, q, c, l, d, n, r, s, t, w, o, x, y, e, z, A i
	var C, f, D, g, h, j, E, F, G, H, J, b i
	k = 0
	q = m.G0
	c = q - 64
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 != 114 {
		b = k
		goto b
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 1))))
	n = d & 2
	if d&8 == 0 {
		goto d
	}
	if n != 0 {
		goto e
	}
	r = *I(p.Add(a, u(l0)))
	s = Fn7619(m, r, l3, l4, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		b = k
		goto b
	}
	w = i(*B(p.Add(a, v(u(l0))+272)))
	g = w
	h = c
	j = 64
c:
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 528, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	H = Fn2252(m, E, h, j, l1, l+9, l0+273, F, i(u(g)>>3)&1, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = H
b:
	m.G0 = c + 64
	return b
d:
	if n == 0 {
		g = d
		h = l3
		j = l4
		goto c
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 528272, 666, 26497)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 243, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = f
	goto b
e:
	o = 64
	if l4 == o {
		g = d
		h = l3
		j = o
		goto c
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 528272, 660, 26497)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 166, e, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = e
		goto b
	}
a:
	return 0
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var k, e, f, l, r, s, n, t, w, x, o, y, z, A i
	var c, q, h, g, d, b j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	e = *I(p.Add(a, v(u(l1))+24))
	if u(e) <= u(k) {
		f = k
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = e
	f = e
d:
	c = -1
	l = l4 & 24
	if l == 0 {
		b = c
		goto a
	}
	if l3 != 1 {
		goto e
	}
	if l == 24 {
		b = c
		goto a
	}
e:
	q = 0
	if f == 0 {
		h = q
		goto f
	}
	r = *I(p.Add(a, v(u(l1))+32))
	s = i(*S(p.Add(a, v(u(l1))+43)))
	if s < 0 {
		goto g
	}
	n = l1 + 32
h:
	h = base.I64_extend_i32_s(f - n)
f:
	switch l3 {
	case 0:
		g = q
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = c
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*J(p.Add(a, u(l0))) = 0
	return
g:
	n = r
	goto h
b:
	d = g + l2
	if d < 0 {
		b = c
		goto a
	}
	if h < d {
		b = c
		goto a
	}
	o = l4 & 8
	if d == 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(l1))+12))
	if y == 0 {
		b = c
		goto a
	}
k:
	if l4&16 == 0 {
		goto c
	}
	if e == 0 {
		b = c
		goto a
	}
c:
	if o == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+16)) = f
	z = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = z + base.I32_wrap_i64(d)
l:
	if l4&16 == 0 {
		goto m
	}
	A = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+24)) = A + base.I32_wrap_i64(d)
m:
	b = d
	goto a
j:
	g = h
	goto b
i:
	if l4&8 != 0 {
		t = *I(p.Add(a, v(u(l1))+12))
		w = *I(p.Add(a, v(u(l1))+8))
		g = base.I64_extend_i32_s(t - w)
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+20))
	g = base.I64_extend_i32_s(e - x)
	goto b
}
func Fn8153(m *base.Module, l0 int32) int32 {
	var a i
	switch l0&-3 + -1 {
	case 0, 16:
		goto a
	default:
	case 4, 20:
		goto b
	case 7:
		goto c
	case 8, 24:
		goto d
	case 11:
		goto e
	case 12, 28:
		goto f
	case 15, 47:
		a = 42272
		goto g
	case 19, 51:
		goto h
	case 23:
		goto i
	case 27:
		goto j
	case 55:
		goto k
	case 59:
		goto l
	case 79, 111:
		goto m
	case 83, 115:
		goto n
	case 119:
		goto o
	case 123:
		goto p
	}
	a = 0
g:
	return a
p:
	return 38774
n:
	return 38770
o:
	return 40119
m:
	return 33631
f:
	return 535579
l:
	return 535571
j:
	return 535575
e:
	return 532646
b:
	return 535518
h:
	return 532559
d:
	return 1409949
k:
	return 1409936
i:
	return 1409946
c:
	return 238545
a:
	return 544487
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, d, o, q, r, e, s, f, g, t, w, x, y, z i
	var A, c, C, D, h, k, E i
	var F j
	_, _, _ = n, x, z
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	n = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640416
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640416), 4)))))
	if o == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640416, b+24, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, 4, 17640416, 4)))
	e = r + -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((s-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn8423(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn8300(m, b+16, l2, l4, g, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if D&4 != 0 {
		goto f
	}
	if u(c) < 100 {
		goto g
	}
	h = c
h:
	if c < 69 {
		goto i
	}
	k = h
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = k + -1900
f:
	E = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return E
b:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn8423(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
g:
	h = c + 1900
	goto h
i:
	k = c + 2000
	goto j
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, d, o, q, r, e, s, f, g, t, w, x, y, z i
	var A, c, C, D, h, k, E i
	var F j
	_, _, _ = n, x, z
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	n = Fn8422(m, b+12, l3+28)
	a = m.M
	d = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 17640408
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640408), 4)))))
	if o == -1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 20
	*I(p.Add(a, v(u(b))+24)) = b + 28
	Fn7918(m, 17640408, b+24, 3642)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, 4, 17640408, 4)))
	e = r + -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = *I(p.Add(a, v(u(d))+8))
	if u((s-f)>>2) <= u(e) {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+e<<2)), 0, 4)))
	if g != 0 {
		goto e
	}
d:
	Fn8163(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn8423(m, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = Fn8311(m, b+16, l2, l4, g, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if D&4 != 0 {
		goto f
	}
	if u(c) < 100 {
		goto g
	}
	h = c
h:
	if c < 69 {
		goto i
	}
	k = h
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4))) = k + -1900
f:
	E = *I(p.Add(a, v(u(b))+16))
	m.G0 = b + 32
	return E
b:
	w = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn8423(m, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return 0
g:
	h = c + 1900
	goto h
i:
	k = c + 2000
	goto j
}
func Fn10165(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, n, o, q, e, r, s, t, w, x, y, z, A, B i
	var C, D, E, g, F, G, H, J, K, L, N, O, P, Q, R, S i
	var h, T, U, V, d i
	var W, k, l, X, Y j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = *I(p.Add(a, u(f)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	W = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 188, 4)))
	k = m.T0[s].(func(*base.Module, i) j)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = W & 2305843009213693951
	if k&l != 0 {
		d = e
		goto b
	}
	if l == 0 {
		d = e
		goto b
	}
	if k&2305843009213693951 == 0 {
		d = e
		goto b
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 13 {
		goto c
	}
	A = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 664, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 1 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 188, 4)))
	X = m.T0[G].(func(*base.Module, i) j)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if X == 0 {
		d = e
		goto b
	}
c:
	J = *I(p.Add(a, u(b)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 13 {
		goto d
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 664, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 1 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	Y = m.T0[U].(func(*base.Module, i) j)(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if Y == 0 {
		d = e
		goto b
	}
d:
	d = 1
b:
	return d
a:
	return 0
}
func Fn11655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, w, ag, ah, ai, x, aj, y, z, A, ak, al, am, an, ao, C i
	var D, E, F, ap, G, H, aq, h, K, l, L, n, N, O, ar, P i
	var c, d, as, at, Q, R, e, S, T, U, f, o, V, W, X, q i
	var Y, Z, r, aa, s i
	var ab, g, ac, ad, t, ae j
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 132, 4)))
	ab = m.T0[ah].(func(*base.Module, i) j)(m, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+116))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	z = 1
	if y != 0 {
		s = z
		goto a
	}
	A = *I(p.Add(a, u(x)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 132, 4)))
	g = m.T0[al].(func(*base.Module, i) j)(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(C)
	if C != 0 {
		s = z
		goto a
	}
	if v(ab+-3652425) < 18446744073705899192 {
		goto b
	}
	if 10000 <= v(g) {
		goto b
	}
	if v(g) < 70 {
		goto e
	}
	ac = 1900
f:
	if v(g) < 100 {
		goto g
	}
	ad = 0
h:
	D = base.I32_wrap_i64(g + ad)
	E = D + -1
	F = 2
	ap = base.I32_div_u_s(E&65535, i(100))
	G = 3
	H = D*365 + base.I32_wrap_i64(ab) + i(u(E)>>(uint(F)%32))&16383 - i(u(ap*G+G)>>(uint(F)%32))
	if 3652424 < u(H) {
		goto b
	}
	aq = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	t = base.I64_extend_i32_u(H)
	h = l1 + 4
	K = l1 + 8
	if 18446744073705899481 < v(t+-3652500) {
		goto i
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
j:
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = ae
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8))) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+28)), 0, 1))) = b(r)
	return r
c:
	return 0
a:
	return s
b:
	aa = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	s = aa
	goto a
e:
	ac = 2000
	goto f
g:
	ad = ac
	goto h
i:
	L = 100
	n = base.I32_div_u_s(base.I32_wrap_i64(t)*L, i(36525))
	N = n + -1
	O = 2
	ar = base.I32_div_u_s(N&65535, L)
	P = 3
	c = n
	d = base.I32_wrap_i64(base.I64_extend_i32_u(n)*4294966931+t) - i(u(N)>>(uint(O)%32)) + i(u(ar*P+P)>>(uint(O)%32))
k:
	as = base.I32_div_u_s(c, i(100))
	at = base.I32_div_u_s(c, i(400))
	if c&3 != 0 {
		e = 365
		goto d
	}
	if as*100 != c {
		e = 366
		goto d
	}
	if at*400 == c {
		goto l
	}
	Q = 365
m:
	if c != 0 {
		goto n
	}
	R = 365
o:
	e = R
d:
	if !(u(d) <= u(e)) {
		c = c + 1
		d = d - e
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 1
	S = 59
	T = base.B2i32(e == 366) & base.B2i32(u(S) < u(d))
	U = d + -1
	if T != 0 {
		goto p
	}
	f = d
q:
	if u(f) < 32 {
		Z = f
		goto r
	}
	o = 1
	V = f
	W = 31
s:
	X = o + 1
	*I(p.Add(a, u(h))) = X
	q = V - W
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 1))))
	if u(Y) < u(q) {
		o = X
		V = q
		W = Y
		goto s
	}
	Z = q
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = Z + T&base.B2i32(U == S)
	goto j
l:
	Q = 366
	goto m
n:
	R = Q
	goto o
p:
	f = U
	goto q
}
func Fn12079(m *base.Module, l0 int32) float64 {
	a := m.M
	var l, e, n, o, q, r, f, s, t, w, x, y, g, z, A, C i
	var D, E, F, G, h, H, J, K, j, L, N i
	var O, P, k, c d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	O = m.T0[o].(func(*base.Module, i) d)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G1
	f = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
b:
	c = d(0)
c:
	return c
a:
	return d(0)
d:
	y = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	P = m.T0[A].(func(*base.Module, i) d)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F == 3 {
		G = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(G)
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	if J != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		c = d(0)
		goto c
	}
	k = base.F64_add(O, P)
	if base.I64_reinterpret_f64(k)&9223372036854775807 < 9218868437227405312 {
		c = k
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto b
}
func Fn12085(m *base.Module, l0 int32) float64 {
	a := m.M
	var l, e, n, o, q, r, f, s, t, w, x, y, g, z, A, C i
	var D, E, F, G, h, H, J, K, j, L, N i
	var O, P, k, c d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	O = m.T0[o].(func(*base.Module, i) d)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G1
	f = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
b:
	c = d(0)
c:
	return c
a:
	return d(0)
d:
	y = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	P = m.T0[A].(func(*base.Module, i) d)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F == 3 {
		G = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(G)
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	if J != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		c = d(0)
		goto c
	}
	k = base.F64_sub(O, P)
	if base.I64_reinterpret_f64(k)&9223372036854775807 < 9218868437227405312 {
		c = k
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto b
}
func Fn12088(m *base.Module, l0 int32) float64 {
	a := m.M
	var l, e, n, o, q, r, f, s, t, w, x, y, g, z, A, C i
	var D, E, F, G, h, H, J, K, j, L, N i
	var O, P, k, c d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	O = m.T0[o].(func(*base.Module, i) d)(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = m.G1
	f = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	if w != 3 {
		goto d
	}
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
b:
	c = d(0)
c:
	return c
a:
	return d(0)
d:
	y = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 128, 4)))
	P = m.T0[A].(func(*base.Module, i) d)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(f)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8964, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 72, 4)))
	if F == 3 {
		G = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(G)
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 106, 1))))
	if J != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		c = d(0)
		goto c
	}
	k = base.F64_mul(O, P)
	if base.I64_reinterpret_f64(k)&9223372036854775807 < 9218868437227405312 {
		c = k
		goto c
	}
	Fn13471(m, l0, 936065)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	N = 1
	*B(p.Add(a, v(u(l0))+106)) = b(N)
	goto b
}
func Fn12159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, bn, l, bo, ap, bp, bq, n, br, bs, aq, bt, bu, bv, S, bw i
	var bx, by, bz, bA, bB, F, bC, G, bD, bE, T, bF, ar, as, s, U i
	var g, c, bG, at, bH, au, q, d, av, z, t, e, V, W, f, aw i
	var ax, X, ay, Y, az, Z, bI, bJ, aA, aB, aC, aD, aE, bK, h, aF i
	var o, aG, H, aH, aa, bL, aI, aJ, bM, ab, bN, aK, w, aL, aM, ac i
	var K, bO, r, aN, ad, aO, aP, aQ, aR, aS, aT, aU, ae, x, L, bP i
	var aV, aW, aX, bQ, af, aY, aZ, a0, a1, ag, A, a2, bR, ah, ai, N i
	var a3, aj, a4, ak, al, bS, O, a5, am, a6, a7, a8, a9, ba, bb, an i
	var C, D, y, bc, bd, bT, bU, be, bf, P, Q, R, bg, bV, bW, bX i
	var bh i
	var E, bi, bj, bk, bl, bm j
	_, _ = bP, bQ
	ao = 0
	bn = m.G0
	l = bn - 64
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4))) = ao
	*I(p.Add(a, v(u(l))+16)) = 9
	*B(p.Add(a, v(u(l))+20)) = b(ao)
	*J(p.Add(a, v(u(l))+8)) = 1
	*I(p.Add(a, v(u(l))+24)) = l + 28
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 152, 4)))
	n = m.T0[bq].(func(*base.Module, i, i) i)(m, ap, l+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto e
	}
	bs = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 4, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 132, 4)))
	E = m.T0[bu].(func(*base.Module, i) j)(m, aq)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	S = *I(p.Add(a, v(u(l0))+116))
	if -1 < E {
		goto q
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 107, 1))))
	if bx != 1 {
		goto r
	}
q:
	bi = j(*B(p.Add(a, v(u(l0))+104)))
	if v(E) < v(bi) {
		goto s
	}
	bj = bi
t:
	bm = bj
u:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 106, 1))))
	if bz != 0 {
		goto k
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(bA)), 106, 1))))
	if bB != 0 {
		goto k
	}
	F = base.I32_wrap_i64(bm)
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if bC != 0 {
		goto v
	}
	G = 2
w:
	if F < 1 {
		goto x
	}
	bD = base.I32_div_u_s(F+8, i(9))
	T = bD
y:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	ar = 8
	as = 9
	s = base.I32_div_s(bF+ar, as)
	U = *I(p.Add(a, u(n)))
	g = base.I32_div_s(U+ar, as)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch G {
	case 0:
		goto z
	case 1, 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	default:
		q = 0
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	av = c - g
	z = g + T
	t = base.B2i32(c < z)
	if c < z {
		goto D
	}
	e = F
E:
	if -1 < e+U {
		goto F
	}
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = V
	*B(p.Add(a, v(u(l1))+12)) = b(V)
	*J(p.Add(a, u(l1))) = 1
	R = V
f:
	bg = Fn28811(m, n, 30, R)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto e
	}
	bW = base.B2i32(1 < bg)
	*B(p.Add(a, v(u(l0))+106)) = b(bW)
	if 1 < bg {
		goto l
	}
	bh = l1
G:
	m.G0 = l + 64
	return bh
e:
	return 0
r:
	bk = -2147483648
	if v(bk) < v(E) {
		goto H
	}
	bl = bk
I:
	bm = bl
	goto u
s:
	bj = E
	goto t
H:
	bl = E
	goto I
l:
	bh = 0
	goto G
k:
	bX = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bX)
	goto l
v:
	G = 0
	goto w
x:
	bE = base.I32_div_s(F+1, i(9))
	T = bE
	goto y
z:
	q = 10
	goto c
C:
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bH != 0 {
		goto J
	}
	au = 10
K:
	q = au
	goto c
B:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bG != 0 {
		goto L
	}
	at = 0
M:
	q = at
	goto c
A:
	q = 5
	goto c
L:
	at = 10
	goto M
J:
	au = 0
	goto K
F:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if c < z {
		goto N
	}
	f = T
O:
	if l1 == n {
		aB = W
		goto P
	}
	if f < s {
		goto Q
	}
	aw = f
R:
	ax = 2
	X = aw<<(uint(ax)%32) + g<<(uint(ax)%32)
	if X < 1 {
		goto S
	}
	ay = X + W
	Y = X + d + -4
T:
	az = -4
	Z = ay + az
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = bI
	if u(W) < u(Z) {
		ay = Z
		Y = Y + az
		goto T
	}
S:
	bJ = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(bJ)
	if c < g {
		goto U
	}
	aA = g
V:
	*I(p.Add(a, u(l1))) = aA * 9
	aB = d
P:
	if f <= s {
		goto W
	}
	if c < z {
		goto X
	}
	aC = z
Y:
	aD = (aC - (g + s)) << 2
	if aD == 0 {
		P = t
		Q = e
		goto g
	}
	aE = 2
	base.MemoryFill(m, d+g<<(uint(aE)%32)+s<<(uint(aE)%32), i(0), aD)
	P = t
	Q = e
g:
	*I(p.Add(a, v(u(l1))+4)) = Q
	R = P
	goto f
D:
	e = av * 9
	goto E
N:
	f = av
	goto O
Q:
	aw = s
	goto R
U:
	aA = c
	goto V
W:
	bK = *I(p.Add(a, v(u(n))+4))
	if bK <= e {
		P = t
		Q = e
		goto g
	}
	h = f + g
	aF = h<<2 + -4
	o = d + aF
	aG = f * 9
	if e != aG {
		goto Z
	}
	H = aB + aF
	if q == 5 {
		goto aa
	}
	if q != 0 {
		goto a
	}
	aH = s - f
	if aH < 1 {
		goto a
	}
	aa = H + aH<<2
ab:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bL != 0 {
		goto h
	}
	aI = aa + -4
	if u(aI) <= u(H) {
		goto a
	}
	aa = aI
	goto ab
X:
	aC = c
	goto Y
d:
	if s <= f {
		goto i
	}
	if u(U+16) < 17 {
		goto ac
	}
	aN = h
ad:
	if e != 0 {
		goto ae
	}
	ad = aN
af:
	if c <= ad {
		goto i
	}
	aO = 2
	aP = ad << (uint(aO) % 32)
	aQ = d + aP
	aR = aQ + 4
	aS = c<<(uint(aO)%32) + d
	if u(aS) < u(aR) {
		goto ag
	}
	aT = aS
ah:
	aU = (d^-1-aP+aT)&-4 + 4
	if aU == 0 {
		goto i
	}
	base.MemoryFill(m, aQ, i(0), aU)
i:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if 999999999 < ae {
		goto ai
	}
	if ae != 0 {
		C = r
		D = t
		y = e
		goto b
	}
	ak = r
aj:
	if ak == d {
		goto ak
	}
	al = ak + -4
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if bS != 0 {
		C = al
		D = t
		y = e
		goto b
	}
	ak = al
	goto aj
m:
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = bO + 1
	r = o
	goto d
h:
	if 1 <= h {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	r = o + 4
	goto d
Z:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u((aG+(e^-1))<<2+i(k[4]))), 0, 4)))
	w = base.I32_div_s(bN, aK)
	aL = 10
	aM = base.I32_div_s(w, aL)
	ac = w - aM*aL
	if q < ac {
		goto n
	}
	if q != 5 {
		K = w
		goto j
	}
	if ac != 5 {
		K = w
		goto j
	}
	if G == 2 {
		goto n
	}
	if aM&1 == 0 {
		K = w
		goto j
	}
n:
	K = w + 10
j:
	*I(p.Add(a, u(o))) = (K - ac) * aK
	r = o
	goto d
a:
	if f != 0-g {
		r = o
		goto d
	}
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ab
	*B(p.Add(a, v(u(l1))+12)) = b(ab)
	*J(p.Add(a, u(l1))) = 1
	R = ab
	goto f
aa:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if 599999999 < aJ {
		goto h
	}
	if 99999999 < u(aJ+-500000000) {
		goto a
	}
	if G == 2 {
		goto h
	}
	if h < 1 {
		goto a
	}
	bM = i(*B(p.Add(a, u(H))))
	if bM&1 != 0 {
		goto m
	}
	goto a
ac:
	aN = 1
	goto ad
ae:
	ad = h
	goto af
ag:
	aT = aR
	goto ah
b:
	bc = *I(p.Add(a, u(l1)))
	bd = base.I32_rem_s(bc, i(9))
	if bd == 0 {
		goto o
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bd<<2+i(k[4]))), 0, 4)))
	if bT < bU {
		goto o
	}
	*I(p.Add(a, u(l1))) = bc + 1
o:
	be = 0
	if be < y {
		goto al
	}
	bf = be
am:
	P = D
	Q = bf
	goto g
ai:
	*I(p.Add(a, u(r))) = ae + -1000000000
	x = r + -4
an:
	if u(x) < u(d) {
		goto ao
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bP = base.B2i32(999999998 < L)
	if 999999998 < L {
		goto ap
	}
	aV = 1
aq:
	*I(p.Add(a, u(x))) = aV + L
	if 999999998 < L {
		x = x + -4
		goto an
	}
	C = x + 0
	D = t
	y = e
	goto b
ao:
	aW = g << 2
	aX = f + -1
	bQ = base.B2i32(h < c)
	if h < c {
		goto ar
	}
	af = aX
as:
	aY = 0
	if aY < af {
		goto at
	}
	aZ = aY
au:
	a0 = aZ << 2
	a1 = d + aW + a0
	if h < c {
		goto av
	}
	ag = 1
aw:
	if 1 <= a0+aW {
		goto ax
	}
	N = a1
	a3 = ag
ay:
	if h < c {
		goto az
	}
	aj = aX * 9
aA:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = 1
	a4 = *I(p.Add(a, u(l1)))
	if a4 < c*9 {
		goto aB
	}
	C = N
	D = 2
	y = aj
	goto b
ap:
	aV = -999999999
	goto aq
ar:
	af = f
	goto as
at:
	aZ = af
	goto au
av:
	ag = t
	goto aw
ax:
	A = a1
	a2 = ag
aC:
	if u(d+c<<2) <= u(A) {
		ah = 2
		goto aD
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(A+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = bR
	ah = a2
aD:
	ai = A + -4
	if u(d) < u(ai) {
		A = ai
		a2 = ah
		goto aC
	}
	N = ai
	a3 = ah
	goto ay
az:
	aj = e
	goto aA
aB:
	*I(p.Add(a, u(l1))) = a4 + 1
	C = N
	D = a3
	y = aj
	goto b
ak:
	O = 0
	*B(p.Add(a, v(u(l1))+12)) = b(O)
	*I(p.Add(a, u(l1))) = 1
	if O < e {
		goto aE
	}
	a5 = O
aF:
	*I(p.Add(a, v(u(l1))+4)) = a5
	if f < 0 {
		an = O
		goto p
	}
	am = 0
	a6 = 2
	a7 = h << (uint(a6) % 32)
	a8 = g << (uint(a6) % 32)
	a9 = a7 - a8
	if u(d-a8+a7) < u(a9) {
		goto aG
	}
	ba = a9
aH:
	bb = ba + 4
	if bb == 0 {
		an = am
		goto p
	}
	base.MemoryFill(m, d, i(0), bb)
	an = am
p:
	R = an
	goto f
aE:
	a5 = e
	goto aF
aG:
	ba = am
	goto aH
al:
	bf = y
	goto am
}
func Fn12176(m *base.Module, l0 int32) int64 {
	a := m.M
	var t, V, d, w, x, W, X, y, g, z, k, A, Y, Z, aa, C i
	var ab, D, ac, ad, E, F, ae, af, ag, ah, ai, G, H, K, L, N i
	var O i
	var P, h, l, n, c, o, Q, q, R, S, r, T, e, U, s, f j
	t = 0
	P = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(t)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if w == t {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))))
	if 12 < u(x) {
		goto b
	}
	if i(1)<<(uint(x)%32)&5248 != 0 {
		goto e
	}
b:
	W = *I(p.Add(a, v(u(l0))+128))
	if W == 0 {
		f = P
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+116))
	y = 0
	h = 0
	g = y
	z = X
	k = y
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+g)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 132, 4)))
	l = m.T0[Z].(func(*base.Module, i) j)(m, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+116))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C+g)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(D)
	if D == 0 {
		goto g
	}
	f = 0
a:
	m.G0 = d + 16
	return f
e:
	af = Fn12171(m, l0, d+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != 0 {
		f = 0
		goto a
	}
	ah = *I(p.Add(a, v(u(l0))+188))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 98, 1))))
	c = *J(p.Add(a, v(u(d))+8))
	switch ai + -7 {
	case 0, 5:
		goto h
	default:
		U = 0
	case 3:
		goto i
	case 4:
		goto j
	}
k:
	s = U
d:
	f = s
	goto a
c:
	return 0
g:
	if k == 0 {
		goto l
	}
	ac = i(*B(p.Add(a, v(u(l0))+164)))
	ad = i(*B(p.Add(a, v(u(l0))+107)))
	if ad != 0 {
		goto m
	}
	E = base.B2i32(l < h)
n:
	if ac != E {
		n = h
		goto o
	}
l:
	n = l
o:
	F = k + 1
	ae = *I(p.Add(a, v(u(l0))+128))
	if u(F) < u(ae) {
		h = n
		g = g + 4
		z = C
		k = F
		goto f
	}
	f = n
	goto a
m:
	E = base.B2i32(v(l) < v(h))
	goto n
h:
	r = 63
	T = c >> (uint(r) % 64)
	e = c ^ T - T
	L = base.I32_wrap_i64(j(v(e) >> 46))
	N = 13
	O = base.I32_div_u_s(L, N)
	U = j(v(e)>>36)&31*10000 + j(v(e)>>24)&r + j(v(e)>>30)&r*100 + base.I64_extend_i32_u(O*10000+base.I32_wrap_i64(j(v(e)>>41))&31+(L-O*N)*100)*1000000
	goto k
i:
	R = c >> 63
	S = c ^ R - R
	G = base.I32_wrap_i64(j(v(S) >> 46))
	H = 13
	K = base.I32_div_u_s(G, H)
	s = base.I64_extend_i32_u(K*10000 + base.I32_wrap_i64(j(v(S)>>41))&31 + (G-K*H)*100)
	goto d
j:
	o = 63
	Q = c >> (uint(o) % 64)
	q = c ^ Q - Q
	s = j(v(q)>>36)&1023*10000 + j(v(q)>>24)&o + j(v(q)>>30)&o*100
	goto d
}
func Fn13019(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, k, b, l, n, o, e, q, c, r, s, f, t, w, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, g, U, V, h i
	d = l0
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 280, 4)))
	b = m.T0[k].(func(*base.Module, i) i)(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	e = m.T0[o].(func(*base.Module, i) i)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 3 {
		goto e
	}
	switch e + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 98, 1))))
	return U
c:
	return h
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 9950732, 4)))
	h = V
	goto c
g:
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 45 {
		goto b
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 84, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = S + -1
	if u(g) < 4 {
		goto h
	}
	return 15
e:
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 748, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(b)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 676, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, b, 0)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		d = J
		goto d
	}
a:
	return 0
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 172, 4)))
	f = m.T0[s].(func(*base.Module, i) i)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))))
	if w != 0 {
		return 6
	}
	if f != 254 {
		goto i
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 253 {
		h = 253
		goto c
	}
i:
	return f
}
func Fn13160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, z, A, k, C, D, f, E, l, g, F, G, K, L, n, N i
	var O, o, P, c, q, Q, r, s, t, R, w, x i
	var S, T, d, y, U j
	_ = F
	e = 0
	z = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = S
	A = 12
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 8))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	k = 15060140
	*I(p.Add(a, v(u(l0))+44)) = k
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = k
	*I(p.Add(a, v(u(l0))+28)) = e
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	*I(p.Add(a, u(l0))) = 9948048
	C = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(C)
	D = 256
	*H(p.Add(a, v(u(l0))+96)) = h(D)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = d
	E = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if E&4096 != 0 {
		l = f
	} else {
		l = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = l
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = y
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = g
	*I(p.Add(a, v(u(l0))+128)) = 9
	*I(p.Add(a, u(l0))) = 9921888
	*B(p.Add(a, v(u(l0))+132)) = b(g)
	*J(p.Add(a, v(u(l0))+120)) = 1
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	F = Fn28815(m, 30, l2, l3, l4, l0+120)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		K = i(m.ExcTag)
		U = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = z
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if L != 1 {
		} else {
			n = 0
			*I(p.Add(a, v(u(l0))+36)) = n
			*B(p.Add(a, v(u(l0))+40)) = b(n)
			N = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, N)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		return 0
	}
	if l2 == 0 {
		o = g
	} else {
		O = Fn9478(m, l2)
		a = m.M
		o = O
	}
	P = 246
	*B(p.Add(a, v(u(l0))+98)) = b(P)
	*I(p.Add(a, v(u(l0))+60)) = o
	*I(p.Add(a, v(u(l0))+56)) = l2
	c = 1
	*B(p.Add(a, v(u(l0))+103)) = b(c)
	q = *I(p.Add(a, v(u(l0))+124))
	*B(p.Add(a, v(u(l0))+104)) = b(q)
	Q = *I(p.Add(a, v(u(l0))+120))
	r = q & 255
	s = Q + r
	t = 0
	R = i(*B(p.Add(a, v(u(l0))+107)))
	w = s + base.B2i32(r != t) + base.B2i32(s != t)&(R^c)
	if u(c) < u(w) {
		x = w
	} else {
		x = c
	}
	*I(p.Add(a, v(u(l0))+80)) = x
	return l0
}
func Fn13334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, d, k, l, e, w, x, n, f, g, y, z, A, o, B i
	var C, h, D, E, F, q, r, G, H, s, K, L, c i
	var N, O j
	t = m.G0
	b = t - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = 1
	l = l0 + d>>(uint(k)%32)
	e = *I(p.Add(a, u(l1)))
	if d&k == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+e)), 0, 4)))
	n = x
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	g = *I(p.Add(a, u(l3)))
	y = m.T0[n].(func(*base.Module, i, i) i)(m, l, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	c = l0
b:
	m.G0 = b + 32
	return c
c:
	n = e
	goto d
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = f
	*I(p.Add(a, v(u(b))+16)) = g
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 308, 4)))
	N = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = N
	O = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = O
	h = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, o, b+8, l2, b, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	c = 0
	goto b
a:
	return 0
f:
	E = *I(p.Add(a, v(u(l0))+160))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if h != F {
		c = h
		goto b
	}
	q = 1
	r = l0 + f>>(uint(q)%32)
	if f&q == 0 {
		s = g
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+g)), 0, 4)))
	s = H
g:
	K = m.T0[s].(func(*base.Module, i, i) i)(m, r, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = K
	goto b
}
func Fn14411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, k, f, A, B, g, d, e, l, b, C, D, n, c, E i
	var o, q, r, F, G, K, s, L, N, O, t, P, w, Q i
	var x j
	_ = G
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	if -1 < z {
		goto c
	}
	k = y
d:
	if u(l1) <= u(k) {
		goto a
	}
	f = Fn52206(m, l1*80, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return 0
c:
	k = 4
	goto d
e:
	B = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto f
	}
	d = g
g:
	if d == 0 {
		w = g
		goto h
	}
	e = 0
	l = d
i:
	b = f + e
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, v(u(l0))+4))
	if D < 0 {
		goto j
	}
	n = l0 + 8
k:
	c = n + e
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = E
	o = 4
	q = b + o
	r = c + o
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = F
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = x
	G = Fn14413(m, q, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	s = 76
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 2))) = h(L)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if -1 < N {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
	Fn9058(m, O)
	a = m.M
l:
	t = l + -1
	if t != 0 {
		e = e + 80
		l = t
		goto i
	}
	P = *I(p.Add(a, v(u(l0))+4))
	w = P
h:
	if -1 < w {
		goto m
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, Q)
	a = m.M
m:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = d
	goto a
b:
	return 0
f:
	d = B
	goto g
j:
	n = C
	goto k
}
func Fn14585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, g, l, n, o, q, r, s, t, h, w, x, y, z, A i
	var C, d, D, E, F, e, G, H, f, K, L, N i
	var O, P, Q j
	k = m.G0
	c = k - 32
	m.G0 = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(g)
	*B(p.Add(a, v(u(c))+4)) = b(g)
	*I(p.Add(a, u(c))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	if r == 1 {
		goto b
	}
h:
	e = 0
e:
	G = i(*B(p.Add(a, v(u(c))+24)))
	if G != 1 {
		goto c
	}
	H = i(*B(p.Add(a, v(u(c))+4)))
	if H&1 != 0 {
		goto c
	}
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
c:
	m.G0 = c + 32
	return e
i:
	*J(p.Add(a, u(l4))) = P
	e = w
	goto e
a:
	z = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if A != 1 {
		goto d
	}
	C = i(*B(p.Add(a, v(u(c))+4)))
	if C&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, u(c)))
	if d == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	m.T0[E].(func(*base.Module, i))(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
d:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
f:
	return 0
j:
	w = Fn28924(m, c, l1, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	P = Fn28927(m, c, O)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto i
b:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(h)
	e = h
	goto e
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if s != 1 {
		goto j
	}
	t = i(*B(p.Add(a, v(u(l0))+105)))
	if t != 1 {
		goto h
	}
	goto b
	goto b
}
func Fn14664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, b, r, s, t, f, w, x, y, g, z, A, B, e, h i
	var C, j, D, E, F, G, H, l, J, K, n, L, N, o, O, c i
	_ = E
	q = m.G0
	d = q - 16
	m.G0 = d
	b = Fn14663(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if s == 0 {
		goto c
	}
	t = *I(p.Add(a, u(b)))
	if t != 0 {
		goto c
	}
	c = b
a:
	m.G0 = d + 16
	return c
c:
	if l2 == 0 {
		goto d
	}
	f = 0
	if l3 == f {
		c = f
		goto a
	}
	if b != 0 {
		goto e
	}
	e = 842672
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = e
	*I(p.Add(a, u(d))) = e
	h = 0
	Fn52178(m, 1289, h, d)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = h
		goto a
	}
b:
	return 0
d:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if D == 14814388 {
		goto g
	}
	E = Fn45131(m, j, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
g:
	if l1 != 8 {
		goto h
	}
	G = 0
	H = *I(p.Add(a, k[5]))
	l = Fn14662(m, l0, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if l == 0 {
		c = G
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	c = K
	goto a
e:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	y = *I(p.Add(a, k[6]))
	if y < w {
		goto i
	}
	g = 17821000
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+z<<2)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	e = B
	goto f
i:
	g = x
	goto j
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1724, 4)))
	if n != 0 {
		o = n
		goto k
	}
	L = Fn26320(m, l0, 17710116)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = L
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	c = O
	goto a
}
func Fn14698(m *base.Module, l0 int32) {
	a := m.M
	var f, g, t, w, d, x, y, h, z, A, j, C, l, D, n, E i
	var F, o, q, G, H, c, J, K, r, L, e, N, O, P, Q, s i
	var R i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if g != 0 {
		d = g
		goto e
	}
d:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	d = w
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4604, 4)))
	y = *I(p.Add(a, v(u(d))+v(k[7])))
	if y < 0 {
		goto f
	}
	h = d + 4604
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	j = h + A*36
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if C == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 332, 4)))
	if D != 0 {
		goto b
	}
h:
	n = j + 8
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))))
	F = E | 1
	*B(p.Add(a, v(u(n))+8)) = b(F)
b:
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	if q != 0 {
		c = q
		goto j
	}
i:
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	c = H
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6536, 4)))
	if 1 < J {
		goto a
	}
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(6288), 4)))))
	if K != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(c))+1024))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if L == 160 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 932, 4)))
	if e == 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P != 1 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9028, 4)))
	if s == 0 {
		goto a
	}
	Fn22891(m, s, c, 2048)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
a:
	return
f:
	h = x
	goto g
c:
	return
}
func Fn14807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, z, A, C, b, h, D, j, E, F, c, k, l, G, J i
	var K, L, n, N, O, o, P, Q, q, R, S, d, r, T, s, U i
	var e, t, w, V, W, X, Y, x, Z, f i
	_ = D
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+z*112)), 6, 1))))
	if A&8 == 0 {
		goto d
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1697, 1))))
	if C != 0 {
		f = -1
		goto a
	}
d:
	b = *I(p.Add(a, v(u(g))+56))
	h = l1 - b
	D = base.B2i32(l1 == b)
	if l1 == b {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+260))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if E == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+252))
	c = F
	k = 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 256, 4)))
	m.T0[J].(func(*base.Module, i, i))(m, l, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	n = k + L
	N = *I(p.Add(a, v(u(j))+4))
	if u(n) < u(N) {
		c = c + 24
		k = n
		goto e
	}
c:
	O = *I(p.Add(a, v(u(l0))+252))
	o = *I(p.Add(a, v(u(l0))+260))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = Fn16217(m, O, P, Q, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+244))
	if q != 0 {
		goto f
	}
	d = S
g:
	if l1 == b {
		f = d
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+260))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if T == 0 {
		f = d
		goto a
	}
	s = 0
	U = *I(p.Add(a, v(u(l0))+252))
	e = U
	t = s
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 256, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, w, s-h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+14)), 0, 2))))
	x = t + Y
	Z = *I(p.Add(a, v(u(r))+4))
	if u(x) < u(Z) {
		e = e + 24
		t = x
		goto h
	}
	f = d
a:
	return f
b:
	return 0
f:
	d = q
	goto g
}
func Fn15072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, c, e, s, h, t, w, x, k, l, y, z, f, n, A i
	var C, D, g, E, F, G, H, o, K, L, q, N i
	var O j
	_, _ = w, E
	d = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if e == d {
		h = d
		goto c
	}
	s = Fn9478(m, e)
	a = m.M
	h = s
c:
	Fn26874(m, c+12, e, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28764(m, c+12, 1015363, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l1)))
	if k != 0 {
		goto d
	}
	l = 9359917
e:
	y = *I(p.Add(a, v(u(l1))+4))
	Fn26874(m, c+12, l, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(c))+12))
	if f != 0 {
		goto f
	}
	g = 0
b:
	E = Fn9646(m, l0, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
g:
	m.G0 = c + 32
	return
a:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto h
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
h:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	return
d:
	l = k
	goto e
f:
	n = *I(p.Add(a, v(u(c))+16))
	A = *I(p.Add(a, v(u(c))+24))
	if u(A) <= u(n) {
		g = f
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 1))) = b(C)
	D = *I(p.Add(a, v(u(c))+12))
	g = D
	goto b
}
func Fn15096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, d, B, C, D, o, q, r, c, s, E, F, G, e, H, t i
	var J, K, f, L, w, x, b, N, O, P, Q, R, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, y, g, z i
	var h, l, ak, n i
	var al j
	A = m.G0
	d = A - 48
	m.G0 = d
	B = *I(p.Add(a, base.MemoryEA(m, 0, 17821780, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = C + D*272
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = o + 4
	if q == r {
		goto a
	}
	c = q
b:
	s = 0
	E = *I(p.Add(a, k[8]))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = F + G*272
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	t = *I(p.Add(a, v(u(e))+24))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if f == s {
		w = s
		goto c
	}
	L = Fn9478(m, f)
	a = m.M
	w = L
c:
	if t != 0 {
		goto d
	}
	x = 9359917
e:
	b = Fn15509(m, d+12, f, w, x, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	m.T0[O].(func(*base.Module, i, i, i))(m, l1, b, base.B2i32(K != 0))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ab {
		goto h
	}
	ac = *I(p.Add(a, v(u(b))+24))
	ad = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
h:
	ae = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ae {
		goto i
	}
	af = *I(p.Add(a, v(u(b))+12))
	ag = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, af, ag&2147483647)
	a = m.M
i:
	ah = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ah {
		goto j
	}
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
j:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto k
	}
	g = y
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != 0 {
		g = z
		goto l
	}
	n = g
m:
	if n != r {
		c = n
		goto b
	}
a:
	m.G0 = d + 48
	return
g:
	Q = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < R {
		goto n
	}
	T = *I(p.Add(a, v(u(b))+24))
	U = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, T, U&2147483647)
	a = m.M
n:
	V = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < V {
		goto o
	}
	W = *I(p.Add(a, v(u(b))+12))
	X = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, W, X&2147483647)
	a = m.M
o:
	Y = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < Y {
		goto p
	}
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
f:
	return
d:
	x = t
	goto e
k:
	h = c
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if h != ak {
		h = l
		goto q
	}
	n = l
	goto m
}
func Fn15149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, c, d, b, k, l, n, f, o, q, r, s, g, t, w, x i
	var y, z, A, C, D, e, E, F, G i
	var H j
	h = m.G0
	c = h - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = Fn15645(m, d, 1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 1 {
		goto e
	}
	f = 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 824, 1))))
	if o&f != 0 {
		e = f
		goto b
	}
e:
	Fn15659(m, c+2, d, 925824, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if r == 0 {
		goto f
	}
	e = 1
b:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < E {
		goto g
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
g:
	m.G0 = c + 16
	return e
c:
	e = base.B2i32(x == 0)
	goto b
a:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto h
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
d:
	return 0
f:
	s = Fn9471(m, l2, d+100)
	a = m.M
	if s != 0 {
		e = 0
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, g, l3, d+564)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, l, d, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, e i
	var H, K, L, N j
	b = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto b
	}
	H = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = H
	c = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
c:
	d = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	if n < 0 {
		goto d
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = K
	e = 20
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 4))) = o
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = 0
	Fn15508(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	return l0
b:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
g:
	return 0
a:
	D = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto g
d:
	q = *I(p.Add(a, v(u(l1))+12))
	r = *I(p.Add(a, v(u(l1))+16))
	Fn7948(m, d, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	w = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < x {
		goto i
	}
	y = *I(p.Add(a, v(u(l0))+24))
	z = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, y, z&2147483647)
	a = m.M
i:
	A = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, v(u(l0))+12))
	C = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn16798(m *base.Module, l0 int32) {
	a := m.M
	var s, f, t, w, x, d, y, z, A, C, c, e, g, h, D, E i
	var F, G, H, J, K, j, L, N, k, O, l, P, Q, R, S, T i
	var U, n, V, o, W, q, r, X, Y, Z, aa, ab, ac, ad i
	_ = ac
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 144, 4)))
	d = m.T0[x].(func(*base.Module, i, i) i)(m, f, t+68)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	if C != 0 {
		goto d
	}
	c = *I(p.Add(a, v(u(l0))+112))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == 0 {
		goto e
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if g&h&255 == 0 {
		goto b
	}
	D = h & (g ^ -1)
	*B(p.Add(a, u(e))) = b(D)
c:
	r = *I(p.Add(a, v(u(l0))+112))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 24, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i, i) i)(m, r, X, Y, Z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	return
a:
	return
b:
	K = *I(p.Add(a, v(u(l0))+220))
	j = K + 88
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 76, 4)))
	k = m.T0[N].(func(*base.Module, i, i, i) i)(m, c, j, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+44))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	n = m.T0[U].(func(*base.Module, i, i, i, i, i) i)(m, l, P, Q, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = 0
	W = i(*B(p.Add(a, v(u(l0))+211)))
	if W != 0 {
		goto f
	}
	q = base.B2i32(o < n)
g:
	if q != 1 {
		goto d
	}
	goto c
e:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if E != 1 {
		goto h
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))))
	if F == 0 {
		goto b
	}
	G = 0
	*B(p.Add(a, v(u(c))+17)) = b(G)
	goto c
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1690, 1))))
	if J != 0 {
		goto c
	}
	goto b
f:
	q = base.B2i32(n < o)
	goto g
}
func Fn17858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, c, s, h, t, d, w, f, x, k, y, z, A, C, D, E i
	var F, G, e, g, l, n, H, J, o, q, K, L, N i
	var O j
	_ = w
	r = m.G0
	c = r - 16
	m.G0 = c
	Fn17859(m, c+4, l2, l3, l3-l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	w = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = c + 4
d:
	x = *I(p.Add(a, v(u(c))+8))
	if d < 0 {
		goto e
	}
	k = d
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i))(m, l0, h, f, f+k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < 0 {
		goto h
	}
	g = e
i:
	if g == 1 {
		goto a
	}
	if g != 12 {
		goto j
	}
	l = *I(p.Add(a, u(l0)))
	if e < 0 {
		goto k
	}
	n = l0
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))) = b(H)
a:
	K = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, v(u(c))+4))
	N = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	m.G0 = c + 16
	return
b:
	return
g:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, E, F&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
c:
	f = t
	goto d
e:
	k = x
	goto f
h:
	g = G
	goto i
j:
	if -1 < e {
		goto o
	}
	J = *I(p.Add(a, u(l0)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(l0))+4)) = o
	goto a
k:
	n = l
	goto l
o:
	q = 0
	*B(p.Add(a, v(u(l0))+11)) = b(q)
	*B(p.Add(a, u(l0))) = b(q)
	goto a
}
func Fn17869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, c, s, h, t, d, w, f, x, k, y, z, A, C, D, E i
	var F, G, e, g, l, n, H, J, o, q, K, L, N i
	var O j
	_ = w
	r = m.G0
	c = r - 16
	m.G0 = c
	Fn17877(m, c+4, l2, l3, l3-l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	w = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = c + 4
d:
	x = *I(p.Add(a, v(u(c))+8))
	if d < 0 {
		goto e
	}
	k = d
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i))(m, l0, h, f, f+k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if e < 0 {
		goto h
	}
	g = e
i:
	if g == 1 {
		goto a
	}
	if g != 12 {
		goto j
	}
	l = *I(p.Add(a, u(l0)))
	if e < 0 {
		goto k
	}
	n = l0
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))) = b(H)
a:
	K = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, v(u(c))+4))
	N = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	m.G0 = c + 16
	return
b:
	return
g:
	C = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, E, F&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto b
c:
	f = t
	goto d
e:
	k = x
	goto f
h:
	g = G
	goto i
j:
	if -1 < e {
		goto o
	}
	J = *I(p.Add(a, u(l0)))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(l0))+4)) = o
	goto a
k:
	n = l
	goto l
o:
	q = 0
	*B(p.Add(a, v(u(l0))+11)) = b(q)
	*B(p.Add(a, u(l0))) = b(q)
	goto a
}
func Fn17876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, d, c, n, B, o, e, f, q, r, s, b, C, D, E, F i
	var G, J, t, g, w, j, x, K, L, y, k, l, N, z, O i
	A = m.G0
	d = A - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto b
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(B)
	z = c + 2
c:
	*I(p.Add(a, v(u(l0))+4)) = z
	m.G0 = d + 32
	return
d:
	Fn17880(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	e = (c - o) >> 1
	if e <= -2 {
		goto d
	}
	f = n - o
	q = e + 1
	if u(q) < u(f) {
		goto e
	}
	r = q
f:
	if u(f) < 2147483646 {
		goto g
	}
	s = 2147483647
h:
	b = Fn17878(m, d+12, s, e, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(E)
	F = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = F + 2
	G = *I(p.Add(a, v(u(b))+4))
	J = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	g = J - t
	w = G - g
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, w, t, g)
i:
	j = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, u(l0))) = w
	x = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = j
	*I(p.Add(a, v(u(l0))+4)) = x
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = L
	*I(p.Add(a, v(u(b))+12)) = K
	*I(p.Add(a, u(b))) = j
	y = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if y == k {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = k + (y-k+1)&-2
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto k
	}
	N = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, N-l)
	a = m.M
k:
	z = x
	goto c
e:
	r = f
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn18193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, l, G, H, d, J, n, K, o, q, r, L, N, O, P, s i
	var t, w, Q, R, S, x, T, f, g, y, z, U, V, W, X, h i
	var c, A, Y, k, Z, C, aa, ab, D, E i
	var e j
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	d = m.T0[H].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 1 {
		goto e
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q == 0 {
		goto b
	}
f:
	return 0
a:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if v(base.I64_extend_i32_u(g)) <= v(e) {
		goto d
	}
	if base.B2i32(e == 0) == 0 {
		goto g
	}
	h = 0
h:
	if u(g) <= u(h) {
		goto d
	}
	c = l0 + 160
	A = 0
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if Y != 1 {
		goto i
	}
	k = 0
	*I(p.Add(a, v(u(c))+12)) = k
	*B(p.Add(a, v(u(c))+16)) = b(k)
	Z = *I(p.Add(a, u(c)))
	Fn9058(m, Z)
	a = m.M
	*I(p.Add(a, u(c))) = k
i:
	C = 0
	*B(p.Add(a, v(u(c))+16)) = b(C)
	*I(p.Add(a, v(u(c))+4)) = h
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = aa
	ab = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(c))) = ab + A
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if D != 0 {
		goto j
	}
	E = C
k:
	*I(p.Add(a, v(u(c))+12)) = E
	return c
b:
	R = *I(p.Add(a, v(u(l0))+44))
	S = i(*B(p.Add(a, v(u(l0))+40)))
	if S != 1 {
		goto l
	}
	x = 0
	*I(p.Add(a, v(u(l0))+36)) = x
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	T = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, T)
	a = m.M
l:
	f = 0
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+28)) = f
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = R
	return l0 + 24
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 132, 4)))
	e = m.T0[N].(func(*base.Module, i) j)(m, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 1 {
		goto m
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		goto f
	}
	goto b
m:
	if 0 < e {
		goto c
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 107, 1))))
	if Q != 0 {
		goto c
	}
	goto b
d:
	return d
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	z = *I(p.Add(a, u(d)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i, i) i)(m, y, z, z+g, base.I32_wrap_i64(e))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = W
	goto h
j:
	E = D - A
	goto k
}
func Fn19008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, B, g, h, k, l, C, D, E, f, F, b, n, G, o, q i
	var c, H, r, s, t, K, w, x, d, L, y, z, A i
	var N, O, P, Q, R, S j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != B {
		f = e
		goto a
	}
	g = 1
	h = e << (uint(g) % 32)
	k = 20
	if u(k) < u(h) {
		goto b
	}
	l = k
c:
	C = Fn19007(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		A = g
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+8))
	f = E
a:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	F = *I(p.Add(a, v(u(l0))+4))
	b = F + f<<7
	n = 16
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = G
	o = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = O
	q = 20
	c = q
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 4))) = H
	r = c + 4
	if r != 56 {
		c = r
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = b + q
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = P
	s = 64
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8))) = Q
	t = 72
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = K
	w = 76
	x = b + w
	d = 0
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1+w+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 4))) = L
	y = d + 4
	if y != 36 {
		d = y
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = x
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = R
	z = 120
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = S
	A = 0
e:
	return A
b:
	l = h
	goto c
d:
	return 0
}
func Fn19011(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aa, aA, ab, ac, ad, ae, aB, aC, G, be, H, J, bf, bg, bh, aD i
	var aE, aF, s, t, aG, aH, af, bi, h, bj, K, c, ag, ah, bk, j i
	var bl, L, ai, e, aj, k, aI, bm, ak, l, aJ, bn, N, al, bo, aK i
	var aL, w, aM, x, aN, O, P, Q, y, bp, aO, aP, bq, am, aQ, br i
	var aR, aS, an, ao, ap, bs, bt, aq, aT, b, aU, aV, bu, R, S, bv i
	var bw, bx, aW, aX, aY, z, A, aZ, a0, ar, by, n, bz, T, f, as i
	var at, bA, o, bB, U, au, g, av, q, a1, bC, aw, r, a2, bD, V i
	var ax, bE, a3, a4, C, a5, E, a6, W, X, Y, F, bF, a7, a8, bG i
	var ay, a9, bH, ba, bb, bI i
	var bJ, bK, bL, bc, bd, Z, bM, az d
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if aA != 0 {
		goto m
	}
	aq = aa
	aT = 0
	b = aa
n:
	if b != aq+aT<<7 {
		goto o
	}
	bJ = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), bJ)
m:
	ab = aA
	ac = aa
p:
	ad = i(u(ab) >> 1)
	ae = ac + ad<<7
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 68, 1))))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if aB != aC {
		goto q
	}
	G = ae + 56
	be = *I(p.Add(a, v(u(l1))+4))
	H = 8
	J = 9
	bf = base.I32_div_s(be+H, J)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	bh = base.I32_div_s(bg+H, J)
	aD = *I(p.Add(a, u(l1)))
	aE = base.I32_div_s(aD+H, J)
	aF = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	aG = *I(p.Add(a, u(G)))
	aH = base.I32_div_s(aG+H, J)
	af = t + aH<<(uint(aF)%32)
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bi != 0 {
		c = t
		ag = aH
		goto r
	}
	if aG < 1 {
		K = t
		goto c
	}
	h = t + 4
s:
	if u(af) <= u(h) {
		K = h
		goto c
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if bj == 0 {
		h = h + 4
		goto s
	}
	K = h
c:
	c = K
	ag = (af - K) >> 2
r:
	ah = s + aE<<(uint(aF)%32)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bk != 0 {
		ai = aE
		e = s
		goto t
	}
	if aD < 1 {
		L = s
		goto d
	}
	j = s + 4
u:
	if u(ah) <= u(j) {
		L = j
		goto d
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if bl == 0 {
		j = j + 4
		goto u
	}
	L = j
d:
	ai = (ah - L) >> 2
	e = L
t:
	if ai <= ag {
		goto v
	}
	am = 1
e:
	aQ = am
w:
	br = i(*B(p.Add(a, v(u(G))+12)))
	if br == aQ {
		goto x
	}
	aR = -1
y:
	aS = aR
z:
	an = i(u(aS) >> 31)
A:
	if an != 0 {
		goto B
	}
	ao = ac
C:
	if an != 0 {
		goto D
	}
	ap = ad
E:
	if ap != 0 {
		ab = ap
		ac = ao
		goto p
	}
	bs = *I(p.Add(a, v(u(l0))+80))
	bt = *I(p.Add(a, v(u(l0))+76))
	aq = bt
	aT = bs
	b = ao
	goto n
q:
	an = base.B2i32(u(aC) < u(aB))
	goto A
v:
	if ai != ag {
		goto f
	}
	aj = bh<<2 + -4
F:
	k = af + aj
	aI = base.B2i32(u(k) < u(c))
	if u(k) < u(c) {
		goto G
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bm == 0 {
		aj = aj + -4
		goto F
	}
G:
	ak = bf<<2 + -4
H:
	l = ah + ak
	aJ = base.B2i32(u(l) < u(e))
	if u(l) < u(e) {
		goto I
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bn == 0 {
		ak = ak + -4
		goto H
	}
I:
	if u(c) <= u(k) {
		goto J
	}
	O = c
	P = e
	Q = aI
	y = aJ
a:
	if Q != 0 {
		goto K
	}
	if y != 0 {
		goto f
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aO = O
	aP = bp
L:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	am = base.B2i32(bq < aP)
	goto e
f:
	aQ = 0
	goto w
K:
	if y != 0 {
		goto M
	}
	am = 1
	goto e
J:
	if u(l) < u(e) {
		O = c
		P = e
		Q = aI
		y = aJ
		goto a
	}
	N = c
	al = e
N:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if bo != aK {
		aO = N
		aP = aK
		goto L
	}
	aL = 4
	w = al + aL
	aM = base.B2i32(u(l) < u(w))
	x = N + aL
	aN = base.B2i32(u(k) < u(x))
	if u(k) < u(x) {
		O = x
		P = w
		Q = aN
		y = aM
		goto a
	}
	if u(w) <= u(l) {
		N = x
		al = w
		goto N
	}
	O = x
	P = w
	Q = aN
	y = aM
	goto a
M:
	aS = 0
	goto z
x:
	aR = 1
	goto y
B:
	ao = ae + 128
	goto C
D:
	ap = ab + (ad ^ -1)
	goto E
o:
	if b != aq {
		goto O
	}
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	bd = bK
	Z = d(0)
P:
	aU = i(*B(p.Add(a, v(u(b))+12)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if aU != aV {
		goto Q
	}
	bu = *I(p.Add(a, v(u(l1))+4))
	R = 8
	S = 9
	bv = base.I32_div_s(bu+R, S)
	bw = *I(p.Add(a, v(u(b))+4))
	bx = base.I32_div_s(bw+R, S)
	aW = *I(p.Add(a, u(l1)))
	aX = base.I32_div_s(aW+R, S)
	aY = 2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	A = *I(p.Add(a, v(u(b))+16))
	aZ = *I(p.Add(a, u(b)))
	a0 = base.I32_div_s(aZ+R, S)
	ar = A + a0<<(uint(aY)%32)
	by = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if by != 0 {
		f = A
		as = a0
		goto R
	}
	if aZ < 1 {
		T = A
		goto g
	}
	n = A + 4
S:
	if u(ar) <= u(n) {
		T = n
		goto g
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bz == 0 {
		n = n + 4
		goto S
	}
	T = n
g:
	f = T
	as = (ar - T) >> 2
R:
	at = z + aX<<(uint(aY)%32)
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if bA != 0 {
		au = aX
		g = z
		goto T
	}
	if aW < 1 {
		U = z
		goto h
	}
	o = z + 4
U:
	if u(at) <= u(o) {
		U = o
		goto h
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bB == 0 {
		o = o + 4
		goto U
	}
	U = o
h:
	au = (at - U) >> 2
	g = U
T:
	if au <= as {
		goto V
	}
	ay = 1
i:
	a9 = ay
W:
	bH = i(*B(p.Add(a, v(u(b))+12)))
	if bH == a9 {
		goto X
	}
	ba = -1
Y:
	bb = ba
Z:
	if bb < 0 {
		goto j
	}
	az = Z
k:
	return az
O:
	bL = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	bd = base.F64_sub(bL, bc)
	Z = bc
	goto P
j:
	bM = Fn19047(m, b, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto aa
	}
	az = base.F64_add(base.F64_mul(bd, bM), Z)
	goto k
Q:
	if u(aU) <= u(aV) {
		az = Z
		goto k
	}
	goto j
V:
	if au != as {
		goto l
	}
	av = bx<<2 + -4
ab:
	q = ar + av
	a1 = base.B2i32(u(q) < u(f))
	if u(q) < u(f) {
		goto ac
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bC == 0 {
		av = av + -4
		goto ab
	}
ac:
	aw = bv<<2 + -4
ad:
	r = at + aw
	a2 = base.B2i32(u(r) < u(g))
	if u(r) < u(g) {
		goto ae
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bD == 0 {
		aw = aw + -4
		goto ad
	}
ae:
	if u(f) <= u(q) {
		goto af
	}
	W = f
	X = g
	Y = a1
	F = a2
b:
	if Y != 0 {
		goto ag
	}
	if F != 0 {
		goto l
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	a7 = W
	a8 = bF
ah:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	ay = base.B2i32(bG < a8)
	goto i
l:
	a9 = 0
	goto W
ag:
	if F != 0 {
		goto ai
	}
	ay = 1
	goto i
af:
	if u(r) < u(g) {
		W = f
		X = g
		Y = a1
		F = a2
		goto b
	}
	V = f
	ax = g
aj:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if bE != a3 {
		a7 = V
		a8 = a3
		goto ah
	}
	a4 = 4
	C = ax + a4
	a5 = base.B2i32(u(r) < u(C))
	E = V + a4
	a6 = base.B2i32(u(q) < u(E))
	if u(q) < u(E) {
		W = E
		X = C
		Y = a6
		F = a5
		goto b
	}
	if u(C) <= u(r) {
		V = E
		ax = C
		goto aj
	}
	W = E
	X = C
	Y = a6
	F = a5
	goto b
ai:
	bb = 0
	goto Z
X:
	ba = 1
	goto Y
aa:
	return d(0)
}
func Fn19164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, c, H, k, K, L, N, O, P, l, n, o, q, r i
	var e, s, t, w, Q, R, d, x, S, T, y, z, A, C, D, E i
	var F i
	var G j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if g != 0 {
		goto d
	}
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(h)
	F = h
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(F)
	return
d:
	c = *I(p.Add(a, v(u(f))+12))
	H = m.G1
	k = H + 384
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = Fn26569(m, l1, K, c, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if L != 0 {
		goto g
	}
	s = 1
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if t == w {
		E = 0
		goto i
	}
	Q = *I(p.Add(a, v(u(c))+32))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	d = t
	x = 0
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<2+i(u(d)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+d&255<<2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 80, 4)))
	z = 4096
	if u(y) < u(z) {
		goto k
	}
	A = z
l:
	C = A + x
	D = d + 1
	if w != D {
		d = D
		x = C
		goto j
	}
	E = C
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = E
	*B(p.Add(a, v(u(l0))+4)) = b(s)
	*I(p.Add(a, u(l0))) = g
	F = 1
	goto e
g:
	O = *I(p.Add(a, u(k)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if P == 0 {
		goto m
	}
	e = 7
a:
	s = base.B2i32(e != 1)
	goto h
f:
	return
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if o != 0 {
		r = o
		goto c
	}
b:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 1392, 8)))
	if base.B2i32(G&1024 == 0) == 0 {
		goto n
	}
	e = 6
	goto a
c:
	e = r
	goto a
n:
	if G&32768 == 0 {
		goto o
	}
	q = 1
p:
	r = q
	goto c
o:
	q = 7
	goto p
k:
	A = y
	goto l
}
func Fn20032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, F, q, G, H, K, L, r, N, O, e, P, Q i
	var R, f, s, l, t, w, S, x, T, n, y, V, W, c, z, X i
	var A, g i
	var h, Y, C j
	D = m.G0
	d = D - 48
	m.G0 = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = F
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	g = q
b:
	m.G0 = d + 48
	return g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = r
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if e == 0 {
		g = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	s = Q + R<<(uint(f)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&x<<(uint(f)%32))), 0, 4)))
	n = 1
	y = l + n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+y&x<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = f
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = T
	X = 8
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	A = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9878384
	g = e
	goto b
f:
	A = -1
	goto g
}
func Fn20038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, F, q, G, H, K, L, r, N, O, e, P, Q i
	var R, f, s, l, t, w, S, x, T, n, y, V, W, c, z, X i
	var A, g i
	var h, Y, C j
	D = m.G0
	d = D - 48
	m.G0 = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = F
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	g = q
b:
	m.G0 = d + 48
	return g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = r
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if e == 0 {
		g = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	s = Q + R<<(uint(f)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&x<<(uint(f)%32))), 0, 4)))
	n = 1
	y = l + n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+y&x<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = f
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = T
	X = 8
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	A = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9879948
	g = e
	goto b
f:
	A = -1
	goto g
}
func Fn20044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, F, q, G, H, K, L, r, N, O, e, P, Q i
	var R, f, s, l, t, w, S, x, T, n, y, V, W, c, z, X i
	var A, g i
	var h, Y, C j
	D = m.G0
	d = D - 48
	m.G0 = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = F
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	g = q
b:
	m.G0 = d + 48
	return g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = r
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if e == 0 {
		g = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	s = Q + R<<(uint(f)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&x<<(uint(f)%32))), 0, 4)))
	n = 1
	y = l + n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+y&x<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = f
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = T
	X = 8
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	A = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9879168
	g = e
	goto b
f:
	A = -1
	goto g
}
func Fn20130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, F, q, G, H, K, L, r, N, O, e, P, Q i
	var R, f, s, l, t, w, S, x, T, n, y, V, W, c, z, X i
	var A, g i
	var h, Y, C j
	D = m.G0
	d = D - 48
	m.G0 = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = F
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	g = q
b:
	m.G0 = d + 48
	return g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = r
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if e == 0 {
		g = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	s = Q + R<<(uint(f)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&x<<(uint(f)%32))), 0, 4)))
	n = 1
	y = l + n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+y&x<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = f
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = T
	X = 8
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	A = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9909968
	g = e
	goto b
f:
	A = -1
	goto g
}
func Fn20134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, F, q, G, H, K, L, r, N, O, e, P, Q i
	var R, f, s, l, t, w, S, x, T, n, y, V, W, c, z, X i
	var A, g i
	var h, Y, C j
	D = m.G0
	d = D - 48
	m.G0 = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if E != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = F
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	g = q
b:
	m.G0 = d + 48
	return g
a:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = H
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = r
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if e == 0 {
		g = e
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	s = Q + R<<(uint(f)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l&x<<(uint(f)%32))), 0, 4)))
	n = 1
	y = l + n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+y&x<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+32)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = h
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = f
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = W
	*I(p.Add(a, v(u(c))+120)) = T
	X = 8
	*B(p.Add(a, v(u(c))+98)) = b(X)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = h
	Y = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = Y * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto f
	}
	A = base.I32_wrap_i64(C)
g:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9911560
	g = e
	goto b
f:
	A = -1
	goto g
}
func Fn20375(m *base.Module, l0 int32) int64 {
	a := m.M
	var o, c, q, g, r, s, t, w, d, x, h, y, z, k, A, C i
	var D, E, F, G, H, K, L, N, O, l, P, Q, n, R i
	var S, e, f j
	o = m.G0
	c = o - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		f = 0
		goto b
	}
	d = 0
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	x = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	k = m.T0[z].(func(*base.Module, i, i) i)(m, h, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if k == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 106, 1))))
	if E != 1 {
		goto f
	}
e:
	F = 1
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	e = 0
g:
	Q = i(*B(p.Add(a, v(u(c))+28)))
	if Q != 1 {
		f = e
		goto b
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	R = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, R)
	a = m.M
	f = e
b:
	m.G0 = c + 32
	return f
a:
	return 0
d:
	e = base.I64_extend_i32_u(K)
	goto g
c:
	N = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if O != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	P = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, P)
	a = m.M
h:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
f:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 732, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l0, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn20586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, l, n, o, q, r, s, t, w, x, y, z, A, c, B i
	var b, C, d, D, e, E, F, f i
	_, _, _ = n, w, C
	g = base.AtomicLoad32_8u(m, i(0), i(17901440))
	if g&1 != 0 {
		goto b
	}
	j = Fn8947(m, 17901440)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	n = 0
	o = 257
	*H(p.Add(a, base.MemoryEA(m, 0, 17901432, 2))) = h(o)
	*I(p.Add(a, k[10])) = 10213228
	*J(p.Add(a, k[11])) = 4607182418800017408
	*J(p.Add(a, k[12])) = 4598175219545276416
	Fn8949(m, 17901440)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = base.AtomicLoad32_8u(m, i(0), i(17901480))
	if r&1 != 0 {
		goto c
	}
	s = Fn8947(m, 17901480)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	w = 0
	x = 257
	*H(p.Add(a, base.MemoryEA(m, 0, 17901472, 2))) = h(x)
	*I(p.Add(a, k[13])) = 10213228
	*J(p.Add(a, k[14])) = 4607182418800017408
	*J(p.Add(a, k[15])) = 4598175219545276416
	Fn8949(m, 17901480)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, v(u(l0))+60))
	C = base.B2i32(b < 0)
	if b < 0 {
		goto d
	}
	d = b
e:
	if u(d) <= u(c) {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+64))
	if b < 0 {
		goto g
	}
	e = l0 + 64
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<2)), 0, 4)))
	return E
a:
	return 0
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if F != 0 {
		goto i
	}
	f = 17901408
j:
	return f
d:
	d = B
	goto e
g:
	e = D
	goto h
i:
	f = 17901448
	goto j
}
func Fn20694(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, c, z, A, h, C, j, k, l, D, e, E, F, G, H, J i
	var d, K, n, f, o, q, L, g, N, r, O, P, Q, R, s, S i
	var T, t, U, V, W, w, x, X, Y, Z, aa i
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = 2
	C = *I(p.Add(a, v(u(l0))+24))
	j = C + -1
	k = 25
	l = base.I32_div_u_s(j, k)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<(uint(h)%32)+l<<(uint(h)%32))), 0, 4)))
	e = D + (j-l*k)*40
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = E
	F = Fn20695(m, c+12, e+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+36))
	d = 2
	K = *I(p.Add(a, v(u(l0))+24))
	n = -1
	f = K + n
	o = 25
	q = base.I32_div_u_s(f, o)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(H+J<<(uint(d)%32)+q<<(uint(d)%32))), 0, 4)))
	g = L + (f-q*o)*40
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	r = i(u(N) >> 1)
	*I(p.Add(a, v(u(g))+12)) = r
	*I(p.Add(a, v(u(l0))+24)) = f
	*I(p.Add(a, v(u(g))+8)) = r
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Q = *I(p.Add(a, v(u(c))+32))
	R = *I(p.Add(a, v(u(c))+20))
	s = R + n
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P+Q<<(uint(d)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+s&255<<(uint(d)%32))), 0, 4)))
	t = Fn22034(m, T, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 524, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4))) = t
	w = 0
	x = Fn22036(m, t, w, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 524, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aa
b:
	m.G0 = c + 48
	return x
a:
	return 0
}
func Fn20846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, d, q, r, s, e, h, f, k, t, w, l, x, y, z i
	var A, n, B, C, D, E, g, F, G, H, K, L, c i
	var N, O, P j
	o = m.G0
	b = o - 32
	m.G0 = b
	d = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = Fn16390(m, q, 20000, b+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(e))+136)) = N | O
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = k
	t = Fn28110(m, b+24, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = d
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 180, 4))) = k
	*I(p.Add(a, v(u(l))+176)) = f
d:
	n = *I(p.Add(a, v(u(l0))+32))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	D = Fn28109(m, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+32))
	switch D + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	L = *I(p.Add(a, v(u(l1))+52))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 184, 8))) = P
	c = 0
b:
	m.G0 = b + 32
	return c
a:
	return 0
c:
	x = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1024, 4)))
	z = Fn25541(m, y, e+176, e+180)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = d
		goto b
	}
	goto d
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = H
	Fn52178(m, 1059, 0, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = F
	Fn52178(m, 1103, 0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn20965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, b, h, k, f, l, n, g, o, q, r, s, c, y, e i
	var z, A, B, C, D, E, F, G, t i
	var w, H j
	_, _ = B, F
	x = m.G0
	d = x - 32
	m.G0 = d
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if u(h) <= u(b) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 12059
	*J(p.Add(a, u(b))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10221936
	k = b + 16
	*I(p.Add(a, v(u(l1))+56)) = k
	t = k
c:
	*I(p.Add(a, v(u(l1))+56)) = t
	m.G0 = d + 32
	return 0
b:
	f = l1 + 52
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = (b - l) >> 4
	g = n + 1
	if 268435456 <= u(g) {
		goto d
	}
	o = h - l
	q = o >> 3
	if u(g) < u(q) {
		goto e
	}
	r = g
f:
	if u(o) < 2147483632 {
		goto g
	}
	s = 268435455
h:
	c = Fn21292(m, d+12, s, n, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 10221936
	*I(p.Add(a, v(u(e))+8)) = 12059
	*J(p.Add(a, u(e))) = w
	*I(p.Add(a, v(u(c))+8)) = e + 16
	Fn21293(m, f, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(l1))+56))
	F = Fn21294(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = E
	goto c
d:
	Fn21295(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return 0
i:
	A = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = Fn21294(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn20966(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, b, h, k, f, l, n, g, o, q, r, s, c, y, e i
	var z, A, B, C, D, E, F, G, t i
	var w, H j
	_, _ = B, F
	x = m.G0
	d = x - 32
	m.G0 = d
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if u(h) <= u(b) {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 12060
	*J(p.Add(a, u(b))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 10222092
	k = b + 16
	*I(p.Add(a, v(u(l1))+56)) = k
	t = k
c:
	*I(p.Add(a, v(u(l1))+56)) = t
	m.G0 = d + 32
	return 0
b:
	f = l1 + 52
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = (b - l) >> 4
	g = n + 1
	if 268435456 <= u(g) {
		goto d
	}
	o = h - l
	q = o >> 3
	if u(g) < u(q) {
		goto e
	}
	r = g
f:
	if u(o) < 2147483632 {
		goto g
	}
	s = 268435455
h:
	c = Fn21292(m, d+12, s, n, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 10222092
	*I(p.Add(a, v(u(e))+8)) = 12060
	*J(p.Add(a, u(e))) = w
	*I(p.Add(a, v(u(c))+8)) = e + 16
	Fn21293(m, f, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	E = *I(p.Add(a, v(u(l1))+56))
	F = Fn21294(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = E
	goto c
d:
	Fn21295(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return 0
i:
	A = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	B = Fn21294(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
}
func Fn22943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var w u
	a := m.M
	var x, d, b, y, z, l, A, e, B, C, D, E, F, G, n, H i
	var o, f, J, K, L, N, g, q, c, O, r, h, s, k, P, Q i
	var R, T, V, W, t, X, Y, Z i
	var aa j
	_, _ = F, Q
	x = m.G0
	d = x - 16
	m.G0 = d
	b = Fn9782(m, d+4, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17902168, 4)))
	l = Fn22944(m, z, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if e == 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 44, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	t = 0
f:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < X {
		goto g
	}
	Y = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
g:
	m.G0 = d + 16
	return t
b:
	return 0
a:
	R = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < T {
		goto h
	}
	V = *I(p.Add(a, u(b)))
	W = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto b
c:
	F = Fn9559(m, 17820816, 0)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	n = Fn22944(m, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 1
	if n == 0 {
		g = o
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if f == 0 {
		g = o
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = L
	g = 0
d:
	q = 17820816
i:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	r = 0
	h = c & 2147483647
	if h == 1 {
		goto j
	}
	s = c + -1
k:
	if h == 2147483647 {
		goto l
	}
	k = s
m:
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(c), base.Ui32(k)))
	if c != P {
		goto i
	}
	if k != 0 {
		goto e
	}
	if O != 0 {
		goto n
	}
	if -1 < c {
		goto e
	}
n:
	Q = Fn9368(m, q, h)
	a = m.M
e:
	t = g
	goto f
j:
	s = r
	goto k
l:
	k = r
	goto m
}
func Fn23169(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var k, e, f, l, r, s, n, t, w, x, o, y, z, A i
	var c, q, h, g, d, b j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	e = *I(p.Add(a, v(u(l1))+24))
	if u(e) <= u(k) {
		f = k
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = e
	f = e
d:
	c = -1
	l = l4 & 24
	if l == 0 {
		b = c
		goto a
	}
	if l3 != 1 {
		goto e
	}
	if l == 24 {
		b = c
		goto a
	}
e:
	q = 0
	if f == 0 {
		h = q
		goto f
	}
	r = *I(p.Add(a, v(u(l1))+32))
	s = i(*S(p.Add(a, v(u(l1))+43)))
	if s < 0 {
		goto g
	}
	n = l1 + 32
h:
	h = base.I64_extend_i32_s(f - n)
f:
	switch l3 {
	case 0:
		g = q
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = c
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*J(p.Add(a, u(l0))) = 0
	return
g:
	n = r
	goto h
b:
	d = g + l2
	if d < 0 {
		b = c
		goto a
	}
	if h < d {
		b = c
		goto a
	}
	o = l4 & 8
	if d == 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(l1))+12))
	if y == 0 {
		b = c
		goto a
	}
k:
	if l4&16 == 0 {
		goto c
	}
	if e == 0 {
		b = c
		goto a
	}
c:
	if o == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+16)) = f
	z = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = z + base.I32_wrap_i64(d)
l:
	if l4&16 == 0 {
		goto m
	}
	A = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+24)) = A + base.I32_wrap_i64(d)
m:
	b = d
	goto a
j:
	g = h
	goto b
i:
	if l4&8 != 0 {
		t = *I(p.Add(a, v(u(l1))+12))
		w = *I(p.Add(a, v(u(l1))+8))
		g = base.I64_extend_i32_s(t - w)
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+20))
	g = base.I64_extend_i32_s(e - x)
	goto b
}
func Fn23547(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, C j
	var k, D, E, l, n, F, G, o, H, K, b, q, r, c, d, L i
	var f, s, N, O, P, Q, t, w, e, R, g, x, h i
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = y | 2199023255552
	k = *I(p.Add(a, v(u(l0))+8))
	if k != 0 {
		l = k
		goto d
	}
	Fn23548(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	l = E
d:
	n = 1
	F = Fn23545(m, l, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		h = n
		goto b
	}
	z = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = z | 2199023255552
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if o != 0 {
		b = o
		goto e
	}
	Fn23548(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+28))
	b = K
e:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = A | 2199023255552
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if q != 0 {
		goto f
	}
	r = -1
g:
	c = r
	d = q
c:
	if d == 0 {
		f = -1
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = L
h:
	s = base.B2i32(c != f)
	if c == f {
		h = s
		goto b
	}
	B = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = B | 2199023255552
	N = Fn23549(m, d, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn23545(m, N, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		h = s
		goto b
	}
	t = c + 1
	w = -1
	e = *I(p.Add(a, v(u(b))+28))
	if c < w {
		c = w
		d = e
		goto c
	}
	C = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+16)) = C | 2199023255552
	if e != 0 {
		goto i
	}
	g = 0
j:
	if t < g {
		goto k
	}
	x = g
l:
	c = x
	d = e
	goto c
a:
	return 0
b:
	return h
f:
	r = 0
	goto g
i:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	g = R
	goto j
k:
	x = t
	goto l
}
func Fn23556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, z, l, A, C, d, n, o, f, q, e, D, r, s i
	var E, F, G, t, H, J, K, w, L, N, O, x, P, Q, R, S i
	var g, y, T, U, V, c i
	_ = A
	h = 1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = j + 4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(z) < u(k) {
		c = h
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(l2))) = k
	if l == 0 {
		c = h
		goto a
	}
	A = Fn9813(m, l1, 40)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 1
	n = l
c:
	o = *I(p.Add(a, u(l2)))
	f = o + 4
	q = *I(p.Add(a, v(u(l2))+4))
	if u(q) < u(f) {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(l2))) = f
	if e == 0 {
		c = d
		goto a
	}
	if u(i(u(q-f)>>4)) < u(e) {
		c = d
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	r = *I(p.Add(a, v(u(l1))+4))
	s = e*53 + r + 2
	if u(s) <= u(D) {
		t = r
		goto d
	}
	E = Fn28751(m, l1, s, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		c = d
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+4))
	t = G
d:
	H = *I(p.Add(a, u(l1)))
	J = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(H+t)), 0, 1))) = b(J)
	K = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = K + 1
	w = 0
	Fn23504(m, l1, e, l2, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, v(u(l1))+4))
	x = -1
	P = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(N+O+x)), 0, 1))) = b(P)
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+4))
	S = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 1))) = b(S)
	g = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = g + 1
	y = n + x
	if y != 0 {
		n = y
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = g
	T = *I(p.Add(a, u(l1)))
	U = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(T+g)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = V + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn23591(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, E, F, G, H, c, d, t, e, w, h, k, x, y, z, A i
	var l, B, n, o, q, r, C, s, a i
	var f, D j
	g = -1
	E = m.G1
	F = *I(p.Add(b, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = Fn16390(m, F, 20000, 0)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		a = g
		goto a
	}
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = base.I32_wrap_i64(j(v(f)>>9)) & 1073741823
	if f&4398046511104 == 0 {
		goto c
	}
	return c
a:
	return a
b:
	return 0
c:
	if u(c) < 4 {
		a = g
		goto a
	}
	d = *I(p.Add(b, v(u(l0))+8))
	t = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		a = g
		goto a
	}
	e = d + c
	w = t
	h = d + 4
d:
	k = -1
	x = h + 5
	if u(e) < u(x) {
		a = k
		goto a
	}
	y = h + 9
	if u(e) < u(y) {
		a = k
		goto a
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(x)), 0, 4)))
	if z == 0 {
		a = k
		goto a
	}
	A = w + -1
	l = y
	B = z
e:
	n = -1
	o = l + 4
	if u(e) < u(o) {
		a = n
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	if q == 0 {
		a = n
		goto a
	}
	if u(i(u(e-o)>>4)) < u(q) {
		a = n
		goto a
	}
	r = o + q<<4
	C = B + -1
	if C != 0 {
		l = r
		B = C
		goto e
	}
	if A != 0 {
		w = A
		h = r
		goto d
	}
	s = r - d
	if s == c {
		D = f
		goto f
	}
	D = base.I64_extend_i32_u(s&1073741823)<<9 | f&-4947802324481
f:
	*J(p.Add(b, v(u(l0))+16)) = D | 4398046511104
	a = s
	goto a
}
func Fn23746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, k, l, d, n, o, x, y, z, A, C, D, E, F i
	var G, q, e, r, f, g, H, h, K, L, N, s i
	var O j
	t = m.G0
	c = t - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*J(p.Add(a, v(u(c))+36)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(c))+32)) = w
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = l0 + 28
	if k == l {
		goto c
	}
	d = k
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = 0
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(c))+28)) = o
	*I(p.Add(a, v(u(c))+12)) = 100
	x = *I(p.Add(a, v(u(l1))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	A = Fn52155(m, x, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = A
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(c))+12)) = D
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	*B(p.Add(a, v(u(c))+24)) = b(E)
	O = *J(p.Add(a, v(u(l0))+44))
	*J(p.Add(a, v(u(c))+16)) = O
	F = Fn18743(m, c+32, c+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(d))+4))
	if q == 0 {
		goto e
	}
	e = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r != 0 {
		e = r
		goto f
	}
	h = e
g:
	if h != l {
		d = h
		goto d
	}
c:
	K = Fn18728(m, l1, l2, c+32, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+40))
	s = base.B2i32(N == 0)
h:
	m.G0 = c + 48
	return s
b:
	s = 1
	goto h
a:
	return 0
e:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != H {
		f = g
		goto i
	}
	h = g
	goto g
}
func Fn23871(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, r, s, t, w, x, y, z, A, C, D, g, E, F, h i
	var G, H, K, l, L, n, c, N, f, O, e i
	var o j
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4260, 4)))
	Fn15659(m, d+14, s, 858861, 20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	if w != 0 {
		goto c
	}
	*I(p.Add(a, u(d))) = 858861
	Fn52178(m, 1227, 0, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = d + 16
	return e
a:
	return 0
c:
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 23988104, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, 17906176, 17820240)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	g = 0
	Fn52178(m, 4035, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 1
	goto b
d:
	F = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 23988124, 4)))
	if h == F {
		l = y
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = m.T0[G].(func(*base.Module) i)(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = base.B2i32(H != 0)
e:
	L = 0
	*B(p.Add(a, k[16])) = b(l)
	n = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(N+-3) < 2 {
		e = L
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = o
	f = 0
	*I(p.Add(a, v(u(c))+588)) = f
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*I(p.Add(a, v(u(c))+72)) = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = o
	e = f
	goto b
}
func Fn24136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var T, c, D, U, E, s, V, F, G, W, X, J, Y, g, K, t i
	var w, d, f, x, L, Z, aa, ab, N, ac, ad, ae, e, j, l, n i
	var o, q, af, ag, ah, ai, aj, ak, y, z, r, O, A, al, P, am i
	var Q, R, an, ao, ap, C i
	T = m.G0
	c = T - 80
	m.G0 = c
	D = 1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	E = U * l4
	s = Fn13858(m, l0+4, E+D)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = s
	if s != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	C = D
c:
	m.G0 = c + 80
	return C
a:
	return 0
h:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = F
	G = Fn65624(m, s, E, l2, l3, l4, l5, c+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = G
	X = *I(p.Add(a, u(l1)))
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+X)), 0, 1))) = b(J)
	Y = *I(p.Add(a, v(u(c))+76))
	if Y == J {
		C = F
		goto c
	}
	g = c + 32
	K = 6
	if l3 == 0 {
		goto d
	}
	if u(K) < u(l4) {
		goto i
	}
	t = l4
j:
	if t == 0 {
		n = g
		o = l3
		q = g
		goto b
	}
	w = c + 63
	d = g
	f = l3
	x = g
k:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if L < 32 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 84, 4)))
	if Z != 1 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(L)
	e = d + 1
l:
	if 2 < w-e {
		goto m
	}
	j = x
n:
	l = f + 1
	if u(w) <= u(e) {
		n = e
		o = l
		q = j
		goto b
	}
	if u(l) < u(l3+t) {
		d = e
		f = l
		x = j
		goto k
	}
	n = e
	o = l
	q = j
b:
	if u(l3+l4) <= u(o) {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 3026478
d:
	if l6 == 0 {
		goto p
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ah = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(c))+8)) = ah
	*I(p.Add(a, v(u(c))+4)) = ag
	*I(p.Add(a, u(c))) = c + 32
	Fn52178(m, 3854, 0, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
q:
	C = l6
	goto c
i:
	t = K
	goto j
e:
	if w-d < 4 {
		n = d
		o = f
		q = x
		goto b
	}
	aa = 30812
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(aa)
	ab = i(*B(p.Add(a, u(f))))
	N = 4
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(ab)>>(uint(N)%32)))), 10836856, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(ac)
	ad = i(*B(p.Add(a, u(f))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad&15+i(k[17]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(ae)
	e = d + N
	goto l
m:
	j = e
	goto n
o:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(af)
	goto d
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 52, 4)))
	y = 3854
	z = 0
	r = -40
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[18]))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[19]))), 0, 4)))
	if y < A {
		goto f
	}
	if O+A <= y {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	P = 2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+(y-A)<<(uint(P)%32)+z<<(uint(P)%32))), 0, 4)))
	R = am
s:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ao = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(c))+24)) = ao
	*I(p.Add(a, v(u(c))+20)) = an
	*I(p.Add(a, v(u(c))+16)) = c + 32
	Fn25222(m, l0, 1, 1300, R, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto q
g:
	R = 433701
	goto s
f:
	Q = r + 4
	if Q != 0 {
		z = O + z
		r = Q
		goto r
	}
	goto g
	goto g
}
func Fn24812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, g, s, k, t, l, w, e, x, h, y, z, A, c, n i
	var B, C, D, E, F, b, G, H, K, f i
	var L, o, q j
	r = m.G0
	d = r - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1084, 4)))
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 829202
	k = 0
	Fn52178(m, 1314, k, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = k
b:
	m.G0 = d + 16
	return f
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	w = Fn9478(m, l)
	a = m.M
	e = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	if u(x-h) < 24 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = h + 24
	c = h
e:
	if c != 0 {
		goto f
	}
	f = 0
	goto b
a:
	return 0
d:
	y = Fn52150(m, e, 24)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto e
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = Fn24176(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = L
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, n, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto g
	}
	q = base.I64_extend_i32_u(w)<<32 | base.I64_extend_i32_u(l)
h:
	*J(p.Add(a, u(c))) = q
	b = 0
	G = *I(p.Add(a, v(u(g))+76))
	H = Fn26118(m, G, l1, c, b, b, b, 3, b, b, b, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		f = b
		goto b
	}
	*I(p.Add(a, v(u(g))+4)) = 71
	f = l0 + 28
	goto b
g:
	q = o
	goto h
}
func Fn24841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, g, o, q, r, s, d, h, t, w, k, x, y, z i
	var l, A, C, D, E, n, F, G, H, K, L, N, O, P, Q i
	var R, T, U j
	_, _ = K, P
	e = 0
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = e
	f = 9687676
	*I(p.Add(a, v(u(l0))+108)) = f
	g = *I(p.Add(a, base.MemoryEA(m, 4, 9687684, 4)))
	*I(p.Add(a, u(l0))) = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 8, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4))) = q
	*I(p.Add(a, v(u(l0))+4)) = e
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	d = l0 + s
	h = l0 + 8
	Fn8070(m, d, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(w)
	*J(p.Add(a, v(u(d))+72)) = -4294967296
	*I(p.Add(a, v(u(l0))+108)) = f
	*I(p.Add(a, u(l0))) = 9687656
	k = Fn8157(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if z < 0 {
		goto d
	}
	l = l1
e:
	A = Fn8152(m, k, l, l2|8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if A != 0 {
		goto f
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	n = l0 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	Fn8069(m, n, F|4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
f:
	return l0
b:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = Fn8075(m, l0+108)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
g:
	return 0
a:
	N = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
c:
	H = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = Fn8158(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
d:
	l = y
	goto e
}
func Fn25087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, e, x, y, z, A, C, c, D, E, f i
	var F, g, h, d, G, H, K, l, L, N, O, P, n, Q, R, S i
	var T j
	_ = O
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	*I(p.Add(a, v(u(l1))+12)) = q
	r = *I(p.Add(a, v(u(l1))+8))
	s = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l1))+8)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l1))+20)) = w
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, e, l1, l0+228, l0+72)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = 0
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 476, 4)))
	f = m.T0[E].(func(*base.Module, i, i) i)(m, c, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = g
	if f != 0 {
		goto d
	}
	h = 2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = h
	d = base.B2i32(f != 0)
c:
	T = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+48)) = T
	G = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l0))+60)) = G
	H = d ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 1))) = b(H)
	*I(p.Add(a, v(u(l1))+12)) = o
	*I(p.Add(a, v(u(l1))+8)) = r
	*I(p.Add(a, v(u(l1))+20)) = t
	if d != 0 {
		goto f
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
	*I(p.Add(a, v(u(l1))+v(k[20]))) = K | 64
	l = *I(p.Add(a, v(u(l0))+64))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, l, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	*J(p.Add(a, v(u(l0))+260)) = 0
	return d
a:
	return 0
d:
	h = g
	goto e
f:
	n = *I(p.Add(a, v(u(l0))+64))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 52, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, n, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, q, r, e, s, f, t, w, x, c, d, y, z, A, C i
	var g, k, n, l j
	o = l3
	q = l4
	r = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(s-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
b:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = d
	g = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = g
	k = 0
	*J(p.Add(a, v(u(c))+80)) = k
	*J(p.Add(a, v(u(c))+72)) = g
	*J(p.Add(a, v(u(c))+64)) = g
	n = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, v(u(c))+40)) = k
	l = 1
	*J(p.Add(a, v(u(c))+32)) = l
	*J(p.Add(a, v(u(c))+24)) = l
	*J(p.Add(a, v(u(c))+16)) = n
	*J(p.Add(a, v(u(c))+4)) = k
	y = 255
	*B(p.Add(a, v(u(c))+3)) = b(y)
	*I(p.Add(a, v(u(c))+104)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l
	*H(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 2))) = h(d)
	z = i(*B(p.Add(a, v(u(c))+2)))
	*B(p.Add(a, v(u(c))+105)) = b(q)
	*B(p.Add(a, v(u(c))+104)) = b(o)
	*I(p.Add(a, v(u(c))+100)) = l2
	*I(p.Add(a, v(u(c))+96)) = l1
	A = 2
	*B(p.Add(a, u(c))) = b(A)
	C = z&252 | l5
	*B(p.Add(a, v(u(c))+2)) = b(C)
	return c
a:
	t = Fn52150(m, e, 136)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto b
	}
	m.ExcPending = 0
	m.G0 = r
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn25200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, N, e, r, c, s, g, t, w, j, k, x, O, P, y i
	var Q, z, l, R, A, C, S, f, D, T, U, V, W, E, X, Y i
	var Z, aa, n, F, ab, ac, ad, ae, G, af, ag, ah, ai, o, q, J i
	var aj, ak, K i
	_ = ad
	L = m.G0
	d = L - 16
	m.G0 = d
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(N)
	*I(p.Add(a, v(u(d))+8)) = 0
	*I(p.Add(a, v(u(d))+4)) = l0
d:
	e = d + 4
	r = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(c == r))
	s = *I(p.Add(a, u(e)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 148, 4)))
	if g == r {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if u(t) < u(c) {
		goto f
	}
	w = t
g:
	j = c
	k = c << 2
h:
	if w == j {
		goto b
	}
	x = j + 1
	*I(p.Add(a, v(u(e))+4)) = x
	O = *I(p.Add(a, v(u(g))+24))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 100, 4)))
	if y == 0 {
		j = x
		k = k + 4
		goto h
	}
	z = y
i:
	l = z
j:
	if l == 0 {
		goto k
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1707, 1))))
	if R != 1 {
		goto d
	}
	o = l0 + 100
	q = 0
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1707, 1))) = b(aj)
	ak = 3
	*H(p.Add(a, v(u(J))+1689)) = h(ak)
	K = q
l:
	m.G0 = d + 16
	return K
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	C = *I(p.Add(a, v(u(l0))+100))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	if S == 0 {
		goto m
	}
	f = *I(p.Add(a, v(u(C))+4))
	D = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 468, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, f, D, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 288, 4))) = 1
n:
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 260, 4))) = E
	*B(p.Add(a, v(u(f))+177)) = b(E)
m:
	X = Fn27404(m, A, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		K = 1
		goto l
	}
	Z = Fn27413(m, A, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = l0 + 100
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 184, 4)))
	if ab == 0 {
		goto o
	}
	ac = *I(p.Add(a, v(u(F))+4))
	ad = Fn13846(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
o:
	if Z != 0 {
		o = n
		q = 1
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+112))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 84, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = n
	q = ah
	goto c
p:
	Q = *I(p.Add(a, v(u(s))+100))
	z = Q
	goto i
b:
	l = 0
	goto j
e:
	*I(p.Add(a, v(u(e))+4)) = c + 1
	if c == 0 {
		goto p
	}
	goto b
f:
	w = c
	goto g
a:
	return 0
}
func Fn25290(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, g, s, t, h, d, w, x, k, y, e, l, z, A, C i
	var D, E, F, G, H, K, L, n, N, O, f, P, Q, R, o, S i
	var T, U, V, W, X, Y, Z, c i
	var aa, ab, ac, q j
	_, _ = C, aa
	r = m.G0
	b = r - 16
	m.G0 = b
	g = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if s == 0 {
		c = g
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1698, 1))))
	if t != 0 {
		c = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+228))
	if h == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	d = h
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	aa = Fn25291(m, w, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *I(p.Add(a, u(d)))
	if k != 0 {
		d = k
		goto e
	}
	ab = *J(p.Add(a, v(u(b))+8))
	q = ab
f:
	e = 1
	l = *I(p.Add(a, v(u(l0))+184))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, l, q, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+60))
	G = *I(p.Add(a, v(u(l0))+184))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	K = Fn14719(m, E, F, H, -1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		c = e
		goto b
	}
g:
	n = *I(p.Add(a, v(u(l0))+228))
	if n == 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(l0))+60))
	O = *I(p.Add(a, v(u(l0))+56))
	f = n
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	Q = Fn25293(m, P, N-O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto i
	}
j:
	c = 0
b:
	m.G0 = b + 16
	return c
d:
	ac = Fn25292(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		q = ac
		goto f
	}
a:
	return 0
c:
	U = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, v(u(l0))+60))
	W = *I(p.Add(a, v(u(l0))+184))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	Y = Fn14724(m, U, V, X, 8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto g
	}
	c = e
	goto b
h:
	S = Fn25294(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn25751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, k, l, n, o, q, r, s, t, w, x, y, z, c, A i
	var C, D, E, F, e, G, H, J, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, g, Y, Z, aa, ab, ac, f i
	var ad j
	_, _ = x, D
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(d)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 2 {
		f = d
		goto b
	}
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 672, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		f = d
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 668, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 668, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l1))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 616, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	ad = m.T0[N].(func(*base.Module, i) j)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if ad != 0 {
		f = d
		goto b
	}
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 16 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 116, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 16 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 76, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 412, 4)))
	*I(p.Add(a, v(u(g))+412)) = Y + -1
	Z = Fn25752(m, l0, c, e, l2, l3, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return Z
b:
	return f
a:
	return 0
c:
	ab = Fn25753(m, l0, c, e, l1, l2, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = ab
	goto b
}
func Fn26562(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, n, o, f, C, D, q, E, d, h, F, r, s, g, t i
	var e, G, w, H, K, L, N, O, P, k, x, Q, l, R, y i
	var z j
	_ = N
	A = m.G0
	c = A - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if n == o {
		goto c
	}
	f = n
d:
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	q = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(q)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(E+f&255<<(uint(q)%32))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 520, 4)))
	if h == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(d))+432))
	if F != 2 {
		l = h
		goto a
	}
	r = *I(p.Add(a, v(u(d))+176))
	s = *I(p.Add(a, v(u(d))+180))
	if u(s) <= u(r) {
		l = h
		goto a
	}
	g = r
	t = s
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	w = G + -1
	*I(p.Add(a, v(u(e))+92)) = w
	if w != 0 {
		k = t
		goto g
	}
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 1))) = b(H)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	*I(p.Add(a, v(u(c))+24)) = 0
	z = 4294967692
	*J(p.Add(a, v(u(c))+16)) = z
	K = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = z
	N = m.T0[L].(func(*base.Module, i, i, i, i) i)(m, e, c+8, 7, c+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*I(p.Add(a, u(g))) = 0
	P = *I(p.Add(a, v(u(d))+180))
	k = P
g:
	x = g + 8
	if u(x) < u(k) {
		g = x
		t = k
		goto f
	}
	Q = *I(p.Add(a, v(u(d))+520))
	l = Q
a:
	Fn26562(m, l0, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
e:
	y = f + 1
	if y != o {
		f = y
		goto d
	}
c:
	m.G0 = c + 32
	return
b:
	return
}
func Fn27287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, d, e, F, G, H, q, K, L, N, r, O, P, g, h i
	var Q, s, t, R, S, T, V, W, X, Y, w, Z, aa, x, k, ab i
	var ac, ad, ae, y i
	var z, af, ag, ah, f, ai, l, A, aj, ak, al, n, o, C, D j
	_, _, _ = V, W, ab
	E = m.G0
	c = E - 560
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = 0
	d = c + 536
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = base.I32_div_s(e+8, i(9))
	if e < 19 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if G != 0 {
		goto e
	}
	z = 1000000000000000000
f:
	*J(p.Add(a, u(d))) = z
	r = 2
g:
	if r == 0 {
		goto h
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	w = 1
i:
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = 512
	x = c + 16
	k = 0
	ab = Fn52019(m, l0, x, c+556, k, k)
	a = m.M
	ac = *I(p.Add(a, v(u(c))+556))
	*I(p.Add(a, v(u(c))+528)) = ac
	ad = Fn27278(m, aa, 1, x, 2, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = w | ad
j:
	m.G0 = c + 560
	return y
h:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(c+544)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 8)))
	*J(p.Add(a, u(c))) = ak
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+384)), 0, 4)))
	g = c + 532
	al = *J(p.Add(a, u(c)))
	h = Fn65677(m, al, l1, g)
	a = m.M
	if h != 0 {
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	n = *J(p.Add(a, v(u(c))+8))
	s = Q | base.I32_wrap_i64(j(v(n)>>63))
	*B(p.Add(a, v(u(l1))+28)) = b(s)
	if s != 0 {
		goto k
	}
	o = n
l:
	C = 1000
	D = base.I64_div_s(o, C)
	*U(p.Add(a, v(u(l1))+24)) = u(D)
	t = base.I32_wrap_i64(o - D*C)
	R = m.G1
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 1436, 1))))
	if T&1 == 0 {
		goto m
	}
	V = Fn65695(m, l1, t, g)
	a = m.M
n:
	Fn27277(m, P, c+532)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+532))
	if Y == 0 {
		y = h
		goto j
	}
	w = h
	goto i
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 8 < u(e+-10) {
		goto o
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	af = j(*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
	ag = j(*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))))
	f = af*1000000000 + ag
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = f
	if u(H+16) < 17 {
		l = 0
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ai = j(*I(p.Add(a, base.MemoryEA(m, v(u(L+F<<2)), 0, 4))))
	l = ai
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if N != 1 {
		goto q
	}
	A = 0
	*J(p.Add(a, v(u(d))+8)) = A - l
	*J(p.Add(a, u(d))) = A - f
q:
	r = 0
	goto g
e:
	z = -1000000000000000000
	goto f
o:
	if 8 < u(e+-1) {
		f = 0
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ah = j(*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))))
	f = ah
	goto c
b:
	goto n
k:
	o = 0 - n
	goto l
m:
	W = Fn65693(m, l1, t, g)
	a = m.M
	goto b
a:
	return 0
}
func Fn27312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, l, c, C, e, D, f, E, F, d, n, o, g, q, r i
	var s, G, t, H, w i
	var x, h, K, L, y, N, O, k, z, A j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4)))
	l = -8
	c = (B + 12) & l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 368, 4))) = c
	C = *I(p.Add(a, v(u(b))+16))
	e = *I(p.Add(a, v(u(b))+12))
	D = *I(p.Add(a, v(u(b))+356))
	f = (D + c*3 + 7) & l
	if u(C-e) < u(f) {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = e + f
	d = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = d
	if d == 0 {
		goto d
	}
	n = d + c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = n
	o = n + c
	*I(p.Add(a, v(u(b))+128)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 240, 4))) = o + c
	g = *I(p.Add(a, v(u(b))+356))
	if g == 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(l1))+236)) = q
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, q, i(255), g)
a:
	x = -1
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1368, 8)))
	if h == x {
		k = x
		goto e
	}
	r = 0
	s = *I(p.Add(a, v(u(b))+320))
	if s == r {
		t = r
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	t = G
f:
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17706016, 4)))
	if t != H {
		y = h
		goto g
	}
	K = *J(p.Add(a, v(u(l0))+1360))
	if v(K) < v(h) {
		goto h
	}
	w = 1368
i:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8)))
	y = L
g:
	N = j(*U(p.Add(a, v(u(b))+304)))
	O = base.I64_div_u_s(y, N)
	k = O
e:
	z = 1
	if v(z) < v(k) {
		goto j
	}
	A = z
k:
	*J(p.Add(a, v(u(b))+288)) = A
d:
	return base.B2i32(d == 0)
b:
	E = Fn52150(m, b+8, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto c
	}
	return 0
h:
	w = 1360
	goto i
j:
	A = k
	goto k
}
func Fn27504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, h, k, l, d, n, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var K, L, N, O, P j
	b = m.G0
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto b
	}
	K = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = K
	c = 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = g
c:
	d = l0 + 12
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if n < 0 {
		goto d
	}
	L = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = L
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = o
e:
	e = l0 + 24
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if t < 0 {
		goto f
	}
	N = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = w
	return l0
b:
	h = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, h, k)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
g:
	return 0
h:
	return l0
a:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < F {
		goto i
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto g
d:
	q = *I(p.Add(a, u(l2)))
	r = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	x = *I(p.Add(a, u(l3)))
	y = *I(p.Add(a, v(u(l3))+4))
	Fn7948(m, e, x, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < B {
		goto j
	}
	C = *I(p.Add(a, v(u(l0))+12))
	D = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn28107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, c, l, n, s, t, w, x, d, y, g, h, z, A, C i
	var D, o, E, e, F, G, k, H, q, J i
	var K j
	_ = w
	f = 0
	r = m.G0
	c = r - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	l = 766
	*I(p.Add(a, v(u(c))+24)) = l
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+12)) = c + 32
	n = c + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, l1, n, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+16))
	if d == 0 {
		k = f
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = d&-8 + 8
	if u(y-g) < u(h) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = g + h
	e = g
d:
	if e == 0 {
		k = f
		goto b
	}
	if d == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(c))+12))
	base.MemoryCopy(m, e, F, d)
e:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 1))) = b(G)
	k = e
b:
	H = i(*B(p.Add(a, v(u(c))+28)))
	if H != 1 {
		goto f
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	J = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, J)
	a = m.M
f:
	m.G0 = c + 800
	return k
a:
	C = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if D != 1 {
		goto g
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	E = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, E)
	a = m.M
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
c:
	z = Fn52150(m, l0, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
	goto d
}
func Fn28176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, f, t, w, x, g, y, z, A, h, d, k, l, C, D, E i
	var n, F, G, o, H, K, L, N, O, P, Q, q, R, S, T i
	var U, e, c, r j
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(s)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1022, 1))))
	if t&3 != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 1))))
	if w&16 != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l2))+96))
	if x == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(f))+932))
	if g == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y != 0 {
		goto b
	}
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4)))
	if z != 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+100))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 8))) = -1
f:
	h = l0 + 612
	if l4 == 0 {
		goto g
	}
	d = 0
h:
	k = l3 + d<<2
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 188, 4)))
	U = m.T0[D].(func(*base.Module, i) j)(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = U & 2305843009213693951
	if e == 0 {
		goto c
	}
	n = *I(p.Add(a, u(k)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 280, 4)))
	o = m.T0[G].(func(*base.Module, i) i)(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 1 {
		goto c
	}
	c = 1
i:
	if c&e == 0 {
		goto j
	}
	P = Fn28177(m, l1, h, l2, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto d
	}
j:
	r = c << 1
	if v(r) <= v(e) {
		c = r
		goto i
	}
c:
	q = d + 1
	if q != l4 {
		d = q
		goto h
	}
g:
	R = Fn28177(m, l1, h, l2, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	T = 1
	*B(p.Add(a, u(l5))) = b(T)
b:
	return 0
d:
	return 1
a:
	return 0
}
func Fn28549(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, d, k, l, n, e, o, q, r, s, t, w, x, y, g i
	var z, f i
	var A j
	_ = t
	h = m.G0
	c = h - 48
	m.G0 = c
	d = Fn9012(m, 2056)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 2048, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	base.MemoryFill(m, d, i(0), i(2055))
	*I(p.Add(a, v(u(c))+40)) = 10834456
	*I(p.Add(a, v(u(c))+36)) = 15962
	*I(p.Add(a, v(u(c))+28)) = c + 44
	l = Fn28545(m, c+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+44))
	if l != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o != 0 {
		goto e
	}
f:
	Fn9018(m, e, 2056)
	a = m.M
g:
	f = 1
c:
	m.G0 = c + 48
	return f
h:
	g = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	z = q ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2054, 1))) = b(z)
	f = 0
	goto c
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto h
a:
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	if s == 0 {
		goto k
	}
	m.ExcPending = 1
	goto b
e:
	*I(p.Add(a, v(u(c))+24)) = 10834592
	*I(p.Add(a, v(u(c))+20)) = 15963
	*I(p.Add(a, v(u(c))+12)) = c + 44
	q = Fn28545(m, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto j
d:
	if e != 0 {
		goto f
	}
	goto g
k:
	m.G0 = c
	t = Fn9042(m, i(A))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 1
	goto c
i:
	return 0
}
func Fn28617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var o, b, e, c, f, g, q, h, k, l, r, s, t, w, n, x i
	var y, z, A i
	var d j
	_ = s
	o = m.G0
	b = o - 480
	m.G0 = b
	base.MemoryFill(m, b+32, i(0), i(448))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if e == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = d
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l5
	*I(p.Add(a, v(u(b))+8)) = l1
	*I(p.Add(a, v(u(b))+20)) = l4
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+4)) = l0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if f != 0 {
		h = f
		goto c
	}
	g = Fn52206(m, 108, 48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+844)) = g
	h = g
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l6
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	if k != 0 {
		goto d
	}
	l = l3
e:
	*I(p.Add(a, v(u(b))+16)) = l
	if l7&16 == 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 9720776, 4)))
	s = Fn9405(m, 9328722, 81, 1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
f:
	w = *I(p.Add(a, v(u(l0))+740))
	n = w | l7
	*I(p.Add(a, v(u(l0))+740)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 468, 4))) = 8103
	*I(p.Add(a, v(u(b))+32)) = n
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = b + 480
		return z
	}
b:
	return 0
d:
	l = k
	goto e
}
func Fn28736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, f, x, y, z, l, A, C, D, g, n, j, o, E, F i
	var G, J, K, L, q, k, r, d, s, t, N, O, P, Q, R, S i
	var e i
	_ = C
	w = m.G0
	c = w - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if f != 0 {
		goto c
	}
	e = 0
b:
	m.G0 = c + 16
	return e
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 320, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 328, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, l, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	if u(l2) < 16777215 {
		r = l1
		d = l2
		goto e
	}
	g = l1
	n = l2
f:
	j = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = o + j
	E = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(E)
	F = 65535
	*H(p.Add(a, v(u(c))+12)) = h(F)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(o)
	G = Fn28737(m, l0, c+12, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		e = j
		goto b
	}
	K = Fn28737(m, l0, g, 16777215)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = j
		goto b
	}
	q = g + 16777215
	k = n + -16777215
	if 16777214 < u(k) {
		g = q
		n = k
		goto f
	}
	r = q
	d = k
e:
	s = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = t + s
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(t)
	*B(p.Add(a, v(u(c))+12)) = b(d)
	N = i(u(d) >> 16)
	*B(p.Add(a, v(u(c))+14)) = b(N)
	O = i(u(d) >> 8)
	*B(p.Add(a, v(u(c))+13)) = b(O)
	P = Fn28737(m, l0, c+12, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = s
		goto b
	}
	R = Fn28737(m, l0, r, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		e = R
		goto b
	}
a:
	return 0
}
func Fn28737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, y, z, n, A, o, h, b, C, q, D, E, F, G, H, f i
	var c, r, j, s, J, K, t, w, k, g, d, L, N, O, x, e i
	var P, Q i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 78, 1))))
	if l != 1 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+40))
	if u(y) < 16777216 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, v(u(l0))+12))
	h = n
	b = z - n + 16777215
g:
	if u(l2) <= u(b) {
		x = l1
		e = l2
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+4))
	if h == C {
		f = l1
		c = l2
		r = l
		goto h
	}
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, h, l1, b)
i:
	q = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+12))
	E = Fn28734(m, l0, q, b-q+D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = G
	H = i(*B(p.Add(a, v(u(l0))+78)))
	f = l1 + b
	c = l2 - b
	r = H
h:
	if r&1 == 0 {
		g = f
		d = c
		goto e
	}
	if u(c) < 16777216 {
		g = f
		d = c
		goto e
	}
	j = f
	s = c
j:
	J = Fn28734(m, l0, j, 16777215)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto d
	}
	t = 16777215
	w = j + t
	k = s + -16777215
	if u(t) < u(k) {
		j = w
		s = k
		goto j
	}
	g = w
	d = k
e:
	L = *I(p.Add(a, v(u(l0))+40))
	if u(d) <= u(L) {
		x = g
		e = d
		goto c
	}
	N = Fn28734(m, l0, g, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
b:
	A = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, v(u(l0))+12))
	h = o
	b = A - o
	goto g
d:
	return 1
c:
	if e == 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+12))
	base.MemoryCopy(m, P, x, e)
f:
	Q = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Q + e
	return 0
a:
	return 0
}
func Fn29531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn29601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, w, c, g, e, k, x, l, n, o, q, y, r, z, s, A i
	var f, t, C, E, F, G, H, K, L, N, O, P, Q, R j
	var S, T d
	h = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	g = h
a:
	e = l0 + g
	k = 56
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 8))) = f
	t = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = f
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 1))) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = t
	l = g + k
	if l != 112 {
		g = l
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = S
	*I(p.Add(a, u(l0))) = 1
	T = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = T
	o = l0 + 64
	q = l0 + 40
	if l3 == 0 {
		goto b
	}
	Fn29602(m, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	r = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = C
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = K
d:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(A)
	m.G0 = c + 32
	return
b:
	Fn29602(m, c+8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		s = 16
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = L
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = N
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = O
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = P
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = Q
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = R
		goto d
	}
c:
	return
}
func Fn29945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aE, h, L, N, O, P, w, c, Q, R, r, S, aF, k, aG, aH i
	var T, aI, aJ, U, aK, V, aL, W, aM, aN, X, aO, x, Y, Z, aa i
	var f, ab, ac, aP, l, aQ, aR, ad, aS, aT, ae, aU, af, aV, ag, aW i
	var aX, ah, aY, y, z, A, n, C, E, F, aZ, ai, a0, aj, ak, G i
	var e, al, am, s, an, a1, o, a2, a3, ao, a4, a5, ap, a6, aq, a7 i
	var ar, a8, a9, as, ba, H, at, au, av, g, aw, ax, t, ay, bb, q i
	var bc, bd, az, be, bf, aA, bg, aB, bh, aC, bi, bj, aD, bk, K, bl i
	var bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC d
	var bD j
	aE = m.G0
	h = aE - 16
	m.G0 = h
	if l2 < 2 {
		goto a
	}
	L = i(u(l2+-2) >> 1)
	N = l3 - l0
	if L < N>>3 {
		goto a
	}
	O = 2
	P = N >> (uint(O) % 32)
	w = P | 1
	c = l0 + w<<3
	Q = P + O
	if l2 <= Q {
		f = c
		ab = w
		goto f
	}
	R = 8
	r = c + R
	S = 0
	aF = m.G0
	k = aF - 16
	m.G0 = k
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if aH != 0 {
		goto g
	}
	T = R
h:
	bn = *D(p.Add(a, base.MemoryEA(m, v(u(aG+T)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bn
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if aJ != 0 {
		goto i
	}
	U = 8
j:
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(aI+U)), 0, 8)))
	*D(p.Add(a, u(k))) = bo
	aK = Fn29370(m, k+8, k)
	a = m.M
	V = i(*B(p.Add(a, v(u(r))+4)))
	if aK != 0 {
		goto k
	}
	aL = *I(p.Add(a, u(r)))
	if V&1 != 0 {
		goto l
	}
	W = 8
m:
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(aL+W)), 0, 8)))
	aM = *I(p.Add(a, u(c)))
	aN = i(*B(p.Add(a, v(u(c))+4)))
	if aN != 0 {
		goto n
	}
	X = 8
o:
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(aM+X)), 0, 8)))
	x = base.F64_lt(bp, bq)
b:
	m.G0 = k + 16
	Y = x & 1
	if Y != 0 {
		goto p
	}
	Z = c
q:
	if Y != 0 {
		goto r
	}
	aa = w
s:
	f = Z
	ab = aa
f:
	ac = 0
	aP = m.G0
	l = aP - 16
	m.G0 = l
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if aR != 0 {
		goto t
	}
	ad = 8
u:
	br = *D(p.Add(a, base.MemoryEA(m, v(u(aQ+ad)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = br
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if aT != 0 {
		goto v
	}
	ae = 8
w:
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(aS+ae)), 0, 8)))
	*D(p.Add(a, u(l))) = bs
	aU = Fn29370(m, l+8, l)
	a = m.M
	af = i(*B(p.Add(a, v(u(l3))+4)))
	if aU != 0 {
		goto x
	}
	aV = *I(p.Add(a, u(l3)))
	if af&1 != 0 {
		goto y
	}
	ag = 8
z:
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(aV+ag)), 0, 8)))
	aW = *I(p.Add(a, u(f)))
	aX = i(*B(p.Add(a, v(u(f))+4)))
	if aX != 0 {
		goto A
	}
	ah = 8
B:
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(aW+ah)), 0, 8)))
	y = base.F64_lt(bt, bu)
c:
	m.G0 = l + 16
	if y&1 != 0 {
		goto a
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bD
	A = l3
	C = f
	F = ab
	z = A
	n = C
	E = F
C:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aZ
	ai = 4
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+ai)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+ai)), 0, 1))) = b(a0)
	if L < E {
		goto D
	}
	aj = 1
	ak = E << (uint(aj) % 32)
	G = ak | aj
	e = l0 + G<<3
	al = ak + 2
	if l2 <= al {
		g = e
		aw = G
		goto E
	}
	am = 8
	s = e + am
	an = 0
	a1 = m.G0
	o = a1 - 16
	m.G0 = o
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 1))))
	if a3 != 0 {
		goto F
	}
	ao = am
G:
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(a2+ao)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bv
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if a5 != 0 {
		goto H
	}
	ap = 8
I:
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(a4+ap)), 0, 8)))
	*D(p.Add(a, u(o))) = bw
	a6 = Fn29370(m, o+8, o)
	a = m.M
	aq = i(*B(p.Add(a, v(u(s))+4)))
	if a6 != 0 {
		goto J
	}
	a7 = *I(p.Add(a, u(s)))
	if aq&1 != 0 {
		goto K
	}
	ar = 8
L:
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(a7+ar)), 0, 8)))
	a8 = *I(p.Add(a, u(e)))
	a9 = i(*B(p.Add(a, v(u(e))+4)))
	if a9 != 0 {
		goto M
	}
	as = 8
N:
	by = *D(p.Add(a, base.MemoryEA(m, v(u(a8+as)), 0, 8)))
	H = base.F64_lt(bx, by)
d:
	m.G0 = o + 16
	at = H & 1
	if at != 0 {
		goto O
	}
	au = e
P:
	if at != 0 {
		goto Q
	}
	av = G
R:
	g = au
	aw = av
E:
	ax = 8
	t = h + ax
	ay = 0
	bb = m.G0
	q = bb - 16
	m.G0 = q
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))))
	if bd != 0 {
		goto S
	}
	az = ax
T:
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(bc+az)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = bz
	be = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	if bf != 0 {
		goto U
	}
	aA = 8
V:
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(be+aA)), 0, 8)))
	*D(p.Add(a, u(q))) = bA
	bg = Fn29370(m, q+8, q)
	a = m.M
	aB = i(*B(p.Add(a, v(u(t))+4)))
	if bg != 0 {
		goto W
	}
	bh = *I(p.Add(a, u(t)))
	if aB&1 != 0 {
		goto X
	}
	aC = 8
Y:
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(bh+aC)), 0, 8)))
	bi = *I(p.Add(a, u(g)))
	bj = i(*B(p.Add(a, v(u(g))+4)))
	if bj != 0 {
		goto Z
	}
	aD = 8
aa:
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(bi+aD)), 0, 8)))
	K = base.F64_lt(bB, bC)
e:
	m.G0 = q + 16
	if K&1 == 0 {
		A = n
		C = g
		F = aw
		z = A
		n = C
		E = F
		goto C
	}
D:
	bl = *I(p.Add(a, v(u(h))+8))
	*I(p.Add(a, u(n))) = bl
	bm = i(*B(p.Add(a, v(u(h))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 1))) = b(bm)
a:
	m.G0 = h + 16
	return
g:
	T = S
	goto h
i:
	U = 0
	goto j
k:
	if V&1 == 0 {
		x = S
		goto b
	}
	aO = i(*B(p.Add(a, v(u(c))+4)))
	x = aO ^ 1
	goto b
l:
	W = 0
	goto m
n:
	X = 0
	goto o
p:
	Z = r
	goto q
r:
	aa = Q
	goto s
t:
	ad = ac
	goto u
v:
	ae = 0
	goto w
x:
	if af&1 == 0 {
		y = ac
		goto c
	}
	aY = i(*B(p.Add(a, v(u(f))+4)))
	y = aY ^ 1
	goto c
y:
	ag = 0
	goto z
A:
	ah = 0
	goto B
F:
	ao = an
	goto G
H:
	ap = 0
	goto I
J:
	if aq&1 == 0 {
		H = an
		goto d
	}
	ba = i(*B(p.Add(a, v(u(e))+4)))
	H = ba ^ 1
	goto d
K:
	ar = 0
	goto L
M:
	as = 0
	goto N
O:
	au = s
	goto P
Q:
	av = al
	goto R
S:
	az = ay
	goto T
U:
	aA = 0
	goto V
W:
	if aB&1 == 0 {
		K = ay
		goto e
	}
	bk = i(*B(p.Add(a, v(u(g))+4)))
	K = bk ^ 1
	goto e
X:
	aC = 0
	goto Y
Z:
	aD = 0
	goto aa
}
func Fn30014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn30051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var r, b, k, s, t, f, l, w, x, g, y, n, h, z, A, o i
	var j, B, c, e i
	var C, E, F, G, H, I, K, L, N, O, P, Q, R, S, q, T d
	r = m.G0
	b = r - 32
	m.G0 = b
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8))) = E
	k = 8
	F = Fn29860(m, l5+k, l4+k)
	a = m.M
	if base.F64_le(base.F64_abs(F), d(1.5707963267948966)) != 0 {
		goto e
	}
	G = *D(p.Add(a, u(l8)))
	*D(p.Add(a, u(l8))) = base.F64_neg(G)
e:
	H = *D(p.Add(a, u(l8)))
	if base.F64_le(base.F64_abs(H), d(1e-08)) != 0 {
		goto f
	}
	f = 0
b:
	if f == 0 {
		goto g
	}
	*J(p.Add(a, u(l8))) = 0
	e = 1
a:
	m.G0 = b + 32
	return e
g:
	I = *D(p.Add(a, u(l7)))
	K = *D(p.Add(a, u(l8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_sub(I, K)
	l = b + 8
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_le(base.F64_abs(L), d(1e-08)) != 0 {
		goto h
	}
	g = 0
c:
	if g == 0 {
		goto i
	}
	N = *D(p.Add(a, u(l7)))
	*D(p.Add(a, u(l8))) = N
	e = 1
	goto a
f:
	s = Fn29370(m, l8, 10841008)
	a = m.M
	if s != 0 {
		f = 1
		goto b
	}
	t = Fn29296(m, l0, l2)
	a = m.M
	f = t
	goto b
i:
	if l9 == 0 {
		goto d
	}
	y = m.G0
	n = 16
	h = y - n
	m.G0 = h
	z = Fn29441(m, l6, 10841000, h+15)
	a = m.M
	m.G0 = h + n
	if z == 0 {
		goto j
	}
	*J(p.Add(a, u(l8))) = 0
	e = 1
	goto a
h:
	w = Fn29370(m, l, 10841008)
	a = m.M
	if w != 0 {
		g = 1
		goto c
	}
	x = Fn29296(m, l1, l2)
	a = m.M
	g = x
	goto c
d:
	c = b + 8
	R = *D(p.Add(a, u(l8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
	S = *D(p.Add(a, u(l7)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	Fn29578(m, c)
	a = m.M
	q = *D(p.Add(a, u(c)))
	T = *D(p.Add(a, v(u(c))+8))
	e = base.F64_ge(q, d(0)) & base.F64_le(q, T)
	goto a
j:
	O = *D(p.Add(a, u(l7)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(O, P)
	A = m.G0
	o = 16
	j = A - o
	m.G0 = j
	B = Fn29441(m, b+8, 10841000, j+15)
	a = m.M
	m.G0 = j + o
	if B == 0 {
		goto d
	}
	Q = *D(p.Add(a, u(l7)))
	*D(p.Add(a, u(l8))) = Q
	e = 1
	goto a
}
func Fn30070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, w, c, g, e, k, x, l, n, o, q, y, r, z, s, A i
	var f, t, C, E, F, G, H, K, L, N, O, P, Q, R j
	var S, T d
	h = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	g = h
a:
	e = l0 + g
	k = 56
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 8))) = f
	t = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = f
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 1))) = b(x)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = t
	l = g + k
	if l != 112 {
		g = l
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = S
	*I(p.Add(a, u(l0))) = 1
	T = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = T
	o = l0 + 64
	q = l0 + 40
	if l3 == 0 {
		goto b
	}
	Fn29602(m, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	r = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = C
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = K
d:
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 1))) = b(A)
	m.G0 = c + 32
	return
b:
	Fn29602(m, c+8)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		s = 16
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = L
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = N
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = O
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = P
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = Q
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = R
		goto d
	}
c:
	return
}
func Fn30629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 128
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 8))) = r
	*I(p.Add(a, v(u(b))+92)) = l7
	*I(p.Add(a, v(u(b))+88)) = l4
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, v(u(b))+80)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l8
	*I(p.Add(a, v(u(b))+120)) = l3
	*I(p.Add(a, v(u(b))+96)) = b + 100
	*I(p.Add(a, v(u(b))+108)) = b + 112
	Fn32408(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31068(m, c+8, l4)
	a = m.M
	Fn31069(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn32510(m, b+108)
	a = m.M
	L = Fn32511(m, b+96)
	a = m.M
	m.G0 = b + 128
	return
a:
	E = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn32510(m, b+108)
	a = m.M
	G = Fn32511(m, b+96)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+76)) = l8
	*I(p.Add(a, v(u(b))+72)) = l3
	*I(p.Add(a, v(u(b))+68)) = l2
	*I(p.Add(a, v(u(b))+64)) = l7
	*I(p.Add(a, v(u(b))+60)) = l6
	*I(p.Add(a, v(u(b))+56)) = l4
	*I(p.Add(a, v(u(b))+52)) = l1
	*I(p.Add(a, v(u(b))+48)) = l0
	*I(p.Add(a, v(u(b))+44)) = l8
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l7
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = l0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+16)) = B
	C = 257
	*H(p.Add(a, v(u(b))+14)) = h(C)
	Fn32410(m, b+20, l5, b+16, b+14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 128
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 8))) = r
	*I(p.Add(a, v(u(b))+92)) = l7
	*I(p.Add(a, v(u(b))+88)) = l4
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, v(u(b))+80)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l8
	*I(p.Add(a, v(u(b))+120)) = l3
	*I(p.Add(a, v(u(b))+96)) = b + 100
	*I(p.Add(a, v(u(b))+108)) = b + 112
	Fn32597(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31068(m, c+8, l4)
	a = m.M
	Fn31069(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn32656(m, b+108)
	a = m.M
	L = Fn32657(m, b+96)
	a = m.M
	m.G0 = b + 128
	return
a:
	E = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn32656(m, b+108)
	a = m.M
	G = Fn32657(m, b+96)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+76)) = l8
	*I(p.Add(a, v(u(b))+72)) = l3
	*I(p.Add(a, v(u(b))+68)) = l2
	*I(p.Add(a, v(u(b))+64)) = l7
	*I(p.Add(a, v(u(b))+60)) = l6
	*I(p.Add(a, v(u(b))+56)) = l4
	*I(p.Add(a, v(u(b))+52)) = l1
	*I(p.Add(a, v(u(b))+48)) = l0
	*I(p.Add(a, v(u(b))+44)) = l8
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l7
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = l0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+16)) = B
	C = 257
	*H(p.Add(a, v(u(b))+14)) = h(C)
	Fn32599(m, b+20, l5, b+16, b+14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 128
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 8))) = r
	*I(p.Add(a, v(u(b))+92)) = l7
	*I(p.Add(a, v(u(b))+88)) = l4
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, v(u(b))+80)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l8
	*I(p.Add(a, v(u(b))+120)) = l3
	*I(p.Add(a, v(u(b))+96)) = b + 100
	*I(p.Add(a, v(u(b))+108)) = b + 112
	Fn31079(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31068(m, c+8, l4)
	a = m.M
	Fn31069(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn31564(m, b+108)
	a = m.M
	L = Fn31565(m, b+96)
	a = m.M
	m.G0 = b + 128
	return
a:
	E = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn31564(m, b+108)
	a = m.M
	G = Fn31565(m, b+96)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+76)) = l8
	*I(p.Add(a, v(u(b))+72)) = l3
	*I(p.Add(a, v(u(b))+68)) = l2
	*I(p.Add(a, v(u(b))+64)) = l7
	*I(p.Add(a, v(u(b))+60)) = l6
	*I(p.Add(a, v(u(b))+56)) = l4
	*I(p.Add(a, v(u(b))+52)) = l1
	*I(p.Add(a, v(u(b))+48)) = l0
	*I(p.Add(a, v(u(b))+44)) = l8
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l7
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = l0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+16)) = B
	C = 257
	*H(p.Add(a, v(u(b))+14)) = h(C)
	Fn31081(m, b+20, l5, b+16, b+14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var s, b, t, w, c, x, y, z, g, e, d, k, f, l, n, A i
	var o, q, B, C, D, E, F, G, K, L i
	var r, N j
	_, _, _, _ = F, G, K, L
	s = m.G0
	b = s - 128
	m.G0 = b
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 8))) = r
	*I(p.Add(a, v(u(b))+92)) = l7
	*I(p.Add(a, v(u(b))+88)) = l4
	*I(p.Add(a, v(u(b))+84)) = l1
	*I(p.Add(a, v(u(b))+80)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l8
	*I(p.Add(a, v(u(b))+120)) = l3
	*I(p.Add(a, v(u(b))+96)) = b + 100
	*I(p.Add(a, v(u(b))+108)) = b + 112
	Fn31934(m, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = m.G0
	c = w - 16
	m.G0 = c
	Fn31068(m, c+8, l4)
	a = m.M
	Fn31069(m, c, l4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	g = y
	e = x
c:
	d = g
	k = g + -3968
d:
	if d == z {
		goto b
	}
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+244)), 0, 2))) = h(f)
	*H(p.Add(a, base.MemoryEA(m, v(u(d+140)), 0, 2))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+240)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 4))) = f
	l = 248
	n = d + l
	*I(p.Add(a, v(u(c))+12)) = n
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = k + l
	if A != o {
		d = n
		k = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = q
	g = q
	e = e + 4
	goto c
e:
	K = Fn32019(m, b+108)
	a = m.M
	L = Fn32020(m, b+96)
	a = m.M
	m.G0 = b + 128
	return
a:
	E = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn32019(m, b+108)
	a = m.M
	G = Fn32020(m, b+96)
	a = m.M
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
f:
	*I(p.Add(a, v(u(b))+76)) = l8
	*I(p.Add(a, v(u(b))+72)) = l3
	*I(p.Add(a, v(u(b))+68)) = l2
	*I(p.Add(a, v(u(b))+64)) = l7
	*I(p.Add(a, v(u(b))+60)) = l6
	*I(p.Add(a, v(u(b))+56)) = l4
	*I(p.Add(a, v(u(b))+52)) = l1
	*I(p.Add(a, v(u(b))+48)) = l0
	*I(p.Add(a, v(u(b))+44)) = l8
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l7
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = l0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	*I(p.Add(a, v(u(b))+16)) = B
	C = 257
	*H(p.Add(a, v(u(b))+14)) = h(C)
	Fn31936(m, b+20, l5, b+16, b+14)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
b:
	m.G0 = c + 16
	goto f
	goto b
}
func Fn30734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn31036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn32365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn32393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn32773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn32992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, y, c, l, h, e, n, z, o, q, r, s, A, t, C, w i
	var E i
	var f, g, x, F, G, H, K, L, N, O, P, Q, R, S, T j
	var U, V d
	k = 0
	y = m.G0
	c = y - 32
	m.G0 = c
	f = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = f
	*J(p.Add(a, v(u(l0))+16)) = f
	*I(p.Add(a, u(l0))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = f
	*J(p.Add(a, v(u(l0))+40)) = f
	l = 10841392
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+32)) = l
	h = k
a:
	e = l0 + h
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8))) = g
	x = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = x
	n = 56
	*J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = g
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(z)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8))) = x
	o = h + n
	if o != 112 {
		h = o
		goto a
	}
	*I(p.Add(a, u(l0))) = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*D(p.Add(a, v(u(l0))+16)) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	*D(p.Add(a, v(u(l0))+24)) = V
	r = l0 + 80
	s = l0 + 56
	if l3 == 0 {
		goto b
	}
	Fn29602(m, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	t = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = N
d:
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(E)
	m.G0 = c + 32
	return
b:
	Fn29602(m, c+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		w = 16
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l2+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = O
		P = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = P
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = Q
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = R
		S = *J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = S
		T = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = T
		goto d
	}
c:
	return
}
func Fn33069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn33486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, k, l, n, y, z, o, e, f, c, g, d, h, q, r i
	var s, t, A, B, w i
	var C, D, E, F, G, H j
	x = m.G0
	b = x - 80
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	k = i(u(l3+-2) >> 1)
	l = l0 + k*80
	n = l1 + -80
	y = Fn33469(m, l2, l, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto a
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841392
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = D
	o = b + 24
	base.MemoryCopy(m, o, l1+-56, i(52))
	f = k
	g = l
	h = n
	e = f
	c = g
	d = h
c:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = E
	q = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8))) = F
	r = c + 24
	base.MemoryCopy(m, d+24, r, i(52))
	if e == 0 {
		goto d
	}
	s = i(u(e+-1) >> 1)
	t = l0 + s*80
	A = Fn33469(m, l2, t, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		f = s
		g = t
		h = c
		e = f
		c = g
		d = h
		goto c
	}
d:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = G
	w = 16
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 8))) = H
	base.MemoryCopy(m, r, o, i(52))
a:
	m.G0 = b + 80
	return
b:
	return
}
func Fn34353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn34381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn35158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, c, k, l, n, o, q, e, r, s, t, w, x i
	var y, z, d, A j
	_, _ = l, w
	f = m.G0
	b = f - 96
	m.G0 = b
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = 0
	*J(p.Add(a, v(u(b))+84)) = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = g
c:
	if c != h {
		goto d
	}
	Fn35198(m, b+84, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn35156(m, b+84)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 96
	return
b:
	c = c + 20
	goto c
a:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = Fn35156(m, b+84)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
e:
	return
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == q {
		goto b
	}
	d = 9221120237041090560
	*J(p.Add(a, v(u(b))+48)) = d
	*J(p.Add(a, v(u(b))+40)) = d
	*I(p.Add(a, v(u(b))+24)) = 10841468
	*J(p.Add(a, v(u(b))+72)) = d
	*J(p.Add(a, v(u(b))+64)) = d
	e = 10841392
	*I(p.Add(a, v(u(b))+32)) = e
	*I(p.Add(a, v(u(b))+56)) = e
	Fn35172(m, c, b+24, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35161(m, b+84, b+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn36782(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, c, o, g, q, r, h, s, t, w, k, d, x, y, z, A i
	var C, D, E, F, G, H, K, l, L, N, O, P, Q i
	var f, R, S, e j
	n = m.G0
	c = n - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	h = m.T0[r].(func(*base.Module, i, i) i)(m, g, l0+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	f = 0
	if k != 0 {
		e = f
		goto b
	}
	d = Fn36690(m, c+16, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = A
	Fn52178(m, 3037, 0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	e = f
b:
	m.G0 = c + 64
	return e
c:
	Q = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	e = 0
	goto b
a:
	return 0
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	G = Fn36655(m, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		K = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(K)
		e = f
		goto b
	}
	l = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l
	R = *J(p.Add(a, v(u(d))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = l + base.I32_wrap_i64(j(v(R)>>9))&1073741823
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, d, c+52, c+56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	S = j(*U(p.Add(a, v(u(c))+52)))
	e = S
	goto b
}
func Fn37549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, h, x, c, k, y, e, r, z, s, f, l, A, g i
	var B, C, E, F, G, H, K, n, L, o, q, N, O, t, P, Q d
	var R, S j
	w = m.G0
	b = w - 64
	m.G0 = b
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = B
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(b))+40)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(b))+24)) = H
	h = 16
	x = m.G0
	c = x - h
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b + h
	*I(p.Add(a, v(u(c))+8)) = b + 48
	Fn37553(m, c+8)
	a = m.M
	m.G0 = c + h
	k = 16
	y = m.G0
	e = y - k
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + k
	*I(p.Add(a, v(u(e))+8)) = b + 32
	Fn37553(m, e+8)
	a = m.M
	m.G0 = e + k
	K = *D(p.Add(a, v(u(b))+32))
	n = *D(p.Add(a, v(u(b))+48))
	L = *D(p.Add(a, v(u(b))+40))
	o = *D(p.Add(a, v(u(b))+56))
	q = base.F64_add(base.F64_mul(K, n), base.F64_mul(L, o))
	if base.F64_le(q, d(0)) == 0 {
		t = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
		if base.F64_le(t, q) == 0 {
			*D(p.Add(a, v(u(b))+8)) = base.F64_div(q, t)
			r = 8
			z = m.G0
			s = 16
			f = z - s
			m.G0 = f
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + r
			*I(p.Add(a, v(u(f))+8)) = b + 48
			Fn37554(m, f+r)
			a = m.M
			m.G0 = f + s
			l = 16
			A = m.G0
			g = A - l
			m.G0 = g
			*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 48
			*I(p.Add(a, v(u(g))+8)) = b + l
			Fn37555(m, g+8)
			a = m.M
			m.G0 = g + l
			R = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = R
			S = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = S
		} else {
			P = *D(p.Add(a, v(u(l3))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = P
			Q = *D(p.Add(a, v(u(l3))+16))
			*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = Q
		}
	} else {
		N = *D(p.Add(a, v(u(l2))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = N
		O = *D(p.Add(a, v(u(l2))+16))
		*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = O
	}
	m.G0 = b + 64
	return
}
func Fn38222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, c, w, f, n, o, q, r, d, x, y, g, h, z i
	var s, t, j, k, A, B i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(e) {
		goto c
	}
	base.MemoryCopy(m, e, l1, i(168))
	k = e + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	Fn9770(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn38227(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	c = e - b
	w = base.I32_div_s(c, i(168))
	f = w + 1
	if 25565282 <= u(f) {
		goto e
	}
	n = l - b
	o = base.I32_div_s(n, i(168))
	q = o << 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(o) < 12782640 {
		goto h
	}
	d = 25565281
i:
	if d != 0 {
		goto j
	}
	g = 0
k:
	h = g + c
	base.MemoryCopy(m, h, l1, i(168))
	z = base.I32_div_s(c, i(-168))
	s = h + z*168
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, c)
l:
	t = 168
	*I(p.Add(a, v(u(l0))+8)) = g + d*t
	j = h + t
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		k = j
		goto b
	}
	Fn9018(m, b, n)
	a = m.M
	k = j
	goto b
j:
	if 25565282 <= u(d) {
		goto d
	}
	x = Fn9012(m, d*168)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto k
f:
	r = q
	goto g
h:
	d = r
	goto i
a:
	return
}
func Fn38538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, c, w, f, n, o, q, r, d, x, y, g, h, z i
	var s, t, j, k, A, B i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(e) {
		goto c
	}
	base.MemoryCopy(m, e, l1, i(168))
	k = e + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
d:
	Fn9770(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn38543(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	c = e - b
	w = base.I32_div_s(c, i(168))
	f = w + 1
	if 25565282 <= u(f) {
		goto e
	}
	n = l - b
	o = base.I32_div_s(n, i(168))
	q = o << 1
	if u(f) < u(q) {
		goto f
	}
	r = f
g:
	if u(o) < 12782640 {
		goto h
	}
	d = 25565281
i:
	if d != 0 {
		goto j
	}
	g = 0
k:
	h = g + c
	base.MemoryCopy(m, h, l1, i(168))
	z = base.I32_div_s(c, i(-168))
	s = h + z*168
	if c == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, c)
l:
	t = 168
	*I(p.Add(a, v(u(l0))+8)) = g + d*t
	j = h + t
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		k = j
		goto b
	}
	Fn9018(m, b, n)
	a = m.M
	k = j
	goto b
j:
	if 25565282 <= u(d) {
		goto d
	}
	x = Fn9012(m, d*168)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = x
	goto k
f:
	r = q
	goto g
h:
	d = r
	goto i
a:
	return
}
func Fn39422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, e, s, k, t, f, l, w, x, y, z, A, g, C, D i
	var E, d, F, n, G, H, J, K, o, q, L, N, h, O, P, r i
	var Q i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	e = l1 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn30711(m, l, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		d = g
		goto j
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	d = E
j:
	F = *I(p.Add(a, v(u(l0))+20))
	n = F | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((G+-58)&255) {
		o = d
		q = n
		goto k
	}
	H = 49
	*B(p.Add(a, v(u(d))+1)) = b(H)
	J = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, v(u(l0))+12))
	o = K
	q = J
k:
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 9, 1))) = b(L)
	h = q | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		r = 1
		goto m
	}
	O = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	r = P
m:
	Q = r & 1
	*B(p.Add(a, v(u(l0))+8)) = b(Q)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = t + e
	goto g
i:
	N = *I(p.Add(a, v(u(l0))+20))
	h = N | 2
	goto l
h:
	return
}
func Fn39554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, e, s, k, t, f, l, w, x, y, z, A, g, C, D i
	var E, d, F, n, G, H, J, K, o, q, L, N, h, O, P, r i
	var Q i
	if l1 < l2 {
		goto b
	}
	j = l1
c:
	c = l1
	e = l1 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == w {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+16))
	z = Fn30373(m, l, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	if z < 1 {
		goto i
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		d = g
		goto j
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	d = E
j:
	F = *I(p.Add(a, v(u(l0))+20))
	n = F | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((G+-58)&255) {
		o = d
		q = n
		goto k
	}
	H = 49
	*B(p.Add(a, v(u(d))+1)) = b(H)
	J = *I(p.Add(a, v(u(l0))+20))
	K = *I(p.Add(a, v(u(l0))+12))
	o = K
	q = J
k:
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 9, 1))) = b(L)
	h = q | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		r = 1
		goto m
	}
	O = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 9, 1))))
	r = P
m:
	Q = r & 1
	*B(p.Add(a, v(u(l0))+8)) = b(Q)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l2
	goto c
e:
	return
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = t + e
	goto g
i:
	N = *I(p.Add(a, v(u(l0))+20))
	h = N | 2
	goto l
h:
	return
}
func Fn39669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn39659(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn39660(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn40157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, b, aG, w, ab, aH, aI, x, ac, aJ, aK, y, ad, aL, aM, z i
	var ae, aN, aO, A, af, aP, aQ, B, ag, aR, ah, an, ao, K, C, L i
	var ai, ap, aq, N, E, O i
	var ar, c, as, e, aS, aT, aU, P, Q, aV, aW, aX, aY, n, aZ, R d
	var S, a0, a1, a2, a3, s, f, a4, T, U, a5, a6, a7, a8, o, a9 d
	var V, W, ba, bb, bc, bd, q, be, X, Y, bf, bg, bh, bi, t, bj d
	var Z, aa, bk, bl, bm, bn, r, k, at, au, F, bo, bp, bq, G, br d
	var aj, g, av, aw, ax, bs, bt, bu, ay, bv, bw, bx, by, bz, bA, az d
	var aA, aB, bB, bC, bD, aC, bE, bF, bG, bH, bI, bJ, l, H, bK, bL d
	var bM, I, bN, ak, h d
	var aD, al, aE, am j
	aF = m.G0
	b = aF - 64
	m.G0 = b
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = ar
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(b))+48)) = c
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+40)) = as
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = e
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, v(u(b))+24)) = aS
	aT = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = aT
	aG = m.G0
	w = aG - 16
	m.G0 = w
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto k
	}
	if u(ab) < 1044816030 {
		n = d(1)
		goto c
	}
	aU = Fn11982(m, c, d(0))
	a = m.M
	n = aU
c:
	m.G0 = w + 16
	aI = m.G0
	x = aI - 16
	m.G0 = x
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto l
	}
	if u(ac) < 1045430272 {
		s = e
		goto d
	}
	aZ = Fn11985(m, e, d(0), 0)
	a = m.M
	s = aZ
d:
	m.G0 = x + 16
	f = base.F64_sub(as, ar)
	aK = m.G0
	y = aK - 16
	m.G0 = y
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto m
	}
	if u(ad) < 1044816030 {
		o = d(1)
		goto e
	}
	a4 = Fn11982(m, f, d(0))
	a = m.M
	o = a4
e:
	m.G0 = y + 16
	aM = m.G0
	z = aM - 16
	m.G0 = z
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		goto n
	}
	if u(ae) < 1044816030 {
		q = d(1)
		goto f
	}
	a9 = Fn11982(m, e, d(0))
	a = m.M
	q = a9
f:
	m.G0 = z + 16
	aO = m.G0
	A = aO - 16
	m.G0 = A
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto o
	}
	if u(af) < 1045430272 {
		t = c
		goto g
	}
	be = Fn11985(m, c, d(0), 0)
	a = m.M
	t = be
g:
	m.G0 = A + 16
	aQ = m.G0
	B = aQ - 16
	m.G0 = B
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto p
	}
	if u(ag) < 1045430272 {
		r = f
		goto h
	}
	bj = Fn11985(m, f, d(0), 0)
	a = m.M
	r = bj
h:
	m.G0 = B + 16
	k = base.F64_mul(n, r)
	at = base.F64_mul(n, s)
	au = base.F64_mul(t, q)
	F = base.F64_sub(base.F64_mul(o, at), au)
	if base.F64_eq(F, F)&base.F64_eq(k, k) != 0 {
		goto q
	}
	g = base.F64_add(k, F)
a:
	*J(p.Add(a, v(u(b))+8)) = 0
	av = *D(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	ax = Fn11986(m, aw)
	a = m.M
	bs = Fn11987(m, av)
	a = m.M
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8)))
	ay = base.F64_sub(bt, bu)
	bv = Fn11986(m, ay)
	a = m.M
	bw = Fn11986(m, av)
	a = m.M
	bx = Fn11987(m, aw)
	a = m.M
	by = Fn11987(m, ay)
	a = m.M
	bz = Fn11981(m, base.F64_mul(ax, by), base.F64_sub(base.F64_mul(bw, bx), base.F64_mul(bv, base.F64_mul(bs, ax))))
	a = m.M
	*D(p.Add(a, u(b))) = bz
	bA = *D(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+8)) = 0
	az = *D(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	aB = Fn11986(m, aA)
	a = m.M
	bB = Fn11987(m, az)
	a = m.M
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
	aC = base.F64_sub(bC, bD)
	bE = Fn11986(m, aC)
	a = m.M
	bF = Fn11986(m, az)
	a = m.M
	bG = Fn11987(m, aA)
	a = m.M
	bH = Fn11987(m, aC)
	a = m.M
	bI = Fn11981(m, base.F64_mul(aB, bH), base.F64_sub(base.F64_mul(bF, bG), base.F64_mul(bE, base.F64_mul(bB, aB))))
	a = m.M
	*D(p.Add(a, u(b))) = bI
	bJ = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.F64_sub(bJ, base.F64_add(g, d(-3.141592653589793)))
	l = base.F64_mul(r, q)
	H = base.F64_sub(at, base.F64_mul(au, o))
	if base.F64_eq(H, H)&base.F64_eq(l, l) != 0 {
		goto r
	}
	h = base.F64_add(l, H)
b:
	*D(p.Add(a, u(l0))) = base.F64_sub(bA, h)
	m.G0 = b + 64
	return
k:
	if !(u(ab) < 2146435072) {
		n = base.F64_sub(c, c)
		goto c
	}
	aH = Fn11984(m, c, w)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	Q = *D(p.Add(a, u(w)))
	switch aH & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	aV = Fn11982(m, Q, P)
	a = m.M
	n = aV
	goto c
u:
	aY = Fn11985(m, Q, P, 1)
	a = m.M
	n = aY
	goto c
t:
	aX = Fn11982(m, Q, P)
	a = m.M
	n = base.F64_neg(aX)
	goto c
s:
	aW = Fn11985(m, Q, P, 1)
	a = m.M
	n = base.F64_neg(aW)
	goto c
l:
	if !(u(ac) < 2146435072) {
		s = base.F64_sub(e, e)
		goto d
	}
	aJ = Fn11984(m, e, x)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	S = *D(p.Add(a, u(x)))
	switch aJ & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	a0 = Fn11985(m, S, R, 1)
	a = m.M
	s = a0
	goto d
x:
	a3 = Fn11982(m, S, R)
	a = m.M
	s = base.F64_neg(a3)
	goto d
w:
	a2 = Fn11985(m, S, R, 1)
	a = m.M
	s = base.F64_neg(a2)
	goto d
v:
	a1 = Fn11982(m, S, R)
	a = m.M
	s = a1
	goto d
m:
	if !(u(ad) < 2146435072) {
		o = base.F64_sub(f, f)
		goto e
	}
	aL = Fn11984(m, f, y)
	a = m.M
	T = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	U = *D(p.Add(a, u(y)))
	switch aL & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	a5 = Fn11982(m, U, T)
	a = m.M
	o = a5
	goto e
A:
	a8 = Fn11985(m, U, T, 1)
	a = m.M
	o = a8
	goto e
z:
	a7 = Fn11982(m, U, T)
	a = m.M
	o = base.F64_neg(a7)
	goto e
y:
	a6 = Fn11985(m, U, T, 1)
	a = m.M
	o = base.F64_neg(a6)
	goto e
n:
	if !(u(ae) < 2146435072) {
		q = base.F64_sub(e, e)
		goto f
	}
	aN = Fn11984(m, e, z)
	a = m.M
	V = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	W = *D(p.Add(a, u(z)))
	switch aN & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	ba = Fn11982(m, W, V)
	a = m.M
	q = ba
	goto f
D:
	bd = Fn11985(m, W, V, 1)
	a = m.M
	q = bd
	goto f
C:
	bc = Fn11982(m, W, V)
	a = m.M
	q = base.F64_neg(bc)
	goto f
B:
	bb = Fn11985(m, W, V, 1)
	a = m.M
	q = base.F64_neg(bb)
	goto f
o:
	if !(u(af) < 2146435072) {
		t = base.F64_sub(c, c)
		goto g
	}
	aP = Fn11984(m, c, A)
	a = m.M
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	Y = *D(p.Add(a, u(A)))
	switch aP & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	bf = Fn11985(m, Y, X, 1)
	a = m.M
	t = bf
	goto g
G:
	bi = Fn11982(m, Y, X)
	a = m.M
	t = base.F64_neg(bi)
	goto g
F:
	bh = Fn11985(m, Y, X, 1)
	a = m.M
	t = base.F64_neg(bh)
	goto g
E:
	bg = Fn11982(m, Y, X)
	a = m.M
	t = bg
	goto g
p:
	if !(u(ag) < 2146435072) {
		r = base.F64_sub(f, f)
		goto h
	}
	aR = Fn11984(m, f, B)
	a = m.M
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	aa = *D(p.Add(a, u(B)))
	switch aR & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	bk = Fn11985(m, aa, Z, 1)
	a = m.M
	r = bk
	goto h
J:
	bn = Fn11982(m, aa, Z)
	a = m.M
	r = base.F64_neg(bn)
	goto h
I:
	bm = Fn11985(m, aa, Z, 1)
	a = m.M
	r = base.F64_neg(bm)
	goto h
H:
	bl = Fn11982(m, aa, Z)
	a = m.M
	r = bl
	goto h
q:
	aD = base.I64_reinterpret_f64(F)
	ah = base.I32_wrap_i64(j(v(aD) >> 32))
	an = base.I32_wrap_i64(aD)
	if ah+-1072693248|an == 0 {
		bo = Fn11980(m, k)
		a = m.M
		g = bo
		goto a
	}
	ao = i(u(ah)>>30) & 2
	al = base.I64_reinterpret_f64(k)
	K = ao | base.I32_wrap_i64(j(v(al)>>63))
	C = base.I32_wrap_i64(j(v(al)>>32)) & 2147483647
	if C|base.I32_wrap_i64(al) != 0 {
		goto K
	}
	switch K {
	default:
		aj = k
	case 2:
		goto L
	case 3:
		goto M
	}
i:
	g = aj
	goto a
K:
	L = ah & 2147483647
	if L|an != 0 {
		goto N
	}
	g = base.F64_copysign(d(1.5707963267948966), k)
	goto a
M:
	g = d(-3.141592653589793)
	goto a
L:
	g = d(3.141592653589793)
	goto a
N:
	if L != 2146435072 {
		goto O
	}
	if C == 2146435072 {
		bp = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826144, 8)))
		g = bp
		goto a
	}
	br = *D(p.Add(a, base.MemoryEA(m, v(u(K<<3)), 9826176, 8)))
	aj = br
	goto i
O:
	if C == 2146435072 {
		goto P
	}
	if u(C) <= u(L+67108864) {
		goto Q
	}
P:
	g = base.F64_copysign(d(1.5707963267948966), k)
	goto a
Q:
	if ao == 0 {
		goto R
	}
	if u(C+67108864) < u(L) {
		G = d(0)
		goto S
	}
R:
	bq = Fn11980(m, base.F64_abs(base.F64_div(k, F)))
	a = m.M
	G = bq
S:
	switch K {
	default:
		aj = G
		goto i
	case 1:
		goto T
	case 2:
		goto U
	case 3:
	}
	g = base.F64_add(base.F64_add(G, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
U:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(G, d(-1.2246467991473532e-16)))
	goto a
T:
	g = base.F64_neg(G)
	goto a
r:
	aE = base.I64_reinterpret_f64(H)
	ai = base.I32_wrap_i64(j(v(aE) >> 32))
	ap = base.I32_wrap_i64(aE)
	if ai+-1072693248|ap == 0 {
		bK = Fn11980(m, l)
		a = m.M
		h = bK
		goto b
	}
	aq = i(u(ai)>>30) & 2
	am = base.I64_reinterpret_f64(l)
	N = aq | base.I32_wrap_i64(j(v(am)>>63))
	E = base.I32_wrap_i64(j(v(am)>>32)) & 2147483647
	if E|base.I32_wrap_i64(am) != 0 {
		goto V
	}
	switch N {
	default:
		ak = l
	case 2:
		goto W
	case 3:
		goto X
	}
j:
	h = ak
	goto b
V:
	O = ai & 2147483647
	if O|ap != 0 {
		goto Y
	}
	h = base.F64_copysign(d(1.5707963267948966), l)
	goto b
X:
	h = d(-3.141592653589793)
	goto b
W:
	h = d(3.141592653589793)
	goto b
Y:
	if O != 2146435072 {
		goto Z
	}
	if E == 2146435072 {
		bL = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826144, 8)))
		h = bL
		goto b
	}
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(N<<3)), 9826176, 8)))
	ak = bN
	goto j
Z:
	if E == 2146435072 {
		goto aa
	}
	if u(E) <= u(O+67108864) {
		goto ab
	}
aa:
	h = base.F64_copysign(d(1.5707963267948966), l)
	goto b
ab:
	if aq == 0 {
		goto ac
	}
	if u(E+67108864) < u(O) {
		I = d(0)
		goto ad
	}
ac:
	bM = Fn11980(m, base.F64_abs(base.F64_div(l, H)))
	a = m.M
	I = bM
ad:
	switch N {
	default:
		ak = I
		goto j
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
	}
	h = base.F64_add(base.F64_add(I, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
af:
	h = base.F64_sub(d(3.141592653589793), base.F64_add(I, d(-1.2246467991473532e-16)))
	goto b
ae:
	h = base.F64_neg(I)
	goto b
}
func Fn40768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var r, b, k, s, t, f, l, w, x, g, y, n, h, z, A, o i
	var j, B, c, e i
	var C, E, F, G, H, I, K, L, N, O, P, Q, R, S, q, T d
	r = m.G0
	b = r - 32
	m.G0 = b
	C = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = C
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8))) = E
	k = 8
	F = Fn29860(m, l4+k, l3+k)
	a = m.M
	if base.F64_le(base.F64_abs(F), d(1.5707963267948966)) != 0 {
		goto e
	}
	G = *D(p.Add(a, u(l7)))
	*D(p.Add(a, u(l7))) = base.F64_neg(G)
e:
	H = *D(p.Add(a, u(l7)))
	if base.F64_le(base.F64_abs(H), d(1e-08)) != 0 {
		goto f
	}
	f = 0
b:
	if f == 0 {
		goto g
	}
	*J(p.Add(a, u(l7))) = 0
	e = 1
a:
	m.G0 = b + 32
	return e
g:
	I = *D(p.Add(a, u(l6)))
	K = *D(p.Add(a, u(l7)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_sub(I, K)
	l = b + 8
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_le(base.F64_abs(L), d(1e-08)) != 0 {
		goto h
	}
	g = 0
c:
	if g == 0 {
		goto i
	}
	N = *D(p.Add(a, u(l6)))
	*D(p.Add(a, u(l7))) = N
	e = 1
	goto a
f:
	s = Fn29370(m, l7, 10890984)
	a = m.M
	if s != 0 {
		f = 1
		goto b
	}
	t = Fn29296(m, l0, l2)
	a = m.M
	f = t
	goto b
i:
	if l8 == 0 {
		goto d
	}
	y = m.G0
	n = 16
	h = y - n
	m.G0 = h
	z = Fn29441(m, l5, 10890976, h+15)
	a = m.M
	m.G0 = h + n
	if z == 0 {
		goto j
	}
	*J(p.Add(a, u(l7))) = 0
	e = 1
	goto a
h:
	w = Fn29370(m, l, 10890984)
	a = m.M
	if w != 0 {
		g = 1
		goto c
	}
	x = Fn29296(m, l1, l2)
	a = m.M
	g = x
	goto c
d:
	c = b + 8
	R = *D(p.Add(a, u(l7)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = R
	S = *D(p.Add(a, u(l6)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = S
	Fn29578(m, c)
	a = m.M
	q = *D(p.Add(a, u(c)))
	T = *D(p.Add(a, v(u(c))+8))
	e = base.F64_ge(q, d(0)) & base.F64_le(q, T)
	goto a
j:
	O = *D(p.Add(a, u(l6)))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*D(p.Add(a, v(u(b))+8)) = base.F64_sub(O, P)
	A = m.G0
	o = 16
	j = A - o
	m.G0 = j
	B = Fn29441(m, b+8, 10890976, j+15)
	a = m.M
	m.G0 = j + o
	if B == 0 {
		goto d
	}
	Q = *D(p.Add(a, u(l6)))
	*D(p.Add(a, u(l7))) = Q
	e = 1
	goto a
}
func Fn41192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, Z, w, aa, ab, ac, ad, ae i
	var af, x i
	_, _, _, _ = Y, aa, ac, ae
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if y != l3 {
		goto i
	}
	f = 0
	z = Fn29551(m, l1)
	a = m.M
	if z != 0 {
		b = f
		goto a
	}
	d = l1 + 8
	A = Fn29550(m, d)
	a = m.M
	if A != 0 {
		b = f
		goto a
	}
	B = Fn29552(m, l1)
	a = m.M
	if B == 0 {
		b = f
		goto a
	}
	C = Fn29553(m, l1)
	a = m.M
	if C != 0 {
		goto j
	}
	j = 0
	k = Fn29522(m, d)
	a = m.M
	D = Fn29526(m, d)
	a = m.M
	if k != j-D {
		b = j
		goto a
	}
	if k != 0 {
		b = 1
		goto a
	}
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn29554(m, d)
	a = m.M
	H = Fn29555(m, E, F, G)
	a = m.M
	b = base.B2i32(H == -1)
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if J != l3 {
		goto k
	}
	g = b
	o = l0 + 96
l:
	h = 0
	L = Fn29553(m, l1)
	a = m.M
	if L != 0 {
		c = h
		goto b
	}
	e = l1 + 8
	N = Fn29524(m, e)
	a = m.M
	if N != 0 {
		c = h
		goto b
	}
	O = Fn29556(m, l1)
	a = m.M
	if O == 0 {
		c = h
		goto b
	}
	P = Fn29551(m, l1)
	a = m.M
	if P != 0 {
		goto m
	}
	q = 0
	r = Fn29523(m, e)
	a = m.M
	Q = Fn29525(m, e)
	a = m.M
	if r != q-Q {
		c = q
		goto b
	}
	if r != 0 {
		c = 1
		goto b
	}
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	T = Fn29557(m, e)
	a = m.M
	U = Fn29555(m, R, S, T)
	a = m.M
	c = base.B2i32(U == -1)
b:
	if g == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	V = *I(p.Add(a, v(u(l0))+16))
	if V != 6 {
		goto f
	}
	W = *I(p.Add(a, v(u(l0))+32))
	if W != 4 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if X == 4 {
		goto d
	}
f:
	t = 3
	*I(p.Add(a, v(u(l0))+96)) = t
	*I(p.Add(a, v(u(l0))+32)) = t
	*I(p.Add(a, v(u(l0))+16)) = l2
	Y = Fn29517(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	ae = Fn29517(m, l4, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	x = 1
n:
	return x
d:
	return 0
o:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	ac = Fn29517(m, l4, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	aa = Fn29517(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto g
e:
	if g == 0 {
		goto o
	}
	goto h
k:
	if b == 0 {
		goto d
	}
	goto h
i:
	n = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if K != l3 {
		x = n
		goto n
	}
	g = n
	o = l0 + 96
	goto l
c:
	return 0
}
func Fn41399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn41565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, x i
	var h, y, z, A, B, C, D, j i
	_, _, _, _ = w, y, A, C
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != l3 {
		goto g
	}
	c = Fn30003(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if n != l3 {
		goto h
	}
	b = c
	e = l0 + 96
i:
	f = Fn30004(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+16))
	if r != 6 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+32))
	if s != 4 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if t == 4 {
		goto b
	}
d:
	g = 3
	*I(p.Add(a, v(u(l0))+96)) = g
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+16)) = l2
	w = Fn30000(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	C = Fn30000(m, l4, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
j:
	return j
b:
	return 0
k:
	if f == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+96)) = 3
	*I(p.Add(a, v(u(l0))+32)) = 1
	*I(p.Add(a, v(u(l0))+16)) = l2
	A = Fn30000(m, l4, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	y = Fn30000(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 2
	goto e
c:
	if b == 0 {
		goto k
	}
	goto f
h:
	if c == 0 {
		goto b
	}
	goto f
g:
	d = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o != l3 {
		j = d
		goto j
	}
	b = d
	e = l0 + 96
	goto i
a:
	return 0
}
func Fn42230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, N, O, P, B, C, Q, h, w, R, S, k, x, T, U, V i
	var l, y, W i
	var X, E, b, F, Y, n, o, Z, aa, ab, ac, e, G, ad, ae, q d
	var r, af, ag, ah, ai, f, H, z, I, aj, K, ak, A, g, al, am d
	var s, t, an, ao, ap, aq, c, ar, as d
	L = base.AtomicLoad32_8u(m, i(0), i(18373056))
	if L&1 != 0 {
		goto e
	}
	N = Fn8947(m, 18373056)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	if N == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373048, 8))) = 4609753056924675352
	Fn8949(m, 18373056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
e:
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	if base.F64_eq(X, d(0)) != 0 {
		goto g
	}
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = E
	b = E
	B = -11
h:
	C = B + 1
	if C == 0 {
		goto i
	}
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	Q = m.G0
	h = Q - 16
	m.G0 = h
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		goto j
	}
	if u(w) < 1045430272 {
		e = b
		goto a
	}
	Y = Fn11985(m, b, d(0), 0)
	a = m.M
	e = Y
a:
	m.G0 = h + 16
	G = *D(p.Add(a, v(u(l0))+296))
	ad = *D(p.Add(a, u(l3)))
	S = m.G0
	k = S - 16
	m.G0 = k
	x = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(x) {
		goto k
	}
	if u(x) < 1044816030 {
		f = d(1)
		goto b
	}
	ae = Fn11982(m, b, d(0))
	a = m.M
	f = ae
b:
	m.G0 = k + 16
	H = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(G, b), base.F64_mul(e, F)), ad), base.F64_add(G, base.F64_mul(F, f)))
	z = base.F64_sub(b, H)
	*D(p.Add(a, u(l5))) = z
	if base.F64_lt(base.F64_abs(H), d(1e-07)) == 0 {
		b = z
		B = C
		goto h
	}
	g = z
l:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	V = m.G0
	l = V - 16
	m.G0 = l
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto m
	}
	if u(y) < 1044816030 {
		c = d(1)
		goto c
	}
	am = Fn11982(m, g, d(0))
	a = m.M
	c = am
c:
	m.G0 = l + 16
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	as = *D(p.Add(a, v(u(l0))+296))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(base.F64_mul(ar, base.F64_add(base.F64_mul(al, c), as)), c)
	return
d:
	return
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = A
	g = A
	goto l
g:
	ak = Fn42012(m, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	A = ak
	goto f
i:
	I = *D(p.Add(a, base.MemoryEA(m, 0, 18373048, 8)))
	aj = *D(p.Add(a, u(l3)))
	if base.F64_lt(aj, d(0)) != 0 {
		goto n
	}
	K = I
o:
	A = K
	goto f
j:
	if !(u(w) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	R = Fn11984(m, b, h)
	a = m.M
	n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	o = *D(p.Add(a, u(h)))
	switch R & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	Z = Fn11985(m, o, n, 1)
	a = m.M
	e = Z
	goto a
r:
	ac = Fn11982(m, o, n)
	a = m.M
	e = base.F64_neg(ac)
	goto a
q:
	ab = Fn11985(m, o, n, 1)
	a = m.M
	e = base.F64_neg(ab)
	goto a
p:
	aa = Fn11982(m, o, n)
	a = m.M
	e = aa
	goto a
k:
	if !(u(x) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	T = Fn11984(m, b, k)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	r = *D(p.Add(a, u(k)))
	switch T & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	af = Fn11982(m, r, q)
	a = m.M
	f = af
	goto b
u:
	ai = Fn11985(m, r, q, 1)
	a = m.M
	f = ai
	goto b
t:
	ah = Fn11982(m, r, q)
	a = m.M
	f = base.F64_neg(ah)
	goto b
s:
	ag = Fn11985(m, r, q, 1)
	a = m.M
	f = base.F64_neg(ag)
	goto b
n:
	K = base.F64_neg(I)
	goto o
m:
	if !(u(y) < 2146435072) {
		c = base.F64_sub(g, g)
		goto c
	}
	W = Fn11984(m, g, l)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	t = *D(p.Add(a, u(l)))
	switch W & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	an = Fn11982(m, t, s)
	a = m.M
	c = an
	goto c
x:
	aq = Fn11985(m, t, s, 1)
	a = m.M
	c = aq
	goto c
w:
	ap = Fn11982(m, t, s)
	a = m.M
	c = base.F64_neg(ap)
	goto c
v:
	ao = Fn11985(m, t, s, 1)
	a = m.M
	c = base.F64_neg(ao)
	goto c
}
func Fn43683(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, q, d, r, c, s, e, t, f, w, x, k, y, l, z, A i
	var C, D, E, F, G, H, K, n, L, N, g i
	var o, O, P j
	_, _ = H, L
	h = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(18379848), 4)))))
	if r != 1 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if u(s+-3) < 2 {
		g = h
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 608, 8))) = o
	e = 0
	*I(p.Add(a, v(u(c))+588)) = e
	*B(p.Add(a, v(u(c))+76)) = b(e)
	*I(p.Add(a, v(u(c))+72)) = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	*I(p.Add(a, v(u(c))+624)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = o
	g = e
c:
	m.G0 = d + 16
	return g
e:
	f = Fn23880(m, d, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch x {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
	A = Fn43684(m, 18376512, l1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	O = *J(p.Add(a, base.MemoryEA(m, 0, 9958152, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = O
	Fn14770(m, l0, d+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn43674(m, l0, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = E
h:
	L = Fn23882(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = n
	goto c
d:
	n = 1
	goto h
a:
	G = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	H = Fn23882(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
b:
	return 0
g:
	l = 0
	Fn52178(m, 1041, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
f:
	k = 0
	Fn52178(m, 4085, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto b
}
func Fn43769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, n, L, o, q, N, f, r, s, O, t, g, P, Q, w i
	var x, R, S, y, z, A, T, d, h, U, V, C, D, E, F, c i
	var k, W, X, Y, Z, aa, ab, G, J, ac, ad, K i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 444, 4)))
	if 63 < u(e) {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1652, 4)))
	if 1 < u(n) {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	o = *I(p.Add(a, v(u(l))+320))
	if o == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	if q == 0 {
		goto c
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 193, 1))))
	if N&2 != 0 {
		goto a
	}
c:
	f = l1 + 276
	if n != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l1))+160))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+e*112)), 12, 4)))
	if s == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r+e*112)), 52, 4)))
	t = s * 24
	g = O + 16
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	w = Q + -1
	x = P + i(u(w)>>3)
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	S = i(j(R) | j(i(1)<<(uint(w&7)%32)))
	*B(p.Add(a, u(x))) = b(S)
	y = t + -24
	if y != 0 {
		t = y
		g = g + 24
		goto f
	}
b:
	*I(p.Add(a, v(u(l1))+340)) = f
a:
	return
e:
	z = *I(p.Add(a, v(u(l1))+276))
	A = *I(p.Add(a, v(u(l1))+288))
	if u(A) < u(z) {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	d = z
	h = T
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(d))) = U | V
	C = 4
	D = d + C
	if u(D) <= u(A) {
		d = D
		h = h + C
		goto h
	}
g:
	E = *I(p.Add(a, v(u(l1))+48))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if F == 0 {
		goto b
	}
	c = F
	k = E + 4
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 168, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto j
	}
	if Y != 252 {
		goto d
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 1))))
	if aa&2 != 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	J = ab + i(u(G)>>3)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	ad = ac & base.I32_rotl(i(-2), G&7)
	*B(p.Add(a, u(J))) = b(ad)
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if K != 0 {
		c = K
		k = k + 4
		goto i
	}
	goto b
j:
	return
}
func Fn43879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, r, s, t, w, k, f, g, x, y, l, z, h, d, j, e i
	var A, C, D, n, o, E, q, F, G, H, J, K, L, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	r = *I(p.Add(a, v(u(l3))+4))
	s = *I(p.Add(a, u(l3)))
	t = base.I32_div_s(r-s, i(12))
	Fn43881(m, l0, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	if k == f {
	} else {
		g = 12
		x = base.I32_div_s(k-f, g)
		y = *I(p.Add(a, v(u(l3))+4))
		l = *I(p.Add(a, u(l3)))
		z = base.I32_div_s(y-l, g)
		h = l
		d = f
		j = 0
		for {
			if u(j) < u(z) {
				e = h
			} else {
				e = l3 + g
			}
			A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l1 + (A - c)
			C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(C)
			D = *I(p.Add(a, v(u(e))+4))
			*I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4))) = l1 + (D - c)
			n = 12
			o = j + 1
			if x != o {
				h = h + n
				d = d + n
				j = o
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
	*I(p.Add(a, v(u(l0))+12)) = l2
	E = *I(p.Add(a, v(u(l3))+24))
	q = l1 + (E - c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = q
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1 + (F - c)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l1 + (G - c)
	H = 0
	*B(p.Add(a, v(u(l0))+20)) = b(H)
	J = i(*B(p.Add(a, v(u(l3))+32)))
	*B(p.Add(a, v(u(l0))+32)) = b(J)
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(K)
	L = *I(p.Add(a, v(u(l3))+40))
	*I(p.Add(a, v(u(l0))+40)) = l1 + (L - c)
	if l4 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = q
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(N)
	return
}
func Fn44728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, o, b, q, r, s, t, w, x, y, z, A, B i
	var d, C, e, D, g, E, F, G, H, K, L, N, O, h, k, l j
	var n, c, P j
	_, _ = s, L
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	Fn44757(m, b, l1+24, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if l2 != 1 {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*J(p.Add(a, v(u(l1))+72)) = C + 1
c:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	s = 0
	D = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8)))))
	t = *I(p.Add(a, v(u(l1))+128))
	w = *I(p.Add(a, v(u(l1))+108))
	g = 9223372036854775807
	E = j(*U(p.Add(a, v(u(l1))+84)))
	F = base.I64_rem_u_s(D&g, E)
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t+w*base.I32_wrap_i64(F), i(0), 8)))))
	x = *I(p.Add(a, v(u(l1))+20))
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(0), 8)))))
	if (H^d)&g == 0 {
		c = e
		goto b
	}
	K = *J(p.Add(a, v(u(l1))+72))
	if K != G {
		c = e
		goto b
	}
	*J(p.Add(a, v(u(l1))+72)) = 0
	L = Fn44726(m, l1+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	h = 1
	k = 9223372036854775807
	l = d & k
	if l == k {
		goto e
	}
	n = l + h
f:
	c = n
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = c
	*J(p.Add(a, u(l0))) = d
	B = *I(p.Add(a, v(u(l1))+40))
	P = c & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, B, i(0), 8))), v(P))
	m.G0 = b + 16
	return
a:
	return
d:
	z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	O = e & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), v(O))
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
e:
	n = h
	goto f
}
func Fn44839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, d, o, q, r, s, e, t, w, x, y i
	var z, A, B, C, f, c, D, E, F i
	var G, H j
	g = m.G0
	b = g - 64
	m.G0 = b
	Fn44838(m, b+16, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if k != 1 {
		goto e
	}
	*I(p.Add(a, u(b))) = l2
	Fn52178(m, 1774, 0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+16))
	c = n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14721240
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+44))
	F = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	m.G0 = b + 64
	return c
b:
	return 0
d:
	f = *I(p.Add(a, v(u(b))+16))
	if f != 0 {
		c = f
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = G
	*I(p.Add(a, u(l0))) = e
	c = 0
	goto c
a:
	z = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 14721240
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, v(u(b))+44))
	C = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto b
e:
	d = b + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = Fn44950(m, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 < e {
		goto h
	}
	*I(p.Add(a, v(u(b))+16)) = 1
h:
	w = *I(p.Add(a, v(u(b))+24))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	G = m.T0[x].(func(*base.Module, i) j)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn44930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, S, s, g, T, t, w, x, y, z, e, h, U, V, A i
	var B, W, C, X, Y, D, Z, E, k, aa, ab, F, l, n, ac, ad i
	var ae, af, o, q, c, f, ag, G, H, ah, K, L, d, N, O, r i
	var P, Q, ai, aj j
	R = m.G0
	b = R - 16
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	s = *I(p.Add(a, v(u(l0))+40))
	if s < 0 {
		goto e
	}
	g = s
f:
	if g < 1 {
		r = 1
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	t = *I(p.Add(a, v(u(l1))+40))
	if t < 0 {
		goto g
	}
	w = t
h:
	x = 44
	y = *I(p.Add(a, v(u(l1))+32))
	z = 0
	e = z
	h = z
i:
	U = *I(p.Add(a, v(u(l0))+44))
	V = *I(p.Add(a, v(u(l0))+40))
	if V < 0 {
		goto j
	}
	A = l0 + x
k:
	B = A + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	W = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if W == 0 {
		goto l
	}
	C = *I(p.Add(a, v(u(l0))+32))
	if y != C {
		goto m
	}
	k = h + 1
n:
	if w < k {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+44))
	ab = *I(p.Add(a, v(u(l1))+40))
	if ab < 0 {
		goto o
	}
	F = l1 + x
p:
	*I(p.Add(a, v(u(b))+8)) = F + k<<2 + -4
	l = b + 12
	n = b + 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	o = ad
	q = af
q:
	c = 0
	if q == c {
		d = c
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	f = q
r:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if P <= Q {
		goto s
	}
	ag = *I(p.Add(a, u(n)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(n))) = G + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if H != 0 {
		f = H
		goto r
	}
	d = c
b:
	if d == 0 {
		goto a
	}
l:
	N = 1
	O = h + N
	if g != O {
		e = e + 4
		h = O
		goto i
	}
	r = N
c:
	m.G0 = b + 16
	return r
e:
	g = S
	goto f
g:
	w = T
	goto h
a:
	r = 0
	goto c
j:
	A = U
	goto k
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+e)), 0, 4)))
	D = Fn43565(m, y+20, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto t
	}
	if D == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 36, 4)))
	if E == 0 {
		goto a
	}
	k = E
	goto n
t:
	return 0
o:
	F = aa
	goto p
d:
	d = 1
	goto b
s:
	ai = *J(p.Add(a, u(f)))
	if P < ai {
		d = c
		goto b
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if Q < aj {
		d = c
		goto b
	}
	ah = *I(p.Add(a, u(l)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(l))) = K + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if L != 0 {
		o = L
		q = f
		goto q
	}
	goto d
	goto d
}
func Fn44979(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var e, H, b, K, L, c, f, y, N, k, O, z, A, g, h, P i
	var n, Q, B, d, R, C, o, l, S, T, D, U, V i
	var W, q, r, X, s, E, t, w, F, x, G j
	e = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	L = *I(p.Add(a, v(u(l0))+208))
	c = *I(p.Add(a, v(u(l0))+4))
	if c == e {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	y = base.I32_popcnt(c)
	if 1 < u(y) {
		goto e
	}
	k = (c + -1) & f
b:
	O = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(O+k<<2)), 0, 4)))
	if z == 0 {
		d = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		d = e
		goto a
	}
	g = A
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if f == h {
		goto g
	}
	if 1 < u(y) {
		goto h
	}
	n = h & (c + -1)
c:
	if n != k {
		d = e
		goto a
	}
i:
	B = *I(p.Add(a, u(g)))
	if B != 0 {
		g = B
		goto f
	}
	d = e
a:
	R = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+8)) = R
	if L < 0 {
		goto j
	}
	C = l0 + 212
k:
	if d == 0 {
		q = 1
		goto l
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	q = W
l:
	*J(p.Add(a, v(u(b))+16)) = q
	o = C + l1<<2 + -4
	r = q
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if l != 0 {
		goto n
	}
	s = 9223372036854775807
o:
	if s <= r {
		w = r
		goto p
	}
q:
	S = Fn44871(m, l0+456, b+8, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	E = *J(p.Add(a, v(u(b))+16))
	if S != 0 {
		F = E
		goto r
	}
	t = E + 1
	*J(p.Add(a, v(u(b))+16)) = t
	if t < s {
		goto q
	}
	w = t
p:
	if l != 0 {
		goto s
	}
	D = 0
	Fn52178(m, 1775, D, D)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	F = -1
r:
	m.G0 = b + 32
	return F
e:
	if u(f) < u(c) {
		k = f
		goto b
	}
	N = base.I32_rem_u_s(f, c)
	k = N
	goto b
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Q != f {
		goto i
	}
	d = g
	goto a
h:
	if u(h) < u(c) {
		n = h
		goto c
	}
	P = base.I32_rem_u_s(h, c)
	n = P
	goto c
j:
	C = K
	goto k
n:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	s = X
	goto o
s:
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if x <= w {
		G = w
		goto t
	}
	*J(p.Add(a, v(u(b))+16)) = x
	G = x
t:
	V = *I(p.Add(a, u(o)))
	o = V + 16
	r = G
	goto m
d:
	return 0
}
func Fn45014(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn45008(m, a+20, 448335)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if e < 0 {
		goto c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 4))) = f
	F = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = F
d:
	l = Fn45011(m, a, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	z = i(*S(p.Add(b, v(u(a))+19)))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(b, v(u(a))+8))
	B = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, A, B&2147483647)
	b = m.M
f:
	C = i(*S(p.Add(b, v(u(a))+31)))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(b, v(u(a))+20))
	E = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, D, E&2147483647)
	b = m.M
g:
	m.G0 = a + 32
	return l
a:
	return 0
b:
	t = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(b, v(u(a))+20))
	y = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, x, y&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
c:
	g = *I(p.Add(b, v(u(a))+20))
	h = *I(p.Add(b, v(u(a))+24))
	Fn7948(m, a+8, g, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	o = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < q {
		goto i
	}
	r = *I(p.Add(b, v(u(a))+8))
	s = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, r, s&2147483647)
	b = m.M
i:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
}
func Fn45015(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn45008(m, a+20, 42018)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if e < 0 {
		goto c
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 4))) = f
	F = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = F
d:
	l = Fn45011(m, a, a+8)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	z = i(*S(p.Add(b, v(u(a))+19)))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(b, v(u(a))+8))
	B = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, A, B&2147483647)
	b = m.M
f:
	C = i(*S(p.Add(b, v(u(a))+31)))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(b, v(u(a))+20))
	E = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, D, E&2147483647)
	b = m.M
g:
	m.G0 = a + 32
	return l
a:
	return 0
b:
	t = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < w {
		goto h
	}
	x = *I(p.Add(b, v(u(a))+20))
	y = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, x, y&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto a
c:
	g = *I(p.Add(b, v(u(a))+20))
	h = *I(p.Add(b, v(u(a))+24))
	Fn7948(m, a+8, g, h)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto d
e:
	o = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	q = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < q {
		goto i
	}
	r = *I(p.Add(b, v(u(a))+8))
	s = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, r, s&2147483647)
	b = m.M
i:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
}
func Fn45046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, L, c, q, N, O, P, r, Q, s, R, S, h, T, U, V i
	var f, t, l, w, x, k, W, y, z, A, X, Y, d, C, Z, D i
	var E, n, F, e, aa, G, H, o, K i
	var ab, ac, ad j
	g = 0
	L = m.G0
	c = L - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 61, 1))) = b(g)
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+32)) = c + 28
	if l2 == g {
		o = g
		goto c
	}
	if l4 == 0 {
		goto e
	}
	q = Fn14683(m, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l5 == 0 {
		h = q
		goto b
	}
	O = Fn14683(m, l1, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = O | q
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	Fn25558(m, T, c+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn23920(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+1024))
	t = 4
	l = c + t
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	*I(p.Add(a, v(u(f))+20)) = w
	k = f + 20
	if x == w {
		goto f
	}
	Fn15162(m, k, x)
	a = m.M
f:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 8))) = ab
	K = 12
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+K)), 0, 8))) = ac
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	y = 0
	*I(p.Add(a, v(u(l))+16)) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = W
	if z == y {
		goto g
	}
	Fn15162(m, k, z)
	a = m.M
g:
	A = 24
	base.MemoryCopy(m, f+A, c+A, i(38))
	Fn24071(m, l1, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	F = base.B2i32(h != n)
	e = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = n
	if e == n {
		o = F
		goto c
	}
	if e == 0 {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	Fn15338(m, e, aa)
	a = m.M
	G = *I(p.Add(a, u(e)))
	H = 0
	*I(p.Add(a, u(e))) = H
	if G == H {
		goto i
	}
	Fn9058(m, G)
	a = m.M
i:
	Fn9018(m, e, 28)
	a = m.M
h:
	o = F
c:
	m.G0 = c + 64
	return o
a:
	Y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	C = 0
	*I(p.Add(a, v(u(c))+20)) = C
	if d == C {
		goto d
	}
	if d == 0 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn15338(m, d, Z)
	a = m.M
	D = *I(p.Add(a, u(d)))
	E = 0
	*I(p.Add(a, u(d))) = E
	if D == E {
		goto j
	}
	Fn9058(m, D)
	a = m.M
j:
	Fn9018(m, d, 28)
	a = m.M
d:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	return 0
e:
	r = Fn14682(m, l1, 0, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if l5 == 0 {
		h = r
		goto b
	}
	s = 1
	R = Fn14682(m, l1, s, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = R | r
	goto b
}
func Fn45830(m *base.Module) {
	var aa u
	a := m.M
	var ab, H, ac, ad, c, t, l, J, n, w, ae, e, K, L, af, ag i
	var o, N, x, ah, f, O, P, ai, y, aj, d, g, z, q, Q, R i
	var h, S, ak, r, T, al, am, an, ao, A, V, C, W, D, E, ap i
	var aq, X, s, j, ar, Y, F, Z, G, as, at i
	_, _, _, _, _ = ac, ae, ah, am, at
	ab = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	ac = Fn9563(m, H+4, ab)
	a = m.M
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(ad)
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if t == c {
		goto a
	}
	l = 18381848
	J = l
	n = t
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ae = base.B2i32(w < c)
	if w < c {
		goto g
	}
	e = n
h:
	if w < c {
		goto i
	}
	K = 0
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n+K)), 0, 4)))
	if L != 0 {
		J = e
		n = L
		goto f
	}
	if e != l {
		goto k
	}
l:
	o = t
	N = l
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	ah = base.B2i32(x < c)
	if x < c {
		goto n
	}
	f = o
o:
	if x < c {
		goto p
	}
	O = 0
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o+O)), 0, 4)))
	if P != 0 {
		o = P
		N = f
		goto m
	}
	if f == l {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if c < ai {
		goto a
	}
	y = f + 24
c:
	aj = *I(p.Add(a, k[21]))
	d = y
	g = aj
d:
	z = 18382896
	if g == 0 {
		r = z
		goto b
	}
	q = g
	Q = 18381848
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if R < 0 {
		goto s
	}
	h = q
t:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(R)>>29)&4)), 0, 4)))
	if S != 0 {
		q = S
		Q = h
		goto r
	}
	if h == 18381848 {
		r = z
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if 0 < ak {
		r = z
		goto b
	}
	r = h + 24
b:
	if d == r {
		goto u
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if T == 0 {
		A = g
		goto v
	}
	al = *I(p.Add(a, k[22]))
	am = Fn45796(m, T, 4, al, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto w
	}
	ao = *I(p.Add(a, k[21]))
	A = ao
v:
	V = *I(p.Add(a, v(u(d))+4))
	if V == 0 {
		goto x
	}
	C = V
y:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if W != 0 {
		C = W
		goto y
	}
	d = C
	g = A
	goto d
a:
	y = 18382896
	goto c
g:
	e = J
	goto h
i:
	K = 4
	goto j
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if c < af {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	y = ag
	goto c
n:
	f = N
	goto o
p:
	O = 4
	goto q
u:
	aq = 0
	X = *I(p.Add(a, k[23]))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(aq)
	s = X + 4
z:
	aa++
	if aa&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Y = 0
	F = j & 2147483647
	if F == 1 {
		goto A
	}
	Z = j + -1
B:
	if F == 2147483647 {
		goto C
	}
	G = Z
D:
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(j), base.Ui32(G)))
	if j != as {
		goto z
	}
	if G != 0 {
		goto e
	}
	if ar != 0 {
		goto E
	}
	if -1 < j {
		goto e
	}
E:
	at = Fn9368(m, s, F)
	a = m.M
e:
	return
s:
	h = Q
	goto t
w:
	return
x:
	D = d
F:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if base.B2i32(D == ap) == 0 {
		D = E
		goto F
	}
	d = E
	g = A
	goto d
A:
	Z = Y
	goto B
C:
	G = Y
	goto D
}
func Fn45880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, z, A, C, D, E, F, G, H, K, d, L, e, h, N i
	var O, P, Q, j, R, l, S, T, V, n, o, q, W, X, g, Y i
	var r, Z, aa, ab, s, ac, t, ad, f, w, x, ae, af i
	_, _, _, _, _, _, _, _ = Q, T, V, W, ab, ad, ae, af
	y = m.G0
	c = y - 16
	m.G0 = c
	z = Fn44725(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	D = Fn44720(m, z, 4, C, 0, 18376516)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14932, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F+G*56)), 20, 4)))
	K = 5
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, H, i(0), 4))), u(K))
c:
	m.G0 = c + 16
	return
b:
	d = Fn44725(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = d + 68
	e = *I(p.Add(a, v(u(d))+68))
	h = 0
	*I(p.Add(a, v(u(d))+68)) = h
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(76), 4))), u(h))
	N = Fn44725(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 80, 4)))
	Q = Fn9550(m, P)
	a = m.M
	j = 18377384
	R = i(*B(p.Add(a, base.MemoryEA(m, 18377384, 0, 1))))
	if R&15 != 0 {
		goto d
	}
	l = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if S == l {
		goto e
	}
d:
	T = Fn9547(m, j, 0)
	a = m.M
e:
	V = Fn9550(m, 18376516)
	a = m.M
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(n)
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = 15016
	q = 8
	W = Fn26360(m, o, c+q, n, q, c+7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	g = e
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6216, 4)))
	*I(p.Add(a, v(u(g))+v(k[20]))) = Y & -2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6272, 4)))
	if r != 0 {
		g = r
		goto g
	}
f:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn44966(m, Z, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9550(m, 18377384)
	a = m.M
	s = Fn44725(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = s + 240
	ad = Fn9546(m, t)
	a = m.M
	if e == 0 {
		goto h
	}
	f = e
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 6856, 8))) = 0
	w = 0
	*B(p.Add(a, v(u(f))+1188)) = b(w)
	*I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 4))) = w
	x = *I(p.Add(a, v(u(f))+v(k[25])))
	if x != 0 {
		f = x
		goto i
	}
h:
	ae = Fn9514(m, s+188)
	a = m.M
	af = Fn9550(m, t)
	a = m.M
	goto c
a:
	return
}
func Fn46440(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46441(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46442(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46443(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46444(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46445(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46446(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46447(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46448(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46449(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46450(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46451(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46452(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46453(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46454(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46455(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46456(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46457(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46458(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, f, c, d, e, g i
	a = Fn9012(m, 128)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = c
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = c
	*I(p.Add(b, v(u(a))+36)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = c
	*I(p.Add(b, v(u(a))+52)) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 76, 4))) = c
	*I(p.Add(b, v(u(a))+68)) = c
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17901488, 4)))
	*I(p.Add(b, v(u(a))+8)) = d
	*I(p.Add(b, v(u(a))+24)) = d
	*I(p.Add(b, u(a))) = a + 4
	*I(p.Add(b, v(u(a))+40)) = d
	*I(p.Add(b, v(u(a))+16)) = a + 20
	*I(p.Add(b, v(u(a))+56)) = d
	*I(p.Add(b, v(u(a))+32)) = a + 36
	*I(p.Add(b, v(u(a))+72)) = d
	*I(p.Add(b, v(u(a))+48)) = a + 52
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4))) = c
	*I(p.Add(b, v(u(a))+88)) = d
	*I(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, v(u(a))+64)) = a + 68
	*I(p.Add(b, v(u(a))+80)) = a + 84
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4))) = c
	*I(p.Add(b, v(u(a))+96)) = a + 100
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 116, 4))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 120, 4))) = d
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = c
	*I(p.Add(b, v(u(a))+112)) = a + 116
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, u(l1))) = a
	if e == c {
		goto b
	}
	Fn46459(m, l1, e)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn46834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, f, o, q, r, g, s, t, w, x, h, y, z, A i
	var d, e, k, c, B, C i
	var D j
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(b))+24)) = 11026328
	*I(p.Add(a, v(u(b))+20)) = 19231
	*I(p.Add(a, v(u(b))+12)) = b + 28
	f = Fn46836(m, n, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(b))+24))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if h == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(b))+12))
	m.T0[h].(func(*base.Module, i))(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
c:
	if f == 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(b))+28))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == k {
		goto f
	}
	c = k + -12
g:
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < B {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, C)
	a = m.M
h:
	if c != e {
		c = c + -12
		goto g
	}
f:
	*I(p.Add(a, v(u(d))+4)) = e
e:
	m.G0 = b + 32
	return f
b:
	q = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if g == 0 {
		goto i
	}
	s = *I(p.Add(a, v(u(b))+12))
	m.T0[g].(func(*base.Module, i))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto j
	}
i:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
a:
	return 0
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn49715(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, t, w, x, g, l, f, y, z, n, o, A, C, D, E i
	var F, G, q, K, L, N, O, P, Q, R, S, r, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var d, e, an, ao j
	_ = x
	s = m.G0
	c = Fn52206(m, 272, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 11072216
	x = 11070336
	g = 0
	l = *I(p.Add(a, base.MemoryEA(m, 11070336, 8, 4)))
	*I(p.Add(a, u(c))) = l
	f = -20
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 11070336, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = z
	n = *I(p.Add(a, k[26]))
	*I(p.Add(a, u(c))) = n
	o = -24
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 11070336, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4))) = C
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 11070336, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 4))) = F
	*J(p.Add(a, v(u(c))+8)) = -1
	G = 1
	*B(p.Add(a, v(u(c))+28)) = b(G)
	*J(p.Add(a, v(u(c))+16)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	q = *I(p.Add(a, k[27]))
	*I(p.Add(a, u(c))) = q
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q+o)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 11070336, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4))) = L
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 11070336, 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 4))) = P
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-28)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, 11070336, 32, 4)))
	*B(p.Add(a, v(u(c))+44)) = b(g)
	*I(p.Add(a, v(u(c))+40)) = 2
	*J(p.Add(a, v(u(c))+32)) = 4294967298
	*I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4))) = S
	base.MemoryFill(m, c+48, i(0), i(132))
	d = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+184)) = d
	*I(p.Add(a, v(u(c))+216)) = 11070032
	*I(p.Add(a, u(c))) = 11069460
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 224, 8))) = e
	*I(p.Add(a, v(u(c))+220)) = 4
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 8))) = e
	r = 1
	*B(p.Add(a, v(u(c))+241)) = b(r)
	T = 257
	*H(p.Add(a, v(u(c))+239)) = h(T)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8))) = -1
	*I(p.Add(a, v(u(c))+32)) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+231)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 8))) = e
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 60, 4)))
	an = m.T0[V].(func(*base.Module, i) j)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = an
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 56, 4)))
	m.T0[Y].(func(*base.Module, i))(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 84, 4)))
	ao = m.T0[ab].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 88, 4)))
	m.T0[ae].(func(*base.Module, i, j))(m, c, ao)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 68, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	m.T0[al].(func(*base.Module, i, i))(m, c, ai)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return c
b:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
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
func Fn50984(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, b, ae i
	var af, ag i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c, e, g, j, l, o, r, t, x, z, B, D, F, H, K, N
	_, _, _, _, _, _, _ = P, R, U, W, Y, aa, ac
	c = Fn51096(m, l0+720)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn51096(m, l0+688)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn51096(m, l0+656)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn51097(m, l0+624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn51098(m, l0+592)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn51099(m, l0+560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn51100(m, l0+528)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn51101(m, l0+496)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn51102(m, l0+464)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn51103(m, l0+432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn51104(m, l0+400)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn51105(m, l0+368)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn51106(m, l0+336)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn51107(m, l0+304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn51108(m, l0+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn51109(m, l0+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn51109(m, l0+208)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn51109(m, l0+176)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn51110(m, l0+144)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn51111(m, l0+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn51112(m, l0+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn51113(m, l0+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn51113(m, l0+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = l0 + 4
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ae {
		goto b
	}
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
b:
	return l0
a:
	return 0
}
func Fn51692(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, o, d, q, r, g, h, c, s, t, e, w, x, k i
	var f, y, z i
	var A, B, C j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 148, 4)))
	b = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if d == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d
		q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		Fn9018(m, d, q-d)
		a = m.M
	}
	r = *I(p.Add(a, u(b)))
	*I(p.Add(a, v(u(b))+12)) = r
	A = *J(p.Add(a, v(u(b))+4))
	g = 0
	*I(p.Add(a, v(u(b))+8)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = A
	*J(p.Add(a, u(b))) = 0
	h = l0 + 204
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	if c == g {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46564(m, h, s)
		a = m.M
		t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46564(m, h, t)
		a = m.M
		Fn46582(m, c+16)
		a = m.M
		Fn9018(m, c, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+204)) = l0 + 208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if e == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))) = e
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
		Fn9018(m, e, w-e)
		a = m.M
	}
	x = *I(p.Add(a, v(u(l0))+232))
	*I(p.Add(a, v(u(l0))+244)) = x
	B = *J(p.Add(a, v(u(l0))+236))
	k = 0
	*I(p.Add(a, v(u(l0))+240)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = B
	*J(p.Add(a, v(u(l0))+232)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4)))
	if f == k {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4))) = f
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
		Fn9018(m, f, y-f)
		a = m.M
	}
	z = *I(p.Add(a, v(u(l0))+256))
	*I(p.Add(a, v(u(l0))+268)) = z
	C = *J(p.Add(a, v(u(l0))+260))
	*I(p.Add(a, v(u(l0))+264)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 8))) = C
	*J(p.Add(a, v(u(l0))+256)) = 0
	return
}
func Fn52089(m *base.Module, l0 int32, l1 int64) int32 {
	var o u
	a := m.M
	var b, q, k, r, s, t, d, l, n, w, x, e, y, z, A, f i
	var g, C, D, E, F, G, H, K, h, L, N, O, P, Q, c i
	var R, S j
	_, _, _, _, _, _, _ = s, w, z, D, K, P, Q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if q&15 != 0 {
		goto f
	}
	k = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(k), base.Ui32(i(10))))
	if r == k {
		goto g
	}
f:
	s = Fn9547(m, b, 0)
	a = m.M
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	d = t + -1
	*I(p.Add(a, v(u(b))+156)) = d
	l = *I(p.Add(a, v(u(b))+144))
	if l == 0 {
		goto h
	}
	if l0 != l {
		goto i
	}
	n = 1
	if d == 0 {
		c = n
		goto a
	}
j:
	w = Fn9520(m, b+80, b, 0)
	a = m.M
	x = *I(p.Add(a, v(u(b))+156))
	if x != 0 {
		goto j
	}
	c = n
a:
	return c
b:
	Q = Fn9550(m, b)
	a = m.M
	c = 0
	goto a
h:
	h = 1
	if d == 0 {
		c = h
		goto a
	}
k:
	L = *I(p.Add(a, v(u(b))+152))
	if L == 0 {
		goto l
	}
	S = *J(p.Add(a, v(u(b))+136))
	if v(l1) <= v(S) {
		goto b
	}
	N = *I(p.Add(a, v(u(b))+156))
	if N == 0 {
		c = h
		goto a
	}
d:
	P = Fn9520(m, b+28, b, 0)
	a = m.M
	goto k
i:
	if d != 0 {
		goto c
	}
	e = b + 80
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if y != 0 {
		goto m
	}
	z = Fn9521(m, e, 1)
	a = m.M
c:
	E = *I(p.Add(a, v(u(b))+152))
	if E == 0 {
		goto n
	}
	R = *J(p.Add(a, v(u(b))+136))
	if v(l1) <= v(R) {
		goto b
	}
	F = *I(p.Add(a, v(u(b))+144))
	if F == 0 {
		goto e
	}
o:
	K = Fn9520(m, b+28, b, 0)
	a = m.M
	goto c
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if A == 0 {
		goto p
	}
	f = b + 88
q:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != C {
		goto q
	}
	D = Fn9368(m, f, 1)
	a = m.M
p:
	goto c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4))) = 0
	H = *I(p.Add(a, v(u(b))+148))
	*I(p.Add(a, v(u(b))+152)) = H
	goto b
n:
	G = *I(p.Add(a, v(u(b))+144))
	if G != 0 {
		goto o
	}
	goto e
l:
	O = *I(p.Add(a, v(u(b))+156))
	if O == 0 {
		c = h
		goto a
	}
	goto d
	goto d
}
func Fn52222(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var e, f, a, b, d, g, h i
	e = 18400684
	switch l1 {
	case 0:
		goto b
	default:
	case 3:
		a = e
		b = 18400676
		d = 1
		goto a
	case 4:
		goto c
	}
	f = 18400680
d:
	a = e
	b = f
	d = 1
a:
	g = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(c, u(b))) = g + d
	h = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	*I(p.Add(c, u(a))) = h + 1
b:
	return
e:
	f = 18400676
	goto d
c:
	if l0 == 0 {
		goto e
	}
	a = 18400676
	b = 18400680
	d = -1
	goto a
}
func Fn52872(m *base.Module, l0 int32) {
	var l u
	a := m.M
	var n, d, o, q, c, r, f, s, g, t, w, h, x, y, k, z i
	var A, C i
	var e, D j
	n = m.G0
	d = n - 16
	m.G0 = d
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	if o == 2 {
		goto b
	}
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(i(0)), base.Ui32(i(1))))
	if q != 0 {
		goto c
	}
	c = Fn9055(m, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	e = 0
	*J(p.Add(a, u(c))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+13)), 0, 8))) = e
	Fn53123(m, c, 18, 500725, 1197)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 1
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(g), base.Ui32(i(2))))
	if t == g {
		goto b
	}
	Fn58989(m, 473992, 340555, 99)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 0, 340555, 116)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn9036(m, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9706628
	Fn9040(m, k, 9706744, 3542)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 1206
	*I(p.Add(a, v(u(d))+8)) = 500725
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = D
	Fn52839(m, x, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = d + 16
	return
c:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
	if h != 1 {
		goto f
	}
	goto c
a:
	return
f:
	if h != 2 {
		goto e
	}
	goto b
	goto b
}
func Fn53052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, l, n, o, k, q, f, r, s, g, t, w, x, y, z i
	var h, A, d, C, D, E, F, G, H, J, K i
	var L j
	_, _ = r, w
	e = m.G0
	c = Fn52812(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn52818(m, c, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 239, 1))))
	if o != 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
	if k == 0 {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6321, 1))))
	if q != 0 {
		goto c
	}
e:
	f = 0
	*B(p.Add(a, v(u(c))+239)) = b(f)
	*I(p.Add(a, v(u(c))+240)) = f
	r = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(18426988), 4))), base.Ui32(i(1))))
c:
	Fn58913(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6228, 4)))
	if u(g) < 4 {
		goto f
	}
	Fn58989(m, 0, 518332, 18882)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	Fn52819(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	return 0
b:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn52819(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
f:
	*I(p.Add(a, v(u(c))+220)) = g
	if g != 2 {
		goto j
	}
	w = Fn58901(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
k:
	z = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(z+384)), 0, 4)))
	A = m.G0
	d = A - 16
	m.G0 = d
	Fn14679(m, h, 0, l0, d+8)
	a = m.M
	C = i(*B(p.Add(a, v(u(c))+225)))
	if C != 0 {
		goto d
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1442, 1))))
	if D&24 == 0 {
		goto d
	}
	Fn14679(m, h, 1, l0, d+8)
	a = m.M
d:
	E = 1
	*B(p.Add(a, v(u(c))+225)) = b(E)
	m.G0 = d + 16
	goto g
j:
	Fn25222(m, l1, 1, 138, 1235090, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto k
i:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, o, q, c, e, r, g, h, s, t, d, y, z, k, f, w i
	var x, l, n, A, B i
	var C, D, E, F j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(o) <= u(b) {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
	q = 8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 8))) = D
	n = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = n
	return
d:
	Fn9770(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn53199(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	e = b - c
	r = e >> 4
	g = r + 1
	if 268435456 <= u(g) {
		goto e
	}
	h = o - c
	s = h >> 3
	if u(g) < u(s) {
		goto f
	}
	t = g
g:
	if u(h) < 2147483632 {
		goto h
	}
	d = 268435455
i:
	if d != 0 {
		goto j
	}
	k = 0
k:
	f = k + e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+w)), 0, 8))) = F
	x = f - r<<4
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, x, c, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = k + d<<4
	l = f + 16
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = x
	if c == 0 {
		n = l
		goto b
	}
	Fn9018(m, c, h)
	a = m.M
	n = l
	goto b
j:
	if 268435456 <= u(d) {
		goto d
	}
	y = Fn9012(m, d<<4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = y
	goto k
f:
	t = s
	goto g
h:
	d = t
	goto i
a:
	return
}
func Fn53286(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, o, H, K, q, r, L, g, h, N, O, k, P, Q, R i
	var S, s i
	var T, V, l, t, e, d, w, x, f, y, z, A, C, D, n, W j
	var E, F j
	G = m.G0
	c = G - 48
	m.G0 = c
	T = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	V = j(*U(p.Add(a, u(l1))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	Fn52871(m, c+24, o+16, c+47)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	t = 0
	e = T + V*1048577 ^ 1653893711
	d = 32
	w = j(v(e) >> (uint(d) % 64))
	x = j(v(l) >> (uint(d) % 64))
	f = 4294967295
	y = e & f
	z = l & f
	A = y * z
	C = j(v(A)>>(uint(d)%64)) + y*x
	D = C&f + w*z
	*J(p.Add(a, v(u(c))+8)) = t*l + t*e + w*x + j(v(C)>>(uint(d)%64)) + j(v(D)>>(uint(d)%64))
	*J(p.Add(a, u(c))) = D<<(uint(d)%64) | A&f
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	n = *J(p.Add(a, v(u(c))+24))
	W = *J(p.Add(a, v(u(c))+8))
	E = e - n*W
	if v(E) < v(n) {
		goto c
	}
	F = n
d:
	q = K + base.I32_wrap_i64(E-F)<<2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r != l1 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, u(q))) = L
f:
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), u(k))
	*B(p.Add(a, v(u(l1))+21)) = b(k)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if P == k {
		goto b
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if Q == 9 {
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+80))
	Fn53503(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4))) = s
	*I(p.Add(a, v(u(l1))+80)) = s
	*J(p.Add(a, u(l1))) = -1
	m.G0 = c + 48
	return
a:
	return
e:
	g = r
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if h == l1 {
		goto h
	}
	if h != 0 {
		g = h
		goto g
	}
	Fn58989(m, 1059465, 513838, 3130)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = 0
	goto d
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(g))+24)) = O
	goto f
}
func Fn53862(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var O, b, P, Q, g, s, e, t, w, h, x, k, R, S, l, n i
	var d, y, o, z, A i
	var q, B, c, C, D, f, E, F, G, H, K, r, T, L, N, V j
	var W j
	O = m.G0
	b = O - 48
	m.G0 = b
	Fn52871(m, b+24, l0+16, b+47)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	B = 0
	c = 32
	C = j(v(l1) >> (uint(c) % 64))
	D = j(v(q) >> (uint(c) % 64))
	f = 4294967295
	E = l1 & f
	F = q & f
	G = E * F
	H = j(v(G)>>(uint(c)%64)) + E*D
	K = H&f + C*F
	*J(p.Add(a, v(u(b))+8)) = B*q + B*l1 + C*D + j(v(H)>>(uint(c)%64)) + j(v(K)>>(uint(c)%64))
	*J(p.Add(a, u(b))) = K<<(uint(c)%64) | G&f
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	r = *J(p.Add(a, v(u(b))+24))
	T = *J(p.Add(a, v(u(b))+8))
	L = l1 - r*T
	if v(L) < v(r) {
		goto e
	}
	N = r
f:
	g = Q + base.I32_wrap_i64(L-N)<<2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if s == 0 {
		goto b
	}
	e = s
g:
	V = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if V != l1 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l2
c:
	A = 1
i:
	m.G0 = b + 48
	return A
a:
	return 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	W = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(x)+16) <= v(W) {
		l = x
		n = h
		goto d
	}
	k = Fn59052(m, w, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	A = 0
	goto i
e:
	N = 0
	goto f
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if t != 0 {
		e = t
		goto g
	}
	goto b
d:
	d = n + l
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + 16
	*J(p.Add(a, u(d))) = l1
	y = *I(p.Add(a, u(g)))
	if y != 0 {
		goto k
	}
	*I(p.Add(a, u(g))) = d
	goto c
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = S
	n = k
	goto d
k:
	o = y
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if z != 0 {
		o = z
		goto l
	}
	*I(p.Add(a, v(u(o))+8)) = d
	goto c
}
func Fn53954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, l, n, o, q, r, s, t, w, x, y, z, d i
	var A, B, C, c, D, e, E, F, G, H i
	var K j
	_, _, _, _, _, _ = o, r, t, y, B, G
	f = m.G0
	b = f - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 3564
	*I(p.Add(a, v(u(b))+40)) = 505635
	K = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+32)) = K
	Fn52839(m, 18406856, b+32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn9420(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn59098(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+16)) = h
	o = Fn9386(m, l0, 9325124, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9391(m, l2, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9391(m, 9324568, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn53956(m, l0, 0, l1, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9415(m, 10, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if d == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, v(u(b))+4)) = 1206750
	*I(p.Add(a, u(b))) = A
	B = Fn9386(m, l0, 1562855, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18406856), 4))), u(c))
	D = base.AtomicLoad32_8u(m, c, i(18406884))
	if D != 1 {
		goto c
	}
	e = 0
	base.AtomicStore32_8(m, e, i(18406884), e)
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18406860, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[30])) = H + 1
c:
	m.G0 = b + 48
	return
a:
	return
}
func Fn54145(m *base.Module, l0 int32) {
	a := m.M
	var s, c, t, w, x, y, z, g, A, B, C, D, E, h, F, G i
	var e, H, k, l, b, n, J, K, L, N, f, O, P, Q, R, T i
	var U, V, W, o, d, X, q, r i
	var Y, Z j
	_, _ = P, X
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 348, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	Y = m.T0[B].(func(*base.Module, i) j)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-148)), 0, 4)))
	h = l0 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	e = m.T0[G].(func(*base.Module, i) i)(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if k == l {
		goto c
	}
	b = k
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 280, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, n+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = Fn11138(m, c+4, 456402)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = Fn27204(m, L, f, Y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < V {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, W)
	a = m.M
f:
	o = b + 4
	d = *I(p.Add(a, v(u(e))+4))
	X = base.B2i32(b == d)
	if b == d {
		goto g
	}
	q = o
h:
	if b == d {
		goto i
	}
	r = o
j:
	if r != l {
		b = q
		goto d
	}
c:
	m.G0 = c + 16
	return
a:
	return
e:
	R = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < T {
		goto k
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, U)
	a = m.M
k:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
g:
	q = b
	goto h
i:
	r = d
	goto j
}
func Fn54224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, k, e, d, l, c, n, o, q, f, r, s, t, w, x i
	var y, z, A, B, C, D, E, g, F, G, H, J i
	var K, L j
	_, _ = D, H
	h = m.G0
	b = h - 64
	m.G0 = b
	k = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	base.MemoryFill(m, b+16, i(0), i(40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l
	*I(p.Add(a, v(u(d))+184)) = b + 12
	c = Fn11138(m, b, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn46974(m, d, c, b+60)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	if f != 0 {
		goto e
	}
	g = 1
f:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(c)))
	Fn9058(m, G)
	a = m.M
g:
	H = Fn46843(m, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = b + 64
	return g
b:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn46843(m, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
c:
	return 0
d:
	g = x
	goto f
a:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto h
	}
	B = *I(p.Add(a, u(c)))
	Fn9058(m, B)
	a = m.M
h:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
e:
	Fn54223(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+60))
	Fn54126(m, s, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+60))
	x = Fn46538(m, e, w, o, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn54675(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, w, x, c, y, e, z, A, C, D, E, F, G i
	var H, K, d, L, o, f, q, g, N, O, h, l, n, P, Q, R i
	var S, T i
	var V, W, X j
	_, _, _, _, _ = z, C, E, H, S
	r = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18407904, 4)))
	if t == r {
		goto c
	}
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18407908, 1))))
	if x == w {
		goto e
	}
	c = Fn52838(m, b+8, 3, 12326)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	e = c + 4
	z = Fn9639(m, e, 1524455, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = Fn54262(m, e, l0+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9639(m, e, 1250231, 35)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	S = Fn59015(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
e:
	d = Fn54674(m, 5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	W = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(q)+8) <= v(W) {
		h = f
		l = q
		goto d
	}
	g = Fn59052(m, o, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	n = 0
g:
	*I(p.Add(a, v(u(d))+4)) = n
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = X
	P = *I(p.Add(a, k[31]))
	Q = *I(p.Add(a, v(u(d))+8))
	Fn59022(m, P, d, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto c
	}
a:
	return
b:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn59015(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = l + 8
	n = h + l
	goto g
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	l = O
	goto d
}
func Fn54676(m *base.Module, l0 int32) {
	a := m.M
	var r, s, b, t, w, x, c, y, e, z, A, C, D, E, F, G i
	var H, K, d, L, o, f, q, g, N, O, h, l, n, P, Q, R i
	var S, T i
	var V, W, X j
	_, _, _, _, _ = z, C, E, H, S
	r = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18407904, 4)))
	if t == r {
		goto c
	}
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18407908, 1))))
	if x == w {
		goto e
	}
	c = Fn52838(m, b+8, 3, 12327)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	e = c + 4
	z = Fn9639(m, e, 1524870, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = Fn54262(m, e, l0+20)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9639(m, e, 1250231, 35)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	S = Fn59015(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	m.G0 = b + 160
	return
e:
	d = Fn54674(m, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	W = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(q)+8) <= v(W) {
		h = f
		l = q
		goto d
	}
	g = Fn59052(m, o, 8)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if g != 0 {
		goto f
	}
	n = 0
g:
	*I(p.Add(a, v(u(d))+4)) = n
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = X
	P = *I(p.Add(a, k[31]))
	Q = *I(p.Add(a, v(u(d))+8))
	Fn59022(m, P, d, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto c
	}
a:
	return
b:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn59015(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = l + 8
	n = h + l
	goto g
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	h = g
	l = O
	goto d
}
func Fn54721(m *base.Module, l0 int32, l1 int32) {
	var n u
	a := m.M
	var o, b, e, q, g, c, f, r, s, t, w, l, x, y, z, A i
	var C, D, E, F, G, K, L, N, O, P i
	var d, Q, R j
	_, _, _, _ = q, w, D, K
	o = m.G0
	b = o - 16
	m.G0 = b
	e = 0
c:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = base.AtomicFence(m)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if g < 1 {
		goto d
	}
	Q = j(v(d) >> 32)
	c = g
e:
	n++
	if n&16383 == 0 {
		base.SpinRelax()
	}
	f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(c), base.Ui32(c+-1)))
	if f == c {
		goto f
	}
	if 0 < f {
		c = f
		goto e
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	Fn58609(m, l0, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	if e == 2 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 57, 1))))
	if x == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4)))
	R = Fn57690(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+376)), 0, 4)))
	D = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(C)))
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(1))))
	if E|268435456 != -1 {
		goto h
	}
	F = *I(p.Add(a, v(u(l0))+28))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[30])) = L + 1
h:
	N = *I(p.Add(a, v(u(l0))+264))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 60, 4)))
	Fn57679(m, O, R)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = e + 1
	goto c
i:
	m.G0 = b + 16
	return
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 50, 2))) = h(Q)
	*I(p.Add(a, v(u(l0))+40)) = base.I32_wrap_i64(d)
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+376)), 0, 4)))
	w = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), base.Ui32(t)))
	goto g
a:
	return
b:
	goto i
}
func Fn55287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, t, w, x, y, z, l, f, g, d, A, b, B, C, D, E i
	var n, F, o, G, h, q, H, j, r, s, e, J, K, c, L i
	k = m.G0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if t == -1 {
		goto b
	}
	Fn58989(m, 869620, 517310, 1199)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		c = k
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, v(u(l0))+32))
	if x+1 != (y-z)>>2 {
		goto e
	}
	l = 0
	f = l1
	g = l
	d = l
f:
	A = *I(p.Add(a, v(u(l0))+32))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A+g)), 0, 4)))
	if d == 0 {
		goto g
	}
	Fn55281(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		c = b
		goto a
	}
g:
	Fn55265(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		c = b
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	*I(p.Add(a, u(l2))) = D
	if f != 10 {
		o = f
		goto h
	}
	E = *I(p.Add(a, v(u(l0))+24))
	n = Fn55276(m, l0, b, 0, base.B2i32(d != E))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		c = b
		goto a
	}
	if n == 10 {
		h = 10
		goto i
	}
	o = n
h:
	Fn55267(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		c = b
		goto a
	}
	h = o
i:
	q = d + 1
	H = *I(p.Add(a, v(u(l0))+24))
	if u(q) <= u(H) {
		f = h
		g = g + 4
		d = q
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+32))
	r = *I(p.Add(a, v(u(l0))+36))
	if j == r {
		goto j
	}
	s = r
k:
	e = s + -4
	Fn55283(m, e, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		c = e
		goto a
	}
	if e != j {
		s = e
		goto k
	}
j:
	*I(p.Add(a, v(u(l0))+36)) = j
	return h
e:
	Fn58989(m, 1468797, 517310, 1200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		c = k
		goto a
	}
	goto c
d:
	return 0
}
func Fn55290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, h, z, A, C, D, E, F, k, G, H, J, l i
	var K, n, o, q, L, N, O, P, r, Q, d, s, e i
	var t, f, g, R j
	w = m.G0
	c = w - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	h = m.T0[y].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h != 10 {
		d = h
		goto b
	}
	t = 0
	f = t
	g = t
e:
	R = base.I64_div_u_s(g, j(25000))
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto f
	}
	e = 19
c:
	m.G0 = c + 16
	return e
b:
	if d == 1502 {
		goto g
	}
	s = d
h:
	e = s
	goto c
a:
	return 0
i:
	d = r
	goto b
f:
	F = *I(p.Add(a, v(u(c))+12))
	k = Fn55278(m, l0, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if k != 10 {
		e = k
		goto c
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	l = m.T0[J].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l != 10 {
		d = l
		goto b
	}
	if f+R*25000 != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 264, 4)))
	if q == 0 {
		goto d
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(6288), 4)))))
	if L != 0 {
		N = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 1))) = b(N)
		e = 12
		goto c
	}
d:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	r = m.T0[P].(func(*base.Module, i, i) i)(m, l1, c+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 10 {
		f = f + -1
		g = g + 1
		goto e
	}
	goto i
g:
	s = 10
	goto h
}
func Fn55652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F i
	var G j
	_ = A
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 524
	*I(p.Add(a, v(u(b))+8)) = 503172
	G = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = G
	Fn52839(m, l0+20, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if f&-2 != 2 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	l = *I(p.Add(a, v(u(l0))+96))
	if g != (h-l)>>2 {
		goto e
	}
	Fn55653(m, l0+96, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(48))
	if w != 1 {
		goto f
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(48), x)
	y = *I(p.Add(a, v(u(l0))+24))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[30])) = B + 1
f:
	C = *I(p.Add(a, v(u(l0))+96))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	E = *I(p.Add(a, v(u(c))+60))
	m.G0 = b + 16
	return base.B2i32(E == (D-C)>>2+-1)
a:
	return 0
e:
	Fn58989(m, 1466563, 503172, 532)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+s<<2)), 0, 4))) = c
	goto b
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4))) = c
	goto b
}
func Fn55740(m *base.Module, l0 int32) {
	a := m.M
	var h, b, e, k, c, l, n, o, q, f, r, s, t, w, g, x i
	var y, z, d, A, B, C, D, E, F, G, H i
	var J, K j
	_, _, _ = B, E, G
	h = m.G0
	b = h - 176
	m.G0 = b
	e = 1
	base.AtomicStore32_8(m, l0, i(85), e)
	k = base.AtomicLoad32_8u(m, l0, i(86))
	if k != e {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 9916788
	*I(p.Add(a, v(u(b))+168)) = 22829
	c = 0
	l = Fn55723(m, l0, c, c, 0, c, c, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+172))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if g == 0 {
		goto d
	}
	x = *I(p.Add(a, v(u(b))+160))
	m.T0[g].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
d:
	if l != 0 {
		goto b
	}
	d = Fn52838(m, b+8, 1, 11975)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	B = Fn9639(m, d+4, 57891, 38)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	G = Fn59015(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
c:
	o = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if f == 0 {
		goto g
	}
	r = *I(p.Add(a, v(u(b))+160))
	m.T0[f].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
a:
	return
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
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
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn59015(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn56006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, o, q, e, r, f, s, t, b, g, c, w, x, y i
	var z, h, A, C, k, D, E, F, G, K, L, N, O, P, Q, R i
	var S j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(l) <= u(l1) {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if d == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+504))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o+l1<<1)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 72, 4))) = d + q*160
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	if e != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+504))
	b = r
d:
	g = *I(p.Add(a, v(u(l0))+692))
	c = g + l1<<5
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = x
	S = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = S
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = y
	z = i(*B(p.Add(a, v(u(l0))+624)))
	if z != 0 {
		goto e
	}
	h = 0
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<5)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4))) = C
	k = *I(p.Add(a, v(u(l0))+504))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	E = *I(p.Add(a, v(u(l0))+700))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(u(l1)>>3))), 0, 1))))
	*I(p.Add(a, v(u(k))+16)) = D&-2 | i(u(F)>>(uint(l1&7)%32))&1
	G = *I(p.Add(a, v(u(l0))+504))
	K = *I(p.Add(a, v(u(l0))+688))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+l1<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = N
	O = *I(p.Add(a, v(u(l0))+276))
	P = Fn56000(m, l0, l1, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	R = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = P
a:
	return
c:
	f = *I(p.Add(a, v(u(l0))+504))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 716, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+l1<<1)), 0, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4))) = e + t*160
	b = f
	goto d
e:
	h = l1
	goto f
g:
	return
}
func Fn56625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, q, e, b, f, g, r, s, t, h, w, j, x, y, z i
	var A, C, k, l, D, E, F, n, c i
	d = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 1))))
	if q&d != 0 {
		goto c
	}
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+-4)), 0, 2))))
	b = (i(u(e)>>9) | e<<7) & 1023
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if f&64 == 0 {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if g&100663296 == 0 {
		c = b
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+12))
	s = Fn9471(m, r, 11174160)
	a = m.M
	if s != 0 {
		goto d
	}
	if 1 < u(b) {
		goto b
	}
	c = b
a:
	return c
c:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-3)), 0, 1))))
	switch x & 7 {
	case 0:
		goto e
	case 1:
		goto f
	case 2, 3:
		c = d
		goto a
	default:
	}
	Fn58989(m, 0, 340950, 451)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *I(p.Add(a, v(u(l1))+40))
	if g&67108864 != 0 {
		goto h
	}
	j = 10
i:
	return i(u(w)>>(uint(j)%32)) & 1023
d:
	if f&4096 != 0 {
		h = 2
		goto j
	}
	t = *I(p.Add(a, v(u(l1))+36))
	h = i(u(t)>>13)&1023 + 1
j:
	if u(b) <= u(h) {
		c = b
		goto a
	}
	goto b
h:
	j = 20
	goto i
e:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if F&4 != 0 {
		goto k
	}
	n = 10
l:
	c = i(u(E)>>(uint(n)%32)) & 1023
	goto a
f:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if y&64 == 0 {
		goto m
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	l = i(u(z) >> 13)
n:
	return l&1023 + 1
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if C&4 != 0 {
		goto o
	}
	k = 10
p:
	l = i(u(A) >> (uint(k) % 32))
	goto n
o:
	k = 20
	goto p
g:
	return 0
k:
	n = 20
	goto l
}
func Fn56657(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, e, y, f, c, g, h, j, d, k, z, A, C, D, l, E i
	var F, b, G, J, K, L, N, O, P, n, Q, o, R, S, q, T i
	var r, U, s, V, W, X, Y, Z, aa, t, w, ab i
	x = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if y == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	h = 0
	j = e
	d = h
	k = h
d:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+d)), 0, 4)))
	E = Fn56642(m, A, C, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = g + E
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 1))))
	if J&30 == 0 {
		goto e
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	Fn57541(m, b+12, K&223, 1, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 24, 4)))
	if O == 3 {
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 4)))
	if Q != 0 {
		goto f
	}
	o = 0
g:
	R = *I(p.Add(a, v(u(l0))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	q = S + l*12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 2))))
	if U&4095 != 0 {
		goto h
	}
	s = r & 32767
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57764(m, o, g, c, R, s, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	t = k + 1
	w = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if u(t) < u(ab) {
		j = w
		d = d + 16
		k = t
		goto d
	}
c:
	return l0
a:
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn57541(m, b+12, X&223, 1, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
f:
	o = n + 64
	goto g
h:
	s = i(u(r) >> 16)
	goto i
j:
	return 0
}
func Fn56711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, d, l, e, n, o, f, q, g, r, s, t, w, x, y i
	var b, c j
	Fn57541(m, l0, 0, 4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	d = base.I32_wrap_i64(b)
	if 163208757247 < v(b) {
		goto b
	}
	if d != -1 {
		goto c
	}
b:
	l = *I(p.Add(a, k[28]))
	e = l0 + 4
	if u((l+-1)&e) <= 37 {
		goto d
	}
	Fn57541(m, e, d, 4, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57541(m, l0+8, base.I32_wrap_i64(j(v(b)>>32)), 2, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *J(p.Add(a, k[29]))
	f = base.I32_wrap_i64(c)
	if 163208757247 < v(c) {
		goto e
	}
	if f != -1 {
		goto f
	}
e:
	q = *I(p.Add(a, k[28]))
	g = l0 + 10
	if u((q+-1)&g) <= 37 {
		goto g
	}
	Fn57541(m, g, f, 4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn57541(m, l0+14, base.I32_wrap_i64(j(v(c)>>32)), 2, l1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, l, y, z, n, d, A, B, C, D, E, F, f, c, G i
	var o, g, H, q, h, K, L, N, O, r, k, P, s, Q i
	var t, R, S, w, x, T j
	_, _ = C, L
	b = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = e & 256
	if e&8192 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	d = y + 98392
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, B, i(328), 4))), base.Ui32(i(1))))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l != 0 {
		goto e
	}
	Fn56936(m, d, b, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
f:
	F = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F+544)), 0, 4)))
	if f == 0 {
		goto g
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = R
	S = *J(p.Add(a, v(u(f))+456))
	x = S
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = x
	c = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if G&240 != 32 {
		goto i
	}
	o = 0
	*I(p.Add(a, v(u(b))+8)) = o
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	*I(p.Add(a, v(u(b))+4)) = g
	if g == o {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = b
j:
	*I(p.Add(a, v(u(c))+180)) = b
	H = *I(p.Add(a, v(u(c))+176))
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+176)) = b
a:
	L = 184
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(184), 4)))))
	O = N + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(184), 4))), u(O))
	r = *I(p.Add(a, u(b)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 104, 8)))
	*J(p.Add(a, v(u(r))+104)) = T + 1
	if l == 0 {
		goto k
	}
	k = *I(p.Add(a, u(b)))
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(116), 4)))))
	if P != 0 {
		goto l
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(116), 4))), u(b))
	s = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 4))) = s & 240
	*I(p.Add(a, v(u(b))+48)) = s | 256
k:
	return
d:
	z = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if e&16384 != z {
		d = n + 98408
		goto b
	}
	d = n + 98376
	goto b
e:
	Fn56935(m, d, b, t)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto f
	}
c:
	return
g:
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = w
	x = w
	goto h
i:
	q = 0
	*I(p.Add(a, v(u(b))+4)) = q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 4)))
	*I(p.Add(a, v(u(b))+8)) = h
	if h == q {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = b
m:
	*I(p.Add(a, v(u(c))+176)) = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+180)) = b
	goto a
l:
	Fn58989(m, 204357, 512797, 487)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56958(m *base.Module, l0 int32) {
	a := m.M
	var r, s, t, w, x, c, d, y, z, e, b, A, B, f, g, C i
	var h, D i
	var E, F, G, l, n, H, o, q, K j
	_, _, _ = t, C, D
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, s, i(328), 4))), base.Ui32(i(1))))
	w = *I(p.Add(a, u(l0)))
	Fn56959(m, w+176, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, v(u(c))+104)) = E + 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d&8192 == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	b = y + 98392
b:
	F = j(*U(p.Add(a, v(u(l0))+20)))
	G = j(*U(p.Add(a, v(u(l0))+24)))
	Fn56937(m, b, l0, F*1048577+G^1653893711)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18427020, 4)))
	if f&131072 == B {
		goto c
	}
	g = 0
	C = 18428728
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, g, i(18428728), 8)))))
	n = l + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, g, i(18428728), 8))), v(n))
	H = *J(p.Add(a, base.MemoryEA(m, 0, 18428736, 8)))
	if l < H {
		goto c
	}
	*J(p.Add(a, k[32])) = n
c:
	if f&262144 == 0 {
		goto d
	}
	h = 0
	D = 18428824
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, h, i(18428824), 8)))))
	q = o + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, h, i(18428824), 8))), v(q))
	K = *J(p.Add(a, base.MemoryEA(m, 0, 18428840, 8)))
	if K < o {
		goto d
	}
	*J(p.Add(a, k[33])) = q
d:
	return
a:
	return
e:
	z = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	if d&16384 != z {
		b = e + 98408
		goto b
	}
	b = e + 98376
	goto b
}
func Fn56970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, d, o, O, P, Q, R, q, c, r, S, T, V, W, X, s i
	var t, w, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah i
	var h, l, y, f, e, z, g, A, C, D, E, F, G, H, n, ai j
	var K, L j
	_ = aa
	N = m.G0
	d = N - 48
	m.G0 = d
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 98376, 4)))
	Fn52871(m, d+24, O+16, d+47)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	y = 0
	f = 4294967295
	e = 32
	z = j(v(h) >> (uint(e) % 64))
	g = h&f*1048577 + z ^ 1653893711
	A = j(v(g) >> (uint(e) % 64))
	C = j(v(l) >> (uint(e) % 64))
	D = g & f
	E = l & f
	F = D * E
	G = j(v(F)>>(uint(e)%64)) + D*C
	H = G&f + A*E
	*J(p.Add(a, v(u(d))+8)) = y*l + y*g + A*C + j(v(G)>>(uint(e)%64)) + j(v(H)>>(uint(e)%64))
	*J(p.Add(a, u(d))) = H<<(uint(e)%64) | F&f
	Q = *I(p.Add(a, v(u(o))+v(k[34])))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	n = *J(p.Add(a, v(u(d))+24))
	ai = *J(p.Add(a, v(u(d))+8))
	K = g - n*ai
	if v(K) < v(n) {
		goto d
	}
	L = n
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R+base.I32_wrap_i64(K-L)<<2)), 0, 4)))
	if q == 0 {
		goto f
	}
	c = q
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if S != base.I32_wrap_i64(h) {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if T != base.I32_wrap_i64(z) {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if u(V) <= u(l3) {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(u(l3)>>3))), 56, 1))))
	if i(1)<<(uint(l3&7)%32)&W == 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	s = i(1) << (uint(l3&7) % 32)
	t = c + i(u(l3)>>3)
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 1))))
	if s&w == 0 {
		goto c
	}
	Y = w & i(j(s)^j(i(-1)))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+56)), 0, 1))) = b(Y)
	Z = *I(p.Add(a, u(c)))
	x = 1
	aa = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, Z, i(192), 4))), base.Ui32(x)))
	ab = i(*B(p.Add(a, v(u(c))+49)))
	if ab&x == 0 {
		goto c
	}
	ac = *I(p.Add(a, u(c)))
	ad = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, ac, i(116), 4))), u(ad))
	ae = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(c))+48)) = ae & -257
c:
	af = *I(p.Add(a, v(u(c))+12))
	ag = *I(p.Add(a, u(c)))
	Fn56964(m, X, l0, l2, af, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	if r != 0 {
		c = r
		goto g
	}
f:
	m.G0 = d + 48
	return
b:
	return
d:
	L = 0
	goto e
}
func Fn57053(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var k, e, f, l, r, s, n, t, w, x, o, y, z, A i
	var c, q, h, g, d, b j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	e = *I(p.Add(a, v(u(l1))+24))
	if u(e) <= u(k) {
		f = k
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = e
	f = e
d:
	c = -1
	l = l4 & 24
	if l == 0 {
		b = c
		goto a
	}
	if l3 != 1 {
		goto e
	}
	if l == 24 {
		b = c
		goto a
	}
e:
	q = 0
	if f == 0 {
		h = q
		goto f
	}
	r = *I(p.Add(a, v(u(l1))+32))
	s = i(*S(p.Add(a, v(u(l1))+43)))
	if s < 0 {
		goto g
	}
	n = l1 + 32
h:
	h = base.I64_extend_i32_s(f - n)
f:
	switch l3 {
	case 0:
		g = q
		goto b
	case 1:
		goto i
	case 2:
		goto j
	default:
		b = c
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*J(p.Add(a, u(l0))) = 0
	return
g:
	n = r
	goto h
b:
	d = g + l2
	if d < 0 {
		b = c
		goto a
	}
	if h < d {
		b = c
		goto a
	}
	o = l4 & 8
	if d == 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	y = *I(p.Add(a, v(u(l1))+12))
	if y == 0 {
		b = c
		goto a
	}
k:
	if l4&16 == 0 {
		goto c
	}
	if e == 0 {
		b = c
		goto a
	}
c:
	if o == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+16)) = f
	z = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = z + base.I32_wrap_i64(d)
l:
	if l4&16 == 0 {
		goto m
	}
	A = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+24)) = A + base.I32_wrap_i64(d)
m:
	b = d
	goto a
j:
	g = h
	goto b
i:
	if l4&8 != 0 {
		t = *I(p.Add(a, v(u(l1))+12))
		w = *I(p.Add(a, v(u(l1))+8))
		g = base.I64_extend_i32_s(t - w)
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+20))
	g = base.I64_extend_i32_s(e - x)
	goto b
}
func Fn57163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, z, k, A, C, S, T, l, n, d, V, W, X, Y, D, Z i
	var E, aa, F, ab, f, o, ac, ad, G, J, ae, af, K, L, ag, g i
	var q, ah, ai, N, h, r, O, s, P, t, aj, ak, w, x, c, Q i
	var R, al, am, an, ao, ap, y i
	var aq, ar j
	e = l1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	aq = j(*U(p.Add(a, v(u(k))+28)))
	if v(base.I64_extend_i32_u(A)+48) <= v(aq) {
		l = k
		n = A
		goto f
	}
	C = Fn59052(m, z, 48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	l = C
	n = T
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 48
	d = l + n
	base.MemoryFill(m, d, i(0), i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = d + 28
	*I(p.Add(a, v(u(d))+2)) = 65537
	*I(p.Add(a, v(u(l0))+4)) = d
	Fn53946(m, d, l2, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	X = *I(p.Add(a, v(u(l2))+20))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 64, 4)))
	D = Y + i(u(W^-1)>>6)&1*24
	Z = i(*B(p.Add(a, v(u(l2))+32)))
	if Z&64 == 0 {
		goto g
	}
	E = -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	F = aa & 1023
	if F == 0 {
		h = E
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	f = ab
	o = 0
h:
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 2))))
	if ac&4095 != 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if ad != D {
		goto c
	}
	r = o
d:
	O = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	ar = j(*U(p.Add(a, v(u(s))+28)))
	if v(base.I64_extend_i32_u(P)+8) <= v(ar) {
		w = P
		x = s
		goto e
	}
	t = Fn59052(m, O, 8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if t != 0 {
		goto i
	}
	c = 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(e)
	Q = 0
	*I(p.Add(a, u(c))) = Q
	R = 8
	al = i(u(e) >> (uint(R) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(al)
	am = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+5)) = b(am)
	an = i(u(e) >> 24)
	*B(p.Add(a, v(u(c))+4)) = b(an)
	ao = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	y = ap + r*20
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = R
	*B(p.Add(a, v(u(y))+4)) = b(Q)
	*I(p.Add(a, u(y))) = c
	return
b:
	return
k:
	r = q
	goto d
a:
	r = h
	goto d
g:
	J = -1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 47, 1))))
	if af&4 != 0 {
		goto l
	}
	K = 10
m:
	L = i(u(ae)>>(uint(K)%32)) & 1023
	if L == 0 {
		h = J
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	g = ag
	q = 0
n:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D != ah {
		goto o
	}
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 2))))
	if ai&4095 == 0 {
		goto k
	}
o:
	N = q + 1
	if L != N {
		g = g + 12
		q = N
		goto n
	}
	h = J
	goto a
c:
	G = o + 1
	if F != G {
		f = f + 12
		o = G
		goto h
	}
	h = E
	goto a
l:
	K = 20
	goto m
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4))) = w + 8
	c = x + w
	goto j
i:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	w = ak
	x = t
	goto e
}
func Fn57213(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var t, w, H, x, h, K, L, N j
	var O, d, y, z, e, A, l, B, n, o, P, q, Q, R, f, b i
	var T, r, C, g, D, U, E, c, F, V, s, G, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag i
	t = 0
	O = m.G0
	d = O - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = l1 + 8
	if y == z {
		h = t
		goto d
	}
	w = t
	e = y
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if A == 0 {
		goto f
	}
	l = A
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if B != 0 {
		l = B
		goto g
	}
	q = l
h:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	x = H + w
	if q != z {
		w = x
		e = q
		goto e
	}
	h = x
d:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if v(K) < v(h) {
		goto i
	}
	Fn57216(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18469104, 8))) = h
	*J(p.Add(a, k[35])) = l2
	L = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, 0, 18469112, 8))) = L
	f = *I(p.Add(a, k[36]))
	if f == R {
		goto b
	}
	b = Fn9646(m, d+4, 469157)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = f + 100
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 4, 4)))
	if C == 0 {
		goto c
	}
	g = C
	D = r
j:
	U = Fn15126(m, g+16, b)
	a = m.M
	E = base.I32_extend8_s(U)
	if E < 0 {
		goto k
	}
	c = g
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(E)>>29)&4)), 0, 4)))
	if F != 0 {
		g = F
		D = c
		goto j
	}
	if c == r {
		goto c
	}
	V = Fn15126(m, b, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(V) {
		s = c
		goto m
	}
c:
	s = r
m:
	if s == f+100 {
		goto n
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	m.T0[X].(func(*base.Module, i))(m, G)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto o
	}
n:
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ae {
		goto b
	}
	af = *I(p.Add(a, u(b)))
	ag = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, af, ag&2147483647)
	a = m.M
b:
	m.G0 = d + 16
	return
i:
	Fn58989(m, 13123, 502953, 392)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = e
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n != P {
		n = o
		goto p
	}
	q = o
	goto h
a:
	return
o:
	Z = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aa {
		goto q
	}
	ab = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
k:
	c = D
	goto l
}
func Fn57405(m *base.Module) {
	a := m.M
	var z, c, A, C, d, D, e, f, o, q, E, g, r, s, t, h i
	var l, w, x, n, F, y, G, H, K, L i
	var N j
	_, _ = C, K
	z = m.G0
	c = z - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 223
	*I(p.Add(a, v(u(c))+8)) = 518255
	N = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = N
	Fn52839(m, 18416128, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18416120, 4))) = 16384
	*J(p.Add(a, k[37])) = -1
	d = Fn9014(m, 67305476)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 16384
	e = 0
b:
	f = d + e
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[38]))), 0, 4))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[39]))), 0, 1))) = b(o)
	base.MemoryFill(m, f+4, i(0), i(4097))
	q = e + 4108
	if q != 67305472 {
		e = q
		goto b
	}
	E = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18416124, 4)))
	*I(p.Add(a, k[40])) = d + 4
	if g == E {
		goto c
	}
	r = g + -4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = s * 4108
	if s == 0 {
		goto d
	}
	h = t
e:
	l = g + h
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+-8)), 0, 4))) = w
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))) = b(w)
	base.MemoryFill(m, l+-4108, i(0), i(4097))
	x = h + -4108
	if x != 0 {
		h = x
		goto e
	}
d:
	Fn9020(m, r, t+4)
	a = m.M
c:
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(18416128), 4))), u(n))
	F = base.AtomicLoad32_8u(m, n, i(18416156))
	if F != 1 {
		goto f
	}
	y = 0
	base.AtomicStore32_8(m, y, i(18416156), y)
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18416132, 4)))
	Fn57688(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[30])) = L + 1
f:
	m.G0 = c + 16
	return
a:
	return
}
func Fn57465(m *base.Module) {
	a := m.M
	var R, y, z, j, S, A, T, B, l, C, d, e, D, U, n, E i
	var V, F, W, G, H, b, J, X, K, Y, Z, o, aa, ab, L, c i
	var N, O, f, g, q, P, r, Q, s, t, ac, w, ad, ae, h, x i
	_ = R
	R = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18407728, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18407732, 4)))
	if y == z {
		goto c
	}
	j = y
d:
	Fn54568(m, j, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	A = j + 20
	if A != z {
		j = A
		goto d
	}
c:
	T = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 160, 4)))
	if l == T {
		o = B
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if C == 0 {
		b = l
		goto e
	}
	d = C
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if e == 0 {
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn59059(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	n = D
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, e, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if E != 0 {
		n = E
		goto i
	}
h:
	*I(p.Add(a, v(u(d))+12)) = 0
g:
	F = *I(p.Add(a, u(d)))
	if F != 0 {
		d = F
		goto f
	}
	W = 0
	G = *I(p.Add(a, k[41]))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 160, 4)))
	if H == W {
		o = G
		goto b
	}
	b = H
e:
	J = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn57495(m, b, X)
	a = m.M
	K = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = J
	if K == J {
		goto j
	}
	Y = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, K, Y<<2)
	a = m.M
j:
	Fn9058(m, b)
	a = m.M
	Z = *I(p.Add(a, k[41]))
	o = Z
b:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	Fn9058(m, aa)
	a = m.M
	ab = 0
	L = *I(p.Add(a, k[41]))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 172, 4)))
	if c == ab {
		h = L
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = c + 4
	if N == O {
		goto l
	}
	f = N
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if g == 0 {
		goto n
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if q == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = q
	Fn9058(m, q)
	a = m.M
o:
	Fn9058(m, g)
	a = m.M
n:
	P = *I(p.Add(a, v(u(f))+4))
	if P == 0 {
		goto p
	}
	r = P
q:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Q != 0 {
		r = Q
		goto q
	}
	w = r
r:
	if w != O {
		f = w
		goto m
	}
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57462(m, c, ad)
	a = m.M
	Fn9058(m, c)
	a = m.M
	ae = *I(p.Add(a, k[41]))
	h = ae
k:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 172, 4))) = x
	*I(p.Add(a, v(u(h))+160)) = x
	*I(p.Add(a, v(u(h))+76)) = x
	return
a:
	return
p:
	s = f
s:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != ac {
		s = t
		goto s
	}
	w = t
	goto r
}
func Fn60580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, s, t, w, x, y, z, c, A, B, C, D, h, k i
	var l, n, o, E, F, G, K, L, d, N, O, P, Q, q, r, b i
	var R, S j
	e = 1
	if l1 < e {
		goto d
	}
	f = l1 + 1
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if g < s {
		c = g
		goto f
	}
	R = *J(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	x = m.T0[w].(func(*base.Module, i, j, i) i)(m, l0, R, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+40))
	c = z
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(A+c<<1)), 0, 2))))
	if B&63488 != 55296 {
		goto g
	}
	C = Fn60581(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto b
	}
h:
	h = 1
	k = f + -1
	if h < k {
		f = k
		goto e
	}
	b = h
c:
	return b
b:
	return 0
d:
	if -1 < l1 {
		b = e
		goto c
	}
	l = l1
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if 0 < n {
		d = n
		goto j
	}
	o = 0
	S = *J(p.Add(a, v(u(l0))+32))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, j, i) i)(m, l0, S, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if G == 0 {
		b = o
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+40))
	d = L
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(N+d<<1+-2)), 0, 2))))
	if O&63488 != 55296 {
		goto k
	}
	P = Fn60582(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
l:
	q = 1
	r = l + q
	if r != 0 {
		l = r
		goto i
	}
	b = q
	goto c
a:
	return 0
g:
	*I(p.Add(a, v(u(l0))+40)) = c + 1
	goto h
k:
	*I(p.Add(a, v(u(l0))+40)) = d + -1
	goto l
}
func Fn60640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, o, D, E, d, q, e, f, F, r, g, s i
	var h, G, H, j, c, k, l, t, J, w, x, K, y, n, L, N i
	_ = H
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = Fn60626(m, l0, A+1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if o == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	m.T0[o].(func(*base.Module, i))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	if q != 0 {
		goto e
	}
	n = 0
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+n<<2)), 0, 4))) = d
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = N + 1
	goto b
a:
	return
e:
	e = 0
	f = q
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = 2
	g = base.I32_div_s(f+e, r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F+g<<(uint(r)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = s
	*I(p.Add(a, v(u(b))+4)) = s
	*I(p.Add(a, u(b))) = d
	h = m.T0[l2].(func(*base.Module, i, i) i)(m, b+4, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = base.B2i32(0 < h)
	if 0 < h {
		goto g
	}
	j = g + 1
h:
	if 0 < h {
		goto i
	}
	c = f
j:
	if j != c {
		e = j
		f = c
		goto f
	}
	k = *I(p.Add(a, v(u(l0))+4))
	if k <= c {
		n = c
		goto c
	}
	l = k << 2
	t = k
k:
	J = *I(p.Add(a, v(u(l0))+12))
	w = J + l
	x = -4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = K
	y = t + -1
	if c < y {
		l = l + x
		t = y
		goto k
	}
	n = c
	goto c
g:
	j = e
	goto h
i:
	c = g
	goto j
}
func Fn60662(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	n := m.M
	var d, e, o, q, f, a, b, r, g, h, s, t i
	var w, E, x, y, k, F, l, z, G, A, c, C, D j
	if l1 == 0 {
		c = l0
	} else {
		d = l2 & 31
		if 8 <= u(d) {
			w = l0
			e = l1
			o = d
			for {
				E = *J(p.Add(n, base.MemoryEA(m, v(u(e)), 0, 8)))
				x = -7046029288634856825
				y = base.I64_rotl(base.I64_rotl(E*-4417276706812531889, j(31))*x^w, j(27))*x + -8796714831421723037
				q = e + 8
				f = o + -8
				if 7 < u(f) {
					w = y
					e = q
					o = f
					continue
				}
				break
				break
			}
			k = y
			a = f
			b = q
		} else {
			k = l0
			a = d
			b = l1
		}
		if 4 <= u(a) {
			F = j(*U(p.Add(n, base.MemoryEA(m, v(u(b)), 0, 4))))
			l = base.I64_rotl(F*-7046029288634856825^k, j(23))*-4417276706812531889 + 1609587929392839161
			r = b + 4
			g = a + -4
		} else {
			l = k
			r = b
			g = a
		}
		if g == 0 {
			c = l
		} else {
			z = l
			h = r
			s = g
			for {
				G = j(*B(p.Add(n, base.MemoryEA(m, v(u(h)), 0, 1))))
				A = base.I64_rotl(G*2870177450012600261^z, j(11)) * -7046029288634856825
				t = s + -1
				if t != 0 {
					z = A
					h = h + 1
					s = t
					continue
				}
				break
				break
			}
			c = A
		}
	}
	C = (j(v(c)>>33) ^ c) * -4417276706812531889
	D = (j(v(C)>>29) ^ C) * 1609587929392839161
	return j(v(D)>>32) ^ D
}
func Fn61067(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var e, z, A, g, C, b, E, h, G, K, k, l i
	var L, N, O, P, Q, R, V, W, X, Y, c, n, o, q j
	var r, s, t f
	var w, x, y d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 412, 4)))
	A = *I(p.Add(a, v(u(e))+308))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+A*68+-36)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	b = l1 + C
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))))
	switch E + -2 {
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
	default:
		q = 0
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	}
n:
	return q
a:
	n = 0
	if n < c {
		goto o
	}
	o = n
p:
	q = o
	goto n
m:
	Y = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = Y
	goto a
j:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	return X
i:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	c = W
	goto a
f:
	w = d(0)
	x = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_le(x, w) != 0 {
		goto q
	}
	y = x
r:
	return base.I64_trunc_sat_f64_u(y)
e:
	r = f(0)
	s = *F(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if base.F32_le(s, r) != 0 {
		goto s
	}
	t = s
t:
	return base.I64_trunc_sat_f32_u(t)
l:
	R = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	V = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	return R | V<<16
k:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	G = i(*B(p.Add(a, u(b))))
	K = i(*B(p.Add(a, v(u(b))+1)))
	k = h&255<<16 | G | K<<8
	if h < 0 {
		goto u
	}
	l = k
v:
	c = base.I64_extend_i32_s(l)
	goto a
h:
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	return Q
d:
	P = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	c = P
	goto a
g:
	O = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	return O
c:
	N = j(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = N
	goto a
b:
	L = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	return L
u:
	l = k | -16777216
	goto v
s:
	t = r
	goto t
q:
	y = w
	goto r
o:
	o = c
	goto p
}
func Fn61082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, e, q, c, r, s, t, w, d, x, g, f, y, z, A, C i
	var D, E, j, F, l, G, n, J, K, L, N, O, P, Q, R, S i
	var T, V, W, X, Y, Z, aa, ab i
	_, _, _, _, _ = K, R, W, Z, ab
	o = l0
	e = l3
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18527620, 4)))
	if r != 1 {
		goto b
	}
	s = *I(p.Add(a, k[42]))
	d = s
c:
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(x)
	*B(p.Add(a, v(u(c))+5)) = b(o)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(e)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	*B(p.Add(a, v(u(c))+7)) = b(g)
	f = 8
	y = i(u(e) >> (uint(f) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(y)
	z = i(u(g) >> (uint(f) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(z)
	*B(p.Add(a, v(u(c))+11)) = b(d)
	A = i(u(d) >> (uint(f) % 32))
	*B(p.Add(a, v(u(c))+10)) = b(A)
	C = i(u(d) >> 16)
	*B(p.Add(a, v(u(c))+9)) = b(C)
	D = i(u(d) >> 24)
	*B(p.Add(a, v(u(c))+8)) = b(D)
	E = m.G1
	j = E + 496
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = 18400732
	G = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if G&15 != 0 {
		goto d
	}
	n = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if J == n {
		goto e
	}
d:
	K = Fn9547(m, l, 0)
	a = m.M
e:
	L = *I(p.Add(a, k[43]))
	N = Fn61012(m, L, 1, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	Q = *I(p.Add(a, k[43]))
	R = Fn52246(m, Q, c+5, 11, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	V = *I(p.Add(a, k[43]))
	W = Fn52246(m, V, l2, e, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	Y = *I(p.Add(a, k[43]))
	Z = Fn61012(m, Y, 2, 32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = Fn9550(m, 18400732)
	a = m.M
	*I(p.Add(a, u(j))) = F
	m.G0 = c + 16
	return
b:
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+376)), 0, 4)))
	d = w
	goto c
a:
	return
}
func Fn61083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, f, o, c, q, r, s, t, d, g, e, w, x, y, z, A i
	var C, h, D, j, E, l, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, V, W, X, Y i
	_, _, _, _, _ = G, O, S, W, Y
	n = l0
	f = l4
	o = m.G0
	c = o - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18527620, 4)))
	if q != 1 {
		goto b
	}
	r = *I(p.Add(a, k[42]))
	d = r
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(n)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 1))) = b(g)
	e = 8
	w = i(u(g) >> (uint(e) % 32))
	*B(p.Add(a, v(u(c))+8)) = b(w)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))) = b(d)
	x = i(u(d) >> (uint(e) % 32))
	*B(p.Add(a, v(u(c))+12)) = b(x)
	y = i(u(d) >> 16)
	*B(p.Add(a, v(u(c))+11)) = b(y)
	z = i(u(d) >> 24)
	*B(p.Add(a, v(u(c))+10)) = b(z)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(f)
	A = i(u(f) >> (uint(e) % 32))
	*B(p.Add(a, v(u(c))+14)) = b(A)
	C = m.G1
	h = C + 496
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = 18400732
	E = i(*B(p.Add(a, base.MemoryEA(m, 18400732, 0, 1))))
	if E&15 != 0 {
		goto d
	}
	l = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if F == l {
		goto e
	}
d:
	G = Fn9547(m, j, 0)
	a = m.M
e:
	H = *I(p.Add(a, k[43]))
	J = Fn61012(m, H, 1, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, k[43]))
	O = Fn52246(m, N, c+7, 9, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	Q = 0
	R = *I(p.Add(a, k[43]))
	S = Fn52246(m, R, l2, l3, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	if J != 0 {
		goto g
	}
	V = *I(p.Add(a, k[43]))
	W = Fn61012(m, V, 2, 32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
g:
	Y = Fn9550(m, 18400732)
	a = m.M
	*I(p.Add(a, u(h))) = D
	m.G0 = c + 16
	return
b:
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+376)), 0, 4)))
	d = t
	goto c
a:
	return
}
func Fn61231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, b, f, g, h, q, r, s, t, w, x, y, z, A, B i
	var C, D, E, F, d, j, k, l, G, H, K, L, N, n, e i
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	f = 1
	g = l2 << 2
	if l2 != 0 {
		goto c
	}
	h = 0
d:
	Fn61237(m, l1, l1+g, c+12, h, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4)))
	if r != 0 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	t = Fn52143(m, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+960))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 708, 4)))
	A = Fn52065(m, l4, t, 770387, 65536, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		e = f
		goto b
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8))) = base.I64_extend_i32_u(l2)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = *I(p.Add(a, u(l4)))
	F = *I(p.Add(a, v(u(l4))+28))
	*J(p.Add(a, u(l3))) = base.I64_extend_i32_s(D + E - F)
	if l2 == 0 {
		goto f
	}
	d = l1
	j = g
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, v(u(l4))+40))
	G = *I(p.Add(a, v(u(l4))+44))
	if u(G) < u(l+b) {
		goto h
	}
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, l, k, b)
i:
	H = *I(p.Add(a, v(u(l4))+40))
	*I(p.Add(a, v(u(l4))+40)) = H + b
j:
	n = j + -4
	if n != 0 {
		d = d + 4
		j = n
		goto g
	}
f:
	e = 0
b:
	m.G0 = c + 16
	return e
c:
	h = 62 - base.I32_clz(l2)<<(uint(f)%32)
	goto d
a:
	return 0
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 92, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, l4, k, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto j
	}
	e = 1
	goto b
}
func Fn61689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, o, F, q, d, G, K, r, s, L, N, e, f, c, g, t i
	var w, h, k, l, x, y, O, z, P, n, A, Q, C, D i
	var R j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = *I(p.Add(a, v(u(l0))+16))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 14, 2))))
	if u(E) < u(F) {
		D = -1
		goto b
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(q)
	d = *I(p.Add(a, v(u(l0))+20))
	G = *I(p.Add(a, u(o)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if K != 0 {
		goto c
	}
	e = q
	f = 2
a:
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 2))))
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, l3, d+f, c)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
	g = c
e:
	if g < 8 {
		h = l3 + c&7
		goto f
	}
	t = g + -8
	w = t + l3
	R = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	if R == 2314885530818453536 {
		g = t
		goto e
	}
	h = w + 8
f:
	k = h
	l = h - l3
g:
	if u(k) <= u(l3) {
		goto h
	}
	x = -1
	y = k + x
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if O == 32 {
		k = y
		l = l + x
		goto g
	}
h:
	*I(p.Add(a, u(l4))) = l
	z = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = z + 24
	P = *I(p.Add(a, v(u(l0))+20))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 14, 2))))
	*I(p.Add(a, v(u(l0))+20)) = P + n
	A = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = A - n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = Q + 1
	if A == n {
		goto i
	}
	C = 0
j:
	D = C
b:
	return D
c:
	r = 3
	s = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if L == 0 {
		e = s
		f = r
		goto a
	}
	N = 1
	*B(p.Add(a, u(l2))) = b(N)
	e = s
	f = r
	goto a
i:
	C = l1
	goto j
}
func Fn61781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, L, N, f, O, aO, o, P, aP, Q, q, h, l, R, S, T i
	var V, W, X, Y, Z, aa, ab, aQ, y, aR, aS, ac, e, z, ad, ae i
	var aT, c, aU, af, ag, ah, aV, g, aW, r, ai, A, aj, ak, al, C i
	var am, an, s, t, n, ao, ap, aq, ar, as, at, aX, au, av, D, aY i
	var w, aw, aZ, a0, a1, a2, a3, a4 i
	var E, ax, a5, a6, a7, a8, ay, a9, az, F, ba, aA, aB, G, bb, bc j
	var bd, be, aC, bf, aD, bg, H, bh, bi, bj, bk, aE, bl, aF, bm, bn j
	var bo, bp, bq, br, aG, d, aH, bs, aI, aJ, aK, bt, bu, bv, aL, aM j
	var bw, x, K j
	_, _ = aU, aW
	aN = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if L == aN {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = N
j:
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	O = f + 32
	if u(O) < u(N+L<<5) {
		f = O
		goto j
	}
i:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if aO != 1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if o == 0 {
		goto b
	}
	P = 0
	aP = *I(p.Add(a, k[44]))
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if Q == P {
		goto b
	}
	q = P
k:
	h = o + q
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	if ax == 0 {
		goto l
	}
	l = aP + q
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l))) = a5 + ax
	R = 8
	S = l + R
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	T = h + R
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(S))) = a6 + a7
	V = 16
	W = l + V
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	X = h + V
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	if v(a8) <= v(ay) {
		goto m
	}
	*J(p.Add(a, u(W))) = ay
m:
	Y = 24
	Z = l + Y
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = h + Y
	az = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	if v(az) <= v(a9) {
		goto n
	}
	*J(p.Add(a, u(Z))) = az
n:
	F = 0
	*J(p.Add(a, u(h))) = F
	*J(p.Add(a, u(T))) = F
	*J(p.Add(a, u(X))) = -1
	*J(p.Add(a, u(aa))) = F
l:
	ab = q + 32
	if u(o+ab) < u(o+Q<<5) {
		q = ab
		goto k
	}
b:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if aQ != 1 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if y == 0 {
		goto c
	}
	aR = 0
	aS = *I(p.Add(a, k[45]))
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if ac == aR {
		goto c
	}
	e = y
	z = aS
o:
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if ba == 0 {
		goto p
	}
	Fn61867(m, z, e)
	a = m.M
	aA = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = aA
	*J(p.Add(a, u(e))) = aA
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	base.MemoryFill(m, e+24, i(0), i(192))
p:
	ad = 216
	ae = e + ad
	if u(ae) < u(y+ac*216) {
		e = ae
		z = z + ad
		goto o
	}
c:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if aT != 1 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto d
	}
	aU = 18699840
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	G = *J(p.Add(a, u(c)))
	if aB == 0-G {
		goto d
	}
	if G == 0 {
		H = aB
		goto q
	}
	bb = *J(p.Add(a, base.MemoryEA(m, 18699840, 0, 8)))
	*J(p.Add(a, k[46])) = bb + G
	bc = *J(p.Add(a, base.MemoryEA(m, 18699840, 8, 8)))
	bd = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, k[47])) = bc + bd
	be = *J(p.Add(a, base.MemoryEA(m, 18699840, 16, 8)))
	aC = *J(p.Add(a, v(u(c))+16))
	if v(be) <= v(aC) {
		goto r
	}
	*J(p.Add(a, k[48])) = aC
r:
	bf = *J(p.Add(a, base.MemoryEA(m, 18699840, 24, 8)))
	aD = *J(p.Add(a, v(u(c))+24))
	if v(aD) <= v(bf) {
		goto s
	}
	*J(p.Add(a, k[49])) = aD
s:
	bg = *J(p.Add(a, v(u(c))+32))
	H = bg
q:
	if H == 0 {
		goto e
	}
	bh = *J(p.Add(a, base.MemoryEA(m, 18699840, 32, 8)))
	*J(p.Add(a, k[50])) = bh + H
	bi = *J(p.Add(a, base.MemoryEA(m, 18699840, 40, 8)))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*J(p.Add(a, k[51])) = bi + bj
	bk = *J(p.Add(a, base.MemoryEA(m, 18699840, 48, 8)))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(bk) <= v(aE) {
		goto t
	}
	*J(p.Add(a, k[52])) = aE
t:
	bl = *J(p.Add(a, base.MemoryEA(m, 18699840, 56, 8)))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if v(aF) <= v(bl) {
		goto e
	}
	*J(p.Add(a, k[53])) = aF
e:
	bm = *J(p.Add(a, base.MemoryEA(m, 18699840, 64, 8)))
	af = c + 64
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, k[54])) = bm + bn
	bo = *J(p.Add(a, base.MemoryEA(m, 18699840, 72, 8)))
	ag = c + 72
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, k[55])) = bo + bp
	bq = *J(p.Add(a, base.MemoryEA(m, 18699840, 80, 8)))
	ah = c + 80
	br = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	*J(p.Add(a, k[56])) = bq + br
	aG = -1
	*J(p.Add(a, v(u(c))+16)) = aG
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = d
	*J(p.Add(a, u(c))) = d
	*J(p.Add(a, v(u(c))+24)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = d
	*J(p.Add(a, u(af))) = d
	*J(p.Add(a, u(ag))) = d
	*J(p.Add(a, u(ah))) = d
	*J(p.Add(a, v(u(c))+48)) = aG
d:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if aV != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		goto a
	}
	aW = 18699968
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if r == 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aH = 0
	A = ai
	aj = r
u:
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aI = bs + aH
	ak = aj + -1
	if ak != 0 {
		aH = aI
		A = A + 32
		aj = ak
		goto u
	}
	if aI == 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, 18699968, 4, 4)))
	if al == 0 {
		goto f
	}
	C = *I(p.Add(a, k[57]))
	if C == 0 {
		goto f
	}
	if u(r) < u(C) {
		goto v
	}
	am = C
w:
	an = am
	s = 0
x:
	t = ai + s
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8)))
	if aJ|aK == 0 {
		goto g
	}
	n = al + s
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(n))) = bt + aJ
	ao = n + 8
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, u(ao))) = bu + aK
	ap = 16
	aq = n + ap
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(t+ap)), 0, 8)))
	if v(bv+-1) < v(aL) {
		goto y
	}
	*J(p.Add(a, u(aq))) = aL
y:
	ar = 24
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(t+ar)), 0, 8)))
	as = n + ar
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	if v(aM) <= v(bw) {
		goto g
	}
	*J(p.Add(a, u(as))) = aM
g:
	at = an + -1
	if at != 0 {
		an = at
		s = s + 32
		goto x
	}
	aX = *I(p.Add(a, u(g)))
	if aX == 0 {
		goto a
	}
f:
	au = 0
	av = au
	D = au
z:
	aY = *I(p.Add(a, v(u(g))+4))
	w = aY + D
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(w+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = x
	aw = av + 1
	aZ = *I(p.Add(a, u(g)))
	if u(aw) < u(aZ) {
		av = aw
		D = D + 32
		goto z
	}
a:
	a0 = i(*B(p.Add(a, u(l0))))
	if a0 != 1 {
		goto h
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	if a1 == 0 {
		goto h
	}
	a2 = Fn61783(m, l0)
	a = m.M
	a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18695460), 4)))))
	Fn61875(m, l1, a2, a3)
	a = m.M
h:
	a4 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))) = b(a4)
	base.MemoryFill(m, l0+40, i(0), i(392))
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+720)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+712)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 8))) = K
	return
v:
	am = r
	goto w
}
func Fn62721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, o, q, r, f, s, k, l, t, w, x, y, z i
	var A, C, d, D, E, F, G, n i
	var K j
	_, _ = A, F
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto d
	}
	c = h
	e = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = o
g:
	l = k & 65535
	switch l {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		d = l0 + 392
		goto a
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n != 0 {
		c = n
		e = e + 4
		goto e
	}
d:
	return 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(u(f)>>3))), 0, 1))))
	if i(u(s)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, K, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 424
	goto a
l:
	d = l0 + 416
	goto a
k:
	d = l0 + 408
	goto a
j:
	d = l0 + 400
	goto a
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
h:
	Fn63357(m, l0+24, l, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
c:
	return 0
}
func Fn63182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, o, q, r, f, s, k, l, t, w, x, y, z i
	var A, C, d, D, E, F, G, n i
	var K j
	_, _ = A, F
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if h == g {
		goto d
	}
	c = h
	e = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = o
g:
	l = k & 65535
	switch l {
	case 0, 1:
		goto h
	case 2:
		goto i
	case 3:
		d = l0 + 392
		goto a
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	default:
	}
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if n != 0 {
		c = n
		e = e + 4
		goto e
	}
d:
	return 0
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(u(f)>>3))), 0, 1))))
	if i(u(s)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, c, K, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 424
	goto a
l:
	d = l0 + 416
	goto a
k:
	d = l0 + 408
	goto a
j:
	d = l0 + 400
	goto a
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
h:
	Fn63357(m, l0+24, l, c)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
c:
	return 0
}
func Fn63536(m *base.Module, l0 int32) int32 {
	var e u
	a := m.M
	var f, S, T, g, h, w, V, W, d, X, x, k, Y, y, Z, l i
	var c, aa, ab, n, z, ac, o, ad, ae, af, ag, b, A, q, ah, ai i
	var aj, C, D, ak, al, E, am, an, F, G, ao, ap, aq, ar, H, as i
	var at, au, K, L, N, av, O, r, P, aw, Q, s, t, R, ax i
	var ay j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	*I(p.Add(a, v(u(l0))+96)) = f
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+100)) = S
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(T) <= u(f) {
		goto b
	}
	g = f
e:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if h == 0 {
		goto b
	}
	w = g & 255
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(V) <= u(w) {
		goto b
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	d = W + w*3904
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if X&3 != 2 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+100))
	if x == 0 {
		goto a
	}
	k = x
f:
	e++
	if e&8191 == 0 {
		base.SpinRelax()
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(Y) < u(k) {
		goto a
	}
	y = 0
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(18701436), 4)))))
	l = Z + k*192
	c = l + -192
	if c == y {
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-184)), 0, 1))))
	if aa&128 == 0 {
		goto g
	}
	ab = *I(p.Add(a, v(u(l0))+100))
	n = ab + 1
	*I(p.Add(a, v(u(l0))+100)) = n
	if n != 0 {
		k = n
		goto f
	}
a:
	z = 1
	*I(p.Add(a, v(u(l0))+100)) = z
	ac = *I(p.Add(a, v(u(l0))+96))
	o = ac + z
	*I(p.Add(a, v(u(l0))+96)) = o
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if !(u(ad) <= u(o)) {
		g = o
		goto e
	}
b:
	R = 1
	*I(p.Add(a, v(u(l0))+100)) = R
	ax = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = ax + R
	return 137
g:
	ae = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+104)) = ae
	af = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+108)) = af + 1
	ag = m.G0
	b = ag - 64
	m.G0 = b
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ay
	q = l + -168
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if ah != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+32)) = q
c:
	E = 128
i:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q+E)), 0, 4)))
	*I(p.Add(a, v(u(l0))+36)) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11545308
	an = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = an
	F = b + 8
	base.MemoryFill(m, F, i(0), i(56))
	Fn62298(m, b, d)
	a = m.M
	G = 134
	if A&3 != 2 {
		t = G
		goto d
	}
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if A != ao {
		t = G
		goto d
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aq = *I(p.Add(a, v(u(b))+8))
	ar = *I(p.Add(a, v(u(b))+12))
	H = aq - ar
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = ap + H
	as = *I(p.Add(a, v(u(b))+32))
	at = *I(p.Add(a, v(u(b))+16))
	au = *I(p.Add(a, v(u(b))+20))
	K = at - au
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = as + K
	L = 0
	N = *I(p.Add(a, v(u(b))+28))
	av = *I(p.Add(a, v(u(b))+40))
	O = N - av
	if u(N) < u(O) {
		goto j
	}
	r = O
k:
	*I(p.Add(a, v(u(b))+28)) = r
	*I(p.Add(a, v(u(b))+48)) = H - r
	P = *I(p.Add(a, v(u(b))+36))
	aw = *I(p.Add(a, v(u(b))+44))
	Q = P - aw
	if u(P) < u(Q) {
		goto l
	}
	s = Q
m:
	*I(p.Add(a, v(u(b))+36)) = s
	*I(p.Add(a, v(u(b))+56)) = K - s
	base.MemoryCopy(m, l0+40, F, i(56))
	t = L
d:
	m.G0 = b + 64
	return t
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	aj = Fn27273(m)
	a = m.M
	C = *I(p.Add(a, v(u(c))+156))
	if u(aj+-1) < u(ai) {
		goto n
	}
	D = q
o:
	*I(p.Add(a, v(u(l0))+32)) = D
	if C == 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(c))+164))
	al = Fn27273(m)
	a = m.M
	if u(al+-1) < u(ak) {
		E = 136
		goto i
	}
	goto c
n:
	D = C
	goto o
j:
	r = L
	goto k
l:
	s = 0
	goto m
}
func Fn64139(m *base.Module, l0 int32, l1 int32) int32 {
	var G u
	a := m.M
	var q, e, h, c, H, l, K, L, N, r, O, s, t, w, P, Q i
	var x, R, y, z, S, f, n, T, g, V, A, W, X, Y, C, o i
	var Z, D, E, aa, F, d i
	var ab, ac j
	_ = V
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	e = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if u(c) < u(h) {
		d = e
		goto a
	}
	H = *I(p.Add(a, k[58]))
	if u(h+H<<8) <= u(c) {
		d = e
		goto a
	}
	if c == 0 {
		d = e
		goto a
	}
	if (c-h)&255 != 0 {
		d = e
		goto a
	}
	l = c + 24
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if K != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
c:
	z = 128
e:
	ab = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = ab
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = S
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	n = 0
f:
	G++
	if G&8191 == 0 {
		base.SpinRelax()
	}
	T = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+n, i(0), 4)))))
	if g == T {
		goto b
	}
	V = 68
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(A) {
		goto b
	}
	if u(W+X*3904) <= u(f) {
		goto b
	}
	Y = base.I32_rem_u_s(f-A, i(3904))
	if Y == 0 {
		o = f
		goto g
	}
b:
	C = n + 4
	if C != 1024 {
		n = C
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = ac
	D = 0
	E = 1
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))) = b(E)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = D
	if q&3 != 2 {
		d = e
		goto a
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	if q == aa {
		goto j
	}
	F = 134
k:
	d = F
a:
	return d
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	N = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if r != 0 {
		goto l
	}
	s = 0
m:
	t = *I(p.Add(a, v(u(c))+156))
	if u(s+-1) < u(L) {
		goto n
	}
	w = l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = w
	if t == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(c))+164))
	Q = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	if x != 0 {
		goto p
	}
	y = 0
q:
	if u(y+-1) < u(P) {
		z = 136
		goto e
	}
	goto c
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1968, 4)))
	s = O
	goto m
n:
	w = t
	goto o
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = R
	goto q
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	D = Z
	E = 0
	goto i
j:
	F = 0
	goto k
}
func Fn64231(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var d, o, q, e, f, h, r, s, b, t, c, j, w, x, y, k i
	var z, g, A, l, B, C, D, E i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 904, 4)))
	*I(p.Add(a, v(u(l0))+896)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 908, 4)))
	*I(p.Add(a, v(u(l0))+900)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(q) <= u(d) {
		goto a
	}
	e = d
e:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>10)&4194300, i(18576192), 4)))))
	if f == 0 {
		goto a
	}
	h = e & 4095
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(r) <= u(h) {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	b = s + h*704
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if t&3 != 2 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+900))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 404, 4)))
	if 64 < u(j) {
		goto c
	}
	if u(j) <= u(c) {
		goto c
	}
	*I(p.Add(a, v(u(l0))+908)) = c + 1
	w = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+904)) = w
	x = Fn64232(m, l0, b, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	return x
a:
	*I(p.Add(a, v(u(l0))+900)) = 0
	E = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+896)) = E + 1
	return 137
f:
	l = 64
	*I(p.Add(a, v(u(l0))+900)) = l
	*I(p.Add(a, v(u(l0))+908)) = 65
	B = *I(p.Add(a, v(u(l0))+896))
	*I(p.Add(a, v(u(l0))+904)) = B
	C = Fn64232(m, l0, b, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	return C
b:
	k = 0
	*I(p.Add(a, v(u(l0))+900)) = k
	z = *I(p.Add(a, v(u(l0))+896))
	g = z + 1
	*I(p.Add(a, v(u(l0))+896)) = g
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(18576052), 4)))))
	if u(A) <= u(g) {
		goto a
	}
	e = g
	goto e
c:
	if u(c) <= 64 {
		goto f
	}
	goto b
d:
	return 0
}
func Fn64499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, n, e, o, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, f, J, K, g, L, N, O, P, Q, c, R, d i
	var h, j i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 1))))
	if k&16 != 0 {
		goto d
	}
	l = *I(p.Add(a, u(l3)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 376, 4)))
	e = m.T0[n].(func(*base.Module, i) i)(m, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(e)
	if e != 0 {
		goto b
	}
	q = *I(p.Add(a, u(l3)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 15 {
		goto e
	}
	w = *I(p.Add(a, u(l3)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 380, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = A - l1
	*B(p.Add(a, v(u(l0))+3)) = b(y)
	C = *I(p.Add(a, v(u(l3))+4))
	D = *I(p.Add(a, u(l3)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 380, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = C + F - l1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 106, 1))))
	*B(p.Add(a, v(u(l0))+2)) = b(R)
	d = *I(p.Add(a, v(u(l3))+12))
	h = 0
	*B(p.Add(a, u(l0))) = b(base.B2i32(d != h))
	if d != 0 {
		goto f
	}
	j = h
g:
	*I(p.Add(a, v(u(l0))+8)) = j
	return l0
e:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(g)
	L = *I(p.Add(a, u(l3)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 128, 4)))
	O = m.T0[N].(func(*base.Module, i, i) i)(m, l3, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = O
	Q = *I(p.Add(a, v(u(l3))+4))
	c = Q - l1
	goto c
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 156, 4)))
	J = *I(p.Add(a, v(u(l3))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = J - l1
	*B(p.Add(a, v(u(l0))+3)) = b(f)
	K = *I(p.Add(a, v(u(l3))+4))
	c = K + f&255 - l1
	goto c
d:
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(H)
	goto b
a:
	return 0
f:
	j = d - l1
	goto g
}
func Fn64775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, x, j, c, e, k, l, b, y, z, A, B, C, E, G, J i
	var K, L, n, o, q, N, O, P, Q, R, g i
	var r, s d
	var t, w f
	h = 0
	x = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch e + -4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	if e == 15 {
		goto h
	}
	if e != 254 {
		g = h
		goto a
	}
h:
	k = i(*H(p.Add(a, v(u(l1))+2)))
	l = i(*H(p.Add(a, v(u(l0))+2)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if e != 254 {
		n = l
		o = k
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if y != 1 {
		n = l
		o = k
		goto c
	}
	z = *I(p.Add(a, v(u(b))+108))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, b, c, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+8))
	G = *I(p.Add(a, v(u(b))+108))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, b, E, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	n = B
	o = K
c:
	q = 65535
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	P = m.T0[O].(func(*base.Module, i, i, i, i, i) i)(m, b, c, n&q, j, o&q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = P
a:
	return g
d:
	return -1
i:
	if base.F32_lt(t, w) == 0 {
		g = h
		goto a
	}
	goto d
e:
	return 1
f:
	t = *F(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *F(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if base.F32_gt(t, w) == 0 {
		goto i
	}
	goto e
g:
	r = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8)))
	if base.F64_gt(r, s) != 0 {
		goto e
	}
	if base.F64_lt(r, s) != 0 {
		goto d
	}
	g = h
	goto a
b:
	m.ExcPending = 0
	m.G0 = x
	Fn8954(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return 0
}
func Fn65064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var g, a, h, k, c, l, n, o, d, q, r, s, t, w, x, e i
	var y, z, A, f i
	var C, D, E j
	g = m.G0
	a = g - 464
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 52, 4))) = l2
	*I(p.Add(b, v(u(a))+48)) = l1
	*I(p.Add(b, v(u(a))+44)) = l4
	*I(p.Add(b, v(u(a))+40)) = l3
	C = *J(p.Add(b, v(u(a))+48))
	*J(p.Add(b, v(u(a))+8)) = C
	D = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, u(a))) = D
	Fn22975(m, a+56, a+8, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+28)) = 11582000
	*I(p.Add(b, v(u(a))+24)) = 28322
	*I(p.Add(b, v(u(a))+16)) = l5
	k = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = 0
	Fn22995(m, a+32, a+56, k, a+16, c, c, c, c)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	t = *I(p.Add(b, v(u(a))+32))
	w = i(*B(p.Add(b, v(u(a))+36)))
	x = *I(p.Add(b, v(u(a))+28))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(x)), 4, 4)))
	if e == 0 {
		goto c
	}
	y = *I(p.Add(b, v(u(a))+16))
	m.T0[e].(func(*base.Module, i))(m, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
c:
	m.G0 = a + 464
	f = -1
	return (w ^ f | base.B2i32(t == f)) & 1
a:
	return 0
b:
	n = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto e
	}
	q = *I(p.Add(b, v(u(a))+16))
	m.T0[d].(func(*base.Module, i))(m, q)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65131(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, f, g, h, w, j, l, e, x, n, y, o, q, b, r i
	var s, z, c i
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	t = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6348, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	if h == 0 {
		j = l0
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	j = w
c:
	if g == 0 {
		goto b
	}
	l = g + 12
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if x != j {
		l = e
		goto d
	}
	return 1
a:
	return c
b:
	n = *I(p.Add(a, v(u(f))+v(k[59])))
	if h == 0 {
		o = l0
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	o = y
e:
	if n == 0 {
		c = d
		goto a
	}
	q = n + 12
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = 0
	s = base.B2i32(b != r)
	if b == r {
		c = s
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if z != o {
		q = b
		goto f
	}
	c = s
	goto a
}
func Fn65537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, n, K, o, q, g, L, N, r, O, e, P, Q i
	var s, t, R, f, w, x, y i
	var z, A, c, d, B, C, h, D, E, k, l j
	F = m.G0
	b = F - 16
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	n = m.T0[H].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if n == 0 {
		k = z
		l = A
		goto b
	}
	o = l1 + n
	q = *I(p.Add(a, v(u(l0))+64))
	g = l1
	c = z
	d = A
d:
	L = *I(p.Add(a, v(u(l0))+108))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	r = m.T0[N].(func(*base.Module, i, i, i, i) i)(m, l0, b+12, g, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if r < 1 {
		k = c
		l = d
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if u(P) < u(e) {
		f = 65533
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = i(u(e) >> 8)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q+s<<2)), 0, 4)))
	if t != 0 {
		goto e
	}
	w = e
	x = s
f:
	B = 63
	C = 8
	h = (c+d&B)*base.I64_extend_i32_u(w&255) + d<<(uint(C)%64) ^ d
	D = (c+h&B+3)*base.I64_extend_i32_u(x) + h<<(uint(C)%64) ^ h
	E = c + 6
	y = g + r
	if u(y) < u(o) {
		g = y
		c = E
		d = D
		goto d
	}
	k = E
	l = D
b:
	*J(p.Add(a, u(l3))) = l
	*J(p.Add(a, u(l4))) = k
	m.G0 = b + 16
	return
a:
	return
c:
	*I(p.Add(a, v(u(b))+12)) = f
	w = f
	x = i(u(f) >> 8)
	goto f
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+e&255*12)), 8, 4)))
	f = R
	goto c
}
func Fn65588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, g, a, c, t, h, j, k, l, n, o, q, d, r, s, e i
	f = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if l3 == f {
		e = l1
		goto c
	}
	g = l3
	a = l1
d:
	if u(l2) <= u(a) {
		goto a
	}
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	if c <= -1 {
		goto e
	}
	d = 1
b:
	r = a + d
	s = g + -1
	if s != 0 {
		g = s
		a = r
		goto d
	}
	e = r
c:
	return e - l1
a:
	*I(p.Add(b, u(l4))) = base.B2i32(u(a) < u(l2))
	e = a
	goto c
e:
	if 4294967263 < u(c) {
		goto f
	}
	if u(c) < 4294967234 {
		goto a
	}
	if u(l2) < u(a+2) {
		goto a
	}
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if -64 <= t {
		goto a
	}
	d = 2
	goto b
f:
	h = c & 255
	if 4294967279 < u(c) {
		goto g
	}
	if u(l2) < u(a+3) {
		goto a
	}
	j = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 2))))
	if j&49344 != 32896 {
		goto a
	}
	k = h << 12 & 61440
	l = k | j<<6&4032
	if u(l) < 2048 {
		goto a
	}
	n = 3
	if u(l) < 55296 {
		d = n
		goto b
	}
	if u(k) < 57344 {
		goto a
	}
	d = n
	goto b
g:
	if u(l2) < u(a+4) {
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
	if o&-1061109512 != -2139062032 {
		goto a
	}
	q = 4
	if 4293918719 < u(h<<18&1835008|o<<(uint(q)%32)&196608+-1114112) {
		d = q
		goto b
	}
	goto a
	goto a
}
func Fn65613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var z, A, o, e, c, f, d, q, r, C, g, D, L, N, O, h i
	var s, t, w, E, j, k, l, n, F, G, P, H, x, y, Q, R i
	var J, K i
	z = l7 + l6
	if l2 == 0 {
		goto b
	}
	if l6 == 0 {
		goto b
	}
	A = l1 + l2
	o = 255
	e = l1
	c = l7
	f = 1
	d = l8
	q = l6 + -1
c:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if r != l3&o {
		goto d
	}
	C = e + 1
	if C != A {
		g = C
		goto e
	}
d:
	if r == l4&o {
		j = c
		k = f
		l = d
		goto a
	}
	if r == l5&o {
		j = c
		k = f
		l = d
		goto a
	}
	g = e
e:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 14719664, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(L)
	N = i(*B(p.Add(a, u(g))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 14719920, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	if D == 32 {
		goto f
	}
	h = 0
g:
	s = 1
	t = d + s
	w = c + s
	E = g + s
	if E == A {
		j = w
		k = h
		l = t
		goto a
	}
	if q != 0 {
		e = E
		c = w
		f = h
		d = t
		q = q + -1
		goto c
	}
	j = w
	k = h
	l = t
a:
	n = j
	F = l
	G = base.B2i32(k != 0)
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if P&16 != 0 {
		goto i
	}
	H = l6
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = l6
	if n == z {
		goto k
	}
	x = n
	y = F
l:
	Q = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(Q)
	R = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(R)
	J = 1
	K = x + J
	if K != z {
		x = K
		y = y + J
		goto l
	}
k:
	return G
b:
	n = l7
	F = l8
	G = 1
	goto h
f:
	h = f
	goto g
i:
	H = n - l7
	goto j
}
func Fn65625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var D, b, n, E, o, F, G, c, f, d, e, H, J, q, r, s i
	var t, w, h, x, j, K, y, g, L, z, A, k, N, l, B, C i
	D = m.G0
	b = D - 16
	m.G0 = b
	n = l0 + l1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 36, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 108, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	c = l3
	f = 0
	d = l0
d:
	e = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, l5, b+12, c, l3+l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e < 1 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = c + e
	h = f
	x = J
f:
	j = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l2, x, d, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if 0 < j {
		B = j
		C = h
		goto c
	}
	y = j
	g = h
g:
	if y != 0 {
		l = g
		goto b
	}
	L = *I(p.Add(a, v(u(b))+12))
	if L == 63 {
		l = g
		goto b
	}
	z = 63
	*I(p.Add(a, v(u(b))+12)) = z
	A = g + 1
	k = m.T0[o].(func(*base.Module, i, i, i, i) i)(m, l2, z, d, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 < k {
		B = k
		C = A
		goto c
	}
	y = k
	g = A
	goto g
c:
	c = w
	f = C
	d = d + B
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = l
	m.G0 = b + 16
	return d - l0
e:
	if e != 0 {
		goto h
	}
	q = 63
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q
	s = c + 1
	t = q
i:
	w = s
	h = f + 1
	x = t
	goto f
a:
	return 0
h:
	if u(e) < 4294967196 {
		l = f
		goto b
	}
	r = 63
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	s = c - e
	t = r
	goto i
}
func Fn65813(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	n := m.M
	var d, e, o, q, f, a, b, r, g, h, s, t i
	var w, E, x, y, k, F, l, z, G, A, c, C, D j
	if l1 == 0 {
		c = l0
	} else {
		d = l2 & 31
		if 8 <= u(d) {
			w = l0
			e = l1
			o = d
			for {
				E = *J(p.Add(n, base.MemoryEA(m, v(u(e)), 0, 8)))
				x = -7046029288634856825
				y = base.I64_rotl(base.I64_rotl(E*-4417276706812531889, j(31))*x^w, j(27))*x + -8796714831421723037
				q = e + 8
				f = o + -8
				if 7 < u(f) {
					w = y
					e = q
					o = f
					continue
				}
				break
				break
			}
			k = y
			a = f
			b = q
		} else {
			k = l0
			a = d
			b = l1
		}
		if 4 <= u(a) {
			F = j(*U(p.Add(n, base.MemoryEA(m, v(u(b)), 0, 4))))
			l = base.I64_rotl(F*-7046029288634856825^k, j(23))*-4417276706812531889 + 1609587929392839161
			r = b + 4
			g = a + -4
		} else {
			l = k
			r = b
			g = a
		}
		if g == 0 {
			c = l
		} else {
			z = l
			h = r
			s = g
			for {
				G = j(*B(p.Add(n, base.MemoryEA(m, v(u(h)), 0, 1))))
				A = base.I64_rotl(G*2870177450012600261^z, j(11)) * -7046029288634856825
				t = s + -1
				if t != 0 {
					z = A
					h = h + 1
					s = t
					continue
				}
				break
				break
			}
			c = A
		}
	}
	C = (j(v(c)>>33) ^ c) * -4417276706812531889
	D = (j(v(C)>>29) ^ C) * 1609587929392839161
	return j(v(D)>>32) ^ D
}
func Fn66263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, A, C, D, E, n, c, F, G, H, g, h, j, o, q, b i
	var r, J, K, s, d, k, t, L, N, e, f, w, O, P, x, y i
	var z i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if l == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if A != 0 {
		goto a
	}
	z = (l*24 + 15) & 16376
c:
	Fn9018(m, l0, z)
	a = m.M
a:
	return
b:
	C = i(*B(p.Add(a, v(u(l0))+6)))
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if D != 0 {
		goto a
	}
	z = 296
	goto c
d:
	E = *I(p.Add(a, u(l0)))
	n = l0
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n+248)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if F == 0 {
		n = c
		goto e
	}
	G = *I(p.Add(a, u(c)))
	H = i(*B(p.Add(a, v(u(c))+4)))
	g = G
	h = H
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2+248)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 7, 1))))
	if o != 0 {
		s = j
		d = g
		k = h
		t = o
		goto g
	}
	q = j
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(q+248)), 0, 4)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 7, 1))))
	if r == 0 {
		q = b
		goto h
	}
	J = *I(p.Add(a, u(b)))
	K = i(*B(p.Add(a, v(u(b))+4)))
	s = b
	d = J
	k = K
	t = r
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L != 0 {
		goto i
	}
	Fn9018(m, s, (t*24+15)&16376)
	a = m.M
i:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	if u(k) < u(N) {
		x = d
		y = k
		goto j
	}
	e = d
k:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	O = *I(p.Add(a, u(l1)))
	if O != 0 {
		goto l
	}
	Fn9018(m, e, 296)
	a = m.M
l:
	if f == E {
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))))
	if u(P) <= u(w) {
		e = f
		goto k
	}
	x = f
	y = w
j:
	g = x
	h = y + 1
	goto f
}
