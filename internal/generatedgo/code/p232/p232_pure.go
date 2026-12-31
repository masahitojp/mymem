package p232

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p231"
	"sync/atomic"
	p "unsafe"
)

func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, e, w, x, y, z, o, f, b, c, g, h, A, k, d i
	var C, q, D, E, F, G, r, H, s, K i
	var l j
	if l2 == 0 {
		goto d
	}
	n = 0
	if u(l1) < 2 {
		f = n
		goto b
	}
	if l3 != 0 {
		f = n
		goto b
	}
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t != 0 {
		goto e
	}
	e = 92
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2484, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2500, 4)))
	y = *I(p.Add(a, v(u(l0))+12))
	z = i(*B(p.Add(a, v(u(l0))+49)))
	if z&8 != 0 {
		goto g
	}
	o = e
h:
	f = e + w + x + base.B2i32(y == 772) + o
b:
	b = l0 + 68
	c = 0
i:
	if l1 == c {
		goto j
	}
	g = b + -8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c != 0 {
		goto k
	}
	k = l2
l:
	if k != 0 {
		goto m
	}
	d = f
n:
	if A == d {
		goto o
	}
	Fn3734(m, h, 525115, 190)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(g))) = 0
p:
	q = Fn3730(m, d, 525115, 196)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		s = q
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	if u(c) <= u(E) {
		goto q
	}
	*I(p.Add(a, v(u(l0))+988)) = c
q:
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 525115, 205, 234133)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	Fn654(m, l0, -1, 524303, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
e:
	e = 101
	goto f
g:
	o = 0
	goto h
j:
	Fn658(m, l0, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4))) = l1
	return 1
c:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 8))) = l
	*I(p.Add(a, u(g))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 8))) = l
	*I(p.Add(a, u(b))) = d
	b = b + 28
	c = c + 1
	goto i
o:
	if h != 0 {
		s = h
		goto c
	}
	goto p
k:
	k = l3
	goto l
m:
	d = k
	goto n
a:
	return 0
}
func Fn945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, c, o, q, d, r, s, t, e, w, x, y, z i
	var f, A, C, D, E, F, g, G, J, K, L, N, j, O, P i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 1))))
	if n&8 == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c != 256 {
		goto e
	}
	if b != 2 {
		goto f
	}
e:
	if c == 256 {
		goto b
	}
	if b == 0 {
		goto b
	}
f:
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 531317, 803, 502351)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 50, 103, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if x != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531317, 815, 502351)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 10, 133, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	if b == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 531317, 808, 502351)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 50, 103, e, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
g:
	*I(p.Add(a, v(u(l0))+296)) = 1
	C = Fn177(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 531317, 821, 502351)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
h:
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 116, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 1))))
	if L&8 == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+36))
	if N != 256 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 268, 2))))
	P = O + 1
	*H(p.Add(a, v(u(j))+268)) = h(P)
c:
	return 3
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, l, C, n, d, o, q, D, r, e, f, g, E, F, G i
	var H, s, J, h, j, t, w, x, c, K, y, k i
	if l3 != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 522427, 160, 356842)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 222, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
g:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = n & -128
	if l1 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d & 255
h:
	o = 1
	if l3 != o {
		goto i
	}
	if l0 == 0 {
		k = o
		goto b
	}
	q = i(*B(p.Add(a, u(l2))))
	if d&255 == 0 {
		goto j
	}
	D = 0 - q
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(D)
	return 1
a:
	return 0
b:
	return k
i:
	r = i(*B(p.Add(a, u(l2))))
	if r == 0 {
		goto c
	}
	if r != 255 {
		goto d
	}
	e = l3 + -1
	f = l2 + 1
	g = 0
k:
	if e == 0 {
		goto l
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	e = e + -1
	f = f + 1
	g = g | E
	goto k
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(q)
	return 1
e:
	j = l3 - h
	if l0 == 0 {
		k = j
		goto b
	}
	t = i(u(base.I32_extend8_s(n))>>7) & 255
	w = -1
	x = t & 1
	c = j
m:
	if c == 0 {
		goto f
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+h+w+c)), 0, 1))))
	y = x + (K ^ t)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+w+c)), 0, 1))) = b(y)
	x = i(u(y) >> 8)
	c = c + -1
	goto m
d:
	h = 0
	goto e
c:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if d&255 == F&128 {
		goto n
	}
	h = 1
	goto e
l:
	if g == 0 {
		goto d
	}
	goto c
n:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522427, 193, 356842)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 221, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
f:
	k = j
	goto b
	goto f
}
func Fn1606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, c, o, q, r, f, s, g, t, w, x, h, y, z i
	var d, A, j, B, C, D, E, k, F, G, H, J, K, L, N, O i
	var P, Q, R, l i
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = Fn1070(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527284, 124, 433036)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 5, 524301, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	P = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, P, 527284, 152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn1071(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
d:
	m.G0 = b + 16
	return l
c:
	g = Fn1607(m, l1, e, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	if 0 < g {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 527284, 129, 433036)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 5, 524301, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
a:
	return 0
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	d = Fn1025(m, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	j = Fn1149(m, d, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn1151(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < j {
		goto f
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527284, 143, 433036)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 5, 524301, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	G = *I(p.Add(a, v(u(l1))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = Fn4136(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+12))
	N = Fn5646(m, l0, J, 16, c, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		l = 1
		goto d
	}
	goto b
	goto b
}
func Fn2460(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, f, r, g, s, t, h, b, c, d, w, x, y, z, A i
	var B, C, e, D, E, F, j, G, l, H, J, n i
	_, _ = z, J
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 522091, 365, 367880)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 38, 786690, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4)))
	t = Fn9564(m, s)
	a = m.M
	if base.B2i32(t == g) == 0 {
		n = g
		goto c
	}
	h = 17636784
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if b == 0 {
		goto e
	}
	if b != l0 {
		h = b + 100
		goto d
	}
e:
	if b == 0 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4))) = c
g:
	if c == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = d
h:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17636784, 4)))
	if w != l0 {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, k[0])) = x
i:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17636788, 4)))
	if y != l0 {
		goto j
	}
	*I(p.Add(a, k[1])) = c
j:
	z = Fn2434(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 1
k:
	H = *I(p.Add(a, k[2]))
	J = Fn9562(m, H)
	a = m.M
	n = l
c:
	return n
a:
	return 0
f:
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 522091, 132, 367849)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 38, 105, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 522091, 371, 367880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 38, 110, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = e
	goto k
}
func Fn2558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var l, a, n, c, f, o, q, r, g, h, d, j, s, k, t, w i
	var x, e, y, z, A, B, C i
	_, _, _, _, _ = n, q, w, y, B
	l = m.G0
	a = l - 384
	m.G0 = a
	if l3 == 0 {
		goto c
	}
	n = base.B2i32(-1 < l0)
	if -1 < l0 {
		goto e
	}
	c = 2
f:
	f = Fn2559(m, l0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		g = f
		goto g
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 4))) = c
	q = Fn1308(m, a+320, 64, 1412624, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = a + 320
g:
	if l0 < 0 {
		goto h
	}
	h = 8388607
i:
	d = h & l0
	if -1 < l0 {
		goto j
	}
	j = a + 64
	s = Fn9475(m, d, j, 256)
	b = m.M
	if base.B2i32(s == 0) == 0 {
		goto b
	}
	e = j
d:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = e
	*I(p.Add(b, v(u(a))+24)) = l1
	*I(p.Add(b, v(u(a))+20)) = g
	*I(p.Add(b, v(u(a))+16)) = l0
	y = Fn1308(m, l2, l3, 174212, a+16)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9478(m, l2)
	b = m.M
	if A != l3+-1 {
		goto c
	}
	*I(p.Add(b, v(u(a))+12)) = d
	*I(p.Add(b, v(u(a))+8)) = 0
	*I(p.Add(b, v(u(a))+4)) = c
	*I(p.Add(b, u(a))) = l0
	B = Fn1308(m, l2, l3, 34459, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = a + 384
	return
e:
	c = i(u(l0) >> 23)
	goto f
a:
	return
h:
	h = 2147483647
	goto i
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4))) = d & 2139357183
	w = Fn1308(m, a+64, 256, 1412612, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = a + 64
	goto d
j:
	k = Fn2560(m, l0)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto d
	}
	goto b
	goto b
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, j, k, l, n, o, d, q, r, e, s, t, w, x i
	var f, y, z, A, B, b, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 4
	h = *I(p.Add(a, u(l0)))
	j = 252645135
	k = (i(u(g)>>(uint(c)%32)) ^ h) & j
	l = k<<(uint(c)%32) ^ g
	n = 65535
	o = k ^ h
	d = 16
	q = l&n ^ i(u(o)>>(uint(d)%32))
	r = q ^ l
	e = 2
	s = q<<(uint(d)%32) ^ o
	t = 858993459
	w = (i(u(r)>>(uint(e)%32)) ^ s) & t
	x = w ^ s
	f = 8
	y = w<<(uint(e)%32) ^ r
	z = 16711935
	A = (i(u(x)>>(uint(f)%32)) ^ y) & z
	B = A ^ y
	b = 1
	C = A<<(uint(f)%32) ^ x
	D = 1431655765
	E = (i(u(B)>>(uint(b)%32)) ^ C) & D
	*I(p.Add(a, u(l0))) = E ^ C
	*I(p.Add(a, v(u(l0))+4)) = E<<(uint(b)%32) ^ B
	Fn3607(m, l0, l1, b)
	a = m.M
	Fn3607(m, l0, l2, 0)
	a = m.M
	Fn3607(m, l0, l3, b)
	a = m.M
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l0)))
	H = (i(u(F)>>(uint(b)%32)) ^ G) & D
	J = H ^ G
	K = H<<(uint(b)%32) ^ F
	L = (i(u(J)>>(uint(f)%32)) ^ K) & z
	N = L ^ K
	O = L<<(uint(f)%32) ^ J
	P = (i(u(N)>>(uint(e)%32)) ^ O) & t
	Q = P<<(uint(e)%32) ^ N
	R = P ^ O
	S = Q&n ^ i(u(R)>>(uint(d)%32))
	T = S ^ Q
	U = S<<(uint(d)%32) ^ R
	V = (i(u(T)>>(uint(c)%32)) ^ U) & j
	*I(p.Add(a, u(l0))) = V ^ U
	*I(p.Add(a, v(u(l0))+4)) = V<<(uint(c)%32) ^ T
	return
}
func Fn3609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, c, j, k, l, n, o, q, d, r, s, e, t, w, x i
	var y, f, z, A, B, C, b, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T, U, V, W i
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = 4
	j = *I(p.Add(a, u(l0)))
	k = 252645135
	l = (i(u(h)>>(uint(c)%32)) ^ j) & k
	n = l<<(uint(c)%32) ^ h
	o = 65535
	q = l ^ j
	d = 16
	r = n&o ^ i(u(q)>>(uint(d)%32))
	s = r ^ n
	e = 2
	t = r<<(uint(d)%32) ^ q
	w = 858993459
	x = (i(u(s)>>(uint(e)%32)) ^ t) & w
	y = x ^ t
	f = 8
	z = x<<(uint(e)%32) ^ s
	A = 16711935
	B = (i(u(y)>>(uint(f)%32)) ^ z) & A
	C = B ^ z
	b = 1
	D = B<<(uint(f)%32) ^ y
	E = 1431655765
	F = (i(u(C)>>(uint(b)%32)) ^ D) & E
	*I(p.Add(a, u(l0))) = F ^ D
	*I(p.Add(a, v(u(l0))+4)) = F<<(uint(b)%32) ^ C
	Fn3607(m, l0, l3, g)
	a = m.M
	Fn3607(m, l0, l2, b)
	a = m.M
	Fn3607(m, l0, l1, g)
	a = m.M
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, u(l0)))
	J = (i(u(G)>>(uint(b)%32)) ^ H) & E
	K = J ^ H
	L = J<<(uint(b)%32) ^ G
	N = (i(u(K)>>(uint(f)%32)) ^ L) & A
	O = N ^ L
	P = N<<(uint(f)%32) ^ K
	Q = (i(u(O)>>(uint(e)%32)) ^ P) & w
	R = Q<<(uint(e)%32) ^ O
	S = Q ^ P
	T = R&o ^ i(u(S)>>(uint(d)%32))
	U = T ^ R
	V = T<<(uint(d)%32) ^ S
	W = (i(u(U)>>(uint(c)%32)) ^ V) & k
	*I(p.Add(a, u(l0))) = W ^ V
	*I(p.Add(a, v(u(l0))+4)) = W<<(uint(c)%32) ^ U
	return
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, s, t, w, x, e, n, y, o, g, h, z, A, B, c i
	var j, q, C, d, D, k, E, F, r, G, H, J, K, L, N, O i
	var f i
	_, _ = L, O
	l = 0
	b = Fn3719(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		f = l
		goto b
	}
	if l1 != 0 {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	w = Fn9564(m, t)
	a = m.M
	if w == 0 {
		goto d
	}
	f = l
b:
	return f
a:
	return 0
d:
	e = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n != 0 {
		goto h
	}
	o = -1
i:
	if o <= e {
		goto j
	}
	g = *I(p.Add(a, u(b)))
	h = 0
	if g == h {
		c = h
		goto c
	}
	if e < 0 {
		c = h
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z <= e {
		c = 0
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+e<<2)), 0, 4)))
	c = B
c:
	if c == 0 {
		goto k
	}
	j = 0
	q = c
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = C
m:
	if d == 0 {
		goto n
	}
	if l1 != 0 {
		goto o
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if D != l0 {
		goto p
	}
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if j == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = k
r:
	Fn3734(m, d, 530600, 475)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = k
	goto m
f:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17638380, 4))) = x
	goto d
k:
	if l1 != 0 {
		f = 0
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	O = Fn9562(m, N)
	a = m.M
	return 0
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l1 == 0 {
		goto s
	}
	Fn4029(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(b)))
	Fn4778(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn3734(m, b, 530600, 487)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	f = 1
	goto b
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = y
	goto i
n:
	if l1 == 0 {
		goto t
	}
	Fn3734(m, c, 530600, 482)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
t:
	e = e + 1
	goto g
p:
	j = d
	q = d + 12
	goto l
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	goto r
s:
	L = Fn9562(m, r)
	a = m.M
	goto e
	goto e
}
func Fn3908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, h, d, f, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, g, C, D, E, F, G, e i
	c = 0
	if l0 == c {
		e = c
		goto a
	}
	b = Fn3499(m, l0, 18)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if b == 0 {
		e = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	d = l2
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch f + -105 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	switch f {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
b:
	d = d + 8
	goto d
a:
	return e
c:
	return 0
l:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if t == 0 {
		e = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if w == 0 {
		e = c
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if x == 0 {
		e = c
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if y == 0 {
		e = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if z == 0 {
		e = c
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if A == 0 {
		e = c
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if B == 0 {
		e = c
		goto a
	}
	g = Fn4025(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = g
	if g == 0 {
		e = c
		goto a
	}
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+16))
	F = m.T0[E].(func(*base.Module, i, i, i, i, i) i)(m, D, 1121, 1122, 1123, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = base.B2i32(F != 0)
	goto a
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = s
	goto b
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = r
	goto b
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = q
	goto b
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = o
	goto b
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = n
	goto b
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	goto b
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = k
	goto b
m:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	goto b
}
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, o, b, q, r, s, d, t, w, x, f, y, z, A, k, B i
	var C, D, E, F, c, G, H, J, K, l, L, N, O, P, Q, R i
	var n, g, h, S, j i
	e = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q&512 == 0 {
		goto f
	}
	r = Fn2617(m, l0, b+16, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	n = e
g:
	g = 0
	h = n
c:
	Fn3351(m, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h
d:
	m.G0 = b + 80
	return j
b:
	E = Fn3275(m, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = E
	c = Fn3352(m, l4, l3, l5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	n = 0
	goto g
f:
	d = Fn2607(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 525261, 36, 38236)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 524294, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = f
		goto d
	}
a:
	return 0
i:
	z = Fn2621(m, d, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto j
	}
	k = l0
k:
	B = Fn2617(m, k, b+16, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2608(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if B != 0 {
		goto b
	}
	j = 0
	goto d
j:
	k = d
	goto k
h:
	H = Fn3393(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H < 1 {
		goto e
	}
	if l0 != 0 {
		goto l
	}
	l = 0
m:
	L = Fn3371(m, c, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 1 {
		goto e
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = Fn3395(m, c, l1, b+8, b+16, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if !(P < 1) {
		R = *I(p.Add(a, v(u(b))+8))
		*I(p.Add(a, u(l2))) = R
		g = c
		h = 1
		goto c
	}
e:
	g = c
	h = 0
	goto c
l:
	K = *I(p.Add(a, u(l0)))
	l = K
	goto m
}
func Fn4410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, h, F, f, s, t, c, G, H, K, w, l, x, n, k, e i
	var d, y, o, L, N, O, g, P, z, q, A, C, r, Q, R, S i
	var T, U, V, D i
	var W, X, Y j
	E = m.G0
	h = E - 16
	m.G0 = h
	if l1 != 0 {
		goto d
	}
	f = -1
e:
	s = 1
	if s < f {
		goto f
	}
	t = s
g:
	c = Fn3730(m, t*24+8, 529284, 321)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	Fn4800(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	w = K & -2
	*B(p.Add(a, v(u(c))+4)) = b(w)
	l = 0
	if l < f {
		goto i
	}
	x = l
j:
	n = w
	k = l
	e = c + 20
	d = 0
c:
	if x == d {
		goto k
	}
	y = e + -12
	o = 0
	if l1 == o {
		g = o
		goto b
	}
	if d < 0 {
		g = o
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L <= d {
		g = 0
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+d<<2)), 0, 4)))
	g = O
b:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 8))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 8))) = Y
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	z = 1
	q = P&z | n
	*B(p.Add(a, v(u(c))+4)) = b(q)
	A = e + 24
	C = d + z
	r = *I(p.Add(a, u(y)))
	if d == 0 {
		n = q
		k = r
		e = A
		d = C
		goto c
	}
	if r != k {
		n = q
		k = r
		e = A
		d = C
		goto c
	}
	Fn3734(m, c, 529284, 332)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 529284, 333, 62820)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn4439(m, l0, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	Fn2574(m, 55, 108, 1485122, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
h:
	D = 0
l:
	m.G0 = h + 16
	return D
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = F
	goto e
f:
	t = f
	goto g
a:
	return 0
i:
	x = f
	goto j
k:
	*I(p.Add(a, u(c))) = f
	D = c
	goto l
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, L, e, f, c, r, s, N, t, h, w, x, g, y, j, z i
	var A, O, C, P, Q, D, R, k, E, T, U, l, d, V, W, X i
	var Y, F, Z, aa, G, ab, n, J, ac, ad, ae, af, ag, o, K, ah i
	q = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, u(l3))) = L + e
	f = q
	c = q
c:
	if e == f {
		goto d
	}
	r = l0 + f
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if 127 < u(s) {
		t = 0
		goto e
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(s<<1)), 9500240, 2))))
	t = base.B2i32(7&N != 0)
e:
	if t != 0 {
		g = c
		goto a
	}
	h = i(*B(p.Add(a, u(r))))
	if h == 46 {
		g = c
		goto a
	}
	if h == 95 {
		g = c
		goto a
	}
	if c&255 != 0 {
		goto f
	}
	w = 39
g:
	if h == 39 {
		goto h
	}
	x = w
i:
	g = x
a:
	f = f + 1
	c = g
	goto c
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = c & 255
	z = base.B2i32(j != 0)
	if u(z) < u(y) {
		goto j
	}
	if j != 0 {
		goto k
	}
	A = 0
l:
	o = l3
	K = A
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = ah + K
b:
	return
f:
	w = c
	goto g
h:
	x = 34
	goto i
j:
	if j == 0 {
		l = y
		goto n
	}
	O = *I(p.Add(a, u(l2)))
	switch O {
	case 0:
		k = l3
		E = 1
		goto o
	case 1:
		C = 0
		goto p
	default:
	}
	C = base.I32_extend8_s(c)
p:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(C)
	Q = *I(p.Add(a, u(l1)))
	D = 1
	*I(p.Add(a, u(l1))) = Q + D
	R = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = R + D
	k = l2
	E = -1
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = T + E
	U = *I(p.Add(a, u(l2)))
	l = U
n:
	if u(l) < u(e+z+1) {
		goto q
	}
	d = e
r:
	if d == 0 {
		goto s
	}
	if d == 0 {
		goto t
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	base.MemoryCopy(m, V, l0, d)
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = W + d
	X = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = X - d
s:
	if c&255 == 0 {
		goto u
	}
	Y = *I(p.Add(a, u(l2)))
	switch Y {
	case 0:
		n = l3
		J = 1
		goto v
	case 1:
		F = 0
		goto w
	default:
	}
	F = base.I32_extend8_s(c)
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(F)
	aa = *I(p.Add(a, u(l1)))
	G = 1
	*I(p.Add(a, u(l1))) = aa + G
	ab = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = ab + G
	n = l2
	J = -1
v:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = ac + J
u:
	if u(e) <= u(d) {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	if ad != 1 {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(af)
	ag = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = ag + 1
	o = l2
	K = -1
	goto m
k:
	A = 2
	goto l
q:
	d = l + -1
	goto r
}
func Fn4939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, o, d, j, b, q, k, r, s, t, e, f, w, x, y, z i
	var A, B, C, g, D, l, E, F, G, n, H, J, c i
	_, _ = y, B
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	switch l1 + -3 {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = h
	}
b:
	m.G0 = d + 16
	return c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l6
	*I(p.Add(a, v(u(d))+8)) = l5
	*I(p.Add(a, v(u(d))+4)) = l2
	n = 0
	H = Fn4941(m, l0, d+4, n, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = H
	goto b
d:
	if l2 == 0 {
		c = 1
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = Fn3731(m, 12, 529360, 132)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		c = h
		goto b
	}
	k = Fn3747(m, l2, 529360, 139)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l5
	*I(p.Add(a, u(b))) = k
	if l6 == 0 {
		goto f
	}
	s = Fn3747(m, l6, 529360, 142)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = s
f:
	e = 0
	f = Fn4804(m, l2, l5, l6, e, e, e, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	if l6 == 0 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if x == 0 {
		goto c
	}
g:
	if k != 0 {
		goto h
	}
c:
	y = Fn4814(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn4937(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = e
		goto b
	}
a:
	return 0
h:
	B = Fn4814(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		l = j
		goto i
	}
	g = Fn4780(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+12)) = g
	l = g
i:
	E = Fn4792(m, l, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		c = 1
		goto b
	}
j:
	Fn4937(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn5238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, J, o, q, K, L, r, N, O, P, c, s, b, Q, h, R i
	var S, T, U, j, f, V, t, k, W, X, Y, d, Z, l, aa, ab i
	var ac, w, ad, ae, x, g, y, af, ag, z, A, e, ah, ai, aj, C i
	var D, E, F, ak, al, G, am, an, ao, H i
	if l0 == 0 {
		goto h
	}
	n = 1
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if J&n != 0 {
		H = n
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o != 0 {
		goto i
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != 0 {
		goto j
	}
h:
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 525485, 431, 310236)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 34, 125, r, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
c:
	return H
d:
	s = -1
k:
	b = Fn5549(m, c, 48, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 <= b {
		goto l
	}
	return 1
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	c = P
	goto d
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	c = O
	goto d
a:
	return 0
e:
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 525485, F, 310236)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 34, E, G, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4988(m, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn1164(m, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	H = A
	goto c
f:
	C = 0
	D = k
	E = 524301
	F = 449
	goto e
m:
	C = e
	D = 0
	E = 524303
	F = 456
	goto e
l:
	if c != 0 {
		goto n
	}
	f = 0
o:
	if f != 0 {
		goto p
	}
	t = 0
q:
	k = Fn1069(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l2 == 0 {
		z = b
		goto r
	}
	if c != 0 {
		goto s
	}
b:
	Fn5598(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = b + -1
r:
	A = 0
	if k == A {
		goto f
	}
	e = Fn4987(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = k
	ai = Fn4792(m, l1, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		s = z
		goto k
	}
	goto m
n:
	h = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = Fn4797(m, R)
	a = m.M
	if b < h {
		j = h
		goto g
	}
	if S <= b {
		j = h
		goto g
	}
	T = *I(p.Add(a, u(c)))
	U = Fn4798(m, T, b)
	a = m.M
	j = U
g:
	f = j
	goto o
p:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = V
	goto q
s:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Y = Fn4797(m, X)
	a = m.M
	if b < 0 {
		goto b
	}
	if Y <= b {
		goto b
	}
	d = *I(p.Add(a, u(c)))
	Z = Fn4788(m, d, b)
	a = m.M
	l = Fn4797(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 1
	if b == l {
		goto b
	}
	if b == 0 {
		goto t
	}
	aa = Fn4798(m, d, b+-1)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	w = ab + 1
u:
	ad = Fn4798(m, d, b)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	if ae <= w {
		goto b
	}
	if b < l {
		goto v
	}
	x = b
w:
	g = b
x:
	if x == g {
		goto b
	}
	y = Fn4798(m, d, g)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(y))+8)) = af + -1
	g = g + 1
	goto x
t:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	w = ac
	goto u
v:
	x = l
	goto w
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, d, g, Z, aa, e, ab, b, h, j, k, l, n, o, q, r i
	var s, t, w, x, y, z, A, C, D, E, F, G, H, J, K, L i
	var N, O, P, Q, R, S, T, U, V, W, X, c, ac, ad, ae, af i
	var ag, f i
	Y = m.G0
	d = Y - 16
	m.G0 = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if g != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 525485, 604, 38513)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 34, 124, e, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = e
c:
	m.G0 = d + 16
	return f
d:
	b = *I(p.Add(a, v(u(l3))+4))
	h = 310254
	j = Fn9478(m, h)
	a = m.M
	k = Fn9481(m, b, h, j)
	a = m.M
	if k != 0 {
		n = k
		goto e
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+j)), 0, 1))))
	n = base.B2i32(l != 46) & base.B2i32(l != 0)
e:
	if n != 0 {
		goto f
	}
	c = 1
b:
	ac = Fn5244(m, l0, c, l2, c, g, l4)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		f = ac
		goto c
	}
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 525485, 623, 38513)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	Fn2574(m, 34, 117, 173533, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	goto c
f:
	o = 886819
	q = Fn9478(m, o)
	a = m.M
	r = Fn9481(m, b, o, q)
	a = m.M
	if r != 0 {
		t = r
		goto h
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 1))))
	t = base.B2i32(s != 46) & base.B2i32(s != 0)
h:
	if t == 0 {
		c = 6
		goto b
	}
	w = 799885
	x = Fn9478(m, w)
	a = m.M
	y = Fn9481(m, b, w, x)
	a = m.M
	if y != 0 {
		A = y
		goto i
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 1))))
	A = base.B2i32(z != 46) & base.B2i32(z != 0)
i:
	if A == 0 {
		c = 2
		goto b
	}
	C = 969230
	D = Fn9478(m, C)
	a = m.M
	E = Fn9481(m, b, C, D)
	a = m.M
	if E != 0 {
		G = E
		goto j
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 1))))
	G = base.B2i32(F != 46) & base.B2i32(F != 0)
j:
	if G == 0 {
		c = 8
		goto b
	}
	H = 837007
	J = Fn9478(m, H)
	a = m.M
	K = Fn9481(m, b, H, J)
	a = m.M
	if K != 0 {
		N = K
		goto k
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+J)), 0, 1))))
	N = base.B2i32(L != 46) & base.B2i32(L != 0)
k:
	if N == 0 {
		c = 7
		goto b
	}
	O = 406574
	P = Fn9478(m, O)
	a = m.M
	Q = Fn9481(m, b, O, P)
	a = m.M
	if Q != 0 {
		S = Q
		goto l
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 1))))
	S = base.B2i32(R != 46) & base.B2i32(R != 0)
l:
	if S == 0 {
		c = 4
		goto b
	}
	T = 406608
	U = Fn9478(m, T)
	a = m.M
	V = Fn9481(m, b, T, U)
	a = m.M
	if V != 0 {
		X = V
		goto m
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+U)), 0, 1))))
	X = base.B2i32(W != 46) & base.B2i32(W != 0)
m:
	if X != 0 {
		goto g
	}
	c = 0
	goto b
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, K, L, am, N, e, s, an, j, O, P, k, ao, l, Q, R i
	var n, ap, o, S, T, U, q, aq, V, d, b, c, ar, t, D, as i
	var W, X, Y, E, F, w, g, h, x, Z, at, aa, ab, ac, au, r i
	var f, av, aw, G, ax, ay, az, ad, aA, ae, aB, aC, H, J, y, z i
	var A, af, ag, ah, aD, aE, ai, aj, ak, aF, aG, aH, al i
	C = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l0 == C {
		e = C
		goto e
	}
	L = Fn3747(m, l0, 526028, 47)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if L != 0 {
		e = L
		goto e
	}
	N = 0
	H = N
	J = N
f:
	y = H
	z = 0
	A = J
g:
	if K != 0 {
		ai = y
		aj = z
		ak = A
		goto j
	}
	af = y
	ag = z
	ah = A
k:
	aD = *I(p.Add(a, u(l3)))
	Fn4778(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = 0
	ai = af
	aj = ag
	ak = ah
j:
	Fn3734(m, ai, 526028, 74)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn3734(m, ak, 526028, 75)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn3734(m, aj, 526028, 76)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	al = 0
l:
	return al
e:
	if l1 == 0 {
		r = C
		goto m
	}
	s = 0
	if l1&3 == s {
		goto h
	}
	if l2 == 0 {
		goto h
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if an != 0 {
		goto n
	}
	g = l1
	h = l2
c:
	x = g
	Z = h
o:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if at != 0 {
		goto p
	}
	ab = x
q:
	if ab != 0 {
		H = s
		J = e
		goto f
	}
	ac = Fn3748(m, l1, l2, 526028, 53)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if ac == 0 {
		H = s
		J = e
		goto f
	}
	r = ac
m:
	f = Fn3730(m, 12, 526028, 57)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
	y = 0
	z = r
	A = e
	goto g
a:
	return 0
d:
	ab = 0
	goto q
b:
	if d == 0 {
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ar == 0 {
		F = b
		w = c
		goto i
	}
	if u(c) < 4 {
		F = b
		w = c
		goto i
	}
	t = b
	D = c
s:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = as ^ 0
	X = -2139062144
	if (16843008-W|W)&X != X {
		g = t
		h = D
		goto c
	}
	Y = t + 4
	E = D + -4
	if 3 < u(E) {
		t = Y
		D = E
		goto s
	}
	F = Y
	w = E
i:
	if w == 0 {
		goto d
	}
	g = F
	h = w
	goto c
h:
	d = base.B2i32(l2 != s)
	b = l1
	c = l2
	goto b
n:
	j = l2 + -1
	O = 0
	P = base.B2i32(j != O)
	k = l1 + 1
	if k&3 == O {
		d = P
		b = k
		c = j
		goto b
	}
	if j == 0 {
		d = P
		b = k
		c = j
		goto b
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ao == 0 {
		g = k
		h = j
		goto c
	}
	l = l2 + -2
	Q = 0
	R = base.B2i32(l != Q)
	n = l1 + 2
	if n&3 == Q {
		d = R
		b = n
		c = l
		goto b
	}
	if l == 0 {
		d = R
		b = n
		c = l
		goto b
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if ap == 0 {
		g = n
		h = l
		goto c
	}
	o = l2 + -3
	S = 0
	T = base.B2i32(o != S)
	U = 3
	q = l1 + U
	if q&U == S {
		d = T
		b = q
		c = o
		goto b
	}
	if o == 0 {
		d = T
		b = q
		c = o
		goto b
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if aq == 0 {
		g = q
		h = o
		goto c
	}
	V = l2 + -4
	d = base.B2i32(V != 0)
	b = l1 + 4
	c = V
	goto b
p:
	aa = Z + -1
	if aa != 0 {
		x = x + 1
		Z = aa
		goto o
	}
	goto d
r:
	if K == 0 {
		goto t
	}
	aw = *I(p.Add(a, u(l3)))
	ae = aw
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = r
	*I(p.Add(a, v(u(f))+4)) = e
	*I(p.Add(a, u(f))) = 0
	aB = Fn4792(m, ae, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		al = 1
		goto l
	}
	y = f
	z = r
	A = e
	goto g
t:
	G = Fn4780(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, u(l3))) = G
	if G != 0 {
		ae = G
		goto u
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 526028, 60, 369780)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 34, 524303, ad, ad)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	af = f
	ag = r
	ah = e
	goto k
}
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, c, e, x, o, h, q, d, y, r, z, A, s, f, j, k i
	var C, D, E, F, G, H, I, J, K, L, t, l, n, N, O, g i
	w = m.G0
	c = w - 80
	m.G0 = c
	e = Fn2821(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 1 <= e {
		goto e
	}
	g = 0
b:
	m.G0 = c + 80
	return g
e:
	o = base.I32_div_u_s(l6, e)
	h = 0
	if l5 == h {
		g = h
		goto b
	}
	q = o + base.B2i32(l6-o*e != 0)
	if 255 < u(q) {
		g = h
		goto b
	}
	d = Fn3447(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	r = 0
	z = Fn3440(m, d, l1, l2, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		n = r
		goto d
	}
	s = 1
	f = s
	j = 0
f:
	if u(q) < u(f) {
		n = s
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(f)
	if u(f) < 2 {
		goto g
	}
	k = 0
	C = Fn3440(m, d, k, k, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = Fn3444(m, d, c+16, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
g:
	G = Fn3444(m, d, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	I = Fn3444(m, d, c+15, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	K = Fn3445(m, d, c+16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto h
	}
c:
	n = 0
d:
	Fn3737(m, c+16, 64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn3448(m, d)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		g = n
		goto b
	}
a:
	return 0
h:
	t = l6 - j
	if u(e) < u(t) {
		goto i
	}
	l = t
j:
	if l == 0 {
		goto k
	}
	base.MemoryCopy(m, l5+j, c+16, l)
k:
	f = f + 1
	j = l + j
	goto f
i:
	l = e
	goto j
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var o, b, e, f, d, c, q, g, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, h, H, j, J, K, L, N, k, O, P i
	var Q, R, l, S, T, n i
	o = m.G0
	b = o - 32
	m.G0 = b
	e = Fn9478(m, l5)
	a = m.M
	f = Fn9478(m, l8)
	a = m.M
	d = l2 + l4 + l7 + l10 + e + f + 9
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	c = Fn3730(m, d, 526481, 366)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	n = 0
d:
	m.G0 = b + 32
	return n
c:
	g = 0
	r = Fn3778(m, b, c, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = Fn3788(m, b, base.I64_extend_i32_u(l2), 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = Fn3792(m, b, 9658072, 7)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = Fn3792(m, b, l5, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = Fn3792(m, b, l6, l7)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	D = Fn3792(m, b, l8, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = Fn3792(m, b, l9, l10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	h = b + 28
	if h != 0 {
		goto e
	}
	j = 0
f:
	if j == 0 {
		goto b
	}
	J = Fn3789(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto g
	}
b:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 526481, 380, 447091)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 106, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = g
h:
	Fn3797(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn3734(m, c, 526481, 388)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		n = l
		goto d
	}
a:
	return 0
g:
	P = *I(p.Add(a, v(u(b))+28))
	Q = Fn7011(m, l0, l1, l2, l3, l4, c, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = Q
	goto h
e:
	H = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = H
	j = 1
	goto f
}
func Fn7382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, z, c, h, A, B, j, C, D, d, k, E, F, q, r i
	var G, H, l, J, K, L, N, O, s, P, Q, R, n, t, S, T i
	var e, U, w, x, y, f, V, W, g i
	_, _, _ = A, J, N
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	if o != 0 {
		goto f
	}
	c = 0
g:
	h = Fn3819(m, l1, 155499)
	a = m.M
	A = Fn2576(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	if h == j {
		d = j
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if C != 4 {
		d = 0
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	d = D
c:
	k = Fn3819(m, l1, 66308)
	a = m.M
	if k == 0 {
		l = j
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if E != 4 {
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if d != 0 {
		goto i
	}
	q = 84423
j:
	r = Fn2612(m, c, F, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	Fn2603(m, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = r
h:
	J = Fn2580(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	Fn5718(m, b, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if n == 0 {
		goto k
	}
	t = 0
	S = Fn7349(m, l0, c, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		g = t
		goto b
	}
	e = Fn2821(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e < 1 {
		g = t
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	if 32 < u(e) {
		goto l
	}
	w = 55
m:
	*I(p.Add(a, v(u(l0))+132)) = w
	x = e << 3 & -64
	y = 256
	if u(x) < u(y) {
		goto n
	}
	f = y
o:
	*I(p.Add(a, v(u(l0))+64)) = f
	*I(p.Add(a, v(u(l0))+80)) = i(u(f) >> 4)
	*I(p.Add(a, v(u(l0))+72)) = i(u(f) >> 3)
k:
	V = Fn7348(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = V
b:
	return g
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	c = z
	goto g
a:
	return 0
d:
	N = Fn2578(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	s = 0
	Fn2603(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn5717(m, b, l1, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		g = s
		goto b
	}
	goto e
i:
	q = d
	goto j
l:
	w = 111
	goto m
n:
	f = x
	goto o
}
func Fn9995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, s, f, t, A, B, C, D, E, F, G, H, J, b, K i
	var L, N, O, g, h, e, j, k, l, w, x, P, Q, R, S, T i
	var U, n, V, W, o, q, r, X, Y, y, Z, aa, ab, ac, ad, ae i
	var d i
	_ = W
	c = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if z == c {
		d = c
		goto a
	}
	s = l0 + 92
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if f == t {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	C = Fn9471(m, A, B)
	a = m.M
	if C != 0 {
		goto d
	}
c:
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, l1, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = F
e:
	if b == 0 {
		d = c
		goto a
	}
	K = m.G1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8964, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 72, 4)))
	if O == 3 {
		d = c
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+132))
	h = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, v(u(l0))+144))
	if h == 0 {
		r = g
		goto f
	}
	j = g
	k = h
g:
	l = i(u(k) >> 1)
	w = j + l<<2
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	n = m.T0[U].(func(*base.Module, i, i, i, i, i) i)(m, e, P, Q, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = base.B2i32(n < 0)
	if n < 0 {
		goto h
	}
	o = j
i:
	if n < 0 {
		goto j
	}
	q = l
k:
	if q != 0 {
		j = o
		k = q
		goto g
	}
	r = o
f:
	if r == g+h<<2 {
		d = c
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i, i, i) i)(m, e, X, Y, Z, aa)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	d = base.B2i32(-1 < ad)
a:
	return d
d:
	H = Fn11996(m, f, l1, s)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = H
		goto e
	}
b:
	return 0
h:
	o = w + 4
	goto i
j:
	q = k + (l ^ -1)
	goto k
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, b, J, K, L, N, O i
	var P, c, Q, R, S, T, U i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = d, f, j, l, o, r, t, x, z, B, D, F, N, T
	d = Fn28764(m, l2, 358251, 13)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn9813(m, l2, 40)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch h {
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
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	default:
	}
b:
	F = Fn9813(m, l2, 44)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+116))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 220, 4)))
	m.T0[K].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9813(m, l2, 44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 220, 4)))
	m.T0[R].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9813(m, l2, 41)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
k:
	D = Fn28764(m, l2, 957059, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
j:
	B = Fn28764(m, l2, 957064, 6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	z = Fn28764(m, l2, 913810, 6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	x = Fn28764(m, l2, 810644, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	t = Fn28764(m, l2, 758771, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	r = Fn28764(m, l2, 884706, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	o = Fn28764(m, l2, 887241, 5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	l = Fn28764(m, l2, 825984, 7)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
c:
	j = Fn28764(m, l2, 833244, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11976(m *base.Module, l0 float64) float64 {
	a := m.M
	var f, g, F, h j
	var b, q, G, r i
	var H, I, K, s, t, w, L, N, c, l, O, P, Q, R, S, n d
	var x, o, y, e, z, A, B, C, E d
	_ = G
	f = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(j(v(f)>>52)) & 2047
	if 63 <= u(b+-969) {
		goto a
	}
	q = b
b:
	G = 0
	K = *D(p.Add(a, base.MemoryEA(m, 0, 9729384, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, 0, 9729392, 8)))
	t = base.F64_add(base.F64_mul(l0, K), s)
	w = base.F64_sub(t, s)
	L = *D(p.Add(a, base.MemoryEA(m, 0, 9729408, 8)))
	N = *D(p.Add(a, k[3]))
	c = base.F64_add(base.F64_mul(w, L), base.F64_add(base.F64_mul(w, N), l0))
	l = base.F64_mul(c, c)
	O = *D(p.Add(a, base.MemoryEA(m, 0, 9729440, 8)))
	P = *D(p.Add(a, k[4]))
	Q = *D(p.Add(a, k[5]))
	R = *D(p.Add(a, k[6]))
	g = base.I64_reinterpret_f64(t)
	r = base.I32_wrap_i64(g) << 4 & 2032
	S = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 9729496, 8)))
	n = base.F64_add(base.F64_mul(base.F64_mul(l, l), base.F64_add(base.F64_mul(c, O), P)), base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(c, Q), R)), base.F64_add(S, c)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r+i(k[7]))), 0, 8)))
	h = F + g<<45
	if q != 0 {
		goto c
	}
	if g&2147483648 != 0 {
		goto d
	}
	x = base.F64_reinterpret_i64(h + -4544132024016830464)
	C = base.F64_mul(base.F64_add(base.F64_mul(x, n), x), d(5.486124068793689e+303))
e:
	return C
a:
	if !(969 <= u(b)) {
		return d(1)
	}
	if u(b) < 1033 {
		q = 0
		goto b
	}
	if f == -4503599627370496 {
		return d(0)
	}
	if b == 2047 {
		return base.F64_add(l0, d(1))
	}
	if !(-1 < f) {
		H = Fn9790(m, 0, d(1.2882297539194267e-231))
		a = m.M
		return H
	}
	I = Fn9790(m, 0, d(3.105036184601418e+231))
	a = m.M
	return I
c:
	E = base.F64_reinterpret_i64(h)
	return base.F64_add(base.F64_mul(E, n), E)
d:
	o = base.F64_reinterpret_i64(h + 4602678819172646912)
	y = base.F64_mul(o, n)
	e = base.F64_add(y, o)
	if base.F64_lt(e, d(1)) == 0 {
		B = e
		goto f
	}
	z = d(1)
	A = base.F64_add(e, z)
	B = base.F64_add(base.F64_add(A, base.F64_add(base.F64_add(y, base.F64_sub(o, e)), base.F64_add(e, base.F64_sub(z, A)))), d(-1))
f:
	C = base.F64_mul(B, d(2.2250738585072014e-308))
	goto e
}
func Fn12051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, k, d, f, n, e, g, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q, h i
	var R, S j
	l = m.G0
	c = l - 32
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if n != 1 {
		goto e
	}
	if f != 243 {
		goto a
	}
f:
	h = 0
d:
	m.G0 = c + 32
	return h
c:
	h = 1
	goto d
a:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 688, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+128))
	O = *I(p.Add(a, v(u(l0))+116))
	P = Fn12049(m, N, O, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	h = P
	goto d
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 98, 1))))
	if f != 243 {
		goto g
	}
	if g == 243 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = o
	R = *J(p.Add(a, v(u(e))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = R
	*I(p.Add(a, v(u(c))+8)) = g
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 107, 1))))
	*B(p.Add(a, v(u(c))+12)) = b(q)
	r = *I(p.Add(a, v(u(e))+80))
	*I(p.Add(a, v(u(c))+16)) = r
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 56, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, d, l1, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto a
	}
	goto c
g:
	if g != 243 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = y
	S = *J(p.Add(a, v(u(d))+44))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = S
	*I(p.Add(a, v(u(c))+8)) = f
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 107, 1))))
	*B(p.Add(a, v(u(c))+12)) = b(z)
	A = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, v(u(c))+16)) = A
	C = *I(p.Add(a, u(e)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 56, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, e, l1, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto c
	}
	goto a
b:
	return 0
}
func Fn14584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, q, r, s, j, t, w, C, D, e, E, k, l, F, G i
	var f, x, y, H, g, d, J, z, K, L, c, N, O, P, Q, R i
	var S, T, U, V, W, X, n, Y, A i
	h = 0
	if l1 == h {
		j = h
		goto d
	}
	o = h
	q = l1
e:
	r = o + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if s != 0 {
		o = r
		q = s
		goto e
	}
	j = r
d:
	t = j * 20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if w != 0 {
		x = w
		goto b
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	k = *I(p.Add(a, v(u(e))+4))
	l = (t + 27) & -8
	if u(E-k) < u(l) {
		goto f
	}
	*I(p.Add(a, v(u(e))+4)) = k + l
	f = k
g:
	*I(p.Add(a, v(u(l0))+32)) = f
	if f != 0 {
		x = f
		goto b
	}
	return 0
b:
	y = t + 20
	if y == 0 {
		goto h
	}
	base.MemoryFill(m, x, i(0), y)
h:
	if l1 == 0 {
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+32))
	g = l1
	d = H
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 280, 4)))
	c = m.T0[L].(func(*base.Module, i) i)(m, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
	if l2 == 0 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 116, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 2 {
		n = c
		goto c
	}
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 672, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 54 {
		n = c
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	n = X
c:
	*I(p.Add(a, u(d))) = n
k:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 1))) = b(base.B2i32(Y == 3))
	A = *I(p.Add(a, u(g)))
	if A != 0 {
		g = A
		d = d + 20
		goto j
	}
i:
	return j
f:
	F = Fn52150(m, e, l)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		f = F
		goto g
	}
a:
	return 0
}
func Fn14994(m *base.Module, l0 int32) {
	a := m.M
	var w, e, b, x, S, T, U, V, c, W, y, X, Y, f, g, z i
	var A, k, Z, aa, ab, l, ac, ad, n, ae, af, ag, ah, ai, aj, C i
	var ak, al, am, D, E, o, F, an, ao, G, ap, aq, K, L, ar, q i
	var d, N, as, O, r, at, au, av, s, t, P, Q, R i
	_, _, _ = W, X, Y
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	if w == 0 {
		goto e
	}
	e = l0 + 500
	b = w
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	U = Fn14995(m, l0, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	if U == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+24))
	W = Fn9546(m, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if y != 0 {
		goto h
	}
	*I(p.Add(a, v(u(c))+80)) = 1
	X = Fn9517(m, c+28)
	a = m.M
h:
	Y = Fn9550(m, c)
	a = m.M
	if y != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(b))+16))
	g = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = f
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
	z = *I(p.Add(a, v(u(b))+20))
	A = l0 + 504
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if k == 0 {
		goto l
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if Z != z {
		A = k + 12
		goto k
	}
m:
	l = *I(p.Add(a, v(u(l0))+488))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = ac
	*I(p.Add(a, v(u(b))+16)) = l
	*I(p.Add(a, u(l))) = b
	*I(p.Add(a, v(u(l0))+488)) = b + 12
	ad = i(*H(p.Add(a, v(u(l0))+496)))
	n = *I(p.Add(a, v(u(b))+20))
	ae = i(j(ad) | j(i(1)<<(uint(n)%32)))
	*H(p.Add(a, v(u(l0))+496)) = h(ae)
	af = i(*B(p.Add(a, v(u(l0))+6)))
	if af == 13 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 200, 1))))
	if ah != 1 {
		goto b
	}
	if i(1)<<(uint(n)%32)&1792 == 0 {
		goto n
	}
	ai = i(*H(p.Add(a, v(u(l0))+508)))
	if ai&63743 != 0 {
		goto o
	}
	N = 0
p:
	as = *I(p.Add(a, v(u(l0))+504))
	if N != 0 {
		goto q
	}
	O = x
r:
	r = O
s:
	if r != 0 {
		b = r
		goto f
	}
e:
	at = i(*B(p.Add(a, v(u(l0))+6)))
	if at == 13 {
		goto c
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 200, 1))))
	if av != 1 {
		goto c
	}
	s = i(*H(p.Add(a, v(u(l0))+508)))
	t = *I(p.Add(a, v(u(l0))+520))
	if t != 3 {
		goto t
	}
	if s&63695 != 0 {
		goto c
	}
	*J(p.Add(a, v(u(l0))+512)) = 0
	R = 0
u:
	*I(p.Add(a, v(u(l0))+520)) = R
c:
	return
b:
	r = x
	goto s
g:
	return
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	goto j
l:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 2))))
	ab = aa & base.I32_rotl(i(-2), z)
	*H(p.Add(a, v(u(e))+8)) = h(ab)
	goto m
a:
	N = d
	goto p
d:
	d = 1
	goto a
n:
	F = 0
	if n != 4 {
		d = F
		goto a
	}
	an = i(*B(p.Add(a, v(u(l0))+508)))
	if an&128 == 0 {
		d = F
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+516))
	G = ao + 1
	*I(p.Add(a, v(u(l0))+516)) = G
	ap = 0
	aq = *I(p.Add(a, v(u(l0))+520))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 14844852, 4)))
	L = base.B2i32(u(K) <= u(G))
	ar = *I(p.Add(a, v(u(l0))+512))
	if u(ar) < u(K) {
		goto v
	}
	q = L | 2
w:
	if aq == q {
		d = ap
		goto a
	}
	*I(p.Add(a, v(u(l0))+520)) = q
	goto d
o:
	aj = *I(p.Add(a, v(u(l0))+512))
	C = aj + 1
	*I(p.Add(a, v(u(l0))+512)) = C
	ak = 0
	al = *I(p.Add(a, v(u(l0))+520))
	am = *I(p.Add(a, v(u(l0))+516))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 14844852, 4)))
	E = base.B2i32(u(D) <= u(am))
	if u(C) < u(D) {
		goto x
	}
	o = E | 2
y:
	if al == o {
		d = ak
		goto a
	}
	*I(p.Add(a, v(u(l0))+520)) = o
	goto d
x:
	o = E
	goto y
v:
	q = L
	goto w
q:
	O = as
	goto r
t:
	if s&63743 != 0 {
		Q = t
		goto z
	}
	*I(p.Add(a, v(u(l0))+512)) = 0
	P = t & -3
	*I(p.Add(a, v(u(l0))+520)) = P
	Q = P
z:
	if s&128 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+516)) = 0
	R = Q & -2
	goto u
}
func Fn15101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, l, n, o, q, e, r, s, t, w, b, F, x, y i
	var G, H, K, z, f, A, g, B, L, N, C, h, k, O, D, P i
	var Q, R, S, T j
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Q
	n = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = R
	D = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn15105(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn15103(m, d+12, w, q, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = S
	y = 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = T
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = G + 16
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	f = K - z
	A = H - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = A
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = B
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = g
	C = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if C == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (C-h+15)&-16
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, O-k)
	a = m.M
k:
	D = B
	goto c
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
}
func Fn15224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, e, K, f, s, L, N, O, P, Q, R, T, U, t, w i
	var d, k, V, l, W, x, X, n, Y, y, Z, g, aa, h, z, A i
	var C, o, D, E, F, q, r, ab, G, ac, ad, ae i
	var af, ag, ah j
	_, _ = W, Y
	H = m.G0
	c = H - 16
	m.G0 = c
	e = Fn9012(m, 36)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l0
	*I(p.Add(a, v(u(c))+4)) = e
	f = e + 16
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if L < s {
		goto e
	}
	af = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = af
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = N
f:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 8))) = ah
	*J(p.Add(a, v(u(l1))+12)) = 0
	U = 1
	*B(p.Add(a, v(u(c))+12)) = b(U)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t != 0 {
		goto g
	}
	w = l0 + 4
	q = w
	r = w
b:
	*J(p.Add(a, u(e))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = q
	ab = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if G == 0 {
		goto h
	}
	*I(p.Add(a, u(l0))) = G
h:
	ac = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, ac, e)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ad + 1
	*I(p.Add(a, v(u(c))+4)) = 0
	Fn15446(m, c+4)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
e:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, f, O, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto f
	}
	R = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn15446(m, c+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
g:
	d = t
c:
	k = d + 16
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	W = base.B2i32(l < 0)
	if l < 0 {
		goto i
	}
	x = f
j:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	Y = base.B2i32(n < 0)
	if n < 0 {
		goto k
	}
	y = k
l:
	Z = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto m
	}
	g = n
n:
	aa = *I(p.Add(a, v(u(f))+4))
	if l < 0 {
		goto o
	}
	h = l
p:
	if u(g) < u(h) {
		goto q
	}
	z = h
r:
	A = Fn9463(m, x, y, z)
	a = m.M
	if A != 0 {
		o = A
		goto d
	}
	if h == g {
		o = 0
		goto d
	}
	if u(h) < u(g) {
		goto s
	}
	C = 1
t:
	o = C
d:
	D = 0
	if -1 < base.I32_extend8_s(base.B2i32(D < o)-base.B2i32(o < D)) {
		goto u
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E != 0 {
		d = E
		goto c
	}
	q = d
	r = d
	goto b
v:
	q = d
	r = d + 4
	goto b
u:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if F != 0 {
		d = F
		goto c
	}
	goto v
i:
	x = V
	goto j
k:
	y = X
	goto l
m:
	g = Z
	goto n
o:
	h = aa
	goto p
q:
	z = g
	goto r
s:
	C = -1
	goto t
}
func Fn15647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, l, n, o, q, e, r, s, t, w, b, F, x, y i
	var G, H, K, z, f, A, g, B, L, N, C, h, k, O, D, P i
	var Q, R, S, T j
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Q
	n = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = R
	D = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn15105(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn15103(m, d+12, w, q, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = S
	y = 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = T
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = G + 16
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	f = K - z
	A = H - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = A
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = B
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = g
	C = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if C == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (C-h+15)&-16
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, O-k)
	a = m.M
k:
	D = B
	goto c
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
}
func Fn16217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, g, e, D, d, l, E, F, G, J, K, L, f, N, h i
	var n, o, O, P, Q, q, R, r, j, s, S, T, U, V, t, w i
	var x, y, k, z, A, C i
	if l2 == 0 {
		goto e
	}
	b = l0
	c = l1
f:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 2))))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 2))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if D == 0 {
		h = c
		n = g
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if l == 0 {
		goto g
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	f = base.B2i32(E&F != 0)
c:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if N == 0 {
		goto h
	}
	if f&1 == 0 {
		goto i
	}
	z = c
	A = g
j:
	C = z + A
	if u(C) < u(l1+l2) {
		b = b + 24
		c = C
		goto f
	}
e:
	return 0
a:
	return k
i:
	if e&128 != 0 {
		goto k
	}
	y = 1
l:
	k = y
	goto a
m:
	if e&128 != 0 {
		goto n
	}
	x = -1
o:
	return x
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 2))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 204, 4)))
	q = m.T0[Q].(func(*base.Module, i, i, i) i)(m, o, h, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	if q < 0 {
		goto p
	}
	if q == 0 {
		z = h
		A = n
		goto j
	}
	r = e & 128
	if r != 0 {
		goto q
	}
	j = 1
r:
	if l3 == 0 {
		k = j
		goto a
	}
	s = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 376, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	if U == 0 {
		k = j
		goto a
	}
	if r != 0 {
		goto s
	}
	t = -1
t:
	return t
g:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if G == 1 {
		J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
		f = J
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 1690, 1))))
	f = L
	goto c
h:
	if f&1 != 0 {
		goto m
	}
	h = c + 1
	n = g + -1
	goto b
p:
	if e&128 != 0 {
		goto u
	}
	w = -1
v:
	return w
d:
	return 0
q:
	j = -1
	goto r
s:
	t = 1
	goto t
u:
	w = 1
	goto v
n:
	x = 1
	goto o
k:
	y = -1
	goto l
}
func Fn16394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c j
	var f, b, d, g, e, h, k, l i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	if c&6291456 == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+1024))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 39 < b {
		goto g
	}
	switch b {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 10:
		goto c
	case 8, 9:
		goto b
	default:
	}
	switch b + -30 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	return 0
c:
	if 1363 < l2 {
		goto h
	}
	if 1259 < l2 {
		goto i
	}
	if l2 == 1048 {
		goto a
	}
	if l2 == 1071 {
		goto a
	}
	goto b
e:
	if u(b+-40) < 2 {
		goto c
	}
	if b != 160 {
		goto b
	}
	goto c
j:
	if i(1)<<(uint(d)%32)&131075 != 0 {
		goto c
	}
	goto e
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto b
	}
	goto c
g:
	d = b + -74
	if u(d) <= 17 {
		goto j
	}
	goto e
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if h != 1 {
		goto b
	}
	if c&4194304 != 0 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	if l != 0 {
		goto b
	}
k:
	*I(p.Add(a, u(l4))) = 2
	goto b
h:
	if 3019 < l2 {
		goto l
	}
	if u(l2+-1364) < 3 {
		goto a
	}
	e = l2 + -1411
	if 30 < u(e) {
		goto f
	}
	if i(1)<<(uint(e)%32)&1073745921 == 0 {
		goto f
	}
	goto a
i:
	if u(l2+-1260) < 6 {
		goto a
	}
	if l2 == 1292 {
		goto a
	}
	if l2 == 1301 {
		goto a
	}
	goto b
f:
	if l2 != 1406 {
		goto b
	}
	goto a
l:
	if u(l2+-3155) < 2 {
		goto a
	}
	if u(l2+-3751) < 2 {
		goto a
	}
	if l2 != 3020 {
		goto b
	}
	goto a
	goto a
}
func Fn18007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var c, d, f, r, s j
	var t, b, w, e, x, y, z, A, B, l, g, C, n, D, E, F i
	var G, K, L, o, k, N, q, O, P, Q, R, S i
	_, _, _, _, _ = A, D, G, O, R
	c = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	w = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(w)
	d = c
c:
	if v(d) < v(l3) {
		goto d
	}
	e = Fn17561(m, l0+104)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = f
	y = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(y)
	Fn17596(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 17826008, 4)))
	*I(p.Add(a, v(u(b))+8)) = B
	r = *J(p.Add(a, base.MemoryEA(m, 0, 17826016, 8)))
	*J(p.Add(a, v(u(b))+16)) = r
	l = *I(p.Add(a, v(u(l0))+20))
	if l != 0 {
		n = l
		goto e
	}
	g = Fn9012(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	n = g
e:
	D = Fn17708(m, e, b+8, b+24, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn17976(m, l0, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn17561(m, b+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 48
	return
b:
	d = d + 1
	goto c
a:
	Q = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn17561(m, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
f:
	return
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2+base.I32_wrap_i64(d)<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o != 0 {
		q = o
		goto g
	}
	k = Fn9012(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = k
	q = k
g:
	O = Fn17727(m, b+24, L+76, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, t, w, k, f, l, g, x, d, n, y, z, A, C, D i
	var E, F, G, H, e, o, J, K, L, N, O, P, Q, R, S, T i
	var U, q, V, r, W, X, s, Y, h, Z i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = c
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	j = l0 + 160
	t = m.G1
	w = *I(p.Add(a, v(u(l0))+128))
	if w == c {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	f = c
	l = 0
e:
	g = *I(p.Add(a, v(u(l0))+44))
	x = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x+f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if g == n {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	A = Fn9471(m, y, z)
	a = m.M
	if A != 0 {
		goto g
	}
f:
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
h:
	if e != 0 {
		goto i
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 0 {
		goto c
	}
j:
	return 0
b:
	Z = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = Z
	return j
c:
	W = *I(p.Add(a, v(u(l0))+44))
	X = i(*B(p.Add(a, v(u(l0))+40)))
	if X != 1 {
		goto k
	}
	s = 0
	*I(p.Add(a, v(u(l0))+36)) = s
	*B(p.Add(a, v(u(l0))+40)) = b(s)
	Y = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, Y)
	a = m.M
k:
	h = 0
	*B(p.Add(a, v(u(l0))+40)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+28)) = h
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = W
	return l0 + 24
d:
	r = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r != 0 {
		goto j
	}
	goto c
g:
	G = Fn11996(m, g, d, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = G
		goto h
	}
a:
	return 0
i:
	J = *I(p.Add(a, v(u(l0))+164))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1504, 4)))
	if u(J+K) <= u(L) {
		goto l
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn18164(m, l0, k, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return R
l:
	T = Fn28763(m, j, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	q = l + 1
	V = *I(p.Add(a, v(u(l0))+128))
	if u(V) <= u(q) {
		goto b
	}
	f = f + 4
	l = q
	goto e
	goto d
}
func Fn18180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, z, A, C, D, g, E, F, G, H, J, K, L, h, d, k i
	var N, l, O, P, Q, n, R, S, o, T, U, q, V, c, W, X i
	var Y, Z, aa, r, e i
	var s, t, w, x, y j
	f = 1
	z = Fn12006(m, l0, l1, 0, -1, f, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		e = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	D = *I(p.Add(a, v(u(l0))+116))
	g = l0 + 44
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 664, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn13022(m, g, G, D, C, 11, 1, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		e = 1
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+128))
	if L != 0 {
		goto d
	}
	w = 0
e:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 88, 4)))
	x = w * base.I64_extend_i32_u(o)
	if v(x) < 16777217 {
		y = x
		goto f
	}
	T = 1
	*B(p.Add(a, v(u(l0))+105)) = b(T)
	y = 16777216
f:
	U = 31
	*B(p.Add(a, v(u(l0))+104)) = b(U)
	q = base.I32_wrap_i64(y)
	V = base.I32_rem_u_s(q, o)
	c = q - V
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		goto g
	}
	W = 15
	*B(p.Add(a, v(u(l0))+98)) = b(W)
c:
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	if Z != 0 {
		r = 1
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1504, 4)))
	r = base.B2i32(u(aa) < u(c))
h:
	*B(p.Add(a, v(u(l0))+105)) = b(r)
	e = 0
b:
	return e
a:
	return 0
d:
	h = 0
	d = h
	k = h
	s = 0
i:
	N = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(N+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4))) = 0
	O = *I(p.Add(a, v(u(l0))+44))
	P = Fn18181(m, l, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = s + base.I64_extend_i32_u(P)
	n = k + 1
	R = *I(p.Add(a, v(u(l0))+128))
	if u(n) < u(R) {
		d = d + 4
		k = n
		s = t
		goto i
	}
	w = t
	goto e
g:
	if !(16777215 < u(c)) {
		X = 250
		*B(p.Add(a, v(u(l0))+98)) = b(X)
		goto c
	}
	Y = 251
	*B(p.Add(a, v(u(l0))+98)) = b(Y)
	goto c
}
func Fn18221(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, c, P, d, s, Q, t, R, S, e, T, U, V, h, l, f i
	var w, n, W, x, X, y, z, Y, Z, A, aa, ab, ac, o, q, g i
	var C, r, ad, D, ae, E, F, af, ag, G, H, ah, ai, aj, K, ak i
	var L, al, N, am i
	var an j
	O = m.G0
	c = O - 32
	m.G0 = c
	P = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(P+384)), 0, 4)))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(s)
	*I(p.Add(a, v(u(c))+24)) = s
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 148, 4)))
	e = m.T0[S].(func(*base.Module, i, i) i)(m, t, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	h = 1649
	l = 0
	f = -40
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[9]))), 0, 4)))
	if h < n {
		goto b
	}
	if w+n <= h {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	x = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(h-n)<<(uint(x)%32)+l<<(uint(x)%32))), 0, 4)))
	z = X
g:
	G = 878768
	H = z
h:
	*I(p.Add(a, u(c))) = G
	Fn25222(m, d, 1, 1649, H, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	L = 14816032
i:
	al = i(*B(p.Add(a, v(u(c))+28)))
	if al != 1 {
		goto j
	}
	N = 0
	*I(p.Add(a, v(u(c))+24)) = N
	*B(p.Add(a, v(u(c))+28)) = b(N)
	am = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, am)
	a = m.M
j:
	m.G0 = c + 32
	return L
a:
	ai = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aj != 1 {
		goto k
	}
	K = 0
	*I(p.Add(a, v(u(c))+24)) = K
	*B(p.Add(a, v(u(c))+28)) = b(K)
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ak)
	a = m.M
k:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return 0
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	A = Fn25632(m, d, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A != 0 {
		L = A
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	o = 1649
	q = 0
	g = -40
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[9]))), 0, 4)))
	if o < r {
		goto c
	}
	if C+r <= o {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	D = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(o-r)<<(uint(D)%32)+q<<(uint(D)%32))), 0, 4)))
	F = ae
m:
	af = Fn11009(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	G = af
	H = F
	goto h
n:
	z = 433701
	goto g
b:
	y = f + 4
	if y != 0 {
		l = w + l
		f = y
		goto f
	}
	goto n
d:
	F = 433701
	goto m
c:
	E = g + 4
	if E != 0 {
		q = C + q
		g = E
		goto l
	}
	goto d
	goto d
}
func Fn19516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, d, G, K, L, o, N, O, c, P, q, Q, R, g, r, k i
	var s, t, S, w, T, f, x, U, V, W, y, l, X, Y, Z, z i
	var A, C, n i
	var e, aa, ab, D, E j
	F = m.G0
	d = F - 32
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	L = *I(p.Add(a, v(u(l3))+24))
	if K-L == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if c == 0 {
		n = c
		goto b
	}
	q = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = Q + R<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aa
	W = 12
	ab = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = ab
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	l = 0
	*B(p.Add(a, v(u(c))+40)) = b(l)
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = l
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	X = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(X)
	Y = 256
	*H(p.Add(a, v(u(c))+96)) = h(Y)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Z = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Z&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = D
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = E
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*I(p.Add(a, v(u(c))+128)) = 2
	C = 0
	*I(p.Add(a, v(u(c))+112)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = A
	*I(p.Add(a, v(u(c))+124)) = V
	*I(p.Add(a, v(u(c))+120)) = T
	*B(p.Add(a, v(u(c))+132)) = b(C)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9745500
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = E
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, r, E, F, f, G, H, K, e, k, g, l i
	var n, L, o, N, s, O, P, t, Q, R, c, S, h, w, q i
	var x, y j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = r
b:
	m.G0 = d + 32
	return q
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 200, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		q = f
		goto b
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = x
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	e = 2
	k = H + K<<(uint(e)%32)
	g = *I(p.Add(a, v(u(l3))+24))
	l = 6
	n = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(g)>>(uint(l)%32))&n)), 0, 4)))
	o = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+g&o<<(uint(e)%32))), 0, 4)))
	s = g + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(s)>>(uint(l)%32))&n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+s&o<<(uint(e)%32))), 0, 4)))
	t = g + e
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(t)>>(uint(l)%32))&n)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t&o<<(uint(e)%32))), 0, 4)))
	c = Fn19406(m, f, d+16, N, P, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(h)
		*I(p.Add(a, v(u(c))+192)) = h
		w = 15060140
		*I(p.Add(a, v(u(c))+188)) = w
		y = 0
		*J(p.Add(a, v(u(c))+180)) = y
		*B(p.Add(a, v(u(c))+176)) = b(h)
		*I(p.Add(a, v(u(c))+172)) = h
		*I(p.Add(a, v(u(c))+168)) = w
		*J(p.Add(a, v(u(c))+160)) = y
		*I(p.Add(a, u(c))) = 10071740
		q = f
		goto b
	}
a:
	return 0
}
func Fn19722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, C, D, r, E, F, f, G, H, K, e, k, g, l i
	var n, L, o, N, s, O, P, t, Q, R, c, S, h, w, q i
	var x, y j
	z = m.G0
	d = z - 32
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	D = *I(p.Add(a, v(u(l3))+24))
	if C-D == 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = r
b:
	m.G0 = d + 32
	return q
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 200, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		q = f
		goto b
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = x
	H = *I(p.Add(a, v(u(l3))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	e = 2
	k = H + K<<(uint(e)%32)
	g = *I(p.Add(a, v(u(l3))+24))
	l = 6
	n = 67108860
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(g)>>(uint(l)%32))&n)), 0, 4)))
	o = 255
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+g&o<<(uint(e)%32))), 0, 4)))
	s = g + 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(s)>>(uint(l)%32))&n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+s&o<<(uint(e)%32))), 0, 4)))
	t = g + e
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(t)>>(uint(l)%32))&n)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t&o<<(uint(e)%32))), 0, 4)))
	c = Fn19406(m, f, d+16, N, P, R)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(h)
		*I(p.Add(a, v(u(c))+192)) = h
		w = 15060140
		*I(p.Add(a, v(u(c))+188)) = w
		y = 0
		*J(p.Add(a, v(u(c))+180)) = y
		*B(p.Add(a, v(u(c))+176)) = b(h)
		*I(p.Add(a, v(u(c))+172)) = h
		*I(p.Add(a, v(u(c))+168)) = w
		*J(p.Add(a, v(u(c))+160)) = y
		*I(p.Add(a, u(c))) = 10070968
		q = f
		goto b
	}
a:
	return 0
}
func Fn19773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, g, Q, R, k, S, z, l, n, o i
	var e, T, U, A, f j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	r = *I(p.Add(a, v(u(l3))+24))
	if q == r {
		goto a
	}
	if u(q-r) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	s = 0
	Fn52178(m, 1582, s, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = s
c:
	m.G0 = d + 32
	return o
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 448, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		o = c
		goto c
	}
	t = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	w = 2
	x = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(w)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+x&255<<(uint(w)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	k = 1
	*B(p.Add(a, v(u(c))+76)) = b(k)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(k)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = A
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	l = 1
	*I(p.Add(a, v(u(c))+136)) = l
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*I(p.Add(a, v(u(c))+128)) = l
	n = 0
	*I(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, v(u(c))+120)) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = f
	*I(p.Add(a, u(c))) = 10853264
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 1))) = b(n)
	*I(p.Add(a, v(u(c))+440)) = n
	*I(p.Add(a, v(u(c))+436)) = 15060140
	*J(p.Add(a, v(u(c))+428)) = f
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = f
	o = c
	goto c
b:
	return 0
e:
	z = k
	goto f
}
func Fn20022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, o, G, q, K, L, r, s, t, N, O, c, P, w i
	var Q, R, x, y, S, T, U, z, g, V, W, l, X, A, n, f i
	var e, Y, Z, C, D j
	E = m.G0
	d = E - 48
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if F != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[10])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = G
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = q
b:
	m.G0 = d + 48
	return f
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto d
	}
	if u(r-s) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	t = 0
	Fn52178(m, 1582, t, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = t
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if c == 0 {
		f = c
		goto b
	}
	w = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	x = 2
	y = *I(p.Add(a, v(u(l3))+24))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(x)%32)+i(u(y)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+y&255<<(uint(x)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Y
	U = 12
	Z = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	z = 15060140
	*I(p.Add(a, v(u(c))+44)) = z
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = z
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	V = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(V)
	W = 256
	*H(p.Add(a, v(u(c))+96)) = h(W)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	X = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if X&4096 != 0 {
		goto f
	}
	A = 3
g:
	*I(p.Add(a, v(u(c))+52)) = A
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	n = 1
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = n
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = T
	*I(p.Add(a, u(c))) = 10089720
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	f = c
	goto b
f:
	A = l
	goto g
}
func Fn20050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, o, G, q, K, L, r, s, t, N, O, c, P, w i
	var Q, R, x, y, S, T, U, z, g, V, W, l, X, A, n, f i
	var e, Y, Z, C, D j
	E = m.G0
	d = E - 48
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if F != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[10])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = G
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = q
b:
	m.G0 = d + 48
	return f
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto d
	}
	if u(r-s) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	t = 0
	Fn52178(m, 1582, t, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = t
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if c == 0 {
		f = c
		goto b
	}
	w = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	x = 2
	y = *I(p.Add(a, v(u(l3))+24))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(x)%32)+i(u(y)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+y&255<<(uint(x)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Y
	U = 12
	Z = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	z = 15060140
	*I(p.Add(a, v(u(c))+44)) = z
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = z
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	V = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(V)
	W = 256
	*H(p.Add(a, v(u(c))+96)) = h(W)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	X = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if X&4096 != 0 {
		goto f
	}
	A = 3
g:
	*I(p.Add(a, v(u(c))+52)) = A
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	n = 1
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = n
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = T
	*I(p.Add(a, u(c))) = 10097656
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	f = c
	goto b
f:
	A = l
	goto g
}
func Fn20082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, o, G, q, K, L, r, s, t, N, O, c, P, w i
	var Q, R, x, y, S, T, U, z, g, V, W, l, X, A, n, f i
	var e, Y, Z, C, D j
	E = m.G0
	d = E - 48
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if F != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l1))+v(k[10])))
	if o == 512 {
		goto a
	}
	if o == 1024 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = G
	q = 0
	Fn52178(m, 3566, q, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	f = q
b:
	m.G0 = d + 48
	return f
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	if r == s {
		goto d
	}
	if u(r-s) < 2 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = L
	t = 0
	Fn52178(m, 1582, t, d)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = t
		goto b
	}
c:
	return 0
e:
	O = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, O, 9685386)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if c == 0 {
		f = c
		goto b
	}
	w = d + 40
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = e
	Q = *I(p.Add(a, v(u(l3))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	x = 2
	y = *I(p.Add(a, v(u(l3))+24))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R<<(uint(x)%32)+i(u(y)>>6)&67108860)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+y&255<<(uint(x)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Y
	U = 12
	Z = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	z = 15060140
	*I(p.Add(a, v(u(c))+44)) = z
	g = 0
	*B(p.Add(a, v(u(c))+40)) = b(g)
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = z
	*I(p.Add(a, v(u(c))+28)) = g
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	V = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(V)
	W = 256
	*H(p.Add(a, v(u(c))+96)) = h(W)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	l = 1
	*B(p.Add(a, v(u(c))+76)) = b(l)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(l)
	*J(p.Add(a, v(u(c))+56)) = e
	X = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if X&4096 != 0 {
		goto f
	}
	A = 3
g:
	*I(p.Add(a, v(u(c))+52)) = A
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	n = 1
	*I(p.Add(a, v(u(c))+136)) = n
	*B(p.Add(a, v(u(c))+132)) = b(n)
	*I(p.Add(a, v(u(c))+128)) = n
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = T
	*I(p.Add(a, u(c))) = 10092892
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	f = c
	goto b
f:
	A = l
	goto g
}
func Fn20221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, h, t, w, x, y, e, z, A, C, D, k, E, F, G i
	var f, H, l, n, J, K, L, N, o, O, P, Q, q, R, S, r i
	var T, U, V, W, X, Y, Z, g, aa, ab, c i
	var ac, ad j
	s = m.G0
	d = s - 16
	m.G0 = d
	h = 1
	t = Fn12006(m, l0, l1, 0, -1, h, 15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		c = h
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	y = *I(p.Add(a, v(u(l0))+116))
	e = 1
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 1
	E = Fn13022(m, l0+44, C, y, x, 7, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		c = e
		goto b
	}
	G = 31
	*B(p.Add(a, v(u(l0))+104)) = b(G)
	f = *I(p.Add(a, v(u(l0))+44))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 88, 4)))
	l = H << 24
	*I(p.Add(a, v(u(l0))+80)) = l
	if l != 0 {
		goto c
	}
	n = 15
d:
	*B(p.Add(a, v(u(l0))+98)) = b(n)
	J = *I(p.Add(a, v(u(f))+84))
	if u(J) < 2 {
		goto e
	}
	K = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	Fn52179(m, 1105, 888958, 0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = e
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	n = -5
	goto d
e:
	N = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	ac = m.T0[P].(func(*base.Module, i) j)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if ac&-2305843009213693953 == 0 {
		goto f
	}
	q = 0
	Fn52179(m, 1105, 464990, q, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = e
	goto b
f:
	S = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 188, 4)))
	ad = m.T0[U].(func(*base.Module, i) j)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	W = *I(p.Add(a, v(u(l0))+116))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	Y = Fn20222(m, l0, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		c = e
		goto b
	}
g:
	g = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if aa == g {
		c = g
		goto b
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(ab)
	c = g
	goto b
}
func Fn22549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, c, e, o, q, f, r, s, t, w, x, y, g, z, A i
	var C, h, D, E, F, G, k, H, K, L, N, O, P, l, Q, R i
	var T i
	var U j
	_ = E
	d = 0
	n = m.G0
	c = n - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == d {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o == 0 {
		goto b
	}
	Fn20658(m, c+32, l1, 1, 134334, 128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*B(p.Add(a, v(u(c))+28)) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*J(p.Add(a, v(u(c))+12)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = r
	Fn21477(m, l0, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = i(*B(p.Add(a, v(u(c))+32)))
	if t&1 == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(c))+36))
	x = *I(p.Add(a, v(u(c))+12))
	y = *I(p.Add(a, v(u(c))+16))
	g = 1
	Fn20661(m, w, 36165, x, y, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
d:
	G = i(*B(p.Add(a, v(u(c))+28)))
	if G != 1 {
		goto e
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
e:
	K = i(*B(p.Add(a, v(u(c))+32)))
	if K&1 == 0 {
		goto f
	}
	L = *I(p.Add(a, v(u(c))+36))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	O = i(*B(p.Add(a, v(u(c))+34)))
	P = i(*B(p.Add(a, v(u(c))+33)))
	if P != 0 {
		goto g
	}
	l = 2
h:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 10214465, 1))))
	Fn20663(m, L, N, O, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
f:
	m.G0 = c + 48
	return
a:
	return
c:
	A = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if C != 1 {
		goto j
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
j:
	E = Fn10058(m, c+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 3
	goto h
}
func Fn22776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, d, h, k, t, w, f, x, y, z, c, l, g, A, C, D i
	var E, n, e, F, o, G, q, H i
	var K, L, N, O, P, r, Q j
	s = m.G0
	d = s - 64
	m.G0 = d
	h = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = L
	k = d + 20
	base.MemoryCopy(m, k, l1+20, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4))) = l3
	*I(p.Add(a, v(u(d))+56)) = l2
	*I(p.Add(a, v(u(d))+16)) = k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, v(u(l0))+16))
	if u(w-f) < 64 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+16)) = f + 64
	c = f
d:
	if c == 0 {
		goto e
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	*I(p.Add(a, v(u(c))+8)) = 9
	*B(p.Add(a, v(u(c))+12)) = b(l)
	*J(p.Add(a, u(c))) = 1
	*I(p.Add(a, v(u(c))+16)) = c + 20
e:
	g = *I(p.Add(a, v(u(l0))+68))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	if A == 6 {
		goto f
	}
	C = 6
	*B(p.Add(a, v(u(g))+4)) = b(C)
f:
	*I(p.Add(a, u(g))) = c
	if c == 0 {
		goto a
	}
	if c == d {
		goto g
	}
	N = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	D = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = D
	E = i(*B(p.Add(a, v(u(d))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(E)
	n = 20
	e = n
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))) = F
	o = e + 4
	if o != 56 {
		e = o
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + n
g:
	O = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = O
	G = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(l0))+68)) = G + 8
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	r = P + 64
	*J(p.Add(a, v(u(l0))+104)) = r
	Q = *J(p.Add(a, v(u(l0))+96))
	if v(r) < v(Q) {
		goto a
	}
	q = 0
	Fn52178(m, 6110, q, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = d + 64
	return 0
c:
	x = Fn52150(m, l0+12, 64)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto d
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn22878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, D, f, e, k, E, t, w, F, G, K, L, l, x, o, g i
	var y, q, N, n, z, r, A, O, P, c, Q, R, S, T, C, U i
	var V, W, X, Y i
	var d, Z, aa j
	s = 0
	D = m.G0
	f = D - 1040
	m.G0 = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = l2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, u(k))) = E
	t = 1
	w = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	G = Fn26889(m, w, w, k, t, F, s, f+8, f+16, f+12, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if u(l) < 251 {
		o = 1
		goto c
	}
	if u(l) < 65536 {
		o = 3
		goto c
	}
	if u(l) < 16777216 {
		goto f
	}
	x = 9
g:
	o = x
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if u(g) < 251 {
		q = t
		goto d
	}
	if u(g) < 65536 {
		q = 3
		goto d
	}
	if u(g) < 16777216 {
		goto h
	}
	y = 9
i:
	q = y
d:
	N = *I(p.Add(a, v(u(e))+4))
	n = o + l + g + q
	if 251 <= u(n) {
		goto j
	}
	r = 2
e:
	A = Fn22387(m, N, r, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(P)
	c = A + 1
	d = base.I64_extend_i32_u(n)
	if 250 < v(d) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
b:
	T = *I(p.Add(a, v(u(e))+4))
	C = *I(p.Add(a, v(u(e))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn22884(m, T, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(e))+4))
	Fn22884(m, X, G, g)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		m.G0 = f + 1040
		return
	}
a:
	return
f:
	x = 4
	goto g
h:
	y = 4
	goto i
j:
	if !(65536 <= u(n)) {
		r = 4
		goto e
	}
	if u(n) < 16777216 {
		goto l
	}
	z = 10
m:
	r = z
	goto e
l:
	z = 5
	goto m
k:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		Q = 252
		*B(p.Add(a, u(c))) = b(Q)
		goto b
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		R = 253
		*B(p.Add(a, u(c))) = b(R)
		Z = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(Z)
		aa = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(aa)
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	S = 254
	*B(p.Add(a, u(c))) = b(S)
	goto b
}
func Fn23154(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, q, r, s, e, t, w, x, y, z, A, C, d, D, f i
	var E, F, G, g, h, H, K, L, k, N, O, P, Q, R, T, l i
	var U, V, n, W i
	var X j
	_, _ = H, P
	o = m.G0
	c = o - 32
	m.G0 = c
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if -1 < q {
		goto d
	}
	*I(p.Add(a, v(u(l2))+4)) = 0
	r = *I(p.Add(a, u(l2)))
	e = r
e:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		goto b
	}
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 192, 4)))
	d = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f != E {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if F == G {
		goto b
	}
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	H = Fn28750(m, c+12, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = L
	if g != 0 {
		goto g
	}
	k = 0
h:
	Fn23155(m, l0, k, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(c))+12))
	P = Fn23156(m, l2, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	V = i(*B(p.Add(a, v(u(c))+28)))
	if V != 1 {
		goto b
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	W = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, W)
	a = m.M
b:
	m.G0 = c + 32
	return
d:
	s = 0
	*B(p.Add(a, v(u(l2))+11)) = b(s)
	e = l2
	goto e
a:
	return
c:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if T != 1 {
		goto i
	}
	l = 0
	*I(p.Add(a, v(u(c))+24)) = l
	*B(p.Add(a, v(u(c))+28)) = b(l)
	U = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, U)
	a = m.M
i:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
g:
	k = g + 32
	goto h
}
func Fn23560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, s, h, K, e, k, t, l, n, o, w, q, f, x, y, g i
	var r, z, A, L, N, O, C, P, D, Q, E, R, S, F, G, T i
	var U, H, V, W, c i
	var X j
	d = 1
	if l1 == 0 {
		c = d
		goto a
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	s = base.I32_wrap_i64(j(v(X)>>9)) & 1073741823
	if u(s) < 4 {
		c = d
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(K) <= u(l1) {
		c = d
		goto a
	}
	e = h + s
	k = h + 4
	t = l1
b:
	l = k + 4
	if u(e) < u(l) {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if n == 0 {
		c = d
		goto a
	}
	if u(i(u(e-l)>>4)) < u(n) {
		c = d
		goto a
	}
	o = l + n<<4
	w = t + -1
	if w != 0 {
		k = o
		t = w
		goto b
	}
	q = o + 4
	if u(e) < u(q) {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f == 0 {
		c = d
		goto a
	}
	if u(i(u(e-q)>>4)) < u(f) {
		c = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	y = *I(p.Add(a, v(u(l2))+4))
	g = f << 4
	r = g | 9
	if u(y+r) <= u(x) {
		C = y
		goto c
	}
	z = 512
	if u(z) < u(r) {
		goto d
	}
	A = z
e:
	L = Fn28751(m, l2, A+x+-1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto f
	}
	if L != 0 {
		c = d
		goto a
	}
	O = *I(p.Add(a, v(u(l2))+4))
	C = O
c:
	P = *I(p.Add(a, u(l2)))
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(P+C)), 0, 1))) = b(D)
	Q = *I(p.Add(a, v(u(l2))+4))
	E = Q + D
	*I(p.Add(a, v(u(l2))+4)) = E
	R = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+E)), 0, 4))) = 2
	S = *I(p.Add(a, v(u(l2))+4))
	F = 4
	G = S + F
	*I(p.Add(a, v(u(l2))+4)) = G
	T = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(T+G)), 0, 4))) = f
	U = *I(p.Add(a, v(u(l2))+4))
	H = U + F
	*I(p.Add(a, v(u(l2))+4)) = H
	if g == 0 {
		goto g
	}
	V = *I(p.Add(a, u(l2)))
	base.MemoryCopy(m, V+H, q, g)
g:
	W = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+4)) = W + g
	c = 0
a:
	return c
d:
	A = r
	goto e
f:
	return 0
}
func Fn23869(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, c, w, x, y, k, z, A, l, C, D, E, F, G, f i
	var n, H, K, L, g, o, N, O, P, Q, R, S, T, U, q, d i
	var V, h, W, e i
	var X, r j
	s = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	X = *J(p.Add(a, base.MemoryEA(m, 0, 10281536, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = X
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = Fn14657(m, w, c+24, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if k != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+16)) = z
	Fn52178(m, 1286, 0, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	l = 22
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4260, 4)))
	Fn15659(m, c+l, D, 941678, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = i(*B(p.Add(a, v(u(c))+22)))
	if F != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 941678
	Fn52178(m, 1227, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 32
	return e
a:
	return 0
d:
	f = 1
	n = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1500, 4)))
	K = Fn23878(m, n, f, f, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		e = f
		goto b
	}
	g = 1
	o = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1500, 4)))
	O = Fn23878(m, o, 0, g, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		e = g
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 292, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, Q, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8964, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(V+-3) < 2 {
		e = 0
		goto b
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = r
	h = 0
	*I(p.Add(a, v(u(d))+588)) = h
	*B(p.Add(a, v(u(d))+76)) = b(h)
	*I(p.Add(a, v(u(d))+72)) = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = r
	e = h
	goto b
}
func Fn24366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, f, q, r, s, t, w, x, k, l, c, y, z, A, C, D i
	var E, e, F, g, G, H, J, d, K, L, N, n, O, o, P, h i
	_ = A
	j = l5
	f = 0
	q = m.G0
	if l2 == f {
		h = f
		goto b
	}
	if l4 == 0 {
		h = f
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 2 {
		c = 0
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if x != 0 {
		goto d
	}
	k = 0
e:
	if l3 != 0 {
		goto f
	}
	l = 0
g:
	c = l
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(F-g) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	d = g
j:
	if d != 0 {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(j)
	return c
b:
	return h
a:
	return 0
d:
	k = l2
	goto e
f:
	l = k
	goto g
h:
	n = Fn13828(m, 44, l0, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
	return 0
i:
	G = Fn52150(m, e, 8)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = G
		goto j
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = N + 1
	goto l
m:
	o = Fn24403(m, n, l1, l2, l3, l4, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10228160
	h = o
	goto b
}
func Fn24367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, f, o, q, r, s, t, w, k, c, x, y, z, A, C, D i
	var e, E, g, F, G, H, d, J, K, L, l, N, n, O, h i
	_ = z
	j = l5
	f = 0
	o = m.G0
	if l2 == f {
		h = f
		goto b
	}
	if l4 == 0 {
		h = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 3 {
		c = 0
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if (l3^w)&1 != 0 {
		goto d
	}
	k = l2
e:
	c = k
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(E-g) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	d = g
h:
	if d != 0 {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(j)
	return c
b:
	return h
a:
	return 0
d:
	k = 0
	goto e
f:
	l = Fn13828(m, 44, l0, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	return 0
g:
	F = Fn52150(m, e, 8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto h
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = L + 1
	goto j
k:
	n = Fn24403(m, l, l1, l2, l3, l4, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10228104
	h = n
	goto b
}
func Fn24368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, f, o, q, r, s, t, w, k, c, x, y, z, A, C, D i
	var e, E, g, F, G, H, d, J, K, L, l, N, n, O, h i
	_ = z
	j = l5
	f = 0
	o = m.G0
	if l2 == f {
		h = f
		goto b
	}
	if l4 == 0 {
		h = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 1 {
		c = 0
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))))
	if (l3^w)&1 != 0 {
		goto d
	}
	k = l2
e:
	c = k
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(E-g) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(e))+4)) = g + 8
	d = g
h:
	if d != 0 {
		goto i
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))) = b(j)
	return c
b:
	return h
a:
	return 0
d:
	k = 0
	goto e
f:
	l = Fn13828(m, 44, l0, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l != 0 {
		goto k
	}
	return 0
g:
	F = Fn52150(m, e, 8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		d = F
		goto h
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = L + 1
	goto j
k:
	n = Fn24403(m, l, l1, l2, l3, l4, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 10228016
	h = n
	goto b
}
func Fn24931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var c, d, f, r, s j
	var t, b, w, e, x, y, z, A, B, l, g, C, n, D, E, F i
	var G, K, L, o, k, N, q, O, P, Q, R, S i
	_, _, _, _, _ = A, D, G, O, R
	c = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	w = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(w)
	d = c
c:
	if v(d) < v(l3) {
		goto d
	}
	e = Fn17561(m, l0+104)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = f
	y = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 126, 2))) = h(y)
	Fn24924(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 17903528, 4)))
	*I(p.Add(a, v(u(b))+8)) = B
	r = *J(p.Add(a, base.MemoryEA(m, 0, 17903536, 8)))
	*J(p.Add(a, v(u(b))+16)) = r
	l = *I(p.Add(a, v(u(l0))+20))
	if l != 0 {
		n = l
		goto e
	}
	g = Fn9012(m, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	*I(p.Add(a, v(u(l0))+24)) = g
	n = g
e:
	D = Fn17708(m, e, b+8, b+24, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24900(m, l0, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn17561(m, b+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 48
	return
b:
	d = d + 1
	goto c
a:
	Q = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = Fn17561(m, b+24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto f
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
f:
	return
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2+base.I32_wrap_i64(d)<<2)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o != 0 {
		q = o
		goto g
	}
	k = Fn9012(m, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = k
	q = k
g:
	O = Fn17727(m, b+24, L+76, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, h, k, G, H, e, K, o, f, q, b, L, c, r i
	var s, l, t, w, x, y, n, N, z, O, A, B, P, C, Q, R i
	var S, D, T i
	var U, V, g j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(E) {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = l1 * 80
	if u(F-h) < u(k) {
		goto b
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
c:
	if e != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	G = Fn52150(m, d, k)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = G
		goto c
	}
	return 0
d:
	K = *I(p.Add(a, v(u(l0))+8))
	if K == 0 {
		goto e
	}
	o = 0
	f = o
	q = o
f:
	b = e + f
	L = *I(p.Add(a, v(u(l0))+4))
	c = L + f
	base.MemoryCopy(m, b, c, i(48))
	r = 48
	s = b + r
	l = c + r
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = U
	t = 56
	w = c + t
	V = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8))) = V
	g = 0
	*J(p.Add(a, u(w))) = g
	*J(p.Add(a, u(l))) = g
	x = 64
	y = b + x
	n = c + x
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = N
	z = 68
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = O
	A = 72
	B = c + A
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4))) = P
	C = 76
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 4))) = Q
	R = *I(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = g
	*I(p.Add(a, u(l))) = R
	S = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(n))) = S
	D = q + 1
	T = *I(p.Add(a, v(u(l0))+8))
	if u(D) < u(T) {
		f = f + 80
		q = D
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	goto a
}
func Fn25855(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, b, w, x, y, z, h, e, k, A, B, l, f, n, C i
	var D, g, E, o, F, c, G, q, H, r, K, L, N, O, P, Q i
	var s, R, T, U, V i
	var W j
	_, _ = G, K
	d = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	x = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, v(u(l0))+40))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	h = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6936, 4)))
	if e == d {
		f = d
		goto b
	}
	k = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A == k {
		f = k
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if B != 0 {
		goto d
	}
	l = 0
e:
	f = l
b:
	n = 0
	m.T0[z].(func(*base.Module, i, i, i, i, i, i, i, i))(m, b+8, h, y, n, x, w, n, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6936, 4)))
	if g == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	if o == 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(b))+16))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	G = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	q = b + 16
g:
	H = *I(p.Add(a, v(u(b))+20))
	if c < 0 {
		goto h
	}
	r = c
i:
	K = Fn9639(m, o+56, q, r)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
a:
	s = *I(p.Add(a, v(u(b))+8))
	if s != 1 {
		goto j
	}
	R = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+120)) = R
j:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < T {
		goto k
	}
	U = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, U, V&2147483647)
	a = m.M
k:
	m.G0 = b + 32
	return base.B2i32(s == 1)
d:
	l = b + 16
	goto e
c:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < O {
		goto l
	}
	P = *I(p.Add(a, v(u(b))+16))
	Q = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, P, Q&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	return 0
f:
	q = F
	goto g
h:
	r = H
	goto i
}
func Fn25938(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.M
	var b, l, n, G, o, q, H, K, L, r, N, d, s, t, O, P i
	var Q, w, x, R, e, y, z, S, T, U, A i
	var f, V, W, g, X, Y, Z, h, aa, ab, B, C, ac, D, k, E j
	var ad, F, c j
	b = l1
	f = 0
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(l+-1) < 2 {
		goto d
	}
	if l == 100 {
		c = l0
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	if V&l0 == 0 {
		g = l0
		goto e
	}
	W = Fn25938(m, l0, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = W | l0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.B2i32(X&l0 == 0) == 0 {
		goto f
	}
	c = g
a:
	return c | f
f:
	b = o
	f = g | f
	goto c
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	if Y&l0 == 0 {
		h = l0
		goto g
	}
	Z = Fn25938(m, l0, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	h = Z | l0
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
	if base.B2i32(aa&l0 == 0) == 0 {
		goto h
	}
	c = h
	goto a
b:
	return 0
h:
	L = *I(p.Add(a, v(u(b))+32))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	B = ab | h
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if r == 0 {
		k = B
		goto i
	}
	N = *I(p.Add(a, v(u(b))+76))
	C = B
	d = N
	s = r << 2
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 188, 4)))
	ac = m.T0[P].(func(*base.Module, i) j)(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	D = ac | C
	w = s + -4
	if w != 0 {
		C = D
		d = d + 4
		s = w
		goto j
	}
	k = D
i:
	x = *I(p.Add(a, v(u(b))+64))
	if x == 0 {
		c = k
		goto a
	}
	R = *I(p.Add(a, v(u(b))+60))
	E = k
	e = R
	y = x << 2
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 188, 4)))
	ad = m.T0[T].(func(*base.Module, i) j)(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	F = ad | E
	A = y + -4
	if A != 0 {
		E = F
		e = e + 4
		y = A
		goto k
	}
	c = F
	goto a
}
func Fn25963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, c, b, o, f, q, g, h, r, s, k, t, w, x, y i
	var z i
	var d, A, l, B, C j
	n = m.G0
	e = n - 48
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	base.MemoryCopy(m, e, b, i(48))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	f = *I(p.Add(a, v(u(b))+48))
	d = 0
	*J(p.Add(a, v(u(b))+48)) = d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	g = *I(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+64)) = d
	h = b + 56
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	s = *I(p.Add(a, v(u(b))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	k = b + 72
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = d
	*I(p.Add(a, v(u(b))+48)) = f
	*I(p.Add(a, v(u(b))+64)) = g
	base.MemoryCopy(m, b, c, i(48))
	if b == c {
	} else {
		A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		x = *I(p.Add(a, v(u(c))+48))
		*I(p.Add(a, v(u(b))+48)) = x
		y = *I(p.Add(a, v(u(c))+52))
		*I(p.Add(a, v(u(b))+52)) = y
		*J(p.Add(a, v(u(b))+56)) = A
		l = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = l
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = l
		z = *I(p.Add(a, v(u(b))+72))
		if z == 0 {
		} else {
			*I(p.Add(a, v(u(b))+72)) = 0
		}
		B = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
		*J(p.Add(a, v(u(b))+64)) = B
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
		*J(p.Add(a, v(u(b))+72)) = C
	}
	base.MemoryCopy(m, c, e, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = w
	*I(p.Add(a, v(u(c))+72)) = t
	*I(p.Add(a, v(u(c))+68)) = q
	*I(p.Add(a, v(u(c))+64)) = g
	*I(p.Add(a, v(u(c))+60)) = s
	*I(p.Add(a, v(u(c))+56)) = r
	*I(p.Add(a, v(u(c))+52)) = o
	*I(p.Add(a, v(u(c))+48)) = f
	return
}
func Fn25967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, e, f, C, l, D, n, E, o, F, q, G, H, g i
	var h, K, r, L, s, N, t, O, w, P, Q, k, x, y, z i
	var A, B j
	if l1 != l2 {
		d = 0
		for {
			b = l1 + d
			c = l3 + d
			base.MemoryCopy(m, c, b, i(48))
			if l1 == l3 {
			} else {
				e = b + 48
				f = c + 56
				C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				if C == 0 {
				} else {
					*I(p.Add(a, u(f))) = 0
				}
				l = c + 48
				D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = D
				n = 52
				E = *I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4))) = E
				o = b + 56
				F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
				*I(p.Add(a, u(f))) = F
				q = 60
				G = *I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4))) = G
				A = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = A
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = A
				H = *I(p.Add(a, u(l)))
				*I(p.Add(a, u(e))) = H
				g = b + 64
				h = c + 72
				K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if K == 0 {
				} else {
					*I(p.Add(a, u(h))) = 0
				}
				r = c + 64
				L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = L
				s = 68
				N = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = N
				t = b + 72
				O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				*I(p.Add(a, u(h))) = O
				w = 76
				P = *I(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))) = P
				B = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = B
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = B
				Q = *I(p.Add(a, u(r)))
				*I(p.Add(a, u(g))) = Q
			}
			k = d + 80
			x = l1 + k
			if x != l2 {
				d = k
				continue
			}
			break
			break
		}
		y = l3 + k
		z = x
	} else {
		y = l3
		z = l1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = y
	*I(p.Add(a, u(l0))) = z
	return
}
func Fn25969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, c, l, n, e, o, f, E, F, q, G, r, H, s, K i
	var L, t, g, w, h, N, O, x, P, y, Q, z, R, S, k, A i
	var B i
	var C, D j
	if l1 != l2 {
		d = 0
		for {
			b = l1 + d
			c = l3 + d
			l = -80
			base.MemoryCopy(m, c+l, b+l, i(48))
			if l1 == l3 {
			} else {
				n = -32
				e = b + n
				o = c + n
				f = c + -24
				E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
				if E == 0 {
				} else {
					*I(p.Add(a, u(f))) = 0
				}
				F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = F
				q = -28
				G = *I(p.Add(a, base.MemoryEA(m, v(u(b+q)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 4))) = G
				r = b + -24
				H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
				*I(p.Add(a, u(f))) = H
				s = -20
				K = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = K
				C = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = C
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = C
				L = *I(p.Add(a, u(o)))
				*I(p.Add(a, u(e))) = L
				t = -16
				g = b + t
				w = c + t
				h = c + -8
				N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				if N == 0 {
				} else {
					*I(p.Add(a, u(h))) = 0
				}
				O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = O
				x = -12
				P = *I(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = P
				y = b + -8
				Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
				*I(p.Add(a, u(h))) = Q
				z = -4
				R = *I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 4))) = R
				D = 0
				*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = D
				*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = D
				S = *I(p.Add(a, u(w)))
				*I(p.Add(a, u(g))) = S
			}
			k = d + -80
			if l1+k != l2 {
				d = k
				continue
			}
			break
			break
		}
		A = l2
		B = l3 + k
	} else {
		A = l1
		B = l3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = B
	*I(p.Add(a, u(l0))) = A
	return
}
func Fn26607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, A, C, g, D, E, F, k, G, J, K, L, N, c, O i
	var P, Q, R, S, T, l, e, f, n, o, q, U, V, W, X, Y i
	var Z, aa, ab, r, ac, s, t, ad, w, x, y, ae i
	var af j
	_ = W
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 280, 4)))
	g = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 116, 4)))
	k = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	switch k + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if k == 15 {
		goto e
	}
	K = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(K)
b:
	m.G0 = d + 16
	return
e:
	ae = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(ae)
	goto b
d:
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 280, 4)))
	c = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 188, 4)))
	af = m.T0[Q].(func(*base.Module, i) j)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if -1 < af {
		goto f
	}
	S = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(S)
	goto b
c:
	J = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(J)
	goto b
a:
	return
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	if T != 0 {
		goto g
	}
	l = 0
	x = l
	y = l
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))) = b(x)
	*B(p.Add(a, u(l0))) = b(y)
	goto b
g:
	e = 0
	f = e
	n = e
	o = e
	q = e
i:
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 668, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+116))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+f)), 0, 4)))
	Fn26607(m, d+14, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))))
	r = q | ab
	ac = i(*B(p.Add(a, v(u(d))+14)))
	s = o | ac
	t = n + 1
	ad = *I(p.Add(a, v(u(c))+128))
	if u(t) < u(ad) {
		f = f + 4
		n = t
		o = s
		q = r
		goto i
	}
	w = 1
	x = r & w
	y = s & w
	goto h
}
func Fn26646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, C, c, l, e, q, r, D, E, n, F, G, s, J, K, d i
	var t, L, N, O, w, P, f, g, x, Q, R, y, S, T, z, A i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai j
	_, _, _, _ = J, V, Z, ad
	o = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(o)
	*I(p.Add(a, v(u(c))+24)) = o
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 4)))
	*I(p.Add(a, v(u(c))+16)) = e
	q = *I(p.Add(a, v(u(l1))+80))
	*I(p.Add(a, v(u(c))+12)) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 5, 1))))
	if D != 1 {
		goto a
	}
	if e == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	n = 0
e:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+n)), 0, 1))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+1+F)), 0, 1))))
	if G&23 == 0 {
		goto f
	}
	s = n + 1
	if u(e) <= u(s) {
		goto a
	}
	n = s
	goto e
b:
	m.G0 = c + 32
	return
c:
	af = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ag != 1 {
		goto g
	}
	ah = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ah)
	a = m.M
g:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	return
a:
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = Fn44023(m, ac, l, c+12, l2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	goto b
f:
	J = Fn28750(m, c+12, e<<1+3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(c))+12))
	if d == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+16))
	L = *I(p.Add(a, v(u(c))+24))
	if u(L) <= u(t) {
		goto d
	}
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 1))) = b(N)
d:
	O = *I(p.Add(a, v(u(l1))+80))
	w = *I(p.Add(a, v(u(l1))+84))
	if w == 0 {
		goto h
	}
	P = 30768
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(P)
	f = d + 2
	g = O
	x = w
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(Q)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(R)
	y = 1
	S = i(*B(p.Add(a, u(g))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S&15+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+y)), 0, 1))) = b(T)
	z = f + 2
	A = x + -1
	if A != 0 {
		f = z
		g = g + y
		x = A
		goto i
	}
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(U)
j:
	Y = *I(p.Add(a, v(u(l1))+84))
	*I(p.Add(a, v(u(c))+16)) = Y<<1 + 2
	Z = Fn28763(m, l2, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = i(*B(p.Add(a, v(u(c))+28)))
	if ab != 1 {
		goto b
	}
	Fn9058(m, d)
	a = m.M
	goto b
h:
	V = 0
	W = i(*B(p.Add(a, k[12])))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(W)
	X = i(*H(p.Add(a, k[13])))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(X)
	goto j
}
func Fn26880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, l, n, o, q, e, r, s, t, w, b, F, x, y i
	var G, H, K, z, f, A, g, B, L, N, C, h, k, O, D, P i
	var Q, R, S, T j
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Q
	n = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = R
	D = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn26884(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn26882(m, d+12, w, q, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = S
	y = 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = T
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = G + 16
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	f = K - z
	A = H - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = A
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = B
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = g
	C = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if C == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (C-h+15)&-16
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, O-k)
	a = m.M
k:
	D = B
	goto c
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
}
func Fn27324(m *base.Module, l0 int32) {
	a := m.M
	var d, k, l, g, j, A, C, D, n, E, o, q, F, e, G, r i
	var f, K, s, L, N, t, c, w, O, P, Q, R, S, T, U, V i
	var W, X, Y, Z, x, aa, ab, ac, ad, ae, y, z, af, ag i
	_, _ = R, ac
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto d
	}
	g = k + 4
	j = l
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 240, 4)))
	m.T0[C].(func(*base.Module, i))(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if n != 0 {
		g = g + 4
		j = n
		goto e
	}
d:
	E = *I(p.Add(a, v(u(l0))+4))
	if E == 0 {
		goto f
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1784, 4)))
	*I(p.Add(a, v(u(l0))+1784)) = o
	if q == o {
		goto g
	}
	Fn9058(m, q)
	a = m.M
g:
	F = 0
	*B(p.Add(a, v(u(l0))+1780)) = b(F)
	e = *I(p.Add(a, v(u(l0))+1768))
	if e == 0 {
		goto h
	}
	Fn16430(m, e+20)
	a = m.M
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	Fn9058(m, G)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 8))) = 0
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4))) = r
	*I(p.Add(a, v(u(l0))+1768)) = r
h:
	f = *I(p.Add(a, v(u(l0))+1772))
	if f == 0 {
		goto i
	}
	Fn16430(m, f+20)
	a = m.M
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	Fn9058(m, K)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = 0
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = s
	*I(p.Add(a, v(u(l0))+1772)) = s
i:
	L = i(*B(p.Add(a, v(u(l0))+1706)))
	if L != 1 {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 340, 4)))
	t = N + -1
	*I(p.Add(a, v(u(d))+340)) = t
	c = *I(p.Add(a, v(u(l0))+4))
	if t == 0 {
		goto k
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4)))
	if w == 0 {
		goto l
	}
	Fn28420(m, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+468)) = 0
l:
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 464, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Z = 0
	*H(p.Add(a, v(u(l0))+1706)) = h(Z)
j:
	x = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 336, 4)))
	y = ae + -1
	*I(p.Add(a, v(u(d))+336)) = y
	if y != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(d))+320))
	if z == 0 {
		goto c
	}
	Fn26325(m, 0, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+320)) = 0
c:
	Fn23914(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
f:
	return
a:
	return
k:
	T = *I(p.Add(a, u(l0)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 204, 4)))
	Fn14698(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 604, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, c, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, t, h, w, x, j, y, k, z, A, C, l, f, D i
	var E, n, b, F, o, g, G, H, K, L, e, N, O, P, q, c i
	r = m.G0
	d = r - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 4))) = 1
	Fn25361(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if t == 0 {
		goto d
	}
	h = 0
	w = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, v(u(l1))+16))
	j = Fn23898(m, l0, w, x, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+100)) = j
	if j == 0 {
		c = h
		goto b
	}
	k = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1500, 4)))
	A = Fn23878(m, l0, k, 1, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	c = k
b:
	m.G0 = d + 16
	return c
a:
	return 0
c:
	e = *I(p.Add(a, v(u(l1))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4))) = l1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1808, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = N
	O = Fn23899(m, l0, e, 21)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	q = e
f:
	c = q
	goto b
d:
	*I(p.Add(a, v(u(l1))+544)) = 1
	*J(p.Add(a, v(u(l1))+436)) = 5
	l = *I(p.Add(a, v(u(l1))+4))
	f = 0
	*I(p.Add(a, v(u(l1))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 10282684
	D = Fn23974(m, l0, l1, f, d+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		*I(p.Add(a, v(u(l1))+4)) = l
		n = 0
		*I(p.Add(a, v(u(l1))+100)) = n
		c = n
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = l
	b = *I(p.Add(a, v(u(l1))+100))
	if b == 0 {
		c = f
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = F + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4))) = o
	*I(p.Add(a, v(u(b))+340)) = o
	g = *I(p.Add(a, v(u(b))+4))
	if g == 0 {
		goto c
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1706, 1))))
	if G&1 == 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 152, 4)))
	m.T0[K].(func(*base.Module, i))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
e:
	q = 0
	goto f
}
func Fn28426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, J, K, e, L, q, c, r, f, N, O, s, P, Q, t i
	var w, x, g, j, y, R, z, A, l, C, n, S, T, D, U, V i
	var E, F, o, W, X, Y i
	_ = X
	G = m.G0
	d = G - 16
	m.G0 = d
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, v(u(l0))+4))
	L = 10072
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(L)
	q = l1 + 2
	if 1 <= e {
		c = q
		r = e
		f = l0 + 12
		for {
			N = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
			O = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(N)>>4))), 10832432, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(O)
			s = 1
			P = i(*B(p.Add(a, u(f))))
			Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P&15+i(k[14]))), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 1))) = b(Q)
			t = c + 2
			w = r + -1
			if w != 0 {
				c = t
				r = w
				f = f + s
				continue
			}
			break
			break
		}
		x = t
		g = e
		j = c + 0
	} else {
		x = q
		g = 0
		j = l1
	}
	y = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(y)
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 1))) = b(y)
	R = 22572
	*H(p.Add(a, v(u(j))+3)) = h(R)
	z = j + 6
	A = J + e
	if A <= g {
		o = z
	} else {
		l = z
		C = A - g
		n = g + l0 + 12
		for {
			S = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			T = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(S)>>4))), 10832432, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(T)
			D = 1
			U = i(*B(p.Add(a, u(n))))
			V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U&15+i(k[14]))), 0, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 1))) = b(V)
			E = l + 2
			F = C + -1
			if F != 0 {
				l = E
				C = F
				n = n + D
				continue
			}
			break
			break
		}
		o = E
	}
	W = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	X = Fn9424(m, o+1, 451413, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		return 0
	}
	m.G0 = d + 16
	return l1
}
func Fn28986(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, h, A, l, X, Y, C, b, c, d, e, f, Z, D, E, aa i
	var ab, ac, j, ad, aK, F, ae, af, aL, s, G, ag, aM, H, ah, ai i
	var aj, aN, t, J, ak, aO, K, al, am, aP, n, L, an, ao, aQ, w i
	var N, ap, aR, O, aq, ar, aS, o, P, as, at, aT, x, Q, au, av i
	var aU, R, aw, ax, aV, y, S, ay, aW, T, az, aA, aX, q, U, aB i
	var aC, aY, z, V, aD, aZ, W, aE, k, g, a0, a1, a2, a3, a4, a5 i
	var aF, aG, aH, aI, a6, r i
	_, _ = a0, a3
	aJ = m.G0
	h = aJ - 32
	m.G0 = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if A != 0 {
		goto f
	}
	r = 0
c:
	m.G0 = h + 32
	return r
f:
	l = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = l
	*I(p.Add(a, v(u(h))+16)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = A
	*I(p.Add(a, v(u(h))+24)) = l + A
	X = l
	Y = l
g:
	C = 0
	b = h + 16
	c = h + 12
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d != e {
		goto h
	}
	aa = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aa
	k = 1
b:
	if k == 0 {
		r = C
		goto c
	}
	g = *I(p.Add(a, v(u(h))+12))
	a0 = base.B2i32(u(g+-768) < 112)
	if u(g+-768) < 112 {
		goto j
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a1+g&255)), 1, 1))))
	if a2&3 != 0 {
		goto a
	}
j:
	if g == 36 {
		goto a
	}
	a3 = base.B2i32(g == 95)
	if g == 95 {
		goto a
	}
	if Y == X {
		r = C
		goto c
	}
	if u(g+-768) < 112 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, 36, 16044356, 4)))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4+g&255)), 1, 1))))
	if a5&4 != 0 {
		goto a
	}
	if 65074 < g {
		goto k
	}
	aF = g + -8255
	if 21 < u(aF) {
		goto e
	}
	if i(1)<<(uint(aF)%32)&2097155 == 0 {
		goto e
	}
a:
	aH = *I(p.Add(a, v(u(h))+16))
	aI = *I(p.Add(a, v(u(h))+20))
	a6 = *I(p.Add(a, v(u(l0))+4))
	if u(aH-aI) < u(a6) {
		X = aI
		Y = aH
		goto g
	}
	r = 1
	goto c
l:
	ab = 255
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 10036800, 1))))
	j = i(u(ab)>>(uint(ac)%32)) & D
	if u((E+112)&ab) < 48 {
		goto m
	}
	ad = j
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ad
	switch ac + -2 {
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
		aE = Z
	case 8:
		goto t
	case 9:
		goto u
	}
v:
	k = aE
	goto b
h:
	f = d + 1
	*I(p.Add(a, u(b))) = f
	Z = 0
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = base.I32_extend8_s(D)
	if E < Z {
		goto l
	}
	aa = E
	goto i
m:
	ad = 0
	goto n
u:
	az = 0
	if f == e {
		q = f
		U = az
		goto w
	}
	aA = d + 2
	*I(p.Add(a, u(b))) = aA
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	q = aA
	U = aX
w:
	aB = j<<6 | U&63
	*I(p.Add(a, u(c))) = aB
	if q != e {
		goto x
	}
	z = q
	V = az
y:
	aD = aB<<6 | V&63
	*I(p.Add(a, u(c))) = aD
	if z != e {
		goto z
	}
	W = 0
A:
	*I(p.Add(a, u(c))) = aD<<6 | W&63
	aE = base.B2i32(u((U+112)&255) < 48) & base.B2i32(base.I32_extend8_s(V) < -64) & base.B2i32(base.I32_extend8_s(W) < -64)
	goto v
t:
	aw = 0
	if f == e {
		y = f
		S = aw
		goto B
	}
	ax = d + 2
	*I(p.Add(a, u(b))) = ax
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	y = ax
	S = aV
B:
	ay = j<<6 | S&63
	*I(p.Add(a, u(c))) = ay
	if y == e {
		T = aw
		goto C
	}
	*I(p.Add(a, u(b))) = y + 1
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	T = aW
C:
	*I(p.Add(a, u(c))) = ay<<6 | T&63
	k = base.B2i32(S&224 == 160) & base.B2i32(base.I32_extend8_s(T) < -64)
	goto b
s:
	aq = 0
	if f == e {
		o = f
		P = aq
		goto D
	}
	ar = d + 2
	*I(p.Add(a, u(b))) = ar
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	o = ar
	P = aS
D:
	as = j<<6 | P&63
	*I(p.Add(a, u(c))) = as
	if o != e {
		goto E
	}
	x = o
	Q = aq
F:
	au = as<<6 | Q&63
	*I(p.Add(a, u(c))) = au
	av = -64
	if x != e {
		goto G
	}
	R = 0
H:
	*I(p.Add(a, u(c))) = au<<6 | R&63
	k = base.B2i32(base.I32_extend8_s(P) < av) & base.B2i32(base.I32_extend8_s(Q) < av) & base.B2i32(base.I32_extend8_s(R) < -64)
	goto b
r:
	al = 0
	if f == e {
		n = f
		L = al
		goto I
	}
	am = d + 2
	*I(p.Add(a, u(b))) = am
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	n = am
	L = aP
I:
	an = j<<6 | L&63
	*I(p.Add(a, u(c))) = an
	if n != e {
		goto J
	}
	w = n
	N = al
K:
	ap = an<<6 | N&63
	*I(p.Add(a, u(c))) = ap
	if w != e {
		goto L
	}
	O = 0
M:
	*I(p.Add(a, u(c))) = ap<<6 | O&63
	k = base.B2i32(base.I32_extend8_s(L) < -112) & base.B2i32(base.I32_extend8_s(N) < -64) & base.B2i32(base.I32_extend8_s(O) < -64)
	goto b
q:
	ai = 0
	if f == e {
		t = f
		J = ai
		goto N
	}
	aj = d + 2
	*I(p.Add(a, u(b))) = aj
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	t = aj
	J = aN
N:
	ak = j<<6 | J&63
	*I(p.Add(a, u(c))) = ak
	if t == e {
		K = ai
		goto O
	}
	*I(p.Add(a, u(b))) = t + 1
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	K = aO
O:
	*I(p.Add(a, u(c))) = ak<<6 | K&63
	k = base.B2i32(base.I32_extend8_s(J) < -96) & base.B2i32(base.I32_extend8_s(K) < -64)
	goto b
p:
	ae = 0
	if f == e {
		s = f
		G = ae
		goto P
	}
	af = d + 2
	*I(p.Add(a, u(b))) = af
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	s = af
	G = aL
P:
	ag = j<<6 | G&63
	*I(p.Add(a, u(c))) = ag
	if s == e {
		H = ae
		goto Q
	}
	*I(p.Add(a, u(b))) = s + 1
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	H = aM
Q:
	*I(p.Add(a, u(c))) = ag<<6 | H&63
	ah = -64
	k = base.B2i32(base.I32_extend8_s(G) < ah) & base.B2i32(base.I32_extend8_s(H) < ah)
	goto b
o:
	if f != e {
		goto R
	}
	F = 0
S:
	*I(p.Add(a, u(c))) = j<<6 | F&63
	k = base.B2i32(base.I32_extend8_s(F) < -64)
	goto b
R:
	*I(p.Add(a, u(b))) = d + 2
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	F = aK
	goto S
J:
	ao = n + 1
	*I(p.Add(a, u(b))) = ao
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	w = ao
	N = aQ
	goto K
L:
	*I(p.Add(a, u(b))) = w + 1
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	O = aR
	goto M
E:
	at = o + 1
	*I(p.Add(a, u(b))) = at
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	x = at
	Q = aT
	goto F
G:
	*I(p.Add(a, u(b))) = x + 1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	R = aU
	goto H
x:
	aC = q + 1
	*I(p.Add(a, u(b))) = aC
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	z = aC
	V = aY
	goto y
z:
	*I(p.Add(a, u(b))) = z + 1
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	W = aZ
	goto A
d:
	if g&-2 != 8204 {
		r = C
		goto c
	}
	goto a
e:
	if g == 95 {
		goto a
	}
	goto d
k:
	aG = g + -65075
	if 28 < u(aG) {
		goto T
	}
	if i(1)<<(uint(aG)%32)&469762051 != 0 {
		goto a
	}
T:
	if g == 65343 {
		goto a
	}
	goto d
	goto d
}
func Fn29819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, l, Y, n, Z, aa, o, q, r, ab, s, t, w, x, ac, y i
	var z, A, B, ad, b, ae, af, C, g, E, F, ag, c, ah, ai, G i
	var H, I, h, K, L, aj, e, ak, al, N, O, P, k, Q, R, am i
	var f, an, ao, S, T, U, V, W i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE j
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ j
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 d
	_ = Z
	X = m.G0
	l = X - 80
	m.G0 = l
	Y = m.G0
	n = Y - 64
	m.G0 = n
	Z = Fn29817(m, l0, l1, l2, l5)
	a = m.M
	aa = Fn29593(m, l3, l2)
	a = m.M
	if aa == 0 {
	} else {
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		aq = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
		*J(p.Add(a, v(u(l2))+8)) = aq
		o = 16
		q = l2 + o
		ar = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		r = l3 + o
		as = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		*J(p.Add(a, u(q))) = as
		*J(p.Add(a, v(u(l3))+8)) = ap
		*J(p.Add(a, u(r))) = ar
		ab = Fn29593(m, l2, l1)
		a = m.M
		if ab == 0 {
		} else {
			at = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			s = l2 + 8
			au = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
			*J(p.Add(a, v(u(l1))+8)) = au
			t = 16
			w = l1 + t
			av = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			x = l2 + t
			aw = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, u(w))) = aw
			*J(p.Add(a, u(s))) = at
			*J(p.Add(a, u(x))) = av
			ac = Fn29593(m, l1, l0)
			a = m.M
			if ac == 0 {
			} else {
				ax = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				y = l1 + 8
				ay = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
				*J(p.Add(a, v(u(l0))+8)) = ay
				z = 16
				A = l0 + z
				az = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				B = l1 + z
				aA = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
				*J(p.Add(a, u(A))) = aA
				*J(p.Add(a, u(y))) = ax
				*J(p.Add(a, u(B))) = az
			}
		}
	}
	m.G0 = n + 64
	ad = m.G0
	b = ad - 16
	m.G0 = b
	aR = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aR
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, u(b))) = aS
	ae = Fn29370(m, b+8, b)
	a = m.M
	if ae == 0 {
		aT = *D(p.Add(a, v(u(b))+8))
		aU = *D(p.Add(a, u(b)))
		C = base.F64_lt(aT, aU)
	} else {
		af = Fn29595(m, l4, l3)
		a = m.M
		C = af
	}
	m.G0 = b + 16
	if C == 0 {
	} else {
		aB = *J(p.Add(a, v(u(l3))+8))
		aC = *J(p.Add(a, v(u(l4))+8))
		*J(p.Add(a, v(u(l3))+8)) = aC
		g = 16
		E = l3 + g
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		F = l4 + g
		aE = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
		*J(p.Add(a, u(E))) = aE
		*J(p.Add(a, v(u(l4))+8)) = aB
		*J(p.Add(a, u(F))) = aD
		ag = m.G0
		c = ag - g
		m.G0 = c
		aV = *D(p.Add(a, v(u(l3))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aV
		aW = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, u(c))) = aW
		ah = Fn29370(m, c+8, c)
		a = m.M
		if ah == 0 {
			aX = *D(p.Add(a, v(u(c))+8))
			aY = *D(p.Add(a, u(c)))
			G = base.F64_lt(aX, aY)
		} else {
			ai = Fn29595(m, l3, l2)
			a = m.M
			G = ai
		}
		m.G0 = c + 16
		if G == 0 {
		} else {
			aF = *J(p.Add(a, v(u(l2))+8))
			H = 8
			I = l3 + H
			aG = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
			*J(p.Add(a, v(u(l2))+8)) = aG
			h = 16
			K = l2 + h
			aH = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
			L = l3 + h
			aI = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
			*J(p.Add(a, u(K))) = aI
			*J(p.Add(a, u(I))) = aF
			*J(p.Add(a, u(L))) = aH
			aj = m.G0
			e = aj - h
			m.G0 = e
			aZ = *D(p.Add(a, v(u(l2))+8))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aZ
			a0 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
			*D(p.Add(a, u(e))) = a0
			ak = Fn29370(m, e+H, e)
			a = m.M
			if ak == 0 {
				a1 = *D(p.Add(a, v(u(e))+8))
				a2 = *D(p.Add(a, u(e)))
				N = base.F64_lt(a1, a2)
			} else {
				al = Fn29595(m, l2, l1)
				a = m.M
				N = al
			}
			m.G0 = e + 16
			if N == 0 {
			} else {
				aJ = *J(p.Add(a, v(u(l1))+8))
				O = 8
				P = l2 + O
				aK = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
				*J(p.Add(a, v(u(l1))+8)) = aK
				k = 16
				Q = l1 + k
				aL = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
				R = l2 + k
				aM = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				*J(p.Add(a, u(Q))) = aM
				*J(p.Add(a, u(P))) = aJ
				*J(p.Add(a, u(R))) = aL
				am = m.G0
				f = am - k
				m.G0 = f
				a3 = *D(p.Add(a, v(u(l1))+8))
				*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = a3
				a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*D(p.Add(a, u(f))) = a4
				an = Fn29370(m, f+O, f)
				a = m.M
				if an == 0 {
					a5 = *D(p.Add(a, v(u(f))+8))
					a6 = *D(p.Add(a, u(f)))
					S = base.F64_lt(a5, a6)
				} else {
					ao = Fn29595(m, l1, l0)
					a = m.M
					S = ao
				}
				m.G0 = f + 16
				if S == 0 {
				} else {
					aN = *J(p.Add(a, v(u(l0))+8))
					T = l1 + 8
					aO = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
					*J(p.Add(a, v(u(l0))+8)) = aO
					U = 16
					V = l0 + U
					aP = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
					W = l1 + U
					aQ = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
					*J(p.Add(a, u(V))) = aQ
					*J(p.Add(a, u(T))) = aN
					*J(p.Add(a, u(W))) = aP
				}
			}
		}
	}
	m.G0 = l + 80
	return
}
func Fn30287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, L, e, n, s, t, w, N, x, O, P, Q, f, R, S, j i
	var T, c, U, y, V, W, z, X, o, Y, g, Z, aa, ab, ac, k i
	var q, A, C, l, E, ad, r, ae, af, ag, ah, ai, F i
	var aj, ak, G, H, J, al, am, an, K, ao, ap d
	h = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(h)
	*B(p.Add(a, v(u(e))+14)) = b(h)
	*B(p.Add(a, v(u(e))+13)) = b(h)
	n = e + 4
	s = e + 15
	t = e + 14
	w = e + 13
	N = Fn30292(m, l1, l2, l3, l4, s, t, w)
	a = m.M
	if N == h {
		goto d
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))) = b(x)
	*I(p.Add(a, u(n))) = x
e:
	f = *I(p.Add(a, v(u(e))+4))
	if f == 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(e))+8)))
	if R != 0 {
		goto f
	}
	switch f + 1 {
	case 0, 2:
		goto g
	default:
	}
	X = i(*B(p.Add(a, v(u(e))+13)))
	if X != 0 {
		goto h
	}
	o = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	Z = Fn30294(m, l1, l2)
	a = m.M
	if Z != 0 {
		k = o
		goto b
	}
	aa = Fn30294(m, l1, l3)
	a = m.M
	if aa != 0 {
		k = o
		goto b
	}
	ab = Fn29296(m, l2, l3)
	a = m.M
	if ab != 0 {
		k = o
		goto b
	}
	am = Fn30295(m, l2, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = am
	an = Fn30095(m, l2, l3, l0)
	a = m.M
	*D(p.Add(a, u(g))) = an
	ac = Fn30049(m, g+8, g)
	a = m.M
	k = ac
b:
	m.G0 = g + 16
	l = k
c:
	if l != 0 {
		goto i
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ad)
	F = E
j:
	m.G0 = e + 16
	return F & 1
d:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Fn30293(m, n, l1, l2, l3, O, P, Q)
	a = m.M
	goto e
a:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))))
	F = ai ^ 1
	goto j
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = ag - f
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(l4))+12)) = ah - f
	goto a
g:
	S = i(*B(p.Add(a, v(u(e))+15)))
	if S != 0 {
		goto k
	}
	j = l3
l:
	T = m.G0
	c = T - 64
	m.G0 = c
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ak
	U = Fn29370(m, c+40, c+16)
	a = m.M
	if U != 0 {
		z = 0
		goto m
	}
	y = 10841392
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+16)) = y
	G = *D(p.Add(a, v(u(j))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = G
	H = *D(p.Add(a, v(u(j))+8))
	*D(p.Add(a, v(u(c))+48)) = H
	*D(p.Add(a, v(u(c))+32)) = G
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if 0 < V {
		goto n
	}
	J = d(-0.017453292519943295)
o:
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(H, J)
	Fn29844(m, c+8)
	a = m.M
	al = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(c))+24)) = al
	W = Fn30291(m, l0, c+40, c+16, l1)
	a = m.M
	z = W
m:
	m.G0 = c + 64
	l = z
	goto c
k:
	j = l2
	goto l
n:
	J = d(0.017453292519943295)
	goto o
h:
	q = 0
	A = base.B2i32(q < f) - base.B2i32(f < q)
	K = d(3.141592653589793)
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(K, ao), ap), K) != 0 {
		goto p
	}
	C = A
q:
	l = C
	goto c
p:
	C = q - A
	goto q
i:
	r = *I(p.Add(a, v(u(e))+4))
	if r*l < 1 {
		goto r
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ae + r
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = af + r
	goto a
}
func Fn30299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, L, e, n, s, t, w, N, x, O, P, Q, f, R, S, j i
	var T, c, U, y, V, W, z, X, o, Y, g, Z, aa, ab, ac, k i
	var q, A, C, l, E, ad, r, ae, af, ag, ah, ai, F i
	var aj, ak, G, H, J, al, am, an, K, ao, ap d
	h = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(h)
	*B(p.Add(a, v(u(e))+14)) = b(h)
	*B(p.Add(a, v(u(e))+13)) = b(h)
	n = e + 4
	s = e + 15
	t = e + 14
	w = e + 13
	N = Fn30302(m, l1, l2, l3, l4, s, t, w)
	a = m.M
	if N == h {
		goto d
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))) = b(x)
	*I(p.Add(a, u(n))) = x
e:
	f = *I(p.Add(a, v(u(e))+4))
	if f == 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(e))+8)))
	if R != 0 {
		goto f
	}
	switch f + 1 {
	case 0, 2:
		goto g
	default:
	}
	X = i(*B(p.Add(a, v(u(e))+13)))
	if X != 0 {
		goto h
	}
	o = 0
	Y = m.G0
	g = Y - 16
	m.G0 = g
	Z = Fn29296(m, l1, l2)
	a = m.M
	if Z != 0 {
		k = o
		goto b
	}
	aa = Fn29296(m, l1, l3)
	a = m.M
	if aa != 0 {
		k = o
		goto b
	}
	ab = Fn29296(m, l2, l3)
	a = m.M
	if ab != 0 {
		k = o
		goto b
	}
	am = Fn30095(m, l2, l1, l0)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = am
	an = Fn30095(m, l2, l3, l0)
	a = m.M
	*D(p.Add(a, u(g))) = an
	ac = Fn30049(m, g+8, g)
	a = m.M
	k = ac
b:
	m.G0 = g + 16
	l = k
c:
	if l != 0 {
		goto i
	}
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ad)
	F = E
j:
	m.G0 = e + 16
	return F & 1
d:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Fn30303(m, n, l1, l2, l3, O, P, Q)
	a = m.M
	goto e
a:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))))
	F = ai ^ 1
	goto j
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = ag - f
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(l4))+12)) = ah - f
	goto a
g:
	S = i(*B(p.Add(a, v(u(e))+15)))
	if S != 0 {
		goto k
	}
	j = l3
l:
	T = m.G0
	c = T - 64
	m.G0 = c
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aj
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = ak
	U = Fn29370(m, c+40, c+16)
	a = m.M
	if U != 0 {
		z = 0
		goto m
	}
	y = 10841392
	*I(p.Add(a, v(u(c))+40)) = y
	*I(p.Add(a, v(u(c))+16)) = y
	G = *D(p.Add(a, v(u(j))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = G
	H = *D(p.Add(a, v(u(j))+8))
	*D(p.Add(a, v(u(c))+48)) = H
	*D(p.Add(a, v(u(c))+32)) = G
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
	if 0 < V {
		goto n
	}
	J = d(-0.017453292519943295)
o:
	*D(p.Add(a, v(u(c))+8)) = base.F64_add(H, J)
	Fn29844(m, c+8)
	a = m.M
	al = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, v(u(c))+24)) = al
	W = Fn30039(m, l0, c+40, c+16, l1)
	a = m.M
	z = W
m:
	m.G0 = c + 64
	l = z
	goto c
k:
	j = l2
	goto l
n:
	J = d(0.017453292519943295)
	goto o
h:
	q = 0
	A = base.B2i32(q < f) - base.B2i32(f < q)
	K = d(3.141592653589793)
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(K, ao), ap), K) != 0 {
		goto p
	}
	C = A
q:
	l = C
	goto c
p:
	C = q - A
	goto q
i:
	r = *I(p.Add(a, v(u(e))+4))
	if r*l < 1 {
		goto r
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ae + r
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = af + r
	goto a
}
func Fn30398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, b, y, z, A, c, d, e, B, C, f, g, h, k, D, E i
	var l, n, o, q, F, G, r, s, t, w i
	var H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y j
	x = m.G0
	b = x - 80
	m.G0 = b
	Fn30397(m, l0, l1, l2, l3, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn30381(m, l4, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	I = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	*J(p.Add(a, v(u(l3))+8)) = I
	c = 16
	d = l3 + c
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	e = l4 + c
	L = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(d))) = L
	*J(p.Add(a, v(u(l4))+8)) = H
	*J(p.Add(a, u(e))) = K
	B = Fn30381(m, l3, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	f = l3 + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, v(u(l2))+8)) = O
	g = 16
	h = l2 + g
	P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l3 + g
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = Q
	*J(p.Add(a, u(f))) = N
	*J(p.Add(a, u(k))) = P
	D = Fn30381(m, l2, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = l2 + 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = S
	n = 16
	o = l1 + n
	T = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	q = l2 + n
	U = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, u(o))) = U
	*J(p.Add(a, u(l))) = R
	*J(p.Add(a, u(q))) = T
	F = Fn30381(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = l1 + 8
	W = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = W
	s = 16
	t = l0 + s
	X = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = l1 + s
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = Y
	*J(p.Add(a, u(r))) = V
	*J(p.Add(a, u(w))) = X
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn30721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn30722(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn30723(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn31023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn31024(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn31025(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn31376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, U, V, l, c, n, W, X, o, q, r, s, b, Y, Z i
	var t, w, x, aa, y, e, ab, z, A, B, ac, ad, C, f, E, ae i
	var af, F, g, G, H, ag, ah, K, L, N, O, P, Q, R i
	var S, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as d
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	T = m.G0
	k = T - 64
	m.G0 = k
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(h, ai) != 0 {
		goto d
	}
	if base.F64_gt(S, h) == 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = V
	l = 24
	c = l1 + l
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	n = l2 + l
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(c))) = au
	av = *J(p.Add(a, v(u(l1))+16))
	aw = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l1))+16)) = aw
	*J(p.Add(a, u(n))) = at
	*I(p.Add(a, u(l2))) = U
	*J(p.Add(a, v(u(l2))+16)) = av
	aj = *D(p.Add(a, u(c)))
	ak = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aj, ak) == 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	o = 24
	q = l0 + o
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = l1 + 16
	s = l1 + o
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(q))) = ay
	az = *J(p.Add(a, v(u(l0))+16))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aA
	*I(p.Add(a, u(l1))) = W
	*J(p.Add(a, u(s))) = ax
	*J(p.Add(a, u(r))) = az
c:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	ao = *D(p.Add(a, v(u(l2))+24))
	if base.F64_gt(an, ao) == 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ad
	C = 24
	f = l2 + C
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	E = l3 + C
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(f))) = aO
	aP = *J(p.Add(a, v(u(l2))+16))
	aQ = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l2))+16)) = aQ
	*J(p.Add(a, u(E))) = aN
	*I(p.Add(a, u(l3))) = ac
	*J(p.Add(a, v(u(l3))+16)) = aP
	ap = *D(p.Add(a, u(f)))
	aq = *D(p.Add(a, v(u(l1))+24))
	if base.F64_gt(ap, aq) == 0 {
		goto b
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = af
	F = 24
	g = l1 + F
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	G = l2 + 16
	H = l2 + F
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(g))) = aS
	aT = *J(p.Add(a, v(u(l1))+16))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, v(u(l1))+16)) = aU
	*I(p.Add(a, u(l2))) = ae
	*J(p.Add(a, u(H))) = aR
	*J(p.Add(a, u(G))) = aT
	ar = *D(p.Add(a, u(g)))
	as = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(ar, as) == 0 {
		goto b
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ah
	K = 24
	L = l0 + K
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = l1 + 16
	O = l1 + K
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(L))) = aW
	aX = *J(p.Add(a, v(u(l0))+16))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aY
	*I(p.Add(a, u(l1))) = ag
	*J(p.Add(a, u(O))) = aV
	*J(p.Add(a, u(N))) = aX
b:
	m.G0 = k + 64
	return
a:
	goto c
d:
	b = l0 + 16
	if base.F64_gt(S, h) != 0 {
		Y = *I(p.Add(a, u(l0)))
		Z = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = Z
		Q = 24
		t = l0 + Q
		aB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		w = l2 + Q
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(t))) = aC
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		aE = *J(p.Add(a, v(u(l2))+16))
		*J(p.Add(a, u(b))) = aE
		*J(p.Add(a, u(w))) = aB
		*I(p.Add(a, u(l2))) = Y
		*J(p.Add(a, v(u(l2))+16)) = aD
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aa
	P = 24
	y = l0 + P
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e = l1 + P
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(y))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aI = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, u(b))) = aI
	*J(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(l1))) = x
	*J(p.Add(a, v(u(l1))+16)) = aH
	al = *D(p.Add(a, v(u(l2))+24))
	am = *D(p.Add(a, u(e)))
	if base.F64_gt(al, am) == 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ab
	z = l1 + 16
	R = 24
	A = l1 + R
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	B = l2 + R
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aM = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, u(z))) = aM
	*J(p.Add(a, v(u(l2))+16)) = aL
	*J(p.Add(a, u(B))) = aJ
	*I(p.Add(a, u(l2))) = x
	goto a
}
func Fn32280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, C, D, E, n, F, o, c, G, H, K i
	var L, N, O, q, d, P, r, e, Q, f, R, S, g, T, U, V i
	var W, s, h, X, t, k, l i
	var w, Y j
	x = m.G0
	b = x - 64
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u(A) <= u(l7) {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(40))
	if u(E) <= u(l7) {
		goto c
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = n
	w = 0
	*J(p.Add(a, v(u(b))+48)) = w
	*I(p.Add(a, v(u(b))+44)) = n
	*J(p.Add(a, v(u(b))+36)) = w
	F = m.G0
	o = 32
	c = F - o
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + o
	Fn32294(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn32295(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = Fn32296(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	W = m.G0
	s = 16
	h = W - s
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn32309(m, h+12)
	a = m.M
	m.G0 = h + s
	X = m.G0
	t = 16
	k = X - t
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn32159(m, k+12)
	a = m.M
	m.G0 = k + t
	l = K
d:
	m.G0 = b + 64
	return l
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Q
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != R {
		goto f
	}
	l = 1
	goto d
a:
	return 0
b:
	N = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	q = 16
	d = O - q
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn32309(m, d+12)
	a = m.M
	m.G0 = d + q
	P = m.G0
	r = 16
	e = P - r
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn32159(m, e+12)
	a = m.M
	m.G0 = e + r
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn32298(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		g = g + 40
		goto g
	}
	l = 0
	goto d
h:
	f = f + 24
	goto e
}
func Fn32352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn32353(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn32354(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn32380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn32381(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn32382(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn32760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn32761(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn32762(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn33056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn33057(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn33058(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn33361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var T, k, U, V, l, c, n, W, X, o, q, r, s, b, Y, Z i
	var t, w, x, aa, y, e, ab, z, A, B, ac, ad, C, f, E, ae i
	var af, F, g, G, H, ag, ah, K, L, N, O, P, Q, R i
	var S, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as d
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	T = m.G0
	k = T - 64
	m.G0 = k
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(h, ai) != 0 {
		goto d
	}
	if base.F64_gt(S, h) == 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = V
	l = 24
	c = l1 + l
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	n = l2 + l
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(c))) = au
	av = *J(p.Add(a, v(u(l1))+16))
	aw = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l1))+16)) = aw
	*J(p.Add(a, u(n))) = at
	*I(p.Add(a, u(l2))) = U
	*J(p.Add(a, v(u(l2))+16)) = av
	aj = *D(p.Add(a, u(c)))
	ak = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aj, ak) == 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	o = 24
	q = l0 + o
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = l1 + 16
	s = l1 + o
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(q))) = ay
	az = *J(p.Add(a, v(u(l0))+16))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aA
	*I(p.Add(a, u(l1))) = W
	*J(p.Add(a, u(s))) = ax
	*J(p.Add(a, u(r))) = az
c:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	ao = *D(p.Add(a, v(u(l2))+24))
	if base.F64_gt(an, ao) == 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ad
	C = 24
	f = l2 + C
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	E = l3 + C
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(f))) = aO
	aP = *J(p.Add(a, v(u(l2))+16))
	aQ = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l2))+16)) = aQ
	*J(p.Add(a, u(E))) = aN
	*I(p.Add(a, u(l3))) = ac
	*J(p.Add(a, v(u(l3))+16)) = aP
	ap = *D(p.Add(a, u(f)))
	aq = *D(p.Add(a, v(u(l1))+24))
	if base.F64_gt(ap, aq) == 0 {
		goto b
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = af
	F = 24
	g = l1 + F
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	G = l2 + 16
	H = l2 + F
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(g))) = aS
	aT = *J(p.Add(a, v(u(l1))+16))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, v(u(l1))+16)) = aU
	*I(p.Add(a, u(l2))) = ae
	*J(p.Add(a, u(H))) = aR
	*J(p.Add(a, u(G))) = aT
	ar = *D(p.Add(a, u(g)))
	as = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(ar, as) == 0 {
		goto b
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ah
	K = 24
	L = l0 + K
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = l1 + 16
	O = l1 + K
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(L))) = aW
	aX = *J(p.Add(a, v(u(l0))+16))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aY
	*I(p.Add(a, u(l1))) = ag
	*J(p.Add(a, u(O))) = aV
	*J(p.Add(a, u(N))) = aX
b:
	m.G0 = k + 64
	return
a:
	goto c
d:
	b = l0 + 16
	if base.F64_gt(S, h) != 0 {
		Y = *I(p.Add(a, u(l0)))
		Z = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = Z
		Q = 24
		t = l0 + Q
		aB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		w = l2 + Q
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(t))) = aC
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		aE = *J(p.Add(a, v(u(l2))+16))
		*J(p.Add(a, u(b))) = aE
		*J(p.Add(a, u(w))) = aB
		*I(p.Add(a, u(l2))) = Y
		*J(p.Add(a, v(u(l2))+16)) = aD
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aa
	P = 24
	y = l0 + P
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e = l1 + P
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(y))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aI = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, u(b))) = aI
	*J(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(l1))) = x
	*J(p.Add(a, v(u(l1))+16)) = aH
	al = *D(p.Add(a, v(u(l2))+24))
	am = *D(p.Add(a, u(e)))
	if base.F64_gt(al, am) == 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ab
	z = l1 + 16
	R = 24
	A = l1 + R
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	B = l2 + R
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aM = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, u(z))) = aM
	*J(p.Add(a, v(u(l2))+16)) = aL
	*J(p.Add(a, u(B))) = aJ
	*I(p.Add(a, u(l2))) = x
	goto a
}
func Fn33804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, Q, f, o, s, t, w, R, x, S, T, U, g, V, W, k i
	var X, e, Y, y, Z, aa, z, ab, l, ac, c, ad, ae, af, ag, A i
	var C, h, q, E, F, n, G, ah, r, ai, aj, ak, al, am, H i
	var an, ao, K, L, N, ap, aq, ar, as, at, au, av, O, aw, P, ax d
	var ay d
	j = 0
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(j)
	*B(p.Add(a, v(u(f))+14)) = b(j)
	*B(p.Add(a, v(u(f))+13)) = b(j)
	o = f + 4
	s = f + 15
	t = f + 14
	w = f + 13
	R = Fn33809(m, l1, l2, l3, l4, s, t, w)
	a = m.M
	if R == j {
		goto d
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))) = b(x)
	*I(p.Add(a, u(o))) = x
e:
	g = *I(p.Add(a, v(u(f))+4))
	if g == 0 {
		goto b
	}
	V = i(*B(p.Add(a, v(u(f))+8)))
	if V != 0 {
		goto f
	}
	switch g + 1 {
	case 0, 2:
		goto g
	default:
	}
	ab = i(*B(p.Add(a, v(u(f))+13)))
	if ab != 0 {
		goto h
	}
	l = 0
	ac = m.G0
	c = ac - 64
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+48)) = 4614256656552045848
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(c))+40)) = aq
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(c))+32)) = ar
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(c))+24)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, v(u(c))+8)) = au
	av = Fn29860(m, c+40, c+24)
	a = m.M
	*D(p.Add(a, u(c))) = av
	ad = Fn29370(m, c, c+56)
	a = m.M
	if ad != 0 {
		h = l
		goto a
	}
	ae = Fn29370(m, c, c+48)
	a = m.M
	if ae != 0 {
		h = l
		goto a
	}
	af = Fn29370(m, c+8, c+32)
	a = m.M
	if af != 0 {
		h = l
		goto a
	}
	ag = Fn29370(m, c+8, c+16)
	a = m.M
	if ag != 0 {
		h = l
		goto a
	}
	O = *D(p.Add(a, u(c)))
	aw = *D(p.Add(a, v(u(c))+8))
	if base.F64_ge(aw, d(0)) == 0 {
		goto i
	}
	if base.F64_lt(O, d(0)) != 0 {
		goto j
	}
	A = 1
k:
	h = A
a:
	m.G0 = c + 64
	n = h
c:
	if n != 0 {
		goto l
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = G
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))) = b(ah)
	H = G
m:
	m.G0 = f + 16
	return H & 1
d:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	Fn33810(m, o, l1, l2, l3, S, T, U)
	a = m.M
	goto e
b:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 1))))
	H = am ^ 1
	goto m
f:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	*I(p.Add(a, v(u(l4))+4)) = ak - g
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	*I(p.Add(a, v(u(l4))+12)) = al - g
	goto b
g:
	W = i(*B(p.Add(a, v(u(f))+15)))
	if W != 0 {
		goto n
	}
	k = l3
o:
	X = m.G0
	e = X - 64
	m.G0 = e
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(e))+16)) = ao
	Y = Fn29370(m, e+40, e+16)
	a = m.M
	if Y != 0 {
		z = 0
		goto p
	}
	y = 10841392
	*I(p.Add(a, v(u(e))+40)) = y
	*I(p.Add(a, v(u(e))+16)) = y
	K = *D(p.Add(a, v(u(k))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = K
	L = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(e))+48)) = L
	*D(p.Add(a, v(u(e))+32)) = K
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	if 0 < Z {
		goto q
	}
	N = d(-0.017453292519943295)
r:
	*D(p.Add(a, v(u(e))+8)) = base.F64_add(L, N)
	Fn29844(m, e+8)
	a = m.M
	ap = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, v(u(e))+24)) = ap
	aa = Fn33808(m, e+40, e+16, l1)
	a = m.M
	z = aa
p:
	m.G0 = e + 64
	n = z
	goto c
n:
	k = l2
	goto o
q:
	N = d(0.017453292519943295)
	goto r
h:
	q = 0
	E = base.B2i32(q < g) - base.B2i32(g < q)
	P = d(3.141592653589793)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(P, ax), ay), P) != 0 {
		goto s
	}
	F = E
t:
	n = F
	goto c
i:
	if base.F64_gt(O, d(0)) != 0 {
		goto u
	}
	C = 1
v:
	h = C
	goto a
j:
	A = -1
	goto k
u:
	C = -1
	goto v
s:
	F = q - E
	goto t
l:
	r = *I(p.Add(a, v(u(f))+4))
	if r*n < 1 {
		goto w
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = ai + r
w:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(l4))+8)) = aj + r
	goto b
}
func Fn34240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var x, b, y, z, A, B, C, D, E, n, F, o, c, G, H, K i
	var L, N, O, q, d, P, r, e, Q, f, R, S, g, T, U, V i
	var W, s, h, X, t, k, l i
	var w, Y j
	x = m.G0
	b = x - 64
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u(A) <= u(l7) {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(40))
	if u(E) <= u(l7) {
		goto c
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = n
	w = 0
	*J(p.Add(a, v(u(b))+48)) = w
	*I(p.Add(a, v(u(b))+44)) = n
	*J(p.Add(a, v(u(b))+36)) = w
	F = m.G0
	o = 32
	c = F - o
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + o
	Fn34281(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn34282(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	K = Fn34283(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	W = m.G0
	s = 16
	h = W - s
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn34297(m, h+12)
	a = m.M
	m.G0 = h + s
	X = m.G0
	t = 16
	k = X - t
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn34110(m, k+12)
	a = m.M
	m.G0 = k + t
	l = K
d:
	m.G0 = b + 64
	return l
c:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Q
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != R {
		goto f
	}
	l = 1
	goto d
a:
	return 0
b:
	N = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	q = 16
	d = O - q
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn34297(m, d+12)
	a = m.M
	m.G0 = d + q
	P = m.G0
	r = 16
	e = P - r
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn34110(m, e+12)
	a = m.M
	m.G0 = e + r
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
f:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = S
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == T {
		goto h
	}
	U = Fn34285(m, l2, f, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		g = g + 40
		goto g
	}
	l = 0
	goto d
h:
	f = f + 24
	goto e
}
func Fn34340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn34341(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn34342(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn34368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn34369(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn34370(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35331(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35332(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35393(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35394(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35493(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35494(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35510(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35511(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35530(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35531(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35614(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35615(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35632(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35633(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35680(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35681(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35695(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35696(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn35711(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn35712(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn35730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35731(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35732(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35788(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35789(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35868(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35869(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35883(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35884(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35902(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35903(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35953(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35954(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn35970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn35971(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn35972(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn36019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn36020(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn36021(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn36034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn36035(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn36036(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn36050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn36051(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn36052(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn36542(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, k, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, f, B, C, g, D, E, F, G, H i
	var K, L j
	_, _, _, _ = s, x, z, G
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto d
	}
	k = Fn16390(m, d, 20000, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if k != 0 {
		goto f
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844680
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*J(p.Add(a, v(u(l0))+4)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = o
	e = Fn36599(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	c = 0
h:
	if u(e) <= u(c) {
		goto i
	}
	Fn36603(m, b+4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn34835(m, l0+4, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	z = Fn30680(m, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = c + 1
	goto h
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn35042(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
b:
	return
g:
	g = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
f:
	f = Fn9036(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto b
i:
	m.G0 = b + 48
	return
j:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn30680(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
c:
	goto b
	goto b
}
func Fn36551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, k, l, n, o, e, q, c, r, s, t, w, x, y i
	var z, A, f, B, C, g, D, E, F, G, H i
	var K, L j
	_, _, _, _ = s, x, z, G
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if d == 0 {
		goto d
	}
	k = Fn16390(m, d, 20000, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	if k != 0 {
		goto f
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844876
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = n
	*J(p.Add(a, v(u(l0))+4)) = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = o
	e = Fn36606(m, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	c = 0
h:
	if u(e) <= u(c) {
		goto i
	}
	Fn36610(m, b+4, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn34845(m, l0+4, b+4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto j
	}
	z = Fn30684(m, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = c + 1
	goto h
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn35061(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
b:
	return
g:
	g = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 9706668
	Fn9040(m, g, 9706680, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto k
f:
	f = Fn9036(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706668
	Fn9040(m, f, 9706680, 3542)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto b
i:
	m.G0 = b + 48
	return
j:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn30684(m, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
c:
	goto b
	goto b
}
func Fn36771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, h, j, y, z, A, k, C, D, E, l, F, G i
	var H, J, n, f, K, L, N, O, P, o, q, Q, R, S, T, U i
	var g, r, V, W, s, d, X, Y, Z, aa, ab, e i
	t = m.G0
	c = t - 16
	m.G0 = c
	w = Fn18138(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		e = 1
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 105, 1))))
	if y != 0 {
		k = 1
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 105, 1))))
	k = A
e:
	C = k & 1
	*B(p.Add(a, v(u(l0))+105)) = b(C)
	D = Fn36697(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	d = 333499
c:
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 664, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = Z
	*I(p.Add(a, u(c))) = d
	Fn52178(m, 3064, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 16
	return e
a:
	return 0
f:
	l = 0
	F = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	H = Fn36688(m, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		e = l
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	if K != 15060140 {
		g = n
		goto d
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+116))
	if O == 19 {
		g = o
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 116, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 6 {
		goto g
	}
	d = 969204
	goto c
d:
	r = 969204
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 98, 1))))
	s = (W + 3) & 255
	if 19 <= u(s) {
		d = r
		goto c
	}
	if i(base.Ui32(i(268403))>>(uint(s)%32))&1 != 0 {
		e = l
		goto b
	}
	d = r
	goto c
g:
	U = *I(p.Add(a, v(u(l0))+116))
	g = U
	goto d
}
func Fn37011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, x, y, l, n, z, A, o, q, c, B, C, r, s, E, F d
	var t, w, e, G, H, K d
	var L, N, O, P j
	var f, g, h, k, Q i
	b = d(0)
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = L | 2199023255552
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		l = b
		n = b
	} else {
		x = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
		y = *D(p.Add(a, u(f)))
		l = y
		n = x
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = N | 2199023255552
	g = *I(p.Add(a, v(u(l1))+8))
	if g == 0 {
		o = b
		q = d(0)
	} else {
		z = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
		A = *D(p.Add(a, u(g)))
		o = A
		q = z
	}
	O = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = O | 2199023255552
	c = d(0)
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		r = c
		s = c
	} else {
		B = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
		C = *D(p.Add(a, u(h)))
		r = C
		s = B
	}
	P = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = P | 2199023255552
	k = *I(p.Add(a, v(u(l1))+8))
	if k == 0 {
		t = c
		w = d(0)
	} else {
		E = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
		F = *D(p.Add(a, u(k)))
		t = F
		w = E
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = Q + 1
	e = base.F64_sub(base.F64_mul(r, w), base.F64_mul(s, t))
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(l2))+8)) = base.F64_add(e, G)
	H = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(l2))+16)) = base.F64_add(base.F64_mul(e, base.F64_add(l, o)), H)
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	*D(p.Add(a, v(u(l2))+24)) = base.F64_add(base.F64_mul(e, base.F64_add(n, q)), K)
	return
}
func Fn38020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn38021(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn38022(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn38074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn38075(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn38076(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn38286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn38287(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn38288(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn38341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn38342(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn38343(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn38383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn38384(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn38385(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn38600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn38601(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn38602(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn38634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn38635(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn38636(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn38671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn38672(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn38673(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn38877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn38878(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn38879(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn38914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, b, g, h, r, s, t, w, k, x, l, c, y, z, A, B i
	var C, D, E, n, d, F, e, G, H, K, L, N, O, f i
	var o, P j
	_, _, _, _ = D, E, N, O
	q = m.G0
	b = q - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, u(l0)))
	r = base.I32_div_s(g-h, i(88))
	if u(r) <= u(l7) {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	t = *I(p.Add(a, u(l1)))
	w = base.I32_div_s(s-t, i(88))
	if u(w) <= u(l7) {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = k
	o = 0
	*J(p.Add(a, v(u(b))+48)) = o
	*I(p.Add(a, v(u(b))+44)) = k
	*J(p.Add(a, v(u(b))+36)) = o
	x = m.G0
	l = 32
	c = x - l
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29865(m, c+16)
	a = m.M
	m.G0 = c + l
	Fn29301(m, l0, b, b+48, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn29301(m, l1, b, b+36, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn38915(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	N = Fn29303(m, b+36)
	a = m.M
	O = Fn29303(m, b+48)
	a = m.M
	f = A
c:
	m.G0 = b + 64
	return f
b:
	n = g
	d = h
d:
	if d != n {
		goto e
	}
	f = 1
	goto c
a:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = Fn29303(m, b+36)
	a = m.M
	E = Fn29303(m, b+48)
	a = m.M
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
f:
	return 0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = F
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if e == G {
		goto h
	}
	H = Fn38916(m, l2, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	if H != 0 {
		e = e + 88
		goto g
	}
	f = 0
	goto c
h:
	L = *I(p.Add(a, v(u(l0))+4))
	n = L
	d = d + 88
	goto d
}
func Fn39816(m *base.Module, l0 int32) {
	a := m.M
	var Q, g, R, S, e, T, U, V, k, z, A, W, h, C, X, c i
	var f, Y, Z, r, t, w, E, F, aa, G, o, q, l, H, ab, j i
	var s, ac, J, ad, ae, x, af, ag, K, ah, L, ai, aj, ak, al, n i
	var am i
	var y, an, ao, ap, aq, N, O, ar, as, P, at, au d
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	S = *I(p.Add(a, v(u(l0))+32))
	e = S
f:
	if e == R {
		goto g
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 26, 1))))
	if T != 0 {
		goto a
	}
	U = i(*B(p.Add(a, v(u(e))+25)))
	if U&1 != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(e))+8))
	k = *I(p.Add(a, v(u(e))+4))
	if V == k {
		goto a
	}
	z = *I(p.Add(a, v(u(e))+8))
	A = *I(p.Add(a, v(u(e))+4))
	W = base.I32_div_s(z-A, i(24))
	if u(W) < 4 {
		N = d(0)
		goto h
	}
	h = z + -40
	y = d(0)
i:
	if h+16 != A {
		goto j
	}
	N = base.F64_mul(y, d(0.5))
h:
	if base.F64_lt(N, d(0)) == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	X = *I(p.Add(a, v(u(l0))+44))
	c = X
	f = 0
k:
	if c == C {
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if Y == Z {
		n = f
		goto b
	}
	r = c + 16
	t = 0
	O = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	if base.F64_ge(O, ar) == t {
		w = t
		goto d
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 8)))
	if base.F64_le(O, as) == 0 {
		w = t
		goto d
	}
	P = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	at = *D(p.Add(a, v(u(r))+16))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8)))
	w = base.F64_ge(P, at) & base.F64_le(P, au)
d:
	if w == 0 {
		n = f
		goto b
	}
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, u(c)))
	aa = base.I32_div_s(E-F, i(24))
	if u(aa) < 4 {
		n = f
		goto b
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(g))+8)) = G
	o = F
l:
	q = o + 24
	if q == E {
		goto m
	}
	l = g + 8
	H = 0
	ab = m.G0
	j = ab - 16
	m.G0 = j
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 15, 1))) = b(H)
	*B(p.Add(a, v(u(j))+14)) = b(H)
	s = Fn30697(m, k, o, q, l, j+15, j+14)
	a = m.M
	switch s + 1 {
	case 0, 2:
		goto n
	case 1:
		goto e
	default:
	}
	ae = Fn29558(m, o, q, k)
	a = m.M
	x = ae
o:
	if x == 0 {
		goto p
	}
	if x*s < 1 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = af + s
e:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	L = ag ^ 1
q:
	m.G0 = j + 16
	if L&1 != 0 {
		o = q
		goto l
	}
m:
	ai = i(*B(p.Add(a, v(u(g))+12)))
	if ai != 0 {
		goto r
	}
	aj = *I(p.Add(a, v(u(g))+8))
	if aj == 0 {
		n = f
		goto b
	}
r:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if ak != 1 {
		goto s
	}
	n = f + -1
b:
	c = c + 80
	f = n
	goto k
g:
	m.G0 = g + 16
	return
a:
	e = e + 28
	goto f
j:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(h+24)), 0, 8)))
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	h = h + -24
	y = base.F64_add(base.F64_mul(base.F64_add(an, ao), base.F64_sub(ap, aq)), y)
	goto i
c:
	if c != C {
		goto a
	}
	if 0 < f {
		goto a
	}
	am = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))) = b(am)
	goto a
p:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = K
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))) = b(ah)
	L = K
	goto q
n:
	ac = i(*B(p.Add(a, v(u(j))+15)))
	if ac != 0 {
		goto t
	}
	J = q
u:
	ad = Fn30698(m, k, J, s)
	a = m.M
	x = ad
	goto o
t:
	J = o
	goto u
s:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 77, 1))))
	if al != 1 {
		goto c
	}
	n = f + 1
	goto b
}
func Fn39974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, k, U, V, l, c, n, W, X, o, q, r, s, b, Y, Z i
	var t, w, x, aa, y, e, ab, z, A, B, ac, ad, C, f, E, ae i
	var af, F, g, G, H, ag, ah, K, L, N, O, P, Q, R i
	var S, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as d
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	T = m.G0
	k = T - 64
	m.G0 = k
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(h, ai) != 0 {
		goto d
	}
	if base.F64_gt(S, h) == 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = V
	l = 24
	c = l1 + l
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	n = l2 + l
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(c))) = au
	av = *J(p.Add(a, v(u(l1))+16))
	aw = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l1))+16)) = aw
	*J(p.Add(a, u(n))) = at
	*I(p.Add(a, u(l2))) = U
	*J(p.Add(a, v(u(l2))+16)) = av
	aj = *D(p.Add(a, u(c)))
	ak = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aj, ak) == 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	o = 24
	q = l0 + o
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = l1 + 16
	s = l1 + o
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(q))) = ay
	az = *J(p.Add(a, v(u(l0))+16))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aA
	*I(p.Add(a, u(l1))) = W
	*J(p.Add(a, u(s))) = ax
	*J(p.Add(a, u(r))) = az
c:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	ao = *D(p.Add(a, v(u(l2))+24))
	if base.F64_gt(an, ao) == 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ad
	C = 24
	f = l2 + C
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	E = l3 + C
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(f))) = aO
	aP = *J(p.Add(a, v(u(l2))+16))
	aQ = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l2))+16)) = aQ
	*J(p.Add(a, u(E))) = aN
	*I(p.Add(a, u(l3))) = ac
	*J(p.Add(a, v(u(l3))+16)) = aP
	ap = *D(p.Add(a, u(f)))
	aq = *D(p.Add(a, v(u(l1))+24))
	if base.F64_gt(ap, aq) == 0 {
		goto b
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = af
	F = 24
	g = l1 + F
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	G = l2 + 16
	H = l2 + F
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(g))) = aS
	aT = *J(p.Add(a, v(u(l1))+16))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, v(u(l1))+16)) = aU
	*I(p.Add(a, u(l2))) = ae
	*J(p.Add(a, u(H))) = aR
	*J(p.Add(a, u(G))) = aT
	ar = *D(p.Add(a, u(g)))
	as = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(ar, as) == 0 {
		goto b
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ah
	K = 24
	L = l0 + K
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = l1 + 16
	O = l1 + K
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(L))) = aW
	aX = *J(p.Add(a, v(u(l0))+16))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aY
	*I(p.Add(a, u(l1))) = ag
	*J(p.Add(a, u(O))) = aV
	*J(p.Add(a, u(N))) = aX
b:
	m.G0 = k + 64
	return
a:
	goto c
d:
	b = l0 + 16
	if base.F64_gt(S, h) != 0 {
		Y = *I(p.Add(a, u(l0)))
		Z = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = Z
		Q = 24
		t = l0 + Q
		aB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		w = l2 + Q
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(t))) = aC
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		aE = *J(p.Add(a, v(u(l2))+16))
		*J(p.Add(a, u(b))) = aE
		*J(p.Add(a, u(w))) = aB
		*I(p.Add(a, u(l2))) = Y
		*J(p.Add(a, v(u(l2))+16)) = aD
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aa
	P = 24
	y = l0 + P
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e = l1 + P
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(y))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aI = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, u(b))) = aI
	*J(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(l1))) = x
	*J(p.Add(a, v(u(l1))+16)) = aH
	al = *D(p.Add(a, v(u(l2))+24))
	am = *D(p.Add(a, u(e)))
	if base.F64_gt(al, am) == 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ab
	z = l1 + 16
	R = 24
	A = l1 + R
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	B = l2 + R
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aM = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, u(z))) = aM
	*J(p.Add(a, v(u(l2))+16)) = aL
	*J(p.Add(a, u(B))) = aJ
	*I(p.Add(a, u(l2))) = x
	goto a
}
func Fn40229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, k, U, V, l, c, n, W, X, o, q, r, s, b, Y, Z i
	var t, w, x, aa, y, e, ab, z, A, B, ac, ad, C, f, E, ae i
	var af, F, g, G, H, ag, ah, K, L, N, O, P, Q, R i
	var S, h, ai, aj, ak, al, am, an, ao, ap, aq, ar, as d
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	T = m.G0
	k = T - 64
	m.G0 = k
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(h, ai) != 0 {
		goto d
	}
	if base.F64_gt(S, h) == 0 {
		goto a
	}
	U = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = V
	l = 24
	c = l1 + l
	at = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	n = l2 + l
	au = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, u(c))) = au
	av = *J(p.Add(a, v(u(l1))+16))
	aw = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, v(u(l1))+16)) = aw
	*J(p.Add(a, u(n))) = at
	*I(p.Add(a, u(l2))) = U
	*J(p.Add(a, v(u(l2))+16)) = av
	aj = *D(p.Add(a, u(c)))
	ak = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(aj, ak) == 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = X
	o = 24
	q = l0 + o
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	r = l1 + 16
	s = l1 + o
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(q))) = ay
	az = *J(p.Add(a, v(u(l0))+16))
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aA
	*I(p.Add(a, u(l1))) = W
	*J(p.Add(a, u(s))) = ax
	*J(p.Add(a, u(r))) = az
c:
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
	ao = *D(p.Add(a, v(u(l2))+24))
	if base.F64_gt(an, ao) == 0 {
		goto b
	}
	ac = *I(p.Add(a, u(l2)))
	ad = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ad
	C = 24
	f = l2 + C
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	E = l3 + C
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(f))) = aO
	aP = *J(p.Add(a, v(u(l2))+16))
	aQ = *J(p.Add(a, v(u(l3))+16))
	*J(p.Add(a, v(u(l2))+16)) = aQ
	*J(p.Add(a, u(E))) = aN
	*I(p.Add(a, u(l3))) = ac
	*J(p.Add(a, v(u(l3))+16)) = aP
	ap = *D(p.Add(a, u(f)))
	aq = *D(p.Add(a, v(u(l1))+24))
	if base.F64_gt(ap, aq) == 0 {
		goto b
	}
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = af
	F = 24
	g = l1 + F
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	G = l2 + 16
	H = l2 + F
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(g))) = aS
	aT = *J(p.Add(a, v(u(l1))+16))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, v(u(l1))+16)) = aU
	*I(p.Add(a, u(l2))) = ae
	*J(p.Add(a, u(H))) = aR
	*J(p.Add(a, u(G))) = aT
	ar = *D(p.Add(a, u(g)))
	as = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(ar, as) == 0 {
		goto b
	}
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = ah
	K = 24
	L = l0 + K
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	N = l1 + 16
	O = l1 + K
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(L))) = aW
	aX = *J(p.Add(a, v(u(l0))+16))
	aY = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = aY
	*I(p.Add(a, u(l1))) = ag
	*J(p.Add(a, u(O))) = aV
	*J(p.Add(a, u(N))) = aX
b:
	m.G0 = k + 64
	return
a:
	goto c
d:
	b = l0 + 16
	if base.F64_gt(S, h) != 0 {
		Y = *I(p.Add(a, u(l0)))
		Z = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l0))) = Z
		Q = 24
		t = l0 + Q
		aB = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
		w = l2 + Q
		aC = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
		*J(p.Add(a, u(t))) = aC
		aD = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		aE = *J(p.Add(a, v(u(l2))+16))
		*J(p.Add(a, u(b))) = aE
		*J(p.Add(a, u(w))) = aB
		*I(p.Add(a, u(l2))) = Y
		*J(p.Add(a, v(u(l2))+16)) = aD
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aa
	P = 24
	y = l0 + P
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	e = l1 + P
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(y))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	aI = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, u(b))) = aI
	*J(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(l1))) = x
	*J(p.Add(a, v(u(l1))+16)) = aH
	al = *D(p.Add(a, v(u(l2))+24))
	am = *D(p.Add(a, u(e)))
	if base.F64_gt(al, am) == 0 {
		goto a
	}
	ab = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ab
	z = l1 + 16
	R = 24
	A = l1 + R
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	B = l2 + R
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	aM = *J(p.Add(a, v(u(l2))+16))
	*J(p.Add(a, u(z))) = aM
	*J(p.Add(a, v(u(l2))+16)) = aL
	*J(p.Add(a, u(B))) = aJ
	*I(p.Add(a, u(l2))) = x
	goto a
}
func Fn42117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, V, l, ae, r, N, af, ag, ah, s, O, ai, aj, t, P, ak i
	var al, am, w, Q, an, R, W, X, A, x, B i
	var Y, h, ao, C, E, ap, aq, ar, as, e, at, au, av, aw, ax, ay d
	var az, n, aA, F, G, aB, aC, aD, aE, f, o, aF, H, I, aG, aH d
	var aI, aJ, g, Z, S, aK, aL, aM, aa, q, aN, K, L, aO, aP, aQ d
	var aR, k, c, y, aS, aT, aU, z, aV, T, b, ab d
	var ac, U j
	ad = m.G0
	V = 16
	l = ad - V
	m.G0 = l
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	ae = m.G0
	r = ae - V
	m.G0 = r
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto g
	}
	if u(N) < 1044816030 {
		e = d(1)
		goto b
	}
	ao = Fn11982(m, h, d(0))
	a = m.M
	e = ao
b:
	m.G0 = r + 16
	if base.F64_gt(base.F64_abs(Y), d(1)) != 0 {
		goto h
	}
	if base.F64_gt(base.F64_abs(h), d(1)) == 0 {
		goto i
	}
h:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_add(base.F64_mul(at, au), base.F64_mul(e, base.F64_mul(av, aw)))
	ax = Fn42122(m, l+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto j
	}
	S = ax
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = S
	if base.F64_gt(base.F64_abs(S), d(1e-09)) == 0 {
		goto l
	}
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aL = *D(p.Add(a, u(l2)))
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aa = *D(p.Add(a, u(l4)))
	q = *D(p.Add(a, u(l6)))
	am = m.G0
	w = am - 16
	m.G0 = w
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto m
	}
	if u(Q) < 1045430272 {
		k = q
		goto c
	}
	aN = Fn11985(m, q, d(0), 0)
	a = m.M
	k = aN
c:
	m.G0 = w + 16
	c = base.F64_mul(aa, k)
	y = base.F64_sub(base.F64_mul(aL, aK), base.F64_mul(base.F64_mul(aa, aM), e))
	if base.F64_eq(y, y)&base.F64_eq(c, c) != 0 {
		goto n
	}
	b = base.F64_add(c, y)
a:
	ab = b
o:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = ab
	m.G0 = l + 16
	return
g:
	if !(u(N) < 2146435072) {
		e = base.F64_sub(h, h)
		goto b
	}
	af = Fn11984(m, h, r)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	E = *D(p.Add(a, u(r)))
	switch af & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	ap = Fn11982(m, E, C)
	a = m.M
	e = ap
	goto b
r:
	as = Fn11985(m, E, C, 1)
	a = m.M
	e = as
	goto b
q:
	ar = Fn11982(m, E, C)
	a = m.M
	e = base.F64_neg(ar)
	goto b
p:
	aq = Fn11985(m, E, C, 1)
	a = m.M
	e = base.F64_neg(aq)
	goto b
i:
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = base.F64_mul(h, d(0.5))
	ah = m.G0
	s = ah - 16
	m.G0 = s
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto s
	}
	if u(O) < 1045430272 {
		f = n
		goto d
	}
	aA = Fn11985(m, n, d(0), 0)
	a = m.M
	f = aA
d:
	m.G0 = s + 16
	o = base.F64_mul(Y, d(0.5))
	aj = m.G0
	t = aj - 16
	m.G0 = t
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto t
	}
	if u(P) < 1045430272 {
		g = o
		goto e
	}
	aF = Fn11985(m, o, d(0), 0)
	a = m.M
	g = aF
e:
	m.G0 = t + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_sqrt(base.F64_add(base.F64_mul(g, g), base.F64_mul(f, base.F64_mul(f, base.F64_mul(az, ay)))))
	Z = Fn42012(m, l+8)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		S = base.F64_add(Z, Z)
		goto k
	}
j:
	return
s:
	if !(u(O) < 2146435072) {
		f = base.F64_sub(n, n)
		goto d
	}
	ai = Fn11984(m, n, s)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	G = *D(p.Add(a, u(s)))
	switch ai & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aB = Fn11985(m, G, F, 1)
	a = m.M
	f = aB
	goto d
w:
	aE = Fn11982(m, G, F)
	a = m.M
	f = base.F64_neg(aE)
	goto d
v:
	aD = Fn11985(m, G, F, 1)
	a = m.M
	f = base.F64_neg(aD)
	goto d
u:
	aC = Fn11982(m, G, F)
	a = m.M
	f = aC
	goto d
t:
	if !(u(P) < 2146435072) {
		g = base.F64_sub(o, o)
		goto e
	}
	ak = Fn11984(m, o, t)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	I = *D(p.Add(a, u(t)))
	switch ak & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	aG = Fn11985(m, I, H, 1)
	a = m.M
	g = aG
	goto e
z:
	aJ = Fn11982(m, I, H)
	a = m.M
	g = base.F64_neg(aJ)
	goto e
y:
	aI = Fn11985(m, I, H, 1)
	a = m.M
	g = base.F64_neg(aI)
	goto e
x:
	aH = Fn11982(m, I, H)
	a = m.M
	g = aH
	goto e
l:
	*J(p.Add(a, u(l0))) = 0
	ab = d(0)
	goto o
m:
	if !(u(Q) < 2146435072) {
		k = base.F64_sub(q, q)
		goto c
	}
	an = Fn11984(m, q, w)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	L = *D(p.Add(a, u(w)))
	switch an & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	aO = Fn11985(m, L, K, 1)
	a = m.M
	k = aO
	goto c
C:
	aR = Fn11982(m, L, K)
	a = m.M
	k = base.F64_neg(aR)
	goto c
B:
	aQ = Fn11985(m, L, K, 1)
	a = m.M
	k = base.F64_neg(aQ)
	goto c
A:
	aP = Fn11982(m, L, K)
	a = m.M
	k = aP
	goto c
n:
	ac = base.I64_reinterpret_f64(y)
	R = base.I32_wrap_i64(j(v(ac) >> 32))
	W = base.I32_wrap_i64(ac)
	if R+-1072693248|W == 0 {
		aS = Fn11980(m, c)
		a = m.M
		b = aS
		goto a
	}
	X = i(u(R)>>30) & 2
	U = base.I64_reinterpret_f64(c)
	A = X | base.I32_wrap_i64(j(v(U)>>63))
	x = base.I32_wrap_i64(j(v(U)>>32)) & 2147483647
	if x|base.I32_wrap_i64(U) != 0 {
		goto D
	}
	switch A {
	default:
		T = c
	case 2:
		goto E
	case 3:
		goto F
	}
f:
	b = T
	goto a
D:
	B = R & 2147483647
	if B|W != 0 {
		goto G
	}
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
F:
	b = d(-3.141592653589793)
	goto a
E:
	b = d(3.141592653589793)
	goto a
G:
	if B != 2146435072 {
		goto H
	}
	if x == 2146435072 {
		aT = *D(p.Add(a, base.MemoryEA(m, v(u(A<<3)), 9826144, 8)))
		b = aT
		goto a
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(A<<3)), 9826176, 8)))
	T = aV
	goto f
H:
	if x == 2146435072 {
		goto I
	}
	if u(x) <= u(B+67108864) {
		goto J
	}
I:
	b = base.F64_copysign(d(1.5707963267948966), c)
	goto a
J:
	if X == 0 {
		goto K
	}
	if u(x+67108864) < u(B) {
		z = d(0)
		goto L
	}
K:
	aU = Fn11980(m, base.F64_abs(base.F64_div(c, y)))
	a = m.M
	z = aU
L:
	switch A {
	default:
		T = z
		goto f
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	b = base.F64_add(base.F64_add(z, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(z, d(-1.2246467991473532e-16)))
	goto a
M:
	b = base.F64_neg(z)
	goto a
}
func Fn42329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var H, c, l, K, L, N, O, P, r, x, y, n, g, o, Q i
	var z, A, q, s, h, f, B, e, R, S, T, k, U, t, b, C d
	var E, V, W d
	var F, X, G, w j
	_, _ = O, P
	H = m.G0
	c = H - 32
	m.G0 = c
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	A = d(-0.25)
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(z, A), z), base.F64_add(base.F64_mul(base.F64_mul(base.F64_mul(q, base.F64_mul(q, A)), s), s), d(1))))
	f = base.F64_add(base.F64_mul(base.F64_add(h, h), h), d(-1))
	B = base.F64_abs(f)
	if base.F64_lt(B, d(1e-10)) == 0 {
		goto d
	}
	F = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = F
	l = Fn41819(m, c+16, -14)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 429496729692
	*I(p.Add(a, v(u(c))+4)) = 578025
	*I(p.Add(a, u(c))) = 243642
	Fn41820(m, l, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = base.F64_mul(base.F64_mul(q, s), h)
	if base.F64_eq(f, f)&base.F64_eq(e, e) != 0 {
		goto f
	}
	b = base.F64_add(e, f)
a:
	if base.F64_lt(B, d(1e-50)) != 0 {
		goto g
	}
	C = b
h:
	if base.F64_lt(base.F64_abs(e), d(1e-50)) != 0 {
		goto i
	}
	E = b
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(E, q)
	V = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = base.F64_mul(h, V)
	W = Fn42012(m, c+16)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = W
		m.G0 = c + 32
		return
	}
b:
	return
e:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 10891920
	O = Fn8971(m, l+8)
	a = m.M
	P = Fn8959(m, l)
	a = m.M
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
f:
	G = base.I64_reinterpret_f64(f)
	r = base.I32_wrap_i64(j(v(G) >> 32))
	x = base.I32_wrap_i64(G)
	if r+-1072693248|x == 0 {
		R = Fn11980(m, e)
		a = m.M
		b = R
		goto a
	}
	y = i(u(r)>>30) & 2
	w = base.I64_reinterpret_f64(e)
	n = y | base.I32_wrap_i64(j(v(w)>>63))
	g = base.I32_wrap_i64(j(v(w)>>32)) & 2147483647
	if g|base.I32_wrap_i64(w) != 0 {
		goto k
	}
	switch n {
	default:
		t = e
	case 2:
		goto l
	case 3:
		goto m
	}
c:
	b = t
	goto a
k:
	o = r & 2147483647
	if o|x != 0 {
		goto n
	}
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
m:
	b = d(-3.141592653589793)
	goto a
l:
	b = d(3.141592653589793)
	goto a
n:
	if o != 2146435072 {
		goto o
	}
	if g == 2146435072 {
		S = *D(p.Add(a, base.MemoryEA(m, v(u(n<<3)), 9826144, 8)))
		b = S
		goto a
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(n<<3)), 9826176, 8)))
	t = U
	goto c
o:
	if g == 2146435072 {
		goto p
	}
	if u(g) <= u(o+67108864) {
		goto q
	}
p:
	b = base.F64_copysign(d(1.5707963267948966), e)
	goto a
q:
	if y == 0 {
		goto r
	}
	if u(g+67108864) < u(o) {
		k = d(0)
		goto s
	}
r:
	T = Fn11980(m, base.F64_abs(base.F64_div(e, f)))
	a = m.M
	k = T
s:
	switch n {
	default:
		t = k
		goto c
	case 1:
		goto t
	case 2:
		goto u
	case 3:
	}
	b = base.F64_add(base.F64_add(k, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
u:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(k, d(-1.2246467991473532e-16)))
	goto a
t:
	b = base.F64_neg(k)
	goto a
g:
	C = d(0)
	goto h
i:
	E = C
	goto j
}
func Fn43241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, n, o, B, C, D, E, q, F, r, c, G, H, K, L i
	var N, O, s, d, P, t, e, w, f, Q, g, R, S, T, U, V i
	var x, h, W, y, k, l i
	var z, X j
	A = m.G0
	b = A - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(n-o, i(88))
	if u(B) <= u(l7) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	D = *I(p.Add(a, u(l1)))
	E = base.I32_div_s(C-D, i(88))
	if u(E) <= u(l7) {
		goto b
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = q
	z = 0
	*J(p.Add(a, v(u(b))+48)) = z
	*I(p.Add(a, v(u(b))+44)) = q
	*J(p.Add(a, v(u(b))+36)) = z
	F = m.G0
	r = 32
	c = F - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn29462(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn29289(m, l0, b, b+48, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn29289(m, l1, b, b+36, l5)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn43242(m, b, b+48, b+36, 0, l7, l2, l3, l4, l5, l6, b+63)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	V = m.G0
	x = 16
	h = V - x
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 36
	Fn29485(m, h+12)
	a = m.M
	m.G0 = h + x
	W = m.G0
	y = 16
	k = W - y
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 48
	Fn29485(m, k+12)
	a = m.M
	m.G0 = k + y
	l = K
c:
	m.G0 = b + 64
	return l
b:
	w = n
	f = o
d:
	if f != w {
		goto e
	}
	l = 1
	goto c
a:
	N = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = m.G0
	s = 16
	d = O - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 36
	Fn29485(m, d+12)
	a = m.M
	m.G0 = d + s
	P = m.G0
	t = 16
	e = P - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 48
	Fn29485(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
f:
	return 0
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Q
g:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == R {
		goto h
	}
	S = Fn43243(m, l2, f, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S != 0 {
		g = g + 88
		goto g
	}
	l = 0
	goto c
h:
	U = *I(p.Add(a, v(u(l0))+4))
	w = U
	f = f + 88
	goto d
}
func Fn43894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, h, f, k, l, n, o, q, r, s, t, e, w, x i
	var y, z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R i
	var T, U i
	var V, W, X j
	_, _, _, _, _, _, _, _ = x, A, D, F, H, L, O, R
	g = m.G0
	c = g - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = l2
	d = Fn9646(m, c+20, 9359917)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 10998744
	*I(p.Add(a, v(u(c))+12)) = 18156
	f = Fn43910(m, l0, l1+8, d, c+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < r {
		goto e
	}
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, s, t&2147483647)
	a = m.M
e:
	e = f + 20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	if w == 0 {
		goto f
	}
	x = Fn9639(m, e, 1499192, 34)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+80))
	A = Fn8117(m, e, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9639(m, e, 79144, 19)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	H = Fn9639(m, e, 1516310, 13)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	W = *J(p.Add(a, v(u(l1))+32))
	L = Fn8127(m, e, W)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9639(m, e, 1550077, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	U = 1
	*B(p.Add(a, v(u(l1))+20)) = b(U)
	m.G0 = c + 32
	return
b:
	return
d:
	l = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < n {
		goto g
	}
	o = *I(p.Add(a, u(d)))
	q = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, o, q&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto b
a:
	Q = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn43913(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto b
f:
	F = Fn9639(m, e, 78083, 23)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn44848(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var h, f, w, x, y, z, d, A, C, D, l, E, n, F, G, o i
	var q, c, k, H, e, K, L, N, r, O, s, P, Q, R, S, T i
	var U, V, W, X, Y, Z, t, aa, ab, g j
	_ = C
	h = l4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w != x {
		goto a
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if U != V {
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1092, 1))))
	if y != 0 {
		goto d
	}
a:
	z = m.G0
	d = z - 16
	m.G0 = d
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))))
	if A != 1 {
		t = 0
		goto e
	}
	C = Fn9092(m, 0, d)
	a = m.M
	W = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
	X = base.I64_div_u_s(W, j(100))
	Y = *J(p.Add(a, u(d)))
	Z = base.I64_div_u_s(X+Y*10000000, j(10))
	t = Z
e:
	m.G0 = d + 16
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D != 0 {
		goto b
	}
	l = 0
	E = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(l), base.Ui32(i(1))))
	if E == l {
		goto b
	}
f:
	n = Fn9143(m)
	a = m.M
	if n != 0 {
		goto g
	}
h:
	G = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if G != 0 {
		goto f
	}
b:
	o = *I(p.Add(a, u(l0)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = aa
	q = 8
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+q)), 0, 8))) = ab
	c = *I(p.Add(a, u(l0)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(k)
	*I(p.Add(a, v(u(c))+52)) = k
	H = 1
	*B(p.Add(a, v(u(c))+49)) = b(H)
	*B(p.Add(a, v(u(c))+48)) = b(h)
	g = 0
	*J(p.Add(a, v(u(c))+40)) = g
	*J(p.Add(a, v(u(c))+32)) = t
	*J(p.Add(a, v(u(c))+24)) = l3
	*J(p.Add(a, v(u(c))+16)) = l2
	e = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1104, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e+1112)), 0, 8))) = g
	*J(p.Add(a, v(u(e))+1080)) = g
	*I(p.Add(a, v(u(e))+1088)) = k
	*I(p.Add(a, v(u(e))+1096)) = 255
	K = *I(p.Add(a, v(u(l0))+8))
	if K == 0 {
		L = 0
		base.AtomicStore32_8(m, l0, i(12), L)
		return
	}
c:
	return
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if N == 0 {
		goto i
	}
	*B(p.Add(a, v(u(f))+48)) = b(h)
	return
g:
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+28)), 0, 4))) = n
	goto h
i:
	r = 0
	O = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(r), base.Ui32(i(1))))
	if O == r {
		goto j
	}
k:
	s = Fn9143(m)
	a = m.M
	if s != 0 {
		goto l
	}
m:
	Q = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
	if Q != 0 {
		goto k
	}
j:
	R = *I(p.Add(a, u(l0)))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 1))) = b(h)
	S = *I(p.Add(a, v(u(l0))+8))
	if S != 0 {
		goto c
	}
	T = 0
	base.AtomicStore32_8(m, l0, i(12), T)
	goto c
l:
	P = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4))) = s
	goto m
}
func Fn45558(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var H, J, s, f, d, K, t, j, w, l, L, N, O, P, x, Q i
	var R, e, n, T, o, q, V, y, W, z, A, C, D, X, E, g i
	var Y, Z, r, aa, ab, ac, h, F, G, ad, ae, af, ag, ah, ai, aj i
	var ak i
	_, _, _ = N, P, W
	H = 0
	J = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017196
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9708, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(H)
	f = s + 4
d:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = 0
	j = d & 2147483647
	if j == 1 {
		goto e
	}
	w = d + -1
f:
	if j == 2147483647 {
		goto g
	}
	l = w
h:
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(d), base.Ui32(l)))
	if d != L {
		goto d
	}
	if l != 0 {
		goto c
	}
	if K != 0 {
		goto i
	}
	if -1 < d {
		goto c
	}
i:
	N = Fn9368(m, f, j)
	a = m.M
c:
	Fn45559(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3268)), 0, 4)))
	x = l0 + 3296
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if Q == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if R == 0 {
		goto a
	}
	e = l0 + 3308
k:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(n), base.Ui32(n|-2147483648)))
	if n != T {
		goto k
	}
	o = l0 + 3304
l:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	V = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(q), base.Ui32(q+1)))
	if q != V {
		goto l
	}
	y = 2147483647
	W = Fn9368(m, o, y)
	a = m.M
	z = *I(p.Add(a, u(e)))
	if z&y == 0 {
		goto a
	}
	A = z
m:
	C = 0
	Fn9503(m, e, C, A, C)
	a = m.M
	D = *I(p.Add(a, u(e)))
	if D&2147483647 != 0 {
		A = D
		goto m
	}
a:
	E = *I(p.Add(a, v(u(l0))+v(k[15])))
	if E == 0 {
		goto n
	}
	Fn9018(m, E, 40)
	a = m.M
n:
	g = *I(p.Add(a, v(u(l0))+v(k[16])))
	if g == 0 {
		goto o
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if -1 < Y {
		goto p
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn9058(m, Z)
	a = m.M
p:
	Fn9018(m, g, 72)
	a = m.M
o:
	r = *I(p.Add(a, v(u(l0))+v(k[17])))
	if r == 0 {
		goto q
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
q:
	h = *I(p.Add(a, v(u(l0))+3256))
	if h == 0 {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if F == 0 {
		goto s
	}
	Fn9018(m, F, 1120)
	a = m.M
s:
	G = *I(p.Add(a, u(h)))
	if G == 0 {
		goto t
	}
	Fn9018(m, G, 1120)
	a = m.M
t:
	Fn9018(m, h, 16)
	a = m.M
r:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 10287, 1))))
	if -1 < ad {
		goto u
	}
	ae = *I(p.Add(a, v(u(l0))+v(k[18])))
	af = *I(p.Add(a, v(u(l0))+v(k[19])))
	Fn9018(m, ae, af&2147483647)
	a = m.M
u:
	ag = i(*S(p.Add(a, v(u(l0))+v(k[20]))))
	if -1 < ag {
		goto v
	}
	ah = *I(p.Add(a, v(u(l0))+v(k[21])))
	ai = *I(p.Add(a, v(u(l0))+v(k[22])))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
v:
	aj = Fn45586(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	return aj
j:
	m.ExcPending = 0
	m.G0 = J
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = t
	goto f
g:
	l = t
	goto h
b:
	return 0
}
func Fn45808(m *base.Module, l0 int32) {
	a := m.M
	var f, Q, w, R, S, l, T, g, h, V, x, W, X, n, Y, o i
	var Z, c, e, y, aa, z, A, ab, ac, C, ad, D, ae, q, E, af i
	var F, G, H, r, K, ag, d, j, ah, L, ai, aj, s, ak, N, al i
	var t, am, O, an, ao, ap, aq, ar, as, P, at i
	_, _, _, _, _, _ = S, T, X, Y, aj, ak
	f = l0 + 4
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if Q&15 != 0 {
		goto d
	}
	w = 0
	R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(w), base.Ui32(i(10))))
	if R == w {
		goto e
	}
d:
	S = Fn9547(m, f, 0)
	a = m.M
e:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1060, 1))) = b(l)
	*B(p.Add(a, v(u(l0))+36)) = b(l)
	*I(p.Add(a, v(u(l0))+32)) = l
	T = Fn9550(m, f)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	h = g + 4
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if V&15 != 0 {
		goto f
	}
	x = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(x), base.Ui32(i(10))))
	if W == x {
		goto g
	}
f:
	X = Fn9547(m, h, 0)
	a = m.M
g:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1060, 1))) = b(n)
	*B(p.Add(a, v(u(g))+36)) = b(n)
	*I(p.Add(a, v(u(g))+32)) = n
	Y = Fn9550(m, h)
	a = m.M
	o = *I(p.Add(a, v(u(l0))+v(k[23])))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 8412, 1))))
	if Z != 1 {
		t = o
		goto b
	}
	c = o
	e = 0
	y = 1
h:
	if y&1 == 0 {
		goto i
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8276, 4)))
	z = *I(p.Add(a, v(u(c))+v(k[24])))
	if z < 0 {
		goto j
	}
	A = z
k:
	C = A
l:
	if u(C) <= u(e) {
		t = c
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8412, 1))))
	if ad != 1 {
		goto m
	}
	D = 0
	ae = *I(p.Add(a, v(u(c))+v(k[25])))
	q = *I(p.Add(a, v(u(c))+v(k[24])))
	if q < D {
		goto n
	}
	E = q
o:
	if u(E) <= u(e) {
		d = D
		goto a
	}
	af = *I(p.Add(a, v(u(c))+v(k[26])))
	if q < 0 {
		goto p
	}
	F = c + 8272
q:
	K = F
r:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K+e<<2)), 0, 4)))
	d = ag
a:
	j = d + 4
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ah&15 != 0 {
		goto s
	}
	L = 0
	ai = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if ai == L {
		goto t
	}
s:
	aj = Fn9547(m, j, 0)
	a = m.M
t:
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1060, 1))) = b(s)
	*B(p.Add(a, v(u(d))+36)) = b(s)
	*I(p.Add(a, v(u(d))+32)) = s
	ak = Fn9550(m, j)
	a = m.M
	N = *I(p.Add(a, v(u(l0))+v(k[23])))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 8412, 1))))
	c = N
	e = e + 1
	y = al
	goto h
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 14184, 8))) = 0
	am = i(*B(p.Add(a, v(u(l0))+1496)))
	if am != 1 {
		P = t
		goto u
	}
	O = *I(p.Add(a, v(u(l0))+1508))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 36, 4)))
	m.T0[ao].(func(*base.Module, i))(m, O)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9716, 1))) = b(aq)
	ar = 0
	*B(p.Add(a, v(u(l0))+1496)) = b(ar)
	as = *I(p.Add(a, v(u(l0))+v(k[23])))
	P = as
u:
	Fn45656(m, P)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	return
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8404, 4)))
	ac = *I(p.Add(a, v(u(c))+v(k[27])))
	C = (ab - ac) >> 2
	goto l
j:
	A = aa
	goto k
m:
	G = 0
	H = *I(p.Add(a, v(u(c))+v(k[28])))
	r = *I(p.Add(a, v(u(c))+v(k[27])))
	if H == r {
		d = G
		goto a
	}
	if u((H-r)>>2) <= u(e) {
		d = G
		goto a
	}
	K = r
	goto r
n:
	E = ae
	goto o
p:
	F = af
	goto q
c:
	return
}
func Fn46673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, l, d, n, o, q, r, f, s, t, w, g, h, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, O, e i
	var P, Q, R, T i
	var U, V j
	_ = D
	k = m.G0
	c = k - 32
	m.G0 = c
	b = Fn11138(m, c+20, 9359917)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = Fn11138(m, c+8, 9359917)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	if o != l1 {
		goto e
	}
	e = 0
a:
	P = i(*S(p.Add(a, base.MemoryEA32(m, u(d), 11, 12))))
	if -1 < P {
		goto f
	}
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
f:
	R = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < R {
		goto g
	}
	T = *I(p.Add(a, u(b)))
	Fn9058(m, T)
	a = m.M
g:
	m.G0 = c + 32
	return e
c:
	return 0
d:
	L = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < N {
		goto h
	}
	O = *I(p.Add(a, u(b)))
	Fn9058(m, O)
	a = m.M
h:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto c
e:
	q = Fn46671(m, b, l0, l1, 61)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	f = 1
	if q != 0 {
		e = f
		goto a
	}
	s = Fn46671(m, d, l0, l1, 59)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		e = f
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA32(m, u(b), 4, 8)))
	g = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if g < 0 {
		goto i
	}
	h = g
j:
	if h == 0 {
		e = f
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA32(m, u(x), 36, 40)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	B = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, base.MemoryEA32(m, u(B), 56, 60)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, l2, b, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
k:
	F = Fn46673(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = F
		goto a
	}
b:
	H = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*S(p.Add(a, base.MemoryEA32(m, u(d), 11, 12))))
	if -1 < J {
		goto l
	}
	K = *I(p.Add(a, u(d)))
	Fn9058(m, K)
	a = m.M
l:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto d
i:
	h = w
	goto j
}
func Fn46749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, c, n, o, q, e, r, s, g, t, w, x, y, z, A, C i
	var D, E, F, G, H, K, L, f, h, N, O, P, Q, R, S, d i
	var T, U j
	l = m.G0
	c = l - 48
	m.G0 = c
	T = Fn46746(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn46747(m, c+28, l0, T)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if q == 0 {
		goto c
	}
	d = 1
b:
	m.G0 = c + 48
	return d
a:
	return 0
c:
	e = *I(p.Add(a, v(u(c))+28))
	if e == 0 {
		d = 0
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-48)), 0, 4)))
	g = l2 + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	U = m.T0[w].(func(*base.Module, i) j)(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = U
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 264, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		goto d
	}
	D = *I(p.Add(a, u(l2)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 184, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u(F) < 80017 {
		goto e
	}
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	K = m.T0[H].(func(*base.Module, i, i, i) i)(m, e, l2, c+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
e:
	f = 0
	*B(p.Add(a, v(u(c))+7)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 11022896
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = c + 7
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if h == f {
		goto f
	}
	*I(p.Add(a, v(u(c))+40)) = h
f:
	*I(p.Add(a, v(u(l0))+v(k[29]))) = c + 36
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, e, l2, c+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+v(k[29])))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[29]))) = R
	S = i(*B(p.Add(a, v(u(c))+7)))
	d = O & (S ^ 1)
	goto b
}
func Fn47087(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, A, d, e, B, f, g, C, h, j, D, k, l, E, n i
	var o, F, q, r, G, s, t, H, w, x, J, y, z, K i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b
	if c == b {
		goto b
	}
	Fn46459(m, l0+36, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, v(u(l0))+32))
	e = 0
	*I(p.Add(a, v(u(l0))+32)) = e
	if d == e {
		goto c
	}
	Fn46457(m, l0+32, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	f = *I(p.Add(a, v(u(l0))+28))
	g = 0
	*I(p.Add(a, v(u(l0))+28)) = g
	if f == g {
		goto d
	}
	Fn46455(m, l0+28, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, v(u(l0))+24))
	j = 0
	*I(p.Add(a, v(u(l0))+24)) = j
	if h == j {
		goto e
	}
	Fn46453(m, l0+24, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	k = *I(p.Add(a, v(u(l0))+20))
	l = 0
	*I(p.Add(a, v(u(l0))+20)) = l
	if k == l {
		goto f
	}
	Fn46451(m, l0+20, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	n = *I(p.Add(a, v(u(l0))+16))
	o = 0
	*I(p.Add(a, v(u(l0))+16)) = o
	if n == o {
		goto g
	}
	Fn46449(m, l0+16, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	q = *I(p.Add(a, v(u(l0))+12))
	r = 0
	*I(p.Add(a, v(u(l0))+12)) = r
	if q == r {
		goto h
	}
	Fn46447(m, l0+12, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	s = *I(p.Add(a, v(u(l0))+8))
	t = 0
	*I(p.Add(a, v(u(l0))+8)) = t
	if s == t {
		goto i
	}
	Fn46445(m, l0+8, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
i:
	w = *I(p.Add(a, v(u(l0))+4))
	x = 0
	*I(p.Add(a, v(u(l0))+4)) = x
	if w == x {
		goto j
	}
	Fn46443(m, l0+4, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	y = *I(p.Add(a, u(l0)))
	z = 0
	*I(p.Add(a, u(l0))) = z
	if y == z {
		goto k
	}
	Fn46441(m, l0, y)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	return l0
a:
	return 0
}
func Fn47150(m *base.Module, l0 int32) int32 {
	a := m.M
	var aY, aZ, a0, r, a1, a2, a3, a4, a5, n, s, N, O, x, a6, P i
	var Q, c, R, S, G, T, t, o, a7, d, U, a8, V, W, X, Y i
	var Z, a9, aa, ab, y, ac, z, ad, A, ba, ae, af, ag, ah, ai, aj i
	var bb, ak, al, am, f, w, q, bc, e, an, bd, ao, ap, aq, ar, as i
	var be, at, au, C, av, D, aw, E, bf, ax, ay, az, aA, aB, aC, bg i
	var aD, aE, aF, bh, H, bi, bj, bk, F, l, aG, bl, aH, aI, aJ, aK i
	var K, aL, aM, aN, L, aO, bm, bn, bo, bp, bq, br, g, aP, aQ, aR i
	var h, aS, aT, aU i
	var bs, bt, bu, bv, aV, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG j
	var bH, bI, bJ, bK, bL, bM, bN, aW, aX j
	_ = bo
	aY = m.G0
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	Fn23920(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+24))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4))) = a1
	bs = *J(p.Add(a, v(u(l0))+120))
	*J(p.Add(a, v(u(r))+1432)) = bs
	bt = *J(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, v(u(r))+1440)) = bt
	a2 = i(*B(p.Add(a, v(u(l0))+108)))
	if a2 != 1 {
		goto g
	}
	*I(p.Add(a, v(u(r))+v(k[30]))) = 2
g:
	a3 = 0
	*B(p.Add(a, v(u(l0))+108)) = b(a3)
	Fn24071(m, r, l0+52)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 1024, 4)))
	s = *I(p.Add(a, v(u(l0))+48))
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	*I(p.Add(a, v(u(n))+20)) = N
	x = n + 20
	if O == N {
		goto h
	}
	Fn15162(m, x, O)
	a = m.M
h:
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 8))) = bu
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+12)), 0, 8))) = bv
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	P = 0
	*I(p.Add(a, v(u(s))+16)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = a6
	if Q == P {
		goto i
	}
	Fn15162(m, x, Q)
	a = m.M
i:
	base.MemoryCopy(m, n+24, s+20, i(38))
	c = l0 + 152
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if R == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 4)))
	if S == 0 {
		goto c
	}
	G = S
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	Fn9018(m, G, 32)
	a = m.M
	if T != 0 {
		G = T
		goto j
	}
c:
	aV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = aV
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = aV
	t = *I(p.Add(a, v(u(l0))+24))
	g = t + i(k[31])
	o = t + 5936
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	bx = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(g))) = bx
	U = d + 24
	aP = t + i(k[32])
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = a8
	V = d + 16
	aQ = t + i(k[33])
	by = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = by
	W = d + 8
	aR = t + i(k[34])
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = bz
	X = l0 + 160
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(aR))) = bA
	Y = l0 + 168
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, u(aQ))) = bB
	Z = l0 + 176
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(aP))) = a9
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = bw
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aa
	ab = *I(p.Add(a, v(u(g))+32))
	if ab == o {
		goto k
	}
	y = ab
l:
	*I(p.Add(a, v(u(d))+32)) = y
	ac = *I(p.Add(a, v(u(g))+40))
	if ac == o {
		goto m
	}
	z = ac
n:
	*I(p.Add(a, v(u(d))+40)) = z
	ad = *I(p.Add(a, v(u(g))+36))
	if ad == o {
		goto o
	}
	A = ad
p:
	*I(p.Add(a, v(u(d))+36)) = A
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	*I(p.Add(a, v(u(g))+44)) = ba
	ae = *I(p.Add(a, v(u(c))+32))
	if ae == c {
		goto q
	}
	af = ae
r:
	*I(p.Add(a, v(u(g))+32)) = af
	ag = *I(p.Add(a, v(u(c))+36))
	if ag == c {
		goto s
	}
	ah = ag
t:
	*I(p.Add(a, v(u(g))+36)) = ah
	ai = *I(p.Add(a, v(u(c))+40))
	if ai == c {
		goto u
	}
	aj = ai
v:
	*I(p.Add(a, v(u(g))+40)) = aj
	*I(p.Add(a, v(u(c))+44)) = aa
	bb = *I(p.Add(a, u(U)))
	*I(p.Add(a, u(Z))) = bb
	bC = *J(p.Add(a, u(V)))
	*J(p.Add(a, u(Y))) = bC
	bD = *J(p.Add(a, u(W)))
	*J(p.Add(a, u(X))) = bD
	bE = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = bE
	if A == d {
		goto w
	}
	ak = A
x:
	*I(p.Add(a, v(u(c))+36)) = ak
	if z == d {
		goto y
	}
	al = z
z:
	*I(p.Add(a, v(u(c))+40)) = al
	if y == d {
		goto A
	}
	am = y
B:
	*I(p.Add(a, v(u(c))+32)) = am
	Fn12365(m, d)
	a = m.M
	m.G0 = d + 48
	f = l0 + 200
	w = *I(p.Add(a, v(u(l0))+24))
	h = w + i(k[35])
	q = w + 5984
	bc = m.G0
	e = bc - 48
	m.G0 = e
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, u(h))) = bG
	an = e + 24
	aS = w + i(k[36])
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = bd
	ao = e + 16
	aT = w + i(k[37])
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = bH
	ap = e + 8
	aU = w + i(k[38])
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = bI
	aq = l0 + 208
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(aU))) = bJ
	ar = l0 + 216
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, u(aT))) = bK
	as = l0 + 224
	be = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	*I(p.Add(a, u(aS))) = be
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bF
	at = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4))) = at
	au = *I(p.Add(a, v(u(h))+32))
	if au == q {
		goto C
	}
	C = au
D:
	*I(p.Add(a, v(u(e))+32)) = C
	av = *I(p.Add(a, v(u(h))+40))
	if av == q {
		goto E
	}
	D = av
F:
	*I(p.Add(a, v(u(e))+40)) = D
	aw = *I(p.Add(a, v(u(h))+36))
	if aw == q {
		goto G
	}
	E = aw
H:
	*I(p.Add(a, v(u(e))+36)) = E
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	*I(p.Add(a, v(u(h))+44)) = bf
	ax = *I(p.Add(a, v(u(f))+32))
	if ax == f {
		goto I
	}
	ay = ax
J:
	*I(p.Add(a, v(u(h))+32)) = ay
	az = *I(p.Add(a, v(u(f))+36))
	if az == f {
		goto K
	}
	aA = az
L:
	*I(p.Add(a, v(u(h))+36)) = aA
	aB = *I(p.Add(a, v(u(f))+40))
	if aB == f {
		goto M
	}
	aC = aB
N:
	*I(p.Add(a, v(u(h))+40)) = aC
	*I(p.Add(a, v(u(f))+44)) = at
	bg = *I(p.Add(a, u(an)))
	*I(p.Add(a, u(as))) = bg
	bL = *J(p.Add(a, u(ao)))
	*J(p.Add(a, u(ar))) = bL
	bM = *J(p.Add(a, u(ap)))
	*J(p.Add(a, u(aq))) = bM
	bN = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(f))) = bN
	if E == e {
		goto O
	}
	aD = E
P:
	*I(p.Add(a, v(u(f))+36)) = aD
	if D == e {
		goto Q
	}
	aE = D
R:
	*I(p.Add(a, v(u(f))+40)) = aE
	if C == e {
		goto S
	}
	aF = C
T:
	*I(p.Add(a, v(u(f))+32)) = aF
	Fn12365(m, e)
	a = m.M
	m.G0 = e + 48
	H = *I(p.Add(a, v(u(l0))+24))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 1464, 4))) = bi
	bj = *I(p.Add(a, v(u(l0))+140))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4584, 4))) = bj
	bk = i(*B(p.Add(a, v(u(l0))+144)))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 6328, 1))) = b(bk)
	F = *I(p.Add(a, v(u(l0))+48))
	if F == 0 {
		goto U
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	aG = 0
	*I(p.Add(a, v(u(F))+16)) = aG
	if l == aG {
		goto d
	}
	if l == 0 {
		goto d
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	Fn15338(m, l, bl)
	a = m.M
	aH = *I(p.Add(a, u(l)))
	aI = 0
	*I(p.Add(a, u(l))) = aI
	if aH == aI {
		goto V
	}
	Fn9058(m, aH)
	a = m.M
V:
	Fn9018(m, l, 28)
	a = m.M
d:
	Fn9018(m, F, 60)
	a = m.M
U:
	aJ = *I(p.Add(a, v(u(f))+32))
	if aJ == 0 {
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	if aK == 0 {
		goto e
	}
	K = aK
W:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	Fn9018(m, K, 32)
	a = m.M
	if aL != 0 {
		K = aL
		goto W
	}
e:
	aW = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = aW
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8))) = aW
	aM = *I(p.Add(a, v(u(c))+32))
	if aM == 0 {
		goto f
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 24, 4)))
	if aN == 0 {
		goto f
	}
	L = aN
X:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	Fn9018(m, L, 32)
	a = m.M
	if aO != 0 {
		L = aO
		goto X
	}
f:
	aX = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = aX
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = aX
	bm = *I(p.Add(a, v(u(l0))+56))
	if -1 < bm {
		goto Y
	}
	bn = *I(p.Add(a, v(u(l0))+60))
	Fn9058(m, bn)
	a = m.M
Y:
	bo = Fn27222(m, l0+28)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn47142(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	return bq
b:
	m.ExcPending = 0
	m.G0 = aY
	Fn8954(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	y = d
	goto l
m:
	z = d
	goto n
o:
	A = d
	goto p
q:
	af = o
	goto r
s:
	ah = o
	goto t
u:
	aj = o
	goto v
w:
	ak = c
	goto x
y:
	al = c
	goto z
A:
	am = c
	goto B
C:
	C = e
	goto D
E:
	D = e
	goto F
G:
	E = e
	goto H
I:
	ay = q
	goto J
K:
	aA = q
	goto L
M:
	aC = q
	goto N
O:
	aD = f
	goto P
Q:
	aE = f
	goto R
S:
	aF = f
	goto T
a:
	return 0
}
func Fn48907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, c, q, r, s, d, t, w, x, y, z, A, B i
	var C, D, e, E, F, G, H, K, f, L, N, O, P, g, Q, R i
	var h, T, V, k, W, X, Y i
	var Z, aa, ab, ac, ad, ae j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	Z = Fn47993(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn51879(m, l0, n, Z)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	aa = m.T0[w].(func(*base.Module, i) j)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = aa
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 56, 4)))
	m.T0[z].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	ab = m.T0[F].(func(*base.Module, i) j)(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+80)) = ab
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	ac = m.T0[N].(func(*base.Module, i) j)(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+36)) = u(ac)
	Fn47992(m, b+4, l1, 5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = l0 + 40
	Q = i(*S(p.Add(a, v(u(l0))+51)))
	if -1 < Q {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, R)
	a = m.M
c:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ad
	h = b + 12
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 4))) = T
	Fn47992(m, b+4, l1, 6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	k = l0 + 52
	W = i(*S(p.Add(a, v(u(l0))+63)))
	if -1 < W {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9058(m, X)
	a = m.M
d:
	ae = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = ae
	Y = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4))) = Y
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn52134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, c, t, T, g, w, U, V, h, W, x, X, y, l, z, j i
	var A, C, D, E, n, Y, Z, F, o, G, aa, H, J, K, ab, q i
	var L, ac, e, k, r, N, O, P, Q, s, ad, d, f, R, ae i
	S = m.G0
	c = S - 528
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if t != 46 {
		goto i
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	switch T + -46 {
	case 0:
		goto j
	case 1:
		g = 2
		goto c
	default:
	}
	if l2 == 0 {
		d = l1
		goto a
	}
d:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18399632, 4)))
	o = l1
k:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if G == 126 {
		goto l
	}
	if G != 47 {
		goto b
	}
	d = l1
a:
	f = 0
m:
	if f == 512 {
		goto n
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 1))) = b(R)
	if R != 0 {
		f = f + 1
		goto m
	}
n:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 511, 1))) = b(ae)
	m.G0 = c + 528
	return l0
i:
	if l2 == 0 {
		d = l1
		goto a
	}
	if t != 126 {
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if Z != 47 {
		goto d
	}
	d = l1
	goto a
c:
	w = Fn9478(m, l1)
	a = m.M
	if 511 < u(w+g) {
		d = l1
		goto a
	}
	U = Fn52194(m, c+16, g|512-w, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto o
	}
	if U != 0 {
		d = l1
		goto a
	}
	h = c + 16
	W = Fn9478(m, h)
	a = m.M
	x = 511 - W
	X = Fn9478(m, h)
	a = m.M
	y = h + X
	if x == 0 {
		n = y
		goto e
	}
	l = l1 + g
	z = x
	j = y
p:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A == 0 {
		n = j
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(A)
	C = 1
	D = j + C
	E = z + -1
	if E != 0 {
		l = l + C
		z = E
		j = D
		goto p
	}
	n = D
e:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(Y)
	d = h
	goto a
j:
	g = 0
	goto c
o:
	return 0
b:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = H
	*I(p.Add(a, u(c))) = l1
	J = 16
	K = c + J
	ab = m.G0
	q = ab - J
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = c
	if l2 == H {
		s = K
		goto f
	}
	L = c + 527
	ac = *I(p.Add(a, v(u(q))+12))
	e = K
	k = l2
	r = ac
g:
	if e != L {
		goto q
	}
	s = L
f:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ad)
	d = c + 16
	goto a
l:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	if aa != 47 {
		goto b
	}
	if F != 0 {
		o = F
		goto k
	}
	goto b
h:
	s = e
	goto f
q:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(N)
	if N != 0 {
		O = 1
		e = e + O
		k = k + O
		goto g
	}
	P = r + 4
	*I(p.Add(a, v(u(q))+12)) = P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Q != 0 {
		k = Q
		r = P
		goto g
	}
	goto h
	goto h
}
func Fn52543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, h, A, K, j, L, k, l, N, n, B, o, O, P, Q, q i
	var R, r, s, t, S, w, C, c, T, U, x, D, E, y, d, b i
	var e, F, V, G, W, H, J, f, g i
	z = l0 + 4
	if l1 == z {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	K = Fn9471(m, h, A)
	a = m.M
	if -1 < K {
		goto f
	}
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == L {
		q = l1
		goto g
	}
	if j != 0 {
		goto h
	}
	k = l1
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k == N {
		k = l
		goto i
	}
	o = l
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = Fn9471(m, O, P)
	a = m.M
	if -1 < Q {
		goto b
	}
	q = o
g:
	if j != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l3
b:
	x = l0 + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if D != 0 {
		goto m
	}
	f = x
	g = x
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	return g
f:
	R = Fn9471(m, A, h)
	a = m.M
	if -1 < R {
		goto l
	}
	r = *I(p.Add(a, v(u(l1))+4))
	if r != 0 {
		goto n
	}
	s = l1
o:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != S {
		s = t
		goto o
	}
	c = t
p:
	if c == z {
		goto q
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	U = Fn9471(m, h, T)
	a = m.M
	if -1 < U {
		goto b
	}
q:
	if r != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l1
	return l1 + 4
h:
	n = j
s:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if B != 0 {
		n = B
		goto s
	}
	o = n
	goto j
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = q
	return q + 4
n:
	w = r
t:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if C != 0 {
		w = C
		goto t
	}
	c = w
	goto p
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return c
m:
	E = *I(p.Add(a, u(l4)))
	d = x
	e = D
	y = d
	b = e
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	V = Fn9471(m, E, F)
	a = m.M
	if -1 < V {
		goto u
	}
	G = *I(p.Add(a, u(b)))
	if G != 0 {
		d = b
		e = G
		y = d
		b = e
		goto c
	}
	f = b
	g = b
	goto a
d:
	f = b
	g = H
	goto a
u:
	W = Fn9471(m, F, E)
	a = m.M
	if -1 < W {
		f = b
		g = y
		goto a
	}
	H = b + 4
	J = *I(p.Add(a, v(u(b))+4))
	if J != 0 {
		d = H
		e = J
		y = d
		b = e
		goto c
	}
	goto d
	goto d
}
func Fn53508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, f, q, r, s, c, t, w, g, h, k, x, y i
	var z, A, C, D, E, F, G, H, J, K, L, N, O, d, P, Q i
	var e i
	var R, T j
	_ = P
	l = m.G0
	b = l - 32
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 49, 1))))
	if n&32 != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(l1))+36))
	f = Fn53405(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto c
	}
	e = 44
d:
	m.G0 = b + 32
	return e
c:
	P = Fn7951(m, l0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	e = 10
	goto d
b:
	Fn53926(m, b+20, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = Fn9646(m, b+8, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if g < 0 {
		goto f
	}
	h = g
g:
	k = Fn53440(m, b+20, c, 1, base.B2i32(h != 0))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < H {
		goto i
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
i:
	L = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < L {
		goto j
	}
	N = *I(p.Add(a, v(u(b))+20))
	O = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, N, O&2147483647)
	a = m.M
j:
	if k != 0 {
		d = k
		goto c
	}
	e = 13
	goto d
a:
	return 0
e:
	D = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < E {
		goto k
	}
	F = *I(p.Add(a, v(u(b))+20))
	G = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, F, G&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
h:
	y = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < z {
		goto l
	}
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto e
f:
	h = w
	goto g
}
func Fn53510(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var g, h, d, l, b, n, c, o, q, r, s, t, w, e, x, y i
	var z, A, B, C, D, E, F, G, H, K, L, f, N i
	var O j
	_, _, _, _ = A, D, H, K
	g = 0
	h = m.G0
	d = h - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	b = Fn53429(m, l, l0, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	f = 1504
d:
	m.G0 = d + 16
	return f
e:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 8928
	*I(p.Add(a, v(u(d))+8)) = 512239
	O = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(d))) = O
	c = b + 128
	Fn58611(m, c, 0, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = l1
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(128), 4)))))
	if q != 0 {
		goto f
	}
	r = 0
	base.AtomicStore32_8(m, b, i(133), r)
f:
	s = 0
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if t == s {
		goto g
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if w != -268435456 {
		goto h
	}
g:
	e = 536870912
	x = 0
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(e)))
	if y+e <= x {
		goto e
	}
	z = base.AtomicLoad32_8u(m, b, i(132))
	if z != 1 {
		goto b
	}
	A = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(132), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = E + 1
b:
	Fn53430(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = 10
		goto d
	}
a:
	return 0
h:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if F == -536870912 {
		goto i
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if G != -805306368 {
		goto j
	}
i:
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
j:
	K = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn53715(m *base.Module, l0 int32) int32 {
	var q u
	a := m.M
	var r, s, t, d, w, x, c, y, e, z, A, C, f, g, h, D i
	var k, l, E, F, G, n, H, J, K, L, N, O, P, Q, R, S i
	var T, V, o, W, X, Y, Z, aa, ab, ac i
	var ad j
	r = m.G0
	s = Fn8053(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	x = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = y + w<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == d {
		goto e
	}
	*I(p.Add(a, u(e))) = d
	A = i(*B(p.Add(a, v(u(c))+38)))
	C = A | 1
	*B(p.Add(a, v(u(c))+38)) = b(C)
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == 0 {
		goto b
	}
	g = l0 + 4
	h = f
f:
	q++
	if q&16383 == 0 {
		base.SpinRelax()
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	if D != 1 {
		goto g
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		h = k
		goto f
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = *I(p.Add(a, v(u(l0))+16))
	ab = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), u(ab))
	Fn53716(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	return 0
a:
	Y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if l0 == 0 {
		goto i
	}
	Fn53716(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
i:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
d:
	return 0
j:
	Fn53261(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto k
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	if H != 0 {
		goto l
	}
k:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+16))
	if l == 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	if E == 2 {
		goto j
	}
	goto b
l:
	K = *I(p.Add(a, v(u(l0))+16))
	L = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, K, i(0), 4))), u(L))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	S = *I(p.Add(a, v(u(l0))+28))
	m.T0[S].(func(*base.Module, i, i, i, i, i))(m, N, O, P, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn53262(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+16))
	if o == 0 {
		goto m
	}
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if W != 0 {
		goto h
	}
m:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn53833(m *base.Module, l0 int32) {
	a := m.M
	var R, d, S, s, g, h, T, V, W, l, X, Y, Z, aa, ab, ac i
	var ad, ae, af i
	var ag, ah, t, n, w, ai, x, y, z, o, A, aj, C, D, q, E j
	var e, f, c, F, G, H, K, L, N, O, r, ak, P, Q j
	_, _, _ = T, Z, ad
	R = m.G0
	d = R - 16
	m.G0 = d
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if S != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ah = j(*U(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))))
	t = 0
	g = 14870720
	n = t
	w = t
b:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g+base.I32_wrap_i64(j(v(ah)>>(uint(n)%64)))&255<<6)), 0, 8)))
	x = ai ^ w
	y = n + 8
	if y != 64 {
		g = g + 8
		n = y
		w = x
		goto b
	}
	z = 0
	h = 14870720
	o = z
	A = z
c:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(j(v(x^ag)>>(uint(o)%64)))&255<<6)), 0, 8)))
	C = aj ^ A
	D = o + 8
	if D != 64 {
		h = h + 8
		o = D
		A = C
		goto c
	}
	q = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	E = 0
	e = 4294967295
	f = C & e
	c = 32
	F = j(v(f) >> (uint(c) % 64))
	G = j(v(q) >> (uint(c) % 64))
	H = f & e
	K = q & e
	L = H * K
	N = j(v(L)>>(uint(c)%64)) + H*G
	O = N&e + F*K
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = E*q + E*f + F*G + j(v(N)>>(uint(c)%64)) + j(v(O)>>(uint(c)%64))
	*J(p.Add(a, u(d))) = O<<(uint(c)%64) | L&e
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	r = *J(p.Add(a, k[40]))
	ak = *J(p.Add(a, v(u(d))+8))
	P = f - r*ak
	if v(P) < v(r) {
		goto d
	}
	Q = r
e:
	l = W + base.I32_wrap_i64(P-Q)*192
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+376)), 0, 4)))
	Z = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, l, i(20), 4))), base.Ui32(Y)))
	aa = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(i(1))))
	if aa|268435456 != -1 {
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto g
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = ae + 1
f:
	af = 1
	*B(p.Add(a, u(l0))) = b(af)
a:
	m.G0 = d + 16
	return
d:
	Q = 0
	goto e
g:
	return
}
func Fn53982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, d, f, b, L, N, O, P, z, Q, g, A, h, B, j i
	var k, R, l, n, C, D, e, o, c, S, T, E, U, V, F, W i
	var q, G, r, J, s, t, X, w, K i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	y = l0 + 180
	if x != y {
		goto b
	}
	n = 1
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	D = l0 + 192
	if C == D {
		K = n
		goto d
	}
	e = C
	o = n
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if S != l2 {
		q = o
		goto f
	}
	T = *I(p.Add(a, v(u(c))+36))
	E = 0
	U = *I(p.Add(a, v(u(c))+40))
	V = i(*H(p.Add(a, v(u(c))+8)))
	F = Fn53950(m, T, E, U, V&1023, l2, 1, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+48)) = F
	q = base.B2i32(F != 0) & o
f:
	G = *I(p.Add(a, v(u(e))+4))
	if G == 0 {
		goto g
	}
	r = G
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J != 0 {
		r = J
		goto h
	}
	w = r
i:
	if w != D {
		e = w
		o = q
		goto e
	}
	K = q
d:
	return K & 1
b:
	d = x
	f = 1
j:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if L != l2 {
		g = f
		goto k
	}
	N = *I(p.Add(a, v(u(b))+20))
	O = *I(p.Add(a, v(u(b))+24))
	P = i(*H(p.Add(a, v(u(b))+8)))
	z = Fn53950(m, N, l1, O, P&1023, l2, 1, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+44)) = z
	g = base.B2i32(z != 0) & f
k:
	A = *I(p.Add(a, v(u(d))+4))
	if A == 0 {
		goto l
	}
	h = A
m:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if B != 0 {
		h = B
		goto m
	}
	l = h
n:
	if l != y {
		d = l
		f = g
		goto j
	}
	n = g
	goto c
a:
	return 0
l:
	j = d
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto o
	}
	l = k
	goto n
g:
	s = e
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s != X {
		s = t
		goto p
	}
	w = t
	goto i
}
func Fn54085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, c, b, d, e, y, z, A, B, S, h, T, f, C i
	var U, j, D, E, V, F, k, G, W, J, K, L, X, N, O, P i
	var l, n, g, Q, o, R, q, r, Y, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = l0 + 4
	if w == x {
		goto a
	}
	c = l1
	b = t
	d = w
	e = x
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 2))))
	if z&15360 == 0 {
		l = c
		n = b
		g = e
		goto b
	}
	A = z & 1023
	if A == 0 {
		l = c
		n = b
		g = e
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	h = 0
e:
	if B == b {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+h<<2)), 0, 4)))
	f = B
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if C == 0 {
		goto g
	}
	U = *I(p.Add(a, v(u(f))+12))
	j = 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(U+j<<2)), 0, 4)))
	if D == 0 {
		goto i
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 2))))
	F = V & 1023
	if F == 0 {
		L = E
		goto j
	}
	k = E
	G = F
k:
	W = Fn9478(m, k)
	a = m.M
	J = k + W + 1
	K = G + -1
	if K != 0 {
		k = J
		G = K
		goto k
	}
	L = J
j:
	X = Fn9471(m, T, L)
	a = m.M
	if X == 0 {
		goto l
	}
i:
	N = j + 1
	if N != C {
		j = N
		goto h
	}
g:
	O = *I(p.Add(a, v(u(f))+4))
	if O == b {
		goto c
	}
	f = O
	goto f
a:
	return 0
b:
	Q = *I(p.Add(a, v(u(d))+4))
	if Q == 0 {
		goto m
	}
	o = Q
n:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if R != 0 {
		o = R
		goto n
	}
	s = o
o:
	if s != g {
		c = l
		b = n
		d = s
		e = g
		goto d
	}
	goto a
p:
	l = c
	n = b
	g = e
	goto b
c:
	P = h + 1
	if P != A {
		h = P
		goto e
	}
	goto p
l:
	return 1
m:
	q = d
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if q != Y {
		q = r
		goto q
	}
	s = r
	goto o
}
func Fn54453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, z, c, A, d, l, n, o, C, q, D, r, e, s, t, w i
	var E, F, x, G, K, L, y, g, N, k, O, P i
	var Q, R j
	_ = G
	f = 0
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u((f-A)&l0)), 34, 4)))
	l = 24
	n = 65280
	o = 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	q = C + -1
	if q == f {
		r = f
	} else {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l2+q<<2)), 8, 4)))
		r = D & 268435455
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d<<(uint(l)%32) | d&n<<(uint(o)%32) | (i(u(d)>>(uint(o)%32))&n | i(u(d)>>(uint(l)%32)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	s = 24
	t = 65280
	w = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e<<(uint(s)%32) | e&t<<(uint(w)%32) | (i(u(e)>>(uint(w)%32))&t | i(u(e)>>(uint(s)%32)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 4)))
	x = i(u(F)>>1) & 15
	if x != 0 {
		*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(x) % 32) & 130048
		G = 0
		K = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		y = (K | L<<16) & 131071
		if y != 0 {
			g = y | 131072
		} else {
			g = 147456
		}
		*H(p.Add(a, v(u(c))+12)) = h(g)
		N = i(u(g) >> 16)
		*B(p.Add(a, v(u(c))+14)) = b(N)
	} else {
		Q = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, v(u(c))+8)) = Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 651
	*I(p.Add(a, v(u(c))+24)) = 507366
	R = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = R
	k = 0
	O = Fn53750(m, c+16, c+8, l4, k, k, c, l3, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		return 0
	}
	m.G0 = c + 32
	return O
}
func Fn54483(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, c, o, q, G, K, r, L, s, t, N, O, P, k, f i
	var w, x, Q, R, S, y, z, T, V, W, A, X, C, l, D, E i
	var Y, Z, aa, ab, n, ac, ad, ae, af, ag, ah i
	var g, d, ai j
	_, _, _, _, _, _ = G, N, Q, T, ae, ag
	e = 0
	F = m.G0
	c = F - 1136
	m.G0 = c
	o = c + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = e
	q = c + 20
	*I(p.Add(a, u(o))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 4))) = e
	*J(p.Add(a, v(u(c))+532)) = g
	*I(p.Add(a, v(u(c))+4)) = q
	G = 12
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	r = 1
	L = K + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(L))
	s = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = e
	t = c + 564
	*I(p.Add(a, u(s))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 544, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = e
	*J(p.Add(a, v(u(c))+1076)) = g
	*I(p.Add(a, v(u(c))+548)) = t
	N = 556
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	P = O + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(P))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = e
	*B(p.Add(a, v(u(c))+1090)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 4))) = e
	k = 1
	f = 0
	d = 0
	*J(p.Add(a, v(u(c))+544)) = d
	w = c + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(c))+1084)) = f
	*J(p.Add(a, v(u(c))+1076)) = d
	x = c + 564
	*I(p.Add(a, v(u(c))+548)) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 4))) = f
	*I(p.Add(a, u(w))) = x
	Q = 556
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4)))))
	S = R + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(556), 4))), u(S))
	*J(p.Add(a, u(c))) = d
	y = c + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+540)) = f
	*J(p.Add(a, v(u(c))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = f
	z = c + 20
	*I(p.Add(a, v(u(c))+4)) = z
	*I(p.Add(a, u(y))) = z
	T = 12
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
	W = V + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4))), u(W))
	*J(p.Add(a, v(u(c))+1104)) = 12231
	*J(p.Add(a, v(u(c))+1096)) = d
	*H(p.Add(a, v(u(c))+1088)) = h(f)
	*B(p.Add(a, v(u(c))+1090)) = b(f)
	*I(p.Add(a, v(u(c))+1112)) = c
	Fn57559(m, c)
	a = m.M
	A = Fn54443(m, l0, 2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	C = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 2))))
	E = 8
	if (D<<(uint(E)%32)|i(u(D)>>(uint(E)%32)))&65535 != 17855 {
		n = C
		goto b
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 65, 1))))
	Z = i(*B(p.Add(a, v(u(l))+64)))
	if Y|Z != 0 {
		n = C
		goto b
	}
	aa = Fn53781(m, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
b:
	Fn57561(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ag = Fn53157(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	m.G0 = c + 1136
	return n
a:
	ad = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn53157(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn54788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, o, D, q, d, r, s, E, F, G, e, H, K, L, N i
	var f, t, g, w, x, O, P, Q, h, k, l, n, R, y, z, A i
	var S, T i
	var V j
	_ = S
	C = m.G0
	c = C - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*I(p.Add(a, v(u(c))+36)) = D
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	*I(p.Add(a, v(u(c))+40)) = q
	if q == -1 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = Fn59005(m, s, c+28, c+36)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *I(p.Add(a, u(d)))
	e = m.T0[G].(func(*base.Module, i, i) i)(m, d, 20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 40
	*I(p.Add(a, u(e))) = d
	*J(p.Add(a, v(u(e))+8)) = 17179869184
	K = *I(p.Add(a, u(d)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, d, 160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = L
	*I(p.Add(a, v(u(c))+24)) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	g = *I(p.Add(a, v(u(c))+40))
	w = g&-8 + 8
	V = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(t)+base.I64_extend_i32_u(w)) <= v(V) {
		h = f
		k = t
		l = g
		goto c
	}
	x = Fn59052(m, r, g+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	Q = *I(p.Add(a, v(u(c))+40))
	h = x
	k = P
	l = Q
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = k + w
	n = h + k
	*I(p.Add(a, v(u(c))+12)) = n
	if l == 0 {
		goto d
	}
	R = *I(p.Add(a, v(u(c))+36))
	base.MemoryCopy(m, n, R, l)
d:
	y = 0
	*I(p.Add(a, v(u(c))+20)) = y
	z = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+16)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 1))) = b(y)
	A = c + 12
	S = Fn58998(m, s, A, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return 1
a:
	return 0
}
func Fn54810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, c, w, x, n, g, d, y, z, o, q, h, A, B, j i
	var C, D, E, f, e, r, F, s, k, G, l, H, J, K, L i
	if l1 == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	switch c {
	case 0:
		goto e
	case 1:
		goto b
	default:
	}
	x = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = x + n
	d = 1
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = Fn9471(m, l1, y)
	a = m.M
	if z == 0 {
		goto g
	}
	o = d + 1
	if c != o {
		g = g + n
		d = o
		goto f
	}
b:
	return
h:
	Fn58989(m, 1084660, 501720, 169)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 206519, 505868, 5792)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1084364, 505868, 5618)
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
	if d == -1 {
		goto b
	}
	if u(c) <= u(d) {
		e = c
		goto i
	}
	q = c
j:
	h = q + -1
	*I(p.Add(a, v(u(b))+8)) = h
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(b))+16))
	j = A + B*h
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if C == 0 {
		f = h
		goto k
	}
	*I(p.Add(a, u(j))) = 0
	Fn54799(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(b))+8))
	f = E
k:
	if u(d) < u(f) {
		q = f
		goto j
	}
	e = f
i:
	if e == 0 {
		goto h
	}
	if e == 1 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+16))
	F = *I(p.Add(a, v(u(b))+4))
	s = e
	k = F + r*(e+-1)
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if G != 0 {
		goto c
	}
	l = s + -1
	*I(p.Add(a, v(u(b))+8)) = l
	if 1 < u(l) {
		s = l
		k = k + (0 - r)
		goto l
	}
c:
	H = *I(p.Add(a, v(u(l0))+432))
	Fn54755(m, H, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, o, N, O, P j
	var q, Q, f, g, c, r, s, t, w, x, y, z, A, b, e, B i
	var k, d, h, R, C, D, S, l, E, n, T, F, G, U, H, K i
	if l1 != l2 {
		o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = base.I32_wrap_i64(o)
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
		f = l2
		g = base.I32_wrap_i64(j(v(o) >> 32))
		c = q
		r = Q
		for {
			s = 5
			t = (f - l1) >> (uint(s) % 32)
			w = (g - r) >> (uint(s) % 32)
			if t < w {
				x = t
			} else {
				x = w
			}
			y = x << 5
			z = f - y
			A = 0 - y
			if A != 0 {
				b = f + -32
				e = g
				B = A
				for {
					k = e + -32
					N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = N
					O = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e+-24)), 0, 8))) = O
					d = e + -16
					h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
					if h == 0 {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
						R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						Fn9018(m, h, R-h)
						a = m.M
						*I(p.Add(a, v(u(d))+8)) = 0
						*J(p.Add(a, u(d))) = 0
					}
					C = b + 16
					P = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
					D = b + 24
					S = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 4))) = S
					l = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = l
					*I(p.Add(a, u(D))) = l
					*I(p.Add(a, u(C))) = l
					E = B + 32
					if E != 0 {
						b = b + -32
						e = k
						B = E
						continue
					}
					break
					break
				}
				n = k
			} else {
				n = g
			}
			if l1 != z {
				F = c + -4
				G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
				f = z
				g = G + 4096
				c = F
				r = G
				continue
			}
			break
			break
		}
		T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if n == T+4096 {
			U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			H = c + 4
			K = U
		} else {
			H = c
			K = n
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = K
		*I(p.Add(a, v(u(l0))+4)) = H
		*I(p.Add(a, u(l0))) = l2
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = L
	return
}
func Fn55078(m *base.Module) int32 {
	a := m.M
	var x, c, y, z, A, C, D, E, F, G, H, J, K, L, e, N i
	var O, P, Q, R, S, T, V, W, h, d, X, n, Y, g, j, l i
	var o, q, Z, aa, ab, ac, f, r, ad, s, ae, t, af, w i
	_, _, _, _ = H, K, S, aa
	x = m.G0
	c = x - 160
	m.G0 = c
	y = Fn57588(m, 11158448, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18514988, 4)))
	Fn54945(m, c+16, C, A, 23326)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, k[41]))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, k[41])) = G
	*I(p.Add(a, v(u(c))+16)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = F
	H = Fn8033(m, c+156)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn54681(m, 18514616, c+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+24))
	if e == 0 {
		goto b
	}
	N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if N != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	m.T0[P].(func(*base.Module, i))(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = Fn8033(m, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn59063(m, 18514612)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
f:
	m.G0 = c + 160
	return w
e:
	W = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	d = c + 16
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(X)
	n = h + -120
	if 89 < u(n) {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11141184, 4)))
	g = d
	j = Y
	l = 127
h:
	if l == 0 {
		goto i
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	q = 1
	if o != 0 {
		g = g + q
		j = j + q
		l = l + -1
		goto h
	}
c:
	ab = i(*B(p.Add(a, u(d))))
	if ab == 0 {
		goto j
	}
	ac = Fn9471(m, d, 276951)
	a = m.M
	if ac != 0 {
		goto d
	}
j:
	f = 0
k:
	r = d + f
	if 127 == f {
		goto l
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[42]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ad)
	s = f + 1
	if s != 14 {
		f = s
		goto k
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = 11158448
	t = 1004
	Fn52178(m, t, 0, c)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		w = t
		goto f
	}
a:
	return 0
g:
	aa = Fn9475(m, h, d, 128)
	a = m.M
	goto c
i:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Z)
	goto c
l:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(ae)
	goto d
}
func Fn55086(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, c, q, f, r, g, k, l, s, t, w, x, y, z, n i
	var o, A, C i
	var e, D j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if h == 0 {
		goto b
	}
	d = h
c:
	c = Fn9055(m, 184)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = e
	f = 0
	*I(p.Add(a, v(u(c))+80)) = f
	*I(p.Add(a, v(u(c))+64)) = 16384
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, v(u(c))+4)) = f
	r = 1
	*B(p.Add(a, u(c))) = b(r)
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	*J(p.Add(a, v(u(c))+40)) = 9223372036854775807
	*J(p.Add(a, v(u(c))+32)) = D
	*J(p.Add(a, v(u(c))+88)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = e
	base.MemoryFill(m, c+128, i(0), i(52))
	*I(p.Add(a, v(u(c))+56)) = 32
	*J(p.Add(a, v(u(c))+48)) = 0
	g = -1
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+8)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	k = d + 24
	l = Fn55093(m, c, k, l0+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l == 10 {
		goto e
	}
	t = Fn54975(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9058(m, t)
	a = m.M
	return l
d:
	o = Fn9036(m, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 9706628
	Fn9040(m, o, 9706744, 3542)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 10
a:
	return 0
e:
	x = *I(p.Add(a, v(u(d))+28))
	if x != 0 {
		goto f
	}
	y = Fn54975(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, y)
	a = m.M
g:
	n = *I(p.Add(a, u(d)))
	if n != 0 {
		d = n
		goto c
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = c
	goto g
}
func Fn55282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn55539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, d, q, g, h, l, r, s, t, w, x, y i
	var e, f, n, z j
	o = m.G0
	c = o - 64
	m.G0 = c
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = e
	*I(p.Add(a, v(u(l0))+4)) = 1
	*I(p.Add(a, u(l0))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = e
	*I(p.Add(a, v(u(l0))+156)) = l3
	*I(p.Add(a, v(u(l0))+152)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+166)), 0, 8))) = e
	base.MemoryFill(m, l0+176, i(0), i(6780))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6940, 8))) = f
	*I(p.Add(a, v(u(l0))+224)) = l0 + 228
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[43]))), 0, 4))) = 0
	*J(p.Add(a, v(u(l0))+180)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+193)), 0, 8))) = f
	d = l0 + 180
	Fn53123(m, d, 116, 514833, 1925)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = n
	*J(p.Add(a, v(u(c))+20)) = 4294967330
	*I(p.Add(a, v(u(c))+16)) = l2
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(g)
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+48)) = l3
	h = l0 + 8
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = 128
	base.MemoryFill(m, h, i(0), i(128))
	l = 0
	Fn55519(m, c+16, c+12, c+8, l, l)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = c + 64
		return l0
	}
a:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 6771, 1))))
	if -1 < t {
		goto b
	}
	w = *I(p.Add(a, v(u(d))+v(k[44])))
	x = *I(p.Add(a, v(u(d))+v(k[45])))
	Fn9018(m, w, x&2147483647)
	a = m.M
b:
	y = *I(p.Add(a, v(u(d))+48))
	Fn44265(m, l0+224, y)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn55581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, d, r, T, U, n, V, W, s, t, w, X, x, y, Y, Z i
	var aa, ab, z, A, C, D, ac, c, E, F, G, o, e, f, ad, K i
	var q, ae, af, ag, g, ah, ai, L, aj, l i
	var N, O, ak, al, P, Q, am j
	R = m.G0
	d = R - 64
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = l4
	r = 1
	T = *I(p.Add(a, u(l0)))
	if T != r {
		goto c
	}
	U = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8)))
	*J(p.Add(a, v(u(l0))+160)) = N + 1
	O = N + 2
	*J(p.Add(a, v(u(n))+64)) = O
	z = n
	A = r
	P = O
	C = base.B2i32(l1 != U)
d:
	D = Fn55542(m, z, A, l3, P, C, d+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		l = D
		goto b
	}
	c = l0 + 180
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6772, 4))) = E
	*I(p.Add(a, v(u(c))+64)) = F
	*J(p.Add(a, v(u(c))+56)) = 4294967296
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 68, 4)))
	*I(p.Add(a, v(u(c))+v(k[46]))) = G
	*I(p.Add(a, v(u(c))+v(k[47]))) = base.B2i32(G != 1)
	o = F
e:
	e = c + o
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8))) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(e+108)), 0, 8))) = 0
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 1))) = b(ad)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8))) = 4294967295
	*B(p.Add(a, base.MemoryEA(m, v(u(e+92)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(e+116)), 0, 4))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(e+105)), 0, 2))) = h(f)
	K = o + 52
	if K != 6656 {
		o = K
		goto e
	}
	q = 0
	*I(p.Add(a, v(u(c))+v(k[48]))) = q
	*I(p.Add(a, v(u(c))+v(k[49]))) = q
	*H(p.Add(a, v(u(c))+v(k[50]))) = h(q)
	Q = 0
	*J(p.Add(a, v(u(c))+v(k[51]))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[52]))), 0, 8))) = Q
	ae = i(*S(p.Add(a, v(u(c))+v(k[53]))))
	if -1 < ae {
		goto f
	}
	*I(p.Add(a, v(u(c))+v(k[54]))) = 10
	af = *I(p.Add(a, v(u(c))+v(k[44])))
	g = af
g:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 10, 1))) = b(ah)
	ai = i(*H(p.Add(a, k[55])))
	*H(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 2))) = h(ai)
	am = *J(p.Add(a, k[56]))
	*J(p.Add(a, u(g))) = am
	*I(p.Add(a, v(u(l0))+4)) = 2
h:
	l = 0
b:
	m.G0 = d + 64
	return l
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 1
	L = 3634
	Fn52178(m, L, 0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = L
	goto b
c:
	if l4 != 0 {
		goto j
	}
	V = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	s = V
	t = 1
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(W+s<<2)), 0, 4)))
	if w == 0 {
		goto l
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if X == 1 {
		goto i
	}
l:
	x = 1
	if t&x != 0 {
		s = x
		t = 0
		goto k
	}
j:
	if l1 == 0 {
		goto h
	}
	y = Fn55580(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		l = y
		goto b
	}
	Fn55521(m, d+16, l1, l2, 0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(l0))+160)) = ak
		al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		aa = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
		ab = *I(p.Add(a, u(l0)))
		z = aa
		A = ab
		P = al
		C = 1
		goto d
	}
a:
	return 0
f:
	ag = 10
	*B(p.Add(a, v(u(c))+v(k[53]))) = b(ag)
	g = l0 + 6940
	goto g
}
func Fn55723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, k, l, n, e, o, c, d, q, r, s, t, w, f, x, y i
	var z, A, g, C, D, E, F i
	var G j
	_ = r
	h = l1
	k = l2
	l = l4
	n = l5
	e = 0
	o = m.G0
	c = o - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 46, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))) = b(h)
	*J(p.Add(a, v(u(c))+32)) = l3
	*B(p.Add(a, v(u(c))+31)) = b(l)
	*B(p.Add(a, v(u(c))+30)) = b(n)
	*I(p.Add(a, v(u(c))+24)) = e
	*B(p.Add(a, v(u(c))+23)) = b(e)
	*I(p.Add(a, v(u(c))+16)) = 11165648
	*I(p.Add(a, v(u(c))+12)) = 23494
	d = Fn9012(m, 32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = l6
	*I(p.Add(a, v(u(d))+4)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = c + 30
	*I(p.Add(a, v(u(d))+24)) = c + 24
	*I(p.Add(a, v(u(d))+16)) = c + 47
	*I(p.Add(a, v(u(d))+12)) = c + 31
	*I(p.Add(a, v(u(d))+8)) = c + 32
	*I(p.Add(a, u(d))) = c + 46
	*I(p.Add(a, v(u(c))+4)) = d
	r = Fn55003(m, 100, 300, 5, c+4, 0, c+23)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(c))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if g == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+4))
	m.T0[g].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	F = i(*B(p.Add(a, v(u(c))+23)))
	m.G0 = c + 48
	return (F ^ -1) & 1
a:
	return 0
b:
	t = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if f == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(c))+4))
	m.T0[f].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, d, c, l, n, o, q, e, r, s, t, w, b, F, x, y i
	var G, H, K, z, f, A, g, B, L, N, C, h, k, O, D, P i
	var Q, R, S, T j
	E = m.G0
	d = E - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = Q
	n = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = R
	D = c + 16
c:
	*I(p.Add(a, v(u(l0))+4)) = D
	m.G0 = d + 32
	return
d:
	Fn55978(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *I(p.Add(a, u(l0)))
	q = (c - o) >> 4
	e = q + 1
	if 268435456 <= u(e) {
		goto d
	}
	r = l - o
	s = r >> 3
	if u(e) < u(s) {
		goto e
	}
	t = e
f:
	if u(r) < 2147483632 {
		goto g
	}
	w = 268435455
h:
	b = Fn55976(m, d+12, w, q, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = S
	y = 8
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l1+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 8))) = T
	G = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = G + 16
	H = *I(p.Add(a, v(u(b))+4))
	K = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	f = K - z
	A = H - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, A, z, f)
i:
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = A
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = B
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = N
	*I(p.Add(a, v(u(b))+12)) = L
	*I(p.Add(a, u(b))) = g
	C = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if C == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (C-h+15)&-16
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	O = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, O-k)
	a = m.M
k:
	D = B
	goto c
e:
	t = s
	goto f
g:
	w = t
	goto h
a:
	return
}
func Fn56258(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, q, r, f, s, t, w, x, y, z, A, B, C, D i
	var E, g, F, G, H, h, J, K, L, N, O, P, Q, k, R, T i
	var U, l, V, b, W, X, Y, n, Z, aa, ab, ac, ad, ae, d i
	var af j
	o = m.G0
	c = o - 16
	m.G0 = c
	e = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	f = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, f, 18410152)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = e
		goto b
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 164, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 164, 4)))
	g = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	h = m.T0[H].(func(*base.Module, i) i)(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, h, 18410152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = e
		goto b
	}
d:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	k = m.T0[Q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 192, 4)))
	l = m.T0[U].(func(*base.Module, i) i)(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	b = Fn11138(m, c+4, 15562)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	n = m.T0[Y].(func(*base.Module, i, i) i)(m, l, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ad {
		d = n
		goto b
	}
	ae = *I(p.Add(a, u(b)))
	Fn9058(m, ae)
	a = m.M
	d = n
b:
	m.G0 = c + 16
	return d
a:
	return 0
e:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ab {
		goto f
	}
	ac = *I(p.Add(a, u(b)))
	Fn9058(m, ac)
	a = m.M
f:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn56402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, G, J, K, L, N, b, q, r, s, c, t, w, x, y i
	var z, g, h, A, k, l, n, d, o, C, e, O, P, Q, R, D i
	var f, S i
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 48, 1))))
	if F&1 == 0 {
		goto f
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = i(*H(p.Add(a, v(u(l1))+2)))
	L = Fn57935(m, l0, G&7, J, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return L
f:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	if b != 0 {
		goto g
	}
	q = 0
	d = q
	o = q
c:
	C = b << (uint(base.B2i32(127 < u(d))|o) % 32)
	e = i(j(C) + j(i(6)))
	O = i(*B(p.Add(a, u(l1))))
	if O&3 != 0 {
		f = e
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if P&64 == 0 {
		f = e
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if Q&6 == 0 {
		f = e
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(R)>>10)&1023) <= u(b) {
		goto h
	}
	D = e
i:
	f = D
a:
	return f + d
b:
	return 0
d:
	Fn58989(m, 0, 501469, 476)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	s = 0
	c = r + 16
	t = b
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 4)))
	if w != -1 {
		g = w
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = x & 255
	if 16 < u(y) {
		goto d
	}
	z = i(1) << (uint(y) % 32)
	if z&42828 == 0 {
		goto k
	}
	g = i(u(x)>>8) & 65535
e:
	h = g + s
	A = t + -1
	if A != 0 {
		s = h
		c = c + 20
		t = A
		goto j
	}
	k = r + 4
	l = b + -1
l:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if n != 0 {
		d = h
		o = n
		goto c
	}
	if l != 0 {
		k = k + 20
		l = l + -1
		goto l
	}
	d = h
	o = n
	goto c
k:
	if z&88114 == 0 {
		goto d
	}
	g = 0
	goto e
h:
	D = i(j(C) + j(i(7)))
	goto i
}
func Fn56765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, s, t, j, f, k, w, l, x, h, y, n, g i
	var o, q, r, z, A, C, D i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = 24
	e = 65280
	b = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c<<(uint(d)%32) | c&e<<(uint(b)%32) | (i(u(c)>>(uint(b)%32))&e | i(u(c)>>(uint(d)%32)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 9, 1))))
	j = s<<(uint(b)%32) | t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = j
	f = *I(p.Add(a, v(u(l1))+4))
	k = f<<(uint(d)%32) | f&e<<(uint(b)%32) | (i(u(f)>>(uint(b)%32))&e | i(u(f)>>(uint(d)%32)))
	*I(p.Add(a, v(u(l0))+4)) = k
	if k == -1 {
		goto b
	}
	if u(j) <= 37 {
		goto c
	}
b:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	l = w + -1
	if u(l&(l1+4)) <= 37 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 1))))
	h = 8
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	n = x<<(uint(h)%32) | y
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = n
	g = *I(p.Add(a, v(u(l1))+10))
	o = 24
	q = 65280
	r = g<<(uint(o)%32) | g&q<<(uint(h)%32) | (i(u(g)>>(uint(h)%32))&q | i(u(g)>>(uint(o)%32)))
	*I(p.Add(a, v(u(l0))+12)) = r
	if r == -1 {
		goto e
	}
	if u(n) <= 37 {
		goto f
	}
e:
	if !(u(l&(l1+10)) <= 37) {
		return l0
	}
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn57015(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, k, l, n, o, c, q, r, s, t, w, x, y, z, A i
	var C, g, h i
	var d, D, E j
	_, _ = w, z
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 11176532
	*I(p.Add(a, u(l0))) = 11176512
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = 0
	f = l0 + 56
	Fn8070(m, f, l0+4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(l)
	*J(p.Add(a, v(u(l0))+128)) = -4294967296
	*I(p.Add(a, v(u(l0))+56)) = 11176476
	*I(p.Add(a, u(l0))) = 11176456
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	n = Fn8421(m, l0+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 8))) = d
	*J(p.Add(a, v(u(l0))+12)) = d
	*J(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+4)) = 11176664
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+52)) = 16
	c = l0 + 36
	*I(p.Add(a, v(u(l0))+48)) = c
	Fn57018(m, c, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	C = *I(p.Add(a, v(u(l0))+40))
	g = i(*S(p.Add(a, v(u(l0))+47)))
	if g < 0 {
		goto c
	}
	h = g
d:
	*I(p.Add(a, v(u(l0))+32)) = c + h
	return l0
a:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	z = Fn8075(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
e:
	return 0
b:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, t)
	a = m.M
f:
	*I(p.Add(a, v(u(l0))+4)) = 9686480
	w = Fn8423(m, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
c:
	h = C
	goto d
}
func Fn57060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, o, c, d, q, f, r, s, t, g, w, h, B, e, x i
	var y, k, l, C, z, D, E, A, F, G i
	var H, K, L, N j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(b) {
		goto c
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = H
	o = 8
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = K
	l = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	A = Fn9036(m, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 9706628
	Fn9040(m, A, 9706744, 3542)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = Fn9036(m, 4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 9706648
	Fn9040(m, z, 9706704, 3542)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn57061(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	d = b - c
	q = d >> 4
	f = q + 1
	if 268435456 <= u(f) {
		goto f
	}
	r = n - c
	s = r >> 3
	if u(f) < u(s) {
		goto g
	}
	t = f
h:
	if u(r) < 2147483632 {
		goto i
	}
	g = 268435455
j:
	if 268435456 <= u(g) {
		goto e
	}
	w = g << 4
	h = Fn9055(m, w)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	e = h + d
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = L
	x = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8))) = N
	y = e - q<<4
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, y, c, d)
k:
	*I(p.Add(a, v(u(l0))+8)) = h + w
	k = e + 16
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = y
	if c == 0 {
		l = k
		goto b
	}
	Fn9058(m, c)
	a = m.M
	l = k
	goto b
g:
	t = s
	goto h
i:
	g = t
	goto j
a:
	return
}
func Fn57072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, l, d, n, e, o, E, q, f, r, s, t, w, g, x i
	var F, h, y, G, z, j, A, H, B, k, C, D, J i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	l = b - c
	d = l >> 2
	if u(l1) <= u(d) {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = l1 - d
	if u((n-b)>>2) < u(e) {
		goto d
	}
	o = e << 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = o
	f = b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = E
	r = q + -4
	if r != 0 {
		q = r
		f = f + 4
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = b + o
	return
f:
	Fn53493(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if u(d) <= u(l1) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = c + l1<<2
	goto a
d:
	if 1073741824 <= u(l1) {
		goto f
	}
	s = n - c
	t = s >> 1
	if u(l1) < u(t) {
		goto g
	}
	w = l1
h:
	if u(s) < 2147483644 {
		goto i
	}
	g = 1073741823
j:
	x = Fn53492(m, l0, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	h = x + l
	y = e << 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = y
	j = h
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = G
	A = z + -4
	if A != 0 {
		z = A
		j = j + 4
		goto k
	}
	H = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, u(l0)))
	k = H - B
	C = h - k
	if k == 0 {
		goto l
	}
	base.MemoryCopy(m, C, B, k)
l:
	*I(p.Add(a, v(u(l0))+8)) = x + g<<2
	*I(p.Add(a, v(u(l0))+4)) = h + y
	D = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = C
	if D == 0 {
		goto a
	}
	Fn9058(m, D)
	a = m.M
	return
g:
	w = t
	goto h
i:
	g = w
	goto j
b:
	return
}
func Fn57172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, t, h, d, w, x, l, n, y, z, A, C, D, E, g i
	var f, F, G, H, K, L, N, O, P, Q, o, R, S, q, T, V i
	var W, c i
	var X, e j
	_ = N
	r = m.G1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+520)), 0, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	d = 10
	w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if w != 0 {
		c = d
		goto a
	}
	if s&1 != 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 49, 1))))
	if x&1 != 0 {
		c = d
		goto a
	}
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6224, 4)))
	n = base.I32_rotl(l+-512, i(23))
	if 7 < u(n) {
		goto c
	}
	if i(1)<<(uint(n)%32)&139 == 0 {
		goto c
	}
	if l != 4096 {
		c = d
		goto a
	}
c:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 33, 1))))
	if y&8 != 0 {
		c = d
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 46, 1))))
	if z&192 != 0 {
		c = d
		goto a
	}
	A = *I(p.Add(a, k[57]))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 80, 4)))
	Fn53896(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, k[57]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 80, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 8)))
	e = X + 1
	if e == 0 {
		goto e
	}
	*J(p.Add(a, v(u(g))+288)) = e
e:
	f = *I(p.Add(a, v(u(g))+284))
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(F))
	G = base.AtomicLoad32_8u(m, f, i(28))
	if G != 1 {
		goto f
	}
	H = 0
	base.AtomicStore32_8(m, f, i(28), H)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = O + 1
f:
	P = 1
	*B(p.Add(a, v(u(l1))+236)) = b(P)
	Q = *I(p.Add(a, v(u(l1))+264))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 6208, 4)))
	if l3 == 0 {
		goto g
	}
	R = Fn57173(m, l2, l1, l2, e, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	return R
a:
	return c
b:
	return 0
g:
	q = Fn57173(m, l2, 0, l2, e, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if q != 10 {
		c = q
		goto a
	}
	V = Fn57174(m, l2, l1, e, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	c = V
	goto a
}
func Fn57183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, r, s, t, w, x, e, y, f, z, A, o, q, C, D, E i
	var F, h, d, G, H, K, L, N, O, P, Q, R, S, l, T, V i
	var W, c i
	var X, g, Y j
	_ = O
	n = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	s = Fn52798(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+520)), 0, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	f = 10
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if z != 0 {
		c = f
		goto b
	}
	if w&1 != 0 {
		c = f
		goto b
	}
	if l1 == 0 {
		goto d
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 49, 1))))
	if A&1 != 0 {
		c = f
		goto b
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 6224, 4)))
	q = base.I32_rotl(o+-512, i(23))
	if 7 < u(q) {
		goto c
	}
	if i(1)<<(uint(q)%32)&139 == 0 {
		goto c
	}
	if o != 4096 {
		c = f
		goto b
	}
c:
	C = *I(p.Add(a, k[57]))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	Fn53896(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, k[57]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 80, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 288, 8)))
	g = X + 1
	if g == 0 {
		goto e
	}
	*J(p.Add(a, v(u(h))+288)) = g
e:
	d = *I(p.Add(a, v(u(h))+284))
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(G))
	H = base.AtomicLoad32_8u(m, d, i(28))
	if H != 1 {
		goto f
	}
	K = 0
	base.AtomicStore32_8(m, d, i(28), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = P + 1
f:
	Q = 1
	*B(p.Add(a, v(u(e))+236)) = b(Q)
	R = *I(p.Add(a, v(u(e))+264))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 6208, 4)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	l = Fn57184(m, d, g, S, Y, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 10 {
		c = l
		goto b
	}
	V = Fn57174(m, l, e, g, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = V
b:
	return c
a:
	return 0
}
func Fn57591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, c, k, y, z, l, d, A, e, f, n, o, q, r, s i
	var C, D, g, E, t, F, j, w, G, J i
	x = m.G0
	b = x - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = c << 1
	if 131073 <= u(k) {
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if y != 2 {
		goto d
	}
	if 2113929216 < u(c) {
		l = 0
		goto e
	}
	z = base.I32_div_u_s(c, i(255))
	l = c + z + 16
e:
	if u(k) <= u(l) {
		goto f
	}
d:
	d = Fn57580(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	f = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 2))))
	q = 8
	r = (o<<(uint(q)%32) | i(u(o)>>(uint(q)%32))) & 65535
	if r == 0 {
		s = e
		goto g
	}
	s = (f + r + 37) & (0 - f)
g:
	C = i(*B(p.Add(a, v(u(l0))+8)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = Fn57582(m, C, f, n, e, (D+511)&-512, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	if g == t {
		goto b
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 2))) = h(F)
	j = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l2))) = j
	*I(p.Add(a, u(l1))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = j
	if u(j) < u(s) {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+4))
	if w&2048 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = w & -2305
b:
	m.G0 = b + 16
	return d
f:
	Fn58989(m, 498530, 515009, 1886)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1068952, 515009, 1884)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn57661(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, d, o, q, r, s, t, w, x, y, z, A, B, e, C i
	var D, E, f, F, G, H, g, J, K, L, c, N, O, P, Q, h i
	var j, l i
	_, _, _, _ = D, G, K, N
	n = m.G0
	b = n - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	l = 0
d:
	m.G0 = b + 16
	return l
c:
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, v(u(b))+4)) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, 103089, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, 227300, s, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(l0))+4))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, 208866, y, b+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto e
	}
b:
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	f = *I(p.Add(a, v(u(b))+8))
	if f == 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	g = *I(p.Add(a, v(u(b))+4))
	if g == 0 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18424864, 4))) = c
	*I(p.Add(a, k[58])) = c
	h = c
	j = c
i:
	*I(p.Add(a, base.MemoryEA(m, 0, 18424868, 4))) = j
	l = h
	goto d
e:
	N = 0
	O = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, 0, 18424860, 4))) = O
	P = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, base.MemoryEA(m, 0, 18424864, 4))) = P
	Q = *I(p.Add(a, v(u(b))+4))
	h = 1
	j = Q
	goto i
a:
	return 0
}
func Fn57787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, o, g, q, r, z, A, h, l, c, f, s, t, w, d, x i
	var e, n, C, D, E, F i
	var G j
	_ = D
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	G = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(q)+64) <= v(G) {
		h = g
		l = q
		goto d
	}
	r = Fn59052(m, o, 64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	h = r
	l = A
d:
	c = h + l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l0
	f = 0
	*I(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+16)) = b(f)
	*I(p.Add(a, v(u(c))+12)) = f
	*I(p.Add(a, u(c))) = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = l + 64
	if 290 < l0 {
		goto f
	}
	s = l0 + -42
	if 20 < u(s) {
		goto b
	}
	t = 1
	w = t << (uint(s) % 32)
	if w&43 != 0 {
		d = t
		goto a
	}
	if w&1835008 == 0 {
		goto b
	}
g:
	d = 3
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l1
	*I(p.Add(a, v(u(c))+40)) = d
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = x
	e = *I(p.Add(a, k[59]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	*I(p.Add(a, v(u(c))+56)) = n
	if n == x {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 60, 4))) = c
h:
	*I(p.Add(a, v(u(e))+36)) = c
	C = *I(p.Add(a, v(u(e))+32))
	if C != 0 {
		goto i
	}
	*I(p.Add(a, v(u(e))+32)) = c
i:
	D = 40
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(40), 4)))))
	F = E + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(40), 4))), u(F))
	return c
e:
	return 0
j:
	d = 2
	goto a
c:
	d = 6
	goto a
b:
	switch l0 + -265 {
	case 0, 1, 2:
		goto j
	case 3, 4, 5:
		goto g
	default:
		goto c
	}
f:
	if u(l0+-325) < 6 {
		goto k
	}
	if 2 <= u(l0+-291) {
		goto c
	}
	d = 5
	goto a
k:
	d = 4
	goto a
}
func Fn59023(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var h, b, l, f, c, n, o, q, r, s, t, w, x, y, z, A i
	var B, d, e, C, D, E, F, G, H, K, L, g i
	var N, O, P j
	_, _ = x, H
	h = m.G0
	b = h - 16
	m.G0 = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 113
	*I(p.Add(a, v(u(b))+8)) = 514036
	N = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = N
	Fn52839(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if c != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	O = Fn57690(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, l0, i(28))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(28), s)
	t = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = y + 1
d:
	z = *I(p.Add(a, v(u(l0))+48))
	A = Fn57683(m, z, l1, O)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	g = 0
e:
	m.G0 = b + 16
	return g
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, u(c)))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = d
g:
	if d == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
i:
	*J(p.Add(a, u(c))) = 0
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(l0))+40)) = P + -1
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(C))
	D = base.AtomicLoad32_8u(m, l0, i(28))
	if D != 1 {
		goto j
	}
	E = 0
	base.AtomicStore32_8(m, l0, i(28), E)
	F = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[39])) = K + 1
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	g = L
	goto e
a:
	return 0
f:
	*I(p.Add(a, u(f))) = d
	goto g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = e
	goto i
}
func Fn59216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, d, f, y, g, h, k, c, l, n, e, z, o, A, B, C i
	var D, E, F, q, G, H, K, L, N i
	var r, s, b, t, w j
	_, _ = D, L
	x = m.G0
	d = x - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == 7 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 0 < y {
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = l1
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if r < 2147483648 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 0
	c = g
	l = -1
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = b
	n = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = b
	e = *I(p.Add(a, v(u(l0))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(e+64)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	z = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	t = *J(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, v(u(l0))+12))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	D = m.T0[C].(func(*base.Module, i, j, j, i, i, i) i)(m, o, t+-15, t, A+8, n, d+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	w = *J(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, v(u(l0))+12))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	L = m.T0[K].(func(*base.Module, i, j, j, i, i, i) i)(m, q, w, w+15, G+40, 16, d+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
d:
	h = *I(p.Add(a, v(u(l0))+12))
	*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = u(r)
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if 2147483647 < s {
		goto f
	}
	k = base.I32_wrap_i64(s)
g:
	c = h
	l = k
	goto e
f:
	k = -1
	goto g
a:
	return
}
func Fn59465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, o, q, r, D j
	var E, c, e, g, h, s, t, F, w, k, x, G, y, H, d, z i
	var A, K, l, L, C, N, O, P, Q, R, T, U, V, W, X, Y i
	var Z, aa, f, ab, ac, ad, ae, af, ag, ah i
	_, _, _, _, _ = Q, W, Z, ad, ag
	n = 0
	E = m.G0
	c = E - 64
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if 9 < u((g+-48)&255) {
		goto d
	}
	h = 0
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if u((s+-58)&255) < 246 {
		d = h
		goto a
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if u((t+-58)&255) < 246 {
		d = h
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if F != 0 {
		d = h
		goto a
	}
	w = 10
	z = (g*w+s)*w + t + -5327
e:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = A
	*I(p.Add(a, v(u(l0))+20)) = l4
	*I(p.Add(a, v(u(l0))+16)) = z
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if A < K {
		goto f
	}
	l = c + 8
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(L)
	*I(p.Add(a, v(u(l))+4)) = 40
	*I(p.Add(a, u(l))) = c + 17
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = C
	N = *I(p.Add(a, v(u(c))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(C)
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	O = Fn59301(m, c+8, base.I32_wrap_i64(o), base.I32_wrap_i64(j(v(o)>>32)), l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn59302(m, O, 0, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(c))+60))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	U = Fn59301(m, c+8, base.I32_wrap_i64(q), base.I32_wrap_i64(j(v(q)>>32)), l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn59302(m, U, 0, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(c))+60))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Z = Fn59301(m, c+8, base.I32_wrap_i64(r), base.I32_wrap_i64(j(v(r)>>32)), l5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	f = Fn59298(m, c+8, l5)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	af = *I(p.Add(a, u(l5)))
	if 0 < af {
		goto g
	}
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+8)) = f + Y
	*I(p.Add(a, v(u(l0))+4)) = f + T
g:
	ag = Fn59114(m, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
f:
	m.G0 = c + 64
	return l0
a:
	z = d
	goto e
d:
	k = 0
	x = g + -65
	if 25 < u(x) {
		d = k
		goto a
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	y = G + -65
	if 25 < u(y) {
		d = k
		goto a
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if H != 0 {
		d = k
		goto a
	}
	d = x*26 + y + 1001
	goto a
b:
	ac = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = Fn59114(m, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
c:
	return 0
}
func Fn59543(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, k, b, l, g, n, o, c, q, f, r, s, t, w, x i
	var y, z, A, B, C, d, D, E, F, G, H, J, K, L, N i
	var O, P, Q j
	e = m.G0
	if l1 != 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < h {
		goto d
	}
	*I(p.Add(a, u(l2))) = 7
d:
	Fn59539(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		d = l1
		goto b
	}
	b = Fn60392(m, 8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		d = l1
		goto b
	}
	if b == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	*I(p.Add(a, u(b))) = 11254896
	g = 0
	if l1 != 0 {
		c = g
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if n <= 0 {
		goto f
	}
	c = g
e:
	Fn60173(m, 18525800)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if r == 0 {
		goto j
	}
	Fn60631(m, f, b, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
k:
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525824), 4)))))
	Fn8040(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	return
b:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if d == 0 {
		goto m
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
m:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
a:
	return
h:
	c = l1
	goto e
f:
	*I(p.Add(a, u(l2))) = 7
	goto h
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < o {
		goto h
	}
	goto f
c:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if b == 0 {
		goto n
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
n:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	d = c
	goto b
g:
	w = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525824), 4)))))
	Fn8040(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
j:
	Fn60630(m, f, b, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto g
	}
	goto k
	goto a
}
func Fn60145(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, d, f, x, n, y, z, A, C, D, g, h, o, j, q i
	var r, E, F, l, G, s, H, K, L, e, N, t, O i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w != c {
		goto e
	}
	if c == 8 {
		goto f
	}
	d = c << 1
g:
	if d < 1 {
		goto c
	}
	f = d << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	if c < 1 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if c < o {
		goto j
	}
	j = o
k:
	if j < d {
		goto l
	}
	q = d
m:
	r = q << 2
	if r == 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, h, E, r)
d:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if F == 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 11206224 {
		goto a
	}
	G = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == G {
		goto n
	}
	H = *I(p.Add(a, k[60]))
	m.T0[s].(func(*base.Module, i, i))(m, H, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	L = 1
	*B(p.Add(a, v(u(l0))+12)) = b(L)
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = h
e:
	e = Fn60392(m, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if e == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = 0
o:
	t = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t + 1
	O = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+t<<2)), 0, 4))) = e
	return e
c:
	return 0
f:
	d = 32
	goto g
h:
	x = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if n == x {
		goto p
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	z = m.T0[n].(func(*base.Module, i, i) i)(m, y, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	g = z
q:
	if g == 0 {
		goto c
	}
	h = g
	goto i
p:
	C = Fn9055(m, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		g = C
		goto q
	}
b:
	return 0
j:
	j = c
	goto k
l:
	q = j
	goto m
n:
	Fn9058(m, l)
	a = m.M
	goto a
}
func Fn60507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, K, c, L, h, x, n, o, q, y, z, r, A, N, B, O i
	var P, e, C, s, D, Q, R, b, f, E, t, S, F, T, U, V i
	var G, W, w, X, d, g, Y, Z, aa, ab, J, k i
	var ac j
	_ = Z
	l = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if l < L {
		k = l
		goto b
	}
	if l2 != 0 {
		goto e
	}
	if l3 != 0 {
		goto c
	}
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == 0 {
		k = l
		goto b
	}
	if l3 < h {
		goto g
	}
	if 1 <= h {
		goto h
	}
d:
	k = h
b:
	m.G0 = c + 16
	return k
c:
	*I(p.Add(a, u(l4))) = 1
	k = l
	goto b
e:
	if -1 < l3 {
		goto f
	}
	goto c
h:
	x = 0
	n = l2
	o = x
	q = x
	y = h
i:
	z = *I(p.Add(a, u(l1)))
	if z == 0 {
		goto j
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+o)), 0, 2))))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r < A {
		B = r
		goto k
	}
	N = *I(p.Add(a, v(u(l0))+28))
	B = r - A + N
k:
	e = B | 1610612736
l:
	C = c + 12
	if e&-268435456 != 1610612736 {
		goto m
	}
	s = e & 268435455
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if D <= s {
		goto n
	}
	Q = *I(p.Add(a, v(u(l0))+24))
	b = Q + s<<1
o:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if f&64512 == 56320 {
		goto p
	}
	if f == 0 {
		F = b
		goto q
	}
	E = b
r:
	t = E + 2
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if S != 0 {
		E = t
		goto r
	}
	F = t
q:
	d = b
	g = (F - b) >> 1
a:
	if C == 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = g
s:
	if d != 0 {
		goto t
	}
	*I(p.Add(a, u(l4))) = 17
	k = 0
	goto b
g:
	*I(p.Add(a, u(l4))) = 15
	goto d
j:
	O = *I(p.Add(a, v(u(l1))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+q)), 0, 4)))
	e = P
	goto l
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Z = Fn60346(m, n, 1, c+8, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto u
	}
	*I(p.Add(a, u(c))) = d
	J = y + -1
	if J != 0 {
		n = n + 64
		o = o + 2
		q = q + 4
		y = J
		goto i
	}
	goto d
m:
	G = 0
	if 268435455 < u(e) {
		d = G
		g = G
		goto a
	}
	if e != 0 {
		goto v
	}
	w = 11533088
w:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	d = w + 4
	g = X
	goto a
n:
	R = *I(p.Add(a, v(u(l0))+8))
	b = R + (s-D)<<1
	goto o
p:
	if !(57326 < u(f)) {
		d = b + 2
		g = f & 1023
		goto a
	}
	if !(57342 < u(f)) {
		T = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
		d = b + 4
		g = f<<16 | T + 537985024
		goto a
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	d = b + 6
	g = U<<16 | V
	goto a
v:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = W + e<<2
	goto w
u:
	ab = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	return 0
}
func Fn60597(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ak, t, w, b, C, al, D, l, E, F, n, e, G, am, x, J i
	var an, K, L, ao, ap, N, O, d, f, P, aq, y, Q, ar, R, S i
	var as, at, U, V, W, c, g, au, X, Y, Z, av, aa, o, ab, z i
	var ac, ad, ae, af, A, ag, aw, q, B, ah, ai, r, s, k i
	var aj j
	ak = m.G0
	t = ak - 16
	m.G0 = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if w <= 0 {
		goto h
	}
	k = 0
a:
	m.G0 = t + 16
	return k
h:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	C = i(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l4 < 0 {
		goto i
	}
	if l3 != 0 {
		l = w
		goto d
	}
	if l4 == 0 {
		l = w
		goto d
	}
i:
	D = 1
	*I(p.Add(a, u(l5))) = D
	l = D
d:
	E = 0
	F = 8
	if l1 < 0 {
		r = E
		s = F
		goto b
	}
	if l2 < l1 {
		r = E
		s = F
		goto b
	}
	if C < 0 {
		goto j
	}
	n = C >> 5
k:
	aj = base.I64_extend_i32_s(n)
	if aj <= l1 {
		d = n
		goto l
	}
	e = base.I32_wrap_i64(l1)
	G = 0
	am = *I(p.Add(a, v(u(b))+8))
	x = i(*T(p.Add(a, v(u(b))+4)))
	if x < G {
		goto m
	}
	J = x >> 5
n:
	if u(J) <= u(e) {
		N = G
		goto o
	}
	if e < 1 {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if x&2 != 0 {
		goto p
	}
	K = an
q:
	L = K + e<<1
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if ao&-1024&65535 != 56320 {
		goto e
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(L+-2)), 0, 2))))
	N = e - base.B2i32(ap&64512 == 55296)
o:
	O = N
r:
	d = O
l:
	if aj <= l2 {
		W = n
		goto s
	}
	f = base.I32_wrap_i64(l2)
	P = 0
	aq = *I(p.Add(a, v(u(b))+8))
	y = i(*T(p.Add(a, v(u(b))+4)))
	if y < P {
		goto t
	}
	Q = y >> 5
u:
	if u(Q) <= u(f) {
		U = P
		goto v
	}
	if f < 1 {
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if y&2 != 0 {
		goto w
	}
	R = ar
x:
	S = R + f<<1
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))))
	if as&-1024&65535 != 56320 {
		goto f
	}
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(S+-2)), 0, 2))))
	U = f - base.B2i32(at&64512 == 55296)
v:
	V = U
y:
	W = V
s:
	c = W - d
	if l3 == 0 {
		q = l
		B = d
		goto g
	}
	if l4 < 1 {
		q = l
		B = d
		goto g
	}
	if c < l4 {
		goto z
	}
	g = l4
A:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	X = i(*H(p.Add(a, v(u(b))+4)))
	if X&2 != 0 {
		goto B
	}
	Y = au
C:
	Z = 0
	av = *I(p.Add(a, v(u(b))+8))
	aa = base.I32_extend16_s(X)
	if aa < Z {
		goto D
	}
	o = aa >> 5
E:
	if d < o {
		goto F
	}
	ab = o
G:
	if d < 0 {
		goto H
	}
	z = ab
I:
	ac = Y + z<<1
	ad = l3 + 0
	if ac == ad {
		goto c
	}
	ae = o - z
	if g < ae {
		goto J
	}
	af = ae
K:
	if g < 0 {
		goto L
	}
	A = af
M:
	if A < 1 {
		goto c
	}
	ag = A << 1
	if ag == 0 {
		goto c
	}
	base.MemoryCopy(m, ad, ac, ag)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4))) = l3
	aw = *I(p.Add(a, u(l5)))
	q = aw
	B = g + d
g:
	*I(p.Add(a, v(u(l0))+40)) = B
	if c < 0 {
		k = c
		goto a
	}
	if 0 < q {
		k = c
		goto a
	}
	if l4 <= c {
		goto N
	}
	ah = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l3+c<<1)), 0, 2))) = h(ah)
	if q == -124 {
		r = c
		s = ah
		goto b
	}
	k = c
	goto a
b:
	*I(p.Add(a, u(l5))) = s
	k = r
	goto a
j:
	n = al
	goto k
e:
	O = e
	goto r
m:
	J = am
	goto n
p:
	K = b + 6
	goto q
f:
	V = f
	goto y
t:
	Q = aq
	goto u
w:
	R = b + 6
	goto x
z:
	g = c
	goto A
B:
	Y = b + 6
	goto C
D:
	o = av
	goto E
F:
	ab = d
	goto G
H:
	z = Z
	goto I
J:
	af = g
	goto K
L:
	A = 0
	goto M
N:
	if c == l4 {
		goto O
	}
	ai = 15
P:
	r = c
	s = ai
	goto b
O:
	ai = -124
	goto P
}
func Fn60723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, c, h, x, e, y, j, z, k, f, g, A, C, l, n, o i
	var D, E, F, G, q, H, J, K, L, r, N, O, P, Q, R, d i
	var S, T, U, V, s, W, X, t i
	w = m.G0
	c = w - 64
	m.G0 = c
	h = l3 & 512
	if h != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))) = b(x)
	f = l0 + 488
e:
	g = Fn60803(m, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+472)) = g
	if g != 0 {
		s = g
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	l = C
	n = f
f:
	o = 0
	*I(p.Add(a, v(u(l0))+472)) = o
	D = *I(p.Add(a, v(u(l0))+8))
	E = Fn60724(m, D, l&1, base.B2i32(h != o), c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))) = b(G)
	q = l0 + 476
	H = Fn60779(m, l1, c+8, q, c+7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, K)
	a = m.M
	if H != 0 {
		goto c
	}
	L = i(*B(p.Add(a, v(u(c))+7)))
	*B(p.Add(a, v(u(l0))+292)) = b(L)
	r = *I(p.Add(a, v(u(l0))+476))
	N = i(*B(p.Add(a, v(u(l0))+488)))
	if N != 1 {
		goto g
	}
	O = Fn60800(m, r, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
h:
	*I(p.Add(a, v(u(l0))+472)) = d
	if d != 0 {
		s = d
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	Fn60802(m, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *I(p.Add(a, v(u(l0))+472))
	t = base.B2i32(V == 0)
i:
	m.G0 = c + 64
	return t
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 120, 4)))
	*I(p.Add(a, v(u(l0))+484)) = X + -1
	t = 0
	goto i
d:
	e = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 576, 4)))
	z = base.B2i32(j == e)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 1))) = b(z)
	k = l0 + 488
	if j == e {
		l = e
		n = k
		goto f
	}
	f = k
	goto e
a:
	return 0
g:
	Q = Fn60801(m, r, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Q
	goto h
}
func Fn60799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, A, C, E, G, b, K, h, L, N, k, l i
	var O, P, Q, R, V, W, X, Y, Z, aa, e, n, o, c, q, r j
	var s, t, w f
	var x, y, z d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 292, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+C*480+-464)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	b = l1 + G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 296, 4)))
	switch K + -2 {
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
		c = 0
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
	}
a:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 304, 8)))
	if v(c) < v(q) {
		goto o
	}
	r = c
p:
	*J(p.Add(a, v(u(g))+304)) = r
	return
b:
	n = 0
	if n < e {
		goto q
	}
	o = n
r:
	c = o
	goto a
n:
	aa = j(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = aa
	goto b
k:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	c = Z
	goto a
j:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = Y
	goto b
g:
	x = d(0)
	y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_le(y, x) != 0 {
		goto s
	}
	z = y
t:
	c = base.I64_trunc_sat_f64_u(z)
	goto a
f:
	s = f(0)
	t = *F(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if base.F32_le(t, s) != 0 {
		goto u
	}
	w = t
v:
	c = base.I64_trunc_sat_f32_u(w)
	goto a
m:
	W = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	X = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	c = W | X<<16
	goto a
l:
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	L = i(*B(p.Add(a, u(b))))
	N = i(*B(p.Add(a, v(u(b))+1)))
	k = h&255<<16 | L | N<<8
	if h < 0 {
		goto w
	}
	l = k
x:
	e = base.I64_extend_i32_s(l)
	goto b
i:
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	c = V
	goto a
e:
	R = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	e = R
	goto b
h:
	Q = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = Q
	goto a
d:
	P = j(*T(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	e = P
	goto b
c:
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = O
	goto a
w:
	l = k | -16777216
	goto x
u:
	w = s
	goto v
s:
	z = x
	goto t
q:
	o = e
	goto r
o:
	r = q
	goto p
}
func Fn60883(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, r, s, t, w, x, y, e, f, z, A, b, g, h, l i
	var n, o, B i
	var C, c, D, E, F, G, H, K j
	_ = w
	q = m.G0
	d = q - 64
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, 303520, 14890368, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	C = *J(p.Add(a, base.MemoryEA(m, 0, 18527576, 8)))
	if C == 0 {
		*J(p.Add(a, k[61])) = 16
	} else {
		w = 0
		x = *I(p.Add(a, k[62]))
		*I(p.Add(a, k[62])) = x | 16
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 25140
	*I(p.Add(a, v(u(l0))+84)) = 25141
	*J(p.Add(a, u(l0))) = 38654705664
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 25047
	*I(p.Add(a, v(u(l0))+252)) = 14887712
	*I(p.Add(a, v(u(l0))+224)) = 25142
	*I(p.Add(a, v(u(l0))+192)) = 8324
	*I(p.Add(a, v(u(l0))+16)) = 25143
	y = 0
	e = *I(p.Add(a, k[63]))
	if e != 0 {
		f = i(base.Ui32(i(-2147483648)) >> (uint(base.I32_clz(e)) % 32))
	} else {
		f = y
	}
	*I(p.Add(a, k[64])) = f
	base.MemoryFill(m, d, i(0), i(64))
	base.MemoryCopy(m, i(18527648), d, i(64))
	z = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18527696, 4))) = z
	A = m.G0
	b = A - 48
	g = b + 8
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = c
	h = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = c
	l = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
	n = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = c
	o = b + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	D = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, 18527648, 0, 8))) = D
	E = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, 18527656, 0, 8))) = E
	F = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, 18527664, 0, 8))) = F
	G = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 18527672, 0, 8))) = G
	H = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, 18527680, 0, 8))) = H
	K = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, 18527688, 0, 8))) = K
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+540)), 0, 4))) = 18527648
	m.G0 = d + 64
	return 0
}
func Fn61115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ay, r, az, K, bF, s, aA, aB, aC, aD, aE, aF, aG, L, bG, t i
	var aH, aI, aJ, aK, aL, aM, N, aN, n, O, aO, w, bH, aP, bI, P i
	var bJ, x, aQ, aR, aS, aT, bK, aU, aV, y, aW, Q, aX, aY, R, bL i
	var z, A, bM, o, bN, bO, bP, bQ, bR, aZ, a0, S, U, a1, a2, V i
	var a3, a4, W, C, D, bS, bT, bU, a5, a6, X, c, Y, e, a7, Z i
	var a8, aa, a9, ab, ba, ac, bb, bc, ad, bd, be, ae, bf, af, bg, bh i
	var ag, f, g, ah, bi, bj, bk, ai, bV, E, F, bW, q, bX, bY, bZ i
	var b0, b1, bl, bm, aj, ak, bn, bo, al, bp, bq, am, G, J, b2, b3 i
	var b4, br, bs, an, d, ao, h, bt, ap, bu, aq, bv, ar, bw, as, bx i
	var by, at, bz, bA, au, bB, av, bC, bD, aw, k, l, ax, bE i
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ay == 0 {
		goto f
	}
	r = ay + -1
	*I(p.Add(a, v(u(l1))+4)) = r
	az = *I(p.Add(a, u(l1)))
	if i(u(az)>>(uint(r)%32))&1 != 0 {
		goto d
	}
	if r == 0 {
		goto g
	}
	aM = r
	N = az
h:
	aN = aM + -1
	n = aN
	O = N
	aO = i(1) << (uint(aN) % 32) & N
i:
	*I(p.Add(a, v(u(l1))+4)) = n
	if aO == 0 {
		goto j
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(n) < u(w) {
		goto k
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 11538256, 4)))
	aP = n - w
	y = bH & i(u(O)>>(uint(aP)%32))
	aW = aP
l:
	*I(p.Add(a, v(u(l1))+4)) = aW
	Q = l2 + y
	if u(Q) <= u(l3) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	return
c:
	return
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(L) < u(bG) {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aK = 0
o:
	*I(p.Add(a, u(l1))) = aK
	aL = *I(p.Add(a, u(l1)))
	n = 31
	O = aL
	aO = aL & -2147483648
	goto i
d:
	aG = l3 - l2
	if aG == 0 {
		goto c
	}
	base.MemoryFill(m, l2, i(32), aG)
	return
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(K) < u(bF) {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aD = 0
q:
	*I(p.Add(a, u(l1))) = aD
	aE = 31
	*I(p.Add(a, v(u(l1))+4)) = aE
	aF = *I(p.Add(a, u(l1)))
	if -1 < aF {
		aM = aE
		N = aF
		goto h
	}
	goto d
p:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = K + 4
	aA = 24
	aB = 65280
	aC = 8
	aD = s<<(uint(aA)%32) | s&aB<<(uint(aC)%32) | (i(u(s)>>(uint(aC)%32))&aB | i(u(s)>>(uint(aA)%32)))
	goto q
n:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = L + 4
	aH = 24
	aI = 65280
	aJ = 8
	aK = t<<(uint(aH)%32) | t&aI<<(uint(aJ)%32) | (i(u(t)>>(uint(aJ)%32))&aI | i(u(t)>>(uint(aH)%32)))
	goto o
j:
	bj = -1
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	bV = *I(p.Add(a, v(u(l1))+4))
	E = l2
	F = bV
r:
	if u(F) < u(ai) {
		goto s
	}
	bW = *I(p.Add(a, u(l1)))
	aj = F
	ak = bW
t:
	bn = *I(p.Add(a, u(bk)))
	bo = aj - ai
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(bn+i(u(ak)>>(uint(bo)%32))&i(j(bj<<(uint(ai)%32))^j(bj))<<1)), 0, 2))))
	bp = base.I32_extend16_s(al)
	if -1 < bp {
		goto u
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(bp)
	ax = aj - i(u(al)>>8)&31
v:
	bE = E + 1
	if bE != l3 {
		E = bE
		F = ax
		goto r
	}
	*I(p.Add(a, v(u(l1))+4)) = ax
w:
	goto c
k:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 11538256, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(P) < u(bJ) {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
	aT = 0
y:
	*I(p.Add(a, u(l1))) = aT
	bK = *I(p.Add(a, u(l1)))
	aU = w - n
	aV = 32 - aU
	y = i(j(i(u(bK)>>(uint(aV)%32))) | j(bI&O<<(uint(aU)%32)))
	aW = aV
	goto l
x:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = P + 4
	aQ = 24
	aR = 65280
	aS = 8
	aT = x<<(uint(aQ)%32) | x&aR<<(uint(aS)%32) | (i(u(x)>>(uint(aS)%32))&aR | i(u(x)>>(uint(aQ)%32)))
	goto y
m:
	if y == 0 {
		goto z
	}
	base.MemoryFill(m, l2, i(32), y)
z:
	if Q == l3 {
		goto c
	}
	aX = -1
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	bL = *I(p.Add(a, v(u(l1))+4))
	z = Q
	A = bL
A:
	if u(A) < u(R) {
		goto B
	}
	bM = *I(p.Add(a, u(l1)))
	S = A
	U = bM
C:
	a1 = *I(p.Add(a, u(aY)))
	a2 = S - R
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(a1+i(u(U)>>(uint(a2)%32))&i(j(aX<<(uint(R)%32))^j(aX))<<1)), 0, 2))))
	a3 = base.I32_extend16_s(V)
	if -1 < a3 {
		goto D
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(a3)
	ah = S - i(u(V)>>8)&31
E:
	bi = z + 1
	if bi != l3 {
		z = bi
		A = ah
		goto A
	}
	*I(p.Add(a, v(u(l1))+4)) = ah
F:
	return
B:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(o) <= u(bN+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto F
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	bQ = i(*B(p.Add(a, v(u(o))+1)))
	*I(p.Add(a, v(u(l1))+8)) = o + 3
	bR = *I(p.Add(a, u(l1)))
	aZ = 24
	a0 = bP | bR<<(uint(aZ)%32) | bQ<<8 | bO<<16
	*I(p.Add(a, u(l1))) = a0
	S = A + aZ
	U = a0
	goto C
D:
	a4 = a1 + V<<1
	W = U
	C = a2
G:
	if u(C) <= 7 {
		goto H
	}
	X = W
	c = C
I:
	Y = c + -8
	e = i(u(X) >> (uint(Y) % 32))
	a7 = a4 + i(u(e)>>6)&2
	Z = i(*T(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 2))))
	if -1 < Z {
		goto J
	}
	f = Z
	g = c + -1
a:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(f)
	ah = g
	goto E
K:
	f = ag
	g = Y
	goto a
H:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 1, 1))))
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = D + 3
	a5 = 24
	a6 = bT<<8 | (bU | W<<(uint(a5)%32)) | bS<<16
	*I(p.Add(a, u(l1))) = a6
	X = a6
	c = C | a5
	goto I
J:
	a8 = a7 + Z<<1 + i(u(e)>>5)&2
	aa = i(*T(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 2))))
	if !(-1 < aa) {
		f = aa
		g = c + -2
		goto a
	}
	a9 = a8 + aa<<1 + i(u(e)>>4)&2
	ab = i(*T(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 2))))
	if !(-1 < ab) {
		f = ab
		g = c + -3
		goto a
	}
	ba = a9 + ab<<1 + i(u(e)>>3)&2
	ac = i(*T(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 2))))
	if !(-1 < ac) {
		f = ac
		g = c + -4
		goto a
	}
	bb = 2
	bc = ba + ac<<1 + i(u(e)>>(uint(bb)%32))&bb
	ad = i(*T(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 2))))
	if !(-1 < ad) {
		f = ad
		g = c + -5
		goto a
	}
	bd = 1
	be = bc + ad<<(uint(bd)%32) + i(u(e)>>(uint(bd)%32))&2
	ae = i(*T(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 2))))
	if !(-1 < ae) {
		f = ae
		g = c + -6
		goto a
	}
	bf = be + ae<<1 + e&2
	af = i(*T(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 2))))
	if !(-1 < af) {
		f = af
		g = c + -7
		goto a
	}
	bg = 1
	bh = bf + af<<(uint(bg)%32) + e<<(uint(bg)%32)&2
	ag = i(*T(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 2))))
	if ag < 0 {
		goto K
	}
	a4 = bh + ag<<1
	W = X
	C = Y
	goto G
s:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if !(u(q) <= u(bX+1)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 1
		goto w
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	b0 = i(*B(p.Add(a, v(u(q))+1)))
	*I(p.Add(a, v(u(l1))+8)) = q + 3
	b1 = *I(p.Add(a, u(l1)))
	bl = 24
	bm = bZ | b1<<(uint(bl)%32) | b0<<8 | bY<<16
	*I(p.Add(a, u(l1))) = bm
	aj = F + bl
	ak = bm
	goto t
u:
	bq = bn + al<<1
	am = ak
	G = bo
L:
	if u(G) <= 7 {
		goto M
	}
	an = am
	d = G
N:
	ao = d + -8
	h = i(u(an) >> (uint(ao) % 32))
	bt = bq + i(u(h)>>6)&2
	ap = i(*T(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 2))))
	if -1 < ap {
		goto O
	}
	k = ap
	l = d + -1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(k)
	ax = l
	goto v
e:
	k = aw
	l = ao
	goto b
M:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 1, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 2, 1))))
	*I(p.Add(a, v(u(l1))+8)) = J + 3
	br = 24
	bs = b3<<8 | (b4 | am<<(uint(br)%32)) | b2<<16
	*I(p.Add(a, u(l1))) = bs
	an = bs
	d = G | br
	goto N
O:
	bu = bt + ap<<1 + i(u(h)>>5)&2
	aq = i(*T(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 2))))
	if !(-1 < aq) {
		k = aq
		l = d + -2
		goto b
	}
	bv = bu + aq<<1 + i(u(h)>>4)&2
	ar = i(*T(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 2))))
	if !(-1 < ar) {
		k = ar
		l = d + -3
		goto b
	}
	bw = bv + ar<<1 + i(u(h)>>3)&2
	as = i(*T(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 2))))
	if !(-1 < as) {
		k = as
		l = d + -4
		goto b
	}
	bx = 2
	by = bw + as<<1 + i(u(h)>>(uint(bx)%32))&bx
	at = i(*T(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 2))))
	if !(-1 < at) {
		k = at
		l = d + -5
		goto b
	}
	bz = 1
	bA = by + at<<(uint(bz)%32) + i(u(h)>>(uint(bz)%32))&2
	au = i(*T(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 2))))
	if !(-1 < au) {
		k = au
		l = d + -6
		goto b
	}
	bB = bA + au<<1 + h&2
	av = i(*T(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 2))))
	if !(-1 < av) {
		k = av
		l = d + -7
		goto b
	}
	bC = 1
	bD = bB + av<<(uint(bC)%32) + h<<(uint(bC)%32)&2
	aw = i(*T(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 2))))
	if aw < 0 {
		goto e
	}
	bq = bD + aw<<1
	am = an
	G = ao
	goto L
	goto e
}
func Fn61307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, F, q, G, d, r, s, e, H, f, t, K, L, w, N i
	var x, O i
	var P, Q, y, b, g, h, z, A, R, k, S, l, T, n, B, C j
	var D, U, V, E j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		G = *I(p.Add(a, u(c)))
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 224, 8)))
		d = c
		y = P + Q
	} else {
		o = *I(p.Add(a, u(l0)))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if o == F {
			q = 0
		} else {
			q = o
		}
		d = q
		y = 4294967295
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = y
	if l2 == 1 {
	} else {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
		r = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, v(u(l0))+8))
		if r == s {
			B = b
			C = b
			D = b
		} else {
			g = 0
			e = r
			h = g
			z = g
			A = g
			for {
				*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = h
				H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				f = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
				R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
				k = R + z
				S = *J(p.Add(a, v(u(f))+24))
				l = S + A
				T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
				n = T + h
				t = e + 16
				if t != s {
					e = t
					h = n
					z = k
					A = l
					continue
				}
				break
				break
			}
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = k
			*J(p.Add(a, v(u(l0))+16)) = l
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = n
			B = n
			C = k
			D = l
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = B
		*J(p.Add(a, v(u(l1))+8)) = C
		*J(p.Add(a, u(l1))) = D
		K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4))) = K
		L = *I(p.Add(a, v(u(l0))+52))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = L
		if d != 0 {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			U = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 272, 8)))
			V = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
			N = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 332, 4)))
			x = N
			E = U + V
		} else {
			x = 0
			E = b
		}
		*J(p.Add(a, v(u(l1))+32)) = E
		*I(p.Add(a, v(u(l1))+44)) = x
		O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4))) = O
	}
	return 0
}
func Fn62169(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, h, w, l, x, y, z, A, C, D, d, E, e, F, n i
	var f, o, G, g, H, J, K, L, q, N, O, P, Q, r, R, S i
	var T, s, V, W i
	var X j
	_, _, _, _ = y, E, H, W
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 17905996
	w = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if w&15 != 0 {
		goto b
	}
	l = 0
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if x == l {
		goto c
	}
b:
	y = Fn9547(m, h, 0)
	a = m.M
c:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918442, 1))) = b(z)
	A = i(*B(p.Add(a, v(u(l0))+v(k[65]))))
	if A != 0 {
		goto d
	}
	Fn62166(m, l0, 2, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 921664, 4)))
	d = *I(p.Add(a, v(u(l0))+v(k[66])))
	E = base.B2i32(d < 0)
	if d < 0 {
		goto e
	}
	e = d
f:
	if e == 0 {
		goto g
	}
	F = *I(p.Add(a, v(u(l0))+v(k[67])))
	if d < 0 {
		goto h
	}
	n = l0 + 921660
i:
	f = n
	o = e * 408
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 11544504
	*I(p.Add(a, v(u(c))+8)) = 25791
	*I(p.Add(a, u(c))) = l0
	G = *I(p.Add(a, v(u(l0))+12))
	g = 0
	H = Fn22968(m, f, G, c, 1, g, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
	Q = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if r == 0 {
		goto l
	}
	R = *I(p.Add(a, u(c)))
	m.T0[r].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto m
	}
l:
	s = o + -408
	if s != 0 {
		f = f + 408
		o = s
		goto j
	}
g:
	V = 1
	*B(p.Add(a, v(u(l0))+v(k[68]))) = b(V)
	W = Fn9550(m, 17905996)
	a = m.M
	m.G0 = c + 16
	return 0
a:
	return 0
e:
	e = D
	goto f
h:
	n = F
	goto i
k:
	K = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if q == 0 {
		goto n
	}
	N = *I(p.Add(a, u(c)))
	m.T0[q].(func(*base.Module, i))(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn62484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, t, w, x, y, z, e, f, c, g, d, h, j, k, l, A i
	var C, D, E, n, o, F, q, r, s, G, H, J, K i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4)))
	if b == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if u(t) < 2 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if w != 0 {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if x&1 != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 704, 4)))
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 1))))
	if z&1 != 0 {
		goto a
	}
	e = b + 1536
	f = 128
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1352, 4)))
	g = f - c
	d = *I(p.Add(a, v(u(b))+692))
	h = f - d
	if u(g|h) < u(f) {
		goto e
	}
	base.MemoryFill(m, e, i(0), i(264))
f:
	k = *I(p.Add(a, v(u(l0))+364))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if l != 0 {
		q = 120
		r = k
		s = l
		goto g
	}
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, l0, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto h
	}
	n = 0
i:
	o = *I(p.Add(a, v(u(l0))+364))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = n
	r = o
	s = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = s + 1
	return q
a:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return J
e:
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, e, b+49, d)
j:
	if 127 < u(d) {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, e+d, i(0), h)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1664, 4))) = d
	j = b + 1668
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, j, b+709, c)
k:
	if 127 < u(c) {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryFill(m, j+c, i(0), g)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1796, 4))) = c
	goto f
b:
	return 0
h:
	n = 120
	goto i
}
func Fn63570(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, f, q, r, d, g, s, c, P, Q, R, S, T, b, h, V i
	var W, X, t, w, Y, Z, x, aa, ab, ac, ad, y, ae, af, ag, z i
	var A, ah, C, j, D, E, ai, F, k, G, H, J, e, aj, K, ak i
	var l, L, al, am, an, ao, ap, aq, N, n, ar, o, as, at i
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691457, 1))))
	if O != 1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(l0))+84)) = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+88)) = q
	if 2 < u(f) {
		goto c
	}
	r = f
	d = q
f:
	switch r + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	n = 1
	*I(p.Add(a, v(u(l0))+88)) = n
	ar = *I(p.Add(a, v(u(l0))+84))
	o = ar + n
	*I(p.Add(a, v(u(l0))+84)) = o
	if u(o) < 3 {
		r = o
		d = n
		goto f
	}
c:
	return 137
d:
	as = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(l0))+92)) = as
	at = *I(p.Add(a, v(u(l0))+88))
	*I(p.Add(a, v(u(l0))+96)) = at + 1
	return 0
h:
	e = d
i:
	if e == 0 {
		goto a
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(aj) < u(e) {
		goto a
	}
	K = 0
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(18701436), 4)))))
	l = ak + e*192 + -192
	if l == K {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 4)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, L, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		goto j
	}
	Fn63567(m, l0, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto d
g:
	if d == 0 {
		goto a
	}
	g = d + -1
k:
	if g == 79 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 11541360, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, s, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto l
	}
	T = m.G0
	b = T - 64
	m.G0 = b
	h = c + 24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if V != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+20)) = h
e:
	x = 128
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 4)))
	*I(p.Add(a, v(u(l0))+24)) = aa
	base.MemoryFill(m, b+8, i(0), i(56))
	Fn61605(m, c+192, b+8)
	a = m.M
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	ac = *I(p.Add(a, v(u(b))+8))
	ad = *I(p.Add(a, v(u(b))+12))
	y = ac - ad
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = ab + y
	ae = *I(p.Add(a, v(u(b))+32))
	af = *I(p.Add(a, v(u(b))+16))
	ag = *I(p.Add(a, v(u(b))+20))
	z = af - ag
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = ae + z
	A = *I(p.Add(a, v(u(b))+36))
	ah = *I(p.Add(a, v(u(b))+44))
	C = A - ah
	if u(A) < u(C) {
		goto o
	}
	j = C
p:
	*I(p.Add(a, v(u(b))+36)) = j
	D = z - j
	*I(p.Add(a, v(u(b))+56)) = D
	E = *I(p.Add(a, v(u(b))+28))
	ai = *I(p.Add(a, v(u(b))+40))
	F = E - ai
	if u(E) < u(F) {
		goto q
	}
	k = F
r:
	*I(p.Add(a, v(u(b))+28)) = k
	G = y - k
	*I(p.Add(a, v(u(b))+48)) = G
	if -1 < G {
		goto s
	}
	*I(p.Add(a, v(u(b))+48)) = 0
s:
	if -1 < D {
		goto t
	}
	*I(p.Add(a, v(u(b))+56)) = 0
t:
	base.MemoryCopy(m, l0+28, b+8, i(56))
	m.G0 = b + 64
	goto d
l:
	H = *I(p.Add(a, v(u(l0))+88))
	J = H + 1
	*I(p.Add(a, v(u(l0))+88)) = J
	if J != 0 {
		g = H
		goto k
	}
	goto a
b:
	return 0
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	X = Fn27273(m)
	a = m.M
	t = *I(p.Add(a, v(u(c))+156))
	if u(X+-1) < u(W) {
		goto u
	}
	w = h
v:
	*I(p.Add(a, v(u(l0))+20)) = w
	if t == 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(c))+164))
	Z = Fn27273(m)
	a = m.M
	if u(Z+-1) < u(Y) {
		x = 136
		goto n
	}
	goto e
u:
	w = t
	goto v
o:
	j = 0
	goto p
q:
	k = 0
	goto r
j:
	aq = *I(p.Add(a, v(u(l0))+88))
	N = aq + 1
	*I(p.Add(a, v(u(l0))+88)) = N
	e = N
	goto i
}
func Fn63846(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, q, d, e, g, r, s, b, t, h, w, x, y, z, A i
	var B, C, D, E, j, F, G, H, J, K, l, L, N, O, P, n i
	var Q, f, R, S, T, V i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, v(u(l0))+24)) = o
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(q) <= u(c) {
		goto b
	}
	d = c
d:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(d)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		goto b
	}
	g = d & 255
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(r) <= u(g) {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	b = s + g*3904
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if t&3 != 2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4284, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, h, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+24))
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 68, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, l0, b, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
e:
	j = *I(p.Add(a, v(u(l0))+v(k[69])))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, j, l0+36)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto f
	}
	K = *I(p.Add(a, v(u(l0))+24))
	l = K + 1
	*I(p.Add(a, v(u(l0))+24)) = l
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 68, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, l0, b, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
c:
	n = 0
	*I(p.Add(a, v(u(l0))+24)) = n
	Q = *I(p.Add(a, v(u(l0))+20))
	f = Q + 1
	*I(p.Add(a, v(u(l0))+20)) = f
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18574848), 4)))))
	if !(u(R) <= u(f)) {
		d = f
		goto d
	}
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	V = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = V + 1
	return 137
f:
	S = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+28)) = S
	T = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+32)) = T + 1
	return 0
a:
	return 0
}
func Fn64004(m *base.Module, l0 int32, l1 int32) int32 {
	var H u
	a := m.M
	var q, e, h, c, K, L, N, O, P, l, Q, R, S, r, T, s i
	var t, w, V, W, x, X, y, z, Y, Z, A, aa, C, f, n, ab i
	var g, ac, D, ad, ae, af, E, o, F, ag, G, d i
	var ah, ai j
	_ = ac
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	e = 134
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(c) < u(h) {
		d = e
		goto a
	}
	K = *I(p.Add(a, k[70]))
	if u(h+K*320) <= u(c) {
		d = e
		goto a
	}
	L = base.I32_rem_u_s(c-h, i(320))
	if c == 0 {
		d = e
		goto a
	}
	if L != 0 {
		d = e
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+80))
	O = Fn61772(m, l0+56, 47, l0+108, l1+32, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = O
	l = c + 24
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if Q != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = l
c:
	z = 128
f:
	ah = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l0))+32)) = ah
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l+z)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = Y
	Z = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+52)) = Z
	A = 1
	aa = i(*B(p.Add(a, v(u(l1))+84)))
	if aa != 0 {
		goto g
	}
	C = 2
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = C
	f = *I(p.Add(a, v(u(l1))+24))
	n = 0
i:
	H++
	if H&8191 == 0 {
		base.SpinRelax()
	}
	ab = 0
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18574988+n, i(0), 4)))))
	if g == ab {
		goto b
	}
	ac = 68
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	if u(f) < u(D) {
		goto b
	}
	if u(ad+ae*3904) <= u(f) {
		goto b
	}
	af = base.I32_rem_u_s(f-D, i(3904))
	if af == 0 {
		o = f
		goto j
	}
b:
	E = n + 4
	if E != 1024 {
		n = E
		goto i
	}
	o = 0
j:
	if o != 0 {
		goto k
	}
	F = 0
l:
	*B(p.Add(a, v(u(l0))+48)) = b(F)
	if q&3 != 2 {
		d = e
		goto a
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	if q == ag {
		goto m
	}
	G = 134
n:
	d = G
a:
	return d
d:
	return 0
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	S = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4)))
	if r != 0 {
		goto o
	}
	s = 0
p:
	t = *I(p.Add(a, v(u(c))+156))
	if u(s+-1) < u(R) {
		goto q
	}
	w = l
r:
	*I(p.Add(a, v(u(l0))+24)) = w
	if t == 0 {
		goto c
	}
	V = *I(p.Add(a, v(u(c))+164))
	W = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	if x != 0 {
		goto s
	}
	y = 0
t:
	if u(y+-1) < u(V) {
		z = 136
		goto f
	}
	goto c
o:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1968, 4)))
	s = T
	goto p
q:
	w = t
	goto r
s:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 1968, 4)))
	y = X
	goto t
g:
	C = A
	goto h
k:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 504, 8)))
	*J(p.Add(a, v(u(l0))+40)) = ai
	F = A
	goto l
m:
	G = 0
	goto n
}
func Fn64312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, k, g, B, C, h, c, d, l, e, D, E, n, f, o i
	var q, r, j, b, F, s, G, t, H, w, x, J, y, K i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	if -1 < A {
		goto d
	}
	k = z
e:
	if u(l1) <= u(k) {
		goto a
	}
	g = Fn52206(m, l1*80, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if g != 0 {
		goto f
	}
	return 1
a:
	return 0
d:
	k = 100
	goto e
f:
	C = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, v(u(l0))+4))
	if h < 0 {
		goto g
	}
	c = h
h:
	if c == 0 {
		y = h
		goto i
	}
	d = 76
	l = c
j:
	e = g + d
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	if E < 0 {
		goto k
	}
	n = l0 + 8
l:
	f = n + d
	o = -76
	base.MemoryCopy(m, e+o, f+o, i(72))
	q = -4
	r = e + q
	j = f + q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b == 0 {
		goto m
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	s = Fn52206(m, b, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = s
	if b == 0 {
		goto c
	}
	base.MemoryCopy(m, s, F, b)
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn9058(m, H)
	a = m.M
	w = 0
	*I(p.Add(a, u(f))) = w
	*I(p.Add(a, u(j))) = w
	x = l + -1
	if x != 0 {
		d = d + 80
		l = x
		goto j
	}
	J = *I(p.Add(a, v(u(l0))+4))
	y = J
i:
	if -1 < y {
		goto n
	}
	K = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, K)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = c
	goto a
b:
	return 0
g:
	c = C
	goto h
k:
	n = D
	goto l
m:
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = t
	goto c
}
func Fn64976(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, z, d, A, l, B, C, e, t, D, f, E, F, G, w i
	var g, H, n, K, o, L, N, q, r, h, O, P, x, Q, R, S i
	var T, U, V, k, y, b, W i
	var X, Y j
	_ = S
	s = m.G0
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	l = *I(p.Add(a, v(u(d))+4))
	if u(A-l) < 16 {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = l + 16
	e = l
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	if e != 0 {
		goto f
	}
	t = 0
	Fn52178(m, 3950, t, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if f == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn52152(m, E)
	a = m.M
	F = *I(p.Add(a, v(u(f))+4))
	Fn9058(m, F)
	a = m.M
	Fn9058(m, f)
	a = m.M
g:
	b = c
a:
	return b
c:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = 0
	*I(p.Add(a, u(r))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = k
	*I(p.Add(a, v(u(l0))+20)) = k
	y = *I(p.Add(a, v(u(l0))+8))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(y))+8)) = Y + 1
	b = k
	goto a
b:
	R = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	if R == 0 {
		goto j
	}
	m.ExcPending = 1
	goto c
d:
	B = Fn52150(m, d, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = B
	goto e
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = e
	w = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	o = (K<<2 + 7) & -8
	if u(H-n) < u(o) {
		goto k
	}
	*I(p.Add(a, v(u(g))+4)) = n + o
	q = n
l:
	r = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = q
	if q != 0 {
		goto i
	}
	h = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto m
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	Fn52152(m, O)
	a = m.M
	P = *I(p.Add(a, v(u(h))+4))
	Fn9058(m, P)
	a = m.M
	Fn9058(m, h)
	a = m.M
m:
	x = 0
	Fn52178(m, 3950, x, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = c
	goto a
k:
	L = Fn52150(m, g, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	q = L
	goto l
j:
	m.G0 = s
	S = Fn9042(m, i(X))
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	Fn52473(m, 40331)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	b = c
	goto a
h:
	return 0
}
func Fn65332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var t, h, b, a, e, c, f, w, I, J, x, y, j, z, K, L i
	var A, C, l, D, E, n, N, o, q, r, s, F, G, H, g i
	_ = N
	t = 0
	h = l3 + l4
	b = l1 + l2
	a = l1
	e = t
	c = l3
	f = t
c:
	if u(a) < u(b) {
		goto d
	}
	if f&255 == 0 {
		goto e
	}
d:
	if u(c) < u(h) {
		goto f
	}
	if e&255 == 0 {
		goto g
	}
f:
	if f&255 == 0 {
		goto h
	}
	x = a
	y = 0
	j = f
i:
	if e&255 == 0 {
		goto j
	}
	A = 0
	C = c
	l = e
k:
	D = 255
	if j&D == l&D {
		a = x
		e = A
		c = C
		f = y
		goto c
	}
	E = 255
	return j&E - l&E
b:
	n = 0
	if a != b {
		goto l
	}
	if c == h {
		g = n
		goto a
	}
l:
	N = base.B2i32(a == b)
	if a == b {
		goto m
	}
	o = a
n:
	if a == b {
		goto o
	}
	q = b
p:
	if u(q) <= u(o) {
		g = n
		goto a
	}
	if a == b {
		goto q
	}
	r = 1
r:
	s = o
s:
	F = i(*B(p.Add(d, base.MemoryEA(m, v(u(s)), 0, 1))))
	if F != 32 {
		goto t
	}
	G = s + 1
	if G == q {
		g = n
		goto a
	}
	s = G
	goto s
e:
	if e&255 == 0 {
		goto b
	}
	return -1
g:
	if f&255 == 0 {
		goto b
	}
	return 1
h:
	w = i(*B(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 1))))
	I = i(*B(p.Add(d, base.MemoryEA(m, v(u(w)), 13440224, 1))))
	J = i(*B(p.Add(d, v(u(w))+v(k[71]))))
	x = a + 1
	y = J
	j = I
	goto i
j:
	z = i(*B(p.Add(d, base.MemoryEA(m, v(u(c)), 0, 1))))
	K = i(*B(p.Add(d, base.MemoryEA(m, v(u(z)), 13440224, 1))))
	L = i(*B(p.Add(d, v(u(z))+v(k[71]))))
	A = L
	C = c + 1
	l = K
	goto k
a:
	return g
m:
	o = c
	goto n
o:
	q = h
	goto p
q:
	r = -1
	goto r
t:
	if u(F) < 32 {
		goto u
	}
	H = r
v:
	g = H
	goto a
u:
	H = 0 - r
	goto v
}
func Fn65554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, c, j, N, s, t, d, e, w, x, O, P, Q, k, y i
	var z, R, S, T, l, A, C, D, E, F, G, n, U, o, q, f i
	var g, V, H, J, K, L, h i
	_ = U
	r = -2
	b = l4 & r
	c = l2 & r
	if u(b) < u(c) {
		goto b
	}
	j = c
c:
	if j == 0 {
		F = l3
		G = l1
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	t = j
	d = l3
	e = l1
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s+w<<2)), 0, 4)))
	if x == 0 {
		goto f
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x+O*12)), 8, 4)))
	k = P
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s+y<<2)), 0, 4)))
	if z == 0 {
		goto h
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z+R*12)), 8, 4)))
	l = S
i:
	if k != l {
		goto j
	}
	A = 2
	C = e + A
	D = d + A
	E = t + -2
	if E != 0 {
		t = E
		d = D
		e = C
		goto e
	}
	F = D
	G = C
d:
	n = 0
	if c == b {
		h = n
		goto a
	}
	U = base.B2i32(u(c) < u(b))
	if u(c) < u(b) {
		goto k
	}
	o = G
l:
	if u(c) < u(b) {
		goto m
	}
	q = l1 + c
n:
	if u(q) <= u(o) {
		h = n
		goto a
	}
	if u(c) < u(b) {
		goto o
	}
	f = 1
p:
	g = o
q:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if V == 0 {
		goto r
	}
	return f
a:
	return h
j:
	if l < k {
		goto s
	}
	L = -1
t:
	h = L
	goto a
b:
	j = b
	goto c
f:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+1)), 0, 1))))
	k = w<<8 | Q
	goto g
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	l = y<<8 | T
	goto i
k:
	o = F
	goto l
m:
	q = l3 + b
	goto n
o:
	f = -1
	goto p
r:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	if H == 32 {
		goto u
	}
	if u(H) < 32 {
		goto v
	}
	J = f
w:
	return J
u:
	K = g + 2
	if u(K) < u(q) {
		g = K
		goto q
	}
	h = n
	goto a
v:
	J = 0 - f
	goto w
s:
	L = 1
	goto t
}
func Fn65640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, z, ay, A, Z, n, B, aa, C, ab, ac, c, ad, D, ae i
	var E, o, af, F, q, ag, G, r, ah, H, j, ai, J, K, e, aj i
	var ak, al, az, am, d, an, L, ao, N, s, ap, O, t, aq, P, w i
	var ar, Q, k, as, R, S, T, aA, x, at, y, l, aB, U, f, aC i
	var V, g, aD, W, h, aE, X, Y, au, av, aw i
	_, _, _, _ = aB, aC, aD, aE
	ax = m.G0
	b = ax - 16
	m.G0 = b
	z = Fn65647(m, 1, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Z & 2147483647
	*I(p.Add(a, v(u(l0))+4)) = n
	B = Z & 1048575
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = B
	if u(n) < 1048576 {
		C = B
		goto f
	}
	aa = B | 1048576
	*I(p.Add(a, v(u(b))+8)) = aa
	C = aa
f:
	ab = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	if ab == 0 {
		goto g
	}
	ac = b + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if c&7 == 0 {
		goto h
	}
	if c&1 == 0 {
		goto i
	}
	e = 0
c:
	aj = i(u(C) >> (uint(e) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aj
	if aj != 0 {
		goto j
	}
	ak = 1
k:
	if e != 0 {
		goto l
	}
	al = 0
m:
	az = *I(p.Add(a, v(u(b))+12))
	x = e
	at = al | az
	y = ak
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = at
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4))) = y
	if u(n) < 1048576 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(u(n)>>20) + x + -1075
	aw = 53 - x
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aw
	m.G0 = b + 16
	return z
e:
	return 0
g:
	am = b + 8
	d = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if d&7 == 0 {
		goto q
	}
	if d&1 == 0 {
		goto r
	}
	T = 0
d:
	aA = *I(p.Add(a, v(u(b))+8))
	x = T + 32
	at = aA
	y = 1
	goto n
s:
	e = 32
	goto c
a:
	*I(p.Add(a, u(ac))) = J
	e = K
	goto c
h:
	ae = c & 65528
	if ae != 0 {
		goto t
	}
	E = 16
u:
	if ae != 0 {
		goto v
	}
	o = i(u(c) >> 16)
w:
	af = o & 255
	if af != 0 {
		goto x
	}
	F = E | 8
y:
	if af != 0 {
		goto z
	}
	q = i(u(o) >> 8)
A:
	ag = q & 15
	if ag != 0 {
		goto B
	}
	G = F | 4
C:
	if ag != 0 {
		goto D
	}
	r = i(u(q) >> 4)
E:
	ah = r & 3
	if ah != 0 {
		goto F
	}
	H = G | 2
G:
	if ah != 0 {
		goto H
	}
	j = i(u(r) >> 2)
I:
	if j&1 != 0 {
		J = j
		K = H
		goto a
	}
	if j == 0 {
		goto s
	}
	ai = 1
	J = i(u(j) >> (uint(ai) % 32))
	K = H + ai
	goto a
i:
	ad = 2
	if c&ad == 0 {
		D = ad
		goto J
	}
	D = 1
J:
	J = i(u(c) >> (uint(D) % 32))
	K = D
	goto a
t:
	E = 0
	goto u
v:
	o = c
	goto w
x:
	F = E
	goto y
z:
	q = o
	goto A
B:
	G = F
	goto C
D:
	r = q
	goto E
F:
	H = G
	goto G
H:
	j = r
	goto I
j:
	ak = 2
	goto k
l:
	al = C << (uint(32-e) % 32)
	goto m
K:
	T = 32
	goto d
b:
	*I(p.Add(a, u(am))) = R
	T = S
	goto d
q:
	ao = d & 65528
	if ao != 0 {
		goto L
	}
	N = 16
M:
	if ao != 0 {
		goto N
	}
	s = i(u(d) >> 16)
O:
	ap = s & 255
	if ap != 0 {
		goto P
	}
	O = N | 8
Q:
	if ap != 0 {
		goto R
	}
	t = i(u(s) >> 8)
S:
	aq = t & 15
	if aq != 0 {
		goto T
	}
	P = O | 4
U:
	if aq != 0 {
		goto V
	}
	w = i(u(t) >> 4)
W:
	ar = w & 3
	if ar != 0 {
		goto X
	}
	Q = P | 2
Y:
	if ar != 0 {
		goto Z
	}
	k = i(u(w) >> 2)
aa:
	if k&1 != 0 {
		R = k
		S = Q
		goto b
	}
	if k == 0 {
		goto K
	}
	as = 1
	R = i(u(k) >> (uint(as) % 32))
	S = Q + as
	goto b
r:
	an = 2
	if d&an == 0 {
		L = an
		goto ab
	}
	L = 1
ab:
	R = i(u(d) >> (uint(L) % 32))
	S = L
	goto b
L:
	N = 0
	goto M
N:
	s = d
	goto O
P:
	O = N
	goto Q
R:
	t = s
	goto S
T:
	P = O
	goto U
V:
	w = t
	goto W
X:
	Q = P
	goto Y
Z:
	k = w
	goto aa
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = x + -1074
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A+y<<2+-4)), 0, 4)))
	aB = base.B2i32(u(l) < 65536)
	if u(l) < 65536 {
		goto ac
	}
	U = 0
ad:
	if u(l) < 65536 {
		goto ae
	}
	f = l
af:
	aC = base.B2i32(u(f) < 16777216)
	if u(f) < 16777216 {
		goto ag
	}
	V = U
ah:
	if u(f) < 16777216 {
		goto ai
	}
	g = f
aj:
	aD = base.B2i32(u(g) < 268435456)
	if u(g) < 268435456 {
		goto ak
	}
	W = V
al:
	if u(g) < 268435456 {
		goto am
	}
	h = g
an:
	aE = base.B2i32(u(h) < 1073741824)
	if u(h) < 1073741824 {
		goto ao
	}
	X = W
ap:
	if u(h) < 1073741824 {
		goto aq
	}
	Y = h
ar:
	if u(Y) < 1073741824 {
		goto as
	}
	au = X + 1
at:
	if Y < 0 {
		goto au
	}
	av = au
av:
	aw = y<<5 - av
	goto p
ac:
	U = 16
	goto ad
ae:
	f = l << 16
	goto af
ag:
	V = U | 8
	goto ah
ai:
	g = f << 8
	goto aj
ak:
	W = V | 4
	goto al
am:
	h = g << 4
	goto an
ao:
	X = W | 2
	goto ap
aq:
	Y = h << 2
	goto ar
as:
	au = 32
	goto at
au:
	av = X
	goto av
}
