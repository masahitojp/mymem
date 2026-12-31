package p251

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p250"
	"sync/atomic"
	p "unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, q, h, j, r, k, d, e, f, s, t, l, w, x, y i
	var z, b, n, A, o, C, D i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto e
	}
	h = g + 216
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if j == 0 {
		goto a
	}
	r = i(*B(p.Add(a, u(l0))))
	if r&64 == 0 {
		goto a
	}
	k = 0
	d = k
	e = k
	f = 4
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(s) <= u(d) {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+24))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t+e)), 0, 4)))
	if l == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+f)), 0, 4)))
	if x != 0 {
		goto c
	}
	y = Fn387(m, l0, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	return 0
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b == 0 {
		goto h
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto i
	}
	Fn197(m, n, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
d:
	*I(p.Add(a, v(u(l0))+56)) = 0
h:
	return 1
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		goto a
	}
	h = c + 1768
	goto f
c:
	d = d + 1
	e = e + 4
	f = f + 20
	goto g
b:
	return 0
i:
	o = *I(p.Add(a, v(u(l0))+12))
	if o == 0 {
		goto j
	}
	Fn199(m, o, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto d
j:
	Fn4796(m, b, 49)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn631(m *base.Module, l0 int32, l1 int32) int32 {
	t := m.M
	var a, d, e, f, g, h, k, l, o, b, q, c, r, s j
	var n i
	a = *J(p.Add(t, base.MemoryEA(m, v(u(l0)), 0, 8)))
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	k = 4278190080
	l = 8
	o = a<<(uint(d)%64) | a&e<<(uint(f)%64) | (a&g<<(uint(h)%64) | a&k<<(uint(l)%64)) | (j(v(a)>>(uint(l)%64))&k | j(v(a)>>(uint(h)%64))&g | (j(v(a)>>(uint(f)%64))&e | j(v(a)>>(uint(d)%64))))
	b = *J(p.Add(t, base.MemoryEA(m, v(u(l1)), 0, 8)))
	q = b<<(uint(d)%64) | b&e<<(uint(f)%64) | (b&g<<(uint(h)%64) | b&k<<(uint(l)%64)) | (j(v(b)>>(uint(l)%64))&k | j(v(b)>>(uint(h)%64))&g | (j(v(b)>>(uint(f)%64))&e | j(v(b)>>(uint(d)%64))))
	c = o - q
	if v(o) <= v(q) {
		goto b
	}
	if c < 0 {
		n = 128
		goto a
	}
b:
	if v(q) <= v(o) {
		goto c
	}
	if 0 < c {
		n = -128
		goto a
	}
c:
	if 128 < c {
		n = 128
		goto a
	}
	r = -128
	if r < c {
		goto d
	}
	s = r
e:
	n = base.I32_wrap_i64(s)
a:
	return n
d:
	s = c
	goto e
}
func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, c, h, j, d, r, k, s, l, t, w, x, e, y, z, A i
	var C, f, D, n, o, E, F, G, H, g, J, b i
	q = m.G0
	c = q - 16
	m.G0 = c
	h = c + 12
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(j) < 2 {
		l = 0
		goto c
	}
	d = *I(p.Add(a, u(l1)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = r << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = k
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	*I(p.Add(a, v(u(l1))+4)) = j + -2
	*I(p.Add(a, u(l1))) = d + 2
	*I(p.Add(a, u(h))) = k | s
	l = 1
c:
	if l == 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(l1))+4))
	if t == 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 522350, 1851, 129944)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 50, 159, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if z == 772 {
		goto f
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522350, 1861, 129944)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 47, 116, f, f)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		b = f
		goto b
	}
a:
	return 0
f:
	n = 1
	if l2 == 2048 {
		b = n
		goto b
	}
	o = 772
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = o
	E = Fn626(m, l0, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		b = n
		goto b
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 522350, 1872, 129944)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, b, o, c, d, q, e, r, s, f, t, g, w i
	var x, h, y, z, A i
	j = Fn619(m, l0+2312)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531317, 722, 376733)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 10, 182, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto c
	}
	d = *I(p.Add(a, u(l1)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = c + -1
	*I(p.Add(a, v(u(l1))+4)) = e
	*I(p.Add(a, u(l1))) = d + 1
	if e == 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531317, 728, 376733)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 122, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
d:
	g = q & 255
	if u(g) < 2 {
		goto e
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531317, 738, 376733)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 47, 122, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
e:
	if g != 1 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2280, 4))) = 0
f:
	z = Fn585(m, l0, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return base.B2i32(z != 0)
}
func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, o, q, r, e, s, b, f, t, g, h, w, x, y, j i
	var k, z, A, l, B, C, D, n i
	if l2 == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c != 0 {
		b = c
		goto b
	}
d:
	d = Fn1070(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 526834, 22, 321700)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 13, 524301, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
b:
	f = 0
	Fn1074(m, b, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = b + 8
	h = Fn1124(m, l0, g, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = h
	if 1 <= h {
		goto e
	}
	j = 32
	k = 112
f:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526834, j, 321700)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, k, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l2 == 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C != 0 {
		n = 0
		goto h
	}
g:
	Fn1071(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
h:
	return n
a:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if x == 0 {
		j = 36
		k = 524301
		goto f
	}
	if l2 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if y != 0 {
		goto c
	}
	*I(p.Add(a, u(l2))) = b
c:
	return b
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, C, D, E, q, f, F, r, G, h, s, c, H, t, I, J i
	var w, K, x, L, N, O, P, d, e, j, k, l, n, Q, y, z i
	var o, R, A, g, S, T, U, V i
	_, _, _ = D, S, U
	b = Fn3503(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn2576(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l1 != 0 {
		h = l1
		goto c
	}
	q = 0
	f = Fn1581(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
	r = 0
	j = b
	k = r
	l = q
	n = r
d:
	Fn3734(m, k, 530052, 229)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = j
	z = l
	o = n
f:
	Fn1538(m, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	A = 1
h:
	if l3&2 != 0 {
		goto i
	}
	g = o
j:
	if g < 1 {
		goto k
	}
	S = Fn2578(m)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return g
	}
a:
	return 0
c:
	s = 0
	c = Fn1536(m, l0, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		d = b
		e = s
		goto b
	}
	t = 0
	I = Fn1540(m, c, h, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < I {
		goto l
	}
	if l3&16 == 0 {
		d = b
		e = t
		goto b
	}
	w = Fn2557(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w < 0 {
		goto m
	}
	x = 8388607
n:
	d = b
	e = base.B2i32(x&w == 114)
b:
	if l1 != 0 {
		y = d
		z = c
		o = e
		goto f
	}
	j = d
	k = h
	l = c
	n = e
	goto d
e:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G != 0 {
		h = f
		goto c
	}
	j = b
	k = f
	l = q
	n = 1
	goto d
l:
	L = Fn1576(m, c, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn3503(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	e = L
	goto b
m:
	x = 2147483647
	goto n
k:
	U = Fn2580(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return g
g:
	A = o
	goto h
i:
	g = A
	goto j
}
func Fn2266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, r, b, j, c, d, s, t, w, x, y, k, z, e, l i
	var f, A, B, C, n, o, D, E, q, F i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if g != 0 {
		goto d
	}
	n = 116
	o = 37
e:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 527405, o, 433021)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 16, n, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
d:
	h = 32
	r = *I(p.Add(a, v(u(l1))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b == 1034 {
		c = h
		goto b
	}
	if b == 1087 {
		c = h
		goto b
	}
	if b == 1035 {
		goto f
	}
	j = 57
g:
	c = j
b:
	d = Fn3750(m, g+9, c, 527405, 41)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	return 0
f:
	j = 56
	goto g
h:
	t = *I(p.Add(a, v(u(l1))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = Fn4136(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 32
	z = *I(p.Add(a, v(u(l1))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if e == 1034 {
		f = k
		goto c
	}
	if e == 1087 {
		f = k
		goto c
	}
	if e == 1035 {
		goto i
	}
	l = 57
j:
	f = l
c:
	A = Fn5646(m, l0, x, -1, 0, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto k
	}
	return 1
a:
	return 0
i:
	l = 56
	goto j
k:
	Fn3734(m, d, 527405, 47)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 524299
	o = 48
	goto e
}
func Fn2900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, q, r, s, t, j, w, e, k, l, f, b, x, y, z i
	var A, g, h, C, D, E, c, F, G, n, H, J, K, L, N, O i
	var P, Q, R i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if o != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+28)) = 1
	d = Fn2876(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+16))
	s = i(*B(p.Add(a, v(u(l1))+24)))
	if base.B2i32(d != r) == s&1 {
		goto c
	}
	t = Fn3953(m, d)
	a = m.M
	j = *I(p.Add(a, u(l1)))
	if j != 0 {
		goto g
	}
	e = -1
h:
	k = 0
	if k < e {
		goto i
	}
	l = k
j:
	f = 0
	b = 0
k:
	if l == b {
		goto c
	}
	x = i(*B(p.Add(a, v(u(l1))+24)))
	if x&1 == 0 {
		goto l
	}
	y = *I(p.Add(a, v(u(l1))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if z == A {
		goto d
	}
b:
	f = f + 4
	b = b + 1
	goto k
f:
	return
c:
	*I(p.Add(a, v(u(l1))+28)) = 0
	goto f
a:
	return
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	e = w
	goto h
i:
	l = e
	goto j
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if n == 0 {
		goto m
	}
	H = *I(p.Add(a, v(u(l1))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = m.T0[n].(func(*base.Module, i, i) i)(m, t, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
m:
	N = *I(p.Add(a, v(u(l1))+16))
	if N == d {
		goto n
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if O == 0 {
		goto b
	}
n:
	P = *I(p.Add(a, v(u(l1))+20))
	Q = Fn2857(m, P, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto c
	}
	goto b
l:
	g = *I(p.Add(a, u(l1)))
	h = 0
	if g == h {
		c = h
		goto e
	}
	if b < 0 {
		c = h
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C <= b {
		c = 0
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+b<<2)), 0, 4)))
	c = E
e:
	F = Fn2880(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn3147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, j, k, t, w, x, g, l, n, y, z, o, q, r, A i
	var B, b, c, d, C, D, s, E, e i
	f = 1
	switch l0 + -1 {
	case 0:
		goto d
	default:
		e = f
	case 3:
		goto e
	case 6, 7:
		goto f
	}
b:
	return e
a:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	Fn2573(m, 529188, d, 320737)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	s = 0
	Fn2574(m, 6, c, s, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	e = b
	goto b
f:
	if l1 != 0 {
		goto g
	}
	b = -2
	c = 147
	d = 337
	goto a
e:
	if l1 == 0 {
		e = f
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x != 1 {
		goto h
	}
	b = -2
	c = 147
	d = 324
	goto a
d:
	if l1 == 0 {
		b = -2
		c = 147
		d = 306
		goto a
	}
	h = -1
	j = 786691
	k = 311
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if t == 0 {
		b = h
		c = j
		d = k
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if w == 0 {
		b = h
		c = j
		d = k
		goto a
	}
	e = f
	goto b
h:
	g = 0
	l = 786691
	n = 329
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if y == g {
		b = g
		c = l
		d = n
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if z == 0 {
		b = g
		c = l
		d = n
		goto a
	}
	e = 1
	goto b
g:
	o = -1
	q = 786691
	r = 342
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if A == 0 {
		b = o
		c = q
		d = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if B != 0 {
		e = f
		goto b
	}
	b = o
	c = q
	d = r
	goto a
c:
	return 0
}
func Fn3179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, e, o, q, r, h, s, t, c, w, x, y, d, z, A, j i
	var C, f, D, E, F, G, g, H, J, K, k, L, N, b, O, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	e = Fn3130(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l2))+24)) = 0
	if e != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 529188, 1674, 502471)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 224, h, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	c = Fn1416(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		l = 0
		goto d
	}
	x = *I(p.Add(a, v(u(e))+16))
	y = *I(p.Add(a, v(u(e))+12))
	d = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A != 2 {
		b = d
		goto b
	}
	j = Fn1423(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = Fn1423(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		b = d
		goto b
	}
	E = Fn2068(m, y, x, j, f, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = d
		goto b
	}
	G = *I(p.Add(a, v(u(l2))+32))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if H != 113 {
		b = d
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if J == 120 {
		k = j
		goto e
	}
	K = i(*B(p.Add(a, v(u(g))+1)))
	if K != 121 {
		b = d
		goto b
	}
	k = f
e:
	*I(p.Add(a, v(u(l2))+24)) = k
	L = Fn3145(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = L
b:
	Fn1420(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = b
d:
	return l
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, o, q, r, f, s, t, w, e, x, y i
	var z, g, A, C, D, E, F, G, H, J, h, K, d i
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 13, 1))))
	if k != 1 {
		goto c
	}
	l = Fn3342(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 16
	return d
c:
	if l1 != 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o
	d = 1
	goto b
a:
	return 0
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if q != r {
		d = 0
		goto b
	}
	f = 0
	s = Fn3342(m, l0, f, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = f
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = Fn3730(m, w, 527170, 230)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		d = f
		goto b
	}
	y = Fn3342(m, l0, e, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+12))
	if y != 0 {
		goto e
	}
	h = 0
f:
	Fn3736(m, e, g, 527170, 242)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = h
	goto b
e:
	A = *I(p.Add(a, u(l2)))
	C = *I(p.Add(a, v(u(c))+20))
	D = *I(p.Add(a, v(u(c))+24))
	E = *I(p.Add(a, v(u(c))+16))
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn3327(m, l1, A, e, g, C, D, E, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = base.B2i32(H != 0)
	goto f
}
func Fn3628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, C, d, s, t, g, h, j, k, f, l, c, n, e, w, D i
	var x, o, q, E, F, G, y, H, J, K, r, z i
	A = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))) = b(A)
	s = 134217728
	if u(l3) < u(s) {
		t = l3
	} else {
		t = s
	}
	h = l1
	k = l2
	l = l3
	n = t
	g = h
	j = k
	f = l
	c = n
	for {
		if f == 0 {
			break
		}
		if u(f) < u(c) {
			break
		}
		e = 0
		for {
			if c<<3 == e {
				break
			}
			w = i(u(e) >> 3)
			D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+w)), 0, 1))))
			x = 7
			o = e & x
			q = 1
			E = (0 - i(u(D)>>(uint(o^x)%32))&q) & 128
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(E)
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
			G = *I(p.Add(a, v(u(l0))+8))
			Fn3615(m, d+15, d+14, q, q, F, l0+32, G)
			a = m.M
			y = g + w
			H = i(*B(p.Add(a, v(u(d))+14)))
			J = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
			K = i(u(H&128)>>(uint(o)%32)) | i(-129)>>(uint(o)%32)&J
			*B(p.Add(a, u(y))) = b(K)
			e = e + 1
			continue
			break
		}
		r = f - c
		if u(r) < u(c) {
			z = r
		} else {
			z = c
		}
		h = g + c
		k = j + c
		l = r
		n = z
		g = h
		j = k
		f = l
		c = n
		continue
		break
	}
	m.G0 = d + 16
	return 1
}
func Fn4233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, k, b, l, n, o, q, r, s, g, c, e, t, w, x, f i
	var y, z, A, B, C, D, h, E, F, j i
	_ = A
	d = 0
	k = m.G0
	b = k - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	if l1 == d {
		j = d
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l != 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if n == 0 {
		c = l1
		goto b
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if o == 0 {
		c = l1
		goto b
	}
	q = Fn3223(m, b+12, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+12))
	if q != 0 {
		goto e
	}
	g = l1
f:
	c = g
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if e == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	if t != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 520522, 358, 313522)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 9, 110, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = f
i:
	E = *I(p.Add(a, v(u(b))+12))
	Fn3229(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = h
c:
	m.G0 = b + 96
	return j
a:
	return 0
e:
	g = s
	goto f
h:
	z = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(b))) = z
	A = Fn1308(m, b+16, 80, 757052, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn4205(m, 1227, b+16, l0, c, l2, l3, l4, l5, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto i
}
func Fn5072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, c, e, aj, r, f, y, k, ak, al, z, am, A, an, ao, C i
	var D, E, F, ap, aq, s, ar, g, G, l, as, at, H, au, J, av i
	var aw, K, L, N, O, ax, h, P, n, ay, az, Q, aA, R, aB, aC i
	var S, T, U, V, aD, aE, aF, j, W, o, aG, aH, X, aI, Y, aJ i
	var aK, Z, aa, ab, ac, t, w, x, ad, ae, af, ag, ah, q, d i
	ai = m.G0
	c = ai - 32
	m.G0 = c
	e = -1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch aj {
	case 0:
		goto i
	case 1:
		goto j
	default:
		d = e
	}
a:
	m.G0 = c + 32
	return d
b:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch ax {
	case 0:
		goto k
	case 1:
		goto l
	default:
		d = e
		goto a
	}
j:
	s = c + 16
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	G = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(l2) < u(l) {
		N = G
		goto m
	}
	if l == 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	base.MemoryCopy(m, s, as, l)
n:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	H = at & 7
	if H == 0 {
		goto c
	}
	au = *I(p.Add(a, u(g)))
	J = s + au + -1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	aw = av & (i(-256) >> (uint(8-H) % 32))
	*B(p.Add(a, u(J))) = b(aw)
c:
	K = *I(p.Add(a, u(g)))
	L = l2 - K
	if L == 0 {
		goto o
	}
	base.MemoryFill(m, s+K, G, L)
o:
	N = 1
m:
	if N == 0 {
		d = e
		goto a
	}
	O = l2 << 3
	goto b
i:
	r = c + 16
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(l2) < u(k) {
		E = y
		goto p
	}
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto q
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	base.MemoryCopy(m, r, ak, k)
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	z = al & 7
	if z == 0 {
		goto d
	}
	am = *I(p.Add(a, u(f)))
	A = r + am + -1
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ao = an & (i(-256) >> (uint(8-z) % 32))
	*B(p.Add(a, u(A))) = b(ao)
d:
	C = *I(p.Add(a, u(f)))
	D = l2 - C
	if D == 0 {
		goto r
	}
	base.MemoryFill(m, r+C, y, D)
r:
	E = 1
p:
	if E == 0 {
		d = e
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	O = ap<<3 - aq&7
	goto b
e:
	t = 0
	if l2 == t {
		q = t
		goto f
	}
	w = c + 16
	x = c
	ad = l2
s:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ae != af {
		goto t
	}
	ag = 1
	ah = ad + -1
	if ah != 0 {
		w = w + ag
		x = x + ag
		ad = ah
		goto s
	}
	q = t
f:
	if q != 0 {
		d = q
		goto a
	}
	d = O - ac
	goto a
l:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	W = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if u(l2) < u(o) {
		ab = W
		goto u
	}
	if o == 0 {
		goto g
	}
	if o == 0 {
		goto v
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	base.MemoryCopy(m, c, aG, o)
v:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	X = aH & 7
	if X == 0 {
		goto g
	}
	aI = *I(p.Add(a, u(j)))
	Y = c + aI + -1
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aK = aJ & (i(-256) >> (uint(8-X) % 32))
	*B(p.Add(a, u(Y))) = b(aK)
g:
	Z = *I(p.Add(a, u(j)))
	aa = l2 - Z
	if aa == 0 {
		goto w
	}
	base.MemoryFill(m, c+Z, W, aa)
w:
	ab = 1
u:
	if ab == 0 {
		d = e
		goto a
	}
	ac = l2 << 3
	goto e
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if u(l2) < u(n) {
		U = P
		goto x
	}
	if n == 0 {
		goto h
	}
	if n == 0 {
		goto y
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	base.MemoryCopy(m, c, ay, n)
y:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	Q = az & 7
	if Q == 0 {
		goto h
	}
	aA = *I(p.Add(a, u(h)))
	R = c + aA + -1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	aC = aB & (i(-256) >> (uint(8-Q) % 32))
	*B(p.Add(a, u(R))) = b(aC)
h:
	S = *I(p.Add(a, u(h)))
	T = l2 - S
	if T == 0 {
		goto z
	}
	base.MemoryFill(m, c+S, P, T)
z:
	U = 1
x:
	if U == 0 {
		d = e
		goto a
	}
	V = *I(p.Add(a, v(u(l1))+4))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	ac = aD<<3 - aE&7
	goto e
t:
	q = ae - af
	goto f
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, t, l, e, w, x, y, d, z, A, n, B, o, q, C i
	var f, D, E, r, s, F, g, h, G, H, j, J, c i
	if l0 != 0 {
		goto g
	}
	g = 193
	h = 786690
d:
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 524585, g, 68635)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 11, h, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = j
b:
	return c
g:
	k = 0
	if l1 == k {
		c = k
		goto b
	}
	if l2&4 == 0 {
		goto e
	}
	b = 0
h:
	if l0 != 0 {
		goto i
	}
	l = -1
j:
	if l <= b {
		goto e
	}
	e = 0
	if l0 == e {
		d = e
		goto c
	}
	if b < 0 {
		d = e
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w <= b {
		d = 0
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	d = y
c:
	z = Fn5344(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		b = b + 1
		goto h
	}
	c = 1
	goto b
e:
	if l2&8 == 0 {
		goto f
	}
	n = Fn5470(m, l1, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	return base.B2i32(0 < n)
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = t
	goto j
a:
	return 0
f:
	o = l2 & 1
	if o == 0 {
		goto k
	}
	q = 0
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(112), 4))), base.Ui32(i(1))))
	if base.B2i32(q < C) == 0 {
		c = q
		goto b
	}
k:
	f = 1
	D = Fn4785(m, l0, l1, i(u(l2)>>(uint(f)%32))&f+-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = f
		goto b
	}
	r = 524303
	s = 222
	if o == 0 {
		g = s
		h = r
		goto d
	}
	Fn5659(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = s
	h = r
	goto d
}
func Fn5722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, r, s, b, d, t, w, e, f, x, y, z, g, A, B, j i
	var C, k, l, n, h, D, E, F, G, o, q i
	if l2 != 0 {
		b = l2
		goto b
	}
	c = Fn3819(m, l1, 520139)
	a = m.M
	if c != 0 {
		goto f
	}
	b = 0
b:
	d = Fn3819(m, l1, 155499)
	a = m.M
	if d != 0 {
		goto g
	}
	e = 0
h:
	if b == 0 {
		goto i
	}
	f = Fn3080(m, l5, b, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3067(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	if f == g {
		j = g
		goto j
	}
	A = Fn3066(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
j:
	*I(p.Add(a, u(l0))) = j
	Fn3085(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	if k == 0 {
		q = g
		goto c
	}
	n = k
k:
	h = 0
	D = Fn5721(m, n, l1, l3, l4, h, e, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	F = *I(p.Add(a, u(l0)))
	Fn3067(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, u(l0))) = o
	return o
e:
	return 0
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if r != 4 {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	b = s
	goto b
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != 4 {
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = w
	goto h
c:
	return q
d:
	q = 1
	goto c
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == 0 {
		goto d
	}
	n = l
	goto k
a:
	return 0
}
func Fn5863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, h, j, k, e, l, n, f, o, q, r, s, t, w, g, x i
	var y, z, A, C, D, E, c i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 788, 8))) = 0
	h = i(*B(p.Add(a, v(u(l0))+80)))
	j = h&253 | l6<<1
	*B(p.Add(a, v(u(l0))+80)) = b(j)
	if l3 == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+64))
	if l4 == k {
		goto e
	}
	e = -16
	if u(e) < u(l4+e) {
		goto f
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531769, 119, 86055)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 109, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
b:
	return c
d:
	if l1 == 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l0))+60))
	if l2 == s {
		goto g
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531769, 130, 86055)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 105, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
e:
	q = Fn6056(m, l0, l3, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+776)) = 1
	goto d
f:
	*I(p.Add(a, v(u(l0))+64)) = l4
	goto e
a:
	return 0
c:
	D = Fn5876(m, l0, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
g:
	y = *I(p.Add(a, v(u(l0))+112))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, h, j, k, b, l, n, o, q, r, s, c, t, w i
	var x, y, z, d, A i
	if l4 != 0 {
		goto b
	}
	e = Fn5869(m, l0, l1, l2, l4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	if l1 != 0 {
		goto c
	}
	g = Fn5865(m, l0, 0, l2, l3, l4, l5)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
c:
	if u(l5) <= u(l3) {
		goto d
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 531769, 521, 232667)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 106, b, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 1))))
	if n&1 == 0 {
		goto e
	}
	o = Fn5866(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531769, 534, 232667)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 102, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
f:
	w = Fn5867(m, l0, l4, l1, l5)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 531769, 539, 232667)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 102, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l5
	return 1
}
func Fn6358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, q, h, j, k, l, c, r, s, t, w, x, y, e i
	var f, z, n, A, B, C, d i
	o = m.G0
	b = o - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		goto e
	}
	h = 0
f:
	j = Fn3819(m, l1, 232944)
	a = m.M
	k = Fn3819(m, l1, 155499)
	a = m.M
	l = Fn3819(m, l1, 119242)
	a = m.M
	if j == 0 {
		goto c
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	r = Fn3876(m, j, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		d = c
		goto b
	}
	if k == 0 {
		goto g
	}
	t = Fn3876(m, k, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn2711(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(l0))+12)) = e
	f = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+8)) = base.B2i32(f != e)
	if f == e {
		goto c
	}
	z = *I(p.Add(a, v(u(b))+8))
	n = Fn2718(m, h, f, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = n
	if n == 0 {
		d = c
		goto b
	}
c:
	if l == 0 {
		goto d
	}
	B = Fn3822(m, l, l0+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	d = 0
b:
	m.G0 = b + 16
	return d
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = q
	goto f
a:
	return 0
d:
	d = 1
	goto b
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, d, H, J, e, f, K, L, t, N, w, j, k, l, n i
	var O, P, x, y, z, A, g, h, Q, R, C, S, o, q, r, s i
	var T, U, D, b, c, E i
	if l2&4 == 0 {
		d = 1
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	d = base.B2i32(F == G)
f:
	if l2&3 == 0 {
		E = d
		goto d
	}
	if l2&2 == 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if H&1 == 0 {
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if J&1 == 0 {
		goto b
	}
	e = 0
	f = 1
	if d == e {
		b = e
		c = f
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if K != L {
		b = e
		c = f
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+72))
	N = *I(p.Add(a, v(u(l1))+72))
	if t != N {
		b = e
		c = f
		goto a
	}
	w = 9
	j = l0 + w
	k = l1 + w
	l = t
	n = 0
g:
	if l == 0 {
		goto h
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	x = 1
	j = j + x
	k = k + x
	l = l + -1
	n = O ^ P | n
	goto g
d:
	return E
a:
	E = c & b
	goto d
b:
	y = 0
	if l2&1 == y {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if z == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	if A == 0 {
		goto c
	}
	g = 0
	h = 1
	if d == g {
		b = g
		c = h
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	if Q != R {
		b = g
		c = h
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+72))
	S = *I(p.Add(a, v(u(l1))+72))
	if C != S {
		b = g
		c = h
		goto a
	}
	o = z
	q = A
	r = C
	s = 0
i:
	if r == 0 {
		goto e
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	D = 1
	o = o + D
	q = q + D
	r = r + -1
	s = T ^ U | s
	goto i
h:
	b = base.B2i32(n&255 == 0)
	c = f
	goto a
c:
	b = d
	c = y
	goto a
e:
	b = base.B2i32(s&255 == 0)
	c = h
	goto a
	goto e
}
func Fn8829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, t, w, x, y, g, d, j, k, l, e, f, z i
	var A, n, o, B, C, c, D, E, F, G, J, K, L, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if t&192 == 64 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+2) <= u(j) {
		n = g
		o = d
		goto c
	}
	k = j << 1
	l = d + 994
	if u(l) < u(k) {
		goto d
	}
	e = l
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l1))+4))
	n = f
	o = A
c:
	B = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 2))) = h(B)
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = C + 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if G&192 == 64 {
		goto g
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = k
	goto e
}
func Fn8854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, w, x, y, z, A, C, h, e, j, k, l, n, f, g i
	var D, o, q, r, s, E, d, F, G, J, K, L, N, O, P i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if y&192 == 64 {
		goto b
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = e + 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(j) <= u(k) {
		q = h
		r = e
		s = j
		goto c
	}
	l = k << 1
	n = e + 993
	if u(n) < u(l) {
		goto d
	}
	f = n
e:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(l1))+4))
	q = g
	r = o
	s = o + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = s
	E = 64
	*B(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))) = b(E)
	d = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	m.T0[G].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if K&192 == 64 {
		goto g
	}
	L = *I(p.Add(a, u(d)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = l
	goto e
}
func Fn8860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, t, w, x, y, g, d, j, k, l, e, f, z i
	var A, n, o, B, C, c, D, E, F, G, J, K, L, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if t&192 == 64 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+2) <= u(j) {
		n = g
		o = d
		goto c
	}
	k = j << 1
	l = d + 994
	if u(l) < u(k) {
		goto d
	}
	e = l
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l1))+4))
	n = f
	o = A
c:
	B = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 2))) = h(B)
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = C + 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if G&192 == 64 {
		goto g
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = k
	goto e
}
func Fn8863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, t, w, x, y, g, d, j, k, l, e, f, z i
	var A, n, o, B, C, c, D, E, F, G, J, K, L, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if t&192 == 64 {
		goto b
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+2) <= u(j) {
		n = g
		o = d
		goto c
	}
	k = j << 1
	l = d + 994
	if u(l) < u(k) {
		goto d
	}
	e = l
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l1))+4))
	n = f
	o = A
c:
	B = 14906
	*H(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 2))) = h(B)
	C = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = C + 2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if G&192 == 64 {
		goto g
	}
	J = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	return
a:
	return
f:
	Fn9185(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = k
	goto e
}
func Fn9060(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var c j
	var d, e, a, b, g, h i
	if l0 != 0 {
		c = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		d = base.I32_wrap_i64(c)
		if u(l1|l0) < 65536 {
			a = d
		} else {
			if base.I32_wrap_i64(j(v(c)>>32)) != 0 {
				e = -1
			} else {
				e = d
			}
			a = e
		}
	} else {
		a = 0
	}
	b = Fn9056(m, a)
	f = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if b == 0 {
	} else {
		h = i(*B(p.Add(f, base.MemoryEA32(m, u(b+-4), 0, 1))))
		if h&3 == 0 {
		} else {
			if a == 0 {
			} else {
				base.MemoryFill(m, b, i(0), a)
			}
		}
	}
	return b
}
func Fn9818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, q, e, r, s, t, w, x, y, z, c, A, f, C, D i
	var E, F, g, h, G, H, J, K, L, N, j, O, k, P, Q, R i
	var l, d i
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(n)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 280, 4)))
	e = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 116, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto b
	}
	y = *I(p.Add(a, u(l2)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 280, 4)))
	c = m.T0[z].(func(*base.Module, i) i)(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 236, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	g = i(*B(p.Add(a, v(u(c))+98)))
	if 18 < u(g) {
		goto c
	}
	if i(1)<<(uint(g)%32)&414848 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
c:
	L = Fn9819(m, l1, c, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = 1
		goto d
	}
	j = 1
	O = i(*B(p.Add(a, u(l4))))
	if O != j {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	P = Fn9820(m, l0+168, l0, k, k+4, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = j
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 88, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4))) = l
b:
	d = 0
d:
	return d
a:
	return 0
}
func Fn9933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, e, x, y, z, A, C, f, g i
	var D, E, F, G, h, H, J, j, K, c, L, N, d, O, P, Q i
	var R, k i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	switch l + -7 {
	case 0, 5:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 156, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+116))
	if z != 0 {
		goto f
	}
	f = 8
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C+f)), 0, 4)))
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G != 3 {
		goto h
	}
	h = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		k = 0
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+44))
	J = i(*B(p.Add(a, v(u(l0))+40)))
	if J != 1 {
		goto i
	}
	j = 0
	*I(p.Add(a, v(u(l0))+36)) = j
	*B(p.Add(a, v(u(l0))+40)) = b(j)
	K = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, K)
	a = m.M
i:
	c = 0
	*B(p.Add(a, v(u(l0))+40)) = b(c)
	*I(p.Add(a, v(u(l0))+36)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = H
	return l0 + 24
e:
	s = Fn12999(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
d:
	q = Fn12998(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
c:
	n = Fn12997(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
f:
	f = 4
	goto g
b:
	return k
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 144, 4)))
	d = m.T0[N].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		P = 0
		*B(p.Add(a, v(u(l0))+106)) = b(P)
		Q = *I(p.Add(a, v(u(l0))+44))
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = Q
		return d
	}
	R = 1
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	k = 0
	goto b
}
func Fn10140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, k, l, f, b, c, t, w, x, y, z, A, C, D, n i
	var o, E, F, q, G, H, J, K, d, r, s, g i
	var L j
	e = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if k == e {
		g = e
		goto c
	}
	l = l0 + 164
	f = h
	b = k
	c = l
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	L = m.T0[w].(func(*base.Module, i) j)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if L == 0 {
		goto e
	}
	d = f
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s != 0 {
		f = r
		b = s
		c = d
		goto d
	}
	g = e
c:
	return g
e:
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 612, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		d = f
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	n = D + -1
	*I(p.Add(a, v(u(l0))+172)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if n == 0 {
		q = l
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+168))
	if F != o {
		goto g
	}
	q = c
f:
	*I(p.Add(a, v(u(l0))+168)) = q
g:
	*I(p.Add(a, u(c))) = E
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	if G != 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(l0))+176))
	if H != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+176)) = b
h:
	d = c
	goto b
a:
	return 0
i:
	J = Fn10135(m, l0, l1, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = c
		goto b
	}
	g = 1
	goto c
}
func Fn10172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, q, e, b, f, r, s, t, w, x, g, y i
	var z, A, C, D, E, F, G, H, K, L, N, O, P, Q, R, S i
	var T, U, V, W, X, h, Y, c i
	var Z j
	_, _, _ = t, F, S
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 116, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 2 {
		c = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if q == 0 {
		c = d
		goto b
	}
	e = 0
	b = e
	f = e
e:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 668, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 1 {
		goto c
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 668, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H+b)), 0, 4)))
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	O = Fn13481(m, K, Z, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 668, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(U+b)), 0, 4))) = O
	V = *I(p.Add(a, v(u(l1))+12))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if W != 0 {
		goto c
	}
	X = i(*B(p.Add(a, v(u(l1))+8)))
	if X&1 != 0 {
		goto c
	}
	return 1
b:
	return c
a:
	return 0
d:
	c = 0
	goto b
c:
	h = f + 1
	Y = *I(p.Add(a, v(u(l0))+128))
	if u(h) < u(Y) {
		b = b + 4
		f = h
		goto e
	}
	goto d
	goto d
}
func Fn10826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, f, s, t, w, x, y, g, h, d, k, l, e, z i
	var A, C i
	var n, D, o j
	q = m.G0
	c = q - 16
	m.G0 = c
	r = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6328, 1))) = b(s)
	t = *I(p.Add(a, v(u(f))+1764))
	w = Fn27291(m, l1, t, c, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto d
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = n
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = y
c:
	if d&16 == 0 {
		goto e
	}
	e = 1
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 420, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.G0 = c + 16
	return e
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if D < 2147483648 {
		d = g
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = o
	h = g | 2
	*I(p.Add(a, u(l2))) = h
	*J(p.Add(a, u(c))) = o
	d = h
	goto c
b:
	return 0
e:
	k = 2
	if d&k != 0 {
		e = 3
		goto a
	}
	if d&1 != 0 {
		e = k
		goto a
	}
	if d&40 != 0 {
		goto f
	}
	l = 0
g:
	e = l
	goto a
f:
	l = 7
	goto g
}
func Fn10871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, g, q, h, r, s, t, d, w, e, x, y, j i
	var k, z, A, C, D, E, F, G, f i
	l = m.G0
	c = l - 48
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if n != 3 {
		d = l1
		goto b
	}
	base.MemoryCopy(m, c+8, l1, i(40))
	o = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6328, 1))) = b(q)
	h = c + 8
	r = *I(p.Add(a, v(u(g))+1764))
	s = Fn28349(m, r, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	if s == 0 {
		d = h
		goto b
	}
	f = 7
c:
	m.G0 = c + 48
	return f
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	j = x<<5 + y
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(j)
	k = j + w<<9
	z = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(z)
	A = i(u(k) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(A)
	C = *I(p.Add(a, v(u(l1))+12))
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+16))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+20))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l1))+24))
	if F != 0 {
		goto a
	}
	f = 0
	goto c
d:
	return 0
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = G | 16
	f = 1
	goto c
}
func Fn10936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, w, c, h, x, y, z, A, e, f, d, l, g, C, n, D i
	var o, q, E, F, G, H, J, r, K, L, s, N i
	var O j
	_ = x
	t = 0
	w = m.G0
	c = w - 400
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(t)
	h = 342
	*I(p.Add(a, v(u(c))+40)) = h
	*I(p.Add(a, v(u(c))+36)) = l3
	*I(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+28)) = c + 48
	x = Fn28756(m, c+28, l1, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	e = 1292
	f = 0
	d = -40
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	if e < g {
		goto b
	}
	if l+g <= e {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	n = 2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+(e-g)<<(uint(n)%32)+f<<(uint(n)%32))), 0, 4)))
	q = D
e:
	E = Fn9694(m, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = 842672
	*I(p.Add(a, v(u(c))+4)) = E
	*I(p.Add(a, u(c))) = l4
	Fn25222(m, l0, 1, 1292, q, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(c))+44)))
	if L != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(c))+40)) = s
	*B(p.Add(a, v(u(c))+44)) = b(s)
	N = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, N)
	a = m.M
f:
	m.G0 = c + 400
	return
a:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if J != 1 {
		goto g
	}
	r = 0
	*I(p.Add(a, v(u(c))+40)) = r
	*B(p.Add(a, v(u(c))+44)) = b(r)
	K = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, K)
	a = m.M
g:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	return
c:
	q = 433701
	goto e
b:
	o = d + 4
	if o != 0 {
		f = l + f
		d = o
		goto d
	}
	goto c
	goto c
}
func Fn11130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, d, n, o, c, e, q i
	var f, g j
	k = Fn16373(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = d
	*J(p.Add(a, v(u(l0))+4)) = 4294967296
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))))
	o = *I(p.Add(a, v(u(l1))+4))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = o
	base.MemoryFill(m, l0+56, i(0), i(40))
	c = 0
	g = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = g
	*J(p.Add(a, v(u(l0))+112)) = g
	*H(p.Add(a, v(u(l0))+108)) = h(c)
	*B(p.Add(a, v(u(l0))+107)) = b(n)
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	*I(p.Add(a, v(u(l0))+96)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	e = 1
	*B(p.Add(a, v(u(l0))+136)) = b(e)
	*J(p.Add(a, v(u(l0))+128)) = 0
	*I(p.Add(a, v(u(l0))+100)) = e
	*H(p.Add(a, v(u(l0))+104)) = h(c)
	*I(p.Add(a, v(u(l0))+48)) = c
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4))) = l1
	*I(p.Add(a, u(l0))) = 9770604
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 82, 1))))
	if q != e {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 33
	}
	return l0
}
func Fn12229(m *base.Module, l0 int32) int64 {
	a := m.M
	var at, bO, c, bP, bQ, n, bR, bS, bT, O, d, au, bU, av, aw, t i
	var P, l, f, bV, ax, bW, ay, q, e, az, z, bX, g, aA, Q, h i
	var aB, aC, R, aD, S, aE, T, bY, bZ, aF, aG, aH, aI, aJ, b0, r i
	var aK, o, aL, U, aM, V, b1, aN, aO, aP, b2, aQ, A, aR, b3, W i
	var X, b4, s, aS, Y, aT, aU, aV, aW, aX, aY, aZ, Z, w, E, b5 i
	var a0, a1, a2, b6, aa, a3, a4, a5, a6, C, b7, ab, F, ac, a7, ad i
	var ae, b8, af, a8, a9, ba, bb, bc, bd, be, D, x, bf, bg, b9, ca i
	var bh, bi, G, H, bj, cb, bk, bl, ag, bm, bn, bo, bp, bq, br, ah i
	var bs, cc, bt, ai, bu, y, bv, bw, bx, aj, by, ak, bz, al, cd, ce i
	var am, an, bA, bB, ao, bC, cf, bD, ap, bE, bF, cg, ch i
	var K, bG, ci, aq, bH, ar, as, bI, bJ, L, bK, bL, N, bM, cj, bN j
	_, _, _, _ = bX, b5, b6, cg
	at = 0
	bO = m.G0
	c = bO - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = at
	*I(p.Add(a, v(u(c))+24)) = 9
	*B(p.Add(a, v(u(c))+28)) = b(at)
	*J(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 152, 4)))
	n = m.T0[bQ].(func(*base.Module, i, i) i)(m, l0, c+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto l
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bS != 0 {
		bN = 0
		goto t
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = O
	d = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(O)
	*J(p.Add(a, v(u(c))+72)) = 1
	au = base.I32_div_s(i(1), i(9))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	av = 8
	aw = 9
	t = base.I32_div_s(bU+av, aw)
	P = *I(p.Add(a, u(n)))
	l = base.I32_div_s(P+av, aw)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch i(2) {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	az = f - l
	z = l + au
	bX = base.B2i32(f < z)
	if f < z {
		goto y
	}
	g = O
z:
	if -1 < g+P {
		goto A
	}
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aA
	*B(p.Add(a, v(u(d))+12)) = b(aA)
	*J(p.Add(a, u(d))) = 1
e:
	if bT != 1 {
		goto B
	}
	H = c + 72
	bj = c + 8
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if cb != 0 {
		ar = 0
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bl = *I(p.Add(a, u(H)))
	if 1 <= bl {
		goto C
	}
	bp = bk
	bH = 0
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = bH
	bq = 0
	br = *I(p.Add(a, v(u(H))+4))
	if br < 1 {
		ai = bq
		goto g
	}
	ah = bp
	bs = br + 9
E:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if cc == 0 {
		goto F
	}
	bu = 1
G:
	bF = bu
H:
	cg = Fn28811(m, n, 30, bF)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto l
	}
	cj = *J(p.Add(a, v(u(c))+8))
	bN = cj
t:
	m.G0 = c + 128
	return bN
l:
	return 0
u:
	q = 10
	goto b
x:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bW != 0 {
		goto I
	}
	ay = 10
J:
	q = ay
	goto b
w:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bV != 0 {
		goto K
	}
	ax = 0
L:
	q = ax
	goto b
v:
	q = 5
	goto b
K:
	ax = 10
	goto L
I:
	ay = 0
	goto J
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if f < z {
		goto M
	}
	h = au
N:
	if d == n {
		aG = Q
		goto O
	}
	if h < t {
		goto P
	}
	aB = h
Q:
	aC = 2
	R = aB<<(uint(aC)%32) + l<<(uint(aC)%32)
	if R < 1 {
		goto R
	}
	aD = R + Q
	S = R + e + -4
S:
	aE = -4
	T = aD + aE
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bY
	if u(Q) < u(T) {
		aD = T
		S = S + aE
		goto S
	}
R:
	bZ = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(bZ)
	if f < l {
		goto T
	}
	aF = l
U:
	*I(p.Add(a, u(d))) = aF * 9
	aG = e
O:
	if h <= t {
		goto V
	}
	if f < z {
		goto W
	}
	aH = z
X:
	aI = (aH - (l + t)) << 2
	if aI == 0 {
		G = g
		goto h
	}
	aJ = 2
	base.MemoryFill(m, e+l<<(uint(aJ)%32)+t<<(uint(aJ)%32), i(0), aI)
	G = g
h:
	*I(p.Add(a, v(u(d))+4)) = G
	goto e
y:
	g = az * 9
	goto z
M:
	h = az
	goto N
P:
	aB = t
	goto Q
T:
	aF = f
	goto U
V:
	b0 = *I(p.Add(a, v(u(n))+4))
	if b0 <= g {
		G = g
		goto h
	}
	r = h + l
	aK = r<<2 + -4
	o = e + aK
	aL = h * 9
	if g != aL {
		goto Y
	}
	U = aG + aK
	if q == 5 {
		goto Z
	}
	if q != 0 {
		goto c
	}
	aM = t - h
	if aM < 1 {
		goto c
	}
	V = U + aM<<2
aa:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if b1 != 0 {
		goto i
	}
	aN = V + -4
	if u(aN) <= u(U) {
		goto c
	}
	V = aN
	goto aa
W:
	aH = f
	goto X
d:
	if t <= h {
		goto j
	}
	if u(P+16) < 17 {
		goto ab
	}
	aS = r
ac:
	if g != 0 {
		goto ad
	}
	Y = aS
ae:
	if f <= Y {
		goto j
	}
	aT = 2
	aU = Y << (uint(aT) % 32)
	aV = e + aU
	aW = aV + 4
	aX = f<<(uint(aT)%32) + e
	if u(aX) < u(aW) {
		goto af
	}
	aY = aX
ag:
	aZ = (e^-1-aU+aY)&-4 + 4
	if aZ == 0 {
		goto j
	}
	base.MemoryFill(m, aV, i(0), aZ)
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 999999999 < Z {
		goto ah
	}
	if Z != 0 {
		D = s
		x = g
		goto a
	}
	ad = s
ai:
	if ad == e {
		goto aj
	}
	ae = ad + -4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b8 != 0 {
		D = ae
		x = g
		goto a
	}
	ad = ae
	goto ai
ak:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = b4 + 1
	s = o
	goto d
i:
	if 1 <= r {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	s = o + 4
	goto d
Y:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u((aL+(g^-1))<<2+i(k[2]))), 0, 4)))
	A = base.I32_div_s(b2, aQ)
	aR = 10
	b3 = base.I32_div_s(A, aR)
	W = A - b3*aR
	if q < W {
		goto al
	}
	if q != 5 {
		X = A
		goto m
	}
	if W != 5 {
		X = A
		goto m
	}
al:
	X = A + 10
m:
	*I(p.Add(a, u(o))) = (X - W) * aQ
	s = o
	goto d
c:
	if h != 0-l {
		s = o
		goto d
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aP
	*B(p.Add(a, v(u(d))+12)) = b(aP)
	*J(p.Add(a, u(d))) = 1
	goto e
Z:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aO {
		goto i
	}
	if 99999999 < u(aO+-500000000) {
		goto c
	}
	goto i
ab:
	aS = 1
	goto ac
ad:
	Y = r
	goto ae
af:
	aY = aW
	goto ag
a:
	bf = *I(p.Add(a, u(d)))
	bg = base.I32_rem_s(bf, i(9))
	if bg == 0 {
		goto n
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(bg<<2+i(k[2]))), 0, 4)))
	if b9 < ca {
		goto n
	}
	*I(p.Add(a, u(d))) = bf + 1
n:
	bh = 0
	if bh < x {
		goto am
	}
	bi = bh
an:
	G = bi
	goto h
ah:
	*I(p.Add(a, u(s))) = Z + -1000000000
	w = s + -4
ao:
	if u(w) < u(e) {
		goto ap
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b5 = base.B2i32(999999998 < E)
	if 999999998 < E {
		goto aq
	}
	a0 = 1
ar:
	*I(p.Add(a, u(w))) = a0 + E
	if 999999998 < E {
		w = w + -4
		goto ao
	}
	D = w + 0
	x = g
	goto a
ap:
	a1 = l << 2
	a2 = h + -1
	b6 = base.B2i32(r < f)
	if r < f {
		goto as
	}
	aa = a2
at:
	a3 = 0
	if a3 < aa {
		goto au
	}
	a4 = a3
av:
	a5 = a4 << 2
	a6 = e + a1 + a5
	if 1 <= a5+a1 {
		goto aw
	}
	F = a6
ax:
	if r < f {
		goto ay
	}
	ac = a2 * 9
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 1
	a7 = *I(p.Add(a, u(d)))
	if a7 < f*9 {
		goto aA
	}
	D = F
	x = ac
	goto a
aq:
	a0 = -999999999
	goto ar
as:
	aa = h
	goto at
au:
	a4 = aa
	goto av
aw:
	C = a6
aB:
	if u(e+f<<2) <= u(C) {
		goto aC
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b7
aC:
	ab = C + -4
	if u(e) < u(ab) {
		C = ab
		goto aB
	}
	F = ab
	goto ax
ay:
	ac = g
	goto az
aA:
	*I(p.Add(a, u(d))) = a7 + 1
	D = F
	x = ac
	goto a
aj:
	af = 0
	*B(p.Add(a, v(u(d))+12)) = b(af)
	*I(p.Add(a, u(d))) = 1
	if af < g {
		goto aD
	}
	a8 = af
aE:
	*I(p.Add(a, v(u(d))+4)) = a8
	if h < 0 {
		goto o
	}
	a9 = 2
	ba = r << (uint(a9) % 32)
	bb = l << (uint(a9) % 32)
	bc = ba - bb
	if u(e-bb+ba) < u(bc) {
		goto aF
	}
	bd = bc
aG:
	be = bd + 4
	if be == 0 {
		goto o
	}
	base.MemoryFill(m, e, i(0), be)
o:
	goto e
aD:
	a8 = g
	goto aE
aF:
	bd = 0
	goto aG
am:
	bi = x
	goto an
B:
	y = c + 72
	bv = c + 8
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bx = *I(p.Add(a, u(y)))
	if bx < 1 {
		goto aH
	}
	aj = bw
	by = bx + 9
	as = 0
aI:
	if as < -9223372036 {
		goto p
	}
	bI = as * 1000000000
	bJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	if bI < bJ|j(-9223372036854775807-1) {
		goto p
	}
	L = bI - bJ
	ak = aj + 4
	bz = by + -9
	if 9 < bz {
		aj = ak
		by = bz
		as = L
		goto aI
	}
	al = i(*B(p.Add(a, v(u(y))+12)))
	if al != 0 {
		am = ak
		an = al
		N = L
		goto q
	}
	if L == j(-9223372036854775807-1) {
		bL = 9223372036854775807
		goto r
	}
	am = ak
	an = al
	N = L
q:
	if an&1 != 0 {
		goto aJ
	}
	bM = 0 - N
aK:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bM
	bA = 0
	bB = *I(p.Add(a, v(u(y))+4))
	if bB < 1 {
		ap = bA
		goto k
	}
	ao = am
	bC = bB + 9
aL:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cf == 0 {
		goto aM
	}
	bE = 1
aN:
	bF = bE
	goto H
g:
	bu = ai
	goto G
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = ar
	ai = 2
	goto g
C:
	ag = bk
	bm = bl + 9
	K = 0
aO:
	bG = -1
	if 18446744073 < v(K) {
		ar = bG
		goto f
	}
	ci = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = K*1000000000 + ci
	if v(aq) < v(K) {
		ar = bG
		goto f
	}
	bn = ag + 4
	bo = bm + -9
	if 9 < bo {
		ag = bn
		bm = bo
		K = aq
		goto aO
	}
	bp = bn
	bH = aq
	goto D
F:
	bt = bs + -9
	if 9 < bt {
		ah = ah + 4
		bs = bt
		goto E
	}
	ai = bq
	goto g
k:
	bE = ap
	goto aN
aH:
	ce = i(*B(p.Add(a, v(u(y))+12)))
	am = bw
	an = ce
	N = 0
	goto q
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bL
	ap = 2
	goto k
p:
	cd = i(*B(p.Add(a, v(u(y))+12)))
	if cd != 0 {
		goto aP
	}
	bK = 9223372036854775807
aQ:
	bL = bK
	goto r
aP:
	bK = j(-9223372036854775807 - 1)
	goto aQ
aJ:
	bM = N
	goto aK
s:
	ap = bA
	goto k
aM:
	bD = bC + -9
	if 9 < bD {
		ao = ao + 4
		bC = bD
		goto aL
	}
	goto s
	goto s
}
func Fn13010(m *base.Module, l0 int32) int64 {
	a := m.M
	var at, bO, c, bP, bQ, n, bR, bS, bT, O, d, au, bU, av, aw, t i
	var P, l, f, bV, ax, bW, ay, q, e, az, z, bX, g, aA, Q, h i
	var aB, aC, R, aD, S, aE, T, bY, bZ, aF, aG, aH, aI, aJ, b0, r i
	var aK, o, aL, U, aM, V, b1, aN, aO, aP, b2, aQ, A, aR, b3, W i
	var X, b4, s, aS, Y, aT, aU, aV, aW, aX, aY, aZ, Z, w, E, b5 i
	var a0, a1, a2, b6, aa, a3, a4, a5, a6, C, b7, ab, F, ac, a7, ad i
	var ae, b8, af, a8, a9, ba, bb, bc, bd, be, D, x, bf, bg, b9, ca i
	var bh, bi, G, H, bj, cb, bk, bl, ag, bm, bn, bo, bp, bq, br, ah i
	var bs, cc, bt, ai, bu, y, bv, bw, bx, aj, by, ak, bz, al, cd, ce i
	var am, an, bA, bB, ao, bC, cf, bD, ap, bE, bF, cg, ch i
	var K, bG, ci, aq, bH, ar, as, bI, bJ, L, bK, bL, N, bM, cj, bN j
	_, _, _, _ = bX, b5, b6, cg
	at = 0
	bO = m.G0
	c = bO - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = at
	*I(p.Add(a, v(u(c))+24)) = c + 28
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(at)
	*J(p.Add(a, v(u(c))+8)) = 1
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 152, 4)))
	n = m.T0[bQ].(func(*base.Module, i, i) i)(m, l0, c+8)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto l
	}
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bS != 0 {
		bN = 0
		goto t
	}
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = O
	d = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(O)
	*J(p.Add(a, v(u(c))+72)) = 1
	au = base.I32_div_s(i(1), i(9))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	av = 8
	aw = 9
	t = base.I32_div_s(bU+av, aw)
	P = *I(p.Add(a, u(n)))
	l = base.I32_div_s(P+av, aw)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	switch i(2) {
	case 0:
		goto u
	case 1, 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	default:
		q = 0
	}
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	az = f - l
	z = l + au
	bX = base.B2i32(f < z)
	if f < z {
		goto y
	}
	g = O
z:
	if -1 < g+P {
		goto A
	}
	aA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aA
	*B(p.Add(a, v(u(d))+12)) = b(aA)
	*J(p.Add(a, u(d))) = 1
e:
	if bT != 1 {
		goto B
	}
	H = c + 72
	bj = c + 64
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if cb != 0 {
		ar = 0
		goto f
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	bl = *I(p.Add(a, u(H)))
	if 1 <= bl {
		goto C
	}
	bp = bk
	bH = 0
D:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = bH
	bq = 0
	br = *I(p.Add(a, v(u(H))+4))
	if br < 1 {
		ai = bq
		goto g
	}
	ah = bp
	bs = br + 9
E:
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if cc == 0 {
		goto F
	}
	bu = 1
G:
	bF = bu
H:
	cg = Fn28811(m, n, 30, bF)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto l
	}
	cj = *J(p.Add(a, v(u(c))+64))
	bN = cj
t:
	m.G0 = c + 128
	return bN
l:
	return 0
u:
	q = 10
	goto b
x:
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bW != 0 {
		goto I
	}
	ay = 10
J:
	q = ay
	goto b
w:
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bV != 0 {
		goto K
	}
	ax = 0
L:
	q = ax
	goto b
v:
	q = 5
	goto b
K:
	ax = 10
	goto L
I:
	ay = 0
	goto J
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	if f < z {
		goto M
	}
	h = au
N:
	if d == n {
		aG = Q
		goto O
	}
	if h < t {
		goto P
	}
	aB = h
Q:
	aC = 2
	R = aB<<(uint(aC)%32) + l<<(uint(aC)%32)
	if R < 1 {
		goto R
	}
	aD = R + Q
	S = R + e + -4
S:
	aE = -4
	T = aD + aE
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bY
	if u(Q) < u(T) {
		aD = T
		S = S + aE
		goto S
	}
R:
	bZ = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(bZ)
	if f < l {
		goto T
	}
	aF = l
U:
	*I(p.Add(a, u(d))) = aF * 9
	aG = e
O:
	if h <= t {
		goto V
	}
	if f < z {
		goto W
	}
	aH = z
X:
	aI = (aH - (l + t)) << 2
	if aI == 0 {
		G = g
		goto h
	}
	aJ = 2
	base.MemoryFill(m, e+l<<(uint(aJ)%32)+t<<(uint(aJ)%32), i(0), aI)
	G = g
h:
	*I(p.Add(a, v(u(d))+4)) = G
	goto e
y:
	g = az * 9
	goto z
M:
	h = az
	goto N
P:
	aB = t
	goto Q
T:
	aF = f
	goto U
V:
	b0 = *I(p.Add(a, v(u(n))+4))
	if b0 <= g {
		G = g
		goto h
	}
	r = h + l
	aK = r<<2 + -4
	o = e + aK
	aL = h * 9
	if g != aL {
		goto Y
	}
	U = aG + aK
	if q == 5 {
		goto Z
	}
	if q != 0 {
		goto c
	}
	aM = t - h
	if aM < 1 {
		goto c
	}
	V = U + aM<<2
aa:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if b1 != 0 {
		goto i
	}
	aN = V + -4
	if u(aN) <= u(U) {
		goto c
	}
	V = aN
	goto aa
W:
	aH = f
	goto X
d:
	if t <= h {
		goto j
	}
	if u(P+16) < 17 {
		goto ab
	}
	aS = r
ac:
	if g != 0 {
		goto ad
	}
	Y = aS
ae:
	if f <= Y {
		goto j
	}
	aT = 2
	aU = Y << (uint(aT) % 32)
	aV = e + aU
	aW = aV + 4
	aX = f<<(uint(aT)%32) + e
	if u(aX) < u(aW) {
		goto af
	}
	aY = aX
ag:
	aZ = (e^-1-aU+aY)&-4 + 4
	if aZ == 0 {
		goto j
	}
	base.MemoryFill(m, aV, i(0), aZ)
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if 999999999 < Z {
		goto ah
	}
	if Z != 0 {
		D = s
		x = g
		goto a
	}
	ad = s
ai:
	if ad == e {
		goto aj
	}
	ae = ad + -4
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b8 != 0 {
		D = ae
		x = g
		goto a
	}
	ad = ae
	goto ai
ak:
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = b4 + 1
	s = o
	goto d
i:
	if 1 <= r {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 1000000000
	s = o + 4
	goto d
Y:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u((aL+(g^-1))<<2+i(k[2]))), 0, 4)))
	A = base.I32_div_s(b2, aQ)
	aR = 10
	b3 = base.I32_div_s(A, aR)
	W = A - b3*aR
	if q < W {
		goto al
	}
	if q != 5 {
		X = A
		goto m
	}
	if W != 5 {
		X = A
		goto m
	}
al:
	X = A + 10
m:
	*I(p.Add(a, u(o))) = (X - W) * aQ
	s = o
	goto d
c:
	if h != 0-l {
		s = o
		goto d
	}
	aP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aP
	*B(p.Add(a, v(u(d))+12)) = b(aP)
	*J(p.Add(a, u(d))) = 1
	goto e
Z:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if 599999999 < aO {
		goto i
	}
	if 99999999 < u(aO+-500000000) {
		goto c
	}
	goto i
ab:
	aS = 1
	goto ac
ad:
	Y = r
	goto ae
af:
	aY = aW
	goto ag
a:
	bf = *I(p.Add(a, u(d)))
	bg = base.I32_rem_s(bf, i(9))
	if bg == 0 {
		goto n
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(bg<<2+i(k[2]))), 0, 4)))
	if b9 < ca {
		goto n
	}
	*I(p.Add(a, u(d))) = bf + 1
n:
	bh = 0
	if bh < x {
		goto am
	}
	bi = bh
an:
	G = bi
	goto h
ah:
	*I(p.Add(a, u(s))) = Z + -1000000000
	w = s + -4
ao:
	if u(w) < u(e) {
		goto ap
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	b5 = base.B2i32(999999998 < E)
	if 999999998 < E {
		goto aq
	}
	a0 = 1
ar:
	*I(p.Add(a, u(w))) = a0 + E
	if 999999998 < E {
		w = w + -4
		goto ao
	}
	D = w + 0
	x = g
	goto a
ap:
	a1 = l << 2
	a2 = h + -1
	b6 = base.B2i32(r < f)
	if r < f {
		goto as
	}
	aa = a2
at:
	a3 = 0
	if a3 < aa {
		goto au
	}
	a4 = a3
av:
	a5 = a4 << 2
	a6 = e + a1 + a5
	if 1 <= a5+a1 {
		goto aw
	}
	F = a6
ax:
	if r < f {
		goto ay
	}
	ac = a2 * 9
az:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 1
	a7 = *I(p.Add(a, u(d)))
	if a7 < f*9 {
		goto aA
	}
	D = F
	x = ac
	goto a
aq:
	a0 = -999999999
	goto ar
as:
	aa = h
	goto at
au:
	a4 = aa
	goto av
aw:
	C = a6
aB:
	if u(e+f<<2) <= u(C) {
		goto aC
	}
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b7
aC:
	ab = C + -4
	if u(e) < u(ab) {
		C = ab
		goto aB
	}
	F = ab
	goto ax
ay:
	ac = g
	goto az
aA:
	*I(p.Add(a, u(d))) = a7 + 1
	D = F
	x = ac
	goto a
aj:
	af = 0
	*B(p.Add(a, v(u(d))+12)) = b(af)
	*I(p.Add(a, u(d))) = 1
	if af < g {
		goto aD
	}
	a8 = af
aE:
	*I(p.Add(a, v(u(d))+4)) = a8
	if h < 0 {
		goto o
	}
	a9 = 2
	ba = r << (uint(a9) % 32)
	bb = l << (uint(a9) % 32)
	bc = ba - bb
	if u(e-bb+ba) < u(bc) {
		goto aF
	}
	bd = bc
aG:
	be = bd + 4
	if be == 0 {
		goto o
	}
	base.MemoryFill(m, e, i(0), be)
o:
	goto e
aD:
	a8 = g
	goto aE
aF:
	bd = 0
	goto aG
am:
	bi = x
	goto an
B:
	y = c + 72
	bv = c + 64
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bx = *I(p.Add(a, u(y)))
	if bx < 1 {
		goto aH
	}
	aj = bw
	by = bx + 9
	as = 0
aI:
	if as < -9223372036 {
		goto p
	}
	bI = as * 1000000000
	bJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))))
	if bI < bJ|j(-9223372036854775807-1) {
		goto p
	}
	L = bI - bJ
	ak = aj + 4
	bz = by + -9
	if 9 < bz {
		aj = ak
		by = bz
		as = L
		goto aI
	}
	al = i(*B(p.Add(a, v(u(y))+12)))
	if al != 0 {
		am = ak
		an = al
		N = L
		goto q
	}
	if L == j(-9223372036854775807-1) {
		bL = 9223372036854775807
		goto r
	}
	am = ak
	an = al
	N = L
q:
	if an&1 != 0 {
		goto aJ
	}
	bM = 0 - N
aK:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bM
	bA = 0
	bB = *I(p.Add(a, v(u(y))+4))
	if bB < 1 {
		ap = bA
		goto k
	}
	ao = am
	bC = bB + 9
aL:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cf == 0 {
		goto aM
	}
	bE = 1
aN:
	bF = bE
	goto H
g:
	bu = ai
	goto G
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8))) = ar
	ai = 2
	goto g
C:
	ag = bk
	bm = bl + 9
	K = 0
aO:
	bG = -1
	if 18446744073 < v(K) {
		ar = bG
		goto f
	}
	ci = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = K*1000000000 + ci
	if v(aq) < v(K) {
		ar = bG
		goto f
	}
	bn = ag + 4
	bo = bm + -9
	if 9 < bo {
		ag = bn
		bm = bo
		K = aq
		goto aO
	}
	bp = bn
	bH = aq
	goto D
F:
	bt = bs + -9
	if 9 < bt {
		ah = ah + 4
		bs = bt
		goto E
	}
	ai = bq
	goto g
k:
	bE = ap
	goto aN
aH:
	ce = i(*B(p.Add(a, v(u(y))+12)))
	am = bw
	an = ce
	N = 0
	goto q
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bL
	ap = 2
	goto k
p:
	cd = i(*B(p.Add(a, v(u(y))+12)))
	if cd != 0 {
		goto aP
	}
	bK = 9223372036854775807
aQ:
	bL = bK
	goto r
aP:
	bK = j(-9223372036854775807 - 1)
	goto aQ
aJ:
	bM = N
	goto aK
s:
	ap = bA
	goto k
aM:
	bD = bC + -9
	if 9 < bD {
		ao = ao + 4
		bC = bD
		goto aL
	}
	goto s
	goto s
}
func Fn13307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, k, c, l, n, o, q, d, r, s, t, w, e i
	var x, y, z, A, B i
	var C j
	_, _, _ = g, l, A
	f = m.G0
	b = f - 16
	m.G0 = b
	g = Fn28764(m, l2, 1492297, 5)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = 16044356
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9780912
	*I(p.Add(a, v(u(b))+8)) = 5069
	*I(p.Add(a, u(b))) = 5070
	c = 0
	l = Fn28891(m, k, l2, 1, c, 9359917, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if e == 0 {
		goto c
	}
	x = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
c:
	A = Fn28764(m, l2, 1498852, 1)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 16
		return
	}
a:
	return
b:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if d == 0 {
		goto e
	}
	r = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
f:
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
d:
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
}
func Fn14795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, f, g, w, h, x, y, z, b, j, k, l, n, A, c i
	var o, q, C, D, E, F, r, G, H, s, J, K, L, N, O, d i
	var P, Q, R i
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 1))))
	if t != 0 {
		goto d
	}
	e = 0
e:
	f = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, v(u(l0))+20))
	if f != g {
		b = f
		j = g
		goto f
	}
	w = i(*B(p.Add(a, v(u(l0))+28)))
	if w != 0 {
		goto b
	}
	h = Fn14791(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+20))
	z = *I(p.Add(a, v(u(l0))+16))
	b = z
	j = y
f:
	if b == j {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 280, 4)))
	n = i(*B(p.Add(a, v(u(l0))+29)))
	if n != 1 {
		c = e
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
	c = A
g:
	*I(p.Add(a, v(u(l0))+16)) = b + l + n<<2
	o = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 164, 4)))
	if q == 0 {
		r = k
		goto h
	}
	C = *I(p.Add(a, v(u(o))+152))
	D = m.T0[q].(func(*base.Module, i, i, i) i)(m, C, c, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		e = c
		goto e
	}
	F = *I(p.Add(a, u(l0)))
	r = F
h:
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	s = Fn14705(m, r, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = i(*B(p.Add(a, v(u(l0))+29)))
	if K != 1 {
		d = s
		goto c
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 280, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = O
	d = s
c:
	return d
b:
	return 137
d:
	P = *I(p.Add(a, u(l0)))
	Q = Fn14787(m, P, l1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return Q
	}
a:
	return 0
}
func Fn14802(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, x j
	var y, z, A, d, e, f, g, h, k, c, l, n, C, o, D, q i
	var E, r, s, F, t, G, K i
	if l1 == 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = l0 + 224
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z+A*112)), 52, 4)))
	*I(p.Add(a, v(u(l0))+252)) = d
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f == 3 {
		goto b
	}
	g = e
c:
	if f == 4 {
		goto d
	}
	h = g
e:
	*I(p.Add(a, v(u(l0))+244)) = h
	k = *I(p.Add(a, v(u(l1))+4))
	if k == 0 {
		s = e
		goto f
	}
	c = d
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	o = 0
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 136, 1))))
	q = base.B2i32(C == o) | D
	if q&1 == o {
		goto h
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	r = l + E
	if u(r) < u(k) {
		c = c + 24
		l = r
		goto g
	}
h:
	s = q ^ 1
f:
	F = s & 1
	*B(p.Add(a, v(u(l0))+264)) = b(F)
i:
	t = *I(p.Add(a, v(u(l0))+220))
	if t == 0 {
		goto j
	}
	G = 1
	*B(p.Add(a, v(u(l0))+257)) = b(G)
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 1))) = b(K)
j:
	*I(p.Add(a, v(u(l0))+240)) = l2
	return
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 0
	goto i
b:
	g = -1
	goto c
d:
	h = 1
	goto e
}
func Fn15750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, q, r, e, h, s, t, w, f, j, x, y, z i
	var l, k, n, A, C, c i
	d = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	g = Fn52295(m, l0, 10, d, 255, b+12)
	a = m.M
	if g == d {
		c = d
	} else {
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		if q != 46 {
			c = d
		} else {
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			*I(p.Add(a, v(u(b))+12)) = r << 24
			e = 0
			h = Fn52295(m, g+1, 10, e, 255, b+8)
			a = m.M
			if h == e {
				c = e
			} else {
				s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
				if s != 46 {
					c = e
				} else {
					t = *I(p.Add(a, v(u(b))+12))
					w = *I(p.Add(a, v(u(b))+8))
					*I(p.Add(a, v(u(b))+12)) = t + w<<16
					f = 0
					j = Fn52295(m, h+1, 10, f, 255, b+8)
					a = m.M
					if j == f {
						c = f
					} else {
						x = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
						if x != 46 {
							c = f
						} else {
							y = *I(p.Add(a, v(u(b))+12))
							z = *I(p.Add(a, v(u(b))+8))
							l = 8
							*I(p.Add(a, v(u(b))+12)) = y + z<<(uint(l)%32)
							k = 0
							n = Fn52295(m, j+1, 10, k, 255, b+l)
							a = m.M
							if n == k {
								c = k
							} else {
								A = *I(p.Add(a, v(u(b))+8))
								C = *I(p.Add(a, v(u(b))+12))
								*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = A + C
								c = n
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn15868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, e, K, g, L, t, N, l, b, c, w, x, O, P, y, z i
	var Q, A, R, S, T, U, f, V, n, C, D, o, E, W, F, G i
	var H, X, q, Y, Z, d, r, aa, h, ab, s, ac, J i
	_, _, _ = L, V, ab
	j = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17822328, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	L = base.B2i32(g < j)
	if g < j {
		goto c
	}
	t = g
d:
	if t == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(e))+8))
	if g < j {
		goto f
	}
	l = e + 8
g:
	b = e
	c = l
	w = l
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if x != 0 {
		goto i
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if O == 0 {
		goto b
	}
a:
	d = b
	r = c + 36
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	ab = base.B2i32(h < 0)
	if h < 0 {
		goto k
	}
	s = d + 8
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if h < 0 {
		goto m
	}
	J = h
n:
	if u(r) < u(s+J*36) {
		b = d
		c = r
		w = s
		goto h
	}
e:
	return
c:
	t = K
	goto d
f:
	l = N
	goto g
b:
	y = *I(p.Add(a, u(c)))
	if y != 0 {
		goto o
	}
	z = 9359917
p:
	Q = Fn9471(m, l1, z)
	a = m.M
	if Q != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if A != 0 {
		goto q
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if R != 0 {
		goto a
	}
r:
	if l3 == 0 {
		goto s
	}
	*I(p.Add(a, v(u(c))+24)) = l3
	goto a
i:
	P = Fn9471(m, l0, x)
	a = m.M
	if P != 0 {
		goto a
	}
	goto b
o:
	z = y
	goto p
q:
	S = Fn9471(m, l2, A)
	a = m.M
	if S != 0 {
		goto a
	}
	goto r
s:
	T = base.I32_div_s(c-w, i(36))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	f = *I(p.Add(a, v(u(b))+4))
	V = base.B2i32(f < 0)
	if f < 0 {
		goto t
	}
	n = b + 8
u:
	C = 36
	D = T * C
	o = n + D
	E = o + C
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f < 0 {
		goto v
	}
	F = f
w:
	G = F * 36
	if E == n+G {
		q = f
		goto x
	}
	H = G - D + -36
	if H == 0 {
		goto y
	}
	base.MemoryCopy(m, o, E, H)
y:
	X = *I(p.Add(a, v(u(b))+4))
	q = X
x:
	if q < 0 {
		goto z
	}
	*I(p.Add(a, v(u(b))+4)) = q + -1
A:
	Z = *I(p.Add(a, k[3]))
	d = Z
	r = o
	goto j
t:
	n = U
	goto u
v:
	F = W
	goto w
z:
	Y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = Y + -1
	goto A
k:
	s = aa
	goto l
m:
	J = ac
	goto n
}
func Fn16032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, b, c, d, f, l, n, o, g, q, r, s, t, w, x i
	var y i
	var h, z j
	e = 0
	k = m.G0
	b = k - 1264
	m.G0 = b
	switch l2 + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = e
		d = e
	}
a:
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14840788, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 14840792, 4)))
	o = Fn15140(m, b+64, l, n, c, d, c, 8)
	a = m.M
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	g = Fn24009(m, l1, o, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g == 0 {
		goto e
	}
	Fn24010(m, l1, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
e:
	x = *I(p.Add(a, v(u(b))+12))
	if -1 < x {
		goto f
	}
	y = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, y)
	a = m.M
f:
	m.G0 = b + 1264
	return base.B2i32(g == 0)
c:
	c = 342332
	d = 8
	goto a
d:
	c = 342530
	d = 11
	goto a
b:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn9058(m, w)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn16184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, t, h, c, e, w, x, k, l, n, y, f, o, g, q, z i
	var A, C, D, r i
	var s, E j
	_ = C
	d = 0
	t = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 3
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = s
	*J(p.Add(a, v(u(l0))+40)) = 4398046512128
	h = 18399584
	*I(p.Add(a, v(u(l0))+36)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = s
	*I(p.Add(a, u(l0))) = 9971312
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = d
	*I(p.Add(a, v(u(l0))+60)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 1))) = b(d)
	c = l0 + 28
	e = Fn9012(m, 8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		r = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
		*I(p.Add(a, u(e))) = 9968728
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = r
		*I(p.Add(a, v(u(l0))+68)) = e
		return l0
	}
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = t
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, u(c))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l
	n = 18399584
	*I(p.Add(a, v(u(c))+8)) = n
	*I(p.Add(a, v(u(c))+4)) = n
	y = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = y
	f = k
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if o != 0 {
		f = o
		goto b
	}
a:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = 0
	*I(p.Add(a, v(u(l0))+24)) = q
	if g == q {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn16475(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, e, z, A, C, D, E, f, k, F, c, G, l, H, K i
	var L, N, n, O, d, o, P, g, q, Q, R, r, S, T, U, h i
	var s, V, t, W, X, Y, Z, w i
	var aa, ab j
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn14698(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 572, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		w = 1
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	if F == 0 {
		d = f
		goto b
	}
	c = *I(p.Add(a, v(u(k))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	if G != 0 {
		d = f
		goto b
	}
	l = 0
	H = *I(p.Add(a, u(c)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 468, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, c, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+288)) = 1
d:
	n = 0
	*I(p.Add(a, v(u(c))+260)) = n
	*B(p.Add(a, v(u(c))+177)) = b(n)
	O = *I(p.Add(a, v(u(l0))+12))
	d = O
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == P {
		goto e
	}
	g = o
	q = d
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 8)))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if aa&ab == 0 {
		h = q
		goto g
	}
	Fn28157(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+12))
	h = U
g:
	s = g + 12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s != V {
		g = s
		q = h
		goto f
	}
e:
	t = *I(p.Add(a, v(u(l0))+8))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = Y
c:
	return w
a:
	return 0
}
func Fn16738(m *base.Module, l0 int32) float64 {
	a := m.M
	var l, e, n, o, q, r, s, t, w, h, x, y, z, f, A, C i
	var E, F, G, H i
	var g, c, K d
	var L, N, k, O, P j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if l != 1 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if n != 0 {
		goto e
	}
	o = i(*B(p.Add(a, v(u(e))+272)))
	if o != 1 {
		goto b
	}
	q = i(*B(p.Add(a, v(u(e))+57)))
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 776, 4)))
	m.T0[s].(func(*base.Module, i))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	g = Fn16718(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+164))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 368, 1))))
	if x != 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(h))+24))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 128, 4)))
	if z != 0 {
		c = g
		goto c
	}
f:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8)))
	k = L - N
	if k < 1 {
		c = g
		goto c
	}
	c = base.F64_div(g, base.F64_convert_i64_u(k))
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = c
	return c
e:
	H = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	return d(0)
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if f == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	if O != 0 {
		goto h
	}
	F = 1
	*B(p.Add(a, v(u(l0))+106)) = b(F)
	return d(0)
a:
	return d(0)
h:
	K = Fn16718(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	P = *J(p.Add(a, v(u(l0))+344))
	return base.F64_div(K, base.F64_convert_i64_u(P))
}
func Fn16781(m *base.Module, l0 int32) int64 {
	a := m.M
	var aL, n, aM, G, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, H, a2, o, a3, q, t, a4, ah, r, w, K, x, L i
	var ai, d, s, g, c, aj, ak, al, N, am, an, ao, a5, O, y, ap i
	var P, z, Q, A, a6, aq, R, S, C, T, V, D, a7, ar, as, W i
	var e, f, at, X, au, Y, Z, av, a8, aw, h, E, F, aa, ax, a9 i
	var ab, ay, ac, ba, az, ad, bb, aA, l, aB, aC, ae, aD i
	var bc, bd, aE, aF, aG, aH, af, aI, aJ, aK, k, ag j
	aL = m.G0
	n = aL - 16
	m.G0 = n
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if aM != 1 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 369, 1))))
	if aN != 0 {
		goto p
	}
	aO = i(*B(p.Add(a, v(u(G))+272)))
	if aO != 1 {
		goto f
	}
	aP = i(*B(p.Add(a, v(u(G))+57)))
	if aP != 0 {
		goto f
	}
	aQ = *I(p.Add(a, u(l0)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 776, 4)))
	m.T0[aR].(func(*base.Module, i))(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
f:
	aT = *I(p.Add(a, u(l0)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 780, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	if aV == 0 {
		goto d
	}
	aX = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aX)
q:
	ag = 0
g:
	m.G0 = n + 16
	return ag
r:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = o + a3
	q = n + 8
	t = n + 12
	a4 = m.G0
	ah = a4 - 16
	if q != 0 {
		goto s
	}
	r = o
t:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if w == 9 {
		goto h
	}
	if w == 32 {
		goto h
	}
	if w == 0 {
		goto u
	}
	d = ah + 12
	s = r
	g = w
	c = r + 65535
v:
	if g != 45 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = -1
	aj = s + 1
	if aj == c {
		l = d
		goto a
	}
	N = aj
	am = 8
	an = 368547758
	ao = 92233720
x:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	O = a5
	y = N
	ap = am
	P = an
	z = ao
y:
	if O&255 != 48 {
		goto z
	}
	Q = y
A:
	A = Q + 1
	if A != c {
		goto B
	}
	ae = 0
	aD = c
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aD
	if g == 45 {
		goto D
	}
	aK = base.I64_extend_i32_u(ae)
E:
	k = aK
b:
	ag = k
	goto g
d:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	if aZ != 2 {
		goto F
	}
	bc = *J(p.Add(a, v(u(l0))+224))
	ag = bc
	goto g
p:
	aY = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aY)
	goto d
e:
	return 0
F:
	a0 = *I(p.Add(a, u(l0)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 144, 4)))
	H = m.T0[a1].(func(*base.Module, i, i) i)(m, l0, l0+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	if H != 0 {
		goto r
	}
	goto q
i:
	ae = aB
	aD = aC
	goto C
c:
	*I(p.Add(a, u(t))) = 34
	if g == 45 {
		goto G
	}
	aJ = -1
H:
	k = aJ
	goto b
j:
	k = aI
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 33
	aI = 0
	goto j
s:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if o == K {
		l = q
		goto a
	}
	x = o
I:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if L == 32 {
		goto J
	}
	if L != 9 {
		d = q
		s = x
		g = L
		c = K
		goto v
	}
J:
	ai = x + 1
	if ai != K {
		x = ai
		goto I
	}
	l = q
	goto a
u:
	l = ah + 12
	goto a
h:
	r = r + 1
	goto t
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 0
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ak != 43 {
		O = ak
		y = s
		ap = 15
		P = 737095516
		z = 184467440
		goto y
	}
	al = s + 1
	if al == c {
		l = d
		goto a
	}
	N = al
	am = 15
	an = 737095516
	ao = 184467440
	goto x
k:
	if u(c) < u(S) {
		goto K
	}
	T = S
L:
	if C == T {
		e = R
		f = C
		goto M
	}
	V = R
	D = C
N:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ar = (a7 + -48) & 255
	if 9 < u(ar) {
		aB = V
		aC = D
		goto i
	}
	as = V*10 + ar
	W = D + 1
	if W != T {
		V = as
		D = W
		goto N
	}
	e = as
	f = W
M:
	if f == c {
		aB = e
		aC = f
		goto i
	}
	at = f + 9
	if u(c) < u(at) {
		goto O
	}
	X = at
P:
	au = 0
	Y = au
	Z = au
Q:
	av = f + Y
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	aw = (a8 + -48) & 255
	if 9 < u(aw) {
		aa = av
		ax = Z
		goto R
	}
	h = Z*10 + aw
	E = Y + 1
	F = f + E
	if F != X {
		Y = E
		Z = h
		goto Q
	}
	if X != c {
		goto S
	}
	if E == 9 {
		goto l
	}
	aa = F
	ax = h
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aa
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u((aa-f)<<2)), 14720672, 4))))
	aE = bd*base.I64_extend_i32_u(e) + base.I64_extend_i32_u(ax)
	if g == 45 {
		goto T
	}
	aF = aE
U:
	k = aF
	goto b
z:
	aq = O + -48
	if 9 < u(aq&255) {
		l = d
		goto a
	}
	R = aq & 255
	S = y + 9
	C = y + 1
	goto k
V:
	R = 0
	S = Q + 10
	C = A
	goto k
B:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	if a6 == 48 {
		Q = A
		goto A
	}
	goto V
K:
	T = c
	goto L
O:
	X = c
	goto P
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ac
	af = base.I64_extend_i32_u(h)*10 + base.I64_extend_i32_u(e)*10000000000 + base.I64_extend_i32_u(ab)&255
	if g != 45 {
		aI = af
		goto j
	}
	if 9223372036854775808 < v(af) {
		goto c
	}
	k = 0 - af
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	aG = base.I64_extend_i32_u(e)*1000000000 + base.I64_extend_i32_u(h)
	if g == 45 {
		goto W
	}
	aH = aG
X:
	k = aH
	goto b
S:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ab = a9 + -48
	if 9 < u(ab&255) {
		goto l
	}
	ay = f + E
	ac = ay + 1
	if ac == c {
		goto m
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	az = ba + -48
	if 9 < u(az&255) {
		goto m
	}
	ad = ay + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ad
	if ad == c {
		goto Y
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if u((bb+-48)&255) < 10 {
		goto c
	}
	if u(e) <= u(z) {
		goto n
	}
	goto c
T:
	aF = 0 - aE
	goto U
n:
	aA = az + ab*10
	if e != z {
		goto o
	}
	if u(P) < u(h) {
		goto c
	}
	if h != P {
		goto o
	}
	if u(ap) < u(aA&255) {
		goto c
	}
o:
	k = base.I64_extend_i32_u(h)*100 + base.I64_extend_i32_u(e)*100000000000 + base.I64_extend_i32_u(aA)&255
	goto b
Y:
	if u(z) < u(e) {
		goto c
	}
	goto n
W:
	aH = 0 - aG
	goto X
G:
	aJ = j(-9223372036854775807 - 1)
	goto H
D:
	aK = base.I64_extend_i32_s(0 - ae)
	goto E
}
func Fn16954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, c, e, d, f, g, r, s, t, k i
	var l, n j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	c = Fn12992(m, l0, l2)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	e = 1
	*I(p.Add(a, v(u(c))+136)) = e
	*B(p.Add(a, v(u(c))+132)) = b(e)
	*I(p.Add(a, v(u(c))+128)) = e
	d = 0
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+120)) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 210, 1))) = b(d)
	*H(p.Add(a, v(u(c))+208)) = h(d)
	*B(p.Add(a, v(u(c))+198)) = b(e)
	*I(p.Add(a, v(u(c))+180)) = d
	*B(p.Add(a, v(u(c))+170)) = b(d)
	*H(p.Add(a, v(u(c))+168)) = h(d)
	*I(p.Add(a, v(u(c))+164)) = q
	*I(p.Add(a, v(u(c))+160)) = d
	*I(p.Add(a, u(c))) = 9978124
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 252, 4))) = l1
	f = 0
	*B(p.Add(a, v(u(c))+248)) = b(f)
	*I(p.Add(a, v(u(c))+244)) = f
	g = 15060140
	*I(p.Add(a, v(u(c))+240)) = g
	n = 0
	*J(p.Add(a, v(u(c))+232)) = n
	*B(p.Add(a, v(u(c))+228)) = b(f)
	*I(p.Add(a, v(u(c))+224)) = f
	*I(p.Add(a, v(u(c))+220)) = g
	*J(p.Add(a, v(u(c))+212)) = n
	*I(p.Add(a, u(c))) = 9985016
	r = 245
	*B(p.Add(a, v(u(c))+98)) = b(r)
	*I(p.Add(a, v(u(c))+48)) = 2
	*I(p.Add(a, v(u(c))+44)) = 16044356
	s = 31
	*B(p.Add(a, v(u(c))+104)) = b(s)
	*I(p.Add(a, v(u(c))+80)) = -1
	t = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if t&4096 != 0 {
		k = 1
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(c))+52)) = k
	return c
}
func Fn17862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, e, f, c, d, l, n, o, q, r, s, t, w, g, h i
	var x, y i
	var z j
	k = m.G0
	b = k - 16
	m.G0 = b
	e = l2 - l1
	if e < 2 {
		goto a
	}
	f = e + -2
	c = 0
d:
	d = l1 + c
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if l != 46 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	if n == 93 {
		goto f
	}
	if f != c {
		goto c
	}
a:
	Fn17828(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == l2 {
		goto a
	}
	Fn17867(m, b+4, l0, l1, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, u(l3)))
	s = *I(p.Add(a, v(u(l3))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, u(l3))) = z
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 4))) = t
	w = *I(p.Add(a, v(u(l3))+4))
	g = i(*S(p.Add(a, v(u(l3))+11)))
	if g < 0 {
		goto h
	}
	h = g
i:
	if 2 <= u(h+-1) {
		goto j
	}
	m.G0 = b + 16
	return d + 2
c:
	c = c + 1
	goto d
e:
	if f == c {
		goto a
	}
	goto c
b:
	return 0
j:
	Fn17868(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = w
	goto i
}
func Fn18202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, n, h, o, q, r, s, t, w, x, j, y, z, A, c i
	var C, D, e, E, F, G, H, J, K, L, k, N, O, P, f, Q i
	var R, S, d i
	g = 1
	l = Fn12006(m, l0, l1, 0, 2, g, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = g
		goto b
	}
	h = 1
	o = Fn12006(m, l0, l1, 2, 3, h, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 664, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 1
	y = Fn13022(m, l0+44, w, r, j, 11, j, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = 1
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if D == 5 {
		goto d
	}
	e = C
e:
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 84, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		k = e
		goto f
	}
	J = *I(p.Add(a, v(u(c))+44))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 88, 4)))
	L = base.I32_div_u_s(e, K)
	k = L
f:
	N = 31
	*B(p.Add(a, v(u(l0))+104)) = b(N)
	O = *I(p.Add(a, v(u(l0))+44))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 4)))
	f = P * k
	*I(p.Add(a, v(u(l0))+80)) = f
	if 65535 < u(f) {
		goto g
	}
	Q = 15
	*B(p.Add(a, v(u(l0))+98)) = b(Q)
c:
	d = 0
b:
	return d
a:
	return 0
d:
	e = 22
	goto e
g:
	if !(16777215 < u(f)) {
		R = 250
		*B(p.Add(a, v(u(l0))+98)) = b(R)
		goto c
	}
	S = 251
	*B(p.Add(a, v(u(l0))+98)) = b(S)
	goto c
}
func Fn18282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, d, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C i
	var D, E j
	_, _ = o, s
	e = m.G0
	c = e - 16
	m.G0 = c
	Fn11642(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn9646(m, c+4, 90411)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	d = Fn52206(m, 20, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	o = Fn9646(m, d+8, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	s = Fn28845(m, l1, b, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto f
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return
a:
	return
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
b:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto g
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
e:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
}
func Fn18414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, b, g, h, d, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C i
	var D, E j
	_, _ = o, s
	e = m.G0
	c = e - 16
	m.G0 = c
	Fn11642(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = Fn9646(m, c+4, 90411)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = Fn52206(m, 20, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	o = Fn9646(m, d+8, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
d:
	s = Fn28845(m, l1, b, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < A {
		goto f
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return
a:
	return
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
b:
	w = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < x {
		goto g
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
e:
	r = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
}
func Fn18884(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aa, az, ab, ac, ad, h, aA, aB, bd, J, K, be, bf, bg, aC, aD i
	var aE, t, w, aF, aG, ae, bh, j, bi, L, c, af, ag, bj, k, bk i
	var N, ah, e, ai, l, aH, bl, aj, n, aI, bm, O, ak, bn, aJ, aK i
	var x, aL, y, aM, P, Q, R, z, bo, aN, aO, bp, al, aP, bq, aQ i
	var aR, am, an, ao, br, bs, ap, aS, b, aT, aU, bt, S, T, bu, bv i
	var bw, aV, aW, aX, A, C, aY, aZ, aq, bx, o, by, U, f, ar, as i
	var bz, q, bA, V, at, g, au, r, a0, bB, av, s, a1, bC, W, aw i
	var bD, a2, a3, E, a4, F, a5, X, Y, Z, G, bE, a6, a7, bF, ax i
	var a8, bG, a9, ba, bH, bb i
	var ay, bc, bI, H d
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if az != 0 {
		goto l
	}
	ap = aa
	aS = 0
	b = aa
m:
	ay = d(0)
	if b == ap+aS<<6 {
		H = ay
		goto a
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if aT != aU {
		goto n
	}
	bt = *I(p.Add(a, v(u(b))+4))
	S = 8
	T = 9
	bu = base.I32_div_s(bt+S, T)
	bv = *I(p.Add(a, v(u(l1))+4))
	bw = base.I32_div_s(bv+S, T)
	aV = *I(p.Add(a, u(b)))
	aW = base.I32_div_s(aV+S, T)
	aX = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	aY = *I(p.Add(a, u(l1)))
	aZ = base.I32_div_s(aY+S, T)
	aq = C + aZ<<(uint(aX)%32)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if bx != 0 {
		f = C
		ar = aZ
		goto o
	}
	if aY < 1 {
		U = C
		goto d
	}
	o = C + 4
p:
	if u(aq) <= u(o) {
		U = o
		goto d
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if by == 0 {
		o = o + 4
		goto p
	}
	U = o
d:
	f = U
	ar = (aq - U) >> 2
o:
	as = A + aW<<(uint(aX)%32)
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bz != 0 {
		at = aW
		g = A
		goto q
	}
	if aV < 1 {
		V = A
		goto e
	}
	q = A + 4
r:
	if u(as) <= u(q) {
		V = q
		goto e
	}
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if bA == 0 {
		q = q + 4
		goto r
	}
	V = q
e:
	at = (as - V) >> 2
	g = V
q:
	if at <= ar {
		goto s
	}
	ax = 1
f:
	a8 = ax
t:
	bG = i(*B(p.Add(a, v(u(l1))+12)))
	if bG == a8 {
		goto u
	}
	a9 = -1
v:
	ba = a9
w:
	if ba < 0 {
		H = ay
		goto a
	}
	bH = *I(p.Add(a, v(u(l0))+76))
	bb = bH
x:
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if b == bb {
		H = bc
		goto a
	}
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	H = base.F64_sub(bc, bI)
a:
	return H
l:
	ab = az
	ac = aa
y:
	ad = i(u(ab) >> 1)
	h = ac + ad<<6
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if aA != aB {
		goto z
	}
	bd = *I(p.Add(a, v(u(l1))+4))
	J = 8
	K = 9
	be = base.I32_div_s(bd+J, K)
	bf = *I(p.Add(a, v(u(h))+4))
	bg = base.I32_div_s(bf+J, K)
	aC = *I(p.Add(a, u(l1)))
	aD = base.I32_div_s(aC+J, K)
	aE = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aF = *I(p.Add(a, u(h)))
	aG = base.I32_div_s(aF+J, K)
	ae = w + aG<<(uint(aE)%32)
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bh != 0 {
		c = w
		af = aG
		goto A
	}
	if aF < 1 {
		L = w
		goto g
	}
	j = w + 4
B:
	if u(ae) <= u(j) {
		L = j
		goto g
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if bi == 0 {
		j = j + 4
		goto B
	}
	L = j
g:
	c = L
	af = (ae - L) >> 2
A:
	ag = t + aD<<(uint(aE)%32)
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bj != 0 {
		ah = aD
		e = t
		goto C
	}
	if aC < 1 {
		N = t
		goto h
	}
	k = t + 4
D:
	if u(ag) <= u(k) {
		N = k
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if bk == 0 {
		k = k + 4
		goto D
	}
	N = k
h:
	ah = (ag - N) >> 2
	e = N
C:
	if ah <= af {
		goto E
	}
	al = 1
i:
	aP = al
F:
	bq = i(*B(p.Add(a, v(u(h))+12)))
	if bq == aP {
		goto G
	}
	aQ = -1
H:
	aR = aQ
I:
	am = i(u(aR) >> 31)
J:
	if am != 0 {
		goto K
	}
	an = ac
L:
	if am != 0 {
		goto M
	}
	ao = ad
N:
	if ao != 0 {
		ab = ao
		ac = an
		goto y
	}
	br = *I(p.Add(a, v(u(l0))+80))
	bs = *I(p.Add(a, v(u(l0))+76))
	ap = bs
	aS = br
	b = an
	goto m
z:
	am = base.B2i32(u(aB) < u(aA))
	goto J
E:
	if ah != af {
		goto j
	}
	ai = bg<<2 + -4
O:
	l = ae + ai
	aH = base.B2i32(u(l) < u(c))
	if u(l) < u(c) {
		goto P
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if bl == 0 {
		ai = ai + -4
		goto O
	}
P:
	aj = be<<2 + -4
Q:
	n = ag + aj
	aI = base.B2i32(u(n) < u(e))
	if u(n) < u(e) {
		goto R
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bm == 0 {
		aj = aj + -4
		goto Q
	}
R:
	if u(c) <= u(l) {
		goto S
	}
	P = c
	Q = e
	R = aH
	z = aI
b:
	if R != 0 {
		goto T
	}
	if z != 0 {
		goto j
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aN = P
	aO = bo
U:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	al = base.B2i32(bp < aO)
	goto i
j:
	aP = 0
	goto F
T:
	if z != 0 {
		goto V
	}
	al = 1
	goto i
S:
	if u(n) < u(e) {
		P = c
		Q = e
		R = aH
		z = aI
		goto b
	}
	O = c
	ak = e
W:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if bn != aJ {
		aN = O
		aO = aJ
		goto U
	}
	aK = 4
	x = ak + aK
	aL = base.B2i32(u(n) < u(x))
	y = O + aK
	aM = base.B2i32(u(l) < u(y))
	if u(l) < u(y) {
		P = y
		Q = x
		R = aM
		z = aL
		goto b
	}
	if u(x) <= u(n) {
		O = y
		ak = x
		goto W
	}
	P = y
	Q = x
	R = aM
	z = aL
	goto b
V:
	aR = 0
	goto I
G:
	aQ = 1
	goto H
K:
	an = h + 64
	goto L
M:
	ao = ab + (ad ^ -1)
	goto N
n:
	if u(aU) < u(aT) {
		H = ay
		goto a
	}
	bb = ap
	goto x
s:
	if at != ar {
		goto k
	}
	au = bw<<2 + -4
X:
	r = aq + au
	a0 = base.B2i32(u(r) < u(f))
	if u(r) < u(f) {
		goto Y
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bB == 0 {
		au = au + -4
		goto X
	}
Y:
	av = bu<<2 + -4
Z:
	s = as + av
	a1 = base.B2i32(u(s) < u(g))
	if u(s) < u(g) {
		goto aa
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if bC == 0 {
		av = av + -4
		goto Z
	}
aa:
	if u(f) <= u(r) {
		goto ab
	}
	X = f
	Y = g
	Z = a0
	G = a1
c:
	if Z != 0 {
		goto ac
	}
	if G != 0 {
		goto k
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	a6 = X
	a7 = bE
ad:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	ax = base.B2i32(bF < a7)
	goto f
k:
	a8 = 0
	goto t
ac:
	if G != 0 {
		goto ae
	}
	ax = 1
	goto f
ab:
	if u(s) < u(g) {
		X = f
		Y = g
		Z = a0
		G = a1
		goto c
	}
	W = f
	aw = g
af:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	if bD != a2 {
		a6 = W
		a7 = a2
		goto ad
	}
	a3 = 4
	E = aw + a3
	a4 = base.B2i32(u(s) < u(E))
	F = W + a3
	a5 = base.B2i32(u(r) < u(F))
	if u(r) < u(F) {
		X = F
		Y = E
		Z = a5
		G = a4
		goto c
	}
	if u(E) <= u(s) {
		W = F
		aw = E
		goto af
	}
	X = F
	Y = E
	Z = a5
	G = a4
	goto c
ae:
	ba = 0
	goto w
u:
	a9 = 1
	goto v
}
func Fn19032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19033(m, l0, l0+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19035(m, l0, l0+20, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19038(m, l0, l0+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19040(m, l0, l0+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19042(m, l0, l0+40, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, l, n, o, q, h, b, r, s, t, w, x, y, k, c i
	var z, A, B, C, e i
	var E d
	var F j
	f = m.G0
	g = 1
	l = Fn19046(m, l0, l0+56, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	h = 16
	b = Fn52206(m, h, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	*I(p.Add(a, u(b))) = 10035608
	*I(p.Add(a, v(u(b))+4)) = 0
d:
	t = Fn28843(m, l1, (q-o)>>2, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = g
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+8))
	y = *I(p.Add(a, v(u(l1))+12))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	k = 16
	c = Fn52206(m, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
	*I(p.Add(a, u(c))) = 9823668
	*I(p.Add(a, v(u(c))+4)) = 0
f:
	B = Fn28843(m, l1, (y-x)>>2, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
b:
	return e
a:
	return 0
c:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = f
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
func Fn19455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, o, q, F, G i
	var c, g, r, H, s, t, K, h i
	var f, L, w j
	x = m.G0
	d = x - 32
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	l = *I(p.Add(a, v(u(l3))+24))
	if k == l {
		goto a
	}
	if u(k-l) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 184, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	D = *I(p.Add(a, v(u(l3))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D+E<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = G
	H = 8
	*B(p.Add(a, v(u(c))+98)) = b(H)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	L = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	w = L * 21
	if base.I32_wrap_i64(j(v(w)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(w)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10083432
	K = 1
	*B(p.Add(a, v(u(c))+107)) = b(K)
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, h, r, s, k, l, t, n, w, x, e, y, d, z, g i
	var f i
	var o j
	q = m.G0
	c = q - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	k = r - s
	if 2 < u(k) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l
b:
	m.G0 = c + 48
	return f
d:
	if k&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = h
	n = 0
	Fn52178(m, 1582, n, c+16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = n
		goto b
	}
a:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	d = Fn17305(m, e, l1, c+24, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(g)
	*I(p.Add(a, v(u(d))+952)) = g
	*I(p.Add(a, v(u(d))+948)) = 15060140
	*J(p.Add(a, v(u(d))+940)) = 0
	*B(p.Add(a, v(u(d))+132)) = b(g)
	*I(p.Add(a, u(d))) = 10021148
	f = e
	goto b
}
func Fn19563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, h, r, s, k, l, t, n, w, x, e, y, d, z, g i
	var f i
	var o j
	q = m.G0
	c = q - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	k = r - s
	if 2 < u(k) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l
b:
	m.G0 = c + 48
	return f
d:
	if k&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = h
	n = 0
	Fn52178(m, 1582, n, c+16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = n
		goto b
	}
a:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	d = Fn17305(m, e, l1, c+24, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(g)
	*I(p.Add(a, v(u(d))+952)) = g
	*I(p.Add(a, v(u(d))+948)) = 15060140
	*J(p.Add(a, v(u(d))+940)) = 0
	*B(p.Add(a, v(u(d))+132)) = b(g)
	*I(p.Add(a, u(d))) = 10021936
	f = e
	goto b
}
func Fn19565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, h, r, s, k, l, t, n, w, x, e, y, d, z, g i
	var f i
	var o j
	q = m.G0
	c = q - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	s = *I(p.Add(a, v(u(l3))+24))
	k = r - s
	if 2 < u(k) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = l
b:
	m.G0 = c + 48
	return f
d:
	if k&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = h
	n = 0
	Fn52178(m, 1582, n, c+16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = n
		goto b
	}
a:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 960, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	d = Fn17305(m, e, l1, c+24, c+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(g)
	*I(p.Add(a, v(u(d))+952)) = g
	*I(p.Add(a, v(u(d))+948)) = 15060140
	*J(p.Add(a, v(u(d))+940)) = 0
	*B(p.Add(a, v(u(d))+132)) = b(g)
	*I(p.Add(a, u(d))) = 10022716
	f = e
	goto b
}
func Fn19674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, C, D, E, r, F, G, g, K, L, N, k, s, l, t i
	var w, O, x, P, n, y, Q, R, c, S, d, o, z, T, q i
	var e j
	A = m.G0
	f = A - 32
	m.G0 = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	E = *I(p.Add(a, v(u(l3))+24))
	if D-E == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = C
	r = 0
	Fn52178(m, 1582, r, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = r
b:
	m.G0 = f + 32
	return q
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = Fn9693(m, 296, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		q = g
		goto b
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = e
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	s = L + N<<(uint(k)%32)
	l = *I(p.Add(a, v(u(l3))+24))
	t = 6
	w = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(l)>>(uint(t)%32))&w)), 0, 4)))
	x = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+l&x<<(uint(k)%32))), 0, 4)))
	n = 1
	y = l + n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(y)>>(uint(t)%32))&w)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y&x<<(uint(k)%32))), 0, 4)))
	c = Fn17296(m, g, f+16, P, R)
	a = m.M
	S = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(S)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, u(c))) = 9758276
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = e
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	o = 15060140
	*I(p.Add(a, v(u(c))+264)) = o
	*J(p.Add(a, v(u(c))+256)) = e
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = o
	*J(p.Add(a, v(u(c))+236)) = e
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = o
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(n)
	z = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
	*I(p.Add(a, v(u(c))+172)) = z + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = 2
	*I(p.Add(a, u(c))) = 9747872
	T = 0
	*B(p.Add(a, v(u(c))+132)) = b(T)
	q = g
	goto b
a:
	return 0
}
func Fn20378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var q, r, D, h, e, j, l, f, g, d, s, E, t, w, x, F i
	var y, n, z, o, A, C, a i
	q = 0
	if u(l1+-16) < 4294967287 {
		a = q
		goto a
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r == 0 {
		a = q
		goto a
	}
	D = *I(p.Add(c, base.MemoryEA(m, 36, 15078284, 4)))
	h = 0
	e = r
	j = D
	l = h
	f = 1
	g = h
	d = h
b:
	s = e & 255
	E = i(*B(p.Add(c, base.MemoryEA(m, v(u(j+s)), 1, 1))))
	if E&4 == 0 {
		goto c
	}
	t = 0
	if 2 < g {
		a = t
		goto a
	}
	w = l*10 + base.I32_extend8_s(e) + -48
	if 255 < w {
		a = t
		goto a
	}
	y = j
	n = w
	z = g + 1
	o = d
d:
	if l1 <= f {
		goto e
	}
	A = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0+f)), 0, 1))))
	if A != 0 {
		e = A
		j = y
		l = n
		f = f + 1
		g = z
		d = o
		goto b
	}
e:
	C = 0
	if e&255 == 46 {
		a = C
		goto a
	}
	if o != 3 {
		a = C
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 3, 1))) = b(n)
	a = 1
a:
	return a
f:
	return 0
c:
	x = 0
	if s != 46 {
		a = x
		goto a
	}
	if g == 0 {
		a = x
		goto a
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l2+d)), 0, 1))) = b(l)
	if 2 < d {
		goto f
	}
	F = *I(p.Add(c, k[4]))
	y = F
	n = 0
	z = 0
	o = d + 1
	goto d
}
func Fn20625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, s, l, t, d, w, x, y, z, A, n, g, o, e, c i
	var C, q, D, E, r, F, G, f, H, K, L j
	h = l2 << 3
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 14775925, 1))))
	if s != 1 {
		goto d
	}
	if l0 == 0 {
		goto c
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = base.I64_extend_i32_u(l2)
	if j(v(C)>>(uint(q)%64))&1 == 0 {
		goto c
	}
	D = *J(p.Add(a, v(u(l0))+16))
	e = base.I32_wrap_i64(j(v(D)>>(uint(q)%64))) & 1
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(e)
	c = 1
a:
	return c
d:
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	f = j(1) << (uint(base.I64_extend_i32_u(l2)) % 64)
	if G&f == 0 {
		c = d
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y == 0 {
		c = d
		goto a
	}
	H = *J(p.Add(a, v(u(l0))+24))
	if H&f != 0 {
		o = l0
		goto f
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2<<3)), 14775924, 1))))
	if A != 1 {
		e = 0
		goto b
	}
	n = l0
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if K&f == 0 {
		n = g
		goto g
	}
	o = g
f:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	e = base.B2i32(L&f != 0)
	goto b
c:
	l = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[5]))), 4, 1))))
	if t != 1 {
		c = l
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	r = base.I64_extend_i32_u(l2)
	if j(v(E)>>(uint(r)%64))&1 == 0 {
		c = l
		goto a
	}
	F = *J(p.Add(a, v(u(l1))+16))
	e = base.I32_wrap_i64(j(v(F)>>(uint(r)%64))) & 1
	goto b
e:
	return 0
}
func Fn21976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, c, h, d, z, A, k, C, l, n, D, o, E i
	var e, F, G, H, K, L, N, f, q, r, s, O, g i
	var t j
	w = m.G0
	b = w - 16
	m.G0 = b
	x = Fn13023(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		g = 1
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1752, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 121, 1))))
	if z != 1 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = A & 8192
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6333, 1))))
	if C == 0 {
		goto f
	}
	if k != 0 {
		goto g
	}
	l = 1
h:
	f = l
d:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 8)))
	q = base.I32_wrap_i64(t)
	r = base.I32_wrap_i64(j(v(t) >> 32))
	s = f
i:
	Fn11995(m, l0, q, r, d, 4, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = 0
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	H = Fn24136(m, c, b+8, d, F, G, h, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		g = 1
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	N = *I(p.Add(a, v(u(b))+8))
	q = N
	r = L
	s = e
	goto i
e:
	o = 3
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6333, 1))))
	if E != 0 {
		f = o
		goto d
	}
	e = o
	goto b
f:
	if k != 0 {
		e = 3
		goto b
	}
	n = 1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 13, 1))))
	if D&32 != 0 {
		e = n
		goto b
	}
	f = n
	goto d
g:
	l = 3
	goto h
}
func Fn22080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, h, D, E, F, G, j, l, H, d, n, J, K, L, o i
	var q, r, s, t, N, O, e, f, c, w, g, P, x, Q, y, z i
	var R, A, B i
	C = m.G0
	b = C - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 244, 4)))
	if D != 3 {
		goto e
	}
	E = *I(p.Add(a, v(u(h))+200))
	if E == 1 {
		goto f
	}
e:
	F = Fn22151(m, l1+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if l == 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(j))+4))
	d = H
	n = l << 2
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = Fn20850(m, J, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	o = n + -4
	if o != 0 {
		d = d + 4
		n = o
		goto h
	}
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	r = *I(p.Add(a, v(u(l1))+48))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 200, 4)))
	if s != 0 {
		goto i
	}
	*I(p.Add(a, v(u(r))+200)) = q
j:
	A = 0
	*I(p.Add(a, v(u(l1))+64)) = A
	B = A
k:
	m.G0 = b + 16
	return B
b:
	B = 1
	goto k
a:
	return 0
i:
	if s == q {
		goto j
	}
	t = *I(p.Add(a, v(u(l1))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1756, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	e = 1653
	f = 0
	c = -40
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	if e < g {
		goto c
	}
	if w+g <= e {
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = 2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+(e-g)<<(uint(x)%32)+f<<(uint(x)%32))), 0, 4)))
	z = Q
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = z
	Fn24162(m, t, l0+24, 202486, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	z = 433701
	goto m
c:
	y = c + 4
	if y != 0 {
		f = w + f
		c = y
		goto l
	}
	goto d
	goto d
}
func Fn22694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, b, C, D, c, E, l, F, n, d, G, h, H, o, J, K i
	var L, N, O, P, Q, R, T, U, q, r, e, s, V, t, W, w i
	var f, k, X, x, y, Y, Z, z, aa, ab, ac, ad, ae, af, A, ag i
	var ah, g i
	var ai, aj j
	_, _, _ = G, T, X
	B = m.G0
	b = B - 16
	m.G0 = b
	C = Fn22689(m, l0, l1, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		g = 0
		goto b
	}
	c = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17902004, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = l0 + 4
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 15, 1))))
	G = base.B2i32(d < c)
	if d < c {
		goto c
	}
	h = n
d:
	H = *I(p.Add(a, v(u(l0))+8))
	if d < c {
		goto e
	}
	o = d
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, l, h, h+o<<1, l2+-1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn22665(m, E, i(u(L)>>1), l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto g
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	T = Fn22681(m, R, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = c
b:
	m.G0 = b + 16
	return g
a:
	return 0
g:
	q = 8
	r = b + q
	e = *I(p.Add(a, u(l0)))
	s = 0
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = e + q
	ai = Fn59108(m, V, s, t)
	a = m.M
	W = *I(p.Add(a, v(u(e))+4))
	aj = Fn59109(m, W, s, t)
	a = m.M
	w = base.I32_wrap_i64(ai)
	f = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	X = base.B2i32(k < f)
	if k < f {
		goto h
	}
	x = -1
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = x
	if k < f {
		goto j
	}
	y = -1
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = y
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Z = *I(p.Add(a, v(u(b))+8))
	z = 0
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = Fn22681(m, ab, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		g = z
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+4))
	af = i(*S(p.Add(a, v(u(l0))+15)))
	if af < 0 {
		goto l
	}
	A = n
m:
	ag = Fn22693(m, l0, A+Z, Y, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
	goto b
c:
	h = F
	goto d
e:
	o = H
	goto f
h:
	x = w << (uint(f) % 32)
	goto i
j:
	y = (base.I32_wrap_i64(aj) - w) << 1
	goto k
l:
	A = ae
	goto m
}
func Fn23475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, h, e, f, c, E, F, n, o, G, H, K, d, q i
	var L, N, O, k, r, s, l, t, P, Q, w, R, x, S, g, T i
	var U, V, W, y, X, Y, Z, aa, ab, ac, ad, ae i
	var z, A j
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	h = b + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	z = 32
	A = base.I64_extend_i32_u(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.I64_extend_i32_u(f)<<(uint(z)%64) | A
	c = *I(p.Add(a, v(u(e))+4))
	*J(p.Add(a, u(h))) = base.I64_extend_i32_u(c)<<(uint(z)%64) | A
	if c == f {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	n = 2
	o = E + F<<(uint(n)%32)
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(c)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+c&255<<(uint(n)%32))), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 109, 1))))
	if K != 1 {
		k = c
		goto a
	}
	d = c + 1
c:
	if f == d {
		goto d
	}
	q = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+d&255<<2)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 109, 1))))
	if O != q {
		goto e
	}
	d = d + q
	goto c
f:
	r = D
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if l == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	w = P + Q<<2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	x = *I(p.Add(a, v(u(b))+20))
i:
	S = *I(p.Add(a, v(u(b))+20))
	g = S + 1
	*I(p.Add(a, v(u(b))+20)) = g
	if g == R {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(g)>>6)&67108860)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+g&255<<2)), 0, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 109, 1))))
	if V != 0 {
		goto i
	}
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(x)>>6)&67108860)), 0, 4)))
	y = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+x&255<<(uint(y)%32))), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<(uint(y)%32))), 0, 4)))
	ad = Fn23120(m, l1, 0, ac, b+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto k
	}
	if ad == 0 {
		r = s
		goto g
	}
h:
	m.G0 = b + 32
	return base.B2i32(l != 0)
b:
	goto f
a:
	*I(p.Add(a, v(u(h))+4)) = k
	goto b
e:
	k = d + 0
	goto a
d:
	k = f
	goto a
k:
	return 0
}
func Fn23507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, k, l, f, b, n, o, q, r, s, c, d, t i
	var w, e, x, y, z j
	_ = r
	g = m.G0
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = w&-9007199254740992 | 11
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = e
	*I(p.Add(a, u(l0))) = 10277712
	k = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l0))+4)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l
	f = base.I32_wrap_i64(j(v(e)>>9)) & 1073741823
	if f != 0 {
		b = f
	} else {
		*J(p.Add(a, v(u(l0))+16)) = e&-4947802324481 | 8192
		b = 16
	}
	n = Fn52206(m, b+9, 8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		q = i(m.ExcTag)
		x = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		r = Fn23508(m, l0)
		a = m.M
		s = m.ExcPending
		if s != 0 {
		} else {
			{
				m.ExcTag = u(q)
				m.ExcVals[0] = v(x)
				m.ExcPending = 1
			}
		}
		return 0
	}
	c = n + 9
	*I(p.Add(a, v(u(l0))+8)) = c
	y = *J(p.Add(a, v(u(l1))+16))
	d = base.I32_wrap_i64(j(v(y)>>9)) & 1073741823
	if d == 0 {
		if b == 0 {
		} else {
			base.MemoryFill(m, c, i(0), b)
		}
	} else {
		if d == 0 {
		} else {
			t = *I(p.Add(a, v(u(l1))+8))
			base.MemoryCopy(m, c, t, d)
		}
	}
	z = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = z & -9
	return l0
}
func Fn23551(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, x, y, z, A, c, d, o, q, r, g, h, k, l, s, t i
	var n, a i
	var e, w j
	f = -1
	x = m.G1
	y = *I(p.Add(b, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	z = Fn16390(m, y, 20000, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		a = f
		goto a
	}
	e = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	c = base.I32_wrap_i64(j(v(e)>>9)) & 1073741823
	if e&4398046511104 == 0 {
		goto c
	}
	return c
a:
	return a
b:
	return 0
c:
	if u(c) < 4 {
		a = f
		goto a
	}
	d = *I(p.Add(b, v(u(l0))+8))
	o = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o == 0 {
		a = f
		goto a
	}
	q = d + c
	r = o
	g = d + 4
d:
	h = -1
	k = g + 4
	if u(q) < u(k) {
		a = h
		goto a
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if l == 0 {
		a = h
		goto a
	}
	if u(i(u(q-k)>>4)) < u(l) {
		a = h
		goto a
	}
	s = k + l<<4
	t = r + -1
	if t != 0 {
		r = t
		g = s
		goto d
	}
	n = s - d
	if n == c {
		w = e
		goto e
	}
	w = base.I64_extend_i32_u(n&1073741823)<<9 | e&-4947802324481
e:
	*J(p.Add(b, v(u(l0))+16)) = w | 4398046511104
	a = n
	goto a
}
func Fn24056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, j, e, k, l, n, o i
	f = m.G0
	b = f - 64
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c&16 == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 868289
	Fn52178(m, 1336, 0, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	o = i(*H(p.Add(a, v(u(l0))+4)))
	m.G0 = b + 64
	return base.B2i32(o&3288 != 0)
c:
	if c&8 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l1
	Fn52178(m, 1415, 0, b+32)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto a
	}
b:
	return 0
d:
	if c&64 == 0 {
		goto e
	}
	d = 0
	Fn52178(m, 1445, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto a
e:
	if c&128 == 0 {
		goto f
	}
	e = 0
	Fn52178(m, 1422, e, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	if c&1024 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 785330
	Fn52178(m, 1336, 0, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
g:
	if c&2048 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 889223
	Fn52178(m, 1336, 0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn25502(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, k, l, n, w, x, y, o, e, q, z, r, g, f i
	var s, A, h, C, D, t j
	if l0 == l1 {
		goto b
	}
	d = l0
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 524, 4)))
	k = i(*B(p.Add(a, v(u(d))+488)))
	if k&1 != 0 {
		goto c
	}
	l = 246
	n = 1
	w = k&l | n
	*B(p.Add(a, v(u(d))+488)) = b(w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	y = x&l | n
	*B(p.Add(a, v(u(c))+56)) = b(y)
	o = *I(p.Add(a, v(u(c))+12))
	if o == 0 {
		goto c
	}
	e = o
f:
	if e == d {
		goto d
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 488, 1))))
	if q&9 != 0 {
		goto d
	}
	z = q | 8
	*B(p.Add(a, v(u(e))+488)) = b(z)
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4)))
	if r != 0 {
		e = r
		goto f
	}
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l2 == 0 {
		goto a
	}
	if l1 != g {
		h = 4611686018427387904
		goto g
	}
	s = -1
	A = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 456, 4))))
	h = s<<(uint(A)%64) ^ s
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	if f == 0 {
		goto h
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 8)))
	*J(p.Add(a, v(u(f))+136)) = C | h
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8)))
	*J(p.Add(a, v(u(f))+144)) = D | h
a:
	if g == 0 {
		goto b
	}
	if g != l1 {
		d = g
		goto e
	}
b:
	return
h:
	t = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
	if t == 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+128)) = t | h
	goto a
}
func Fn25648(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, e, n, f, o, q, r, c, s, k, t, w, x i
	var d, g j
	l = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	if u(n-f) < 136 {
		goto a
	}
	*I(p.Add(a, v(u(e))+4)) = f + 136
	c = f
b:
	s = 20
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))) = h(s)
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = k
	*J(p.Add(a, v(u(c))+88)) = -4436860832214679552
	*I(p.Add(a, v(u(c))+48)) = k
	d = 0
	*J(p.Add(a, v(u(c))+40)) = d
	g = 1
	*J(p.Add(a, v(u(c))+32)) = g
	*J(p.Add(a, v(u(c))+24)) = g
	*J(p.Add(a, v(u(c))+16)) = -4616189618054758400
	*J(p.Add(a, v(u(c))+4)) = d
	t = 255
	*B(p.Add(a, v(u(c))+3)) = b(t)
	*J(p.Add(a, v(u(c))+96)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = g
	*J(p.Add(a, v(u(c))+56)) = 4607182418800017408
	*J(p.Add(a, v(u(c))+64)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	w = i(*B(p.Add(a, v(u(c))+2)))
	x = w&252 | 1
	*B(p.Add(a, v(u(c))+2)) = b(x)
	return c
a:
	o = Fn52150(m, e, 136)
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
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn25766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, l, n, c, d, C, h, k, D, E, e, F, o, f, q i
	var r, G, s, t, w, x, y, g, H, z, A i
	var K, L, N, O j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != B {
		g = b
		goto a
	}
	l = b << 1
	n = 20
	if u(n) < u(l) {
		goto b
	}
	c = n
c:
	if u(c) <= u(b) {
		g = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = c << 4
	if u(C-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
e:
	if e == 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+8))
	if F != 0 {
		goto g
	}
	y = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = y
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	H = *I(p.Add(a, v(u(l0))+4))
	z = H + g<<4
	A = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = O
f:
	return
b:
	c = l
	goto c
d:
	D = Fn52150(m, d, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto e
	}
	return
g:
	o = 0
	f = o
	q = o
i:
	r = e + f
	G = *I(p.Add(a, v(u(l0))+4))
	s = G + f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = K
	t = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+t)), 0, 8))) = L
	w = q + 1
	x = *I(p.Add(a, v(u(l0))+8))
	if u(w) < u(x) {
		f = f + 16
		q = w
		goto i
	}
	y = x
	goto h
}
func Fn25869(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, x, n, o, e, d, y, z, b, A, C, D, c, E, F, G i
	var f, H, J, K, L, N, O, P, g, Q, R, h, S, T, U, V i
	var W, X, Y, j, k, q, r, s, t, w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if l != 0 {
		goto b
	}
	w = 0
c:
	return w
b:
	x = *I(p.Add(a, v(u(l0))+76))
	n = 0
	o = l << 2
	e = x
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 676, 4)))
	b = m.T0[z].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 676, 4)))
	c = m.T0[D].(func(*base.Module, i, i) i)(m, d, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 98, 1))))
	if G == 5 {
		goto e
	}
	f = F
f:
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 84, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		g = f
		goto g
	}
	N = *I(p.Add(a, v(u(b))+44))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 88, 4)))
	P = base.I32_div_u_s(f, O)
	g = P
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if R == 5 {
		goto h
	}
	h = Q
i:
	S = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 84, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		j = h
		goto j
	}
	W = *I(p.Add(a, v(u(c))+44))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 88, 4)))
	Y = base.I32_div_u_s(h, X)
	j = Y
j:
	if u(j) < u(g) {
		goto k
	}
	k = j
l:
	q = 4096
	if u(k) < u(q) {
		goto m
	}
	r = q
n:
	s = r + n
	t = o + -4
	if t != 0 {
		n = s
		o = t
		e = e + 4
		goto d
	}
	w = s
	goto c
a:
	return 0
e:
	f = 22
	goto f
h:
	h = 22
	goto i
k:
	k = g
	goto l
m:
	r = k
	goto n
}
func Fn25943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, l, n, c, d, C, h, k, D, E, e, F, o, f, q i
	var r, G, s, t, w, x, y, g, H, z, A i
	var K, L, N, O j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != B {
		g = b
		goto a
	}
	l = b << 1
	n = 20
	if u(n) < u(l) {
		goto b
	}
	c = n
c:
	if u(c) <= u(b) {
		g = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = c << 4
	if u(C-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
e:
	if e == 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(l0))+8))
	if F != 0 {
		goto g
	}
	y = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = y
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	H = *I(p.Add(a, v(u(l0))+4))
	z = H + g<<4
	A = 8
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z+A)), 0, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = O
f:
	return
b:
	c = l
	goto c
d:
	D = Fn52150(m, d, k)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		e = D
		goto e
	}
	return
g:
	o = 0
	f = o
	q = o
i:
	r = e + f
	G = *I(p.Add(a, v(u(l0))+4))
	s = G + f
	K = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = K
	t = 8
	L = *J(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+t)), 0, 8))) = L
	w = q + 1
	x = *I(p.Add(a, v(u(l0))+8))
	if u(w) < u(x) {
		f = f + 16
		q = w
		goto i
	}
	y = x
	goto h
}
func Fn25978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, q, r, s, t, w, x, y, z, A, B, C, D, f, g i
	var c, h, E, F, G, j, H, J, K, L, N, O, P, Q, R, k i
	var l, d, n, S, T, U, b i
	e = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l0, l1, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		b = e
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 12 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 672, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 14 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	g = l0 + 164
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = base.B2i32(c != f)
	if c == f {
		b = h
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	F = Fn25978(m, E, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = c
		goto d
	}
	b = h
b:
	return b
a:
	return 0
c:
	j = 0
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 116, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 12 {
		b = j
		goto b
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 672, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 15 {
		b = j
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	l = l0 + 164
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = base.B2i32(d == k)
	if d == k {
		b = n
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	T = Fn25978(m, S, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		l = d
		goto e
	}
	b = n
	goto b
}
func Fn25999(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, b, c, y, o, q, d, e, z, h, j, A, B, C, f i
	var k, D, l, n, r, E, s, t, g, F i
	w = m.G0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 4)))
	if c != y {
		g = c
		goto a
	}
	o = c << 1
	q = 20
	if u(q) < u(o) {
		goto b
	}
	d = q
c:
	if u(d) <= u(c) {
		g = c
		goto a
	}
	e = *I(p.Add(a, v(u(b))+132))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	j = d << 2
	if u(z-h) < u(j) {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = h + j
	f = h
e:
	if f == 0 {
		goto f
	}
	k = *I(p.Add(a, v(u(b))+140))
	if k == 0 {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+136))
	l = D
	n = f
	r = k
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = E
	s = 4
	t = r + -1
	if t != 0 {
		l = l + s
		n = n + s
		r = t
		goto h
	}
g:
	*I(p.Add(a, v(u(b))+144)) = d
	*I(p.Add(a, v(u(b))+136)) = f
	g = k
a:
	*I(p.Add(a, v(u(b))+140)) = g + 1
	F = *I(p.Add(a, v(u(b))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+g<<2)), 0, 4))) = x
f:
	return l0
b:
	d = o
	goto c
d:
	A = Fn52150(m, e, j)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	return 0
}
func Fn26177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S i
	Fn26176(m, l0, l1, l2, l3)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	e = Fn9694(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9694(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = Fn9471(m, e, g)
	a = m.M
	if -1 < j {
		goto b
	}
	k = *I(p.Add(a, u(l3)))
	l = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = l
	*I(p.Add(a, u(l4))) = k
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = *I(p.Add(a, u(l3)))
	q = Fn9694(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9694(m, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9471(m, q, s)
	a = m.M
	if -1 < w {
		goto b
	}
	x = *I(p.Add(a, u(l2)))
	y = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = y
	*I(p.Add(a, u(l3))) = x
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, u(l2)))
	B = Fn9694(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9694(m, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9471(m, B, D)
	a = m.M
	if -1 < F {
		goto b
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = H
	*I(p.Add(a, u(l2))) = G
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	K = *I(p.Add(a, u(l1)))
	L = Fn9694(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9694(m, J)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9471(m, L, O)
	a = m.M
	if -1 < Q {
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = S
	*I(p.Add(a, u(l1))) = R
b:
	return
a:
	return
}
func Fn26181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, b, c, t, d, e, w, x, y, h, z, k, A, B, f, g i
	var C, D, E, l, F, n, G, o, q, r i
	var H j
	s = m.G0
	b = s - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = c + 4
	e = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 256, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, e, l0-l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		d = d + 4
		e = h
		goto c
	}
	z = *I(p.Add(a, v(u(l3))+48))
	k = m.T0[z].(func(*base.Module, i, i, i) i)(m, l3, l4, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(c)))
	f = c + 4
	g = B
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 256, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, g, l2-l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l != 0 {
		f = f + 4
		g = l
		goto d
	}
	if k != 0 {
		o = k
		q = b + 8
		goto b
	}
	F = *I(p.Add(a, v(u(l3))+48))
	n = m.T0[F].(func(*base.Module, i, i, i) i)(m, l3, l5, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		o = n
		q = l6
		goto b
	}
	r = 0
e:
	m.G0 = b + 16
	return r
a:
	return 0
b:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 184, 8))) = H
	r = o
	goto e
}
func Fn27348(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, f, s, t, w, x, y, z, A, C, g, D, d, h, E i
	var e, c, F, G, j, H, k, J, K, l, n, L, N, O, o, P i
	var Q, R, T, U, V, W, X i
	_ = Q
	q = m.G0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	Fn27343(m, f, t, x, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 192, 1))))
	if D&4 == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if G < 0 {
		goto c
	}
	j = c
d:
	H = *I(p.Add(a, v(u(l0))+24))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	l = 1
	n = Fn23980(m, e, j, J, K, l, l, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if n != 0 {
		goto e
	}
	N = *I(p.Add(a, u(c)))
	O = i(*S(p.Add(a, v(u(c))+11)))
	if O < 0 {
		goto f
	}
	o = c
g:
	P = *I(p.Add(a, u(d)))
	Q = Fn23928(m, e, g, o, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))) = b(X)
	return l0
a:
	return l0
e:
	U = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6331, 1))) = b(U)
	V = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 544, 4))) = V
	goto a
b:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = F
	goto d
f:
	o = N
	goto g
h:
	return 0
}
func Fn27419(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, E, F, G, H, c, J, K, k, l, L, d, N, O, P, Q i
	var h, R, S, T, U, n, o, V, W, e, q, X, Y, Z, r, s i
	var t, f, w, x, aa, ab, y, g, ac, ad, ae, z, A, C, D, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 1 {
		h = b
		goto c
	}
	c = b
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	k = 2
	l = *I(p.Add(a, v(u(c))+36))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(J+K<<(uint(k)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L+l&255<<(uint(k)%32))), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 1 {
		c = d
		goto d
	}
	h = d
c:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 2 < u(T+-2) {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if n == o {
		j = 0
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+64))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = n
	q = 0
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(V+W<<2+i(u(e)>>6)&67108860)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+e&255<<2)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 109, 1))))
	r = 1
	s = q + (Z ^ r)
	t = e + r
	if o != t {
		e = t
		q = s
		goto f
	}
	j = s
b:
	return j
a:
	return 0
e:
	f = *I(p.Add(a, v(u(l0))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	if w == x {
		D = 0
		goto g
	}
	aa = *I(p.Add(a, v(u(f))+32))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	y = 0
	g = w
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab<<2+i(u(g)>>6)&67108860)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+g&255<<2)), 0, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 109, 1))))
	z = 1
	A = y + (ae ^ z)
	C = g + z
	if x != C {
		y = A
		g = C
		goto h
	}
	D = A
g:
	j = D
	goto b
}
func Fn27759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, q, r, s, t, c, k, w, d, x, y, z, l, n, A, C i
	var e, o, D, E, f, F, G, b i
	var g j
	_, _, _ = A, D, F
	h = 1
	q = Fn27748(m, l1, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = h
		goto b
	}
	s = Fn27625(m, l0, l1, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = h
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1784, 1))))
	k = *I(p.Add(a, v(u(l1))+1180))
	if k == 0 {
		goto d
	}
	if g != 0 {
		goto e
	}
	Fn45656(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+1180))
	if d == 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	m.T0[y].(func(*base.Module, i))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	l = 0
	*I(p.Add(a, v(u(l1))+1180)) = l
	return l
b:
	return b
a:
	return 0
c:
	f = 0
	F = Fn24115(m, l1, 1231, f, 1, 1258989, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = f
	goto b
d:
	if c&1 != 0 {
		goto g
	}
	if g == 0 {
		goto c
	}
g:
	e = 0
	if c&255 == e {
		b = e
		goto b
	}
	if g != 0 {
		b = e
		goto b
	}
	o = 0
	D = Fn24115(m, l1, 1231, o, 1, 1258923, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
e:
	if c&1 != 0 {
		goto c
	}
	n = 0
	A = Fn24115(m, l1, 1231, n, 1, 1358131, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
}
func Fn28130(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, l, f, n, o, q, r, s, t, w, x, y, z, A, c i
	var C, D, E, g, F, G, d i
	var K, L, N, O, P j
	e = 1
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 340, 4)))
	q = Fn28131(m, f, o, l0+1148)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		d = e
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+100))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 344, 4)))
	w = Fn28131(m, f, t, l0+1164)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+100))
	z = Fn28131(m, f, y+348, l0+1180)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		d = e
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+100))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1088, 8))) = K
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1096, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1104, 8))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1112, 8))) = O
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1692, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1129, 2))) = h(C)
	D = i(*B(p.Add(a, v(u(c))+1688)))
	*B(p.Add(a, v(u(l0))+1128)) = b(D)
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1694, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1131, 1))) = b(E)
	P = *J(p.Add(a, v(u(c))+152))
	*J(p.Add(a, v(u(l0))+1120)) = P
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1800, 4)))
	if g == 0 {
		goto c
	}
	F = Fn28131(m, f, g+148, l0+1132)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = e
		goto b
	}
c:
	d = 0
b:
	return d
a:
	return 0
}
func Fn28360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, c, f, g, d, h, j, s, k, l, n, o, t, w, q i
	var x, y i
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = l1
	*B(p.Add(a, v(u(l0))+44)) = b(e)
	*I(p.Add(a, v(u(l0))+40)) = e
	*I(p.Add(a, v(u(l0))+36)) = 15060140
	*J(p.Add(a, v(u(l0))+28)) = 0
	*I(p.Add(a, u(l0))) = 10832012
	if -1 < l1 {
		f = 1409995
	} else {
		f = 1409390
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	g = 3600
	d = base.I32_div_s(l1, g)
	h = 31
	j = d >> (uint(h) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d ^ j - j
	s = base.I32_div_s(base.I32_extend16_s(l1-d*g), i(60))
	k = base.I32_extend16_s(s)
	l = k >> (uint(h) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = k ^ l - l
	n = l0 + 4
	o = Fn9423(m, n, 23, 493154, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	w = i(*B(p.Add(a, v(u(l0))+44)))
	if w != 1 {
	} else {
		q = 0
		*I(p.Add(a, v(u(l0))+40)) = q
		*B(p.Add(a, v(u(l0))+44)) = b(q)
		x = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, x)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+40)) = o
	*I(p.Add(a, v(u(l0))+28)) = n
	y = 0
	*B(p.Add(a, v(u(l0))+44)) = b(y)
	*I(p.Add(a, v(u(l0))+32)) = o
	*I(p.Add(a, v(u(l0))+36)) = 15078284
	m.G0 = c + 16
	return l0
}
func Fn28872(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, b, k, l, n, e, o, q, r, s, t, d, w, x, y i
	var z, f, A, B i
	var g, C j
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn52206(m, 24, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = g
	*I(p.Add(a, u(b))) = 10836944
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = n
	e = b + 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	q = *I(p.Add(a, v(u(l0))+8))
	Fn28842(m, e, (o-q)>>2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+8))
	d = t
e:
	if d == s {
		f = b
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = Fn12038(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = d + 4
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	Fn12948(m, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
d:
	f = 0
f:
	m.G0 = c + 16
	return f
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	A = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	Fn12948(m, c+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn29073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, c, C, d, D, E, F, b i
	var G, H, J j
	e = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 252, 4)))
	G = m.T0[g].(func(*base.Module, i) j)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52007(m, base.I32_wrap_i64(G), 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 260, 4)))
	H = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn52007(m, base.I32_wrap_i64(H), 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 268, 4)))
	J = m.T0[w].(func(*base.Module, i) j)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn52007(m, base.I32_wrap_i64(J), 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = m.G1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(C-d) < 16 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = d + 16
	b = d
c:
	if b == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y
	*I(p.Add(a, v(u(b))+8)) = r
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = 10839912
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	return
a:
	return
b:
	D = Fn52150(m, c, 16)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = D
		goto c
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var l u
	a := m.M
	var n, c, o, q, r, g, s, t, w, x, h, y, z, A, j, C i
	var D, E, F, d, G, H, J, e, f, K, L, N, O, P, k i
	_, _, _, _, _ = o, z, H, L, O
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l2
	o = Fn29082(m, l2, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	if r == 1 {
		goto b
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(g)
	k = g
c:
	m.G0 = c + 16
	return k & 1
a:
	return 0
b:
	s = 78161
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(s))
	t = 184
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(t))
	w = 1
	base.AtomicStore32_8(m, l0, i(137), w)
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if x&15 != 0 {
		goto d
	}
	h = 0
	y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if y == h {
		goto e
	}
d:
	z = Fn9547(m, l0, 0)
	a = m.M
e:
	A = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(A))
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(j))
	base.AtomicStore32_8(m, l0, i(137), j)
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(C)
	*I(p.Add(a, v(u(l0))+112)) = 184
	*I(p.Add(a, v(u(l0))+124)) = 78161
	D = Fn29103(m, l0+80, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = D ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(F)
	d = l0 + 28
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G != 0 {
		goto f
	}
	H = Fn9521(m, d, -1)
	a = m.M
g:
	N = 0
	*B(p.Add(a, v(u(l0))+136)) = b(N)
	*I(p.Add(a, v(u(l0))+116)) = 188
	*I(p.Add(a, v(u(l0))+128)) = 78161
	O = Fn9550(m, l0)
	a = m.M
	P = i(*B(p.Add(a, u(l3))))
	k = P ^ 1
	goto c
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if J == 0 {
		goto h
	}
	e = l0 + 36
i:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != K {
		goto i
	}
	L = Fn9368(m, e, 2147483647)
	a = m.M
h:
	goto g
}
func Fn29368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, K, L, r, N, s, O, y, P, Q, e, f, k, g, z i
	var A, c, h, R, S, B, T, U, C, V, l, W, t, n, X, E i
	var o, Y, w, q, Z, F, x i
	var aa, ab d
	var G, ac j
	H = m.G0
	b = H - 32
	m.G0 = b
	aa = Fn29399(m, l0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = aa
	ab = Fn29369(m, l1, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*D(p.Add(a, u(b))) = ab
	r = 16
	N = m.G0
	s = N - r
	m.G0 = s
	O = Fn29441(m, b+r, b, s+15)
	a = m.M
	m.G0 = s + r
	if O == 0 {
		F = 0
		goto c
	}
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = y
	G = 0
	*J(p.Add(a, v(u(b))+16)) = G
	*I(p.Add(a, v(u(b))+8)) = y
	*J(p.Add(a, u(b))) = G
	Fn29400(m, b+16, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Fn29371(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	e = *I(p.Add(a, v(u(b))+20))
	f = *I(p.Add(a, v(u(b))+16))
	k = *I(p.Add(a, v(u(b))+4))
	g = *I(p.Add(a, u(b)))
	if e-f != k-g {
		E = 0
		goto e
	}
	if e == f {
		goto f
	}
	z = 62 - base.I32_clz((e-f)>>5)<<1
g:
	Fn29789(m, f, e, z, 1)
	a = m.M
	if k == g {
		goto h
	}
	A = 62 - base.I32_clz((k-g)>>5)<<1
i:
	Fn29789(m, g, k, A, 1)
	a = m.M
	c = f
	h = g
j:
	R = base.B2i32(c == e)
	if c == e {
		goto a
	}
	S = Fn29370(m, c, h)
	a = m.M
	if S == 0 {
		goto a
	}
	B = 8
	T = Fn29370(m, c+B, h+B)
	a = m.M
	if T == 0 {
		goto a
	}
	x = 0
	U = Fn29786(m, c+x, h+x)
	a = m.M
	if U == x {
		goto a
	}
	C = 32
	c = c + C
	h = h + C
	goto j
b:
	return 0
c:
	m.G0 = b + 32
	return F
e:
	o = *I(p.Add(a, u(b)))
	if o == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+4)) = o
	Y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, o, Y-o)
	a = m.M
k:
	w = b + 16
	q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if q == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = q
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn9018(m, q, Z-q)
	a = m.M
l:
	F = E
	goto c
d:
	V = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn9018(m, l, W-l)
	a = m.M
m:
	t = b + 16
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if n == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = n
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9018(m, n, X-n)
	a = m.M
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
f:
	z = 0
	goto g
h:
	A = 0
	goto i
o:
	E = R
	goto e
a:
	goto o
}
func Fn29761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, l, O, n, P, o, q, f, r, Q, s, t, w, x, y, z i
	var g, R, A, S, b, T, U, B, k, h, C, V, c, W, X, E i
	var F, G, Y, e, Z, aa, H, I, K, L i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG j
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS d
	N = m.G0
	l = N - 48
	m.G0 = l
	O = m.G0
	n = O - 80
	m.G0 = n
	P = Fn29759(m, l1, l0)
	a = m.M
	o = Fn29759(m, l2, l1)
	a = m.M
	if P != 0 {
		if o == 0 {
			an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = ao
			y = 8
			z = l0 + y
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
			g = l1 + y
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			*J(p.Add(a, u(z))) = aq
			*J(p.Add(a, u(l1))) = an
			*J(p.Add(a, u(g))) = ap
			R = Fn29759(m, l2, l1)
			a = m.M
			if R == 0 {
			} else {
				ar = *J(p.Add(a, u(l1)))
				as = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = as
				at = *J(p.Add(a, u(g)))
				A = l2 + 8
				au = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
				*J(p.Add(a, u(g))) = au
				*J(p.Add(a, u(l2))) = ar
				*J(p.Add(a, u(A))) = at
			}
		} else {
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = ak
			t = 8
			w = l0 + t
			al = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
			x = l2 + t
			am = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
			*J(p.Add(a, u(w))) = am
			*J(p.Add(a, u(l2))) = aj
			*J(p.Add(a, u(x))) = al
		}
	} else {
		if o == 0 {
		} else {
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = ac
			q = 8
			f = l1 + q
			ad = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			r = l2 + q
			ae = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
			*J(p.Add(a, u(f))) = ae
			*J(p.Add(a, u(l2))) = ab
			*J(p.Add(a, u(r))) = ad
			Q = Fn29759(m, l1, l0)
			a = m.M
			if Q == 0 {
			} else {
				af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				ag = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ag
				s = l0 + 8
				ah = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				ai = *J(p.Add(a, u(f)))
				*J(p.Add(a, u(s))) = ai
				*J(p.Add(a, u(l1))) = af
				*J(p.Add(a, u(f))) = ah
			}
		}
	}
	m.G0 = n + 80
	S = m.G0
	b = S - 16
	m.G0 = b
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aH
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, u(b))) = aI
	T = Fn29370(m, b+8, b)
	a = m.M
	if T == 0 {
		aJ = *D(p.Add(a, v(u(b))+8))
		aK = *D(p.Add(a, u(b)))
		B = base.F64_lt(aJ, aK)
	} else {
		U = Fn29770(m, l3, l2)
		a = m.M
		B = U
	}
	m.G0 = b + 16
	if B == 0 {
	} else {
		av = *J(p.Add(a, u(l2)))
		aw = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = aw
		k = 8
		h = l2 + k
		ax = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		C = l3 + k
		ay = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(h))) = ay
		*J(p.Add(a, u(l3))) = av
		*J(p.Add(a, u(C))) = ax
		V = m.G0
		c = V - 16
		m.G0 = c
		aL = *D(p.Add(a, u(l2)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aL
		aM = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*D(p.Add(a, u(c))) = aM
		W = Fn29370(m, c+k, c)
		a = m.M
		if W == 0 {
			aN = *D(p.Add(a, v(u(c))+8))
			aO = *D(p.Add(a, u(c)))
			E = base.F64_lt(aN, aO)
		} else {
			X = Fn29770(m, l2, l1)
			a = m.M
			E = X
		}
		m.G0 = c + 16
		if E == 0 {
		} else {
			az = *J(p.Add(a, u(l1)))
			aA = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = aA
			F = 8
			G = l1 + F
			aB = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
			aC = *J(p.Add(a, u(h)))
			*J(p.Add(a, u(G))) = aC
			*J(p.Add(a, u(l2))) = az
			*J(p.Add(a, u(h))) = aB
			Y = m.G0
			e = Y - 16
			m.G0 = e
			aP = *D(p.Add(a, u(l1)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aP
			aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
			*D(p.Add(a, u(e))) = aQ
			Z = Fn29370(m, e+F, e)
			a = m.M
			if Z == 0 {
				aR = *D(p.Add(a, v(u(e))+8))
				aS = *D(p.Add(a, u(e)))
				H = base.F64_lt(aR, aS)
			} else {
				aa = Fn29770(m, l1, l0)
				a = m.M
				H = aa
			}
			m.G0 = e + 16
			if H == 0 {
			} else {
				aD = *J(p.Add(a, u(l0)))
				aE = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = aE
				I = 8
				K = l0 + I
				aF = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				L = l1 + I
				aG = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
				*J(p.Add(a, u(K))) = aG
				*J(p.Add(a, u(l1))) = aD
				*J(p.Add(a, u(L))) = aF
			}
		}
	}
	m.G0 = l + 48
	return
}
func Fn29844(m *base.Module, l0 int32) {
	a := m.M
	var a9, C, b, ba, E, bb, aj, F, ak, al, am, an, G, o, ao, ap i
	var aq, H, q, ar, as, I, at, au, r, bc, av, K, bd, aw, L, ax i
	var ay, az, aA, N, s, aB, aC, aD, O, t, aE, aF, P, aG, aH, w i
	var be, aI, x, c, y, aJ, aK, h, e, z, aL, aM, k, Q d
	var l, R, f, aN, aO, aP, aQ, S, aR, aS, aT, T, U, V, aU, aV j
	var W, X, A, Y, aW, Z, aX, n, aa, g, aY, aZ, a0, a1, ab, a2 j
	var a3, a4, ac, ad, ae, a5, a6, af, ag, B, ah, a7, ai, a8 j
	a9 = m.G0
	C = 16
	b = a9 - C
	m.G0 = b
	be = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(be)
	*J(p.Add(a, u(b))) = 4614256656552045848
	ba = m.G0
	E = ba - C
	m.G0 = E
	bb = Fn29441(m, b+8, b, E+15)
	a = m.M
	m.G0 = E + C
	if bb != 0 {
		Q = d(3.141592653589793)
		goto c
	}
	aI = d(3.141592653589793)
	x = *D(p.Add(a, u(l0)))
	if base.F64_gt(x, aI) == 0 {
		goto m
	}
	c = base.F64_add(x, d(3.141592653589793))
	y = d(6.283185307179586)
	l = base.I64_reinterpret_f64(y)
	R = l << 1
	if R == 0 {
		goto d
	}
	if base.F64_ne(y, y) != 0 {
		goto d
	}
	f = base.I64_reinterpret_f64(c)
	aj = 2047
	F = base.I32_wrap_i64(j(v(f)>>52)) & aj
	if F != aj {
		goto n
	}
d:
	aJ = base.F64_mul(c, y)
	h = base.F64_div(aJ, aJ)
a:
	*D(p.Add(a, u(l0))) = base.F64_add(h, d(-3.141592653589793))
	*J(p.Add(a, v(u(b))+8)) = -4609115380302729960
	bc = m.G0
	av = 16
	K = bc - av
	m.G0 = K
	bd = Fn29441(m, l0, b+8, K+15)
	a = m.M
	m.G0 = K + av
	if bd != 0 {
		Q = aI
		goto c
	}
e:
	m.G0 = b + 16
	return
c:
	*D(p.Add(a, u(l0))) = Q
	goto e
m:
	if base.F64_lt(x, d(-3.141592653589793)) == 0 {
		goto e
	}
	e = base.F64_add(x, d(-3.141592653589793))
	z = d(6.283185307179586)
	n = base.I64_reinterpret_f64(z)
	aa = n << 1
	if aa == 0 {
		goto f
	}
	if base.F64_ne(z, z) != 0 {
		goto f
	}
	g = base.I64_reinterpret_f64(e)
	aw = 2047
	L = base.I32_wrap_i64(j(v(g)>>52)) & aw
	if L != aw {
		goto o
	}
f:
	aL = base.F64_mul(e, z)
	k = base.F64_div(aL, aL)
b:
	Q = base.F64_add(k, d(3.141592653589793))
	goto c
n:
	aN = f << 1
	if v(R) < v(aN) {
		goto p
	}
	if aN == R {
		goto q
	}
	aK = c
r:
	h = aK
	goto a
p:
	ak = base.I32_wrap_i64(j(v(l)>>52)) & 2047
	if F != 0 {
		goto s
	}
	al = 0
	aO = f << 12
	if aO < 0 {
		G = al
		goto t
	}
	aP = aO
	am = al
u:
	an = am + -1
	aQ = aP << 1
	if -1 < aQ {
		aP = aQ
		am = an
		goto u
	}
	G = an
t:
	S = f << (uint(base.I64_extend_i32_u(1-G)) % 64)
	o = G
v:
	if ak != 0 {
		goto w
	}
	ao = 0
	aR = l << 12
	if aR < 0 {
		H = ao
		goto x
	}
	aS = aR
	ap = ao
y:
	aq = ap + -1
	aT = aS << 1
	if -1 < aT {
		aS = aT
		ap = aq
		goto y
	}
	H = aq
x:
	T = l << (uint(base.I64_extend_i32_u(1-H)) % 64)
	q = H
z:
	if o <= q {
		W = S
		I = o
		goto g
	}
	U = S
	ar = o
A:
	V = U - T
	if V < 0 {
		aU = U
		goto h
	}
	if V != 0 {
		aU = V
		goto h
	}
	h = base.F64_mul(c, d(0))
	goto a
q:
	aK = base.F64_mul(c, d(0))
	goto r
s:
	S = f&4503599627370495 | 4503599627370496
	o = F
	goto v
w:
	T = l&4503599627370495 | 4503599627370496
	q = ak
	goto z
g:
	X = W - T
	if X < 0 {
		A = W
		goto i
	}
	if X != 0 {
		A = X
		goto i
	}
	h = base.F64_mul(c, d(0))
	goto a
B:
	W = aV
	I = q
	goto g
h:
	aV = aU << 1
	as = ar + -1
	if q < as {
		U = aV
		ar = as
		goto A
	}
	goto B
i:
	if v(A) <= 4503599627370495 {
		goto C
	}
	r = I
	Z = A
D:
	if r < 1 {
		goto E
	}
	aX = Z + -4503599627370496 | base.I64_extend_i32_u(r)<<52
F:
	h = base.F64_reinterpret_i64(aX | f&j(-9223372036854775807-1))
	goto a
C:
	Y = A
	at = I
G:
	au = at + -1
	aW = Y << 1
	if v(Y) < 2251799813685248 {
		Y = aW
		at = au
		goto G
	}
	r = au
	Z = aW
	goto D
E:
	aX = j(v(Z) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
	goto F
o:
	aY = g << 1
	if v(aa) < v(aY) {
		goto H
	}
	if aY == aa {
		goto I
	}
	aM = e
J:
	k = aM
	goto b
H:
	ax = base.I32_wrap_i64(j(v(n)>>52)) & 2047
	if L != 0 {
		goto K
	}
	ay = 0
	aZ = g << 12
	if aZ < 0 {
		N = ay
		goto L
	}
	a0 = aZ
	az = ay
M:
	aA = az + -1
	a1 = a0 << 1
	if -1 < a1 {
		a0 = a1
		az = aA
		goto M
	}
	N = aA
L:
	ab = g << (uint(base.I64_extend_i32_u(1-N)) % 64)
	s = N
N:
	if ax != 0 {
		goto O
	}
	aB = 0
	a2 = n << 12
	if a2 < 0 {
		O = aB
		goto P
	}
	a3 = a2
	aC = aB
Q:
	aD = aC + -1
	a4 = a3 << 1
	if -1 < a4 {
		a3 = a4
		aC = aD
		goto Q
	}
	O = aD
P:
	ac = n << (uint(base.I64_extend_i32_u(1-O)) % 64)
	t = O
R:
	if s <= t {
		af = ab
		P = s
		goto j
	}
	ad = ab
	aE = s
S:
	ae = ad - ac
	if ae < 0 {
		a5 = ad
		goto k
	}
	if ae != 0 {
		a5 = ae
		goto k
	}
	k = base.F64_mul(e, d(0))
	goto b
I:
	aM = base.F64_mul(e, d(0))
	goto J
K:
	ab = g&4503599627370495 | 4503599627370496
	s = L
	goto N
O:
	ac = n&4503599627370495 | 4503599627370496
	t = ax
	goto R
j:
	ag = af - ac
	if ag < 0 {
		B = af
		goto l
	}
	if ag != 0 {
		B = ag
		goto l
	}
	k = base.F64_mul(e, d(0))
	goto b
T:
	af = a6
	P = t
	goto j
k:
	a6 = a5 << 1
	aF = aE + -1
	if t < aF {
		ad = a6
		aE = aF
		goto S
	}
	goto T
l:
	if v(B) <= 4503599627370495 {
		goto U
	}
	w = P
	ai = B
V:
	if w < 1 {
		goto W
	}
	a8 = ai + -4503599627370496 | base.I64_extend_i32_u(w)<<52
X:
	k = base.F64_reinterpret_i64(a8 | g&j(-9223372036854775807-1))
	goto b
U:
	ah = B
	aG = P
Y:
	aH = aG + -1
	a7 = ah << 1
	if v(ah) < 2251799813685248 {
		ah = a7
		aG = aH
		goto Y
	}
	w = aH
	ai = a7
	goto V
W:
	a8 = j(v(ai) >> (uint(base.I64_extend_i32_u(1-w)) % 64))
	goto X
}
func Fn30020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, J, b, r, k, s, c, l, n, K, e, o, L, f, t, N i
	var w, g, x, O, y, h, j i
	var P, Q, R, z, A, B, S, T, U, V, W, C, X, Y, Z, E d
	var F, aa, ab, G, ac, ad, ae, H, I d
	q = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, v(u(b))+16)) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(b))+8)) = R
	r = b + 24
	k = b + 16
	s = b + 8
	c = 1
	z = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_ge(z, A)^c|(base.F64_le(z, B)^c) != c {
		l = c
	} else {
		if base.F64_ge(base.F64_sub(B, A), d(6.283185307179586)) != 0 {
			l = c
		} else {
			S = Fn29993(m, k, r)
			a = m.M
			T = *D(p.Add(a, u(k)))
			U = *D(p.Add(a, u(s)))
			l = base.F64_le(base.F64_add(S, T), U)
		}
	}
	if l != 0 {
		j = q
	} else {
		switch l0 + 1 {
		case 0:
			t = 8
			N = m.G0
			w = 16
			g = N - w
			m.G0 = g
			aa = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			ab = *D(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_sub(aa, ab)
			Fn29844(m, g+t)
			a = m.M
			G = *D(p.Add(a, v(u(g))+8))
			m.G0 = g + w
			ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
			*D(p.Add(a, u(b))) = ac
			x = 8
			O = m.G0
			y = 16
			h = O - y
			m.G0 = h
			ad = *D(p.Add(a, u(b)))
			ae = *D(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_sub(ad, ae)
			Fn29844(m, h+x)
			a = m.M
			H = *D(p.Add(a, v(u(h))+8))
			m.G0 = h + y
			I = d(0)
			j = base.F64_le(G, H) & (base.F64_gt(G, I) & base.F64_ge(H, I))
		default:
			j = q
		case 2:
			n = 16
			K = m.G0
			e = K - n
			m.G0 = e
			V = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			W = *D(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(V, W)
			Fn29844(m, e+8)
			a = m.M
			C = *D(p.Add(a, v(u(e))+8))
			m.G0 = e + n
			X = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*D(p.Add(a, u(b))) = X
			o = 16
			L = m.G0
			f = L - o
			m.G0 = f
			Y = *D(p.Add(a, u(b)))
			Z = *D(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_sub(Y, Z)
			Fn29844(m, f+8)
			a = m.M
			E = *D(p.Add(a, v(u(f))+8))
			m.G0 = f + o
			F = d(0)
			j = base.F64_le(E, F) & base.F64_le(E, C) & base.F64_lt(C, F)
		}
	}
	m.G0 = b + 32
	return j
}
func Fn30073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var al, b, am, x, ab, an, ao, y, ac, ap, aq, z, ad, ar, as, A i
	var ae, at, au, B, af, av, aw, C, ag, ax, ay, E, ah, az, aA, F i
	var ai, aB, aC, G, aj, aD, aE, H, ak, aF, aG i
	var c, aH, I, J, aI, aJ, aK, aL, h, aM, K, L, aN, aO, aP, aQ d
	var k, e, aR, N, O, aS, aT, aU, aV, l, aW, P, Q, aX, aY, aZ d
	var a0, n, f, a1, R, S, a2, a3, a4, a5, o, g, a6, T, U, a7 d
	var a8, a9, ba, q, bb, V, W, bc, bd, be, bf, r, bg, X, Y, bh d
	var bi, bj, bk, s, t, bl, bm, bn, bo, Z, w, bp, bq, br, bs, aa d
	al = m.G0
	b = al - 80
	m.G0 = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	am = m.G0
	x = am - 16
	m.G0 = x
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		if u(ab) < 2146435072 {
			an = Fn11984(m, c, x)
			a = m.M
			I = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
			J = *D(p.Add(a, u(x)))
			switch an & 3 {
			default:
				aI = Fn11982(m, J, I)
				a = m.M
				h = aI
			case 1:
				aJ = Fn11985(m, J, I, 1)
				a = m.M
				h = base.F64_neg(aJ)
			case 2:
				aK = Fn11982(m, J, I)
				a = m.M
				h = base.F64_neg(aK)
			case 3:
				aL = Fn11985(m, J, I, 1)
				a = m.M
				h = aL
			}
		} else {
			h = base.F64_sub(c, c)
		}
	} else {
		if u(ab) < 1044816030 {
			h = d(1)
		} else {
			aH = Fn11982(m, c, d(0))
			a = m.M
			h = aH
		}
	}
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = h
	ao = m.G0
	y = ao - 16
	m.G0 = y
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		if u(ac) < 2146435072 {
			ap = Fn11984(m, c, y)
			a = m.M
			K = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
			L = *D(p.Add(a, u(y)))
			switch ap & 3 {
			default:
				aN = Fn11985(m, L, K, 1)
				a = m.M
				k = aN
			case 1:
				aO = Fn11982(m, L, K)
				a = m.M
				k = aO
			case 2:
				aP = Fn11985(m, L, K, 1)
				a = m.M
				k = base.F64_neg(aP)
			case 3:
				aQ = Fn11982(m, L, K)
				a = m.M
				k = base.F64_neg(aQ)
			}
		} else {
			k = base.F64_sub(c, c)
		}
	} else {
		if u(ac) < 1045430272 {
			k = c
		} else {
			aM = Fn11985(m, c, d(0), 0)
			a = m.M
			k = aM
		}
	}
	m.G0 = y + 16
	*D(p.Add(a, v(u(b))+64)) = k
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	aq = m.G0
	z = aq - 16
	m.G0 = z
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		if u(ad) < 2146435072 {
			ar = Fn11984(m, e, z)
			a = m.M
			N = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
			O = *D(p.Add(a, u(z)))
			switch ar & 3 {
			default:
				aS = Fn11982(m, O, N)
				a = m.M
				l = aS
			case 1:
				aT = Fn11985(m, O, N, 1)
				a = m.M
				l = base.F64_neg(aT)
			case 2:
				aU = Fn11982(m, O, N)
				a = m.M
				l = base.F64_neg(aU)
			case 3:
				aV = Fn11985(m, O, N, 1)
				a = m.M
				l = aV
			}
		} else {
			l = base.F64_sub(e, e)
		}
	} else {
		if u(ad) < 1044816030 {
			l = d(1)
		} else {
			aR = Fn11982(m, e, d(0))
			a = m.M
			l = aR
		}
	}
	m.G0 = z + 16
	*D(p.Add(a, v(u(b))+56)) = l
	as = m.G0
	A = as - 16
	m.G0 = A
	ae = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ae) {
		if u(ae) < 2146435072 {
			at = Fn11984(m, e, A)
			a = m.M
			P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
			Q = *D(p.Add(a, u(A)))
			switch at & 3 {
			default:
				aX = Fn11985(m, Q, P, 1)
				a = m.M
				n = aX
			case 1:
				aY = Fn11982(m, Q, P)
				a = m.M
				n = aY
			case 2:
				aZ = Fn11985(m, Q, P, 1)
				a = m.M
				n = base.F64_neg(aZ)
			case 3:
				a0 = Fn11982(m, Q, P)
				a = m.M
				n = base.F64_neg(a0)
			}
		} else {
			n = base.F64_sub(e, e)
		}
	} else {
		if u(ae) < 1045430272 {
			n = e
		} else {
			aW = Fn11985(m, e, d(0), 0)
			a = m.M
			n = aW
		}
	}
	m.G0 = A + 16
	*D(p.Add(a, v(u(b))+48)) = n
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	au = m.G0
	B = au - 16
	m.G0 = B
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(af) {
		if u(af) < 2146435072 {
			av = Fn11984(m, f, B)
			a = m.M
			R = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
			S = *D(p.Add(a, u(B)))
			switch av & 3 {
			default:
				a2 = Fn11985(m, S, R, 1)
				a = m.M
				o = a2
			case 1:
				a3 = Fn11982(m, S, R)
				a = m.M
				o = a3
			case 2:
				a4 = Fn11985(m, S, R, 1)
				a = m.M
				o = base.F64_neg(a4)
			case 3:
				a5 = Fn11982(m, S, R)
				a = m.M
				o = base.F64_neg(a5)
			}
		} else {
			o = base.F64_sub(f, f)
		}
	} else {
		if u(af) < 1045430272 {
			o = f
		} else {
			a1 = Fn11985(m, f, d(0), 0)
			a = m.M
			o = a1
		}
	}
	m.G0 = B + 16
	*D(p.Add(a, v(u(b))+40)) = o
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	aw = m.G0
	C = aw - 16
	m.G0 = C
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		if u(ag) < 2146435072 {
			ax = Fn11984(m, g, C)
			a = m.M
			T = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
			U = *D(p.Add(a, u(C)))
			switch ax & 3 {
			default:
				a7 = Fn11985(m, U, T, 1)
				a = m.M
				q = a7
			case 1:
				a8 = Fn11982(m, U, T)
				a = m.M
				q = a8
			case 2:
				a9 = Fn11985(m, U, T, 1)
				a = m.M
				q = base.F64_neg(a9)
			case 3:
				ba = Fn11982(m, U, T)
				a = m.M
				q = base.F64_neg(ba)
			}
		} else {
			q = base.F64_sub(g, g)
		}
	} else {
		if u(ag) < 1045430272 {
			q = g
		} else {
			a6 = Fn11985(m, g, d(0), 0)
			a = m.M
			q = a6
		}
	}
	m.G0 = C + 16
	*D(p.Add(a, v(u(b))+32)) = q
	ay = m.G0
	E = ay - 16
	m.G0 = E
	ah = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(ah) {
		if u(ah) < 2146435072 {
			az = Fn11984(m, f, E)
			a = m.M
			V = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
			W = *D(p.Add(a, u(E)))
			switch az & 3 {
			default:
				bc = Fn11982(m, W, V)
				a = m.M
				r = bc
			case 1:
				bd = Fn11985(m, W, V, 1)
				a = m.M
				r = base.F64_neg(bd)
			case 2:
				be = Fn11982(m, W, V)
				a = m.M
				r = base.F64_neg(be)
			case 3:
				bf = Fn11985(m, W, V, 1)
				a = m.M
				r = bf
			}
		} else {
			r = base.F64_sub(f, f)
		}
	} else {
		if u(ah) < 1044816030 {
			r = d(1)
		} else {
			bb = Fn11982(m, f, d(0))
			a = m.M
			r = bb
		}
	}
	m.G0 = E + 16
	*D(p.Add(a, v(u(b))+24)) = r
	aA = m.G0
	F = aA - 16
	m.G0 = F
	ai = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(ai) {
		if u(ai) < 2146435072 {
			aB = Fn11984(m, g, F)
			a = m.M
			X = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
			Y = *D(p.Add(a, u(F)))
			switch aB & 3 {
			default:
				bh = Fn11982(m, Y, X)
				a = m.M
				s = bh
			case 1:
				bi = Fn11985(m, Y, X, 1)
				a = m.M
				s = base.F64_neg(bi)
			case 2:
				bj = Fn11982(m, Y, X)
				a = m.M
				s = base.F64_neg(bj)
			case 3:
				bk = Fn11985(m, Y, X, 1)
				a = m.M
				s = bk
			}
		} else {
			s = base.F64_sub(g, g)
		}
	} else {
		if u(ai) < 1044816030 {
			s = d(1)
		} else {
			bg = Fn11982(m, g, d(0))
			a = m.M
			s = bg
		}
	}
	m.G0 = F + 16
	*D(p.Add(a, v(u(b))+16)) = s
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aC = m.G0
	G = aC - 16
	m.G0 = G
	aj = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(aj) {
		if u(aj) < 2146435072 {
			aD = Fn11984(m, t, G)
			a = m.M
			bm = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
			bn = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
			bo = Fn11988(m, bm, bn, aD&1)
			a = m.M
			Z = bo
		} else {
			Z = base.F64_sub(t, t)
		}
	} else {
		if u(aj) < 1044381696 {
			Z = t
		} else {
			bl = Fn11988(m, t, d(0), 0)
			a = m.M
			Z = bl
		}
	}
	m.G0 = G + 16
	*D(p.Add(a, v(u(b))+8)) = Z
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	aE = m.G0
	H = aE - 16
	m.G0 = H
	ak = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(ak) {
		if u(ak) < 2146435072 {
			aF = Fn11984(m, w, H)
			a = m.M
			bq = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
			br = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
			bs = Fn11988(m, bq, br, aF&1)
			a = m.M
			aa = bs
		} else {
			aa = base.F64_sub(w, w)
		}
	} else {
		if u(ak) < 1044381696 {
			aa = w
		} else {
			bp = Fn11988(m, w, d(0), 0)
			a = m.M
			aa = bp
		}
	}
	m.G0 = H + 16
	*D(p.Add(a, u(b))) = aa
	aG = Fn30079(m, l0, l2, l4, l6, b+64, b+72, b+40, b+24, b+48, b+56, b+32, b+16, b+8, b, l8, l9)
	a = m.M
	m.G0 = b + 80
	return aG
}
func Fn30199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, c, n, o, q, r, d, b, e, s, t, f, w, x, g, h i
	var k i
	var y, z, A, B, C, D, E, F, G, H, I, K j
	_ = n
	l = m.G0
	c = l - 48
	m.G0 = c
	n = Fn30198(m, l0, l1, l2, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn30197(m, l3, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(l2))) = z
	d = 8
	b = l2 + d
	A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = l3 + d
	B = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = B
	*J(p.Add(a, u(l3))) = y
	*J(p.Add(a, u(e))) = A
	s = Fn30197(m, l2, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	D = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = D
	f = l1 + 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	F = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(f))) = F
	*J(p.Add(a, u(l2))) = C
	*J(p.Add(a, u(b))) = E
	w = Fn30197(m, l1, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	H = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = H
	g = 8
	h = l0 + g
	I = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l1 + g
	K = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = K
	*J(p.Add(a, u(l1))) = G
	*J(p.Add(a, u(k))) = I
b:
	m.G0 = c + 48
	return
a:
	return
}
func Fn30719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29287(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn30720(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn30781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30785(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn30786(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn30787(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn30798(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(24))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(24))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4032
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4032)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*24)*168
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*24)*168
	goto e
j:
	switch x + -1 {
	case 0:
		E = 12
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 168
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 24
	goto a
}
func Fn31021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn31022(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn31045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30785(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31048(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn31049(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn31065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30786(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31109(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn31110(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn31102(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, h, j, k, l, B, C, n, o, D, E, q, r, s i
	var F, G, t, H, c, J, K, d, L, w, N, O, x, P, Q, R i
	var S, T, e, f, U, y, z i
	_ = R
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(170))
	l = h + k<<2
	B = *I(p.Add(a, v(u(l0))+8))
	if B != h {
		goto c
	}
	n = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = base.I32_div_u_s(q, i(170))
	s = o + r<<2
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto e
	}
	t = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = H
a:
	J = *I(p.Add(a, v(u(b))+4))
	if c != J {
		goto g
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	K = *I(p.Add(a, v(u(l0))+4))
	d = K
h:
	L = *I(p.Add(a, v(u(l0))+8))
	w = (L - d) >> 2
	if u(w) < 3 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, N, 4080)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+4))
	x = O + 4
	*I(p.Add(a, v(u(l0))+4)) = x
	d = x
	goto h
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + (j-k*170)*24
	goto d
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = G + (q-r*170)*24
	goto f
i:
	switch w + -1 {
	case 0:
		z = 85
		goto b
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	return
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto l
	}
	T = *I(p.Add(a, v(u(b))+12))
	e = T + 24
	*I(p.Add(a, v(u(b))+12)) = e
	f = *I(p.Add(a, v(u(b))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-U != 4080 {
		c = e
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = f + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = y
	c = y
	goto a
l:
	return
b:
	*I(p.Add(a, v(u(l0))+16)) = z
	goto k
j:
	z = 170
	goto b
}
func Fn31104(m *base.Module, l0 int32) {
	a := m.M
	var D, b, g, h, j, k, E, F, l, n, G, H, o, q, J, K i
	var r, L, N, O, c, d, e, s, P, f, Q, t, R, S, w, x i
	var y, T, z, A, B, C i
	D = m.G0
	b = D - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	E = *I(p.Add(a, v(u(l0))+8))
	if E != h {
		goto b
	}
	l = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = G + H
	q = n + i(u(o)>>2)&1073741820
	J = *I(p.Add(a, v(u(l0))+8))
	if J != n {
		goto d
	}
	r = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = r
	*I(p.Add(a, u(b))) = q
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	O = *I(p.Add(a, v(u(b))+4))
	c = L
	d = N
f:
	e = d
	s = d + -3968
g:
	if e != O {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	P = *I(p.Add(a, v(u(l0))+4))
	f = P
i:
	Q = *I(p.Add(a, v(u(l0))+8))
	t = (Q - f) >> 2
	if u(t) < 3 {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, R, 3968)
	a = m.M
	S = *I(p.Add(a, v(u(l0))+4))
	w = S + 4
	*I(p.Add(a, v(u(l0))+4)) = w
	f = w
	goto i
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = F + j&15*248
	goto c
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = K + o&15*248
	goto e
j:
	switch t + -1 {
	case 0:
		C = 8
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	A = c + 4
	*I(p.Add(a, v(u(b))+8)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	c = A
	d = B
	goto f
h:
	x = 248
	y = e + x
	*I(p.Add(a, v(u(b))+12)) = y
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = s + x
	if T != z {
		e = y
		s = z
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = C
	goto l
k:
	C = 16
	goto a
}
func Fn31559(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn31641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, ah, b, f, ai, aj, ak, al, am, g, E, an, c, P, Q, ao i
	var ap, aq, n, o, q, F, ar, as, R, at, au, G, H, h, K, S i
	var T, av, U, L, k, e, N, r, V, W, X, Y, s, t, aw, ax i
	var w, x, y, Z, ay, az, aa, aA, aB, ab, z, ac, aC, ad, A i
	var ae, af, aD j
	var l, ag, C d
	O = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	ae = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ae
	*J(p.Add(a, v(u(b))+32)) = ae
	*I(p.Add(a, v(u(b))+16)) = O
	af = 0
	*J(p.Add(a, v(u(b))+8)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	f = O
e:
	if u(f) < 2 {
		goto f
	}
	ai = *I(p.Add(a, v(u(b))+48))
	if ai != 0 {
		goto g
	}
	ac = 0
h:
	aC = m.G0
	ad = 16
	A = aC - ad
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 8
	Fn31510(m, A+12)
	a = m.M
	m.G0 = A + ad
	m.G0 = b + 64
	return ac
i:
	aA = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = m.G0
	ab = 16
	z = aB - ab
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 8
	Fn31510(m, z+12)
	a = m.M
	m.G0 = z + ab
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
g:
	g = b + 8
	E = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	P = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	Q = b + 24
	*I(p.Add(a, v(u(c))+4)) = Q
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = P
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn31504(m, ao, ap, c+16)
	a = m.M
	aq = *I(p.Add(a, u(g)))
	n = E
	o = E
	q = aq
	F = E
j:
	ar = *I(p.Add(a, v(u(g))+4))
	as = base.I32_div_s(ar-q, i(80))
	if u(as) <= u(n) {
		goto k
	}
	if n == 0 {
		G = q
		H = F
		goto l
	}
	R = q + o
	at = Fn31505(m, c+4, R+-80, R)
	a = m.M
	au = *I(p.Add(a, u(g)))
	G = au
	H = F + at
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+o+24)), 0, 4))) = H
	n = n + 1
	o = o + 80
	q = G
	F = H
	goto j
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn31650(m, b+8, l3, l3+40+f*104, aj, f, l4, ak, al, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	f = f + 1
	goto e
m:
	h = b + 8
	K = Fn31658(m, l0, h)
	a = m.M
	if K < 1 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	T = *I(p.Add(a, u(h)))
	av = base.I32_div_s(S-T, i(80))
	U = 0
	L = S
	k = T
	e = av
	l = d(0)
	N = U
	r = U
n:
	V = base.I32_div_s(L-k, i(80))
	if u(V) <= u(r) {
		goto c
	}
	W = k + N
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+24)), 0, 4)))
	if K < X {
		goto c
	}
	if X != K {
		w = L
		x = k
		y = e
		C = l
		goto a
	}
	Y = Fn31659(m, l0, W)
	a = m.M
	s = *I(p.Add(a, u(h)))
	t = *I(p.Add(a, v(u(h))+4))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 101, 1))))
	if aw != 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
	ag = *D(p.Add(a, v(u(Y))+48))
	ax = base.I32_div_s(t-s, i(80))
	if e == ax {
		goto o
	}
	if base.F64_lt(ag, l) == 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
o:
	w = t
	x = s
	y = r
	C = ag
a:
	L = w
	k = x
	e = y
	l = C
	N = N + 80
	r = r + 1
	goto n
k:
	m.G0 = c + 32
	goto m
d:
	ac = aa
	goto h
b:
	aa = 0
	goto d
c:
	if e == V {
		goto b
	}
	Z = k + e*80
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = az
	aa = 1
	goto d
}
func Fn31709(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(26))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(26))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -3952
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 3952)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*26)*152
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*26)*152
	goto e
j:
	switch x + -1 {
	case 0:
		E = 13
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 152
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 26
	goto a
}
func Fn31928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30786(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31946(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn31947(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32014(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn32073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, ah, b, f, ai, aj, ak, al, am, g, E, an, c, P, Q, ao i
	var ap, aq, n, o, q, F, ar, as, R, at, au, G, H, h, K, S i
	var T, av, U, L, k, e, N, r, V, W, X, Y, s, t, aw, ax i
	var w, x, y, Z, ay, az, aa, aA, aB, ab, z, ac, aC, ad, A i
	var ae, af, aD j
	var l, ag, C d
	O = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	ae = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ae
	*J(p.Add(a, v(u(b))+32)) = ae
	*I(p.Add(a, v(u(b))+16)) = O
	af = 0
	*J(p.Add(a, v(u(b))+8)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	f = O
e:
	if u(f) < 2 {
		goto f
	}
	ai = *I(p.Add(a, v(u(b))+48))
	if ai != 0 {
		goto g
	}
	ac = 0
h:
	aC = m.G0
	ad = 16
	A = aC - ad
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 8
	Fn31510(m, A+12)
	a = m.M
	m.G0 = A + ad
	m.G0 = b + 64
	return ac
i:
	aA = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = m.G0
	ab = 16
	z = aB - ab
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 8
	Fn31510(m, z+12)
	a = m.M
	m.G0 = z + ab
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
g:
	g = b + 8
	E = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	P = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	Q = b + 24
	*I(p.Add(a, v(u(c))+4)) = Q
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = P
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn31504(m, ao, ap, c+16)
	a = m.M
	aq = *I(p.Add(a, u(g)))
	n = E
	o = E
	q = aq
	F = E
j:
	ar = *I(p.Add(a, v(u(g))+4))
	as = base.I32_div_s(ar-q, i(80))
	if u(as) <= u(n) {
		goto k
	}
	if n == 0 {
		G = q
		H = F
		goto l
	}
	R = q + o
	at = Fn31505(m, c+4, R+-80, R)
	a = m.M
	au = *I(p.Add(a, u(g)))
	G = au
	H = F + at
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+o+24)), 0, 4))) = H
	n = n + 1
	o = o + 80
	q = G
	F = H
	goto j
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn32077(m, b+8, l3, l3+40+f*104, aj, f, l4, ak, al, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	f = f + 1
	goto e
m:
	h = b + 8
	K = Fn32082(m, l0, h)
	a = m.M
	if K < 1 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	T = *I(p.Add(a, u(h)))
	av = base.I32_div_s(S-T, i(80))
	U = 0
	L = S
	k = T
	e = av
	l = d(0)
	N = U
	r = U
n:
	V = base.I32_div_s(L-k, i(80))
	if u(V) <= u(r) {
		goto c
	}
	W = k + N
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+24)), 0, 4)))
	if K < X {
		goto c
	}
	if X != K {
		w = L
		x = k
		y = e
		C = l
		goto a
	}
	Y = Fn32083(m, l0, W)
	a = m.M
	s = *I(p.Add(a, u(h)))
	t = *I(p.Add(a, v(u(h))+4))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 101, 1))))
	if aw != 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
	ag = *D(p.Add(a, v(u(Y))+48))
	ax = base.I32_div_s(t-s, i(80))
	if e == ax {
		goto o
	}
	if base.F64_lt(ag, l) == 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
o:
	w = t
	x = s
	y = r
	C = ag
a:
	L = w
	k = x
	e = y
	l = C
	N = N + 80
	r = r + 1
	goto n
k:
	m.G0 = c + 32
	goto m
d:
	ac = aa
	goto h
b:
	aa = 0
	goto d
c:
	if e == V {
		goto b
	}
	Z = k + e*80
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = az
	aa = 1
	goto d
}
func Fn32350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29287(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32351(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32379(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn31109(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31048(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32416(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32505(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn32563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, ah, b, f, ai, aj, ak, al, am, g, E, an, c, P, Q, ao i
	var ap, aq, n, o, q, F, ar, as, R, at, au, G, H, h, K, S i
	var T, av, U, L, k, e, N, r, V, W, X, Y, s, t, aw, ax i
	var w, x, y, Z, ay, az, aa, aA, aB, ab, z, ac, aC, ad, A i
	var ae, af, aD j
	var l, ag, C d
	O = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	ae = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ae
	*J(p.Add(a, v(u(b))+32)) = ae
	*I(p.Add(a, v(u(b))+16)) = O
	af = 0
	*J(p.Add(a, v(u(b))+8)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	f = O
e:
	if u(f) < 2 {
		goto f
	}
	ai = *I(p.Add(a, v(u(b))+48))
	if ai != 0 {
		goto g
	}
	ac = 0
h:
	aC = m.G0
	ad = 16
	A = aC - ad
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 8
	Fn31510(m, A+12)
	a = m.M
	m.G0 = A + ad
	m.G0 = b + 64
	return ac
i:
	aA = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = m.G0
	ab = 16
	z = aB - ab
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 8
	Fn31510(m, z+12)
	a = m.M
	m.G0 = z + ab
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
g:
	g = b + 8
	E = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	P = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	Q = b + 24
	*I(p.Add(a, v(u(c))+4)) = Q
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = P
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn31504(m, ao, ap, c+16)
	a = m.M
	aq = *I(p.Add(a, u(g)))
	n = E
	o = E
	q = aq
	F = E
j:
	ar = *I(p.Add(a, v(u(g))+4))
	as = base.I32_div_s(ar-q, i(80))
	if u(as) <= u(n) {
		goto k
	}
	if n == 0 {
		G = q
		H = F
		goto l
	}
	R = q + o
	at = Fn31505(m, c+4, R+-80, R)
	a = m.M
	au = *I(p.Add(a, u(g)))
	G = au
	H = F + at
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+o+24)), 0, 4))) = H
	n = n + 1
	o = o + 80
	q = G
	F = H
	goto j
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn32567(m, b+8, l3, l3+40+f*104, aj, f, l4, ak, al, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	f = f + 1
	goto e
m:
	h = b + 8
	K = Fn32572(m, l0, h)
	a = m.M
	if K < 1 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	T = *I(p.Add(a, u(h)))
	av = base.I32_div_s(S-T, i(80))
	U = 0
	L = S
	k = T
	e = av
	l = d(0)
	N = U
	r = U
n:
	V = base.I32_div_s(L-k, i(80))
	if u(V) <= u(r) {
		goto c
	}
	W = k + N
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+24)), 0, 4)))
	if K < X {
		goto c
	}
	if X != K {
		w = L
		x = k
		y = e
		C = l
		goto a
	}
	Y = Fn32573(m, l0, W)
	a = m.M
	s = *I(p.Add(a, u(h)))
	t = *I(p.Add(a, v(u(h))+4))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 101, 1))))
	if aw != 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
	ag = *D(p.Add(a, v(u(Y))+48))
	ax = base.I32_div_s(t-s, i(80))
	if e == ax {
		goto o
	}
	if base.F64_lt(ag, l) == 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
o:
	w = t
	x = s
	y = r
	C = ag
a:
	L = w
	k = x
	e = y
	l = C
	N = N + 80
	r = r + 1
	goto n
k:
	m.G0 = c + 32
	goto m
d:
	ac = aa
	goto h
b:
	aa = 0
	goto d
c:
	if e == V {
		goto b
	}
	Z = k + e*80
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = az
	aa = 1
	goto d
}
func Fn32591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn31048(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31946(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32606(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32651(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn32708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, ah, b, f, ai, aj, ak, al, am, g, E, an, c, P, Q, ao i
	var ap, aq, n, o, q, F, ar, as, R, at, au, G, H, h, K, S i
	var T, av, U, L, k, e, N, r, V, W, X, Y, s, t, aw, ax i
	var w, x, y, Z, ay, az, aa, aA, aB, ab, z, ac, aC, ad, A i
	var ae, af, aD j
	var l, ag, C d
	O = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	ae = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ae
	*J(p.Add(a, v(u(b))+32)) = ae
	*I(p.Add(a, v(u(b))+16)) = O
	af = 0
	*J(p.Add(a, v(u(b))+8)) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = af
	*I(p.Add(a, v(u(b))+24)) = 10841320
	f = O
e:
	if u(f) < 2 {
		goto f
	}
	ai = *I(p.Add(a, v(u(b))+48))
	if ai != 0 {
		goto g
	}
	ac = 0
h:
	aC = m.G0
	ad = 16
	A = aC - ad
	m.G0 = A
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = b + 8
	Fn31510(m, A+12)
	a = m.M
	m.G0 = A + ad
	m.G0 = b + 64
	return ac
i:
	aA = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aB = m.G0
	ab = 16
	z = aB - ab
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = b + 8
	Fn31510(m, z+12)
	a = m.M
	m.G0 = z + ab
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
g:
	g = b + 8
	E = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	P = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = P
	Q = b + 24
	*I(p.Add(a, v(u(c))+4)) = Q
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = P
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = Q
	Fn31504(m, ao, ap, c+16)
	a = m.M
	aq = *I(p.Add(a, u(g)))
	n = E
	o = E
	q = aq
	F = E
j:
	ar = *I(p.Add(a, v(u(g))+4))
	as = base.I32_div_s(ar-q, i(80))
	if u(as) <= u(n) {
		goto k
	}
	if n == 0 {
		G = q
		H = F
		goto l
	}
	R = q + o
	at = Fn31505(m, c+4, R+-80, R)
	a = m.M
	au = *I(p.Add(a, u(g)))
	G = au
	H = F + at
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(G+o+24)), 0, 4))) = H
	n = n + 1
	o = o + 80
	q = G
	F = H
	goto j
f:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn32712(m, b+8, l3, l3+40+f*104, aj, f, l4, ak, al, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	f = f + 1
	goto e
m:
	h = b + 8
	K = Fn32717(m, l0, h)
	a = m.M
	if K < 1 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	T = *I(p.Add(a, u(h)))
	av = base.I32_div_s(S-T, i(80))
	U = 0
	L = S
	k = T
	e = av
	l = d(0)
	N = U
	r = U
n:
	V = base.I32_div_s(L-k, i(80))
	if u(V) <= u(r) {
		goto c
	}
	W = k + N
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+24)), 0, 4)))
	if K < X {
		goto c
	}
	if X != K {
		w = L
		x = k
		y = e
		C = l
		goto a
	}
	Y = Fn32718(m, l0, W)
	a = m.M
	s = *I(p.Add(a, u(h)))
	t = *I(p.Add(a, v(u(h))+4))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 101, 1))))
	if aw != 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
	ag = *D(p.Add(a, v(u(Y))+48))
	ax = base.I32_div_s(t-s, i(80))
	if e == ax {
		goto o
	}
	if base.F64_lt(ag, l) == 0 {
		w = t
		x = s
		y = e
		C = l
		goto a
	}
o:
	w = t
	x = s
	y = r
	C = ag
a:
	L = w
	k = x
	e = y
	l = C
	N = N + 80
	r = r + 1
	goto n
k:
	m.G0 = c + 32
	goto m
d:
	ac = aa
	goto h
b:
	aa = 0
	goto d
c:
	if e == V {
		goto b
	}
	Z = k + e*80
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = az
	aa = 1
	goto d
}
func Fn32758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29299(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32759(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32822(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn32823(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn32824(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn32835(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(24))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(24))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4032
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4032)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*24)*168
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*24)*168
	goto e
j:
	switch x + -1 {
	case 0:
		E = 12
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 168
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 24
	goto a
}
func Fn32948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, J, b, r, k, s, c, l, n, K, e, o, L, f, t, N i
	var w, g, x, O, y, h, j i
	var P, Q, R, z, A, B, S, T, U, V, W, C, X, Y, Z, E d
	var F, aa, ab, G, ac, ad, ae, H, I d
	q = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = P
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(b))+16)) = Q
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 8)))
	*D(p.Add(a, v(u(b))+8)) = R
	r = b + 24
	k = b + 16
	s = b + 8
	c = 1
	z = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_ge(z, A)^c|(base.F64_le(z, B)^c) != c {
		l = c
	} else {
		if base.F64_ge(base.F64_sub(B, A), d(6.283185307179586)) != 0 {
			l = c
		} else {
			S = Fn29993(m, k, r)
			a = m.M
			T = *D(p.Add(a, u(k)))
			U = *D(p.Add(a, u(s)))
			l = base.F64_le(base.F64_add(S, T), U)
		}
	}
	if l != 0 {
		j = q
	} else {
		switch l0 + 1 {
		case 0:
			t = 8
			N = m.G0
			w = 16
			g = N - w
			m.G0 = g
			aa = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			ab = *D(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_sub(aa, ab)
			Fn29844(m, g+t)
			a = m.M
			G = *D(p.Add(a, v(u(g))+8))
			m.G0 = g + w
			ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
			*D(p.Add(a, u(b))) = ac
			x = 8
			O = m.G0
			y = 16
			h = O - y
			m.G0 = h
			ad = *D(p.Add(a, u(b)))
			ae = *D(p.Add(a, base.MemoryEA(m, v(u(b+x)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_sub(ad, ae)
			Fn29844(m, h+x)
			a = m.M
			H = *D(p.Add(a, v(u(h))+8))
			m.G0 = h + y
			I = d(0)
			j = base.F64_le(G, H) & (base.F64_gt(G, I) & base.F64_ge(H, I))
		default:
			j = q
		case 2:
			n = 16
			K = m.G0
			e = K - n
			m.G0 = e
			V = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			W = *D(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = base.F64_sub(V, W)
			Fn29844(m, e+8)
			a = m.M
			C = *D(p.Add(a, v(u(e))+8))
			m.G0 = e + n
			X = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
			*D(p.Add(a, u(b))) = X
			o = 16
			L = m.G0
			f = L - o
			m.G0 = f
			Y = *D(p.Add(a, u(b)))
			Z = *D(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = base.F64_sub(Y, Z)
			Fn29844(m, f+8)
			a = m.M
			E = *D(p.Add(a, v(u(f))+8))
			m.G0 = f + o
			F = d(0)
			j = base.F64_le(E, F) & base.F64_le(E, C) & base.F64_lt(C, F)
		}
	}
	m.G0 = b + 32
	return j
}
func Fn33054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn33055(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn33078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32822(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33081(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn33082(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn33099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32823(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33140(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn33141(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn33133(m *base.Module, l0 int32) {
	a := m.M
	var A, b, g, h, j, k, l, B, C, n, o, D, E, q, r, s i
	var F, G, t, H, c, J, K, d, L, w, N, O, x, P, Q, R i
	var S, T, e, f, U, y, z i
	_ = R
	A = m.G0
	b = A - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(170))
	l = h + k<<2
	B = *I(p.Add(a, v(u(l0))+8))
	if B != h {
		goto c
	}
	n = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = D + E
	r = base.I32_div_u_s(q, i(170))
	s = o + r<<2
	F = *I(p.Add(a, v(u(l0))+8))
	if F != o {
		goto e
	}
	t = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	c = H
a:
	J = *I(p.Add(a, v(u(b))+4))
	if c != J {
		goto g
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	K = *I(p.Add(a, v(u(l0))+4))
	d = K
h:
	L = *I(p.Add(a, v(u(l0))+8))
	w = (L - d) >> 2
	if u(w) < 3 {
		goto i
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9018(m, N, 4080)
	a = m.M
	O = *I(p.Add(a, v(u(l0))+4))
	x = O + 4
	*I(p.Add(a, v(u(l0))+4)) = x
	d = x
	goto h
c:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + (j-k*170)*24
	goto d
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = G + (q-r*170)*24
	goto f
i:
	switch w + -1 {
	case 0:
		z = 85
		goto b
	case 1:
		goto j
	default:
	}
k:
	m.G0 = b + 16
	return
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto l
	}
	T = *I(p.Add(a, v(u(b))+12))
	e = T + 24
	*I(p.Add(a, v(u(b))+12)) = e
	f = *I(p.Add(a, v(u(b))+8))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e-U != 4080 {
		c = e
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = f + 4
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = y
	c = y
	goto a
l:
	return
b:
	*I(p.Add(a, v(u(l0))+16)) = z
	goto k
j:
	z = 170
	goto b
}
func Fn33135(m *base.Module, l0 int32) {
	a := m.M
	var D, b, g, h, j, k, E, F, l, n, G, H, o, q, J, K i
	var r, L, N, O, c, d, e, s, P, f, Q, t, R, S, w, x i
	var y, T, z, A, B, C i
	D = m.G0
	b = D - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = h + i(u(j)>>2)&1073741820
	E = *I(p.Add(a, v(u(l0))+8))
	if E != h {
		goto b
	}
	l = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l
	*I(p.Add(a, u(g))) = k
	n = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	o = G + H
	q = n + i(u(o)>>2)&1073741820
	J = *I(p.Add(a, v(u(l0))+8))
	if J != n {
		goto d
	}
	r = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = r
	*I(p.Add(a, u(b))) = q
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	O = *I(p.Add(a, v(u(b))+4))
	c = L
	d = N
f:
	e = d
	s = d + -3968
g:
	if e != O {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	P = *I(p.Add(a, v(u(l0))+4))
	f = P
i:
	Q = *I(p.Add(a, v(u(l0))+8))
	t = (Q - f) >> 2
	if u(t) < 3 {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, R, 3968)
	a = m.M
	S = *I(p.Add(a, v(u(l0))+4))
	w = S + 4
	*I(p.Add(a, v(u(l0))+4)) = w
	f = w
	goto i
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = F + j&15*248
	goto c
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = K + o&15*248
	goto e
j:
	switch t + -1 {
	case 0:
		C = 8
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	A = c + 4
	*I(p.Add(a, v(u(b))+8)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = B
	c = A
	d = B
	goto f
h:
	x = 248
	y = e + x
	*I(p.Add(a, v(u(b))+12)) = y
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = s + x
	if T != z {
		e = y
		s = z
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = C
	goto l
k:
	C = 16
	goto a
}
func Fn33497(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn33635(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(26))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(26))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -3952
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 3952)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*26)*152
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*26)*152
	goto e
j:
	switch x + -1 {
	case 0:
		E = 13
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 152
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 26
	goto a
}
func Fn33878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32823(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33896(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn33897(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn33964(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn34338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29299(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn34339(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn34366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn34367(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn34390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn33140(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33081(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn34404(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn34489(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn34575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn33081(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33896(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn34590(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn34635(m *base.Module, l0 int32) {
	a := m.M
	var t, b, w, c, l, x, g, h, y, n, o, z, A, C, q, D i
	var d, E, F, G, H, e, f, J, K, L, N, O, P, r, Q, j i
	var k, R, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	b = t
c:
	if b == l0+20 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	c = w
e:
	if c != b+36 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+4))
	if l == 0 {
		goto g
	}
	x = Fn31424(m, l)
	a = m.M
	n = x
h:
	b = n
	goto c
d:
	return
f:
	o = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = A + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(u(q)>>2)&1073741820)), 0, 4)))
	d = D + q&15*248
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if F != 3 {
		goto i
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if G == 3 {
		goto a
	}
i:
	H = *I(p.Add(a, v(u(b))+16))
	e = 0
j:
	if e == 208 {
		goto a
	}
	f = d + e
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f+44)), 0, 4)))
	if J != H {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f+52)), 0, 4)))
	L = *I(p.Add(a, v(u(b))+24))
	if K != L {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 4)))
	O = *I(p.Add(a, v(u(b))+20))
	if N != O {
		goto b
	}
	P = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+128)), 0, 4))) = P
b:
	e = e + 104
	goto j
g:
	g = b
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != y {
		g = h
		goto k
	}
	n = h
	goto h
a:
	r = *I(p.Add(a, v(u(c))+4))
	if r == 0 {
		goto l
	}
	Q = Fn31424(m, r)
	a = m.M
	s = Q
m:
	c = s
	goto e
l:
	j = c
n:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != R {
		j = k
		goto n
	}
	s = k
	goto m
}
func Fn35325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29287(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35327(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35328(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(25))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(25))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4000
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4000)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*25)*160
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*25)*160
	goto e
j:
	switch x + -1 {
	case 0:
		E = 12
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 160
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 25
	goto a
}
func Fn35385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35387(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35388(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35491(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35507(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn35387(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35387(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35526(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35527(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(28))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(28))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4032
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4032)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*28)*144
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*28)*144
	goto e
j:
	switch x + -1 {
	case 0:
		E = 14
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 144
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 28
	goto a
}
func Fn35610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35387(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35612(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn35387(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35630(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35678(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35693(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn35506(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35709(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29299(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35727(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35728(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(25))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(25))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4000
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4000)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*25)*160
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*25)*160
	goto e
j:
	switch x + -1 {
	case 0:
		E = 12
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 160
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 25
	goto a
}
func Fn35784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29352(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35786(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35866(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35881(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29352(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29352(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35898(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35899(m *base.Module, l0 int32) {
	a := m.M
	var F, b, g, h, j, k, l, G, H, n, o, J, K, q, r, s i
	var L, N, t, O, P, Q, c, d, e, w, R, f, S, x, T, U i
	var y, z, A, V, B, C, D, E i
	F = m.G0
	b = F - 16
	m.G0 = b
	g = b + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = base.I32_div_u_s(j, i(28))
	l = h + k<<2
	G = *I(p.Add(a, v(u(l0))+8))
	if G != h {
		goto b
	}
	n = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	*I(p.Add(a, u(g))) = l
	o = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = J + K
	r = base.I32_div_u_s(q, i(28))
	s = o + r<<2
	L = *I(p.Add(a, v(u(l0))+8))
	if L != o {
		goto d
	}
	t = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = t
	*I(p.Add(a, u(b))) = s
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Q = *I(p.Add(a, v(u(b))+4))
	c = O
	d = P
f:
	e = d
	w = d + -4032
g:
	if e != Q {
		goto h
	}
	*I(p.Add(a, v(u(l0))+20)) = 0
	R = *I(p.Add(a, v(u(l0))+4))
	f = R
i:
	S = *I(p.Add(a, v(u(l0))+8))
	x = (S - f) >> 2
	if u(x) < 3 {
		goto j
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9018(m, T, 4032)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+4))
	y = U + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	f = y
	goto i
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = H + (j-k*28)*144
	goto c
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = N + (q-r*28)*144
	goto e
j:
	switch x + -1 {
	case 0:
		E = 14
		goto a
	case 1:
		goto k
	default:
	}
l:
	m.G0 = b + 16
	return
m:
	C = c + 4
	*I(p.Add(a, v(u(b))+8)) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	c = C
	d = D
	goto f
h:
	z = 144
	A = e + z
	*I(p.Add(a, v(u(b))+12)) = A
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = w + z
	if V != B {
		e = A
		w = B
		goto g
	}
	goto m
a:
	*I(p.Add(a, v(u(l0))+16)) = E
	goto l
k:
	E = 28
	goto a
}
func Fn35949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29352(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35951(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn35966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29352(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn35969(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36018(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36033(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29307(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36049(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30786(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn30786(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36187(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn30786(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31048(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36276(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn31048(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn31048(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36319(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn30804(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn30804(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn30804(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn30804(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32823(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn32823(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36361(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn32823(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33081(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36450(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn33081(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn33081(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn36493(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn32841(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn32841(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn32841(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn32841(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn36634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, f, r, s, t, w, x, g, c, y, z, A, C, h, j i
	var E, F, G, k, l, H, J, K, n, o, L i
	var N, O, P, Q, R, S d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	f = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = f + e
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 4))) = t
	x = *I(p.Add(a, v(u(l0))+16))
	g = x + 4
	*I(p.Add(a, v(u(l0))+16)) = g
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		n = g
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+16))
	if A == 0 {
		n = h
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+4))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 168, 4)))
	O = m.T0[F].(func(*base.Module, i, d) d)(m, j, N)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = O
	k = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = k + 8
	l = *I(p.Add(a, v(u(l0))+4))
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 160, 4)))
	Q = m.T0[J].(func(*base.Module, i, d) d)(m, l, P)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = Q
c:
	L = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = L + 8
	return 0
a:
	return 0
b:
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = R
	o = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = o + 8
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = S
	goto c
}
func Fn38018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38019(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29376(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38073(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn35506(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38285(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38340(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29329(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38382(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29307(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38599(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29376(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38633(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn35506(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38670(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29329(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38876(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn38912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29299(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29307(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn38913(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29851(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29851(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29851(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29851(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn41390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, b, T, U, h, V, k, aP, c, aQ, aR, aS, aT, aU, aV, l i
	var n, W, X, Y, aW, aX, Z, aa, ab, aY, aZ, a0, a1, o, a2, d i
	var q, ac, r, ad, ae, af, ag, s, t, ah, ai, aj, a3, a4, ak, al i
	var am, a5, a6, a7, a8, w, a9, e, x, an, y, ao, ap, aq, ar, z i
	var A, as, at, au, ba, bb, av, aw, ax, bc, bd, be, bf, B, bg, f i
	var C, ay, D, az, aA, aB, aC, E, F, aD, aE, aF, bh, bi, aG, aH i
	var aI, bj, bk, bl, bm, G, bn, g, H, aJ, K, aK, aL, aM, aN i
	var L, N, O, P, Q, R, S, bo, bp, bq, br, bs, bt, bu, bv, bw j
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL j
	aO = m.G0
	b = aO - 64
	m.G0 = b
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = P
	*J(p.Add(a, u(b))) = O
	*J(p.Add(a, v(u(b))+24)) = L
	*J(p.Add(a, v(u(b))+8)) = N
	*J(p.Add(a, v(u(b))+48)) = P
	*J(p.Add(a, v(u(b))+40)) = N
	*J(p.Add(a, v(u(b))+32)) = O
	T = b + 24
	U = 16
	h = b + U
	V = 8
	k = b + V
	aP = m.G0
	c = aP - 48
	m.G0 = c
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = S
	*J(p.Add(a, v(u(c))+16)) = Q
	*J(p.Add(a, u(c))) = R
	*J(p.Add(a, v(u(c))+32)) = S
	*J(p.Add(a, v(u(c))+24)) = R
	Fn41392(m, c+U, c+V, c)
	a = m.M
	aQ = *I(p.Add(a, v(u(b))+4))
	aR = Fn41388(m, aQ, base.I32_wrap_i64(j(v(R)>>32)))
	a = m.M
	if aR == 0 {
		goto a
	}
	Fn33021(m, k, b)
	a = m.M
	aS = *I(p.Add(a, v(u(k))+4))
	aT = Fn41388(m, aS, base.I32_wrap_i64(j(v(S)>>32)))
	a = m.M
	if aT == 0 {
		goto a
	}
	Fn33021(m, h, k)
	a = m.M
	aU = *I(p.Add(a, v(u(h))+4))
	aV = Fn41388(m, aU, base.I32_wrap_i64(j(v(Q)>>32)))
	a = m.M
	if aV == 0 {
		goto a
	}
	Fn33021(m, T, h)
	a = m.M
a:
	m.G0 = c + 48
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	n = base.I32_wrap_i64(j(v(O) >> 32))
	W = 44
	X = l + W
	Y = n + W
	aW = Fn29683(m, X, Y)
	a = m.M
	if aW == 0 {
		goto g
	}
	o = 1
b:
	if o == 0 {
		goto c
	}
	a2 = m.G0
	d = a2 - 176
	m.G0 = d
	q = *I(p.Add(a, v(u(l4))+4))
	ac = d + 168
	r = *I(p.Add(a, v(u(l3))+4))
	ad = r + 16
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = bo
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = bp
	ae = r + 24
	base.MemoryCopy(m, d+8, ae, i(144))
	af = q + 16
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, u(ad))) = bq
	br = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, v(u(r))+8)) = br
	ag = q + 24
	base.MemoryCopy(m, ae, ag, i(144))
	bs = *J(p.Add(a, u(ac)))
	*J(p.Add(a, u(af))) = bs
	bt = *J(p.Add(a, v(u(d))+160))
	*J(p.Add(a, v(u(q))+8)) = bt
	base.MemoryCopy(m, ag, d+8, i(144))
	m.G0 = d + 176
	s = *I(p.Add(a, v(u(l3))+4))
	t = base.I32_wrap_i64(j(v(N) >> 32))
	ah = 44
	ai = s + ah
	aj = t + ah
	a3 = Fn29683(m, ai, aj)
	a = m.M
	if a3 == 0 {
		goto h
	}
	w = 1
d:
	if w == 0 {
		goto c
	}
	a9 = m.G0
	e = a9 - 176
	m.G0 = e
	x = *I(p.Add(a, v(u(l3))+4))
	an = e + 168
	y = *I(p.Add(a, v(u(l2))+4))
	ao = y + 16
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = bu
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 8))) = bv
	ap = y + 24
	base.MemoryCopy(m, e+8, ap, i(144))
	aq = x + 16
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	*J(p.Add(a, u(ao))) = bw
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	*J(p.Add(a, v(u(y))+8)) = bx
	ar = x + 24
	base.MemoryCopy(m, ap, ar, i(144))
	by = *J(p.Add(a, u(an)))
	*J(p.Add(a, u(aq))) = by
	bz = *J(p.Add(a, v(u(e))+160))
	*J(p.Add(a, v(u(x))+8)) = bz
	base.MemoryCopy(m, ar, e+8, i(144))
	m.G0 = e + 176
	z = *I(p.Add(a, v(u(l2))+4))
	A = base.I32_wrap_i64(j(v(P) >> 32))
	as = 44
	at = z + as
	au = A + as
	ba = Fn29683(m, at, au)
	a = m.M
	if ba == 0 {
		goto i
	}
	B = 1
e:
	if B == 0 {
		goto c
	}
	bg = m.G0
	f = bg - 176
	m.G0 = f
	C = *I(p.Add(a, v(u(l2))+4))
	ay = f + 168
	D = *I(p.Add(a, v(u(l1))+4))
	az = D + 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = bA
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 8))) = bB
	aA = D + 24
	base.MemoryCopy(m, f+8, aA, i(144))
	aB = C + 16
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, u(az))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, v(u(D))+8)) = bD
	aC = C + 24
	base.MemoryCopy(m, aA, aC, i(144))
	bE = *J(p.Add(a, u(ay)))
	*J(p.Add(a, u(aB))) = bE
	bF = *J(p.Add(a, v(u(f))+160))
	*J(p.Add(a, v(u(C))+8)) = bF
	base.MemoryCopy(m, aC, f+8, i(144))
	m.G0 = f + 176
	E = *I(p.Add(a, v(u(l1))+4))
	F = base.I32_wrap_i64(j(v(L) >> 32))
	aD = 44
	aE = E + aD
	aF = F + aD
	bh = Fn29683(m, aE, aF)
	a = m.M
	if bh == 0 {
		goto j
	}
	G = 1
f:
	if G != 0 {
		bn = m.G0
		g = bn - 176
		m.G0 = g
		H = *I(p.Add(a, v(u(l1))+4))
		aJ = g + 168
		K = *I(p.Add(a, v(u(l0))+4))
		aK = K + 16
		bG = *J(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = bG
		bH = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 8))) = bH
		aL = K + 24
		base.MemoryCopy(m, g+8, aL, i(144))
		aM = H + 16
		bI = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
		*J(p.Add(a, u(aK))) = bI
		bJ = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
		*J(p.Add(a, v(u(K))+8)) = bJ
		aN = H + 24
		base.MemoryCopy(m, aL, aN, i(144))
		bK = *J(p.Add(a, u(aJ)))
		*J(p.Add(a, u(aM))) = bK
		bL = *J(p.Add(a, v(u(g))+160))
		*J(p.Add(a, v(u(H))+8)) = bL
		base.MemoryCopy(m, aN, g+8, i(144))
		m.G0 = g + 176
	}
c:
	m.G0 = b + 64
	return
g:
	aX = Fn29684(m, X, Y)
	a = m.M
	if aX == 0 {
		o = 0
		goto b
	}
	Z = 64
	aa = l + Z
	ab = n + Z
	aY = Fn29687(m, aa, ab)
	a = m.M
	if aY == 0 {
		goto k
	}
	aZ = Fn29296(m, l, n)
	a = m.M
	if aZ != 0 {
		a0 = Fn33038(m, 18368308, l, n)
		a = m.M
		o = a0
		goto b
	}
k:
	a1 = Fn29606(m, aa, ab)
	a = m.M
	o = a1
	goto b
h:
	a4 = Fn29684(m, ai, aj)
	a = m.M
	if a4 == 0 {
		w = 0
		goto d
	}
	ak = 64
	al = s + ak
	am = t + ak
	a5 = Fn29687(m, al, am)
	a = m.M
	if a5 == 0 {
		goto l
	}
	a6 = Fn29296(m, s, t)
	a = m.M
	if a6 != 0 {
		a7 = Fn33038(m, 18368308, s, t)
		a = m.M
		w = a7
		goto d
	}
l:
	a8 = Fn29606(m, al, am)
	a = m.M
	w = a8
	goto d
i:
	bb = Fn29684(m, at, au)
	a = m.M
	if bb == 0 {
		B = 0
		goto e
	}
	av = 64
	aw = z + av
	ax = A + av
	bc = Fn29687(m, aw, ax)
	a = m.M
	if bc == 0 {
		goto m
	}
	bd = Fn29296(m, z, A)
	a = m.M
	if bd != 0 {
		be = Fn33038(m, 18368308, z, A)
		a = m.M
		B = be
		goto e
	}
m:
	bf = Fn29606(m, aw, ax)
	a = m.M
	B = bf
	goto e
j:
	bi = Fn29684(m, aE, aF)
	a = m.M
	if bi == 0 {
		G = 0
		goto f
	}
	aG = 64
	aH = E + aG
	aI = F + aG
	bj = Fn29687(m, aH, aI)
	a = m.M
	if bj == 0 {
		goto n
	}
	bk = Fn29296(m, E, F)
	a = m.M
	if bk != 0 {
		bl = Fn33038(m, 18368308, E, F)
		a = m.M
		G = bl
		goto f
	}
n:
	bm = Fn29606(m, aH, aI)
	a = m.M
	G = bm
	goto f
}
func Fn41480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, c, f, g, h, l, n i
	var e, o, q j
	var r, s, t, w d
	k = m.G0
	b = k - 112
	m.G0 = b
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	*J(p.Add(a, v(u(b))+8)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = e
	*J(p.Add(a, v(u(b))+32)) = e
	c = 10841392
	*I(p.Add(a, u(b))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = r
	s = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = c
	*I(p.Add(a, v(u(b))+48)) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = t
	w = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = w
	o = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = o
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = q
	Fn32868(m, b+96, b+48, b+72, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn32894(m, l1, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn41484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, Y, c, x, y, z, A, C, E, f, o, q, Z, e, g, aa i
	var ab, F, ac, ad, ae, s, G, H, r, af, t, ag, ah, ai, aj, ak i
	var h, al, K, am, L, an, N, O, ao, P, Q, w, ap, R, l, S i
	var aq, ar, T, n, U, as, at, au, V i
	var av, aw, ax, ay, W, az, aA d
	var aB, aC, X j
	_, _ = ak, as
	k = 0
	Y = m.G0
	c = Y - 96
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aw
	*I(p.Add(a, v(u(c))+48)) = y
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, v(u(c))+56)) = ax
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, v(u(c))+64)) = ay
	C = c + 32
	E = 8
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(x+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = aC
	*B(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 1))) = b(k)
	f = c + E
	V = 16
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = X
	*J(p.Add(a, v(u(c))+8)) = X
	o = c + 72
	q = c + 48
	Z = m.G0
	e = Z - V
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(k)
	*B(p.Add(a, v(u(e))+14)) = b(k)
	*B(p.Add(a, v(u(e))+13)) = b(k)
	Fn30300(m, e+4, l1, o, q, f, e+15, e+14, e+13)
	a = m.M
	g = *I(p.Add(a, v(u(e))+4))
	if g == k {
		goto a
	}
	aa = i(*B(p.Add(a, v(u(e))+8)))
	if aa != 0 {
		goto f
	}
	switch g + 1 {
	case 0, 2:
		goto g
	default:
	}
	ad = i(*B(p.Add(a, v(u(e))+13)))
	if ad != 0 {
		goto h
	}
	ae = Fn30039(m, C, o, q, l1)
	a = m.M
	r = ae
b:
	if r != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 0
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))) = b(af)
j:
	m.G0 = e + 16
	h = c + 8
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if al != 0 {
		Q = 0
		goto c
	}
	K = *I(p.Add(a, v(u(h))+8))
	if K == 0 {
		goto d
	}
	am = *I(p.Add(a, v(u(h))+12))
	if am == 0 {
		goto d
	}
	L = *I(p.Add(a, u(h)))
	if K < 1 {
		goto k
	}
	an = *I(p.Add(a, v(u(h))+4))
	if L == 0-an {
		goto l
	}
	N = 1
m:
	w = N
e:
	if w != 0 {
		goto n
	}
	ap = m.G0
	R = 32
	l = ap - R
	m.G0 = l
	S = l + 16
	Fn29839(m, l1, S)
	a = m.M
	Fn29839(m, c+72, l)
	a = m.M
	aq = Fn29840(m, S, l)
	a = m.M
	m.G0 = l + R
	if aq == 0 {
		ar = m.G0
		T = 32
		n = ar - T
		m.G0 = n
		U = n + 16
		Fn29839(m, l1, U)
		a = m.M
		Fn29839(m, c+48, n)
		a = m.M
		as = Fn29840(m, U, n)
		a = m.M
		m.G0 = n + T
	}
	at = *I(p.Add(a, u(l0)))
	Fn34112(m, l1, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto o
	}
n:
	m.G0 = c + 96
	return
a:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	goto j
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = ai - g
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	*I(p.Add(a, v(u(f))+12)) = aj - g
	goto a
g:
	ab = i(*B(p.Add(a, v(u(e))+15)))
	if ab != 0 {
		goto p
	}
	F = q
q:
	ac = Fn30301(m, C, l1, F, e+4)
	a = m.M
	r = ac
	goto b
p:
	F = o
	goto q
h:
	s = 0
	G = base.B2i32(s < g) - base.B2i32(g < s)
	W = d(3.141592653589793)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	if base.F64_le(base.F64_sub(base.F64_sub(W, az), aA), W) != 0 {
		goto r
	}
	H = G
s:
	r = H
	goto b
r:
	H = s - G
	goto s
i:
	t = *I(p.Add(a, v(u(e))+4))
	if t*r < 1 {
		goto t
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = ag + t
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = ah + t
	goto a
c:
	w = Q
	goto e
d:
	ao = *I(p.Add(a, u(h)))
	if ao != 0 {
		goto u
	}
	P = -1
v:
	Q = P
	goto c
k:
	if L != 0 {
		goto w
	}
	O = -1
x:
	w = O
	goto e
l:
	N = -1
	goto m
w:
	O = 1
	goto x
u:
	P = 1
	goto v
o:
	return
}
func Fn42338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, h, c, k, l, n, o, q, e, r, s, t, w, x, g i
	var y d
	var z, A, B, C j
	_, _ = o, w
	f = m.G0
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	b = Fn9012(m, 336)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_eq(y, d(0)) != 0 {
		goto d
	}
	c = Fn41958(m, b, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10925108
	Fn42339(m, c+8, c+296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	g = 10924624
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	return b
a:
	return 0
d:
	e = Fn41958(m, b, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10925608
	Fn42339(m, e+8, e+296)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	g = 10925132
	goto f
b:
	q = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto a
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10893948
	o = Fn41872(m, c+8)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto b
c:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn9018(m, b, 336)
	a = m.M
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	w = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto c
}
func Fn42367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, g, h, k, l, c, n, o, q, r, s, t, w, x, y i
	var z, A d
	var e, B j
	_, _ = r, s
	f = m.G0
	b = f - 48
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	*D(p.Add(a, v(u(b))+32)) = z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	k = Fn42345(m, b+40, b+32, 1, g, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto b
	}
	e = 9218868437227405312
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	c = Fn41819(m, b+16, -15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 390842024608
	*I(p.Add(a, v(u(b))+4)) = 570989
	*I(p.Add(a, u(b))) = 241977
	Fn41820(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *I(p.Add(a, v(u(l0))+328))
	w = *I(p.Add(a, v(u(l0))+332))
	Fn42360(m, b+40, b+32, t, w, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn42346(m, b+40, b+32, l4, l5)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
c:
	q = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10891920
	r = Fn8971(m, c+8)
	a = m.M
	s = Fn8959(m, c)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
}
func Fn42488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, T, U, y, z, V, W, X, Y, g, Z, c, e, L, b, N d
	var l, O, P, o, Q, F, R, S, q, r, aa, A, B, ab, ac, ad d
	var ae, f, af, n, ag, C, E, ah, ai, aj, ak, h d
	var al, am, an, ao, ap, aq, ar, as, at, s, G, au, t, av, w, H i
	var aw, ax, x, I, ay i
	var K j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	al = base.AtomicLoad32_8u(m, i(0), i(18374960))
	if al&1 != 0 {
		goto f
	}
	am = Fn8947(m, 18374960)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374952, 8))) = 4604180019048437077
	Fn8949(m, 18374960)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
f:
	ap = base.AtomicLoad32_8u(m, i(0), i(18374976))
	if ap&1 != 0 {
		goto g
	}
	aq = Fn8947(m, 18374976)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	if aq == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374968, 8))) = 4599676419421066581
	Fn8949(m, 18374976)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
g:
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	at = m.G0
	s = at - 16
	m.G0 = s
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto i
	}
	if u(G) < 1045430272 {
		g = k
		goto a
	}
	U = Fn11985(m, k, d(0), 0)
	a = m.M
	g = U
a:
	m.G0 = s + 16
	Z = *D(p.Add(a, base.MemoryEA(m, 0, 18374952, 8)))
	c = base.F64_mul(g, d(0.9525793444156804))
	K = base.I64_reinterpret_f64(c)
	t = base.I32_wrap_i64(j(v(K)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto j
	}
	if t+-1072693248|base.I32_wrap_i64(K) != 0 {
		goto k
	}
	q = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
e:
	r = base.F64_mul(Z, q)
	av = m.G0
	w = av - 16
	m.G0 = w
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto l
	}
	if u(H) < 1044816030 {
		f = d(1)
		goto b
	}
	aa = Fn11982(m, r, d(0))
	a = m.M
	f = aa
b:
	m.G0 = w + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(T, d(0.9258200997725514)), base.F64_add(base.F64_add(f, f), d(-1)))
	af = *D(p.Add(a, base.MemoryEA(m, 0, 18374968, 8)))
	n = base.F64_mul(q, af)
	ax = m.G0
	x = ax - 16
	m.G0 = x
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto m
	}
	if u(I) < 1045430272 {
		h = n
		goto c
	}
	ag = Fn11985(m, n, d(0), 0)
	a = m.M
	h = ag
c:
	m.G0 = x + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, d(3.401680257083045))
	return
d:
	return
i:
	if !(u(G) < 2146435072) {
		g = base.F64_sub(k, k)
		goto a
	}
	au = Fn11984(m, k, s)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	z = *D(p.Add(a, u(s)))
	switch au & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	V = Fn11985(m, z, y, 1)
	a = m.M
	g = V
	goto a
p:
	Y = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(Y)
	goto a
o:
	X = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(X)
	goto a
n:
	W = Fn11982(m, z, y)
	a = m.M
	g = W
	goto a
j:
	if 1071644671 < u(t) {
		goto q
	}
	if u(t+-1048576) < 1044381696 {
		S = c
		goto h
	}
	e = base.F64_mul(c, c)
	q = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto e
k:
	q = base.F64_div(d(0), base.F64_sub(c, c))
	goto e
h:
	q = S
	goto e
q:
	L = d(1)
	b = base.F64_mul(base.F64_sub(L, base.F64_abs(c)), d(0.5))
	N = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), L))
	l = base.F64_sqrt(b)
	if u(t) < 1072640819 {
		goto r
	}
	O = base.F64_add(base.F64_mul(l, N), l)
	F = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(O, O), d(-6.123233995736766e-17)))
s:
	if K < 0 {
		goto t
	}
	R = F
u:
	S = R
	goto h
r:
	P = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(l) & -4294967296)
	Q = base.F64_div(base.F64_sub(b, base.F64_mul(o, o)), base.F64_add(l, o))
	F = base.F64_add(base.F64_sub(base.F64_sub(P, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(l, l), N), base.F64_sub(d(6.123233995736766e-17), base.F64_add(Q, Q)))), P)
	goto s
t:
	R = base.F64_neg(F)
	goto u
l:
	if !(u(H) < 2146435072) {
		f = base.F64_sub(r, r)
		goto b
	}
	aw = Fn11984(m, r, w)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	B = *D(p.Add(a, u(w)))
	switch aw & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	ab = Fn11982(m, B, A)
	a = m.M
	f = ab
	goto b
x:
	ae = Fn11985(m, B, A, 1)
	a = m.M
	f = ae
	goto b
w:
	ad = Fn11982(m, B, A)
	a = m.M
	f = base.F64_neg(ad)
	goto b
v:
	ac = Fn11985(m, B, A, 1)
	a = m.M
	f = base.F64_neg(ac)
	goto b
m:
	if !(u(I) < 2146435072) {
		h = base.F64_sub(n, n)
		goto c
	}
	ay = Fn11984(m, n, x)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	E = *D(p.Add(a, u(x)))
	switch ay & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	ah = Fn11985(m, E, C, 1)
	a = m.M
	h = ah
	goto c
A:
	ak = Fn11982(m, E, C)
	a = m.M
	h = base.F64_neg(ak)
	goto c
z:
	aj = Fn11985(m, E, C, 1)
	a = m.M
	h = base.F64_neg(aj)
	goto c
y:
	ai = Fn11982(m, E, C)
	a = m.M
	h = ai
	goto c
}
func Fn43225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, n, o, q, d, b, e, r, s, f, t, w, g, h, k i
	var x, y, z, A, B, C, D, E, F, G, H, I j
	l = m.G0
	c = l - 48
	m.G0 = c
	Fn43228(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn30197(m, l3, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, u(l2))) = y
	d = 8
	b = l2 + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = l3 + d
	A = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = A
	*J(p.Add(a, u(l3))) = x
	*J(p.Add(a, u(e))) = z
	r = Fn30197(m, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	C = *J(p.Add(a, u(l2)))
	*J(p.Add(a, u(l1))) = C
	f = l1 + 8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	E = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(f))) = E
	*J(p.Add(a, u(l2))) = B
	*J(p.Add(a, u(b))) = D
	t = Fn30197(m, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	G = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(l0))) = G
	g = 8
	h = l0 + g
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	k = l1 + g
	I = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, u(h))) = I
	*J(p.Add(a, u(l1))) = F
	*J(p.Add(a, u(k))) = H
b:
	m.G0 = c + 48
	return
a:
	return
}
func Fn43239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var g, q, a, r, s, t, w, x, y, h, c, z, k, d, A, l i
	var e, B, n, f i
	var o, C j
	_ = t
	g = 0
	q = m.G0
	a = q - 64
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	o = 0
	*J(p.Add(b, v(u(a))+52)) = o
	*I(p.Add(b, v(u(a))+48)) = g
	*J(p.Add(b, v(u(a))+40)) = o
	Fn29287(m, l1, l5, a+52, l4, 0, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn29287(m, l3, l5, a+40, l4, 1, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+36)) = l7
	*I(p.Add(b, v(u(a))+32)) = l6
	*I(p.Add(b, v(u(a))+28)) = l5
	*I(p.Add(b, v(u(a))+24)) = l4
	*I(p.Add(b, v(u(a))+20)) = l3
	*I(p.Add(b, v(u(a))+16)) = l2
	*I(p.Add(b, v(u(a))+12)) = l1
	*I(p.Add(b, v(u(a))+8)) = l0
	*I(p.Add(b, v(u(a))+4)) = l4
	*I(p.Add(b, u(a))) = l4
	t = Fn43240(m, a+52, a+40, a+8, a+4, a)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		A = m.G0
		l = 16
		e = A - l
		m.G0 = e
		*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 40
		Fn29451(m, e+12)
		b = m.M
		m.G0 = e + l
		B = m.G0
		n = 16
		f = B - n
		m.G0 = f
		*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 52
		Fn29451(m, f+12)
		b = m.M
		m.G0 = f + n
		m.G0 = a + 64
		return
	}
a:
	x = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	h = 16
	c = y - h
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 40
	Fn29451(m, c+12)
	b = m.M
	m.G0 = c + h
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 52
	Fn29451(m, d+12)
	b = m.M
	m.G0 = d + k
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return
}
func Fn43618(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, e, j, l, n, o, q, f, r, b, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, c i
	_, _ = x, z
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4604, 4)))
	h = *I(p.Add(a, v(u(l0))+v(k[6])))
	if h < d {
		goto c
	}
	e = l0 + 4604
d:
	j = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+n*36)), 0, 4)))
	if o == j {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6888, 4)))
	if q != 1 {
		c = d
		goto b
	}
	*I(p.Add(a, v(u(l0))+v(k[7]))) = 2
	return 0
b:
	return c
e:
	f = Fn52206(m, 552, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f == 0 {
		c = 1
		goto b
	}
	b = Fn43620(m, f, 17709684, 17709688, 17709692, 17709696)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn43621(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	x = Fn43622(m, b+280)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn43622(m, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
g:
	Fn9058(m, b)
	a = m.M
	return 1
c:
	e = g
	goto d
a:
	return 0
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6888, 4)))
	if E != 1 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+v(k[7]))) = 2
h:
	F = 0
	G = *I(p.Add(a, k[8]))
	Fn27270(m, l0, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = F
	goto b
}
func Fn44775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, y, c, z, o, f, g, q, h, A, C, r, j, D, s, t i
	var E, k, e, b, F, l, w, G, H, J, x, d i
	n = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	if o < n {
		goto d
	}
	f = o
e:
	if f == 0 {
		d = n
		goto a
	}
	g = 1
	q = f
	h = 0
f:
	A = *I(p.Add(a, v(u(l1))+8))
	C = *I(p.Add(a, v(u(l1))+4))
	if C < 0 {
		goto g
	}
	r = l1 + 8
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r+h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	s = 46
	t = Fn9470(m, D, s)
	a = m.M
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if E == s {
		goto i
	}
	k = 0
j:
	if k == 0 {
		d = g
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	b = Fn52206(m, e+12, 16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	if b == 0 {
		d = g
		goto a
	}
	l = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	w = *I(p.Add(a, u(j)))
	*I(p.Add(a, v(u(b))+4)) = l + (k - w) + 1
	if e == 0 {
		goto k
	}
	base.MemoryCopy(m, l, w, e)
k:
	G = Fn44780(m, l0, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto l
	}
	J = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, J)
	a = m.M
	d = g
a:
	m.G0 = c + 16
	return d
d:
	f = z
	goto e
c:
	d = 0
	goto a
g:
	r = A
	goto h
i:
	k = t
	goto j
b:
	return 0
l:
	x = q + -1
	if x != 0 {
		q = x
		h = h + 4
		goto f
	}
	goto c
	goto c
}
func Fn44786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, t, c, w, h, k, d, l, x, y, z, A, B, n, o i
	var q, e, r, C, D, E, F, G, s, b i
	var H j
	_ = H
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
	f = l0 + 492
	t = base.B2i32(g != f)
	if g != f {
		goto d
	}
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	h = l0 + 504
	if w == h {
		b = c
		goto a
	}
	k = l0 + 500
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if d == h {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, l, x, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		k = d + 4
		goto e
	}
	n = 0
	if l2 == n {
		b = n
		goto a
	}
	s = 144
f:
	H = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l0+s, i(0), 8))), base.Ui64(j(1))))
	b = t
a:
	return b
c:
	return 0
d:
	o = 1
	if l1 == 0 {
		b = o
		goto a
	}
	q = l0 + 488
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if e == f {
		goto c
	}
	if e == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, r, C, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		q = e + 4
		goto g
	}
	if l2 == 0 {
		b = o
		goto a
	}
	s = 120
	goto f
b:
	return 0
}
func Fn44870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, R, k, b, S, d, T, e, U, l, z, A, B, n, g, o i
	var V, W, q, X, C, D, E, F, G, H, K, L, Y, r, s, t i
	var Z, f, w, h, x, aa, ab, N, O, P, Q, y, ac i
	var ad j
	_ = T
	c = 0
	R = m.G0
	k = R - 32
	m.G0 = k
	b = k + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*J(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+4)) = 1
	*I(p.Add(a, u(b))) = l0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	T = base.B2i32(d < c)
	if d < c {
		goto c
	}
	e = d
d:
	*I(p.Add(a, v(u(b))+8)) = e
	if e < 1 {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+12))
	l = l0 + 12
	if d < c {
		goto e
	}
	z = l
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = B
	n = c
	g = B
	o = 4
g:
	if g == 0 {
		goto h
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, v(u(b))+20)) = V
	W = *I(p.Add(a, u(g)))
	*I(p.Add(a, v(u(b))+16)) = W
i:
	G = *I(p.Add(a, v(u(b))+20))
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+4))
	if H == 0 {
		goto a
	}
	K = H
	L = G
j:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	Fn43718(m, l1, K, ad)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	r = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+8))
	if s < r {
		goto a
	}
	t = *I(p.Add(a, u(b)))
	Z = *I(p.Add(a, v(u(b))+16))
	f = r
	w = r << 2
	h = Z
l:
	if h != 0 {
		goto m
	}
	x = f + 1
	*I(p.Add(a, v(u(b))+4)) = x
	if s <= f {
		Q = 0
		goto n
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	ab = *I(p.Add(a, v(u(t))+8))
	if ab < 0 {
		goto o
	}
	N = t + 12
p:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+w)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = P
	Q = P
n:
	if s+1 != x {
		f = x
		w = w + 4
		h = Q
		goto l
	}
a:
	m.G0 = k + 32
	return
c:
	e = S
	goto d
b:
	*I(p.Add(a, v(u(b))+20)) = 0
	goto i
e:
	z = U
	goto f
h:
	*I(p.Add(a, v(u(b))+4)) = n + 2
	q = n + 1
	if e <= q {
		F = 0
		goto q
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if d < c {
		goto r
	}
	C = l
s:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+o)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = E
	F = E
q:
	if e != q {
		n = q
		g = F
		o = o + 4
		goto g
	}
	goto b
r:
	C = X
	goto s
k:
	return
m:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(b))+20)) = y
	ac = *I(p.Add(a, u(h)))
	*I(p.Add(a, v(u(b))+16)) = ac
	if y == 0 {
		goto a
	}
	if f != 0 {
		K = f
		L = y
		goto j
	}
	goto a
o:
	N = aa
	goto p
}
func Fn45537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, C, d, D, o, e, E, f, F, G, H, k, c, J, K, L i
	var N, O, P, Q, R, T, U, V, W, q, r, s, X, t, h, g i
	var w, x, l, y, Y, n, z, Z i
	var aa, ab j
	A = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(A)
	*I(p.Add(a, v(u(d))+8)) = l0
	if l3 == 0 {
		goto b
	}
	if u(l3) < 67108864 {
		goto c
	}
	Fn45539(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	t = d + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if g == w {
		n = g
		z = h
		goto e
	}
	x = w
f:
	l = x + -64
	Fn45542(m, l)
	a = m.M
	if l != g {
		x = l
		goto f
	}
	y = *I(p.Add(a, u(t)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	n = Y
	z = y
e:
	*I(p.Add(a, v(u(h))+4)) = g
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, n, Z-n)
	a = m.M
d:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	return
b:
	m.G0 = d + 16
	return
c:
	o = l3 << 6
	e = Fn9012(m, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e + o
	if l1 == l2 {
		s = e
		goto g
	}
	f = 0
h:
	F = Fn45519(m, e+f, l1+f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	r = f + 64
	if l1+r != l2 {
		f = r
		goto h
	}
	s = F + 64
g:
	*I(p.Add(a, v(u(l0))+4)) = s
	goto b
i:
	H = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	if f == 0 {
		goto j
	}
	k = f
k:
	c = e + -64 + k
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < J {
		goto l
	}
	K = *I(p.Add(a, v(u(c))+44))
	L = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, K, L&2147483647)
	a = m.M
l:
	N = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < N {
		goto m
	}
	O = *I(p.Add(a, v(u(c))+28))
	P = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, O, P&2147483647)
	a = m.M
m:
	Q = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < Q {
		goto n
	}
	R = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
n:
	U = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < U {
		goto o
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
o:
	q = k + -64
	if q != 0 {
		k = q
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
}
func Fn45713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, G, H, K, L, N, O, P, Q, R, S i
	var d, T, U, V, W, X, Y, b i
	var Z j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16044, 4)))
	f = *I(p.Add(a, v(u(l0))+v(k[9])))
	c = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	l = m.T0[h].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		b = c
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+1512))
	q = Fn45574(m, l1, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		b = c
		goto b
	}
	s = Fn45575(m, l1, l0+5284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		b = c
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+v(k[10])))
	x = Fn45576(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		b = c
		goto b
	}
	z = Fn45575(m, l1, l0+6368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		b = c
		goto b
	}
	Z = *J(p.Add(a, v(u(l0))+v(k[11])))
	B = Fn45576(m, l1, base.I32_wrap_i64(Z))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		b = c
		goto b
	}
	D = Fn45575(m, l1, l0+15000)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		b = c
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+v(k[12])))
	G = Fn45576(m, l1, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		b = c
		goto b
	}
	K = Fn45575(m, l1, l0+15520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		b = c
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+v(k[13])))
	O = Fn45576(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		b = c
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16072, 4)))
	R = Fn45576(m, l1, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		b = c
		goto b
	}
	d = i(u(e+7) >> 3)
	T = Fn45576(m, l1, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		b = c
		goto b
	}
	V = Fn45714(m, l1, f, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		b = c
		goto b
	}
	X = Fn45575(m, l1, l0+1516)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
b:
	return b
a:
	return 0
}
func Fn46736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, H, o, k, K, c, L, d, q, N, g, O, r, P i
	var l, Q, R, T, h, V, s, W, t, X, Y, Z, aa, ab, n, ac i
	var ad, w i
	var e, ae, af, ag, ah, x, f, y, z, A, C, D, ai, aj, ak, E j
	var al j
	_, _, _ = V, aa, ac
	F = m.G0
	b = F - 160
	m.G0 = b
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if H < 0 {
		goto d
	}
	o = l1
e:
	k = Fn52214(m, o, 67108864, 24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = k
	if 0 <= k {
		goto f
	}
	w = 1
g:
	m.G0 = b + 160
	return w
d:
	o = G
	goto e
a:
	return 0
f:
	*I(p.Add(a, v(u(b))+152)) = b + 156
	c = b + 8
	L = m.G0
	d = L - 64
	m.G0 = d
	q = Fn9122(m, k, d)
	a = m.M
	if q == 0 {
		goto h
	}
	N = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(N+28)), 0, 4))) = q
	l = -1
b:
	m.G0 = d + 64
	if l == 0 {
		goto i
	}
	n = 1
c:
	ac = Fn46737(m, b+152)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = n
	goto g
i:
	E = *J(p.Add(a, v(u(b))+56))
	if base.B2i32(E == 0) == 0 {
		goto j
	}
	n = 0
	goto c
h:
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = e
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	*J(p.Add(a, v(u(c))+16)) = ae
	af = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(c))+8)) = af
	ag = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, v(u(c))+48)) = ah
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = g
	*I(p.Add(a, v(u(c))+84)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = e
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	f = 1000000000
	y = base.I64_div_u_s(x, f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = y
	z = *J(p.Add(a, v(u(d))+48))
	A = base.I64_div_u_s(z, f)
	*J(p.Add(a, v(u(c))+88)) = A
	C = *J(p.Add(a, v(u(d))+40))
	D = base.I64_div_u_s(C, f)
	*J(p.Add(a, v(u(c))+72)) = D
	ai = C - D*f
	*U(p.Add(a, v(u(c))+80)) = u(ai)
	aj = z - A*f
	*U(p.Add(a, v(u(c))+96)) = u(aj)
	ak = x - y*f
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = u(ak)
	*I(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = e
	O = i(*B(p.Add(a, v(u(d))+16)))
	r = (O + -1) & 255
	if 8 < u(r) {
		l = g
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 9708236, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = P
	l = g
	goto b
j:
	Fn23175(m, l2, base.I32_wrap_i64(E), 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto k
	}
	R = *I(p.Add(a, v(u(b))+156))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	V = base.B2i32(h < 0)
	if h < 0 {
		goto l
	}
	s = l2
m:
	W = *I(p.Add(a, v(u(l2))+4))
	if h < 0 {
		goto n
	}
	t = h
o:
	X = Fn52218(m, R, s, t, 28)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		n = base.B2i32(X != 0)
		goto c
	}
k:
	Z = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn46737(m, b+152)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
l:
	s = T
	goto m
n:
	t = W
	goto o
}
func Fn47098(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, q, c, g, h, r, s, k, t, w, x, y, z, A, l, b i
	var B, n, C, d i
	var o, e j
	f = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if g == f {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l2
	h = Fn47093(m, g+16, c+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if s&2 != 0 {
		d = 0
		goto b
	}
c:
	k = 1
	t = *I(p.Add(a, v(u(l0))+132))
	w = Fn48527(m, t, l1, l2, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = k
		goto b
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if o == -1 {
		goto d
	}
	y = Fn46954(m, l0, o, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = k
		goto b
	}
	A = *I(p.Add(a, u(l3)))
	if A != 0 {
		d = 0
		goto b
	}
d:
	l = *I(p.Add(a, v(u(l0))+188))
	if l != 0 {
		n = l
		goto e
	}
	b = Fn9012(m, 36)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 1065353216
	*I(p.Add(a, v(u(l0))+188)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = e
	n = b
e:
	Fn47094(m, n, l2, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 16
	return d
a:
	return 0
}
func Fn47144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, g, k, l, n, d, o, q, e, r, f, s, h, t, w i
	var x, y, z i
	_, _ = r, w
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	g = l0 + 12
	Fn47145(m, c+8, g, l1, 9958345, c+4, c+3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if n != 0 {
		goto b
	}
	d = Fn9013(m, 1208, 9685386)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11028268
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	r = base.B2i32(e < 0)
	if e < 0 {
		goto d
	}
	f = l1
e:
	s = *I(p.Add(a, v(u(l1))+4))
	if e < 0 {
		goto f
	}
	h = e
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn15140(m, d+8, 305464, 5, f, h, f, t)
	a = m.M
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 617, 1))) = b(x)
c:
	*I(p.Add(a, v(u(c))+4)) = l1
	Fn47145(m, c+8, g, l1, 9958345, c+4, c+3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4))) = d
b:
	m.G0 = c + 16
	return
a:
	return
d:
	f = q
	goto e
f:
	h = s
	goto g
}
func Fn50692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8821
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8822
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8826
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8827
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8832
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8833
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8832
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8833
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8826
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8827
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8801
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn50810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, e, c, w, f, d i
	var x i
	var y j
	g = m.G0
	a = g - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 4))) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	*I(p.Add(b, v(u(a))+16)) = l0 + 128
	*I(p.Add(b, v(u(a))+12)) = 8823
	Fn50693(m, a+20, a+12)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 136
	*I(p.Add(b, v(u(a))+12)) = 8802
	Fn50693(m, a+20, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 144
	*I(p.Add(b, v(u(a))+12)) = 8806
	Fn50693(m, a+20, a+12)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l0 + 152
	*I(p.Add(b, v(u(a))+12)) = 8807
	Fn50693(m, a+20, a+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn50690(m, l0, l1, l2)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn50694(m, l1, l2, a+20)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = a + 20
	d = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4))) = d
	x = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 8, 4)))
	Fn9018(m, d, x-d)
	b = m.M
b:
	m.G0 = a + 32
	return o | r
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 20
	c = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	w = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	Fn9018(m, c, w-c)
	b = m.M
c:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
}
func Fn52397(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, l, O, n, o, q, P, Q, R, d, T, U, V, W, X i
	var r, s, t, e, g, f, w, x, Y, y, z, A, C, h, D, E i
	var F, G, Z, H, k, K, aa, ab, ac, L i
	var ad j
	_ = P
	N = m.G0
	c = N - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 1000
	l = *I(p.Add(a, v(u(l0))+4))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, u(l)))
	o = O - n
	if o < 13 {
		goto a
	}
	q = 12
	P = Fn9696(m, l0+q, n+q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if u(o) < 25 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if T < 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = U
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ad
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if s < 0 {
		goto g
	}
	t = c
h:
	e = t
c:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	f = e + 1
	w = g & 255
	if w == 32 {
		e = f
		goto c
	}
	if 4294967290 < u(g+-14) {
		e = f
		goto c
	}
	switch w + -43 {
	case 0:
		x = 1
		goto d
	default:
	case 2:
		goto i
	}
	y = g
	z = e + 0
	A = 1
j:
	C = y + -48
	if 9 < u(C) {
		k = 0
		goto k
	}
	h = z + 1
	D = C
	E = 0
l:
	F = 10
	G = E*F - D
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	H = Z + -48
	if u(H) < u(F) {
		h = h + 1
		D = H
		E = G
		goto l
	}
	k = G
k:
	if A != 0 {
		goto m
	}
	K = k
n:
	*I(p.Add(a, v(u(l0))+24)) = K
	if -1 < s {
		goto a
	}
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, aa&2147483647)
	a = m.M
a:
	ab = *I(p.Add(a, v(u(l0))+24))
	if u(ab+-65536) < 4294902760 {
		L = 1
		goto o
	}
	ac = 1
	*B(p.Add(a, v(u(l0))+8)) = b(ac)
	L = 0
o:
	m.G0 = c + 16
	return L
b:
	return 0
e:
	V = *I(p.Add(a, v(u(d))+24))
	W = *I(p.Add(a, v(u(d))+28))
	Fn7948(m, c, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	goto f
g:
	t = r
	goto h
d:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = Y
	z = f
	A = x
	goto j
i:
	x = 0
	goto d
m:
	K = 0 - k
	goto n
}
func Fn52805(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, c, D, E, F, G, q, H, J, g, r, K, e, s, L, N i
	var l, O, P, h, d, Q, t, R, j, n, o, w, x, S, T, U i
	var V, f, y, W, z, X, Y, Z, aa, A i
	_, _ = T, Z
	C = m.G0
	c = C - 528
	m.G0 = c
	if l0 != 0 {
		goto d
	}
	D = Fn52143(m, 17820760)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn52145(m, c+16, D, 533963, 335564800, 0, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
e:
	if 0 <= g {
		goto f
	}
	A = -1
g:
	m.G0 = c + 528
	return A
d:
	q = 16
	H = Fn52145(m, c+q, l0, 533963, 335564800, 0, q)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		g = H
		goto e
	}
a:
	return 0
f:
	r = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = r
	s = Fn9148(m, g, e+12)
	a = m.M
	if s == r {
		goto h
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = s
	l = -1
i:
	m.G0 = e + 16
	if -1 < l {
		goto j
	}
	O = m.G1
	P = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+496)), 0, 4))) = h
	d = c + 16
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	t = h + -120
	if 89 < u(t) {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11141184, 4)))
	j = d
	n = R
	o = 127
l:
	if o == 0 {
		goto m
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		j = j + x
		n = n + x
		o = o + -1
		goto l
	}
b:
	U = i(*B(p.Add(a, u(d))))
	if U == 0 {
		goto n
	}
	V = Fn9471(m, d, 276951)
	a = m.M
	if V != 0 {
		goto c
	}
n:
	f = 0
o:
	y = d + f
	if 127 == f {
		goto p
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[14]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(W)
	z = f + 1
	if z != 14 {
		f = z
		goto o
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = d
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = 1410013
	Fn52178(m, 23, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	Z = Fn52215(m, g, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	A = l
	goto g
h:
	N = *I(p.Add(a, v(u(e))+12))
	l = N
	goto i
k:
	T = Fn9475(m, h, d, 128)
	a = m.M
	goto b
m:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(S)
	goto b
p:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(X)
	goto c
}
func Fn53812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, c, j, e, w, k, l, f, n, o, q, d, g, h, x i
	var r, s, y, z i
	t = m.G0
	b = t - 16
	m.G0 = b
	c = l2 * 192
	j = c + l1
	e = Fn9055(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + 1
	*I(p.Add(a, v(u(b))+8)) = j + -1
	k = b + 12
	l = b + 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(f) < u(c) {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = (n + l1 + -1) & (0 - l1)
	q = o - n
	if u(f-c) < u(q) {
		goto c
	}
	*I(p.Add(a, u(k))) = o
	*I(p.Add(a, u(l))) = f - q
c:
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = d - e
	if c == 0 {
		goto d
	}
	g = 0
e:
	h = d + g
	base.MemoryFill(m, h, i(0), i(72))
	x = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h+20, i(0), 4))), u(x))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+128)), 0, 8))) = 0
	r = g + 192
	if u(r) < u(c) {
		g = r
		goto e
	}
d:
	m.G0 = b + 16
	return d
b:
	s = Fn9036(m, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 9706628
	Fn9040(m, s, 9706744, 3542)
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
func Fn53846(m *base.Module, l0 int32) {
	a := m.M
	var o, e, c, q, f, r, s, t, w, x, g, y, z, A, k, d i
	var C, l, D, E, F, G, n, K i
	var L j
	_ = y
	o = m.G0
	e = 16
	c = o - e
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 37, 1))))
	if q&e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	r = 0
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if s == r {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	g = i(u(x)>>1) & 15
	if g != 0 {
		goto c
	}
	L = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, u(c))) = L
b:
	E = 0
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if F == E {
		goto a
	}
	Fn53843(m, c, c+12, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	n = Fn9143(m)
	a = m.M
	if n != 0 {
		goto e
	}
f:
	goto b
a:
	m.G0 = c + 16
	return
c:
	*I(p.Add(a, u(c))) = i(512) << (uint(g) % 32) & 130048
	y = 0
	z = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	A = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	k = (z | A<<16) & 131071
	if k != 0 {
		goto g
	}
	d = 147456
h:
	*H(p.Add(a, v(u(c))+4)) = h(d)
	C = i(*B(p.Add(a, v(u(c))+6)))
	l = 16
	D = i(u(C<<(uint(l)%32)&16515072|d) >> (uint(l) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(D)
	goto b
g:
	d = k | 131072
	goto h
d:
	return
e:
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+28)), 0, 4))) = n
	goto f
}
func Fn54339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, d, e, k, l, f, n, g, o, q, r, s, t, w i
	var h j
	_ = s
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = c
	*B(p.Add(a, v(u(l0))+92)) = b(c)
	*I(p.Add(a, v(u(l0))+84)) = c
	*I(p.Add(a, v(u(l0))+96)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 8))) = 0
	*I(p.Add(a, v(u(l0))+76)) = c
	*I(p.Add(a, v(u(l0))+132)) = l3
	*I(p.Add(a, v(u(l0))+108)) = c
	*I(p.Add(a, v(u(l0))+88)) = l4 & -1048065
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	d = base.I32_wrap_i64(j(v(h) >> 32))
	e = base.I32_wrap_i64(h)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 49, 1))))
	if l&128 == c {
		goto b
	}
	f = 0
	Fn54359(m, l1, f, l2, l3, l0, e, d, l5, base.B2i32(l4&35 != f))
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*I(p.Add(a, v(u(l0))+136)) = 0
	*I(p.Add(a, v(u(l0))+128)) = 3
	if 1 < u(l3+-1) {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if q&(r+-1)&-5 != 112 {
		goto e
	}
	s = Fn54206(m, l0, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	return
b:
	g = 0
	Fn54348(m, l1, g, l2, l3, l4, l0, g, e, d, l5)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
d:
	Fn58989(m, 0, 507154, 453)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, k, l, n, o, q, r, c, s, d, t, w, f, x i
	var y, z, A, C, D, E, F, G, H, J, g i
	var K j
	_, _, _, _, _ = t, y, A, E, H
	h = m.G0
	b = h - 160
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if e == 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+12))
	l = Fn57598(m, e, k, 100, l1, b+159)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 159, 1))))
	if o != 0 {
		g = 10
		goto d
	}
	q = Fn57611(m, 1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = q
	c = Fn52838(m, b+4, 1, 12215)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	d = c + 4
	t = Fn9639(m, d, 1497201, 22)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+56))
	x = Fn9478(m, f)
	a = m.M
	y = Fn9639(m, d, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn9639(m, d, 1498852, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	H = Fn59015(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 65
d:
	m.G0 = b + 160
	return g
c:
	Fn58989(m, 206168, 515053, 93)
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
b:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn59015(m, c)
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
func Fn55093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, l, f, n, o, g, q, e, r, s, h, t, w, x, y i
	var d i
	var z, A, C j
	k = m.G0
	c = k - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = 0
	*J(p.Add(a, v(u(l0))+72)) = 33488896
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = Fn55076(m, l0+88, 11158652, 11158680, 11158692, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f != 10 {
		d = f
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if o != 1 {
		goto c
	}
	g = Fn55096(m, c+12, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if g != 10 {
		d = g
		goto a
	}
c:
	e = Fn55101(m, c+12, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if e != 10 {
		d = e
		goto a
	}
	s = *I(p.Add(a, v(u(l1))+4))
	if s == 0 {
		d = e
		goto a
	}
	h = Fn55103(m, c+12, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if h != 10 {
		d = h
		goto a
	}
	w = i(*B(p.Add(a, v(u(l1))+8)))
	if w != 0 {
		goto d
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	A = *J(p.Add(a, v(u(l1))+32))
	*J(p.Add(a, v(u(l0))+48)) = A
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8)))
	x = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = x + 1
	*J(p.Add(a, v(u(l0))+40)) = z
	y = 0
	*B(p.Add(a, u(l0))) = b(y)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = C
d:
	d = 10
a:
	m.G0 = c + 16
	return d
b:
	return 0
}
func Fn55154(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, h, o, d, j, q, r, s, e, f, g, c, t i
	var w, x, y i
	_ = x
	k = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if b == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+68))
	if l != 0 {
		goto d
	}
	Fn58989(m, 205425, 503434, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *I(p.Add(a, v(u(l0))+100))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+104)) = e
	Fn9058(m, e)
	a = m.M
f:
	f = *I(p.Add(a, v(u(l0))+52))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+56)) = f
	Fn9058(m, f)
	a = m.M
g:
	g = *I(p.Add(a, v(u(l0))+40))
	if g == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+44)) = g
	Fn9058(m, g)
	a = m.M
h:
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
		goto i
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
i:
	return l0
a:
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn53150(m, l0+136)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = h
j:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn59057(m, b, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto j
	}
	goto b
c:
	return 0
}
func Fn55774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, c, j, e, k, l, f, n, o, q, r, s, t, w, x i
	var y, z, A, g i
	_ = o
	h = m.G0
	d = h - 16
	m.G0 = d
	if l2 != 0 {
		goto c
	}
	c = Fn58867(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 452, 1))) = b(e)
	*I(p.Add(a, v(u(c))+428)) = e
	k = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	Fn58903(m, c, (k^-1)&e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = Fn57894(m, l0, l1, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 10 {
		goto d
	}
	o = Fn58906(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	Fn58874(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn58876(m, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
e:
	m.G0 = d + 16
	return g
f:
	Fn58989(m, 795324, 506096, 230)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = Fn57894(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = y
		goto e
	}
a:
	return 0
d:
	*I(p.Add(a, v(u(c))+244)) = 2
	*I(p.Add(a, v(u(c))+216)) = 153401
	Fn58913(m, c, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn58777(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+216)) = 9359917
	*I(p.Add(a, v(u(c))+244)) = 0
	t = *I(p.Add(a, v(u(c))+296))
	if t != 10 {
		goto f
	}
	goto b
	goto b
}
func Fn55864(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, l, n, o, q, g, r, d, s, e, t, w, h, j, k i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	f = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(c)
	o = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	*I(p.Add(a, v(u(l0))+28)) = 1
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if g == c {
		goto a
	}
	r = *I(p.Add(a, v(u(l2))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+r<<2)), 0, 4)))
	if l0 != d {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4))) = s
	e = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4))) = e
	*I(p.Add(a, v(u(l2))+36)) = e
	t = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l2))+4)) = t
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*I(p.Add(a, u(l0))) = l1
	*B(p.Add(a, v(u(l2))+24)) = b(w)
	j = 40
	k = 1
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 4))) = k
	*I(p.Add(a, u(f))) = l
	return
a:
	h = 1
	*I(p.Add(a, v(u(l0))+40)) = h
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+32)) = h
	j = 36
	k = c
	goto b
}
func Fn55877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, l, n, o, q, g, r, d, s, e, t, w, h, j, k i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	f = m.G4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(c)
	o = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	*I(p.Add(a, v(u(l0))+28)) = 1
	q = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if g == c {
		goto a
	}
	r = *I(p.Add(a, v(u(l2))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g+r<<2)), 0, 4)))
	if l0 != d {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4))) = s
	e = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 80, 4))) = e
	*I(p.Add(a, v(u(l2))+36)) = e
	t = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l2))+4)) = t
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*I(p.Add(a, u(l0))) = l1
	*B(p.Add(a, v(u(l2))+24)) = b(w)
	j = 40
	k = 1
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+j)), 0, 4))) = k
	*I(p.Add(a, u(f))) = l
	return
a:
	h = 1
	*I(p.Add(a, v(u(l0))+40)) = h
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+32)) = h
	j = 36
	k = c
	goto b
}
func Fn56166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d j
	var c, e, f, g, h, k, l, n, o, q, r, s, t, w, x, a i
	d = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 72, 8)))
	if base.B2i32(d&-1057730421325825 == 0) != 0 {
		return 1
	}
	c = 0
	if d&-1057730421427905 != 0 {
		a = c
		goto a
	}
	e = m.G1
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 6224, 4)))
	if g == 8192 {
		a = c
		goto a
	}
	if d&100032 == 0 {
		goto c
	}
	if d&101504 == 0 {
		goto d
	}
	if d&99456 == 0 {
		a = c
		goto a
	}
	if d&640 == 128 {
		goto e
	}
	if d&1024 == 0 {
		a = c
		goto a
	}
	h = Fn56168(m, l2, l3, l0)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if h == 0 {
		a = c
		goto a
	}
e:
	l = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 48, 2))))
	if l&1822 != 0 {
		a = c
		goto a
	}
	n = *I(p.Add(b, v(u(l1))+36))
	if n == -2 {
		a = c
		goto a
	}
	o = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 84, 1))))
	if o&1 != 0 {
		a = c
		goto a
	}
	return 3
a:
	return a
d:
	w = Fn56168(m, l2, l3, l0)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		a = c
		goto a
	}
	a = 2
	goto a
c:
	q = *I(p.Add(b, v(u(l0))+4))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 164, 4)))
	s = Fn56171(m, l0, l2, l3, l1, 1, base.B2i32(r == 2))
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		a = c
		goto a
	}
	return 4
b:
	return 0
}
func Fn56215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, j, c, k, l, n, e, f, d, w, x, y, o, z, q i
	var A, r, s, t, C, D i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto d
	}
	h = l1 + 4
	e = h
	f = h
b:
	d = Fn9055(m, 20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = x
	y = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if o == 0 {
		goto f
	}
	*I(p.Add(a, u(l1))) = o
f:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	q = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + q
	r = d
	s = q
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(s)
	*I(p.Add(a, u(l0))) = r
	return
e:
	t = Fn9036(m, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(k) <= u(j) {
		goto h
	}
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		goto c
	}
	e = c
	f = c
	goto b
i:
	e = c
	f = c + 4
	goto b
h:
	if !(u(k) < u(j)) {
		r = c
		s = 0
		goto g
	}
	n = *I(p.Add(a, v(u(c))+4))
	if n != 0 {
		c = n
		goto c
	}
	goto i
a:
	return
}
func Fn56595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, aa, ab, ac, f, q, r, s, b, ad, d, ae, g, af, t i
	var w, x, ag, y, ah, ai, aj, ak, al, z, A, C, D, am, an, E i
	var ao, ap, F, G, aq, ar, h, as, at, K, au, L, N, O, k, av i
	var aw, P, Q, l, R, T, ax, n, U, V, W, o, ay, az, aA, aB i
	var aC, e, X, Y, aD, aE, aF, aG, aH i
	var aI j
	_ = af
	Z = m.G0
	c = Z - 32
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aa != 0 {
		goto c
	}
	ab = i(*H(p.Add(a, v(u(l0))+12)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+14)), 0, 1))))
	f = base.I32_div_u_s(l1, i(u((ab|ac<<16)&131040)>>5))
	q = 3
	if u(f) < u(q) {
		goto d
	}
	r = q
e:
	if f == 3 {
		goto f
	}
	s = r
g:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	ad = i(*B(p.Add(a, v(u(l0))+14)))
	if ad&2 != 0 {
		goto h
	}
	d = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	af = base.B2i32(g < d)
	if g < d {
		goto i
	}
	t = -137
j:
	w = ae + t
	if g < d {
		goto k
	}
	x = -125
l:
	ag = i(*B(p.Add(a, v(u(b))+40)))
	y = 8
	ah = i(*B(p.Add(a, v(u(b))+41)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 55, 1))))
	al = i(*B(p.Add(a, v(u(b))+54)))
	z = w - (x + (ag<<(uint(y)%32) | ah) - (ai<<(uint(y)%32) | aj) + i(u(ak<<1|al<<9+5)>>2))
	if u(w) < u(z) {
		goto m
	}
	A = z
n:
	T = A
o:
	ax = *I(p.Add(a, v(u(l0))+8))
	n = base.I32_div_u_s(T, i(u(ax)>>5)&4095)
	U = 3
	if u(n) < u(U) {
		goto p
	}
	V = U
q:
	if n == 3 {
		goto r
	}
	W = V
s:
	o = W
t:
	if s == o {
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+184))
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 64, 2))))
	if az != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 737
	*I(p.Add(a, v(u(c))+16)) = 513745
	aA = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aA
	aB = *I(p.Add(a, v(u(l0))+4))
	aC = *I(p.Add(a, v(u(l0))+8))
	aI = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = aI
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aB&(e-aC&131071) + 1
	X = 8
	Y = l0 + X
	aD = Fn53750(m, c+24, Y, 2, e, e, c+X, l2, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 184, 4)))
	Fn56593(m, aF, l0, Y, 0, o, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	Fn58989(m, 1429103, 513745, 852)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = f
	goto e
f:
	s = 2
	goto g
h:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	D = C & 255
	am = i(*B(p.Add(a, v(u(b))+40)))
	an = i(*B(p.Add(a, v(u(b))+41)))
	E = am<<8 | an
	if -1 < C {
		goto u
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	F = E + i(u(D<<8&32512|ao)>>1) + -120
	G = -132
v:
	aq = i(*H(p.Add(a, v(u(l0))+70)))
	ar = i(*H(p.Add(a, v(u(l0))+68)))
	h = *I(p.Add(a, v(u(l0))+64))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 43, 1))))
	at = i(*B(p.Add(a, v(u(h))+42)))
	K = -2
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 2))))
	if au != 0 {
		goto w
	}
	L = K
x:
	N = i(*B(p.Add(a, v(u(l0))+73)))
	if N != 0 {
		goto y
	}
	O = 0
z:
	k = aq*-20 - ar + (as|at<<8&32512+K)*L + O + -5
	if k < 0 {
		o = 0
		goto t
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	P = G + aw
	Q = P - F
	if u(P) < u(Q) {
		goto A
	}
	l = Q
B:
	if u(l) < u(k) {
		goto C
	}
	R = k
D:
	T = R
	goto o
i:
	t = -132
	goto j
k:
	x = -120
	goto l
m:
	A = d
	goto n
u:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	F = E + i(u(ap<<1|D<<9)>>2) + -125
	G = -137
	goto v
w:
	L = -6
	goto x
y:
	O = i(512) << (uint(N) % 32)
	goto z
A:
	l = av
	goto B
C:
	R = l
	goto D
p:
	V = n
	goto q
r:
	W = 2
	goto s
a:
	return
}
func Fn57590(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, c, r, s, g, h, t, j, w, d, e, x, k, l i
	var f, n, y, z, A, C i
	o = m.G0
	b = o - 16
	m.G0 = b
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if q == 0 {
		goto c
	}
	c = Fn57586(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	s = i(*B(p.Add(a, u(l0))))
	if s == 47 {
		goto e
	}
	g = 1409169
f:
	h = Fn9209(m, g, 67108864, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != -1 {
		d = h
		goto b
	}
g:
	Fn58989(m, 1075871, 515009, 2907)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn57596(m, 93291, b+12, 1020433, 1089314, b+8, 515009, 2917)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1494165, 515009, 2890)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = Fn9132(m, d)
	a = m.M
	if e != 0 {
		goto i
	}
	f = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = 0
	if f != 0 {
		goto h
	}
	n = Fn9118(m, d)
	a = m.M
	if n != 0 {
		goto k
	}
l:
	m.G0 = b + 16
	return
d:
	j = Fn9209(m, c, 67108864, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j == -1 {
		goto g
	}
	Fn9058(m, c)
	a = m.M
	d = j
	goto b
a:
	return
e:
	g = 1089853
	goto f
i:
	x = m.G1
	k = 28
	if e == 76 {
		goto m
	}
	l = e
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(x+k)), 0, 4))) = l
	f = -1
	goto j
m:
	l = k
	goto n
k:
	y = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(y+28)), 0, 4))) = n
	goto l
}
func Fn57920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, l, b, h, f, n, j, o, q, k, c, r, d, e, s, t i
	var w, x, y i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4)))
	if 0 <= b {
		goto c
	}
	f = -1
b:
	n = *I(p.Add(a, u(g)))
	j = Fn54508(m, 9, n, l, l1, f, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	if j != 0 {
		goto e
	}
	return j ^ 1
c:
	if b&536870912 != 0 {
		f = -2
		goto b
	}
	if b&268435456 != 0 {
		goto f
	}
	h = b & 268435455
g:
	f = h
	goto b
f:
	h = -5
	goto g
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4)))
	k = q & 268435455
	c = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 4)))
	if 0 <= d {
		goto h
	}
	e = -1
a:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	t = *I(p.Add(a, v(u(c))+32))
	w = *I(p.Add(a, v(u(c))+20))
	x = Fn57921(m, s, t, 1, w, r, l1+k, e)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
d:
	return 0
h:
	if d&536870912 != 0 {
		e = -2
		goto a
	}
	if d&268435456 != 0 {
		e = -5
		goto a
	}
	e = d&268435455 - k
	goto a
}
func Fn59234(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, q, c, r, s, t, d, w, x, y, z i
	var A, B, C, D, E, F, f, G, J, g i
	var K j
	_, _, _ = x, E, G
	e = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if e < n {
		g = e
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	q = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 2))) = h(q)
	*I(p.Add(a, u(b))) = 11515044
	c = l0 + 56
	Fn59214(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if s != 123 {
		goto e
	}
b:
	Fn59214(m, l0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *I(p.Add(a, u(c)))
	if d == 125 {
		goto f
	}
	if d != -1 {
		goto g
	}
	Fn59216(m, l0, 66308)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	f = 0
i:
	G = Fn60353(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	g = f
d:
	m.G0 = b + 64
	return g
a:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn60353(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
c:
	return 0
e:
	Fn59216(m, l0, 66308)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
f:
	z = Fn59244(m, l0, b, base.B2i32(o == 80))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn59214(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = z
	goto i
g:
	x = Fn60361(m, b, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn59490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, l, c, n, g, o, q, r, s, t, w, h, d, x, k i
	var y, z, A, B, C, D, E, F, e i
	var G, H j
	_ = C
	f = m.G0
	b = Fn59487(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = Fn60392(m, 104)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if c == 0 {
		goto f
	}
	g = Fn59765(m, c, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = g
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 1 <= t {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if h == 0 {
		goto a
	}
	d = h << 2
	if d != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = 11206224
	return b
b:
	return 0
a:
	return b
d:
	*I(p.Add(a, u(l2))) = 7
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4))) = e
	if e != 0 {
		goto a
	}
	goto d
i:
	E = Fn9055(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	e = E
	goto e
c:
	B = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	C = Fn59489(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if s < 1 {
		goto d
	}
	goto a
g:
	q = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	Fn60393(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto c
h:
	x = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if k == x {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	z = m.T0[k].(func(*base.Module, i, i) i)(m, y, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	e = z
	goto e
}
func Fn59521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, b, c, d, o, e, q, h, j, f, k, g, r, s, t i
	var w i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l <= l1 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+28))
	if n <= l1 {
		goto d
	}
c:
	*I(p.Add(a, v(u(l0))+24)) = -1
	return 0
d:
	b = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+24))
	if c < 0 {
		goto a
	}
	if b <= c {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+20))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+c<<2)), 0, 4)))
	if o == l1 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
	h = d
f:
	j = 0
	f = h
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l1 < k {
		goto h
	}
	g = j + 1
	*I(p.Add(a, v(u(l0))+24)) = g
	if b == g {
		goto b
	}
	j = g
	f = f + 4
	goto g
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+e<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = w
	return 1
b:
	Fn9185(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*I(p.Add(a, v(u(l0))+24)) = 0
	if b < 1 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+20))
	h = q
	goto f
e:
	e = c + 1
	*I(p.Add(a, v(u(l0))+24)) = e
	if u(e) < u(b) {
		goto i
	}
	*I(p.Add(a, v(u(l0))+24)) = -1
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r
	return 1
j:
	return 0
}
func Fn60372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var h, o, A, j, d, q, k, r, e, a, C, s, t, l, n, w i
	var f, D, x, y, z, E, g i
	h = 0
	if l4 < h {
		g = h
		goto a
	}
	if l3 != 0 {
		goto b
	}
	if l4 != 0 {
		g = h
		goto a
	}
b:
	o = 0
	A = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = i(*T(p.Add(c, v(u(l0))+4)))
	if j < o {
		goto c
	}
	d = j >> 5
d:
	if l1 < d {
		goto e
	}
	q = d
f:
	if l1 < 0 {
		goto g
	}
	k = q
h:
	r = d - k
	if l2 < r {
		goto i
	}
	e = r
j:
	if l2 < 0 {
		goto k
	}
	a = e
l:
	if l4 < a {
		goto m
	}
	if a < 1 {
		goto n
	}
	C = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if j&2 != 0 {
		goto o
	}
	s = C
p:
	t = 1
	l = l3
	n = s + k<<(uint(t)%32)
	w = e + t
q:
	f = i(*H(p.Add(c, base.MemoryEA(m, v(u(n)), 0, 2))))
	if 127 < u(f) {
		goto r
	}
	D = *I(p.Add(c, base.MemoryEA(m, v(u(i(u(f)>>3)&8188)), 11477312, 4)))
	if i(u(D)>>(uint(f)%32))&1 != 0 {
		x = f
		goto s
	}
r:
	x = 0
s:
	*B(p.Add(c, base.MemoryEA(m, v(u(l)), 0, 1))) = b(x)
	y = 1
	z = w + -1
	if y < z {
		l = l + y
		n = n + 2
		w = z
		goto q
	}
n:
	if a < 0 {
		g = e
		goto a
	}
m:
	if l4 <= a {
		goto t
	}
	E = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l3+a)), 0, 1))) = b(E)
t:
	g = a
a:
	return g
c:
	d = A
	goto d
e:
	q = l1
	goto f
g:
	k = 0
	goto h
i:
	e = l2
	goto j
k:
	a = o
	goto l
o:
	s = l0 + 6
	goto p
}
func Fn60601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, t, w, x, y, z, A, k, d, B, l, C, D, E, F, G i
	var e, c, f, g, J, n, K, L i
	var o, q, r, s j
	b = Fn60593(m, l0, l1, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < w {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	o = m.T0[y].(func(*base.Module, i) j)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	k = base.I32_wrap_i64(o)
	d = k<<1 + 2
	if d != 0 {
		goto c
	}
	c = 11206224
d:
	q = base.I64_extend32_s(o)
	if q < 1 {
		goto e
	}
	f = A
	g = c
	r = q
f:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(J)
	n = 2
	s = r + -1
	if s != 0 {
		f = f + n
		g = g + n
		r = s
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	K = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+k<<1)), 0, 2))) = h(K)
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = L | 32
b:
	return b
a:
	return 0
g:
	*I(p.Add(a, u(l3))) = 7
	return b
c:
	B = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if l == B {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	D = m.T0[l].(func(*base.Module, i, i) i)(m, C, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
i:
	if e == 0 {
		goto g
	}
	c = e
	goto d
h:
	F = Fn9055(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = F
	goto i
}
func Fn61254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, j, k, l, y, e, n, f, z, g, A, C, D, h, E i
	var o, q, F, G, H, K, L, N, r, O, P, Q, R, s, S, t i
	var w, x i
	_, _ = K, Q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 540, 4))) = l3
	c = l0 + 480
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if d == 0 {
		goto b
	}
	j = d + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = 0
	*I(p.Add(a, u(d))) = l
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = y - j
	if k == l {
		goto b
	}
	e = k
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if n != 0 {
		e = n
		goto c
	}
b:
	f = 0
	*I(p.Add(a, v(u(l0))+536)) = f
	*J(p.Add(a, v(u(l0))+528)) = 0
	*I(p.Add(a, v(u(l0))+524)) = l0 + 520
	*I(p.Add(a, v(u(l0))+520)) = 14814388
	z = m.G1
	g = z + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = f
	A = i(*B(p.Add(a, v(u(l0))+476)))
	if A != 1 {
		goto d
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1676, 4)))
	h = Fn61309(m, l1, D, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+472)) = h
	if h != 0 {
		goto e
	}
	o = *I(p.Add(a, u(g)))
	if o != 0 {
		goto f
	}
	q = -1
g:
	return q
d:
	s = Fn61310(m, l1, 25326, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+472)) = s
	if s != 0 {
		x = f
		goto h
	}
	t = *I(p.Add(a, u(g)))
	if t != 0 {
		goto i
	}
	w = -1
j:
	x = w
h:
	return x
a:
	return 0
e:
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 1))) = b(F)
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 252, 4)))
	K = m.T0[H].(func(*base.Module, i, i) i)(m, l0, 26)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 252, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, r, 26)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
f:
	q = o
	goto g
i:
	w = t
	goto j
}
func Fn61794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 1048576
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 1024
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(g))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(b))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(76), 4))), u(b))
	d = b
	for {
		t = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0+148+d, i(0), 4))), u(t))
		h = d + 4
		if h != 4096 {
			d = h
			continue
		}
		break
		break
	}
	if l1 != 0 {
		if l1 < 1 {
			A = 0
			base.AtomicStore32_8(m, l0, i(5), A)
		} else {
			l = i(u(l1) >> 10)
			n = l1 & 1023
			if n != 0 {
				x = l + 1
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(x))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(n))
			} else {
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(l))
			}
			y = 0
			base.AtomicStore32_8(m, l0, i(5), y)
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4)))))
			if u(z) < 1025 {
			} else {
				o = 1024
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(o))
				atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(144), 4))), u(o))
			}
		}
	} else {
		w = 0
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(140), 4))), u(w))
	}
	B = m.G0
	c = B - 32
	q = c + 16
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = e
	r = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e
	C = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[15]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[16]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[17]))), 0, 8))) = E
	return
}
func Fn61839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, c, r, s, t, w, x, h, j, y, f, z, A, C, d i
	var l, D, n, E, F, o, G, g i
	_, _, _ = w, A, E
	e = 0
	q = m.G0
	c = q - 528
	m.G0 = c
	r = Fn9478(m, l1)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = e
	s = Fn61836(m, l1, r, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18548520, 4)))
	*I(p.Add(a, k[18])) = x + 1
	g = e
b:
	m.G0 = c + 528
	return g
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	if h != 0 {
		d = h
		goto c
	}
	j = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18695388, 1))))
	if y == j {
		goto e
	}
	f = Fn52043(m, 18695284)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+468)) = f
	if f != 0 {
		d = f
		goto c
	}
e:
	A = 0
	C = *I(p.Add(a, k[18]))
	*I(p.Add(a, k[18])) = C + 1
	g = j
	goto b
a:
	return 0
c:
	l = Fn52062(m, 18695264, d, c+12, 516)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if u(l) < 2 {
		o = 0
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = Fn52061(m, 18695264, d, n+24, 516)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = n
f:
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(8), 4))), u(G))
	g = o
	goto b
}
func Fn62274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, b i
	var d, o, q, r, s, e, t, f, g, w, x, y, z, h, A, k j
	var C, D, E, F, G, H j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if l != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + n*88
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = o + d
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = q + r
				s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(s) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(t) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			if g == 0 {
			} else {
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				*J(p.Add(a, v(u(l0))+40)) = w + g
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
				*J(p.Add(a, v(u(l0))+48)) = x + y
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
				h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				if v(z) <= v(h) {
				} else {
					*J(p.Add(a, v(u(l0))+56)) = h
				}
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
				k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
				if v(k) <= v(A) {
				} else {
					*J(p.Add(a, v(u(l0))+64)) = k
				}
			}
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
			*J(p.Add(a, v(u(l0))+72)) = C + D
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
			*J(p.Add(a, v(u(l0))+80)) = E + F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
			*J(p.Add(a, v(u(l0))+88)) = G + H
		}
	}
	return
}
func Fn62275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, b i
	var d, o, q, r, s, e, t, f, g, w, x, y, z, h, A, k j
	var C, D, E, F, G, H j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if l != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + n*88
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = o + d
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = q + r
				s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(s) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(t) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			if g == 0 {
			} else {
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				*J(p.Add(a, v(u(l0))+40)) = w + g
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
				*J(p.Add(a, v(u(l0))+48)) = x + y
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
				h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				if v(z) <= v(h) {
				} else {
					*J(p.Add(a, v(u(l0))+56)) = h
				}
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
				k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
				if v(k) <= v(A) {
				} else {
					*J(p.Add(a, v(u(l0))+64)) = k
				}
			}
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
			*J(p.Add(a, v(u(l0))+72)) = C + D
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
			*J(p.Add(a, v(u(l0))+80)) = E + F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
			*J(p.Add(a, v(u(l0))+88)) = G + H
		}
	}
	return
}
func Fn62276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, b i
	var d, o, q, r, s, e, t, f, g, w, x, y, z, h, A, k j
	var C, D, E, F, G, H j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if l != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + n*88
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = o + d
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = q + r
				s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(s) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(t) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			if g == 0 {
			} else {
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				*J(p.Add(a, v(u(l0))+40)) = w + g
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
				*J(p.Add(a, v(u(l0))+48)) = x + y
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
				h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				if v(z) <= v(h) {
				} else {
					*J(p.Add(a, v(u(l0))+56)) = h
				}
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
				k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
				if v(k) <= v(A) {
				} else {
					*J(p.Add(a, v(u(l0))+64)) = k
				}
			}
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
			*J(p.Add(a, v(u(l0))+72)) = C + D
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
			*J(p.Add(a, v(u(l0))+80)) = E + F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
			*J(p.Add(a, v(u(l0))+88)) = G + H
		}
	}
	return
}
func Fn62277(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, b i
	var d, o, q, r, s, e, t, f, g, w, x, y, z, h, A, k j
	var C, D, E, F, G, H j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if l != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		if c == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
			b = c + n*88
			d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if d == 0 {
			} else {
				o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
				*J(p.Add(a, v(u(l0))+8)) = o + d
				q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
				r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
				*J(p.Add(a, v(u(l0))+16)) = q + r
				s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
				if v(s) <= v(e) {
				} else {
					*J(p.Add(a, v(u(l0))+24)) = e
				}
				t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
				if v(f) <= v(t) {
				} else {
					*J(p.Add(a, v(u(l0))+32)) = f
				}
			}
			g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			if g == 0 {
			} else {
				w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
				*J(p.Add(a, v(u(l0))+40)) = w + g
				x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
				y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
				*J(p.Add(a, v(u(l0))+48)) = x + y
				z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
				h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
				if v(z) <= v(h) {
				} else {
					*J(p.Add(a, v(u(l0))+56)) = h
				}
				A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
				k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
				if v(k) <= v(A) {
				} else {
					*J(p.Add(a, v(u(l0))+64)) = k
				}
			}
			C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
			D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
			*J(p.Add(a, v(u(l0))+72)) = C + D
			E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
			*J(p.Add(a, v(u(l0))+80)) = E + F
			G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
			H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
			*J(p.Add(a, v(u(l0))+88)) = G + H
		}
	}
	return
}
func Fn62318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, D, E, F, b, c, g, q, r, s, t, w, G, h, d j
	var e, i, x, y, z, A, B, H, k, l, n, C, I, K, L, N j
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	if base.B2i32(f == 0) == 0 {
		D = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
		E = *J(p.Add(a, v(u(l1))+112))
		F = *J(p.Add(a, v(u(l1))+104))
		b = E
		c = D
		g = F
	} else {
		o = 0
		b = -1
		c = o
		g = o
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if q == 0 {
		h = f
		d = b
		e = c
		i = g
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 8)))
		if v(r) < v(c) {
			s = c
		} else {
			s = r
		}
		t = *J(p.Add(a, v(u(l1))+152))
		if v(b) < v(t) {
			w = b
		} else {
			w = t
		}
		G = *J(p.Add(a, v(u(l1))+144))
		h = q + f
		d = w
		e = s
		i = G + g
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if x == 0 {
		k = h
		l = d
		n = e
		C = i
	} else {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 8)))
		if v(y) < v(e) {
			z = e
		} else {
			z = y
		}
		A = *J(p.Add(a, v(u(l1))+192))
		if v(d) < v(A) {
			B = d
		} else {
			B = A
		}
		H = *J(p.Add(a, v(u(l1))+184))
		k = x + h
		l = B
		n = z
		C = H + i
	}
	if k == 0 {
	} else {
		I = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = I + k
		K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(l0))+16)) = K + C
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		if v(L) <= v(l) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = l
		}
		N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		if v(n) <= v(N) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = n
		}
	}
	return
}
func Fn63605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, o, y, h, z, q, A, e, C, r, D, j, c, d, s, l i
	var t, E, w, n, F, f, g i
	_ = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if o == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, o)
	}
	h = 134
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if z != 1 {
		g = h
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004464, 4)))
		A = *I(p.Add(a, v(u(l0))+68))
		e = *I(p.Add(a, v(u(l0))+60))
		C = base.B2i32(e < 0)
		if e < 0 {
			r = A
		} else {
			r = e
		}
		if u(r) <= u(q) {
			g = h
		} else {
			D = *I(p.Add(a, v(u(l0))+64))
			if e < 0 {
				j = D
			} else {
				j = l0 + 64
			}
			if j == 0 {
				g = h
			} else {
				c = j + q*4592
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
				s = 64
				if u(d) < u(s) {
					l = d
				} else {
					l = s
				}
				*I(p.Add(a, v(u(l0))+v(k[19]))) = l
				t = l0 + 1003360
				if d == 0 {
					w = l
				} else {
					if d == 0 {
					} else {
						base.MemoryCopy(m, t, c, d)
					}
					E = *I(p.Add(a, v(u(l0))+v(k[19])))
					w = E
				}
				n = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(n)
				F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4)))
				f = *I(p.Add(a, v(u(c))+1100))
				if f == n {
				} else {
					if f == 0 {
					} else {
						base.MemoryCopy(m, l0+1003432, c+72, f)
					}
				}
				*I(p.Add(a, v(u(l0))+v(k[20]))) = F
				*I(p.Add(a, v(u(l0))+v(k[21]))) = f
				g = n
			}
		}
	}
	return g
}
func Fn63862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, o, y, h, z, q, A, e, C, r, D, j, c, d, s, l i
	var t, E, F, w, n, G, f, g i
	_ = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if o == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, o)
	}
	h = 134
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211266, 1))))
	if z != 1 {
		g = h
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297224, 4)))
		A = *I(p.Add(a, v(u(l0))+68))
		e = *I(p.Add(a, v(u(l0))+60))
		C = base.B2i32(e < 0)
		if e < 0 {
			r = A
		} else {
			r = e
		}
		if u(r) <= u(q) {
			g = h
		} else {
			D = *I(p.Add(a, v(u(l0))+64))
			if e < 0 {
				j = D
			} else {
				j = l0 + 64
			}
			if j == 0 {
				g = h
			} else {
				c = j + q*1056
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
				s = 64
				if u(d) < u(s) {
					l = d
				} else {
					l = s
				}
				*I(p.Add(a, v(u(l0))+v(k[22]))) = l
				t = l0 + 296120
				if d == 0 {
					w = l
				} else {
					if d == 0 {
					} else {
						E = *I(p.Add(a, u(c)))
						base.MemoryCopy(m, t, E, d)
					}
					F = *I(p.Add(a, v(u(l0))+v(k[22])))
					w = F
				}
				n = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(n)
				G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4)))
				f = *I(p.Add(a, v(u(c))+1036))
				if f == n {
				} else {
					if f == 0 {
					} else {
						base.MemoryCopy(m, l0+296192, c+8, f)
					}
				}
				*I(p.Add(a, v(u(l0))+v(k[23]))) = G
				*I(p.Add(a, v(u(l0))+v(k[24]))) = f
				g = n
			}
		}
	}
	return g
}
func Fn63876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, o, y, h, z, q, A, e, C, r, D, j, c, d, s, l i
	var t, E, w, n, F, f, g i
	_ = C
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if o == 0 {
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		base.MemoryCopy(m, y, l1, o)
	}
	h = 134
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if z != 1 {
		g = h
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004464, 4)))
		A = *I(p.Add(a, v(u(l0))+68))
		e = *I(p.Add(a, v(u(l0))+60))
		C = base.B2i32(e < 0)
		if e < 0 {
			r = A
		} else {
			r = e
		}
		if u(r) <= u(q) {
			g = h
		} else {
			D = *I(p.Add(a, v(u(l0))+64))
			if e < 0 {
				j = D
			} else {
				j = l0 + 64
			}
			if j == 0 {
				g = h
			} else {
				c = j + q*4592
				d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
				s = 64
				if u(d) < u(s) {
					l = d
				} else {
					l = s
				}
				*I(p.Add(a, v(u(l0))+v(k[19]))) = l
				t = l0 + 1003360
				if d == 0 {
					w = l
				} else {
					if d == 0 {
					} else {
						base.MemoryCopy(m, t, c, d)
					}
					E = *I(p.Add(a, v(u(l0))+v(k[19])))
					w = E
				}
				n = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(n)
				F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4)))
				f = *I(p.Add(a, v(u(c))+1100))
				if f == n {
				} else {
					if f == 0 {
					} else {
						base.MemoryCopy(m, l0+1003432, c+72, f)
					}
				}
				*I(p.Add(a, v(u(l0))+v(k[20]))) = F
				*I(p.Add(a, v(u(l0))+v(k[21]))) = f
				g = n
			}
		}
	}
	return g
}
func Fn64041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, f, B, d, ay, az, C, aA, aB, aC, V, aD, W, X, Y, aE i
	var aF, Z, aG, aa, ab, aH, c, g, b, aI, ac, e i
	var aJ, D, ad, ae, h, af, aK, l, aL, E, ag, ah, n, ai, aM, o j
	var aN, F, aj, ak, q, al, aO, r, am, G, H, aP, aQ, aR, aS, s j
	var K, t, L, an, ao, ap, aq, ar, aT, aU, N, w, O, x, P, as j
	var at, au, av, aw, aV, y, Q, ax, R, S, z, aW, A j
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	f = 134
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(d) < u(B) {
		e = f
		goto a
	}
	ay = *I(p.Add(a, k[25]))
	if u(B+ay*320) <= u(d) {
		e = f
		goto a
	}
	az = base.I32_rem_u_s(d-B, i(320))
	if d == 0 {
		e = f
		goto a
	}
	if az != 0 {
		e = f
		goto a
	}
	C = d + 24
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if aA != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = C
b:
	ab = 128
h:
	aJ = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = aJ
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(C+ab)), 0, 4)))
	*I(p.Add(a, v(u(l0))+28)) = aH
	c = l0 + 40
	g = *I(p.Add(a, v(u(l0))+12))
	b = l1 + 96
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = D
	if D == 0 {
		goto c
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	if v(ae) < v(ad) {
		goto c
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = h * ae
	*J(p.Add(a, v(u(c))+16)) = h * ad
	af = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, v(u(c))+8)) = h * af
	aK = base.I64_div_u_s(af, D)
	*J(p.Add(a, v(u(c))+24)) = h * aK
i:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = aL
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = E
	if E == 0 {
		goto d
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	if v(ah) < v(ag) {
		goto d
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = n * ah
	*J(p.Add(a, v(u(c))+64)) = n * ag
	ai = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(c))+56)) = n * ai
	aM = base.I64_div_u_s(ai, E)
	*J(p.Add(a, v(u(c))+72)) = n * aM
j:
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = aN
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = F
	if F == 0 {
		goto e
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	if v(ak) < v(aj) {
		goto e
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = q * ak
	*J(p.Add(a, v(u(c))+112)) = q * aj
	al = *J(p.Add(a, v(u(b))+88))
	*J(p.Add(a, v(u(c))+104)) = q * al
	aO = base.I64_div_u_s(al, F)
	*J(p.Add(a, v(u(c))+120)) = q * aO
k:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = am
	G = *J(p.Add(a, u(b)))
	if base.B2i32(G == 0) == 0 {
		goto l
	}
	H = 0
	s = H
	K = H
	t = -1
	L = H
m:
	an = *J(p.Add(a, v(u(b))+40))
	if an == 0 {
		N = G
		w = s
		O = K
		x = t
		P = L
		goto n
	}
	ao = *J(p.Add(a, v(u(b))+64))
	if v(ao) < v(s) {
		goto o
	}
	ap = ao
p:
	aq = *J(p.Add(a, v(u(b))+56))
	if v(t) < v(aq) {
		goto q
	}
	ar = aq
r:
	aT = *J(p.Add(a, v(u(b))+72))
	aU = *J(p.Add(a, v(u(b))+48))
	N = an + G
	w = ap
	O = aT + K
	x = ar
	P = aU + L
n:
	as = *J(p.Add(a, v(u(b))+80))
	if as == 0 {
		y = N
		Q = w
		ax = O
		R = x
		S = P
		goto s
	}
	at = *J(p.Add(a, v(u(b))+104))
	if v(at) < v(w) {
		goto t
	}
	au = at
u:
	av = *J(p.Add(a, v(u(b))+96))
	if v(x) < v(av) {
		goto v
	}
	aw = av
w:
	aV = *J(p.Add(a, v(u(b))+88))
	y = as + N
	Q = au
	ax = O + am
	R = aw
	S = aV + P
s:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = y
	if y == 0 {
		goto f
	}
	if v(Q) < v(R) {
		goto f
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = z * Q
	*J(p.Add(a, v(u(c))+160)) = z * R
	*J(p.Add(a, v(u(c))+152)) = z * S
	aW = base.I64_div_u_s(S, y)
	*J(p.Add(a, v(u(c))+168)) = z * aW
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = ax
	if T&3 != 2 {
		e = f
		goto a
	}
	aI = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	if T == aI {
		goto y
	}
	ac = 134
z:
	e = ac
a:
	return e
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 164, 4)))
	aC = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aC+384)), 0, 4)))
	if V != 0 {
		goto A
	}
	W = 0
B:
	X = *I(p.Add(a, v(u(d))+156))
	if u(W+-1) < u(aB) {
		goto C
	}
	Y = C
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = Y
	if X == 0 {
		goto b
	}
	aE = *I(p.Add(a, v(u(d))+164))
	aF = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aF+384)), 0, 4)))
	if Z != 0 {
		goto E
	}
	aa = 0
F:
	if u(aa+-1) < u(aE) {
		ab = 136
		goto h
	}
	goto b
A:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1968, 4)))
	W = aD
	goto B
C:
	Y = X
	goto D
E:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1968, 4)))
	aa = aG
	goto F
c:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = l
	goto i
d:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+112)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	goto j
e:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = r
	goto k
l:
	aP = *J(p.Add(a, v(u(b))+32))
	aQ = *J(p.Add(a, v(u(b))+24))
	aR = *J(p.Add(a, v(u(b))+16))
	aS = *J(p.Add(a, v(u(b))+8))
	s = aQ
	K = aP
	t = aR
	L = aS
	goto m
o:
	ap = s
	goto p
q:
	ar = t
	goto r
t:
	au = w
	goto u
v:
	aw = x
	goto w
f:
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = A
	goto x
y:
	ac = 0
	goto z
}
func Fn64098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L, k i
	var N j
	_, _, _ = t, A, K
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
	switch h & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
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
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297216, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297220, 4)))
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, c, l0+296192, D, E)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296188, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, l0+296120, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296112, 8)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, c, N, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return 0
}
func Fn64342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, l, n, o, e, q, h, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, K, L, k i
	var N j
	_, _, _ = t, A, K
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
	switch h & 65535 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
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
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004464, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003440, D, E)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003436, 4)))
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003368, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
g:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003360, 8)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, j, i) i)(m, c, N, 1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
b:
	return 0
}
func Fn65123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var k, l, c, d, g, h, f, n, o, j, q, r, s, t, w, x i
	var e i
	_ = s
	k = l8
	l = m.G0
	c = l - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l10
	*B(p.Add(a, v(u(c))+36)) = b(k)
	*I(p.Add(a, v(u(c))+28)) = l6
	*I(p.Add(a, v(u(c))+24)) = l5
	*I(p.Add(a, v(u(c))+16)) = l3
	*I(p.Add(a, v(u(c))+12)) = l2
	*I(p.Add(a, v(u(c))+8)) = l1
	d = 1
	if l11 != 0 {
		goto c
	}
	g = d
d:
	*I(p.Add(a, v(u(c))+40)) = g
	h = base.I32_wrap_i64(l7)
	*I(p.Add(a, v(u(c))+32)) = h
	*I(p.Add(a, v(u(c))+20)) = l4
	if 23 < u(l4) {
		e = d
		goto a
	}
	if 9999 < u(l1) {
		e = d
		goto a
	}
	if 12 < u(l2) {
		e = d
		goto a
	}
	if 31 < u(l3) {
		e = d
		goto a
	}
	if 59 < u(l5) {
		e = d
		goto a
	}
	if 59 < u(l6) {
		e = d
		goto a
	}
	if 999999 < u(h) {
		e = d
		goto a
	}
	f = Fn9798(m, 256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	o = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6328, 1))) = b(q)
	r = *I(p.Add(a, v(u(j))+1764))
	s = Fn19394(m, f, c+8, l9, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	w = Fn65119(m, l0, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = w
a:
	m.G0 = c + 48
	return e
c:
	g = 3
	goto d
b:
	return 0
}
func Fn66403(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, w, f, g, l, c, n, h, d, x, o, q, k, y, z i
	var A, r, e, s, B i
	var C j
	t = m.G0
	b = t - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w + l1
	f = l0 + 1040
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = f - g
	if u(l1) <= u(l) {
		e = l1
		s = g
		goto b
	}
	c = l0 + 16
	n = l1
	h = g
	d = l
c:
	if f != h {
		goto d
	}
	q = f
e:
	k = n - d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q - c
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	m.T0[z].(func(*base.Module, i, i))(m, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = c
	r = 1024
	if u(r) < u(k) {
		n = k
		h = c
		d = r
		goto c
	}
	e = k
	s = c
b:
	if e == 0 {
		goto g
	}
	base.MemoryFill(m, s, l2, e)
g:
	B = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = B + e
a:
	m.G0 = b + 16
	return
d:
	if d == 0 {
		goto h
	}
	base.MemoryFill(m, h, l2, d)
h:
	x = *I(p.Add(a, v(u(l0))+12))
	o = x + d
	*I(p.Add(a, v(u(l0))+12)) = o
	q = o
	goto e
f:
	return
}
func Fn66515(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, E, F, f, G, e, q, c, r, b, K, g, s, j, t, w i
	var x, y, l, L, z, n, N, A, o, O, B, P, C, D i
	d = 1
	if l0 == 0 {
		c = d
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if E == 0 {
		c = d
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if F == 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+28))
	if f == 0 {
		c = d
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if G != l0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 90 < e {
		goto c
	}
	switch e + -69 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		c = d
		goto a
	default:
	}
	if e == 42 {
		goto b
	}
	if e == 57 {
		goto b
	}
	c = d
a:
	if c != 0 {
		D = -2
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 2
	r = 0
	*I(p.Add(a, v(u(l0))+8)) = r
	*J(p.Add(a, v(u(l0))+20)) = 0
	b = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
	K = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+16)) = K
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if -1 < g {
		j = g
		goto e
	}
	s = 0 - g
	*I(p.Add(a, v(u(b))+24)) = s
	j = s
e:
	if j == 2 {
		goto f
	}
	t = 42
g:
	*I(p.Add(a, v(u(b))+4)) = t
	if j != 2 {
		goto h
	}
	w = 0
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 5820, 8))) = 0
	x = 0
	*H(p.Add(a, v(u(b))+v(k[26]))) = h(x)
	*I(p.Add(a, v(u(b))+2872)) = 14745160
	*I(p.Add(a, v(u(b))+2860)) = 14745140
	*I(p.Add(a, v(u(b))+2848)) = 14745120
	*I(p.Add(a, v(u(b))+40)) = -2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = w
	*I(p.Add(a, v(u(b))+2864)) = b + 2684
	*I(p.Add(a, v(u(b))+2852)) = b + 2440
	y = 148
	*I(p.Add(a, v(u(b))+2840)) = b + y
	l = y
j:
	L = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 2))) = h(L)
	z = l + 4
	if z != 1292 {
		l = z
		goto j
	}
	n = 0
k:
	N = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+2440+n)), 0, 2))) = h(N)
	A = n + 4
	if A != 120 {
		n = A
		goto k
	}
	o = 0
l:
	O = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+2684+o)), 0, 2))) = h(O)
	B = o + 4
	if B != 76 {
		o = B
		goto l
	}
	P = 1
	*H(p.Add(a, v(u(b))+1172)) = h(P)
	C = 0
	*I(p.Add(a, v(u(b))+v(k[27]))) = C
	*J(p.Add(a, v(u(b))+v(k[10]))) = 0
	*I(p.Add(a, v(u(b))+v(k[28]))) = C
	D = x
d:
	return D
b:
	c = 0
	goto a
c:
	q = e + -91
	if 22 < u(q) {
		goto m
	}
	if i(1)<<(uint(q)%32)&4198401 != 0 {
		goto b
	}
m:
	if e != 666 {
		c = d
		goto a
	}
	goto b
f:
	t = 57
	goto g
h:
	w = 1
	goto i
}
