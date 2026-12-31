package p254

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p253"
	"sync/atomic"
	p "unsafe"
)

func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, f, l, n, o, q, r, s, t, g, w, h, x, y i
	var z, A, b, d, B, j i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		goto c
	}
	if l2 != 0 {
		c = l2
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = k
d:
	f = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	n = *I(p.Add(a, v(u(l0))+2324))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, l, e, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn614(m, l0, f, q, 532120, 569)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s < 1 {
		j = f
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c != g {
		b = c
		d = g
		goto a
	}
	*I(p.Add(a, v(u(l1))+20)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2404, 4)))
	*I(p.Add(a, v(u(l0))+2404)) = w + 1
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 0
g:
	j = 1
e:
	return j
a:
	*I(p.Add(a, v(u(l1))+20)) = d - b
	if d == b {
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(l1))+24)) = B + b
	goto g
c:
	if l2 == 0 {
		goto h
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if l2 != h {
		b = l2
		d = h
		goto a
	}
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Fn3734(m, x, 532120, 579)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*I(p.Add(a, v(u(l1))+16)) = 0
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2404, 4)))
		*I(p.Add(a, v(u(l0))+2404)) = z + 1
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		b = l2
		d = A
		goto a
	}
b:
	return 0
}
func Fn889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, k, w, l, e, n, o, q, c, r, s, f, x, y, g i
	var z, d, A, C, h, D, E, F, G, j i
	t = m.G0
	b = t - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(k) < 2 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = k + -2
	w = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = w + 2
	l = b + 8
	e = 0
	n = *I(p.Add(a, v(u(l1))+4))
	if n == e {
		f = e
		goto b
	}
	o = n + -1
	q = *I(p.Add(a, u(l1)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u(o) < u(c) {
		f = e
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = o - c
	r = 1
	s = q + r
	*I(p.Add(a, u(l1))) = s + c
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = c
	*I(p.Add(a, u(l))) = s
	f = r
b:
	if f != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522379, 1369, 26318)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 50, 159, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = g
c:
	m.G0 = b + 16
	return j
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(d) < 256 {
		goto f
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522379, 1375, 26318)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, 47, 404, h, h)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		j = h
		goto c
	}
a:
	return 0
f:
	if d == 0 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	F = *I(p.Add(a, v(u(b))+8))
	base.MemoryCopy(m, E, F, d)
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 256, 4))) = d
	j = 1
	goto c
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, x, d, y, b, z, A, C, e, D, E, f, F, c, g i
	var h, G, k, l, n, o, H, K, L, N, O, P, Q, q, r, s i
	var R, S j
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 29, 1))))
	if t&2 == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 525595, 221, 373579)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 32, 126, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	return -1
e:
	if l2 == 0 {
		goto f
	}
	P = *I(p.Add(a, u(b)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	base.MemoryCopy(m, Q+f, l1, l2)
f:
	q = *I(p.Add(a, v(u(b))+4))
	r = *I(p.Add(a, u(b)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = R
	s = 8
	S = *J(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+s)), 0, 8))) = S
	return l2
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	z = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(l0))+28)) = z & -16
	if l2 != 0 {
		goto g
	}
	return 0
a:
	return 0
g:
	if l1 != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 525595, 228, 373579)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 32, 786690, e, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if l0 == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+20))
	if F == 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+40))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	G = *I(p.Add(a, u(c)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if h == k {
		goto b
	}
	l = *I(p.Add(a, u(g)))
	if l == 0 {
		goto i
	}
	base.MemoryCopy(m, k, h, l)
i:
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = K
b:
	L = *I(p.Add(a, u(b)))
	N = Fn1493(m, L, f+l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn1426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, z, l, A, n, B, f, o, C, q, D, r j
	var b, c, g, h, e, k, s, t, w, x, y i
	if 1 <= l2 {
		d = base.I64_extend_i32_u(l3)
		b = l0
		c = l1
		g = l2
		h = 0
		for {
			if 3 < u(g) {
				A = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
				n = A*d + base.I64_extend_i32_u(h)
				*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = u(n)
				s = 4
				B = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))))
				f = 32
				o = B*d + j(v(n)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4))) = u(o)
				t = 8
				C = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 4))))
				q = C*d + j(v(o)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+t)), 0, 4))) = u(q)
				w = 12
				D = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+w)), 0, 4))))
				r = D*d + j(v(q)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 4))) = u(r)
				x = 16
				b = b + x
				c = c + x
				g = g + -4
				h = base.I32_wrap_i64(j(v(r) >> (uint(f) % 64)))
				continue
			}
			break
			break
		}
		e = 0
		k = h
		for {
			if l2&3<<2 == e {
				y = k
				break
			}
			z = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))))
			l = z*d + base.I64_extend_i32_u(k)
			*U(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = u(l)
			e = e + 4
			k = base.I32_wrap_i64(j(v(l) >> 32))
			continue
			break
		}
	} else {
		y = 0
	}
	return y
}
func Fn1478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, b, B, C, k, l, n, o, q, D, r, E, s, t i
	var w, x, d, e, f, g, y, z, F, A i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = base.I32_div_s(l2, i(32))
	if c < h {
		goto a
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = j
b:
	A = 1
c:
	return A
a:
	b = h - c
	if l0 == l1 {
		goto d
	}
	B = Fn1370(m, l0, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if B == 0 {
		A = 0
		goto c
	}
d:
	k = 0
	l = 31
	n = (k - l2) & l
	o = k - n
	q = l2 & l
	D = *I(p.Add(a, u(l1)))
	r = D + c<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = 1
	if t < b {
		goto f
	}
	w = t
g:
	x = w + -1
	d = x
	e = E
	f = s
	g = r + 4
h:
	if d == 0 {
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = i(u(e)>>(uint(q)%32)) | y<<(uint(n)%32)&(i(u(o)>>8)|o)
	z = 4
	d = d + -1
	e = y
	f = f + z
	g = g + z
	goto h
e:
	return 0
f:
	w = b
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(s+x<<2)), 0, 4))) = i(u(e) >> (uint(q) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = F
	goto b
}
func Fn1550(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.M
	var l, d, n, f, a, o, q, b, x, r, s, g, h, j, c, t i
	var e, w i
	l = 2147483647
	if u(l0) < u(l) {
		goto c
	}
	d = l
d:
	n = *I(p.Add(k, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = n & 10519
	if f == n {
		goto e
	}
	a = f | 8192
f:
	if a&1 == 0 {
		b = a
		goto g
	}
	if u(d+-48) < 10 {
		goto h
	}
	o = a & 10518
i:
	if l0 == 32 {
		goto j
	}
	q = o
k:
	b = q
g:
	if b&2 == 0 {
		g = b
		goto l
	}
	if 127 < u(d) {
		r = 0
		goto m
	}
	x = i(*H(p.Add(k, base.MemoryEA(m, v(u(d<<1)), 9500240, 2))))
	r = base.B2i32(2048&x != 0)
m:
	if r != 0 {
		goto n
	}
	s = b & 16381
o:
	g = s
l:
	if u(l0) < 128 {
		goto p
	}
	h = g & 16367
q:
	if 255 < u(l0) {
		goto r
	}
	j = h
s:
	if 65535 < u(l0) {
		goto t
	}
	c = j
u:
	if c&8192 != 0 {
		goto v
	}
	e = c
a:
	if e != 0 {
		w = e
		goto b
	}
	return -1
c:
	d = l0
	goto d
e:
	a = f
	goto f
h:
	o = a
	goto i
j:
	q = a
	goto k
n:
	s = b
	goto o
b:
	*I(p.Add(k, u(l1))) = w
	return 1
v:
	t = c & 8191
	if 1114111 < u(l0) {
		e = t
		goto a
	}
	if l0&2095104 != 55296 {
		w = c
		goto b
	}
	e = t
	goto a
p:
	h = g
	goto q
r:
	j = h & 16379
	goto s
t:
	c = j & 14335
	goto u
}
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, o, f, q, b, r, c, s, t, w, x, y, z i
	var A, B, g, h, C, D, j, E, d, F i
	if l0 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if k == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if l != 0 {
		goto d
	}
b:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 520677, 585, 320874)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
d:
	b = Fn2036(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	d = 0
c:
	Fn2033(m, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return d
	}
a:
	return 0
e:
	c = 0
	s = *I(p.Add(a, v(u(l0))+12))
	t = *I(p.Add(a, v(u(l0))+20))
	w = Fn2073(m, s, b, t, c, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	g = 524304
	h = 594
g:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 520677, h, 320874)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, g, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = c
	goto c
h:
	d = 1
	goto c
f:
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+16))
	A = Fn2061(m, y, b, z, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	g = 123
	h = 598
	goto g
}
func Fn2009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, f, n, o, q, g, r, s, t, h, w, x, y, z i
	var j, d, A, B, C, D, E, F, G, H, k, J, c i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == b {
		c = b
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l == 0 {
		c = b
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if f == 0 {
		c = b
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if n == 0 {
		c = b
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 164, 4)))
	if g == 0 {
		goto c
	}
	r = m.T0[g].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		c = b
		goto a
	}
c:
	t = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	if h == 0 {
		goto d
	}
	w = m.T0[h].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		c = b
		goto a
	}
d:
	if l1 != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn1360(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	j = 0
	*I(p.Add(a, v(u(l0))+20)) = j
	return j
a:
	return c
b:
	return 0
e:
	d = Fn1368(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d == 0 {
		c = b
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = B | 4
	C = *I(p.Add(a, v(u(f))+4))
	D = Fn1370(m, d, C+2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto f
	}
	Fn1360(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	return 0
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn1360(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	k = 1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = J + k
	c = k
	goto a
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, c, d, w, g, x, l, y, n, z, e, h, o, q, r, A i
	var f, k i
	var s, C, D j
	t = m.G0
	c = t - 80
	m.G0 = c
	if l1 != 0 {
		goto e
	}
	k = 0
b:
	m.G0 = c + 80
	return k
e:
	d = c + 32
	if l2 == 0 {
		g = l3
		goto c
	}
	if l3 != 0 {
		g = l3
		goto c
	}
	w = Fn9478(m, l2)
	a = m.M
	g = w
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = g
	*I(p.Add(a, v(u(d))+8)) = l2
	*I(p.Add(a, v(u(d))+4)) = 4
	*I(p.Add(a, u(d))) = l1
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = s
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = x
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = D
	l = Fn3266(m, l0, c+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	if l != 0 {
		goto g
	}
	f = 0
a:
	k = l & f
	goto b
g:
	n = c + 32
	if n != 0 {
		goto h
	}
	e = 0
i:
	h = *I(p.Add(a, v(u(c))+48))
	if l4 == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = h
d:
	o = 0
	if e == o {
		goto j
	}
	if h == l3 {
		k = o
		goto b
	}
j:
	q = 0
	r = base.B2i32(e != q)
	if l2 == q {
		f = r
		goto a
	}
	if e == 0 {
		f = r
		goto a
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 1))) = b(A)
	f = 1
	goto a
f:
	return 0
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	e = base.B2i32(z != -1)
	goto i
}
func Fn3853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, d, j, k, l, n, o, q, r, s, e, t, w, x i
	var y, z, c, A, B, f, C i
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto d
	}
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 523578, 1087, 862321)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 15, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	k = *I(p.Add(a, v(u(l0))+4))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 523578, 1099, 862321)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 129, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
g:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 523578, 1104, 862321)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 524291, f, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
h:
	*I(p.Add(a, u(l1))) = c
	return 1
c:
	if c != 0 {
		goto h
	}
	goto g
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = Fn1384(m, b, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto c
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = Fn1385(m, b, l, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
	goto c
}
func Fn3941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, e, l, f, n, g, c, o, h, q, r, s, t, j, w i
	var x, y, z, A, B, d i
	b = Fn3731(m, 8, 529502, 808)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto b
	}
	e = Fn3747(m, l1, 529502, 809)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	if e == 0 {
		goto c
	}
	f = Fn3747(m, l2, 529502, 810)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		h = g
		goto d
	}
	c = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if c == 0 {
		goto e
	}
	h = c
d:
	q = Fn4792(m, h, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 0 < q {
		d = 1
		goto b
	}
e:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 529502, 816, 487608)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 15, 524303, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = *I(p.Add(a, u(b)))
	Fn3734(m, x, 529502, 824)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn3734(m, z, 529502, 825)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3734(m, b, 529502, 826)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
b:
	return d
a:
	return 0
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, x, d, y, c, z, A, C, e, D, E, F, f, g, G, H i
	var J, n, o, h, K, L, N, q, r, j, O, P, Q, s, t, k i
	var R, T, U, w i
	base.MemoryFill(m, l0, i(0), i(152))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 5
	l = Fn3730(m, 80, 531984, 158)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l
	if l == 0 {
		w = 0
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = l5
	*I(p.Add(a, v(u(l0))+4)) = l4
	*I(p.Add(a, u(l0))) = l3
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	d = l0 + 32
	m.T0[l3].(func(*base.Module, i, i, i))(m, d, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = l0 + 48
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	Fn4094(m, d, 1, c)
	a = m.M
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	C = i(u(z)>>7)&135 ^ A
	*B(p.Add(a, v(u(c))+15)) = b(C)
	e = *I(p.Add(a, v(u(l0))+64))
	D = i(*S(p.Add(a, u(c))))
	Fn4094(m, c, 1, e)
	a = m.M
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))))
	F = i(u(D)>>7)&135 ^ E
	*B(p.Add(a, v(u(e))+15)) = b(F)
	f = *I(p.Add(a, v(u(l0))+64))
	g = f + 16
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	Fn4094(m, f, 1, g)
	a = m.M
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 15, 1))))
	J = i(u(G)>>7)&135 ^ H
	*B(p.Add(a, v(u(g))+15)) = b(J)
	n = *I(p.Add(a, v(u(l0))+64))
	o = n + 16
	h = n + 32
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	Fn4094(m, o, 1, h)
	a = m.M
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 15, 1))))
	N = i(u(K)>>7)&135 ^ L
	*B(p.Add(a, v(u(h))+15)) = b(N)
	q = *I(p.Add(a, v(u(l0))+64))
	r = q + 32
	j = q + 48
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Fn4094(m, r, 1, j)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 15, 1))))
	Q = i(u(O)>>7)&135 ^ P
	*B(p.Add(a, v(u(j))+15)) = b(Q)
	s = *I(p.Add(a, v(u(l0))+64))
	t = s + 48
	k = s + 64
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Fn4094(m, t, 1, k)
	a = m.M
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 15, 1))))
	U = i(u(R)>>7)&135 ^ T
	*B(p.Add(a, v(u(k))+15)) = b(U)
	*I(p.Add(a, v(u(l0))+20)) = 4
	w = 1
b:
	return w
a:
	return 0
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, e, f, l, n, o, q, r, g, s, b, t, w, x, h i
	var y, z, A, B, C, D, E, F, j, G, H, J, d i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = c + 12
	f = c + 4
	if e == 0 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn1078(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = n
	o = *I(p.Add(a, v(u(l0))+8))
	q = Fn1077(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = q
d:
	if f == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = r
e:
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	b = Fn4556(m, g, c+12, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 530166, 690, 1031608)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 4, 524292, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = g
b:
	m.G0 = c + 16
	return d
f:
	z = *I(p.Add(a, v(u(c))+4))
	A = Fn4572(m, b, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto g
	}
	Fn4602(m, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = 0
		goto b
	}
a:
	return 0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	*I(p.Add(a, v(u(b))+92)) = D & -61441
	E = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	j = Fn4149(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if j == 912 {
		goto h
	}
	if j == 6 {
		H = *I(p.Add(a, v(u(b))+92))
		*I(p.Add(a, v(u(b))+92)) = H | 0
	}
c:
	d = b
	goto b
h:
	J = *I(p.Add(a, v(u(b))+92))
	*I(p.Add(a, v(u(b))+92)) = J | 4096
	goto c
	goto c
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, K, L, N, O, P, b, Q, e, R, x, S, T, f, U i
	var V, c, d, y, r, g, W, h, z, A, k, B, C, X, D, Y i
	var E, l, s, F, Z, aa, ab, n, t, w, ac, G, ad, o i
	var ae j
	q = 0
	H = Fn4732(m, l1, -1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		o = q
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = Fn4490(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		o = q
		goto c
	}
	P = *I(p.Add(a, v(u(l0))+4))
	b = Fn1416(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b == 0 {
		o = q
		goto c
	}
	if l2 != 0 {
		f = l2
		goto d
	}
	e = Fn1365(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto i
	}
	x = 0
	t = x
	w = x
f:
	Fn1363(m, w)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	G = t
j:
	Fn1420(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = G
c:
	return o
a:
	return 0
d:
	U = Fn4731(m, l0, l0, l1, f, b, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto k
	}
	n = 0
g:
	if l2 != 0 {
		G = n
		goto j
	}
	t = n
	w = f
	goto f
i:
	S = Fn1373(m, e, 65537)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		f = e
		goto d
	}
	t = 0
	w = e
	goto f
l:
	aa = Fn4735(m, l0, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = aa
	goto g
k:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if c == 0 {
		goto m
	}
	if d != 0 {
		goto n
	}
m:
	if c != 0 {
		goto o
	}
	y = base.B2i32(d != 0)
p:
	s = y
h:
	if -1 < s {
		goto q
	}
	ae = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, v(u(l0))+32)) = base.I64_rotl(ae, j(32))
q:
	F = Fn4733(m, l0, l1, f, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if F < 0 {
		n = 0
		goto g
	}
	if F == 0 {
		goto d
	}
	goto l
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if r != 0 {
		goto r
	}
	g = 1
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if r != W {
		l = g
		goto b
	}
	h = *I(p.Add(a, v(u(c))+4))
	z = *I(p.Add(a, v(u(d))+4))
	if z < h {
		l = g
		goto b
	}
	if r != 0 {
		goto t
	}
	A = -1
u:
	if h < z {
		goto e
	}
	k = h<<2 + -4
	B = h + 1
v:
	C = B + -1
	if 1 <= C {
		goto w
	}
	s = 0
	goto h
o:
	y = -1
	goto p
r:
	g = -1
	goto s
b:
	s = l
	goto h
t:
	A = 1
	goto u
e:
	l = A
	goto b
w:
	X = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(X+k)), 0, 4)))
	Y = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y+k)), 0, 4)))
	if u(E) < u(D) {
		l = g
		goto b
	}
	if u(E) <= u(D) {
		k = k + -4
		B = C
		goto v
	}
	goto e
	goto e
}
func Fn4905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, n, e, f, g, h, o, q, r, s, t, w, x, d i
	var y, z, j i
	c = Fn3731(m, 8, 526461, 148)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto c
	}
	b = Fn4892(m, 228811)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		d = 0
		goto c
	}
	if b != 0 {
		goto d
	}
	e = -1
e:
	if e < 0 {
		goto b
	}
	if b != 0 {
		goto f
	}
	f = -1
g:
	if f < 0 {
		goto b
	}
	if b != 0 {
		goto h
	}
	g = -1
i:
	if g < 0 {
		goto b
	}
	if b != 0 {
		goto j
	}
	h = -1
k:
	if h < 0 {
		goto b
	}
	o = Fn4030(m, 17638552, 1397)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17638556, 1))))
	if s&1 == r {
		goto b
	}
	t = *I(p.Add(a, k[0]))
	w = Fn4898(m, b, t, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto l
	}
b:
	d = b
c:
	Fn4893(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn3734(m, c, 526461, 157)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	if l0 != 0 {
		goto m
	}
	j = 1223
n:
	*I(p.Add(a, u(c))) = j
	return b
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1393
	e = 0
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 1394
	f = 0
	goto g
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 1395
	g = 0
	goto i
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1396
	h = 0
	goto k
m:
	j = l0
	goto n
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, r, e, b, s, g, t, j, w, x, y, h, l, z, A, B i
	var C, D, d, n, E, F, f, G, H, J, K, o, L, N, O, P i
	var q, Q, R, S, c i
	_, _ = t, J
	k = Fn4826(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = 0
d:
	if e != 0 {
		goto e
	}
	g = -1
f:
	t = base.B2i32(g <= b)
	if g <= b {
		goto g
	}
	j = 0
	if e == j {
		h = j
		goto c
	}
	if b < 0 {
		h = j
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if w <= b {
		h = 0
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b<<2)), 0, 4)))
	h = y
c:
	l = 1
	z = Fn4941(m, l0, h, k, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = b + l
		goto d
	}
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	Fn4827(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	if g <= b {
		c = d
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+16))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 76, 4)))
	F = Fn4026(m, E)
	a = m.M
	if F == 0 {
		c = d
		goto b
	}
	f = Fn5398(m, C, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(n))+76))
	J = Fn4028(m, H)
	a = m.M
	if f == 0 {
		c = d
		goto b
	}
	switch l1 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		c = d
	}
b:
	return c
a:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = s
	goto f
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = Fn5406(m, l3, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	R = *I(p.Add(a, v(u(f))+4))
	Fn5583(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = q
	goto b
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	o = Fn5405(m, l3, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o == 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, v(u(f))+4))
	Fn5659(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return o
}
func Fn4944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, c, e, f, k, b, l, n, o, q, r, s, g, t, w i
	var x, y, h i
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d < e {
		goto c
	}
	f = d
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = d
e:
	l = base.I32_div_u_s(b, i(18))
	if f == b {
		goto f
	}
	if l*18 != b {
		goto g
	}
	if b == 0 {
		goto h
	}
	n = Fn1274(m, l0, 9359890, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 1 {
		goto b
	}
h:
	q = Fn1280(m, l0, l2, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 1 {
		goto b
	}
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+b)), 0, 1))))
	if e+-1 == b {
		goto i
	}
	g = 1028868
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	*I(p.Add(a, u(c))) = s
	t = Fn1302(m, l0, 172533, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 1 <= t {
		b = b + 1
		goto e
	}
b:
	h = 0
k:
	m.G0 = c + 16
	return h
c:
	f = e
	goto d
f:
	x = Fn1274(m, l0, 9359890, 1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		h = base.B2i32(x == 1)
		goto k
	}
a:
	return 0
i:
	g = 9359917
	goto j
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, f, q, A, r, C, j, c, D, b, E, s, F, t, G, w i
	var J, K, x, L, N, O, P, d, Q, l, n, k, R, y, S, o i
	var z, T, U, e i
	g = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if f == 16 {
		e = g
		goto a
	}
	if l1 != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if q != -1 {
		goto d
	}
	*I(p.Add(a, v(u(l2))+20)) = f
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	r = 1
	*I(p.Add(a, v(u(l2))+24)) = A + r
	return r
a:
	return e
c:
	if l1 < 5 {
		goto f
	}
	if 12 < f {
		e = g
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1)), 0, 1))))
	if C != 0 {
		e = g
		goto a
	}
	j = l2 + f
	c = 0
	D = m.G0
	b = D - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	E = Fn5321(m, j, b+12)
	a = m.M
	if E == c {
		d = c
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if F != 46 {
		d = c
		goto b
	}
	t = 1
	*I(p.Add(a, v(u(b))+12)) = s + t
	G = Fn5321(m, j+t, b+12)
	a = m.M
	if G == 0 {
		d = c
		goto b
	}
	w = *I(p.Add(a, v(u(b))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if J != 46 {
		d = c
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = w + 1
	K = Fn5321(m, j+2, b+12)
	a = m.M
	if K == 0 {
		d = c
		goto b
	}
	x = *I(p.Add(a, v(u(b))+12))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if L != 46 {
		d = c
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = x + 1
	N = Fn5321(m, j+3, b+12)
	a = m.M
	if N == 0 {
		d = c
		goto b
	}
	O = *I(p.Add(a, v(u(b))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	d = base.B2i32(P == 0)
b:
	m.G0 = b + 16
	if d == 0 {
		e = g
		goto a
	}
	Q = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = Q + 4
g:
	e = 1
	goto a
d:
	if q != f {
		e = g
		goto a
	}
	goto e
f:
	l = l0
	n = l1
	k = 0
h:
	if n == 0 {
		goto i
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	y = (R + -48) & 255
	if 54 < u(y) {
		o = -1
		goto j
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 9514244, 4)))
	o = S
j:
	if o < 0 {
		e = 0
		goto a
	}
	l = l + 1
	n = n + -1
	k = base.I32_extend8_s(o) | k<<4
	goto h
i:
	z = 8
	T = k<<(uint(z)%32) | i(u(k&65280)>>(uint(z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 2))) = h(T)
	U = *I(p.Add(a, v(u(l2))+16))
	*I(p.Add(a, v(u(l2))+16)) = U + 2
	goto g
}
func Fn5479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, b, r, k, g, s, t, w, c, d, x, y, z, l, A i
	var B, C, h, e, j, D, E, F, f, G, H, J, K, L, N, n i
	var O, P, Q i
	if l0 == 0 {
		goto e
	}
	o = Fn3226(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
e:
	b = 0
f:
	if l1 != 0 {
		goto g
	}
	k = -1
h:
	if k <= b {
		goto i
	}
	g = 0
	if l1 == g {
		c = g
		goto b
	}
	if b < 0 {
		c = g
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s <= b {
		c = 0
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	c = w
b:
	d = Fn5349(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 520340, 2343, 119123)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 11, 108, l, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	return 1
a:
	return 0
k:
	if l0 == 0 {
		goto d
	}
	P = Fn3222(m, l0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
i:
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 520340, 2351, 119123)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 11, 107, n, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = r
	goto h
j:
	B = Fn3226(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
	h = b
m:
	if h < 1 {
		goto k
	}
	e = h + -1
	j = 0
	if l1 == j {
		f = j
		goto c
	}
	if e < 0 {
		f = j
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if D <= e {
		f = 0
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+e<<2)), 0, 4)))
	f = F
c:
	G = Fn5349(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = Fn3222(m, G, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		h = e
		goto m
	}
	return 0
l:
	b = b + 1
	goto f
}
func Fn5710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, j, k, l, d, n, o, q, r, s, t, w, f, x i
	var y, g, z, A, B, C, D, E, F, G, b i
	_, _, _ = r, C, E
	h = m.G0
	c = h - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == 0 {
		b = e
		goto b
	}
	k = Fn5711(m, l1, c+12, l0+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto e
	}
	b = 0
b:
	m.G0 = c + 16
	return b
e:
	d = Fn3819(m, l1, 232944)
	a = m.M
	if d == 0 {
		b = e
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if n != 4 {
		b = 0
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn2711(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn2576(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = Fn2718(m, l2, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = f
	*I(p.Add(a, v(u(l0))+4)) = f
	if f != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(d))+8))
	g = Fn3095(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if A == 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = g
c:
	C = Fn2578(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	G = *I(p.Add(a, u(l0)))
	b = base.B2i32(G != 0)
	goto b
a:
	return 0
g:
	E = Fn2580(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
d:
	B = *I(p.Add(a, u(l0)))
	if B == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn5849(m *base.Module, l0 int32, l1 int32) {
	d := m.M
	var q, e, r i
	var a, f, g, h, k, l, n, o, c j
	if (l1|l0)&7 == 0 {
		a = *J(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 8)))
		f = 56
		g = 65280
		h = 40
		k = 16711680
		l = 24
		n = 4278190080
		o = 8
		*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 8))) = a<<(uint(f)%64) | a&g<<(uint(h)%64) | (a&k<<(uint(l)%64) | a&n<<(uint(o)%64)) | (j(v(a)>>(uint(o)%64))&n | j(v(a)>>(uint(l)%64))&k | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))))
		c = *J(p.Add(d, u(l1)))
		*J(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 8))) = c<<(uint(f)%64) | c&g<<(uint(h)%64) | (c&k<<(uint(l)%64) | c&n<<(uint(o)%64)) | (j(v(c)>>(uint(o)%64))&n | j(v(c)>>(uint(l)%64))&k | (j(v(c)>>(uint(h)%64))&g | j(v(c)>>(uint(f)%64))))
	} else {
		q = l0
		e = 15
		for {
			if e == -1 {
				break
			}
			r = i(*B(p.Add(d, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
			*B(p.Add(d, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
			q = q + 1
			e = e + -1
			continue
			break
		}
	}
	return
}
func Fn5976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var q, f, c, g, r, s, t, w, h, j, a, d, x, y, z, A i
	var k, B, l, n, C, D, E, F, o, e i
	_ = B
	q = m.G0
	f = 16
	c = q - f
	m.G0 = c
	if l3 != f {
		goto c
	}
	g = 16
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 4)))
	s = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, l2, l1, g)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	h = 0
e:
	e = h
b:
	m.G0 = c + 16
	return e
c:
	j = l3 & 15
	if j != 0 {
		goto f
	}
	a = 16
g:
	d = l3 - a
	x = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 4)))
	y = *I(p.Add(b, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, l0, l2, l1, d)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto h
	}
	e = 0
	goto b
a:
	return 0
d:
	h = g
	goto e
h:
	k = 16 - a
	if k == 0 {
		goto i
	}
	base.MemoryFill(m, c+a, i(0), k)
i:
	B = base.B2i32(a == 0)
	if a == 0 {
		goto j
	}
	base.MemoryCopy(m, c, l1+d, a)
j:
	l = l2 + d
	n = l + -16
	if a == 0 {
		goto k
	}
	base.MemoryCopy(m, l, n, a)
k:
	C = *I(p.Add(b, v(u(l0))+112))
	D = *I(p.Add(b, base.MemoryEA(m, v(u(C)), 4, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, n, c, 16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto l
	}
	o = 0
m:
	e = o
	goto b
f:
	a = j
	goto g
l:
	o = l3
	goto m
}
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, s, t, c, l, d, e, n, f, w, x, y, z, g i
	var h, j, A, B, k, C, o i
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	s = Fn6309(m, b+12, l1, b+4, b+8, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 1 <= s {
		goto d
	}
	h = 122
	j = 294
c:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 522781, j, 27516)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 9, h, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = k
e:
	m.G0 = b + 16
	return o
d:
	c = *I(p.Add(a, v(u(b))+8))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = i(u(c+7) >> 3)
	if l == 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	f = e*3 + 44
b:
	if u(f) <= u(l1+-16) {
		goto h
	}
	h = 123
	j = 299
	goto c
a:
	return 0
h:
	if l != 0 {
		goto i
	}
	w = Fn6312(m, b+12, c, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = w
j:
	if g != 0 {
		o = g
		goto e
	}
	h = 110
	j = 310
	goto c
f:
	if d == 0 {
		goto k
	}
	f = e + 4
	goto b
g:
	f = e<<1 + 64
	goto b
k:
	n = 4
	f = e<<1 + i(u(c+15)>>(uint(n)%32))*5 + n
	goto b
i:
	y = Fn6313(m, b+12, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = y
	goto j
}
func Fn6998(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, c, L, N, O i
	var P, Q j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn6997(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = Fn5724(m, f, g, b+16, b+20)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = Fn5724(m, l, n, b+24, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	t = Fn5724(m, r, s, b+32, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+36))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	z = Fn5724(m, x, y, b+36, b+52)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l0))+40))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	D = Fn5724(m, B, C, b+40, b+56)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+44))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	H = Fn5724(m, F, G, b+44, b+60)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	c = 4
	L = Fn5715(m, b+c, l0+c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = P
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = Q
	return b
c:
	return 0
a:
	return 0
b:
	Fn6999(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, j, d, k, e, f, l, b, n, o, q, r, s, g, t, w i
	var x, y, z, A, B, C, D, c i
	h = Fn7032(m, l2, base.B2i32(l1 == 8192))
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = Fn7026(m, l0, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d < 1 {
		c = d
		goto c
	}
	if l3 == 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	b = Fn1416(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if e == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	o = Fn2060(m, e, f, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 525656, 230, 133701)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 203, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn1420(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
b:
	return 0
a:
	return 0
c:
	return c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	C = Fn7028(m, l0, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = C
	goto c
f:
	Fn1420(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn7032(m, l3, base.B2i32(l1 == 4096))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn7027(m, l0, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = 0
		goto c
	}
	goto d
	goto d
}
func Fn7047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, b, r, e, h, s, t, w, x, y, z, A, B, C, j i
	var D, n, l, f, o, E, F, G, g, c i
	d = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if r == 0 {
		goto b
	}
	e = Fn3819(m, l1, 396496)
	a = m.M
	if e == 0 {
		goto f
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	*I(p.Add(a, v(u(b))+8)) = h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if s == h {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t == 0 {
		goto c
	}
	w = Fn3858(m, e, b+12, 0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if w == 0 {
		goto g
	}
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, y, z, 525616, 264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	B = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(l0))+24)) = B
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+28)) = C
f:
	j = Fn3819(m, l1, 276267)
	a = m.M
	if j == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if D != 4 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	l = 0
	if n == l {
		g = l
		goto e
	}
	f = -16
h:
	o = f + 8
	if o == 0 {
		g = l
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 4)))
	F = Fn3764(m, n, E)
	a = m.M
	if F != 0 {
		f = o
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[2]))), 0, 4)))
	g = G
e:
	if g == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = g
b:
	c = 1
a:
	m.G0 = b + 16
	return c
g:
	c = 0
	goto a
d:
	return 0
}
func Fn7841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var d, a, b, e, f, g, h, j, k, c i
	d = 0
	switch l3 + -672 {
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
	switch l3 + -1096 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	if l3 != 64 {
		c = d
		goto b
	}
	a = 9
	b = 9682920
a:
	e = Fn6995(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		c = d
		goto b
	}
	g = Fn6986(m, l0, -1, b, a)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		c = d
		goto b
	}
	j = Fn6996(m, l0, l1)
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = base.B2i32(j != 0)
b:
	return c
k:
	a = 11
	b = 9683006
	goto a
j:
	a = 11
	b = 9682995
	goto a
i:
	a = 11
	b = 9682984
	goto a
h:
	a = 11
	b = 9682973
	goto a
f:
	a = 11
	b = 9682962
	goto a
e:
	a = 11
	b = 9682951
	goto a
d:
	a = 11
	b = 9682940
	goto a
g:
	a = 11
	b = 9682929
	goto a
c:
	return 0
}
func Fn7842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var d, a, b, e, f, g, h, j, k, c i
	d = 0
	switch l3 + -672 {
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
	switch l3 + -1096 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	if l3 != 64 {
		c = d
		goto b
	}
	a = 9
	b = 9683017
a:
	e = Fn6995(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		c = d
		goto b
	}
	g = Fn6986(m, l0, -1, b, a)
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g == 0 {
		c = d
		goto b
	}
	j = Fn6996(m, l0, l1)
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	c = base.B2i32(j != 0)
b:
	return c
k:
	a = 11
	b = 9683099
	goto a
j:
	a = 11
	b = 9683088
	goto a
i:
	a = 11
	b = 9683077
	goto a
h:
	a = 11
	b = 9683066
	goto a
f:
	a = 10
	b = 9683056
	goto a
e:
	a = 10
	b = 9683046
	goto a
d:
	a = 10
	b = 9683036
	goto a
g:
	a = 10
	b = 9683026
	goto a
c:
	return 0
}
func Fn9363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, c, h, n, o, q, C, f, r, D, E, s, F, d, j i
	var G, t, H, w, e, x, J, y, z, g, K, L, k i
	l = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	n = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(c))+8)) = n
	o = l2 - base.B2i32(h != l)
	*I(p.Add(a, v(u(c))+4)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o == l {
		F = m.G0
		d = F - 16
		m.G0 = d
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = h
		*I(p.Add(a, v(u(d))+8)) = n
		j = Fn9128(m, q, d+8, 1, d+4)
		a = m.M
		if j == 0 {
			H = *I(p.Add(a, v(u(d))+4))
			w = H
		} else {
			G = m.G1
			if j == 76 {
				t = 8
			} else {
				t = j
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = t
			w = -1
		}
		m.G0 = d + 16
		e = w
	} else {
		C = m.G0
		f = C - 16
		m.G0 = f
		r = Fn9128(m, q, c, 2, f+12)
		a = m.M
		if r == 0 {
			E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
			s = E
		} else {
			D = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = r
			s = -1
		}
		m.G0 = f + 16
		e = s
	}
	x = 0
	if x < e {
		z = *I(p.Add(a, v(u(c))+4))
		if u(z) < u(e) {
			g = *I(p.Add(a, v(u(l0))+40))
			*I(p.Add(a, v(u(l0))+4)) = g
			*I(p.Add(a, v(u(l0))+8)) = g + (e - z)
			K = *I(p.Add(a, v(u(l0))+44))
			if K == 0 {
			} else {
				*I(p.Add(a, v(u(l0))+4)) = g + 1
				L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(l1+l2+-1)), 0, 1))) = b(L)
			}
			k = l2
		} else {
			k = e
		}
	} else {
		J = *I(p.Add(a, u(l0)))
		if e != 0 {
			y = 32
		} else {
			y = 16
		}
		*I(p.Add(a, u(l0))) = J | y
		k = x
	}
	m.G0 = c + 16
	return k
}
func Fn9404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, j, y, s, z, t, d, A, C, D, k, E, c i
	var F, w, e, G, x, H, K, f, b, g, h, L, l i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if n != 0 {
		t = n
		goto d
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 68, 4)))
	*I(p.Add(a, v(u(l2))+68)) = q + -1 | q
	r = *I(p.Add(a, u(l2)))
	if r&8 == o {
		goto e
	}
	*I(p.Add(a, u(l2))) = r | 32
	s = -1
f:
	if s != 0 {
		l = o
		goto a
	}
	z = *I(p.Add(a, v(u(l2))+16))
	t = z
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if u(l1) <= u(t-d) {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, l2, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	return C
a:
	return l
e:
	*J(p.Add(a, v(u(l2))+4)) = 0
	j = *I(p.Add(a, v(u(l2))+40))
	*I(p.Add(a, v(u(l2))+24)) = j
	*I(p.Add(a, v(u(l2))+20)) = j
	y = *I(p.Add(a, v(u(l2))+44))
	*I(p.Add(a, v(u(l2))+16)) = j + y
	s = 0
	goto f
g:
	k = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	if E < k {
		f = l0
		b = l1
		g = d
		h = k
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = k
		goto b
	}
	c = 0
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+l1+c+-1)), 0, 1))))
	if F == 10 {
		goto i
	}
	w = c + -1
	if l1+w != 0 {
		c = w
		goto h
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto j
	}
	base.MemoryCopy(m, g, f, b)
j:
	L = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(l2))+20)) = L + b
	l = h + b
	goto a
c:
	return 0
i:
	e = l1 + c
	G = *I(p.Add(a, v(u(l2))+32))
	x = m.T0[G].(func(*base.Module, i, i, i) i)(m, l2, l0, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if u(x) < u(e) {
		l = x
		goto a
	}
	K = *I(p.Add(a, v(u(l2))+20))
	f = e + l0
	b = 0 - c
	g = K
	h = e
	goto b
}
func Fn9958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, z, A, b, B, n, f, c, o, C, D, E, F, q, G, H i
	var J, K, L, N, O, P, r, Q, R, g, S, h, s, d, t, k i
	var w, e, x, y i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	b = m.T0[A].(func(*base.Module, i) i)(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if u(l1) < 2 {
		e = 0
		goto c
	}
	n = l1 + -1
	f = 0
	c = l0 + 4
f:
	if l2 == 0 {
		goto g
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 116, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 9 {
		k = f
		goto d
	}
g:
	if b == 3 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 84, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 3 {
		goto e
	}
h:
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	O = Fn9961(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto e
	}
	return 0
a:
	return 0
c:
	if e != 0 {
		goto i
	}
	x = i(1) << (uint(b) % 32)
j:
	if l2 != 0 {
		goto k
	}
	y = e
l:
	return y
m:
	e = k
	goto c
d:
	w = n + -1
	if w != 0 {
		n = w
		f = k
		c = c + 4
		goto f
	}
	goto m
e:
	r = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 84, 4)))
	g = m.T0[R].(func(*base.Module, i) i)(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b != g {
		goto n
	}
	t = b
o:
	k = i(j(i(1)<<(uint(t)%32)) | j(f))
	goto d
n:
	h = 3
	if b == h {
		d = h
		goto b
	}
	if g == 3 {
		d = h
		goto b
	}
	switch b + -2 {
	case 0, 2:
		goto p
	default:
		d = 1
	}
b:
	t = d
	goto o
p:
	if (g+-2)&-3 != 0 {
		goto q
	}
	s = 4
r:
	d = s
	goto b
q:
	s = 1
	goto r
i:
	x = e
	goto j
k:
	y = x
	goto l
}
func Fn10634(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, c, h, k, l, n, o, q, d, e, r, s, t, w, x i
	var y, f, z, A, C, D, E i
	var F, G, H, K j
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if h&k != 0 {
		goto a
	}
c:
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 108, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 312, 4)))
	f = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = F
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	*J(p.Add(a, u(b))) = G
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	m.T0[D].(func(*base.Module, i, i, i, i, i))(m, f, A, t, b+8, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	H = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, u(l1))) = u(H)
	K = *J(p.Add(a, u(b)))
	*U(p.Add(a, u(l2))) = u(K)
e:
	m.G0 = b + 16
	return
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 1
	*I(p.Add(a, u(l1))) = d<<(uint(e)%32) | e ^ d
	goto e
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if l != 1 {
		goto f
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if n == 0 {
		goto c
	}
	goto a
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	if q != 1 {
		goto c
	}
	goto a
b:
	return
}
func Fn10952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, n, o, q, r, s, t, g, w, x, y, c, d, z, A, e i
	var C, D, E, F, j, G, b, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto e
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if n&o == 0 {
		goto a
	}
b:
	c = 0
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	e = z + A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	D = base.I32_div_u_s(l2, C)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	j = m.T0[F].(func(*base.Module, i, i, i, i) i)(m, d, e, e+c, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if u(j) < u(c) {
		goto g
	}
	b = c
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(b)
	k = l1 + 2
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, k, e, b)
i:
	if u(l2) <= u(b) {
		goto d
	}
	l = l2 - b
	if l == 0 {
		goto d
	}
	base.MemoryFill(m, k+b, i(0), l)
d:
	return b + 2
a:
	g = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if w != 1 {
		goto j
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	c = x
	goto c
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if q != 1 {
		goto k
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if r != 0 {
		goto b
	}
	goto a
k:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1690, 1))))
	if t != 0 {
		goto b
	}
	goto a
j:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	c = y
	goto c
f:
	return 0
g:
	b = j
	goto h
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, e, f, s, t, w, h, x, g, y, k, z, A, C, D i
	var E, l, F, n, o i
	var G, K, L, N, O, P, q, d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch r + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		q = 0
	case 7:
		goto f
	}
g:
	d = q
a:
	e = base.I32_wrap_i64(d)
	if e == 0 {
		goto h
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if u(e) <= u(s) {
		goto i
	}
h:
	t = *I(p.Add(a, v(u(l0))+144))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if w != 1 {
		goto j
	}
	h = 0
	*I(p.Add(a, v(u(l2))+12)) = h
	*B(p.Add(a, v(u(l2))+16)) = b(h)
	x = *I(p.Add(a, u(l2)))
	Fn9058(m, x)
	a = m.M
j:
	g = 0
	*B(p.Add(a, v(u(l2))+16)) = b(g)
	*I(p.Add(a, v(u(l2))+12)) = g
	*I(p.Add(a, v(u(l2))+4)) = g
	*I(p.Add(a, u(l2))) = 9767320
	o = t
k:
	*I(p.Add(a, v(u(l2))+8)) = o
	return l2
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = e<<2 + -4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+k)), 0, 4)))
	A = *I(p.Add(a, v(u(f))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+k)), 0, 4)))
	D = *I(p.Add(a, v(u(l0))+144))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if E != 1 {
		goto l
	}
	l = 0
	*I(p.Add(a, v(u(l2))+12)) = l
	*B(p.Add(a, v(u(l2))+16)) = b(l)
	F = *I(p.Add(a, u(l2)))
	Fn9058(m, F)
	a = m.M
l:
	n = 0
	*B(p.Add(a, v(u(l2))+16)) = b(n)
	*I(p.Add(a, v(u(l2))+12)) = n
	*I(p.Add(a, v(u(l2))+4)) = z
	*I(p.Add(a, u(l2))) = C
	o = D
	goto k
f:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	q = P
	goto g
e:
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	d = O
	goto a
d:
	L = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = L | N<<16
	goto a
c:
	K = j(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	d = K
	goto a
b:
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	d = G
	goto a
}
func Fn12069(m *base.Module, l0 int32) int64 {
	a := m.M
	var at, bO, c, n, bP, bQ, bR, O, d, au, bS, av, aw, t, P, l i
	var f, bT, ax, bU, ay, q, e, az, z, bV, g, aA, Q, h, aB, aC i
	var R, aD, S, aE, T, bW, bX, aF, aG, aH, aI, aJ, bY, r, aK, o i
	var aL, U, aM, V, bZ, aN, aO, aP, b0, aQ, A, aR, b1, W, X, b2 i
	var s, aS, Y, aT, aU, aV, aW, aX, aY, aZ, Z, w, E, b3, a0, a1 i
	var a2, b4, aa, a3, a4, a5, a6, C, b5, ab, F, ac, a7, ad, ae, b6 i
	var af, a8, a9, ba, bb, bc, bd, be, D, x, bf, bg, b7, b8, bh, bi i
	var G, H, bj, b9, bk, bl, ag, bm, bn, bo, bp, bq, br, ah, bs, ca i
	var bt, ai, bu, y, bv, bw, bx, aj, by, ak, bz, al, cb, cc, am, an i
	var bA, bB, ao, bC, cd, bD, ap, bE, bF, ce, cf i
	var K, bG, cg, aq, bH, ar, as, bI, bJ, L, bK, bL, N, bM, ch, bN j
	_, _, _, _ = bV, b3, b4, ce
	at = 0
	bO = m.G0
	c = bO - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = at
	*I(p.Add(a, v(u(c))+24)) = 9
	*B(p.Add(a, v(u(c))+28)) = b(at)
	*J(p.Add(a, v(u(c))+16)) = 1
	*I(p.Add(a, v(u(c))+32)) = c + 36
	n = Fn12067(m, l0, c+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto l
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if bQ != 0 {
		bN = 0
		goto t
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = O
	d = c + 72
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*I(p.Add(a, v(u(c))+80)) = 9
	*B(p.Add(a, v(u(c))+84)) = b(O)
	*J(p.Add(a, v(u(c))+72)) = 1
	au = base.I32_div_s(i(1), i(9))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	av = 8
	aw = 9
	t = base.I32_div_s(bS+av, aw)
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
	bV = base.B2i32(f < z)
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
	if bR != 1 {
		goto B
	}
	H = c + 72
	bj = c + 8
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))))
	if b9 != 0 {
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
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	if ca == 0 {
		goto F
	}
	bu = 1
G:
	bF = bu
H:
	ce = Fn28811(m, n, 30, bF)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto l
	}
	ch = *J(p.Add(a, v(u(c))+8))
	bN = ch
t:
	m.G0 = c + 128
	return bN
l:
	return 0
u:
	q = 10
	goto b
x:
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bU != 0 {
		goto I
	}
	ay = 10
J:
	q = ay
	goto b
w:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	if bT != 0 {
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
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = bW
	if u(Q) < u(T) {
		aD = T
		S = S + aE
		goto S
	}
R:
	bX = i(*B(p.Add(a, v(u(n))+12)))
	*B(p.Add(a, v(u(d))+12)) = b(bX)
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
	bY = *I(p.Add(a, v(u(n))+4))
	if bY <= g {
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
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if bZ != 0 {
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
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if b6 != 0 {
		D = ae
		x = g
		goto a
	}
	ad = ae
	goto ai
ak:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(o))) = b2 + 1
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
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u((aL+(g^-1))<<2+i(k[3]))), 0, 4)))
	A = base.I32_div_s(b0, aQ)
	aR = 10
	b1 = base.I32_div_s(A, aR)
	W = A - b1*aR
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
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(bg<<2+i(k[3]))), 0, 4)))
	if b7 < b8 {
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
	b3 = base.B2i32(999999998 < E)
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
	b4 = base.B2i32(r < f)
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
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = b5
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
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if cd == 0 {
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
	cg = j(*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))))
	aq = K*1000000000 + cg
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
	cc = i(*B(p.Add(a, v(u(y))+12)))
	am = bw
	an = cc
	N = 0
	goto q
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = bL
	ap = 2
	goto k
p:
	cb = i(*B(p.Add(a, v(u(y))+12)))
	if cb != 0 {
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
func Fn12117(m *base.Module, l0 int32) float64 {
	a := m.M
	var o, f, q, r, s, g, t, h, w, j, x, y, z, A, C, k i
	var D i
	var c, l, n, E, F, G, e d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4)))
	c = m.T0[r].(func(*base.Module, i) d)(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		e = d(0)
		goto b
	}
	l = d(0)
	if base.F64_le(c, l) != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if w != 2 {
		goto d
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	n = m.T0[y].(func(*base.Module, i) d)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	if k != 0 {
		e = l
		goto b
	}
	if base.F64_eq(c, d(1)) != 0 {
		goto c
	}
	if base.F64_le(n, d(0)) != 0 {
		goto c
	}
	E = Fn9283(m, n)
	a = m.M
	F = Fn9283(m, c)
	a = m.M
	return base.F64_div(E, F)
a:
	return d(0)
c:
	Fn12027(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return d(0)
b:
	return e
d:
	G = Fn9283(m, c)
	a = m.M
	e = G
	goto b
}
func Fn12427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, q, r, f, s, t, e, w, g, x, y, z, A, k, l, C i
	var D, E, F, G, K, L, n, N, O, P, Q i
	var R, S, c, o, T, U j
	_ = y
	d = 0
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = R
	r = 12
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = S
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
		goto b
	}
	g = 3
c:
	*I(p.Add(a, v(u(l0))+52)) = g
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(x)
	*I(p.Add(a, u(l0))) = 9947380
	*J(p.Add(a, v(u(l0))+112)) = 0
	y = Fn28760(m, l0+24, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 15
	*B(p.Add(a, v(u(l0))+98)) = b(A)
	*I(p.Add(a, v(u(l0))+52)) = l7
	*I(p.Add(a, v(u(l0))+48)) = l6
	*I(p.Add(a, v(u(l0))+44)) = l5
	k = *I(p.Add(a, v(u(l0))+32))
	l = *I(p.Add(a, v(u(l0))+24))
	C = *I(p.Add(a, v(u(l0))+28))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, k, l, l+C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	O = 7937
	*H(p.Add(a, v(u(l0))+103)) = h(O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 4)))
	Q = 1
	*B(p.Add(a, v(u(l0))+64)) = b(Q)
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(l0))+56)) = U
	*I(p.Add(a, v(u(l0))+80)) = P * F
	return l0
b:
	g = e
	goto c
a:
	K = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if L != 1 {
		goto d
	}
	n = 0
	*I(p.Add(a, v(u(l0))+36)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(n)
	N = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
d:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return 0
}
func Fn12990(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, f, o, e, q, g, r, k, s i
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
	return l0
}
func Fn13008(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, n, c, o, q, e, r, s, g, t, w, x, y, h, z, A i
	var k, C i
	var D, l d
	var E j
	f = 0
	n = m.G0
	c = n - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = 80
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+12)) = c + 29
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	e = m.T0[q].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = d(0)
c:
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
d:
	m.G0 = c + 112
	return l
a:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if y != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
e:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return d(0)
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, u(e)))
	t = *I(p.Add(a, v(u(e))+4))
	D = Fn13009(m, s, g, g+t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = D
	goto c
}
func Fn13194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, f, c, r, g, e, s, t, w, x, y, z, A, C, h, d i
	var D, E, j, k, l, F, G, H, J, n, o i
	_ = H
	q = m.G0
	f = q - 528
	m.G0 = f
	c = l0 + 192
	base.MemoryCopy(m, c, l1, i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = l2
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if r != 0 {
		goto c
	}
	g = 0
d:
	*B(p.Add(a, v(u(l0))+104)) = b(g)
	e = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 9999 < u(s) {
		d = e
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if 12 < u(t) {
		d = e
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if 31 < u(w) {
		d = e
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if 59 < u(x) {
		d = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if 59 < u(y) {
		d = e
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if 999999 < u(z) {
		d = e
		goto a
	}
	A = *I(p.Add(a, v(u(c))+12))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if C == 2 {
		goto e
	}
	h = 23
f:
	d = base.B2i32(u(h) < u(A))
a:
	if d == 0 {
		goto g
	}
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	j = g & 255
	k = 6
	if u(j) < u(k) {
		goto h
	}
	l = k
i:
	F = Fn65686(m, c, f+12, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 524, 4))) = F
	H = Fn27278(m, E, 1, f+12, l2, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	base.MemoryFill(m, c, i(0), i(40))
	*I(p.Add(a, v(u(l0))+224)) = -1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 5
	if l2 == 2 {
		goto j
	}
	n = 12
k:
	if l2 != 0 {
		goto l
	}
	o = 10
m:
	*I(p.Add(a, v(u(l0))+240)) = o
	m.G0 = f + 528
	return
c:
	g = 6
	goto d
e:
	h = 838
	goto f
h:
	l = j
	goto i
b:
	return
j:
	n = 11
	goto k
l:
	o = n
	goto m
}
func Fn13200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	var A d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	switch b + -5 {
	case 0:
		goto b
	case 1, 2, 4:
		goto c
	case 3:
		goto d
	case 5, 6, 7:
		goto e
	default:
	}
	if b == 246 {
		goto f
	}
c:
	t = Fn13073(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
f:
	x = Fn13074(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
b:
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	A = m.T0[n].(func(*base.Module, i) d)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+106)))
	if q != 1 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
d:
	c = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	z = m.T0[e].(func(*base.Module, i) j)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l0))+106)))
	if g != 1 {
		goto h
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
e:
	base.MemoryCopy(m, l1, l0+192, i(40))
	return 0
a:
	return 0
h:
	h = Fn27290(m, z, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return h
g:
	r = Fn27289(m, A, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
}
func Fn13201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y i
	var z, c i
	var A j
	var C d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	switch b + -5 {
	case 0:
		goto c
	case 1, 2, 4:
		goto d
	case 3:
		goto e
	case 5, 6, 7:
		goto f
	default:
	}
	if b == 246 {
		goto g
	}
d:
	w = Fn13068(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
b:
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = c
	return c
g:
	y = Fn13069(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
c:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	C = m.T0[o].(func(*base.Module, i) d)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l0))+106)))
	if r != 1 {
		goto h
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
e:
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	A = m.T0[f].(func(*base.Module, i) j)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, v(u(l0))+106)))
	if h != 1 {
		goto i
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
f:
	base.MemoryCopy(m, l1, l0+192, i(40))
	return 0
a:
	return 0
i:
	k = Fn27284(m, A, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
h:
	s = Fn27283(m, C, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
}
func Fn13202(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, r, s, t, c d
	var w, e, x, h, y, z, A, C, k, E, F, G, b, H, K, l i
	var L, n, N, O, P, Q, R, S, T, U, V, W i
	var o, q, g j
	_ = z
	f = d(0)
	w = m.G0
	e = w - 16
	m.G0 = e
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if x == 1 {
		c = f
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+240))
	switch h + -5 {
	case 0:
		goto d
	case 1, 2, 4, 8, 9:
		c = f
		goto a
	case 3:
		goto e
	case 5, 6, 7:
		goto f
	case 10:
		goto g
	default:
	}
	if h != 246 {
		c = f
		goto a
	}
	z = Fn52025(m, l0+136, e+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	c = s
a:
	m.G0 = e + 16
	return c
f:
	G = *I(p.Add(a, v(u(l0))+216))
	b = l0 + 192
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	switch H {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		q = 0
	}
k:
	g = q
c:
	c = base.F64_add(base.F64_div(base.F64_convert_i32_u(G), d(1e+06)), base.F64_convert_i64_u(g))
	goto a
g:
	C = *I(p.Add(a, v(u(l0))+32))
	k = *I(p.Add(a, v(u(l0))+24))
	E = *I(p.Add(a, v(u(l0))+28))
	t = Fn13009(m, C, k, k+E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = t
	goto a
e:
	o = *J(p.Add(a, v(u(l0))+192))
	y = i(*B(p.Add(a, v(u(l0))+244)))
	if y != 1 {
		goto l
	}
	c = base.F64_convert_i64_u(o)
	goto a
d:
	r = *D(p.Add(a, v(u(l0))+192))
	c = r
	goto a
l:
	c = base.F64_convert_i64_s(o)
	goto a
b:
	return d(0)
j:
	U = *I(p.Add(a, v(u(b))+16))
	V = *I(p.Add(a, v(u(b))+12))
	W = *I(p.Add(a, v(u(b))+20))
	q = base.I64_extend_i32_u(U*100 + V*10000 + W)
	goto k
h:
	R = *I(p.Add(a, v(u(b))+4))
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	g = base.I64_extend_i32_u(R*100 + S*10000 + T)
	goto c
i:
	K = *I(p.Add(a, v(u(b))+4))
	l = 100
	L = *I(p.Add(a, u(b)))
	n = 10000
	N = *I(p.Add(a, v(u(b))+8))
	O = *I(p.Add(a, v(u(b))+16))
	P = *I(p.Add(a, v(u(b))+12))
	Q = *I(p.Add(a, v(u(b))+20))
	g = base.I64_extend_i32_u(K*l+L*n+N)*1000000 + base.I64_extend_i32_u(O*l+P*n+Q)
	goto c
}
func Fn13372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, x, n, h, o, q, g, b, r, s, t, j, d, k, l i
	var e, y, z, w, A, B i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	if c != 0 {
		goto e
	}
	f = Fn9012(m, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 8))) = 0
	*I(p.Add(a, v(u(l0))+444)) = f
	n = f + 4
	*I(p.Add(a, u(f))) = n
	q = f
	g = n
f:
	j = g
	d = q
	k = g
	l = g
b:
	e = Fn9012(m, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = l2
	*I(p.Add(a, v(u(e))+16)) = l1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if w == 0 {
		goto g
	}
	*I(p.Add(a, u(d))) = w
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn13373(m, A, e)
	a = m.M
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = B + 1
h:
	return
i:
	b = o
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(r) <= u(l1) {
		goto j
	}
	s = *I(p.Add(a, u(b)))
	if s != 0 {
		b = s
		goto c
	}
	j = b
	d = c
	k = h
	l = b
	goto b
e:
	h = c + 4
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if o != 0 {
		goto i
	}
	q = c
	g = h
	goto f
a:
	return
d:
	j = b
	d = c
	k = h
	l = b + 4
	goto b
j:
	if u(l1) <= u(r) {
		goto h
	}
	t = *I(p.Add(a, v(u(b))+4))
	if t != 0 {
		b = t
		goto c
	}
	goto d
	goto d
}
func Fn13451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, s, f, t, e, w, g, x, k, y, l, z, A, n, C i
	var D, E, F, G, K, L, N, o, O, P, Q, R i
	var c, q, S, T, U j
	d = 0
	r = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	s = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	t = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(t)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	w = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if w&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = q
	x = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = y
	*I(p.Add(a, v(u(k))+8)) = l0
	*I(p.Add(a, u(l0))) = 9937024
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 105, 1))))
	*B(p.Add(a, v(u(l0))+105)) = b(l)
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	z = i(*B(p.Add(a, v(u(l1))+104)))
	*B(p.Add(a, v(u(l0))+104)) = b(z)
	A = *I(p.Add(a, v(u(l1))+80))
	*I(p.Add(a, v(u(l0))+80)) = A
	S = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, v(u(l0))+56)) = S
	n = 64
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))) = b(C)
	D = i(*B(p.Add(a, v(u(l1))+98)))
	*B(p.Add(a, v(u(l0))+98)) = b(D)
	E = *I(p.Add(a, u(l1)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 84, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		L = i(m.ExcTag)
		T = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = r
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if N != 1 {
		} else {
			o = 0
			*I(p.Add(a, v(u(l0))+36)) = o
			*B(p.Add(a, v(u(l0))+40)) = b(o)
			O = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, O)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(L)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = G
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(P)
	Q = i(*B(p.Add(a, v(u(l1))+103)))
	*B(p.Add(a, v(u(l0))+103)) = b(Q)
	R = *I(p.Add(a, v(u(l1))+44))
	*I(p.Add(a, v(u(l0))+44)) = R
	U = *J(p.Add(a, v(u(l1))+48))
	*J(p.Add(a, v(u(l0))+48)) = U
	return l0
}
func Fn13817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, k, l, n, d, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, e, F, G, f, H i
	var J j
	_, _ = r, A
	g = m.G0
	c = g - 784
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 308, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(d)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, u(c))) = c + 17
	*I(p.Add(a, v(u(c))+4)) = d
	o = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 76, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i) i)(m, l1, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+4))
	x = *I(p.Add(a, v(u(c))+8))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l2, t, w, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = i(*B(p.Add(a, v(u(c))+16)))
	if G != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+12)) = f
	*B(p.Add(a, v(u(c))+16)) = b(f)
	H = *I(p.Add(a, u(c)))
	Fn9058(m, H)
	a = m.M
c:
	m.G0 = c + 784
	return
a:
	return
b:
	D = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if E != 1 {
		goto d
	}
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*B(p.Add(a, v(u(c))+16)) = b(e)
	F = *I(p.Add(a, u(c)))
	Fn9058(m, F)
	a = m.M
d:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
}
func Fn15050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, k, d, l, z, A, n, C, D, E, o, q, F, ab, G i
	var ac, J, ad, K, L, N, O, P, Q, f, c, R, ae, j, af, S i
	var T, g, h, ag, r, U, ah, s, t, w, V, W, X, Y, Z, x i
	var aa, e i
	b = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = y + 6
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	l = d & -4
	if l == b {
		o = b
		goto h
	}
	z = b
	A = l
	n = k
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	D = base.I32_rotl((i(u(C*-862048943)>>17)|C*380141568)*461845907^z, i(13))*5 + -430675100
	E = A + -4
	if E != 0 {
		z = D
		A = E
		n = n + 4
		goto i
	}
	o = D
h:
	q = k + l
	F = 0
	switch d & 3 {
	default:
		L = o
	case 1:
		J = F
		goto b
	case 2:
		G = F
		goto c
	case 3:
		goto j
	}
k:
	N = L ^ d
	O = 16
	P = (i(u(N)>>(uint(O)%32)) ^ N) * -2048144789
	Q = (i(u(P)>>13) ^ P) * -1028477387
	f = i(u(Q)>>(uint(O)%32)) ^ Q
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		e = b
		goto a
	}
	R = base.I32_popcnt(c)
	if 1 < u(R) {
		goto l
	}
	j = (c + -1) & f
d:
	af = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(af+j<<2)), 0, 4)))
	if S == 0 {
		e = b
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if T == 0 {
		e = b
		goto a
	}
	g = T
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == f {
		goto n
	}
	if 1 < u(R) {
		goto o
	}
	r = h & (c + -1)
e:
	if r != j {
		e = b
		goto a
	}
f:
	aa = *I(p.Add(a, u(g)))
	if aa != 0 {
		g = aa
		goto m
	}
	e = b
a:
	return e
b:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	K = J ^ ad
	L = (i(u(K*-862048943)>>17)|K*380141568)*461845907 ^ o
	goto k
c:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	J = ac<<8 | G
	goto b
j:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	G = ab << 16
	goto c
l:
	if u(f) < u(c) {
		j = f
		goto d
	}
	ae = base.I32_rem_u_s(f, c)
	j = ae
	goto d
n:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	if ah != d {
		goto f
	}
	s = 0
	if d == s {
		x = s
		goto g
	}
	t = U + 6
	w = k
	V = d
p:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if W != X {
		goto q
	}
	Y = 1
	Z = V + -1
	if Z != 0 {
		t = t + Y
		w = w + Y
		V = Z
		goto p
	}
	x = s
g:
	if x != 0 {
		goto f
	}
	e = g
	goto a
o:
	if u(h) < u(c) {
		r = h
		goto e
	}
	ag = base.I32_rem_u_s(h, c)
	r = ag
	goto e
q:
	x = W - X
	goto g
}
func Fn15959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, c, k, l, d, n, e, f, o, q, g, r, s, h, t i
	var w i
	_, _ = r, t
	j = m.G0
	b = j - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4288, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	d = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if u(d+-1) < 7 {
		goto c
	}
	e = 0
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e<<3)), 11582112, 4)))
	o = Fn9471(m, l2, l0)
	a = m.M
	if o == 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if q == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l2
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = l0
	if l3 != 0 {
		goto e
	}
	g = 9359917
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	r = Fn16042(m, 17823484, l4, l5, 182863, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
g:
	m.G0 = b + 48
	return
a:
	return
c:
	e = d
	goto d
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+4)) = l1
	*I(p.Add(a, u(b))) = l0
	if l3 != 0 {
		goto h
	}
	h = 9359917
i:
	*I(p.Add(a, v(u(b))+8)) = h
	t = Fn16042(m, 17823484, l4, l5, 182842, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
e:
	g = l3
	goto f
h:
	h = l3
	goto i
}
func Fn16041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, h, b, k, g, c, l, n, o, q, r, s, t, w, e, x i
	var y, z, d i
	var A, C j
	f = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17704296, 4)))
	if i(u(k)>>(uint(l1)%32))&1 == f {
		d = f
		goto a
	}
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8)))
	if A&1024 == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	c = Fn9646(m, b+4, 9359917)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if n&128 != 0 {
		e = 0
		goto d
	}
	Fn15659(m, b+2, g, 859347, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	e = w ^ 1
d:
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		d = e
		goto a
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d & 1
c:
	d = 1
	goto a
b:
	return 0
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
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
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn16340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 1 {
	} else {
		c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 19, 1))))
		if -1 < c {
		} else {
			d = *I(p.Add(a, v(u(l1))+8))
			e = *I(p.Add(a, v(u(l1))+16))
			Fn9018(m, d, e&2147483647)
			a = m.M
		}
	}
	Fn9018(m, l1, 24)
	a = m.M
	return
}
func Fn16434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, e, f, E, h, k, F, l, G, n, o, q, r, H, K, s i
	var L, t, N, O, w, P, x, y, Q, R, b, z, S, T, U, V i
	var A, B, g, W, X, Y, C, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var c i
	var d j
	_ = H
	D = m.G0
	e = D - 16
	m.G0 = e
	f = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if E == -1 {
		c = f
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+24)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	F = *I(p.Add(a, v(u(l0))+28))
	l = *I(p.Add(a, v(u(l0))+40))
	G = *I(p.Add(a, v(u(l0))+44))
	n = F - h + l + G
	if u(n) < u(k) {
		goto c
	}
	o = n
d:
	*I(p.Add(a, v(u(l0))+48)) = o
	q = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+8))
	if u(q-r) < 5 {
		s = l
		goto e
	}
	H = Fn16429(m, l0+8, r, q+-4)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+40))
	s = K
e:
	L = *I(p.Add(a, v(u(l0))+32))
	if u(L) <= u(s) {
		goto f
	}
	Fn16430(m, l0)
	a = m.M
f:
	t = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, v(u(l0))+12))
	if t == N {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(l0))) = O
g:
	*I(p.Add(a, v(u(l0))+44)) = 0
	w = *I(p.Add(a, v(u(l0))+32))
	P = *I(p.Add(a, v(u(l0))+36))
	if u(P) < u((w+4)*l1) {
		c = f
		goto a
	}
	x = w * l1
	y = *I(p.Add(a, u(l0)))
	if y == 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	if u(y+x) <= u(Q) {
		goto i
	}
h:
	R = m.G0
	b = R - 16
	m.G0 = b
	z = *I(p.Add(a, v(u(l0))+48))
	S = *I(p.Add(a, v(u(l0))+28))
	T = *I(p.Add(a, v(u(l0))+20))
	U = *I(p.Add(a, v(u(l0))+40))
	V = *I(p.Add(a, v(u(l0))+44))
	A = S - T + U + V
	if u(A) < u(z) {
		goto j
	}
	B = A
k:
	*I(p.Add(a, v(u(l0))+48)) = B
	Fn16432(m, l0+20)
	a = m.M
	g = 0
	*I(p.Add(a, v(u(l0))+28)) = g
	d = 0
	*J(p.Add(a, v(u(l0))+20)) = d
	Fn16433(m, l0+8)
	a = m.M
	*I(p.Add(a, v(u(l0))+16)) = g
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	*J(p.Add(a, u(b))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	Fn14616(m, b+12)
	a = m.M
	*J(p.Add(a, u(l0))) = d
	*J(p.Add(a, v(u(l0))+40)) = d
	m.G0 = b + 16
	W = Fn16435(m, l0, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		c = f
		goto a
	}
	Fn16436(m, l0+20, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
i:
	C = 0
	Z = *I(p.Add(a, v(u(l0))+24))
	aa = *I(p.Add(a, v(u(l0))+20))
	if u(l1) <= u((Z-aa)>>2) {
		c = C
		goto a
	}
l:
	ab = *I(p.Add(a, v(u(l0))+32))
	Fn14587(m, e+8, l0, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+32))
	Fn14588(m, l0+20, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = ad + af
	ag = *I(p.Add(a, v(u(l0))+24))
	ah = *I(p.Add(a, v(u(l0))+20))
	if u((ag-ah)>>2) < u(l1) {
		goto l
	}
	c = C
a:
	m.G0 = e + 16
	return c
c:
	o = k
	goto d
j:
	B = z
	goto k
b:
	return 0
}
func Fn16933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, n, o, q, r, s, t, d, w, e, f, x, g, y i
	var h, z, A, C, D, j, E, F, G, H i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if k != 0 {
		goto d
	}
	l = i(*B(p.Add(a, v(u(c))+272)))
	if l != 1 {
		goto b
	}
	n = i(*B(p.Add(a, v(u(c))+57)))
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 776, 4)))
	m.T0[q].(func(*base.Module, i))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = Fn16931(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	d = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	*J(p.Add(a, u(l1))) = 1
	return l1
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if y != 1 {
		goto f
	}
	h = *I(p.Add(a, v(u(l0))+240))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 152, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = g
	*B(p.Add(a, v(u(l1))+12)) = b(g)
	*J(p.Add(a, u(l1))) = 1
	return l1
c:
	return 0
d:
	f = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	if f == 0 {
		goto g
	}
	goto c
a:
	return 0
f:
	j = *I(p.Add(a, v(u(l0))+236))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 152, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
}
func Fn17829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, h, k, q, r, s, l, t, w, c, x, y, z, f, A i
	var C, d, D, n, E, F, g i
	var G, H j
	_ = A
	e = l1
	o = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h&1 == 0 {
		goto c
	}
	k = Fn9012(m, 24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	l = Fn17833(m, k, l0, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = l
	g = l
b:
	*I(p.Add(a, v(u(l0))+36)) = g
	return
c:
	if h&8 == 0 {
		goto e
	}
	c = Fn9012(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10038476
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = z
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = f
	if f == 17640232 {
		goto f
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(1))))
f:
	H = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = H
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(e)
	C = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = c
	g = c
	goto b
d:
	w = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	Fn9018(m, k, 24)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
a:
	return
e:
	d = Fn9012(m, 12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))) = b(e)
	*I(p.Add(a, u(d))) = 10038568
	*I(p.Add(a, v(u(n))+4)) = d
	g = d
	goto b
}
func Fn17987(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, e, c, s, f, g, t, w, x, y, z i
	var A, B, C, D, E i
	var k, d, F, G j
	_, _, _, _, _ = q, t, x, B, D
	l = m.G0
	b = l - 48
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if k == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	n = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(n)
	Fn17988(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17825984, 4)))
	*I(p.Add(a, v(u(b))+8)) = r
	F = *J(p.Add(a, base.MemoryEA(m, 0, 17825992, 8)))
	*J(p.Add(a, v(u(b))+16)) = F
	e = *I(p.Add(a, v(u(l0))+20))
	if e != 0 {
		f = e
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	f = c
d:
	g = l0 + 104
	t = Fn17708(m, b+24, b+8, g, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn17672(m, g, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn17976(m, l0, 15, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = Fn17561(m, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return base.B2i32(k != 0)
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn17561(m, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn18000(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, e, c, s, f, g, t, w, x, y, z i
	var A, B, C, D, E i
	var k, d, F, G j
	_, _, _, _, _ = q, t, x, B, D
	l = m.G0
	b = l - 48
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if k == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	n = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(n)
	Fn17596(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17826008, 4)))
	*I(p.Add(a, v(u(b))+8)) = r
	F = *J(p.Add(a, base.MemoryEA(m, 0, 17826016, 8)))
	*J(p.Add(a, v(u(b))+16)) = F
	e = *I(p.Add(a, v(u(l0))+20))
	if e != 0 {
		f = e
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	f = c
d:
	g = l0 + 104
	t = Fn17708(m, b+24, b+8, g, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn17672(m, g, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn17976(m, l0, 18, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = Fn17561(m, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return base.B2i32(k != 0)
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn17561(m, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn18085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, r, s, g, h, t, k, w, l, x, y, z, A, d, C i
	var D, E, n, F, c, o i
	var e, G, K, L j
	f = 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 1))))
	if q != f {
		o = f
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 305, 1))))
	if r != 1 {
		goto e
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 101, 1))) = b(s)
e:
	g = *I(p.Add(a, v(u(l0))+272))
	if g != 0 {
		c = g
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+276))
	if h == 0 {
		goto b
	}
	e = *J(p.Add(a, v(u(l1))+88))
	G = *J(p.Add(a, v(u(l0))+280))
	if v(G) <= v(e) {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+base.I32_wrap_i64(e)<<2)), 0, 4)))
	c = t
a:
	*I(p.Add(a, v(u(l1))+16)) = c
	L = *J(p.Add(a, v(u(l1))+88))
	*J(p.Add(a, v(u(l1))+88)) = L + 1
	o = 1
d:
	return o
b:
	F = *I(p.Add(a, v(u(l0))+104))
	c = F
	goto a
f:
	k = *I(p.Add(a, v(u(l0))+268))
	if k != 0 {
		c = k
		goto a
	}
	w = i(*B(p.Add(a, v(u(l0))+304)))
	if w == 1 {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+4))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 56, 4)))
	m.T0[y].(func(*base.Module, i, j))(m, l, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+24)) = 12
	A = *I(p.Add(a, v(u(l0))+104))
	*I(p.Add(a, v(u(l1))+16)) = A
	K = *J(p.Add(a, v(u(l1))+88))
	*J(p.Add(a, v(u(l1))+88)) = K + 1
	d = Fn17684(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))))
	if E&4096 != 0 {
		goto g
	}
	n = D
h:
	*I(p.Add(a, v(u(l1))+20)) = n
	return 0
c:
	return 0
g:
	n = d
	goto h
}
func Fn18121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, o, b, q, r, s, d, t, w, e, x, y, z, f i
	var A, g, C, h, D, c, E, F, j, G, K, L i
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if k&4 != 0 {
		goto d
	}
	l = Fn17716(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn18086(m, l0, l1, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = 20
	b = Fn17657(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))))
	if s&4096 != 0 {
		goto e
	}
	d = r
f:
	*I(p.Add(a, v(u(l1))+20)) = d
	return 0
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 265, 1))))
	if t != 0 {
		goto g
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 266, 1))))
	if w&1 == 0 {
		goto b
	}
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, v(u(l0))+240))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	f = m.T0[z].(func(*base.Module, i, i) i)(m, e, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4))) = f
	g = *I(p.Add(a, v(u(l0))+240))
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, f, i(0), g)
b:
	C = *I(p.Add(a, v(u(l0))+224))
	if C == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = *I(p.Add(a, v(u(l0))+232))
	c = D<<2 + 4
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	j = m.T0[F].(func(*base.Module, i, i) i)(m, h, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8))) = 0
	*I(p.Add(a, v(u(l1))+64)) = j
	if c == 0 {
		goto c
	}
	base.MemoryFill(m, j, i(0), c)
c:
	K = Fn18087(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
a:
	return 0
e:
	d = b
	goto f
}
func Fn18173(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, y, H, K, L, N, z, f, O, A, g, t, P, Q, R, S i
	var c, T, U, V, W, h, d, l, X, Y, Z, n, o, aa, ab, ac i
	var q, w, r, ad, ae, af, s, ag, ah, e, C, D, E, ai, x, F i
	var aj j
	_ = ag
	G = m.G0
	y = l0 + 72
	Fn25478(m, y)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1156, 4)))
	Fn23201(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	z = 0
	*I(p.Add(a, v(u(l0))+1156)) = z
	f = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1024, 4))) = O
	A = *I(p.Add(a, v(u(f))+8))
	if A == z {
		c = f
		goto f
	}
	g = A
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	P = *I(p.Add(a, u(g)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	m.T0[Q].(func(*base.Module, i))(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+8)) = t
	if t != 0 {
		g = t
		goto g
	}
	S = *I(p.Add(a, u(l0)))
	c = S
f:
	aj = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aj
	T = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1624, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6384, 4))) = U
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1628, 4)))
	*I(p.Add(a, v(u(c))+v(k[4]))) = V
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1632, 4)))
	*I(p.Add(a, v(u(c))+1736)) = W
	h = 1
	d = *I(p.Add(a, v(u(c))+1736))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if d == l {
		n = h
		goto b
	}
	if l == 0 {
		n = 1
		goto b
	}
	if l == 15060140 {
		n = 1
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Z = Fn9471(m, X, Y)
	a = m.M
	n = base.B2i32(d == 15060140) | base.B2i32(Z == 0)
b:
	*B(p.Add(a, v(u(c))+v(k[5]))) = b(n)
	o = *I(p.Add(a, v(u(c))+1752))
	if d == o {
		q = h
		goto c
	}
	if o == 0 {
		q = h
		goto c
	}
	if o == 15060140 {
		q = h
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	ac = Fn9471(m, aa, ab)
	a = m.M
	q = base.B2i32(d == 15060140) | base.B2i32(ac == 0)
c:
	*B(p.Add(a, v(u(c))+v(k[6]))) = b(q)
	w = 1
	r = *I(p.Add(a, v(u(c))+1732))
	if d == r {
		s = w
		goto d
	}
	if r == 0 {
		s = w
		goto d
	}
	if r == 15060140 {
		s = w
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	af = Fn9471(m, ad, ae)
	a = m.M
	s = base.B2i32(d == 15060140) | base.B2i32(af == 0)
d:
	*B(p.Add(a, v(u(c))+v(k[7]))) = b(s)
	ag = Fn25468(m, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = l0 + 4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if C == 0 {
		goto h
	}
	D = 0
	*I(p.Add(a, u(e))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = D
	E = 18399584
	*I(p.Add(a, v(u(e))+8)) = E
	*I(p.Add(a, v(u(e))+4)) = E
	ai = *I(p.Add(a, v(u(e))+16))
	*I(p.Add(a, v(u(e))+12)) = ai
	x = C
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	if F != 0 {
		x = F
		goto i
	}
h:
	return l0
e:
	m.ExcPending = 0
	m.G0 = G
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn20305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, y, g, k, e, z, l, A, f, C, n, D, o, E, q, r i
	var s, F, G, K, L, N, O, P, t i
	var d, w, x j
	_ = O
	c = Fn9798(m, 184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l2 != 2 {
		goto c
	}
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = d
	z = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(c))+44)) = l
	*B(p.Add(a, v(u(c))+40)) = b(e)
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, u(c))) = 9948048
	A = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(A)
	*H(p.Add(a, v(u(c))+96)) = h(e)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = d
	f = 1
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = d
	C = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if C&4096 != 0 {
		goto d
	}
	n = 3
e:
	*I(p.Add(a, v(u(c))+52)) = n
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = w
	D = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = E
	*I(p.Add(a, v(u(o))+8)) = c
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = x
	q = 0
	*B(p.Add(a, v(u(c))+111)) = b(q)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = x
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(r)
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = q
	*I(p.Add(a, v(u(c))+124)) = g
	*I(p.Add(a, v(u(c))+120)) = k
	*I(p.Add(a, v(u(c))+116)) = c + 120
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 111, 1))))
	G = r | F
	*B(p.Add(a, v(u(c))+111)) = b(G)
f:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(t)
	*I(p.Add(a, v(u(c))+172)) = t
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10060120
b:
	return c
a:
	return 0
c:
	if c == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn17569(m, c, K, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
d:
	n = f
	goto e
}
func Fn20439(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, q, r, s, d, e, t, w, x, y i
	var f, g, z, A, C, D, E, F, G, J i
	_, _, _ = r, x, C
	j = m.G0
	b = j - 16
	m.G0 = b
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if k != 1 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = i(*S(p.Add(a, v(u(l0))+11)))
	if n < 0 {
		goto c
	}
	c = l0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	o = *I(p.Add(a, base.MemoryEA(m, 0, 23988056, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, b+12, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 2))) = h(d)
	e = *I(p.Add(a, v(u(l0))+16))
	if e == d {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	f = 0
	*I(p.Add(a, v(u(l0))+16)) = f
	g = *I(p.Add(a, v(u(l0))+12))
	if g == f {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = 0
	F = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < F {
		goto g
	}
	G = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, G, J&2147483647)
	a = m.M
g:
	m.G0 = b + 16
	return l0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l
	goto d
h:
	return 0
}
func Fn20682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) int32 {
	a := m.M
	var r, c, s, t, d, w, f, x, k, g, l, n, e, o, y, z i
	var A, C, q i
	var h, D, E, F, G j
	_, _ = w, A
	r = l2
	c = 0
	s = m.G0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8))) = l3
	*B(p.Add(a, v(u(l0))+341)) = b(r)
	*B(p.Add(a, v(u(l0))+340)) = b(c)
	*I(p.Add(a, v(u(l0))+336)) = c
	*J(p.Add(a, v(u(l0))+328)) = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = *I(p.Add(a, v(u(l1))+4))
	w = base.B2i32(d < c)
	if d < c {
		goto a
	}
	f = d
b:
	if f == 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l1))+8))
	if d < c {
		goto d
	}
	k = l1 + 8
e:
	g = k
	l = f << 2
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	if e != 0 {
		goto g
	}
	o = 0
h:
	Fn20683(m, l0, n, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
	F = *J(p.Add(a, v(u(l0))+328))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	*J(p.Add(a, v(u(l0))+328)) = F | G
j:
	q = l + -4
	if q != 0 {
		g = g + 4
		l = q
		goto f
	}
c:
	return l0
a:
	f = t
	goto b
d:
	k = x
	goto e
g:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
	o = base.B2i32(D&l4 != 0)
	goto h
i:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = s
	A = Fn13942(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto k
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
k:
	return 0
}
func Fn20969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, s, d j
	var e, f, g, t, w, x, y, z, A, h, k, B, l, n, b, c i
	var C, D, E, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = q
	e = 8
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = r
	*I(p.Add(a, u(l0))) = 10214688
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = s
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l4
	if base.I32_wrap_i64(d) != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1736, 4)))
	g = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i, i, i) i)(m, f, t, w, 545063, 17, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+36))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if k == l {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+24))
	b = k
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if C != 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = D + 17
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	*I(p.Add(a, v(u(c))+8)) = E + -17
d:
	o = *I(p.Add(a, u(b)))
	if o != l {
		b = o
		goto c
	}
a:
	return l0
b:
	return 0
}
func Fn21354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_ = n
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = Fn9646(m, d+8, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, f, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return r
a:
	return 0
c:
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
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn21375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_ = n
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = Fn9646(m, d+8, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, f, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return r
a:
	return 0
c:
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
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn21379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, 389297)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A i
	var B, C j
	_ = l
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = Fn9646(m, d+8, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
d:
	q = Fn28845(m, f, b, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return q
a:
	return 0
c:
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
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
e:
	o = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
}
func Fn21400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, b, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_ = n
	e = m.G0
	c = e - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn9646(m, c+4, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = Fn9646(m, d+8, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, f, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
f:
	m.G0 = c + 16
	return r
a:
	return 0
c:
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
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn21488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, f, n, o, q, r, s, t, c, d, w, x, y, z, e i
	var A, B, g, h, C, D, E, F, G, j, H, J, K, L, k i
	l = m.G0
	b = l - 208
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if f == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 372, 4)))
	if o == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+144))
	if c != 0 {
		goto d
	}
	g = 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = g
	h = b + 16
	C = Fn9423(m, h, 191, 1016837, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l2, h, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	k = F
f:
	m.G0 = b + 208
	return k
a:
	j = *I(p.Add(a, v(u(l0))+20))
	H = Fn9478(m, j)
	a = m.M
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, l2, j, H)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		k = K
		goto f
	}
b:
	return 0
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d == 0 {
		e = c
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if w == 0 {
		e = c
		goto c
	}
	x = *I(p.Add(a, v(u(d))+24))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	e = z
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 372, 4)))
	g = B
	goto e
}
func Fn21577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, k, d, l, n, o, e, q, r, s, t, w, x, y, z i
	var A, B, C, f i
	var c j
	_ = w
	g = m.G0
	b = g - 48
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	k = m.G1
	d = k + 384
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = n
	e = Fn9798(m, 128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	f = 1
c:
	m.G0 = b + 48
	return f
b:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	s = Fn14813(m, e, 860631, 78, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = s
	w = Fn12335(m, b+16, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l1, y, b+16, 5)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		f = B
		goto c
	}
a:
	return 0
}
func Fn22008(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _ = n, r
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn9646(m, c+4, 404805)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = Fn9782(m, d+8, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, l1, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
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
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn22024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, d, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C, D j
	_, _ = n, r
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn9646(m, c+4, 389739)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn52206(m, 20, 16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	n = Fn9782(m, d+8, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
d:
	r = Fn28845(m, l1, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(b)))
	B = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, B&2147483647)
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
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto b
}
func Fn22143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, c, l, A, Y, Z, C, aa, ab, ac, ad, n, o, f, D, q i
	var ae, E, af, F, G, K, ag, ah, ai, L, aj, r, ak, N, al, s i
	var am, e, O, t, P, an, w, Q, x, ao, ap, y, aq i
	var g, d, R, S, T, z, V, W j
	X = m.G0
	c = X - 1328
	m.G0 = c
	l = Fn12388(m, c+16)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 196, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = Y
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = Z
	C = 1
	aa = Fn15144(m, l1, C, l, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto e
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	n = 1591
	o = 0
	f = -40
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[8]))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[9]))), 0, 4)))
	if n < q {
		goto b
	}
	if D+q <= n {
		goto b
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	E = 2
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+(n-q)<<(uint(E)%32)+o<<(uint(E)%32))), 0, 4)))
	G = af
g:
	K = 0
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K, i(14844664), 4)))))
	m.T0[ag].(func(*base.Module, i, i, i))(m, 1526, G, K)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
h:
	m.G0 = c + 1328
	return
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 1))))
	if ai == 0 {
		goto i
	}
	y = 63048
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = y
	Fn52178(m, 1526, 0, c)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto h
	}
a:
	return
j:
	G = 433701
	goto g
b:
	F = f + 4
	if F != 0 {
		o = D + o
		f = F
		goto f
	}
	goto j
i:
	L = *I(p.Add(a, v(u(l0))+120))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 106, 1))))
	if aj != 0 {
		y = 878768
		goto c
	}
	g = *J(p.Add(a, v(u(l0))+184))
	r = c + 1216
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 107, 1))))
	if ak != 0 {
		goto k
	}
	N = -10
l:
	al = m.G0
	s = al - 16
	m.G0 = s
	if -1 < g {
		d = g
		e = r
		goto d
	}
	if -1 < N {
		d = g
		e = r
		goto d
	}
	am = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(am)
	d = 0 - g
	e = c + 1217
d:
	O = Fn65655(m, s+15, d)
	a = m.M
	t = e + O
	if O&1 != 0 {
		goto m
	}
	w = t
	T = d
n:
	if u(w) <= u(e) {
		goto o
	}
	Q = w
	z = T
p:
	x = Q + -2
	V = 100
	W = base.I64_div_u_s(z, V)
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(z-W*V)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))) = h(ao)
	if u(e) < u(x) {
		Q = x
		z = W
		goto p
	}
o:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ap)
	m.G0 = s + 16
	y = c + 1216
	goto c
k:
	N = 10
	goto l
m:
	P = t + -1
	R = 10
	S = base.I64_div_u_s(d, R)
	an = base.I32_wrap_i64(d-S*R) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(an)
	w = P
	T = S
	goto n
}
func Fn22410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, w, g, x, k, y, z, A, C, D, E, n, o, d i
	var e, q, F, l, c, G, j, J, K, L, N, O, P, Q, f i
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if r != 1 {
		goto d
	}
	s = Fn22395(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	return s
d:
	w = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = w + 1
	g = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if x != 0 {
		d = 11
		e = g
		goto a
	}
	k = 7
	y = *I(p.Add(a, v(u(l1))+12))
	if y != 0 {
		d = k
		e = g
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+16))
	if z != 0 {
		d = k
		e = g
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+20))
	if A != 0 {
		d = k
		e = g
		goto a
	}
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, v(u(l1))+4))
	E = *I(p.Add(a, v(u(l1))+8))
	n = C | D | E
	if n != 0 {
		goto e
	}
	o = 0
f:
	d = o
	e = base.B2i32(n == 0)
a:
	q = 1
	F = *I(p.Add(a, v(u(l0))+16))
	l = d + q
	c = Fn22387(m, F, l, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if c == 0 {
		f = q
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	j = 0
	if e != 0 {
		f = j
		goto b
	}
	J = *I(p.Add(a, u(l1)))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(J)
	K = *I(p.Add(a, v(u(l1))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(K)
	L = *I(p.Add(a, v(u(l1))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(L)
	if l == 5 {
		f = j
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(N)
	O = *I(p.Add(a, v(u(l1))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(O)
	P = *I(p.Add(a, v(u(l1))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(P)
	if l == 8 {
		f = j
		goto b
	}
	Q = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = Q
	f = j
b:
	return f
c:
	return 0
e:
	o = 4
	goto f
}
func Fn22412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, g, w, h, j, x, y, z, A, k, d, e, f i
	var C, c, D, E, l, F, n, o, G, H, J, K i
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if q != 1 {
		goto e
	}
	r = Fn22397(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	return r
e:
	t = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = t + 1
	g = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if w != 0 {
		d = 12
		e = g
		f = g
		goto a
	}
	h = 8
	j = 1
	x = *I(p.Add(a, v(u(l1))+12))
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+16))
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+20))
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+8))
	if A != 0 {
		d = h
		e = 0
		f = j
		goto a
	}
	k = 0
	d = k
	e = 1
	f = k
a:
	C = *I(p.Add(a, v(u(l0))+16))
	c = Fn22387(m, C, d|1, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if c == 0 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	if e != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l1))+8))
	l = *I(p.Add(a, v(u(l1))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(F)
	n = 24
	o = base.I32_div_u_s(l, n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 4))) = E + o
	G = l - o*n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(G)
	H = *I(p.Add(a, v(u(l1))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))) = b(H)
	J = *I(p.Add(a, v(u(l1))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(J)
	if f != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l1))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 9, 4))) = K
c:
	return 0
d:
	return 0
b:
	d = h
	e = 0
	f = j
	goto a
}
func Fn22463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, e, f i
	g = l5
	h = l15
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = l14
	*B(p.Add(a, v(u(l0))+164)) = b(h)
	*I(p.Add(a, v(u(l0))+160)) = l4
	*I(p.Add(a, v(u(l0))+156)) = l3
	*I(p.Add(a, v(u(l0))+152)) = l9
	*I(p.Add(a, v(u(l0))+144)) = l17
	*I(p.Add(a, v(u(l0))+140)) = l18
	*I(p.Add(a, v(u(l0))+128)) = l16
	*I(p.Add(a, v(u(l0))+56)) = l10
	*I(p.Add(a, v(u(l0))+52)) = l13
	*I(p.Add(a, v(u(l0))+40)) = l6
	c = 0
	*B(p.Add(a, v(u(l0))+37)) = b(c)
	*B(p.Add(a, v(u(l0))+36)) = b(g)
	*I(p.Add(a, v(u(l0))+28)) = l8
	*I(p.Add(a, v(u(l0))+24)) = l7
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+16)) = l11
	*I(p.Add(a, v(u(l0))+12)) = l12
	*I(p.Add(a, u(l0))) = 10270160
	*I(p.Add(a, v(u(l0))+148)) = l13 + l7
	if l6 != 0 {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 18, 1))))
		k = i(*H(p.Add(a, v(u(l6))+14)))
		e = k
		f = base.B2i32(j&128 == 0)
	} else {
		d = 0
		e = d
		f = d
	}
	*B(p.Add(a, v(u(l0))+48)) = b(f)
	*I(p.Add(a, v(u(l0))+44)) = e
	base.MemoryFill(m, l0+60, i(0), i(64))
	return l0
}
func Fn23159(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, g, k, l, t, n, o, q, c, r, s, w, x, d, e i
	var f, y i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if h&16 == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+44))
	g = *I(p.Add(a, v(u(l1))+24))
	if u(g) <= u(j) {
		k = j
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = g
	k = g
d:
	n = k
	o = l1 + 20
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = n - q
	if 2147483640 <= u(c) {
		goto f
	}
	if u(c) < 11 {
		goto g
	}
	r = c | 7
	s = Fn11139(m, l0, r+1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r + -2147483647
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = c
	d = s
h:
	if c == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryCopy(m, d, q, c)
	e = d
	f = c
a:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))) = b(y)
	return
c:
	if h&8 == 0 {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(l)
		e = l0
		f = l
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+16))
	n = t
	o = l1 + 8
	goto e
f:
	Fn11140(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	if c != 0 {
		d = l0
		goto h
	}
	e = l0
	f = 0
	goto a
b:
	return
}
func Fn23496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, b, g, e, h, k, l, n, o, q, r, s, t, d, w i
	var x i
	var y j
	f = m.G0
	c = f - 80
	m.G0 = c
	b = Fn23497(m, c+16, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1 + -4
	if u(l1) < 9 {
		d = 0
		goto a
	}
	e = 0
	h = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	l = Fn23498(m, k, l0+4, c+12, 0, 1, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if l == 0 {
		d = e
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 1))))
	if s&1 == 0 {
		d = e
		goto a
	}
	t = *I(p.Add(a, v(u(b))+52))
	d = base.B2i32(t == l0+l1)
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10279292
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < w {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, x)
	a = m.M
d:
	m.G0 = c + 80
	return d
b:
	return 0
c:
	o = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10279292
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < q {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9058(m, r)
	a = m.M
e:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto b
}
func Fn23608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, d, o, b, c, e, f, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, g, F, G, H, J, K, L, N, O i
	var h i
	_ = z
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	c = b + 2
	if u(o+c) <= u(d) {
		goto b
	}
	e = 512
	if u(e) < u(c) {
		goto c
	}
	f = e
d:
	q = Fn28751(m, l1, d+f+-1, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		h = 1
		goto e
	}
b:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if y != 7 {
		goto f
	}
	z = Fn28764(m, l1, 850271, 18)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 24, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
e:
	return h
a:
	return 0
c:
	f = c
	goto d
f:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = b + 1
	if g == 0 {
		goto h
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	base.MemoryCopy(m, F+G, H, g)
h:
	J = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = J + b
	goto g
}
func Fn23741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, r, c, g, h, s, e, t, w, f, d, x, y, k, z, A i
	var C, l, q, D, n i
	var E, F j
	_ = y
	o = l1
	r = m.G0
	c = r - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(h) <= u(g) {
		d = g
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	e = g
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+1+t)), 0, 1))))
	if w&8 == 0 {
		d = e
		goto a
	}
	f = e + 1
	*I(p.Add(a, u(l0))) = f
	if f != h {
		e = f
		goto c
	}
	d = f
a:
	if u(h) <= u(d) {
		goto d
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if x == o&255 {
		goto e
	}
d:
	y = 0
	E = *J(p.Add(a, base.MemoryEA(m, 0, 468385, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, 0, 468390, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 8))) = F
	*B(p.Add(a, v(u(c))+2)) = b(o)
	k = 1
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901520, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = Fn9478(m, c)
	a = m.M
	l = C + k
	q = Fn52207(m, z, A, l, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	if l == 0 {
		n = k
		goto b
	}
	base.MemoryCopy(m, q, c, l)
	n = k
b:
	m.G0 = c + 32
	return n
e:
	*I(p.Add(a, u(l0))) = d + 1
	n = 0
	goto b
f:
	return 0
}
func Fn23764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, q, g, r, s, d, t, f, w, e i
	var h j
	k = m.G0
	c = k - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	Fn15659(m, c+30, l, 859234, 12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))))
	if o != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 859234
	Fn52178(m, 1227, 0, c+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 32
	return e
a:
	return 0
c:
	g = Fn23828(m, l1, l0+56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = g
	if g != 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 393658
	Fn52178(m, 1524, 0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 1
	goto b
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(t+-3) < 2 {
		e = 0
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = h
	f = 0
	*I(p.Add(a, v(u(d))+588)) = f
	*B(p.Add(a, v(u(d))+76)) = b(f)
	*I(p.Add(a, v(u(d))+72)) = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = h
	e = f
	goto b
}
func Fn24038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, b, n, O, P, o, h, Q, R, q, r, s, S, T, t, w i
	var U, V, x, y, z, f, A, B, W, C, D, g, X, Y, E, F i
	var Z, aa, G, ab i
	var c, d, e, H, k, ac, K, l, L, ad j
	N = m.G0
	b = N - 64
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = base.I32_wrap_i64(c)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = 2
	d = 32
	h = base.I32_wrap_i64(j(v(c)>>(uint(d)%64))) + -1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<(uint(o)%32)+i(u(h)>>6)&67108860)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+h&255<<(uint(o)%32))), 0, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = e
	H = base.I64_extend_i32_u(h)<<(uint(d)%64) | c&4294967295
	*J(p.Add(a, v(u(b))+8)) = H
	*J(p.Add(a, u(b))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*J(p.Add(a, v(u(b))+48)) = H
	*J(p.Add(a, v(u(b))+40)) = c
	q = b + 24
	k = *J(p.Add(a, u(b)))
	r = base.I32_wrap_i64(j(v(k) >> (uint(d) % 64)))
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	K = j(v(ac) >> (uint(d) % 64))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	L = j(v(l) >> (uint(d) % 64))
	if K == L {
		E = r
	} else {
		s = base.I32_wrap_i64(k)
		S = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
		T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
		t = 2
		w = base.I32_wrap_i64(l)
		U = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
		V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
		x = base.I32_wrap_i64(L)
		y = r
		for {
			z = -1
			f = y + z
			A = 6
			B = 67108860
			W = *I(p.Add(a, base.MemoryEA(m, v(u(S+T<<(uint(t)%32)+i(u(f)>>(uint(A)%32))&B)), 0, 4)))
			C = 255
			D = 2
			g = x + z
			X = *I(p.Add(a, base.MemoryEA(m, v(u(U+V<<(uint(t)%32)+i(u(g)>>(uint(A)%32))&B)), 0, 4)))
			Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+g&C<<(uint(D)%32))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(W+f&C<<(uint(D)%32))), 0, 4))) = Y
			if base.I32_wrap_i64(K) != g {
				x = g
				y = f
				continue
			}
			break
			break
		}
		E = f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = base.I64_extend_i32_u(E)<<32 | k&4294967295
	ad = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ad
	F = base.I32_wrap_i64(e)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	G = 2
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(Z+aa<<(uint(G)%32)+base.I32_wrap_i64(j(v(e)>>38))&67108860)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+base.I32_wrap_i64(j(v(e)>>32))&255<<(uint(G)%32))), 0, 4))) = R
	m.G0 = b + 64
	return
}
func Fn24341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, g, k, l, f, d i
	var e j
	a = Fn11999(m, l0, l1, l2)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	k = 31
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 104, 1))) = b(k)
	l = 5
	*B(p.Add(c, v(u(a))+98)) = b(l)
	*I(p.Add(c, v(u(a))+80)) = 23
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 188, 8))) = e
	*J(p.Add(c, v(u(a))+180)) = 12884901889
	f = 15060140
	*I(p.Add(c, v(u(a))+176)) = f
	d = 0
	*B(p.Add(c, v(u(a))+172)) = b(d)
	*I(p.Add(c, v(u(a))+168)) = l4
	*I(p.Add(c, v(u(a))+164)) = d
	*I(p.Add(c, v(u(a))+160)) = l3
	*I(p.Add(c, u(a))) = 9905308
	*H(p.Add(c, base.MemoryEA(m, v(u(a)), 248, 2))) = h(d)
	*I(p.Add(c, v(u(a))+244)) = d
	*B(p.Add(c, v(u(a))+240)) = b(d)
	*I(p.Add(c, v(u(a))+236)) = d
	*I(p.Add(c, v(u(a))+232)) = f
	*J(p.Add(c, v(u(a))+224)) = e
	*B(p.Add(c, v(u(a))+220)) = b(d)
	*I(p.Add(c, v(u(a))+216)) = d
	*I(p.Add(c, v(u(a))+212)) = f
	*J(p.Add(c, base.MemoryEA(m, v(u(a+196)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+204)), 0, 8))) = e
	*B(p.Add(c, v(u(a))+132)) = b(d)
	return a
}
func Fn24910(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, e, c, s, f, g, t, w, x, y, z i
	var A, B, C, D, E i
	var k, d, F, G j
	_, _, _, _, _ = q, t, x, B, D
	l = m.G0
	b = l - 48
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if k == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	n = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(n)
	Fn24911(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17903504, 4)))
	*I(p.Add(a, v(u(b))+8)) = r
	F = *J(p.Add(a, base.MemoryEA(m, 0, 17903512, 8)))
	*J(p.Add(a, v(u(b))+16)) = F
	e = *I(p.Add(a, v(u(l0))+20))
	if e != 0 {
		f = e
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	f = c
d:
	g = l0 + 104
	t = Fn17708(m, b+24, b+8, g, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn17672(m, g, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn24900(m, l0, 15, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = Fn17561(m, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return base.B2i32(k != 0)
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn17561(m, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn24923(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, q, r, e, c, s, f, g, t, w, x, y, z i
	var A, B, C, D, E i
	var k, d, F, G j
	_, _, _, _, _ = q, t, x, B, D
	l = m.G0
	b = l - 48
	m.G0 = b
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if k == 0 {
		goto c
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = d
	n = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 46, 2))) = h(n)
	Fn24924(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17903528, 4)))
	*I(p.Add(a, v(u(b))+8)) = r
	F = *J(p.Add(a, base.MemoryEA(m, 0, 17903536, 8)))
	*J(p.Add(a, v(u(b))+16)) = F
	e = *I(p.Add(a, v(u(l0))+20))
	if e != 0 {
		f = e
		goto d
	}
	c = Fn9012(m, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+24)) = c
	f = c
d:
	g = l0 + 104
	t = Fn17708(m, b+24, b+8, g, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn17672(m, g, b+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	Fn24900(m, l0, 18, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	D = Fn17561(m, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return base.B2i32(k != 0)
a:
	return 0
b:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn17561(m, b+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn25305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, t, g, w, f, x, k, y, l, z, e, n, o, A, C, q i
	var D, E, F, G, K, L i
	var c, r, s, N, O j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	t = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	g = 15060140
	*I(p.Add(a, v(u(l0))+44)) = g
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = g
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	w = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(w)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	f = 1
	*B(p.Add(a, v(u(l0))+76)) = b(f)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(f)
	*J(p.Add(a, v(u(l0))+56)) = c
	x = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if x&4096 != 0 {
		k = f
	} else {
		k = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = r
	y = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = z
	*I(p.Add(a, v(u(l))+8)) = l0
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = s
	e = 1
	*I(p.Add(a, v(u(l0))+136)) = e
	*B(p.Add(a, v(u(l0))+132)) = b(e)
	*I(p.Add(a, v(u(l0))+128)) = e
	*I(p.Add(a, v(u(l0))+112)) = 0
	*I(p.Add(a, v(u(l0))+120)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = 2147483647
	*I(p.Add(a, v(u(l0))+160)) = l1
	*I(p.Add(a, u(l0))) = 9917552
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 111, 1))))
	*B(p.Add(a, v(u(l0))+111)) = b(n)
	N = *J(p.Add(a, v(u(l2))+56))
	*J(p.Add(a, v(u(l0))+56)) = N
	o = 64
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 1))) = b(A)
	C = i(*B(p.Add(a, v(u(l2))+98)))
	*B(p.Add(a, v(u(l0))+98)) = b(C)
	q = 52
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2+q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = D
	O = *J(p.Add(a, v(u(l2))+44))
	*J(p.Add(a, v(u(l0))+44)) = O
	E = *I(p.Add(a, v(u(l2))+80))
	*I(p.Add(a, v(u(l0))+80)) = E
	F = i(*B(p.Add(a, v(u(l2))+104)))
	*B(p.Add(a, v(u(l0))+104)) = b(F)
	G = i(*B(p.Add(a, v(u(l2))+107)))
	*B(p.Add(a, v(u(l0))+107)) = b(G)
	K = i(*B(p.Add(a, v(u(l2))+109)))
	*B(p.Add(a, v(u(l0))+109)) = b(K)
	L = n | 16
	*B(p.Add(a, v(u(l0))+111)) = b(L)
	*B(p.Add(a, v(u(l0))+105)) = b(e)
	return l0
}
func Fn25546(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, r, s, t, w, f, x, y, k, l, z, g, A, C, D, E i
	var h, c, F, G, H, J, d, K, L, N, O, P, Q, n, o, j i
	var q, R, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 1 {
		h = e
		goto c
	}
	f = e
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	k = 2
	l = *I(p.Add(a, v(u(f))+36))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<(uint(k)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z+l&255<<(uint(k)%32))), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 1 {
		f = g
		goto d
	}
	h = g
c:
	c = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if u(H+-2) < 3 {
		b = c
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	if K != 0 {
		b = c
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 596, 1))))
	if L&1 != 0 {
		b = c
		goto a
	}
	N = *I(p.Add(a, v(u(d))+572))
	if N != 0 {
		b = c
		goto a
	}
	O = i(*B(p.Add(a, v(u(d))+552)))
	if O&1 != 0 {
		b = c
		goto a
	}
	P = *I(p.Add(a, v(u(d))+128))
	if P == 0 {
		b = c
		goto a
	}
	Q = *I(p.Add(a, v(u(d))+352))
	if Q != 0 {
		b = c
		goto a
	}
	n = d + 64
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	q = base.B2i32(j == 0)
	if j == 0 {
		b = q
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	if R == 0 {
		n = o
		goto e
	}
	b = q
a:
	return b
b:
	return 0
}
func Fn25658(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, y, b, z, A, f, k, l, B, C, D, n, E, F i
	var g, G, H, o, K i
	var q, L, r, c, d, h, N, s, t j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if w == 0 {
		goto b
	}
	e = 0
c:
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+e<<2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if z != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = 0
a:
	o = e + 1
	K = *I(p.Add(a, v(u(l0))+68))
	if u(o) < u(K) {
		e = o
		goto c
	}
b:
	return
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	f = A
	q = 0
	k = 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 188, 4)))
	L = m.T0[C].(func(*base.Module, i) j)(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto f
	}
	r = L | q
	n = k + 1
	E = *I(p.Add(a, v(u(b))+44))
	if u(n) < u(E) {
		f = f + 4
		q = r
		k = n
		goto e
	}
	c = r & 2305843009213693951
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = c
	if c == 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+20))
	g = F
	d = c
	h = c
g:
	if d&1 == 0 {
		t = h
		goto h
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 80, 8)))
	s = N | h
	*J(p.Add(a, v(u(b))+80)) = s
	t = s
h:
	if base.B2i32(v(d) < 2) == 0 {
		g = g + 4
		d = j(v(d) >> 1)
		h = t
		goto g
	}
	goto a
f:
	return
}
func Fn25761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, B, d, b, C, f, g, D, s, E, t, e, h, j, k i
	var l, n, F, G, w, x, y, z, o, q, r, H, J i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, u(l0)))
	b = A - c + (B-d)<<3
	if b < 1 {
		goto b
	}
	if c != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = b
	h = C
	j = d
d:
	if 32 <= e {
		goto e
	}
	o = h
	q = j
	r = e
f:
	*I(p.Add(a, u(l0))) = q
	*I(p.Add(a, u(l2))) = o
	if r < 1 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if (H^J)<<(uint(32-r)%32) != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
c:
	f = 32 - c
	if b < f {
		goto g
	}
	g = f
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if i(base.Ui32(i(-1))>>(uint(f-g)%32))&(i(-1)<<(uint(c)%32))&(D^E) != 0 {
		goto a
	}
	t = 4
	e = b - g
	h = s + t
	j = d + t
	goto d
g:
	g = b
	goto h
e:
	k = e
	l = h
	n = j
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if F != G {
		goto a
	}
	w = 4
	x = l + w
	y = n + w
	z = k + -32
	if 63 < k {
		k = z
		l = x
		n = y
		goto i
	}
	o = x
	q = y
	r = z
	goto f
}
func Fn25865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, h, A, k, c, l, d, e, f, n, B, o, g, q, r i
	var s, t, w i
	var x, C, D, E, F, y j
	z = m.G0
	b = z - 32
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = x
	*J(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, u(l0))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = h
	A = *I(p.Add(a, v(u(l0))+20))
	k = h
	c = base.I32_wrap_i64(x)
	l = A
	d = -64
a:
	if c == l2 {
		w = d
		goto b
	}
	e = 0
	f = l0 + 16
c:
	n = 8
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+n+e)), 0, 8))) = C
	o = e + n
	if o != 24 {
		e = o
		f = f + 4
		goto c
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	F = *J(p.Add(a, v(u(b))+16))
	g = 8
	q = k + g
	*I(p.Add(a, v(u(l0))+24)) = q
	r = l + g
	*I(p.Add(a, v(u(l0))+20)) = r
	s = c + g
	*I(p.Add(a, v(u(l0))+16)) = s
	y = D & (E | F)
	*J(p.Add(a, v(u(l0))+8)) = y
	t = d + 64
	if y == 0 {
		k = q
		c = s
		l = r
		d = t
		goto a
	}
	w = t
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = w
	return l0
}
func Fn25900(m *base.Module, l0 int32) {
	a := m.M
	var n, b, e, o, c, f, d, q, r, s, t, w, x, y, z, g i
	var A, B, C, D, h, E, F, G, H, K, L, N, k, O, P, l i
	var Q i
	var R, S, T, U j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 100 {
		goto c
	}
	b = l0
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if e == 0 {
		goto e
	}
	o = *I(p.Add(a, v(u(b))+60))
	c = o
	f = e << 2
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		goto b
	}
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 19 {
		goto b
	}
	g = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 188, 4)))
	R = m.T0[B].(func(*base.Module, i) j)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+32))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	if R&S == 0 {
		goto b
	}
	h = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 188, 4)))
	T = m.T0[F].(func(*base.Module, i) j)(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+36))
	U = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8)))
	if T&U == 0 {
		goto b
	}
	K = *I(p.Add(a, u(c)))
	L = Fn25932(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = L
b:
	k = f + -4
	if k != 0 {
		c = c + 4
		f = k
		goto f
	}
e:
	O = *I(p.Add(a, v(u(b))+32))
	Fn25900(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(b))+36))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if Q != 100 {
		b = l
		goto d
	}
c:
	return
a:
	return
}
func Fn26014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, n, o, E, j, q, g, k, F, G, r, s, H, c, b, d i
	var t, h, J, K, L, N, O, P, w, Q, x, e, f, y, R, z i
	var l, A, C i
	_ = O
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	n = D + 1
	*I(p.Add(a, u(l2))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if o == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	j = n
	q = o
	g = E
	k = 0
d:
	F = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+k<<2)), 0, 4)))
	r = g + G*48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if s == 0 {
		z = j
		l = q
		A = g
		goto e
	}
	H = *I(p.Add(a, v(u(r))+8))
	c = j
	b = H + 4
	d = g
	t = s << 3
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+-4)), 0, 4)))
	if h < 0 {
		goto g
	}
	if h == l3 {
		goto a
	}
	J = *I(p.Add(a, v(u(l0))+56))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J+h*20)), 16, 1))))
	if K&1 != 0 {
		goto a
	}
	e = c
	f = d
b:
	y = t + -8
	if y != 0 {
		c = e
		b = b + 8
		d = f
		t = y
		goto f
	}
	R = *I(p.Add(a, v(u(l1))+8))
	z = e
	l = R
	A = f
e:
	C = k + 1
	if u(C) < u(l) {
		j = z
		q = l
		g = A
		k = C
		goto d
	}
c:
	return
a:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+L*48)), 44, 4)))
	if N == c {
		e = c
		f = d
		goto b
	}
	O = Fn24399(m, l1, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+72))
	Q = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+Q*48)), 44, 4))) = x
	e = x
	f = w
	goto b
g:
	if h != l3 {
		e = c
		f = d
		goto b
	}
	goto a
h:
	return
}
func Fn26226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, c, h, k, l, n, o, q, r, s, t, w, x, e, y i
	var z, f, A i
	var C j
	d = 0
	g = m.G0
	c = g - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = 9359917
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = Fn9478(m, l1)
	a = m.M
	Fn26873(m, l, c+12, l1, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, v(u(c))+16))
	s = Fn52246(m, l0, q, r, 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(c))+28)))
	if z != 1 {
		goto b
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
b:
	m.G0 = c + 32
	return base.B2i32(s != 0)
a:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(c))+24)) = e
	*B(p.Add(a, v(u(c))+28)) = b(e)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
c:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
}
func Fn26414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, f, g, q, r, s, t, h, w, x, y, z, k, A i
	var B, C, c i
	var D, d, l, e j
	n = m.G0
	b = n - 112
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o&256 != 0 {
		goto d
	}
	f = 32
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 80
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = m.T0[t].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+100)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	x = *I(p.Add(a, v(u(b))+100))
	D = Fn27602(m, g, h, x, 0, b+12, b+108, b+107)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if z == 0 {
		e = D
		goto b
	}
g:
	c = 1
c:
	m.G0 = b + 112
	return c
d:
	f = 36
	goto e
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = e
	c = 0
	goto c
f:
	k = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l3, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		c = k
		goto c
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
	if 31 < v(l) {
		e = d
		goto b
	}
	if j(v(d)>>(uint(l)%64)) != 0 {
		c = k
		goto c
	}
	e = d
	goto b
a:
	return 0
}
func Fn26492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, A, g, X, h, Y, n, C, o, D, j, E, Z, aa, q, r i
	var s, F, G, J, K, L, t, N, O, f, d, ab, b, ac, c, P i
	var Q, R, w, ad, ae, S, T, af, x, y, k, ag, z, l, ah, ai i
	var aj, ak, e, al, U, am, V, an, ao i
	_, _, _ = X, ai, al
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	A = l2 + 8
	g = *I(p.Add(a, v(u(l2))+4))
	X = base.B2i32(g < 0)
	if g < 0 {
		goto f
	}
	h = A
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if g < 0 {
		goto h
	}
	n = g
i:
	C = n << 2
	if n == 0 {
		f = h
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 4)))
	D = C
	j = h
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 22, 2))))
	if o != Z {
		goto k
	}
	aa = *I(p.Add(a, v(u(l1))+12))
	q = 0
	if o == q {
		t = q
		goto c
	}
	r = aa
	s = E + 27
	F = o
l:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if G != J {
		goto m
	}
	K = 1
	L = F + -1
	if L != 0 {
		r = r + K
		s = s + K
		F = L
		goto l
	}
	t = q
c:
	if t == 0 {
		f = j
		goto b
	}
k:
	N = j + 4
	O = D + -4
	if O != 0 {
		D = O
		j = N
		goto j
	}
	f = N
b:
	if f == h+C {
		goto d
	}
	d = l0 + 860
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	ac = m.G0
	c = ac - 16
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	Q = P + -1
	*I(p.Add(a, v(u(d))+32)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = *I(p.Add(a, v(u(b))+4))
	if w == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = R
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = w
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if ad != b {
		goto o
	}
	ae = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = ae
o:
	S = *I(p.Add(a, v(u(d))+24))
	if u(Q) < u(S+-1) {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if P != S {
		goto p
	}
	Fn15029(m, T)
	a = m.M
a:
	m.G0 = c + 16
	Fn15012(m, d, 2, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto q
	}
	ak = *I(p.Add(a, v(u(l2))+8))
	e = *I(p.Add(a, v(u(l2))+4))
	al = base.B2i32(e < 0)
	if e < 0 {
		goto r
	}
	U = A
s:
	am = *I(p.Add(a, v(u(l2))+12))
	if e < 0 {
		goto t
	}
	V = e
u:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(U+V<<2+-4)), 0, 4)))
	*I(p.Add(a, u(f))) = an
	if e < 0 {
		goto v
	}
	*I(p.Add(a, v(u(l2))+4)) = e + -1
	return
f:
	h = W
	goto g
h:
	n = Y
	goto i
m:
	t = G - J
	goto c
d:
	return
p:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = af
	Fn15030(m, c+8, T, c+4)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if x == y {
		l = x
		goto e
	}
	k = x
w:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if ag == b {
		l = k
		goto e
	}
	z = *I(p.Add(a, u(k)))
	if z != y {
		k = z
		goto w
	}
	l = z
e:
	if l == y {
		goto a
	}
	ah = *I(p.Add(a, v(u(d))+36))
	ai = Fn15031(m, ah, l)
	a = m.M
	goto a
q:
	return
r:
	U = ak
	goto s
t:
	V = am
	goto u
v:
	ao = *I(p.Add(a, v(u(l2))+12))
	*I(p.Add(a, v(u(l2))+12)) = ao + -1
	goto d
}
func Fn26682(m *base.Module, l0 int32) {
	a := m.M
	var s, b, g, h, t, n, w, x, y, o, k, e, f, q, l, z i
	var A, r, C, D, E, F, c, d, G i
	var H j
	s = m.G0
	b = s - 32
	m.G0 = b
	g = 99
	h = 149796
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if t != 0 {
		c = g
		d = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 932, 4)))
	if n == 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 1))))
	if w != 0 {
		c = g
		d = h
		goto a
	}
b:
	x = *I(p.Add(a, v(u(l0))+228))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6340, 4)))
	if y != 0 {
		c = g
		d = h
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		goto c
	}
	k = o
d:
	e = 64
	f = 152777
	q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 100, 4)))
	if q == 0 {
		c = e
		d = f
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l == 0 {
		c = e
		d = f
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 584, 1))))
	if z != 0 {
		c = e
		d = f
		goto a
	}
	A = *I(p.Add(a, v(u(l))+156))
	if A == 0 {
		c = e
		d = f
		goto a
	}
	r = *I(p.Add(a, v(u(k))+4))
	if r != 0 {
		k = r
		goto d
	}
c:
	C = *I(p.Add(a, v(u(l0))+48))
	if C != 0 {
		goto e
	}
	c = 64
	d = 152777
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = d
	H = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = H
	Fn26681(m, l0, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	m.G0 = b + 32
	return
e:
	Fn26680(m, b+24, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		F = *I(p.Add(a, v(u(b))+24))
		c = E
		d = F
		goto a
	}
f:
	return
}
func Fn27430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, F, e, q, G, K, L, r, f, s, k, t, N, w, O, P i
	var Q, x, R, S, d, T, y, U, c, g, V, W, X, Y, Z, aa i
	var z, l, A, ab, C, D, ac, E, ad, n i
	var ae j
	_ = P
	o = 0
	F = m.G0
	e = F - 16
	m.G0 = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if q == G {
		n = o
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	L = *I(p.Add(a, u(l2)))
	r = K
	f = q
	s = L
c:
	k = 2
	t = i(u(f)>>8) << (uint(k) % 32)
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<(uint(k)%32)+t)), 0, 4)))
	w = f & 255 << (uint(k) % 32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = O
	P = Fn12335(m, l0+40, e+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(e))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 556, 4)))
	d = m.T0[S].(func(*base.Module, i) i)(m, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = Fn9798(m, 212)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	c = Fn13130(m, y, l1, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = -1
	*J(p.Add(a, v(u(c))+164)) = 0
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 8)))
	*J(p.Add(a, v(u(c))+156)) = ae
	*I(p.Add(a, u(c))) = 9921212
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = g
	V = *I(p.Add(a, v(u(d))+152))
	*I(p.Add(a, v(u(c))+152)) = V
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = g
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	*I(p.Add(a, v(u(c))+188)) = W
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 192, 2))))
	*H(p.Add(a, v(u(c))+192)) = h(X)
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 208, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 209, 1))) = b(g)
	*B(p.Add(a, v(u(c))+208)) = b(aa)
	*I(p.Add(a, v(u(c))+48)) = 2
	z = *I(p.Add(a, v(u(d))+180))
	if z != 0 {
		goto e
	}
	l = d
f:
	if l != 0 {
		goto g
	}
	A = d
h:
	*I(p.Add(a, v(u(c))+180)) = A
	ab = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(c))+116)) = ab
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, v(u(l2))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<2+t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+w)), 0, 4))) = c
	E = f + 1
	ad = *I(p.Add(a, v(u(l2))+8))
	if E != ad {
		r = D
		f = E
		s = C
		goto c
	}
	n = o
b:
	m.G0 = e + 16
	return n
d:
	n = 1
	goto b
a:
	return 0
e:
	l = z
	goto f
g:
	A = l
	goto h
}
func Fn28111(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, C, b, h, D, E, F, G, H, e, j, J, K, l, L, N i
	var c, n, d, o, O, P, Q, R, q, S, r, s, t, w, x, f i
	var y, z, g i
	A = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	h = 1
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = Fn28781(m, D, E, F, b+12, b+11)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = h
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j == 0 {
		g = h
		goto b
	}
	J = *I(p.Add(a, v(u(l0))+4))
	K = 0
	l = *I(p.Add(a, k[10]))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	c = l
	n = K
	d = e
	o = j
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+o&255)), 1, 1))))
	if N == 0 {
		t = c
		w = d
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	q = m.T0[R].(func(*base.Module, i, i, i) i)(m, c, d, e+J)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = d + q
	s = *I(p.Add(a, k[10]))
	if q != 0 {
		x = s
		f = r
		goto e
	}
	t = s
	w = r
d:
	x = t
	f = w + 1
e:
	y = n + 1
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if z != 0 {
		c = x
		n = y
		d = f
		o = z
		goto c
	}
	g = i(u(P&8)>>3) | base.B2i32(64 < u(y))
b:
	m.G0 = b + 16
	return g
a:
	return 0
}
func Fn28642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, y, O, P, Q, q, r, z, A, C, d, c, R, T, s, V i
	var l, W, X, Y, t, D, E, Z, e, aa, w, ab, n, ac, ad, ae i
	var x, F, G, K, L, o i
	var af, f, ag, ah, g, ai, aj, k, ak, al j
	_, _ = V, ab
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 698, 1))))
	if N&16 == 0 {
		o = l1
	} else {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
		if y != 0 {
			af = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4))))
			f = af
		} else {
			f = 0
		}
		if 250 < v(f) {
			if 65535 < v(f) {
				if 16777215 < v(f) {
					*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 8))) = f
					Q = 254
					*B(p.Add(a, u(l1))) = b(Q)
					q = 9
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(f)
					P = 253
					*B(p.Add(a, u(l1))) = b(P)
					ag = j(v(f) >> 16)
					*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))) = b(ag)
					ah = j(v(f) >> 8)
					*B(p.Add(a, v(u(l1))+2)) = b(ah)
					q = 4
				}
			} else {
				*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 2))) = h(f)
				O = 252
				*B(p.Add(a, u(l1))) = b(O)
				q = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
			q = 1
		}
		r = l1 + q
		z = *I(p.Add(a, v(u(l0))+844))
		if z == 0 {
			o = r
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
			if A == 0 {
				o = r
			} else {
				C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
				if C == 0 {
					o = r
				} else {
					d = C
					c = r
					for {
						R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
						T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
						s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
						V = base.B2i32(s < 0)
						if s < 0 {
							l = T
						} else {
							l = s
						}
						g = base.I64_extend_i32_u(l)
						if 250 < v(g) {
							if 65535 < v(g) {
								if 16777215 < v(g) {
									*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = g
									Y = 254
									*B(p.Add(a, u(c))) = b(Y)
									t = 9
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(g)
									X = 253
									*B(p.Add(a, u(c))) = b(X)
									ai = j(v(g) >> 16)
									*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(ai)
									aj = j(v(g) >> 8)
									*B(p.Add(a, v(u(c))+2)) = b(aj)
									t = 4
								}
							} else {
								*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(g)
								W = 252
								*B(p.Add(a, u(c))) = b(W)
								t = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(g)
							t = 1
						}
						D = c + t
						if l == 0 {
						} else {
							if s < 0 {
								E = R
							} else {
								E = d + 8
							}
							base.MemoryCopy(m, D, E, l)
						}
						Z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
						e = D + l
						aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
						w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
						ab = base.B2i32(w < 0)
						if w < 0 {
							n = aa
						} else {
							n = w
						}
						k = base.I64_extend_i32_u(n)
						if 250 < v(k) {
							if 65535 < v(k) {
								if 16777215 < v(k) {
									*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = k
									ae = 254
									*B(p.Add(a, u(e))) = b(ae)
									x = 9
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(k)
									ad = 253
									*B(p.Add(a, u(e))) = b(ad)
									ak = j(v(k) >> 16)
									*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(ak)
									al = j(v(k) >> 8)
									*B(p.Add(a, v(u(e))+2)) = b(al)
									x = 4
								}
							} else {
								*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(k)
								ac = 252
								*B(p.Add(a, u(e))) = b(ac)
								x = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
							x = 1
						}
						F = e + x
						if n == 0 {
						} else {
							if w < 0 {
								G = Z
							} else {
								G = d + 20
							}
							base.MemoryCopy(m, F, G, n)
						}
						K = F + n
						L = *I(p.Add(a, u(d)))
						if L != 0 {
							d = L
							c = K
							continue
						}
						break
						break
					}
					o = K
				}
			}
		}
	}
	return o
}
func Fn28662(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, l, n, d, e, f, g, o, q, r, s, t, w, x, y i
	var z, A, C, j i
	_, _ = q, y
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if c < 0 {
		goto a
	}
	b = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if d == 0 {
		goto a
	}
	if d == 254 {
		goto a
	}
c:
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4))) = c
	e = c + -2000
	f = 14841824
	if u(e) < 76 {
		goto e
	}
	g = f
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = Fn9465(m, b+85, o)
	a = m.M
	r = 0
	s = i(*H(p.Add(a, base.MemoryEA(m, 0, 1081176, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(s)
	t = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 597, 4))) = t
	return r
b:
	return j
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 16011
	j = 1
	goto b
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if w != 0 {
		j = 0
		goto b
	}
	*I(p.Add(a, v(u(b))+80)) = 2000
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14841824, 4)))
	y = Fn9465(m, b+85, x)
	a = m.M
	z = 0
	A = i(*H(p.Add(a, k[12])))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+601)), 0, 2))) = h(A)
	C = *I(p.Add(a, k[11]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 597, 4))) = C
	return z
e:
	g = e<<2 + f
	goto f
}
func Fn28714(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, g, t, h, w, x, j, y, l, c, z, d, A, n, C i
	var o, D, E, e, q, F, G, H, J, K, L, r, N, O, P, f i
	_, _, _, _, _ = x, y, E, G, H
	s = m.G0
	b = s - 16
	m.G0 = b
	g = 18366804
	t = i(*B(p.Add(a, base.MemoryEA(m, 18366804, 0, 1))))
	if t&15 != 0 {
		goto d
	}
	h = 0
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if w == h {
		goto e
	}
d:
	x = Fn9547(m, g, 0)
	a = m.M
e:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18366832, 4)))
	y = Fn9550(m, 18366804)
	a = m.M
	if j != 0 {
		f = j
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if l == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if c == 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if z == 0 {
		goto b
	}
	d = Fn9385(m, c, 532646)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	r = 64
g:
	N = *I(p.Add(a, v(u(l0))+844))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = O
	Fn52183(m, 2, r, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	f = 0
c:
	m.G0 = b + 16
	return f
f:
	n = 18366804
	C = i(*B(p.Add(a, k[13])))
	if C&15 != 0 {
		goto h
	}
	o = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if D == o {
		goto i
	}
h:
	E = Fn9547(m, n, 0)
	a = m.M
i:
	e = 0
	q = Fn4229(m, d, e, e, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, k[14])) = q
	G = Fn9550(m, 18366804)
	a = m.M
	H = Fn9373(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, k[14]))
	if K != 0 {
		f = q
		goto c
	}
	Fn2549(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = 65
		goto g
	}
a:
	return 0
}
func Fn28793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, l, x, y, n, z, A, o, q, C, r, g, c, D, E, s i
	var t, w, d i
	var k, e j
	_ = C
	f = 0
	l = 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	n = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	switch n {
	case 0:
		g = l
		c = n
		goto a
	default:
		d = f
	case 2:
		goto d
	case 3:
		goto e
	case 8:
		goto f
	}
b:
	return d
a:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(D+l2)), 0, 1))) = b(g)
	E = *I(p.Add(a, u(l1)))
	s = E + l2
	if l3 == 0 {
		goto g
	}
	t = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 4))) = c
	return t
e:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	C = base.B2i32(v(e) < 65536)
	if v(e) < 65536 {
		goto h
	}
	if l3&base.B2i32(v(e) < 4294967296) == 0 {
		d = f
		goto b
	}
h:
	if v(e) < 65536 {
		goto i
	}
	r = 8
j:
	g = r
	c = base.I32_wrap_i64(e)
	goto a
d:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if 65536 <= v(k+32768) {
		goto k
	}
	q = 5
l:
	g = q
	c = base.I32_wrap_i64(k)
	goto a
f:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if A != 0 {
		goto m
	}
	o = 2
n:
	g = l
	c = o
	goto a
c:
	return 0
m:
	o = 1
	goto n
k:
	if l3 == 0 {
		d = f
		goto b
	}
	if 4294967295 < v(k+2147483648) {
		d = f
		goto b
	}
	q = 7
	goto l
i:
	r = 6
	goto j
g:
	w = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(s+w)), 0, 2))) = h(c)
	d = w
	goto b
}
func Fn28852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, h, f, x, y, g, b, c, k, d, z, A, l, e, n i
	var o, q, r, B, s, C i
	var D, E, F, G j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	if -1 < w {
		goto b
	}
	h = t
c:
	if u(l1) <= u(h) {
		goto a
	}
	f = Fn52206(m, l1<<5, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if f != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	h = 16
	goto c
e:
	y = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto f
	}
	b = g
g:
	if b == 0 {
		s = g
		goto h
	}
	c = 0
	k = b
i:
	d = f + c
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+4))
	if A < 0 {
		goto j
	}
	l = l0 + 8
k:
	e = l + c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = D
	n = 24
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8))) = E
	o = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(e+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 8))) = F
	q = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8))) = G
	r = k + -1
	if r != 0 {
		c = c + 32
		k = r
		goto i
	}
	B = *I(p.Add(a, v(u(l0))+4))
	s = B
h:
	if -1 < s {
		goto l
	}
	C = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, C)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = y
	goto g
j:
	l = z
	goto k
}
func Fn29180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, d, n, e, o, q, r, s, g, t, w, x, y, h, z i
	var c, A, C, D, E, F, G, H, K, f, L, N, O, P, j i
	k = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = l1
	l = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 772, 4)))
	if n != 4 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 780, 4)))
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4))) = e
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4404, 1))) = b(q)
	r = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(r+380)), 0, 4))) = e + 12
	s = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4))) = s
	*I(p.Add(a, v(u(l1))+772)) = 5
	g = 0
	t = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(t+496)), 0, 4))) = g
	j = g
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))) = b(j)
	return l0
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+432)), 0, 4)))
	if x == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 9068, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 780, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 9068, 4)))
	if y != z {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	if d == h {
		goto a
	}
	c = Fn29181(m, 18367312, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	if c == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 772, 4)))
	if C == 2 {
		goto e
	}
a:
	N = *I(p.Add(a, u(l0)))
	O = Fn29183(m, N)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		j = O
		goto c
	}
d:
	return 0
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6204, 4)))
	F = Fn9565(m)
	a = m.M
	G = Fn9535(m, E, F)
	a = m.M
	if G == 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(c))+780))
	Fn24125(m, H)
	a = m.M
	K = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+544)), 0, 4)))
	if f == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 3752, 8))) = 0
	*I(p.Add(a, v(u(f))+520)) = 0
f:
	*I(p.Add(a, v(u(c))+772)) = 3
	L = *I(p.Add(a, v(u(c))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 3380, 4))) = 0
	goto a
}
func Fn30557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn33889(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn33888(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn34400(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn33717(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn33717(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn34585(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn34585(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn34586(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn33717(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn33717(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn33119(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn33119(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn33120(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn33717(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn33717(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn33888(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn33889(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn33890(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn33717(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn33717(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn31939(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn31938(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn32412(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn31805(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31805(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn32601(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn32601(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn32602(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn31805(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31805(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn31087(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn31087(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn31088(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn31805(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31805(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var g, a, c, h, k, d, l, n, o, q, e, r, f, s i
	var t, w, x j
	g = m.G0
	a = g - 64
	m.G0 = a
	c = a + 48
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4))) = -1
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 8))) = 0
	*J(p.Add(b, v(u(a))+40)) = -4294967296
	*I(p.Add(b, v(u(a))+52)) = a + 56
	h = *I(p.Add(b, u(c)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 4))) = h
	t = *J(p.Add(b, v(u(a))+40))
	*J(p.Add(b, v(u(a))+16)) = t
	Fn31938(m, l0, l1, a+16, a+52, l4)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = a + 36
	*I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4))) = -1
	*J(p.Add(b, v(u(a))+28)) = -4294967295
	l = *I(p.Add(b, u(d)))
	*I(p.Add(b, base.MemoryEA(m, v(u(a+8)), 0, 4))) = l
	w = *J(p.Add(b, v(u(a))+28))
	*J(p.Add(b, u(a))) = w
	Fn31939(m, l1, l0, a, a+52, l4)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn31940(m, l0, l1, l2, a+52, l3, l4)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		f = a + 52
		s = *I(p.Add(b, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn31805(m, f, s)
		b = m.M
		m.G0 = a + 64
		return
	}
a:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	e = a + 52
	r = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn31805(m, e, r)
	b = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return
}
func Fn30718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, k, a, l, d, f, n, o, q, r, g, s, t, w, x, y i
	var z, A i
	var h, C j
	_, _ = s, z
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = 10842864
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = e
	*J(p.Add(c, v(u(a))+32)) = 0
	l = *I(p.Add(c, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l
	h = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+20)), 0, 8))) = h
	*J(p.Add(c, v(u(a))+12)) = h
	*I(p.Add(c, v(u(a))+8)) = e
	*B(p.Add(c, v(u(a))+7)) = b(e)
	*I(p.Add(c, u(a))) = e
	d = l2
	f = l4
c:
	if d != l3 {
		goto d
	}
	n = *I(p.Add(c, u(a)))
	if n != 0 {
		g = f
		goto e
	}
	o = i(*B(p.Add(c, v(u(a))+7)))
	q = Fn30748(m, o, l0, a+8, a+28, f, l5)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
e:
	s = Fn30458(m, a+28)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 48
	return g
b:
	d = d + 160
	f = w
	goto c
a:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn30458(m, a+28)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
f:
	return 0
d:
	w = Fn30749(m, d, d+32, a+7, a, l0, a+28, a+8, f, l5)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn30898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var y, c, h, k, z, A, C, l, D, E, F, G, d, n, o, e i
	var H, K, L, N, q, O, P, r, Q, R, S, T, f, s, t, g i
	var U, V, W, X, w, Y, Z, x i
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap j
	var aq, ar j
	y = m.G0
	c = y - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	h = 16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = aa
	*I(p.Add(a, u(c))) = 10841320
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ab
	k = 24
	base.MemoryCopy(m, c+k, l2+k, i(144))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 240, 4)))
	A = *I(p.Add(a, v(u(l4))+236))
	if A != 1 {
		goto a
	}
	C = Fn30960(m, l0)
	a = m.M
	if C == 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	F = Fn30920(m, l5)
	a = m.M
	G = Fn29558(m, D, E, F)
	a = m.M
	d = l4 + 32
	switch G + 1 {
	case 0:
		goto h
	case 1:
		o = 0
		goto i
	case 2:
		n = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+24)) = 5
	*I(p.Add(a, v(u(c))+104)) = 3
	x = 80
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l4+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	*J(p.Add(a, v(u(c))+128)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aj
	o = 1
i:
	if o == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+40))
	if u(e+-1) < 2 {
		goto k
	}
	H = *I(p.Add(a, v(u(c))+104))
	if 1 < u(H+-1) {
		goto l
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = K
l:
	L = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+100)) = b(L)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+40)) = 4
m:
	N = *I(p.Add(a, v(u(c))+104))
	switch N + -2 {
	case 0:
		goto n
	case 1:
		q = 4
		goto c
	default:
	}
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn30884(m, O, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
a:
	if z != 1 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	S = Fn30921(m, l5)
	a = m.M
	T = Fn29558(m, Q, R, S)
	a = m.M
	f = l4 + 32
	switch T + 1 {
	case 0:
		goto p
	case 1:
		t = 0
		goto q
	case 2:
		s = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+24)) = 5
	*I(p.Add(a, v(u(c))+40)) = 3
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, v(u(c))+128)) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ar
	t = 1
q:
	if t == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+40))
	if u(g+-1) < 2 {
		goto s
	}
	U = *I(p.Add(a, v(u(c))+104))
	if 1 < u(U+-1) {
		goto t
	}
s:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = V
t:
	W = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+100)) = b(W)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+40)) = 4
u:
	X = *I(p.Add(a, v(u(c))+104))
	switch X + -2 {
	case 0:
		goto v
	case 1:
		w = 4
		goto g
	default:
	}
w:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn30884(m, Y, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+40)) = n
	goto j
h:
	n = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+104)) = q
	goto o
n:
	q = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+104)) = s
	goto r
p:
	s = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+104)) = w
	goto w
v:
	w = 1
	goto g
}
func Fn31020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, k, a, l, d, f, n, o, q, r, g, s, t, w, x, y i
	var z, A i
	var h, C j
	_, _ = s, z
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = 10842864
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = e
	*J(p.Add(c, v(u(a))+32)) = 0
	l = *I(p.Add(c, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l
	h = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+20)), 0, 8))) = h
	*J(p.Add(c, v(u(a))+12)) = h
	*I(p.Add(c, v(u(a))+8)) = e
	*B(p.Add(c, v(u(a))+7)) = b(e)
	*I(p.Add(c, u(a))) = e
	d = l2
	f = l4
c:
	if d != l3 {
		goto d
	}
	n = *I(p.Add(c, u(a)))
	if n != 0 {
		g = f
		goto e
	}
	o = i(*B(p.Add(c, v(u(a))+7)))
	q = Fn31041(m, o, l0, a+8, a+28, f, l5)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
e:
	s = Fn30458(m, a+28)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 48
	return g
b:
	d = d + 160
	f = w
	goto c
a:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn30458(m, a+28)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
f:
	return 0
d:
	w = Fn31042(m, d, d+32, a+7, a, l0, a+28, a+8, f, l5)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn31661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, o, q, r, d, s, t, e, w, x, y, z, f, g, A i
	var B, C, D, E, F, G, H, b, J, K, L, N, k, O, P, Q i
	var R, c, S, T, U, V, l, h i
	j = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == o {
		h = j
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	d = r
e:
	if d != q {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	e = t
g:
	if e != s {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	f = z
i:
	if f == y {
		h = j
		goto a
	}
	g = x
j:
	if g == w {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if A != B {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C != D {
		goto b
	}
	h = 0
a:
	return h
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	c = R
l:
	if c != Q {
		goto m
	}
	l = -1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = l
	d = d + 16
	goto e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, u(l1)))
	b = H
o:
	if b != G {
		goto p
	}
	k = -1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = k
	e = e + 16
	goto g
k:
	f = f + 16
	goto i
b:
	g = g + 16
	goto j
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if J != F {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if K != E {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if L == 1 {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		k = N
		goto q
	}
c:
	b = b + 80
	goto o
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if S != P {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if T != O {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	if U == 1 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
		l = V
		goto n
	}
d:
	c = c + 80
	goto l
}
func Fn32269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, y, e, c i
	var z, A, f, d i
	var B j
	_ = t
	g = m.G0
	a = g - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l2
	*I(p.Add(b, v(u(a))+40)) = l3
	*I(p.Add(b, v(u(a))+32)) = l1
	*I(p.Add(b, v(u(a))+36)) = a + 44
	*I(p.Add(b, v(u(a))+28)) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn32270(m, a+20, l)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn32271(m, q, r, a+20, l3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	t = Fn32272(m, l0, a+20, a+32, a+16, a+12, a+8, a+4)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		z = *I(p.Add(b, v(u(a))+44))
		A = m.G0
		f = 16
		d = A - f
		m.G0 = d
		*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 20
		Fn32281(m, d+12)
		b = m.M
		m.G0 = d + f
		m.G0 = a + 48
		return z
	}
a:
	x = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	e = 16
	c = y - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 20
	Fn32281(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return 0
}
func Fn32757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, k, a, l, d, f, n, o, q, r, g, s, t, w, x, y i
	var z, A i
	var h, C j
	_, _ = s, z
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = 10843052
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = e
	*J(p.Add(c, v(u(a))+32)) = 0
	l = *I(p.Add(c, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l
	h = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+20)), 0, 8))) = h
	*J(p.Add(c, v(u(a))+12)) = h
	*I(p.Add(c, v(u(a))+8)) = e
	*B(p.Add(c, v(u(a))+7)) = b(e)
	*I(p.Add(c, u(a))) = e
	d = l2
	f = l4
c:
	if d != l3 {
		goto d
	}
	n = *I(p.Add(c, u(a)))
	if n != 0 {
		g = f
		goto e
	}
	o = i(*B(p.Add(c, v(u(a))+7)))
	q = Fn32785(m, o, l0, a+8, a+28, f, l5)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
e:
	s = Fn30511(m, a+28)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 48
	return g
b:
	d = d + 160
	f = w
	goto c
a:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn30511(m, a+28)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
f:
	return 0
d:
	w = Fn32786(m, d, d+32, a+7, a, l0, a+28, a+8, f, l5)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn32947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, c, h, k, A, C, D, l, E, F, G, H, d, n, o, e i
	var K, L, N, O, q, P, Q, r, R, S, T, U, f, s, t, g i
	var V, W, X, Y, w, Z, aa, x, y i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	var ar, as j
	z = m.G0
	c = z - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	h = 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = ab
	*I(p.Add(a, u(c))) = 10841392
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = ac
	k = 24
	base.MemoryCopy(m, c+k, l2+k, i(144))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 264, 4)))
	C = *I(p.Add(a, v(u(l4))+260))
	if C != 1 {
		goto a
	}
	D = Fn32994(m, l0)
	a = m.M
	if D == 2 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	G = Fn32970(m, l5)
	a = m.M
	H = Fn30039(m, l5, E, F, G)
	a = m.M
	d = l4 + 56
	switch H + 1 {
	case 0:
		goto h
	case 1:
		o = 0
		goto i
	case 2:
		n = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, v(u(c))+24)) = 5
	*I(p.Add(a, v(u(c))+104)) = 3
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
	*J(p.Add(a, v(u(c))+8)) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
	*J(p.Add(a, v(u(c))+64)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+176)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 136, 8)))
	*J(p.Add(a, v(u(c))+128)) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+200)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+208)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = ak
	o = 1
i:
	if o == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+40))
	if u(e+-1) < 2 {
		goto k
	}
	K = *I(p.Add(a, v(u(c))+104))
	if 1 < u(K+-1) {
		goto l
	}
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = L
l:
	N = base.B2i32(e != 3)
	*B(p.Add(a, v(u(c))+100)) = b(N)
	if e != 3 {
		goto m
	}
	*I(p.Add(a, v(u(c))+40)) = 4
m:
	O = *I(p.Add(a, v(u(c))+104))
	switch O + -2 {
	case 0:
		goto n
	case 1:
		q = 4
		goto c
	default:
	}
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32933(m, P, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
a:
	if A != 1 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	T = Fn32971(m, l5)
	a = m.M
	U = Fn30039(m, l5, R, S, T)
	a = m.M
	f = l4 + 56
	switch U + 1 {
	case 0:
		goto p
	case 1:
		t = 0
		goto q
	case 2:
		s = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, v(u(c))+24)) = 5
	*I(p.Add(a, v(u(c))+40)) = 3
	x = 80
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*J(p.Add(a, v(u(c))+8)) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8)))
	*J(p.Add(a, v(u(c))+128)) = aq
	y = 144
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = as
	t = 1
q:
	if t == 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(c))+40))
	if u(g+-1) < 2 {
		goto s
	}
	V = *I(p.Add(a, v(u(c))+104))
	if 1 < u(V+-1) {
		goto t
	}
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = W
t:
	X = base.B2i32(g != 3)
	*B(p.Add(a, v(u(c))+100)) = b(X)
	if g != 3 {
		goto u
	}
	*I(p.Add(a, v(u(c))+40)) = 4
u:
	Y = *I(p.Add(a, v(u(c))+104))
	switch Y + -2 {
	case 0:
		goto v
	case 1:
		w = 4
		goto g
	default:
	}
w:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn32933(m, Z, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, v(u(c))+40)) = n
	goto j
h:
	n = 1
	goto b
c:
	*I(p.Add(a, v(u(c))+104)) = q
	goto o
n:
	q = 1
	goto c
d:
	return
f:
	*I(p.Add(a, v(u(c))+104)) = s
	goto r
p:
	s = 1
	goto f
g:
	*I(p.Add(a, v(u(c))+104)) = w
	goto w
v:
	w = 1
	goto g
}
func Fn33053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var e, k, a, l, d, f, n, o, q, r, g, s, t, w, x, y i
	var z, A i
	var h, C j
	_, _ = s, z
	e = 0
	k = m.G0
	a = k - 48
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = 10843052
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 40, 4))) = e
	*J(p.Add(c, v(u(a))+32)) = 0
	l = *I(p.Add(c, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = l
	h = -1
	*J(p.Add(c, base.MemoryEA(m, v(u(a+20)), 0, 8))) = h
	*J(p.Add(c, v(u(a))+12)) = h
	*I(p.Add(c, v(u(a))+8)) = e
	*B(p.Add(c, v(u(a))+7)) = b(e)
	*I(p.Add(c, u(a))) = e
	d = l2
	f = l4
c:
	if d != l3 {
		goto d
	}
	n = *I(p.Add(c, u(a)))
	if n != 0 {
		g = f
		goto e
	}
	o = i(*B(p.Add(c, v(u(a))+7)))
	q = Fn33074(m, o, l0, a+8, a+28, f, l5)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
e:
	s = Fn30511(m, a+28)
	c = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = a + 48
	return g
b:
	d = d + 160
	f = w
	goto c
a:
	y = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = Fn30511(m, a+28)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
f:
	return 0
d:
	w = Fn33075(m, d, d+32, a+7, a, l0, a+28, a+8, f, l5)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn33553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, w, x, y, z, l, e, n, A, B, C, E, F i
	var G, H, K, o, q, f, h, k, L, c, N, O, P, Q, g, R i
	var S, T, U, V, W, X, Y i
	var Z, aa j
	var ab, ac d
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = m.G0
	l = 32
	e = z - l
	m.G0 = e
	n = e + 16
	Fn29839(m, y, n)
	a = m.M
	Fn29839(m, l1, e)
	a = m.M
	A = Fn29840(m, n, e)
	a = m.M
	m.G0 = e + l
	if A != 0 {
		goto b
	}
d:
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 28, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(H) < 3 {
		goto b
	}
	o = 8
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aa
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = q + -72
	h = q + -48
	k = 0
	L = m.G0
	c = L - 16
	m.G0 = c
	N = Fn29296(m, l1, f)
	a = m.M
	if N != 0 {
		g = k
		goto c
	}
	O = Fn29296(m, l1, h)
	a = m.M
	if O != 0 {
		g = k
		goto c
	}
	P = Fn29296(m, f, h)
	a = m.M
	if P != 0 {
		g = k
		goto c
	}
	ab = Fn30095(m, f, l1, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ab
	ac = Fn30095(m, f, h, b)
	a = m.M
	*D(p.Add(a, u(c))) = ac
	Q = Fn30049(m, c+8, c)
	a = m.M
	g = Q
c:
	m.G0 = c + 16
	if g != 0 {
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 44, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn33556(m, l0+4, T+-2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn33596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, o, q, r, d, s, t, e, w, x, y, z, f, g, A i
	var B, C, D, E, F, G, H, b, J, K, L, N, k, O, P, Q i
	var R, c, S, T, U, V, l, h i
	j = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == o {
		h = j
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	d = r
e:
	if d != q {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	e = t
g:
	if e != s {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	f = z
i:
	if f == y {
		h = j
		goto a
	}
	g = x
j:
	if g == w {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if A != B {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C != D {
		goto b
	}
	h = 0
a:
	return h
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	c = R
l:
	if c != Q {
		goto m
	}
	l = -1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = l
	d = d + 16
	goto e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, u(l1)))
	b = H
o:
	if b != G {
		goto p
	}
	k = -1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = k
	e = e + 16
	goto g
k:
	f = f + 16
	goto i
b:
	g = g + 16
	goto j
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if J != F {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if K != E {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if L == 1 {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		k = N
		goto q
	}
c:
	b = b + 80
	goto o
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if S != P {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if T != O {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	if U == 1 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
		l = V
		goto n
	}
d:
	c = c + 80
	goto l
}
func Fn34229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, h, k, l, n, o, q, r, s, t, w, x, y, e, c i
	var z, A, f, d i
	var B j
	_ = t
	g = m.G0
	a = g - 48
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = l2
	*I(p.Add(b, v(u(a))+40)) = l3
	*I(p.Add(b, v(u(a))+32)) = l1
	*I(p.Add(b, v(u(a))+36)) = a + 44
	*I(p.Add(b, v(u(a))+28)) = 0
	*J(p.Add(b, v(u(a))+20)) = 0
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 44, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn34230(m, a+20, l)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn34231(m, q, r, a+20, l3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+16)) = l3
	*I(p.Add(b, v(u(a))+12)) = l3
	*I(p.Add(b, v(u(a))+8)) = l3
	*I(p.Add(b, v(u(a))+4)) = l3
	t = Fn34232(m, l0, a+20, a+32, a+16, a+12, a+8, a+4)
	b = m.M
	w = m.ExcPending
	if w == 0 {
		z = *I(p.Add(b, v(u(a))+44))
		A = m.G0
		f = 16
		d = A - f
		m.G0 = d
		*I(p.Add(b, base.MemoryEA(m, v(u(d)), 12, 4))) = a + 20
		Fn34241(m, d+12)
		b = m.M
		m.G0 = d + f
		m.G0 = a + 48
		return z
	}
a:
	x = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	y = m.G0
	e = 16
	c = y - e
	m.G0 = c
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a + 20
	Fn34241(m, c+12)
	b = m.M
	m.G0 = c + e
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return 0
}
func Fn34807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, e, o, q, r, s, t, w, x, b, y i
	var z, A, B, C, D, E, F, G, H, J, f, g i
	var K, L j
	_, _ = E, H
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) <= u(d) {
		goto d
	}
	Fn34808(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = d + 20
	*I(p.Add(a, v(u(l0))+8)) = f
	g = f
f:
	*I(p.Add(a, v(u(l0))+8)) = g
	m.G0 = c + 32
	return
d:
	e = l0 + 4
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(d-o, i(20))
	r = Fn34809(m, e, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(t-w, i(20))
	b = Fn34810(m, c+12, r, x, l0+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn34808(m, z, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 20
	Fn34811(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn34812(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = G
	goto f
e:
	n = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn34812(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn34817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, e, o, q, r, s, t, w, x, b, y i
	var z, A, B, C, D, E, F, G, H, J, f, g i
	var K, L j
	_, _ = E, H
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) <= u(d) {
		goto d
	}
	Fn34818(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = d + 20
	*I(p.Add(a, v(u(l0))+8)) = f
	g = f
f:
	*I(p.Add(a, v(u(l0))+8)) = g
	m.G0 = c + 32
	return
d:
	e = l0 + 4
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(d-o, i(20))
	r = Fn34819(m, e, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(t-w, i(20))
	b = Fn34820(m, c+12, r, x, l0+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn34818(m, z, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 20
	Fn34821(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn34822(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = G
	goto f
e:
	n = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn34822(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn34828(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, e, o, q, r, s, t, w, x, b, y i
	var z, A, B, C, D, E, F, G, H, J, f, g i
	var K, L j
	_, _ = E, H
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) <= u(d) {
		goto d
	}
	Fn34829(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = d + 44
	*I(p.Add(a, v(u(l0))+8)) = f
	g = f
f:
	*I(p.Add(a, v(u(l0))+8)) = g
	m.G0 = c + 32
	return
d:
	e = l0 + 4
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(d-o, i(44))
	r = Fn34830(m, e, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(t-w, i(44))
	b = Fn34831(m, c+12, r, x, l0+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn34829(m, z, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 44
	Fn34832(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn34833(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = G
	goto f
e:
	n = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn34833(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn34838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, d, k, l, n, e, o, q, r, s, t, w, x, b, y i
	var z, A, B, C, D, E, F, G, H, J, f, g i
	var K, L j
	_, _ = E, H
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(k) <= u(d) {
		goto d
	}
	Fn34839(m, d, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	f = d + 44
	*I(p.Add(a, v(u(l0))+8)) = f
	g = f
f:
	*I(p.Add(a, v(u(l0))+8)) = g
	m.G0 = c + 32
	return
d:
	e = l0 + 4
	o = *I(p.Add(a, v(u(l0))+4))
	q = base.I32_div_s(d-o, i(44))
	r = Fn34840(m, e, q+1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+4))
	x = base.I32_div_s(t-w, i(44))
	b = Fn34841(m, c+12, r, x, l0+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn34839(m, z, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = B + 44
	Fn34842(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+8))
	H = Fn34843(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = G
	goto f
e:
	n = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
a:
	return
c:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn34843(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
}
func Fn35164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, g, h d
	var j, k, l, n, o, q, r, s, t, w, x, y, z, A, B, C i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, U, V i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if base.F64_lt(b, e) == 0 {
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = b
b:
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	if base.F64_gt(b, f) == 0 {
		goto c
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8))) = b
c:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 8)))
	if base.F64_lt(c, g) == 0 {
		goto d
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8))) = c
d:
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 8)))
	if base.F64_gt(c, h) == 0 {
		goto e
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8))) = c
e:
	return
a:
	return
}
func Fn36097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, o, q, r, d, s, t, e, w, x, y, z, f, g, A i
	var B, C, D, E, F, G, H, b, J, K, L, N, k, O, P, Q i
	var R, c, S, T, U, V, l, h i
	j = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == o {
		h = j
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	d = r
e:
	if d != q {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	e = t
g:
	if e != s {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	f = z
i:
	if f == y {
		h = j
		goto a
	}
	g = x
j:
	if g == w {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if A != B {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C != D {
		goto b
	}
	h = 0
a:
	return h
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	c = R
l:
	if c != Q {
		goto m
	}
	l = -1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = l
	d = d + 16
	goto e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, u(l1)))
	b = H
o:
	if b != G {
		goto p
	}
	k = -1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = k
	e = e + 16
	goto g
k:
	f = f + 16
	goto i
b:
	g = g + 16
	goto j
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if J != F {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if K != E {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if L == 1 {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		k = N
		goto q
	}
c:
	b = b + 80
	goto o
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if S != P {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if T != O {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	if U == 1 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
		l = V
		goto n
	}
d:
	c = c + 80
	goto l
}
func Fn36413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, n, o, q, r, d, s, t, e, w, x, y, z, f, g, A i
	var B, C, D, E, F, G, H, b, J, K, L, N, k, O, P, Q i
	var R, c, S, T, U, V, l, h i
	j = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == o {
		h = j
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+4))
	d = r
e:
	if d != q {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+20))
	t = *I(p.Add(a, v(u(l0))+16))
	e = t
g:
	if e != s {
		goto h
	}
	w = *I(p.Add(a, v(u(l0))+20))
	x = *I(p.Add(a, v(u(l0))+16))
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	f = z
i:
	if f == y {
		h = j
		goto a
	}
	g = x
j:
	if g == w {
		goto k
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if A != B {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if C != D {
		goto b
	}
	h = 0
a:
	return h
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	P = *I(p.Add(a, u(d)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	c = R
l:
	if c != Q {
		goto m
	}
	l = -1
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4))) = l
	d = d + 16
	goto e
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	H = *I(p.Add(a, u(l1)))
	b = H
o:
	if b != G {
		goto p
	}
	k = -1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = k
	e = e + 16
	goto g
k:
	f = f + 16
	goto i
b:
	g = g + 16
	goto j
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	if J != F {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4)))
	if K != E {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
	if L == 1 {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
		k = N
		goto q
	}
c:
	b = b + 80
	goto o
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	if S != P {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	if T != O {
		goto d
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4)))
	if U == 1 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
		l = V
		goto n
	}
d:
	c = c + 80
	goto l
}
func Fn37151(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, Q, F, b, c, j, R, f, k, S, w, e, x, s, y, z i
	var A, T, U, G, l, V, H, n, J, W, g, X, Y, K, o, B i
	var L, Z, h, aa, ab, N, C, O, q, ac, E, ad, ae, P, r i
	var af, ag, ah, ai d
	t = 0
	Q = m.G0
	F = Q - 16
	m.G0 = F
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c != b {
		goto c
	}
	f = b
d:
	if b == f {
		r = t
		goto a
	}
	if f != b {
		goto e
	}
	w = b
f:
	if w == b {
		r = t
		goto a
	}
	x = w
	y = f
	A = c
	e = x
	s = y
	z = A
g:
	if e == b {
		goto h
	}
	T = Fn29558(m, e, s, z)
	a = m.M
	if T != 0 {
		G = 0
		goto i
	}
	U = Fn29555(m, e, s, z)
	a = m.M
	G = base.B2i32(U < 1)
i:
	if G == 0 {
		goto j
	}
	r = 1
a:
	m.G0 = F + 16
	return r
c:
	j = c + 24
k:
	if j == b {
		goto l
	}
	R = Fn29294(m, j, c)
	a = m.M
	if R != 0 {
		j = j + 24
		goto k
	}
l:
	f = j
	goto d
e:
	k = f + 24
m:
	if k == b {
		goto n
	}
	S = Fn29294(m, k, f)
	a = m.M
	if S != 0 {
		k = k + 24
		goto m
	}
n:
	w = k
	goto f
h:
	n = b + -24
	J = 0
	W = m.G0
	g = W - 16
	m.G0 = g
	af = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = af
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, u(g))) = ag
	X = Fn29370(m, g+8, g)
	a = m.M
	if X == J {
		K = J
		goto o
	}
	Y = Fn29440(m, c, n)
	a = m.M
	K = Y
o:
	m.G0 = g + 16
	if K == 0 {
		r = t
		goto a
	}
	if b == c {
		C = c
		goto b
	}
	o = n
p:
	if o == c {
		C = o
		goto b
	}
	B = o + -24
	L = 0
	Z = m.G0
	h = Z - 16
	m.G0 = h
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = ah
	ai = *D(p.Add(a, v(u(n))+8))
	*D(p.Add(a, u(h))) = ai
	aa = Fn29370(m, h+8, h)
	a = m.M
	if aa == L {
		N = L
		goto q
	}
	ab = Fn29440(m, B, n)
	a = m.M
	N = ab
q:
	m.G0 = h + 16
	if N != 0 {
		o = B
		goto p
	}
	C = o
b:
	O = C + -24
	if c != b {
		goto r
	}
	E = b
s:
	ad = Fn29558(m, E, c, O)
	a = m.M
	if ad != 0 {
		P = 0
		goto t
	}
	ae = Fn29555(m, E, c, O)
	a = m.M
	P = base.B2i32(ae < 1)
t:
	r = P
	goto a
j:
	if e != b {
		goto u
	}
	H = b
v:
	x = H
	y = e
	A = s
	e = x
	s = y
	z = A
	goto g
u:
	l = e + 24
w:
	if l == b {
		goto x
	}
	V = Fn29294(m, l, e)
	a = m.M
	if V != 0 {
		l = l + 24
		goto w
	}
x:
	H = l
	goto v
r:
	q = c + 24
y:
	if q == b {
		goto z
	}
	ac = Fn29294(m, q, c)
	a = m.M
	if ac != 0 {
		q = q + 24
		goto y
	}
z:
	E = q
	goto s
}
func Fn37195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, o, h, j, q, r, s, t, w, d, x, y, z, e, A i
	var k, C, D, E, l, F, f, G, H, n, J i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = g - l1
d:
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn30704(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if t < 1 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		e = d
		goto h
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	e = z
h:
	A = *I(p.Add(a, v(u(l0))+20))
	k = A | 1
	*I(p.Add(a, v(u(l0))+20)) = k
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if 246 < u((C+-58)&255) {
		l = k
		goto i
	}
	D = 49
	*B(p.Add(a, v(u(e))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E
i:
	f = l | 4
j:
	*I(p.Add(a, v(u(l0))+20)) = f
	if f == 7 {
		n = 1
		goto k
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	n = H
k:
	J = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
a:
	c = c + -1
	goto d
b:
	g = l2
	goto c
e:
	return
g:
	F = *I(p.Add(a, v(u(l0))+20))
	f = F | 2
	goto j
f:
	return
}
func Fn37201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, o, h, j, q, r, s, t, w, d, x, y, z, e, A i
	var k, C, D, E, l, F, f, G, H, n, J i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = g - l1
d:
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn30704(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if t < 1 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		e = d
		goto h
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	e = z
h:
	A = *I(p.Add(a, v(u(l0))+20))
	k = A | 1
	*I(p.Add(a, v(u(l0))+20)) = k
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 246 < u((C+-58)&255) {
		l = k
		goto i
	}
	D = 49
	*B(p.Add(a, v(u(e))+1)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E
i:
	f = l | 4
j:
	*I(p.Add(a, v(u(l0))+20)) = f
	if f == 7 {
		n = 1
		goto k
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	n = H
k:
	J = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
a:
	c = c + -1
	goto d
b:
	g = l2
	goto c
e:
	return
g:
	F = *I(p.Add(a, v(u(l0))+20))
	f = F | 2
	goto j
f:
	return
}
func Fn37416(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, o, h, j, q, r, s, t, w, d, x, y, z, e, A i
	var k, C, D, E, l, F, f, G, H, n, J i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = g - l1
d:
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn30297(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if t < 1 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		e = d
		goto h
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	e = z
h:
	A = *I(p.Add(a, v(u(l0))+20))
	k = A | 1
	*I(p.Add(a, v(u(l0))+20)) = k
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	if 246 < u((C+-58)&255) {
		l = k
		goto i
	}
	D = 49
	*B(p.Add(a, v(u(e))+3)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E
i:
	f = l | 4
j:
	*I(p.Add(a, v(u(l0))+20)) = f
	if f == 7 {
		n = 1
		goto k
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	n = H
k:
	J = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
a:
	c = c + -1
	goto d
b:
	g = l2
	goto c
e:
	return
g:
	F = *I(p.Add(a, v(u(l0))+20))
	f = F | 2
	goto j
f:
	return
}
func Fn37420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, o, h, j, q, r, s, t, w, d, x, y, z, e, A i
	var k, C, D, E, l, F, f, G, H, n, J i
	if l1 < l2 {
		goto b
	}
	g = l1
c:
	c = g - l1
d:
	if c == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if o == 7 {
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if j == q {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, v(u(l0))+16))
	t = Fn30297(m, j, r, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if t < 1 {
		goto g
	}
	d = *I(p.Add(a, v(u(l0))+12))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((x+-58)&255) {
		e = d
		goto h
	}
	y = 50
	*B(p.Add(a, u(d))) = b(y)
	z = *I(p.Add(a, v(u(l0))+12))
	e = z
h:
	A = *I(p.Add(a, v(u(l0))+20))
	k = A | 1
	*I(p.Add(a, v(u(l0))+20)) = k
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if 246 < u((C+-58)&255) {
		l = k
		goto i
	}
	D = 49
	*B(p.Add(a, v(u(e))+1)) = b(D)
	E = *I(p.Add(a, v(u(l0))+20))
	l = E
i:
	f = l | 4
j:
	*I(p.Add(a, v(u(l0))+20)) = f
	if f == 7 {
		n = 1
		goto k
	}
	G = *I(p.Add(a, v(u(l0))+12))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 9, 1))))
	n = H
k:
	J = n & 1
	*B(p.Add(a, v(u(l0))+8)) = b(J)
a:
	c = c + -1
	goto d
b:
	g = l2
	goto c
e:
	return
g:
	F = *I(p.Add(a, v(u(l0))+20))
	f = F | 2
	goto j
f:
	return
}
func Fn38305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, h, j, C, g, k, D, E, F, G, H, c, J i
	var K, l, L, N, O, P, d, Q, n, R, S, T, e, U, V, o i
	var W, X, Y, Z, q, aa, ab, ac, f, ad, ae, r, af, ag, ah, s i
	var ai, t, aj, ak, w, al i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x == 7 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = z + A*44
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < j {
		goto e
	}
	g = h + 4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if k == D {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+16))
	G = Fn30711(m, k, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if G < 1 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	l = K + -48
	if 22 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&4194307 == 0 {
		goto b
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
i:
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = P | 1
	d = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	if n == 70 {
		goto j
	}
	if n != 48 {
		goto k
	}
j:
	R = 1
	*B(p.Add(a, v(u(d))+9)) = b(R)
l:
	e = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	o = V + -48
	if 22 < u(o) {
		goto c
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, v(u(e))+9)) = b(W)
m:
	s = 4
n:
	ai = *I(p.Add(a, v(u(l0))+20))
	t = ai | s
	*I(p.Add(a, v(u(l0))+20)) = t
	if t == 7 {
		w = 1
		goto o
	}
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 9, 1))))
	w = ak
o:
	al = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(al)
a:
	return
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	g = C + j*24
	goto f
g:
	return
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 5, 1))))
	if q == 70 {
		goto p
	}
	if q != 48 {
		goto q
	}
p:
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
r:
	f = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))))
	r = ae + -48
	if 22 < u(r) {
		goto d
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto d
	}
	af = 1
	*B(p.Add(a, v(u(f))+9)) = b(af)
s:
	s = 2
	goto n
b:
	N = i(*B(p.Add(a, u(c))))
	if 247 < u((N+-58)&255) {
		goto t
	}
	O = 50
	*B(p.Add(a, u(c))) = b(O)
t:
	goto i
k:
	S = i(*B(p.Add(a, v(u(d))+3)))
	if 246 < u((S+-58)&255) {
		goto u
	}
	T = 49
	*B(p.Add(a, v(u(d))+3)) = b(T)
u:
	goto l
c:
	X = i(*B(p.Add(a, v(u(e))+6)))
	if 247 < u((X+-58)&255) {
		goto v
	}
	Y = 50
	*B(p.Add(a, v(u(e))+6)) = b(Y)
v:
	goto m
q:
	ab = i(*B(p.Add(a, v(u(c))+5)))
	if 246 < u((ab+-58)&255) {
		goto w
	}
	ac = 49
	*B(p.Add(a, v(u(c))+5)) = b(ac)
w:
	goto r
d:
	ag = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((ag+-58)&255) {
		goto x
	}
	ah = 50
	*B(p.Add(a, v(u(f))+2)) = b(ah)
x:
	goto s
}
func Fn38309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, h, j, C, g, k, D, E, F, G, H, c, J i
	var K, l, L, N, O, P, d, Q, n, R, S, T, e, U, V, o i
	var W, X, Y, Z, q, aa, ab, ac, f, ad, ae, r, af, ag, ah, s i
	var ai, t, aj, ak, w, al i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x == 7 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = z + A*44
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < j {
		goto e
	}
	g = h + 4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if k == D {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+16))
	G = Fn30711(m, k, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if G < 1 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	l = K + -48
	if 22 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&4194307 == 0 {
		goto b
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
i:
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = P | 1
	d = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1, 1))))
	if n == 70 {
		goto j
	}
	if n != 48 {
		goto k
	}
j:
	R = 1
	*B(p.Add(a, v(u(d))+9)) = b(R)
l:
	e = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 2, 1))))
	o = V + -48
	if 22 < u(o) {
		goto c
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, v(u(e))+9)) = b(W)
m:
	s = 4
n:
	ai = *I(p.Add(a, v(u(l0))+20))
	t = ai | s
	*I(p.Add(a, v(u(l0))+20)) = t
	if t == 7 {
		w = 1
		goto o
	}
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 9, 1))))
	w = ak
o:
	al = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(al)
a:
	return
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	g = C + j*24
	goto f
g:
	return
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 7, 1))))
	if q == 70 {
		goto p
	}
	if q != 48 {
		goto q
	}
p:
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
r:
	f = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 6, 1))))
	r = ae + -48
	if 22 < u(r) {
		goto d
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto d
	}
	af = 1
	*B(p.Add(a, v(u(f))+9)) = b(af)
s:
	s = 2
	goto n
b:
	N = i(*B(p.Add(a, u(c))))
	if 247 < u((N+-58)&255) {
		goto t
	}
	O = 50
	*B(p.Add(a, u(c))) = b(O)
t:
	goto i
k:
	S = i(*B(p.Add(a, v(u(d))+1)))
	if 246 < u((S+-58)&255) {
		goto u
	}
	T = 49
	*B(p.Add(a, v(u(d))+1)) = b(T)
u:
	goto l
c:
	X = i(*B(p.Add(a, v(u(e))+2)))
	if 247 < u((X+-58)&255) {
		goto v
	}
	Y = 50
	*B(p.Add(a, v(u(e))+2)) = b(Y)
v:
	goto m
q:
	ab = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((ab+-58)&255) {
		goto w
	}
	ac = 49
	*B(p.Add(a, v(u(c))+7)) = b(ac)
w:
	goto r
d:
	ag = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((ag+-58)&255) {
		goto x
	}
	ah = 50
	*B(p.Add(a, v(u(f))+6)) = b(ah)
x:
	goto s
}
func Fn38615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, h, j, C, g, k, D, E, F, G, H, c, J i
	var K, l, L, N, O, P, d, Q, n, R, S, T, e, U, V, o i
	var W, X, Y, Z, q, aa, ab, ac, f, ad, ae, r, af, ag, ah, s i
	var ai, t, aj, ak, w, al i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x == 7 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = z + A*44
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < j {
		goto e
	}
	g = h + 4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if k == D {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+16))
	G = Fn30373(m, k, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if G < 1 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	l = K + -48
	if 22 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&4194307 == 0 {
		goto b
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
i:
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = P | 1
	d = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 3, 1))))
	if n == 70 {
		goto j
	}
	if n != 48 {
		goto k
	}
j:
	R = 1
	*B(p.Add(a, v(u(d))+9)) = b(R)
l:
	e = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 6, 1))))
	o = V + -48
	if 22 < u(o) {
		goto c
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, v(u(e))+9)) = b(W)
m:
	s = 4
n:
	ai = *I(p.Add(a, v(u(l0))+20))
	t = ai | s
	*I(p.Add(a, v(u(l0))+20)) = t
	if t == 7 {
		w = 1
		goto o
	}
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 9, 1))))
	w = ak
o:
	al = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(al)
a:
	return
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	g = C + j*24
	goto f
g:
	return
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 5, 1))))
	if q == 70 {
		goto p
	}
	if q != 48 {
		goto q
	}
p:
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
r:
	f = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 2, 1))))
	r = ae + -48
	if 22 < u(r) {
		goto d
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto d
	}
	af = 1
	*B(p.Add(a, v(u(f))+9)) = b(af)
s:
	s = 2
	goto n
b:
	N = i(*B(p.Add(a, u(c))))
	if 247 < u((N+-58)&255) {
		goto t
	}
	O = 50
	*B(p.Add(a, u(c))) = b(O)
t:
	goto i
k:
	S = i(*B(p.Add(a, v(u(d))+3)))
	if 246 < u((S+-58)&255) {
		goto u
	}
	T = 49
	*B(p.Add(a, v(u(d))+3)) = b(T)
u:
	goto l
c:
	X = i(*B(p.Add(a, v(u(e))+6)))
	if 247 < u((X+-58)&255) {
		goto v
	}
	Y = 50
	*B(p.Add(a, v(u(e))+6)) = b(Y)
v:
	goto m
q:
	ab = i(*B(p.Add(a, v(u(c))+5)))
	if 246 < u((ab+-58)&255) {
		goto w
	}
	ac = 49
	*B(p.Add(a, v(u(c))+5)) = b(ac)
w:
	goto r
d:
	ag = i(*B(p.Add(a, v(u(f))+2)))
	if 247 < u((ag+-58)&255) {
		goto x
	}
	ah = 50
	*B(p.Add(a, v(u(f))+2)) = b(ah)
x:
	goto s
}
func Fn38618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, h, j, C, g, k, D, E, F, G, H, c, J i
	var K, l, L, N, O, P, d, Q, n, R, S, T, e, U, V, o i
	var W, X, Y, Z, q, aa, ab, ac, f, ad, ae, r, af, ag, ah, s i
	var ai, t, aj, ak, w, al i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if x == 7 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = z + A*44
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < j {
		goto e
	}
	g = h + 4
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if k == D {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+16))
	G = Fn30373(m, k, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	c = *I(p.Add(a, v(u(l0))+12))
	if G < 1 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	l = K + -48
	if 22 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&4194307 == 0 {
		goto b
	}
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
i:
	P = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = P | 1
	d = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 1, 1))))
	if n == 70 {
		goto j
	}
	if n != 48 {
		goto k
	}
j:
	R = 1
	*B(p.Add(a, v(u(d))+9)) = b(R)
l:
	e = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 2, 1))))
	o = V + -48
	if 22 < u(o) {
		goto c
	}
	if i(1)<<(uint(o)%32)&4194307 == 0 {
		goto c
	}
	W = 1
	*B(p.Add(a, v(u(e))+9)) = b(W)
m:
	s = 4
n:
	ai = *I(p.Add(a, v(u(l0))+20))
	t = ai | s
	*I(p.Add(a, v(u(l0))+20)) = t
	if t == 7 {
		w = 1
		goto o
	}
	aj = *I(p.Add(a, v(u(l0))+12))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 9, 1))))
	w = ak
o:
	al = w & 1
	*B(p.Add(a, v(u(l0))+8)) = b(al)
a:
	return
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4)))
	g = C + j*24
	goto f
g:
	return
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 7, 1))))
	if q == 70 {
		goto p
	}
	if q != 48 {
		goto q
	}
p:
	aa = 1
	*B(p.Add(a, v(u(c))+9)) = b(aa)
r:
	f = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 6, 1))))
	r = ae + -48
	if 22 < u(r) {
		goto d
	}
	if i(1)<<(uint(r)%32)&4194307 == 0 {
		goto d
	}
	af = 1
	*B(p.Add(a, v(u(f))+9)) = b(af)
s:
	s = 2
	goto n
b:
	N = i(*B(p.Add(a, u(c))))
	if 247 < u((N+-58)&255) {
		goto t
	}
	O = 50
	*B(p.Add(a, u(c))) = b(O)
t:
	goto i
k:
	S = i(*B(p.Add(a, v(u(d))+1)))
	if 246 < u((S+-58)&255) {
		goto u
	}
	T = 49
	*B(p.Add(a, v(u(d))+1)) = b(T)
u:
	goto l
c:
	X = i(*B(p.Add(a, v(u(e))+2)))
	if 247 < u((X+-58)&255) {
		goto v
	}
	Y = 50
	*B(p.Add(a, v(u(e))+2)) = b(Y)
v:
	goto m
q:
	ab = i(*B(p.Add(a, v(u(c))+7)))
	if 246 < u((ab+-58)&255) {
		goto w
	}
	ac = 49
	*B(p.Add(a, v(u(c))+7)) = b(ac)
w:
	goto r
d:
	ag = i(*B(p.Add(a, v(u(f))+6)))
	if 247 < u((ag+-58)&255) {
		goto x
	}
	ah = 50
	*B(p.Add(a, v(u(f))+6)) = b(ah)
x:
	goto s
}
func Fn38650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, f, z, A, C, D, g, E, c, F, h, G, H i
	var J, K, j, L, N, O, k, l, n, o, P, Q, d, R, S, T i
	var U, V, W, X, Y, Z, aa, q, ab, r, s, ac, ad, e i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(x) < 2 {
		e = 1
		goto a
	}
	f = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		e = f
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	g = Fn30711(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if g < 1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if h == 70 {
		goto d
	}
	if h != 48 {
		goto e
	}
d:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
f:
	k = 1
g:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | k
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		s = n
		goto h
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q == 0 {
		goto i
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if g < 1 {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if S != 70 {
		goto k
	}
	T = 1
	*B(p.Add(a, v(u(d))+9)) = b(T)
l:
	q = 4
m:
	ab = *I(p.Add(a, v(u(l0))+16))
	r = ab | q
	*I(p.Add(a, v(u(l0))+16)) = r
	s = r
h:
	if s == 15 {
		e = f
		goto a
	}
i:
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 9, 1))))
	e = ad ^ 1
a:
	return e & 1
b:
	return 0
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if j == 70 {
		goto n
	}
	if j != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	k = 2
	goto g
e:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto f
o:
	N = i(*B(p.Add(a, v(u(c))+2)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+2)) = b(O)
r:
	goto p
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 5, 1))))
	if X != 70 {
		goto s
	}
	Y = 1
	*B(p.Add(a, v(u(d))+9)) = b(Y)
t:
	q = 8
	goto m
k:
	U = i(*B(p.Add(a, v(u(d))+3)))
	if 245 < u((U+-58)&255) {
		goto u
	}
	V = 48
	*B(p.Add(a, v(u(d))+3)) = b(V)
u:
	goto l
s:
	Z = i(*B(p.Add(a, v(u(d))+5)))
	if 245 < u((Z+-58)&255) {
		goto v
	}
	aa = 48
	*B(p.Add(a, v(u(d))+5)) = b(aa)
v:
	goto t
}
func Fn38893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, f, z, A, C, D, g, E, c, F, h, G, H i
	var J, K, j, L, N, O, k, l, n, o, P, Q, d, R, S, T i
	var U, V, W, X, Y, Z, aa, q, ab, r, s, ac, ad, e i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(x) < 2 {
		e = 1
		goto a
	}
	f = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		e = f
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	g = Fn30373(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if g < 1 {
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if h == 70 {
		goto d
	}
	if h != 48 {
		goto e
	}
d:
	G = 1
	*B(p.Add(a, v(u(c))+9)) = b(G)
f:
	k = 1
g:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | k
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		s = n
		goto h
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q == 0 {
		goto i
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if g < 1 {
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 3, 1))))
	if S != 70 {
		goto k
	}
	T = 1
	*B(p.Add(a, v(u(d))+9)) = b(T)
l:
	q = 4
m:
	ab = *I(p.Add(a, v(u(l0))+16))
	r = ab | q
	*I(p.Add(a, v(u(l0))+16)) = r
	s = r
h:
	if s == 15 {
		e = f
		goto a
	}
i:
	ac = *I(p.Add(a, v(u(l0))+4))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 9, 1))))
	e = ad ^ 1
a:
	return e & 1
b:
	return 0
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 2, 1))))
	if j == 70 {
		goto n
	}
	if j != 48 {
		goto o
	}
n:
	L = 1
	*B(p.Add(a, v(u(c))+9)) = b(L)
p:
	k = 2
	goto g
e:
	H = i(*B(p.Add(a, u(c))))
	if 246 < u((H+-58)&255) {
		goto q
	}
	J = 49
	*B(p.Add(a, u(c))) = b(J)
q:
	goto f
o:
	N = i(*B(p.Add(a, v(u(c))+2)))
	if 246 < u((N+-58)&255) {
		goto r
	}
	O = 49
	*B(p.Add(a, v(u(c))+2)) = b(O)
r:
	goto p
j:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 5, 1))))
	if X != 70 {
		goto s
	}
	Y = 1
	*B(p.Add(a, v(u(d))+9)) = b(Y)
t:
	q = 8
	goto m
k:
	U = i(*B(p.Add(a, v(u(d))+3)))
	if 245 < u((U+-58)&255) {
		goto u
	}
	V = 48
	*B(p.Add(a, v(u(d))+3)) = b(V)
u:
	goto l
s:
	Z = i(*B(p.Add(a, v(u(d))+5)))
	if 245 < u((Z+-58)&255) {
		goto v
	}
	aa = 48
	*B(p.Add(a, v(u(d))+5)) = b(aa)
v:
	goto t
}
func Fn39292(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, q, j, r, e, k, s, t, w, x, y, f, l, z i
	var A, C, g, D, n, E, F, o, G i
	if l1 < l2 {
		goto c
	}
	h = l1
d:
	c = l1
	d = l1 * 24
e:
	if h == c {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == s {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = Fn29357(m, k, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if x < 1 {
		goto j
	}
	l = 5
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((z+-58)&255) {
		g = l
		goto b
	}
	A = 50
	*B(p.Add(a, u(f))) = b(A)
	g = l
b:
	D = *I(p.Add(a, v(u(l0))+20))
	n = D | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))))
	o = F
k:
	G = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(G)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l2
	goto d
f:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = r + d
	goto h
i:
	return
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(C)
	g = 2
	goto b
}
func Fn39295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, q, j, r, e, k, s, t, w, x, y, f, l, z i
	var A, C, g, D, n, E, F, o, G i
	if l1 < l2 {
		goto c
	}
	h = l1
d:
	c = l1
	d = l1 * 24
e:
	if h == c {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == s {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = Fn30703(m, k, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if x < 1 {
		goto j
	}
	l = 5
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((z+-58)&255) {
		g = l
		goto b
	}
	A = 50
	*B(p.Add(a, u(f))) = b(A)
	g = l
b:
	D = *I(p.Add(a, v(u(l0))+20))
	n = D | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))))
	o = F
k:
	G = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(G)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l2
	goto d
f:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = r + d
	goto h
i:
	return
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(C)
	g = 2
	goto b
}
func Fn39343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, q, j, r, e, k, s, t, w, x, y, f, l, z i
	var A, C, g, D, n, E, F, o, G i
	if l1 < l2 {
		goto c
	}
	h = l1
d:
	c = l1
	d = l1 * 24
e:
	if h == c {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == s {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = Fn30711(m, k, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if x < 1 {
		goto j
	}
	l = 5
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((z+-58)&255) {
		g = l
		goto b
	}
	A = 50
	*B(p.Add(a, u(f))) = b(A)
	g = l
b:
	D = *I(p.Add(a, v(u(l0))+20))
	n = D | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))))
	o = F
k:
	G = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(G)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l2
	goto d
f:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = r + d
	goto h
i:
	return
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(C)
	g = 2
	goto b
}
func Fn39395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39524(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, q, j, r, e, k, s, t, w, x, y, f, l, z i
	var A, C, g, D, n, E, F, o, G i
	if l1 < l2 {
		goto c
	}
	h = l1
d:
	c = l1
	d = l1 * 24
e:
	if h == c {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if q == 7 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	if -1 < c {
		goto g
	}
	e = j + 4
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if k == s {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, v(u(l0))+16))
	x = Fn30373(m, k, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if x < 1 {
		goto j
	}
	l = 5
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if 247 < u((z+-58)&255) {
		g = l
		goto b
	}
	A = 50
	*B(p.Add(a, u(f))) = b(A)
	g = l
b:
	D = *I(p.Add(a, v(u(l0))+20))
	n = D | g
	*I(p.Add(a, v(u(l0))+20)) = n
	if n == 7 {
		o = 1
		goto k
	}
	E = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 9, 1))))
	o = F
k:
	G = o & 1
	*B(p.Add(a, v(u(l0))+8)) = b(G)
a:
	c = c + 1
	d = d + 24
	goto e
c:
	h = l2
	goto d
f:
	return
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	e = r + d
	goto h
i:
	return
j:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 9, 1))) = b(C)
	g = 2
	goto b
}
func Fn39527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39615(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39628(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, j, k, c, e, f, y, z, l, A, n, o, g, C, D, E i
	var F, q, r, G, s, h, t, w, H, J, x, K i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = 6
	if d&j == j {
		goto a
	}
	k = 0
	c = l1
	e = k
	f = k
c:
	if c == l2 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch y + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if e&1 == 0 {
		h = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((C+-58)&255) {
		q = g
		r = d
		goto h
	}
	D = 50
	*B(p.Add(a, u(g))) = b(D)
	E = *I(p.Add(a, v(u(l0))+12))
	F = *I(p.Add(a, v(u(l0))+20))
	q = E
	r = F
h:
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 9, 1))) = b(G)
	s = r | 5
	*I(p.Add(a, v(u(l0))+20)) = s
	h = s
g:
	if f&1 == 0 {
		w = h
		goto i
	}
	t = h | 2
	*I(p.Add(a, v(u(l0))+20)) = t
	w = t
i:
	if w == 7 {
		x = 1
		goto j
	}
	H = *I(p.Add(a, v(u(l0))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 9, 1))))
	x = J
j:
	K = x & 1
	*B(p.Add(a, v(u(l0))+8)) = b(K)
	goto a
b:
	c = c + 144
	e = n
	f = o
	goto c
e:
	l = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if A != l {
		goto a
	}
	n = e
	o = l
	goto b
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if z == 2 {
		n = 1
		o = f
		goto b
	}
	goto a
	goto a
}
func Fn39864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, q, g, e, b, f, d, r, s, t, w, L, N, n, x, y i
	var z, A, B, O, P, o, C, D, E, h, k, c, Q, R, F, S i
	var G, T, U, H i
	var K, V j
	l = l0 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q != 0 {
		goto e
	}
	h = l
	k = l
a:
	c = Fn9012(m, 40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = R
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = F
	*I(p.Add(a, v(u(c))+8)) = k
	S = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if G == F {
		goto g
	}
	*I(p.Add(a, u(l0))) = G
g:
	T = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, T, c)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U + 1
	H = c
h:
	return H + 28
e:
	e = l
	f = q
	g = e
	b = f
b:
	d = b + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == s {
		goto i
	}
	n = base.B2i32(r < s)
c:
	if n == 0 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		e = b
		f = x
		g = e
		b = f
		goto b
	}
	h = b
	k = b
	goto a
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E != 0 {
		H = E
		goto h
	}
	h = g
	k = b
	goto a
j:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, u(l1)))
	if y == z {
		goto l
	}
	o = base.B2i32(y < z)
d:
	if o == 0 {
		goto k
	}
	C = b + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if D != 0 {
		e = C
		f = D
		g = e
		b = f
		goto b
	}
	h = C
	k = b
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != w {
		n = base.B2i32(t < w)
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = base.B2i32(L < N)
	goto c
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if A != B {
		o = base.B2i32(A < B)
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = base.B2i32(O < P)
	goto d
f:
	return 0
}
func Fn39877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn40106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, q, g, e, b, f, d, r, s, t, w, L, N, n, x, y i
	var z, A, B, O, P, o, C, D, E, h, k, c, Q, R, F, S i
	var G, T, U, H i
	var K, V j
	l = l0 + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q != 0 {
		goto e
	}
	h = l
	k = l
a:
	c = Fn9012(m, 40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto f
	}
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = K
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = R
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = c
	F = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = F
	*I(p.Add(a, v(u(c))+8)) = k
	S = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if G == F {
		goto g
	}
	*I(p.Add(a, u(l0))) = G
g:
	T = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, T, c)
	a = m.M
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = U + 1
	H = c
h:
	return H + 28
e:
	e = l
	f = q
	g = e
	b = f
b:
	d = b + 16
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r == s {
		goto i
	}
	n = base.B2i32(r < s)
c:
	if n == 0 {
		goto j
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if x != 0 {
		e = b
		f = x
		g = e
		b = f
		goto b
	}
	h = b
	k = b
	goto a
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if E != 0 {
		H = E
		goto h
	}
	h = g
	k = b
	goto a
j:
	y = *I(p.Add(a, u(d)))
	z = *I(p.Add(a, u(l1)))
	if y == z {
		goto l
	}
	o = base.B2i32(y < z)
d:
	if o == 0 {
		goto k
	}
	C = b + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if D != 0 {
		e = C
		f = D
		g = e
		b = f
		goto b
	}
	h = C
	k = b
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if t != w {
		n = base.B2i32(t < w)
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	n = base.B2i32(L < N)
	goto c
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if A != B {
		o = base.B2i32(A < B)
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = base.B2i32(O < P)
	goto d
f:
	return 0
}
func Fn40118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, c, l, n, o, e, f, b, s, t, q, w, x, r i
	var g j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h != 0 {
		goto c
	}
	k = l0 + 4
	e = k
	f = k
a:
	b = Fn9012(m, 52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = g
	*J(p.Add(a, v(u(b))+20)) = 4294967295
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = g
	*J(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+16)) = d
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+28)) = b + 32
	*I(p.Add(a, v(u(b))+40)) = b + 44
	t = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = q
e:
	w = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, w, b)
	a = m.M
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = x + 1
	r = b
f:
	return r + 20
c:
	c = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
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
	if !(l < d) {
		r = c
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn43647(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, f, c, g, t, b, k, l, w, x, n, y, o, z, q, A i
	var r, C, D, E, F, G, s i
	var d, K j
	_ = t
	if l1 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto a
	}
	f = l0 + 8
	c = e
	g = f
c:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	t = base.B2i32(v(d) < v(l1))
	if v(d) < v(l1) {
		goto d
	}
	b = c
e:
	if v(d) < v(l1) {
		goto f
	}
	k = 0
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	if l != 0 {
		c = l
		g = b
		goto c
	}
	if b == f {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	if v(l1) < v(K) {
		goto a
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 2))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 25, 1))))
	n = w&-33 | x<<5&32
	*H(p.Add(a, v(u(l0))+32)) = h(n)
	y = i(*B(p.Add(a, v(u(b))+24)))
	o = n&-17 | y<<4&16
	*H(p.Add(a, v(u(l0))+32)) = h(o)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 26, 1))))
	q = o&-65 | z<<6&64
	*H(p.Add(a, v(u(l0))+32)) = h(q)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	r = q&-129 | A<<7&128
	*H(p.Add(a, v(u(l0))+32)) = h(r)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 1))))
	D = r&65279 | C<<8
	*H(p.Add(a, v(u(l0))+32)) = h(D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	s = E
h:
	*I(p.Add(a, v(u(l0))+16)) = s
a:
	return
b:
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 2))))
	G = F & 65039
	*H(p.Add(a, v(u(l0))+32)) = h(G)
	s = 0
	goto h
d:
	b = g
	goto e
f:
	k = 4
	goto g
}
func Fn44020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, b, g, j, h, k, l, n, o, d, e i
	f = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c == 0 {
		e = f
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if 250 < u(g) {
		goto c
	}
	*I(p.Add(a, u(l1))) = c + -1
	*I(p.Add(a, u(l0))) = b + 1
	j = i(*B(p.Add(a, u(b))))
	d = j
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	e = 0
a:
	return e
c:
	switch g + -251 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	if u(c) < 9 {
		e = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -9
	*I(p.Add(a, u(l0))) = b + 9
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 4)))
	d = o
	goto b
f:
	if u(c) < 4 {
		e = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -4
	*I(p.Add(a, u(l0))) = b + 4
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	d = l | n<<16
	goto b
e:
	if u(c) < 3 {
		e = f
		goto a
	}
	*I(p.Add(a, u(l1))) = c + -3
	*I(p.Add(a, u(l0))) = b + 3
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	d = k
	goto b
d:
	h = -1
	*I(p.Add(a, u(l1))) = c + h
	*I(p.Add(a, u(l0))) = b + 1
	d = h
	goto b
}
func Fn44886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, r, d, k, f, s, c, t, w, x, y, z, A, C, D, l i
	var g, n, E, o, F, G i
	var q, K, L j
	_ = E
	e = l3
	r = m.G0
	d = r - 16
	m.G0 = d
	k = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	if k != 0 {
		c = k
		goto b
	}
	f = Fn44884(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12))) = f
	*I(p.Add(a, u(l1))) = f
	c = f
b:
	t = i(*B(p.Add(a, base.MemoryEA32(m, u(c), 5172, 5173))))
	if t != 0 {
		goto c
	}
	w = 1
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 80, 81))) = b(w)
	x = 257
	*H(p.Add(a, base.MemoryEA32(m, u(c), 5172, 5174))) = h(x)
c:
	*B(p.Add(a, base.MemoryEA32(m, u(l0), 12, 13))) = b(e)
	if e == 0 {
		goto d
	}
	q = *J(p.Add(a, v(u(c))+1440))
	*J(p.Add(a, base.MemoryEA32(m, u(l0), 72, 80))) = q
	*J(p.Add(a, v(u(c))+1440)) = q & -262145
d:
	y = *I(p.Add(a, base.MemoryEA32(m, u(c), 5844, 5848)))
	z = *I(p.Add(a, base.MemoryEA32(m, u(y), 204, 208)))
	if z == 0 {
		l = e
		g = c
		goto e
	}
	Fn24153(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(l0))+12)))
	D = *I(p.Add(a, u(l1)))
	l = C
	g = D
e:
	n = 1
	*B(p.Add(a, base.MemoryEA32(m, u(g), 6048, 6049))) = b(n)
	E = 0
	K = *J(p.Add(a, base.MemoryEA32(m, 0, 11013184, 11013192)))
	*J(p.Add(a, base.MemoryEA32(m, u(d), 8, 16))) = K
	L = *J(p.Add(a, base.MemoryEA32(m, 0, 11013284, 11013292)))
	*J(p.Add(a, u(d))) = L
	if l&n != 0 {
		goto f
	}
	o = 2
g:
	F = Fn45044(m, l0, g, d+8, d, 4, o, l2, l0+16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = d + 16
		return F
	}
a:
	return 0
f:
	o = 11
	goto g
}
func Fn45112(m *base.Module, l0 int32, l1 int32) {
	var o u
	a := m.M
	var b, g, q, r, s, t, w, h, x, y, z, A, B, j, C, D i
	var E, F, G, H, J, K, k, L, c, N, l, d, n, e, O, P i
	var f, Q i
	_, _, _, _, _, _ = y, D, J, K, P, Q
	b = l0 + 16
	g = l0 + 52
a:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if 0 < q {
		goto f
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if r != 1 {
		goto b
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if s != 0 {
		goto b
	}
f:
	if l1 != 0 {
		goto g
	}
	t = Fn45171(m, g, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	h = 1
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if x == h {
		f = h
		goto d
	}
	y = Fn45177(m, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if F < 0 {
		goto h
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if G != -1 {
		goto a
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4)))))
	if H != 0 {
		goto a
	}
h:
	if l1 != 0 {
		goto i
	}
	J = Fn9559(m, b, 0)
	a = m.M
j:
	k = -1
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if L == k {
		f = k
		goto d
	}
k:
	o++
	if o&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	l = 0
	d = c & 2147483647
	if d == 1 {
		goto l
	}
	n = c + -1
m:
	if d == 2147483647 {
		goto n
	}
	e = n
o:
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(c), base.Ui32(e)))
	if c != O {
		goto k
	}
	if e != 0 {
		goto e
	}
	if N != 0 {
		goto p
	}
	if -1 < c {
		goto e
	}
p:
	P = Fn9368(m, b, d)
	a = m.M
e:
	goto a
d:
	Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(136), 4))), base.Ui32(f)))
	return
g:
	A = Fn45173(m, g, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	j = 1
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4)))))
	if C == j {
		f = j
		goto d
	}
	D = Fn45178(m, A)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto b
	}
c:
	return
i:
	K = Fn9563(m, b, 0)
	a = m.M
	goto j
l:
	n = l
	goto m
n:
	e = l
	goto o
}
func Fn45700(m *base.Module, l0 int32, l1 int32) int32 {
	var A u
	a := m.M
	var c, d, C, n, D, E, e, f, F, G, o, H, q, K, r, L i
	var s, t, N, O, P, Q, R, w, g, S, T, h, V, x i
	var l, y, z, W j
	_, _, _, _ = E, Q, T, V
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	d = c + 8500
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[15]))), 0, 1))))
	if C&15 != 0 {
		goto b
	}
	n = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if D == n {
		goto c
	}
b:
	E = Fn9547(m, d, 0)
	a = m.M
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8560, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	G = *I(p.Add(a, v(u(f))+4))
	if G < 0 {
		goto e
	}
	o = f + 8
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
	q = o + H*136 + 40
g:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16084, 1))))
	if K != 0 {
		goto h
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12916, 4)))
	L = *I(p.Add(a, v(u(c))+v(k[16])))
	if u(L) <= u(r) {
		goto i
	}
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12920, 8)))
	if v(l) < v(y) {
		goto j
	}
	z = l
k:
	*J(p.Add(a, v(u(c))+v(k[17]))) = z
i:
	s = 1
	*B(p.Add(a, v(u(l0))+v(k[18]))) = b(s)
	*I(p.Add(a, v(u(c))+v(k[19]))) = r + s
h:
	if e == 0 {
		goto l
	}
	t = 0
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12916, 4)))
	O = *I(p.Add(a, v(u(c))+v(k[16])))
	if N != O {
		h = t
		goto a
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12920, 8)))
	if v(l) <= v(W) {
		h = t
		goto a
	}
l:
	*I(p.Add(a, v(u(l0))+v(k[20]))) = 4
	x = l0 + i(k[21])
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if P != 0 {
		goto m
	}
	Q = Fn9521(m, l0+14852, 1)
	a = m.M
n:
	h = 1
a:
	V = Fn9550(m, d)
	a = m.M
	return h
d:
	q = l0 + 14944
	goto g
e:
	o = F
	goto f
j:
	z = y
	goto k
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	if R == 0 {
		goto o
	}
	w = l0 + 14860
p:
	A++
	if A&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[22]))), 0, 4)))
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
	if g != S {
		goto p
	}
	T = Fn9368(m, w, 1)
	a = m.M
o:
	goto n
}
func Fn45922(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, n, o, q, d, r, s, t, w, x, y i
	var z, A, e, f, c i
	g = m.G0
	b = g - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11019948
	h = base.AtomicLoad32_8u(m, i(0), i(18385244))
	if h&1 != 0 {
		goto b
	}
	j = Fn8947(m, 18385244)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn45923(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385240, 4))) = l
	Fn8949(m, 18385244)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	q = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18385240, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d
	r = base.AtomicLoad32_8u(m, q, i(18385252))
	if r&1 != 0 {
		goto c
	}
	s = Fn8947(m, 18385252)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4))) = 64
	Fn8949(m, 18385252)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18385248, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = x
	z = Fn9063(m, b+12, y, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	if z != 0 {
		goto d
	}
	c = e
e:
	*I(p.Add(a, v(u(l0))+8)) = c
	*I(p.Add(a, v(u(l0))+12)) = c
	m.G0 = b + 16
	return l0
a:
	return 0
d:
	c = f
	goto e
}
func Fn46853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46855(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46849(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47506(m, F, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47523(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46855(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46849(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47506(m, F, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47523(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn46996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, w, k, x, y, z, g, l, n, e, o, A, c, q i
	var r, f, B, C, D, E, F, G, H, K, L, N i
	var d, h, O j
	_, _ = A, C
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-48)), 0, 4)))
	k = l1 + w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	d = m.T0[y].(func(*base.Module, i) j)(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*I(p.Add(a, u(b))) = 11027292
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if l == 0 {
		goto b
	}
	n = g + 36
	e = l
	o = n
c:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	A = base.B2i32(v(h) < v(d))
	if v(h) < v(d) {
		goto d
	}
	c = e
e:
	if v(h) < v(d) {
		goto f
	}
	q = 0
g:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	if r != 0 {
		e = r
		o = c
		goto c
	}
	if c == n {
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if v(d) < v(O) {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if f == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	C = Fn46855(m, B, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn46849(m, l0+12, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn47833(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn47506(m, F, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
a:
	return
b:
	K = Fn47833(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn47523(m, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto h
d:
	c = o
	goto e
f:
	q = 4
	goto g
}
func Fn50139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, c, a, k, l, e, f, n, g i
	var d j
	h = m.G0
	c = h - 16
	m.G0 = c
	a = Fn52206(m, 88, 16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	d = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = d
	e = 11021644
	*I(p.Add(b, v(u(a))+8)) = e
	*I(p.Add(b, v(u(a))+4)) = 11077432
	*I(p.Add(b, u(a))) = 11077284
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 28, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8))) = d
	*I(p.Add(b, v(u(a))+40)) = e
	f = 0
	*I(p.Add(b, v(u(a))+36)) = f
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 8))) = d
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 8))) = -1
	*I(p.Add(b, v(u(a))+76)) = l1
	*I(p.Add(b, v(u(a))+72)) = l0
	*I(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+12)) = a + 16
	*I(p.Add(b, v(u(a))+24)) = a + 28
	*I(p.Add(b, v(u(a))+44)) = a + 48
	*I(p.Add(b, v(u(a))+56)) = a + 60
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(c)), 12, 4))) = a
	Fn46098(m, l0+196, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = c + 16
	if a != 0 {
		goto d
	}
	g = 0
e:
	return g
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	g = a + 4
	goto e
}
func Fn51145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, h, t, j, k, l, c, w, x, y, z, d, A, n, C i
	var D, E, F, G, o, q, r, e, H, J, K, L, f, N, g i
	s = m.G0
	b = s - 64
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = h
	*I(p.Add(a, v(u(b))+28)) = l4
	*I(p.Add(a, v(u(b))+24)) = l3
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = b + 12
	j = b + 16
	k = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if c == x {
		d = k
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if y != z {
		d = k
		goto a
	}
	*I(p.Add(a, u(l))) = c + 1
	d = 0
a:
	if d != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = h
	*I(p.Add(a, v(u(b))+52)) = l4
	*I(p.Add(a, v(u(b))+48)) = l3
	*I(p.Add(a, v(u(b))+44)) = l2
	*I(p.Add(a, v(u(b))+40)) = b + 36
	n = l0 + 1
	C = Fn51147(m, b+40, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if C != 0 {
		goto b
	}
f:
	E = Fn51147(m, b+40, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto f
	}
	G = *I(p.Add(a, v(u(b))+36))
	*I(p.Add(a, v(u(b))+12)) = G
	o = b + 16
	q = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if e == J {
		f = q
		goto d
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+3)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if K != L {
		f = q
		goto d
	}
	*I(p.Add(a, u(r))) = e + 1
	f = 0
d:
	if f != 0 {
		g = 0
		goto e
	}
	N = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(l1))) = N
	g = 1
e:
	m.G0 = b + 64
	return g
b:
	g = 0
	goto e
c:
	return 0
}
func Fn52416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, c, e, g, h, l, n, f, q, r, d, o, s i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(j-b) < u(l1) {
		goto b
	}
	if l1 == 0 {
		k = b
		goto c
	}
	if l1 == 0 {
		goto d
	}
	base.MemoryFill(m, b, i(0), l1)
d:
	k = b + l1
c:
	*I(p.Add(a, v(u(l0))+4)) = k
	return
b:
	c = *I(p.Add(a, u(l0)))
	e = b - c
	g = e + l1
	if g <= -1 {
		goto e
	}
	h = j - c
	l = h << 1
	if u(g) < u(l) {
		goto f
	}
	n = g
g:
	if u(h) < 1073741823 {
		goto h
	}
	f = 2147483647
i:
	if f == 0 {
		d = 0
		goto j
	}
	q = Fn9012(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
j:
	o = d + e
	if l1 == 0 {
		goto k
	}
	base.MemoryFill(m, o, i(0), l1)
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, d, c, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = d + f
	*I(p.Add(a, v(u(l0))+4)) = o + l1
	*I(p.Add(a, u(l0))) = d
	if c == 0 {
		goto m
	}
	Fn9018(m, c, h)
	a = m.M
m:
	return
e:
	Fn16001(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = l
	goto g
h:
	f = n
	goto i
a:
	return
}
func Fn52779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, g, r, c, h, s, j, k, t, w, x, e, y, z, A, C i
	var l, E, n, o i
	var f d
	if u(l3) < u(l2) {
		goto c
	}
	q = l3
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(q) <= u(g) {
		goto e
	}
	n = 0
	o = 1
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	*B(p.Add(a, u(l0))) = b(o)
	return
e:
	if u(l2) < u(l3) {
		goto f
	}
	n = l2
	o = 0
	goto a
c:
	q = l2
	goto d
f:
	r = 0
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_le(f, d(0)) != 0 {
		c = r
		goto b
	}
	if base.F64_gt(f, d(1)) == 0 {
		goto g
	}
	if u(base.I32_trunc_sat_f64_u(base.F64_div(d(4.294967295e+09), f))) < u(l2) {
		c = -1
		goto b
	}
g:
	c = base.I32_trunc_sat_f64_u(base.F64_mul(f, base.F64_convert_i32_u(l2)))
b:
	h = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if u(c) < u(l3) {
		goto h
	}
	j = c
i:
	k = *I(p.Add(a, v(u(l1))+16))
	t = k + l2
	if u(t) < u(j) {
		goto j
	}
	w = t
k:
	if u(k^-1) < u(l2) {
		goto l
	}
	x = w
m:
	if k == -1 {
		goto n
	}
	e = x
o:
	y = base.I32_rem_u_s(e, s)
	z = s - y
	A = z + e
	if u(A) < u(z) {
		goto p
	}
	C = A
q:
	if y != 0 {
		goto r
	}
	l = e
s:
	if u(g) < u(l) {
		goto t
	}
	E = l
u:
	n = E
	o = r
	goto a
h:
	j = l3
	goto i
j:
	w = j
	goto k
l:
	x = h
	goto m
n:
	e = h
	goto o
p:
	C = h
	goto q
r:
	l = C
	goto s
t:
	E = g
	goto u
}
func Fn52949(m *base.Module, l0 int32) {
	a := m.M
	var h, c, l, n, d, o, q, r, s, g, t, e, w, x, y, z i
	var f, A, C, D, E, F, G i
	var H j
	_ = F
	h = m.G0
	c = h - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 13655
	*I(p.Add(a, v(u(c))+8)) = 518332
	H = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = H
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, l, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 413, 1))))
	if o == 0 {
		goto b
	}
	e = d
c:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if w&12 != 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 320, 4)))
	if x == 0 {
		goto e
	}
d:
	Fn54748(m, e, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
e:
	z = 0
	f = *I(p.Add(a, k[23]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(z))
	A = base.AtomicLoad32_8u(m, f, i(28))
	if A != 1 {
		goto f
	}
	C = 0
	base.AtomicStore32_8(m, f, i(28), C)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = G + 1
f:
	m.G0 = c + 16
	return
a:
	return
b:
	q = i(*B(p.Add(a, v(u(d))+62)))
	if q&16 != 0 {
		g = d
		goto g
	}
	Fn53923(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+28))
	g = s
g:
	t = 0
	*B(p.Add(a, v(u(d))+413)) = b(t)
	e = g
	goto c
}
func Fn53142(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, k, l, c, n, o, d, q, e, f, t, g, w, h, x, y i
	var j, z, A, B, r, b, C, D, E, F, G i
	s = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = l0 + 8
	if k == l {
		goto b
	}
	c = k
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if n == 0 {
		goto d
	}
	Fn9018(m, n, 4)
	a = m.M
d:
	o = *I(p.Add(a, v(u(c))+4))
	if o == 0 {
		goto e
	}
	d = o
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		d = q
		goto f
	}
	g = d
g:
	if g != l {
		c = g
		goto c
	}
b:
	Fn57392(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if h == 0 {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515120, 4)))
	Fn58583(m, x, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18515120, 4)))
	Fn58583(m, z, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	r = l0 + 4
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn53181(m, r, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn53181(m, r, D)
	a = m.M
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < E {
		goto k
	}
	F = *I(p.Add(a, v(u(b))+16))
	G = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, F, G&2147483647)
	a = m.M
k:
	Fn9058(m, b)
	a = m.M
j:
	return l0
e:
	e = c
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != t {
		e = f
		goto l
	}
	g = f
	goto g
a:
	m.ExcPending = 0
	m.G0 = s
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	return 0
}
func Fn53297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, n, b, o, q, d, g, h, f, k, r, s, c, t, w, x i
	var y, z, A, C, D, l i
	var E j
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	q = i(*B(p.Add(a, v(u(l0))+8)))
	d = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l1
	g = 24
	h = 65280
	f = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d<<(uint(g)%32) | d&h<<(uint(f)%32) | (i(u(d)>>(uint(f)%32))&h | i(u(d)>>(uint(g)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 57
	*I(p.Add(a, v(u(b))+24)) = 500576
	E = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = E
	k = Fn53750(m, b+16, l2, 4, e, e, b+f, l3, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	if l4 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = k
	}
	c = s + q<<8 + o
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	w = i(*B(p.Add(a, u(c))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	if t|w|x|y|z|A|C|D != 0 {
		l = c
	} else {
		l = 0
	}
	m.G0 = b + 32
	return l
}
func Fn53360(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, b, h, q, j, r, O, P, s, Q, t, w, x, y, z, A i
	var R, B, e, c, C, D, k, E, S, l, F, T, U, V, G, f i
	var d, H, J, n, K, W, o, L, X, Y, Z, g, aa i
	_ = U
	N = m.G0
	b = N - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == q {
		t = h
		goto b
	}
	j = h
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if r == 0 {
		goto d
	}
	O = Fn53361(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9058(m, O)
	a = m.M
d:
	s = j + 4
	if s != q {
		j = s
		goto c
	}
	Q = *I(p.Add(a, u(l0)))
	t = Q
b:
	*I(p.Add(a, v(u(l0))+4)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0 + 88
	w = b + 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		goto e
	}
	Fn14958(m, x, y)
	a = m.M
	z = *I(p.Add(a, u(w)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn9018(m, A, R-A)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l0 + 72
	B = b + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if c == C {
		l = c
		F = e
		goto g
	}
	D = C
h:
	k = D + -84
	Fn53567(m, k)
	a = m.M
	if k != c {
		D = k
		goto h
	}
	E = *I(p.Add(a, u(B)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	l = S
	F = E
g:
	*I(p.Add(a, v(u(e))+4)) = c
	T = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	Fn9018(m, l, T-l)
	a = m.M
f:
	U = Fn8038(m, l0+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 36
	G = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d == H {
		o = d
		L = f
		goto j
	}
	J = H
k:
	n = J + -56
	Fn53547(m, n)
	a = m.M
	if n != d {
		J = n
		goto k
	}
	K = *I(p.Add(a, u(G)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	o = W
	L = K
j:
	*I(p.Add(a, v(u(f))+4)) = d
	X = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn9018(m, o, X-o)
	a = m.M
i:
	Fn53359(m, l0+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto l
	}
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = g
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, g, aa-g)
	a = m.M
m:
	m.G0 = b + 16
	return l0
a:
	return 0
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53406(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, c, w, e, f, h, j, x, l, n, o, q, g, b, y i
	var r, z, A, s, B, C, D, E, F, G, H i
	_ = G
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = t + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 3489)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = Fn53401(m, b, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if r == 0 {
		s = 0
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	s = A
d:
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(B))
	C = base.AtomicLoad32_8u(m, b, i(116))
	if C != 1 {
		goto e
	}
	D = 0
	base.AtomicStore32_8(m, b, i(116), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = H + 1
e:
	return s
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = w + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 2
	if l != 0 {
		goto h
	}
	q = n + l0&63<<(uint(o)%32)
i:
	g = q
	goto b
f:
	h = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if h != 0 {
		goto j
	}
	j = e
k:
	x = *I(p.Add(a, v(u(c))+4))
	l = base.B2i32(j != x)
	goto g
j:
	j = h
	goto k
h:
	q = n + l0&3<<(uint(o)%32) + 256
	goto i
a:
	return 0
}
func Fn53407(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, t, c, w, e, f, h, j, x, l, n, o, q, g, b, y i
	var r, z, A, s, B, C, D, E, F, G, H i
	_ = G
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = t + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 3503)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = Fn53401(m, b, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if r == 0 {
		s = 0
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	s = A
d:
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(B))
	C = base.AtomicLoad32_8u(m, b, i(116))
	if C != 1 {
		goto e
	}
	D = 0
	base.AtomicStore32_8(m, b, i(116), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = H + 1
e:
	return s
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = w + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto f
	}
	l = 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 2
	if l != 0 {
		goto h
	}
	q = n + l0&63<<(uint(o)%32)
i:
	g = q
	goto b
f:
	h = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if h != 0 {
		goto j
	}
	j = e
k:
	x = *I(p.Add(a, v(u(c))+4))
	l = base.B2i32(j != x)
	goto g
j:
	j = h
	goto k
h:
	q = n + l0&3<<(uint(o)%32) + 256
	goto i
a:
	return 0
}
func Fn53491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn53493(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn53492(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn53606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, c, d, e, s, g, t, w, x, y, z, A, C, D, h i
	var k, l, f, n, o i
	var E, F, G, H j
	_ = A
	q = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*B(p.Add(a, v(u(c))+20)) = b(q)
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	if l1 == l2 {
		o = l3
		goto a
	}
	d = l1
	e = l3
b:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d+11)), 0, 1))))
	if s < 0 {
		goto c
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = E
	g = 8
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+g)), 0, 4))) = t
	h = e
d:
	k = 20
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+k)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8))) = H
	l = 28
	f = h + l
	*I(p.Add(a, v(u(c))+28)) = f
	n = d + l
	if n != l2 {
		d = n
		e = f
		goto b
	}
	o = f
a:
	m.G0 = c + 32
	return o
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	Fn7948(m, e, w, x)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		D = *I(p.Add(a, v(u(c))+28))
		h = D
		goto d
	}
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = Fn53608(m, c+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
e:
	return 0
}
func Fn53739(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, h, d, l, n, o, q, r, s, t, w, x i
	var y, z i
	var A j
	_ = x
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 3206
	*I(p.Add(a, v(u(b))+8)) = 513838
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	A = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = A
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	c = g + f*9120 + 32
	Fn52839(m, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = i(*B(p.Add(a, v(u(l0))+21)))
	if u(d+-1) < 2 {
		goto b
	}
	if d == 5 {
		goto b
	}
	if d == 0 {
		goto c
	}
	Fn58989(m, 1434845, 513838, 3208)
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
c:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn53656(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn53652(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(q))
	r = base.AtomicLoad32_8u(m, c, i(28))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, c, i(28), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = y + 1
d:
	m.G0 = b + 16
	return
}
func Fn53743(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, h, l, b, d, n, o, q, r, s, t, w, x, y i
	var e, z, A, C j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if u(c+-1) < 2 {
		goto d
	}
	if c == 5 {
		goto d
	}
	if c == 0 {
		goto f
	}
	Fn58989(m, 1434845, 513838, 3222)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	b = h + l*9120
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8916, 4)))
	if d == g {
		goto b
	}
	n = 0
	o = *I(p.Add(a, k[25]))
	if o == n {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if q != 1 {
		goto e
	}
	e = *J(p.Add(a, v(u(l0))+96))
	if e == 0 {
		goto g
	}
	z = Fn7923(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = j(*U(p.Add(a, k[25])))
	if A*1000000 <= z-e {
		goto c
	}
g:
	C = *J(p.Add(a, v(u(b))+v(k[26])))
	*J(p.Add(a, v(u(b))+v(k[26]))) = C + 1
	return
a:
	return
b:
	return
c:
	Fn53738(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
e:
	s = *I(p.Add(a, v(u(b))+220))
	t = *I(p.Add(a, v(u(b))+240))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if u(d&2147483647) < u(i(u((1024-s)*t)>>12)+w) {
		goto b
	}
	goto c
	goto c
}
func Fn53938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn54018(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn54017(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn54458(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	a := m.M
	var e, t, c, d, w, f, g, h, x, y, z, A i
	var B, b, k, l, n, o, q, r, s j
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 842
	*I(p.Add(a, v(u(c))+8)) = 507366
	B = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = B
	d = Fn53750(m, l0, l1, 2, e, e, c, l3, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 2))))
	h = 8
	if 2 < u((g<<(uint(h)%32)|i(u(g)>>(uint(h)%32))+-17853)&65535) {
		goto b
	}
	b = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 66, 8)))
	k = 56
	l = 65280
	n = 40
	o = 16711680
	q = 24
	r = 4278190080
	s = 8
	if l2 != b<<(uint(k)%64)|b&l<<(uint(n)%64)|(b&o<<(uint(q)%64)|b&r<<(uint(s)%64))|(j(v(b)>>(uint(s)%64))&r|j(v(b)>>(uint(q)%64))&o|(j(v(b)>>(uint(n)%64))&l|j(v(b)>>(uint(k)%64)))) {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 1100, 4)))
	Fn54459(m, d, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn54456(m, d, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn54457(m, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn54552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, c, s, t, h, j, f, w, k, l, g, n, o, q, d i
	var e i
	r = m.G0
	b = r - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = l2
	c = l2 * l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	if l1 != 0 {
		goto d
	}
	Fn58989(m, 1083062, 338697, 73)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	j = c + l2
	f = Fn9060(m, 1, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		e = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + 1
	*I(p.Add(a, v(u(b))+8)) = j + -1
	k = b + 12
	l = b + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if u(g) < u(c) {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	o = (n + l2 + -1) & (0 - l2)
	q = o - n
	if u(g-c) < u(q) {
		goto c
	}
	*I(p.Add(a, u(k))) = o
	*I(p.Add(a, u(l))) = g - q
c:
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		e = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = d - f
	e = d
b:
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = e
	m.G0 = b + 16
	return l0
e:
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
a:
	return 0
}
func Fn54839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var n, o, a, d, f, q, r, s, t, w, x, g, h, k, y, e i
	var z, A, l, C, D, E i
	var F j
	_, _ = q, t
	n = 0
	o = m.G0
	a = o - 32
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l3
	*I(p.Add(c, v(u(a))+24)) = l3
	*B(p.Add(c, v(u(a))+20)) = b(n)
	*I(p.Add(c, v(u(a))+8)) = l0
	*I(p.Add(c, v(u(a))+16)) = a + 28
	*I(p.Add(c, v(u(a))+12)) = a + 24
	if l1 == l2 {
		goto b
	}
	d = l1
	f = l3
c:
	q = Fn54836(m, f, d)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	x = *I(p.Add(c, v(u(a))+28))
	g = 224
	h = x + g
	*I(p.Add(c, v(u(a))+28)) = h
	k = d + g
	if k != l2 {
		d = k
		f = h
		goto c
	}
	y = 1
	*B(p.Add(c, v(u(a))+20)) = b(y)
	e = l1
e:
	Fn54857(m, e)
	c = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	l = e + 224
	if l != l2 {
		e = l
		goto e
	}
	C = i(*B(p.Add(c, v(u(a))+20)))
	if C != 0 {
		goto b
	}
	Fn54847(m, a+8)
	c = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
b:
	m.G0 = a + 32
	return
d:
	s = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = Fn54846(m, a+8)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
a:
	return
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54923(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, w, x, g, y, h, d, z, j, l, n, A, e, c, C i
	var D, f, o, q, r, s, E i
	t = m.G0
	b = t - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	g = w + x*9120
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8912, 4)))
	h = b + 12
	d = Fn58998(m, y, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[27]))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if j != n {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	e = d
e:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if c != A {
		goto f
	}
	s = 0
g:
	m.G0 = b + 16
	return s
h:
	Fn58989(m, 205188, 504076, 305)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if r == 0 {
		goto h
	}
	s = r
	goto g
d:
	f = j
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if o != n {
		f = o
		goto i
	}
	q = f
	goto b
c:
	Fn58989(m, 206880, 504076, 296)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if e == C {
		e = c
		goto e
	}
	q = c
	goto b
}
func Fn55194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55196(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55195(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, o, q, b, f, r, s, t, g, h, w, x, y, z i
	var k, A, C, c, D, E, F, d i
	var G j
	e = m.G0
	Fn55300(m, l0+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if n == 0 {
		goto c
	}
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	*J(p.Add(a, v(u(l0))+128)) = G + 1
c:
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4)))))
	*I(p.Add(a, v(u(l0))+8)) = b
	if b != 10 {
		d = b
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, v(u(l0))+28))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+32))
	g = *I(p.Add(a, v(u(l0))+16))
	h = Fn58297(m, r, s, t, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 33, 1))))
	if z&8 == 0 {
		goto e
	}
	k = 10
	*I(p.Add(a, v(u(l0))+8)) = k
	d = k
b:
	return d
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = *I(p.Add(a, v(u(l0))+32))
	C = *I(p.Add(a, v(u(l0))+28))
	c = Fn55294(m, f, h, A, C, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 1502 {
		d = c
		goto b
	}
	Fn58989(m, 762110, 509275, 292)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
func Fn55305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55307(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55306(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55314(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55313(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55348(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, c, o, d, q, r, s, b, e, t, w, x, y i
	var z, A, C, D, f, g, h, E, F, G i
	j = m.G0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 33, 1))))
	if l&8 != 0 {
		goto b
	}
	Fn58989(m, 1465207, 509275, 1942)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	d = Fn55233(m, o, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	b = s
d:
	if b != r {
		goto e
	}
	e = *I(p.Add(a, v(u(c))+24))
	if e == 0 {
		goto f
	}
	t = Fn55213(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9058(m, t)
	a = m.M
	*I(p.Add(a, v(u(c))+24)) = 0
f:
	if d == 10 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, u(l0)))
	Fn55203(m, x, d, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn55332(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+8))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	return D
g:
	F = 6
	base.AtomicStore32_8(m, l0, i(4), F)
	return 10
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if g == -1 {
		goto h
	}
	h = Fn9118(m, g)
	a = m.M
	if h != 0 {
		goto i
	}
j:
	*I(p.Add(a, v(u(f))+16)) = -1
h:
	b = b + 4
	goto d
i:
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = h
	goto j
c:
	return 0
}
func Fn55380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55382(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55381(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55392(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55391(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55403(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55402(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55418(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn55417(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn55563(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, d, t, k, l, w, n, b, e, o, q, x, f, g, y i
	var h, r, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	s = *I(p.Add(a, v(u(l0))+56))
	if u(s) < u(c) {
		r = 0
		goto b
	}
	d = c + -1
	t = *I(p.Add(a, v(u(l0))+40))
	if u(t) <= u(d) {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+32))
	l = k + i(u(d)>>3)&536870908
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = i(j(w) | j(i(1)<<(uint(d)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = *I(p.Add(a, v(u(l0))+60))
	if u(b) <= u(n) {
		e = n
		goto d
	}
	*I(p.Add(a, v(u(l0))+64)) = b
	e = b
d:
	o = *I(p.Add(a, v(u(l0))+56))
	if u(e) < u(o) {
		goto e
	}
	q = o
f:
	x = *I(p.Add(a, v(u(l0))+40))
	f = b
g:
	g = f + -1
	if u(x) <= u(g) {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(g)>>3)&536870908)), 0, 4)))
	if i(u(y)>>(uint(g)%32))&1 == 0 {
		goto i
	}
	h = f + 1
	*I(p.Add(a, v(u(l0))+60)) = h
	if u(h) <= u(q) {
		f = h
		goto g
	}
i:
	r = c
b:
	return r
h:
	Fn58989(m, 112113, 340753, 261)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 112113, 340753, 261)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = e
	goto f
a:
	return 0
}
func Fn55752(m *base.Module, l0 int32, l1 int32) int32 {
	var z u
	a := m.M
	var A, b, B, o, C, q, D, E, F, g, G, H, e, K, f, d i
	var r, s, t, c, h, w, x, l, y, L, N, O, P, Q, R, S i
	var T, V, W, X, n, Y i
	var Z j
	_, _, _ = N, W, Y
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *I(p.Add(a, base.MemoryEA(m, 0, 14870608, 4)))
	if u(B+-10) <= u(l1) {
		goto c
	}
	o = Fn55753(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		n = o
		goto b
	}
c:
	q = Fn53648(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto d
	}
	E = Fn53650(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
d:
	Fn55754(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 452
	*I(p.Add(a, v(u(b))+8)) = 503253
	Z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = Z
	Fn52839(m, l0+96, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 184, 4)))
	K = *I(p.Add(a, k[28]))
	f = K + -10
	if u(f) <= u(l1) {
		goto e
	}
	d = f*12 + l0 + 9036
	r = f
	s = i(1024) << (uint(f) % 32)
f:
	z++
	if z&8191 == 0 {
		base.SpinRelax()
	}
	t = i(u(s) >> 1)
	c = e + t
	h = r + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 4))) = -251658241
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4))) = w
	x = d + -8
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = l
	if l == w {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4))) = c
g:
	*I(p.Add(a, u(x))) = c
	y = d + -4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if L != 0 {
		goto h
	}
	*I(p.Add(a, u(y))) = c
h:
	N = 0
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	P = O + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(P))
	if u(l1) < u(h) {
		d = d + -12
		r = h
		s = t
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 34, 4))) = -1
	Q = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(96), 4))), u(Q))
	R = base.AtomicLoad32_8u(m, l0, i(124))
	if R != 1 {
		n = e
		goto b
	}
	S = 0
	base.AtomicStore32_8(m, l0, i(124), S)
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn57688(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[24])) = X + 1
	n = e
b:
	Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0+l1*24, i(280), 4))), base.Ui32(i(1))))
	m.G0 = b + 16
	return n
a:
	return 0
}
func Fn55791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, l, n, c, o, q, r, d, s, y, e, z, t, f, w i
	var g, x, h, A i
	var B, C j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(b) {
		goto c
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = B
	h = b + 8
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn55794(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *I(p.Add(a, u(l0)))
	n = b - l
	c = n>>3 + 1
	if 536870912 <= u(c) {
		goto d
	}
	o = k - l
	q = o >> 2
	if u(c) < u(q) {
		goto e
	}
	r = c
f:
	if u(o) < 2147483640 {
		goto g
	}
	d = 536870911
h:
	s = Fn55240(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = s + n
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = C
	z = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	f = z - t
	w = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, w, t, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = s + d<<3
	g = e + 8
	*I(p.Add(a, v(u(l0))+4)) = g
	x = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = w
	if x == 0 {
		h = g
		goto a
	}
	Fn9058(m, x)
	a = m.M
	h = g
	goto a
e:
	r = q
	goto f
g:
	d = r
	goto h
b:
	return
}
func Fn56349(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn56352(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn56351(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn56381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, d, g, h, l, b, n, o, q, r, s, c, t, j, w i
	var k i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if e == 0 {
		goto a
	}
	f = e
b:
	d = *I(p.Add(a, v(u(l0))+256))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = g
	l = *I(p.Add(a, v(u(l0))+260))
	*I(p.Add(a, v(u(l0))+260)) = l + -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, d, 12)
	a = m.M
	if l1 != 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = *I(p.Add(a, v(u(b))+12))
	q = *I(p.Add(a, v(u(b))+8))
	r = *I(p.Add(a, v(u(b))+4))
	if (n-o)>>2 != q-r {
		goto d
	}
c:
	Fn56371(m, l0+112, b, l0+304, l0+320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
f:
	k = f + -1
	if k != 0 {
		f = k
		goto b
	}
a:
	return
d:
	c = Fn9012(m, 12)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0 + 252
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b
		j = *I(p.Add(a, v(u(l0))+252))
		*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = c
		*I(p.Add(a, v(u(l0))+252)) = c
		*I(p.Add(a, u(c))) = j
		w = *I(p.Add(a, v(u(l0))+260))
		*I(p.Add(a, v(u(l0))+260)) = w + 1
		goto f
	}
e:
	return
}
func Fn56408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, d, n, o, q, r, e, f, s, t, g, w, x i
	var h, y, z, A, B, C, c i
	_ = z
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if k != l {
		goto e
	}
	c = 10
a:
	m.G0 = b + 16
	return c
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	d = Fn56406(m, l0, l1, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	Fn56381(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = 1
	base.AtomicStore32_8(m, l0, i(196), q)
	Fn8049(m, l0+216)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if l1|base.B2i32(d != 10) != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+88))
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if f == 0 {
		goto d
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(6288), 4)))))
	if s != 0 {
		c = 12
		goto a
	}
d:
	t = base.AtomicLoad32_8u(m, l0, i(197))
	if t != 1 {
		goto f
	}
	g = l0 + 124
	Fn8039(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	Fn8040(m, g)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = B
		goto a
	}
b:
	return 0
f:
	h = 10
	if l2 != 0 {
		c = h
		goto a
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = Fn56407(m, l0, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = h
	goto a
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, q, b, f, g, c, r, s, t, w, x, y, z, A, e, h i
	var k, C, D, l, E, n i
	var o, F j
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = l4
	*I(p.Add(a, v(u(b))+16)) = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if f == -1 {
		goto a
	}
	g = f
	c = d
d:
	if c != 0 {
		goto e
	}
	r = Fn56766(m, b+16, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = r
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = *I(p.Add(a, v(u(b))+16))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 53, 1))))
	l = C<<8 | D
	if u(h) < u(l) {
		goto a
	}
	*I(p.Add(a, u(l3))) = h - l
	Fn56719(m, b+8, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = o
	n = base.I32_wrap_i64(o)
	if n != -1 {
		g = n
		c = e
		goto d
	}
a:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = F
	m.G0 = b + 32
	return
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if t == g {
		goto f
	}
	w = Fn56766(m, b+16, l2)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = w
		goto c
	}
b:
	return
f:
	y = *I(p.Add(a, v(u(b))+28))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(b))+16)) = z + A
	e = c
	goto c
}
func Fn56794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, f, o, q, r, g, s, t, w, k, d, x, e, y, z i
	var A i
	var C, l, D j
	_ = s
	n = m.G0
	c = n - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	q = *I(p.Add(a, v(u(f))+20))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	g = i(u(r)>>1) & 15
	if g != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(g) % 32) & 130048
		s = 0
		t = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		w = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		k = (t | w<<16) & 131071
		if k != 0 {
			d = k | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
		x = i(u(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(x)
	} else {
		C = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = C
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(l)
	*I(p.Add(a, v(u(c))+16)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	D = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = D
	e = 0
	y = Fn53750(m, c+16, c+8, 2, e, e, c, l2, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		return 0
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 184, 4)))
	m.G0 = c + 32
	return A + base.I32_wrap_i64(j(v(l)>>32))
}
func Fn56925(m *base.Module, l0 int32) {
	a := m.M
	var l, n, e, o, q, r, f, c, g, s, t, w, x, y, z, h i
	var A, C i
	var d j
	_, _, _ = l, q, x
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18517128, 4)))
	e = Fn9060(m, 1, n*40+98552)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, k[29])) = e
	q = Fn56926(m, e, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	c = *I(p.Add(a, k[29]))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98520, 1))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[30]))) = f
	d = 0
	*J(p.Add(a, v(u(c))+v(k[31]))) = d
	g = c + 98552
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 98528, 4))) = g
	*I(p.Add(a, v(u(c))+v(k[32]))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[33]))), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[34]))), 0, 8))) = d
	Fn53123(m, c+98492, 34, 512797, 322)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn57687(m, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[29]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 98544, 4))) = t
	z = i(*B(p.Add(a, k[35])))
	if z != 0 {
		goto b
	}
	h = Fn57584(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, k[36])) = h
	if h != 0 {
		goto b
	}
	Fn58989(m, 408507, 512797, 328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	return
}
func Fn57016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, j, g, k, l, t, n, o, q, c, r, s, w, x, d, e i
	var f, y i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if h&16 == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l1))+44))
	g = *I(p.Add(a, v(u(l1))+24))
	if u(g) <= u(j) {
		k = j
		goto d
	}
	*I(p.Add(a, v(u(l1))+44)) = g
	k = g
d:
	n = k
	o = l1 + 20
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = n - q
	if 2147483640 <= u(c) {
		goto f
	}
	if u(c) < 11 {
		goto g
	}
	r = c | 7
	s = Fn53119(m, l0, r+1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r + -2147483647
	*I(p.Add(a, u(l0))) = s
	*I(p.Add(a, v(u(l0))+4)) = c
	d = s
h:
	if c == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryCopy(m, d, q, c)
	e = d
	f = c
a:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 1))) = b(y)
	return
c:
	if h&8 == 0 {
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(l)
		e = l0
		f = l
		goto a
	}
	t = *I(p.Add(a, v(u(l1))+16))
	n = t
	o = l1 + 8
	goto e
f:
	Fn57059(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	if c != 0 {
		d = l0
		goto h
	}
	e = l0
	f = 0
	goto a
b:
	return
}
func Fn57018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, c, j, e, h, o, q, k, r, f, s, t, w, x i
	var g, y i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	n = base.B2i32(d < 0)
	if d < 0 {
		goto b
	}
	c = d
c:
	if u(l1) <= u(c) {
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+8))
	if d < 0 {
		goto e
	}
	e = 10
f:
	h = l1 - c
	if u(e-c) < u(h) {
		goto g
	}
	k = i(u(j) >> 24)
h:
	r = *I(p.Add(a, u(l0)))
	if base.I32_extend8_s(k) < 0 {
		goto i
	}
	f = l0
j:
	if h == 0 {
		goto k
	}
	base.MemoryFill(m, f+c, i(0), h)
k:
	s = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < s {
		goto l
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	g = f
a:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+l1)), 0, 1))) = b(y)
	return
d:
	if -1 < d {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	w = *I(p.Add(a, u(l0)))
	g = w
	goto a
b:
	c = l
	goto c
g:
	Fn57058(m, l0, e, l1-e, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = c
	q = i(*B(p.Add(a, v(u(l0))+11)))
	k = q
	goto h
e:
	e = j&2147483647 + -1
	goto f
n:
	return
i:
	f = r
	goto j
l:
	t = l1 & 127
	*B(p.Add(a, v(u(l0))+11)) = b(t)
	g = f
	goto a
m:
	x = l1 & 127
	*B(p.Add(a, v(u(l0))+11)) = b(x)
	g = l0
	goto a
}
func Fn57036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn57038(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn57037(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn57073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn54018(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn54017(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn57229(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var f, g, h, c, e, o, b, k, l, q, r, s, t i
	var d, w, n j
	_ = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto a
	}
	g = l0 + 8
	h = g
	c = f
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	o = base.B2i32(u(e) < u(l1))
	if u(e) < u(l1) {
		goto e
	}
	b = c
f:
	if u(e) < u(l1) {
		goto g
	}
	k = 0
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	if l != 0 {
		h = b
		c = l
		goto d
	}
	if b == g {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(q) {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l2
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	if d == 0 {
		goto i
	}
	if v(l2) < 2048 {
		goto b
	}
	w = j(*U(p.Add(a, base.MemoryEA(m, 0, 14870640, 4))))
	if v(l2) < v(w) {
		goto b
	}
	if 9223372036854767613 < v(d+-8192) {
		goto b
	}
	n = l2 + -2048
	if !(v(9223372036854775806-d) <= v(n)) {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = d + n
		return
	}
b:
	Fn58989(m, 116002, 505583, 164)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1083309, 505583, 161)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn58989(m, 1470654, 505583, 154)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = h
	goto f
g:
	k = 4
	goto h
c:
	return
}
func Fn57545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, d, j, n, o, e, q, r, c, s, t, w, f, h, x i
	var g, y i
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 25, 1))))
	if (k<<8|l)&65534 == 17854 {
		goto d
	}
b:
	d = l0 + 4
	if u(l1) < u(d) {
		g = 0
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	e = n<<8 | o
	if u(j) <= u(e) {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	c = q<<8 | r
	if u(c+e) <= u(j) {
		goto f
	}
e:
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 152, 1))) = b(w)
	return s
d:
	Fn58989(m, 1451894, 513326, 388)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return g
f:
	f = d + c
	if u(f) <= u(l1) {
		goto h
	}
	h = 0
i:
	if l2 == 0 {
		g = h
		goto a
	}
	if u(l1) < u(f) {
		g = h
		goto a
	}
	if l3 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	base.MemoryCopy(m, x+e, d, c)
c:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, l2+e, d, c)
j:
	g = f
	goto a
h:
	h = f
	goto i
g:
	return 0
}
func Fn58488(m *base.Module) int32 {
	a := m.M
	var F, G, H, J, K, c, n, o, q, d, L, N, r, s, e, O i
	var P, Q, f, t, w, g, h, R, x, y, z, j, l, A, S, T i
	var B, C, b, D, E, U i
	_ = F
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 14870644, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52830(m, H+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	c = *I(p.Add(a, k[37]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if n == o {
		e = K
		goto c
	}
	q = 0
	d = n
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	r = N + q
	s = d + 4
	if s != o {
		q = r
		d = s
		goto d
	}
	e = r
c:
	Fn52831(m, c+88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, k[38]))
	Fn52827(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *I(p.Add(a, k[38]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if t == w {
		E = e
		goto e
	}
	g = e
	h = t
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if y == z {
		b = g
		goto b
	}
	j = g
	l = y
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(G) <= u(S) {
		b = j
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 56, 4)))
	B = T + j
	C = l + 4
	if C != z {
		j = B
		l = C
		goto g
	}
	b = B
b:
	D = h + 4
	if D != w {
		g = b
		h = D
		goto f
	}
	E = b
e:
	Fn52836(m, f)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return E
	}
a:
	return 0
}
func Fn58607(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, l, n, o, q, c, r, d, s, t, w, x i
	var y i
	var z j
	_, _ = f, x
	e = m.G0
	b = e - 16
	m.G0 = b
	f = base.AtomicFence(m)
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if g == 536870912 {
		goto c
	}
	Fn58989(m, 832267, 503721, 257)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return l0
d:
	x = 0
	y = *I(p.Add(a, k[24]))
	*I(p.Add(a, k[24])) = y + 1
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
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
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 259
	*I(p.Add(a, v(u(b))+8)) = 503721
	z = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = z
	Fn52839(m, 18515164, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn57691(m, l0+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn57691(m, l0+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn58608(m, 18515196, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18515164), 4))), u(c))
	r = base.AtomicLoad32_8u(m, c, i(18515192))
	if r != 1 {
		goto b
	}
	d = 0
	base.AtomicStore32_8(m, d, i(18515192), d)
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18515168, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	return 0
}
func Fn58610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var k u
	a := m.M
	var l, f, b, d, e, n, o, q, r, s, t, w, x, y, z, A i
	var B, c, C i
	var g, D, E j
	_, _, _ = l, s, t
	l = base.AtomicFence(m)
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f < 268435457 {
		goto c
	}
	b = f
d:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	d = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(b), base.Ui32(b+-268435456)))
	if d == b {
		goto e
	}
	if 268435456 < d {
		b = d
		goto d
	}
c:
	e = 0
	if l1 != 0 {
		c = e
		goto a
	}
	n = base.AtomicLoad32_8u(m, l0, i(5))
	if n != 1 {
		c = e
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+376)), 0, 4)))
	if o != r {
		c = e
		goto a
	}
	s = 8
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8)))))
	D = g + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(D))
	if g != 0 {
		goto b
	}
	t = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(268435456))))
b:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = A
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 2))) = h(B)
	c = 1
a:
	return c
f:
	Fn58989(m, 1439722, 503721, 516)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = base.AtomicLoad32_8u(m, l0, i(5))
	if w == 1 {
		goto f
	}
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+376)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), u(y))
	z = base.B2i32(l1 == 0)
	base.AtomicStore32_8(m, l0, i(5), z)
	E = 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(E))
	goto b
g:
	return 0
}
func Fn58725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn58721(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn58720(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn58812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, x, k, l, c, n, o, q, d, r, y, e, z, A, s i
	var f, t, g, w, h, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(j) <= u(b) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x
	h = b + 4
a:
	*I(p.Add(a, v(u(l0))+4)) = h
	return
d:
	Fn58819(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *I(p.Add(a, u(l0)))
	l = b - k
	c = l>>2 + 1
	if 1073741824 <= u(c) {
		goto d
	}
	n = j - k
	o = n >> 1
	if u(c) < u(o) {
		goto e
	}
	q = c
f:
	if u(n) < 2147483644 {
		goto g
	}
	d = 1073741823
h:
	r = Fn58818(m, l0, d, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = r + l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	A = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, u(l0)))
	f = A - s
	t = e - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, t, s, f)
i:
	*I(p.Add(a, v(u(l0))+8)) = r + d<<2
	g = e + 4
	*I(p.Add(a, v(u(l0))+4)) = g
	w = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = t
	if w == 0 {
		h = g
		goto a
	}
	Fn9058(m, w)
	a = m.M
	h = g
	goto a
e:
	q = o
	goto f
g:
	d = q
	goto h
b:
	return
}
func Fn59017(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, g, d, h, k, l, n, o, q, r, s, t, w i
	var x i
	var y, z j
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200404
	Fn15195(m, b+4, l0+8, b+31)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn7949(m, b+4, 0, 1529053, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = c + 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = h
	y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(d))) = 0
	Fn59014(m, l0, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < l {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+16))
	o = *I(p.Add(a, v(u(b))+24))
	Fn9018(m, n, o&2147483647)
	a = m.M
b:
	q = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < q {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+4))
	s = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, s&2147483647)
	a = m.M
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	z = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4))))
	Fn58989(m, 472651, t, z)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn59138(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var t, b, f, g, c, w, x, y, h, k, l, z, d, A, B, n i
	var o, q, e, r, s, C i
	var D j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < t {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = *I(p.Add(a, v(u(l0))+32))
	c = f + g
	if c < 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c <= w {
		k = f
		l = c
		goto a
	}
d:
	x = Fn60656(m, b, c, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto e
	}
	d = 0
f:
	A = *I(p.Add(a, u(l3)))
	if A < 1 {
		goto g
	}
	*I(p.Add(a, u(l3))) = 66321
c:
	return l1
a:
	*I(p.Add(a, v(u(b))+4)) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = z + k<<3
	goto f
e:
	h = *I(p.Add(a, v(u(b))+4))
	k = h
	l = h + g
	goto a
b:
	return 0
g:
	B = *I(p.Add(a, v(u(l0))+32))
	n = B << 3
	o = d - n
	q = 0
	e = q
h:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 8))) = D
	r = e + 8
	if q-n+r != 0 {
		e = r
		goto h
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	*I(p.Add(a, v(u(l0))+232)) = s + -1
	if 1 < s {
		goto i
	}
	Fn59137(m, l0, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = l2
	return d
}
func Fn59461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, A, r, s, h, t, ar, P, Q, R, S, j, T, C, w, D i
	var as, E, F, U, G, b, V, at, e, au, av, aw, W, X, Y, ax i
	var l, n, Z, x, y, f, k, aa, ab, ac, c, ay, ad, ae, d, az i
	var aA, aB, af, ag, ah, aC, o, q, H, ai, J, K, aj, z, ak, g i
	var al, aD, am, an, ao, ap, L, aq, N i
	O = l1 + 1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u(A) < 16 {
		w = O
		D = A
		goto g
	}
	r = l1
	s = O
	h = A
l:
	t = h & 255
	if 31 < u(t) {
		goto m
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if l2 != ar {
		goto h
	}
	P = r + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = h + -17
	Q = 1
	if h&255 != 16 {
		N = Q
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if u(R) < 32 {
		N = Q
		goto d
	}
	return R&1 ^ 3
d:
	return N
h:
	aq = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = aq
	N = aq
	goto d
g:
	if D == 0 {
		goto n
	}
	E = D
	F = w
o:
	U = E + 1
	if E < 5 {
		aa = U
		ab = F
		goto p
	}
	G = U
	b = F
q:
	V = i(u(G) >> 1)
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if at <= l2 {
		goto r
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 192 <= u(e) {
		goto s
	}
	l = e
	n = b + 2
a:
	f = V
	k = n + l
b:
	if 5 < f {
		G = f
		b = k
		goto q
	}
	aa = f
	ab = k
p:
	ac = aa + 1
	c = ab
t:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l2 != ay {
		goto u
	}
	ad = 1
	ae = c + ad
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if d&ad == 0 {
		goto v
	}
	J = ae
	K = 2
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = J
	L = K
j:
	return L
w:
	w = T
	D = C
	goto g
m:
	if h&1 != 0 {
		goto h
	}
	if 162 <= u(t) {
		goto x
	}
	j = s
e:
	T = j + 1
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if 16 <= u(C) {
		r = j
		s = T
		h = C
		goto l
	}
	goto w
x:
	if !(215 < u(t)) {
		j = r + 2
		goto e
	}
	if !(251 < u(t)) {
		j = r + 3
		goto e
	}
	S = 1
	j = s + i(u(h)>>(uint(S)%32))&S + 3
	goto e
n:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	E = as
	F = w + 1
	goto o
r:
	Z = b + 2
	x = G - V
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 192 <= u(y) {
		goto y
	}
	f = x
	k = Z
	goto b
s:
	if !(239 < u(e)) {
		au = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		l = e<<8 | au + -49152
		n = b + 3
		goto a
	}
	if !(253 < u(e)) {
		av = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
		aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
		l = e<<16 | av<<8 | aw + -15728640
		n = b + 4
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	X = i(*B(p.Add(a, v(u(b))+3)))
	Y = i(*B(p.Add(a, v(u(b))+2)))
	if e == 254 {
		l = X<<8 | Y<<16 | W
		n = b + 5
		goto a
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	l = X<<16 | Y<<24 | W<<8 | ax
	n = b + 6
	goto a
y:
	if !(239 < u(y)) {
		f = x
		k = b + 3
		goto b
	}
	if !(253 < u(y)) {
		f = x
		k = b + 4
		goto b
	}
	f = x
	k = Z + y&1 + 3
	goto b
z:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if l2 != aD {
		goto A
	}
	am = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = g + am
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if u(an) < 32 {
		ap = am
		goto k
	}
	L = an&1 ^ 3
	goto j
u:
	aj = c + 2
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 162 <= u(z) {
		goto B
	}
	g = aj
f:
	al = ac + -1
	if 2 < al {
		ac = al
		c = g
		goto t
	}
	goto z
v:
	if 161 < u(d) {
		goto C
	}
	o = c + 2
	q = i(u(d)>>1) + -16
c:
	H = o + q
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if 32 <= u(ai) {
		goto D
	}
	J = H
	K = 1
	goto i
C:
	if !(215 < u(d)) {
		az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		o = c + 3
		q = d<<7 + az + -20736
		goto c
	}
	if !(251 < u(d)) {
		aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		o = c + 4
		q = d<<15 + aA<<8 | aB + -7077888
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	ag = i(*B(p.Add(a, v(u(c))+3)))
	ah = i(*B(p.Add(a, v(u(c))+2)))
	if d == 252 {
		o = c + 5
		q = ag<<8 | ah<<16 | af
		goto c
	}
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	o = c + 6
	q = ag<<16 | ah<<24 | af<<8 | aC
	goto c
D:
	J = H
	K = ai&1 ^ 3
	goto i
B:
	if !(215 < u(z)) {
		g = c + 3
		goto f
	}
	if !(251 < u(z)) {
		g = c + 4
		goto f
	}
	ak = 1
	g = aj + i(u(z)>>(uint(ak)%32))&ak + 3
	goto f
k:
	L = ap
	goto j
A:
	ao = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = ao
	ap = ao
	goto k
}
func Fn59500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, f, b, g, n, o, q, r, s, t, w, c, x, y, z, A i
	var h, B, C, D, E, d i
	var F, G, e, H, K, k j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < l {
		goto a
	}
	f = 1
	if l1 == 0 {
		d = f
		goto c
	}
	b = l0 + 16
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	n = *I(p.Add(a, v(u(l0))+44))
	if n < g {
		goto d
	}
	F = *J(p.Add(a, v(u(l0))+48))
	e = F + base.I64_extend_i32_s(g)
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 4)))
	c = m.T0[w].(func(*base.Module, i, i, i, i) i)(m, b, l1, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, u(l2)))
	if 0 < y {
		goto a
	}
	if c != 0 {
		goto f
	}
	d = 7
c:
	*I(p.Add(a, u(l2))) = d
a:
	return l0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	G = m.T0[q].(func(*base.Module, i) j)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, u(l2)))
	if 0 < s {
		goto a
	}
	e = G
	goto e
b:
	return 0
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = z & -9
	Fn60583(m, b, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+56))
	B = *I(p.Add(a, v(u(l0))+44))
	if B < h {
		goto g
	}
	H = *J(p.Add(a, v(u(l0))+48))
	k = H + base.I64_extend_i32_s(h)
h:
	if k == e {
		goto a
	}
	d = f
	goto c
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	K = m.T0[D].(func(*base.Module, i) j)(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	k = K
	goto h
}
func Fn59699(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, l, n, o, e, b, q, f, r, s, t, w, x, y, c i
	var z, g, A, h i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d < j {
		h = d
		goto e
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18525868), 4)))))
	if l == 2 {
		goto b
	}
	n = Fn60174(m, 18525868)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	e = *I(p.Add(a, u(l0)))
	if 0 < e {
		c = e
		goto c
	}
	b = Fn60392(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	f = 7
	*I(p.Add(a, u(l0))) = f
	r = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18525860, 4))) = r
	c = f
c:
	*I(p.Add(a, base.MemoryEA(m, 0, 18525872, 4))) = c
	Fn60175(m, 18525868)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = *I(p.Add(a, k[39]))
	h = A
e:
	return h
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18525872, 4)))
	if g < 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = g
	goto d
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, 0, 18525860, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11274312
	Fn60173(m, 18526348)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526108, 4))) = 24600
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(18526372), 4)))))
	Fn8040(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	c = y
	goto c
}
func Fn60025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.M
	var h, d, j, k, f, e, l, a, n, o, q, r, g, b i
	h = m.G0
	d = h - 16
	m.G0 = d
	if l3 != 0 {
		goto d
	}
	j = m.T0[l0].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l5, l6, l7)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	b = j
a:
	m.G0 = d + 16
	return b
d:
	if l7 != 0 {
		goto e
	}
	f = d + 12
f:
	e = m.T0[l0].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, l5, l6, f)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if l3 == 2 {
		goto g
	}
	a = 56319
h:
	if a < l2 {
		goto c
	}
	if e < 55295 {
		goto c
	}
	n = *I(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 4)))
	if n != l4 {
		goto i
	}
	if u(a) <= u(e) {
		b = e
		goto a
	}
j:
	o = m.T0[l0].(func(*base.Module, i, i, i, i, i) i)(m, l1, a+1, l5, l6, d+8)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(c, base.MemoryEA(m, v(u(d)), 8, 4)))
	if r == l4 {
		goto k
	}
	g = a
l:
	b = g
	goto a
b:
	return 0
e:
	f = l7
	goto f
c:
	b = e
	goto a
g:
	a = 57343
	goto h
i:
	if l2 < 55296 {
		b = 55295
		goto a
	}
	*I(p.Add(c, u(f))) = l4
	if u(e) <= u(a) {
		goto j
	}
	b = a
	goto a
k:
	g = o
	goto l
}
func Fn60223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, h, s, t, d, e, j, w, k, b, f, l, x, y, z, A i
	var C, g, c, n, o, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if !(r < 1) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
		return
	}
	h = Fn60035(m, 0, 50374, 323567, 24853, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	t = *I(p.Add(a, u(l1)))
	if 0 < t {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	j = 8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if w != 0 {
		goto c
	}
	k = e
d:
	b = d + k&65535
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if 39 < f {
		goto e
	}
	*I(p.Add(a, u(l1))) = 3
	return
b:
	return
a:
	return
e:
	l = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	y = Fn60020(m, l, 2, b+f, x-f, l, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = y
	A = *I(p.Add(a, u(l1)))
	if 0 < A {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = C
	c = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b+20+c)), 0, 4)))
	if g < n {
		goto g
	}
	o = 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8+c)), 0, 4))) = o
	q = c + 4
	if q != 24 {
		g = n
		c = q
		goto f
	}
	goto a
c:
	k = e<<(uint(j)%32) | i(u(e)>>(uint(j)%32))
	goto d
g:
	o = b + g
	goto h
}
func Fn60583(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, g, h j
	var k, l, n, o, q, r, f, s, t, w, x, d, b, y, z, A i
	var B, C, D, E, F, c, G, K i
	_, _ = n, D
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if l1 < e {
		goto c
	}
	g = *J(p.Add(a, v(u(l0))+16))
	if l1 < g {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	n = m.T0[l].(func(*base.Module, i, j, i) i)(m, l0, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+40))
	b = q
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if y <= b {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+b<<1)), 0, 2))))
	if A&64512 != 56320 {
		goto a
	}
	if b != 0 {
		c = b
		goto f
	}
	h = *J(p.Add(a, v(u(l0))+32))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, j, i) i)(m, l0, h, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+40))
	c = F
f:
	if c < 1 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+48))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(G+c<<1+-2)), 0, 2))))
	if K&64512 != 55296 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+40)) = c + -1
a:
	return
d:
	r = *I(p.Add(a, v(u(l0))+28))
	f = base.I32_wrap_i64(l1 - e)
	if f <= r {
		d = f
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, j) i)(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	d = w
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = d
	b = d
	goto e
b:
	return
}
func Fn60813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, b, k, H, J, l, n, K, o, L, N, e, O, q, r i
	var f, g, s, t, h, w, x, y, z, A, C, D, P, d, j, Q i
	var R, E, F i
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = G + 1
	*I(p.Add(a, v(u(l0))+12)) = c
	b = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(k) <= u(c) {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+4))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	d = H + J
b:
	*I(p.Add(a, v(u(l0))+4)) = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	if Q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 48
	R = m.G1
	E = 134
	*I(p.Add(a, base.MemoryEA(m, v(u(R+496)), 0, 4))) = E
	return E
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	n = l + k
	K = base.I32_rem_u_s(n, l)
	o = n - K
	*I(p.Add(a, v(u(l0))+16)) = o
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	N = *I(p.Add(a, v(u(b))+124))
	e = L + N
	if u(o) < u(e) {
		goto d
	}
	*I(p.Add(a, v(u(l0))+16)) = e
	if !(u(c) < u(e)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
		O = m.G1
		q = 137
		*I(p.Add(a, base.MemoryEA(m, v(u(O+496)), 0, 4))) = q
		return q
	}
d:
	r = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, v(u(b))+64))
	if f+-1 < 1 {
		C = c
		D = r
		goto e
	}
	g = c
	s = r
	t = f
	h = f*12 + b + -4
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = base.I32_div_u_s(g, w)
	y = g - x*w
	z = *I(p.Add(a, base.MemoryEA(m, v(u(s+x<<2)), 0, 4)))
	A = t + -1
	if 1 < u(A) {
		g = y
		s = z
		t = A
		h = h + -12
		goto f
	}
	C = y
	D = z
e:
	P = *I(p.Add(a, v(u(b))+72))
	d = D + P*C
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 50
	if j == 0 {
		goto g
	}
	base.MemoryCopy(m, l1, d, j)
g:
	F = 0
	*I(p.Add(a, v(u(l0))+8)) = F
	return F
}
func Fn60989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, c, n, o, g, f, q, h, r, s, t, w, k, x i
	var y, z, A, d i
	var B j
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	if l1 == e {
		d = e
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 528, 4)))
	if o&4 == 0 {
		d = e
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 4))) = g
	*I(p.Add(a, v(u(b))+8)) = g
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 408, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	if u(q) < u(f+7) {
		goto c
	}
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 4))) = h
	r = *I(p.Add(a, v(u(c))+408))
	*I(p.Add(a, v(u(c))+408)) = r + 7
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 720, 8)))
	*J(p.Add(a, v(u(k))+720)) = B + 7
	d = 0
a:
	m.G0 = b + 16
	return d
e:
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+496)), 0, 4)))
	*I(p.Add(a, u(b))) = z
	Fn60820(m, y, 408051, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 1
	goto a
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, c+368, b+8, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	goto d
b:
	return 0
}
func Fn61200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var L u
	a := m.M
	var N, e, O, q, P, Q, R, S, T, V, W, X, r, Y, s, t i
	var Z, w, k, aa, ab, l, ac, c, f, x, ad, y, b, z, ae, af i
	var A, C, ag, g, D, ah, E, F, ai, h, aj, ak, al, am, G, an i
	var ao, ap, j, d, aq, J, n, K, o, ar, as i
	_, _, _ = S, ak, as
	N = m.G0
	e = N - 1120
	m.G0 = e
	switch l1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
a:
	m.G0 = e + 1120
	return
f:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 602, 1))))
	if an != 1 {
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 732, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	j = ao + ap*36
g:
	L++
	if L&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	J = 0
	n = d & 2147483647
	if n == 1 {
		goto h
	}
	K = d + -1
i:
	if n == 2147483647 {
		goto j
	}
	o = K
k:
	ar = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), base.Ui32(d), base.Ui32(o)))
	if d != ar {
		goto g
	}
	if o != 0 {
		goto b
	}
	if aq != 0 {
		goto l
	}
	if -1 < d {
		goto b
	}
l:
	as = Fn9368(m, j, n)
	a = m.M
b:
	goto a
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 412, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = Z + w*68
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if aa&40 != 0 {
		goto m
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 14, 2))))
	h = ab
n:
	if h == 0 {
		goto o
	}
	base.MemoryCopy(m, e, l0, h)
o:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 544, 4)))
	ak = Fn61191(m, s, w, e, h-aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
	goto a
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 602, 1))))
	if P != 1 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 732, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	S = Fn9563(m, Q+R*36, 0)
	a = m.M
	T = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 412, 4)))
	X = *I(p.Add(a, v(u(l2))+4))
	r = W + X*68
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	*I(p.Add(a, v(u(r))+24)) = Y + 1
	goto a
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))))
	if ac != 0 {
		goto q
	}
	E = l
	F = l0
r:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 2))))
	h = F - l0 + ai
	goto n
q:
	c = l
	f = l0
s:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	if x&16 != 0 {
		goto t
	}
	b = f
u:
	if x&41 == 0 {
		goto v
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z == 255 {
		goto w
	}
	A = z
	C = 1
x:
	g = b + C + A
c:
	D = c + 28
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))))
	if ah != 0 {
		c = D
		f = g
		goto s
	}
	E = D
	F = g
	goto r
t:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	y = f + 1
	if ad == 0 {
		g = y
		goto c
	}
	b = y
	goto u
v:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	g = b + ag
	goto c
w:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	A = ae<<8 | af
	C = 3
	goto x
p:
	return
h:
	K = J
	goto i
j:
	o = J
	goto k
}
func Fn62188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, c, q, e, f, g, r, h, s, t, w, x, y, z, A i
	var j, C, l, n, D, E i
	_, _ = t, D
	d = 0
	o = m.G0
	c = o - 1056
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+20)) = l1
	q = *I(p.Add(a, v(u(l0))+36))
	if q < d {
		goto c
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
d:
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4588, 4)))
	*I(p.Add(a, v(u(e))+v(k[40]))) = f + 1
	if f != 0 {
		goto a
	}
	g = 17820884
	r = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if r&15 != 0 {
		goto e
	}
	h = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if s == h {
		goto a
	}
e:
	t = Fn9547(m, g, 0)
	a = m.M
a:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296080, 4)))
	m.T0[w].(func(*base.Module, i, i))(m, l1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+v(k[41])))
	A = *I(p.Add(a, v(u(l0))+v(k[42])))
	if A < 0 {
		goto f
	}
	j = l0 + 211252
g:
	Fn62189(m, l0, y, j, c, 9359917, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4588, 4)))
	*I(p.Add(a, v(u(l))+v(k[40]))) = n + -1
	if n != 1 {
		goto h
	}
	D = Fn9550(m, 17820884)
	a = m.M
h:
	E = 1
	*B(p.Add(a, v(u(l0))+v(k[43]))) = b(E)
	m.G0 = c + 1056
	return 0
c:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto d
b:
	return 0
f:
	j = z
	goto g
}
func Fn62453(m *base.Module) {
	a := m.M
	var f, d, q, g, r, s, h, e, t, w, j, k, b, c, l, n i
	var o i
	_ = q
	f = 0
	for {
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
		if d == 0 {
		} else {
			q = 68
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
			s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
			h = r + s*576
			if u(h) <= u(g) {
			} else {
				e = g
				for {
					t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
					if t&3 != 2 {
					} else {
						w = 0
						j = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
						if j == w {
						} else {
							k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 572, 4)))
							b = k
							for {
								c = 0
								base.AtomicStore32_8(m, b, c, c)
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+4, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+8, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+12, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(c))
								atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(c))
								l = b + 36
								if u(l) < u(k+j*36) {
									b = l
									continue
								}
								break
								break
							}
						}
					}
					n = e + 576
					if u(n) < u(h) {
						e = n
						continue
					}
					break
					break
				}
			}
		}
		o = f + 1
		if o != 128 {
			f = o
			continue
		}
		break
		break
	}
	return
}
func Fn63932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, s, t, w, f, x, g, h, j, y, z, A, k, B, l i
	var C, n, D, o, c, E, q, d, F, r i
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	b = l1 + 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 156, 4)))
	if s == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	w = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	if f != 0 {
		goto b
	}
	g = 0
c:
	if u(g+-1) < u(t) {
		h = 136
		goto d
	}
a:
	h = 128
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = j
	y = *I(p.Add(a, v(u(l1))+156))
	if y == 0 {
		o = b
		c = j
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 164, 4)))
	A = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4)))
	if k != 0 {
		goto f
	}
	l = 0
g:
	C = *I(p.Add(a, v(u(l1))+156))
	if u(l+-1) < u(z) {
		goto h
	}
	n = b
i:
	D = *I(p.Add(a, v(u(l0))+88))
	o = n
	c = D
e:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, l0+24, o, c)
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1272, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = E
	q = l1 + 244
	d = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1120, 4))) = d
	if d == 0 {
		goto k
	}
	base.MemoryCopy(m, l0+96, q, d)
k:
	if e&3 != 2 {
		r = 1
		goto l
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
	r = base.B2i32(e != F)
l:
	return r
b:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1968, 4)))
	g = x
	goto c
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1968, 4)))
	l = B
	goto g
h:
	n = C
	goto i
}
func Fn64080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, E, j i
	_, _ = w, D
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
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297468, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297472, 4)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, c, l0+296444, y, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296440, 4)))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, c, l0+296372, r, 16044356)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	Fn63352(m, c, l0+296112)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return 0
}
func Fn64115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, E, j i
	_, _ = w, D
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
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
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
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto d
	}
c:
	return 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297308, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297312, 4)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, c, l0+296284, y, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296280, 4)))
	s = *I(p.Add(a, u(c)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, c, l0+296212, r, 16044356)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
g:
	Fn63353(m, c, l0+296112)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return 0
}
func Fn64347(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, d, o, f, q, r, h, g i
	var e, l j
	c = Fn9012(m, 1004976)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15055808
	*I(p.Add(a, u(c))) = 11576640
	*I(p.Add(a, v(u(c))+8)) = c + 1004968
	d = c + 24
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544468
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 918440, 1))) = b(f)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 918444, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[44]))) = b(f)
	*B(p.Add(a, v(u(d))+v(k[45]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 921652, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1003264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[46]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[47]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[48]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[49]))), 0, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[50]))), 0, 8))) = e
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = r
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1003324, 8))) = l
	*J(p.Add(a, v(u(c))+v(k[51]))) = 2199023256064
	h = 18399584
	*I(p.Add(a, v(u(c))+v(k[52]))) = h
	*I(p.Add(a, v(u(c))+v(k[53]))) = h
	g = 0
	*I(p.Add(a, v(u(c))+v(k[54]))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003340, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003352, 4))) = g
	*J(p.Add(a, v(u(c))+v(k[55]))) = l
	*I(p.Add(a, v(u(c))+v(k[56]))) = 4192
	*I(p.Add(a, u(d))) = 11544148
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 1))) = b(g)
	base.MemoryFill(m, c+1003360, i(0), i(1616))
	return c
}
func Fn64927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var w u
	a := m.M
	var e, x, b, h, k, l, n, y, z, A, o, q, C, D, E, F i
	var G, H, J, K, L, N, O, d, r, c, P, s, f, t, g, Q i
	var R i
	var S j
	_, _ = N, R
	e = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	h = 17697152
	k = Fn9559(m, h, e)
	a = m.M
	if k != 0 {
		goto d
	}
	l = h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l
	n = 1
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 17697188, 1))))
	if y != 0 {
		d = n
		goto a
	}
	if l2 != 0 {
		goto f
	}
	o = e
	q = 0
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	E = Fn65063(m, l0, o, q, C, D, l4, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E != 0 {
		d = n
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if G != 0 {
		goto h
	}
	d = 0
a:
	if k != 0 {
		goto b
	}
	r = 17697152
i:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, 17697152, 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, 17697152, 4, 4)))
	s = 0
	f = c & 2147483647
	if f == 1 {
		goto j
	}
	t = c + -1
k:
	if f == 2147483647 {
		goto l
	}
	g = t
m:
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(c), base.Ui32(g)))
	if c != Q {
		goto i
	}
	if g != 0 {
		goto b
	}
	if P != 0 {
		goto n
	}
	if -1 < c {
		goto b
	}
n:
	R = Fn9368(m, r, f)
	a = m.M
b:
	m.G0 = b + 16
	return d
d:
	l = e
	goto e
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = *I(p.Add(a, u(l2)))
	o = A
	q = z
	goto g
o:
	d = base.B2i32(J != 0)
	goto a
c:
	L = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn22857(m, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto p
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
p:
	return 0
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	J = Fn22987(m, H, l0, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	goto o
j:
	t = s
	goto k
l:
	g = s
	goto m
}
func Fn65079(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, c, d, l, n, o, e, q, r, s, t, w, x, y i
	var f, z, g i
	var A, B, C j
	_ = w
	h = m.G0
	b = h - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	g = 0
d:
	m.G0 = b + 32
	return g
c:
	k = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 8 < u(d) {
		goto b
	}
	if i(1)<<(uint(d)%32)&278 == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
b:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = A
	B = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(b))+8)) = B
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(b))+16)) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4)))
	if o != 0 {
		goto e
	}
	e = 1736
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = q
	r = Fn65069(m, c, 9, b+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	f = r
h:
	g = f
	goto d
e:
	e = 1164
	goto f
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	if t != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	w = Fn9042(m, i(C))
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
	f = 1
	goto h
i:
	return 0
}
func Fn65104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, c, j, k, l, e, n, d, o, q, f, r, s, t, w, x i
	var y, z, A, C, g i
	_ = w
	h = m.G0
	c = h - 48
	m.G0 = c
	if l0 != 0 {
		e = l0
		goto c
	}
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+384)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 6340, 4)))
	e = l
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<2)), 0, 4)))
	if d != 0 {
		goto d
	}
	g = 1
e:
	m.G0 = c + 48
	return g
a:
	g = 0
	goto e
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = C
	goto a
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 244, 4)))
	f = m.T0[q].(func(*base.Module, i) i)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(f)
	if f != 0 {
		goto a
	}
	base.MemoryFill(m, c+8, i(0), i(40))
	s = *I(p.Add(a, u(d)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 232, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto f
g:
	return 0
}
func Fn65223(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, j, f, k, l, n, E, F, G, o, e, H, g, J, K, L i
	var N, O, b, q, P, r, Q, c, s, R, t, T, d, w, U, x i
	var V, y, h, z, A, C, W, X, Y, Z i
	_ = N
	D = m.G0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if j == 0 {
		goto d
	}
	f = j
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 112, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	m.T0[n].(func(*base.Module, i, i))(m, k, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
b:
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto e
	}
d:
	e = l0 + 12
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if H == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if g == 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	m.T0[K].(func(*base.Module, i))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = Fn8038(m, l0+100)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = l0 + 72
	q = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn65238(m, b, P)
	a = m.M
	r = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = q
	if r == q {
		goto g
	}
	Q = *I(p.Add(a, v(u(b))+4))
	Fn9018(m, r, Q<<2)
	a = m.M
g:
	c = l0 + 52
	s = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn65238(m, c, R)
	a = m.M
	t = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = s
	if t == s {
		goto h
	}
	T = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, t, T<<2)
	a = m.M
h:
	d = l0 + 32
	w = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn65238(m, d, U)
	a = m.M
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = w
	if x == w {
		goto i
	}
	V = *I(p.Add(a, v(u(d))+4))
	Fn9018(m, x, V<<2)
	a = m.M
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if y == 0 {
		goto j
	}
	h = y
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn9018(m, h, 16)
	a = m.M
	if z != 0 {
		h = z
		goto k
	}
j:
	A = *I(p.Add(a, u(e)))
	C = 0
	*I(p.Add(a, u(e))) = C
	if A == C {
		goto l
	}
	W = *I(p.Add(a, v(u(e))+4))
	Fn9018(m, A, W<<2)
	a = m.M
l:
	X = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	return l0
f:
	m.ExcPending = 0
	m.G0 = D
	Fn8954(m)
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
func Fn65558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var o, a, b, j, q, d, e, I, r, s, J, t, K, L, w, x i
	var y, z, A, C, D, k, N, l, n, f, g, O, E, F, G, H i
	var h i
	_ = N
	o = -2
	a = l4 & o
	b = l2 & o
	if u(a) < u(b) {
		goto b
	}
	j = b
c:
	if j == 0 {
		C = l3
		D = l1
		goto d
	}
	q = j
	d = l3
	e = l1
e:
	I = i(*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	r = 8
	s = 1
	J = i(*B(p.Add(c, base.MemoryEA(m, v(u(e+s)), 0, 1))))
	t = I<<(uint(r)%32) | J
	K = i(*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))))
	L = i(*B(p.Add(c, base.MemoryEA(m, v(u(d+s)), 0, 1))))
	w = K<<(uint(r)%32) | L
	if t != w {
		goto f
	}
	x = 2
	y = e + x
	z = d + x
	A = q + -2
	if A != 0 {
		q = A
		d = z
		e = y
		goto e
	}
	C = z
	D = y
d:
	k = 0
	if b == a {
		h = k
		goto a
	}
	N = base.B2i32(u(b) < u(a))
	if u(b) < u(a) {
		goto g
	}
	l = D
h:
	if u(b) < u(a) {
		goto i
	}
	n = l1 + b
j:
	if u(n) <= u(l) {
		h = k
		goto a
	}
	if u(b) < u(a) {
		goto k
	}
	f = 1
l:
	g = l
m:
	O = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if O == 0 {
		goto n
	}
	return f
a:
	return h
f:
	if u(w) < u(t) {
		goto o
	}
	H = -1
p:
	h = H
	goto a
b:
	j = a
	goto c
g:
	l = C
	goto h
i:
	n = l3 + a
	goto j
k:
	f = -1
	goto l
n:
	E = i(*B(p.Add(c, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	if E == 32 {
		goto q
	}
	if u(E) < 32 {
		goto r
	}
	F = f
s:
	return F
q:
	G = g + 2
	if u(G) < u(n) {
		g = G
		goto m
	}
	h = k
	goto a
r:
	F = 0 - f
	goto s
o:
	H = 1
	goto p
}
func Fn65572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, h, j, e, f, k, g, l, n, a i
	if !(u(l2) < u(l3)) {
		return -101
	}
	c = i(*S(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = c & 255
	if !(c < 0) {
		*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		return 1
	}
	if 4294967263 < u(c) {
		goto b
	}
	h = 0
	if u(c) < 4294967234 {
		a = h
		goto a
	}
	if u(l2+2) <= u(l3) {
		goto c
	}
	return -102
a:
	return a
b:
	e = 0
	if 4294967279 < u(c) {
		a = e
		goto a
	}
	if u(l2+3) <= u(l3) {
		goto d
	}
	return -103
c:
	j = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 1, 1))))
	if j&192 != 128 {
		a = h
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = j&63 | d<<6&1984
	return 2
d:
	f = i(*H(p.Add(b, base.MemoryEA(m, v(u(l2)), 1, 2))))
	if f&49344 != 32896 {
		a = e
		goto a
	}
	k = d << 12 & 61440
	g = k | f<<6&4032
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = g | i(u(f)>>8)&63
	if u(g) < 2048 {
		a = e
		goto a
	}
	if u(k) < 57344 {
		goto e
	}
	l = 3
f:
	if 55295 < u(g) {
		goto g
	}
	n = 3
h:
	a = n
	goto a
e:
	l = 0
	goto f
g:
	n = l
	goto h
}
func Fn65586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, l, d, e, f, g, h, j, k, b i
	if u(l2) <= u(l1) {
		goto a
	}
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if -1 < a {
		goto a
	}
	if 4294967263 < u(a) {
		goto c
	}
	if u(a) < 4294967234 {
		goto a
	}
	if u(l2) < u(l1+2) {
		goto a
	}
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if -64 <= l {
		goto a
	}
	b = 2
b:
	return b
a:
	b = 0
	goto b
c:
	d = a & 255
	if 4294967279 < u(a) {
		goto d
	}
	if u(l2) < u(l1+3) {
		goto a
	}
	e = i(*H(p.Add(c, base.MemoryEA(m, v(u(l1)), 1, 2))))
	if e&49344 != 32896 {
		goto a
	}
	f = d << 12 & 61440
	g = f | e<<6&4032
	if u(g) < 2048 {
		goto a
	}
	h = 3
	if u(g) < 55296 {
		b = h
		goto b
	}
	if u(f) < 57344 {
		goto a
	}
	b = h
	goto b
d:
	if u(l2) < u(l1+4) {
		goto a
	}
	j = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j&-1061109512 != -2139062032 {
		goto a
	}
	k = 4
	if 4293918719 < u(d<<18&1835008|j<<(uint(k)%32)&196608+-1114112) {
		b = k
		goto b
	}
	goto a
	goto a
}
func Fn65690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, z, b, A, C, n, D, E, F, G, r, s, H, K, o, q i
	var t, L, d, f, N, w, O, x, c, g, y, P, Q, R, h i
	var e j
	l = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	if u(l1) < 500 {
		h = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	C = base.I32_div_u_s(l1+500, i(1000))
	n = A + C
	*I(p.Add(a, v(u(l0))+24)) = n
	if u(n) < 1000000 {
		h = l
		goto b
	}
	D = base.I32_rem_u_s(n, i(1000000))
	*I(p.Add(a, v(u(l0))+24)) = D
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+4))
	if E|F != 0 {
		r = 1
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+8))
	r = base.B2i32(G != 0)
d:
	if r == 0 {
		goto e
	}
	s = 32
	H = *I(p.Add(a, v(u(l0))+4))
	if H == 0 {
		c = s
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+8))
	if K == 0 {
		c = s
		goto a
	}
	o = 0
	q = *I(p.Add(a, v(u(l0))+4))
	if q == 0 {
		g = o
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+8))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[58]))), 0, 1))))
	if u(t) <= u(L) {
		g = o
		goto c
	}
	d = 2
	if q != d {
		c = d
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	if f&3 != 0 {
		c = d
		goto a
	}
	N = base.I32_rem_u_s(f, i(100))
	if N != 0 {
		x = 1
		goto f
	}
	w = 0
	O = base.I32_rem_u_s(f, i(400))
	x = base.B2i32(f != w) & base.B2i32(O == w)
f:
	if t != 29 {
		c = d
		goto a
	}
	if x == 0 {
		c = d
		goto a
	}
	g = o
c:
	if g != 0 {
		goto g
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = e
	*J(p.Add(a, v(u(b))+72)) = 1
	y = 48
	base.MemoryCopy(m, b, b+y, y)
	P = Fn65708(m, l0, 7, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto h
	}
	if P == 0 {
		h = l
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l2))) = R | 2
g:
	h = 1
b:
	m.G0 = b + 96
	return h
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	g = 1
	goto c
e:
	c = 8
	goto a
h:
	return 0
}
func Fn65941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, g, h, j, k, l, n, t, c, w, x, y, z, o, d i
	var q, r, e, f i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if s == 1 {
		j = l0 + 1
		k = base.I32_clz(j)
		if l2 == 0 {
			e = 7936 - k<<8
			f = 0
		} else {
			l = 31 - k
			n = 8
			e = l<<(uint(n)%32) + i(u(j<<(uint(n)%32))>>(uint(l)%32))
			f = 0
		}
	} else {
		b = l0
		g = -256
		for {
			h = g + 256
			if b == 131072 {
				b = 131071
				g = h
				continue
			}
			break
			break
		}
		if u(b) < 64 {
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 14730240, 1))))
			c = t
		} else {
			c = 50 - base.I32_clz(b)
		}
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14730192, 1))))
		x = *I(p.Add(a, v(u(l1))+44))
		y = *I(p.Add(a, v(u(l1))+4))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y+c<<2)), 0, 4)))
		o = z + 1
		d = base.I32_clz(o)
		if l2 == 0 {
			r = d<<8 + -7936
		} else {
			q = 8
			r = d<<(uint(q)%32) - i(u(o<<(uint(q)%32))>>(uint(31-d)%32)) + -7936
		}
		e = w<<8 + x + r
		f = h
	}
	return e + f
}
func Fn66039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, e, o, c, q, f, r, d, s, g, t, w, h, k i
	var x i
	var y, z j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if n == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = 28732
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	e = 16
	Fn66041(m, l0+e, l1+e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l1))+8))
	if c&3 == 0 {
		goto c
	}
	if c&1 == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+8)) = q | f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&f == 0 {
		g = d
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	g = s
e:
	Fn66129(m, l0+32, r&-4, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	if c&2 == 0 {
		goto f
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = z
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w | c
c:
	h = *I(p.Add(a, v(u(l1))+4))
	if h&1 == 0 {
		goto g
	}
	k = 4
	Fn66281(m, l0+k, h&-2+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn66063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, e, o, c, q, f, r, d, s, g, t, w, h, k i
	var x i
	var y, z j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if n == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = 28733
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	e = 16
	Fn66041(m, l0+e, l1+e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l1))+8))
	if c&3 == 0 {
		goto c
	}
	if c&1 == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+8)) = q | f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&f == 0 {
		g = d
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	g = s
e:
	Fn66129(m, l0+32, r&-4, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	if c&2 == 0 {
		goto f
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = z
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w | c
c:
	h = *I(p.Add(a, v(u(l1))+4))
	if h&1 == 0 {
		goto g
	}
	k = 4
	Fn66281(m, l0+k, h&-2+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn66072(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, y, k, z, l, d, n, e, A, o, B, q, f, r, g i
	var C, c, s, t, D, w, x, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b&7 != 0 {
		j = 0
		if b&1 == j {
			e = j
		} else {
			y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			k = y & -4
			z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
			if l < 0 {
				d = z
			} else {
				d = l
			}
			n = 1
			e = d + i(u((base.I32_clz(d|n)^31)*9+73)>>6) + n
		}
		if b&2 == 0 {
			g = e
		} else {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			o = A & -4
			B = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
			if q < 0 {
				f = B
			} else {
				f = q
			}
			r = 1
			g = e + f + i(u((base.I32_clz(f|r)^31)*9+73)>>6) + r
		}
		if b&4 == 0 {
			c = g
		} else {
			C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			c = i(u((base.I32_clz(C|1)^31)*9+137)>>6) + g
		}
	} else {
		c = 0
	}
	s = *I(p.Add(a, v(u(l0))+4))
	if s&1 == 0 {
		h = c
	} else {
		t = s & -2
		D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
		w = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 15, 1))))
		if w < 0 {
			x = D
		} else {
			x = w
		}
		h = x + c
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(h))
	return h
}
func Fn66085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, e, o, c, q, f, r, d, s, g, t, w, h, k i
	var x i
	var y, z j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if n == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = 28734
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	e = 16
	Fn66041(m, l0+e, l1+e, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, v(u(l1))+8))
	if c&3 == 0 {
		goto c
	}
	if c&1 == 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = 1
	*I(p.Add(a, v(u(l0))+8)) = q | f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d&f == 0 {
		g = d
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d&-2)), 0, 4)))
	g = s
e:
	Fn66129(m, l0+32, r&-4, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	if c&2 == 0 {
		goto f
	}
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = z
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = w | c
c:
	h = *I(p.Add(a, v(u(l1))+4))
	if h&1 == 0 {
		goto g
	}
	k = 4
	Fn66281(m, l0+k, h&-2+k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
a:
	return
}
func Fn66108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, b, h, e i
	var f, d j
	if l1 != 0 {
		goto a
	}
	c = Fn9012(m, 96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = f
	*I(p.Add(a, u(c))) = 14734020
	*I(p.Add(a, v(u(c))+4)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = f
	base.MemoryFill(m, c+8, i(0), i(56))
	*I(p.Add(a, v(u(c))+64)) = 23988312
	return c
a:
	b = Fn66126(m, l1, 96)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = d
		*I(p.Add(a, v(u(b))+48)) = l1
		e = 0
		*I(p.Add(a, v(u(b))+44)) = e
		*J(p.Add(a, v(u(b))+36)) = d
		*I(p.Add(a, v(u(b))+32)) = l1
		*I(p.Add(a, v(u(b))+28)) = e
		*J(p.Add(a, v(u(b))+20)) = d
		*I(p.Add(a, v(u(b))+16)) = l1
		*J(p.Add(a, v(u(b))+8)) = d
		*I(p.Add(a, u(b))) = 14734020
		*I(p.Add(a, v(u(b))+4)) = l1
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = d
		*I(p.Add(a, v(u(b))+64)) = 23988312
		*I(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 4))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = d
		return b
	}
b:
	return 0
}
func Fn66134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var k, b, e, f, l, d, g, n, o, q, h, r, s, j, t, w i
	var c i
	k = m.G0
	b = k - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	c = 14734684
a:
	m.G0 = b + 16
	return c
c:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if e == 0 {
		goto d
	}
	f = l0 + e
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = l | base.I32_wrap_i64(l5)
d:
	d = base.I32_wrap_i64(l3)
	if d == 0 {
		goto e
	}
	if d&7 != 4 {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4))) = d + -1
	c = l1
	goto a
f:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	if g == 0 {
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	o = Fn66224(m, l0+g, l3&4294967295, l1, n, l0+4, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = o
	goto a
g:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h&1 == 0 {
		goto h
	}
	j = h&-2 + 4
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = j
	t = Fn66300(m, l3&4294967295, b+12, l1, l2)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = t
		goto a
	}
b:
	return 0
h:
	r = Fn66135(m, l0+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	j = r
	goto i
}
func Fn66181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, b, C, D, E, F, G, c, h, n, e, H, o, q, r, K i
	var d, L, N, k, s, O, t, P, f, g, w, Q, x, R, y, z i
	var l, S j
	A = m.G0
	b = A - 48
	m.G0 = b
	l = base.I64_extend_i32_u(l2)
	C = Fn25781(m, b+47, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	F = *I(p.Add(a, v(u(l1))+4))
	G = *I(p.Add(a, v(u(l1))+8))
	c = (F + -1) & base.I32_wrap_i64(j(v(base.I64_extend_i32_u(C^G)*-7046029254386353131)>>32))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	n = h & 1
	if h == 0 {
		goto a
	}
	if n != 0 {
		goto a
	}
	e = h
e:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if H != l2 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = e
b:
	m.G0 = b + 48
	return
d:
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = 0
	goto b
a:
	if n == 0 {
		goto c
	}
	q = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = l
	z = 16
	*J(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 8))) = l
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = r
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*J(p.Add(a, v(u(b))+8)) = S
	K = m.G0
	d = K - z
	m.G0 = d
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+c<<2)), 0, 4)))
	k = N + -1
	Fn66262(m, d+q, k, b+q)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if s == r {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = s
	g = O
h:
	if l3 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = g
	*I(p.Add(a, u(l3))) = f
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if f != w {
		goto j
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if g == Q {
		y = 0
		goto k
	}
j:
	x = 24
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f+g&255*x+x)), 0, 4)))
	y = R
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	*I(p.Add(a, u(l0))) = y
	m.G0 = d + 16
	goto b
f:
	o = *I(p.Add(a, u(e)))
	if o != 0 {
		e = o
		goto e
	}
	goto c
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 6, 1))))
	f = t
	g = P
	goto h
}
func Fn66234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, D, E, h, F, k, c, l, n, d, j, G, o, q, e, r i
	var s, f, g, H, t, w, x, y, z, J, K, A, L, N i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(l3) < u(C) {
		h = l3
		goto a
	}
	D = Fn66231(m, l0, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	h = D
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if k < 0 {
		goto c
	}
	c = k
d:
	l = l1 << 3
	n = l | 2
	if 128 <= u(l) {
		goto e
	}
	e = h
	r = n
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(r)
	s = e + 1
	if 128 <= u(c) {
		goto g
	}
	x = s
	y = e
	z = c
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(z)
	J = *I(p.Add(a, u(l2)))
	K = i(*S(p.Add(a, v(u(l2))+11)))
	if K < 0 {
		goto i
	}
	A = l2
j:
	L = Fn66235(m, l0, A, c, y+2)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		return L
	}
b:
	return 0
c:
	c = F
	goto d
e:
	d = n
	j = h
k:
	G = d | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(G)
	o = j + 1
	q = i(u(d) >> 7)
	if 16383 < u(d) {
		d = q
		j = o
		goto k
	}
	e = o
	r = q
	goto f
g:
	f = s
	g = c
l:
	H = g | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
	t = f + 1
	w = i(u(g) >> 7)
	if 16383 < u(g) {
		f = t
		g = w
		goto l
	}
	x = t
	y = f + 0
	z = w
	goto h
i:
	A = J
	goto j
}
func Fn66331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, E, ad, g, o, F, G, H, h, q, ae, K, L, N i
	var O, d, r, e, k, s, P, Q, t, l, R, f, S, af, ag, ah i
	var ai, T, n, U, V, w, x, W, aj, ak i
	var al, X, Y, y, z, Z, A, C, D, aa, am, an j
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = al
	E = c + 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	X = base.I64_extend_i32_u(ad + 20)
	g = c + 16
	o = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Y = base.I64_extend_i32_u(F)
	if v(X) < v(Y) {
		y = X
	} else {
		y = Y
	}
	if v(y) < 128 {
		h = o
	} else {
		z = y
		G = 1
		for {
			H = G + 1
			if 16383 < v(z) {
				z = j(v(z) >> 7)
				G = H
				continue
			}
			break
			break
		}
		h = H
	}
	if u(h+o) <= u(F) {
		Fn66349(m, 58, o, g)
		a = m.M
		ae = *I(p.Add(a, u(g)))
		K = *I(p.Add(a, v(u(g))+4))
		Fn66349(m, 0, h, g)
		a = m.M
		if u(h) < u(K) {
			L = h
		} else {
			L = K
		}
		N = L
		O = ae
	} else {
		q = 0
		*I(p.Add(a, v(u(g))+4)) = q
		N = q
		O = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = N
	*I(p.Add(a, u(E))) = O
	Z = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(c))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = Z
	d = c + 16
	r = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, v(u(c))+4))
	if u(e) < u(k) {
		s = e
	} else {
		s = k
	}
	if u(s) < 128 {
		t = r
	} else {
		A = base.I64_extend_i32_u(s)
		P = 1
		for {
			Q = P + 1
			if 16383 < v(A) {
				A = j(v(A) >> 7)
				P = Q
				continue
			}
			break
			break
		}
		t = Q
	}
	l = t + r
	if u(e) < u(l+k) {
		R = e - l
	} else {
		R = k
	}
	if u(l) <= u(e) {
		f = R
	} else {
		f = k
	}
	S = f + l
	if u(e) < u(S) {
		T = 0
	} else {
		Fn66349(m, 50, r, d)
		a = m.M
		Fn66349(m, base.I64_extend_i32_u(f), t, d)
		a = m.M
		if f == 0 {
		} else {
			af = *I(p.Add(a, u(d)))
			ag = *I(p.Add(a, u(c)))
			base.MemoryCopy(m, af, ag, f)
		}
		ah = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(d))) = ah + f
		ai = *I(p.Add(a, v(u(d))+4))
		T = ai - f
	}
	*I(p.Add(a, v(u(d))+4)) = T
	if base.B2i32(u(S) <= u(e)) == 0 {
		ak = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 15248, 4))) = 0
	} else {
		C = *J(p.Add(a, v(u(c))+8))
		n = base.I32_wrap_i64(C)
		if n == 0 {
		} else {
			U = *I(p.Add(a, v(u(c))+16))
			if u(U) < u(n) {
			} else {
				if v(C) < 4294967296 {
				} else {
					V = base.I32_wrap_i64(j(v(C) >> 32))
					w = n
					D = base.I64_extend_i32_s(U - (n + V))
					x = V
					for {
						if x == 1 {
							aa = 0
						} else {
							aa = 128
						}
						am = aa | D&127
						*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(am)
						W = x + -1
						if W != 0 {
							w = w + 1
							D = j(v(D) >> 7)
							x = W
							continue
						}
						break
						break
					}
				}
			}
		}
		aj = *I(p.Add(a, v(u(l0))+4))
		an = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 15244, 8))) = an
	}
	m.G0 = c + 32
	return
}
func Fn66332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, c, ac, E, ad, g, o, F, G, H, h, q, ae, K, L, N i
	var O, d, r, e, k, s, P, Q, t, l, R, f, S, af, ag, ah i
	var ai, T, n, U, V, w, x, W, aj, ak i
	var al, X, Y, y, z, Z, A, C, D, aa, am, an j
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = al
	E = c + 8
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	X = base.I64_extend_i32_u(ad + 20)
	g = c + 16
	o = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Y = base.I64_extend_i32_u(F)
	if v(X) < v(Y) {
		y = X
	} else {
		y = Y
	}
	if v(y) < 128 {
		h = o
	} else {
		z = y
		G = 1
		for {
			H = G + 1
			if 16383 < v(z) {
				z = j(v(z) >> 7)
				G = H
				continue
			}
			break
			break
		}
		h = H
	}
	if u(h+o) <= u(F) {
		Fn66349(m, 58, o, g)
		a = m.M
		ae = *I(p.Add(a, u(g)))
		K = *I(p.Add(a, v(u(g))+4))
		Fn66349(m, 0, h, g)
		a = m.M
		if u(h) < u(K) {
			L = h
		} else {
			L = K
		}
		N = L
		O = ae
	} else {
		q = 0
		*I(p.Add(a, v(u(g))+4)) = q
		N = q
		O = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = N
	*I(p.Add(a, u(E))) = O
	Z = *J(p.Add(a, u(l1)))
	*J(p.Add(a, u(c))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = Z
	d = c + 16
	r = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, v(u(c))+4))
	if u(e) < u(k) {
		s = e
	} else {
		s = k
	}
	if u(s) < 128 {
		t = r
	} else {
		A = base.I64_extend_i32_u(s)
		P = 1
		for {
			Q = P + 1
			if 16383 < v(A) {
				A = j(v(A) >> 7)
				P = Q
				continue
			}
			break
			break
		}
		t = Q
	}
	l = t + r
	if u(e) < u(l+k) {
		R = e - l
	} else {
		R = k
	}
	if u(l) <= u(e) {
		f = R
	} else {
		f = k
	}
	S = f + l
	if u(e) < u(S) {
		T = 0
	} else {
		Fn66349(m, 10, r, d)
		a = m.M
		Fn66349(m, base.I64_extend_i32_u(f), t, d)
		a = m.M
		if f == 0 {
		} else {
			af = *I(p.Add(a, u(d)))
			ag = *I(p.Add(a, u(c)))
			base.MemoryCopy(m, af, ag, f)
		}
		ah = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(d))) = ah + f
		ai = *I(p.Add(a, v(u(d))+4))
		T = ai - f
	}
	*I(p.Add(a, v(u(d))+4)) = T
	if base.B2i32(u(S) <= u(e)) == 0 {
		ak = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 15248, 4))) = 0
	} else {
		C = *J(p.Add(a, v(u(c))+8))
		n = base.I32_wrap_i64(C)
		if n == 0 {
		} else {
			U = *I(p.Add(a, v(u(c))+16))
			if u(U) < u(n) {
			} else {
				if v(C) < 4294967296 {
				} else {
					V = base.I32_wrap_i64(j(v(C) >> 32))
					w = n
					D = base.I64_extend_i32_s(U - (n + V))
					x = V
					for {
						if x == 1 {
							aa = 0
						} else {
							aa = 128
						}
						am = aa | D&127
						*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(am)
						W = x + -1
						if W != 0 {
							w = w + 1
							D = j(v(D) >> 7)
							x = W
							continue
						}
						break
						break
					}
				}
			}
		}
		aj = *I(p.Add(a, v(u(l0))+4))
		an = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 15244, 8))) = an
	}
	m.G0 = c + 32
	return
}
func Fn66493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, y, f, h, k, l, n, g, z, o, q, r, A, B, C, D i
	var E, F, G, s, b, c, t, d, H, w, x i
	var K j
	e = 0
	y = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = f << 3
	k = *I(p.Add(a, u(l1)))
	if f == e {
		r = e
	} else {
		l = 0
		n = h
		g = k
		for {
			z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
			o = l + z
			q = n + -8
			if q != 0 {
				l = o
				n = q
				g = g + 8
				continue
			}
			break
			break
		}
		r = o
	}
	Fn66133(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		B = i(m.ExcTag)
		K = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = y
		C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
		if -1 < C {
		} else {
			D = *I(p.Add(a, u(l0)))
			E = *I(p.Add(a, v(u(l0))+8))
			Fn9018(m, D, E&2147483647)
			a = m.M
		}
		{
			m.ExcTag = u(B)
			m.ExcVals[0] = v(K)
			m.ExcPending = 1
		}
		return
	}
	if f == 0 {
	} else {
		F = *I(p.Add(a, u(l0)))
		G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
		if G < 0 {
			s = F
		} else {
			s = l0
		}
		b = k
		c = s
		t = h
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
			if d == 0 {
				w = c
			} else {
				if d == 0 {
				} else {
					H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					base.MemoryCopy(m, c, H, d)
				}
				w = c + d
			}
			x = t + -8
			if x != 0 {
				b = b + 8
				c = w
				t = x
				continue
			}
			break
			break
		}
	}
	return
}
func Fn66512(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, x, y, e, z, d, k, b, f, A, l, B, C, D, E, g i
	var n, F, G, H, J, h, o, K, L, N, O, j, q, P, Q, R i
	var S, r, T, U, V, s, t, w i
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if x == 0 {
		b = c
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if y == 0 {
		b = c
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+28))
	if e == 0 {
		b = c
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z != l0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if 90 < d {
		goto d
	}
	switch d + -69 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		b = c
		goto a
	default:
	}
	if d == 42 {
		goto b
	}
	if d == 57 {
		goto b
	}
	b = c
a:
	if b != 0 {
		w = -2
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == 0 {
		g = f
		goto f
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	C = *I(p.Add(a, v(u(l0))+36))
	m.T0[C].(func(*base.Module, i, i))(m, B, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+28))
	g = E
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 4)))
	if n == 0 {
		h = g
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	G = *I(p.Add(a, v(u(l0))+36))
	m.T0[G].(func(*base.Module, i, i))(m, F, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, v(u(l0))+28))
	h = J
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	if o == 0 {
		j = h
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	L = *I(p.Add(a, v(u(l0))+36))
	m.T0[L].(func(*base.Module, i, i))(m, K, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, v(u(l0))+28))
	j = O
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 56, 4)))
	if q == 0 {
		r = j
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Q = *I(p.Add(a, v(u(l0))+36))
	m.T0[Q].(func(*base.Module, i, i))(m, P, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	S = *I(p.Add(a, v(u(l0))+28))
	r = S
i:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	U = *I(p.Add(a, v(u(l0))+36))
	m.T0[U].(func(*base.Module, i, i))(m, T, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	s = 0
	*I(p.Add(a, v(u(l0))+28)) = s
	if A == 113 {
		goto j
	}
	t = s
k:
	w = t
e:
	return w
b:
	b = 0
	goto a
d:
	k = d + -91
	if 22 < u(k) {
		goto l
	}
	if i(1)<<(uint(k)%32)&4198401 != 0 {
		goto b
	}
l:
	if d != 666 {
		b = c
		goto a
	}
	goto b
c:
	return 0
j:
	t = -3
	goto k
}
