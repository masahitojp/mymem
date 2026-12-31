package p212

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p211"
	"sync/atomic"
	p "unsafe"
)

func Fn175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, q, b, r, s, k, t, l, w, x, f, y, z, A, B, C i
	var D, E, g, F, G, c, H, J, K, h, L, N, O, P, Q, n i
	var R, S, T, U, V, d, e, W, X, Y, o i
	j = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531707, 5472, 375934)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 0
	Fn863(m, l0, 80, 786691, k, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = j
d:
	m.G0 = b + 16
	return o
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 560, 4)))
	f = Fn3352(m, w, l1, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn2948(m, f, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		goto e
	}
	B = Fn2949(m, f, 0, b+12, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < B {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531707, 5480, 375934)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	e = g
b:
	W = *I(p.Add(a, v(u(b))+12))
	Fn3736(m, e, W, 531707, 5507)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn3351(m, f)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		o = d
		goto d
	}
a:
	return 0
f:
	G = *I(p.Add(a, v(u(b))+12))
	c = Fn3730(m, G, 531707, 5484)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 531707, 5486, 375934)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 80, 524303, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	e = h
	goto b
g:
	N = Fn2949(m, f, c, b+12, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < N {
		goto h
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531707, 5491, 375934)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn863(m, l0, 80, 786691, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = 0
	e = c
	goto b
h:
	if l4 == 0 {
		goto i
	}
	S = *I(p.Add(a, v(u(b))+12))
	T = Fn173(m, l0, c, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	e = c
	goto b
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4))) = c
	V = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4))) = V
	d = 1
	e = 0
	goto b
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, A, j, B, k, C, D, E, l, F, n, G, H, o i
	var J, K, L, e, q, N, O, P, Q, r, R, S, T, d, U, f i
	var s, V, W, t, X, Y, Z, g, h, w, x, c i
	y = m.G0
	b = y - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l0 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531277, 549, 113683)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 32, 786690, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 16
	return c
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	if C != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531277, 553, 113683)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 32, 121, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = -2
		goto b
	}
a:
	return 0
e:
	n = -1
	if n < l2 {
		goto f
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531277, 558, 113683)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 32, 125, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = n
	goto b
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if K != 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if L == 0 {
		goto h
	}
g:
	e = 0
	q = Fn1261(m, l0, 5, l1, l2, e, e, 1, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if q < 1 {
		c = q
		goto b
	}
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if O != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531277, 569, 113683)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 32, 120, r, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = -1
	goto b
i:
	S = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 28, 4)))
	d = m.T0[T].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 1 <= d {
		goto j
	}
	f = d
	s = 0
k:
	V = *I(p.Add(a, v(u(l0))+8))
	if V != 0 {
		goto l
	}
	W = *I(p.Add(a, v(u(l0))+12))
	if W == 0 {
		g = f
		h = s
		goto m
	}
l:
	t = 0
	X = Fn1261(m, l0, 133, l1, l2, t, t, f, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(b))+12))
	g = X
	h = Z
m:
	if u(l2) < u(h) {
		goto n
	}
	w = h
o:
	if 0 < g {
		goto p
	}
	x = g
q:
	c = x
	goto b
j:
	*I(p.Add(a, v(u(b))+12)) = d
	f = 1
	s = d
	goto k
n:
	w = -1
	goto o
p:
	x = w
	goto q
}
func Fn1485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, r, s, f, c, d, b, g, t, h, j, k, l, w, x i
	var y, z, A, n, B, C, e i
	if l1 == 0 {
		return 1
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(o == 0) == 0 {
		goto c
	}
	q = Fn1373(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	return q
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if s != 0 {
		goto d
	}
	f = 1
	c = l1
	d = 0
	b = f
e:
	if c == 0 {
		e = f
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+4))
	if g <= b+-1 {
		goto f
	}
	t = *I(p.Add(a, u(l0)))
	h = t + d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = j + c
	*I(p.Add(a, u(h))) = k
	c = base.B2i32(u(k) < u(j))
	d = d + 4
	b = b + 1
	goto e
b:
	return 0
a:
	return e
f:
	if b+-1 != g {
		e = f
		goto a
	}
	z = Fn1370(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto g
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+12)) = 0
	l = Fn1486(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+4))
	if x == 0 {
		e = l
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = base.B2i32(y == 0)
	return l
g:
	n = 1
	B = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = B + n
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C+d)), 0, 4))) = c
	e = n
	goto a
}
func Fn1486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, o, q, h, r, s, t, e, w, j, k, b, c, d, f i
	var l, x i
	if l1 == 0 {
		return 1
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(n == 0) == 0 {
		goto c
	}
	g = Fn1373(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	return 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	s = Fn1485(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 1
	return s
d:
	q = *I(p.Add(a, v(u(l0))+4))
	if q != 0 {
		h = 1
		goto f
	}
	h = 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h
	return g
a:
	return 0
e:
	e = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if w != 1 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if !(u(l1) <= u(j)) {
		*I(p.Add(a, u(e))) = l1 - j
		k = 1
		*I(p.Add(a, v(u(l0))+12)) = k
		return k
	}
g:
	b = l1
	c = e
	d = 0
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = f - b
	if !(u(b) <= u(f)) {
		l = 1
		b = l
		c = c + 4
		d = d + l
		goto h
	}
	if f != b {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+4))
	if x+-1 != d {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = d
b:
	return 1
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, d, h, e, j, f, k, c, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, g, K, C, D, E, F, L, G, H i
	_ = L
	J = m.G0
	b = J - 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	d = l2 & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	h = 2
	e = l2 << (uint(h) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = e ^ d
	j = 1
	f = d << (uint(j) % 32)
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f ^ e
	k = f ^ d
	*I(p.Add(a, v(u(b))+12)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = k ^ e
	c = 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>4)&c)), 0, 4)))
	n = i(u(l3) >> (uint(j) % 32))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b+n&c)), 0, 4)))
	q = 7
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>(uint(q)%32))&c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>10)&c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>13)&c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>16)&c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>19)&c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>22)&c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l3)>>25)&c)), 0, 4)))
	A = i(u(l)>>26) ^ i(u(o)>>29) ^ i(u(r)>>23) ^ i(u(s)>>20) ^ i(u(t)>>17) ^ i(u(w)>>14) ^ i(u(x)>>11) ^ i(u(y)>>8) ^ i(u(z)>>5)
	B = 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b|i(u(l3)>>(uint(c)%32))&B)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+l3&q<<(uint(h)%32))), 0, 4)))
	C = o<<3 ^ K ^ l<<6 ^ r<<9 ^ s<<(uint(B)%32) ^ t<<15 ^ w<<18 ^ x<<21 ^ y<<24 ^ z<<27
	if l2&1073741824 != 0 {
		D = g ^ l3
		E = D<<30 ^ C
		F = i(u(D)>>2) ^ A
	} else {
		E = C ^ g<<30
		F = A ^ i(u(g)>>2)
	}
	L = base.B2i32(-1 < l2)
	if -1 < l2 {
		G = 0
	} else {
		G = n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = F ^ G
	if -1 < l2 {
		H = 0
	} else {
		H = l3 << 31
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = E ^ H
	return
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, c, r, b, s, t, d, f, g, h, j, k, l, n, o, w i
	var e, y, q i
	x = m.G0
	c = x - 128
	m.G0 = c
	base.MemoryFill(m, l0+4, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	base.MemoryFill(m, l0+44, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 1
	r = l0 + 80
	base.MemoryFill(m, r, i(0), i(40))
	b = l1 * 960
	s = 31
	t = 1
	d = l2 - l2>>(uint(s)%32)&l2<<(uint(t)%32)
	f = i(u((d^t)&255+-1) >> (uint(s) % 32))
	Fn2195(m, l0, b+9419648, f)
	a = m.M
	Fn2195(m, l0+40, b+9419688, f)
	a = m.M
	Fn2195(m, l0+80, b+9419728, f)
	a = m.M
	g = i(u((d^2)&255+-1) >> 31)
	Fn2195(m, l0, b+9419768, g)
	a = m.M
	Fn2195(m, l0+40, b+9419808, g)
	a = m.M
	Fn2195(m, l0+80, b+9419848, g)
	a = m.M
	h = i(u((d^3)&255+-1) >> 31)
	Fn2195(m, l0, b+9419888, h)
	a = m.M
	Fn2195(m, l0+40, b+9419928, h)
	a = m.M
	Fn2195(m, l0+80, b+9419968, h)
	a = m.M
	j = i(u((d^4)&255+-1) >> 31)
	Fn2195(m, l0, b+9420008, j)
	a = m.M
	Fn2195(m, l0+40, b+9420048, j)
	a = m.M
	Fn2195(m, l0+80, b+9420088, j)
	a = m.M
	k = i(u((d^5)&255+-1) >> 31)
	Fn2195(m, l0, b+9420128, k)
	a = m.M
	Fn2195(m, l0+40, b+9420168, k)
	a = m.M
	Fn2195(m, l0+80, b+9420208, k)
	a = m.M
	l = i(u((d^6)&255+-1) >> 31)
	Fn2195(m, l0, b+9420248, l)
	a = m.M
	Fn2195(m, l0+40, b+9420288, l)
	a = m.M
	Fn2195(m, l0+80, b+9420328, l)
	a = m.M
	n = i(u((d^7)&255+-1) >> 31)
	Fn2195(m, l0, b+9420368, n)
	a = m.M
	Fn2195(m, l0+40, b+9420408, n)
	a = m.M
	Fn2195(m, l0+80, b+9420448, n)
	a = m.M
	o = i(u((d^8)&255+-1) >> 31)
	Fn2195(m, l0, b+9420488, o)
	a = m.M
	Fn2195(m, l0+40, b+9420528, o)
	a = m.M
	Fn2195(m, l0+80, b+9420568, o)
	a = m.M
	w = 40
	base.MemoryCopy(m, c+8, l0+w, w)
	base.MemoryCopy(m, c+48, l0, i(40))
	e = 0
	for {
		if e == 40 {
			break
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(r+e)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c+88+e)), 0, 4))) = 0 - y
		e = e + 4
		continue
		break
	}
	q = i(u(l2&128) >> 7)
	Fn2195(m, l0, c+8, q)
	a = m.M
	Fn2195(m, l0+40, c+48, q)
	a = m.M
	Fn2195(m, l0+80, c+88, q)
	a = m.M
	m.G0 = c + 128
	return
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, x, y, h, z, A, j, B, C, l, D, E, c, F, G, H i
	var J, K, L, N, O, P, n, Q, R, S, o, q, d, r, T, e i
	var U, f, V, W, X, Y, Z, aa, s, ab, ac, ad, ae, af, t, ag i
	var ah, w, ai, aj, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto d
	}
	x = Fn3817(m, l1, l2, 253066, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 0 {
		goto e
	}
	z = Fn3817(m, l1, l2, 239128, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 0 {
		goto f
	}
	B = Fn3817(m, l1, l2, 356819, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto g
	}
	D = Fn3817(m, l1, l2, 322934, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
g:
	c = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	G = Fn3812(m, l1, l2, 35251, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = c
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+24))
	K = Fn3812(m, l1, l2, 226495, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = c
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	O = Fn3812(m, l1, l2, 35244, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = c
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+16))
	if n == 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+20))
	R = Fn3815(m, l1, l2, 484675, n, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		b = c
		goto b
	}
h:
	o = *I(p.Add(a, v(u(l0))+28))
	if o == 0 {
		goto i
	}
	q = 0
	d = q
j:
	r = d + 28
	if r == 420 {
		e = q
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	if T != o {
		d = r
		goto j
	}
	e = d + 9499808
k:
	if e != 0 {
		goto l
	}
	f = 0
m:
	if f == 0 {
		b = c
		goto b
	}
	V = Fn3814(m, l1, l2, 240467, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Y = Fn3812(m, l1, l2, 238686, X&1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		b = c
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+40))
	s = 1
	ab = Fn3812(m, l1, l2, 356800, i(u(aa)>>(uint(s)%32))&s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		b = c
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+40))
	ae = Fn3812(m, l1, l2, 31939, i(u(ad)>>2)&1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		b = c
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if t == 0 {
		goto n
	}
	ag = Fn3814(m, l1, l2, 66308, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = c
		goto b
	}
n:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if w == 0 {
		goto o
	}
	ai = Fn3814(m, l1, l2, 155499, w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = c
		goto b
	}
o:
	b = 1
b:
	return b
c:
	return 0
a:
	return 0
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = U
	goto m
}
func Fn4023(m *base.Module, l0 int32, l1 int32) int32 {
	var t u
	a := m.M
	var D, an, c, E, ao, b, ap, F, aq, l, G, H, K, ar, n, L i
	var N, O, as, o, P, Q, R, at, d, S, T, V, W, X, Y, au i
	var e, Z, aa, ab, ac, ad, ae, w, af, av, q, r, h, aw, ax, k i
	var x, ay, y, z, az, ag, aA, ah, ai, aj, ak, al, aB, aC, aD, aE i
	var s i
	var am, A, aF, aG, aH, B, aI, aJ, aK, C, aL, aM, aN, f, aO, aP j
	var aQ, aR, aS, aT, g, aU, aV, aW, aX, aY, aZ j
	_, _ = aA, aB
	D = 0
	an = m.G0
	c = an - 32
	m.G0 = c
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = am
	*J(p.Add(a, v(u(c))+8)) = am
	E = Fn3481(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if E == 0 {
		s = D
		goto c
	}
	b = Fn3731(m, 204, 530620, 554)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if b == 0 {
		s = D
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = E
	F = b + 36
	aq = m.G0
	l = aq - 32
	G = l + 16
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = A
	H = l + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = A
	aF = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = aF
	aG = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = aG
	aH = *J(p.Add(a, u(H)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 8))) = aH
	*I(p.Add(a, v(u(c))+20)) = F
	K = b + 132
	ar = m.G0
	n = ar - 32
	L = n + 16
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = B
	N = n + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = B
	aI = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = aI
	aJ = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+140)), 0, 8))) = aJ
	aK = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+148)), 0, 8))) = aK
	*I(p.Add(a, v(u(c))+24)) = K
	O = b + 60
	as = m.G0
	o = as - 32
	P = o + 16
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = C
	Q = o + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = C
	aL = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = aL
	aM = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 8))) = aM
	aN = *J(p.Add(a, u(Q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+76)), 0, 8))) = aN
	*I(p.Add(a, v(u(c))+28)) = O
	R = b + 156
	at = m.G0
	d = at - 48
	S = d + 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = f
	T = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = f
	V = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = f
	W = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = f
	X = d + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = f
	aO = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = aO
	aP = *J(p.Add(a, u(S)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+164)), 0, 8))) = aP
	aQ = *J(p.Add(a, u(T)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+172)), 0, 8))) = aQ
	aR = *J(p.Add(a, u(V)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+180)), 0, 8))) = aR
	aS = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+188)), 0, 8))) = aS
	aT = *J(p.Add(a, u(X)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+196)), 0, 8))) = aT
	*I(p.Add(a, v(u(c))+8)) = R
	Y = b + 84
	au = m.G0
	e = au - 48
	Z = e + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = g
	aa = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = g
	ab = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = g
	ac = e + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8))) = g
	ad = e + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = g
	aU = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aU
	aV = *J(p.Add(a, u(Z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+92)), 0, 8))) = aV
	aW = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = aW
	aX = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 8))) = aX
	aY = *J(p.Add(a, u(ac)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+116)), 0, 8))) = aY
	aZ = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+124)), 0, 8))) = aZ
	*I(p.Add(a, v(u(c))+12)) = Y
	ae = 2
	if ae < l0 {
		goto d
	}
	w = ae
e:
	af = Fn3731(m, w<<3, 530620, 439)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = w
	if af == 0 {
		goto f
	}
	s = b
c:
	m.G0 = c + 32
	return s
a:
	return 0
f:
	q = 0
g:
	if q != 12 {
		goto h
	}
	r = 0
i:
	if r == 8 {
		goto j
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+8+r)), 0, 4)))
	if h == 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aw == 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ax == 0 {
		goto b
	}
	k = h + 12
k:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), base.Ui32(x), base.Ui32(x|-2147483648)))
	if x != ay {
		goto k
	}
	y = h + 8
l:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(z), base.Ui32(z+1)))
	if z != az {
		goto l
	}
	ag = 2147483647
	aA = Fn9368(m, y, ag)
	a = m.M
	ah = *I(p.Add(a, u(k)))
	if ah&ag == 0 {
		goto b
	}
	ai = ah
m:
	aj = 0
	Fn9503(m, k, aj, ai, aj)
	a = m.M
	ak = *I(p.Add(a, u(k)))
	if ak&2147483647 != 0 {
		ai = ak
		goto m
	}
b:
	r = r + 4
	goto i
d:
	w = l0
	goto e
j:
	aC = *I(p.Add(a, v(u(b))+8))
	Fn3734(m, aC, 530620, 590)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn3734(m, b, 530620, 591)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = 0
	goto c
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+20+q)), 0, 4)))
	if al != 0 {
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	}
	q = q + 4
	goto g
}
func Fn5094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, l, e, n, B, o, f, g, C, D i
	var E, c, F, q, G, h, H, J, K, L, r, N, O, j, P, Q i
	var R, S, s, T, U, k, V, W, X, Y, d i
	_, _, _, _, _ = w, z, J, Q, W
	t = m.G0
	b = t - 80
	m.G0 = b
	if l1 == 0 {
		d = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = l3
	*I(p.Add(a, v(u(b))+68)) = 9359917
	*I(p.Add(a, v(u(b))+64)) = l2
	w = Fn1302(m, l0, 9324965, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch y {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = 0
	}
b:
	m.G0 = b + 80
	return d
a:
	return 0
e:
	d = 1
	goto b
g:
	l = l2 + 2
	e = 0
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n != 0 {
		goto i
	}
	o = -1
j:
	if o <= e {
		goto e
	}
	f = 0
	g = *I(p.Add(a, v(u(l1))+4))
	if g == f {
		c = f
		goto c
	}
	if e < 0 {
		c = f
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C <= e {
		c = 0
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+e<<2)), 0, 4)))
	c = E
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch F {
	case 0:
		goto k
	case 1:
		goto l
	default:
		d = f
		goto b
	}
f:
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = l2 + 2
	z = Fn1302(m, l0, 1558424, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
i:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = B
	goto j
d:
	e = e + 1
	goto h
l:
	r = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	j = Fn5298(m, r, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j == 0 {
		d = r
		goto b
	}
	*I(p.Add(a, v(u(b))+56)) = j
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = l
	Q = Fn1302(m, l0, 1409178, b+48)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn3734(m, j, 530349, 89)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	T = *I(p.Add(a, v(u(c))+4))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	k = Fn5298(m, s, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if k == 0 {
		d = s
		goto b
	}
	*I(p.Add(a, v(u(b))+32)) = k
	W = Fn1302(m, l0, 1562899, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn3734(m, k, 530349, 93)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
k:
	q = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = Fn5298(m, q, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		d = q
		goto b
	}
	*I(p.Add(a, v(u(b))+24)) = h
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = l
	J = Fn1302(m, l0, 1561212, b+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn3734(m, h, 530349, 83)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, f, H, z, h, J, K, L, d, g, N, j, k, A, l i
	var O, P, Q, R, n, o, B, q, S, T, U, V, r, s, C, t i
	var W, X, Y, Z, w, x, D, y, aa, ab, ac, ad, ae, E, af, b i
	var c, ag, ah, F, ai, aj i
	e = Fn5107(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	f = 0
f:
	if l2 != 0 {
		goto g
	}
	z = -1
h:
	if f < z {
		goto i
	}
	return e
a:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	Fn2573(m, 522116, c, 305846)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	F = 0
	Fn2574(m, 34, b, F, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn5108(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	return 0
e:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn2573(m, 522116, 41, 305846)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	E = 0
	Fn2574(m, 34, 524301, E, E)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		return 0
	}
b:
	return 0
i:
	h = 0
	if l2 == h {
		d = h
		goto d
	}
	if f < 0 {
		d = h
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if J <= f {
		d = 0
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+f<<2)), 0, 4)))
	d = L
d:
	if d == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	N = Fn9471(m, g, 306731)
	a = m.M
	if N != 0 {
		goto j
	}
	j = 524301
	k = 54
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if A == 0 {
		b = j
		c = k
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l == 0 {
		b = j
		c = k
		goto a
	}
	O = Fn9478(m, l)
	a = m.M
	P = Fn1068(m, A, l, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		b = j
		c = k
		goto a
	}
c:
	f = f + 1
	goto f
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = H
	goto h
j:
	R = Fn9471(m, g, 306785)
	a = m.M
	if R != 0 {
		goto k
	}
	n = 524301
	o = 61
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if B == 0 {
		b = n
		c = o
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if q == 0 {
		b = n
		c = o
		goto a
	}
	S = Fn9478(m, q)
	a = m.M
	T = Fn1068(m, B, q, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		b = n
		c = o
		goto a
	}
	goto c
k:
	V = Fn9471(m, g, 69014)
	a = m.M
	if V != 0 {
		goto l
	}
	r = 524301
	s = 68
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if C == 0 {
		b = r
		c = s
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if t == 0 {
		b = r
		c = s
		goto a
	}
	W = Fn9478(m, t)
	a = m.M
	X = Fn1068(m, C, t, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto c
	}
	b = r
	c = s
	goto a
l:
	Z = Fn9471(m, g, 69027)
	a = m.M
	if Z != 0 {
		b = 524550
		c = 79
		goto a
	}
	w = 524301
	x = 75
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if D == 0 {
		b = w
		c = x
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if y == 0 {
		b = w
		c = x
		goto a
	}
	aa = Fn9478(m, y)
	a = m.M
	ab = Fn1068(m, D, y, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = w
		c = x
		goto a
	}
	goto c
	goto c
}
func Fn5927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, r, s, g, t, c, w, x, h, y, j, z, A, k, C, l i
	var n, D, E, d, F, G, H, o, J, K, L, q, N, b, e i
	f = 0
	if l5 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
g:
	e = 1
c:
	return e
f:
	if u(l5) <= u(l3) {
		goto h
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 524512, 250, 232543)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 106, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
h:
	if l4 == 0 {
		e = f
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if c&2 != 0 {
		goto i
	}
	if u(l5) < 16 {
		goto j
	}
	if l5&7 == 0 {
		goto k
	}
j:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 524512, 184, 313204)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 230, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = -1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	goto g
a:
	return 0
l:
	b = l5 + -8
	goto b
d:
	D = *I(p.Add(a, v(u(l0))+48))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 4)))
	d = m.T0[E].(func(*base.Module, i, i, i, i, i, i) i)(m, l0+128, c<<29>>31&(l0+32), l1, l4, l5, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 524512, 214, 313204)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 102, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = -1
	goto b
e:
	if l1 != 0 {
		goto d
	}
	if j != 0 {
		goto n
	}
	l = l5
o:
	n = l + 8
	if n == 0 {
		e = f
		goto c
	}
	b = n
	goto b
k:
	if l1 == 0 {
		goto l
	}
	goto d
i:
	j = c & 1
	if l5&7 == 0 {
		goto e
	}
	if j != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 524512, 190, 313204)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 230, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = -1
	goto b
n:
	l = (l5 + 7) & -8
	goto o
m:
	if -1 < d {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 524512, 218, 313204)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 57, 217, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	b = -1
	goto b
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, k, d, l, f, n, o, q, r, s, t, w, x, y, g i
	var z, A, c i
	var B, e j
	h = m.G0
	b = h - 16
	m.G0 = b
	if l0 == l1 {
		goto g
	}
	k = m.G1
	d = k + 28
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = 0
	*I(p.Add(a, u(d))) = f
	n = base.AtomicLoad32_8u(m, f, i(17640228))
	if n&1 != 0 {
		goto c
	}
	o = Fn8947(m, 17640228)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = Fn9273(m, 2147483647, 1005282, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17640224, 4))) = r
	Fn8949(m, 17640228)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	e = Fn9459(m, l0, b+12, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, u(d)))
	if g == 0 {
		goto i
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if A != l1 {
		goto d
	}
	if g != 68 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	if 0 < e {
		c = 2147483647
		goto b
	}
	c = -2147483648
b:
	m.G0 = b + 16
	return c
f:
	c = 0
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto f
a:
	return 0
h:
	t = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn8950(m, 17640228)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto a
e:
	if -2147483649 < e {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	c = -2147483648
	goto b
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
	goto f
i:
	*I(p.Add(a, u(d))) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if z == l1 {
		goto e
	}
	goto d
j:
	if !(e < 2147483648) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 4
		c = 2147483647
		goto b
	}
	c = base.I32_wrap_i64(e)
	goto b
}
func Fn8762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, c, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, E, F, G, H, K, d, X, L, N, O, P, Q i
	var R, e, f, Y, Z, T, U, aa, ab i
	var g j
	V = m.G0
	b = V - 48
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(W) < 8 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+8))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	o = i(*S(p.Add(a, u(c))))
	q = i(*S(p.Add(a, v(u(c))+1)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	*J(p.Add(a, v(u(b))+16)) = g
	t = -48
	if u(q+t) < 10 {
		goto c
	}
	w = -87
d:
	if u(o+-48) < 10 {
		goto e
	}
	x = 9
f:
	y = -48
	if u(s+y) < 10 {
		goto g
	}
	z = -87
h:
	if u(r+-48) < 10 {
		goto i
	}
	A = 9
j:
	B = -48
	if u(n+B) < 10 {
		goto k
	}
	C = -87
l:
	if u(l+-48) < 10 {
		goto m
	}
	E = 9
n:
	F = -48
	if u(k+F) < 10 {
		goto o
	}
	G = -87
p:
	if u(h+-48) < 10 {
		goto q
	}
	H = 9
r:
	K = 16
	*D(p.Add(a, u(b))) = base.F64_promote_f32(base.F32_reinterpret_i32((q+w+(o+x)<<4)<<24 | (s+z+(r+A)<<4)&255 | (n+C+(l+E)<<4)&255<<8 | (k+G+(h+H)<<4)&255<<(uint(K)%32)))
	d = Fn9423(m, b+K, 24, 358900, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = N + d
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(O) <= u(P) {
		T = L
		U = N
		goto s
	}
	Q = P << 1
	R = O + 992
	if u(R) < u(Q) {
		goto t
	}
	e = R
u:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, L, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto v
	}
	Z = *I(p.Add(a, v(u(l1))+4))
	T = f
	U = Z
s:
	if d == 0 {
		goto w
	}
	base.MemoryCopy(m, T+U, b+16, d)
w:
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aa + d
b:
	m.G0 = b + 48
	return
v:
	Fn9185(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = t
	goto d
e:
	x = 0
	goto f
g:
	z = y
	goto h
i:
	A = 0
	goto j
k:
	C = B
	goto l
m:
	E = 0
	goto n
o:
	G = F
	goto p
q:
	H = 0
	goto r
a:
	return
t:
	e = Q
	goto u
}
func Fn8823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, c, r, d, s, t, w, e, f, Z, aa, x, y, z, ab, ac i
	var g, A, ad, C, D, E, F, G, k, l, ae, K, L, N, O, af i
	var ag, ah, ai, aj, ak, P, n, Q, R, S, T, o, q, al, U, V i
	var W, X, am, an i
	var ao j
	_ = ab
	Y = m.G0
	c = Y - 16
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+9) <= u(s) {
		x = r
		y = d
		goto c
	}
	t = s << 1
	w = d + 1001
	if u(w) < u(t) {
		goto d
	}
	e = w
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, r, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	x = f
	y = aa
c:
	z = x + y
	ab = 0
	ao = *J(p.Add(a, base.MemoryEA(m, 0, 1377661, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = ao
	ac = i(*B(p.Add(a, base.MemoryEA(m, 0, 1377669, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 1))) = b(ac)
	g = *I(p.Add(a, v(u(l1))+4))
	A = g + 9
	*I(p.Add(a, v(u(l1))+4)) = A
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = ad + 1
	C = *I(p.Add(a, u(l1)))
	D = g + 10
	E = *I(p.Add(a, v(u(l1))+8))
	if u(D) <= u(E) {
		L = C
		N = A
		O = D
		goto f
	}
	F = E << 1
	G = g + 1002
	if u(G) < u(F) {
		goto g
	}
	k = G
h:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, C, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l1))+4))
	L = l
	N = K
	O = K + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = O
	af = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 1))) = b(af)
	ag = 1344
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 2))) = h(ag)
	ah = 42
	*B(p.Add(a, v(u(c))+8)) = b(ah)
	*I(p.Add(a, v(u(c))+4)) = 9700532
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ai
	Fn8803(m, c+4, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = ak + -1
	P = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, v(u(l1))+4))
	Q = n + 1
	R = *I(p.Add(a, v(u(l1))+8))
	if u(Q) <= u(R) {
		V = P
		W = n
		X = Q
		goto i
	}
	S = R << 1
	T = n + 993
	if u(T) < u(S) {
		goto j
	}
	o = T
k:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, P, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+4))
	V = q
	W = U
	X = U + 1
i:
	*I(p.Add(a, v(u(l1))+4)) = X
	am = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(V+W)), 0, 1))) = b(am)
	m.G0 = c + 16
	return
b:
	Fn9185(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = t
	goto e
a:
	return
g:
	k = F
	goto h
j:
	o = S
	goto k
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, r, A, f, C, d, k, l, D, s, E, F, G, n, J, t i
	var o, w, K, L, q, x, e, y, N, O, j, z, P, Q, c i
	g = l2
	r = l3
	A = m.G0
	f = A - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 9359917
	switch r {
	case 0:
		d = g
		goto b
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if l1 == 0 {
		goto f
	}
	c = -8
a:
	m.G0 = f + 16
	return c
b:
	k = 0
	if l1 == k {
		n = k
		goto g
	}
	l = -8
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if D == 0 {
		c = l
		goto a
	}
	s = Fn9460(m, l1, f+12, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(f))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if G != 0 {
		goto h
	}
	if 65535 < u(s) {
		c = l
		goto a
	}
	n = s
g:
	if d == 17 {
		o = k
		goto i
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(n)
	J = 262
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))) = h(J)
	t = 1
	if d == 6 {
		c = t
		goto a
	}
	o = t
i:
	w = l0 + o<<2
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(n)
	K = 529
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 2))) = h(K)
	c = o + 1
	goto a
e:
	switch g {
	case 0, 17:
		d = 17
		goto b
	default:
		c = -8
		goto a
	}
d:
	switch g {
	case 0, 6:
		d = 6
		goto b
	default:
		c = -8
		goto a
	}
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(r)
	*B(p.Add(a, v(u(l0))+2)) = b(g)
	C = 0
	*H(p.Add(a, u(l0))) = h(C)
	c = 1
	goto a
h:
	if l4&1024 == 0 {
		goto j
	}
	c = -2
	goto a
c:
	return 0
j:
	Fn9321(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	q = Fn9319(m, l1)
	a = m.M
	if q == 0 {
		c = l
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if !(1 <= x) {
		c = 0
		goto a
	}
	e = *I(p.Add(a, v(u(q))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	if d != y {
		j = 0
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))) = b(y)
	N = i(*H(p.Add(a, u(e))))
	*H(p.Add(a, u(l0))) = h(N)
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))) = b(O)
	j = 1
k:
	if x == 1 {
		c = j
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	if d != z {
		c = j
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))) = b(z)
	P = i(*H(p.Add(a, v(u(e))+4)))
	*H(p.Add(a, v(u(l0))+4)) = h(P)
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))) = b(Q)
	c = j + 1
	goto a
}
func Fn9477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, O, P, Q, z, l, R, S, n, T, U, A, o, V, W, q i
	var X, J, C, r, Y, Z, s, aa, ab, ac, d, c, e, f, ap, D i
	var E, K, L, ad, ae, af, ag, N, t, w, x, g, h, j, F, G i
	var ah, ai, aj, ak, al, am, y, H, aq, an, ao, ar i
	if l2 != 0 {
		goto f
	}
	an = l0
	ao = l1
g:
	ar = Fn9478(m, ao)
	a = m.M
	return an - l0 + ar
f:
	k = l2 + -1
	if (l1^l0)&3 == 0 {
		goto h
	}
	t = l0
	w = l1
	x = k
c:
	if x == 0 {
		y = t
		H = w
		goto d
	}
	g = t
	h = w
	j = x
b:
	F = g
	G = h
	ah = j
i:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(ai)
	if ai == 0 {
		y = F
		H = G
		goto d
	}
	aj = 1
	ak = F + aj
	al = G + aj
	am = ah + -1
	if am != 0 {
		F = ak
		G = al
		ah = am
		goto i
	}
	y = ak
	H = al
d:
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aq)
	an = y
	ao = H
	goto g
h:
	O = 0
	if l1&3 == O {
		goto e
	}
	if k == 0 {
		goto e
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(P)
	if P != 0 {
		goto j
	}
	g = l0
	h = l1
	j = k
	goto b
a:
	if f == 0 {
		y = d
		H = c
		goto d
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ap == 0 {
		t = d
		w = c
		x = e
		goto c
	}
	if u(e) < 4 {
		t = d
		w = c
		x = e
		goto c
	}
	D = d
	E = c
	K = e
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ad = -2139062144
	if (16843008-L|L)&ad != ad {
		g = D
		h = E
		j = K
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = L
	ae = 4
	af = D + ae
	ag = E + ae
	N = K + -4
	if 3 < u(N) {
		D = af
		E = ag
		K = N
		goto k
	}
	t = af
	w = ag
	x = N
	goto c
e:
	d = l0
	c = l1
	e = k
	f = base.B2i32(k != O)
	goto a
j:
	Q = 1
	z = l0 + Q
	l = l2 + -2
	R = 0
	S = base.B2i32(l != R)
	n = l1 + Q
	if n&3 == R {
		d = z
		c = n
		e = l
		f = S
		goto a
	}
	if l == 0 {
		d = z
		c = n
		e = l
		f = S
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(T)
	if T == 0 {
		g = z
		h = n
		j = l
		goto b
	}
	U = 2
	A = l0 + U
	o = l2 + -3
	V = 0
	W = base.B2i32(o != V)
	q = l1 + U
	if q&3 == V {
		d = A
		c = q
		e = o
		f = W
		goto a
	}
	if o == 0 {
		d = A
		c = q
		e = o
		f = W
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(X)
	if X == 0 {
		g = A
		h = q
		j = o
		goto b
	}
	J = 3
	C = l0 + J
	r = l2 + -4
	Y = 0
	Z = base.B2i32(r != Y)
	s = l1 + J
	if s&J == Y {
		d = C
		c = s
		e = r
		f = Z
		goto a
	}
	if r == 0 {
		d = C
		c = s
		e = r
		f = Z
		goto a
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aa)
	if aa == 0 {
		g = C
		h = s
		j = r
		goto b
	}
	ab = 4
	ac = l2 + -5
	d = l0 + ab
	c = l1 + ab
	e = ac
	f = base.B2i32(ac != 0)
	goto a
}
func Fn11656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, z, k, A, C, f, D, E, l, F, c, d, G, H, n, K i
	var L, o, N, O, q, P, Q, g, r, R, S, s, T, U, t, V i
	var W, w, X, Y, h, x, Z, aa, ab, ac, y, ad, ae, j i
	e = 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 1))))
	if z != 0 {
		goto f
	}
	k = 11
g:
	A = Fn12006(m, l0, l1, 0, e, e, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		j = e
		goto c
	}
	f = 1
	D = Fn12006(m, l0, l1, f, 2, f, 11)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		j = f
		goto c
	}
	l = i(*B(p.Add(a, v(u(l0))+188)))
	F = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if d != 11 {
		goto d
	}
	if l&1 != 0 {
		goto d
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 212, 4)))
	n = m.T0[H].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 212, 4)))
	q = m.T0[O].(func(*base.Module, i) i)(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	Q = 11
	*B(p.Add(a, v(u(l0))+98)) = b(Q)
	if u(q) < u(n) {
		goto h
	}
	g = q
i:
	*B(p.Add(a, v(u(l0))+104)) = b(g)
	r = g & 255
	*I(p.Add(a, v(u(l0))+80)) = r + base.B2i32(r != 0) + 10
e:
	ae = 1
	*B(p.Add(a, v(u(l0))+105)) = b(ae)
	j = 0
c:
	return j
f:
	k = 12
	goto g
a:
	return 0
d:
	if d == 7 {
		goto b
	}
	if d == 12 {
		goto b
	}
	if d == 10 {
		goto b
	}
	if l&1 == 0 {
		goto j
	}
b:
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 216, 4)))
	s = m.T0[S].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 212, 4)))
	w = m.T0[W].(func(*base.Module, i) i)(m, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	Y = 12
	*B(p.Add(a, v(u(l0))+98)) = b(Y)
	if u(w) < u(s) {
		goto k
	}
	h = w
l:
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	x = h & 255
	*I(p.Add(a, v(u(l0))+80)) = x + base.B2i32(x != 0) + 19
	goto e
h:
	g = n
	goto i
j:
	Z = 31
	*B(p.Add(a, v(u(l0))+104)) = b(Z)
	aa = 254
	*B(p.Add(a, v(u(l0))+98)) = b(aa)
	ab = m.G1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = y
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	*I(p.Add(a, v(u(l0))+80)) = ad * 29
	goto e
k:
	h = s
	goto l
}
func Fn13271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, n, o, q, r, s, t, w, x, y, e, z, A, C, D i
	var E, F, c, f, G, H, J, K, L, k, N, O, g, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, l, an, ao, ap, aq, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if j == 0 {
		goto g
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 106, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if n&o != 0 {
		goto c
	}
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if e == 0 {
		goto h
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))))
	C = z & (A ^ -1)
	*B(p.Add(a, u(e))) = b(C)
	D = *I(p.Add(a, v(u(l0))+156))
	c = D
f:
	f = 0
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if l1 == c {
		h = f
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if l1 == G {
		goto i
	}
	*I(p.Add(a, v(u(l0))+168)) = l1
	H = Fn13824(m, l1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto j
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 108, 4)))
	k = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = k
	g = k
k:
	if g == -1 {
		goto b
	}
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 108, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != R {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 168, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 168, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if V != Z {
		goto b
	}
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 168, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 246 {
		goto l
	}
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 208, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 208, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if ah != al {
		goto b
	}
l:
	l = *I(p.Add(a, v(u(l0))+176))
	if l == 0 {
		h = f
		goto d
	}
	an = *I(p.Add(a, v(u(l1))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	base.MemoryCopy(m, an, ao, l)
	return 0
c:
	w = 1
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	x = Fn13798(m, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
g:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if q != 1 {
		goto m
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 17, 1))))
	if r == 0 {
		goto e
	}
	goto c
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1690, 1))))
	if t != 1 {
		goto e
	}
	goto c
a:
	return 0
h:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if E != 1 {
		c = d
		goto f
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 17, 1))) = b(F)
	c = d
	goto f
d:
	return h
b:
	ap = Fn13825(m, l1, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	h = ap
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = -1
	goto b
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	g = O
	goto k
}
func Fn14761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, c, g, d, w, x, y, z, A, C, D, E, F, G, h i
	var e, H, f, J, K, L, N, O, P, Q, R, T, U, V, W, X i
	var Y, Z, l, n, o, aa, q, ab, ac, ad, r i
	var ae, af, ag j
	_ = ab
	s = 0
	t = m.G0
	c = t - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	d = Fn11138(m, c+36, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, g, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto d
	}
	G = *I(p.Add(a, u(d)))
	Fn9058(m, G)
	a = m.M
d:
	if z == 0 {
		r = 1
		goto e
	}
	h = *I(p.Add(a, k[1]))
	e = Fn11138(m, c+36, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn11138(m, c+24, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, h, e, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < W {
		goto g
	}
	X = *I(p.Add(a, u(f)))
	Fn9058(m, X)
	a = m.M
g:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Y {
		goto h
	}
	Z = *I(p.Add(a, u(e)))
	Fn9058(m, Z)
	a = m.M
h:
	l = 0
	if N == l {
		o = l
		goto i
	}
	n = 1
	*B(p.Add(a, v(u(c))+12)) = b(n)
	o = n
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = o
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = l1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+16)) = aa
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = q
	*I(p.Add(a, v(u(c))+36)) = 8480
	ab = Fn26360(m, q, c+36, 1, 8, c+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(c))+20))
	r = base.B2i32(ad != 1)
e:
	m.G0 = c + 48
	return r
c:
	C = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto j
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
a:
	return 0
b:
	T = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < U {
		goto k
	}
	V = *I(p.Add(a, u(e)))
	Fn9058(m, V)
	a = m.M
k:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
f:
	P = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Q {
		goto l
	}
	R = *I(p.Add(a, u(f)))
	Fn9058(m, R)
	a = m.M
l:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto b
}
func Fn15051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, A, T, C, U, V, d, e, f, D, W, g, E, b, h, j i
	var k, X, c, l, Y, r, n, F, s, G, Z, J, t, w, x, K i
	var L, N, O, P, y, aa, ab, ac, o, z, Q, R, S, ad, ae i
	if l1 == 0 {
		goto h
	}
	if 1073741824 <= u(l1) {
		goto i
	}
	q = l1 << 2
	A = Fn9012(m, q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = A
	if C == 0 {
		d = A
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, C, U<<2)
	a = m.M
	V = *I(p.Add(a, u(l0)))
	d = V
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if q == 0 {
		goto k
	}
	base.MemoryFill(m, d, i(0), q)
k:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	D = base.I32_popcnt(l1)
	if 1 < u(D) {
		goto l
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 8
	E = *I(p.Add(a, u(e)))
	if E == 0 {
		goto a
	}
	b = E
	h = e
	j = g
m:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(D) {
		goto n
	}
	c = k & (l1 + -1)
d:
	if c != j {
		goto o
	}
	o = b
	z = j
e:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if Q != 0 {
		b = Q
		h = o
		j = z
		goto m
	}
a:
	return
i:
	Fn9770(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	S = 0
	*I(p.Add(a, u(l0))) = S
	if R == S {
		goto p
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn9018(m, R, ad<<2)
	a = m.M
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
b:
	return
l:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	W = base.I32_rem_u_s(f, l1)
	g = W
	goto c
n:
	if u(k) < u(l1) {
		c = k
		goto d
	}
	X = base.I32_rem_u_s(k, l1)
	c = X
	goto d
o:
	l = d + c<<2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if Y == 0 {
		*I(p.Add(a, u(l))) = h
		o = b
		z = c
		goto e
	}
	r = b
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if n == 0 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	if s != Z {
		goto f
	}
	J = 6
	t = 0
	if s == t {
		y = t
		goto g
	}
	w = F + J
	x = G + J
	K = s
r:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if L != N {
		goto s
	}
	O = 1
	P = K + -1
	if P != 0 {
		w = w + O
		x = x + O
		K = P
		goto r
	}
	y = t
g:
	if y == 0 {
		r = n
		goto q
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = n
	aa = *I(p.Add(a, u(l)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(r))) = ab
	ac = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = b
	o = h
	z = j
	goto e
s:
	y = L - N
	goto g
}
func Fn15297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, g, h, R, z, A, j, S, C, k, l, d, n, D, E i
	var T, F, o, q, G, r, s, t, e, H, J, U, K, L, w, f i
	var x, y, N, O, V, P i
	Q = m.G0
	c = Q - 384
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, u(l1)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	if R == 0 {
		goto c
	}
	if h != 0 {
		goto d
	}
	z = 9359917
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = z
	if g != 0 {
		goto f
	}
	A = 9359917
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	j = Fn9423(m, c+16, 356, 1485184, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
	if j == 0 {
		goto i
	}
	C = 356
	if u(j) < u(C) {
		goto j
	}
	k = C
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = k
	l = c + 16
	d = l0 + 200
	n = k
l:
	if n == 0 {
		goto m
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
	E = 1
	if D != 0 {
		l = l + E
		d = d + E
		n = n + -1
		goto l
	}
a:
	m.G0 = c + 384
	return
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = *I(p.Add(a, v(u(l1))+4))
	if q == 0 {
		goto n
	}
	G = 95
	if u(q) < u(G) {
		goto o
	}
	r = G
p:
	*I(p.Add(a, v(u(l0))+196)) = r
	s = r
	t = h
	e = l0 + 100
q:
	if s == 0 {
		goto r
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(H)
	J = 1
	if H != 0 {
		s = s + -1
		t = t + J
		e = e + J
		goto q
	}
b:
	if o == 0 {
		goto s
	}
	L = 255
	if u(o) < u(L) {
		goto t
	}
	w = L
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = w
	f = l0 + 564
	x = g
	y = w
v:
	if y == 0 {
		goto w
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		f = f + O
		x = x + O
		y = y + -1
		goto v
	}
	goto a
d:
	z = h
	goto e
f:
	A = g
	goto g
i:
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4))) = F
	*B(p.Add(a, v(u(l0))+200)) = b(F)
	goto a
h:
	return
j:
	k = j
	goto k
m:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(T)
	goto a
n:
	K = 0
	*I(p.Add(a, v(u(l0))+196)) = K
	*B(p.Add(a, v(u(l0))+100)) = b(K)
	goto b
o:
	r = q
	goto p
r:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(U)
	goto b
s:
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 820, 4))) = P
	*B(p.Add(a, v(u(l0))+564)) = b(P)
	goto a
t:
	w = o
	goto u
w:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(V)
	goto a
}
func Fn15650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, L, e, N, y, O, b, P, z, o, A, f, B, Q, C, d i
	var D, R, q, r, T, E, c, g, U, V, h, W, s, F, X, Y i
	var Z, aa, ab, ac, ad, ae, G, af, ag, ah, ai, H, t, J, w, x i
	var aj, K, ak, al, am, an, ao, ap, aq, ar, k, as, at, au, l i
	var av j
	_ = W
	n = 0
	L = m.G0
	e = L - 16
	m.G0 = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if N == n {
		l = n
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if y == 0 {
		l = n
		goto a
	}
	O = *I(p.Add(a, u(l1)))
	b = Fn9782(m, e+4, O, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+848))
	o = z + 20
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+16)), 4, 4)))
	if A == 0 {
		goto e
	}
	f = A
	B = o
g:
	Q = Fn15126(m, f+16, b)
	a = m.M
	C = base.I32_extend8_s(Q)
	if C < 0 {
		goto h
	}
	d = f
i:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(u(C)>>29)&4)), 0, 4)))
	if D != 0 {
		f = D
		B = d
		goto g
	}
	if d == o {
		goto e
	}
	R = Fn15126(m, b, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(R) {
		q = d
		goto j
	}
e:
	q = o
j:
	r = *I(p.Add(a, v(u(l0))+848))
	if q != r+20 {
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 28, 4)))
	E = r
	c = T
l:
	if c == E+32 {
		k = 0
		goto b
	}
	g = 0
	U = base.AtomicLoad32_8u(m, g, i(17692616))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	W = base.B2i32(h < g)
	if h < g {
		goto m
	}
	s = c + 16
n:
	if U != 1 {
		goto o
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	X = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 32, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i) i)(m, F, X, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa == 0 {
		goto f
	}
p:
	H = *I(p.Add(a, v(u(c))+4))
	if H == 0 {
		goto q
	}
	t = H
r:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if J != 0 {
		t = J
		goto r
	}
	K = t
s:
	ak = *I(p.Add(a, v(u(l0))+848))
	E = ak
	c = K
	goto l
a:
	m.G0 = e + 16
	return l
d:
	return 0
b:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < as {
		l = k
		goto a
	}
	at = *I(p.Add(a, u(b)))
	au = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
	l = k
	goto a
c:
	ao = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ap {
		goto t
	}
	aq = *I(p.Add(a, u(b)))
	ar = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto d
h:
	d = B
	goto i
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	am = Fn15645(m, l0, al, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	k = am
	goto b
m:
	s = V
	goto n
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	ah = Fn15645(m, l0, ag, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	k = ah
	goto b
o:
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, v(u(l1))+4))
	ae = *I(p.Add(a, v(u(c))+20))
	if h < g {
		goto u
	}
	G = h
v:
	af = Fn52146(m, ac, ad, s, G, l2, 92, 95, 37)
	a = m.M
	if af != 0 {
		goto p
	}
	goto f
u:
	G = ae
	goto v
q:
	w = c
w:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if w != aj {
		w = x
		goto w
	}
	K = x
	goto s
}
func Fn15756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, g, F, G, c, H, K, L, N, O, P, Q, R, S, T, U i
	var V, h, W, X, Y, Z, aa, o, q, r, s, d, e, ab, ac, ad i
	var ae, k, t, w, x, l, af, f, ag, ah, y, n, z, A, C, ai i
	var aj, ak, D, al, am i
	var an, ao, ap j
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	if u(E-g) < 232 {
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = g + 232
	c = g
f:
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, c, l0, i(232))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	K = Fn52156(m, l1, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = K
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	O = Fn52156(m, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = O
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	R = Fn52156(m, l1, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	U = Fn52156(m, l1, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = U
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if h == 441699 {
		goto c
	}
	if h == 441722 {
		goto c
	}
	if h != 441596 {
		goto h
	}
c:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 8))) = an
i:
	o = 148
	q = 0
	r = 1
j:
	s = q << 5
	d = c + o + s
	e = l0 + o + s
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = Fn52156(m, l1, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ac
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = ae
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 29, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 29, 1))) = b(k)
	if k == 0 {
		goto k
	}
	t = 8
	base.MemoryCopy(m, d+t, e+t, k)
k:
	w = 1
	if r&w != 0 {
		q = w
		r = 0
		goto j
	}
	x = *I(p.Add(a, u(l0)))
	if x != 0 {
		goto l
	}
	l = 9359917
m:
	af = Fn9478(m, l)
	a = m.M
	f = Fn52155(m, l1, l, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = f
	*J(p.Add(a, v(u(c))+8)) = 0
	if f != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+4)) = 0
b:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4))) = ak
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 8))) = ao
	D = 220
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = ap
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	Fn15757(m, c, l1, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
g:
	return c
e:
	F = Fn52150(m, l1, 232)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto f
	}
a:
	return 0
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Y = Fn52155(m, l1, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+68)) = Y
	aa = *I(p.Add(a, v(u(l0))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = aa
	goto i
l:
	l = x
	goto m
n:
	ah = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(c))+4)) = ah
	y = c + 8
	n = Fn15750(m, f, y)
	a = m.M
	if n == 0 {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if z == 47 {
		goto o
	}
	if z == 0 {
		*J(p.Add(a, v(u(c))+12)) = 4294967295
		goto b
	}
d:
	goto b
o:
	A = n + 1
	C = c + 12
	ai = Fn15749(m, A, C)
	a = m.M
	if ai == 0 {
		*I(p.Add(a, v(u(c))+16)) = 2
		goto b
	}
	aj = Fn15748(m, A, C)
	a = m.M
	if aj == 0 {
		*I(p.Add(a, v(u(c))+16)) = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
	goto d
}
func Fn16263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, e, f, t, w, g, d, x, y, z, A, C, h, D, E i
	var F, G, H, J, K, L, j, N, O, P, Q, R, S, T, U, l i
	var V, W, X, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah, ai, aj i
	var ak, o, al, am, an, ao, q, r, ap, aq, ar, as, at, au, av, aw i
	var ax i
	_, _, _, _, _, _ = J, S, aa, ai, as, aw
	s = m.G0
	c = s - 3088
	m.G0 = c
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	*I(p.Add(a, v(u(c))+8)) = l0
	*B(p.Add(a, v(u(c))+4)) = b(e)
	*I(p.Add(a, u(c))) = 9969820
	f = Fn28112(m, c, l0, l1, 9975144)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = w + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4))) = g
	*I(p.Add(a, v(u(l1))+340)) = g
	d = *I(p.Add(a, v(u(l1))+4))
	if d == 0 {
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1706, 1))))
	if x&1 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 152, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	C = *I(p.Add(a, v(u(l1))+48))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 24, 4)))
	J = m.T0[H].(func(*base.Module, i, i, i, i) i)(m, h, D, E, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l1))+48))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = *I(p.Add(a, u(l2)))
	O = *I(p.Add(a, v(u(l2))+4))
	P = *I(p.Add(a, k[2]))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, j, N, O, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(l1))+48))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	X = *I(p.Add(a, k[2]))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l, V, W, X)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l1))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ad = *I(p.Add(a, u(l3)))
	ae = *I(p.Add(a, v(u(l3))+4))
	af = *I(p.Add(a, k[2]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i, i) i)(m, n, ad, ae, af)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, v(u(l1))+56))
	o = *I(p.Add(a, v(u(l1))+160))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn16211(m, c+16, ak, o, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l1))+4))
	ao = *I(p.Add(a, v(u(l1))+56))
	q = 0
	r = Fn14721(m, an, ao, q, c+16, -1, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l4 == 0 {
		goto d
	}
	if r != 0 {
		goto b
	}
	aq = *I(p.Add(a, v(u(l1))+4))
	ar = *I(p.Add(a, v(u(l1))+56))
	as = Fn14822(m, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	m.G0 = c + 3088
	return f
a:
	return 0
d:
	if r != 120 {
		goto b
	}
	au = *I(p.Add(a, v(u(l1))+4))
	av = *I(p.Add(a, v(u(l1))+56))
	aw = Fn14820(m, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, c, g, x, y, z, A, C, D, E, F, G, H, h, l i
	var K, n, L, N, O, P, Q, o, e, R, S, T, U, V, W, q i
	var X, r, Y, Z, aa, s, ab, f, ac, t, ad i
	var ae j
	_ = P
	d = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+8)) = d
	if l0 == d {
		goto c
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+16)) = l1
	*I(p.Add(a, v(u(c))+12)) = l0
	*B(p.Add(a, v(u(c))+28)) = b(g)
	*I(p.Add(a, v(u(c))+20)) = 16044116
c:
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, 441618, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	C = *I(p.Add(a, v(u(c))+8))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = m.T0[D].(func(*base.Module, i, i) i)(m, F, c+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	if G == h {
		n = h
		goto e
	}
	l = 0
	Fn52178(m, 1819, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 1
e:
	L = *I(p.Add(a, v(u(c))+8))
	N = *I(p.Add(a, k[3]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = n
b:
	ac = i(*B(p.Add(a, v(u(c))+28)))
	if ac != 1 {
		goto f
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	ad = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ad)
	a = m.M
f:
	m.G0 = c + 32
	return f
a:
	Z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aa != 1 {
		goto g
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	ab = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ab)
	a = m.M
g:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return 0
d:
	o = 0
	e = Fn26321(m, o, 14771652, 8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e == 0 {
		f = o
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		r = 0
		goto h
	}
	q = 0
	Fn52178(m, 1819, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = 1
h:
	Fn26325(m, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = r
	goto b
}
func Fn16462(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, d, h, C, D, j, E, F, k, G, H, J, l, K, L i
	var N, n, O, P, Q, R, o, q, S, T, e, V, W, r, X, Y i
	var Z, s, aa, ab, ac, ad, b, t, ae, w, af, ag, ah, x, y, z i
	var A, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 3 {
		c = -1
		goto b
	}
	if f != 0 {
		goto f
	}
	g = 0
g:
	d = g
d:
	switch d {
	case 0:
		goto h
	default:
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	e = m.T0[T].(func(*base.Module, i) i)(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if W&1 == 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+16))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 36, 4)))
	m.T0[Y].(func(*base.Module, i))(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	s = 1
	if e == s {
		c = s
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aa, i(6288), 4)))))
	if ab == 0 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l0))+4))
	Fn24151(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return 1
b:
	return c
f:
	g = 1
	goto g
j:
	if b != 3 {
		A = y
		goto k
	}
	A = 0
k:
	*I(p.Add(a, v(u(l0))+8)) = A
	c = 0
	goto b
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	j = m.T0[D].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	switch j + 1 {
	case 0:
		goto l
	default:
	case 2:
		c = j
		goto b
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if F != 1 {
		goto m
	}
	k = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	m.T0[H].(func(*base.Module, i))(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
m:
	l = *I(p.Add(a, v(u(l0))+16))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, l, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+16))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	return 1
l:
	*I(p.Add(a, v(u(l0))+8)) = 3
	return -1
a:
	return 0
n:
	o = 1
	*I(p.Add(a, v(u(l0))+8)) = o
	d = o
	goto d
i:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if e != -1 {
		goto o
	}
	if b == 2 {
		goto p
	}
	t = 1
	ae = *I(p.Add(a, v(u(l0))+8))
	if base.B2i32(b == t)&base.B2i32(ae == t) == 0 {
		goto c
	}
p:
	w = *I(p.Add(a, v(u(l0))+16))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, w, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	*I(p.Add(a, v(u(l0))+8)) = x
	return x
c:
	z = 0
	*I(p.Add(a, v(u(l0))+8)) = z
	d = z
	goto d
o:
	y = 2
	if b != y {
		goto j
	}
	goto c
	goto c
}
func Fn16942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, e, w, x, y, z, A, C, D, E, F, G, h, k i
	var H, f, J, K, L, N, O, P, l, Q, R, S, T, n, U, V i
	var W, X, Y, o, Z, aa, ab, q, ac, ad, r, ae, g, d i
	var af j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if t != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if w != 0 {
		goto f
	}
	x = i(*B(p.Add(a, v(u(e))+272)))
	if x != 1 {
		goto d
	}
	y = i(*B(p.Add(a, v(u(e))+57)))
	if y != 0 {
		goto d
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 776, 4)))
	m.T0[A].(func(*base.Module, i))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 780, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	h = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h == 0 {
		goto e
	}
g:
	d = 0
b:
	m.G0 = c + 16
	return d
e:
	ac = *I(p.Add(a, v(u(l0))+44))
	ad = i(*B(p.Add(a, v(u(l0))+40)))
	if ad != 1 {
		goto h
	}
	r = 0
	*I(p.Add(a, v(u(l0))+36)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	ae = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ae)
	a = m.M
h:
	g = 0
	*B(p.Add(a, v(u(l0))+40)) = b(g)
	*I(p.Add(a, v(u(l0))+36)) = g
	*I(p.Add(a, v(u(l0))+28)) = g
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = ac
	d = l0 + 24
	goto b
i:
	Y = *I(p.Add(a, v(u(c))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	if o == 0 {
		goto j
	}
	Z = *I(p.Add(a, u(c)))
	m.T0[o].(func(*base.Module, i))(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
j:
	if Q == 0 {
		d = l1
		goto b
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		goto g
	}
	goto e
f:
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	d = l1
	goto b
c:
	k = 0
	H = i(*B(p.Add(a, v(u(l0))+106)))
	if H != 0 {
		d = k
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if J != 1 {
		goto l
	}
	K = *I(p.Add(a, u(f)))
	if K == 0 {
		d = k
		goto b
	}
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 664, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 16044356
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9780912
	*I(p.Add(a, v(u(c))+8)) = 5069
	*I(p.Add(a, u(c))) = 5070
	l = 0
	Q = Fn28891(m, f, l1, 1, l, O, l, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	goto i
a:
	return 0
m:
	S = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if n == 0 {
		goto n
	}
	U = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn16947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, e, t, w, x, y, z, A, C, D, E, F, g, G i
	var f, H, K, h, L, k, N, O, P, Q, l, R, S, T, n, U i
	var V, W, X, Y, o, Z, q, aa, ab, ac, d i
	var ad j
	r = m.G0
	c = r - 16
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if s != 1 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if t != 0 {
		goto g
	}
	w = i(*B(p.Add(a, v(u(e))+272)))
	if w != 1 {
		goto d
	}
	x = i(*B(p.Add(a, v(u(e))+57)))
	if x != 0 {
		goto d
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 776, 4)))
	m.T0[z].(func(*base.Module, i))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 780, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	g = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	if g == 0 {
		goto h
	}
e:
	d = 0
b:
	m.G0 = c + 16
	return d
i:
	Z = *I(p.Add(a, v(u(c))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if q == 0 {
		d = l
		goto b
	}
	aa = *I(p.Add(a, u(c)))
	m.T0[q].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto j
	}
	d = l
	goto b
h:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = o
	*B(p.Add(a, v(u(l1))+12)) = b(o)
	*J(p.Add(a, u(l1))) = 1
	d = l1
	goto b
g:
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	goto e
c:
	G = i(*B(p.Add(a, v(u(l0))+106)))
	if G != 0 {
		goto k
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if H != 1 {
		goto f
	}
	K = *I(p.Add(a, u(f)))
	if K != 0 {
		goto f
	}
k:
	h = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = k
	*B(p.Add(a, v(u(l1))+12)) = b(k)
	*J(p.Add(a, u(l1))) = 1
	d = l1
	goto b
a:
	return 0
f:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9780968
	*I(p.Add(a, v(u(c))+8)) = 5071
	*I(p.Add(a, u(c))) = P
	l = Fn28921(m, f, c, l1, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto i
	}
	S = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if n == 0 {
		goto l
	}
	U = *I(p.Add(a, u(c)))
	m.T0[n].(func(*base.Module, i))(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, l, s, c, Z, t, w, d, x, aa, y, z, A, B, n, C i
	var D, E, F, G, b, ab, H, K, L, N, e, O, ac, P, ad, o i
	var f, ae, Q, g, h, R, af, S, T, ag, ah, k, U, ai, aj, V i
	var q, W, X, ak, r, al, am i
	var an, ao, ap j
	Y = m.G0
	l = Y - 32
	m.G0 = l
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	Z = base.I32_div_s(s-c, i(12))
	if u(Z) < u(l1) {
		goto b
	}
	if l1 == 0 {
		z = c
		goto c
	}
	t = l1 * 12
	w = t
	d = c
d:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = an
	x = 8
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4))) = aa
	y = w + -12
	if y != 0 {
		w = y
		d = d + 12
		goto d
	}
	z = c + t
c:
	*I(p.Add(a, v(u(l0))+4)) = z
e:
	m.G0 = l + 32
	return
f:
	Fn17806(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *I(p.Add(a, u(l0)))
	B = base.I32_div_s(c-A, i(12))
	n = B + l1
	if 357913942 <= u(n) {
		goto f
	}
	C = 12
	D = base.I32_div_s(s-A, C)
	E = D << 1
	if u(n) < u(E) {
		goto g
	}
	F = n
h:
	if u(D) < 178956970 {
		goto i
	}
	G = 357913941
j:
	b = Fn17815(m, l+C, G, B, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	K = l1 * 12
	L = H + K
	N = K
	e = H
k:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = ao
	O = 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l2+O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 4))) = ac
	P = N + -12
	if P != 0 {
		N = P
		e = e + 12
		goto k
	}
	*I(p.Add(a, v(u(b))+8)) = L
	ad = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	ae = base.I32_div_s(o-f, i(-12))
	Q = ad + ae*12
	if o == f {
		k = f
		U = L
		goto l
	}
	g = Q
	h = f
m:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = ap
	R = 8
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+R)), 0, 4))) = af
	S = 12
	T = h + S
	if T != o {
		g = g + S
		h = T
		goto m
	}
	ag = *I(p.Add(a, v(u(b))+8))
	ah = *I(p.Add(a, u(l0)))
	k = ah
	U = ag
l:
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(l0))) = Q
	*I(p.Add(a, v(u(l0))+4)) = U
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, u(b))) = k
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aj
	*I(p.Add(a, v(u(b))+12)) = ai
	V = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(b))+8))
	if V == q {
		goto n
	}
	W = -12
	X = q - V + W
	ak = base.I32_rem_u_s(X, i(12))
	*I(p.Add(a, v(u(b))+8)) = q + (ak - X) + W
n:
	r = *I(p.Add(a, u(b)))
	if r == 0 {
		goto o
	}
	al = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, al-r)
	a = m.M
o:
	goto e
g:
	F = E
	goto h
i:
	G = F
	goto j
a:
	return
}
func Fn17874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, e, c, n, o, q, W, r, s, t, X, w, x, f, y, z i
	var A, B, b, Y, d, C, D, Z, g, E, F, aa, ab, G, ac, ad i
	var H, h, ae, K, k, L, af, ag, N, O, P, Q, R, l, ah, S i
	var ai i
	var aj, T, ak, al, U, am j
	V = m.G0
	e = V - 32
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(c) {
		goto b
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aj
	o = 8
	q = l1 + o
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4))) = W
	T = 0
	*J(p.Add(a, u(l1))) = T
	r = 0
	*I(p.Add(a, u(q))) = r
	s = 20
	t = l1 + s
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = X
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = ak
	*J(p.Add(a, v(u(l1))+12)) = T
	*I(p.Add(a, u(t))) = r
	S = c + 24
c:
	*I(p.Add(a, v(u(l0))+4)) = S
	m.G0 = e + 32
	return
d:
	Fn16109(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = *I(p.Add(a, u(l0)))
	x = base.I32_div_s(c-w, i(24))
	f = x + 1
	if 178956971 <= u(f) {
		goto d
	}
	y = base.I32_div_s(n-w, i(24))
	z = y << 1
	if u(f) < u(z) {
		goto e
	}
	A = f
f:
	if u(y) < 89478485 {
		goto g
	}
	B = 178956970
h:
	b = Fn16110(m, e+12, B, x, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = al
	C = 8
	D = l1 + C
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 4))) = Z
	U = 0
	*J(p.Add(a, u(l1))) = U
	g = 0
	*I(p.Add(a, u(D))) = g
	E = 20
	F = l1 + E
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 4))) = aa
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = am
	*J(p.Add(a, v(u(l1))+12)) = U
	*I(p.Add(a, u(F))) = g
	ab = *I(p.Add(a, v(u(b))+8))
	G = 24
	*I(p.Add(a, v(u(b))+8)) = ab + G
	ac = *I(p.Add(a, v(u(b))+4))
	ad = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, u(l0)))
	h = ad - H
	ae = base.I32_div_s(h, i(-24))
	K = ac + ae*G
	if h == g {
		goto i
	}
	base.MemoryCopy(m, K, H, h)
i:
	k = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(l0))) = K
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = k
	*I(p.Add(a, v(u(l0))+4)) = L
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ag
	*I(p.Add(a, v(u(b))+12)) = af
	*I(p.Add(a, u(b))) = k
	N = *I(p.Add(a, v(u(b))+4))
	O = *I(p.Add(a, v(u(b))+8))
	if N == O {
		goto j
	}
	P = O
k:
	Q = P + -24
	*I(p.Add(a, v(u(b))+8)) = Q
	Fn16124(m, Q)
	a = m.M
	R = *I(p.Add(a, v(u(b))+8))
	if N != R {
		P = R
		goto k
	}
j:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto l
	}
	ah = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, ah-l)
	a = m.M
l:
	S = L
	goto c
e:
	A = z
	goto f
g:
	B = A
	goto h
a:
	return
}
func Fn18065(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, E, F, l, G, H, K, L, n, N, o, O, P, f, Q i
	var R, q, S, c, d, T, r, U, V, g, W, h, X, Y, Z, aa i
	var ab, k, ac, ad, ae, af, s, ag, ah, ai, t, aj, e, w i
	var ak, x, y, al, am, z, A, an j
	_, _ = Z, ae
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if C != 1 {
		w = 0
		goto f
	}
	D = Fn18080(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if F&1 == 0 {
		goto h
	}
g:
	l = *I(p.Add(a, v(u(l0))+40))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	H = Fn18081(m, G, l+-104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if L&1 != 0 {
		goto b
	}
h:
	n = 0
	N = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < N-o {
		f = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+64))
	f = P
i:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = R + -1
	e = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	w = e
f:
	return w
b:
	q = *I(p.Add(a, v(u(l0))+36))
	S = *I(p.Add(a, v(u(l0))+40))
	if q == S {
		goto j
	}
	c = q
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = *I(p.Add(a, v(u(d))+12))
	if 7 < T-r {
		g = r
		goto m
	}
	Fn18082(m, d, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(d))+12))
	g = V
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = -5808590958014384161
	*I(p.Add(a, v(u(d))+12)) = g + 8
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if W == 0 {
		goto d
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ak == 0 {
		goto d
	}
	h = 0
	x = 0
n:
	X = *I(p.Add(a, v(u(c))+36))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+h)), 0, 4)))
	Z = Fn18065(m, Y+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = x + 1
	al = *J(p.Add(a, v(u(c))+40))
	if v(y) < v(al) {
		h = h + 4
		x = y
		goto n
	}
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ab == 0 {
		goto e
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if am == 0 {
		goto e
	}
	k = 0
	z = 0
o:
	ac = *I(p.Add(a, v(u(c))+48))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+k)), 0, 4)))
	ae = Fn18065(m, ad+-4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = z + 1
	an = *J(p.Add(a, v(u(c))+56))
	if v(A) < v(an) {
		k = k + 4
		z = A
		goto o
	}
e:
	s = c + 104
	ag = *I(p.Add(a, v(u(l0))+40))
	if s != ag {
		c = s
		goto k
	}
j:
	ah = Fn18083(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	t = 0
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if aj&1 == t {
		e = t
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn18106(m *base.Module, l0 int32) {
	a := m.M
	var E, c, n, o, F, G, q, H, r, d, s, t, K, L, N, w i
	var x, b, O, y, P, Q, R, e, z, S, A, f, g, T, B, U i
	var h, V, W, C, k, l, X, Y, Z, aa, D, ab, ac i
	var ad, ae, af, ag, ah j
	E = m.G0
	c = E - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(n) < 78 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = n + -78
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = F
	Fn18110(m, l0, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	q = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	r = q - H
	d = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, u(l0)))
	t = d - s
	if u(t) <= u(r) {
		goto f
	}
	if d == q {
		goto g
	}
	K = Fn9012(m, 4056)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = K
	Fn18111(m, l0, c+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
g:
	Y = Fn9012(m, 4056)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Y
	Fn18116(m, l0, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = D + 4
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = ab
	Fn18110(m, l0, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	w = 1
	if d == s {
		goto h
	}
	x = t >> (uint(w) % 32)
i:
	b = Fn18112(m, c+12, x, r>>2, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = Fn9012(m, 4056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	Fn18113(m, b, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		h = y
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	e = R
j:
	z = *I(p.Add(a, v(u(l0))+4))
	if e != z {
		goto k
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	S = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = S
	*I(p.Add(a, v(u(b))+4)) = z
	*J(p.Add(a, u(l0))) = ad
	ae = *J(p.Add(a, v(u(l0))+8))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	*J(p.Add(a, v(u(b))+8)) = ae
	A = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if A == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+8)) = f + (A-f+3)&-4
l:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, T-g)
	a = m.M
m:
	goto b
h:
	x = w
	goto i
c:
	W = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if C == k {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
n:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, l, X-l)
	a = m.M
o:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
d:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto p
	}
	Fn9018(m, h, 4056)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
k:
	B = e + -4
	Fn18115(m, b, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		h = 0
		goto d
	}
	e = B
	goto j
}
func Fn18821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, c, f, E, F, G, n, H, ad, g, K, ae, h, af, ag, o i
	var L, ah, N, k, l, O, q, P, r, s, ai, t, Q, aj, ak, al i
	var R, e, am, an, ao, S, ap, aq, T, ar, as, U, w, V, x, y i
	var at, z, A i
	var au, W, X d
	var Y, av, C, aw, Z, aa, ax, ab j
	ac = m.G0
	c = ac - 32
	m.G0 = c
	f = l0 + 72
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if E == 0 {
		goto d
	}
	F = 0
	G = E
	n = F
	H = F
e:
	ad = *I(p.Add(a, v(u(f))+4))
	g = ad + n
	K = g + 16
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if ae != 1 {
		o = G
		goto f
	}
	h = 0
	*B(p.Add(a, u(K))) = b(h)
	*I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4))) = h
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = h
	*I(p.Add(a, u(g))) = h
	ag = *I(p.Add(a, v(u(f))+8))
	o = ag
f:
	L = H + 1
	if u(L) < u(o) {
		G = o
		n = n + 32
		H = L
		goto e
	}
	*I(p.Add(a, v(u(f))+8)) = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	au = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, v(u(l0))+8)) = au
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l0))+24)) = ah
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	k = l1 + 80
	if N == k {
		goto g
	}
	l = N
	Y = 0
h:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if O == 0 {
		goto i
	}
	q = O
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if P != 0 {
		q = P
		goto j
	}
	t = q
k:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	C = av + Y
	if t != k {
		l = t
		Y = C
		goto h
	}
	if base.B2i32(C == 0) == 0 {
		goto l
	}
g:
	aw = *J(p.Add(a, v(u(l1))+24))
	if aw == 0 {
		goto m
	}
	W = d(1)
n:
	*D(p.Add(a, v(u(l0))+16)) = W
b:
	A = 0
c:
	m.G0 = c + 32
	return A
l:
	Z = *J(p.Add(a, v(u(l1))+24))
	X = base.F64_convert_i64_u(Z + C)
	*D(p.Add(a, v(u(l0))+16)) = base.F64_div(base.F64_convert_i64_u(Z), X)
	Q = 1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	ak = Fn18818(m, f, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		A = Q
		goto c
	}
	R = *I(p.Add(a, v(u(l1))+76))
	if R == k {
		goto b
	}
	e = R
	aa = 0
o:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	an = *I(p.Add(a, v(u(e))+16))
	ao = *I(p.Add(a, v(u(e))+20))
	S = Fn52155(m, am, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if S == 0 {
		A = Q
		goto c
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(aq)
	*I(p.Add(a, u(c))) = S
	T = *I(p.Add(a, v(u(e))+20))
	*I(p.Add(a, v(u(c))+12)) = T
	ar = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(c))+8)) = ar
	*I(p.Add(a, v(u(c))+4)) = T
	ab = ax + aa
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = base.F64_div(base.F64_convert_i64_u(ab), X)
	Fn18819(m, f, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(e))+4))
	if U == 0 {
		goto p
	}
	w = U
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if V != 0 {
		w = V
		goto q
	}
	z = w
r:
	if z != k {
		e = z
		aa = ab
		goto o
	}
	goto b
i:
	r = l
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r != ai {
		r = s
		goto s
	}
	t = s
	goto k
m:
	W = d(0)
	goto n
a:
	return 0
p:
	x = e
t:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x != at {
		x = y
		goto t
	}
	z = y
	goto r
}
func Fn18876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, c, z, h, A, C, E, k, e, F, l, n, G, H, K i
	var o, L, q, r, f, s, t, N, O, P, w, g, Q, R i
	var S, T, U, V, W j
	var X d
	x = 0
	y = m.G0
	c = y - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(x)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, v(u(l1))+4))
	if u(z-h) < 88 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = h + 88
	k = h
e:
	if k != 0 {
		goto f
	}
	g = 0
a:
	m.G0 = c + 128
	return g
d:
	A = Fn52150(m, l1, 88)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		k = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	Q = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if R == 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 0
g:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto b
f:
	e = Fn18716(m, k, l1, l0, c+7)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 8))) = 0
	*I(p.Add(a, v(u(e))+72)) = l1
	*I(p.Add(a, u(e))) = 10110180
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4))) = l
	n = e + 72
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	H = Fn18877(m, n, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if H != 0 {
		g = l
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+76))
	L = *I(p.Add(a, v(u(l0))+80))
	q = c + 84
	r = c + 28
	f = o
h:
	if f == o+L<<6 {
		goto i
	}
	s = f + 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = S
	T = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = T
	t = f + 20
	base.MemoryCopy(m, r, t, i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = r
	U = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = U
	V = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = V
	X = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	base.MemoryCopy(m, q, t, i(36))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = X
	*I(p.Add(a, v(u(c))+80)) = q
	N = i(*B(p.Add(a, v(u(c))+7)))
	if N != 0 {
		g = l
		goto a
	}
	Fn18878(m, n, c+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	f = f + 64
	goto h
i:
	P = i(*B(p.Add(a, v(u(c))+7)))
	if P != 0 {
		goto j
	}
	w = e
k:
	g = w
	goto a
j:
	w = 0
	goto k
}
func Fn19557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, c, G, l, n, o, q, H, K, d, L, N, O, r, s, P i
	var Q, e, R, t, S, T, h, w, k, x, y, z, U, A, V, W i
	var X, f, Y, C, g i
	var D, E j
	F = m.G0
	c = F - 32
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	n = *I(p.Add(a, v(u(l3))+24))
	if l == n {
		goto c
	}
	o = l - n
	if u(o) < 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = G
	q = 0
	Fn52178(m, 1582, q, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = q
a:
	m.G0 = c + 32
	return g
d:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn9693(m, 960, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if o != 1 {
		goto e
	}
	if d == 0 {
		g = d
		goto a
	}
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	N = *I(p.Add(a, v(u(l3))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	r = 2
	s = *I(p.Add(a, v(u(l3))+24))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(N+O<<(uint(r)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+s&255<<(uint(r)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = Q
	e = Fn19389(m, d, l1, c+8, c+28)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 956, 1))) = b(t)
		*I(p.Add(a, v(u(e))+952)) = t
		*I(p.Add(a, v(u(e))+948)) = 15060140
		*J(p.Add(a, v(u(e))+940)) = 0
		*I(p.Add(a, u(e))) = 10018796
		g = d
		goto a
	}
b:
	return 0
e:
	if d == 0 {
		g = d
		goto a
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	S = *I(p.Add(a, v(u(l3))+20))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	h = 2
	w = S + T<<(uint(h)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	x = k + 1
	y = 6
	z = 67108860
	U = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(x)>>(uint(y)%32))&z)), 0, 4)))
	A = 255
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+x&A<<(uint(h)%32))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(k)>>(uint(y)%32))&z)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+k&A<<(uint(h)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = X
	*I(p.Add(a, v(u(c))+24)) = V
	f = Fn19549(m, d, l1, c+8, c+28, c+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 956, 1))) = b(C)
	*I(p.Add(a, v(u(f))+952)) = C
	*I(p.Add(a, v(u(f))+948)) = 15060140
	*J(p.Add(a, v(u(f))+940)) = 0
	*I(p.Add(a, u(f))) = 10018796
	g = d
	goto a
}
func Fn20014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, e, aa, x, y, z, A, ab, C, r, ac, D, E, f, ad, F i
	var ae, h, af, G, ag, ah, s, H, ai, aj, c, K, L, N, k, ak i
	var O, al, am, l, P, t, Q, R, an, S, ao, w, T, ap, aq, d i
	var V, W, g i
	var n, ar, o, as, X, q, at, Y j
	Z = m.G0
	e = Z - 32
	m.G0 = e
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	y = *I(p.Add(a, v(u(l3))+24))
	if x == y {
		goto c
	}
	z = x - y
	if u(z) < 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aa
	A = 0
	Fn52178(m, 1582, A, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = A
b:
	m.G0 = e + 32
	return g
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if z != 1 {
		goto e
	}
	r = Fn9693(m, 128, C, 9685386)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = n
	D = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = D
	*I(p.Add(a, v(u(e))+24)) = 1089314
	E = 8
	f = Fn12992(m, r, e+E)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = n
	*I(p.Add(a, u(f))) = 9948728
	*B(p.Add(a, v(u(f))+98)) = b(E)
	*I(p.Add(a, v(u(f))+80)) = D
	ad = i(*B(p.Add(a, v(u(f))+107)))
	if ad&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(f))+80)) = 2
g:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8)))
	F = 1
	*B(p.Add(a, v(u(f))+103)) = b(F)
	*B(p.Add(a, v(u(f))+64)) = b(F)
	*J(p.Add(a, v(u(f))+56)) = ar
	*I(p.Add(a, u(f))) = 10115432
f:
	ae = *I(p.Add(a, v(u(l1))+12))
	h = Fn9693(m, 160, ae, 9685386)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h == 0 {
		g = h
		goto b
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = o
	G = 8
	ag = *I(p.Add(a, v(u(l3))+20))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	s = 2
	H = *I(p.Add(a, v(u(l3))+24))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ah<<(uint(s)%32)+i(u(H)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+H&255<<(uint(s)%32))), 0, 4)))
	c = Fn12992(m, h, e+G)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	K = 1
	*I(p.Add(a, v(u(c))+136)) = K
	*B(p.Add(a, v(u(c))+132)) = b(K)
	*I(p.Add(a, v(u(c))+128)) = s
	L = 0
	*I(p.Add(a, v(u(c))+112)) = L
	*I(p.Add(a, v(u(c))+124)) = r
	*I(p.Add(a, v(u(c))+120)) = aj
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(L)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	as = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	X = as * 21
	if base.I32_wrap_i64(j(v(X)>>32)) != 0 {
		goto h
	}
	N = base.I32_wrap_i64(X)
i:
	*I(p.Add(a, v(u(c))+80)) = N
	*I(p.Add(a, u(c))) = 9791460
	g = h
	goto b
a:
	return 0
e:
	k = Fn9693(m, 160, C, 9685386)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		g = k
		goto b
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = q
	O = 8
	al = *I(p.Add(a, v(u(l3))+20))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	l = 2
	P = al + am<<(uint(l)%32)
	t = *I(p.Add(a, v(u(l3))+24))
	Q = 6
	R = 67108860
	an = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(t)>>(uint(Q)%32))&R)), 0, 4)))
	S = 255
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+t&S<<(uint(l)%32))), 0, 4)))
	w = 1
	T = t + w
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(T)>>(uint(Q)%32))&R)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+T&S<<(uint(l)%32))), 0, 4)))
	d = Fn12992(m, k, e+O)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = q
	*I(p.Add(a, v(u(d))+136)) = w
	*B(p.Add(a, v(u(d))+132)) = b(w)
	*I(p.Add(a, v(u(d))+128)) = l
	V = 0
	*I(p.Add(a, v(u(d))+112)) = V
	*I(p.Add(a, v(u(d))+124)) = aq
	*I(p.Add(a, v(u(d))+120)) = ao
	*B(p.Add(a, v(u(d))+98)) = b(O)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(V)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = q
	at = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Y = at * 21
	if base.I32_wrap_i64(j(v(Y)>>32)) != 0 {
		goto j
	}
	W = base.I32_wrap_i64(Y)
k:
	*I(p.Add(a, v(u(d))+80)) = W
	*I(p.Add(a, u(d))) = 9791460
	g = k
	goto b
h:
	N = -1
	goto i
j:
	W = -1
	goto k
}
func Fn20700(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, J, t, g, d, K, h, w, e, x, y, f, z, k, L i
	var l, n, N, c, O, P, Q, A, o, q, B, R, T, C, r, D i
	var E, U, s, V, W, X, Y, Z, aa, ab, ac, ad, ae, F, af, G i
	var ag j
	_ = W
	H = m.G0
	b = H - 16
	m.G0 = b
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = J + -4
	*I(p.Add(a, v(u(l0))+4)) = t
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	d = Fn9646(m, b+4, 110321)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = g + 12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 4, 4)))
	if w == 0 {
		goto b
	}
	e = w
	x = h
e:
	y = Fn28863(m, e, e+16, d)
	a = m.M
	if y != 0 {
		goto f
	}
	f = e
g:
	if y != 0 {
		goto h
	}
	z = 0
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e+z)), 0, 4)))
	if k != 0 {
		e = k
		x = f
		goto e
	}
	if f == h {
		goto b
	}
	L = Fn28863(m, k, d, f+16)
	a = m.M
	if L == 0 {
		l = f
		goto j
	}
b:
	l = h
j:
	if l == g+12 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	if n == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if N == 10836944 {
		c = n
		goto k
	}
c:
	c = 0
k:
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < O {
		goto l
	}
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
l:
	if c == 0 {
		goto d
	}
	A = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q == o {
		goto m
	}
	B = 62 - base.I32_clz((q-o)>>2)<<1
n:
	Fn20701(m, o, q, B, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(c))+12))
	C = *I(p.Add(a, v(u(c))+8))
	if T == C {
		goto d
	}
	r = A
	D = C
	E = 0
o:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D+r)), 0, 4)))
	s = Fn9646(m, b+4, 124171)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn28858(m, U, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < ac {
		goto q
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ae = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
q:
	F = E + 1
	af = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+8))
	if u(F) < u((af-G)>>2) {
		r = r + 4
		D = G
		E = F
		goto o
	}
d:
	m.G0 = b + 16
	return g
a:
	return 0
f:
	f = x
	goto g
h:
	z = 4
	goto i
m:
	B = A
	goto n
p:
	Y = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < Z {
		goto r
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn20871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, f, R, S, T, U, s, V, n, W, X, Y, Z, aa, t, w i
	var ab, ac, o, ad, ae, af, ag, ah, x, y, ai, z, aj, ak, A, h i
	var c, C, D, al, am, E, an, k, ao, F, G, d, H, q, ap, aq i
	var K, L, e, N, r, ar, as, g i
	var l, O, P j
	Q = m.G0
	f = Q - 32
	m.G0 = f
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 84, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if 19 < u(s) {
		goto c
	}
	if i(1)<<(uint(s)%32)&949376 == 0 {
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if V != 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if n != 0 {
		goto f
	}
	t = 1016807
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = t
	w = 0
	Fn52178(m, 3588, w, f+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = w
b:
	m.G0 = f + 32
	return g
d:
	g = 0
	goto b
h:
	k = Fn9798(m, 168)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if l2 != l3 {
		goto i
	}
	if k == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+20))
	G = 0
	d = Fn12990(m, k)
	a = m.M
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = O
	*B(p.Add(a, v(u(d))+111)) = b(G)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = O
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(H)
	q = 1
	*I(p.Add(a, v(u(d))+136)) = q
	*B(p.Add(a, v(u(d))+132)) = b(q)
	*I(p.Add(a, v(u(d))+128)) = 2
	*I(p.Add(a, v(u(d))+112)) = G
	*I(p.Add(a, v(u(d))+124)) = F
	*I(p.Add(a, v(u(d))+120)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4))) = q
	*I(p.Add(a, u(d))) = 9832664
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 111, 1))))
	aq = H | ap
	*B(p.Add(a, v(u(d))+111)) = b(aq)
	*I(p.Add(a, u(d))) = 9836780
	g = d
	goto b
e:
	z = Fn9798(m, 216)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	A = *I(p.Add(a, v(u(l0))+20))
	h = 0
	c = Fn12990(m, z)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	*B(p.Add(a, v(u(c))+111)) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(C)
	D = 1
	*I(p.Add(a, v(u(c))+136)) = D
	*B(p.Add(a, v(u(c))+132)) = b(D)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = h
	*I(p.Add(a, v(u(c))+124)) = A
	*I(p.Add(a, v(u(c))+120)) = l1
	*I(p.Add(a, u(c))) = 9796956
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(h)
	*I(p.Add(a, v(u(c))+180)) = h
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+116)) = c + 120
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 111, 1))))
	*J(p.Add(a, v(u(c))+160)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = l
	am = al | C
	*B(p.Add(a, v(u(c))+111)) = b(am)
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 1))) = b(E)
	*I(p.Add(a, v(u(c))+208)) = E
	*I(p.Add(a, v(u(c))+204)) = 15060140
	*J(p.Add(a, v(u(c))+196)) = 0
	an = l2 ^ l3 ^ 1
	*B(p.Add(a, v(u(c))+192)) = b(an)
	*I(p.Add(a, v(u(c))+188)) = ak
	*I(p.Add(a, u(c))) = 9810380
	g = c
	goto b
c:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))))
	if ac != 1 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	if o != 0 {
		goto j
	}
	x = 1016807
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	y = 0
	Fn52178(m, 3589, y, f)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		g = y
		goto b
	}
a:
	return 0
f:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 144, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, n, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	t = aa
	goto g
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 144, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, o, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	x = ah
	goto k
i:
	if k == 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+20))
	L = 0
	e = Fn12990(m, k)
	a = m.M
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = P
	*B(p.Add(a, v(u(e))+111)) = b(L)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = P
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(e))+111)) = b(N)
	r = 1
	*I(p.Add(a, v(u(e))+136)) = r
	*B(p.Add(a, v(u(e))+132)) = b(r)
	*I(p.Add(a, v(u(e))+128)) = 2
	*I(p.Add(a, v(u(e))+112)) = L
	*I(p.Add(a, v(u(e))+124)) = K
	*I(p.Add(a, v(u(e))+120)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4))) = r
	*I(p.Add(a, u(e))) = 9832664
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 111, 1))))
	as = N | ar
	*B(p.Add(a, v(u(e))+111)) = b(as)
	*I(p.Add(a, u(e))) = 9835976
	g = e
	goto b
}
func Fn21999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, d, l, g, n, o, q, r, s, t, w, x, y, z, A i
	var C, e, D, E, h, F, G, H, J, K, f, L, N, O, P, Q i
	var R, T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad j
	_, _, _ = r, O, R
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn9646(m, c+4, 309876)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = Fn52206(m, 12, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if g == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	*I(p.Add(a, u(g))) = 9755492
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 1))) = b(q)
d:
	r = Fn28845(m, l1, d, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
f:
	e = Fn9646(m, c+4, 208812)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = m.T0[E].(func(*base.Module, i) i)(m, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, h, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	f = Fn52206(m, 20, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if f == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 0
	O = Fn9646(m, f+8, J)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
h:
	R = Fn28845(m, l1, e, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Y {
		goto j
	}
	Z = *I(p.Add(a, u(e)))
	aa = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
j:
	m.G0 = c + 16
	return
a:
	return
c:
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
e:
	t = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto k
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
b:
	U = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < V {
		goto l
	}
	W = *I(p.Add(a, u(e)))
	X = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Q = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, f)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto b
}
func Fn22256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, q, A, g, C, D, h, E, r, Q, s, l, R, T, U i
	var V, F, G, e, t, W, X, Y, Z, aa, c, ab, H, n, ac, o i
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, K, w, L, x, y, aK, z, N i
	var f, aL, aM, aN, aO, O, aP j
	_ = ag
	P = m.G0
	d = P - 80
	m.G0 = d
	q = l0 + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 4, 4)))
	if A == 0 {
		goto e
	}
	g = A
	C = q
f:
	D = Fn28863(m, g, g+16, l1)
	a = m.M
	if D != 0 {
		goto g
	}
	h = g
h:
	if D != 0 {
		goto i
	}
	E = 0
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 4)))
	if r != 0 {
		g = r
		C = h
		goto f
	}
	if h == q {
		goto e
	}
	Q = Fn28863(m, r, l1, h+16)
	a = m.M
	if Q == 0 {
		s = h
		goto k
	}
e:
	s = q
k:
	if s == l0+12 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if l == 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 6 {
		N = 1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	G = l + 12
	if F == G {
		goto a
	}
	e = F
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if t == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 6 {
		goto c
	}
	aa = *I(p.Add(a, v(u(e))+28))
	c = d + 8
	f = 0
	ab = m.G0
	H = 16
	n = ab - H
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+H)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = f
	ac = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if o != 0 {
		goto n
	}
o:
	ae = Fn9091(m, n, 0)
	a = m.M
	if ae != 0 {
		goto o
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	O = aN*1000000 + aO
p:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(af)
	*J(p.Add(a, v(u(c))+24)) = O
	m.G0 = n + 16
	ag = Fn9696(m, c, e+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = Fn22280(m, aa, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai != 0 {
		goto q
	}
	Fn22275(m, d+72, l2, c, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
q:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 63, 1))))
	if -1 < ay {
		goto r
	}
	az = *I(p.Add(a, v(u(d))+52))
	aA = *I(p.Add(a, v(u(d))+60))
	Fn9018(m, az, aA&2147483647)
	a = m.M
r:
	aB = i(*S(p.Add(a, v(u(d))+51)))
	if -1 < aB {
		goto s
	}
	aC = *I(p.Add(a, v(u(d))+40))
	aD = *I(p.Add(a, v(u(d))+48))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
s:
	aE = i(*S(p.Add(a, v(u(d))+31)))
	if -1 < aE {
		goto t
	}
	aF = *I(p.Add(a, v(u(d))+20))
	aG = *I(p.Add(a, v(u(d))+28))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
t:
	aH = i(*S(p.Add(a, v(u(d))+19)))
	if -1 < aH {
		goto c
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, v(u(d))+16))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
c:
	K = *I(p.Add(a, v(u(e))+4))
	if K == 0 {
		goto u
	}
	w = K
v:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if L != 0 {
		w = L
		goto v
	}
	z = w
w:
	if z != G {
		e = z
		goto m
	}
a:
	N = 0
l:
	m.G0 = d + 80
	return N
g:
	h = C
	goto h
i:
	E = 4
	goto j
b:
	return 0
d:
	al = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < am {
		goto x
	}
	an = *I(p.Add(a, v(u(c))+44))
	ao = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, an, ao&2147483647)
	a = m.M
x:
	ap = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ap {
		goto y
	}
	aq = *I(p.Add(a, v(u(c))+32))
	ar = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
y:
	as = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < as {
		goto z
	}
	at = *I(p.Add(a, v(u(c))+12))
	au = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, at, au&2147483647)
	a = m.M
z:
	av = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < av {
		goto A
	}
	aw = *I(p.Add(a, u(c)))
	ax = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto b
n:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6326, 1))) = b(ad)
	aL = *J(p.Add(a, v(u(o))+v(k[4])))
	aM = *J(p.Add(a, v(u(o))+v(k[5])))
	O = aL*1000000 + aM
	goto p
u:
	x = e
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x != aK {
		x = y
		goto B
	}
	z = y
	goto w
}
func Fn22329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, g, h, d, c, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, H, K, L, N, O, P, Q, R, T, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, k, l i
	var e, f i
	var aj, ak, al j
	n = m.G0
	b = n - 128
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 0 {
		goto e
	}
	h = l0 + 4
	e = h
	f = h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	m.G0 = b + 128
	return f
e:
	d = g
b:
	c = Fn22292(m, b+64, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn22292(m, b, d+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
	H = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < H {
		goto g
	}
	K = *I(p.Add(a, v(u(b))+44))
	L = *I(p.Add(a, v(u(b))+52))
	Fn9018(m, K, L&2147483647)
	a = m.M
g:
	N = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < N {
		goto h
	}
	O = *I(p.Add(a, v(u(b))+32))
	P = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, O, P&2147483647)
	a = m.M
h:
	Q = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < Q {
		goto i
	}
	R = *I(p.Add(a, v(u(b))+12))
	T = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, R, T&2147483647)
	a = m.M
i:
	U = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	W = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 119, 1))))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, v(u(b))+108))
	Z = *I(p.Add(a, v(u(b))+116))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
k:
	aa = i(*S(p.Add(a, v(u(b))+107)))
	if -1 < aa {
		goto l
	}
	ab = *I(p.Add(a, v(u(b))+96))
	ac = *I(p.Add(a, v(u(b))+104))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
l:
	ad = i(*S(p.Add(a, v(u(b))+87)))
	if -1 < ad {
		goto m
	}
	ae = *I(p.Add(a, v(u(b))+76))
	af = *I(p.Add(a, v(u(b))+84))
	Fn9018(m, ae, af&2147483647)
	a = m.M
m:
	ag = i(*S(p.Add(a, v(u(b))+75)))
	if -1 < ag {
		goto n
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ai = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
n:
	if v(ak) <= v(al) {
		goto o
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		d = k
		goto b
	}
	e = d
	f = d
	goto a
d:
	e = d
	f = d + 4
	goto a
c:
	return 0
f:
	s = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < t {
		goto p
	}
	w = *I(p.Add(a, v(u(c))+44))
	x = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, w, x&2147483647)
	a = m.M
p:
	y = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < y {
		goto q
	}
	z = *I(p.Add(a, v(u(c))+32))
	A = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, z, A&2147483647)
	a = m.M
q:
	B = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < B {
		goto r
	}
	C = *I(p.Add(a, v(u(c))+12))
	D = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
r:
	E = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < E {
		goto s
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto c
o:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l != 0 {
		d = l
		goto b
	}
	goto d
	goto d
}
func Fn22607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ct, e, f, cu, a2, cv, cw, G, a3, cx, w, a4, K, a5, L, N i
	var a6, O, P, a7, Q, a8, R, a9, ba, bb, bc, bd, cy, cz, be, S i
	var T, bf, U, bg, V, bh, bi, x, k, bj, l, cA, c, n, cB, W i
	var cC, X, Y, cD, bk, y, bl, cE, cF, Z, cG, bm, aa, ab, bn, ac i
	var bo, ad, bp, bq, br, z, ae, bs, af, ag, bt, ah, bu, ai, bv, bw i
	var cH, cI, aj, ak, bx, al, by, am, bz, bA, an, ao, bB, ap, bC, aq i
	var bD, bE, g, ar, bF, cJ, A, bG, as, bH, at, au, bI, av, aw, bJ i
	var ax, bK, ay, bL, bM, bN, bO, bP, cK, cL, bQ, az, aA, bR, aB, bS i
	var aC, bT, bU, C, o, bV, q, cM, d, r, cN, aD, cO, aE, aF, cP i
	var bW, D, bX, cQ, cR, aG, cS, bY, aH, aI, bZ, aJ, b0, aK, b1, b2 i
	var b3, E, aL, b4, aM, aN, b5, aO, b6, aP, b7, b8, cT, cU, aQ, aR i
	var b9, aS, ca, aT, cb, cc, aU, aV, cd, aW, ce, aX, cf, cg, h, cV i
	var ch, ci, cW, cX, cY, cZ, c0, cj, ck, c1, aY, cl, aZ, F, a0, cm i
	var cn i
	var c2, s, co, c3, cp, c4, t, cq, c5, cr, cs, a1, c6 j
	ct = m.G0
	e = ct - 16
	m.G0 = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 1
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 364, 4)))
	if u(a2) < 64 {
		goto p
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Fn19048(m, e+8, cv, a2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto f
	}
p:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 340, 4)))
	a3 = 0
	cx = m.G0
	w = cx - 16
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	if u(K) <= u(a4) {
		bd = a3
		goto g
	}
	a5 = 0
	L = a4
	N = -1
q:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if a6 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = a6
	O = 0
	P = w + 8
s:
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if a7 == 0 {
		goto t
	}
	Q = 0
	a8 = N - O
u:
	R = 1
	a9 = a8 + R
	if i(u(a7)>>(uint(Q)%32))&R == 0 {
		Q = Q + R
		a8 = a9
		goto u
	}
	x = a9
h:
	if x == -1 {
		goto v
	}
	c2 = *J(p.Add(a, v(u(e))+8))
	k = x
	s = c2
w:
	if s&1 == 0 {
		goto x
	}
	co = j(1)<<(uint(base.I64_extend_i32_u(k+1))%64) | s
	*J(p.Add(a, v(u(e))+8)) = co
	cp = co
y:
	l = *I(p.Add(a, v(u(f))+340))
	cA = m.G0
	c = cA - 16
	n = k + 1
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if u(cB) <= u(n) {
		g = -1
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	cC = *I(p.Add(a, u(l)))
	X = i(u(n) >> 5)
	Y = cC + X<<2
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = cD
	bk = 3
	y = i(u(n)>>(uint(bk)%32)) & bk
	if y == 0 {
		goto i
	}
	if y == 0 {
		goto i
	}
	base.MemoryFill(m, c+8, i(0), y)
i:
	bl = c + 8 | y
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 1))))
	cF = cE & (i(255) << (uint(n&7) % 32))
	*B(p.Add(a, u(bl))) = b(cF)
	Z = *I(p.Add(a, v(u(c))+8))
	if Y != W {
		goto z
	}
	cG = *I(p.Add(a, v(u(l))+8))
	bm = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z & (cG ^ bm)
	aa = 0
	ab = n&-32 + bm
A:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+aa)), 0, 1))))
	if bn == 0 {
		goto B
	}
	ac = 0
	bo = ab
C:
	ad = 1
	bp = bo + ad
	if i(u(bn)>>(uint(ac)%32))&ad == 0 {
		ac = ac + ad
		bo = bp
		goto C
	}
	g = bp
a:
	if g != -1 {
		k = g
		s = cp
		goto w
	}
v:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 344, 4)))
	bF = 0
	cJ = m.G0
	A = cJ - 16
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	if u(as) <= u(bG) {
		bP = bF
		goto j
	}
	bH = 0
	at = bG
	au = -1
D:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if bI == 0 {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4))) = bI
	av = 0
	aw = A + 8
F:
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if bJ == 0 {
		goto G
	}
	ax = 0
	bK = au - av
H:
	ay = 1
	bL = bK + ay
	if i(u(bJ)>>(uint(ax)%32))&ay == 0 {
		ax = ax + ay
		bK = bL
		goto H
	}
	C = bL
k:
	if C == -1 {
		goto I
	}
	c4 = *J(p.Add(a, v(u(e))+8))
	o = C
	t = c4
J:
	if t&1 == 0 {
		goto K
	}
	cq = j(1)<<(uint(base.I64_extend_i32_u(o+1))%64) | t
	*J(p.Add(a, v(u(e))+8)) = cq
	cr = cq
L:
	q = *I(p.Add(a, v(u(f))+344))
	cM = m.G0
	d = cM - 16
	r = o + 1
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if u(cN) <= u(r) {
		h = -1
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	cO = *I(p.Add(a, u(q)))
	aE = i(u(r) >> 5)
	aF = cO + aE<<2
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = cP
	bW = 3
	D = i(u(r)>>(uint(bW)%32)) & bW
	if D == 0 {
		goto l
	}
	if D == 0 {
		goto l
	}
	base.MemoryFill(m, d+8, i(0), D)
l:
	bX = d + 8 | D
	cQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	cR = cQ & (i(255) << (uint(r&7) % 32))
	*B(p.Add(a, u(bX))) = b(cR)
	aG = *I(p.Add(a, v(u(d))+8))
	if aF != aD {
		goto M
	}
	cS = *I(p.Add(a, v(u(q))+8))
	bY = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aG & (cS ^ bY)
	aH = 0
	aI = r&-32 + bY
N:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aH)), 0, 1))))
	if bZ == 0 {
		goto O
	}
	aJ = 0
	b0 = aI
P:
	aK = 1
	b1 = b0 + aK
	if i(u(bZ)>>(uint(aJ)%32))&aK == 0 {
		aJ = aJ + aK
		b0 = b1
		goto P
	}
	h = b1
b:
	if h != -1 {
		o = h
		t = cr
		goto J
	}
I:
	cV = *I(p.Add(a, u(f)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 444, 4)))
	if ch == 64 {
		goto e
	}
	ci = *I(p.Add(a, v(u(f))+4))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(cW)), 380, 4)))
	cY = m.T0[cX].(func(*base.Module, i) i)(m, ci)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto f
	}
	if cY == 0 {
		goto e
	}
	c0 = *I(p.Add(a, v(u(f))+160))
	cj = c0 + ch*112
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 12, 4)))
	if ck == 0 {
		goto e
	}
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 52, 4)))
	aY = c1 + 16
	cl = ck * 24
Q:
	aZ = e + 8
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 2))))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	if cs&1 == 0 {
		goto R
	}
	a0 = F + 0
	cm = F + 1
	if cm != 64 {
		goto S
	}
	if a0 == 64 {
		a1 = 0
		goto m
	}
	a1 = j(-1) << (uint(base.I64_extend_i32_u(a0)) % 64)
m:
	*J(p.Add(a, u(aZ))) = cs & (a1 ^ -1)
T:
	cn = cl + -24
	if cn != 0 {
		aY = aY + 24
		cl = cn
		goto Q
	}
e:
	c6 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c6
	m.G0 = e + 16
	return
f:
	return
n:
	x = -1
	goto h
g:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	cz = *I(p.Add(a, v(u(G))+8))
	be = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4))) = cy & (cz ^ be)
	S = a3
	T = bd + be
U:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+12+S)), 0, 1))))
	if bf == 0 {
		goto V
	}
	U = 0
	bg = T
W:
	V = 1
	bh = bg + V
	if i(u(bf)>>(uint(U)%32))&V == 0 {
		U = U + V
		bg = bh
		goto W
	}
	x = bh
	goto h
X:
	bd = bb << 5
	goto g
r:
	bb = a5 + 1
	bc = L + 4
	if u(bc) < u(K) {
		a5 = bb
		L = bc
		N = N + 32
		goto q
	}
	goto X
t:
	ba = O + -8
	if ba != -32 {
		O = ba
		P = P + 1
		goto s
	}
	goto n
V:
	bi = S + 1
	if bi != 4 {
		S = bi
		T = T + 8
		goto U
	}
	goto n
x:
	bj = base.I32_wrap_i64(s) + i(u(k)>>3)&536870904
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 8, 8)))
	*J(p.Add(a, v(u(bj))+8)) = c3 | j(1)<<(uint(base.I64_extend_i32_u(k&63))%64)
	cp = s
	goto y
c:
	g = -1
	goto a
z:
	if Z != 0 {
		goto Y
	}
	br = Y
	z = X<<5 | 31
Z:
	ae = br + 4
	if u(W) <= u(ae) {
		goto aa
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if bs == 0 {
		br = ae
		z = z + 32
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = bs
	af = 0
	ag = z
ab:
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+af)), 0, 1))))
	if bt == 0 {
		goto ac
	}
	ah = 0
	bu = ag
ad:
	ai = 1
	bv = bu + ai
	if i(u(bt)>>(uint(ah)%32))&ai == 0 {
		ah = ah + ai
		bu = bv
		goto ad
	}
	g = bv
	goto a
B:
	bq = aa + 1
	if bq != 4 {
		aa = bq
		ab = ab + 8
		goto A
	}
	goto c
Y:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z
	an = 0
	ao = X<<5 + -1
ae:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12+an)), 0, 1))))
	if bB == 0 {
		goto af
	}
	ap = 0
	bC = ao
ag:
	aq = 1
	bD = bC + aq
	if i(u(bB)>>(uint(ap)%32))&aq == 0 {
		ap = ap + aq
		bC = bD
		goto ag
	}
	g = bD
	goto a
aa:
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	cI = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = cH & (cI ^ -1)
	aj = 0
	ak = c + 12
ah:
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if bx == 0 {
		goto ai
	}
	al = 0
	by = z - aj
aj:
	am = 1
	bz = by + am
	if i(u(bx)>>(uint(al)%32))&am == 0 {
		al = al + am
		by = bz
		goto aj
	}
	g = bz
	goto a
ac:
	bw = af + 1
	if bw != 4 {
		af = bw
		ag = ag + 8
		goto ab
	}
	goto c
ai:
	bA = aj + -8
	if bA != -32 {
		aj = bA
		ak = ak + 1
		goto ah
	}
	goto c
af:
	bE = an + 1
	if bE != 4 {
		an = bE
		ao = ao + 8
		goto ae
	}
	goto c
o:
	C = -1
	goto k
j:
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	cL = *I(p.Add(a, v(u(ar))+8))
	bQ = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4))) = cK & (cL ^ bQ)
	az = bF
	aA = bP + bQ
ak:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+12+az)), 0, 1))))
	if bR == 0 {
		goto al
	}
	aB = 0
	bS = aA
am:
	aC = 1
	bT = bS + aC
	if i(u(bR)>>(uint(aB)%32))&aC == 0 {
		aB = aB + aC
		bS = bT
		goto am
	}
	C = bT
	goto k
an:
	bP = bN << 5
	goto j
E:
	bN = bH + 1
	bO = at + 4
	if u(bO) < u(as) {
		bH = bN
		at = bO
		au = au + 32
		goto D
	}
	goto an
G:
	bM = av + -8
	if bM != -32 {
		av = bM
		aw = aw + 1
		goto F
	}
	goto o
al:
	bU = az + 1
	if bU != 4 {
		az = bU
		aA = aA + 8
		goto ak
	}
	goto o
K:
	bV = base.I32_wrap_i64(t) + i(u(o)>>3)&536870904
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 8)))
	*J(p.Add(a, v(u(bV))+8)) = c5 | j(1)<<(uint(base.I64_extend_i32_u(o&63))%64)
	cr = t
	goto L
d:
	h = -1
	goto b
M:
	if aG != 0 {
		goto ao
	}
	b3 = aF
	E = aE<<5 | 31
ap:
	aL = b3 + 4
	if u(aD) <= u(aL) {
		goto aq
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	if b4 == 0 {
		b3 = aL
		E = E + 32
		goto ap
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b4
	aM = 0
	aN = E
ar:
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aM)), 0, 1))))
	if b5 == 0 {
		goto as
	}
	aO = 0
	b6 = aN
at:
	aP = 1
	b7 = b6 + aP
	if i(u(b5)>>(uint(aO)%32))&aP == 0 {
		aO = aO + aP
		b6 = b7
		goto at
	}
	h = b7
	goto b
O:
	b2 = aH + 1
	if b2 != 4 {
		aH = b2
		aI = aI + 8
		goto N
	}
	goto d
ao:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = aG
	aU = 0
	aV = aE<<5 + -1
au:
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+12+aU)), 0, 1))))
	if cd == 0 {
		goto av
	}
	aW = 0
	ce = aV
aw:
	aX = 1
	cf = ce + aX
	if i(u(cd)>>(uint(aW)%32))&aX == 0 {
		aW = aW + aX
		ce = cf
		goto aw
	}
	h = cf
	goto b
aq:
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	cU = *I(p.Add(a, v(u(q))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = cT & (cU ^ -1)
	aQ = 0
	aR = d + 12
ax:
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 1))))
	if b9 == 0 {
		goto ay
	}
	aS = 0
	ca = E - aQ
az:
	aT = 1
	cb = ca + aT
	if i(u(b9)>>(uint(aS)%32))&aT == 0 {
		aS = aS + aT
		ca = cb
		goto az
	}
	h = cb
	goto b
as:
	b8 = aM + 1
	if b8 != 4 {
		aM = b8
		aN = aN + 8
		goto ar
	}
	goto d
ay:
	cc = aQ + -8
	if cc != -32 {
		aQ = cc
		aR = aR + 1
		goto ax
	}
	goto d
av:
	cg = aU + 1
	if cg != 4 {
		aU = cg
		aV = aV + 8
		goto au
	}
	goto d
R:
	Fn19051(m, aZ, F+-1, F)
	a = m.M
	goto T
S:
	a1 = j(1)<<(uint(base.I64_extend_i32_u(cm))%64) + j(-1)<<(uint(base.I64_extend_i32_u(a0))%64)
	goto m
}
func Fn23423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, d, f, e, j, k, D, l, E, F, g, G, b, n, H i
	var J, o, K, q, L, r, N, s, O, t, P, w, Q, x, R, y i
	var S, z, T, A, U, B, V, C, W i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if u(f) < u(j) {
		goto d
	}
	if u(h) < u(f) {
		goto e
	}
	b = c
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if u(J) <= u(H) {
		goto c
	}
	*I(p.Add(a, u(l2))) = n
	*I(p.Add(a, u(l3))) = b
	o = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	q = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 132, 4)))
	if u(L) <= u(K) {
		goto c
	}
	*I(p.Add(a, u(l1))) = o
	*I(p.Add(a, u(l2))) = q
	r = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 132, 4)))
	s = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	if u(O) <= u(N) {
		goto c
	}
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, u(l1))) = s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 132, 4)))
	w = *I(p.Add(a, u(l3)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 132, 4)))
	if u(Q) <= u(P) {
		goto b
	}
	*I(p.Add(a, u(l3))) = t
	*I(p.Add(a, u(l4))) = w
	x = *I(p.Add(a, u(l3)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 132, 4)))
	y = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	if u(S) <= u(R) {
		goto b
	}
	*I(p.Add(a, u(l2))) = x
	*I(p.Add(a, u(l3))) = y
	z = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	A = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 132, 4)))
	if u(U) <= u(T) {
		goto b
	}
	*I(p.Add(a, u(l1))) = z
	*I(p.Add(a, u(l2))) = A
	B = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 132, 4)))
	C = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 132, 4)))
	if u(W) <= u(V) {
		goto b
	}
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = C
b:
	return
d:
	if u(f) <= u(h) {
		goto f
	}
	*I(p.Add(a, u(l0))) = c
g:
	*I(p.Add(a, u(l2))) = e
	b = e
	goto a
e:
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, u(l2))) = d
	k = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	l = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	if u(E) <= u(D) {
		b = d
		goto a
	}
	*I(p.Add(a, u(l0))) = k
	*I(p.Add(a, u(l1))) = l
	F = *I(p.Add(a, u(l2)))
	b = F
	goto a
f:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(l1))) = e
	g = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	if u(j) <= u(G) {
		b = g
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	goto g
}
func Fn23571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, c, D, E, F, f, l, n, o, g, d, q, r, s, t, G i
	var H, K, w, L, N, x, e, O, P, h, Q, y, R, S, z, T i
	var U, V, k, W, X, A, Y, Z, aa i
	var ab j
	_, _ = W, Z
	C = m.G0
	c = C - 32
	m.G0 = c
	D = Fn16390(m, l1, 20000, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		A = 0
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*J(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, v(u(c))+16)) = 27
	*I(p.Add(a, u(c))) = 10277712
	if u(l3) < 4 {
		goto a
	}
	if l4 != 1 {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = F
g:
	if 204522251 < u(g) {
		goto a
	}
	d = g*21 + 4
	if u(l3) < u(d) {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	r = *I(p.Add(a, v(u(l5))+4))
	if u(r+d) <= u(q) {
		w = r
		goto h
	}
	s = 512
	if u(s) < u(d) {
		goto i
	}
	t = s
j:
	G = Fn28751(m, l5, t+q+-1, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		k = 0
		goto d
	}
	K = *I(p.Add(a, v(u(l5))+4))
	w = K
h:
	L = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+w)), 0, 4))) = g
	N = *I(p.Add(a, v(u(l5))+4))
	x = 4
	*I(p.Add(a, v(u(l5))+4)) = N + x
	e = l2 + x
k:
	if u(e) < u(l2+d) {
		goto l
	}
	k = d
d:
	W = Fn23508(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	A = k
e:
	m.G0 = c + 32
	return A
b:
	Y = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn23508(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
c:
	return 0
a:
	k = 0
	goto d
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	l = 24
	n = 65280
	o = 8
	g = f<<(uint(l)%32) | f&n<<(uint(o)%32) | (i(u(f)>>(uint(o)%32))&n | i(u(f)>>(uint(l)%32)))
	goto g
i:
	t = d
	goto j
l:
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, v(u(l5))+4))
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(O+P)), 0, 1))) = b(h)
	Q = *I(p.Add(a, v(u(l5))+4))
	y = Q + h
	*I(p.Add(a, v(u(l5))+4)) = y
	R = *I(p.Add(a, u(l5)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R+y)), 0, 4))) = h
	S = *I(p.Add(a, v(u(l5))+4))
	*I(p.Add(a, v(u(l5))+4)) = S + 4
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(h) < u(z) {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 4)))
	if T != 1 {
		goto a
	}
	U = Fn23513(m, c, l1, e+5, 16, z, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		e = e + 21
		goto k
	}
	goto a
	goto a
}
func Fn24043(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, d, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D, E, F j
	_, _, _, _, _, _, _ = h, l, o, r, t, x, z
	e = m.G0
	a = e - 1136
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(b, v(u(l0))+16))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	switch f + -2 {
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
	default:
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	*I(p.Add(b, u(a))) = d
	z = Fn9423(m, a+112, 1024, 1556261, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.T0[l1].(func(*base.Module, i))(m, a+112)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = a + 1136
	return
h:
	F = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 64, 8)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 8))) = F
	*I(p.Add(b, v(u(a))+96)) = d
	x = Fn9423(m, a+112, 1024, 1555953, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 84, 4))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 8))) = E
	*I(p.Add(b, v(u(a))+80)) = d
	t = Fn9423(m, a+112, 1024, 1556024, a+80)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	D = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 68, 4))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8))) = D
	*I(p.Add(b, v(u(a))+64)) = d
	r = Fn9423(m, a+112, 1024, 1556178, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 52, 4))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = C
	*I(p.Add(b, v(u(a))+48)) = d
	o = Fn9423(m, a+112, 1024, 1556095, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
d:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 4))) = c
	*I(p.Add(b, v(u(a))+32)) = d
	l = Fn9423(m, a+112, 1024, 1556305, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
c:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = g
	*I(p.Add(b, v(u(a))+20)) = c
	*I(p.Add(b, v(u(a))+16)) = d
	h = Fn9423(m, a+112, 1024, 1573162, a+16)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
}
func Fn24135(m *base.Module, l0 int32) {
	a := m.M
	var O, r, s, t, g, w, h, P, Q, R, S, T, x, y, l, z i
	var V, W, X, n, c, A, Y, Z, aa, C, D, d, ab, ac, ad, E i
	var F, e, o, ae, af, ag, G, f, ah, H, q, ai, aj i
	var K, L, N j
	_ = Z
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if O != 0 {
		goto b
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5928, 1))) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 32, 4)))
	if s == r {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if t == 0 {
		goto c
	}
	g = t
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	Fn9018(m, g, 32)
	a = m.M
	if w != 0 {
		g = w
		goto h
	}
c:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[7]))), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[8]))), 0, 8))) = K
	h = 0
	*I(p.Add(a, v(u(l0))+v(k[9]))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6327, 1))) = b(h)
	P = *I(p.Add(a, v(u(l0))+1184))
	Q = *I(p.Add(a, v(u(l0))+1180))
	if P|Q == h {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+1024))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S<<2)), 17905328, 1))))
	if T&1 == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[10]))), 32, 4)))
	if x == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if y == 0 {
		goto d
	}
	l = y
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	Fn9018(m, l, 32)
	a = m.M
	if z != 0 {
		l = z
		goto i
	}
d:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[11]))), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[12]))), 0, 8))) = L
b:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6340, 4)))
	if V != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+v(k[13]))) = 0
j:
	*I(p.Add(a, v(u(l0))+v(k[14]))) = 0
	N = *J(p.Add(a, v(u(l0))+v(k[15])))
	if N == 0 {
		goto k
	}
	*J(p.Add(a, v(u(l0))+v(k[15]))) = 0
	*J(p.Add(a, v(u(l0))+v(k[16]))) = N
k:
	W = 0
	*B(p.Add(a, v(u(l0))+v(k[17]))) = b(W)
	X = *I(p.Add(a, v(u(l0))+v(k[18])))
	n = X
l:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if c == 0 {
		goto m
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 4)))
	if A == 0 {
		goto n
	}
	Y = 0
	Z = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+848)) = Y
	Fn15633(m, c)
	a = m.M
n:
	Fn15673(m, c+860)
	a = m.M
	aa = *I(p.Add(a, u(n)))
	n = aa
	goto l
m:
	*I(p.Add(a, v(u(l0))+v(k[19]))) = l0 + 4264
	*I(p.Add(a, v(u(l0))+v(k[18]))) = 14814388
	C = 0
	*I(p.Add(a, v(u(l0))+v(k[20]))) = C
	D = *I(p.Add(a, v(u(l0))+8))
	if D == C {
		goto e
	}
	d = D
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	m.T0[ac].(func(*base.Module, i))(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if E != 0 {
		d = E
		goto o
	}
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		goto e
	}
	e = F
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ae = *I(p.Add(a, u(e)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	m.T0[af].(func(*base.Module, i))(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	if o != 0 {
		e = o
		goto p
	}
e:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8968, 1))) = b(G)
	*J(p.Add(a, v(u(l0))+v(k[21]))) = 0
	*I(p.Add(a, v(u(l0))+v(k[22]))) = 64038
	f = *I(p.Add(a, v(u(l0))+1024))
	if f == G {
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 756, 4)))
	if ah < 0 {
		goto q
	}
	*I(p.Add(a, v(u(f))+756)) = 0
f:
	H = *I(p.Add(a, v(u(l0))+1184))
	if H == 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8256, 4)))
	if q == 0 {
		goto g
	}
	Fn45068(m, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn45069(m, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = 0
	return
a:
	return
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 764, 4))) = 0
	goto f
}
func Fn24852(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, E, F, l, G, H, K, L, n, N, o, O, P, f, Q i
	var R, q, S, c, d, T, r, U, V, g, W, h, X, Y, Z, aa i
	var ab, k, ac, ad, ae, af, s, ag, ah, ai, t, aj, e, w i
	var ak, x, y, al, am, z, A, an j
	_, _ = Z, ae
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if C != 1 {
		w = 0
		goto f
	}
	D = Fn24985(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto g
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if F&1 == 0 {
		goto h
	}
g:
	l = *I(p.Add(a, v(u(l0))+40))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	H = Fn18081(m, G, l+-104)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if L&1 != 0 {
		goto b
	}
h:
	n = 0
	N = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < N-o {
		f = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+64))
	f = P
i:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(Q)
	R = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = R + -1
	e = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	w = e
f:
	return w
b:
	q = *I(p.Add(a, v(u(l0))+36))
	S = *I(p.Add(a, v(u(l0))+40))
	if q == S {
		goto j
	}
	c = q
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if d == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = *I(p.Add(a, v(u(d))+12))
	if 7 < T-r {
		g = r
		goto m
	}
	Fn18082(m, d, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(d))+12))
	g = V
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = -5808590958014384161
	*I(p.Add(a, v(u(d))+12)) = g + 8
l:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if W == 0 {
		goto d
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if ak == 0 {
		goto d
	}
	h = 0
	x = 0
n:
	X = *I(p.Add(a, v(u(c))+36))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+h)), 0, 4)))
	Z = Fn24852(m, Y+-4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = x + 1
	al = *J(p.Add(a, v(u(c))+40))
	if v(y) < v(al) {
		h = h + 4
		x = y
		goto n
	}
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ab == 0 {
		goto e
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if am == 0 {
		goto e
	}
	k = 0
	z = 0
o:
	ac = *I(p.Add(a, v(u(c))+48))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+k)), 0, 4)))
	ae = Fn24852(m, ad+-4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = z + 1
	an = *J(p.Add(a, v(u(c))+56))
	if v(A) < v(an) {
		k = k + 4
		z = A
		goto o
	}
e:
	s = c + 104
	ag = *I(p.Add(a, v(u(l0))+40))
	if s != ag {
		c = s
		goto k
	}
j:
	ah = Fn24986(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto p
	}
	t = 0
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if aj&1 == t {
		e = t
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn25191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, f, A, g, h, k, C, d, D, l, e, E, F, G i
	var n, H, K, o, L, N, O, P, Q, R, S, T, U, V, W, X i
	var Y, Z, aa, q, r, ab, s, t, w, ac, ad, x i
	var ae j
	y = m.G0
	c = y - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 1024, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4)))
	g = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(f))+76)) = g
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 494, 1))))
	if l1 == 0 {
		e = l2
		goto b
	}
	k = Fn9798(m, 200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	e = 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	E = *I(p.Add(a, v(u(l0))+28))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 76, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto c
	}
	n = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 14771
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 300, 4)))
	ae = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ae
	o = 1
	L = m.T0[K].(func(*base.Module, i, i, i, i) i)(m, l2, c+n, o, c+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+28))
	Q = Fn24005(m, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		x = o
		goto e
	}
c:
	if l3 == 0 {
		goto f
	}
	S = *I(p.Add(a, v(u(l0))+28))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 494, 1))) = b(T)
f:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if U != 1 {
		goto g
	}
	V = *I(p.Add(a, v(u(l0))+28))
	r = V
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 494, 1))) = b(h)
	Fn25194(m, l0, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+28))
	t = *I(p.Add(a, v(u(c))+16))
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 572, 4))) = t
j:
	w = 0
k:
	ac = *I(p.Add(a, v(u(l0))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 76, 4))) = A
	x = w
e:
	m.G0 = c + 32
	return x
d:
	d = Fn10092(m, k, l1, l2)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		l = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = l
		*I(p.Add(a, u(d))) = 9761284
		*I(p.Add(a, v(u(d))+188)) = 14814388
		*I(p.Add(a, v(u(d))+184)) = l
		*I(p.Add(a, v(u(d))+192)) = d + 188
		e = d
		goto b
	}
a:
	return 0
g:
	W = *I(p.Add(a, v(u(l0))+36))
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, e, W, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+28))
	if Z == 0 {
		r = q
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 494, 1))) = b(h)
	w = 1
	goto k
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 568, 4))) = t
	goto j
}
func Fn25297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, C, D, E, F, G, c, J, K, L, o, N, q, e, O i
	var P, Q, r, R, S, T, d, U, V, W, s, f, X, Y, g, t i
	var Z, aa, w, ab, k, ac, ad, x, ae, af, ag, y, ah, z, ai, aj i
	var ak, l i
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1689, 1))))
	if n&1 == 0 {
		goto e
	}
	A = Fn19251(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		goto c
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = Fn25299(m, E, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 468, 4)))
	o = m.T0[L].(func(*base.Module, i, i, i) i)(m, c, J, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if o == 0 {
		goto f
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = q
	*B(p.Add(a, v(u(c))+177)) = b(q)
	d = o
g:
	if d == 0 {
		goto h
	}
	if d == 120 {
		goto c
	}
	if d == 137 {
		goto c
	}
	U = Fn25295(m, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	return U
d:
	return l
a:
	ak = i(*B(p.Add(a, v(u(l0))+1689)))
	l = base.I32_extend8_s(ak<<6) >> 7
	goto d
e:
	if n&2 != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, v(u(l0))+1688)))
	if ag != 1 {
		goto a
	}
	y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1689, 2))) = h(y)
	ah = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 304, 4)))
	if z == y {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+56))
	aj = *I(p.Add(a, v(u(l0))+60))
	base.MemoryCopy(m, ai, aj, z)
	goto a
h:
	ad = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 304, 4)))
	if x == 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+60))
	af = *I(p.Add(a, v(u(l0))+56))
	base.MemoryCopy(m, ae, af, x)
	goto a
c:
	W = 290
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 1689, 2))) = h(W)
	s = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 356, 4)))
	if f == 0 {
		g = s
		goto i
	}
	if f == 0 {
		goto j
	}
	X = *I(p.Add(a, v(u(l0))+236))
	base.MemoryFill(m, X, i(255), f)
j:
	Y = *I(p.Add(a, u(l0)))
	g = Y
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 304, 4)))
	if t == 0 {
		goto k
	}
	Z = *I(p.Add(a, v(u(l0))+56))
	aa = *I(p.Add(a, v(u(g))+128))
	base.MemoryCopy(m, Z, aa, t)
k:
	w = -1
	ab = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 356, 4)))
	if k == 0 {
		l = w
		goto d
	}
	if k == 0 {
		l = w
		goto d
	}
	ac = *I(p.Add(a, v(u(l0))+236))
	base.MemoryFill(m, ac, i(255), k)
	return -1
b:
	return 0
f:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = e
	*B(p.Add(a, v(u(c))+177)) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+56))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = -1
	R = *I(p.Add(a, v(u(l1))+4))
	S = Fn14719(m, O, P, Q, i(j(r<<(uint(R)%32))^j(r)), e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = S
	goto g
}
func Fn25468(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, b, h, w, j, k, d, x, l, e, y, n, z, o, A i
	var B, C, D, E, F, G, H, K, L, N, O, P, Q, R, T, U i
	var V, f, W, X, Y, Z, aa, c, q, ab, r, s i
	_ = y
	g = 0
	t = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10757936
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = g
	h = l0 + 20
	if b == g {
	} else {
		if b == 0 {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			Fn15338(m, b, w)
			a = m.M
			j = *I(p.Add(a, u(b)))
			k = 0
			*I(p.Add(a, u(b))) = k
			if j == k {
			} else {
				Fn9058(m, j)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
	}
	d = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	l = l0 + 244
	e = *I(p.Add(a, v(u(l0))+240))
	y = base.B2i32(e < d)
	if e < d {
		n = x
	} else {
		n = l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if e < d {
		o = z
	} else {
		o = e
	}
	Fn26329(m, d, n, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		m.ExcPending = 0
		m.G0 = t
		Fn8954(m)
		a = m.M
		B = m.ExcPending
		if B != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*I(p.Add(a, v(u(l0))+76)) = 0
		*J(p.Add(a, v(u(l0))+64)) = 0
		C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 1487, 1))))
		if -1 < C {
		} else {
			D = *I(p.Add(a, v(u(l0))+1476))
			Fn9058(m, D)
			a = m.M
		}
		E = i(*S(p.Add(a, v(u(l0))+1475)))
		if -1 < E {
		} else {
			F = *I(p.Add(a, v(u(l0))+1464))
			Fn9058(m, F)
			a = m.M
		}
		G = i(*S(p.Add(a, v(u(l0))+1451)))
		if -1 < G {
		} else {
			H = *I(p.Add(a, v(u(l0))+1440))
			Fn9058(m, H)
			a = m.M
		}
		K = i(*S(p.Add(a, v(u(l0))+1375)))
		if -1 < K {
		} else {
			L = *I(p.Add(a, v(u(l0))+1364))
			Fn9058(m, L)
			a = m.M
		}
		N = i(*S(p.Add(a, v(u(l0))+1363)))
		if -1 < N {
		} else {
			O = *I(p.Add(a, v(u(l0))+1352))
			Fn9058(m, O)
			a = m.M
		}
		P = i(*S(p.Add(a, v(u(l0))+1339)))
		if -1 < P {
		} else {
			Q = *I(p.Add(a, v(u(l0))+1328))
			Fn9058(m, Q)
			a = m.M
		}
		R = i(*S(p.Add(a, v(u(l0))+1207)))
		if -1 < R {
		} else {
			T = *I(p.Add(a, v(u(l0))+1196))
			Fn9058(m, T)
			a = m.M
		}
		U = i(*S(p.Add(a, v(u(l0))+1195)))
		if -1 < U {
		} else {
			V = *I(p.Add(a, v(u(l0))+1184))
			Fn9058(m, V)
			a = m.M
		}
		f = *I(p.Add(a, v(u(l0))+956))
		if f == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+960)) = f
			W = *I(p.Add(a, v(u(l0))+964))
			Fn9018(m, f, W-f)
			a = m.M
		}
		X = *I(p.Add(a, v(u(l0))+756))
		if -1 < X {
		} else {
			Y = *I(p.Add(a, v(u(l0))+760))
			Fn9058(m, Y)
			a = m.M
		}
		Z = *I(p.Add(a, v(u(l0))+240))
		if -1 < Z {
		} else {
			aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			Fn9058(m, aa)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		q = 0
		*I(p.Add(a, u(h))) = q
		if c == q {
		} else {
			if c == 0 {
			} else {
				ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
				Fn15338(m, c, ab)
				a = m.M
				r = *I(p.Add(a, u(c)))
				s = 0
				*I(p.Add(a, u(c))) = s
				if r == s {
				} else {
					Fn9058(m, r)
					a = m.M
				}
				Fn9018(m, c, 28)
				a = m.M
			}
		}
		return l0
	}
}
func Fn25797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, d, l, x, n, y, z, A, c, k, C, D, E, F, G i
	var f, e, r, g, H, K, L, N, O, P, Q i
	var o, h, s, q, R j
	t = l3
	w = m.G0
	d = w - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, v(u(l))+4))
	if u(x-n) < 136 {
		goto b
	}
	*I(p.Add(a, v(u(l))+4)) = n + 136
	c = n
c:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = k
	o = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = o
	h = 0
	*J(p.Add(a, v(u(c))+80)) = h
	*J(p.Add(a, v(u(c))+72)) = o
	*J(p.Add(a, v(u(c))+64)) = o
	s = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = s
	*I(p.Add(a, v(u(c))+48)) = k
	*J(p.Add(a, v(u(c))+40)) = h
	q = 1
	*J(p.Add(a, v(u(c))+32)) = q
	*J(p.Add(a, v(u(c))+24)) = q
	*J(p.Add(a, v(u(c))+16)) = s
	*J(p.Add(a, v(u(c))+4)) = h
	C = 255
	*B(p.Add(a, v(u(c))+3)) = b(C)
	*J(p.Add(a, v(u(c))+96)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = h
	D = i(*B(p.Add(a, v(u(c))+2)))
	E = D & 252
	*B(p.Add(a, v(u(c))+2)) = b(E)
	*B(p.Add(a, u(c))) = b(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = k
	*J(p.Add(a, v(u(d))+4)) = h
	F = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, u(d))) = F
	Fn25264(m, d, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(d))+4))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = e
	*B(p.Add(a, v(u(f))+13)) = b(t)
	*B(p.Add(a, v(u(f))+12)) = b(e)
	*I(p.Add(a, v(u(f))+8)) = l1
	r = -1
	*I(p.Add(a, v(u(f))+4)) = r
	*I(p.Add(a, u(f))) = l2
	g = Fn25263(m, l0, d, e, e, c, e, e, r, 1, -1, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(d))+8))
	if K == 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+8)) = 0
d:
	Fn18667(m, l0, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = N
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 8))) = R
	O = i(*B(p.Add(a, v(u(g))+2)))
	P = i(*B(p.Add(a, v(u(l2))+2)))
	Q = O&253 | P&2
	*B(p.Add(a, v(u(g))+2)) = b(Q)
	m.G0 = d + 16
	return g
b:
	y = Fn52150(m, l, 136)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto c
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
a:
	return 0
}
func Fn25802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, G, c, e, H, h, z, K, L, x, j, b, k, N, A, l i
	var n, B, O, o, C, d, q, r, s, P, g, t, Q, R, S, T i
	var U, w, y, D i
	var V f
	if l1 == 1 {
		c = 2
		goto b
	}
	if l1&(l1+-1) != 0 {
		goto h
	}
	c = l1
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(e) < u(c) {
		b = c
		goto i
	}
	if u(e) <= u(c) {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	V = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(H), V)))
	if u(e) < 3 {
		goto c
	}
	if 1 < u(base.I32_popcnt(e)) {
		goto c
	}
	if u(h) < 2 {
		goto j
	}
	z = i(1) << (uint(32-base.I32_clz(h+-1)) % 32)
k:
	x = z
l:
	if u(x) < u(c) {
		goto m
	}
	j = x
n:
	if u(e) <= u(j) {
		goto a
	}
	if j == 0 {
		goto o
	}
	b = j
i:
	k = Fn25829(m, l0+8, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, u(l0))) = k
	A = b << 2
	if A == 0 {
		goto p
	}
	base.MemoryFill(m, k, i(0), A)
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	B = base.I32_popcnt(b)
	if 1 < u(B) {
		goto q
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	C = *I(p.Add(a, u(l)))
	if C == 0 {
		goto a
	}
	d = C
	q = l
	r = o
r:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(B) {
		goto s
	}
	g = s & (b + -1)
f:
	if g != r {
		goto t
	}
	w = d
	y = r
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if D != 0 {
		d = D
		q = w
		r = y
		goto r
	}
a:
	return
h:
	E = Fn7927(m, l1)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = E
		goto b
	}
d:
	return
o:
	*J(p.Add(a, u(l0))) = 0
	goto a
c:
	K = Fn7927(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	x = K
	goto l
j:
	z = h
	goto k
m:
	j = c
	goto n
q:
	if u(n) < u(b) {
		o = n
		goto e
	}
	O = base.I32_rem_u_s(n, b)
	o = O
	goto e
s:
	if u(s) < u(b) {
		g = s
		goto f
	}
	P = base.I32_rem_u_s(s, b)
	g = P
	goto f
t:
	t = k + g<<2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if Q == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		y = g
		goto g
	}
	R = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = R
	S = *I(p.Add(a, u(t)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(d))) = T
	U = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = d
	w = q
	y = r
	goto g
}
func Fn25822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var K, c, L, N, O, P, Q, e, R, g, S, T, U, d, r, V i
	var h, k, s, l, f, W, t, w, x, y, X, Y, Z, aa, ab, ac i
	var ad, ae, n, o, z, A, C, D, E, F, G, af, ag, ah, ai, aj i
	var ak, q i
	var H j
	K = m.G0
	c = K - 160
	m.G0 = c
	Fn25842(m, c+24, l0, l2, l4, 0, l8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = H
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 36, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+l3*40)), 32, 4)))
	*J(p.Add(a, v(u(c))+8)) = H
	P = Fn26021(m, l5, O, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = P
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(R-g) < 136 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 136
	d = g
d:
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, d, c+24, i(136))
e:
	if -1 < l10 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if r == 0 {
		q = d
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	h = d
	k = 1
	s = r
	l = V
	f = 0
g:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 1))))
	if W != 1 {
		n = h
		o = s
		z = l
		goto h
	}
	t = l1 + 512
	w = k
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = w + -1
	if y != 0 {
		t = x
		w = y
		goto i
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	Y = Fn25823(m, l0, h, X, l1, l9)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	*I(p.Add(a, u(l12))) = aa + -1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+f)), 0, 1))) = b(ac)
	ad = *I(p.Add(a, u(l6)))
	ae = *I(p.Add(a, v(u(l1))+520))
	n = Y
	o = ae
	z = ad
h:
	A = 1
	C = f + A
	if u(C) < u(o) {
		h = n
		k = k + A
		s = o
		l = z
		f = C
		goto g
	}
	q = n
b:
	m.G0 = c + 160
	return q
a:
	return 0
c:
	S = Fn52150(m, e, 136)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		d = S
		goto d
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	D = l1 + 512
	E = l10 + 1
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	G = E + -1
	if G != 0 {
		D = F
		E = G
		goto j
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ag = Fn25823(m, l0, d, af, l1, l9)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+l10)), 0, 1))) = b(aj)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	*I(p.Add(a, u(l12))) = ak + -1
	q = ag
	goto b
}
func Fn25874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, K, L, N, O, P, Q, R, S, T, f i
	var e, g, V, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, h, ah, k, l, n, o, c, ai, q, r, s, aj, ak, al, t j
	var am, w, x, y, z, d, an, A, B, C j
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E == 100 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn25874(m, F, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn25874(m, H, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	N = Fn25880(m, L, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	Q = *I(p.Add(a, v(u(l0))+36))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	R = *I(p.Add(a, v(u(l0))+32))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ah
	k = h & ag
	if k == 0 {
		goto f
	}
	l = k
g:
	n = l & 2305843009213693951
	if base.B2i32(n == 0) == 0 {
		goto h
	}
	s = 0
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	Fn25943(m, P, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	f = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if g != 4 {
		goto c
	}
	if f != 4 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	W = Fn25944(m, e, aj)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto d
	}
	Y = *I(p.Add(a, v(u(l0))+36))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	Z = Fn25944(m, l0, ak)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto b
	}
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	ac = *I(p.Add(a, v(u(l0))+32))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	ad = *I(p.Add(a, v(u(l0))+36))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = am
	w = t & al
	if w == 0 {
		goto j
	}
	x = w
k:
	y = x & 2305843009213693951
	if base.B2i32(y == 0) == 0 {
		goto l
	}
	C = 0
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	Fn25943(m, ab, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
h:
	S = *I(p.Add(a, v(u(l1))+4))
	o = 0
	c = n
n:
	ai = j(*U(p.Add(a, base.MemoryEA(m, v(u(S+40+base.I32_wrap_i64(base.I64_ctz(c))<<2)), 0, 4))))
	q = j(1)<<(uint(ai)%64) | o
	r = (c + -1) & c
	if r != 0 {
		o = q
		c = r
		goto n
	}
	s = q
	goto i
f:
	l = h
	goto g
c:
	if g|f == 0 {
		goto b
	}
	goto d
l:
	ae = *I(p.Add(a, v(u(l1))+4))
	z = 0
	d = y
o:
	an = j(*U(p.Add(a, base.MemoryEA(m, v(u(ae+40+base.I32_wrap_i64(base.I64_ctz(d))<<2)), 0, 4))))
	A = j(1)<<(uint(an)%64) | z
	B = (d + -1) & d
	if B != 0 {
		z = A
		d = B
		goto o
	}
	C = A
	goto m
j:
	x = t
	goto k
}
func Fn25932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, ac, w, ad, ae, P, af, Q, x, ag, ah, y, ai, aj, R, ak j
	var S, z, al, am, an, ao, ap, aq, ar j
	var as, T, A, at, B, d, C, e, l, au, av, aw, ax, b, s, ay i
	var az, aA, U, aB, D, V, aC, W, aD, aE, aF, aG, aH, aI, aJ, c i
	var t, aK, aL, aM, X, aN, E, Y, aO, Z, aP, aQ, aR, f, g, aa i
	var aS, aT, aU, F, G, H, K, h, L, k, n, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, o, q, ab, N, O, a9, ba i
	r = Fn25953(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	T = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if A != B {
		goto k
	}
	F = T
	G = A
	H = B
	K = 0
l:
	if G == H {
		N = F
		O = K
		goto d
	}
	h = F
	L = G
	k = K
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 188, 4)))
	am = m.T0[aW].(func(*base.Module, i) j)(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	if am&an == 0 {
		goto n
	}
	if h == 0 {
		goto o
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 188, 4)))
	ao = m.T0[a0].(func(*base.Module, i) j)(m, h)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ao&r != 0 {
		o = h
		q = k
		goto b
	}
o:
	o = n
	q = k
b:
	ab = *I(p.Add(a, u(L)))
	if ab != H {
		h = o
		L = ab
		k = q
		goto m
	}
	N = o
	O = q
d:
	a9 = Fn25916(m, N, O, l0)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		return a9
	}
a:
	return 0
k:
	d = T
	C = A
	e = 0
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 188, 4)))
	ac = m.T0[av].(func(*base.Module, i) j)(m, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	b = ax
	w = 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(s+-2) < 2 {
		goto q
	}
	if u(s) <= 4 {
		goto r
	}
s:
	switch s + -100 {
	case 0:
		goto t
	case 1:
		goto f
	case 2:
		goto u
	default:
	}
v:
	x = 0
g:
	if ac&(x|w) == 0 {
		goto w
	}
	if d == 0 {
		goto x
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 188, 4)))
	ag = m.T0[aE].(func(*base.Module, i) j)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if ag&r != 0 {
		f = d
		g = e
		goto c
	}
x:
	f = l
	g = e
c:
	aa = *I(p.Add(a, u(C)))
	if aa != B {
		d = f
		C = aa
		e = g
		goto p
	}
	if f == 0 {
		goto y
	}
	if g != 0 {
		N = f
		O = g
		goto d
	}
y:
	aS = *I(p.Add(a, v(u(l0))+164))
	aT = *I(p.Add(a, v(u(l0))+168))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	F = f
	G = aS
	H = aU
	K = g
	goto l
w:
	aG = *I(p.Add(a, u(l)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 188, 4)))
	ah = m.T0[aH].(func(*base.Module, i) j)(m, l)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	c = aJ
	y = 0
h:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if u(t+-2) < 2 {
		goto z
	}
	if u(t) <= 4 {
		goto A
	}
B:
	switch t + -100 {
	case 0:
		goto C
	case 1:
		goto i
	case 2:
		goto D
	default:
	}
E:
	z = 0
j:
	if ah&(z|y) == 0 {
		f = d
		g = e
		goto c
	}
	if e == 0 {
		goto F
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 188, 4)))
	al = m.T0[aQ].(func(*base.Module, i) j)(m, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if al&r != 0 {
		f = d
		g = e
		goto c
	}
F:
	f = d
	g = l
	goto c
u:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if U == 0 {
		goto v
	}
	aB = *I(p.Add(a, v(u(b))+44))
	D = aB
	V = U << 2
	P = 0
G:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = Fn25898(m, aC)
	a = m.M
	Q = af | P
	W = V + -4
	if W != 0 {
		D = D + 4
		V = W
		P = Q
		goto G
	}
	x = Q
	goto g
f:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	ae = Fn25898(m, az)
	a = m.M
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	b = aA
	w = ae | w
	goto e
r:
	if i(1)<<(uint(s)%32)&19 != 0 {
		goto f
	}
	goto s
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	b = ay
	goto e
t:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	x = ad
	goto g
D:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if X == 0 {
		goto E
	}
	aN = *I(p.Add(a, v(u(c))+44))
	E = aN
	Y = X << 2
	R = 0
H:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ak = Fn25898(m, aO)
	a = m.M
	S = ak | R
	Z = Y + -4
	if Z != 0 {
		E = E + 4
		Y = Z
		R = S
		goto H
	}
	z = S
	goto j
i:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	aj = Fn25898(m, aL)
	a = m.M
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	c = aM
	y = aj | y
	goto h
A:
	if i(1)<<(uint(t)%32)&19 != 0 {
		goto i
	}
	goto B
z:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	c = aK
	goto h
C:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	z = ai
	goto j
n:
	a2 = *I(p.Add(a, u(n)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 188, 4)))
	ap = m.T0[a3].(func(*base.Module, i) j)(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 8)))
	if ap&aq == 0 {
		o = h
		q = k
		goto b
	}
	if k == 0 {
		goto I
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 188, 4)))
	ar = m.T0[a7].(func(*base.Module, i) j)(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ar&r != 0 {
		o = h
		q = k
		goto b
	}
I:
	o = h
	q = n
	goto b
}
func Fn26006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, R, t, w, g, h, S, q, r, T, U, k, V, x, l, y i
	var d, W, e, X, z, A, s, C, n, Y, D, E, Z, F, G, aa i
	var H, K, L, o, ab, c, ac, N, ad, ae, O i
	var af, ag, P, ah, ai, aj, ak, al, Q, am, an, ao j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != R {
		o = f
		goto a
	}
	t = f << 1
	w = 20
	if u(w) < u(t) {
		goto b
	}
	g = w
c:
	if u(g) <= u(f) {
		o = f
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	q = *I(p.Add(a, v(u(h))+4))
	r = g * 48
	if u(S-q) < u(r) {
		goto d
	}
	*I(p.Add(a, v(u(h))+4)) = q + r
	k = q
e:
	if k == 0 {
		goto f
	}
	V = *I(p.Add(a, v(u(l0))+8))
	if V != 0 {
		goto g
	}
	L = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = g
	*I(p.Add(a, v(u(l0))+4)) = k
	o = L
a:
	*I(p.Add(a, v(u(l0))+8)) = o + 1
	ab = *I(p.Add(a, v(u(l0))+4))
	c = ab + o*48
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = ac
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = ak
	N = l1 + 12
	al = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = al
	Q = 0
	*J(p.Add(a, u(N))) = Q
	*J(p.Add(a, v(u(l1))+4)) = Q
	ad = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(l1))+4)) = ad
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = am
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(ae)
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = an
	O = 40
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = ao
f:
	return
b:
	g = t
	goto c
d:
	T = Fn52150(m, h, r)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		k = T
		goto e
	}
	return
g:
	x = 0
	l = x
	y = x
i:
	d = k + l
	W = *I(p.Add(a, v(u(l0))+4))
	e = W + l
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	z = 4
	A = d + z
	s = e + z
	af = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = af
	C = 12
	n = e + C
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8))) = ag
	P = 0
	*J(p.Add(a, u(n))) = P
	*J(p.Add(a, u(s))) = P
	Y = *I(p.Add(a, u(A)))
	*I(p.Add(a, u(s))) = Y
	D = 20
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(e+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8))) = ah
	E = 28
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+E)), 0, 1))) = b(Z)
	F = 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(e+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 8))) = ai
	G = 32
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(e+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+G)), 0, 8))) = aj
	aa = *I(p.Add(a, u(n)))
	if aa == 0 {
		goto j
	}
	*I(p.Add(a, u(n))) = 0
j:
	H = y + 1
	K = *I(p.Add(a, v(u(l0))+8))
	if u(H) < u(K) {
		l = l + 48
		y = H
		goto i
	}
	L = K
	goto h
}
func Fn26041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, k, l, n, o, f, g, b, q, r, s, t, w, x, y i
	var z, A, B, C, D, E i
	var h, F, G, H, c, K, L, N, O, P, Q, R, S, T, U, V j
	var W, X, Y, Z, aa, ab j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e < k {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		if e <= d {
			L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			*J(p.Add(a, u(l0))) = L
			*J(p.Add(a, u(l1))) = c
			f = *I(p.Add(a, u(l2)))
			g = base.I32_wrap_i64(c)
			if g <= f {
				b = f
			} else {
				N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
				*J(p.Add(a, u(l1))) = N
				*J(p.Add(a, u(l2))) = c
				b = g
			}
		} else {
			K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l0))) = K
			*J(p.Add(a, u(l2))) = c
			b = base.I32_wrap_i64(c)
		}
	} else {
		if e <= d {
			b = d
		} else {
			h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			F = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			*J(p.Add(a, u(l1))) = F
			*J(p.Add(a, u(l2))) = h
			l = *I(p.Add(a, u(l1)))
			n = *I(p.Add(a, u(l0)))
			if l < n {
				G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				H = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = H
				*J(p.Add(a, u(l1))) = G
				o = *I(p.Add(a, u(l2)))
				b = o
			} else {
				b = base.I32_wrap_i64(h)
			}
		}
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if b <= q {
	} else {
		O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = P
		*J(p.Add(a, u(l3))) = O
		r = *I(p.Add(a, u(l2)))
		s = *I(p.Add(a, u(l1)))
		if s <= r {
		} else {
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			R = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = R
			*J(p.Add(a, u(l2))) = Q
			t = *I(p.Add(a, u(l1)))
			w = *I(p.Add(a, u(l0)))
			if w <= t {
			} else {
				S = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				T = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = T
				*J(p.Add(a, u(l1))) = S
			}
		}
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	y = *I(p.Add(a, u(l3)))
	if y <= x {
	} else {
		U = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		V = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*J(p.Add(a, u(l3))) = V
		*J(p.Add(a, u(l4))) = U
		z = *I(p.Add(a, u(l3)))
		A = *I(p.Add(a, u(l2)))
		if A <= z {
		} else {
			W = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			X = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = X
			*J(p.Add(a, u(l3))) = W
			B = *I(p.Add(a, u(l2)))
			C = *I(p.Add(a, u(l1)))
			if C <= B {
			} else {
				Y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				Z = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = Z
				*J(p.Add(a, u(l2))) = Y
				D = *I(p.Add(a, u(l1)))
				E = *I(p.Add(a, u(l0)))
				if E <= D {
				} else {
					aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					ab = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = ab
					*J(p.Add(a, u(l1))) = aa
				}
			}
		}
	}
	return
}
func Fn26610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, d, f, e, j, k, D, l, E, F, g, G, b, n, H i
	var J, o, K, q, L, r, N, s, O, t, P, w, Q, x, R, y i
	var S, z, T, A, U, B, V, C, W i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	if j < f {
		goto d
	}
	if f < h {
		goto e
	}
	b = c
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 168, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	if H <= J {
		goto c
	}
	*I(p.Add(a, u(l2))) = n
	*I(p.Add(a, u(l3))) = b
	o = *I(p.Add(a, u(l2)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	q = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 168, 4)))
	if K <= L {
		goto c
	}
	*I(p.Add(a, u(l1))) = o
	*I(p.Add(a, u(l2))) = q
	r = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 168, 4)))
	s = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 168, 4)))
	if N <= O {
		goto c
	}
	*I(p.Add(a, u(l0))) = r
	*I(p.Add(a, u(l1))) = s
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 168, 4)))
	w = *I(p.Add(a, u(l3)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	if P <= Q {
		goto b
	}
	*I(p.Add(a, u(l3))) = t
	*I(p.Add(a, u(l4))) = w
	x = *I(p.Add(a, u(l3)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 168, 4)))
	y = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 168, 4)))
	if R <= S {
		goto b
	}
	*I(p.Add(a, u(l2))) = x
	*I(p.Add(a, u(l3))) = y
	z = *I(p.Add(a, u(l2)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 168, 4)))
	A = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 168, 4)))
	if T <= U {
		goto b
	}
	*I(p.Add(a, u(l1))) = z
	*I(p.Add(a, u(l2))) = A
	B = *I(p.Add(a, u(l1)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 168, 4)))
	C = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 168, 4)))
	if V <= W {
		goto b
	}
	*I(p.Add(a, u(l0))) = B
	*I(p.Add(a, u(l1))) = C
b:
	return
d:
	if h <= f {
		goto f
	}
	*I(p.Add(a, u(l0))) = c
g:
	*I(p.Add(a, u(l2))) = e
	b = e
	goto a
e:
	*I(p.Add(a, u(l1))) = c
	*I(p.Add(a, u(l2))) = d
	k = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 168, 4)))
	l = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 168, 4)))
	if D <= E {
		b = d
		goto a
	}
	*I(p.Add(a, u(l0))) = k
	*I(p.Add(a, u(l1))) = l
	F = *I(p.Add(a, u(l2)))
	b = F
	goto a
f:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, u(l1))) = e
	g = *I(p.Add(a, u(l2)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 168, 4)))
	if G <= j {
		b = g
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	goto g
}
func Fn27207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, y, z, A, C, D, E, F, G, H, j, J, K i
	var L, N, O, P, Q, d, R, l, S, f, g, h, n, o, T, U i
	var V, W, e, q, X, r, Y, Z, s i
	_ = U
	t = m.G0
	c = t - 672
	m.G0 = c
	if 183 < l0 {
		goto f
	}
	switch l0 + 2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		s = 0
		goto i
	case 3:
		goto a
	default:
	}
	if l0 == 135 {
		goto j
	}
	if l0 != 140 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = w
	Fn52178(m, 1031, 0, c+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	s = 1
i:
	m.G0 = c + 672
	return s
c:
	d = c + 160
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(R)
	l = l0 + -120
	if 89 < u(l) {
		goto k
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11141184, 4)))
	f = d
	g = S
	h = 511
l:
	if h == 0 {
		goto m
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(n)
	o = 1
	if n != 0 {
		f = f + o
		g = g + o
		h = h + -1
		goto l
	}
d:
	V = i(*B(p.Add(a, u(d))))
	if V == 0 {
		goto n
	}
	W = Fn9471(m, d, 276951)
	a = m.M
	if W != 0 {
		goto e
	}
n:
	e = 0
o:
	q = d + e
	if 511 == e {
		goto p
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[24]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(X)
	r = e + 1
	if r != 14 {
		e = r
		goto o
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 1030, 0, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = P
	*I(p.Add(a, v(u(c))+144)) = l1
	Fn52178(m, 3655, 0, c+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
r:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = N
	Fn52178(m, 1813, 0, c+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = K
	Fn52178(m, 1114, 0, c+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
s:
	j = 0
	Fn52178(m, 1874, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = G
	Fn52178(m, 1004, 0, c+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = E
	Fn52178(m, 3121, 0, c+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
u:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = C
	Fn52178(m, 3120, 0, c+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
v:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = z
	Fn52178(m, 1812, 0, c+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn52178(m, 1178, 0, c+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
f:
	switch l0 + -197 {
	case 0:
		goto v
	case 1:
		goto u
	case 2:
		goto t
	case 3:
		goto q
	default:
	}
	switch l0 + -184 {
	case 0:
		goto r
	default:
		goto c
	case 3:
		goto s
	}
b:
	return 0
k:
	U = Fn9475(m, l0, d, 512)
	a = m.M
	goto d
m:
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(T)
	goto d
p:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(Y)
	goto e
}
func Fn27436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, n, e, l, o, q, r, s, t, c, g, w, x, y, z, A i
	var C, d, h, D, E, F i
	var f, G, H, K, L j
	k = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = *I(p.Add(a, v(u(l1))+4))
	l = n - e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 1))))
	if q != 1 {
		goto b
	}
	if u(l) < 104 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 104
	c = e
d:
	if c != 0 {
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = f
		*I(p.Add(a, v(u(c))+8)) = 9957064
		*I(p.Add(a, u(c))) = 10756024
		*I(p.Add(a, v(u(c))+4)) = l0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = f
		g = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = g
		G = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4))) = g
		H = *J(p.Add(a, u(l2)))
		*J(p.Add(a, v(u(l2))+4)) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = g
		*J(p.Add(a, v(u(c))+84)) = G
		*J(p.Add(a, v(u(c))+76)) = H
		*I(p.Add(a, v(u(c))+72)) = g
		*I(p.Add(a, v(u(c))+60)) = 9957380
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 97, 1))) = b(x)
		*B(p.Add(a, v(u(c))+96)) = b(w)
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
		*I(p.Add(a, v(u(c))+68)) = y
		return c
	}
e:
	return 0
b:
	if u(l) < 48 {
		goto f
	}
	*I(p.Add(a, v(u(l1))+4)) = e + 48
	d = e
g:
	if d == 0 {
		goto e
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+12)), 0, 4))) = h
	L = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(l2))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = h
	*J(p.Add(a, v(u(d))+24)) = K
	*J(p.Add(a, v(u(d))+16)) = L
	*I(p.Add(a, v(u(d))+12)) = h
	*I(p.Add(a, u(d))) = 9957380
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 37, 1))) = b(E)
	*B(p.Add(a, v(u(d))+36)) = b(D)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, v(u(d))+8)) = F
	return d
c:
	r = Fn52150(m, l1, 104)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto d
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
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
f:
	z = Fn52150(m, l1, 48)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		d = z
		goto g
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, c, f, n, o, q, r, z, A, s, C, D, E, F, g, G i
	var J, e, t, w, K, L, d, N, O, P, Q, j, R, S, T, U i
	var V, l, x i
	_, _ = E, K
	y = m.G0
	c = y - 1040
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f <= 4 {
		goto d
	}
	d = 391093
a:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = d
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14842060, 4)))
	Fn28603(m, l0, 2059, 1081172, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	l = O
c:
	m.G0 = c + 1040
	return l
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l1
	j = 0
	*I(p.Add(a, v(u(e))+4)) = j
	R = *I(p.Add(a, u(l1)))
	x = R<<2 + i(k[26])
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(e))) = S
	*I(p.Add(a, u(x))) = e
	T = i(*H(p.Add(a, k[27])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(T)
	U = *I(p.Add(a, k[28]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 597, 4))) = U
	*B(p.Add(a, v(u(l0))+85)) = b(j)
	*I(p.Add(a, v(u(l0))+80)) = j
	V = *I(p.Add(a, u(l1)))
	if V != 4 {
		l = l1
		goto c
	}
	*I(p.Add(a, k[29])) = l1
	l = l1
	goto c
d:
	n = 441078
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2+i(k[25]))), 0, 4)))
	if u(o) < u(q) {
		d = n
		goto a
	}
	r = 8
	if u(i(u(q)>>(uint(r)%32))) < u(i(u(o)>>(uint(r)%32))) {
		d = n
		goto a
	}
	if f != 4 {
		goto f
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18366692, 4)))
	if A != z {
		d = 487052
		goto a
	}
f:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if s == 0 {
		goto g
	}
	C = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c+16, 1024, 0, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		d = c + 16
		goto a
	}
g:
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18366712, 4)))
	g = *I(p.Add(a, k[30]))
	if u(F-g) < 16 {
		goto h
	}
	*I(p.Add(a, k[30])) = g + 16
	e = g
i:
	if e != 0 {
		goto e
	}
	t = 19271
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if w == 0 {
		d = t
		goto a
	}
	K = m.T0[w].(func(*base.Module) i)(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		d = t
		goto a
	}
b:
	return 0
h:
	G = Fn52150(m, 18366704, 16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	e = G
	goto i
}
func Fn29193(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, f, l, D, r, E, F, G, K, s, L, N, O, t, P, Q i
	var g, w, R, S, e, T, n, c, x, d, V, W, X, o, Y, Z i
	var aa, ab, ac, ad, q, ae, y, af, ag, ah, ai, aj, ak, al, am, an i
	var z, ao, ap, aq, ar, as, at, au i
	var A, av j
	_, _, _, _, _, _, _, _, _, _, _ = F, L, S, ag, ak, al, am, ao, ap, ar, at
	C = m.G0
	f = C - 16
	m.G0 = f
	l = Fn29180(m, f, l0, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 13, 1))))
	if r != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 772, 4))) = 7
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 780, 4)))
	F = Fn29206(m, 18367312, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+780))
	s = 0
	L = Fn16042(m, 17823484, K, 1, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+780))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(6932), 4)))))
	if t == 0 {
		goto d
	}
	Fn62421(m, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *I(p.Add(a, v(u(l0))+780))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4260, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 848, 4)))
	if w == 0 {
		goto e
	}
	R = 0
	S = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(g))+848)) = R
	Fn15633(m, g)
	a = m.M
e:
	Fn15673(m, g+860)
	a = m.M
	e = *I(p.Add(a, v(u(l0))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4272, 4))) = 0
	*I(p.Add(a, v(u(e))+v(k[18]))) = 14814388
	*I(p.Add(a, v(u(e))+v(k[19]))) = e + 4264
	Fn24008(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+780))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 9068, 4))) = c
	x = *I(p.Add(a, v(u(n))+v(k[31])))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(n))+v(k[31]))) = d
	*I(p.Add(a, u(x))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 1))) = b(c)
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = c
	*I(p.Add(a, v(u(d))+600)) = c
	*I(p.Add(a, v(u(d))+588)) = c
	*I(p.Add(a, v(u(d))+72)) = c
	*H(p.Add(a, v(u(d))+68)) = h(c)
	V = *I(p.Add(a, v(u(l0))+780))
	Fn24132(m, V, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(X+544)), 0, 4)))
	if o == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 3752, 8))) = 0
	*I(p.Add(a, v(u(o))+520)) = 0
f:
	Y = *I(p.Add(a, v(u(l0))+780))
	Fn24123(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	ab = *I(p.Add(a, v(u(l0))+780))
	Fn20548(m, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+780))
	q = ad + 3212
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ae&15 != 0 {
		goto g
	}
	y = 0
	af = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if af == y {
		goto h
	}
g:
	ag = Fn9547(m, q, 0)
	a = m.M
h:
	ah = *I(p.Add(a, v(u(l0))+780))
	Fn24177(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+780))
	ak = Fn9550(m, aj+3212)
	a = m.M
	al = 0
	am = Fn9546(m, 17823660)
	a = m.M
	an = *I(p.Add(a, k[32]))
	z = an + -1
	*I(p.Add(a, k[32])) = z
	if z != 0 {
		goto i
	}
	ao = Fn9517(m, 17823688)
	a = m.M
i:
	ap = Fn9550(m, 17823660)
	a = m.M
c:
	at = Fn29184(m, l)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		m.G0 = f + 16
		return r
	}
b:
	return 0
a:
	aq = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ar = Fn29184(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto b
}
func Fn29273(m *base.Module, l0 int32) {
	var b, e, a j
	var c, d i
	b = 0
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(0), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(8), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(16), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(24), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(32), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(40), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(48), 8))), v(b))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(56), 8))), v(b))
	c = 64
	for {
		e = 0
		atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0+c, i(0), 8))), v(e))
		d = c + 8
		if d != 1344 {
			c = d
			continue
		}
		break
		break
	}
	a = 0
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1344), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1352), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1360), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1368), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1376), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1384), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1392), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1400), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1408), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1416), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1424), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1432), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1440), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1448), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1456), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1464), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1472), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1480), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1488), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1496), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1504), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1512), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1520), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1528), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1536), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1544), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1552), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1560), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1568), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1576), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1584), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1592), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1600), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1608), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1616), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1624), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1632), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1640), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1648), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1656), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1664), 8))), v(a))
	atomic.StoreUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(1672), 8))), v(a))
	return
}
func Fn31012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, l, E, F, ao, c, ap, n, o, aq, G, q, r, ar, as i
	var at, au, H, s, t, av, K, aw, L, h, g, N, O, P, Q, ax i
	var R, ay, S, e, T, U, f, V, W, w, az, aA, X, Y, Z, aa i
	var ab, aB, aC, aD, aE, x, ac, aF, d, ad, aG, aH, aI, aJ, y, ae i
	var z, A, B, af, ag, ah, aK, aL, k, ai i
	var aM, aN, C, D, aj, aO, aP, aQ, ak, aR, aS, aT, aU, aV, aW, aX j
	var aY, aZ, a0, a1, a2, a3, al, am, a4, a5 j
	_, _ = aq, as
	an = m.G0
	b = an - 224
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = aN
	base.MemoryCopy(m, b+56, l+24, i(144))
	C = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+40)) = C
	*J(p.Add(a, v(u(b))+16)) = C
	E = b + 48
	F = 16
	ao = m.G0
	c = ao - F
	m.G0 = c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	ap = base.I32_div_s(l3+-2, i(2))
	n = 0
	aj = D
e:
	o = 1
	aq = Fn31002(m, c+8, n+o)
	a = m.M
	G = n << (uint(o) % 32)
	q = base.I32_wrap_i64(j(v(aj) >> 32))
	r = G + 2
	if l3 <= r {
		goto f
	}
	aO = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aO
	ar = *I(p.Add(a, v(u(c))+12))
	as = Fn31002(m, c, 1)
	a = m.M
	at = *I(p.Add(a, v(u(c))+4))
	au = Fn30988(m, l2, ar, at)
	a = m.M
	H = *I(p.Add(a, v(u(c))+12))
	if au == 0 {
		L = H
		goto b
	}
	s = H + 168
	*I(p.Add(a, v(u(c))+12)) = s
	t = *I(p.Add(a, v(u(c))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-av != 4032 {
		h = r
		g = s
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = t + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = K
	h = r
	g = K
c:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aP
	N = 16
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+N)), 0, 8))) = aQ
	O = 24
	base.MemoryCopy(m, q+O, g+O, i(144))
	ak = *J(p.Add(a, v(u(c))+8))
	if h <= ap {
		n = h
		aj = ak
		goto e
	}
	*J(p.Add(a, u(E))) = ak
	m.G0 = c + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != ax {
		S = P
		goto g
	}
	R = Q + -4
	*I(p.Add(a, u(l1))) = R
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = ay + 4032
g:
	*I(p.Add(a, v(u(l1))+4)) = S + -168
	e = *I(p.Add(a, v(u(b))+52))
	T = e + 8
	U = b + 208
	f = *I(p.Add(a, v(u(l1))+4))
	if e != f {
		goto h
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = aS
	base.MemoryCopy(m, e+24, b+56, i(144))
a:
	m.G0 = b + 224
	return
b:
	h = G | o
	g = L
	goto c
f:
	aw = *I(p.Add(a, v(u(c))+12))
	L = aw
	goto b
h:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aT
	ai = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(f+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ai)), 0, 8))) = aU
	V = f + 24
	base.MemoryCopy(m, e+24, V, i(144))
	W = e + 168
	*I(p.Add(a, v(u(b))+52)) = W
	w = *I(p.Add(a, v(u(b))+48))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if W-az != 4032 {
		goto i
	}
	*I(p.Add(a, v(u(b))+48)) = w + 4
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(b))+52)) = aA
i:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = aW
	base.MemoryCopy(m, V, b+56, i(144))
	*J(p.Add(a, v(u(b))+32)) = C
	aX = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = aX
	X = b + 48
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Z = *I(p.Add(a, v(u(l0))+4))
	if Y != Z {
		goto j
	}
	x = 0
k:
	aY = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = aY
	aZ = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = aZ
	ac = b + 8
	aF = m.G0
	d = aF - 192
	m.G0 = d
	if x < 2 {
		goto d
	}
	ad = i(u(x+-2) >> 1)
	Fn30990(m, d+184, ac, ad)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	aH = Fn30987(m, b)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aJ = Fn30988(m, l2, aG, aI)
	a = m.M
	if aJ == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+4))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = a0
	*I(p.Add(a, v(u(d))+16)) = 10841320
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(d))+24)) = a1
	ae = d + 40
	base.MemoryCopy(m, ae, y+24, i(144))
	z = ad
l:
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(d))+188))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = a2
	af = 16
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(B+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+af)), 0, 8))) = a3
	ag = 24
	base.MemoryCopy(m, A+ag, B+ag, i(144))
	al = *J(p.Add(a, v(u(d))+184))
	*J(p.Add(a, u(b))) = al
	if z == 0 {
		goto m
	}
	ah = i(u(z+-1) >> 1)
	Fn30990(m, d+8, ac, ah)
	a = m.M
	am = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(d))+184)) = am
	aK = Fn30988(m, l2, base.I32_wrap_i64(j(v(am)>>32)), d+16)
	a = m.M
	if aK != 0 {
		z = ah
		goto l
	}
	aL = *I(p.Add(a, v(u(b))+4))
	k = aL
n:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = a5
	base.MemoryCopy(m, k+24, ae, i(144))
d:
	m.G0 = d + 192
	goto a
j:
	aa = *I(p.Add(a, u(X)))
	ab = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aC = base.I32_div_s(Y-aB, i(168))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aE = base.I32_div_s(Z-aD, i(-168))
	x = i(u(aa-ab)>>2)*24 + aC + aE
	goto k
m:
	k = base.I32_wrap_i64(j(v(al) >> 32))
	goto n
}
func Fn31381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, q, f, g, r, h, k, s, t, w, G, x, y, c, b, H i
	var z, A, K, B, l, C, n, E, o, L i
	var e, N, O, P, Q, R, S d
	var T, U, V, W, X, Y, Z, aa, ab j
	F = m.G0
	q = F - 32
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	if base.F64_gt(e, N) != 0 {
		goto a
	}
	f = l0 + 56
b:
	if u(l1) <= u(f+-24) {
		goto c
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_gt(e, O) == 0 {
		f = f + 32
		goto b
	}
c:
	h = f + -24
d:
	if u(h) < u(l1) {
		goto e
	}
	t = l1
f:
	w = 16
	T = *J(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, u(l0)))
	x = q + w
	y = q + 24
	c = t
	b = h
g:
	if u(c) <= u(b) {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = U
	z = 24
	A = b + z
	V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = V
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(b))) = K
	B = c + z
	W = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(c))) = H
	Y = *J(p.Add(a, u(x)))
	*J(p.Add(a, v(u(c))+16)) = Y
	Z = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(B))) = Z
	l = b
i:
	C = l + 32
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 8)))
	if base.F64_gt(e, R) == 0 {
		l = C
		goto i
	}
	n = c
j:
	E = n + -32
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	if base.F64_gt(e, S) != 0 {
		n = E
		goto j
	}
	c = E
	b = C
	goto g
a:
	g = l0
k:
	r = g + 32
	P = *D(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8)))
	if base.F64_gt(e, P) == 0 {
		g = r
		goto k
	}
	h = r
	goto d
e:
	k = l1
l:
	s = k + -32
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
	if base.F64_gt(e, Q) != 0 {
		k = s
		goto l
	}
	t = s
	goto f
h:
	o = b + -32
	if l0 == o {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(l0))) = L
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = G
	*D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = T
	return b
}
func Fn31624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, H, c, w, K, L, l, n, x, y, N, O, z, o, A, P i
	var C, Q, q, D, e, r, E, d, R, S, T, U, V, W, F, X i
	var G, Y, f, Z, aa, g, ab, ac, ad, h, ae, af, k, ag, ah i
	var s, ai, aj j
	_, _, _ = K, ac, ah
	t = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*B(p.Add(a, v(u(c))+23)) = b(t)
	w = 0
	K = Fn31699(m, l0, l1, l2, c+24, c+23, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(c))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	x = base.I32_div_u_s(n, i(26))
	y = l + x<<2
	N = *I(p.Add(a, v(u(c))+32))
	if N == l {
		q = 0
		D = t
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = O + n
	o = 26
	A = base.I32_div_u_s(z, o)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+A<<2)), 0, 4)))
	C = 152
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	q = P + (z-A*o)*C
	D = Q + (n-x*o)*C
e:
	e = y
	r = D
f:
	E = r + -3952
	d = r
g:
	if d == q {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	switch R + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 10841976
	*J(p.Add(a, v(u(c))+8)) = 309237645439
	*I(p.Add(a, v(u(c))+4)) = 549196
	*I(p.Add(a, u(c))) = 243196
	Fn31700(m, c+16, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 24
	Fn31709(m, h)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	af = *I(p.Add(a, v(u(h))+4))
	k = af
k:
	if k == ae {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, ag, 3952)
	a = m.M
	k = k + 4
	goto k
m:
	f = c + 24
	Fn31709(m, f)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aa = *I(p.Add(a, v(u(f))+4))
	g = aa
n:
	if g == Z {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, ab, 3952)
	a = m.M
	g = g + 4
	goto n
c:
	goto m
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	e = e + 4
	r = Y
	goto f
q:
	F = 152
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = E + F
	if X != G {
		E = G
		d = d + F
		goto g
	}
	goto p
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(U+-3) < 2 {
		goto q
	}
	goto a
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if T != 1 {
		goto a
	}
	goto d
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if S == 2 {
		goto d
	}
	goto a
j:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
r:
	m.G0 = c + 48
	return base.B2i32(d != q)
o:
	ac = Fn31710(m, f)
	a = m.M
	goto r
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
l:
	ah = Fn31710(m, h)
	a = m.M
	goto s
}
func Fn32069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, H, c, w, K, L, l, n, x, y, N, O, z, o, A, P i
	var C, Q, q, D, e, r, E, d, R, S, T, U, V, W, F, X i
	var G, Y, f, Z, aa, g, ab, ac, ad, h, ae, af, k, ag, ah i
	var s, ai, aj j
	_, _, _ = K, ac, ah
	t = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*B(p.Add(a, v(u(c))+23)) = b(t)
	w = 0
	K = Fn32086(m, l0, l1, l2, c+24, c+23, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(c))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	x = base.I32_div_u_s(n, i(26))
	y = l + x<<2
	N = *I(p.Add(a, v(u(c))+32))
	if N == l {
		q = 0
		D = t
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = O + n
	o = 26
	A = base.I32_div_u_s(z, o)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+A<<2)), 0, 4)))
	C = 152
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	q = P + (z-A*o)*C
	D = Q + (n-x*o)*C
e:
	e = y
	r = D
f:
	E = r + -3952
	d = r
g:
	if d == q {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	switch R + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 10841976
	*J(p.Add(a, v(u(c))+8)) = 309237645439
	*I(p.Add(a, v(u(c))+4)) = 548909
	*I(p.Add(a, u(c))) = 243196
	Fn31700(m, c+16, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 24
	Fn31709(m, h)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	af = *I(p.Add(a, v(u(h))+4))
	k = af
k:
	if k == ae {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, ag, 3952)
	a = m.M
	k = k + 4
	goto k
m:
	f = c + 24
	Fn31709(m, f)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aa = *I(p.Add(a, v(u(f))+4))
	g = aa
n:
	if g == Z {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, ab, 3952)
	a = m.M
	g = g + 4
	goto n
c:
	goto m
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	e = e + 4
	r = Y
	goto f
q:
	F = 152
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = E + F
	if X != G {
		E = G
		d = d + F
		goto g
	}
	goto p
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(U+-3) < 2 {
		goto q
	}
	goto a
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if T != 1 {
		goto a
	}
	goto d
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if S == 2 {
		goto d
	}
	goto a
j:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
r:
	m.G0 = c + 48
	return base.B2i32(d != q)
o:
	ac = Fn31710(m, f)
	a = m.M
	goto r
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
l:
	ah = Fn31710(m, h)
	a = m.M
	goto s
}
func Fn33044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, l, E, F, ao, c, ap, n, o, aq, G, q, r, ar, as i
	var at, au, H, s, t, av, K, aw, L, h, g, N, O, P, Q, ax i
	var R, ay, S, e, T, U, f, V, W, w, az, aA, X, Y, Z, aa i
	var ab, aB, aC, aD, aE, x, ac, aF, d, ad, aG, aH, aI, aJ, y, ae i
	var z, A, B, af, ag, ah, aK, aL, k, ai i
	var aM, aN, C, D, aj, aO, aP, aQ, ak, aR, aS, aT, aU, aV, aW, aX j
	var aY, aZ, a0, a1, a2, a3, al, am, a4, a5 j
	_, _ = aq, as
	an = m.G0
	b = an - 224
	m.G0 = b
	if l3 < 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = aN
	base.MemoryCopy(m, b+56, l+24, i(144))
	C = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(b))+40)) = C
	*J(p.Add(a, v(u(b))+16)) = C
	E = b + 48
	F = 16
	ao = m.G0
	c = ao - F
	m.G0 = c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b+F)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	ap = base.I32_div_s(l3+-2, i(2))
	n = 0
	aj = D
e:
	o = 1
	aq = Fn33034(m, c+8, n+o)
	a = m.M
	G = n << (uint(o) % 32)
	q = base.I32_wrap_i64(j(v(aj) >> 32))
	r = G + 2
	if l3 <= r {
		goto f
	}
	aO = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aO
	ar = *I(p.Add(a, v(u(c))+12))
	as = Fn33034(m, c, 1)
	a = m.M
	at = *I(p.Add(a, v(u(c))+4))
	au = Fn33020(m, l2, ar, at)
	a = m.M
	H = *I(p.Add(a, v(u(c))+12))
	if au == 0 {
		L = H
		goto b
	}
	s = H + 168
	*I(p.Add(a, v(u(c))+12)) = s
	t = *I(p.Add(a, v(u(c))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if s-av != 4032 {
		h = r
		g = s
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = t + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = K
	h = r
	g = K
c:
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aP
	N = 16
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(g+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+N)), 0, 8))) = aQ
	O = 24
	base.MemoryCopy(m, q+O, g+O, i(144))
	ak = *J(p.Add(a, v(u(c))+8))
	if h <= ap {
		n = h
		aj = ak
		goto e
	}
	*J(p.Add(a, u(E))) = ak
	m.G0 = c + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != ax {
		S = P
		goto g
	}
	R = Q + -4
	*I(p.Add(a, u(l1))) = R
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = ay + 4032
g:
	*I(p.Add(a, v(u(l1))+4)) = S + -168
	e = *I(p.Add(a, v(u(b))+52))
	T = e + 8
	U = b + 208
	f = *I(p.Add(a, v(u(l1))+4))
	if e != f {
		goto h
	}
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = aS
	base.MemoryCopy(m, e+24, b+56, i(144))
a:
	m.G0 = b + 224
	return
b:
	h = G | o
	g = L
	goto c
f:
	aw = *I(p.Add(a, v(u(c))+12))
	L = aw
	goto b
h:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = aT
	ai = 16
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(f+ai)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+ai)), 0, 8))) = aU
	V = f + 24
	base.MemoryCopy(m, e+24, V, i(144))
	W = e + 168
	*I(p.Add(a, v(u(b))+52)) = W
	w = *I(p.Add(a, v(u(b))+48))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if W-az != 4032 {
		goto i
	}
	*I(p.Add(a, v(u(b))+48)) = w + 4
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(b))+52)) = aA
i:
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = aV
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(b+216)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = aW
	base.MemoryCopy(m, V, b+56, i(144))
	*J(p.Add(a, v(u(b))+32)) = C
	aX = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = aX
	X = b + 48
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Z = *I(p.Add(a, v(u(l0))+4))
	if Y != Z {
		goto j
	}
	x = 0
k:
	aY = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = aY
	aZ = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = aZ
	ac = b + 8
	aF = m.G0
	d = aF - 192
	m.G0 = d
	if x < 2 {
		goto d
	}
	ad = i(u(x+-2) >> 1)
	Fn33022(m, d+184, ac, ad)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	aH = Fn33019(m, b)
	a = m.M
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	aJ = Fn33020(m, l2, aG, aI)
	a = m.M
	if aJ == 0 {
		goto d
	}
	y = *I(p.Add(a, v(u(b))+4))
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = a0
	*I(p.Add(a, v(u(d))+16)) = 10841392
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, v(u(d))+24)) = a1
	ae = d + 40
	base.MemoryCopy(m, ae, y+24, i(144))
	z = ad
l:
	A = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, v(u(d))+188))
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = a2
	af = 16
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(B+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+af)), 0, 8))) = a3
	ag = 24
	base.MemoryCopy(m, A+ag, B+ag, i(144))
	al = *J(p.Add(a, v(u(d))+184))
	*J(p.Add(a, u(b))) = al
	if z == 0 {
		goto m
	}
	ah = i(u(z+-1) >> 1)
	Fn33022(m, d+8, ac, ah)
	a = m.M
	am = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(d))+184)) = am
	aK = Fn33020(m, l2, base.I32_wrap_i64(j(v(am)>>32)), d+16)
	a = m.M
	if aK != 0 {
		z = ah
		goto l
	}
	aL = *I(p.Add(a, v(u(b))+4))
	k = aL
n:
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = a4
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = a5
	base.MemoryCopy(m, k+24, ae, i(144))
d:
	m.G0 = d + 192
	goto a
j:
	aa = *I(p.Add(a, u(X)))
	ab = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aC = base.I32_div_s(Y-aB, i(168))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aE = base.I32_div_s(Z-aD, i(-168))
	x = i(u(aa-ab)>>2)*24 + aC + aE
	goto k
m:
	k = base.I32_wrap_i64(j(v(al) >> 32))
	goto n
}
func Fn33366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, q, f, g, r, h, k, s, t, w, G, x, y, c, b, H i
	var z, A, K, B, l, C, n, E, o, L i
	var e, N, O, P, Q, R, S d
	var T, U, V, W, X, Y, Z, aa, ab j
	F = m.G0
	q = F - 32
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	if base.F64_gt(e, N) != 0 {
		goto a
	}
	f = l0 + 56
b:
	if u(l1) <= u(f+-24) {
		goto c
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_gt(e, O) == 0 {
		f = f + 32
		goto b
	}
c:
	h = f + -24
d:
	if u(h) < u(l1) {
		goto e
	}
	t = l1
f:
	w = 16
	T = *J(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, u(l0)))
	x = q + w
	y = q + 24
	c = t
	b = h
g:
	if u(c) <= u(b) {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = U
	z = 24
	A = b + z
	V = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = V
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(b))) = K
	B = c + z
	W = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, u(A))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(b))+16)) = X
	*I(p.Add(a, u(c))) = H
	Y = *J(p.Add(a, u(x)))
	*J(p.Add(a, v(u(c))+16)) = Y
	Z = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(B))) = Z
	l = b
i:
	C = l + 32
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l+56)), 0, 8)))
	if base.F64_gt(e, R) == 0 {
		l = C
		goto i
	}
	n = c
j:
	E = n + -32
	S = *D(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	if base.F64_gt(e, S) != 0 {
		n = E
		goto j
	}
	c = E
	b = C
	goto g
a:
	g = l0
k:
	r = g + 32
	P = *D(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8)))
	if base.F64_gt(e, P) == 0 {
		g = r
		goto k
	}
	h = r
	goto d
e:
	k = l1
l:
	s = k + -32
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 8)))
	if base.F64_gt(e, Q) != 0 {
		k = s
		goto l
	}
	t = s
	goto f
h:
	o = b + -32
	if l0 == o {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(l0))) = L
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = ab
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = G
	*D(p.Add(a, base.MemoryEA(m, v(u(b+-8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8))) = T
	return b
}
func Fn33559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, H, c, w, K, L, l, n, x, y, N, O, z, o, A, P i
	var C, Q, q, D, e, r, E, d, R, S, T, U, V, W, F, X i
	var G, Y, f, Z, aa, g, ab, ac, ad, h, ae, af, k, ag, ah i
	var s, ai, aj j
	_, _, _ = K, ac, ah
	t = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*B(p.Add(a, v(u(c))+23)) = b(t)
	w = 0
	K = Fn33628(m, l0, l1, l2, c+24, c+23, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(c))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	x = base.I32_div_u_s(n, i(26))
	y = l + x<<2
	N = *I(p.Add(a, v(u(c))+32))
	if N == l {
		q = 0
		D = t
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = O + n
	o = 26
	A = base.I32_div_u_s(z, o)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+A<<2)), 0, 4)))
	C = 152
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	q = P + (z-A*o)*C
	D = Q + (n-x*o)*C
e:
	e = y
	r = D
f:
	E = r + -3952
	d = r
g:
	if d == q {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	switch R + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 10841976
	*J(p.Add(a, v(u(c))+8)) = 309237645439
	*I(p.Add(a, v(u(c))+4)) = 548106
	*I(p.Add(a, u(c))) = 243196
	Fn31700(m, c+16, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 24
	Fn33635(m, h)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	af = *I(p.Add(a, v(u(h))+4))
	k = af
k:
	if k == ae {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, ag, 3952)
	a = m.M
	k = k + 4
	goto k
m:
	f = c + 24
	Fn33635(m, f)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aa = *I(p.Add(a, v(u(f))+4))
	g = aa
n:
	if g == Z {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, ab, 3952)
	a = m.M
	g = g + 4
	goto n
c:
	goto m
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	e = e + 4
	r = Y
	goto f
q:
	F = 152
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = E + F
	if X != G {
		E = G
		d = d + F
		goto g
	}
	goto p
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(U+-3) < 2 {
		goto q
	}
	goto a
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if T != 1 {
		goto a
	}
	goto d
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if S == 2 {
		goto d
	}
	goto a
j:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
r:
	m.G0 = c + 48
	return base.B2i32(d != q)
o:
	ac = Fn33636(m, f)
	a = m.M
	goto r
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
l:
	ah = Fn33636(m, h)
	a = m.M
	goto s
}
func Fn34019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, H, c, w, K, L, l, n, x, y, N, O, z, o, A, P i
	var C, Q, q, D, e, r, E, d, R, S, T, U, V, W, F, X i
	var G, Y, f, Z, aa, g, ab, ac, ad, h, ae, af, k, ag, ah i
	var s, ai, aj j
	_, _, _ = K, ac, ah
	t = 0
	H = m.G0
	c = H - 48
	m.G0 = c
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = s
	*B(p.Add(a, v(u(c))+23)) = b(t)
	w = 0
	K = Fn34036(m, l0, l1, l2, c+24, c+23, w, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(c))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	x = base.I32_div_u_s(n, i(26))
	y = l + x<<2
	N = *I(p.Add(a, v(u(c))+32))
	if N == l {
		q = 0
		D = t
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = O + n
	o = 26
	A = base.I32_div_u_s(z, o)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+A<<2)), 0, 4)))
	C = 152
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	q = P + (z-A*o)*C
	D = Q + (n-x*o)*C
e:
	e = y
	r = D
f:
	E = r + -3952
	d = r
g:
	if d == q {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 4)))
	switch R + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
a:
	if l3 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 10841976
	*J(p.Add(a, v(u(c))+8)) = 309237645439
	*I(p.Add(a, v(u(c))+4)) = 547719
	*I(p.Add(a, u(c))) = 243196
	Fn31700(m, c+16, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 24
	Fn33635(m, h)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	af = *I(p.Add(a, v(u(h))+4))
	k = af
k:
	if k == ae {
		goto l
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, ag, 3952)
	a = m.M
	k = k + 4
	goto k
m:
	f = c + 24
	Fn33635(m, f)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aa = *I(p.Add(a, v(u(f))+4))
	g = aa
n:
	if g == Z {
		goto o
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9018(m, ab, 3952)
	a = m.M
	g = g + 4
	goto n
c:
	goto m
p:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	e = e + 4
	r = Y
	goto f
q:
	F = 152
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = E + F
	if X != G {
		E = G
		d = d + F
		goto g
	}
	goto p
d:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4)))
	if u(U+-3) < 2 {
		goto q
	}
	goto a
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if T != 1 {
		goto a
	}
	goto d
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 4)))
	if S == 2 {
		goto d
	}
	goto a
j:
	W = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
r:
	m.G0 = c + 48
	return base.B2i32(d != q)
o:
	ac = Fn33636(m, f)
	a = m.M
	goto r
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
l:
	ah = Fn33636(m, h)
	a = m.M
	goto s
}
func Fn36631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, g, h, r, s, t, w, j, x, y, z, A, C, f, E, F i
	var G, H, c, J, K, L, N, O, k, P, Q, R, S, T, U, V i
	var l, n, W, X, Y, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai i
	var aj, ak, al, am, o, an, ao, ap, aq, ar i
	var as, at, au, av, aw, ax d
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(g)
	h = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = h + g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 1, 4))) = t
	j = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = j + 4
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = z
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = C + 4
	f = *I(p.Add(a, v(u(l0))+4))
	if f == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	c = 0
d:
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 44, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u(L) <= u(c) {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+16))
	k = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 68, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 168, 4)))
	at = m.T0[U].(func(*base.Module, i, d) d)(m, k, as)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = at
	l = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = l + 8
	n = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 68, 4)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l1, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(Y)), 16, 8)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 160, 4)))
	av = m.T0[ab].(func(*base.Module, i, d) d)(m, n, au)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = av
		ad = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+16)) = ad + 8
		c = c + 1
		goto d
	}
a:
	return 0
c:
	return 1
b:
	e = 0
e:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u(ag) <= u(e) {
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+16))
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 68, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = aw
	o = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = o + 8
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 68, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l1, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = ax
	ar = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ar + 8
	e = e + 1
	goto e
}
func Fn37042(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, b, A, aX, aY, B, C, E, F, t, G, h, aZ, H, K, e i
	var a0, L, N, o, O, P, Q, R, w, k, a1, f, a2, S, T, q i
	var U, V, W, a3, a4, c, a5, x, a6, a7, a8, a9, ba, bb, X, Y i
	var y, Z, l, bc, aa, g, bd, ab, ac, r, ad, ae, af, ag, z, n i
	var be, ah, ai, s, aj, ak, al, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD j
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO j
	var am, bP, an, bQ, ao, ap, bR, aq, bS, ar, as, bT, at, bU, au, av d
	var bV, aw, bW, ax, ay, bX, az, bY, aA, aB, bZ, aC, b0, aD, aE, b1 d
	var aF, b2, aG, aH, b3, aI, b4, aJ, aK, b5, aL, b6, aM, aN, b7, aO d
	var b8, aP, aQ, b9, aR, ca, aS, aT, cb, aU, cc, aV d
	_, _, _, _ = ba, bh, bk, bm
	aW = m.G0
	b = aW - 48
	m.G0 = b
	if l1 < 2 {
		goto c
	}
	A = i(u(l1+-2) >> 1)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	B = aX - aY
	if A < B {
		goto c
	}
	C = b + 40
	E = 1
	F = B << (uint(E) % 32)
	t = F | E
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = bo
	Fn36998(m, l0, C, t, 0)
	a = m.M
	G = F + 2
	if l1 <= G {
		w = t
		goto d
	}
	h = Fn36742(m, b+40)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	H = b + 8
	K = b + 40
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = bp
	Fn36998(m, K, H, 1, 0)
	a = m.M
	e = Fn36742(m, b+8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	am = d(0)
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	*J(p.Add(a, v(u(h))+16)) = bq | 2199023255552
	L = *I(p.Add(a, v(u(h))+8))
	if L == 0 {
		an = am
		goto f
	}
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	an = bP
f:
	br = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	*J(p.Add(a, v(u(e))+16)) = br | 2199023255552
	N = *I(p.Add(a, v(u(e))+8))
	if N == 0 {
		ao = am
		goto g
	}
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	ao = bQ
g:
	bs = *J(p.Add(a, v(u(h))+16))
	*J(p.Add(a, v(u(h))+16)) = bs | 2199023255552
	o = *I(p.Add(a, v(u(h))+8))
	if base.F64_eq(an, ao) != 0 {
		goto h
	}
	ap = d(0)
	if o == 0 {
		aq = ap
		goto i
	}
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aq = bR
i:
	bt = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = bt | 2199023255552
	O = *I(p.Add(a, v(u(e))+8))
	if O == 0 {
		ar = ap
		goto j
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	ar = bS
j:
	Q = base.F64_lt(aq, ar)
k:
	if Q == 0 {
		w = t
		goto d
	}
	R = b + 40
	Fn36998(m, R, R, 1, 0)
	a = m.M
	w = G
d:
	k = Fn36742(m, b+40)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = Fn36742(m, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	av = d(0)
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*J(p.Add(a, v(u(k))+16)) = bv | 2199023255552
	S = *I(p.Add(a, v(u(k))+8))
	if S == 0 {
		aw = av
		goto l
	}
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aw = bV
l:
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(f))+16)) = bw | 2199023255552
	T = *I(p.Add(a, v(u(f))+8))
	if T == 0 {
		ax = av
		goto m
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	ax = bW
m:
	bx = *J(p.Add(a, v(u(k))+16))
	*J(p.Add(a, v(u(k))+16)) = bx | 2199023255552
	q = *I(p.Add(a, v(u(k))+8))
	if base.F64_eq(aw, ax) != 0 {
		goto n
	}
	ay = d(0)
	if q == 0 {
		az = ay
		goto o
	}
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	az = bX
o:
	by = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = by | 2199023255552
	U = *I(p.Add(a, v(u(f))+8))
	if U == 0 {
		aA = ay
		goto p
	}
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	aA = bY
p:
	W = base.F64_lt(az, aA)
q:
	if W != 0 {
		goto c
	}
	a3 = Fn36742(m, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = Fn23507(m, b+8, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	x = w
r:
	a6 = Fn36742(m, b+40)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn36742(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = Fn23509(m, a8, a6)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = bA
	if A < x {
		goto s
	}
	X = 1
	Y = x << (uint(X) % 32)
	y = Y | X
	bB = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bB
	Fn36998(m, l0, b, y, 0)
	a = m.M
	bC = *J(p.Add(a, u(b)))
	*J(p.Add(a, v(u(b))+40)) = bC
	Z = Y + 2
	if l1 <= Z {
		z = y
		goto e
	}
	l = Fn36742(m, b+40)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	aa = b + 40
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, u(b))) = bD
	Fn36998(m, aa, b, 1, 0)
	a = m.M
	g = Fn36742(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	aE = d(0)
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*J(p.Add(a, v(u(l))+16)) = bE | 2199023255552
	ab = *I(p.Add(a, v(u(l))+8))
	if ab == 0 {
		aF = aE
		goto t
	}
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	aF = b1
t:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	*J(p.Add(a, v(u(g))+16)) = bF | 2199023255552
	ac = *I(p.Add(a, v(u(g))+8))
	if ac == 0 {
		aG = aE
		goto u
	}
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	aG = b2
u:
	bG = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, v(u(l))+16)) = bG | 2199023255552
	r = *I(p.Add(a, v(u(l))+8))
	if base.F64_eq(aF, aG) != 0 {
		goto v
	}
	aH = d(0)
	if r == 0 {
		aI = aH
		goto w
	}
	b3 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	aI = b3
w:
	bH = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = bH | 2199023255552
	ad = *I(p.Add(a, v(u(g))+8))
	if ad == 0 {
		aJ = aH
		goto x
	}
	b4 = *D(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	aJ = b4
x:
	af = base.F64_lt(aI, aJ)
y:
	if af == 0 {
		z = y
		goto e
	}
	ag = b + 40
	Fn36998(m, ag, ag, 1, 0)
	a = m.M
	z = Z
e:
	n = Fn36742(m, b+40)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	aN = d(0)
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*J(p.Add(a, v(u(n))+16)) = bJ | 2199023255552
	ah = *I(p.Add(a, v(u(n))+8))
	if ah == 0 {
		aO = aN
		goto z
	}
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	aO = b7
z:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = bK | 2199023255552
	ai = *I(p.Add(a, v(u(c))+8))
	if ai == 0 {
		aP = aN
		goto A
	}
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	aP = b8
A:
	bL = *J(p.Add(a, v(u(n))+16))
	*J(p.Add(a, v(u(n))+16)) = bL | 2199023255552
	s = *I(p.Add(a, v(u(n))+8))
	if base.F64_eq(aO, aP) != 0 {
		goto B
	}
	aQ = d(0)
	if s == 0 {
		aR = aQ
		goto C
	}
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	aR = b9
C:
	bM = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bM | 2199023255552
	aj = *I(p.Add(a, v(u(c))+8))
	if aj == 0 {
		aS = aQ
		goto D
	}
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	aS = ca
D:
	al = base.F64_lt(aR, aS)
E:
	if al == 0 {
		x = z
		goto r
	}
s:
	bf = Fn36742(m, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = Fn23509(m, bf, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bm = Fn23508(m, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
h:
	as = d(0)
	if o == 0 {
		at = as
		goto F
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	at = bT
F:
	bu = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, v(u(e))+16)) = bu | 2199023255552
	P = *I(p.Add(a, v(u(e))+8))
	if P == 0 {
		au = as
		goto G
	}
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	au = bU
G:
	Q = base.F64_lt(at, au)
	goto k
n:
	aB = d(0)
	if q == 0 {
		aC = aB
		goto H
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aC = bZ
H:
	bz = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, v(u(f))+16)) = bz | 2199023255552
	V = *I(p.Add(a, v(u(f))+8))
	if V == 0 {
		aD = aB
		goto I
	}
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	aD = b0
I:
	W = base.F64_lt(aC, aD)
	goto q
b:
	bj = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = Fn23508(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
v:
	aK = d(0)
	if r == 0 {
		aL = aK
		goto J
	}
	b5 = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	aL = b5
J:
	bI = *J(p.Add(a, v(u(g))+16))
	*J(p.Add(a, v(u(g))+16)) = bI | 2199023255552
	ae = *I(p.Add(a, v(u(g))+8))
	if ae == 0 {
		aM = aK
		goto K
	}
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	aM = b6
K:
	af = base.F64_lt(aL, aM)
	goto y
B:
	aT = d(0)
	if s == 0 {
		aU = aT
		goto L
	}
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	aU = cb
L:
	bN = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = bN | 2199023255552
	ak = *I(p.Add(a, v(u(c))+8))
	if ak == 0 {
		aV = aT
		goto M
	}
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 8)))
	aV = cc
M:
	al = base.F64_lt(aU, aV)
	goto E
}
func Fn38184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, d, b, y, c, z, e, f, A, B, g, h, C, D, j, k i
	var E, F, l, n, G, H, o, q, J, K, r, s, L, N, t, w i
	var O, P i
	_ = z
	x = m.G0
	d = 176
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	z = Fn38182(m, l0, l1, l2, l5)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if B <= A {
		goto b
	}
c:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		goto b
	}
d:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if F <= E {
		goto b
	}
e:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if H <= G {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if K <= J {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if N <= L {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if P <= O {
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
}
func Fn38486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, d, b, y, c, z, e, f, A, B, g, h, C, D, j, k i
	var E, F, l, n, G, H, o, q, J, K, r, s, L, N, t, w i
	var O, P i
	_ = z
	x = m.G0
	d = 176
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	z = Fn38484(m, l0, l1, l2, l5)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if B <= A {
		goto b
	}
c:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		goto b
	}
d:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if F <= E {
		goto b
	}
e:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if H <= G {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if K <= J {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if N <= L {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if P <= O {
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
}
func Fn38764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, d, b, y, c, z, e, f, A, B, g, h, C, D, j, k i
	var E, F, l, n, G, H, o, q, J, K, r, s, L, N, t, w i
	var O, P i
	_ = z
	x = m.G0
	d = 176
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	z = Fn38762(m, l0, l1, l2, l5)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if B <= A {
		goto b
	}
c:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		goto b
	}
d:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if F <= E {
		goto b
	}
e:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if H <= G {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if K <= J {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if N <= L {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if P <= O {
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
}
func Fn39007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, d, b, y, c, z, e, f, A, B, g, h, C, D, j, k i
	var E, F, l, n, G, H, o, q, J, K, r, s, L, N, t, w i
	var O, P i
	_ = z
	x = m.G0
	d = 176
	b = x - d
	m.G0 = b
	y = m.G0
	c = y - d
	m.G0 = c
	z = Fn39005(m, l0, l1, l2, l5)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if e < f {
		goto c
	}
	if e != f {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if B <= A {
		goto b
	}
c:
	base.MemoryCopy(m, c+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, c+8, i(164))
	g = *I(p.Add(a, v(u(l2))+104))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if g < h {
		goto d
	}
	if g != h {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if D <= C {
		goto b
	}
d:
	base.MemoryCopy(m, c+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, c+8, i(164))
	j = *I(p.Add(a, v(u(l1))+104))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if j < k {
		goto e
	}
	if j != k {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if F <= E {
		goto b
	}
e:
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, c+8, i(164))
b:
	m.G0 = c + 176
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 104, 4)))
	n = *I(p.Add(a, v(u(l3))+104))
	if l < n {
		goto f
	}
	if l != n {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 108, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	if H <= G {
		goto a
	}
f:
	base.MemoryCopy(m, b+8, l3, i(168))
	base.MemoryCopy(m, l3, l4, i(164))
	base.MemoryCopy(m, l4, b+8, i(164))
	o = *I(p.Add(a, v(u(l3))+104))
	q = *I(p.Add(a, v(u(l2))+104))
	if o < q {
		goto g
	}
	if o != q {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if K <= J {
		goto a
	}
g:
	base.MemoryCopy(m, b+8, l2, i(168))
	base.MemoryCopy(m, l2, l3, i(164))
	base.MemoryCopy(m, l3, b+8, i(164))
	r = *I(p.Add(a, v(u(l2))+104))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if r < s {
		goto h
	}
	if r != s {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	if N <= L {
		goto a
	}
h:
	base.MemoryCopy(m, b+8, l1, i(168))
	base.MemoryCopy(m, l1, l2, i(164))
	base.MemoryCopy(m, l2, b+8, i(164))
	t = *I(p.Add(a, v(u(l1))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if t < w {
		goto i
	}
	if t != w {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if P <= O {
		goto a
	}
i:
	base.MemoryCopy(m, b+8, l0, i(168))
	base.MemoryCopy(m, l0, l1, i(164))
	base.MemoryCopy(m, l1, b+8, i(164))
a:
	m.G0 = b + 176
	return
}
func Fn40047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var N, c, O, P, n, o, q, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, r, aj, e, ak, al, s i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az i
	var aA, aB, aC j
	var t, aD, w, aE, aF, aG, x, y, g, z, aH, aI, h, A, aJ, f d
	var k, C, aK, aL, E, aM, aN, F, aO, G, aP, H, K, l, L d
	_, _, _, _, _, _, _, _, _, _ = Q, S, W, Y, ac, ah, aq, as, aw, ay
	N = m.G0
	c = N - 48
	m.G0 = c
	O = Fn29558(m, l1, l2, l5)
	a = m.M
	switch O + 1 {
	case 0:
		o = 0
		goto d
	default:
	case 2:
		goto g
	}
	P = Fn29555(m, l1, l2, l5)
	a = m.M
	if P == 1 {
		goto h
	}
	n = 3
i:
	q = n
j:
	switch q {
	default:
	case 1:
		goto k
	case 2:
		goto c
	case 3:
		goto l
	}
	r = c + 24
	aj = m.G0
	e = aj - 80
	m.G0 = e
	Fn29646(m, e+48, l3, l4)
	a = m.M
	Fn29646(m, e+16, l6, l7)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	aD = *D(p.Add(a, v(u(e))+24))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	aE = *D(p.Add(a, v(u(e))+16))
	*D(p.Add(a, v(u(e))+8)) = base.F64_sub(base.F64_mul(t, aD), base.F64_mul(w, aE))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 8)))
	x = d(0.5)
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	g = base.F64_sub(base.F64_mul(base.F64_add(aF, aG), x), y)
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 8)))
	h = base.F64_sub(z, base.F64_mul(base.F64_add(aH, aI), x))
	A = base.F64_sub(base.F64_mul(t, g), base.F64_mul(w, h))
	*D(p.Add(a, u(e))) = A
	ak = Fn29370(m, e+8, 10889896)
	a = m.M
	if ak == 0 {
		f = A
		goto m
	}
	al = Fn29370(m, e, 10889896)
	a = m.M
	if al != 0 {
		s = 0
		goto n
	}
	aJ = *D(p.Add(a, u(e)))
	f = aJ
m:
	k = *D(p.Add(a, v(u(e))+8))
	if base.F64_gt(base.F64_abs(k), base.F64_abs(f)) == 0 {
		goto o
	}
	C = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	aK = *D(p.Add(a, v(u(e))+16))
	aL = *D(p.Add(a, v(u(e))+48))
	E = *D(p.Add(a, v(u(e))+32))
	aM = *D(p.Add(a, v(u(e))+56))
	aN = *D(p.Add(a, v(u(e))+24))
	H = base.F64_div(base.F64_sub(base.F64_mul(aM, E), base.F64_mul(C, aN)), k)
	K = base.F64_div(base.F64_sub(base.F64_mul(C, aK), base.F64_mul(aL, E)), k)
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8))) = K
	*D(p.Add(a, v(u(r))+8)) = H
	s = 1
n:
	m.G0 = e + 80
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	if base.F64_lt(l, d(0)) != 0 {
		goto q
	}
	L = l
r:
	*D(p.Add(a, u(c))) = L
	am = Fn40040(m, l9, l2, l4, l6, c, c+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	if am == 0 {
		goto s
	}
	Fn40037(m, l0, 1, l2, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto e
	}
s:
	as = Fn29799(m, c+12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	return
t:
	ay = Fn29799(m, c+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto c
u:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	av = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(au+-4)), 0, 1))) = b(av)
	aw = Fn29799(m, c+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	Fn40044(m, l4, l6, c+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	Fn40045(m, l0, c+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto f
	}
	goto u
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*J(p.Add(a, v(u(c))+24)) = 0
	Q = Fn32201(m, c+24, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = Fn32201(m, c+24, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn40037(m, l0, 5, l2, c+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Fn29814(m, c+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = Fn32201(m, c+24, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = Fn32201(m, c+24, l6)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn40037(m, l0, 5, l2, c+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto t
d:
	q = o
	goto j
g:
	o = 1
	goto d
h:
	n = 2
	goto i
b:
	ab = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = Fn29799(m, c+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
a:
	return
f:
	ag = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn29799(m, c+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
o:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 8)))
	aO = *D(p.Add(a, v(u(e))+48))
	G = base.F64_sub(base.F64_mul(base.F64_neg(h), y), base.F64_mul(g, z))
	aP = *D(p.Add(a, v(u(e))+56))
	H = base.F64_div(base.F64_sub(base.F64_mul(aP, G), base.F64_mul(F, g)), f)
	K = base.F64_div(base.F64_sub(base.F64_mul(F, h), base.F64_mul(aO, G)), f)
	goto p
q:
	L = base.F64_abs(l)
	goto r
e:
	ap = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = Fn29799(m, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
}
func Fn40357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, c, w, x, y, z, A, C, h, E, k, F, G, H, K, L i
	var N, e, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, l i
	var ab, ac, f i
	var n, ad, ae, o, q, af d
	var ag, ah, r, g, s j
	_, _, _, _, _ = R, S, U, Z, aa
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	h = m.T0[C].(func(*base.Module, i) i)(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(h)
	k = 0
	if h != 0 {
		f = k
		goto c
	}
	if l0 != 0 {
		goto e
	}
	n = d(0)
	o = n
	q = n
f:
	e = Fn40361(m, c+4, o, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	af = Fn40365(m, e, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10890560
	Z = Fn40359(m, e+8)
	a = m.M
	aa = Fn40294(m, e+4)
	a = m.M
	r = *J(p.Add(a, u(l3)))
	g = r & 9223372036854775807
	l = base.B2i32(r < 0)
	s = 9218868437227405312
	if base.B2i32(v(g+-1) < 4503599627370495)&l|base.B2i32(g == s)|base.B2i32(s < g)|base.B2i32(v(g+-4503599627370496) < 9214364837600034816)&l == 0 {
		f = k
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 436741
	Fn52178(m, 3037, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	f = 1
c:
	m.G0 = c + 16
	return f
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(Y)
	f = 0
	goto c
a:
	T = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	ad = m.T0[G].(func(*base.Module, i) d)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 120, 4)))
	ae = m.T0[L].(func(*base.Module, i) d)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = ad
	q = ae
	goto f
g:
	Q = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10890560
	R = Fn40359(m, e+8)
	a = m.M
	S = Fn40294(m, e+4)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
i:
	m.G0 = c
	U = Fn9042(m, i(ah))
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn25233(m, 436741)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	f = 1
	goto c
h:
	return 0
}
func Fn41203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, d, k, H, l, t, w, x, y, e, z, K, c i
	var A, B, L, C, f, g, h, D, E, F, G, n, o, N, O i
	var P, Q, R, S, T, U j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = P
	r = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = Q
	*I(p.Add(a, u(b))) = 10841320
	s = 24
	base.MemoryCopy(m, b+s, l1+s, i(144))
	o = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	Fn9770(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41213(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, u(l0)))
	k = b - d
	H = base.I32_div_s(k, i(168))
	l = H + 1
	if 25565282 <= u(l) {
		goto e
	}
	t = q - d
	w = base.I32_div_s(t, i(168))
	x = w << 1
	if u(l) < u(x) {
		goto f
	}
	y = l
g:
	if u(w) < 12782640 {
		goto h
	}
	e = 25565281
i:
	if 25565282 <= u(e) {
		goto d
	}
	z = Fn9012(m, e*168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = z + k
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = R
	*I(p.Add(a, u(c))) = 10841320
	A = 16
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = S
	B = 24
	base.MemoryCopy(m, c+B, l1+B, i(144))
	L = base.I32_div_s(k, i(-168))
	C = c + L*168
	f = 0
j:
	g = d + f
	if g == b {
		goto k
	}
	h = C + f
	D = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(g+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 8))) = T
	E = 8
	U = *J(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10841320
	F = 24
	base.MemoryCopy(m, h+F, g+F, i(144))
	f = f + 168
	goto j
f:
	y = x
	goto g
h:
	e = y
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = C
	G = 168
	n = c + G
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, v(u(l0))+8)) = z + e*G
	if d == 0 {
		o = n
		goto b
	}
	Fn9018(m, d, t)
	a = m.M
	o = n
	goto b
}
func Fn41410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, q, r, s, d, k, H, l, t, w, x, y, e, z, K, c i
	var A, B, L, C, f, g, h, D, E, F, G, n, o, N, O i
	var P, Q, R, S, T, U j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(q) <= u(b) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842776
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = P
	r = 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8))) = Q
	*I(p.Add(a, u(b))) = 10841392
	s = 24
	base.MemoryCopy(m, b+s, l1+s, i(144))
	o = b + 168
b:
	*I(p.Add(a, v(u(l0))+4)) = o
	return
d:
	Fn9770(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn41420(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *I(p.Add(a, u(l0)))
	k = b - d
	H = base.I32_div_s(k, i(168))
	l = H + 1
	if 25565282 <= u(l) {
		goto e
	}
	t = q - d
	w = base.I32_div_s(t, i(168))
	x = w << 1
	if u(l) < u(x) {
		goto f
	}
	y = l
g:
	if u(w) < 12782640 {
		goto h
	}
	e = 25565281
i:
	if 25565282 <= u(e) {
		goto d
	}
	z = Fn9012(m, e*168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = z + k
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = R
	*I(p.Add(a, u(c))) = 10841392
	A = 16
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = S
	B = 24
	base.MemoryCopy(m, c+B, l1+B, i(144))
	L = base.I32_div_s(k, i(-168))
	C = c + L*168
	f = 0
j:
	g = d + f
	if g == b {
		goto k
	}
	h = C + f
	D = 16
	T = *J(p.Add(a, base.MemoryEA(m, v(u(g+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+D)), 0, 8))) = T
	E = 8
	U = *J(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 10841392
	F = 24
	base.MemoryCopy(m, h+F, g+F, i(144))
	f = f + 168
	goto j
f:
	y = x
	goto g
h:
	e = y
	goto i
a:
	return
k:
	*I(p.Add(a, u(l0))) = C
	G = 168
	n = c + G
	*I(p.Add(a, v(u(l0))+4)) = n
	*I(p.Add(a, v(u(l0))+8)) = z + e*G
	if d == 0 {
		o = n
		goto b
	}
	Fn9018(m, d, t)
	a = m.M
	o = n
	goto b
}
func Fn43617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, e, C, g, D, E, F, G, H, J, K, L, N, O, P i
	var Q, R, S, h, l, T, U, V, f, b, W, X, Y, n, Z, aa i
	var ab, ac, o, ad, ae, q, r, af, ag, ah, ai, aj, ak, al, am, s i
	var an, ao, t, w, ap, aq, x, ar, as, y, z, at, d i
	var au j
	_, _, _ = ac, am, aq
	A = m.G0
	c = A - 3456
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6544, 4)))
	if e < 1 {
		goto g
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711088, 1))))
	if C != 1 {
		goto h
	}
	g = 1
	D = i(*B(p.Add(a, v(u(l1))+v(k[33]))))
	if D != g {
		goto e
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 17711089, 1))))
	if E&1 != 0 {
		goto e
	}
h:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	G = Fn44993(m, F, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto i
	}
	J = *I(p.Add(a, k[34]))
	Fn44975(m, J, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	d = 1
d:
	m.G0 = c + 3456
	return d
c:
	d = 0
	goto d
k:
	aq = 11010312
	x = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ar)), 0, 4))) = as
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if y == 0 {
		goto l
	}
	Fn9058(m, y)
	a = m.M
l:
	*I(p.Add(a, u(b))) = 11011844
	z = *I(p.Add(a, v(u(b))+4))
	if z == 0 {
		goto m
	}
	at = i(*B(p.Add(a, v(u(b))+8)))
	if at != 1 {
		goto n
	}
	Fn9058(m, z)
	a = m.M
n:
	*I(p.Add(a, v(u(b))+4)) = 0
m:
	if Z != 0 {
		d = n
		goto d
	}
	goto c
o:
	am = 11010312
	s = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = s
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+an)), 0, 4))) = ao
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if t == 0 {
		goto p
	}
	Fn9058(m, t)
	a = m.M
p:
	*I(p.Add(a, u(b))) = 11011844
	w = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto q
	}
	ap = i(*B(p.Add(a, v(u(b))+8)))
	if ap != 1 {
		goto r
	}
	Fn9058(m, w)
	a = m.M
r:
	*I(p.Add(a, v(u(b))+4)) = 0
q:
	goto j
b:
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	Fn28456(m, l1, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn44974(m, aj, l1, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto c
g:
	if e == -2 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6925, 1))))
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l1))+1792))
	if ah != 1 {
		goto c
	}
	if e == 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l1))+v(k[35])))
	if ai&2 == 0 {
		goto c
	}
	goto b
e:
	P = Fn43618(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		d = g
		goto d
	}
	R = *I(p.Add(a, v(u(l1))+v(k[36])))
	S = *I(p.Add(a, v(u(l1))+v(k[37])))
	if S < 0 {
		goto s
	}
	h = l1 + 4604
t:
	l = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18376480, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h+U*36)), 0, 4)))
	f = 1
	b = Fn44047(m, c+8, l1, 10996804, 5, f, l, f, l, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn43607(m, V+280, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	if X != 0 {
		goto o
	}
	n = 1
	Z = Fn43619(m, 18376512, l1, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto f
	}
	goto k
i:
	L = *I(p.Add(a, v(u(l1))+v(k[38])))
	if L != 64 {
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+1184))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 14180, 4)))
	if O == 0 {
		goto b
	}
	goto c
a:
	return 0
f:
	ab = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ac = 11010312
	o = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = o
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o+-12)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+ad)), 0, 4))) = ae
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if q == 0 {
		goto u
	}
	Fn9058(m, q)
	a = m.M
u:
	*I(p.Add(a, u(b))) = 11011844
	r = *I(p.Add(a, v(u(b))+4))
	if r == 0 {
		goto v
	}
	af = i(*B(p.Add(a, v(u(b))+8)))
	if af != 1 {
		goto w
	}
	Fn9058(m, r)
	a = m.M
w:
	*I(p.Add(a, v(u(b))+4)) = 0
v:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
s:
	h = R
	goto t
}
func Fn43675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, G, H, K, t, L, w, x, N, O, P, b, Q, R i
	var e, y, S, f, z, T, g, A, d, C, h, D, l, U, n, o i
	var V, q, r, W, X, Y, Z, aa, ab, ac, s i
	var ad j
	_, _, _, _ = F, W, Z, ab
	E = m.G0
	c = E - 16
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	F = Fn43682(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2496, 4)))
	if H != 0 {
		s = 0
		goto b
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	t = Fn52214(m, l0+2656, 335548416, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t < 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	w = 1
g:
	if K&1 != 0 {
		goto h
	}
	x = 52
i:
	N = *I(p.Add(a, v(u(l0))+2608))
	O = Fn52077(m, l0+2472, t, 4096, w, 0, 0, x, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		s = 0
		goto b
	}
e:
	b = Fn9626(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	y = Fn64572(m, R, 65536, e, e)
	a = m.M
	if y == e {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 1
j:
	S = *I(p.Add(a, u(b)))
	f = 0
	z = Fn64572(m, S, 2, f, f)
	a = m.M
	if z == f {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 10846
k:
	T = *I(p.Add(a, u(b)))
	g = 0
	A = Fn64572(m, T, 128, g, g)
	a = m.M
	if A == g {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 6265
l:
	d = 26
m:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[39]))), 0, 1))))
	if C == 47 {
		goto c
	}
	if C == 92 {
		goto c
	}
	h = -1
	D = d + h
	if D != h {
		d = D
		goto m
	}
	l = h
n:
	U = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, U, 64, n, n)
	a = m.M
	if o == n {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = 25 - l
	*I(p.Add(a, u(o))) = l + 513228
o:
	V = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, V, 256, q, q)
	a = m.M
	if r == q {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 21
	*I(p.Add(a, u(r))) = 408330
p:
	W = Fn9627(m, b, 10846, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto q
	}
	ab = Fn9629(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 1
b:
	m.G0 = c + 16
	return s
a:
	return 0
f:
	w = 2
	goto g
h:
	x = 116
	goto i
c:
	l = d
	goto n
q:
	Y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn9629(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
}
func Fn44981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, d, s, t, w, x, h, y, z, k, c, A, l, C i
	var D, E, F, G, n, H, K, L, N, O, P, Q, R, T, V, W i
	var X, Y, Z, aa, e, ab, f, o, ac, g i
	var ad, ae, af, ag, ah j
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 308, 4)))
	s = *I(p.Add(a, v(u(l1))+1792))
	if s != 0 {
		g = d
		goto c
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if t < 2 {
		g = d
		goto c
	}
	w = *I(p.Add(a, v(u(l1))+1792))
	if w|d != 0 {
		e = d
		goto a
	}
	x = i(*B(p.Add(a, v(u(l1))+1816)))
	if x&255 == 0 {
		e = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<2+-4)), 0, 4)))
	c = Fn65736(m, b+4, l1+1816)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = ae
	l = b + 32
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if C < 0 {
		goto e
	}
	af = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = af
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = D
f:
	n = Fn44950(m, h, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < V {
		goto h
	}
	W = *I(p.Add(a, v(u(b))+32))
	X = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, W, X&2147483647)
	a = m.M
h:
	Y = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < Y {
		e = n
		goto a
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
	e = n
a:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 500, 4)))
	if e != 0 {
		goto i
	}
	f = ab
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	o = b + 4
	Fn43994(m, b+16, l2, o, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	g = f
c:
	m.G0 = b + 48
	return g
b:
	return 0
d:
	P = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Q {
		goto k
	}
	R = *I(p.Add(a, u(c)))
	T = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto b
e:
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, l, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	goto f
g:
	K = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < L {
		goto l
	}
	N = *I(p.Add(a, v(u(b))+32))
	O = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, N, O&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto d
i:
	f = e
	goto j
}
func Fn45663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, k, l, q, r, s, t, w, x, y, z, A, C, D, E i
	var f, n, F, G, g, H, K, h, L, N, O, d i
	var P, e, Q j
	_, _ = w, A
	o = m.G0
	c = o - 64
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	k = 0
g:
	d = k
b:
	m.G0 = c + 64
	return d
e:
	l = Fn9478(m, l1)
	a = m.M
	if l != 0 {
		goto h
	}
	d = 1
	goto b
f:
	k = 5
	goto g
h:
	if !(u(l) <= 32) {
		d = 2
		goto b
	}
	if l2 == 0 {
		goto c
	}
	q = Fn9478(m, l2)
	a = m.M
	if u(q) <= 255 {
		goto i
	}
	d = 3
	goto b
c:
	N = Fn45678(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto b
i:
	r = base.AtomicLoad32_8u(m, i(0), i(18383980))
	if r&1 != 0 {
		goto d
	}
	s = Fn8947(m, 18383980)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	w = Fn18684(m, 18383940, 1499079, 512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto j
	}
	A = Fn9255(m, 18980, 0, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn8949(m, 18383980)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	E = Fn9478(m, l2)
	a = m.M
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(f)
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = f
	*B(p.Add(a, v(u(c))+56)) = b(f)
	*J(p.Add(a, v(u(c))+8)) = e
	n = Fn18096(m, 18383940, l2, l2+E, c+8, 4160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto k
	}
	K = i(*B(p.Add(a, v(u(c))+52)))
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		goto l
	}
	*I(p.Add(a, v(u(c))+12)) = h
	L = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, h, L-h)
	a = m.M
l:
	if n != n&K {
		goto c
	}
	d = 4
	goto b
a:
	return 0
j:
	y = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn8950(m, 18383980)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
k:
	G = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if g == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn9018(m, g, H-g)
	a = m.M
m:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn45710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, h, d, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, F, G, H, K, L, N, O, P, Q, R, f i
	var S, T, V, W, X, Y, Z, c i
	var aa, ab, ac, ad j
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, v(u(b))+12)) = e
	*I(p.Add(a, v(u(b))+8)) = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16040, 4)))
	*I(p.Add(a, v(u(b))+4)) = e
	d = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		c = d
		goto a
	}
	r = Fn45569(m, l1, b+4, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		c = d
		goto a
	}
	t = Fn45567(m, l1, l0+5284, 512, 9359917)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		c = d
		goto a
	}
	x = Fn45568(m, l1, b+28, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = d
		goto a
	}
	z = Fn45567(m, l1, l0+6368, 512, 9359917)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		c = d
		goto a
	}
	B = Fn45568(m, l1, b+24, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		c = d
		goto a
	}
	D = Fn45567(m, l1, l0+15000, 512, 9359917)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		c = d
		goto a
	}
	F = Fn45568(m, l1, b+20, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		c = d
		goto a
	}
	H = Fn45567(m, l1, l0+15520, 512, 9359917)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		c = d
		goto a
	}
	L = Fn45568(m, l1, b+16, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		c = d
		goto a
	}
	O = Fn45568(m, l1, b+12, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		c = d
		goto a
	}
	Q = Fn45568(m, l1, b+8, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, v(u(b))+8))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16044, 4)))
	if u(i(u(S+7)>>3)) < u(f) {
		c = d
		goto a
	}
	T = Fn45711(m, l1, h, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if T != 0 {
		c = d
		goto a
	}
	W = Fn45567(m, l1, l0+1516, 193, 9359917)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		c = d
		goto a
	}
	Y = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(l0))+1512)) = Y
	aa = j(*U(p.Add(a, v(u(b))+28)))
	*J(p.Add(a, v(u(l0))+v(k[40]))) = aa
	ab = j(*U(p.Add(a, v(u(b))+24)))
	*J(p.Add(a, v(u(l0))+v(k[41]))) = ab
	ac = j(*U(p.Add(a, v(u(b))+20)))
	*J(p.Add(a, v(u(l0))+v(k[42]))) = ac
	ad = j(*U(p.Add(a, v(u(b))+16)))
	*J(p.Add(a, v(u(l0))+v(k[43]))) = ad
	Z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16072, 4))) = Z
	c = 0
a:
	m.G0 = b + 32
	return c
b:
	return 0
}
func Fn46974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, q, d, h, f, r, s, k, t, g, w, x, e, y i
	var z, A, l, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R j
	_, _, _ = o, E, L
	n = m.G0
	c = n - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+68)) = 11027416
	*I(p.Add(a, v(u(c))+72)) = 1
	o = Fn12400(m, c+76, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = 16044116
	*I(p.Add(a, v(u(c))+20)) = l0
	base.MemoryFill(m, c+24, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	f = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(d))+1764)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+64)) = s
	*I(p.Add(a, v(u(l0))+184)) = c + 20
	*I(p.Add(a, v(u(c))+16)) = f
	*B(p.Add(a, v(u(c))+15)) = b(f)
	*B(p.Add(a, v(u(c))+14)) = b(f)
	k = Fn46968(m, l0, c+68, c+16, c+15, c+14)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+16))
	if g != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
c:
	*I(p.Add(a, v(u(d))+1764)) = h
	L = Fn46843(m, c+20)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+68)) = 11027416
	O = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < O {
		goto f
	}
	P = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, P)
	a = m.M
f:
	m.G0 = c + 96
	return k
a:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 11027416
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 87, 1))))
	if -1 < H {
		goto g
	}
	K = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, K)
	a = m.M
g:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
e:
	return 0
b:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = h
	E = Fn46843(m, c+20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	e = m.T0[x].(func(*base.Module, i) i)(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto h
	}
	l = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l
	Fn46851(m, l0, c+92)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto c
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+-48)), 0, 4)))
	l = e + A
	goto i
}
func Fn48910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, N, g, O, r, c, s, P, Q, R, T, t, h, w, U, V i
	var x, e, k, n, W, d, y, o, X, z, Y, A, C, Z, f, aa i
	var ab, D, l, ac, E, ad, F, G, H, J, ae, af, ag, ah, ai, aj i
	var K, ak, L, al j
	_, _ = ag, ai
	q = 0
	N = m.G0
	g = N - 16
	m.G0 = g
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if r < q {
		goto b
	}
	c = r
c:
	if c != 0 {
		goto d
	}
	s = 1
e:
	P = Fn46681(m, l0, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		h = q
		goto f
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	T = *I(p.Add(a, v(u(l0))+4))
	if T < 0 {
		goto g
	}
	t = l0 + 8
h:
	h = t
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = h
	if c == 0 {
		J = h
		goto i
	}
	w = 0
	U = *I(p.Add(a, u(l2)))
	V = i(*S(p.Add(a, v(u(l2))+11)))
	if V < w {
		goto j
	}
	x = l2
k:
	e = 0
	k = h
	n = w
l:
	if n != 76 {
		d = k
		y = n
		goto m
	}
	W = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(W)
	d = k + 1
	y = 0
m:
	o = x + e
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	z = X << 8
	if u(c) <= u(e+1) {
		A = z
		goto n
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+1)), 0, 1))))
	A = z | Y
n:
	C = A << 8
	if u(c) <= u(e+2) {
		f = C
		goto o
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+2)), 0, 1))))
	f = C | Z
o:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>18))), 11062144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aa)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>12)&63)), 11062144, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(ab)
	D = 61
	l = e + 3
	if u(c+1) < u(l) {
		E = D
		goto p
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>6)&63)), 11062144, 1))))
	E = ac
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(E)
	if u(c) < u(l) {
		F = D
		goto q
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f&63)), 11062144, 1))))
	F = ad
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(F)
	G = 4
	H = d + G
	if u(l) < u(c) {
		e = l
		k = H
		n = y + G
		goto l
	}
	J = H
i:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(ae)
	Fn46690(m, l1, 5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn46691(m, l1, l3, base.I64_extend_i32_u(l4))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn48912(m, l1, g+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = g + 16
	return
d:
	K = 2
	ak = base.I64_div_u_s(base.I64_extend_i32_s(c)+K, j(3))
	L = ak << (uint(K) % 64)
	al = base.I64_div_u_s(L+-1, j(76))
	s = base.I32_wrap_i64(al+L) + 1
	goto e
b:
	c = O
	goto c
a:
	return
g:
	t = R
	goto h
j:
	x = U
	goto k
}
func Fn51184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aq, c, e, d, ar, W, j, as, X, k, Y, at, au, Z, av, f i
	var aw, aa, ab, ax, l, ay, g, h, n, o, az, ac, aA, q, aB, aC i
	var aD, aE, aF, r, s, ad, aG, ae, t, aH, aI, aJ, w, af, aK, aL i
	var x, y, ag, aM, ah, z, aN, aO, aP, A, aQ, aR, C, D, ai, aS i
	var aj, E, aT, aU, aV, F, aW, aX, G, H, ak, aY, al, J, aZ, a0 i
	var a1, K, a2, a3, L, N, am, a4, an, O, a5, a6, a7, P, a8, a9 i
	var Q, R, ao, ba, ap, T, bb, bc, bd, U, be, bf, bg, bh, bi, V i
	_ = aw
	aq = m.G0
	c = aq - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = ar
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	W = c + 12
	*I(p.Add(a, v(u(c))+16)) = W
k:
	j = 11089750
	as = Fn51155(m, l4, W, l2, j, j, j)
	a = m.M
	if as != 0 {
		goto k
	}
	X = 12
	k = d + X
	Y = c + X
	at = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if au < 0 {
		goto l
	}
	Z = k
m:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	aw = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	aa = d
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	ax = *I(p.Add(a, v(u(d))+4))
	if f < 0 {
		goto p
	}
	l = f
q:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = l
	h = ab
	n = Z
	o = aa
r:
	if g == 0 {
		goto s
	}
	if h == ay {
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if az == ac {
		goto t
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aA != ac {
		goto c
	}
t:
	q = 1
	g = g + -1
	h = h + q
	n = n + q
	o = o + q
	goto r
d:
	m.G0 = c + 32
	return V
a:
	V = 0
	goto d
u:
	if base.B2i32(g == 0) == 0 {
		goto a
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aB)
	aC = Fn51185(m, c+16, d+28)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto a
	}
	aE = Fn51186(m, c+16, d+32, e+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE != 0 {
		goto a
	}
	r = c + 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	Fn51151(m, s, ad, aG)
	a = m.M
	ae = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if t == aH {
		w = ae
		goto e
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aI != aJ {
		w = ae
		goto e
	}
	*I(p.Add(a, u(s))) = t + 1
	w = 0
e:
	if w != 0 {
		goto a
	}
	af = 16
	aK = Fn51186(m, c+af, d+40, e+af)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 0 {
		goto a
	}
	x = c + 16
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	Fn51151(m, y, ag, aM)
	a = m.M
	ah = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if z == aN {
		A = ah
		goto f
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+44)), 0, 1))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if aO != aP {
		A = ah
		goto f
	}
	*I(p.Add(a, u(y))) = z + 1
	A = 0
f:
	if A != 0 {
		goto a
	}
	aQ = Fn51186(m, c+16, d+48, e+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		goto a
	}
	C = c + 16
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	Fn51151(m, D, ai, aS)
	a = m.M
	aj = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if E == aT {
		F = aj
		goto g
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+52)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aU != aV {
		F = aj
		goto g
	}
	*I(p.Add(a, u(D))) = E + 1
	F = 0
g:
	if F != 0 {
		goto a
	}
	aW = Fn51186(m, c+16, d+56, e+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto a
	}
	G = c + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	Fn51151(m, H, ak, aY)
	a = m.M
	al = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if J == aZ {
		K = al
		goto h
	}
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+60)), 0, 1))))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if a0 != a1 {
		K = al
		goto h
	}
	*I(p.Add(a, u(H))) = J + 1
	K = 0
h:
	if K != 0 {
		goto a
	}
	a2 = Fn51186(m, c+16, d+64, e+40)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto a
	}
	L = c + 16
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	Fn51151(m, N, am, a4)
	a = m.M
	an = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if O == a5 {
		P = an
		goto i
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+68)), 0, 1))))
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if a6 != a7 {
		P = an
		goto i
	}
	*I(p.Add(a, u(N))) = O + 1
	P = 0
i:
	if P != 0 {
		goto a
	}
	a8 = Fn51186(m, c+16, d+72, e+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 != 0 {
		goto a
	}
	Q = c + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	Fn51151(m, R, ao, ba)
	a = m.M
	ap = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if T == bb {
		U = ap
		goto j
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+76)), 0, 1))))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bc != bd {
		U = ap
		goto j
	}
	*I(p.Add(a, u(R))) = T + 1
	U = 0
j:
	if U != 0 {
		goto a
	}
	be = Fn51186(m, c+16, d+80, e+56)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be != 0 {
		goto a
	}
	bg = Fn51185(m, c+16, d+84)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		V = 0
		goto d
	}
	bi = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = bi
	V = 1
	goto d
l:
	Z = at
	goto m
n:
	aa = av
	goto o
p:
	l = ax
	goto q
c:
	goto u
s:
	*I(p.Add(a, u(Y))) = ab + l
	goto c
b:
	return 0
}
func Fn51240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, A, h, e, B, k, f, C, l, n, E, F, G, H, K i
	var L, o, q, N, O, P, Q, R, T, U, V, W, r, g, X, s i
	var Y, Z, aa, ab, ac, ad, t, w, ae, x, y, af, z, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ j
	var aK d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, N, Q, R, Y, ag, aj, ak, am, an, ap, aq, as, at, au
	c = m.G0
	b = Fn29655(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	h = 16
	e = Fn29655(m, b+h, l1+h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 32
	f = Fn29655(m, b+k, l1+k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = az
	l = 56
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = aA
	n = 64
	E = Fn51225(m, b+n, l1+n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	o = 96
	base.MemoryCopy(m, b+o, l1+o, i(64))
	q = 160
	N = Fn51225(m, b+q, l1+q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	r = 192
	g = Fn29655(m, b+r, l1+r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8))) = aK
	s = 216
	Y = Fn51225(m, b+s, l1+s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto i
	}
	t = 248
	w = Fn51243(m, b+t, l1+t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	x = 304
	y = Fn51244(m, b+x, l1+x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	z = 340
	ag = Fn51225(m, b+z, l1+z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto j
	}
	return b
a:
	av = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aw {
		goto k
	}
	ax = *I(p.Add(a, u(b)))
	ay = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ax, ay&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
f:
	return 0
b:
	T = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < U {
		goto l
	}
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto a
g:
	G = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < H {
		goto m
	}
	K = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto b
h:
	P = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = Fn50969(m, f+32)
	a = m.M
	R = Fn7946(m, f)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
c:
	ar = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = Fn50969(m, e+144)
	a = m.M
	at = Fn50976(m, e+16)
	a = m.M
	au = Fn7946(m, e)
	a = m.M
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
i:
	aa = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < ab {
		goto n
	}
	ac = *I(p.Add(a, u(g)))
	ad = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto c
d:
	ao = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn50969(m, g+24)
	a = m.M
	aq = Fn7946(m, g)
	a = m.M
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto c
e:
	al = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn50969(m, w+24)
	a = m.M
	an = Fn7946(m, w)
	a = m.M
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto d
j:
	ai = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = Fn7946(m, y+20)
	a = m.M
	ak = Fn7946(m, y+4)
	a = m.M
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto e
}
func Fn52419(m *base.Module) {
	a := m.M
	var L, b, N, O, w, P, Q, R, S, c, x, y, T, U, V, W i
	var X, z, A, Y, e, B, Z, r, l, f, g, aa, C, ab, s, D i
	var h, ac, E, ad, F, d, n, G, ae, af, t, H, ag, o, ah, ai i
	var aj, ak, al, am, an, ao, K, q, ap, aq, ar, as, at, au, av, aw i
	var ax, ay i
	var az, aA j
	_, _, _ = al, as, ax
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	w = m.T0[O].(func(*base.Module, i, i, i) i)(m, 18402752, 509387, 343)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18402796, 4)))
	if R == Q {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18402800, 4)))
	c = S
c:
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn52420(m, b+4, x, y, (y-x)>>2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = Fn52421(m, b+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto j
	}
	if U == 0 {
		goto k
	}
	W = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+8)) = W
	X = 18402800
	z = c + 4
	A = 0
	Y = m.G0
	e = Y - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, 18402800, 0, 4)))
	if B == A {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	r = *I(p.Add(a, u(z)))
	l = Z - r
	f = X
	g = B
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	C = *I(p.Add(a, v(u(g))+4))
	if aa-C != l {
		goto f
	}
	ab = Fn9463(m, C, r, l)
	a = m.M
	if ab != 0 {
		goto f
	}
	s = 0
	D = *I(p.Add(a, u(g)))
	if D == s {
		d = s
		goto g
	}
	h = D
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	E = *I(p.Add(a, v(u(h))+4))
	if ac-E != l {
		goto h
	}
	ad = Fn9463(m, E, r, l)
	a = m.M
	if ad != 0 {
		goto h
	}
	F = *I(p.Add(a, u(h)))
	if F != 0 {
		h = F
		goto m
	}
	d = s
g:
	if f == d {
		goto i
	}
	n = f
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if G != d {
		n = G
		goto n
	}
	if f == n {
		goto i
	}
	ae = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, u(n))) = ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, v(u(e))+12)) = af
	*I(p.Add(a, u(f))) = d
i:
	if d == 0 {
		goto e
	}
	t = d
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if H != 0 {
		f = t
		g = H
		goto l
	}
e:
	Fn52434(m, e+12)
	a = m.M
	m.G0 = e + 16
k:
	ao = 0
	K = *I(p.Add(a, k[44]))
	q = *I(p.Add(a, v(u(b))+4))
	if q == ao {
		c = K
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = q
	ap = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, q, ap-q)
	a = m.M
	c = K
	goto c
a:
	return
b:
	if w != 0 {
		goto p
	}
	aq = *I(p.Add(a, k[45]))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 44, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto q
	}
p:
	av = *I(p.Add(a, k[45]))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	ax = m.T0[aw].(func(*base.Module, i, i, i) i)(m, 18402752, 509387, 375)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	ai = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if w != 0 {
		goto r
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 44, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, 18402752, 512737, 71)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
j:
	ag = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if o == 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = o
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, o, ah-o)
	a = m.M
t:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto d
f:
	t = g
	goto o
h:
	d = h
	goto g
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, W, q, X, Y, Z, r, z, A, g, C, aa, D, d i
	var E, ab, ac, F, h, e, ad, s, G, H, t, J, w, c, x, f i
	var K, L, N, O, l, n, P, Q, ae, R, y, af, ag, ah, ai, aj i
	var ak, al, am, an, ao, ap, aq, S, ar, as, at, au, av, T, o i
	var aw, ax j
	_, _, _ = aj, an, at
	U = m.G0
	b = U - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	q = m.T0[W].(func(*base.Module, i, i, i) i)(m, 18402880, 503009, 252)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l0 == 0 {
		goto i
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if Y != 0 {
		goto j
	}
i:
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 18402916, 4)))
	h = Z
k:
	if h == 18402920 {
		goto e
	}
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto f
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if ad == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	G = Fn9478(m, s)
	a = m.M
	H = Fn9478(m, e)
	a = m.M
	if u(H) < u(G) {
		goto l
	}
	t = G
m:
	if t != 0 {
		goto n
	}
	R = 0
o:
	if R != 0 {
		goto e
	}
f:
	y = Fn9012(m, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	if q != 0 {
		goto q
	}
	T = 18402880
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = T
	*I(p.Add(a, u(y))) = h
	*I(p.Add(a, u(l1))) = y
	o = 0
b:
	m.G0 = b + 16
	return o
e:
	S = 1
	if q != 0 {
		o = S
		goto b
	}
	ar = *I(p.Add(a, k[45]))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 44, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto s
	}
	o = S
	goto b
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	am = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	if am == 0 {
		goto t
	}
	m.ExcPending = 1
	goto c
p:
	ag = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if q != 0 {
		goto u
	}
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 44, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i, i) i)(m, 18402880, 512737, 71)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto v
	}
u:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
j:
	r = 18402920
	z = *I(p.Add(a, base.MemoryEA(m, 18402916, 4, 4)))
	if z == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	g = z
	C = r
w:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	D = Fn9471(m, aa, A)
	a = m.M
	if D < 0 {
		goto x
	}
	d = g
y:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(D)>>29)&4)), 0, 4)))
	if E != 0 {
		g = E
		C = d
		goto w
	}
	if d == r {
		goto h
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ac = Fn9471(m, A, ab)
	a = m.M
	if -1 < ac {
		F = d
		goto z
	}
h:
	F = r
z:
	h = F
	goto k
x:
	d = C
	goto y
l:
	t = H
	goto m
n:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if J != 0 {
		goto A
	}
	P = e
	Q = 0
B:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	R = Q - ae
	goto o
A:
	w = s + 1
	c = e
	x = t + -1
	f = J
C:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&255 != K {
		l = c
		n = f
		goto d
	}
	if K == 0 {
		l = c
		n = f
		goto d
	}
	if x == 0 {
		l = c
		n = f
		goto d
	}
	L = 1
	N = c + L
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if O != 0 {
		w = w + L
		c = N
		x = x + -1
		f = O
		goto C
	}
	l = N
	n = 0
d:
	P = l
	Q = n & 255
	goto B
v:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = b
	an = Fn9042(m, i(ax))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	o = 1
	goto b
g:
	return 0
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = 0
	goto r
}
func Fn52597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, e, A, C, l, n, D, o, q, f, E, g, r, d, s, h i
	var k, c, F, G, H, K, L, N, O, P, Q, R, t, T, w, U i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, x i
	var y, ag, ah, ai, aj j
	_, _, _, _ = G, L, ac, ae
	z = m.G0
	e = z - 176
	m.G0 = e
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if A != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	n = C + l
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	o = D - l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 0
	E = m.G0
	g = E - 16
	if o == f {
		h = f
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	d = base.I32_ctz(r ^ -1)
	if u(o) <= u(d) {
		h = f
		goto b
	}
	s = d + 1
	y = base.I64_extend_i32_u(i(u(r) >> (uint(s) % 32)))
	if d != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = y
	k = 1
e:
	if k != 0 {
		goto f
	}
	c = Fn43633(m, e, 273571, 244891, 39, 304227)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	G = Fn8150(m, l0+8, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	P = i(*S(p.Add(a, v(u(l0))+167)))
	if -1 < P {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+156))
	R = *I(p.Add(a, v(u(l0))+164))
	Fn9018(m, Q, R&2147483647)
	a = m.M
h:
	ai = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = ai
	t = 0
	*B(p.Add(a, v(u(c))+148)) = b(t)
	T = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+168)) = T
	aj = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+176)) = aj
	w = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = w
	x = 164
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = U
	*B(p.Add(a, v(u(c))+159)) = b(t)
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 1))) = b(V)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w+-12)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 4))) = X
	*I(p.Add(a, v(u(c))+12)) = 9686584
	Y = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = Y
	Z = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < Z {
		goto i
	}
	aa = *I(p.Add(a, v(u(c))+44))
	ab = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ac = Fn8423(m, c+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn8075(m, c+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	m.G0 = e + 176
	return l0
f:
	O = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+188)) = O + k
	goto c
b:
	k = h
	goto e
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, g+8, n+1, d)
j:
	ag = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = ag<<(uint(base.I64_extend_i32_u(i(u(d+8)>>4)-d+7))%64) | y
	h = s
	goto b
a:
	return 0
g:
	K = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	L = Fn43635(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
}
func Fn52617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, C, D, l, n, E, o, q, g, F, h, r, d, s, t i
	var f, k, c, G, H, K, L, N, O, P, Q, R, T, w, U, x i
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, y i
	var ah, z, ai, aj, ak, al j
	_, _, _, _ = H, N, ad, af
	A = m.G0
	e = A - 176
	m.G0 = e
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	n = D + l
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	o = E - l
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = 0
	F = m.G0
	h = F - 16
	if o == g {
		f = g
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	d = base.I32_ctz(r ^ -1)
	if u(o) <= u(d) {
		f = g
		goto b
	}
	s = d + 1
	t = i(u(r) >> (uint(s) % 32))
	if d != 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(t)
	k = 1
e:
	if k != 0 {
		goto f
	}
	c = Fn43633(m, e, 273571, 244891, 39, 304227)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	H = Fn8150(m, l0+8, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, v(u(l0))+167)))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, v(u(l0))+156))
	T = *I(p.Add(a, v(u(l0))+164))
	Fn9018(m, R, T&2147483647)
	a = m.M
h:
	ak = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = ak
	w = 0
	*B(p.Add(a, v(u(c))+148)) = b(w)
	U = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+168)) = U
	al = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+176)) = al
	x = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = x
	y = 164
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 4))) = V
	*B(p.Add(a, v(u(c))+159)) = b(w)
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 1))) = b(W)
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x+-12)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 4))) = Y
	*I(p.Add(a, v(u(c))+12)) = 9686584
	Z = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = Z
	aa = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < aa {
		goto i
	}
	ab = *I(p.Add(a, v(u(c))+44))
	ac = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ad = Fn8423(m, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn8075(m, c+64)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	m.G0 = e + 176
	return l0
f:
	P = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+188)) = P + k
	goto c
b:
	k = f
	goto e
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	if d == 0 {
		goto j
	}
	base.MemoryCopy(m, h+8, n+1, d)
j:
	ah = *J(p.Add(a, v(u(h))+8))
	z = ah << (uint(base.I64_extend_i32_u(i(u(d+8)>>4)-d+7)) % 64)
	if 255 < v(z) {
		f = 0
		goto b
	}
	ai = z | base.I64_extend_i32_u(t)
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ai)
	f = s
	goto b
a:
	return 0
g:
	L = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	N = Fn43635(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
}
func Fn52842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _ = V, ae, af, am
	F = m.G0
	b = F - 8240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 12884917032
	d = 15144
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if q == o {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto b
	}
	K = Fn11504(m, r, d)
	a = m.M
	h = K
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ar
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+48, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 32
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+32))
	aq = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
l:
	m.G0 = b + 8240
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[46]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[47]))), 0, 4)))
	if d < g {
		goto n
	}
	if d < s+g {
		goto o
	}
n:
	t = e + 4
	if t != 0 {
		f = s + f
		e = t
		goto m
	}
	h = 0
	goto c
o:
	w = 0
	x = f + d - g
	if x < w {
		y = w
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[48]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 48
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+32, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+36))
		ac = *I(p.Add(a, v(u(b))+32))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+32))
	aa = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+32))
	ak = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto d
g:
	D = C
	goto h
i:
	E = A
	goto j
}
func Fn52843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, b, n, G, d, o, q, r, H, K, f, e, s, g, t, w i
	var x, L, y, h, N, O, P, Q, R, T, l, z, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, A, C, ae, D, E, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _ = V, ae, af, am
	F = m.G0
	b = F - 8240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	n = Fn15420(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = 12884915403
	d = 13515
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if q == o {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if H == 0 {
		goto b
	}
	K = Fn11504(m, r, d)
	a = m.M
	h = K
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ar
	*I(p.Add(a, u(b))) = N
	R = Fn9423(m, b+48, 8192, h, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	if u(R+-1) <= 8190 {
		goto e
	}
	l = 0
	c = l
	A = l
	C = l
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	D = b + 32
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	E = c & 255
j:
	af = Fn9639(m, n, D, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ao {
		goto l
	}
	ap = *I(p.Add(a, v(u(b))+32))
	aq = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
l:
	m.G0 = b + 8240
	return l0
a:
	return 0
b:
	f = o
	e = -40
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[46]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[47]))), 0, 4)))
	if d < g {
		goto n
	}
	if d < s+g {
		goto o
	}
n:
	t = e + 4
	if t != 0 {
		f = s + f
		e = t
		goto m
	}
	h = 0
	goto c
o:
	w = 0
	x = f + d - g
	if x < w {
		y = w
		goto p
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x*24+i(k[48]))), 0, 4)))
	y = L
p:
	h = y
	goto c
d:
	al = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
e:
	z = b + 48
	U = Fn9478(m, z)
	a = m.M
	V = Fn7953(m, b+32, z, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+36))
		ac = *I(p.Add(a, v(u(b))+32))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		c = ad
		A = ab
		C = ac
		goto f
	}
	X = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < Y {
		goto q
	}
	Z = *I(p.Add(a, v(u(b))+32))
	aa = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto d
k:
	ah = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ai {
		goto r
	}
	aj = *I(p.Add(a, v(u(b))+32))
	ak = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto d
g:
	D = C
	goto h
i:
	E = A
	goto j
}
func Fn52890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, g, h, j, d, k, l, n, o, e, q, f, b, r i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 1024
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	switch l3 + -1 {
	case 0, 1, 2, 3, 4, 5, 8, 9, 20:
		goto d
	case 6:
		goto e
	case 7, 13:
		goto f
	case 10, 11, 12, 14:
		b = 6
		goto a
	case 15, 27:
		goto g
	case 16:
		goto h
	case 17, 18, 19:
		goto i
	case 21, 22:
		goto j
	case 23, 24, 25, 26:
		goto k
	case 28:
		goto l
	case 29:
		goto m
	case 30:
		goto n
	default:
	}
	Fn58989(m, 0, 518332, 8393)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 3
p:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 15060140, 4)))
	*I(p.Add(a, u(l2))) = r
	goto c
b:
	return 6
a:
	return b
q:
	*I(p.Add(a, u(l1))) = 0
	if l4 == 15078284 {
		goto r
	}
	f = 12
s:
	b = f
	goto a
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l2))) = o
	if l4 == 15060140 {
		b = 0
		goto a
	}
	e = 0
	*I(p.Add(a, u(l1))) = e
	return e
n:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 16044356, 4)))
	*I(p.Add(a, u(l2))) = n
	return 5
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l2))) = l
	if l4 == 15060140 {
		b = 5
		goto a
	}
	*I(p.Add(a, u(l1))) = 0
	return 5
m:
	return 14
i:
	k = *I(p.Add(a, base.MemoryEA(m, 0, 15060140, 4)))
	*I(p.Add(a, u(l2))) = k
	goto c
f:
	*I(p.Add(a, u(l0))) = 512
	goto b
d:
	if l5 == 0 {
		goto t
	}
	*I(p.Add(a, u(l0))) = 512
t:
	switch l3 + -1 {
	case 0:
		b = 11
		goto a
	case 1, 2, 3:
		goto b
	case 4:
		goto u
	case 5:
		goto v
	default:
	}
	if l3 == 21 {
		goto p
	}
	goto b
l:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l2))) = j
	if l4 == 15060140 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 0
	if l4 == 15078284 {
		goto w
	}
	d = 13
x:
	return d
h:
	*I(p.Add(a, u(l0))) = 512
	h = *I(p.Add(a, base.MemoryEA(m, 0, 15060140, 4)))
	*I(p.Add(a, u(l2))) = h
	goto c
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l2))) = g
	if l4 != 15060140 {
		goto q
	}
	return 4
j:
	*I(p.Add(a, u(l0))) = 512
	if l4 == 15060140 {
		goto b
	}
	*I(p.Add(a, u(l1))) = 0
	goto b
w:
	d = 2
	goto x
v:
	return 10
u:
	return 9
o:
	return 0
r:
	f = 1
	goto s
}
func Fn53148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, z, A, C, D, d, E, F, G, H, K, L, N, n i
	var O, P, o, Q, R, T, q, U, V, c, r, g, W, X, s, h i
	var t, Y, w, Z, aa, ab, ac, l, ad, f, ae i
	var af, e, ag, ah j
	_ = ab
	x = m.G0
	b = x - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = -1
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if y != 0 {
		f = 187
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = Fn11138(m, b+32, 459957)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = Fn46405(m, C, d, b+44)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	N = *I(p.Add(a, v(u(b))+44))
	n = -1
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if n < O {
		goto g
	}
	P = *I(p.Add(a, u(d)))
	Fn9058(m, P)
	a = m.M
g:
	o = 197
	if F|base.B2i32(N == n) != 0 {
		f = o
		goto b
	}
	Q = 0
	R = *I(p.Add(a, k[49]))
	T = *I(p.Add(a, v(u(b))+44))
	q = Fn53429(m, R, T, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if q == 0 {
		f = o
		goto b
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if V == 0 {
		goto h
	}
	e = *J(p.Add(a, v(u(l0))+56))
	if e == 0 {
		goto d
	}
	c = *I(p.Add(a, k[50]))
	if u(c) < 32769 {
		goto i
	}
	r = 4194304
j:
	if u(c) < 16385 {
		goto k
	}
	g = r
l:
	W = base.I32_rem_u_s(g, c)
	X = base.I32_div_u_s(g-W, c&131071)
	s = X << 2
	h = s * c
	if 4294967296 < v(e) {
		goto m
	}
	if v(base.I64_extend_i32_u(h)) <= v(e) {
		goto n
	}
m:
	*J(p.Add(a, v(u(b))+8)) = 4096
	*I(p.Add(a, u(b))) = i(u(h) >> 20)
	t = 4025
	Fn52178(m, t, 0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	l = t
e:
	Fn53430(m, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = l
b:
	m.G0 = b + 48
	return f
h:
	Fn10997(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < K {
		goto o
	}
	L = *I(p.Add(a, u(d)))
	Fn9058(m, L)
	a = m.M
o:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
a:
	return 0
c:
	goto a
d:
	aa = *I(p.Add(a, v(u(b))+44))
	ab = Fn53510(m, aa, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	l = 0
	goto e
i:
	r = 2097152
	goto j
k:
	g = 1048576
	goto l
n:
	ag = base.I64_div_u_s(e, base.I64_extend_i32_u(c))
	ah = base.I64_rem_u_s(ag, base.I64_extend_i32_u(s))
	if ah == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = i(u(h) >> 20)
	w = 4023
	Fn52178(m, w, 0, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = w
	goto e
}
func Fn53304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, N, b, O, P, Q, l, n, e, R, o, w, x, S, y, z i
	var g, c, T, U, V, W, X, Y, Z, aa, A, C, D, ab, ac, ad i
	var ae, af, E, q, F, G, ag, r, ah, s, d, ai, aj, ak, al, am i
	var an, ao, ap, H, aq, h, t, K, L, ar i
	var as j
	f = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = f
	*I(p.Add(a, v(u(b))+16)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 204
	*I(p.Add(a, v(u(b))+24)) = 509650
	as = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = as
	P = Fn53750(m, b+16, l1, 4, f, f, b+8, l3, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	n = 0
	e = (n - O) & l2
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, k[50]))
	if u(o) < 32769 {
		goto c
	}
	w = 4194304
d:
	if u(o) < 16385 {
		goto e
	}
	x = w
f:
	S = base.I32_div_u_s(x, o)
	y = S<<1&16777212 + 64
	z = base.I32_div_u_s(R&131071+-60, y)
	if u(z) <= u(n) {
		goto b
	}
	g = n
g:
	c = e + 50 + g*y
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	U = i(*B(p.Add(a, u(c))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if T|U|V|W|X|Y|Z|aa != 0 {
		goto h
	}
	C = g
i:
	if C != -1 {
		goto j
	}
	D = e + 38
	Fn54504(m, l+118, D, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn54500(m, l+134, D, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
j:
	Fn57542(m, l2, 0, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn57541(m, l2+60, -100328221, 4, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, u(l1)))
	E = af&131071 + -60
	q = *I(p.Add(a, k[50]))
	if u(q) < 32769 {
		goto k
	}
	F = 4194304
l:
	if u(q) < 16385 {
		goto m
	}
	G = F
n:
	ag = base.I32_div_u_s(G, q)
	r = ag<<1&16777212 + 64
	ah = base.I32_div_u_s(E, r)
	if u(E) < u(r) {
		goto o
	}
	s = 0
p:
	d = e + 50 + s*r
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	aj = i(*B(p.Add(a, u(d))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 7, 1))))
	if ai|aj|ak|al|am|an|ao|ap != 0 {
		goto q
	}
	H = s + 1
	if u(H) < u(ah) {
		s = H
		goto p
	}
o:
	Fn54504(m, l+134, e+38, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = l0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	t = 24
	K = 65280
	L = 8
	*I(p.Add(a, v(u(b))+28)) = h<<(uint(t)%32) | h&K<<(uint(L)%32) | (i(u(h)>>(uint(L)%32))&K | i(u(h)>>(uint(t)%32)))
	Fn53307(m, b+t, l1, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
q:
	m.G0 = b + 32
	return
a:
	return
b:
	C = -1
	goto i
c:
	w = 2097152
	goto d
e:
	x = 1048576
	goto f
h:
	A = g + 1
	if u(A) < u(z) {
		g = A
		goto g
	}
	goto b
k:
	F = 2097152
	goto l
m:
	G = 1048576
	goto n
}
func Fn53829(m *base.Module, l0 int32) {
	a := m.M
	var r, P, Q, g, s, R, t, w, x, h, y, S, z, A, l, B j
	var d, f, c, C, D, E, F, G, H, K, n, T, L, N j
	var V, e, o, q, W, X, Y, b, Z, aa, ab, ac, ad, O, ae, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	_, _, _, _, _ = W, ah, ak, ao, ap
	r = 0
	V = m.G0
	e = V - 16
	m.G0 = e
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))))
	o = 14870720
	g = r
	s = r
c:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(o+base.I32_wrap_i64(j(v(Q)>>(uint(g)%64)))&255<<6)), 0, 8)))
	t = R ^ s
	w = g + 8
	if w != 64 {
		o = o + 8
		g = w
		s = t
		goto c
	}
	x = 0
	q = 14870720
	h = x
	y = x
d:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(q+base.I32_wrap_i64(j(v(t^P)>>(uint(h)%64)))&255<<6)), 0, 8)))
	z = S ^ y
	A = h + 8
	if A != 64 {
		q = q + 8
		h = A
		y = z
		goto d
	}
	l = *J(p.Add(a, base.MemoryEA(m, 0, 18406616, 8)))
	B = 0
	d = 4294967295
	f = z & d
	c = 32
	C = j(v(f) >> (uint(c) % 64))
	D = j(v(l) >> (uint(c) % 64))
	E = f & d
	F = l & d
	G = E * F
	H = j(v(G)>>(uint(c)%64)) + E*D
	K = H&d + C*F
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = B*l + B*f + C*D + j(v(H)>>(uint(c)%64)) + j(v(K)>>(uint(c)%64))
	*J(p.Add(a, u(e))) = K<<(uint(c)%64) | G&d
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18406624, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	n = *J(p.Add(a, k[51]))
	T = *J(p.Add(a, v(u(e))+8))
	L = f - n*T
	if v(L) < v(n) {
		goto e
	}
	N = n
f:
	b = Y + base.I32_wrap_i64(L-N)*192
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if Z != 0 {
		goto g
	}
	aa = 0
	base.AtomicStore32_8(m, b, i(5), aa)
g:
	ab = 0
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if ac == ab {
		goto h
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if ad != -268435456 {
		goto i
	}
h:
	O = 536870912
	ae = 0
	af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(O)))
	if af+O <= ae {
		goto j
	}
	ag = base.AtomicLoad32_8u(m, b, i(4))
	if ag != 1 {
		goto a
	}
	ah = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, b, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	Fn57688(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = al + 1
a:
	m.G0 = e + 16
	return
e:
	N = 0
	goto f
j:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if am == -536870912 {
		goto k
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4)))))
	if an != -805306368 {
		goto l
	}
k:
	ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(536870912))))
	goto a
b:
	return
l:
	ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	goto a
}
func Fn54174(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var w, c, x, y, b, h, z, A, B, k, C, D, e, E, F, G i
	var l, H, K, L, N, n, O, P, f, Q, R, T, o, U, V, W i
	var X, Y, q, Z, aa, g, ab, ac, ad, r, ae, d, af, ag, ah, ai i
	var s, aj, ak, al, t i
	var am j
	w = m.G0
	c = w - 48
	m.G0 = c
	x = Fn46978(m, l0, l1, c+44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		d = 0
		goto a
	}
	if x != 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if b != 0 {
		goto f
	}
e:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l1
	*I(p.Add(a, u(c))) = 1526577
	Fn52178(m, 1815, h, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		d = h
		goto a
	}
	t = 1
g:
	m.G0 = c + 48
	return t
b:
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	m.T0[ak].(func(*base.Module, i))(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	t = s
	goto g
d:
	s = 1
	goto b
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d == 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
h:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return 0
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A+-48)), 0, 4)))
	k = b + B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	e = m.T0[D].(func(*base.Module, i) i)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		d = b
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if G < 0 {
		goto i
	}
	l = e
j:
	H = Fn54125(m, l, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		d = b
		goto a
	}
	if H == 0 {
		goto k
	}
	L = *I(p.Add(a, u(b)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+-48)), 0, 4)))
	n = b + N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	f = m.T0[P].(func(*base.Module, i) i)(m, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		d = b
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	*I(p.Add(a, v(u(c))+16)) = 1526314
	if T < 0 {
		goto l
	}
	o = f
m:
	*I(p.Add(a, v(u(c))+20)) = o
	Fn52178(m, 1815, 0, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		d = b
		goto a
	}
	goto d
i:
	l = F
	goto j
k:
	V = Fn46984(m, l0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		d = b
		goto a
	}
	if V != 0 {
		goto n
	}
	s = 0
	goto b
l:
	o = R
	goto m
n:
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+-48)), 0, 4)))
	q = b + Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	g = m.T0[aa].(func(*base.Module, i) i)(m, q)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		d = b
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	*I(p.Add(a, v(u(c))+32)) = 98105
	if ad < 0 {
		goto o
	}
	r = g
p:
	*I(p.Add(a, v(u(c))+36)) = r
	Fn52178(m, 1815, 0, c+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		d = b
		goto a
	}
	goto d
o:
	r = ac
	goto p
}
func Fn54382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, d, r, R, T, s, g, U, V, t, W, w, X, Y, x, h i
	var j, k, e, l, Z, aa, y, ab, z, A, f, C, ac, b, ad, D i
	var ae, E, af, ag, ah, ai, n, F, G, H, o, J, K, L, aj, q i
	var N, O, P, ak, al, c i
	Q = m.G0
	d = Q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 49, 1))))
	if T&128 != 0 {
		c = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	if s&4096 == 0 {
		z = r
		A = s
		goto c
	}
	g = 0
	U = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = (g - U) & V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 904, 4)))
	if w == g {
		x = g
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 48, 4)))
	x = Y
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	j = 24
	k = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h<<(uint(j)%32) | h&k<<(uint(e)%32) | (i(u(h)>>(uint(e)%32))&k | i(u(h)>>(uint(j)%32)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 34, 4)))
	*I(p.Add(a, v(u(d))+8)) = l<<(uint(j)%32) | l&k<<(uint(e)%32) | (i(u(l)>>(uint(e)%32))&k | i(u(l)>>(uint(j)%32)))
	Z = Fn56905(m, x, d+e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		c = g
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	z = y
	A = ab
c:
	f = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = (f - C) & ac
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 42, 1))))
	if ad < f {
		goto e
	}
	D = -125
f:
	ae = i(*B(p.Add(a, v(u(b))+40)))
	E = 8
	af = i(*B(p.Add(a, v(u(b))+41)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	ai = base.I32_div_u_s(C*(A&63), i(100))
	if u(D+(ae<<(uint(E)%32)|af)-(ag<<(uint(E)%32)|ah)) < u(ai) {
		goto g
	}
	n = *I(p.Add(a, v(u(b))+12))
	F = 24
	G = 65280
	H = 8
	if n<<(uint(F)%32)|n&G<<(uint(H)%32)|(i(u(n)>>(uint(H)%32))&G|i(u(n)>>(uint(F)%32))) != -1 {
		c = f
		goto a
	}
	o = *I(p.Add(a, v(u(b))+8))
	J = 24
	K = 65280
	L = 8
	if o<<(uint(J)%32)|o&K<<(uint(L)%32)|(i(u(o)>>(uint(L)%32))&K|i(u(o)>>(uint(J)%32))) != -1 {
		c = f
		goto a
	}
g:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	q = *I(p.Add(a, v(u(b))+4))
	N = 24
	O = 65280
	P = 8
	if aj == q<<(uint(N)%32)|q&O<<(uint(P)%32)|(i(u(q)>>(uint(P)%32))&O|i(u(q)>>(uint(N)%32))) {
		c = f
		goto a
	}
	ak = Fn54486(m, l0, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	c = ak
a:
	m.G0 = d + 16
	return c
b:
	return 0
e:
	D = -120
	goto f
}
func Fn54472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, P, b, r, Q, s, e, t, w, x, y, R, f, g, T, d i
	var z, A, c, V, B, n, W, X, Y, Z, aa, C, ab, o, D, ac i
	var h, E, F, G, l, K, L, N, ad, ae, af, ag i
	var O, ah j
	_, _ = Z, ae
	q = 0
	P = m.G0
	b = P - 48
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 4)))
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 42, 1))))
	if Q < q {
		goto c
	}
	s = 101
d:
	e = r + s
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	w = 8
	x = t<<(uint(w)%32) | i(u(t)>>(uint(w)%32))
	y = x & 65535
	R = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = e & (R - f)
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
	if T <= -1 {
		goto e
	}
	d = y
b:
	if u(f) <= u(d) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4))) = l1
	*I(p.Add(a, u(l3))) = l0
	if d != 0 {
		goto g
	}
	z = 0
h:
	*I(p.Add(a, v(u(l3))+8)) = z
	A = 0
	c = Fn59055(m, A, 100, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	B = c + 16
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = O
	n = c + 24
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = W
	*I(p.Add(a, u(B))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	Y = X + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(Y))
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 787
	*I(p.Add(a, v(u(b))+40)) = 507366
	ah = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+8)) = ah
	Z = Fn54485(m, 0, c, l3, 34, b+8, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn59059(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	o = C
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn59057(m, c, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if D != 0 {
		o = D
		goto k
	}
j:
	m.G0 = b + 48
	return
c:
	s = 99
	goto d
e:
	if x&65535 == 0 {
		d = q
		goto b
	}
	d = (f + -1) & (e + y)
	goto b
f:
	h = *I(p.Add(a, v(u(g))+34))
	E = 24
	F = 65280
	G = 8
	l = *I(p.Add(a, v(u(g))+4))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = l<<(uint(K)%32) | l&L<<(uint(N)%32) | (i(u(l)>>(uint(N)%32))&L | i(u(l)>>(uint(K)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = h<<(uint(E)%32) | h&F<<(uint(G)%32) | (i(u(h)>>(uint(G)%32))&F | i(u(h)>>(uint(E)%32)))
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = (f + -1) & e
	ad = *I(p.Add(a, k[53]))
	ae = Fn9386(m, ad, 1557723, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = g + d
	goto h
a:
	return
}
func Fn54990(m *base.Module, l0 int32) {
	a := m.M
	var E, c, n, o, F, G, q, H, r, d, s, t, K, L, N, w i
	var x, b, O, y, P, Q, R, e, z, S, A, f, g, T, B, U i
	var h, V, W, C, k, l, X, Y, Z, aa, D, ab, ac i
	var ad, ae, af, ag, ah j
	E = m.G0
	c = E - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(n) < 128 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = n + -128
	o = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o + 4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = F
	Fn55044(m, l0, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	q = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, v(u(l0))+4))
	r = q - H
	d = *I(p.Add(a, v(u(l0))+12))
	s = *I(p.Add(a, u(l0)))
	t = d - s
	if u(t) <= u(r) {
		goto f
	}
	if d == q {
		goto g
	}
	K = Fn9012(m, 4096)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = K
	Fn55045(m, l0, c+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
a:
	return
g:
	Y = Fn9012(m, 4096)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Y
	Fn55050(m, l0, c+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = D + 4
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, v(u(c))+12)) = ab
	Fn55044(m, l0, c+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
f:
	w = 1
	if d == s {
		goto h
	}
	x = t >> (uint(w) % 32)
i:
	b = Fn55046(m, c+12, x, r>>2, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = Fn9012(m, 4096)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	Fn55047(m, b, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		h = y
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	e = R
j:
	z = *I(p.Add(a, v(u(l0))+4))
	if e != z {
		goto k
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	S = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = S
	*I(p.Add(a, v(u(b))+4)) = z
	*J(p.Add(a, u(l0))) = ad
	ae = *J(p.Add(a, v(u(l0))+8))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = af
	*J(p.Add(a, v(u(b))+8)) = ae
	A = *I(p.Add(a, v(u(b))+4))
	f = *I(p.Add(a, v(u(b))+8))
	if A == f {
		goto l
	}
	*I(p.Add(a, v(u(b))+8)) = f + (A-f+3)&-4
l:
	g = *I(p.Add(a, u(b)))
	if g == 0 {
		goto m
	}
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, g, T-g)
	a = m.M
m:
	goto b
h:
	x = w
	goto i
c:
	W = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if C == k {
		goto n
	}
	*I(p.Add(a, v(u(b))+8)) = k + (C-k+3)&-4
n:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, l, X-l)
	a = m.M
o:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
d:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if h == 0 {
		goto p
	}
	Fn9018(m, h, 4096)
	a = m.M
p:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
k:
	B = e + -4
	Fn55049(m, b, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		h = 0
		goto d
	}
	e = B
	goto j
}
func Fn55895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, o, G, H, e, J, K, L, q, N, O i
	var P, Q, R, r, T, U, f, V, W, X, s, Y, g, Z, c, h i
	var j, t, w, aa, x, ab, l, ac, ad, ae, y, af, ag, n, ah, ai i
	var aj, z, ak, al, am, A, an, ao, ap, aq, ar, d i
	B = m.G0
	b = B - 48
	m.G0 = b
	C = Fn54178(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	o = l0 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	e = m.T0[H].(func(*base.Module, i) i)(m, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if L < 0 {
		goto e
	}
	q = e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = q
	Fn52178(m, 4036, 0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	O = Fn55896(m, l0, b+44)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 10 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+-48)), 0, 4)))
	r = l0 + R
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	f = m.T0[U].(func(*base.Module, i) i)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if X < 0 {
		goto h
	}
	s = f
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = s
	Fn52178(m, 4036, 0, b+32)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		d = 1
		goto b
	}
a:
	return 0
e:
	q = K
	goto f
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if u(g+50800016) < 50800000 {
		goto c
	}
	Z = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == Z {
		l = g
		goto j
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = *I(p.Add(a, u(c)))
	if h != j {
		goto k
	}
	x = 0
l:
	if x != 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(b))+44))
	l = ab
j:
	if u(l+51200015) < 399999 {
		goto c
	}
	ac = *I(p.Add(a, k[54]))
	if l != ac {
		goto m
	}
c:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+-48)), 0, 4)))
	y = l0 + ae
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	n = m.T0[ag].(func(*base.Module, i) i)(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if aj < 0 {
		goto n
	}
	z = n
o:
	*I(p.Add(a, v(u(b))+16)) = z
	Fn52178(m, 4036, 0, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = 1
	goto b
h:
	s = W
	goto i
m:
	*I(p.Add(a, v(u(b))+40)) = l1
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+384)), 0, 4)))
	A = Fn52812(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn58918(m, A, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, v(u(b))+44))
	aq = Fn55974(m, ap, b+40, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = base.B2i32(aq != 10)
	goto b
k:
	t = Fn9494(m, j, g, (h-j)>>2)
	a = m.M
	if t != 0 {
		goto p
	}
	w = h
q:
	aa = *I(p.Add(a, v(u(c))+4))
	x = base.B2i32(w != aa)
	goto l
p:
	w = t
	goto q
n:
	z = ai
	goto o
}
func Fn56184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, ag, w, c, x, ah, y, z, ai, aj, A, C, d i
	var l, D, ak, al, E, e, am, F, an, n, G, K, ao, ap, L, N i
	var O, aq, P, ar, as, at, o, Q, R, q, r, S, T, f, au, V i
	var av, s, W, X, aw, ax, Y, Z, aa, ay, ab, az, aA, aB, t, ac i
	var aC, g, aD, aE, aF, aG, aH, aI i
	var aJ, aK j
	_ = aH
	ad = m.G0
	b = ad - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3324
	*I(p.Add(a, v(u(b))+8)) = 508076
	aJ = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aJ
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, ae, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 348, 4)))
	if w == 0 {
		goto b
	}
	c = w
	x = 0
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	y = 12582912
	if ah&y == y {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4)))
	if z != 0 {
		c = z
		goto c
	}
	if x&1 == 0 {
		goto b
	}
h:
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	*J(p.Add(a, v(u(l0))+168)) = aK + 1
	C = *I(p.Add(a, v(u(l0))+52))
	if C&1047552 == 0 {
		goto i
	}
	d = 0
	l = 12
	D = C
j:
	ak = *I(p.Add(a, v(u(l0))+64))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak+d*24)), 8, 1))))
	if al == 8 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+100))
	if E == 0 {
		goto k
	}
	e = E
l:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	F = am & 1023
	if F == 0 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	n = an
	G = F
n:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if ao&8192 != 0 {
		goto o
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 2))))
	if d == ap&1023 {
		goto d
	}
o:
	L = G + -1
	if L != 0 {
		n = n + 12
		G = L
		goto n
	}
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 348, 4)))
	if N != 0 {
		e = N
		goto l
	}
k:
	O = 0
p:
	if O != 0 {
		o = D
		goto q
	}
	aq = *I(p.Add(a, v(u(l0))+64))
	P = aq + l
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))))
	as = ar & 64511
	*H(p.Add(a, u(P))) = h(as)
	at = *I(p.Add(a, v(u(l0))+52))
	o = at
q:
	Q = d + 1
	if u(Q) < u(i(u(o)>>10)&1023) {
		d = Q
		l = l + 24
		D = o
		goto j
	}
i:
	R = *I(p.Add(a, v(u(l0))+60))
	if R&1023 == 0 {
		goto b
	}
	q = 0
	r = 12
	S = R
r:
	T = *I(p.Add(a, v(u(l0))+100))
	if T == 0 {
		goto s
	}
	f = T
t:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	V = au & 1023
	if V == 0 {
		goto u
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	s = av
	W = V
v:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	if aw&8192 == 0 {
		goto w
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	if ax == q {
		goto x
	}
w:
	Y = W + -1
	if Y != 0 {
		s = s + 12
		W = Y
		goto v
	}
u:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 348, 4)))
	if Z != 0 {
		f = Z
		goto t
	}
s:
	aa = 0
y:
	if aa != 0 {
		t = S
		goto z
	}
	ay = *I(p.Add(a, v(u(l0))+68))
	ab = ay + r
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))))
	aA = az & 64511
	*H(p.Add(a, u(ab))) = h(aA)
	aB = *I(p.Add(a, v(u(l0))+60))
	t = aB
z:
	ac = q + 1
	if u(ac) < u(t&1023) {
		q = ac
		r = r + 40
		S = t
		goto r
	}
b:
	if l1 != 0 {
		goto e
	}
	aC = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(aC))
	aD = base.AtomicLoad32_8u(m, g, i(28))
	if aD != 1 {
		goto e
	}
	aE = 0
	base.AtomicStore32_8(m, g, i(28), aE)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn57688(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	aI = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = aI + 1
e:
	m.G0 = b + 16
	return
a:
	return
g:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 4)))
	Fn53922(m, l0, c, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 348, 4)))
	if A != 0 {
		c = A
		x = 1
		goto c
	}
	goto h
d:
	O = 1
	goto p
x:
	aa = 1
	goto y
}
func Fn56633(m *base.Module) int32 {
	a := m.M
	var f, E, c, q, r, F, G, s, K, t, w, L, N, O, d, n i
	var g, x, y, P, Q, R, z, A, S, T, V, W, X, Y, Z, o i
	var aa, C, ab, ac, ad, ae, af, ag, ah, ai, D, aj, ak, al, am, an i
	var ao, ap i
	var l, e, aq, ar j
	_, _, _, _, _, _, _ = F, L, P, S, ad, am, ao
	f = 0
	E = m.G0
	c = E - 1152
	m.G0 = c
	q = c + 24
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	r = c + 36
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = l
	*I(p.Add(a, v(u(c))+20)) = r
	F = 28
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	K = G + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(K))
	t = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	w = c + 580
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = l
	*I(p.Add(a, v(u(c))+564)) = w
	L = 572
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	O = N + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(O))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = f
	*B(p.Add(a, v(u(c))+1106)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = f
	d = c + 16
	n = 1
	g = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(d))+1084)) = g
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 580
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	*I(p.Add(a, u(x))) = y
	P = 556
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	R = Q + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(R))
	*J(p.Add(a, u(d))) = e
	z = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	A = c + 36
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	S = 12
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	V = T + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(V))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = 4360
	*I(p.Add(a, v(u(c))+8)) = 513745
	W = 1
	*B(p.Add(a, v(u(c))+1104)) = b(W)
	aq = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = aq
	Fn52839(m, 18410812, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn56604(m, c+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(18410812), 4))), u(o))
	aa = base.AtomicLoad32_8u(m, o, i(18410840))
	if aa != 1 {
		goto d
	}
	C = 0
	base.AtomicStore32_8(m, C, i(18410840), C)
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18410816, 4)))
	Fn57688(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = ae + 1
d:
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 1))))
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(Y)), 54, 2))))
	D = base.B2i32(ai == af)
	if ah == D {
		goto e
	}
	Fn58989(m, 11311, 513745, 4365)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ao = Fn53157(m, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	m.G0 = c + 1152
	return D
a:
	al = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn53157(m, c+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
c:
	return 0
e:
	Fn57561(m, c+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn56665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, O, r, P, s, Q, R, w, x, y, k, z, A, C, S, T i
	var D, U, V, W, X, E, t, F, Y, G, Z, K, c, d, l, e i
	var f, g, n, o, q, aa, ab, ac, ad, L, ae, af, ag i
	var ah, ai, aj j
	_ = V
	N = l4
	O = m.G0
	r = O - 16
	m.G0 = r
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(N)
	*I(p.Add(a, v(u(l0))+40)) = l3
	*I(p.Add(a, v(u(l0))+36)) = l2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = P
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = s
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = Q
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, v(u(l0))+12)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8)))
	*J(p.Add(a, v(u(l0))+20)) = ai
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(l0))+32)) = R
	w = l0 + 48
	if s == 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if x == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if y != 0 {
		goto b
	}
a:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = 24
	A = 65280
	C = 8
	Fn53413(m, w, k<<(uint(z)%32)|k&A<<(uint(C)%32)|(i(u(k)>>(uint(C)%32))&A|i(u(k)>>(uint(z)%32))), r+15)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 0
	*J(p.Add(a, v(u(l0))+80)) = 0
d:
	c = l0 + 56
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l<<(uint(e)%32) | l&f<<(uint(g)%32) | (i(u(l)>>(uint(g)%32))&f | i(u(l)>>(uint(e)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = n<<(uint(e)%32) | n&f<<(uint(g)%32) | (i(u(n)>>(uint(g)%32))&f | i(u(n)>>(uint(e)%32)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = o<<(uint(e)%32) | o&f<<(uint(g)%32) | (i(u(o)>>(uint(g)%32))&f | i(u(o)>>(uint(e)%32)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = q<<(uint(e)%32) | q&f<<(uint(g)%32) | (i(u(q)>>(uint(g)%32))&f | i(u(q)>>(uint(e)%32)))
	aa = Fn9463(m, 11179840, d, 20)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(base.B2i32(aa == 0))
	ab = i(*B(p.Add(a, v(u(d))+12)))
	ac = i(u((ab^-1)&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(ac)
	ad = i(*B(p.Add(a, v(u(d))+12)))
	L = 1
	ae = i(u(ad)>>6) & L
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))) = b(ae)
	af = i(*B(p.Add(a, v(u(d))+12)))
	ag = i(u(af)>>5) & L
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(ag)
e:
	m.G0 = r + 16
	return l0
b:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4)))
	D = i(u(T)>>1) & 15
	if D != 0 {
		goto f
	}
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aj
g:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = K
	*J(p.Add(a, v(u(l0))+80)) = 0
	if l2 == K {
		goto e
	}
	goto d
c:
	return 0
f:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	*I(p.Add(a, v(u(l0))+48)) = U&-131072 | i(512)<<(uint(D)%32)&130048
	V = 0
	W = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	X = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	E = (W | X<<16) & 131071
	if E != 0 {
		goto h
	}
	t = 147456
i:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 2))) = h(t)
	F = l0 + 54
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	G = 16
	Z = i(u(Y<<(uint(G)%32)&16515072|t) >> (uint(G) % 32))
	*B(p.Add(a, u(F))) = b(Z)
	goto g
h:
	t = E | 131072
	goto i
}
func Fn56806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, c, e, D, E, F, G, K, L, N, O, P, Q, q, R, S i
	var T, r, k, U, l, s, n, o, V, W, d, t, f, X, g, w i
	var x i
	var Y, Z, aa, ab, ac, y, ad, z, ae, A, af, ag, ah, ai, aj j
	_ = R
	C = m.G0
	c = C - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	E = i(*B(p.Add(a, v(u(e))+2)))
	F = i(*B(p.Add(a, v(u(e))+1)))
	G = i(*B(p.Add(a, u(e))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	L = i(*B(p.Add(a, v(u(e))+6)))
	N = i(*B(p.Add(a, v(u(e))+5)))
	O = i(*B(p.Add(a, v(u(e))+4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 48, 4)))
	q = i(u(Q)>>1) & 15
	if q != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = i(512) << (uint(q) % 32) & 130048
		R = 0
		S = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		r = (S | T<<16) & 131071
		if r != 0 {
			k = r | 131072
		} else {
			k = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))) = h(k)
		U = i(u(k) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 1))) = b(U)
	} else {
		Y = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = Y
	}
	l = 16
	s = 24
	n = 8
	*I(p.Add(a, v(u(c))+12)) = N<<(uint(l)%32) | O<<(uint(s)%32) | L<<(uint(n)%32) | K
	*I(p.Add(a, v(u(c))+8)) = F<<(uint(l)%32) | G<<(uint(s)%32) | E<<(uint(n)%32) | D
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 353
	*I(p.Add(a, v(u(c))+24)) = 504256
	Z = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = Z
	o = 0
	V = Fn53750(m, c+n, c+l, 2, o, o, c, l6, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 184, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 2))))
	f = 8
	X = t<<(uint(f)%32) | i(u(t)>>(uint(f)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 2))) = h(X)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	w = 24
	x = 65280
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g<<(uint(w)%32) | g&x<<(uint(f)%32) | (i(u(g)>>(uint(f)%32))&x | i(u(g)>>(uint(w)%32)))
	aa = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 45, 1))))
	ab = j(*B(p.Add(a, v(u(d))+44)))
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 46, 1))))
	y = 24
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 47, 1))))
	z = 16
	ae = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	A = 8
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = aa<<32 | ab<<40 | ac<<(uint(y)%64) | ad<<(uint(z)%64) | ae<<(uint(A)%64) | af
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 51, 1))))
	ah = j(*B(p.Add(a, v(u(d))+50)))
	ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 1))))
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 53, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ag<<(uint(z)%64) | ah<<(uint(y)%64) | ai<<(uint(A)%64) | aj
	m.G0 = c + 32
	return 10
}
func Fn57182(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64) int32 {
	a := m.M
	var n, g, o, q, r, s j
	var t, c, w, x, d, y, z, A, C, D, E, F, f, G, h, H i
	var K, L, N, O, P, Q, R, S, T, e, V, l, W, X, Y, Z i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj i
	_, _, _, _, _, _, _, _, _ = D, L, O, W, Y, ab, ae, ag, ai
	n = l2
	t = m.G0
	c = t - 224
	m.G0 = c
	Fn58918(m, l1, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(x))
	y = base.AtomicLoad32_8u(m, d, i(28))
	if y != 1 {
		goto e
	}
	z = 0
	base.AtomicStore32_8(m, d, i(28), z)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[52])) = E + 1
e:
	g = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8))) = g
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))) = b(F)
	*I(p.Add(a, v(u(c))+216)) = 0
	*J(p.Add(a, v(u(c))+208)) = 0
	*U(p.Add(a, v(u(c))+176)) = u(n)
	*J(p.Add(a, v(u(c))+200)) = l4
	*I(p.Add(a, v(u(c))+180)) = 4
	*I(p.Add(a, v(u(c))+184)) = l3
	f = Fn57161(m, c+16, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = Fn57164(m, f, c+176)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	O = Fn57162(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+172)) = 1310
	*I(p.Add(a, v(u(c))+168)) = 512443
	Q = *I(p.Add(a, k[55]))
	q = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = q
	Fn52839(m, Q, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h != 10 {
		goto c
	}
	S = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459668, 1))))
	if T&1 == S {
		goto c
	}
	e = Fn52838(m, c+16, 3, 12475)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	l = e + 4
	W = Fn9639(m, l, 1549015, 17)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	Y = Fn57160(m, c+176, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	ag = Fn59015(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
c:
	ai = Fn57157(m, c+176)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		m.G0 = c + 224
		return h
	}
b:
	return 0
a:
	ad = i(m.ExcTag)
	s = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn57157(m, c+176)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(s)
		m.ExcPending = 1
	}
	goto b
f:
	K = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = Fn57162(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto a
d:
	aa = i(m.ExcTag)
	r = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = Fn59015(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(r)
		m.ExcPending = 1
	}
	goto a
}
func Fn57278(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, c, q, r, e, s, g, t, h, w, x, y, f, z, k i
	var A, l, C, D, E, F, G, H, J, K, L, N, O, P, Q, R i
	var T, U, n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai j
	_, _, _, _, _, _, _, _, _ = s, w, z, E, K, R, aa, ac, ag
	o = m.G0
	d = o - 144
	m.G0 = d
	c = Fn15420(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	s = base.B2i32(e < 0)
	if e < 0 {
		goto e
	}
	g = e
f:
	if g == 0 {
		goto g
	}
	t = *I(p.Add(a, u(l1)))
	if e < 0 {
		goto h
	}
	h = l1
i:
	w = Fn9639(m, c, h, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l1)))
	f = i(*S(p.Add(a, v(u(l1))+11)))
	z = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	k = l1
k:
	A = *I(p.Add(a, v(u(l1))+4))
	if f < 0 {
		goto l
	}
	l = f
m:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+l+-1)), 0, 1))))
	if C == 47 {
		goto d
	}
	D = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 143, 1))) = b(D)
	E = Fn9639(m, c, d+143, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	switch N {
	case 0:
		goto c
	case 1:
		goto n
	default:
	}
	Fn58989(m, 0, 510431, 711)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	af = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ag = Fn15421(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
g:
	G = Fn9639(m, c, 1409169, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 143, 1))) = b(J)
	K = Fn9639(m, G, d+143, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
e:
	g = r
	goto f
h:
	h = t
	goto i
j:
	k = y
	goto k
l:
	l = A
	goto m
c:
	Fn15195(m, l0, c+4, d+143)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
	V = *I(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < X {
		goto o
	}
	Y = *I(p.Add(a, v(u(c))+36))
	Z = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
o:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	aa = Fn8423(m, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8075(m, c+56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = d + 144
	return
n:
	O = Fn9639(m, c, 257874, 12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 143, 1))) = b(Q)
	R = Fn9639(m, O, d+143, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn57610(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, y, z, A, B, C, D, E, aa, F, ab, G, c, d i
	var H, ac, ad, ae, af, l, J, K, n, L, N, ag, ah, o, O, P i
	var e, Q, q, R, T, ai, aj, f, r, U, V, W, s, g, X, Y i
	var t, ak, Z, al, am, h, w, x, an i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if j != b {
		goto b
	}
	P = j
	e = b
	Q = l0 + 20
	q = b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 0
	R = (q - e) >> 2
	if u(R) < 3 {
		W = P
		s = e
		g = q
		X = R
		goto d
	}
	T = e
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Fn9018(m, ai, 4096)
	a = m.M
	aj = *I(p.Add(a, v(u(l0))+4))
	f = aj + 4
	*I(p.Add(a, v(u(l0))+4)) = f
	r = *I(p.Add(a, v(u(l0))+8))
	U = 2
	V = (r - f) >> (uint(U) % 32)
	if u(U) < u(V) {
		T = f
		goto e
	}
	W = r
	s = f
	g = r
	X = V
d:
	switch X + -1 {
	case 0:
		Y = 128
		goto a
	case 1:
		goto f
	default:
	}
g:
	if s == g {
		h = W
		w = g
		goto h
	}
	t = s
i:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, ak, 4096)
	a = m.M
	Z = t + 4
	if Z != g {
		t = Z
		goto i
	}
	al = *I(p.Add(a, v(u(l0))+8))
	am = *I(p.Add(a, v(u(l0))+4))
	h = al
	w = am
h:
	if w == h {
		goto j
	}
	*I(p.Add(a, v(u(l0))+8)) = h + (w-h+3)&-4
j:
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		goto k
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, x, an-x)
	a = m.M
k:
	return l0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = 6
	z = 67108860
	A = b + i(u(k)>>(uint(y)%32))&z
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = 255
	D = 4
	E = B + k&C<<(uint(D)%32)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	F = aa + k
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(F)>>(uint(y)%32))&z)), 0, 4)))
	G = ab + F&C<<(uint(D)%32)
	if E == G {
		o = j
		O = b
		goto l
	}
	c = E
	d = A
	H = B
m:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ac {
		l = H
		goto n
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = af
n:
	J = c + 16
	if J-l != 4096 {
		n = J
		L = d
		N = l
		goto o
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	n = K
	L = d + 4
	N = K
o:
	if n != G {
		c = n
		d = L
		H = N
		goto m
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, v(u(l0))+8))
	o = ah
	O = ag
l:
	P = o
	e = O
	Q = l0 + 20
	q = o
	goto c
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = Y
	goto g
f:
	Y = 256
	goto a
}
func Fn57647(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, w, d, l, e, n, o, f, g, c, x, y, q, z, A i
	var h, r, C, D, E, F, j, k, G, H, J, K, L, s, N, O i
	var P, Q, R, S, T, U i
	_, _, _, _ = D, G, K, O
	t = m.G0
	b = t - 544
	m.G0 = b
	Fn53125(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == l {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if e == 0 {
		goto c
	}
	base.MemoryFill(m, b+16, i(0), i(520))
	n = base.I32_div_s(l-d, i(112))
	o = n
	f = 0
	g = 0
	c = d + 96
d:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-94)), 0, 1))))
	if x != 1 {
		h = f
		goto e
	}
	y = base.I32_div_u_s(g, n)
	q = b + 16 + y<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, u(q))) = z + 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A == 0 {
		goto f
	}
	h = f + 1
e:
	r = o + -1
	if r != 0 {
		o = r
		f = h
		g = g + e
		c = c + 112
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if C != h {
		goto g
	}
	if e == 1 {
		goto h
	}
	D = Fn9405(m, 747483, 2, 1, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+56))
	if F == 0 {
		goto i
	}
	j = 0
	k = b + 16
j:
	if j == 0 {
		goto k
	}
	G = Fn9405(m, 1553880, 2, 1, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
k:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	K = Fn9386(m, l1, 50283, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = j + 1
	N = *I(p.Add(a, v(u(l0))+56))
	if u(s) < u(N) {
		j = s
		k = k + 4
		goto j
	}
i:
	O = Fn9405(m, 1529186, 2, 1, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	Fn53127(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		m.G0 = b + 544
		return
	}
a:
	return
g:
	Fn58989(m, 75727, 515009, 7600)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1083519, 515009, 7596)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1082768, 515009, 7583)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1464300, 515009, 7582)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57910(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var L, N, O, c, y, z, f, P, h, d, A, l, n, o, C, Q i
	var q, r, D, e, E, R, F, s, G, S, H, T, U, W, X i
	var Y, t, Z, aa, g, w, ab, ac, K, x j
	_, _ = L, Q
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = l1
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, N, i(368), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = Y
	O = *I(p.Add(a, k[56]))
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, O, i(184), 8)))))
	*J(p.Add(a, u(l0))) = t
	Z = *J(p.Add(a, v(u(l0))+40))
	if v(t) < v(Z) {
		goto e
	}
	c = *I(p.Add(a, k[56]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 4)))
	if y == z {
		goto c
	}
	aa = *J(p.Add(a, v(u(l0))+16))
	f = (z-y)>>3 - base.B2i32(aa != 0)
	if f == 0 {
		goto c
	}
	Fn57904(m, l0+24, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	h = *I(p.Add(a, v(u(l0))+24))
	g = *J(p.Add(a, v(u(l0))+16))
	if g == 0 {
		goto f
	}
	d = *I(p.Add(a, v(u(c))+624))
	A = *I(p.Add(a, v(u(c))+628))
	if A == d {
		D = d
		goto g
	}
	l = d
	n = (A - d) >> 3
h:
	o = i(u(n) >> 1)
	C = l + o<<3
	w = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	Q = base.B2i32(v(w) < v(g))
	if v(w) < v(g) {
		goto i
	}
	q = l
j:
	if v(w) < v(g) {
		goto k
	}
	r = o
l:
	if r != 0 {
		l = q
		n = r
		goto h
	}
	D = q
g:
	e = D - d
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, h, d, e)
m:
	E = -8
	R = *I(p.Add(a, v(u(c))+628))
	F = *I(p.Add(a, v(u(c))+624))
	s = ((e^-1)&E + R - F) & E
	if s == 0 {
		goto a
	}
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, h+e, F+e+8, s)
a:
	H = *I(p.Add(a, v(u(l0))+24))
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = ab
	ac = *J(p.Add(a, u(H)))
	K = *J(p.Add(a, u(l0)))
	T = *I(p.Add(a, v(u(l0))+28))
	if T != 0 {
		goto n
	}
	x = K
o:
	*J(p.Add(a, v(u(l0))+8)) = x
	if v(x) <= v(K) {
		goto d
	}
	Fn58989(m, 454246, 517512, 467)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 454213, 517512, 456)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(W)
	return
c:
	*J(p.Add(a, v(u(l0))+8)) = t
	*I(p.Add(a, v(u(l0))+28)) = 0
	goto d
b:
	return
f:
	G = f << 3
	if G == 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(c))+624))
	base.MemoryCopy(m, h, S, G)
	goto a
i:
	q = C + 8
	goto j
k:
	r = n + (o ^ -1)
	goto l
n:
	x = ac
	goto o
}
func Fn58037(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, g, h, w, d, l, x, n, y, z, o, e, q i
	var A, C, D, f, E, F, G, H, K, L, N, O, P, Q, R, S i
	var T, V, W, c, X, Y, Z, aa, ab, ac i
	var ad, ae, af j
	_, _, _ = E, R, ab
	r = m.G0
	b = r - 48
	m.G0 = b
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if s != 0 {
		goto b
	}
	t = 0
	g = *I(p.Add(a, k[57]))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if h == t {
		goto d
	}
	w = *I(p.Add(a, v(u(g))+64))
	d = w
	l = h * 136
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 708
	*I(p.Add(a, v(u(b))+40)) = 506572
	ad = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+24)) = ad
	Fn58611(m, d, 0, b+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = l + -136
	if n != 0 {
		d = d + 136
		l = n
		goto e
	}
d:
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(192), 4)))))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(184), 4)))))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	if q == 0 {
		f = e
		goto c
	}
	A = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	if C == A {
		f = e
		goto c
	}
	D = *I(p.Add(a, k[50]))
	f = D + e
c:
	E = Fn56859(m, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 599
	*I(p.Add(a, v(u(b))+40)) = 338297
	ae = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = ae
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, G+440, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = 716
	*I(p.Add(a, v(u(b))+32)) = 506572
	af = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = af
	Fn52839(m, 18406856, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, k[58]))
	Fn9420(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, k[58]))
	Fn59098(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[58]))
	R = Fn9391(m, 9325335, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, k[58]))
	Fn58909(m, T, l0, 600, y, z, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	c = *I(p.Add(a, k[56]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(W))
	X = base.AtomicLoad32_8u(m, c, i(468))
	if X != 1 {
		goto b
	}
	Y = 0
	base.AtomicStore32_8(m, c, i(468), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, k[52]))
	*I(p.Add(a, k[52])) = ac + 1
b:
	m.G0 = b + 48
	return
a:
	return
}
func Fn58740(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, e, c, f, o, F, G, H, J, K, L, s, w, x, y, N i
	var O, P, Q, R, T, z, h, k, d, g, q, U, V, W, X, Y i
	var Z, t, A, C, D, aa, ab, ac, ad, ae, af, E, l, n i
	var r, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	var av j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	r = base.I64_extend_i32_u(e) & 255
	if !(e < 0) {
		*I(p.Add(a, u(l0))) = b + 1
		return r
	}
	if !(4294967231 < u(e)) {
		ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, u(l0))) = b + 2
		return ag | r<<8&16128
	}
	if !(4294967263 < u(e)) {
		ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		ai = j(*B(p.Add(a, v(u(b))+1)))
		*I(p.Add(a, u(l0))) = b + 3
		return ah | (ai<<8 | r<<16&2031616)
	}
	if !(4294967279 < u(e)) {
		aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		ak = j(*B(p.Add(a, v(u(b))+2)))
		al = j(*B(p.Add(a, v(u(b))+1)))
		*I(p.Add(a, u(l0))) = b + 4
		return aj | (al<<16 | r<<24&251658240 | ak<<8)
	}
	if !(4294967287 < u(e)) {
		am = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
		an = j(*B(p.Add(a, v(u(b))+3)))
		ao = j(*B(p.Add(a, v(u(b))+2)))
		ap = j(*B(p.Add(a, v(u(b))+1)))
		*I(p.Add(a, u(l0))) = b + 5
		return am | (ao<<16 | ap<<24 | an<<8)
	}
	if !(4294967291 < u(e)) {
		aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
		*I(p.Add(a, u(l0))) = b + 2
		return aq | r<<8 | 4294966272
	}
	if !(4294967293 < u(e)) {
		ar = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		as = j(*B(p.Add(a, v(u(b))+1)))
		*I(p.Add(a, u(l0))) = b + 3
		return ar | (r<<16 | as<<8) | 4294836224
	}
	if e == -2 {
		at = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		au = j(*B(p.Add(a, v(u(b))+1)))
		av = j(*B(p.Add(a, v(u(b))+2)))
		*I(p.Add(a, u(l0))) = b + 4
		return at | (au<<16 | av<<8) | 4278190080
	}
	*I(p.Add(a, u(l0))) = b + 1
	c = *I(p.Add(a, u(l0)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	o = f & 255
	if f < 0 {
		goto c
	}
	h = 1
	k = o
a:
	*I(p.Add(a, u(l0))) = c + h
	d = *I(p.Add(a, u(l0)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = g & 255
	if g < 0 {
		goto d
	}
	l = 1
	n = q
b:
	*I(p.Add(a, u(l0))) = d + l
	return base.I64_extend_i32_u(k)<<32 | base.I64_extend_i32_u(n)
c:
	if !(4294967231 < u(f)) {
		F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		h = 2
		k = o<<8&16128 | F
		goto a
	}
	if !(4294967263 < u(f)) {
		G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		h = 3
		k = G<<8 | o<<16&2031616 | H
		goto a
	}
	if 4294967279 < u(f) {
		goto e
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	z = J<<16 | o<<24&251658240 | K<<8 | L
f:
	h = 4
	k = z
	goto a
e:
	if !(4294967287 < u(f)) {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
		w = 24
		x = 65280
		y = 8
		h = 5
		k = s<<(uint(w)%32) | s&x<<(uint(y)%32) | (i(u(s)>>(uint(y)%32))&x | i(u(s)>>(uint(w)%32)))
		goto a
	}
	if !(4294967291 < u(f)) {
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		h = 2
		k = o<<8 | N | -1024
		goto a
	}
	if !(4294967293 < u(f)) {
		O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		h = 3
		k = o<<16 | O<<8 | P | -131072
		goto a
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	z = Q<<16 | R<<8 | T | -16777216
	goto f
d:
	if !(4294967231 < u(g)) {
		U = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		l = 2
		n = q<<8&16128 | U
		goto b
	}
	if !(4294967263 < u(g)) {
		V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		W = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		l = 3
		n = V<<8 | q<<16&2031616 | W
		goto b
	}
	if 4294967279 < u(g) {
		goto g
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	E = X<<16 | q<<24&251658240 | Y<<8 | Z
h:
	l = 4
	n = E
	goto b
g:
	if !(4294967287 < u(g)) {
		t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 4)))
		A = 24
		C = 65280
		D = 8
		l = 5
		n = t<<(uint(A)%32) | t&C<<(uint(D)%32) | (i(u(t)>>(uint(D)%32))&C | i(u(t)>>(uint(A)%32)))
		goto b
	}
	if !(4294967291 < u(g)) {
		aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		l = 2
		n = q<<8 | aa | -1024
		goto b
	}
	if !(4294967293 < u(g)) {
		ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
		ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
		l = 3
		n = q<<16 | ab<<8 | ac | -131072
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	E = ad<<16 | ae<<8 | af | -16777216
	goto h
}
func Fn58842(m *base.Module) {
	a := m.M
	var A, g, r, C, D, s, c, E, h, d, F, G, t, e, l, f i
	var w, H, x, K, L, N, y, O, P, Q i
	var n, o, z, q j
	_, _ = L, O
	A = m.G0
	g = A - 16
	m.G0 = g
	r = Fn9060(m, 1, 49928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4))) = r
	Fn53123(m, r+440, 78, 505796, 566)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = 0
	c = *I(p.Add(a, k[56]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 1))) = b(s)
	*I(p.Add(a, v(u(c))+280)) = s
	n = 0
	*J(p.Add(a, v(u(c))+256)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+269)), 0, 8))) = n
	Fn53123(m, c+256, 80, 505796, 567)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	d = *I(p.Add(a, k[56]))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 536, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 612, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(d+296)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d+544)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d+620)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 1024
	F = Fn58843(m, h, g+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	e = *I(p.Add(a, k[56]))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4))) = F
	z = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, e, i(368), 8))), v(z))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 632, 4))) = t
	*J(p.Add(a, v(u(e))+624)) = z
	l = t
b:
	f = e + l
	w = f + 704
	base.MemoryFill(m, w, i(0), i(192))
	Fn53123(m, w, 79, 337566, 255)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+808)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(f+800)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(f+824)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(f+816)), 0, 4))) = 1065353216
	x = l + 192
	if x != 49152 {
		l = x
		goto b
	}
	K = *I(p.Add(a, k[56]))
	L = Fn58735(m, K+68)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *I(p.Add(a, k[56]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4))) = 4
	O = Fn58735(m, y+88)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *I(p.Add(a, k[56]))
		*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 104, 4))) = 4
		m.G0 = g + 16
		return
	}
a:
	return
}
func Fn58942(m *base.Module) {
	a := m.M
	var d, b, c, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T, U, V, W, X i
	var Y j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, k, n, q, s, w, y, A, C, E, G, K, N, P, R
	_, _ = U, W
	d = m.G0
	b = d - 112
	m.G0 = b
	base.MemoryCopy(m, b+8, i(11199948), i(96))
	c = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = c
	*I(p.Add(a, v(u(b))+104)) = b + c
	Y = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, u(b))) = Y
	e = Fn52780(m, 18516652, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 24256, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn11138(m, 18516672, 404434)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 24257, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18516684, 404450)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 24258, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18516696, 152595)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 24259, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18516708, 125528)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9255(m, 24260, 0, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11138(m, 18516720, 161942)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9255(m, 24261, 0, 1024)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn11138(m, 18516732, 141385)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9255(m, 24262, 0, 1024)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn11138(m, 18516744, 130403)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9255(m, 24263, 0, 1024)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18516756, 4))) = 18516760
	*J(p.Add(a, base.MemoryEA(m, 0, 18516760, 8))) = 0
	U = Fn9255(m, 24264, T, 1024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9255(m, 24265, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn59241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, n, X, Y, e, Z, aa, c, ab, ac, ad, d, ae, af, ag, ah i
	var ai, aj, f, o, ak, q, al, r, s, j, am, t, w, an, x, ao i
	var y, z, ap, A, aq, ar, as, at, au, av, aw, g, B, ax, C, ay i
	var D, E, k, az, F, G, aA, H, aB, J, K, aC, L, aD, aE, aF i
	var aG, aH, aI, aJ, h, N, aK, O, aL, P, Q, l, aM, R, S, aN i
	var T, aO, U, V, aP, W, aQ, aR, aS, aT, aU, aV, aW, aX i
	_, _, _, _, _, _, _, _, _ = Z, ag, ai, al, as, ay, aF, aL, aS
	b = l0 + 388
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 4)))
	if 1 <= n {
		goto i
	}
	e = 0
j:
	if u(e&-65536) < u(l1&458752) {
		goto k
	}
	Z = Fn60525(m, l0+412)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+392))
	ab = base.B2i32(c < 1)
	if ab == 0 {
		goto l
	}
	d = 0
m:
	if 262149 < e {
		goto n
	}
	switch e + -196612 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	if e == 131075 {
		goto o
	}
	if e != 131081 {
		goto e
	}
	ae = Fn60185(m, d, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn60282(m, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	return
p:
	Fn9185(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+n<<2+-4)), 0, 4)))
	e = Y
	goto j
a:
	return
l:
	ac = *I(p.Add(a, v(u(l0))+400))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+c<<2+-4)), 0, 4)))
	d = ad
	goto m
e:
	goto p
q:
	if c < 1 {
		W = c
		goto r
	}
	h = c + -1
	if h < 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if N <= h {
		goto f
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	O = h << 2
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+O)), 0, 4)))
	P = N + -1
	if u(P) <= u(h) {
		V = P
		goto s
	}
	Q = h
	l = O
t:
	aM = *I(p.Add(a, v(u(b))+12))
	R = aM + l
	S = 4
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(R+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aN
	T = Q + 1
	aO = *I(p.Add(a, v(u(b))+4))
	U = aO + -1
	if T < U {
		Q = T
		l = l + S
		goto t
	}
	V = U
s:
	*I(p.Add(a, v(u(b))+4)) = V
f:
	aP = *I(p.Add(a, v(u(l0))+392))
	W = aP
r:
	aQ = *I(p.Add(a, v(u(l0))+400))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+W<<2+-4)), 0, 4)))
	aS = Fn60269(m, aR, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn60245(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn60393(m, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
d:
	if c < 1 {
		L = c
		goto u
	}
	g = c + -1
	if g < 0 {
		goto g
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if B <= g {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	C = g << 2
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+C)), 0, 4)))
	D = B + -1
	if u(D) <= u(g) {
		K = D
		goto v
	}
	E = g
	k = C
w:
	az = *I(p.Add(a, v(u(b))+12))
	F = az + k
	G = 4
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = aA
	H = E + 1
	aB = *I(p.Add(a, v(u(b))+4))
	J = aB + -1
	if H < J {
		E = H
		k = k + G
		goto w
	}
	K = J
v:
	*I(p.Add(a, v(u(b))+4)) = K
g:
	aC = *I(p.Add(a, v(u(l0))+392))
	L = aC
u:
	aD = *I(p.Add(a, v(u(l0))+400))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+L<<2+-4)), 0, 4)))
	aF = Fn60278(m, aE, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn60245(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn60393(m, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
c:
	if c < 1 {
		A = c
		goto x
	}
	f = c + -1
	if f < 0 {
		goto h
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if o <= f {
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	q = f << 2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+q)), 0, 4)))
	r = o + -1
	if u(r) <= u(f) {
		z = r
		goto y
	}
	s = f
	j = q
z:
	am = *I(p.Add(a, v(u(b))+12))
	t = am + j
	w = 4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = an
	x = s + 1
	ao = *I(p.Add(a, v(u(b))+4))
	y = ao + -1
	if x < y {
		s = x
		j = j + w
		goto z
	}
	z = y
y:
	*I(p.Add(a, v(u(b))+4)) = z
h:
	ap = *I(p.Add(a, v(u(l0))+392))
	A = ap
x:
	aq = *I(p.Add(a, v(u(l0))+400))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+A<<2+-4)), 0, 4)))
	as = Fn60281(m, ar, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn60245(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn60393(m, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
o:
	ai = Fn60286(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
n:
	switch e + -262150 {
	case 0:
		goto q
	case 1:
		goto c
	case 2:
		goto d
	default:
		goto e
	}
}
func Fn59661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, G, c, J, K, L, N, O, P, Q, d, R, s, b, t, S i
	var T, n, w, x, o, U, V, y, z, A, W, q, B, X, e, Y i
	var Z, aa, C, f, r, g, D, E, j, F, k i
	l = 0
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))))
	if l1 < G {
		k = l
		goto a
	}
	if l1&-1024 == 55296 {
		s = 1
		goto e
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if 65535 < u(l1) {
		goto f
	}
	K = *I(p.Add(a, u(c)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+i(u(l1)>>5)&134217726)), 0, 2))))
	d = l1&63 + L
b:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(J+d<<1)), 0, 2))))
	s = R
e:
	b = s & 65535
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 2))))
	if u(b) < u(t) {
		k = l
		goto a
	}
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
	if u(S&65535) <= u(b) {
		k = l
		goto a
	}
	if b == t {
		goto g
	}
	T = i(*H(p.Add(a, v(u(l0))+12)))
	if b != T|1 {
		goto h
	}
g:
	n = l1 + -44032
	w = 28
	x = base.I32_div_s(n, w)
	o = n - x*w
	if o != 0 {
		goto i
	}
	U = base.I32_rem_s(x, i(21))
	V = base.I32_div_s(n, i(588))
	y = U
	z = V + 4352
	A = 4449
j:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(z)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 2
	W = A + y
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(W)
	return l2
a:
	return k
f:
	if 1114111 < u(l1) {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l1 < N {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	d = O + -2
	goto b
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = Q + -1
	goto b
l:
	P = Fn60021(m, c, l1)
	a = m.M
	d = P
	goto b
h:
	q = i(*H(p.Add(a, v(u(l0))+26)))
	B = i(*H(p.Add(a, v(u(l0))+22)))
	if u(b) < u(B) {
		goto c
	}
	if u(q&65535) <= u(b) {
		goto c
	}
	X = i(*H(p.Add(a, v(u(l0))+24)))
	e = l1 + i(u(b)>>3) - X
	if 65535 < u(e) {
		goto m
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 1
	return l2
i:
	y = o
	z = l1 - o
	A = 4519
	goto j
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if u(q&65535) <= u(b) {
		goto n
	}
	C = b
o:
	f = aa + C&65534
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	g = r & 31
	if r&64 == 0 {
		goto p
	}
	D = 31
	E = f + r<<24>>(uint(D)%32)<<1 + -2
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if u(D) < u(j) {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = j
	return E - j<<1
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 2
	Y = i(u(e)>>10) + -10304
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(Y)
	Z = e&1023 | 56320
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))) = h(Z)
	return l2
n:
	C = B + b - q
	goto o
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	k = f + 2
	goto a
q:
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))) = h(j)
	if u(g) < 3 {
		goto d
	}
	F = g<<1 + -4
	if F == 0 {
		goto d
	}
	base.MemoryCopy(m, l2+2, f+6, F)
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g + -1
	return l2
}
func Fn59676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var al, c, am, an, d, s, e, T, ao, ap, U, V, t, o, aq, ar i
	var as, W, at, q, w, x, y, au, av, aw, X, z, ax, ay, az, aA i
	var f, Y, aB, g, A, k, Z, aC, aD, L, aa, C, r, aE, aF, aG i
	var ab, aH, l, D, E, F, aI, G, aJ, aK, aL, aM, aN, N, O, aO i
	var aP, J, aQ, aR, ac, P, ad, aS, ae, aT, aU, af, ag, aV, aW, aX i
	var aY, aZ, a0, ah, Q, a1, K, a2, ai, aj, a3, a4, a5, a6, a7, a8 i
	var a9, ba, n, bb, bc, bd, ak, R, be, S, bf, bg i
	var bh, bi j
	_, _, _, _, _, _, _, _ = aQ, aW, aY, a3, a6, a9, bb, bf
	al = m.G0
	c = al - 80
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 16, 4)))
	if am == an {
		goto i
	}
	d = l1
o:
	if d == l2 {
		f = d
		goto b
	}
	s = d + 2
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e&63488 == 55296 {
		goto p
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(ao+i(u(e)>>5)&2046)), 0, 2))))
	q = s
	w = e
	x = T
	y = e&63 + ap
c:
	au = i(*H(p.Add(a, v(u(l0))+6)))
	if u(w) < u(au) {
		f = d
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(av+y<<1)), 0, 2))))
	X = 65535
	z = aw & X
	ax = i(*H(p.Add(a, v(u(l0))+18)))
	if u(z) < u(ax&X) {
		f = d
		goto b
	}
	ay = i(*H(p.Add(a, v(u(l0))+22)))
	if u(z) < u(ay) {
		goto q
	}
	az = i(*H(p.Add(a, v(u(l0))+26)))
	if u(z) < u(az&65535) {
		f = d
		goto b
	}
q:
	aA = Fn59655(m, l0, z, l4)
	a = m.M
	if aA == 0 {
		d = q
		goto o
	}
	f = q
b:
	if l1 == f {
		goto i
	}
	Y = *I(p.Add(a, v(u(l6))+8))
	aB = *I(p.Add(a, v(u(l6))+16))
	g = aB
j:
	if g == Y {
		N = g
		goto k
	}
	A = g + -2
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 2))))
	if k&63488 == 55296 {
		goto r
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(k)>>5)&2046)), 0, 2))))
	l = A
	D = k
	E = Z
	F = k&63 + aD
d:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI+F<<1)), 0, 2))))
	aJ = Fn59655(m, l0, G, l4)
	a = m.M
	if aJ != 0 {
		N = g
		goto k
	}
	aK = i(*H(p.Add(a, v(u(l0))+6)))
	if u(D) < u(aK) {
		goto l
	}
	aL = i(*H(p.Add(a, v(u(l0))+18)))
	if u(G) < u(aL&65535) {
		goto l
	}
	aM = i(*H(p.Add(a, v(u(l0))+26)))
	aN = i(*H(p.Add(a, v(u(l0))+22)))
	if u(G) < u(aN) {
		g = l
		goto j
	}
	if u(aM&65535) <= u(G) {
		g = l
		goto j
	}
	N = l
k:
	O = N
s:
	aO = *I(p.Add(a, v(u(l6))+16))
	aP = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))) = h(aP)
	*I(p.Add(a, v(u(c))+16)) = 11515044
	J = (aO - O) >> 1
	aQ = Fn60342(m, c+16, O, 0, J)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l6))+16))
	P = *I(p.Add(a, v(u(l6))+8))
	if (ac-P)>>1 <= J {
		goto t
	}
	ad = ac - J<<1
	*I(p.Add(a, v(u(l6))+16)) = ad
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4)))
	*I(p.Add(a, v(u(l6))+20)) = aS + J
	ag = ad
u:
	*I(p.Add(a, v(u(l6))+12)) = ag
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 24, 1))) = b(aV)
	aW = Fn60348(m, l5, c+16, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	aY = Fn60342(m, c+16, l1, 0, (f-l1)>>1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto v
	}
	*I(p.Add(a, v(u(c))+8)) = l1
	ah = i(*H(p.Add(a, v(u(c))+20)))
	Q = base.I32_extend16_s(ah)
	if ah&17 != 0 {
		K = 0
		goto m
	}
	if Q&2 == 0 {
		goto w
	}
	K = c + 22
m:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if Q < 0 {
		goto x
	}
	ai = Q >> 5
y:
	aj = 1
	a3 = Fn59670(m, l0, K, K+ai<<(uint(aj)%32), l4, aj, l6, l7)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	a9 = Fn60353(m, c+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 1 <= a8 {
		goto f
	}
	n = f
z:
	if l3 == 0 {
		goto A
	}
	bb = Fn59670(m, l0, n, l2, l4, 1, l6, l7)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	m.G0 = c + 80
	return
i:
	n = l1
	goto z
p:
	if e&1024 != 0 {
		goto g
	}
	if s == l2 {
		goto g
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if U&64512 != 56320 {
		goto g
	}
	V = d + 4
	t = e<<10 + U + -56613888
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if t < aq {
		goto B
	}
	ar = *I(p.Add(a, v(u(o))+12))
	q = V
	w = t
	x = o
	y = ar + -2
	goto c
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	q = s
	w = e
	x = W
	y = at + -1
	goto c
B:
	as = Fn60021(m, o, t)
	a = m.M
	q = V
	w = t
	x = o
	y = as
	goto c
l:
	O = l
	goto s
r:
	if A == Y {
		goto h
	}
	if k&1024 == 0 {
		goto h
	}
	L = g + -4
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 2))))
	if aa&64512 != 55296 {
		goto h
	}
	C = k + aa<<10 + -56613888
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if C < aE {
		goto C
	}
	aF = *I(p.Add(a, v(u(r))+12))
	l = L
	D = C
	E = r
	F = aF + -2
	goto d
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	l = A
	D = k
	E = ab
	F = aH + -1
	goto d
C:
	aG = Fn60021(m, r, C)
	a = m.M
	l = L
	D = C
	E = r
	F = aG
	goto d
a:
	return
t:
	*I(p.Add(a, v(u(l6))+16)) = P
	ae = *I(p.Add(a, v(u(l6))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	aU = i(*H(p.Add(a, v(u(ae))+4)))
	if aU&2 != 0 {
		goto D
	}
	af = aT
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 20, 4))) = af
	ag = P
	goto u
D:
	af = 29
	goto E
e:
	a5 = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = Fn60353(m, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
v:
	a0 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto e
w:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	K = a1
	goto m
x:
	ai = a2
	goto y
A:
	if l2 != 0 {
		S = l2
		goto n
	}
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if bd == 0 {
		S = n
		goto n
	}
	ak = n
F:
	R = ak + 2
	be = i(*H(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 2))))
	if be != 0 {
		ak = R
		goto F
	}
	S = R
n:
	bf = Fn59639(m, l6, n, S, l7)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn59984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	var a, b, y, z, A, e, f, g, h, r, s, B, C, t, j, u i
	var k, l, n, v, D, E, w, x, c, d, F, G, o, q i
	_ = A
	a = l1
	b = l2
c:
	if a+9 < b {
		goto d
	}
	Fn59982(m, l0+a*l3, b-a, l3, l4, l5, l6)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
e:
	return
d:
	z = base.I32_div_s(a+b, i(2))
	A = base.B2i32(l3 == 0)
	if l3 == 0 {
		goto f
	}
	base.MemoryCopy(m, l6, l0+z*l3, l3)
f:
	e = a
	f = b
g:
	g = l0
	h = e
h:
	r = h + 1
	s = g + l3
	B = m.T0[l4].(func(*base.Module, i, i, i) i)(m, l5, g+l3*e, l6)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		g = s
		h = r
		goto h
	}
	t = -1
	j = h + 0
	u = s + l3*(e+t)
	k = l0
	l = f
i:
	n = l + -1
	v = k + (0 - l3)
	D = m.T0[l4].(func(*base.Module, i, i, i) i)(m, l5, l6, k+l3*(f+t))
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		k = v
		l = n
		goto i
	}
	w = l + 0
	if j < w {
		goto j
	}
	c = j
	d = w
k:
	if c < d {
		e = c
		f = d
		goto g
	}
	if b-c <= d-a {
		goto l
	}
	if d+-1 <= a {
		goto m
	}
	Fn59984(m, l0, a, d, l3, l4, l5, l6, l7)
	F = m.ExcPending
	if F != 0 {
		goto a
	}
m:
	o = c
	q = b
n:
	if o < q+-1 {
		a = o
		b = q
		goto c
	}
	goto e
a:
	return
j:
	if n <= j {
		goto b
	}
	if l3 == 0 {
		goto o
	}
	base.MemoryCopy(m, l7, u, l3)
o:
	x = v + l3*f
	if l3 == 0 {
		goto p
	}
	base.MemoryCopy(m, u, x, l3)
p:
	if l3 == 0 {
		goto b
	}
	base.MemoryCopy(m, x, l7, l3)
b:
	c = r
	d = n
	goto k
l:
	if b+-1 <= c {
		goto q
	}
	Fn59984(m, l0, c, b, l3, l4, l5, l6, l7)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
q:
	o = a
	q = d
	goto n
}
func Fn60043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, n, O, d, A, o, q, P, e, C, r, D, s, g, h i
	var t, E, j, Q, f, F, k, G, H, w, J, K, x, l, y, R i
	var S, L, T, U, z, N i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto b
	}
	n = b + 4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = 0
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+O+d)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 1))))
	if o == 0 {
		goto f
	}
	if o == A&255 {
		d = d + 1
		goto e
	}
f:
	if o == A&255 {
		l = 0
		goto a
	}
	N = 0
	q = c + -1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n+q<<3)), 0, 4)))
	e = N
g:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+P+e)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	if r == 0 {
		goto h
	}
	if r == C&255 {
		e = e + 1
		goto g
	}
h:
	if r == C&255 {
		goto i
	}
	D = 0
	if c < 3 {
		z = D
		goto c
	}
	s = q
	g = d + N
	h = e + 0
	t = 1
j:
	if g < h {
		goto k
	}
	E = h
l:
	j = i(u(s+t) >> 1)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+j<<3)), 0, 4)))
	f = E
m:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+Q+f)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 1))))
	if k == 0 {
		goto n
	}
	if k == F&255 {
		f = f + 1
		goto m
	}
n:
	G = f + 0
	H = F & 255
	if u(H) <= u(k) {
		goto o
	}
	w = j
	J = g
	K = G
	x = t
p:
	if x < w {
		s = w
		g = J
		h = K
		t = x
		goto j
	}
	z = D
c:
	return z
b:
	return 0
d:
	U = *I(p.Add(a, v(u(l0))+4))
	z = U
	goto c
a:
	y = n + l<<3
	if c <= l+1 {
		L = -1
		goto q
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	S = *I(p.Add(a, v(u(y))+4))
	L = R - S
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = L
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	return b + T
i:
	if c < 1 {
		goto b
	}
	l = q
	goto a
k:
	E = g
	goto l
o:
	if k == H {
		l = j
		goto a
	}
	w = s
	J = G
	K = h
	x = j + 1
	goto p
}
func Fn60835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, e, h, t, l, w, x, y, z, A, C, D, d, E, F i
	var G, H, K, f, L, N, n, O, P, Q, g i
	var o, q, r j
	_, _ = A, H
	s = m.G0
	c = s - 19072
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 496, 1))))
	*J(p.Add(a, v(u(e))+136)) = 0
	l = -2
	w = Fn28171(m, h, l1, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = l
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+8))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 136, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	A = Fn61058(m, z, 29, l1+1580)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+472))
	if o == 0 {
		goto d
	}
	q = o
e:
	d = Fn61138(m, D, q, t&1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	g = d
b:
	m.G0 = c + 19072
	return g
a:
	return 0
f:
	if d != 154 {
		goto g
	}
	f = 141070
c:
	base.MemoryFill(m, c+40, i(0), i(18520))
	r = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = r
	*J(p.Add(a, v(u(c))+48)) = r
	L = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 211, 1))) = b(L)
	*J(p.Add(a, v(u(c))+160)) = 1125865547366392
	*J(p.Add(a, v(u(c))+152)) = 520192
	*J(p.Add(a, v(u(c))+32)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 8))) = 223673892864
	*I(p.Add(a, v(u(c))+168)) = 16
	*J(p.Add(a, v(u(c))+64)) = 2097144
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 18552, 4))) = 100948
	*I(p.Add(a, v(u(c))+v(k[59]))) = l1
	*I(p.Add(a, v(u(c))+204)) = 1024
	*J(p.Add(a, v(u(c))+56)) = 9223372036854775807
	N = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4)))
	*I(p.Add(a, v(u(c))+v(k[60]))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 204, 4)))
	*I(p.Add(a, v(u(c))+v(k[61]))) = P
	*I(p.Add(a, u(c))) = f
	Fn60820(m, c+32, 202486, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = l
	goto b
d:
	q = -1
	goto e
g:
	if d == 128 {
		f = 234516
		goto c
	}
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = G
	H = Fn9423(m, c+18560, 512, 1443818, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = c + 18560
	goto c
}
func Fn61009(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var o, z, A, q, V, d, r, C, f, W j
	var D, X, s, Y, Z, E, g, e, F, G, H, K, L, c, N, h i
	var k, t, O, w, aa, P, ab, ac, ad, ae, af, Q, ag, R, ah, n i
	var S, x, ai, T, aj, y, U, l i
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(o) <= v(l2) {
		g = l1
		d = l2
		e = l3
		r = o
		goto f
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(D)
	X = *I(p.Add(a, v(u(l0))+132))
	z = o - l2
	A = base.I64_extend_i32_u(l3)
	if v(z) < v(A) {
		goto g
	}
	q = A
h:
	s = base.I32_wrap_i64(q)
	Y = Fn52216(m, X, l1, s, l2, 4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		l = D
		goto a
	}
	E = l3 - s
	if E == 0 {
		goto c
	}
	V = *J(p.Add(a, u(l0)))
	g = l1 + s
	d = q + l2
	e = E
	r = V
f:
	F = 0
	if v(d) < v(r) {
		h = g
		f = d
		k = e
		t = F
		goto d
	}
	C = d - r
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if v(base.I64_extend_i32_s(G-H)) <= v(C) {
		h = g
		f = d
		k = e
		t = F
		goto d
	}
	K = H + base.I32_wrap_i64(C)
	L = G - K
	if u(L) < u(e) {
		goto i
	}
	c = e
j:
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, g, K, c)
k:
	N = e - c
	if N == 0 {
		goto c
	}
	h = g + c
	f = d + base.I64_extend_i32_u(c)
	k = N
	t = c
d:
	if l4&1 == 0 {
		goto l
	}
	W = *J(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == W+base.I64_extend_i32_u(O-w) {
		P = O
		goto m
	}
	aa = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(aa)
	*I(p.Add(a, v(u(l0))+20)) = w
	*J(p.Add(a, u(l0))) = f
	P = w
m:
	*I(p.Add(a, v(u(l0))+16)) = P
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, l0, h, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	n = ae
n:
	if l4&2 == 0 {
		goto e
	}
	if n == -1 {
		goto e
	}
	S = n + t
	if 2 < u(S) {
		goto o
	}
e:
	x = 1
	ai = m.G1
	T = ai + 496
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if u(x) < u(aj+x) {
		l = x
		goto a
	}
	*I(p.Add(a, u(T))) = 127
	return 1
c:
	return 0
a:
	return l
g:
	q = z
	goto h
b:
	return 0
i:
	c = L
	goto j
l:
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(af)
	Q = 0
	ag = *I(p.Add(a, v(u(l0))+132))
	R = Fn52216(m, ag, h, k, f, Q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if R == k {
		l = Q
		goto a
	}
	n = R
	goto n
o:
	y = 0
	U = 20 - S
	if U == y {
		l = y
		goto a
	}
	base.MemoryFill(m, h+n, i(0), U)
	l = y
	goto a
}
func Fn61209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, f, o, F, c, G, K, q, L, N, O, r, P, Q, R, S i
	var T, U, s, V, W, t, X, e, w, x, Y, y, Z, aa, k, ab i
	var g, ac, ad, z, ae, af, ag, ah, ai, A, aj, ak, al, am, C, an i
	var ao, d i
	var h, l, n, ap, aq, D j
	E = m.G0
	f = E - 16
	m.G0 = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 412, 4)))
	c = F + l1*68
	G = *I(p.Add(a, v(u(o))+124))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(G+l1<<3)), 0, 8)))
	if h != -1 {
		goto d
	}
	l = Fn61136(m, l0, c, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l != -1 {
		goto e
	}
	d = -1
b:
	m.G0 = f + 16
	return d
c:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 124, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao+l1<<3)), 0, 8))) = D
	d = C
	goto b
d:
	s = Fn61210(m, l0, c, l2, l3, h, f+8, l4, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 1 {
		d = s
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	t = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 320, 4)))
	e = W + X
	w = *I(p.Add(a, v(u(t))+300))
	if w != 0 {
		goto f
	}
	x = 0
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(x)
	Y = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(Y)
	y = -1
	n = Fn61136(m, l0, c, 3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n == -1 {
		d = y
		goto b
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 10, 2))))
	k = e + aa
	Fn61157(m, l0, k, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = k + w
	ac = Fn61216(m, l0, c, g, l3, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		d = y
		goto b
	}
	z = -1
	ae = Fn61214(m, l0, c, g, l3, e, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		d = z
		goto b
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	Fn61157(m, l0, k, ap)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aq = *J(p.Add(a, v(u(f))+8))
	ah = Fn61216(m, l0, c, g, l3, aq)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		d = z
		goto b
	}
	A = -1
	aj = Fn61214(m, l0, c, g, l3, e, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		d = A
		goto b
	}
	al = Fn61134(m, l0, c, n, 3, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		d = A
		goto b
	}
	C = 1
	D = n
	goto c
e:
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))) = b(q)
	L = *I(p.Add(a, v(u(l0))+164))
	N = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 1, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+164))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(r)
	P = *I(p.Add(a, v(u(l0))+164))
	Q = Fn61214(m, l0, c, l2, l3, P, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+164))
	T = Fn61134(m, l0, c, l, 3, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		C = Q
		D = l
		goto c
	}
	d = q
	goto b
a:
	return 0
f:
	x = -128
	goto g
}
func Fn61419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, h, D, l, E, F, G, H, n, o, K, L, N, q, O i
	var r, P, Q, R, S, s, t, T, V, w, W, x, X, Y, Z, aa i
	var y, z, ab, ac, e, f, ad, d, ae, af, ag, ah, ai, A, aj, ak i
	var b, g i
	var al j
	_, _, _, _, _, _ = D, E, O, P, W, X
	if l2 == 0 {
		goto d
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if C != 0 {
		goto e
	}
	h = 1
	D = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(412), 4))), base.Ui32(h)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 9208, 4)))
	E = 8
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4)))))
	G = F & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), u(G))
	H = base.AtomicLoad32_8u(m, l, i(0))
	if H != h {
		goto f
	}
	n = 0
	base.AtomicStore32_8(m, l, n, n)
f:
	o = 0
	K = base.AtomicLoad32_8u(m, o, i(18565089))
	if K != 1 {
		b = o
		goto a
	}
b:
	g = 0
	base.AtomicStore32_8(m, g, i(18565089), g)
	return g
a:
	return b
d:
	f = 0
	if l0 == f {
		b = f
		goto a
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if ad != 1 {
		b = f
		goto a
	}
	d = 0
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	if (ae|af)&1 == d {
		b = d
		goto a
	}
	ag = 0
	ah = i(*B(p.Add(a, k[62])))
	if ah&1 == ag {
		b = d
		goto a
	}
	ai = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ai+544)), 0, 4)))
	if A == 0 {
		b = d
		goto a
	}
	aj = Fn61843(m, l0, A, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto g
	}
	b = aj
	goto a
e:
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700036, 1))))
	if L != 0 {
		goto c
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700228, 1))))
	if N&1 != 0 {
		goto c
	}
	q = 1
	O = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(412), 4))), base.Ui32(q)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 9208, 4)))
	P = 8
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4)))))
	R = Q & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), u(R))
	S = base.AtomicLoad32_8u(m, r, i(0))
	if S != q {
		goto h
	}
	s = 0
	base.AtomicStore32_8(m, r, s, s)
h:
	t = 0
	T = base.AtomicLoad32_8u(m, t, i(18565089))
	if T == 1 {
		goto b
	}
	b = t
	goto a
c:
	V = i(*B(p.Add(a, k[62])))
	if V != 0 {
		goto i
	}
	w = 1
	W = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, c, i(412), 4))), base.Ui32(w)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 9208, 4)))
	X = 8
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4)))))
	Z = Y & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), u(Z))
	aa = base.AtomicLoad32_8u(m, x, i(0))
	if aa != w {
		goto j
	}
	y = 0
	base.AtomicStore32_8(m, x, y, y)
j:
	z = 0
	ab = base.AtomicLoad32_8u(m, z, i(18565089))
	if ab == 1 {
		goto b
	}
	b = z
	goto a
i:
	ac = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(ac+544)), 0, 4)))
	*I(p.Add(a, v(u(l2))+12)) = e
	if e != 0 {
		al = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 456, 8)))
		*J(p.Add(a, v(u(l2))+16)) = al
		return l2
	}
	*J(p.Add(a, v(u(l2))+16)) = 0
	return l2
g:
	return 0
}
func Fn61425(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, y, z, A, h, C, D, c, E, l, F, n, G, o, H, q i
	var r, d, s, t, e, K, L, N, O, P, Q, R, w, g, x, S i
	var T, V, W, X, Y, Z, aa i
	var ab j
	_, _, _, _, _ = F, G, H, T, Z
	f = *I(p.Add(a, base.MemoryEA32(m, u(l0), 368, 372)))
	if f == 0 {
		goto a
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701376), 4)))))
	if u(y) < u(f) {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA32(m, 0, 18701332, 18701336)))
	h = A + f<<8 + -256
	if h == z {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA32(m, u(l0), 372, 376)))
	D = *I(p.Add(a, base.MemoryEA32(m, u(l0), 376, 380)))
	c = Fn61822(m, h, C, D, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA32(m, u(c), 528, 536))) = 0
	l = *I(p.Add(a, base.MemoryEA32(m, u(c), 3768, 3772)))
	if l == 0 {
		goto e
	}
	F = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l, i(840), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3768)) = 0
e:
	n = *I(p.Add(a, v(u(c))+3764))
	if n == 0 {
		goto f
	}
	G = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, n, i(568), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3764)) = 0
f:
	o = *I(p.Add(a, v(u(c))+3760))
	if o == 0 {
		goto g
	}
	H = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, o, i(728), 4))), base.Ui32(i(1))))
	*I(p.Add(a, v(u(c))+3760)) = 0
g:
	ab = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(c))+512)) = ab
	q = c + 1412
	r = l0 + 8
	if q == r {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+104))
	if 95 < u(d+-1) {
		goto h
	}
	*I(p.Add(a, v(u(c))+1508)) = d
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, q, r, d)
c:
	s = c + 1512
	t = l0 + 108
	if s == t {
		goto d
	}
	e = *I(p.Add(a, v(u(l0))+364))
	if 254 < u(e+-1) {
		goto i
	}
	*I(p.Add(a, v(u(c))+1768)) = e
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, s, t, e)
d:
	Fn61824(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(L+544), 0, 4))) = c
	N = *I(p.Add(a, k[63]))
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA32(m, u(O+376), 0, 4)))
	if N != P {
		Q = 0
		R = m.G0
		w = 16
		g = R - w
		m.G0 = g
		x = Fn9482(m, g, c+2164, 15)
		a = m.M
		*B(p.Add(a, base.MemoryEA32(m, u(x), 15, 16))) = b(Q)
		S = Fn9565(m)
		a = m.M
		T = Fn9567(m, S, x)
		a = m.M
		m.G0 = g + w
	}
	Fn62417(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
j:
	X = *I(p.Add(a, base.MemoryEA32(m, u(l0), 384, 388)))
	Y = *I(p.Add(a, v(u(l0))+380))
	Fn9058(m, l0)
	a = m.M
	Z = m.T0[Y].(func(*base.Module, i) i)(m, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	return 0
a:
	W = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(W+544), 0, 4))) = 0
	goto j
b:
	return 0
h:
	*I(p.Add(a, v(u(c))+1508)) = 0
	goto c
i:
	*I(p.Add(a, v(u(c))+1768)) = 0
	goto d
}
func Fn61478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, K, c, L, N, O, P, Q, l, R, d, S, T, r, V, f i
	var s, W, n, X, b, Y, Z, t, aa, w, ab, g, x, ac, h, e i
	var y, z, A, ad, ae, af, C, D, o, ag, E, F, G, H, ah, ai j
	var aj j
	q = 0
	K = m.G0
	c = K - 16
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691392, 1))))
	if L != 1 {
		e = q
		goto a
	}
	N = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700420, 1))))
	if O&1 == N {
		e = q
		goto a
	}
	P = 0
	Q = i(*B(p.Add(a, k[64])))
	if Q != 1 {
		goto c
	}
	l = 0
	R = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(R+544)), 0, 4)))
	if d == l {
		e = l
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 436, 1))))
	if S != 1 {
		e = l
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	T = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700421, 1))))
	if T == 1 {
		goto d
	}
	n = 2
	D = 0
e:
	X = i(*B(p.Add(a, k[65])))
	if X != 1 {
		h = n
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4)))
	if u(b) < u(d+1360) {
		goto f
	}
	Y = 0
	Z = *I(p.Add(a, k[66]))
	*I(p.Add(a, k[66])) = Z + 1
	e = Y
a:
	m.G0 = c + 16
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	e = l0
	goto a
c:
	aa = i(*B(p.Add(a, base.MemoryEA(m, 0, 18700421, 1))))
	if aa != 1 {
		h = P
		goto b
	}
	w = 0
	ab = m.G0
	g = ab - 16
	m.G0 = g
	x = Fn9115(m, w, 1, g+8)
	a = m.M
	if x == w {
		goto g
	}
	ac = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+28)), 0, 4))) = x
h:
	m.G0 = g + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aj = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = ai*1000000000 + aj
	h = 1
	goto b
d:
	r = 0
	V = m.G0
	f = V - 16
	m.G0 = f
	s = Fn9115(m, r, 1, f+8)
	a = m.M
	if s == r {
		goto i
	}
	W = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(W+28)), 0, 4))) = s
j:
	m.G0 = f + 16
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	af = j(*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	C = ae*1000000000 + af
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = C
	n = 3
	D = C
	goto e
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	z = 1000000000
	A = base.I64_div_u_s(y, z)
	*J(p.Add(a, u(c))) = A
	ad = y - A*z
	*U(p.Add(a, v(u(c))+8)) = u(ad)
	goto j
f:
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = o
	t = 4
	*I(p.Add(a, v(u(b))+24)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = o
	*J(p.Add(a, v(u(b))+56)) = D
	*I(p.Add(a, v(u(b))+48)) = 18700416
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = 65
	*J(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+80)) = 7
	*I(p.Add(a, v(u(b))+76)) = l2
	*I(p.Add(a, v(u(b))+72)) = l1
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	*J(p.Add(a, u(b))) = ag
	E = *J(p.Add(a, v(u(d))+456))
	*J(p.Add(a, v(u(b))+8)) = E
	*I(p.Add(a, v(u(d))+448)) = b + 136
	*J(p.Add(a, v(u(d))+456)) = E + 1
	h = n | t
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	F = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	G = 1000000000
	H = base.I64_div_u_s(F, G)
	*J(p.Add(a, u(c))) = H
	ah = F - H*G
	*U(p.Add(a, v(u(c))+8)) = u(ah)
	goto h
}
func Fn63121(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, Q, R, o, q, x, S, T, d, V, y, W, r, X, Y, z i
	var b, Z, A, e, aa, g, C, h, D, ab, E, ac, s, ad, ae, F i
	var c, af, G, f, H, ag, ah, ai, aj, K, ak, t, L, N, al, w i
	var am, an i
	var k, O, l, P j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	*I(p.Add(a, v(u(l0))+984)) = n
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 996, 4)))
	*I(p.Add(a, v(u(l0))+988)) = Q
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(R) <= u(n) {
		goto d
	}
	o = n
i:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(o)>>6)&67108860, i(18574988), 4)))))
	if q == 0 {
		goto d
	}
	x = o & 255
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	if u(S) <= u(x) {
		goto d
	}
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	d = T + x*3904
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if V&3 != 2 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1000, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if W == 0 {
		goto j
	}
	r = y + 40
	k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	X = base.B2i32(k == 0)
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if Y != 1 {
		goto k
	}
	b = X ^ 1
e:
	Z = *I(p.Add(a, v(u(r))+8))
	switch Z {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
		A = 0
	}
q:
	e = A
b:
	if e == 0 {
		goto a
	}
j:
	aa = *I(p.Add(a, v(u(l0))+988))
	g = aa
r:
	C = 136
	h = g*C + (d + 544) + C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4)))
	if D != d+680 {
		goto s
	}
	if g == 0 {
		goto g
	}
a:
	N = 0
	*I(p.Add(a, v(u(l0))+988)) = N
	al = *I(p.Add(a, v(u(l0))+984))
	w = al + 1
	*I(p.Add(a, v(u(l0))+984)) = w
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(18574848), 4)))))
	if u(w) < u(am) {
		o = w
		goto i
	}
d:
	*I(p.Add(a, v(u(l0))+988)) = 0
	an = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+984)) = an + 1
	return 137
k:
	z = -1
	if k == 0 {
		b = z
		goto e
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if v(k) < v(O) {
		b = z
		goto e
	}
	b = base.B2i32(v(O) < v(k))
	goto e
o:
	A = base.B2i32(0 < b)
	goto q
p:
	e = i(u(b) >> 31)
	goto b
n:
	e = base.B2i32(b < 1)
	goto b
m:
	e = base.B2i32(-1 < b)
	goto b
l:
	e = base.B2i32(b == 0)
	goto b
g:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 80, 4)))
	if ab == 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+1000))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if u(ac) < 2 {
		goto t
	}
	s = E + 64
	l = *J(p.Add(a, v(u(h))+8))
	ad = base.B2i32(l == 0)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 1))))
	if ae != 1 {
		goto u
	}
	c = ad ^ 1
f:
	af = *I(p.Add(a, v(u(s))+8))
	switch af {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	default:
		G = 0
	}
A:
	f = G
c:
	if f == 0 {
		t = g
		goto h
	}
t:
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	ag = Fn63115(m, l0, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto B
	}
	if ag != 0 {
		goto C
	}
	if H&3 == 2 {
		goto D
	}
C:
	ai = *I(p.Add(a, v(u(l0))+988))
	t = ai
h:
	L = t + 1
	*I(p.Add(a, v(u(l0))+988)) = L
	g = L
	goto r
s:
	if u(D) <= u(h) {
		goto a
	}
	goto g
u:
	F = -1
	if l == 0 {
		c = F
		goto f
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	if v(l) < v(P) {
		c = F
		goto f
	}
	c = base.B2i32(v(P) < v(l))
	goto f
y:
	G = base.B2i32(0 < c)
	goto A
z:
	f = i(u(c) >> 31)
	goto c
x:
	f = base.B2i32(c < 1)
	goto c
w:
	f = base.B2i32(-1 < c)
	goto c
v:
	f = base.B2i32(c == 0)
	goto c
D:
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	K = *I(p.Add(a, v(u(l0))+988))
	if H != aj {
		t = K
		goto h
	}
	*I(p.Add(a, v(u(l0))+996)) = K + 1
	ak = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+992)) = ak
	return 0
B:
	return 0
}
func Fn63154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b, f, r, c, aj, ak, C, g, s, D, al, am, an, E, F i
	var ao, ap, G, aq, ar, as, at, H, K, e i
	var d, L, h, N, t, O, P, w, l, n, x, Q, R, au, S, y j
	var T, av, V, W, z, X, Y, A, Z, aa, ab, aw, ac, ax, ad, ae j
	var ay, B, af, ag, o, ah, az, q j
	ai = m.G0
	b = ai - 48
	m.G0 = b
	f = 134
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	if u(c) < u(r) {
		e = f
		goto a
	}
	aj = *I(p.Add(a, k[67]))
	if u(r+aj*320) <= u(c) {
		e = f
		goto a
	}
	ak = base.I32_rem_u_s(c-r, i(320))
	if c == 0 {
		e = f
		goto a
	}
	if ak != 0 {
		e = f
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = d
	L = -1
	*J(p.Add(a, v(u(b))+24)) = L
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	if h == d {
		w = d
		l = L
		n = d
		x = d
		goto d
	}
	*J(p.Add(a, v(u(b))+8)) = h
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8)))
	*J(p.Add(a, v(u(b))+16)) = N
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	if t == -1 {
		goto e
	}
	*J(p.Add(a, v(u(b))+24)) = t
e:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 8)))
	*J(p.Add(a, v(u(b))+32)) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = P
	w = P
	l = t
	n = O
	x = N
d:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	if Q == 0 {
		X = w
		Y = l
		A = n
		Z = x
		aa = h
		goto f
	}
	R = Q + h
	*J(p.Add(a, v(u(b))+8)) = R
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	S = au + x
	*J(p.Add(a, v(u(b))+16)) = S
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 152, 8)))
	if v(l) <= v(y) {
		T = l
		goto g
	}
	*J(p.Add(a, v(u(b))+24)) = y
	T = y
g:
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	V = av + w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = V
	W = *J(p.Add(a, v(u(l1))+160))
	if v(W) < v(n) {
		goto h
	}
	z = W
i:
	*J(p.Add(a, v(u(b))+32)) = z
	X = V
	Y = T
	A = z
	Z = S
	aa = R
f:
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	if ab == 0 {
		goto j
	}
	*J(p.Add(a, v(u(b))+8)) = ab + aa
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	*J(p.Add(a, v(u(b))+16)) = aw + Z
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	if v(Y) <= v(ac) {
		goto k
	}
	*J(p.Add(a, v(u(b))+24)) = ac
k:
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = ax + X
	ad = *J(p.Add(a, v(u(l1))+200))
	if v(ad) < v(A) {
		goto l
	}
	ae = ad
m:
	*J(p.Add(a, v(u(b))+32)) = ae
j:
	C = l1 + 4
	ay = *J(p.Add(a, v(u(l1))+16))
	g = b + 8
	s = c + 24
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	if al != 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = s
b:
	G = 128
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = ay
	B = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = B
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s+G)), 0, 4)))
	*I(p.Add(a, v(u(l0))+44)) = aq
	if B == 0 {
		goto c
	}
	af = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if v(ag) < v(af) {
		goto c
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = o * ag
	*J(p.Add(a, v(u(l0))+72)) = o * af
	ah = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, v(u(l0))+64)) = o * ah
	az = base.I64_div_u_s(ah, B)
	*J(p.Add(a, v(u(l0))+80)) = o * az
p:
	if D&3 != 2 {
		K = 134
		goto q
	}
	as = 0
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	if D == at {
		goto r
	}
	H = 134
s:
	K = H
q:
	e = K
a:
	m.G0 = b + 48
	return e
h:
	z = n
	goto i
l:
	ae = A
	goto m
n:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	an = Fn27273(m)
	a = m.M
	E = *I(p.Add(a, v(u(c))+156))
	if u(an+-1) < u(am) {
		goto t
	}
	F = s
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = F
	if E == 0 {
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+164))
	ap = Fn27273(m)
	a = m.M
	if u(ap+-1) < u(ao) {
		G = 136
		goto o
	}
	goto b
t:
	F = E
	goto u
c:
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = q
	goto p
r:
	H = as
	goto s
}
func Fn63372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, K, L, N, O, f, g, h, P, Q, R, S, T, U, V i
	var W, k, X, Y, Z, aa, ab, l, n, o, ac, ad, ae, af, ag, ah i
	var ai, aj, q, ak, al, am, an, ao, r, s, t, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, w, x i
	var y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, z, A, C, aT i
	var aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, d, D, E, e, F, G j
	_, _, _, _, _ = N, aa, an, az, aD
	H = m.G0
	c = H - 16
	m.G0 = c
	switch l1 {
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
	default:
	}
a:
	m.G0 = c + 16
	return
i:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if e == 0 {
		goto j
	}
	F = 1000000
	G = base.I64_div_u_s(e, F)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = e - G*F
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 144, 4)))
	m.T0[aR].(func(*base.Module, i, i))(m, l2, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
h:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if d == 0 {
		goto k
	}
	D = 1000000
	E = base.I64_div_u_s(d, D)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = d - E*D
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 144, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, l2, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
g:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, j, i) i)(m, l2, a3, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
f:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 32, 4)))
	az = m.T0[ay].(func(*base.Module, i, j, i) i)(m, l2, a2, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto a
e:
	if l3 == 0 {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	ak = Fn9478(m, q)
	a = m.M
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 4)))
	an = m.T0[am].(func(*base.Module, i, i, i, i) i)(m, l2, q, ak, 16044356)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto a
d:
	if l3 == 0 {
		goto m
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	X = Fn9478(m, k)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 24, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i) i)(m, l2, k, X, 16044356)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto a
c:
	if l3 == 0 {
		goto n
	}
	a1 = j(*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, j, i) i)(m, l2, a1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
n:
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if g == f {
		goto o
	}
	h = g + f
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	R = P | Q
	*B(p.Add(a, u(h))) = b(R)
p:
	goto a
b:
	return
o:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if S != 1 {
		goto q
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(T)
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+384)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = W
q:
	goto p
m:
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if n == l {
		goto r
	}
	o = n + l
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	ae = ac | ad
	*B(p.Add(a, u(o))) = b(ae)
s:
	goto a
r:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if af != 1 {
		goto t
	}
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(ag)
	ah = m.G1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = aj
t:
	goto s
l:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if s == r {
		goto u
	}
	t = s + r
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	ar = ap | aq
	*B(p.Add(a, u(t))) = b(ar)
v:
	goto a
u:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if as != 1 {
		goto w
	}
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(at)
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = aw
w:
	goto v
k:
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if x == w {
		goto x
	}
	y = x + w
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	aK = aI | aJ
	*B(p.Add(a, u(y))) = b(aK)
y:
	goto a
x:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if aL != 1 {
		goto z
	}
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(aM)
	aN = m.G1
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+384)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = aP
z:
	goto y
j:
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if A == z {
		goto A
	}
	C = A + z
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	aV = aT | aU
	*B(p.Add(a, u(C))) = b(aV)
B:
	goto a
A:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if aW != 1 {
		goto C
	}
	aX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(aX)
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = a0
C:
	goto B
}
func Fn64062(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, P, Q, x, l, n, y, R, S, d, T, z, V, W, X, Y i
	var Z, aa, A, ab, f, ac, C, ad, o, c, D, ae, af, ag, ah, E i
	var F, ai, e, G, q, H, aj, ak, J, K, al, g, am, L, r, an i
	var ao, ap, s, aq, h, ar, N, as, t, O, at, w, au, av i
	_, _ = ac, ar
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297584, 4)))
	*I(p.Add(a, v(u(l0))+v(k[68]))) = j
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297588, 4)))
	*I(p.Add(a, v(u(l0))+v(k[69]))) = P
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(Q) <= u(j) {
		goto b
	}
	x = l0 + 64
	l = j
g:
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(l)>>5)&134217724, i(18541104), 4)))))
	if n == 0 {
		goto b
	}
	y = l & 127
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(R) <= u(y) {
		goto b
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	d = S + y*896
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if T&3 != 2 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297592, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, z, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto a
	}
	Z = Fn62192(m, l0+24, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[69])))
	ab = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	C = f
i:
	if u(C) <= u(A) {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	o = x
k:
	if o == 0 {
		goto a
	}
	c = o + A*1056
l:
	D = *I(p.Add(a, v(u(l0))+v(k[70])))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 16, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, D, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == 0 {
		goto d
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	F = 134
	ai = Fn63356(m, l0+296112, d)
	a = m.M
	if ai != 0 {
		r = F
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	q = G
n:
	*I(p.Add(a, v(u(l0))+v(k[71]))) = q
	H = l0 + 296472
	if e == 0 {
		J = q
		goto o
	}
	if e == 0 {
		goto p
	}
	aj = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, H, aj, e)
p:
	ak = *I(p.Add(a, v(u(l0))+v(k[71])))
	J = ak
o:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(K)
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1048, 4)))
	g = *I(p.Add(a, v(u(c))+1036))
	if g == K {
		goto f
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+296544, c+8, g)
f:
	*I(p.Add(a, v(u(l0))+v(k[72]))) = al
	*I(p.Add(a, v(u(l0))+v(k[73]))) = g
	if E&3 != 2 {
		r = F
		goto e
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if E == am {
		goto q
	}
	L = 134
r:
	r = L
e:
	if r != 0 {
		goto d
	}
	an = *I(p.Add(a, v(u(l0))+v(k[68])))
	*I(p.Add(a, v(u(l0))+v(k[74]))) = an
	ao = *I(p.Add(a, v(u(l0))+v(k[69])))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = ao + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[69]))) = 0
	av = *I(p.Add(a, v(u(l0))+v(k[68])))
	*I(p.Add(a, v(u(l0))+v(k[68]))) = av + 1
	return 137
a:
	O = 0
	*I(p.Add(a, v(u(l0))+v(k[69]))) = O
	at = *I(p.Add(a, v(u(l0))+v(k[68])))
	w = at + 1
	*I(p.Add(a, v(u(l0))+v(k[68]))) = w
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(18540964), 4)))))
	if u(w) < u(au) {
		l = w
		goto g
	}
	goto b
c:
	return 0
h:
	C = ab
	goto i
j:
	o = ad
	goto k
d:
	ap = *I(p.Add(a, v(u(l0))+v(k[69])))
	s = ap + 1
	*I(p.Add(a, v(u(l0))+v(k[69]))) = s
	aq = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	ar = base.B2i32(h < 0)
	if h < 0 {
		goto s
	}
	N = h
t:
	if u(N) <= u(s) {
		goto a
	}
	as = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto u
	}
	t = x
v:
	if t != 0 {
		c = t + s*1056
		goto l
	}
	goto a
m:
	q = e
	goto n
q:
	L = 0
	goto r
s:
	N = aq
	goto t
u:
	t = as
	goto v
}
func Fn64079(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, R, S, x, n, o, y, T, V, c, W, z, X, Y, Z, aa i
	var ab, ac, A, ad, f, ae, C, af, q, d, D, ag, ah, ai, aj, E i
	var F, G, g, e, H, r, J, ak, al, K, L, am, h, an, N, O i
	var ao, ap, aq, s, ar, j, as, P, at, t, Q, au, w, av, aw i
	_, _ = ae, as
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297484, 4)))
	*I(p.Add(a, v(u(l0))+v(k[76]))) = l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297488, 4)))
	*I(p.Add(a, v(u(l0))+v(k[77]))) = R
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(S) <= u(l) {
		goto b
	}
	x = l0 + 64
	n = l
g:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>5)&134217724, i(18542488), 4)))))
	if o == 0 {
		goto b
	}
	y = n & 127
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(T) <= u(y) {
		goto b
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = V + y*768
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if W&3 != 2 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297492, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, z, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		goto a
	}
	ab = Fn62190(m, l0+24, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[77])))
	ad = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	ae = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	C = f
i:
	if u(C) <= u(A) {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	q = x
k:
	if q == 0 {
		goto a
	}
	d = q + A*1056
l:
	D = *I(p.Add(a, v(u(l0))+v(k[78])))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, D, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto e
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	F = l0 + 296112
	G = c + 440
	if F == G {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4)))
	if 254 < u(g+-1) {
		goto m
	}
	*I(p.Add(a, v(u(l0))+v(k[79]))) = g
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, F, G, g)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = 64
	if u(e) < u(H) {
		goto n
	}
	r = H
o:
	*I(p.Add(a, v(u(l0))+v(k[80]))) = r
	J = l0 + 296372
	if e == 0 {
		K = r
		goto p
	}
	if e == 0 {
		goto q
	}
	ak = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, J, ak, e)
q:
	al = *I(p.Add(a, v(u(l0))+v(k[80])))
	K = al
p:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J+K)), 0, 1))) = b(L)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	h = *I(p.Add(a, v(u(d))+1036))
	if h == L {
		goto f
	}
	if h == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+296444, d+8, h)
f:
	*I(p.Add(a, v(u(l0))+v(k[81]))) = am
	*I(p.Add(a, v(u(l0))+v(k[82]))) = h
	if E&3 != 2 {
		O = 134
		goto r
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if E == an {
		goto s
	}
	N = 134
t:
	O = N
r:
	if O != 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+v(k[76])))
	*I(p.Add(a, v(u(l0))+v(k[83]))) = ao
	ap = *I(p.Add(a, v(u(l0))+v(k[77])))
	*I(p.Add(a, v(u(l0))+v(k[84]))) = ap + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[77]))) = 0
	aw = *I(p.Add(a, v(u(l0))+v(k[76])))
	*I(p.Add(a, v(u(l0))+v(k[76]))) = aw + 1
	return 137
a:
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[77]))) = Q
	au = *I(p.Add(a, v(u(l0))+v(k[76])))
	w = au + 1
	*I(p.Add(a, v(u(l0))+v(k[76]))) = w
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18542348), 4)))))
	if u(w) < u(av) {
		n = w
		goto g
	}
	goto b
c:
	return 0
h:
	C = ad
	goto i
j:
	q = af
	goto k
e:
	aq = *I(p.Add(a, v(u(l0))+v(k[77])))
	s = aq + 1
	*I(p.Add(a, v(u(l0))+v(k[77]))) = s
	ar = *I(p.Add(a, v(u(l0))+68))
	j = *I(p.Add(a, v(u(l0))+60))
	as = base.B2i32(j < 0)
	if j < 0 {
		goto u
	}
	P = j
v:
	if u(P) <= u(s) {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+64))
	if j < 0 {
		goto w
	}
	t = x
x:
	if t != 0 {
		d = t + s*1056
		goto l
	}
	goto a
m:
	*I(p.Add(a, v(u(l0))+v(k[79]))) = 0
	goto d
n:
	r = e
	goto o
s:
	N = 0
	goto t
u:
	P = ar
	goto v
w:
	t = at
	goto x
}
func Fn64114(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, R, S, x, n, o, y, T, V, c, W, z, X, Y, Z, aa i
	var ab, ac, A, ad, f, ae, C, af, q, d, D, ag, ah, ai, aj, E i
	var F, G, g, e, H, r, J, ak, al, K, L, am, h, an, N, O i
	var ao, ap, aq, s, ar, j, as, P, at, t, Q, au, w, av, aw i
	_, _ = ae, as
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297324, 4)))
	*I(p.Add(a, v(u(l0))+v(k[85]))) = l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297328, 4)))
	*I(p.Add(a, v(u(l0))+v(k[86]))) = R
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(S) <= u(l) {
		goto b
	}
	x = l0 + 64
	n = l
g:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>5)&134217724, i(18541796), 4)))))
	if o == 0 {
		goto b
	}
	y = n & 127
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(T) <= u(y) {
		goto b
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = V + y*576
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if W&3 != 2 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297332, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, z, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		goto a
	}
	ab = Fn62186(m, l0+24, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[86])))
	ad = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	ae = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	C = f
i:
	if u(C) <= u(A) {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto j
	}
	q = x
k:
	if q == 0 {
		goto a
	}
	d = q + A*1056
l:
	D = *I(p.Add(a, v(u(l0))+v(k[87])))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, D, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto e
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	F = l0 + 296112
	G = c + 440
	if F == G {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if 95 < u(g+-1) {
		goto m
	}
	*I(p.Add(a, v(u(l0))+v(k[88]))) = g
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, F, G, g)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = 64
	if u(e) < u(H) {
		goto n
	}
	r = H
o:
	*I(p.Add(a, v(u(l0))+v(k[89]))) = r
	J = l0 + 296212
	if e == 0 {
		K = r
		goto p
	}
	if e == 0 {
		goto q
	}
	ak = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, J, ak, e)
q:
	al = *I(p.Add(a, v(u(l0))+v(k[89])))
	K = al
p:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J+K)), 0, 1))) = b(L)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	h = *I(p.Add(a, v(u(d))+1036))
	if h == L {
		goto f
	}
	if h == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+296284, d+8, h)
f:
	*I(p.Add(a, v(u(l0))+v(k[90]))) = am
	*I(p.Add(a, v(u(l0))+v(k[91]))) = h
	if E&3 != 2 {
		O = 134
		goto r
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if E == an {
		goto s
	}
	N = 134
t:
	O = N
r:
	if O != 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+v(k[85])))
	*I(p.Add(a, v(u(l0))+v(k[92]))) = ao
	ap = *I(p.Add(a, v(u(l0))+v(k[86])))
	*I(p.Add(a, v(u(l0))+v(k[93]))) = ap + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[86]))) = 0
	aw = *I(p.Add(a, v(u(l0))+v(k[85])))
	*I(p.Add(a, v(u(l0))+v(k[85]))) = aw + 1
	return 137
a:
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[86]))) = Q
	au = *I(p.Add(a, v(u(l0))+v(k[85])))
	w = au + 1
	*I(p.Add(a, v(u(l0))+v(k[85]))) = w
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18541656), 4)))))
	if u(w) < u(av) {
		n = w
		goto g
	}
	goto b
c:
	return 0
h:
	C = ad
	goto i
j:
	q = af
	goto k
e:
	aq = *I(p.Add(a, v(u(l0))+v(k[86])))
	s = aq + 1
	*I(p.Add(a, v(u(l0))+v(k[86]))) = s
	ar = *I(p.Add(a, v(u(l0))+68))
	j = *I(p.Add(a, v(u(l0))+60))
	as = base.B2i32(j < 0)
	if j < 0 {
		goto u
	}
	P = j
v:
	if u(P) <= u(s) {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+64))
	if j < 0 {
		goto w
	}
	t = x
x:
	if t != 0 {
		d = t + s*1056
		goto l
	}
	goto a
m:
	*I(p.Add(a, v(u(l0))+v(k[88]))) = 0
	goto d
n:
	r = e
	goto o
s:
	N = 0
	goto t
u:
	P = ar
	goto v
w:
	t = at
	goto x
}
func Fn64385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, e, w, E, d, F, h, c, j, G, f, x, y, H, g, z i
	var k, J, q, A, l, K, r, C, s, n, L, o, N, t, O, P i
	var Q, R, S i
	D = m.G0
	e = D - 16
	m.G0 = e
	w = l0 + 20
	Fn8044(m, w)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn64392(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	f = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + f<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	g = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z != d {
		g = z
		goto j
	}
	if g == l0+8 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	q = k & (c + -1)
c:
	if q == f {
		goto d
	}
k:
	A = *I(p.Add(a, u(d)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	r = l & (c + -1)
e:
	if r == f {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	s = *I(p.Add(a, u(d)))
	if s == C {
		t = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == f {
		t = s
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = g
	N = *I(p.Add(a, u(d)))
	t = N
f:
	*I(p.Add(a, u(g))) = t
	*I(p.Add(a, u(d))) = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = O + -1
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(P)
	*I(p.Add(a, v(u(e))+8)) = l0
	*I(p.Add(a, v(u(e))+4)) = d
	Fn64389(m, e+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	Fn8045(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
	m.G0 = e + 16
	return
a:
	return
i:
	if u(h) < u(c) {
		f = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	f = G
	goto b
l:
	if u(k) < u(c) {
		q = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	q = J
	goto c
n:
	if u(l) < u(c) {
		r = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	r = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn65478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, n, c, o, e, q, r, s, t, f, g, h, k, l, w i
	var x, y j
	d = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(d)
	*I(p.Add(a, v(u(c))+8)) = l0
	if l3 == d {
		goto b
	}
	Fn65468(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = Fn65479(m, l0, l1, l2, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = q
b:
	m.G0 = c + 16
	return
a:
	t = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 0 {
		goto d
	}
	Fn65470(m, g, h)
	a = m.M
	k = *I(p.Add(a, u(f)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	Fn9018(m, l, w-l)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return
c:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn65479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, P, c, e, d, Q, o, q, r, R, S, s, t, T, U, V i
	var w, x, y, z, A, W, X, l, Y, f, Z, aa, C, ab, D, h i
	var E, ac, n, ad, g, ae, af, F, ag, G, k, H, K, ah, L, N i
	var ai, aj j
	O = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l3
	*I(p.Add(a, v(u(c))+20)) = l3
	*B(p.Add(a, v(u(c))+16)) = b(O)
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, v(u(c))+12)) = c + 24
	*I(p.Add(a, v(u(c))+8)) = c + 20
	e = l1
	d = l3
d:
	if e == l2 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(d))) = Q
	o = d + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	R = base.I32_div_s(r-q, i(84))
	Fn65478(m, o, q, r, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	T = base.I32_div_s(t-s, i(84))
	Fn65478(m, d+16, s, t, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	K = 28
	base.MemoryCopy(m, d+K, e+K, i(56))
	ah = *I(p.Add(a, v(u(c))+24))
	L = 84
	N = ah + L
	*I(p.Add(a, v(u(c))+24)) = N
	e = e + L
	d = N
	goto d
e:
	ac = 1
	*B(p.Add(a, v(u(c))+16)) = b(ac)
	n = c + 4
	ad = m.G0
	g = ad - 16
	m.G0 = g
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(n))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, v(u(n))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if F == G {
		goto b
	}
	k = F
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = k + -68
	Fn65430(m, g+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = k + -80
	Fn65430(m, g+12)
	a = m.M
	H = k + -84
	if H != G {
		k = H
		goto g
	}
b:
	m.G0 = g + 16
	m.G0 = c + 32
	return d
a:
	X = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 4
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ab = *I(p.Add(a, v(u(l))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if C == D {
		goto c
	}
	h = C
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = h + -68
	Fn65430(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = h + -80
	Fn65430(m, f+12)
	a = m.M
	E = h + -84
	if E != D {
		h = E
		goto h
	}
c:
	m.G0 = f + 16
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
f:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	w = c + 28
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto i
	}
	Fn65470(m, x, y)
	a = m.M
	z = *I(p.Add(a, u(w)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, A, W-A)
	a = m.M
i:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
}
func Fn66357(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, t, w, x, f, y, H, z, k, c, g, A, d, h i
	var B, l, J, n, C, D, e, K, L, N, O, P, Q, o, q, E i
	var r, s, R, S, T i
	var U j
	F = m.G0
	b = F - 16
	m.G0 = b
	Fn66449(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = (w - t) >> 2
	if x == 0 {
		goto c
	}
	f = t
	y = x
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H != l1 {
		goto h
	}
	k = f
i:
	if k != 0 {
		goto j
	}
	c = w
k:
	g = *I(p.Add(a, v(u(l0))+8))
	if c != g {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(A) <= u(c) {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	s = g + 4
d:
	*I(p.Add(a, v(u(l0))+8)) = s
l:
	Fn66458(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto n
	}
	if c == g {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 505420
	*I(p.Add(a, v(u(b))+8)) = 3
	*I(p.Add(a, v(u(b))+4)) = 215
	Fn66359(m, b+8, b+12, b+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = 0
	goto i
h:
	z = y + -1
	if z != 0 {
		f = f + 4
		y = z
		goto g
	}
	goto c
j:
	c = k
	goto k
m:
	d = *I(p.Add(a, v(u(l0))+4))
	h = c - d
	B = h >> 2
	l = B + 1
	if u(l) < 1073741824 {
		goto p
	}
	Fn66358(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto e
f:
	q = o + h
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = l1
	E = q - B<<2
	if h == 0 {
		goto q
	}
	base.MemoryCopy(m, E, d, h)
q:
	*I(p.Add(a, v(u(l0))+12)) = o + e<<2
	r = q + 4
	*I(p.Add(a, v(u(l0))+8)) = r
	*I(p.Add(a, v(u(l0))+4)) = E
	if d == 0 {
		s = r
		goto d
	}
	Fn9018(m, d, n)
	a = m.M
	s = r
	goto d
b:
	O = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn66458(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto r
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
p:
	n = A - d
	C = n >> 1
	if u(l) < u(C) {
		goto s
	}
	D = l
t:
	if u(n) < 2147483644 {
		goto u
	}
	e = 1073741823
v:
	if e == 0 {
		o = 0
		goto f
	}
	if u(e) < 1073741824 {
		goto w
	}
	Fn9770(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto e
s:
	D = C
	goto t
u:
	e = D
	goto v
w:
	L = Fn9012(m, e<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = L
	goto f
r:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = b + 16
	return
}
func Fn66487(m *base.Module, l0 int32) {
	a := m.M
	var H, b, K, r, s, t, h, d, w, k, l, x, e, y, L, z i
	var N, O, f, n, A, B, C i
	var g, D, c, o, P, Q, E, q, F, R, G j
	H = m.G0
	b = H - 48
	m.G0 = b
	K = m.G4
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *J(p.Add(a, u(l0)))
	if g == 0 {
		goto f
	}
	if 0 < g {
		goto b
	}
g:
	m.G0 = b + 48
	return
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = 2147483647
	*I(p.Add(a, v(u(b))+32)) = -1
	s = b + 24
	D = *J(p.Add(a, v(u(b))+32))
	if D == g {
		goto h
	}
	t = base.B2i32(D < g)
i:
	if t != 0 {
		goto j
	}
	h = l0
k:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = d
	c = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(b))+16)) = c
	if d == -1 {
		goto l
	}
	if -1 < c {
		k = d
		o = c
		goto c
	}
	w = d + 3
	if 4000000000 <= u(w) {
		goto m
	}
	k = w
	o = c
c:
	*J(p.Add(a, v(u(b))+32)) = o
	l = i(u(k) >> 2)
d:
	*I(p.Add(a, v(u(b))+40)) = l
n:
	x = b + 32
	e = 0
	y = Fn9093(m, e, e, x, x)
	a = m.M
	if y == e {
		z = e
		goto o
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = y
	z = -1
o:
	if z == 0 {
		goto p
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if N == 27 {
		goto n
	}
p:
	O = *I(p.Add(a, u(s)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = O
	P = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = P
	f = *I(p.Add(a, v(u(l0))+8))
	if f == -1 {
		goto a
	}
	n = *I(p.Add(a, v(u(b))+8))
	if n != -1 {
		goto q
	}
	Q = *J(p.Add(a, u(b)))
	E = Q >> 63
	*U(p.Add(a, u(l0))) = u(E)
	*I(p.Add(a, v(u(l0))+4)) = base.I32_wrap_i64(E) ^ -2147483648
r:
	*I(p.Add(a, v(u(l0))+8)) = -1
a:
	goto e
f:
	if r == 0 {
		goto g
	}
	goto b
h:
	t = base.B2i32(r != 0)
	goto i
j:
	h = b + 32
	goto k
l:
	if c < 0 {
		goto s
	}
	*J(p.Add(a, v(u(b))+32)) = 9223372036854775807
	l = 999999999
	goto d
m:
	k = d + 294967299
	o = c + 1
	goto c
s:
	*J(p.Add(a, v(u(b))+32)) = j(-9223372036854775807 - 1)
	l = 0
	goto d
q:
	q = *J(p.Add(a, u(l0)))
	F = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = q - F
	if u(n) <= u(f) {
		A = f
		goto t
	}
	R = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = R + -1
	A = f + -294967296
t:
	*I(p.Add(a, v(u(l0))+8)) = A - n
	G = *J(p.Add(a, u(l0)))
	if -1 < F {
		goto u
	}
	if q <= G {
		goto a
	}
	B = -1
	C = 2147483647
v:
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(l0))) = B
	goto r
u:
	if G <= q {
		goto a
	}
	B = 0
	C = -2147483648
	goto v
}
