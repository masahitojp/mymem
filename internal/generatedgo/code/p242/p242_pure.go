package p242

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p241"
	"sync/atomic"
	p "unsafe"
)

func Fn1132(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, z, l, A, f, n, C, D, o, q, r, b, d, g, s i
	var t, E, F, G, H, w, J, x, y, h, j, K, e i
	if l1 == 0 {
		goto i
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if l2 == 0 {
		goto j
	}
	if c == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if k == 0 {
		goto b
	}
	m.T0[k].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	return
e:
	Fn1073(m, j, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto c
d:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = y
	goto d
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	x = w
	y = J
	goto f
h:
	s = -1
	switch g + s {
	case 0:
		goto k
	case 1, 2, 3:
		h = b
		j = d
		goto e
	case 4:
		e = b
		goto c
	case 5:
		goto l
	default:
	}
	if g != -4 {
		h = b
		j = d
		goto e
	}
	t = 0
	Fn1132(m, b, t, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn3734(m, F, 529525, 204)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = b
	goto c
b:
	D = i(*B(p.Add(a, u(l1))))
	if D != 5 {
		goto m
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto d
	}
	h = l0
	j = o
	goto e
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if n == 0 {
		goto d
	}
	C = *I(p.Add(a, u(f)))
	b = f + 4
	d = n
	g = C
	goto h
j:
	if c == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == 0 {
		goto b
	}
	m.T0[l].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
m:
	q = *I(p.Add(a, v(u(l1))+4))
	if q == 1 {
		w = l0
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if r == 0 {
		goto d
	}
	b = l0
	d = r
	g = q
	goto h
k:
	if l1 == 0 {
		x = b
		y = s
		goto f
	}
	w = b
	goto g
l:
	Fn1109(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = b
	goto c
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, l, n, e, o, q, f, c, r, s, g, t, w, h, x, b i
	var y, j, z, A, B, C, k, D i
	if l2 == 0 {
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if d != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 527305, 35, 389928)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 124, e, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if q == 0 {
		goto b
	}
	f = *I(p.Add(a, v(u(d))+16))
	if f == 0 {
		goto b
	}
	c = Fn4136(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	g = 0
h:
	if g != 0 {
		goto i
	}
f:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527305, 45, 389928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 167, h, h)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
c:
	return 1
b:
	b = Fn1070(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	goto c
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = s
	goto h
j:
	j = Fn1889(m, l2, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = j
	if 0 < j {
		goto k
	}
	Fn1071(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 527305, 59, 389928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 16, 524304, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	goto c
}
func Fn1882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, o, q, e, r, s, t, w, f, x, b, y, g, c, z i
	var A, h, B, C, D, j, E, k, F, G, l i
	if l1 != 0 {
		goto d
	}
	d = Fn1875(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 532309, 466, 118980)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 524301, e, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if y != 1 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+16))
	if g == 0 {
		goto c
	}
	c = Fn4136(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	h = 0
h:
	if h != 0 {
		goto i
	}
f:
	Fn1109(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 532309, 490, 118980)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 16, 167, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Fn1876(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
j:
	return l
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch s {
	case 0:
		goto k
	case 1:
		goto l
	default:
		b = l1
		goto b
	}
a:
	return 0
l:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		b = l1
		goto b
	}
	Fn1871(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	b = l1
	goto b
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn1109(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	b = l1
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 1
	k = Fn1881(m, l0, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = k
	if k != 0 {
		l = b
		goto j
	}
	goto c
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	*I(p.Add(a, u(b))) = 0
	return b
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	h = A
	goto h
}
func Fn1970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, l, C, n, D, o, g, E, b, q, F, e, r, G, c i
	var H, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, d, s, ag, t, ah, h, w, x, y i
	var j, k, ai, aj, z, ak, f i
	A = Fn2069(m, l0, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		f = 1
		goto c
	}
	l = -1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if C == 0 {
		f = l
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	o = *I(p.Add(a, v(u(n))+128))
	if l2 != 0 {
		b = l2
		q = 0
		goto f
	}
	g = Fn1417(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		f = l
		goto c
	}
	b = g
	q = g
f:
	Fn1421(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = -1
	r = Fn1423(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn1423(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	J = *I(p.Add(a, v(u(l1))+8))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	L = Fn1938(m, c, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		d = e
		goto b
	}
	O = *I(p.Add(a, v(u(l1))+8))
	P = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, c, O, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = e
		goto b
	}
	R = *I(p.Add(a, v(u(l1))+12))
	S = Fn1938(m, c, c, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = e
		goto b
	}
	U = *I(p.Add(a, v(u(l1))+8))
	V = m.T0[o].(func(*base.Module, i, i, i, i, i) i)(m, l0, c, c, U, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = e
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Y = Fn1938(m, c, c, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = e
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+12))
	ab = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l0, r, aa, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		d = e
		goto b
	}
	ad = Fn1938(m, c, c, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		d = e
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = base.B2i32(af == 0)
b:
	if b == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if s == 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+36)) = s + -1
h:
	Fn1420(m, q)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = d
c:
	return f
a:
	return 0
d:
	goto h
g:
	ag = *I(p.Add(a, v(u(b))+24))
	t = ag + -1
	*I(p.Add(a, v(u(b))+24)) = t
	ah = *I(p.Add(a, v(u(b))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ah+t<<2)), 0, 4)))
	w = *I(p.Add(a, v(u(b))+32))
	if u(w) <= u(h) {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+12))
	y = h - w
	*I(p.Add(a, v(u(b))+12)) = x + y
	j = y
	k = (x + -1) & 15
i:
	if j == 0 {
		goto e
	}
	if k != 0 {
		goto j
	}
	ai = *I(p.Add(a, v(u(b))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = aj
	z = 15
k:
	j = j + 1
	k = z
	goto i
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = h
	goto d
j:
	z = k + -1
	goto k
}
func Fn2187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, g, C, n, o, q, e, k, r, s, t, w, x, D i
	var y, h, l, E, F, G, z, H, A, I i
	c = 0
c:
	if c != 256 {
		goto d
	}
	f = 255
	d = 0
e:
	if d == 256 {
		goto f
	}
	g = l0 + d
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if C == 0 {
		goto a
	}
	n = 6
	if u(f) < u(n) {
		goto g
	}
	o = n
h:
	q = 1
	e = q
	k = d
i:
	if e == o+q {
		goto a
	}
	r = l0 + (e + d)
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if s == 0 {
		goto b
	}
	t = s << (uint(e) % 32)
	w = i(*S(p.Add(a, u(g))))
	x = i(j(t) + j(w))
	if 15 < x {
		goto j
	}
	D = 0
	*B(p.Add(a, u(r))) = b(D)
	*B(p.Add(a, u(g))) = b(x)
b:
	z = 1
	e = e + z
	k = k + z
	goto i
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+i(u(c)>>3))), 0, 1))))
	A = 1
	I = i(u(H)>>(uint(c&7)%32)) & A
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(I)
	c = c + A
	goto c
a:
	f = f + -1
	d = d + 1
	goto e
f:
	return
g:
	o = f
	goto h
j:
	y = w - t
	if y < -15 {
		goto a
	}
	*B(p.Add(a, u(g))) = b(y)
	h = k
k:
	if h == 255 {
		goto b
	}
	l = l0 + 1 + h
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if E == 0 {
		F = 1
		*B(p.Add(a, u(l))) = b(F)
		goto b
	}
	G = 0
	*B(p.Add(a, u(l))) = b(G)
	h = h + 1
	goto k
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, d, g, h i
	var q, k, r, s, t, l, w, x, y, n, z, A, o, C, D j
	b = 0
	for {
		if b == 64 {
			break
		}
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8)))
		if b == 32 {
			k = 144115188075855868
		} else {
			k = 144115188075855870
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 8))) = q + k - r
		b = b + 8
		continue
		break
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	l = j(v(t) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = s + l
	c = 0
	for {
		if c == -56 {
			break
		}
		e = l0 + c
		f = e + 56
		w = j(*B(p.Add(a, base.MemoryEA(m, v(u(e+55)), 0, 1))))
		x = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		*J(p.Add(a, u(f))) = w + x&72057594037927935
		c = c + -8
		continue
		break
	}
	y = *J(p.Add(a, u(l0)))
	n = y&72057594037927935 + l
	*J(p.Add(a, u(l0))) = n
	z = *J(p.Add(a, v(u(l0))+32))
	A = *J(p.Add(a, v(u(l0))+56))
	o = j(v(A) >> 56)
	*J(p.Add(a, v(u(l0))+32)) = z + o
	d = 0
	for {
		if d == -56 {
			break
		}
		g = l0 + d
		h = g + 56
		C = j(*B(p.Add(a, base.MemoryEA(m, v(u(g+55)), 0, 1))))
		D = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, u(h))) = C + D&72057594037927935
		d = d + -8
		continue
		break
	}
	*J(p.Add(a, u(l0))) = n&72057594037927935 + o
	return
}
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, d, e, g, l, n, y, z, o, A, q, C, h, r, D i
	var j, E, F, s, G, t, k, w, H, J, x, K, L i
	c = l0
	f = l3
	d = 0
b:
	e = f
c:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if g == 0 {
		goto d
	}
	l = e + 1
	if g == l4 {
		e = l
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if n != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 524048, 226, 250760)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 15, 103, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
d:
	if l2 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
f:
	return 1
e:
	q = (n + -48) & 255
	if 54 < u(q) {
		h = -1
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 9514244, 4)))
	h = C
g:
	r = (g + -48) & 255
	if 54 < u(r) {
		j = -1
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2)), 9514244, 4)))
	j = D
h:
	if h < 0 {
		goto i
	}
	if -1 < j {
		goto j
	}
i:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 524048, 232, 250760)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 15, 102, s, s)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return 0
	}
a:
	return 0
j:
	t = e + 2
	k = d + 1
	w = 0
	if c == w {
		c = w
		f = t
		d = k
		goto b
	}
	if u(k) <= u(l1) {
		goto k
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 524048, 238, 250760)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 15, 116, x, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
k:
	L = j<<4 | h
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(L)
	c = c + 1
	f = t
	d = k
	goto b
}
func Fn4006(m *base.Module, l0 int32) {
	a := m.M
	var B, b, C, c, f, o, D, q, g, E, h, d, k, r, F, s i
	var G, e, l, t, H, w, K, x, y, n, z, L i
	var N, O, P, Q, R, S, A, T, U j
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if C != 0 {
		c = b + 12
		f = *I(p.Add(a, u(l0)))
		o = 0
		if f == o {
			q = o
		} else {
			D = Fn9478(m, f)
			a = m.M
			q = D
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
		*I(p.Add(a, v(u(c))+12)) = q
		*I(p.Add(a, v(u(c))+8)) = f
		*I(p.Add(a, v(u(c))+4)) = 4
		*I(p.Add(a, u(c))) = 383724
		g = b + 28
		E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = E
		h = b + 20
		N = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = N
		O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = O
		d = b + 12
		k = *I(p.Add(a, v(u(l0))+4))
		r = 0
		if k == r {
			s = r
		} else {
			F = Fn9478(m, k)
			a = m.M
			s = F
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
		*I(p.Add(a, v(u(d))+12)) = s
		*I(p.Add(a, v(u(d))+8)) = k
		*I(p.Add(a, v(u(d))+4)) = 4
		*I(p.Add(a, u(d))) = 389974
		G = *I(p.Add(a, u(g)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = G
		P = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = P
		Q = *J(p.Add(a, v(u(b))+12))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = Q
		e = b + 12
		l = *I(p.Add(a, v(u(l0))+8))
		t = 0
		if l == t {
			w = t
		} else {
			H = Fn9478(m, l)
			a = m.M
			w = H
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
		*I(p.Add(a, v(u(e))+12)) = w
		*I(p.Add(a, v(u(e))+8)) = l
		*I(p.Add(a, v(u(e))+4)) = 4
		*I(p.Add(a, u(e))) = 498058
		K = *I(p.Add(a, u(g)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = K
		R = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = R
		S = *J(p.Add(a, v(u(b))+12))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = S
		x = 3
	} else {
		x = 0
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = A
	y = 20
	n = l0 + x*y
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = T
	z = 32
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n+z)), 0, 4))) = L
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+24)), 0, 8))) = U
	m.G0 = b + z
	return
}
func Fn4011(m *base.Module, l0 int32) {
	var t u
	a := m.M
	var w, h, x, y, k, e, z, A, B, C, D, E, f, d, b, c i
	var F, l, G, n, H, o, J, q, K, r, L, N, s, g, O i
	var P, Q j
	_, _, _, _, _ = B, D, J, P, Q
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn3502(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = Fn9536(m, y)
	a = m.M
	if k != 0 {
		f = k
		goto c
	}
	e = Fn3731(m, 120, 530620, 318)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	A = *I(p.Add(a, u(h)))
	B = Fn9568(m, A, e)
	a = m.M
	C = *I(p.Add(a, v(u(l0))+4))
	D = Fn3725(m, 0, C, 1186)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = e
c:
	d = 0
	b = f
	c = -1
e:
	if d == 10 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if F != l0 {
		goto f
	}
	l = b + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = G + 1
	return
d:
	Fn3552(m, 878695, 530620, 319)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	t++
	if t&16383 == 0 {
		base.SpinRelax()
	}
	J = 20
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = q << 3
	P = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, K+r, i(0), 8))), base.Ui64(j(1))))
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	N = *I(p.Add(a, v(u(l0))+8))
	s = N + r
	if q == L {
		goto g
	}
	Q = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), base.Ui64(j(1))))
	goto b
f:
	if c == -1 {
		goto h
	}
	n = c
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if H != 0 {
		goto j
	}
	o = n
k:
	d = d + 1
	b = b + 12
	c = o
	goto e
h:
	n = d
	goto i
j:
	o = c
	goto k
g:
	g = f + c*12
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l0
	*I(p.Add(a, v(u(g))+4)) = 1
	*I(p.Add(a, u(g))) = s
	return
}
func Fn4169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, w, c, n, x, y, z, o, A, B, C, D, q, E, r, s i
	var d, F, h, j, G, H, J, e, f, K, L, l, N, t, O, b i
	_ = L
	g = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	if l0 == g {
		b = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	n = Fn4146(m, c+4, 9580736, 68, 12, 1214)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		l = n
		goto d
	}
	y = Fn4171(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		b = g
		goto b
	}
	if l3 == 0 {
		goto e
	}
	o = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17638436, 4)))
	B = Fn9558(m, A)
	a = m.M
	if B == o {
		goto e
	}
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 528705, 82, 140660)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 8, 786703, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = o
b:
	m.G0 = c + 16
	return b
d:
	if l1 == 0 {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = N
g:
	t = 1
	if l2 == 0 {
		b = t
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = O
	b = t
	goto b
a:
	return 0
e:
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17638444, 4)))
	if s == r {
		f = r
		goto f
	}
	d = Fn4789(m, s, c+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d < 0 {
		f = 0
		goto f
	}
	h = 0
	j = *I(p.Add(a, k[0]))
	if j == h {
		e = h
		goto c
	}
	if d < 0 {
		e = h
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if G <= d {
		e = 0
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H+d<<2)), 0, 4)))
	e = J
c:
	f = e
f:
	if l3 != 0 {
		K = *I(p.Add(a, k[1]))
		L = Fn9562(m, K)
		a = m.M
	}
	if f != 0 {
		l = f
		goto d
	}
	b = 0
	goto b
}
func Fn4510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, j, w, k, x, l, e, c, y, f, z, A, B i
	var C, D, n, o, q, g, E, F, h, d i
	r = m.G0
	b = r - 32
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 526336, 242, 485902)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 36, 105, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 32
	return d
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, v(u(l0))+28))
	l = k - x
	if u(k) < u(l) {
		goto d
	}
	e = l
e:
	c = i(u(e*l1+7) >> 3)
	y = *I(p.Add(a, v(u(l0))+20))
	f = *I(p.Add(a, v(u(l0))+4))
	if u(c) <= u(y-f) {
		goto f
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 526336, 250, 485902)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+20))
	C = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = c
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = l1
	Fn2574(m, 36, 125, 44595, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = 0
		goto b
	}
a:
	return 0
f:
	n = *I(p.Add(a, v(u(l0))+16))
	o = n - f
	if u(o) < u(c) {
		goto g
	}
	q = o
h:
	if u(f) < u(n) {
		goto i
	}
	g = c
j:
	E = Fn4511(m, l0, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = g
		goto b
	}
	h = 0
	*I(p.Add(a, v(u(l0))+20)) = h
	*I(p.Add(a, v(u(l0))+4)) = h
	d = h
	goto b
d:
	e = 0
	goto e
g:
	q = c
	goto h
i:
	g = q
	goto j
}
func Fn4687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, x, d, y, e, z, A, b, B, C, f, D, g, E, F, G i
	var h, H, J, K, o, j, k, q, r, s, t, w, L, N, O, l i
	var P, Q, R, n, S i
	_ = P
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if x != 0 {
		goto f
	}
	d = Fn1365(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d
	e = 0
	if d == e {
		n = e
		goto b
	}
	z = Fn1373(m, d, 65537)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		n = e
		goto b
	}
f:
	b = Fn4600(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+48))
	if C != 0 {
		goto g
	}
	g = 0
h:
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	G = *I(p.Add(a, v(u(c))+4))
	h = Fn4598(m, b, E, F, G, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn1411(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h < 1 {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+64))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if o != 912 {
		l = o
		goto d
	}
	j = *I(p.Add(a, v(u(l0))+80))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 32, 4)))
	q = *I(p.Add(a, v(u(j))+24))
	r = *I(p.Add(a, v(u(j))+28))
	if q|r != 0 {
		s = r
		goto j
	}
	if k == -2 {
		l = 912
		goto d
	}
	s = 0
j:
	if k == -2 {
		goto k
	}
	t = k
l:
	w = Fn4517(m, q, s, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = w
	if w == 0 {
		goto e
	}
	N = *I(p.Add(a, v(u(l0))+64))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	l = O
d:
	P = Fn3238(m, l1, l, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return h
c:
	return 0
e:
	Fn4602(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
b:
	return n
a:
	return 0
g:
	f = Fn1410(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	Fn1413(m, f, 988, l0)
	a = m.M
	g = f
	goto h
i:
	Fn4602(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = h
	goto b
k:
	t = 0
	goto l
}
func Fn5237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, c, G, g, h, d, f, H, J, K, b, j, k, l, n i
	var o, q, r, L, N, O, s, t, w, x, y, z, A, P, Q, R i
	var C, S, T, U, V, W, D, X, Y, E i
	_ = T
	if l2 != 0 {
		goto g
	}
	e = -1
h:
	c = Fn4781(m, 0, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	g = 0
	if g < e {
		goto j
	}
	h = g
k:
	d = 0
l:
	if h == d {
		E = c
		goto m
	}
	f = 0
	if l2 == f {
		b = f
		goto c
	}
	if d < 0 {
		b = f
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if H <= d {
		b = 0
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+d<<2)), 0, 4)))
	b = K
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = 310254
	l = Fn9478(m, k)
	a = m.M
	n = Fn9481(m, j, k, l)
	a = m.M
	if n != 0 {
		q = n
		goto n
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+l)), 0, 1))))
	q = base.B2i32(o != 46) & base.B2i32(o != 0)
n:
	if q != 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if r == 0 {
		goto d
	}
	L = Fn9471(m, r, 23421)
	a = m.M
	if L != 0 {
		goto d
	}
	N = Fn5238(m, l1, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
f:
	Fn4796(m, c, 1449)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	E = 0
m:
	return E
i:
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 525485, 388, 84775)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 34, 524303, D, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return 0
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	e = F
	goto h
a:
	return 0
j:
	h = e
	goto k
b:
	d = d + 1
	goto l
d:
	s = *I(p.Add(a, v(u(b))+4))
	t = 310254
	w = Fn9478(m, t)
	a = m.M
	x = Fn9481(m, s, t, w)
	a = m.M
	if x != 0 {
		z = x
		goto o
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+w)), 0, 1))))
	z = base.B2i32(y != 46) & base.B2i32(y != 0)
o:
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if A == 0 {
		goto e
	}
	P = Fn9471(m, A, 367889)
	a = m.M
	if P != 0 {
		goto e
	}
	Q = Fn5238(m, l1, c, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	goto b
e:
	C = Fn5239(m, l0, l1, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	T = Fn4792(m, c, C)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, d, e, f, h, n, j, o, k, g, q, r, s, t i
	var w, x, y, z, A, C, D i
	_, _ = r, z
	l = m.G0
	b = l - 96
	m.G0 = b
	if l1 == 4 {
		goto c
	}
	if l1 != 16 {
		goto d
	}
	c = l0
	d = 8
	e = 40
	f = b + 48
	h = 0
e:
	if d == 0 {
		goto a
	}
	if h < 0 {
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = n<<8 | o
	if u(j) < u(d) {
		goto f
	}
	k = 763978
g:
	g = Fn1308(m, f, e, k, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = c + 2
	d = d + -1
	e = e - g
	f = f + g
	h = g
	goto e
a:
	C = Fn3747(m, b+48, 526028, 1087)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	m.G0 = b + 96
	return C
c:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = y
	*I(p.Add(a, v(u(b))+24)) = x
	*I(p.Add(a, v(u(b))+20)) = w
	*I(p.Add(a, v(u(b))+16)) = t
	z = Fn1308(m, b+48, 40, 494107, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l1
	r = Fn1308(m, b+48, 40, 1017783, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
f:
	k = 1028296
	goto g
b:
	return 0
}
func Fn5389(m *base.Module) int32 {
	a := m.M
	var b, l, f, n, e, g, o, h, q, r, s, j, t, c, d, w i
	var x, k, y, z, A, B, C, D, E, F, G, H, J i
	b = Fn3731(m, 80, 521849, 184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	f = Fn4783(m, 1633)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f
	e = 524303
	if f != 0 {
		goto c
	}
	c = 189
	d = e
b:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 521849, c, 41924)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 11, d, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn5522(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+4))
	Fn4778(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+8))
	Fn4778(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	Fn4029(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn3734(m, b, 521849, 222)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return 0
	}
a:
	return 0
d:
	J = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(72), 4))), u(J))
	return b
c:
	*I(p.Add(a, u(b))) = 1
	g = Fn4780(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	if g == 0 {
		c = 194
		d = e
		goto b
	}
	h = Fn5521(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	if h == 0 {
		c = 199
		d = 524299
		goto b
	}
	r = Fn3573(m, 4, b, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		c = 203
		d = e
		goto b
	}
	j = Fn4025(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = j
	if j != 0 {
		goto d
	}
	c = 209
	d = e
	goto b
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, j, k, l, n, o, q, r, d, s, f, t, w, x, y i
	var z, A, e, B, C, D, E, F, G, g, H, J, K, L, c i
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if j != 0 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn5704(m, k, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 16
	return c
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if o != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 528414, 208, 23280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 187, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = d
		goto b
	}
a:
	return 0
d:
	f = 0
	t = Fn7337(m, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		c = f
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	y = *I(p.Add(a, v(u(b))+8))
	if u(x) <= u(y) {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 528414, 218, 23280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 194, e, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = e
	goto b
e:
	C = Fn7338(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		c = f
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+24))
	F = *I(p.Add(a, v(u(l0))+48))
	if 0 < l2 {
		g = l2
		goto f
	}
	G = *I(p.Add(a, v(u(l0))+64))
	g = G
f:
	H = m.T0[F].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, E, l1, g, l3, l4, l5, b+12, 4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn7339(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = H
	goto b
}
func Fn8103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, e, w, x, f, y, z, A, C, c i
	var D, g, E, h, F, G, H, J, K, L, N, O, k, d, P, Q i
	var l, R, S i
	var T, U j
	_, _ = o, A
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	o = Fn8096(m, b+15, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if r != 1 {
		d = 4
		goto b
	}
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = f
	if f == l2 {
		goto d
	}
	k = 6
e:
	d = k
b:
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-12)), 0, 4)))
	l = l0 + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Fn8069(m, l, R|d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 16
		return l0
	}
a:
	return 0
c:
	z = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	if z != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	A = Fn9042(m, i(T))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = D + -12
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = l0 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, v(u(h))+16)) = F | c
	G = *I(p.Add(a, u(g)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 20, 1))))
	if H&c == 0 {
		goto f
	}
	Fn9045(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = c
	goto b
g:
	K = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(U)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = 0
	goto e
}
func Fn8422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	_ = c
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	if a == 17640232 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(b, base.AtomicEA(m, a, i(4), 4))), base.Ui32(i(1))))
	}
	return l0
}
func Fn8678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, y, z, A, C, D, E, h, F, j, e, k, l, n, o i
	var f, g, G, q, r, s, t, w, d, J, K, L, N, O, P, Q i
	var R i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if A&192 == 64 {
		goto b
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	F = *I(p.Add(a, v(u(l0))+8))
	if F != 0 {
		goto c
	}
	if h&1 == 0 {
		goto d
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = e + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k) <= u(l) {
		r = j
		s = e
		t = k
		goto e
	}
	n = l << 1
	o = e + 993
	if u(o) < u(n) {
		goto f
	}
	f = o
g:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, j, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto h
	}
	q = *I(p.Add(a, v(u(l1))+4))
	r = g
	s = q
	t = q + 1
e:
	*I(p.Add(a, v(u(l1))+4)) = t
	if h&1 != 0 {
		goto i
	}
	w = 46
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(w)
d:
	d = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if N&192 == 64 {
		goto k
	}
	O = *I(p.Add(a, u(d)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 20, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	return
a:
	return
h:
	Fn9185(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
i:
	w = 58
	goto j
}
func Fn8736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, j, N, O, k, l, c, n, o, q, r, d, e, P, s i
	var t, w, x, Q, R, S, T, y, f, z, A, C, D, g, h, U i
	var E, F, G, J, V, W i
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	L = i(*H(p.Add(a, v(u(l0))+5)))
	j = 26
	Fn8730(m, K, l1, L<<(uint(j)%32)>>(uint(j)%32), 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = 1
	*I(p.Add(a, v(u(l1))+20)) = O + k
	l = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	n = c + k
	o = *I(p.Add(a, v(u(l1))+8))
	if u(n) <= u(o) {
		t = l
		w = c
		x = n
		goto c
	}
	q = o << 1
	r = c + 993
	if u(r) < u(q) {
		goto d
	}
	d = r
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, l, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+4))
	t = e
	w = s
	x = s + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = x
	Q = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn8730(m, R, l1, 19, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = T + -1
	y = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	z = f + 1
	A = *I(p.Add(a, v(u(l1))+8))
	if u(z) <= u(A) {
		F = y
		G = f
		J = z
		goto f
	}
	C = A << 1
	D = f + 993
	if u(D) < u(C) {
		goto g
	}
	g = D
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, y, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	F = h
	G = E
	J = E + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = J
	V = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(F+G)), 0, 1))) = b(V)
	return
a:
	return
b:
	Fn9185(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = q
	goto e
g:
	g = C
	goto h
}
func Fn8768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, d, e, A, B, q, r, C, D, b, E, F i
	var G, J, K, L, N, s, f, t, w, x, g, j, O, P, y, z i
	var Q, R, S i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+2) <= u(l) {
		q = k
		r = c
		goto c
	}
	n = l << 1
	o = c + 994
	if u(o) < u(n) {
		goto d
	}
	d = o
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, k, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	B = *I(p.Add(a, v(u(l1))+4))
	q = e
	r = B
c:
	C = 15394
	*H(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 2))) = h(C)
	D = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = D + 2
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if J&192 == 64 {
		goto f
	}
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	m.T0[L].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
f:
	s = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, v(u(l1))+8))
	if u(f+2) <= u(t) {
		y = s
		z = f
		goto g
	}
	w = t << 1
	x = f + 994
	if u(x) < u(w) {
		goto h
	}
	g = x
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, s, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	P = *I(p.Add(a, v(u(l1))+4))
	y = j
	z = P
g:
	Q = 8766
	*H(p.Add(a, base.MemoryEA(m, v(u(y+z)), 0, 2))) = h(Q)
	R = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = R + 2
	return
b:
	Fn9185(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = n
	goto e
a:
	return
h:
	g = w
	goto i
}
func Fn9628(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var q, P, c, e, r, s, Q, R, g, f, t, h, w, x, y, S i
	var z, d, T, j, l, U, n, A, V, C, D, W, X, Y, E, F i
	var G, Z, H, aa, ab, ac, K, ad, L, o, N, O, ae i
	_, _ = W, aa
	q = 0
	P = m.G0
	c = P - 8208
	m.G0 = c
	e = base.I32_wrap_i64(l1)
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if r == q {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if Q == 0 {
		goto b
	}
	R = Fn11504(m, s, e)
	a = m.M
	d = R
c:
	if d == 0 {
		goto f
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if T != 0 {
		j = d
		goto g
	}
f:
	j = 433682
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l == 0 {
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if U&6 != 0 {
		goto a
	}
	n = 0
	A = Fn64572(m, l, 2, n, n)
	a = m.M
	if A == n {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = l1
a:
	V = *I(p.Add(a, u(l0)))
	if V == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if C == 0 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D == 0 {
		E = j
		F = C
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = j
	*I(p.Add(a, u(c))) = D
	W = Fn9423(m, c+16, 8192, 1490367, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+4))
	E = c + 16
	F = Y
h:
	G = Fn9444(m, F, 8192, E, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if u(G) < 8192 {
		K = G
		goto i
	}
	H = *I(p.Add(a, v(u(l0))+4))
	aa = 0
	ab = *I(p.Add(a, k[2]))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 8185, 4))) = ab
	ac = *I(p.Add(a, k[3]))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+i(k[4]))), 0, 4))) = ac
	K = 8191
i:
	ad = *I(p.Add(a, u(l0)))
	L = 0
	o = Fn64572(m, ad, 524288, L, 2)
	a = m.M
	if o == L {
		goto j
	}
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = K
	if N != 0 {
		goto k
	}
	O = 9359917
l:
	*I(p.Add(a, u(o))) = O
j:
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(ae)
d:
	m.G0 = c + 8208
	return
b:
	g = q
	f = -40
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[5]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[6]))), 0, 4)))
	if e < h {
		goto n
	}
	if e < t+h {
		goto o
	}
n:
	w = f + 4
	if w != 0 {
		g = t + g
		f = w
		goto m
	}
	d = 0
	goto c
o:
	x = 0
	y = g + e - h
	if y < x {
		z = x
		goto p
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y*24+i(k[7]))), 0, 4)))
	z = S
p:
	d = z
	goto c
e:
	return
k:
	O = N
	goto l
}
func Fn10036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, c, s, t, w, x, k, y, z, A, C, D, f, d, g i
	var l, E, n, F, G, H, J, K, L, o, N, h, O, P, Q, R i
	var S, T, U, q, V, e i
	j = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 106, 1))) = b(j)
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 532, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == k {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	Fn52178(m, 1241, 0, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 1
b:
	m.G0 = c + 16
	return e
c:
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 552, 4)))
	m.T0[A].(func(*base.Module, i))(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+8))
	if D == 0 {
		e = j
		goto b
	}
	f = 0
	d = f
	g = f
	l = f
d:
	E = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E+g)), 0, 4)))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 536, 4)))
	H = m.T0[G].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	o = m.T0[L].(func(*base.Module, i, i) i)(m, n, H)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	switch o + 1 {
	case 0:
		goto e
	default:
		h = l
	case 2:
		e = o
		goto b
	}
f:
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 536, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l1, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, v(u(l1))+106)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	U = S | T
	*B(p.Add(a, v(u(l1))+106)) = b(U)
	q = d + 1
	V = *I(p.Add(a, v(u(l0))+8))
	if u(q) < u(V) {
		d = q
		g = g + 4
		l = h
		goto d
	}
	e = 0 - h&1
	goto b
a:
	return 0
e:
	h = 1
	goto f
}
func Fn10065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, G, K, L, N, O, P, n, o, q, r, Q, e, R i
	var S, T, V, W, X, c, Y, f, s, k, t, w, Z, d, l, x i
	var aa, ab, y, ac, z i
	var g, A, ad, C j
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 2 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = l0 + 8
	q = K
d:
	r = Fn9693(m, 128, q, 9685386)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	e = Fn12990(m, r)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = base.I64_extend_i32_s(i(0))
	*I(p.Add(a, u(e))) = 9948728
	R = 8
	*B(p.Add(a, v(u(e))+98)) = b(R)
	*I(p.Add(a, v(u(e))+80)) = 11
	S = i(*B(p.Add(a, v(u(e))+107)))
	if S&1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(e))+80)) = 12
e:
	T = 1
	*B(p.Add(a, v(u(e))+103)) = b(T)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	W = Fn9693(m, 296, V, 9685386)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = Fn10571(m, W, e, l1)
	a = m.M
	Y = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Y)
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	s = 1
	*I(p.Add(a, v(u(c))+80)) = s
	*I(p.Add(a, u(c))) = 9758276
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(f)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = g
	*B(p.Add(a, v(u(c))+272)) = b(f)
	*I(p.Add(a, v(u(c))+268)) = f
	k = 15060140
	*I(p.Add(a, v(u(c))+264)) = k
	*J(p.Add(a, v(u(c))+256)) = g
	*B(p.Add(a, v(u(c))+252)) = b(f)
	*I(p.Add(a, v(u(c))+248)) = f
	*I(p.Add(a, v(u(c))+244)) = k
	*J(p.Add(a, v(u(c))+236)) = g
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = k
	*I(p.Add(a, v(u(c))+220)) = f
	*B(p.Add(a, v(u(c))+216)) = b(s)
	t = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = g
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+172)) = t + 4
	*I(p.Add(a, v(u(c))+84)) = 1
	*I(p.Add(a, u(c))) = 9742324
	*I(p.Add(a, v(u(c))+136)) = 0
	return c
b:
	return 0
f:
	w = Fn9693(m, 168, n, 9685386)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	A = 0
	d = Fn12990(m, w)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = A
	l = 1
	*I(p.Add(a, v(u(d))+136)) = l
	*B(p.Add(a, v(u(d))+132)) = b(l)
	*I(p.Add(a, v(u(d))+128)) = l
	x = 0
	*I(p.Add(a, v(u(d))+112)) = x
	*I(p.Add(a, v(u(d))+120)) = l1
	aa = 8
	*B(p.Add(a, v(u(d))+98)) = b(aa)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(x)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(d))+111)) = b(ab)
	ad = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = ad * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto g
	}
	y = base.I32_wrap_i64(C)
h:
	*I(p.Add(a, v(u(d))+80)) = y
	ac = 8
	*B(p.Add(a, v(u(d))+98)) = b(ac)
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(z)
	*B(p.Add(a, v(u(d))+104)) = b(z)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+80)) = 1
	*I(p.Add(a, u(d))) = 9735192
	return d
c:
	L = *I(p.Add(a, u(l1)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if O == 8 {
		goto f
	}
	o = l0 + 8
	q = n
	goto d
a:
	return 0
g:
	y = -1
	goto h
}
func Fn10753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, q, r, s, t, w, x, c, f, h, y, z, A, B, C i
	var E, j, g, k, l, G, H, J, n, e, K, L, N i
	var O, P d
	_, _ = G, K
	o = m.G0
	b = o - 16
	m.G0 = b
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	O = m.T0[t].(func(*base.Module, i, i, i, i, i) d)(m, l3, l1, l2, b, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if x == 0 {
		goto d
	}
	g = 1264
c:
	k = 1
	l = 0
	G = Fn10626(m, l0, k, g, k, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+4))
	if J != 0 {
		goto e
	}
	n = 4
f:
	e = n
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = O
	K = Fn10754(m, l0, b+8, d(3.4028234663852886e+38))
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		P = *D(p.Add(a, v(u(b))+8))
		*F(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = base.F32_demote_f64(P)
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	c = *I(p.Add(a, u(b)))
	if c == l1 {
		g = 1265
		goto c
	}
	f = 0
	if c-l1 == l2 {
		e = f
		goto b
	}
	h = l1 + l2
	y = *I(p.Add(a, v(u(l3))+108))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l3, c, h, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c+A == h {
		e = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4)))
	if C == 0 {
		e = f
		goto b
	}
	E = *I(p.Add(a, v(u(b))+4))
	if E != 0 {
		goto g
	}
	j = 1265
h:
	g = j
	goto c
g:
	j = 1264
	goto h
e:
	n = 3
	goto f
}
func Fn10766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, q, r, s, t, w, x, c, f, h, y, z, A, B, C i
	var E, j, g, k, l, F, G, H, n, e, J, K, L i
	var N, O d
	_, _ = F, J
	o = m.G0
	b = o - 16
	m.G0 = b
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	N = m.T0[t].(func(*base.Module, i, i, i, i, i) d)(m, l3, l1, l2, b, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if x == 0 {
		goto d
	}
	g = 1264
c:
	k = 1
	l = 0
	F = Fn10626(m, l0, k, g, k, l, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(b))+4))
	if H != 0 {
		goto e
	}
	n = 4
f:
	e = n
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	J = Fn10754(m, l0, b+8, d(1.7976931348623157e+308))
	a = m.M
	K = m.ExcPending
	if K == 0 {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		O = *D(p.Add(a, v(u(b))+8))
		*D(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = O
		m.G0 = b + 16
		return e
	}
a:
	return 0
d:
	c = *I(p.Add(a, u(b)))
	if c == l1 {
		g = 1265
		goto c
	}
	f = 0
	if c-l1 == l2 {
		e = f
		goto b
	}
	h = l1 + l2
	y = *I(p.Add(a, v(u(l3))+108))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, l3, c, h, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c+A == h {
		e = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4)))
	if C == 0 {
		e = f
		goto b
	}
	E = *I(p.Add(a, v(u(b))+4))
	if E != 0 {
		goto g
	}
	j = 1265
h:
	g = j
	goto c
g:
	j = 1264
	goto h
e:
	n = 3
	goto f
}
func Fn10804(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, q, r, s, t, w, x, y, z, d, e, A, B i
	var f, C, D, E, F, G, H, K, L i
	var N, O, P, g, h, Q, k, c j
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 208, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u((6-r)<<3)), 14720976, 4)))
	w = base.I32_rem_s(n, t)
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 420, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
c:
	d = 8
	e = b + d
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	O = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = O
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 208, 4)))
	f = m.T0[B].(func(*base.Module, i) i)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *J(p.Add(a, u(e)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f<<2)), 14721184, 4)))
	E = base.I32_div_u_s(D+500, i(1000))
	g = P + base.I64_extend_i32_u(E)
	if g < 1000000 {
		c = g
		goto b
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	Q = *J(p.Add(a, u(b)))
	k = Q + 1
	*J(p.Add(a, u(b))) = k
	if v(k) < 32536771200 {
		c = h
		goto b
	}
	*J(p.Add(a, u(b))) = 32536771199
e:
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 420, 4)))
	m.T0[K].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto d
	}
a:
	return
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u((6-f)<<3)), 14720976, 4)))
	G = base.I32_rem_s(base.I32_wrap_i64(c), F)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c - base.I64_extend_i32_s(G)
	goto e
}
func Fn11650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, g, s, h, e, k, t, w, l, x, y, z, A, C i
	var n, D, o, E, F, d i
	var f, G j
	q = m.G0
	c = q - 16
	m.G0 = c
	r = m.G1
	g = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 1432, 8)))
	if f&16777216 == 0 {
		goto c
	}
	k = 40
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 232, 4)))
	l = m.T0[w].(func(*base.Module, i, i, i) i)(m, h, l1, k|l2|i(u(base.I32_wrap_i64(f))>>19)&80|base.I32_wrap_i64(j(v(f)>>30))&4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 1
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 106, 1))))
	if A != 0 {
		d = g
		goto b
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if C&1 != 0 {
		d = g
		goto b
	}
	n = 0
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, v(u(l1))+32)) = 1
	d = n
b:
	m.G0 = c + 16
	return d
c:
	k = 8
	goto d
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	D = i(*B(p.Add(a, v(u(l0))+104)))
	G = *J(p.Add(a, v(u(e))+1432))
	o = Fn65691(m, l1, D, c+12, base.I32_wrap_i64(j(v(G&4294967296)>>32)))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn27277(m, e, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	d = o
	goto b
}
func Fn12001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, g, w, x, y, z, A, C, D, h, E, F, j, e, k i
	var l, n, G, f, H, J, o, q, K, L, N, O, P, Q, R, S i
	var T, U, V, r, W, s, X, c i
	t = m.G0
	d = t - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	g = 1
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if w == g {
		goto d
	}
	c = 0
a:
	m.G0 = d + 16
	return c
d:
	x = Fn13023(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = g
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 728, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	h = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if E == h {
		c = h
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+116))
	j = 0
	e = j
	k = F
	l = j
e:
	n = k + e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	f = Fn10068(m, G, l1, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if f != 0 {
		c = f
		goto a
	}
	J = i(*B(p.Add(a, v(u(l0))+111)))
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 111, 1))))
	L = J | K
	*B(p.Add(a, v(u(l0))+111)) = b(L)
	if C != 0 {
		goto c
	}
	N = i(*B(p.Add(a, v(u(q))+64)))
	if N != 0 {
		goto c
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 672, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 664, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = U
	if Q == 49 {
		goto f
	}
	r = 1583
g:
	Fn52178(m, r, 0, d)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		c = 1
		goto a
	}
b:
	return 0
h:
	c = f
	goto a
c:
	s = l + 1
	X = *I(p.Add(a, v(u(l0))+128))
	if u(s) < u(X) {
		e = e + 4
		k = o
		l = s
		goto e
	}
	goto h
f:
	r = 1584
	goto g
}
func Fn15048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, Q, q, r, R, S, s, at, au, T, e, U, t, w, V i
	var W, x, av, aw, X, Y, g, h, Z, y, z, aa, ab, A, ax, ay i
	var ac, az, f, ad, B, C, ae, af, D, aA, aB, ag, d, j, ah, E i
	var F, ai, aj, G, aC, aD, ak, k, l, al, J, K, am, an, L, aE i
	var aF, ao, n, o, ap, N, O, aq, ar, P, aG, aH, as i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = 26
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 2))))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 2))))
	if u(q) < u(r) {
		goto c
	}
	R = r
d:
	S = Fn9463(m, b+Q, c+Q, R)
	a = m.M
	if S != 0 {
		goto e
	}
	s = r - q
f:
	if s != 0 {
		T = s
		goto g
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, u(b)))
	T = at - au
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	U = 26
	t = i(*H(p.Add(a, v(u(b))+20)))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 2))))
	if u(t) < u(w) {
		goto h
	}
	V = w
i:
	W = Fn9463(m, e+U, b+U, V)
	a = m.M
	if W != 0 {
		goto j
	}
	x = w - t
k:
	if x != 0 {
		X = x
		goto l
	}
	av = *I(p.Add(a, u(b)))
	aw = *I(p.Add(a, u(e)))
	X = av - aw
l:
	Y = i(u(X) >> 31)
	if i(u(T)>>31) != 0 {
		goto m
	}
	if Y != 0 {
		goto n
	}
	d = e
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ah = 26
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 2))))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 2))))
	if u(E) < u(F) {
		goto o
	}
	ai = F
p:
	aj = Fn9463(m, j+ah, d+ah, ai)
	a = m.M
	if aj != 0 {
		goto q
	}
	G = F - E
r:
	if G != 0 {
		ak = G
		goto s
	}
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, u(j)))
	ak = aC - aD
s:
	if i(u(ak)>>31) == 0 {
		goto b
	}
	*I(p.Add(a, u(l2))) = j
	*I(p.Add(a, u(l3))) = d
	k = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, u(l1)))
	al = 26
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 2))))
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 2))))
	if u(J) < u(K) {
		goto t
	}
	am = K
u:
	an = Fn9463(m, k+al, l+al, am)
	a = m.M
	if an != 0 {
		goto v
	}
	L = K - J
w:
	if L != 0 {
		ao = L
		goto x
	}
	aE = *I(p.Add(a, u(l)))
	aF = *I(p.Add(a, u(k)))
	ao = aE - aF
x:
	if i(u(ao)>>31) == 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = k
	*I(p.Add(a, u(l2))) = l
	n = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, u(l0)))
	ap = 26
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 2))))
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 2))))
	if u(N) < u(O) {
		goto y
	}
	aq = O
z:
	ar = Fn9463(m, n+ap, o+ap, aq)
	a = m.M
	if ar != 0 {
		goto A
	}
	P = O - N
B:
	if P != 0 {
		as = P
		goto C
	}
	aG = *I(p.Add(a, u(o)))
	aH = *I(p.Add(a, u(n)))
	as = aG - aH
C:
	if i(u(as)>>31) == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = n
	*I(p.Add(a, u(l1))) = o
b:
	return
c:
	R = q
	goto d
e:
	s = S
	goto f
h:
	V = t
	goto i
j:
	x = W
	goto k
m:
	if Y == 0 {
		goto D
	}
	*I(p.Add(a, u(l0))) = e
E:
	*I(p.Add(a, u(l2))) = c
	d = c
	goto a
n:
	*I(p.Add(a, u(l1))) = e
	*I(p.Add(a, u(l2))) = b
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, u(l0)))
	Z = 26
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 2))))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 2))))
	if u(y) < u(z) {
		goto F
	}
	aa = z
G:
	ab = Fn9463(m, g+Z, h+Z, aa)
	a = m.M
	if ab != 0 {
		goto H
	}
	A = z - y
I:
	if A != 0 {
		ac = A
		goto J
	}
	ax = *I(p.Add(a, u(h)))
	ay = *I(p.Add(a, u(g)))
	ac = ax - ay
J:
	if i(u(ac)>>31) == 0 {
		d = b
		goto a
	}
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, u(l1))) = h
	az = *I(p.Add(a, u(l2)))
	d = az
	goto a
F:
	aa = y
	goto G
H:
	A = ab
	goto I
D:
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, u(l1))) = c
	f = *I(p.Add(a, u(l2)))
	ad = 26
	B = i(*H(p.Add(a, v(u(c))+20)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 2))))
	if u(B) < u(C) {
		goto K
	}
	ae = C
L:
	af = Fn9463(m, f+ad, c+ad, ae)
	a = m.M
	if af != 0 {
		goto M
	}
	D = C - B
N:
	if D != 0 {
		ag = D
		goto O
	}
	aA = *I(p.Add(a, u(c)))
	aB = *I(p.Add(a, u(f)))
	ag = aA - aB
O:
	if i(u(ag)>>31) == 0 {
		d = f
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	goto E
K:
	ae = B
	goto L
M:
	D = af
	goto N
o:
	ai = E
	goto p
q:
	G = aj
	goto r
t:
	am = J
	goto u
v:
	L = an
	goto w
y:
	aq = N
	goto z
A:
	P = ar
	goto B
}
func Fn15510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, k, d, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F i
	var G, H, K, L j
	b = m.G0
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto b
	}
	G = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = G
	c = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
c:
	d = l0 + 12
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if l < 0 {
		goto d
	}
	H = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = H
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = n
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 4))) = 0
	Fn15508(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	return l0
b:
	g = *I(p.Add(a, u(l1)))
	h = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, l0, g, h)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
g:
	return 0
a:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < D {
		goto h
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto g
d:
	o = *I(p.Add(a, u(l2)))
	q = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, d, o, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	t = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < w {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+24))
	y = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, x, y&2147483647)
	a = m.M
i:
	z = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, v(u(l0))+12))
	B = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, A, B&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn15755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, E, d, F, s, G, l, t, w, f, x, H, K, L, g, h i
	var N, y, O, n, z, P, Q, A, R, o, q, S, r, C, D, T i
	var c i
	var U j
	e = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if F == e {
		c = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s == 0 {
		c = e
		goto a
	}
	if l2 == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if G != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = s
	c = e
a:
	m.G0 = d + 48
	return c
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l2 != 0 {
		w = l
		goto c
	}
	if l == 0 {
		goto d
	}
	t = l + -1
	*I(p.Add(a, v(u(l0))+8)) = t
	w = t
c:
	if w != 0 {
		c = e
		goto a
	}
d:
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6328, 1))) = b(f)
	*B(p.Add(a, v(u(l1))+v(k[8]))) = b(f)
	x = *I(p.Add(a, v(u(l1))+1764))
	U = *J(p.Add(a, v(u(l1))+v(k[9])))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	m.T0[K].(func(*base.Module, i, i, j))(m, x, d+8, U)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if h|g != 0 {
		goto f
	}
	o = 0
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if q != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+12)) = o
	S = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = S
	c = f
	goto a
e:
	return 0
f:
	y = g*365 + h*31 + N + -31
	if 2 < u(h) {
		goto i
	}
	n = g + -1
	z = y
j:
	P = base.I32_div_s(n, i(4))
	Q = base.I32_div_s(n, i(100))
	A = 3
	R = base.I32_div_s(Q*A+A, i(-4))
	o = P + z + R
	goto g
i:
	O = base.I32_div_s(h<<2+23, i(-10))
	n = g
	z = y + O
	goto j
h:
	r = *I(p.Add(a, u(l0)))
	if q < 1 {
		goto k
	}
	if r < 0 {
		c = f
		goto a
	}
k:
	C = o - q
	if !(r <= C) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = r - C
		c = f
		goto a
	}
	D = 0
	*I(p.Add(a, v(u(l0))+12)) = D
	T = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = T
	c = D
	goto a
}
func Fn16155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, d, w, e, l, x, n, y, z, A, C, D, E, F, G i
	var o, H, q, r, f, g, s, h, k, J i
	var K j
	_, _ = w, E
	t = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*S(p.Add(a, v(u(l0))+11)))
	w = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = 10
e:
	l = *I(p.Add(a, v(u(l0))+4))
	if 10 < u(l1) {
		goto f
	}
	x = *I(p.Add(a, u(l0)))
	r = 1
	f = x
	g = l0
g:
	if c < 0 {
		goto h
	}
	s = i(u(c) >> 24)
i:
	h = s + 1
	if h == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, g, f, h)
b:
	if r == 0 {
		goto j
	}
	Fn9018(m, f, e+1)
	a = m.M
j:
	if d < 0 {
		goto k
	}
	k = d
l:
	if u(l1) < 11 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = g
	*I(p.Add(a, v(u(l0))+8)) = l1 + 1 | -2147483648
	return
d:
	e = c&2147483647 + -1
	goto e
c:
	return
f:
	n = l1 + 1
	if u(l1) <= u(e) {
		goto n
	}
	y = Fn9012(m, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = y
o:
	H = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto p
	}
	q = l0
q:
	r = i(u(c) >> 31)
	f = q
	g = o
	goto g
n:
	A = Fn9012(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto r
	}
	o = A
	goto o
a:
	return
r:
	D = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	if D != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = t
	E = Fn9042(m, i(K))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
p:
	q = H
	goto q
h:
	s = l
	goto i
k:
	k = l
	goto l
m:
	J = k & 127
	*B(p.Add(a, v(u(l0))+11)) = b(J)
	goto c
}
func Fn16375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, j, l, H, n, o, q, r, J, s, t, K, e, w, L i
	var f, N, x, y, z, A, C, D, O, c, P, E, g, a, F, Q i
	var G, R i
	if l1 != 0 {
		goto g
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if h != 0 {
		F = h
		goto h
	}
g:
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch d + -246 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if d == 16 {
		goto l
	}
	c = Fn16374(m, l0)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	switch d {
	case 0:
		g = c
		goto c
	case 1, 13:
		goto d
	case 2:
		goto m
	case 3, 4, 7, 10:
		goto e
	case 5, 8, 12:
		goto n
	case 6:
		goto o
	case 9, 11, 14:
		goto f
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	default:
	}
	switch d + -244 {
	case 0:
		goto d
	case 1, 7, 11:
		goto u
	default:
	case 5:
		goto v
	case 6:
		goto w
	case 8:
		goto x
	case 9, 10:
		g = c
		goto c
	}
o:
	g = 0
c:
	a = g
a:
	F = a
h:
	return F
l:
	Q = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 83, 1))))
	G = Fn16374(m, l0)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 1 {
		goto y
	}
	return i(u(G+7) >> 3)
i:
	t = Fn16374(m, l0)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 4)))
	w = base.I32_div_s(e, i(9))
	L = *I(p.Add(b, base.MemoryEA(m, v(u((w*-9+e)<<2+i(k[10]))), 0, 4)))
	f = 0
	N = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 1))))
	x = t - base.B2i32(e != f) - base.B2i32(t != f)&base.B2i32(N&32 == f)
	y = 65
	if u(x) < u(y) {
		goto z
	}
	z = y
A:
	A = z - e
	C = base.I32_div_s(A, i(9))
	D = 2
	O = *I(p.Add(b, base.MemoryEA(m, v(u((C*-9+A)<<(uint(D)%32)+i(k[10]))), 0, 4)))
	return L + O + (C+w)<<(uint(D)%32)
j:
	q = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if q != 0 {
		goto B
	}
	r = l0 + 56
C:
	J = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 4)))
	if J < 256 {
		goto D
	}
	s = 2
E:
	return s
k:
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if j != 0 {
		goto F
	}
	l = l0 + 56
G:
	H = *I(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = base.I32_div_s(H+7, i(8))
	if 4 < u(n) {
		goto H
	}
	o = n
I:
	return o
F:
	l = j
	goto G
H:
	o = 8
	goto I
B:
	r = q
	goto C
D:
	s = 1
	goto E
b:
	return 0
z:
	z = x
	goto A
q:
	a = i(u(c) >> 3)
	goto a
u:
	a = 12
	goto a
w:
	a = 11
	goto a
x:
	a = 10
	goto a
v:
	a = 9
	goto a
s:
	if 20 <= u(c) {
		goto J
	}
	a = 5
	goto a
n:
	a = 8
	goto a
K:
	a = i(u(c+-19)>>1) + 4
	goto a
e:
	a = 4
	goto a
r:
	if 20 <= u(c) {
		goto K
	}
	goto e
L:
	a = i(u(c+-10)>>1) + 3
	goto a
f:
	a = 3
	goto a
t:
	if 11 <= u(c) {
		goto L
	}
	goto f
m:
	a = 2
	goto a
d:
	a = 1
	goto a
p:
	if u(c) < 256 {
		goto M
	}
	E = 2
N:
	a = E + c
	goto a
M:
	E = 1
	goto N
J:
	a = i(u(c+-19)>>1) + 5
	goto a
y:
	return i(u(G) >> 3)
}
func Fn16583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, d, y, f, z, A, C, D, E, c, o, F, G, H, K i
	var q, g, r, s, L, t, e, N, h, O, P, Q, R, w, S, T i
	var U, k, V, W, X, Y, Z, l i
	var aa j
	_, _ = Q, T
	n = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(n)
	f = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = Fn27328(m, z, A, l1, n, f, d+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		l = f
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 468, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, c, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = q
	*B(p.Add(a, v(u(c))+177)) = b(q)
	l = f
b:
	m.G0 = d + 16
	return l
a:
	return 0
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = g
	*B(p.Add(a, v(u(c))+177)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == g {
		goto e
	}
	L = *I(p.Add(a, v(u(r))+4))
	t = s * 56
	e = L + 44
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))))
	if N != 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if O != 1 {
		goto c
	}
	P = *I(p.Add(a, v(u(h))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	Q = Fn27329(m, P, aa)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	w = t + -56
	if w != 0 {
		t = w
		e = e + 56
		goto f
	}
e:
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn25290(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	X = *I(p.Add(a, v(u(k))+56))
	Y = Fn14821(m, V, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
	goto b
}
func Fn16637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, x, d, y, f, z, A, C, D, E, c, o, F, G, H, K i
	var q, g, r, s, L, t, e, N, h, O, P, Q, R, w, S, T i
	var U, k, V, W, X, Y, Z, l i
	var aa j
	_, _ = Q, T
	n = 0
	x = m.G0
	d = x - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 15, 1))) = b(n)
	f = 1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = Fn27328(m, z, A, l1, n, f, d+15)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		l = f
		goto b
	}
	E = *I(p.Add(a, v(u(l0))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 468, 4)))
	H = m.T0[G].(func(*base.Module, i, i, i) i)(m, c, o, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto d
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = q
	*B(p.Add(a, v(u(c))+177)) = b(q)
	l = f
b:
	m.G0 = d + 16
	return l
a:
	return 0
d:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = g
	*B(p.Add(a, v(u(c))+177)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if s == g {
		goto e
	}
	L = *I(p.Add(a, v(u(r))+4))
	t = s * 56
	e = L + 44
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-4)), 0, 1))))
	if N != 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if O != 1 {
		goto c
	}
	P = *I(p.Add(a, v(u(h))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 8)))
	Q = Fn27329(m, P, aa)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	w = t + -56
	if w != 0 {
		t = w
		e = e + 56
		goto f
	}
e:
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn25290(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	X = *I(p.Add(a, v(u(k))+56))
	Y = Fn14821(m, V, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
	goto b
}
func Fn16742(m *base.Module, l0 int32) float64 {
	a := m.M
	var r, e, s, t, w, x, y, z, A, C, E, F, G, H, f, K i
	var L, g, N, O i
	var h, P, c j
	var k, Q, l, n, o, q d
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if r != 1 {
		goto e
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 369, 1))))
	if s != 0 {
		goto f
	}
	t = i(*B(p.Add(a, v(u(e))+272)))
	if t != 1 {
		goto b
	}
	w = i(*B(p.Add(a, v(u(e))+57)))
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 776, 4)))
	m.T0[y].(func(*base.Module, i))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
b:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 780, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto g
	}
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
a:
	return d(0)
f:
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	goto a
d:
	if c == 1 {
		goto a
	}
	k = *D(p.Add(a, v(u(l0))+224))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	if N != 1 {
		goto h
	}
	Q = *D(p.Add(a, v(u(l0))+232))
	l = base.F64_convert_i64_u(c)
	if g != 0 {
		goto i
	}
	n = l
j:
	o = base.F64_div(base.F64_sub(Q, base.F64_div(base.F64_mul(k, k), l)), n)
	if base.F64_lt(o, d(0)) != 0 {
		goto k
	}
	q = o
l:
	return q
m:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	P = *J(p.Add(a, v(u(l0))+240))
	c = P
	g = L
	goto d
e:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	K = base.B2i32(v(h) <= v(base.I64_extend_i32_u(f)))
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	if v(h) <= v(base.I64_extend_i32_u(f)) {
		goto a
	}
	c = h
	g = f
	goto d
c:
	return d(0)
g:
	H = i(*B(p.Add(a, v(u(l0))+106)))
	if H == 0 {
		goto m
	}
	goto a
h:
	return base.F64_div(k, base.F64_convert_i64_u(c-base.I64_extend_i32_u(base.B2i32(g != 0))))
i:
	n = base.F64_convert_i64_u(c + -1)
	goto j
k:
	q = d(0)
	goto l
}
func Fn16788(m *base.Module, l0 int32) {
	a := m.M
	var s, c, t, g, w, h, x, y, j, z, k, l, A, C, E, F i
	var G, n, H, K, L, N, O, e, P, Q, R, o, q, r, S, T i
	var U, V, W, X, Y, Z, f, aa, ab, ac, ad, ae i
	var af d
	_ = E
	s = m.G0
	c = s - 64
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if t != 4 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = g
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(g)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	w = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 152, 4)))
	j = m.T0[y].(func(*base.Module, i, i) i)(m, h, c+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+112))
	if j != 0 {
		goto d
	}
	l = 17704176
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	E = m.T0[C].(func(*base.Module, i, i) i)(m, k, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
f:
	e = *I(p.Add(a, v(u(l0))+112))
	P = *I(p.Add(a, v(u(l0))+116))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 106, 1))))
	if R != 1 {
		goto g
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if q == o {
		goto h
	}
	r = q + o
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	U = S | T
	*B(p.Add(a, u(r))) = b(U)
a:
	m.G0 = c + 64
	return
c:
	G = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 128, 4)))
	af = m.T0[K].(func(*base.Module, i) d)(m, n)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *I(p.Add(a, v(u(l0))+112))
		O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
		*D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = af
		goto f
	}
b:
	return
d:
	l = j
	goto e
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f == 0 {
		goto i
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	ac = aa & (ab ^ -1)
	*B(p.Add(a, u(f))) = b(ac)
	goto a
h:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if V != 1 {
		goto j
	}
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(W)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = Z
j:
	goto a
i:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ad != 1 {
		goto a
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(ae)
	goto a
}
func Fn16855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, e, z, A, C, D, E, F, G, j, l, H, J i
	var K, n, L, N, f, g, d, o, h, O, q, P, r, s, Q, R i
	var t i
	_, _ = A, F
	w = m.G0
	c = w - 16
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if x != 0 {
		t = 0
		goto f
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 642, 1))))
	if y != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+604))
	if e == 0 {
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = Fn52318(m, e, z, 9227, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	j = *I(p.Add(a, v(u(l0))+612))
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 1764, 4)))
	if l == 0 {
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 1))))
	if H != 1 {
		goto b
	}
	J = 1
	*B(p.Add(a, v(u(l0))+640)) = b(J)
	K = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K+384)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1756, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	f = 1260
	g = 0
	d = -40
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if f < h {
		goto d
	}
	if o+h <= f {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	q = 2
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+(f-h)<<(uint(q)%32)+g<<(uint(q)%32))), 0, 4)))
	s = P
i:
	Q = *I(p.Add(a, v(u(l0))+632))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Q
	Fn25222(m, n, 1, 1260, s, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
b:
	t = l0 + 232
f:
	m.G0 = c + 16
	return t
g:
	D = i(*B(p.Add(a, v(u(l0))+211)))
	if D != 1 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+608))
	F = Fn28408(m, E, 9227, l0)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
c:
	return 0
e:
	s = 433701
	goto i
d:
	r = d + 4
	if r != 0 {
		g = o + g
		d = r
		goto h
	}
	goto e
	goto e
}
func Fn17294(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, A, l, n, B, C, o, D, q, E, F, G, b, H, c, K i
	var d, L, r, N, O, P, Q, e, s, t, R, S, w, T, x, y i
	var U, z i
	var f, g, h j
	_, _, _, _, _ = B, E, N, P, R
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	A = *I(p.Add(a, v(u(l0))+28))
	if k == A {
		goto b
	}
	l = k
c:
	n = l + -36
	*I(p.Add(a, v(u(l0))+32)) = n
	B = Fn17559(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, v(u(l0))+28))
	if o != D {
		l = o
		goto c
	}
b:
	q = *I(p.Add(a, v(u(l0))+16))
	if q == 0 {
		goto d
	}
	E = Fn17560(m, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, G)
	a = m.M
d:
	b = Fn17561(m, l0+72)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	c = Fn17561(m, l0+144)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	d = Fn17561(m, l0+168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = h
	r = *I(p.Add(a, v(u(l0))+8))
	if r == 0 {
		goto e
	}
	Fn9018(m, r, 1)
	a = m.M
e:
	N = Fn17561(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn17561(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = l0 + 96
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if s == 0 {
		goto f
	}
	Fn9058(m, s)
	a = m.M
	*I(p.Add(a, v(u(e))+8)) = 0
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if t == 0 {
		goto g
	}
	Fn9018(m, t, 1)
	a = m.M
g:
	R = Fn17561(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = l0 + 44
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn9058(m, T)
	a = m.M
	x = *I(p.Add(a, v(u(w))+4))
	if x == 0 {
		goto h
	}
	Fn9018(m, x, 1)
	a = m.M
h:
	y = l0 + 20
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9058(m, U)
	a = m.M
	z = *I(p.Add(a, v(u(y))+4))
	if z == 0 {
		goto i
	}
	Fn9018(m, z, 1)
	a = m.M
i:
	return l0
a:
	return 0
}
func Fn17808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, k, S, t, w, l, T, x, y, z, A, c, U, d, C, V i
	var e, W, X, Y, D, Z, aa, f, g, ab, ac, E, n, o, ad, F i
	var G, q, H, ae, r, K, af, ag, L, N, O, P, Q, s, ah i
	var h, ai, aj, ak, al j
	_ = ad
	R = m.G0
	k = R - 32
	m.G0 = k
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, u(l0)))
	w = base.I32_div_s(S-t, i(52))
	l = w + 1
	if 82595525 <= u(l) {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	x = base.I32_div_s(T-t, i(52))
	y = x << 1
	if u(l) < u(y) {
		goto c
	}
	z = l
d:
	if u(x) < 41297762 {
		goto e
	}
	A = 82595524
f:
	c = Fn17811(m, k+12, A, w, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	h = 0
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ai
	C = 8
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l1+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+C)), 0, 8))) = aj
	*J(p.Add(a, v(u(d))+16)) = h
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, v(u(d))+24)) = V
	ak = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(d))+16)) = ak
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = h
	e = 0
	*I(p.Add(a, v(u(l1))+24)) = e
	*J(p.Add(a, v(u(l1))+16)) = h
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, v(u(d))+28)) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, v(u(d))+32)) = X
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(d))+36)) = Y
	*I(p.Add(a, v(u(l1))+28)) = e
	*I(p.Add(a, v(u(l1))+32)) = e
	*I(p.Add(a, v(u(l1))+36)) = e
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = al
	D = 48
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aa + 52
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, v(u(l0))+4))
	ab = *I(p.Add(a, v(u(c))+4))
	ac = base.I32_div_s(g-f, i(-52))
	E = ab + ac*52
	if f == g {
		goto g
	}
	n = E
	o = f
h:
	ad = Fn17807(m, n, o)
	a = m.M
	F = 52
	G = o + F
	if G != g {
		n = n + F
		o = G
		goto h
	}
	q = f
i:
	Fn17799(m, q)
	a = m.M
	H = q + 52
	if H != g {
		q = H
		goto i
	}
g:
	r = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(l0))) = E
	K = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(l0))+4)) = K
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ag
	*I(p.Add(a, v(u(c))+12)) = af
	*I(p.Add(a, u(c))) = r
	L = *I(p.Add(a, v(u(c))+4))
	N = *I(p.Add(a, v(u(c))+8))
	if L == N {
		goto j
	}
	O = N
k:
	P = O + -52
	*I(p.Add(a, v(u(c))+8)) = P
	Fn17799(m, P)
	a = m.M
	Q = *I(p.Add(a, v(u(c))+8))
	if L != Q {
		O = Q
		goto k
	}
j:
	s = *I(p.Add(a, u(c)))
	if s == 0 {
		goto l
	}
	ah = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, s, ah-s)
	a = m.M
l:
	m.G0 = k + 32
	return K
b:
	Fn17814(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = y
	goto d
e:
	A = z
	goto f
a:
	return 0
}
func Fn18633(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, l, n, y, z, A, g, C, f, o, E, F, G, H, K, L i
	var N, c, q, O, P, h, Q, r, s, t, w, R, S, T, U, V i
	var W, k i
	var X d
	var x j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 304, 4)))
	if n == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	z = *I(p.Add(a, v(u(l))+128))
	base.MemoryCopy(m, y, z, n)
e:
	A = *I(p.Add(a, u(e)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 356, 4)))
	if g == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	base.MemoryFill(m, C, i(255), g)
c:
	f = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 288, 4)))
	if E != 0 {
		goto d
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1706, 1))))
	if F != 0 {
		c = o
		goto f
	}
	G = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(f))+44)) = G
	H = Fn27322(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		k = 1
		goto b
	}
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	c = N
f:
	q = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 476, 4)))
	h = m.T0[P].(func(*base.Module, i, i) i)(m, c, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = r
	if h != 0 {
		goto g
	}
	s = 2
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = s
	t = *I(p.Add(a, v(u(l0))+8))
	if h == 0 {
		goto i
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	m.T0[S].(func(*base.Module, i, i, i))(m, w, h, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 1
b:
	return k
d:
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(W)
	k = 0
	goto b
a:
	return 0
g:
	s = r
	goto h
i:
	X = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	U = Fn25242(m, t, X)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		k = q
		goto b
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = x
	goto d
}
func Fn18953(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, q, f, g, h, r, c, s, A, B, C, E, F, G, j, H i
	var J, k, l, K, L, n, t, b, w, N, O, P, Q, R, S, T i
	var U, V i
	var W, X, Y, x, y, o, Z, z d
	_ = J
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q != 0 {
		goto b
	}
	n = e
	t = 0
	b = e
c:
	if b != n+t*56 {
		goto d
	}
	W = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), W)
b:
	f = q
	g = e
e:
	h = i(u(f) >> 1)
	r = 56
	c = g + h*r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	A = *I(p.Add(a, v(u(c))+20))
	B = *I(p.Add(a, v(u(c))+24))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	j = m.T0[G].(func(*base.Module, i, i, i, i, i) i)(m, s, A, B, C, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = base.B2i32(j < 0)
	if j < 0 {
		goto f
	}
	k = g
g:
	if j < 0 {
		goto h
	}
	l = h
i:
	if l != 0 {
		f = l
		g = k
		goto e
	}
	K = *I(p.Add(a, v(u(l0))+80))
	L = *I(p.Add(a, v(u(l0))+76))
	n = L
	t = K
	b = k
	goto c
a:
	return d(0)
f:
	k = c + r
	goto g
h:
	l = f + (h ^ -1)
	goto i
d:
	if b != n {
		goto j
	}
	X = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	y = X
	o = d(0)
k:
	w = *I(p.Add(a, v(u(b))+8))
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i, i) i)(m, w, N, O, P, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if -1 < T {
		z = o
		goto l
	}
	Z = Fn19036(m, b, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	z = base.F64_add(base.F64_mul(y, Z), o)
l:
	return z
j:
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
	y = base.F64_sub(Y, x)
	o = x
	goto k
}
func Fn19408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, w, x, l, y, z, g, A, n, o, C, D, d, E, k, F i
	var G, K, L, q, N, c, r i
	var O, P, e, s, t, Q j
	f = 0
	w = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = O
	x = 12
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	l = 15060140
	*I(p.Add(a, v(u(l0))+44)) = l
	*B(p.Add(a, v(u(l0))+40)) = b(f)
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l0))+32)) = l
	*I(p.Add(a, v(u(l0))+28)) = f
	e = 0
	*J(p.Add(a, v(u(l0))+20)) = e
	*I(p.Add(a, u(l0))) = 9948048
	y = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(y)
	z = 256
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		goto a
	}
	n = 3
b:
	*I(p.Add(a, v(u(l0))+52)) = n
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = s
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = t
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, u(l0))) = 9915788
	*I(p.Add(a, v(u(l0))+112)) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = t
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = *I(p.Add(a, v(u(d))+4))
	if u(E-k) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = k + 24
	c = k
d:
	if c != 0 {
		goto e
	}
	r = 0
f:
	*I(p.Add(a, v(u(l0))+128)) = r
	*I(p.Add(a, v(u(l0))+116)) = c
	return l0
a:
	n = g
	goto b
c:
	F = Fn52150(m, d, 24)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto d
	}
	K = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = w
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if L != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(l0))+36)) = q
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	N = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, N)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
g:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l7
	*I(p.Add(a, v(u(c))+16)) = l6
	*I(p.Add(a, v(u(c))+12)) = l5
	*I(p.Add(a, v(u(c))+8)) = l4
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, u(c))) = l2
	r = 6
	goto f
}
func Fn19485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, s, t, w, h, x, y, f, z, c, A, e, C, k, l i
	var g i
	var n, o, D, q j
	r = m.G0
	d = r - 32
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if 1 < u(t-w) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = s
	h = 0
	Fn52178(m, 1582, h, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = h
b:
	m.G0 = d + 32
	return g
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	f = Fn9693(m, 208, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		g = f
		goto b
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = n
	c = Fn11999(m, f, d+16, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	C = 8
	*B(p.Add(a, v(u(c))+98)) = b(C)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))) = b(e)
	*I(p.Add(a, v(u(c))+192)) = e
	k = 15060140
	*I(p.Add(a, v(u(c))+188)) = k
	o = 0
	*J(p.Add(a, v(u(c))+180)) = o
	*B(p.Add(a, v(u(c))+176)) = b(e)
	*I(p.Add(a, v(u(c))+172)) = e
	*I(p.Add(a, v(u(c))+168)) = k
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 9861960
	D = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = D * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto e
	}
	l = base.I32_wrap_i64(q)
f:
	*I(p.Add(a, v(u(c))+80)) = l
	g = f
	goto b
a:
	return 0
e:
	l = -1
	goto f
}
func Fn19574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, k, s, t, l, n, w, o, x, y, e, z, d, A, g i
	var C, D, f i
	var q, h j
	r = m.G0
	c = r - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	t = *I(p.Add(a, v(u(l3))+24))
	l = s - t
	if 2 < u(l) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	n = 0
	Fn52178(m, 1582, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 48
	return f
d:
	if l&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	o = 0
	Fn52178(m, 1582, o, c+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = o
		goto b
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 1008, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		f = e
		goto b
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = q
	*J(p.Add(a, v(u(c))+24)) = q
	d = Fn19572(m, e, l1, c+24, c+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(g)
	*I(p.Add(a, v(u(d))+952)) = g
	*I(p.Add(a, v(u(d))+948)) = 15060140
	h = 0
	*J(p.Add(a, v(u(d))+940)) = h
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 960, 1))) = b(C)
	*B(p.Add(a, v(u(d))+132)) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 968, 8))) = h
	*I(p.Add(a, u(d))) = 10133384
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(d))+964)) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(d+976)), 0, 8))) = h
	f = e
	goto b
}
func Fn19578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, k, s, t, l, n, w, o, x, y, e, z, d, A, f i
	var C, g i
	var q, h j
	r = m.G0
	c = r - 48
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	t = *I(p.Add(a, v(u(l3))+24))
	l = s - t
	if 2 < u(l) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = k
	n = 0
	Fn52178(m, 1582, n, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = n
b:
	m.G0 = c + 48
	return g
d:
	if l&1 != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = k
	o = 0
	Fn52178(m, 1582, o, c+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = o
		goto b
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l3
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 1008, y, 9685386)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		g = e
		goto b
	}
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = q
	*J(p.Add(a, v(u(c))+24)) = q
	d = Fn19572(m, e, l1, c+24, c+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 956, 1))) = b(f)
	*I(p.Add(a, v(u(d))+952)) = f
	*I(p.Add(a, v(u(d))+948)) = 15060140
	h = 0
	*J(p.Add(a, v(u(d))+940)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 960, 1))) = b(f)
	*B(p.Add(a, v(u(d))+132)) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 968, 8))) = h
	*I(p.Add(a, u(d))) = 10134324
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(d))+964)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d+976)), 0, 8))) = h
	g = e
	goto b
}
func Fn19594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, C, D, E, o, F, G, e, H, K, L, N, f, q, h i
	var r, s, O, t, P, k, w, Q, R, c, x, y, S, l, n i
	var g, T, z j
	A = m.G0
	d = A - 32
	m.G0 = d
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = C
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if e == 0 {
		n = e
		goto b
	}
	K = 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	L = *I(p.Add(a, v(u(l3))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	f = 2
	q = L + N<<(uint(f)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	r = 6
	s = 67108860
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(h)>>(uint(r)%32))&s)), 0, 4)))
	t = 255
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+h&t<<(uint(f)%32))), 0, 4)))
	k = 1
	w = h + k
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(w)>>(uint(r)%32))&s)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+w&t<<(uint(f)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = f
	x = 0
	*I(p.Add(a, v(u(c))+112)) = x
	*I(p.Add(a, v(u(c))+124)) = R
	*I(p.Add(a, v(u(c))+120)) = P
	*B(p.Add(a, v(u(c))+98)) = b(K)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(x)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	T = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	z = T * 21
	if base.I32_wrap_i64(j(v(z)>>32)) != 0 {
		goto e
	}
	y = base.I32_wrap_i64(z)
f:
	*I(p.Add(a, v(u(c))+80)) = y
	S = 8
	*B(p.Add(a, v(u(c))+98)) = b(S)
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(l)
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l
	*I(p.Add(a, u(c))) = 10009624
	n = e
	goto b
a:
	return 0
e:
	y = -1
	goto f
}
func Fn20012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, o, q, r, F, G, h, H, s, t, e, K, w, L i
	var f, N, O, P, k, x, Q, R, c, y, z, S, A, l i
	var n, T, g, V, C j
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto b
	}
	if u(o-q) < 2 {
		goto d
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = E
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = r
c:
	m.G0 = d + 32
	return l
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	h = Fn9693(m, 128, G, 9685386)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = n
	s = 1
	*I(p.Add(a, v(u(d))+12)) = s
	*I(p.Add(a, v(u(d))+8)) = 1089314
	t = 8
	e = Fn12992(m, h, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = 3
	*I(p.Add(a, u(e))) = 9948728
	*B(p.Add(a, v(u(e))+98)) = b(t)
	*I(p.Add(a, v(u(e))+80)) = s
	K = i(*B(p.Add(a, v(u(e))+107)))
	if K&1 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(e))+80)) = 2
f:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+t)), 0, 8)))
	w = 1
	*B(p.Add(a, v(u(e))+103)) = b(w)
	*B(p.Add(a, v(u(e))+64)) = b(w)
	*J(p.Add(a, v(u(e))+56)) = T
e:
	L = *I(p.Add(a, v(u(l1))+12))
	f = Fn9693(m, 160, L, 9685386)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f == 0 {
		l = f
		goto c
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = g
	O = *I(p.Add(a, v(u(l3))+20))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	k = 2
	x = *I(p.Add(a, v(u(l3))+24))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P<<(uint(k)%32)+i(u(x)>>6)&67108860)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+x&255<<(uint(k)%32))), 0, 4)))
	c = Fn12992(m, f, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	y = 1
	*I(p.Add(a, v(u(c))+136)) = y
	*B(p.Add(a, v(u(c))+132)) = b(y)
	*I(p.Add(a, v(u(c))+128)) = k
	z = 0
	*I(p.Add(a, v(u(c))+112)) = z
	*I(p.Add(a, v(u(c))+124)) = h
	*I(p.Add(a, v(u(c))+120)) = R
	S = 8
	*B(p.Add(a, v(u(c))+98)) = b(S)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(z)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	V = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	C = V * 21
	if base.I32_wrap_i64(j(v(C)>>32)) != 0 {
		goto g
	}
	A = base.I32_wrap_i64(C)
h:
	*I(p.Add(a, v(u(c))+80)) = A
	*I(p.Add(a, u(c))) = 9790688
	l = f
	goto c
a:
	return 0
g:
	A = -1
	goto h
}
func Fn20054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9885444
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9886228
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9887016
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9887804
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9888596
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9889384
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-11) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9890168
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, s, g, t, h, w, x, y, z, l, A, C, e, D, d i
	var E, F, G, n, f i
	var o, H, q j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l1))+v(k[11])))
	if g == 512 {
		goto a
	}
	if g == 1024 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = t
	h = 0
	Fn52178(m, 3566, h, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = h
c:
	m.G0 = c + 48
	return f
a:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	z = *I(p.Add(a, v(u(l3))+24))
	if 4294967293 < u(y-z+-10) {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	l = 0
	Fn52178(m, 1582, l, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = l
		goto c
	}
b:
	return 0
e:
	C = *I(p.Add(a, v(u(l1))+12))
	e = Fn9693(m, 160, C, 9685386)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if e == 0 {
		f = e
		goto c
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = o
	d = Fn11999(m, e, c+32, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 1))) = b(F)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	G = 8
	*B(p.Add(a, v(u(d))+98)) = b(G)
	*I(p.Add(a, u(d))) = 9890956
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	q = H * 21
	if base.I32_wrap_i64(j(v(q)>>32)) != 0 {
		goto f
	}
	n = base.I32_wrap_i64(q)
g:
	*I(p.Add(a, v(u(d))+80)) = n
	f = e
	goto c
f:
	n = -1
	goto g
}
func Fn20537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, z, c, A, j, k, e, B, C, g, d, f, l, D, E i
	var n, F, o, G, q, H, J, r, s, t, w, x, K, y i
	_ = z
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	z = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < b {
		goto d
	}
	j = A
e:
	if c != j {
		goto a
	}
	k = 1
	if c < k {
		goto a
	}
	e = Fn52206(m, c<<3, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	if e == 0 {
		y = k
		goto g
	}
	C = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+4))
	if g < 0 {
		goto h
	}
	d = g
i:
	if d == 0 {
		q = g
		goto j
	}
	f = 0
	l = d
k:
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	if E < 0 {
		goto l
	}
	n = l0 + 8
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 4))) = F
	o = l + -1
	if o != 0 {
		f = f + 4
		l = o
		goto k
	}
	G = *I(p.Add(a, v(u(l0))+4))
	q = G
j:
	if -1 < q {
		goto n
	}
	H = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, H)
	a = m.M
n:
	*I(p.Add(a, v(u(l0))+16)) = c << 1
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = -1
	t = d
	w = e + d<<2
o:
	*I(p.Add(a, v(u(l0))+12)) = t + 1
	x = w
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = K
	y = 0
g:
	return y
a:
	J = *I(p.Add(a, v(u(l0))+8))
	if b < 0 {
		goto q
	}
	r = l0 + 8
r:
	s = r + c<<2
	if b < 0 {
		t = h
		w = s
		goto o
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
	x = s
	goto p
b:
	c = h
	goto c
d:
	j = 1000
	goto e
f:
	return 0
h:
	d = C
	goto i
l:
	n = D
	goto m
q:
	r = J
	goto r
}
func Fn20708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, c, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J i
	d = Fn20707(m, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn20707(m, l2, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if d != 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l1))) = h
	*I(p.Add(a, u(l2))) = g
	j = Fn20707(m, l1, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = n
	*I(p.Add(a, u(l1))) = l
b:
	x = Fn20707(m, l3, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l2))) = A
	*I(p.Add(a, u(l3))) = z
	B = Fn20707(m, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = E
	*I(p.Add(a, u(l2))) = D
	F = Fn20707(m, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	J = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = J
	*I(p.Add(a, u(l1))) = H
c:
	return
a:
	return
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		*I(p.Add(a, u(l0))) = o
		*I(p.Add(a, u(l2))) = c
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = q
	*I(p.Add(a, u(l1))) = c
	r = Fn20707(m, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, u(l1))) = w
	*I(p.Add(a, u(l2))) = t
	goto b
}
func Fn20775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, h, f, l, g, n, o, q, r, s, t, w i
	var c, x, y, b, z, A, B, C, D, d j
	e = 0
	c = 0
	h = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = x
	f = 8
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = y
	*I(p.Add(a, u(l0))) = 10214584
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = b
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l5
	*I(p.Add(a, v(u(l0))+36)) = l4
	*J(p.Add(a, v(u(l0))+28)) = z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l6+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = B
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = c
	*I(p.Add(a, v(u(l0))+60)) = l7
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+69)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = e
	*J(p.Add(a, v(u(l0))+84)) = c
	*I(p.Add(a, v(u(l0))+80)) = l7
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if l == e {
		d = b
		goto a
	}
	if v(b) < 4294967296 {
		d = b
		goto a
	}
	g = *I(p.Add(a, k[12]))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, g, base.I32_wrap_i64(b))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = q
	D = *J(p.Add(a, v(u(l0))+20))
	d = D
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = d
	return l0
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if t == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+88)) = 0
c:
	w = *I(p.Add(a, v(u(l0))+68))
	if w == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+68)) = 0
d:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
}
func Fn20888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, e, w, x, y, k, z, A, f, C, D, l, n, E, F i
	var G, H, g, K, h, L, N, O, o, P, q, Q, r, s, R, S i
	var T, U, d i
	var V, W j
	_ = S
	t = m.G0
	c = t - 16
	m.G0 = c
	e = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = Fn16390(m, w, 20000, c+11)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 4)))
	if u(z) < 61 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 61
	Fn52178(m, 1116, 0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	f = *I(p.Add(a, v(u(l1))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6384, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 148, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	H = *I(p.Add(a, v(u(l0))+28))
	g = Fn26118(m, k, f, C, D, l, E, F, G, H, l, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	if g == 0 {
		d = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h == 0 {
		r = g
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	N = Fn10068(m, L, l1, h+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		d = e
		goto b
	}
	o = *I(p.Add(a, v(u(f))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4))) = 2
	P = 1
	*B(p.Add(a, v(u(o))+80)) = b(P)
	q = *I(p.Add(a, v(u(l0))+20))
	Q = *I(p.Add(a, v(u(l0))+40))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 8))) = base.I64_rotl(V, j(32))
	r = q
d:
	s = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 336, 4)))
	S = Fn26137(m, R, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+12))
	W = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 336, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 524, 8))) = base.I64_rotl(W, j(32))
	d = 0
	goto b
}
func Fn21507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, b, k, f, g, c, L, N, s, t, O, P, Q, d, w, R i
	var S, T, l, x, U, y, V, n, o, W, X, z, Y, A, Z, aa i
	var ab, ac, ad, C, D, ae, q, E, e, af, ag, F, ah, ai, aj, h i
	var r i
	var G, H j
	_ = ab
	K = m.G0
	b = K - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l2
	k = b + 12
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	G = 32
	H = base.I64_extend_i32_u(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = base.I64_extend_i32_u(g)<<(uint(G)%64) | H
	c = *I(p.Add(a, v(u(f))+4))
	*J(p.Add(a, u(k))) = base.I64_extend_i32_u(c)<<(uint(G)%64) | H
	if c == g {
		goto b
	}
	L = *I(p.Add(a, u(f)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	s = 2
	t = L + N<<(uint(s)%32)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(c)>>6)&67108860)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+c&255<<(uint(s)%32))), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 109, 1))))
	if Q != 1 {
		l = c
		goto a
	}
	d = c + 1
d:
	if g == d {
		goto e
	}
	w = 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(d)>>6)&67108860)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+d&255<<2)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))))
	if T != w {
		goto f
	}
	d = d + w
	goto d
g:
	x = *I(p.Add(a, v(u(b))+16))
	U = *I(p.Add(a, v(u(b))+28))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if x == y {
		r = 0
		goto c
	}
	V = *I(p.Add(a, v(u(b))+12))
	n = V
	o = x
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	z = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W+X<<(uint(z)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y+o&255<<(uint(z)%32))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 144, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i) i)(m, A, l0+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto i
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 72, 4)))
	D = base.B2i32(C == 3)
	if C == 3 {
		r = D
		goto c
	}
	ae = *I(p.Add(a, v(u(b))+16))
	q = *I(p.Add(a, v(u(b))+12))
	E = *I(p.Add(a, v(u(b))+24))
	e = ae + 1
j:
	if E == e {
		h = E
		goto k
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	F = 2
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(af+ag<<(uint(F)%32)+i(u(e)>>6)&67108860)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+e&255<<(uint(F)%32))), 0, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 109, 1))))
	if aj != 0 {
		e = e + 1
		goto j
	}
	h = e + 0
k:
	*I(p.Add(a, v(u(b))+16)) = h
	if h != y {
		n = q
		o = h
		goto h
	}
	r = D
c:
	m.G0 = b + 32
	return r
b:
	goto g
a:
	*I(p.Add(a, v(u(k))+4)) = l
	goto b
f:
	l = d + 0
	goto a
e:
	l = g
	goto a
i:
	return 0
}
func Fn21918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, r, s, t, w, x, y, g, z, A, B, h, e i
	var C, D, E, j, F, G, H, J, K, L, N, O, l, c, f, P i
	var Q, R, S, d i
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto d
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 224, 4)))
	d = r
b:
	m.G0 = b + 48
	return d
d:
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1024, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 232, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	g = Fn20596(m, x, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1024, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 72, 4)))
	if h == 0 {
		c = s
		goto c
	}
	e = h
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 372, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = C
	*I(p.Add(a, u(b))) = 1499119
	D = Fn9423(m, b+16, 32, 40132, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = *I(p.Add(a, k[13]))
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, v(u(l1))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 112, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i, i, i) i)(m, j, b+16, D, F, G)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	N = Fn21920(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
c:
	if l2 != 0 {
		goto g
	}
	d = c
	goto b
a:
	return 0
h:
	c = 0
	goto c
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 532, 4)))
	if l != 0 {
		e = l
		goto e
	}
	goto h
g:
	if c != 0 {
		d = c
		goto b
	}
	f = 0
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	m.T0[R].(func(*base.Module, i, i, i, i, i, i, i))(m, l2, P, 3127, l1, f, f, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn22379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, c, f, d, g, r, s, t, w, x, y, h, k, l, z i
	var A, C, D, E, F, G, n, H, J, o, K i
	var L j
	_, _ = s, w
	e = 0
	q = m.G0
	c = q - 288
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = 256
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = c + 32
	f = l1
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == l1+4 {
		goto b
	}
	if d == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = Fn9478(m, g)
	a = m.M
	s = Fn28764(m, c+12, g, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9813(m, c+12, 44)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = d + 4
	goto c
d:
	J = i(*B(p.Add(a, v(u(c))+28)))
	if J != 1 {
		goto e
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
e:
	m.G0 = c + 288
	return D
a:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if G != 1 {
		goto f
	}
	n = 0
	*I(p.Add(a, v(u(c))+24)) = n
	*B(p.Add(a, v(u(c))+28)) = b(n)
	H = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, H)
	a = m.M
f:
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return 0
b:
	y = *I(p.Add(a, v(u(c))+12))
	h = *I(p.Add(a, v(u(c))+16))
	k = h + -1
	if u(h) < u(k) {
		goto g
	}
	l = k
h:
	z = *I(p.Add(a, v(u(c))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	D = m.T0[C].(func(*base.Module, i, i, i, i) i)(m, l0, y, l, z)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
g:
	l = 0
	goto h
}
func Fn22579(m *base.Module) {
	a := m.M
	var c, f, h, l, d, n, e, o, q i
	var g j
	_, _ = h, o
	c = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17901896, 8))) = 0
	*J(p.Add(a, k[14])) = 2199023256064
	f = 18399584
	*I(p.Add(a, k[15])) = f
	*I(p.Add(a, k[16])) = f
	*I(p.Add(a, base.MemoryEA(m, 0, 17901908, 4))) = 4192
	*I(p.Add(a, k[17])) = c
	*B(p.Add(a, k[18])) = b(c)
	*I(p.Add(a, base.MemoryEA(m, 0, 17901912, 4))) = c
	h = Fn9255(m, 13418, c, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17901932, 8))) = 0
	*I(p.Add(a, k[19])) = 17901876
	*I(p.Add(a, base.MemoryEA(m, 0, 17901940, 4))) = d
	*B(p.Add(a, k[20])) = b(d)
	*I(p.Add(a, k[21])) = d
	Fn22571(m, 17901928, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 17901944, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 17901968, 8))) = g
	*I(p.Add(a, k[22])) = 17901952
	*I(p.Add(a, k[23])) = 14814388
	*I(p.Add(a, k[24])) = e
	*I(p.Add(a, base.MemoryEA(m, 0, 17901976, 4))) = e
	o = Fn9255(m, 13419, e, 1024)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
a:
	return
}
func Fn22675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, t, g, j, c, d, e, b, w, k, f, l, n, o, q, r i
	var x, y, z i
	if u(2147483638-l1) < u(l2) {
		goto d
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	t = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		e = 2147483639
		goto e
	}
	g = l2 + l1
	j = l1 << 1
	if u(j) < u(g) {
		goto f
	}
	c = j
g:
	if u(c) < 5 {
		goto h
	}
	d = c | 3 + 1
i:
	if d <= -1 {
		goto j
	}
	e = d
e:
	b = Fn9012(m, e<<1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l5 == 0 {
		goto b
	}
	k = l5 << 1
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l6, k)
b:
	if s < 0 {
		goto k
	}
	f = l0
l:
	l = l3 - l4
	if l3 == l4 {
		goto c
	}
	n = l << 1
	if n == 0 {
		goto c
	}
	o = 1
	base.MemoryCopy(m, b+l5<<(uint(o)%32), f+l4<<(uint(o)%32), n)
c:
	q = l1 + 1
	if q == 5 {
		goto m
	}
	Fn9018(m, f, q<<1)
	a = m.M
m:
	*I(p.Add(a, u(l0))) = b
	*I(p.Add(a, v(u(l0))+8)) = e | -2147483648
	r = l5 + l
	*I(p.Add(a, v(u(l0))+4)) = r
	x = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+r<<1)), 0, 2))) = h(x)
	return
j:
	Fn9770(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn22676(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = g
	goto g
h:
	d = 5
	goto i
a:
	return
k:
	f = t
	goto l
}
func Fn23534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, b, o, q, r, s, d, e, f, t, w i
	var x, g, y, z, A, h, k, l j
	_, _ = r, t
	n = m.G0
	c = n - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l4
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 10277832
	x = *J(p.Add(a, v(u(l0))+16))
	g = x&-9007199254740992 | base.I64_extend_i32_u(l2&1073741823)<<9 | 59
	*J(p.Add(a, v(u(l0))+16)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = g
	b = Fn23535(m, c+16, l1, l2, c+8, l4, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	z = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = z | 8
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l0
c:
	if e == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l0
d:
	f = 0
	*I(p.Add(a, v(u(b))+28)) = f
	*I(p.Add(a, v(u(b))+8)) = f
	A = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = A | 2199023255552
	h = *J(p.Add(a, v(u(b))+16))
	k = h | 8
	if h&549755813376 == 0 {
		goto e
	}
	l = k & -4947802324481
f:
	*J(p.Add(a, v(u(b))+16)) = l
	t = Fn23536(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 48
	return l0
b:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn23508(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
e:
	l = k
	goto f
}
func Fn23587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, q, r, k, s, l, t, w, x, c, n, y, e, f, z i
	var A, B, g, H, o, K, L, N, O, P, Q, R, S, T, C, h i
	var U, E, V, F, W, X j
	var Y, Z, aa, ab d
	_, _, _ = K, Q, S
	G = m.G0
	b = G - 32
	m.G0 = b
	q = 1
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = base.I32_wrap_i64(j(v(U)>>9)) & 1073741823
	if u(r) < 4 {
		h = q
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if s == 0 {
		h = q
		goto b
	}
	l = k + r
	t = k + 4
	w = s
e:
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = E
	*J(p.Add(a, v(u(b))+4)) = E
	*I(p.Add(a, u(b))) = 10278476
	V = *J(p.Add(a, v(u(b))+16))
	F = V&-9007199254740992 | 43
	*J(p.Add(a, v(u(b))+16)) = F
	x = 1
	c = t + 5
	if u(l) < u(c) {
		o = x
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = c
	if l == c {
		goto f
	}
	*J(p.Add(a, v(u(b))+16)) = base.I64_extend_i32_u((l-c)&1073741823)<<9 | F
f:
	n = 1
	W = *J(p.Add(a, v(u(b))+16))
	y = base.I32_wrap_i64(j(v(W)>>9)) & 1073741823
	if u(y) < 4 {
		g = n
		goto c
	}
	e = *I(p.Add(a, v(u(b))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = n
		goto c
	}
	if u(i(u(y+-4)>>4)) < u(f) {
		g = n
		goto c
	}
	z = 1
	if f == z {
		B = z
		goto g
	}
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8)))
	A = e + f<<4 + -12
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	B = base.F64_eq(Y, Z) & base.F64_eq(aa, ab)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = B
	g = 0
c:
	if g != 0 {
		o = x
		goto d
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if H != 0 {
		goto h
	}
	o = 0
d:
	K = Fn23553(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = o
b:
	m.G0 = b + 32
	return h
i:
	h = 0
	goto b
h:
	N = Fn23520(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto j
	}
	S = Fn23553(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	C = w + -1
	if C != 0 {
		t = c + N
		w = C
		goto e
	}
	goto i
a:
	return 0
j:
	P = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = Fn23553(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn23977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, d, e, C, D, c, E, F, G, H, n, K, L, h, N, O i
	var P, Q, o, R, S, T, q, V, r, b, f, W, s, X, Y, t i
	var Z, aa, w, ab, ac, ad, k, ae, af, ag, ah, ai, x, y, z, aj i
	var g i
	var l j
	_ = ai
	A = m.G0
	d = A - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 436, 4)))
	switch e + -7 {
	case 0:
		goto f
	case 1:
		c = e
		goto c
	case 2:
		goto g
	default:
	}
	if e == 1 {
		goto h
	}
	c = e
c:
	if c < 7 {
		f = c
		goto d
	}
	E = *I(p.Add(a, v(u(l2))+100))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1716, 4)))
	if 6 < F {
		f = c
		goto d
	}
	G = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = G
	Fn52178(m, 1099, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = 1
e:
	m.G0 = d + 16
	return g
d:
	W = *I(p.Add(a, v(u(l2))+100))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 292, 4)))
	t = m.T0[Y].(func(*base.Module, i, i, i) i)(m, s, l0, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if t == 0 {
		goto i
	}
	aa = *I(p.Add(a, v(u(l2))+100))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	m.T0[ac].(func(*base.Module, i, i, i))(m, w, t, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	g = 1
	goto e
h:
	n = 2
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18379848), 4)))))
	if K == 1 {
		b = n
		goto a
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1680, 1))))
	if L == 0 {
		b = n
		goto a
	}
	h = 2
	N = *I(p.Add(a, v(u(l0))+1640))
	if N == h {
		b = h
		goto a
	}
	O = *I(p.Add(a, v(u(l2))+100))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if u(Q+-5) < 4 {
		b = h
		goto a
	}
	o = 5
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R<<2)), 17905328, 1))))
	if S&1 != 0 {
		b = o
		goto a
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 568, 1))))
	if T != 1 {
		goto j
	}
	b = o
a:
	f = b
	goto d
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4580, 4)))
	c = D
	goto c
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4576, 4)))
	c = C
	goto c
b:
	return 0
j:
	q = 2
	V = *I(p.Add(a, v(u(l0))+64))
	if V < q {
		goto k
	}
	r = 5
l:
	b = r
	goto a
k:
	r = q
	goto l
i:
	k = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	if ae == k {
		g = k
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	ag = *I(p.Add(a, v(u(l2))+100))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 8)))
	ai = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		goto m
	}
	x = 8
n:
	if l&1 == 0 {
		goto o
	}
	y = 32
p:
	if f < 6 {
		goto q
	}
	z = y
r:
	Fn22891(m, af, l0, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	g = k
	goto e
m:
	x = 4
	goto n
o:
	y = 16
	goto p
q:
	z = x
	goto r
}
func Fn25022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, n, c, o, q, r, s, t, w, x, e, d, k, y, l, z i
	var A, C, D, g, f, E, F i
	var G j
	h = 0
	n = m.G0
	c = n - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	*I(p.Add(a, v(u(c))+24)) = h
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	if l4 == 0 {
		e = l1
		d = l2
		goto a
	}
	if l3 == l4 {
		e = l1
		d = l2
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	r = Fn9471(m, o, q)
	a = m.M
	if l4 == 15060140 {
		e = l1
		d = l2
		goto a
	}
	if l3 == 15060140 {
		e = l1
		d = l2
		goto a
	}
	if r == 0 {
		e = l1
		d = l2
		goto a
	}
	s = Fn28755(m, c+12, l1, l2, l3, l4, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s != 0 {
		f = 1
		goto b
	}
	w = *I(p.Add(a, v(u(c))+16))
	x = *I(p.Add(a, v(u(c))+12))
	e = x
	d = w
a:
	k = 1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if y == 0 {
		f = k
		goto b
	}
	l = Fn52155(m, l0+12, e, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l
	if l == 0 {
		f = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = d
	*I(p.Add(a, v(u(l0))+64)) = g + 8
	f = 0
b:
	E = i(*B(p.Add(a, v(u(c))+28)))
	if E != 1 {
		goto d
	}
	F = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, F)
	a = m.M
d:
	m.G0 = c + 32
	return f
c:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if C != 1 {
		goto e
	}
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	return 0
}
func Fn25251(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, c, l, n, o, e, q, r, s, t, b, D, w, E, F i
	var x, f, y, z, g, G, H, A, h, k, K, B, L i
	var N, O j
	C = m.G0
	d = C - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	B = c + 8
c:
	*I(p.Add(a, v(u(l0))+4)) = B
	m.G0 = d + 32
	return
d:
	Fn25256(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = (c - n) >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto d
	}
	q = l - n
	r = q >> 2
	if u(e) < u(r) {
		goto e
	}
	s = e
f:
	if u(q) < 2147483640 {
		goto g
	}
	t = 536870911
h:
	b = Fn25254(m, d+12, t, o, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = O
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = F - x
	y = E - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, y, x, f)
i:
	z = w + 8
	*I(p.Add(a, v(u(l0))+4)) = z
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, v(u(b))+8)) = g
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = H
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (A-h+7)&-8
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, K-k)
	a = m.M
k:
	B = z
	goto c
e:
	s = r
	goto f
g:
	t = s
	goto h
a:
	return
}
func Fn25267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, c, l, n, o, e, q, r, s, t, b, D, w, E, F i
	var x, f, y, z, g, G, H, A, h, k, K, B, L i
	var N, O j
	C = m.G0
	d = C - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(l) <= u(c) {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = N
	B = c + 8
c:
	*I(p.Add(a, v(u(l0))+4)) = B
	m.G0 = d + 32
	return
d:
	Fn25256(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *I(p.Add(a, u(l0)))
	o = (c - n) >> 3
	e = o + 1
	if 536870912 <= u(e) {
		goto d
	}
	q = l - n
	r = q >> 2
	if u(e) < u(r) {
		goto e
	}
	s = e
f:
	if u(q) < 2147483640 {
		goto g
	}
	t = 536870911
h:
	b = Fn25254(m, d+12, t, o, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = O
	E = *I(p.Add(a, v(u(b))+4))
	F = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	f = F - x
	y = E - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, y, x, f)
i:
	z = w + 8
	*I(p.Add(a, v(u(l0))+4)) = z
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = y
	*I(p.Add(a, v(u(b))+8)) = g
	G = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = H
	*I(p.Add(a, v(u(b))+12)) = G
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if A == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (A-h+7)&-8
j:
	k = *I(p.Add(a, u(b)))
	if k == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, k, K-k)
	a = m.M
k:
	B = z
	goto c
e:
	s = r
	goto f
g:
	t = s
	goto h
a:
	return
}
func Fn25460(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, h, r, j, l, s, f, t, g, n, w, x, y, z, A i
	var C, D, E, c, F, e, o, G, J, K, L, N, O, P, Q, R i
	var S, T, U, V, W, X, Y, Z, aa, b i
	d = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	if q != 0 {
		b = d
		goto a
	}
	h = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 372, 4)))
	if r == 0 {
		b = d
		goto a
	}
	j = *I(p.Add(a, v(u(h))+320))
	if j == 0 {
		b = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	if l == 0 {
		b = d
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 194, 1))))
	if s&4 == 0 {
		b = d
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+160))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if t&1 == 0 {
		b = d
		goto a
	}
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4)))
	x = *I(p.Add(a, k[25]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i) i)(m, n, w, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if A != 0 {
		b = g
		goto a
	}
	D = *I(p.Add(a, v(u(f))+12))
	if D != 1 {
		b = g
		goto a
	}
	E = *I(p.Add(a, v(u(f))+52))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	if F != 0 {
		b = g
		goto a
	}
	e = 0
	o = *I(p.Add(a, k[13]))
	G = *I(p.Add(a, v(u(c))+40))
	J = *I(p.Add(a, k[26]))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, o, G, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		b = e
		goto a
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 172, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 8 {
		b = e
		goto a
	}
	T = *I(p.Add(a, u(c)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 12, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		b = e
		goto a
	}
	X = i(*B(p.Add(a, v(u(c))+100)))
	if X&1 == 0 {
		b = e
		goto a
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 107, 1))))
	if Y&1 == 0 {
		b = e
		goto a
	}
	Z = *I(p.Add(a, v(u(c))+8))
	if Z != 4 {
		b = e
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+160))
	b = base.B2i32(aa != 0)
a:
	return b
b:
	return 0
}
func Fn25968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, e, ag, E, f, b, ah, F, ai, G, H, aj, ak, K, al, am i
	var an, ao, ap, L, w, x, y, z, A, aq, N, g, c, ar, O, as i
	var P, Q, at, au, R, av, aw, ax, ay, az, S, B, C, D, n, o i
	var k, T, U, V, l, aA, W, h, d, aB, X, aC, Y, Z, aD, aE i
	var aa, aF, aG, aH, aI, aJ, q, ab i
	var r, aK, ac, aL, aM, s, aN, ad, aO, aP, t, aQ, ae, aR, aS j
	af = m.G0
	e = af - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l0
	*I(p.Add(a, v(u(e))+8)) = l1
	ag = m.G0
	E = ag - 48
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, E, b, i(48))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	F = *I(p.Add(a, v(u(b))+48))
	r = 0
	*J(p.Add(a, v(u(b))+48)) = r
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	G = *I(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(b))+64)) = r
	H = b + 56
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, v(u(b))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8))) = r
	K = b + 72
	al = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = r
	*I(p.Add(a, v(u(b))+48)) = F
	*I(p.Add(a, v(u(b))+64)) = G
	base.MemoryCopy(m, b, f, i(48))
	if b == f {
		goto b
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8)))
	an = *I(p.Add(a, v(u(f))+48))
	*I(p.Add(a, v(u(b))+48)) = an
	ao = *I(p.Add(a, v(u(f))+52))
	*I(p.Add(a, v(u(b))+52)) = ao
	*J(p.Add(a, v(u(b))+56)) = aK
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = ac
	ap = *I(p.Add(a, v(u(b))+72))
	if ap == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+72)) = 0
c:
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 8)))
	*J(p.Add(a, v(u(b))+64)) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8)))
	*J(p.Add(a, v(u(b))+72)) = aM
b:
	base.MemoryCopy(m, f, E, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 76, 4))) = am
	*I(p.Add(a, v(u(f))+72)) = al
	*I(p.Add(a, v(u(f))+68)) = ai
	*I(p.Add(a, v(u(f))+64)) = G
	*I(p.Add(a, v(u(f))+60)) = ak
	*I(p.Add(a, v(u(f))+56)) = aj
	*I(p.Add(a, v(u(f))+52)) = ah
	*I(p.Add(a, v(u(f))+48)) = F
	L = 80
	w = l1 + L
	*I(p.Add(a, v(u(e))+8)) = w
	x = l0 + L
	*I(p.Add(a, v(u(e))+12)) = x
	if w != l2 {
		goto d
	}
	n = l1
	o = x
e:
	if o == n {
		goto a
	}
	*I(p.Add(a, v(u(e))+8)) = n
	k = n
	T = n
	U = o
f:
	V = T
	l = U + 80
g:
	aA = m.G0
	W = aA - 48
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, W, d, i(48))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	X = *I(p.Add(a, v(u(d))+48))
	t = 0
	*J(p.Add(a, v(u(d))+48)) = t
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	Y = *I(p.Add(a, v(u(d))+64))
	*J(p.Add(a, v(u(d))+64)) = t
	Z = d + 56
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aE = *I(p.Add(a, v(u(d))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = t
	aa = d + 72
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = t
	*I(p.Add(a, v(u(d))+48)) = X
	*I(p.Add(a, v(u(d))+64)) = Y
	base.MemoryCopy(m, d, h, i(48))
	if d == h {
		goto h
	}
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	aH = *I(p.Add(a, v(u(h))+48))
	*I(p.Add(a, v(u(d))+48)) = aH
	aI = *I(p.Add(a, v(u(h))+52))
	*I(p.Add(a, v(u(d))+52)) = aI
	*J(p.Add(a, v(u(d))+56)) = aQ
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h+56)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(h+48)), 0, 8))) = ae
	aJ = *I(p.Add(a, v(u(d))+72))
	if aJ == 0 {
		goto i
	}
	*I(p.Add(a, v(u(d))+72)) = 0
i:
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 8)))
	*J(p.Add(a, v(u(d))+64)) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 72, 8)))
	*J(p.Add(a, v(u(d))+72)) = aS
h:
	base.MemoryCopy(m, h, W, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4))) = aG
	*I(p.Add(a, v(u(h))+72)) = aF
	*I(p.Add(a, v(u(h))+68)) = aC
	*I(p.Add(a, v(u(h))+64)) = Y
	*I(p.Add(a, v(u(h))+60)) = aE
	*I(p.Add(a, v(u(h))+56)) = aD
	*I(p.Add(a, v(u(h))+52)) = aB
	*I(p.Add(a, v(u(h))+48)) = X
	*I(p.Add(a, v(u(e))+12)) = l
	q = V + 80
	*I(p.Add(a, v(u(e))+8)) = q
	if q != l2 {
		goto j
	}
	if l == k {
		goto a
	}
	*I(p.Add(a, v(u(e))+8)) = k
	V = k
	l = l + 80
	goto g
d:
	y = x
	z = l1
	A = w
k:
	aq = m.G0
	N = aq - 48
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4)))
	base.MemoryCopy(m, N, c, i(48))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	O = *I(p.Add(a, v(u(c))+48))
	s = 0
	*J(p.Add(a, v(u(c))+48)) = s
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	P = *I(p.Add(a, v(u(c))+64))
	*J(p.Add(a, v(u(c))+64)) = s
	Q = c + 56
	at = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	au = *I(p.Add(a, v(u(c))+60))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = s
	R = c + 72
	av = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = s
	*I(p.Add(a, v(u(c))+48)) = O
	*I(p.Add(a, v(u(c))+64)) = P
	base.MemoryCopy(m, c, g, i(48))
	if c == g {
		goto l
	}
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	ax = *I(p.Add(a, v(u(g))+48))
	*I(p.Add(a, v(u(c))+48)) = ax
	ay = *I(p.Add(a, v(u(g))+52))
	*I(p.Add(a, v(u(c))+52)) = ay
	*J(p.Add(a, v(u(c))+56)) = aN
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+56)), 0, 8))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(g+48)), 0, 8))) = ad
	az = *I(p.Add(a, v(u(c))+72))
	if az == 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+72)) = 0
m:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 64, 8)))
	*J(p.Add(a, v(u(c))+64)) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	*J(p.Add(a, v(u(c))+72)) = aP
l:
	base.MemoryCopy(m, g, N, i(48))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = aw
	*I(p.Add(a, v(u(g))+72)) = av
	*I(p.Add(a, v(u(g))+68)) = as
	*I(p.Add(a, v(u(g))+64)) = P
	*I(p.Add(a, v(u(g))+60)) = au
	*I(p.Add(a, v(u(g))+56)) = at
	*I(p.Add(a, v(u(g))+52)) = ar
	*I(p.Add(a, v(u(g))+48)) = O
	S = 80
	B = A + S
	*I(p.Add(a, v(u(e))+8)) = B
	C = y + S
	*I(p.Add(a, v(u(e))+12)) = C
	if y == z {
		goto n
	}
	D = z
o:
	if B != l2 {
		y = C
		z = D
		A = B
		goto k
	}
	n = D
	o = C
	goto e
n:
	D = A
	goto o
a:
	m.G0 = e + 16
	return o
j:
	if l == k {
		goto p
	}
	ab = k
q:
	k = ab
	T = q
	U = l
	goto f
p:
	ab = q
	goto q
}
func Fn26218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, d, g, n, o, e, f, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, h, H, k, J, K, L, N, O, c i
	var P j
	b = Fn26217(m, l0, 757432)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 292, 4)))
	if g == d {
		goto d
	}
	if l2 != 0 {
		c = b
		goto b
	}
	if g != 0 {
		e = b
		f = d
		goto c
	}
	c = b
b:
	return c
a:
	return 0
c:
	q = Fn52246(m, l0, 1550282, 9, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26217(m, l0, 864498)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn52246(m, l0, 1021240, 1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = j(*I(p.Add(a, v(u(l1))+292)))
	A = Fn26220(m, l0, P)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn52246(m, l0, 1550322, 3, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = s + e + base.B2i32(q != 0) + base.B2i32(w != 0) + base.B2i32(y != 0) + A + base.B2i32(D != 0) + base.B2i32(F != 0)
	if f != 0 {
		c = h
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	k = l2 + base.B2i32(H == 10)
	J = Fn9478(m, k)
	a = m.M
	K = Fn52246(m, l0, k, J, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn52246(m, l0, 1555618, 1, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = h + base.B2i32(K != 0) + base.B2i32(N != 0)
	goto b
d:
	if l2 == 0 {
		e = b
		f = d
		goto c
	}
	n = Fn52246(m, l0, 1550322, 3, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = b + base.B2i32(n != 0)
	f = 0
	goto c
}
func Fn26330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, e, h, k, d, y, z, l, f, n, A, C, D i
	var o, g, q, r, s i
	var E j
	t = m.G0
	c = t - 48
	m.G0 = c
	w = Fn26331(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		s = 1
		goto b
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	*J(p.Add(a, v(u(c))+20)) = 17592186048512
	h = 18399584
	*I(p.Add(a, v(u(c))+16)) = h
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 4192
	k = 17905984
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if d == 17905988 {
		goto c
	}
	if d == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn26332(m, c+8, l0, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	k = d + 4
	goto f
b:
	m.G0 = c + 48
	return s
a:
	return 0
e:
	s = r
	goto b
d:
	D = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if o == 0 {
		goto g
	}
	g = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, g)
	a = m.M
	if q != 0 {
		g = q
		goto h
	}
g:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
c:
	l = *I(p.Add(a, v(u(c))+8))
	if l == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	f = l
j:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if n != 0 {
		f = n
		goto j
	}
i:
	if l2&4 != 0 {
		r = 0
		goto e
	}
	A = Fn26333(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	r = A
	goto e
}
func Fn26503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, w, c, x, f, l, n, d, y, o, q, z, A, C, D, r i
	var E, F, g, G, s, h, H, t, J, K i
	var L j
	e = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = e
	x = 1
	*B(p.Add(a, v(u(c))+16)) = b(x)
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, v(u(c))+20)) = 9975944
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if l == e {
		goto c
	}
	*I(p.Add(a, v(u(c))+24)) = l
c:
	*I(p.Add(a, v(u(l1))+v(k[27]))) = c + 20
	if f == 0 {
		h = e
		goto b
	}
	n = l2
	d = f
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	if y == 0 {
		goto a
	}
	o = d + 196
	q = d
e:
	z = Fn15144(m, l1, n, q, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if z == 0 {
		goto g
	}
	h = 1
b:
	H = i(*B(p.Add(a, v(u(c))+16)))
	if H != 1 {
		goto h
	}
	t = *I(p.Add(a, v(u(c))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 6944, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	*I(p.Add(a, v(u(t))+v(k[27]))) = K
h:
	m.G0 = c + 32
	return h
i:
	h = 0
	goto b
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 212, 4)))
	if s != 0 {
		n = l3
		d = s
		goto d
	}
	goto i
f:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if D != 1 {
		goto j
	}
	r = *I(p.Add(a, v(u(c))+12))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6944, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	*I(p.Add(a, v(u(r))+v(k[27]))) = F
j:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return 0
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4)))
	if G != 0 {
		o = g + 196
		q = g
		goto e
	}
	goto a
	goto a
}
func Fn26650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, r, c, s, t, w, x, g, h, k, e, y, z, A, C, D i
	var E, F, d, G, l, H, K, n, L, N, o, O, P, q, Q i
	var R, S, T j
	_, _ = w, y
	f = 0
	r = m.G0
	c = r - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1024, 4)))
	w = Fn28764(m, c+12, 1529792, 4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f
	h = t + 408
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if e == 0 {
		goto d
	}
	if g&1 == 0 {
		goto e
	}
	y = Fn28764(m, c+12, 1553880, 2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, e, A, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = 1
		h = k
		goto c
	}
b:
	P = i(*B(p.Add(a, v(u(c))+28)))
	if P != 1 {
		goto f
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	Q = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Q)
	a = m.M
f:
	m.G0 = c + 32
	return base.B2i32(e == 0)
a:
	L = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if N != 1 {
		goto g
	}
	o = 0
	*I(p.Add(a, v(u(c))+24)) = o
	*B(p.Add(a, v(u(c))+28)) = b(o)
	O = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, O)
	a = m.M
g:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	return 0
d:
	d = c + 12
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if G != 1 {
		goto h
	}
	l = 0
	*I(p.Add(a, v(u(l1))+12)) = l
	*B(p.Add(a, v(u(l1))+16)) = b(l)
	H = *I(p.Add(a, u(l1)))
	Fn9058(m, H)
	a = m.M
	*J(p.Add(a, u(l1))) = 0
h:
	R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(l1))+8)) = R
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	*B(p.Add(a, v(u(l1))+16)) = b(K)
	S = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(l1))) = S
	n = 0
	*I(p.Add(a, v(u(d))+12)) = n
	*B(p.Add(a, v(u(d))+16)) = b(n)
	*J(p.Add(a, u(d))) = 0
	goto b
	goto b
}
func Fn26746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, q, r, s, t, w, x, y, d, f, e i
	var g, h, z, A, C, D, E, F, G, H, J, K, b i
	c = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 84, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 84, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if l != r {
		b = c
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 84, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		goto c
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	f = base.B2i32(u(d) < 15) & i(base.Ui32(i(31872))>>(uint(d)%32))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 98, 1))))
	if u(e+-10) < 5 {
		goto h
	}
	if e != 7 {
		goto i
	}
h:
	if f != 0 {
		goto e
	}
	b = c
a:
	return b
b:
	return 0
c:
	b = 1
	goto a
e:
	g = (d + 11) & 255
	h = base.B2i32(u(g) < 27) & i(base.Ui32(i(67109885))>>(uint(g)%32))
	if u(e+-247) < 8 {
		goto f
	}
	if e == 245 {
		goto f
	}
	if e != 15 {
		goto j
	}
f:
	if h != 0 {
		goto d
	}
	b = c
	goto a
i:
	if f != 0 {
		b = c
		goto a
	}
	goto e
d:
	if u(d+-247) < 8 {
		goto g
	}
	if d == 245 {
		goto g
	}
	if d != 15 {
		goto c
	}
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 292, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+44))
	if C != E {
		b = c
		goto a
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 292, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, v(u(l2))+44))
	if H != K {
		b = c
		goto a
	}
	goto c
j:
	if h != 0 {
		b = c
		goto a
	}
	goto d
	goto d
}
func Fn27012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, f, g, n, o, A, q, C, D, E, F, G, c, K, d, L i
	var e, r, s, N, k, j, t, w, x, O, P, Q, R, y, l, S i
	_ = E
	z = m.G0
	f = z - 208
	m.G0 = f
	g = 0
b:
	n = f + g
	if g == 192 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	if o != 0 {
		g = g + 1
		goto b
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, q, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16235(m, 424, G, 9685386)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	d = c + 20
	L = 17
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))) = b(L)
	e = 0
f:
	r = d + e
	if e == 192 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+7)), 0, 1))) = b(s)
	if s != 0 {
		e = e + 1
		goto f
	}
h:
	*H(p.Add(a, v(u(d))+2)) = h(e)
	k = 0
	j = e + 8
i:
	t = d + j
	if k == 192 {
		goto j
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		k = k + x
		j = j + x
		goto i
	}
k:
	P = j + -5
	*H(p.Add(a, u(d))) = h(P)
	Q = i(*H(p.Add(a, v(u(d))+2)))
	R = j - Q + -8
	*H(p.Add(a, v(u(d))+4)) = h(R)
	*I(p.Add(a, v(u(c))+420)) = 19370
	*I(p.Add(a, v(u(c))+416)) = 515174
	y = 0
	*I(p.Add(a, v(u(c))+16)) = y
	*J(p.Add(a, u(c))) = 10
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(c))+8)) = l
	if l == y {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = c + 8
l:
	*I(p.Add(a, v(u(c))+12)) = l3 + 4
	*I(p.Add(a, v(u(l3))+4)) = c
	S = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = S + 1
e:
	m.G0 = f + 208
	return base.B2i32(c == 0)
c:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(A)
	goto d
a:
	return 0
g:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+7)), 0, 1))) = b(N)
	goto h
j:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(O)
	goto k
}
func Fn27283(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var g, q, b, c, e, r, s, h, t, w, x, k, y, z, A, B i
	var C, D, E, l i
	var n d
	var o, f, F, G j
	g = 0
	q = m.G0
	b = q - 560
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 540, 4))) = g
	c = b + 544
	if base.F64_gt(l0, d(1e+18)) == g {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	*J(p.Add(a, u(c))) = 1000000000000000000
	e = 2
b:
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = -2
	k = 1
e:
	y = m.G1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	A = Fn65639(m, l0, 1, 511, b+24, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+536)) = A
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	D = Fn27278(m, z, 1, b+24, C, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = k | D
f:
	m.G0 = b + 560
	return l
d:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+552)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 544, 8)))
	*J(p.Add(a, v(u(b))+8)) = G
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	h = Fn27280(m, b+8, l1, l2, b+540)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn27277(m, s, b+540)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(b))+540))
	if x == 0 {
		l = h
		goto f
	}
	k = h
	goto e
c:
	if base.F64_lt(l0, d(-1e+18)) != 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
		*J(p.Add(a, u(c))) = -1000000000000000000
		e = 2
		goto b
	}
	if base.F64_gt(l0, d(0)) != 0 {
		goto g
	}
	n = base.F64_ceil(l0)
h:
	o = base.I64_trunc_sat_f64_s(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	f = base.I64_trunc_sat_f64_s(base.F64_nearest(base.F64_mul(base.F64_sub(l0, base.F64_convert_i64_s(o)), d(1e+09))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	if f < 1000000000 {
		goto i
	}
	*J(p.Add(a, v(u(c))+8)) = 999999999
	e = 0
	goto b
g:
	n = base.F64_floor(l0)
	goto h
i:
	if -1000000000 < f {
		goto j
	}
	*J(p.Add(a, v(u(c))+8)) = -999999999
j:
	e = 0
	goto b
a:
	return 0
}
func Fn27353(m *base.Module) {
	a := m.M
	var s, c, t, w, x, d, h, l, n, f, o, q, y, z, g, r i
	var A, C, D, E, F i
	var e, G, H, K, L, N j
	s = m.G0
	c = s - 32
	m.G0 = c
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906924, 1))))
	if t != 0 {
		goto b
	}
	w = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17906960, 4))) = w
	x = m.G0
	d = x - 32
	h = d + 8
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = e
	l = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = e
	n = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = e
	G = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, 17906928, 0, 8))) = G
	H = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, 17906936, 0, 8))) = H
	K = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, 17906944, 0, 8))) = K
	L = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, 17906952, 0, 8))) = L
	f = 0
	*J(p.Add(a, k[28])) = 0
	*J(p.Add(a, k[29])) = 4398046512128
	o = 18399584
	*I(p.Add(a, k[30])) = o
	*I(p.Add(a, k[31])) = o
	*I(p.Add(a, k[32])) = 4192
	*I(p.Add(a, k[33])) = f
	*B(p.Add(a, k[34])) = b(f)
	*I(p.Add(a, k[35])) = f
	q = Fn9012(m, 44)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	g = *I(p.Add(a, k[13]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = g
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = A
	*I(p.Add(a, v(u(c))+16)) = g
	C = *I(p.Add(a, v(u(r))+12))
	*I(p.Add(a, v(u(c))+20)) = C
	*I(p.Add(a, v(u(c))+12)) = z
	D = Fn27354(m, q, 10, c+24, c+16, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4))) = D
b:
	m.G0 = c + 32
	return
a:
	return
c:
	F = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, q, 44)
	a = m.M
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn27404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, w, x, c, y, z, h, j, A, d, C, D, E i
	var F, e, G, H, J, K, L, N, k, l, O, P, n, Q, f, R i
	var S, T, U, V, o, q, W, X, Y, Z, g i
	_ = T
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if r != 0 {
		goto c
	}
	b = *I(p.Add(a, v(u(l0))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		e = b
		goto d
	}
	c = b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	h = 2
	j = *I(p.Add(a, v(u(c))+36))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y+z<<(uint(h)%32)+i(u(j)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A+j&255<<(uint(h)%32))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		c = d
		goto e
	}
	e = d
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(J+-2) < 3 {
		k = 0
		goto f
	}
	L = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 300, 4)))
	k = N
f:
	l = 1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = Fn13925(m, l1, O, P, k, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = n
	if f == 0 {
		o = n
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+32))
	o = V
g:
	if o == 0 {
		g = l
		goto b
	}
c:
	q = 1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 97, 1))))
	if X != q {
		goto h
	}
	Y = Fn27400(m, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		g = q
		goto b
	}
h:
	g = 0
b:
	return g
a:
	return 0
}
func Fn27608(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var e, r, c, f, g, s, t, h, w, k, l, x, y, n, z, A i
	var C, D, o, q, E, F, G, H, J i
	var d, K j
	_, _, _ = A, D, E
	e = 0
	r = m.G0
	c = r - 672
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = 640
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = e
	*I(p.Add(a, v(u(c))+12)) = c + 32
	d = l2
	f = e
b:
	g = f + 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3+g<<2)), 0, 4)))
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, v(u(c))+16))
	k = w + -1
	l = Fn52155(m, t, h, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = k
	*I(p.Add(a, u(l1))) = l
d:
	y = i(*B(p.Add(a, v(u(c))+28)))
	if y != 1 {
		goto e
	}
	Fn9058(m, h)
	a = m.M
e:
	m.G0 = c + 672
	return l
f:
	d = j(v(d) >> 1)
	f = g
	goto b
a:
	G = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto g
	}
	J = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, J)
	a = m.M
g:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3+f<<2)), 0, 4)))
	z = Fn9478(m, n)
	a = m.M
	A = Fn28764(m, c+12, n, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto h
	}
	o = 1409526
i:
	if d&1 == 0 {
		goto j
	}
	q = 4
k:
	E = Fn28764(m, c+12, o, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto f
h:
	o = 1409548
	goto i
j:
	q = 5
	goto k
}
func Fn27702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, K, t, L, N, O, P, Q, f, g, c, w, h, R i
	var x, S, y, z, T, V, W, l, n, d, A, o, X, C, Y, D i
	var E, Z, aa, q i
	var ab, e, F, r, s j
	G = m.G0
	b = G - 64
	m.G0 = b
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	e = Fn27701(m, ab, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	F = e & -8589934592
	if F == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = F
	Fn52178(m, 3899, 0, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 1
b:
	m.G0 = b + 64
	return q
g:
	r = e & 268697344
	if r == 0 {
		s = e
		goto h
	}
	t = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1784, 1))))
	if L != t {
		goto c
	}
	N = *I(p.Add(a, v(u(l1))+1024))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 1084, 4)))
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+1756))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	f = 13249
	g = 0
	c = -40
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[5]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[6]))), 0, 4)))
	if f < h {
		goto d
	}
	if w+h <= f {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	x = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+(f-h)<<(uint(x)%32)+g<<(uint(x)%32))), 0, 4)))
	z = S
j:
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = u(r)
	Fn25222(m, l1, 1, 13249, z, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = e & 8321237247
h:
	if s&2147483648 == 0 {
		goto k
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	l = 3090
	n = 0
	d = -40
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[5]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[6]))), 0, 4)))
	if l < o {
		goto e
	}
	if A+o <= l {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	C = 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+(l-o)<<(uint(C)%32)+n<<(uint(C)%32))), 0, 4)))
	E = Y
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 887947
	Fn25222(m, l1, 1, 3090, E, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
k:
	*J(p.Add(a, v(u(l2))+16)) = s
	q = 0
	goto b
a:
	return 0
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = r
	Fn52178(m, 3899, 0, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	q = t
	goto b
n:
	z = 433701
	goto j
d:
	y = c + 4
	if y != 0 {
		g = w + g
		c = y
		goto i
	}
	goto n
f:
	E = 433701
	goto m
e:
	D = d + 4
	if D != 0 {
		n = A + n
		d = D
		goto l
	}
	goto f
	goto f
}
func Fn28181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, r, s, d, t, w, x, b, e, f, y, z, A, g i
	var C, D, E, F, G, h, H, J, K, c, j, k, L, N, O, l i
	var P, Q i
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	if r == 3 {
		return 1
	}
	if l2 == 64 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1697, 1))))
	if s != 0 {
		return 0
	}
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if l0 == d {
		goto b
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 364, 4)))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+48))
	b = x
	e = 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 256, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, f, l0-d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = e + 1
	C = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 364, 4)))
	if u(g) < u(D) {
		b = b + 4
		e = g
		goto e
	}
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	F = Fn28182(m, l1, E, 1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l1))+56))
	if l0 == h {
		goto c
	}
	H = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 364, 4)))
	if J == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l1))+48))
	c = K
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 256, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, k, h-l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = j + 1
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 364, 4)))
	if u(l) < u(Q) {
		c = c + 4
		j = l
		goto f
	}
c:
	return F
a:
	return 0
}
func Fn28442(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, w, x, y, z, A, C, D, E, F, e, G, l, n, d, K i
	var o, L, f, N, g, q, r, O, P, Q, R, S, s i
	var T, t j
	_ = E
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	w = i(*B(p.Add(a, v(u(l0))+1989)))
	if w != 0 {
		l = c
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17827376, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	A = Fn20474(m, x, l0+776, c+44, y+z+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		s = 1
		goto c
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	T = *J(p.Add(a, v(u(l0))+1440))
	*J(p.Add(a, v(u(l0))+1440)) = T & -1048577
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6216, 4)))
	*I(p.Add(a, v(u(l0))+v(k[36]))) = D & -2
	E = Fn28509(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(e)
	*B(p.Add(a, v(u(c))+208)) = b(e)
	*I(p.Add(a, v(u(c))+40)) = -1
	*I(p.Add(a, v(u(c))+204)) = e
	G = *I(p.Add(a, v(u(l0))+v(k[37])))
	l = G
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if n == 0 {
		goto d
	}
	d = n
e:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(K)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	if o != 0 {
		d = o
		goto e
	}
d:
	Fn24168(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = f
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4)))
	if N != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+40)) = -1
f:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = t
	g = 0
	*I(p.Add(a, v(u(c))+308)) = g
	*J(p.Add(a, v(u(c))+296)) = t
	*H(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 2))) = h(g)
	Fn22830(m, c+320)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 368, 1))) = b(g)
	Fn52153(m, c+220)
	a = m.M
	q = l0 + 776
	r = 0
	Fn15023(m, q, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15023(m, q, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn28309(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 72, 4)))
	s = base.B2i32(S == 3)
c:
	return s
a:
	return 0
}
func Fn28914(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var aK, c, aa, aL, ab, ac, aM, ad, aN, aO, w, aP, ae, af, ag, ah i
	var ai, x, aj, ak, H, K, y, aQ, L, al, am, an, ao, l, N, aR i
	var z, aS, aT, aU, ap, aq, ar, n, o, as, at, O, aV, f, aW, A i
	var d, P, Q, aX, g, aY, C, R, e, S, h, au, aZ, T, k, av i
	var a0, D, V, a1, aw, ax, q, ay, r, az, E, F, G, s, a2, aA i
	var aB, a3, W, aC, a4, aD, aE, aF, t i
	var aG, a5, aH, X, Y, a6, Z, aI, a7, aJ j
	aK = m.G0
	c = aK - 64
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aL = *I(p.Add(a, u(l0)))
	ab = 8
	ac = 9
	aM = base.I32_div_s(aL+ab, ac)
	ad = 2
	aN = *I(p.Add(a, v(u(l0))+4))
	aO = base.I32_div_s(aN+ab, ac)
	w = aa
g:
	if u(aa+aM<<(uint(ad)%32)+aO<<(uint(ad)%32)) <= u(w) {
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aP == 0 {
		w = w + 4
		goto g
	}
	ae = i(*B(p.Add(a, v(u(l0))+12)))
	if l1 != 0 {
		goto i
	}
	af = 1
	if ae&af != 0 {
		goto j
	}
	ag = af
k:
	t = ag
a:
	m.G0 = c + 64
	return t
h:
	aJ = 0
	t = base.B2i32(l1 < aJ) - base.B2i32(aJ < l1)
	goto a
i:
	if (base.B2i32(-1 < l1)^ae)&1 != 0 {
		goto l
	}
	if l1 < 0 {
		goto m
	}
	ah = -1
n:
	t = ah
	goto a
j:
	ag = -1
	goto k
l:
	ai = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ai
	*I(p.Add(a, v(u(c))+16)) = 9
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	aG = 63
	a5 = j(v(l1) >> (uint(aG) % 64))
	*B(p.Add(a, v(u(c))+20)) = b(a5)
	aH = l1 >> (uint(aG) % 64)
	X = l1 ^ aH - aH
	x = c + 8
	if base.B2i32(X == 0) == ai {
		goto o
	}
	H = 1
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if H < K {
		goto q
	}
	y = K
r:
	*I(p.Add(a, u(x))) = y * 9
	if K == 0 {
		goto s
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	Z = X
	L = y<<2 + aQ + -4
	al = y
t:
	aI = base.I64_div_u_s(Z, j(1000000000))
	a7 = aI*3294967296 + Z
	*U(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = u(a7)
	am = al + -1
	if am != 0 {
		Z = aI
		L = L + -4
		al = am
		goto t
	}
s:
	an = i(*B(p.Add(a, v(u(l0))+12)))
	ao = i(*B(p.Add(a, v(u(c))+20)))
	if an != ao {
		goto u
	}
	l = 8
	N = c + l
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	z = 9
	aS = base.I32_div_s(aR+l, z)
	aT = *I(p.Add(a, v(u(l0))+4))
	aU = base.I32_div_s(aT+l, z)
	ap = *I(p.Add(a, u(N)))
	aq = base.I32_div_s(ap+l, z)
	ar = 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	o = *I(p.Add(a, v(u(l0))+16))
	as = *I(p.Add(a, u(l0)))
	at = base.I32_div_s(as+l, z)
	O = o + at<<(uint(ar)%32)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aV != 0 {
		d = o
		P = at
		goto v
	}
	if as < 1 {
		A = o
		goto c
	}
	f = o + 4
w:
	if u(O) <= u(f) {
		A = f
		goto c
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aW == 0 {
		f = f + 4
		goto w
	}
	A = f
c:
	d = A
	P = (O - A) >> 2
v:
	Q = n + aq<<(uint(ar)%32)
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if aX != 0 {
		R = aq
		e = n
		goto x
	}
	if ap < 1 {
		C = n
		goto d
	}
	g = n + 4
y:
	if u(Q) <= u(g) {
		C = g
		goto d
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if aY == 0 {
		g = g + 4
		goto y
	}
	C = g
d:
	R = (Q - C) >> 2
	e = C
x:
	if R <= P {
		goto z
	}
	W = 1
e:
	aC = W
A:
	a4 = i(*B(p.Add(a, v(u(l0))+12)))
	if a4 == aC {
		goto B
	}
	aD = -1
C:
	aE = aD
D:
	t = aE
	goto a
m:
	ah = 1
	goto n
o:
	aj = 0
	Y = X
E:
	ak = aj + 1
	a6 = base.I64_div_u_s(Y, j(1000000000))
	if 999999999 < v(Y) {
		aj = ak
		Y = a6
		goto E
	}
	H = ak
	goto p
q:
	y = H
	goto r
u:
	if u(ao) < u(an) {
		goto F
	}
	aF = 1
G:
	t = aF
	goto a
z:
	if R != P {
		goto f
	}
	S = aU<<2 + -4
H:
	h = O + S
	au = base.B2i32(u(h) < u(d))
	if u(h) < u(d) {
		goto I
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aZ == 0 {
		S = S + -4
		goto H
	}
I:
	T = aS<<2 + -4
J:
	k = Q + T
	av = base.B2i32(u(k) < u(e))
	if u(k) < u(e) {
		goto K
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if a0 == 0 {
		T = T + -4
		goto J
	}
K:
	if u(d) <= u(h) {
		goto L
	}
	E = d
	F = e
	G = au
	s = av
b:
	if G != 0 {
		goto M
	}
	if s != 0 {
		goto f
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aA = E
	aB = a2
N:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	W = base.B2i32(a3 < aB)
	goto e
f:
	aC = 0
	goto A
M:
	if s != 0 {
		goto O
	}
	W = 1
	goto e
L:
	if u(k) < u(e) {
		E = d
		F = e
		G = au
		s = av
		goto b
	}
	D = d
	V = e
P:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if a1 != aw {
		aA = D
		aB = aw
		goto N
	}
	ax = 4
	q = V + ax
	ay = base.B2i32(u(k) < u(q))
	r = D + ax
	az = base.B2i32(u(h) < u(r))
	if u(h) < u(r) {
		E = r
		F = q
		G = az
		s = ay
		goto b
	}
	if u(q) <= u(k) {
		D = r
		V = q
		goto P
	}
	E = r
	F = q
	G = az
	s = ay
	goto b
O:
	aE = 0
	goto D
B:
	aD = 1
	goto C
F:
	aF = -1
	goto G
}
func Fn29163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, A, n, o, c, C, D, E, j, b, d, e, f, g, h, r i
	var F, s, t, w, k, l, G, H, x, y, z i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if A == 0 {
		goto a
	}
	n = 771307
	o = 2
	c = *I(p.Add(a, v(u(q))+4))
	if 39 < c {
		goto j
	}
	switch c {
	case 0:
		j = l1
		goto c
	case 1, 2, 3:
		goto a
	case 4:
		goto e
	case 5:
		b = l1
		d = n
		e = o
		goto b
	case 6:
		goto f
	case 7, 8:
		goto g
	default:
	}
	if c == 30 {
		b = l1
		d = n
		e = o
		goto b
	}
a:
	return 0
h:
	return 1
b:
	if b == 0 {
		goto a
	}
	f = b
	g = d
	h = e
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 196, 4)))
	if r == 0 {
		goto l
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 608, 1))))
	if F == 0 {
		k = g
		l = h
		goto d
	}
	x = g
	y = h
m:
	z = *I(p.Add(a, v(u(f))+4))
	if z != 0 {
		f = z
		g = x
		h = y
		goto k
	}
	goto a
c:
	b = j
	d = 1000581
	e = 1
	goto b
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = E
	goto c
e:
	b = l1
	d = 917129
	e = 4
	goto b
g:
	b = l1
	d = 915573
	e = 8
	goto b
f:
	C = Fn29164(m, l0, 2, 771307, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	if C == 0 {
		goto n
	}
	goto h
j:
	switch c + -72 {
	case 0:
		j = l1
		goto c
	case 1:
		goto a
	case 2:
		goto g
	case 3:
		goto e
	default:
	}
	switch c + -40 {
	case 0:
		b = l1
		d = n
		e = o
		goto b
	case 1:
		goto f
	default:
	}
	if c == 51 {
		j = l1
		goto c
	}
	goto a
i:
	return 0
d:
	G = Fn29164(m, l0, l, k, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	if G != 0 {
		goto h
	}
	x = k
	y = l
	goto m
l:
	if h != 4 {
		k = g
		l = h
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 495, 1))))
	if s != 0 {
		goto o
	}
	t = 1000581
p:
	if s != 0 {
		goto q
	}
	w = 1
r:
	k = t
	l = w
	goto d
o:
	t = g
	goto p
q:
	w = 4
	goto r
}
func Fn30947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	l = 10841320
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
func Fn31546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, B, c, d, R, k, S, T, n, U, V, o, W, X, C i
	var Y, Z, D, aa, ab, ac, ad, ae, af, ag, ah, t, ai, aj, E, ak i
	var f, F, w, x, h, y, q, z, G, H, K, e, al, l, am, an i
	var r, ao, ap, s, aq, ar, L, as, at, N, au, av, aw, ax, ay, az i
	var aA, aB, A, aC, aD, O, aE, g, P i
	var aF, aG, aH, aI, aJ, aK j
	Q = m.G0
	b = Q - 80
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	B = i(u(l3+-2) >> 1)
	c = l0 + B*80
	d = l1 + -80
	R = m.G0
	k = R - 16
	m.G0 = k
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = Fn29558(m, S, T, c)
	a = m.M
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, U, V, d)
	a = m.M
	if n|o != 0 {
		goto f
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	C = Fn29555(m, W, X, c)
	a = m.M
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, v(u(l2))+4))
	D = Fn29555(m, Y, Z, d)
	a = m.M
	if C == D {
		goto g
	}
	f = base.B2i32(C < D)
a:
	m.G0 = k + 16
	if f == 0 {
		goto c
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aG
	F = b + 24
	base.MemoryCopy(m, F, l1+-56, i(52))
	x = B
	y = c
	z = d
	w = x
	h = y
	q = z
h:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aH
	G = 16
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(h+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8))) = aI
	H = h + 24
	base.MemoryCopy(m, q+24, H, i(52))
	if w == 0 {
		goto i
	}
	K = i(u(w+-1) >> 1)
	e = l0 + K*80
	al = m.G0
	l = al - 16
	m.G0 = l
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, v(u(l2))+4))
	r = Fn29558(m, am, an, e)
	a = m.M
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, ao, ap, b)
	a = m.M
	if r|s != 0 {
		goto j
	}
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	L = Fn29555(m, aq, ar, e)
	a = m.M
	as = *I(p.Add(a, u(l2)))
	at = *I(p.Add(a, v(u(l2))+4))
	N = Fn29555(m, as, at, b)
	a = m.M
	if L == N {
		goto k
	}
	g = base.B2i32(L < N)
b:
	m.G0 = l + 16
	if g != 0 {
		x = K
		y = e
		z = h
		w = x
		h = y
		q = z
		goto h
	}
i:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = aJ
	P = 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+P)), 0, 8))) = aK
	base.MemoryCopy(m, H, F, i(52))
c:
	m.G0 = b + 80
	return
f:
	if n != 0 {
		goto d
	}
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29555(m, ab, ac, c)
	a = m.M
	if ad != -1 {
		goto d
	}
	f = 1
	goto a
g:
	aa = Fn31539(m, k+15, c, d)
	a = m.M
	f = aa
	goto a
d:
	if o != 0 {
		goto l
	}
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, v(u(l2))+4))
	ag = Fn29555(m, ae, af, d)
	a = m.M
	if ag == -1 {
		f = 0
		goto a
	}
l:
	if n != o {
		f = base.B2i32(n < o)
		goto a
	}
	ah = *I(p.Add(a, v(u(l2))+4))
	t = Fn29558(m, ah, c, d)
	a = m.M
	if t == 0 {
		ai = Fn31539(m, k+15, c, d)
		a = m.M
		f = ai
		goto a
	}
	aj = *I(p.Add(a, v(u(l2))+4))
	E = Fn29558(m, aj, d, c)
	a = m.M
	if t != 0-E {
		ak = Fn31539(m, k+15, c, d)
		a = m.M
		f = ak
		goto a
	}
	f = base.B2i32(E < t)
	goto a
j:
	if r != 0 {
		goto e
	}
	av = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, v(u(l2))+4))
	ax = Fn29555(m, av, aw, e)
	a = m.M
	if ax != -1 {
		goto e
	}
	g = 1
	goto b
k:
	au = Fn31539(m, l+15, e, b)
	a = m.M
	g = au
	goto b
e:
	if s != 0 {
		goto m
	}
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, v(u(l2))+4))
	aA = Fn29555(m, ay, az, b)
	a = m.M
	if aA == -1 {
		g = 0
		goto b
	}
m:
	if r != s {
		g = base.B2i32(r < s)
		goto b
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	A = Fn29558(m, aB, e, b)
	a = m.M
	if A == 0 {
		aC = Fn31539(m, l+15, e, b)
		a = m.M
		g = aC
		goto b
	}
	aD = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, aD, b, e)
	a = m.M
	if A != 0-O {
		aE = Fn31539(m, l+15, e, b)
		a = m.M
		g = aE
		goto b
	}
	g = base.B2i32(O < A)
	goto b
}
func Fn33799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, q, e, r, s, h, f, t, w, x, y, z i
	var A j
	var B, C, E, F, G, H, I, K, L, k, N, O, P, g, Q d
	l = m.G0
	b = l - 48
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	Fn33800(m, b+40, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	C = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ge(base.F64_sub(B, C), d(6.283185307179586)) == 0 {
		goto d
	}
	*J(p.Add(a, v(u(b))+32)) = 4609753056924675352
	E = Fn29898(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+24)) = E
	F = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	c = 16
	q = m.G0
	e = q - c
	m.G0 = e
	r = Fn29441(m, b+c, b+24, e+15)
	a = m.M
	m.G0 = e + c
	if r == 0 {
		goto e
	}
	H = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+16)) = H
e:
	s = m.G0
	h = 16
	f = s - h
	m.G0 = f
	t = Fn29441(m, b+8, b+32, f+15)
	a = m.M
	m.G0 = f + h
	if t != 0 {
		goto f
	}
	I = *D(p.Add(a, v(u(b))+8))
	K = *D(p.Add(a, v(u(b))+32))
	if base.F64_lt(I, K) == 0 {
		goto b
	}
	w = Fn33801(m, b+32, l0, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
f:
	L = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+8)) = L
b:
	k = *D(p.Add(a, v(u(b))+16))
	N = *D(p.Add(a, v(u(b))+24))
	if base.F64_gt(k, N) == 0 {
		g = k
		goto c
	}
	y = Fn33801(m, b+24, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	O = *D(p.Add(a, v(u(b))+16))
	g = O
c:
	*D(p.Add(a, v(u(l1))+16)) = g
	Q = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l1))+40)) = Q
d:
	m.G0 = b + 48
	return
a:
	return
g:
	P = *D(p.Add(a, v(u(b))+24))
	g = P
	goto c
}
func Fn34256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, f, C, g, E, F, l, h, G, n, H, c, o i
	var q, K, L, r, s, N, e, t, w, O, P, x i
	var Q j
	var R, S, T, U, V, W, X, Y, Z, aa, y, ab, ac, ad, ae, k d
	var af d
	z = m.G0
	b = z - 48
	m.G0 = b
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = Q
	Fn34257(m, b+40, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	S = *D(p.Add(a, u(l1)))
	if base.F64_ge(base.F64_sub(R, S), d(6.283185307179586)) == 0 {
		goto d
	}
	*J(p.Add(a, v(u(b))+32)) = 4609753056924675352
	T = Fn29898(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+24)) = T
	U = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(b))+8)) = V
	f = 16
	C = m.G0
	g = C - f
	m.G0 = g
	E = Fn29441(m, b+f, b+24, g+15)
	a = m.M
	m.G0 = g + f
	if E == 0 {
		goto e
	}
	W = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+16)) = W
e:
	F = m.G0
	l = 16
	h = F - l
	m.G0 = h
	G = Fn29441(m, b+8, b+32, h+15)
	a = m.M
	m.G0 = h + l
	if G != 0 {
		goto f
	}
	X = *D(p.Add(a, v(u(b))+8))
	Y = *D(p.Add(a, v(u(b))+32))
	if base.F64_lt(X, Y) == 0 {
		goto b
	}
	n = 32
	H = m.G0
	c = H - n
	m.G0 = c
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, u(l0)))
	K = base.I32_div_s(o-q, i(24))
	if u(K) < 4 {
		r = 0
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*I(p.Add(a, v(u(c))+8)) = 10841392
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = Z
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = q
	L = Fn34262(m, c+8, c, l4)
	a = m.M
	r = base.B2i32(0 < L)
g:
	m.G0 = c + 32
	if r == 0 {
		goto b
	}
f:
	aa = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+8)) = aa
b:
	y = *D(p.Add(a, v(u(b))+16))
	ab = *D(p.Add(a, v(u(b))+24))
	if base.F64_gt(y, ab) == 0 {
		k = y
		goto c
	}
	s = 24
	N = m.G0
	e = N - 32
	m.G0 = e
	t = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	O = base.I32_div_s(t-w, s)
	if u(O) < 4 {
		x = 0
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = 0
	*I(p.Add(a, v(u(e))+8)) = 10841392
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = ac
	*I(p.Add(a, v(u(e))+4)) = t
	*I(p.Add(a, u(e))) = w
	P = Fn34262(m, e+8, e, l4)
	a = m.M
	x = base.B2i32(0 < P)
h:
	m.G0 = e + 32
	if x != 0 {
		goto i
	}
	ad = *D(p.Add(a, v(u(b))+16))
	k = ad
c:
	*D(p.Add(a, v(u(l1))+8)) = k
	af = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l1))+24)) = af
d:
	m.G0 = b + 48
	return
a:
	return
i:
	ae = *D(p.Add(a, v(u(b))+24))
	k = ae
	goto c
}
func Fn34279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, c, q, e, r, s, h, f, t, w, x, y, z i
	var A j
	var B, C, E, F, G, H, I, K, L, k, N, O, P, g, Q d
	l = m.G0
	b = l - 48
	m.G0 = b
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	Fn34280(m, b+40, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	C = *D(p.Add(a, u(l1)))
	if base.F64_ge(base.F64_sub(B, C), d(6.283185307179586)) == 0 {
		goto d
	}
	*J(p.Add(a, v(u(b))+32)) = 4609753056924675352
	E = Fn29898(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*D(p.Add(a, v(u(b))+24)) = E
	F = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, v(u(b))+16)) = F
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*D(p.Add(a, v(u(b))+8)) = G
	c = 16
	q = m.G0
	e = q - c
	m.G0 = e
	r = Fn29441(m, b+c, b+24, e+15)
	a = m.M
	m.G0 = e + c
	if r == 0 {
		goto e
	}
	H = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, v(u(b))+16)) = H
e:
	s = m.G0
	h = 16
	f = s - h
	m.G0 = f
	t = Fn29441(m, b+8, b+32, f+15)
	a = m.M
	m.G0 = f + h
	if t != 0 {
		goto f
	}
	I = *D(p.Add(a, v(u(b))+8))
	K = *D(p.Add(a, v(u(b))+32))
	if base.F64_lt(I, K) == 0 {
		goto b
	}
	w = Fn33801(m, b+32, l0, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
f:
	L = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+8)) = L
b:
	k = *D(p.Add(a, v(u(b))+16))
	N = *D(p.Add(a, v(u(b))+24))
	if base.F64_gt(k, N) == 0 {
		g = k
		goto c
	}
	y = Fn33801(m, b+24, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto g
	}
	O = *D(p.Add(a, v(u(b))+16))
	g = O
c:
	*D(p.Add(a, v(u(l1))+8)) = g
	Q = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, v(u(l1))+24)) = Q
d:
	m.G0 = b + 48
	return
a:
	return
g:
	P = *D(p.Add(a, v(u(b))+24))
	g = P
	goto c
}
func Fn35349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, f, z, d, A, B, C, j, k, D, l, E, F, G, H, b i
	var J, n, K, g, o, h, L, e, N, O, P, q, r, Q, s, R i
	var S, T, U, c, V, W, X, t, Y, w, Z, aa, ab, x i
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
	Fn35345(m, l4, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	w = 2
	*I(p.Add(a, v(u(l0))+96)) = w
	*I(p.Add(a, v(u(l0))+32)) = w
g:
	Fn35345(m, l4, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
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
	Fn35345(m, l4, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto g
h:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35345(m, l4, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
func Fn35748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, l, n, d, o, b, e, f, q, r, s, t, g, w, h i
	var x, y, z, j i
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
	Fn35744(m, l4, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 2
	*I(p.Add(a, v(u(l0))+96)) = h
	*I(p.Add(a, v(u(l0))+32)) = h
e:
	Fn35744(m, l4, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	Fn35744(m, l4, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+96)) = 2
	goto e
f:
	*I(p.Add(a, v(u(l0))+96)) = 1
	*I(p.Add(a, v(u(l0))+32)) = 3
	*I(p.Add(a, v(u(l0))+16)) = l2
	Fn35744(m, l4, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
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
func Fn36262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, B, c, d, R, k, S, T, n, U, V, o, W, X, C i
	var Y, Z, D, aa, ab, ac, ad, ae, af, ag, ah, t, ai, aj, E, ak i
	var f, F, w, x, h, y, q, z, G, H, K, e, al, l, am, an i
	var r, ao, ap, s, aq, ar, L, as, at, N, au, av, aw, ax, ay, az i
	var aA, aB, A, aC, aD, O, aE, g, P i
	var aF, aG, aH, aI, aJ, aK j
	Q = m.G0
	b = Q - 80
	m.G0 = b
	if l3 < 2 {
		goto c
	}
	B = i(u(l3+-2) >> 1)
	c = l0 + B*80
	d = l1 + -80
	R = m.G0
	k = R - 16
	m.G0 = k
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = Fn29558(m, S, T, c)
	a = m.M
	U = *I(p.Add(a, u(l2)))
	V = *I(p.Add(a, v(u(l2))+4))
	o = Fn29558(m, U, V, d)
	a = m.M
	if n|o != 0 {
		goto f
	}
	W = *I(p.Add(a, u(l2)))
	X = *I(p.Add(a, v(u(l2))+4))
	C = Fn29555(m, W, X, c)
	a = m.M
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, v(u(l2))+4))
	D = Fn29555(m, Y, Z, d)
	a = m.M
	if C == D {
		goto g
	}
	f = base.B2i32(C < D)
a:
	m.G0 = k + 16
	if f == 0 {
		goto c
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = aF
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10841320
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1+-72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aG
	F = b + 24
	base.MemoryCopy(m, F, l1+-56, i(52))
	x = B
	y = c
	z = d
	w = x
	h = y
	q = z
h:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = aH
	G = 16
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(h+G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 8))) = aI
	H = h + 24
	base.MemoryCopy(m, q+24, H, i(52))
	if w == 0 {
		goto i
	}
	K = i(u(w+-1) >> 1)
	e = l0 + K*80
	al = m.G0
	l = al - 16
	m.G0 = l
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, v(u(l2))+4))
	r = Fn29558(m, am, an, e)
	a = m.M
	ao = *I(p.Add(a, u(l2)))
	ap = *I(p.Add(a, v(u(l2))+4))
	s = Fn29558(m, ao, ap, b)
	a = m.M
	if r|s != 0 {
		goto j
	}
	aq = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, v(u(l2))+4))
	L = Fn29555(m, aq, ar, e)
	a = m.M
	as = *I(p.Add(a, u(l2)))
	at = *I(p.Add(a, v(u(l2))+4))
	N = Fn29555(m, as, at, b)
	a = m.M
	if L == N {
		goto k
	}
	g = base.B2i32(L < N)
b:
	m.G0 = l + 16
	if g != 0 {
		x = K
		y = e
		z = h
		w = x
		h = y
		q = z
		goto h
	}
i:
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = aJ
	P = 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+P)), 0, 8))) = aK
	base.MemoryCopy(m, H, F, i(52))
c:
	m.G0 = b + 80
	return
f:
	if n != 0 {
		goto d
	}
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, v(u(l2))+4))
	ad = Fn29555(m, ab, ac, c)
	a = m.M
	if ad != -1 {
		goto d
	}
	f = 1
	goto a
g:
	aa = Fn31539(m, k+15, c, d)
	a = m.M
	f = aa
	goto a
d:
	if o != 0 {
		goto l
	}
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, v(u(l2))+4))
	ag = Fn29555(m, ae, af, d)
	a = m.M
	if ag == -1 {
		f = 0
		goto a
	}
l:
	if n != o {
		f = base.B2i32(o < n)
		goto a
	}
	ah = *I(p.Add(a, v(u(l2))+4))
	t = Fn29558(m, ah, c, d)
	a = m.M
	if t == 0 {
		ai = Fn31539(m, k+15, c, d)
		a = m.M
		f = ai
		goto a
	}
	aj = *I(p.Add(a, v(u(l2))+4))
	E = Fn29558(m, aj, d, c)
	a = m.M
	if t != 0-E {
		ak = Fn31539(m, k+15, c, d)
		a = m.M
		f = ak
		goto a
	}
	f = base.B2i32(t < E)
	goto a
j:
	if r != 0 {
		goto e
	}
	av = *I(p.Add(a, u(l2)))
	aw = *I(p.Add(a, v(u(l2))+4))
	ax = Fn29555(m, av, aw, e)
	a = m.M
	if ax != -1 {
		goto e
	}
	g = 1
	goto b
k:
	au = Fn31539(m, l+15, e, b)
	a = m.M
	g = au
	goto b
e:
	if s != 0 {
		goto m
	}
	ay = *I(p.Add(a, u(l2)))
	az = *I(p.Add(a, v(u(l2))+4))
	aA = Fn29555(m, ay, az, b)
	a = m.M
	if aA == -1 {
		g = 0
		goto b
	}
m:
	if r != s {
		g = base.B2i32(s < r)
		goto b
	}
	aB = *I(p.Add(a, v(u(l2))+4))
	A = Fn29558(m, aB, e, b)
	a = m.M
	if A == 0 {
		aC = Fn31539(m, l+15, e, b)
		a = m.M
		g = aC
		goto b
	}
	aD = *I(p.Add(a, v(u(l2))+4))
	O = Fn29558(m, aD, b, e)
	a = m.M
	if A != 0-O {
		aE = Fn31539(m, l+15, e, b)
		a = m.M
		g = aE
		goto b
	}
	g = base.B2i32(A < O)
	goto b
}
func Fn36436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	y = Fn36420(m, l2, l, n)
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
	A = Fn36420(m, l2, t, b)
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
func Fn36894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, w, x, k, y, l, z, A, g, h, f, C, D, n i
	var E, F, G, H, K, L, N, O, d, P, o, Q, e, R, q, S i
	var r i
	var T j
	_ = H
	s = m.G0
	c = s - 32
	m.G0 = c
	t = Fn36686(m, l0, l1, 0, -1, 255)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	x = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(x)
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	*I(p.Add(a, v(u(l0))+80)) = -1
	y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if y&4096 != 0 {
		goto e
	}
	l = 3
f:
	*I(p.Add(a, v(u(l0))+52)) = l
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	g = A
	h = z
g:
	if g != 0 {
		goto h
	}
	r = 0
i:
	m.G0 = c + 32
	return r
c:
	r = 1
	goto i
b:
	return 0
e:
	l = k
	goto f
j:
	e = c + 12
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if R != 1 {
		goto k
	}
	q = 0
	*I(p.Add(a, v(u(e))+12)) = q
	*B(p.Add(a, v(u(e))+16)) = b(q)
	S = *I(p.Add(a, u(e)))
	Fn9058(m, S)
	a = m.M
	*J(p.Add(a, u(e))) = 0
k:
	goto c
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 103, 1))))
	if C != 1 {
		goto d
	}
	D = i(*B(p.Add(a, v(u(f))+98)))
	if D == 255 {
		goto d
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(n)
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	E = *I(p.Add(a, u(f)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 220, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i))(m, f, l1, c+12, 1024)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9813(m, c+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+4)) = L
	*I(p.Add(a, u(c))) = 499611
	Fn52178(m, 1367, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto j
d:
	g = g + -1
	h = h + 4
	goto g
a:
	O = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 12
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if P != 1 {
		goto l
	}
	o = 0
	*I(p.Add(a, v(u(d))+12)) = o
	*B(p.Add(a, v(u(d))+16)) = b(o)
	Q = *I(p.Add(a, u(d)))
	Fn9058(m, Q)
	a = m.M
	*J(p.Add(a, u(d))) = 0
l:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto b
}
func Fn37036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, w, e, x, f, g, y, h, z, k, l, A, n, B, o d
	var C, E, F, G, H j
	var q, r, b, s, t i
	c = d(0)
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = C | 2199023255552
	q = *I(p.Add(a, v(u(l0))+8))
	if q == 0 {
		e = c
	} else {
		w = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
		e = w
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = E | 2199023255552
	r = *I(p.Add(a, v(u(l1))+8))
	if r == 0 {
		f = c
	} else {
		x = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
		f = x
	}
	F = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = F | 2199023255552
	b = *I(p.Add(a, v(u(l0))+8))
	if base.F64_eq(e, f) != 0 {
		l = d(0)
		if b == 0 {
			n = l
		} else {
			A = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			n = A
		}
		H = *J(p.Add(a, v(u(l1))+16))
		*J(p.Add(a, v(u(l1))+16)) = H | 2199023255552
		t = *I(p.Add(a, v(u(l1))+8))
		if t == 0 {
			o = l
		} else {
			B = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
			o = B
		}
		return base.F64_lt(n, o)
	}
	g = d(0)
	if b == 0 {
		h = g
	} else {
		y = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		h = y
	}
	G = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = G | 2199023255552
	s = *I(p.Add(a, v(u(l1))+8))
	if s == 0 {
		k = g
	} else {
		z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		k = z
	}
	return base.F64_lt(h, k)
}
func Fn39421(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, k, l, c, f, g, C, D, n, E, o, q, h, F, G, H i
	var J, d, r, s, K, L, N, O, t, w, P, x, j, y, z, Q i
	var R, A, S i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if e&k == k {
		goto a
	}
	l = 0
	c = l1
	f = l
	g = l
c:
	if c == l2 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if f&1 == 0 {
		j = e
		goto g
	}
	h = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = h
		r = e
		goto h
	}
	G = 50
	*B(p.Add(a, u(h))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l0))+20))
	d = H
	r = J
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		t = d
		w = s
		goto i
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	t = O
	w = N
i:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(P)
	x = w | 4
	*I(p.Add(a, v(u(l0))+20)) = x
	j = x
g:
	if g&1 == 0 {
		z = j
		goto j
	}
	y = j | 2
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if z == 7 {
		A = 1
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	A = R
k:
	S = A & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
	goto a
b:
	c = c + 144
	f = o
	g = q
	goto c
e:
	n = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E != n {
		goto a
	}
	o = f
	q = n
	goto b
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D == 2 {
		o = 1
		q = g
		goto b
	}
	goto a
	goto a
}
func Fn39445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, k, l, c, f, g, C, D, n, E, o, q, h, F, G, H i
	var J, d, r, s, K, L, N, O, t, w, P, x, j, y, z, Q i
	var R, A, S i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if e&k == k {
		goto a
	}
	l = 0
	c = l1
	f = l
	g = l
c:
	if c == l2 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if f&1 == 0 {
		j = e
		goto g
	}
	h = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = h
		r = e
		goto h
	}
	G = 50
	*B(p.Add(a, u(h))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l0))+20))
	d = H
	r = J
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		t = d
		w = s
		goto i
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	t = O
	w = N
i:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(P)
	x = w | 4
	*I(p.Add(a, v(u(l0))+20)) = x
	j = x
g:
	if g&1 == 0 {
		z = j
		goto j
	}
	y = j | 2
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if z == 7 {
		A = 1
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	A = R
k:
	S = A & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
	goto a
b:
	c = c + 144
	f = o
	g = q
	goto c
e:
	n = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E != n {
		goto a
	}
	o = f
	q = n
	goto b
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D == 2 {
		o = 1
		q = g
		goto b
	}
	goto a
	goto a
}
func Fn39553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, k, l, c, f, g, C, D, n, E, o, q, h, F, G, H i
	var J, d, r, s, K, L, N, O, t, w, P, x, j, y, z, Q i
	var R, A, S i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if e&k == k {
		goto a
	}
	l = 0
	c = l1
	f = l
	g = l
c:
	if c == l2 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if f&1 == 0 {
		j = e
		goto g
	}
	h = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = h
		r = e
		goto h
	}
	G = 50
	*B(p.Add(a, u(h))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l0))+20))
	d = H
	r = J
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		t = d
		w = s
		goto i
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	t = O
	w = N
i:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(P)
	x = w | 4
	*I(p.Add(a, v(u(l0))+20)) = x
	j = x
g:
	if g&1 == 0 {
		z = j
		goto j
	}
	y = j | 2
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if z == 7 {
		A = 1
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	A = R
k:
	S = A & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
	goto a
b:
	c = c + 144
	f = o
	g = q
	goto c
e:
	n = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E != n {
		goto a
	}
	o = f
	q = n
	goto b
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D == 2 {
		o = 1
		q = g
		goto b
	}
	goto a
	goto a
}
func Fn39577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, k, l, c, f, g, C, D, n, E, o, q, h, F, G, H i
	var J, d, r, s, K, L, N, O, t, w, P, x, j, y, z, Q i
	var R, A, S i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if e&k == k {
		goto a
	}
	l = 0
	c = l1
	f = l
	g = l
c:
	if c == l2 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch C + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
d:
	if f&1 == 0 {
		j = e
		goto g
	}
	h = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = h
		r = e
		goto h
	}
	G = 50
	*B(p.Add(a, u(h))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	J = *I(p.Add(a, v(u(l0))+20))
	d = H
	r = J
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		t = d
		w = s
		goto i
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	t = O
	w = N
i:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 9, 1))) = b(P)
	x = w | 4
	*I(p.Add(a, v(u(l0))+20)) = x
	j = x
g:
	if g&1 == 0 {
		z = j
		goto j
	}
	y = j | 2
	*I(p.Add(a, v(u(l0))+20)) = y
	z = y
j:
	if z == 7 {
		A = 1
		goto k
	}
	Q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 9, 1))))
	A = R
k:
	S = A & 1
	*B(p.Add(a, v(u(l0))+8)) = b(S)
	goto a
b:
	c = c + 144
	f = o
	g = q
	goto c
e:
	n = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E != n {
		goto a
	}
	o = f
	q = n
	goto b
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if D == 2 {
		o = 1
		q = g
		goto b
	}
	goto a
	goto a
}
func Fn39926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, ay, az, k, aA, aB, L, N, O, aC, P, c, l, w, aD, aE i
	var x, y, aF, Q, R, aG, z, A, aH, aI, S, T, U, aJ, V, e i
	var n, C, aK, aL, E, F, aM, W, X, aN, o, aO, aP, aQ, g, Y i
	var aR, aS, aT, h, aU, aV, aW, j, aX, aY, Z, aa, ab, aZ, ac, f i
	var q, G, a0, a1, H, J, a2, ad, ae, a3, r, af, ag, K, ah, ai i
	var aj i
	var a4, a5, ak, a6, a7, al, a8, a9, am, ba, bb, an, ao, bc, ap, aq d
	var bd, ar, be, bf, bg, bh, s, as, at, au, bi, av, bj, bk, bl, bm d
	var t, aw d
	switch l2 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = ax
a:
	a4 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	ak = base.F64_sub(a4, a5)
	a6 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	al = base.F64_sub(a6, a7)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 88, 8))) = base.F64_add(base.F64_mul(ak, ak), base.F64_mul(al, al))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if aA != 1 {
		goto m
	}
	aB = *I(p.Add(a, v(u(l1))+12))
	z = aB
n:
	a8 = *D(p.Add(a, v(u(l3))+8))
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	am = base.F64_sub(a8, a9)
	ba = *D(p.Add(a, v(u(l3))+16))
	bb = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 8)))
	an = base.F64_sub(ba, bb)
	ao = base.F64_add(base.F64_mul(am, am), base.F64_mul(an, an))
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 200, 8))) = ao
	bc = *D(p.Add(a, v(u(l3))+88))
	if base.F64_lt(bc, ao) == 0 {
		goto o
	}
	A = *I(p.Add(a, v(u(l1))+8))
	aH = i(*B(p.Add(a, v(u(l1))+16)))
	if aH != 1 {
		goto p
	}
	aI = *I(p.Add(a, v(u(l1))+12))
	o = aI
q:
	switch l2 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = aO
b:
	ap = d(0)
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	ar = *D(p.Add(a, v(u(g))+8))
	if base.F64_ne(bd, ar) != 0 {
		goto t
	}
	be = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	if base.F64_eq(be, aq) != 0 {
		s = ap
		goto c
	}
t:
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if base.F64_ne(bf, ar) != 0 {
		goto u
	}
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8)))
	if base.F64_eq(bg, aq) != 0 {
		s = ap
		goto c
	}
u:
	bh = Fn30740(m, A, o, g)
	a = m.M
	s = bh
c:
	as = d(0)
	Y = base.F64_gt(s, as)
	if Y|base.F64_lt(s, as) != 1 {
		goto d
	}
	K = Y
v:
	if K != 0 {
		goto w
	}
	ah = 2
x:
	*I(p.Add(a, v(u(l3))+40)) = ah
	if K != 0 {
		goto y
	}
	ai = 1
z:
	aj = ai
A:
	*I(p.Add(a, v(u(l3))+152)) = aj
	return
l:
	az = Fn39927(m, l0)
	a = m.M
	k = az
	goto a
k:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = ay
	goto a
m:
	L = *I(p.Add(a, v(u(l1))+8))
	N = L + 24
	O = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if N != aC {
		goto B
	}
	P = 0
C:
	c = N
	l = O
	w = P
e:
	switch w {
	case 0:
		goto D
	default:
	}
	aE = Fn29294(m, L, c)
	a = m.M
	if aE == 0 {
		goto E
	}
	x = c + 24
	y = *I(p.Add(a, u(l1)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if x == aF {
		goto F
	}
	Q = x
	R = y
G:
	c = Q
	l = R
	w = 1
	goto e
B:
	P = 1
	goto C
F:
	c = x
	l = y
	w = 0
	goto e
E:
	aG = 1
	*B(p.Add(a, v(u(l1))+16)) = b(aG)
	*I(p.Add(a, v(u(l1))+12)) = c
	z = c
	goto n
D:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Q = aD + 24
	R = l
	goto G
d:
	ag = 4
	*I(p.Add(a, v(u(l3))+40)) = ag
	aj = ag
	goto A
o:
	switch l2 + -1 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = aR
f:
	switch l2 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = aU
g:
	aX = i(*B(p.Add(a, v(u(l1))+16)))
	if aX != 1 {
		goto L
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	r = aY
M:
	at = d(0)
	au = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	av = *D(p.Add(a, v(u(r))+8))
	if base.F64_ne(bi, av) != 0 {
		goto N
	}
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if base.F64_eq(bj, au) != 0 {
		t = at
		goto h
	}
N:
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	if base.F64_ne(bk, av) != 0 {
		goto O
	}
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	if base.F64_eq(bl, au) != 0 {
		t = at
		goto h
	}
O:
	bm = Fn30740(m, h, j, r)
	a = m.M
	t = bm
h:
	aw = d(0)
	af = base.F64_lt(t, aw)
	if base.F64_gt(t, aw)|af == 1 {
		K = af
		goto v
	}
	goto d
p:
	S = *I(p.Add(a, v(u(l1))+8))
	T = S + 24
	U = *I(p.Add(a, u(l1)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	if T != aJ {
		goto P
	}
	V = 0
Q:
	e = T
	n = U
	C = V
i:
	switch C {
	case 0:
		goto R
	default:
	}
	aL = Fn29294(m, S, e)
	a = m.M
	if aL == 0 {
		goto S
	}
	E = e + 24
	F = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if E == aM {
		goto T
	}
	W = E
	X = F
U:
	e = W
	n = X
	C = 1
	goto i
P:
	V = 1
	goto Q
T:
	e = E
	n = F
	C = 0
	goto i
S:
	aN = 1
	*B(p.Add(a, v(u(l1))+16)) = b(aN)
	*I(p.Add(a, v(u(l1))+12)) = e
	o = e
	goto q
R:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	W = aK + 24
	X = n
	goto U
s:
	aQ = Fn39927(m, l0)
	a = m.M
	g = aQ
	goto b
r:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = aP
	goto b
I:
	aT = Fn39927(m, l0)
	a = m.M
	h = aT
	goto f
H:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = aS
	goto f
K:
	aW = Fn39927(m, l0)
	a = m.M
	j = aW
	goto g
J:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = aV
	goto g
L:
	Z = *I(p.Add(a, v(u(l1))+8))
	aa = Z + 24
	ab = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4)))
	if aa != aZ {
		goto V
	}
	ac = 0
W:
	f = aa
	q = ab
	G = ac
j:
	switch G {
	case 0:
		goto X
	default:
	}
	a1 = Fn29294(m, Z, f)
	a = m.M
	if a1 == 0 {
		goto Y
	}
	H = f + 24
	J = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 4)))
	if H == a2 {
		goto Z
	}
	ad = H
	ae = J
aa:
	f = ad
	q = ae
	G = 1
	goto j
V:
	ac = 1
	goto W
Z:
	f = H
	q = J
	G = 0
	goto j
Y:
	a3 = 1
	*B(p.Add(a, v(u(l1))+16)) = b(a3)
	*I(p.Add(a, v(u(l1))+12)) = f
	r = f
	goto M
X:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ad = a0 + 24
	ae = q
	goto aa
w:
	ah = 1
	goto x
y:
	ai = 2
	goto z
}
func Fn40030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var T, b, z, N, O, r, k, s, U, P, A, V, W, X, l, C i
	var Y, Z, n, E, aa, ab, ac, ad, ae i
	var F, G, af, ag, f, ah, ai, o, aj, ak, al, q, am, H, e, c d
	var J, K, Q, R, an, t, w, ao, ap, aq, ar, g, as, at, x, y d
	var au, av, aw, ax, h, ay d
	var S, L j
	_ = ad
	T = m.G0
	b = T - 48
	m.G0 = b
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	if base.F64_lt(F, d(0)) != 0 {
		goto f
	}
	G = F
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = G
	*D(p.Add(a, v(u(b))+32)) = G
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	f = base.F64_sub(af, ag)
	ah = *D(p.Add(a, v(u(l1))+8))
	ai = *D(p.Add(a, v(u(l2))+8))
	o = base.F64_sub(ah, ai)
	if base.F64_eq(o, o)&base.F64_eq(f, f) != 0 {
		goto h
	}
	e = base.F64_add(f, o)
a:
	c = base.F64_add(e, d(-1.5707963267948966))
	U = m.G0
	P = 16
	A = U - P
	m.G0 = A
	V = Fn29441(m, b+40, b+32, A+15)
	a = m.M
	m.G0 = A + P
	if V == 0 {
		goto i
	}
	Fn40036(m, l0, l2, c, b+40, l6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
j:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ac&1 == 0 {
		goto k
	}
	ad = Fn32201(m, l6, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
k:
	m.G0 = b + 48
	return
f:
	G = base.F64_abs(F)
	goto g
h:
	S = base.I64_reinterpret_f64(o)
	z = base.I32_wrap_i64(j(v(S) >> 32))
	N = base.I32_wrap_i64(S)
	if z+-1072693248|N == 0 {
		aj = Fn11980(m, f)
		a = m.M
		e = aj
		goto a
	}
	O = i(u(z)>>30) & 2
	L = base.I64_reinterpret_f64(f)
	r = O | base.I32_wrap_i64(j(v(L)>>63))
	k = base.I32_wrap_i64(j(v(L)>>32)) & 2147483647
	if k|base.I32_wrap_i64(L) != 0 {
		goto l
	}
	switch r {
	default:
		H = f
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	e = H
	goto a
l:
	s = z & 2147483647
	if s|N != 0 {
		goto o
	}
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
n:
	e = d(-3.141592653589793)
	goto a
m:
	e = d(3.141592653589793)
	goto a
o:
	if s != 2146435072 {
		goto p
	}
	if k == 2146435072 {
		ak = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826144, 8)))
		e = ak
		goto a
	}
	am = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826176, 8)))
	H = am
	goto e
p:
	if k == 2146435072 {
		goto q
	}
	if u(k) <= u(s+67108864) {
		goto r
	}
q:
	e = base.F64_copysign(d(1.5707963267948966), f)
	goto a
r:
	if O == 0 {
		goto s
	}
	if u(k+67108864) < u(s) {
		q = d(0)
		goto t
	}
s:
	al = Fn11980(m, base.F64_abs(base.F64_div(f, o)))
	a = m.M
	q = al
t:
	switch r {
	default:
		H = q
		goto e
	case 1:
		goto u
	case 2:
		goto v
	case 3:
	}
	e = base.F64_add(base.F64_add(q, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
v:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(q, d(-1.2246467991473532e-16)))
	goto a
u:
	e = base.F64_neg(q)
	goto a
i:
	J = *D(p.Add(a, v(u(b))+40))
	K = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, v(u(b))+24)) = base.F64_mul(base.F64_add(J, K), d(0.5))
	*I(p.Add(a, u(b))) = 10841320
	if l4 != 0 {
		goto w
	}
	Q = base.F64_sub(J, K)
x:
	R = base.F64_mul(Q, d(0.5))
	X = m.G0
	l = X - 16
	m.G0 = l
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto y
	}
	if u(C) < 1044816030 {
		g = d(1)
		goto b
	}
	an = Fn11982(m, c, d(0))
	a = m.M
	g = an
b:
	m.G0 = l + 16
	as = *D(p.Add(a, v(u(l2))+8))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(base.F64_mul(R, g), as)
	Z = m.G0
	n = Z - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto z
	}
	if u(E) < 1045430272 {
		h = c
		goto c
	}
	at = Fn11985(m, c, d(0), 0)
	a = m.M
	h = at
c:
	m.G0 = n + 16
	ay = *D(p.Add(a, v(u(l2))+16))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(base.F64_mul(R, h), ay)
	Fn40036(m, l0, b, c, b+24, l6)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		goto j
	}
d:
	return
w:
	Q = base.F64_sub(K, J)
	goto x
y:
	if !(u(C) < 2146435072) {
		g = base.F64_sub(c, c)
		goto b
	}
	Y = Fn11984(m, c, l)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	w = *D(p.Add(a, u(l)))
	switch Y & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	ao = Fn11982(m, w, t)
	a = m.M
	g = ao
	goto b
C:
	ar = Fn11985(m, w, t, 1)
	a = m.M
	g = ar
	goto b
B:
	aq = Fn11982(m, w, t)
	a = m.M
	g = base.F64_neg(aq)
	goto b
A:
	ap = Fn11985(m, w, t, 1)
	a = m.M
	g = base.F64_neg(ap)
	goto b
z:
	if !(u(E) < 2146435072) {
		h = base.F64_sub(c, c)
		goto c
	}
	aa = Fn11984(m, c, n)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	y = *D(p.Add(a, u(n)))
	switch aa & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	au = Fn11985(m, y, x, 1)
	a = m.M
	h = au
	goto c
F:
	ax = Fn11982(m, y, x)
	a = m.M
	h = base.F64_neg(ax)
	goto c
E:
	aw = Fn11985(m, y, x, 1)
	a = m.M
	h = base.F64_neg(aw)
	goto c
D:
	av = Fn11982(m, y, x)
	a = m.M
	h = av
	goto c
}
func Fn41049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, c, g, d, h, l, n, o, q, r, s, t, w, x, y i
	var e, z, A, B, C, D, f, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T i
	var U, V, W j
	_, _ = P, S
	k = m.G0
	b = k - 48
	m.G0 = b
	g = l0
	h = l1
	c = g
	d = h
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 44, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(t) < u(o) {
		g = d
		h = c
		c = g
		d = h
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = Fn30374(m, b+12, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn30375(m, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = D
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f == E {
		goto e
	}
	F = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, v(u(e))+4))
	H = Fn30376(m, F, G, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841392
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	m.T0[N].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
f:
	f = f + 24
	goto d
a:
	return 0
b:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn30377(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
e:
	P = Fn30377(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	m.G0 = b + 48
	return l3
}
func Fn41133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, d, g, e, h, t, w, x, y, z, A, B, C, D, E i
	var f, F, G, H, K, n, k, L, c, N, O, o, P, l, q, Q i
	var r, R, S, T, U, V, W, X, Y i
	var Z, aa, ab j
	_, _ = U, X
	s = m.G0
	b = s - 48
	m.G0 = b
	g = l0
	h = l1
	d = g
	e = h
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 44, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if u(B) < u(x) {
		g = e
		h = d
		d = g
		e = h
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = Fn29796(m, b+12, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	K = m.G0
	n = 16
	k = K - n
	m.G0 = k
	Fn29801(m, G, H, k+15)
	a = m.M
	m.G0 = k + n
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = L
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if c == N {
		goto e
	}
	O = *I(p.Add(a, u(f)))
	o = *I(p.Add(a, v(u(f))+4))
	P = m.G0
	l = P - 16
	m.G0 = l
	q = Fn29802(m, O, o, c, l+15)
	a = m.M
	if q != o {
		goto f
	}
	r = 0
g:
	m.G0 = l + 16
	if r == 0 {
		goto h
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = aa
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 10841320
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	m.T0[S].(func(*base.Module, i, i))(m, l3, b+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
h:
	c = c + 24
	goto d
a:
	return 0
b:
	W = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = Fn29799(m, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
e:
	U = Fn29799(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	m.G0 = b + 48
	return l3
f:
	Q = Fn29593(m, c, q)
	a = m.M
	r = Q ^ 1
	goto g
}
func Fn42180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, T, t, w, U, V, W, X, h, L, b, Y, x, y, Z, aa d
	var ab, ac, g, ad, z, A, ae, af, ag, ah, f, N, O, c, ai, aj d
	var B, C, ak, al, am, an, k, ao, E, F, ap, aq, ar, as, l, at d
	var P, Q d
	var au, n, G, av, R, S, aw, o, H, ax, ay, q, I, az, aA, r i
	var J, aB, aC, s, K, aD i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	au = m.G0
	n = au - 16
	m.G0 = n
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto f
	}
	if u(G) < 1045430272 {
		h = e
		goto a
	}
	T = Fn11985(m, e, d(0), 0)
	a = m.M
	h = T
a:
	m.G0 = n + 16
	L = base.F64_mul(e, e)
	R = -7
	b = base.F64_mul(e, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, d(0.00826809)), d(0.0218849))), d(0.895168)))
g:
	S = R + 1
	if S == 0 {
		goto h
	}
	aw = m.G0
	o = aw - 16
	m.G0 = o
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto i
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
	ay = m.G0
	q = ay - 16
	m.G0 = q
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto j
	}
	if u(I) < 1045430272 {
		f = b
		goto c
	}
	ad = Fn11985(m, b, d(0), 0)
	a = m.M
	f = ad
c:
	m.G0 = q + 16
	N = base.F64_add(g, d(2))
	O = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(f, N), b), base.F64_mul(h, d(3.5707963267948966))), base.F64_sub(base.F64_add(base.F64_mul(g, N), d(1)), base.F64_mul(f, f)))
	c = base.F64_sub(b, O)
	if base.F64_lt(base.F64_abs(O), d(1e-07)) == 0 {
		R = S
		b = c
		goto g
	}
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aA = m.G0
	r = aA - 16
	m.G0 = r
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto k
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
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_add(k, d(1)), base.F64_mul(ai, d(0.4222382003157712)))
	aC = m.G0
	s = aC - 16
	m.G0 = s
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto l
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
	Q = base.F64_mul(l, d(1.3265004281770023))
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = Q
	return
f:
	if !(u(G) < 2146435072) {
		h = base.F64_sub(e, e)
		goto a
	}
	av = Fn11984(m, e, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch av & 3 {
	default:
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	}
	U = Fn11985(m, w, t, 1)
	a = m.M
	h = U
	goto a
p:
	X = Fn11982(m, w, t)
	a = m.M
	h = base.F64_neg(X)
	goto a
o:
	W = Fn11985(m, w, t, 1)
	a = m.M
	h = base.F64_neg(W)
	goto a
n:
	V = Fn11982(m, w, t)
	a = m.M
	h = V
	goto a
h:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(at, d(0.4222382003157712))
	if base.F64_lt(b, d(0)) != 0 {
		goto q
	}
	P = d(1.3265004281770023)
r:
	Q = P
	goto m
i:
	if !(u(H) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	ax = Fn11984(m, b, o)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	y = *D(p.Add(a, u(o)))
	switch ax & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	Z = Fn11982(m, y, x)
	a = m.M
	g = Z
	goto b
u:
	ac = Fn11985(m, y, x, 1)
	a = m.M
	g = ac
	goto b
t:
	ab = Fn11982(m, y, x)
	a = m.M
	g = base.F64_neg(ab)
	goto b
s:
	aa = Fn11985(m, y, x, 1)
	a = m.M
	g = base.F64_neg(aa)
	goto b
j:
	if !(u(I) < 2146435072) {
		f = base.F64_sub(b, b)
		goto c
	}
	az = Fn11984(m, b, q)
	a = m.M
	z = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	A = *D(p.Add(a, u(q)))
	switch az & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	ae = Fn11985(m, A, z, 1)
	a = m.M
	f = ae
	goto c
x:
	ah = Fn11982(m, A, z)
	a = m.M
	f = base.F64_neg(ah)
	goto c
w:
	ag = Fn11985(m, A, z, 1)
	a = m.M
	f = base.F64_neg(ag)
	goto c
v:
	af = Fn11982(m, A, z)
	a = m.M
	f = af
	goto c
k:
	if !(u(J) < 2146435072) {
		k = base.F64_sub(c, c)
		goto d
	}
	aB = Fn11984(m, c, r)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	C = *D(p.Add(a, u(r)))
	switch aB & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	ak = Fn11982(m, C, B)
	a = m.M
	k = ak
	goto d
A:
	an = Fn11985(m, C, B, 1)
	a = m.M
	k = an
	goto d
z:
	am = Fn11982(m, C, B)
	a = m.M
	k = base.F64_neg(am)
	goto d
y:
	al = Fn11985(m, C, B, 1)
	a = m.M
	k = base.F64_neg(al)
	goto d
l:
	if !(u(K) < 2146435072) {
		l = base.F64_sub(c, c)
		goto e
	}
	aD = Fn11984(m, c, s)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	F = *D(p.Add(a, u(s)))
	switch aD & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	ap = Fn11985(m, F, E, 1)
	a = m.M
	l = ap
	goto e
D:
	as = Fn11982(m, F, E)
	a = m.M
	l = base.F64_neg(as)
	goto e
C:
	ar = Fn11985(m, F, E, 1)
	a = m.M
	l = base.F64_neg(ar)
	goto e
B:
	aq = Fn11982(m, F, E)
	a = m.M
	l = aq
	goto e
q:
	P = d(-1.3265004281770023)
	goto r
}
func Fn43037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, z, q, r, l, A, f, n, B, e, C, g, h, o i
	var s, D, E, t, F, j, b, G, H, w, x, J, y i
	_, _ = C, H
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if c < 0 {
		goto b
	}
	d = c
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if -1 < c {
		goto d
	}
	q = z
e:
	if d != q {
		j = k
		b = c
		goto a
	}
	r = 1
	if d < r {
		j = k
		b = c
		goto a
	}
	l = Fn52206(m, d<<3, 16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	if l == 0 {
		y = r
		goto g
	}
	f = 0
	n = l0 + 8
	B = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	C = base.B2i32(e < f)
	if e < f {
		goto h
	}
	g = e
i:
	h = f
	o = g
j:
	if o != 0 {
		goto k
	}
	s = -1
	if s < e {
		goto l
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn9058(m, D)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = d << 1
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = g
	j = g
	b = s
a:
	G = *I(p.Add(a, v(u(l0))+8))
	H = base.B2i32(b < 0)
	if b < 0 {
		goto m
	}
	w = l0 + 8
n:
	if b < 0 {
		goto o
	}
	x = b
p:
	if b < 0 {
		goto q
	}
	*I(p.Add(a, v(u(l0))+4)) = b + 1
r:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+x<<2)), 0, 4))) = J
	y = 0
g:
	return y
b:
	d = k
	goto c
d:
	q = 64
	goto e
f:
	return 0
h:
	g = B
	goto i
k:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if e < f {
		goto s
	}
	t = n
t:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(t+h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l+h)), 0, 4))) = F
	h = h + 4
	o = o + -1
	goto j
s:
	t = E
	goto t
m:
	w = G
	goto n
o:
	x = j
	goto p
q:
	*I(p.Add(a, v(u(l0))+12)) = j + 1
	goto r
}
func Fn43155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, h, A, C, D, j, E, c, F, G, k i
	var H, J, d, l, n, o, K, L, N, O, P, Q, R, S, q, r i
	var s, T, e, U, V, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	h = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	j = Fn30373(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 246 < u((F+-58)&255) {
		d = h
		goto c
	}
	G = 49
	*B(p.Add(a, u(c))) = b(G)
	d = h
c:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | d
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		e = n
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn29337(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = Fn29337(m, P, Q+-24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
f:
	q = *I(p.Add(a, v(u(l0))+16))
	if j < 1 {
		goto h
	}
	r = q | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
d:
	if e == 15 {
		f = g
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 9, 1))))
	f = V ^ 1
b:
	return f & 1
a:
	return 0
e:
	k = 2
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 246 < u((H+-58)&255) {
		d = k
		goto c
	}
	J = 49
	*B(p.Add(a, v(u(c))+2)) = b(J)
	d = k
	goto c
g:
	T = *I(p.Add(a, v(u(l0))+16))
	e = T
	goto d
h:
	s = q | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto d
}
func Fn43165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, h, A, C, D, j, E, c, F, G, k i
	var H, J, d, l, n, o, K, L, N, O, P, Q, R, S, q, r i
	var s, T, e, U, V, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	h = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	j = Fn29357(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 246 < u((F+-58)&255) {
		d = h
		goto c
	}
	G = 49
	*B(p.Add(a, u(c))) = b(G)
	d = h
c:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | d
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		e = n
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn29337(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = Fn29337(m, P, Q+-24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
f:
	q = *I(p.Add(a, v(u(l0))+16))
	if j < 1 {
		goto h
	}
	r = q | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
d:
	if e == 15 {
		f = g
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 9, 1))))
	f = V ^ 1
b:
	return f & 1
a:
	return 0
e:
	k = 2
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 246 < u((H+-58)&255) {
		d = k
		goto c
	}
	J = 49
	*B(p.Add(a, v(u(c))+2)) = b(J)
	d = k
	goto c
g:
	T = *I(p.Add(a, v(u(l0))+16))
	e = T
	goto d
h:
	s = q | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto d
}
func Fn43185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, h, A, C, D, j, E, c, F, G, k i
	var H, J, d, l, n, o, K, L, N, O, P, Q, R, S, q, r i
	var s, T, e, U, V, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	h = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	j = Fn30711(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 246 < u((F+-58)&255) {
		d = h
		goto c
	}
	G = 49
	*B(p.Add(a, u(c))) = b(G)
	d = h
c:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | d
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		e = n
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn29384(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = Fn29384(m, P, Q+-24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
f:
	q = *I(p.Add(a, v(u(l0))+16))
	if j < 1 {
		goto h
	}
	r = q | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
d:
	if e == 15 {
		f = g
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 9, 1))))
	f = V ^ 1
b:
	return f & 1
a:
	return 0
e:
	k = 2
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 246 < u((H+-58)&255) {
		d = k
		goto c
	}
	J = 49
	*B(p.Add(a, v(u(c))+2)) = b(J)
	d = k
	goto c
g:
	T = *I(p.Add(a, v(u(l0))+16))
	e = T
	goto d
h:
	s = q | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto d
}
func Fn43194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, y, g, z, h, A, C, D, j, E, c, F, G, k i
	var H, J, d, l, n, o, K, L, N, O, P, Q, R, S, q, r i
	var s, T, e, U, V, f i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if u(x) < 2 {
		f = 1
		goto b
	}
	g = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if z == 15 {
		f = g
		goto b
	}
	h = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	C = *I(p.Add(a, u(l0)))
	D = *I(p.Add(a, v(u(l0))+8))
	j = Fn30703(m, A, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	if j < 1 {
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if 246 < u((F+-58)&255) {
		d = h
		goto c
	}
	G = 49
	*B(p.Add(a, u(c))) = b(G)
	d = h
c:
	l = *I(p.Add(a, v(u(l0))+16))
	n = l | d
	*I(p.Add(a, v(u(l0))+16)) = n
	o = 12
	if l&o == o {
		e = n
		goto d
	}
	K = *I(p.Add(a, v(u(l0))+12))
	L = *I(p.Add(a, v(u(l1))+4))
	N = Fn29384(m, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	R = Fn29384(m, P, Q+-24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
f:
	q = *I(p.Add(a, v(u(l0))+16))
	if j < 1 {
		goto h
	}
	r = q | 4
	*I(p.Add(a, v(u(l0))+16)) = r
	e = r
d:
	if e == 15 {
		f = g
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+4))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 9, 1))))
	f = V ^ 1
b:
	return f & 1
a:
	return 0
e:
	k = 2
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if 246 < u((H+-58)&255) {
		d = k
		goto c
	}
	J = 49
	*B(p.Add(a, v(u(c))+2)) = b(J)
	d = k
	goto c
g:
	T = *I(p.Add(a, v(u(l0))+16))
	e = T
	goto d
h:
	s = q | 8
	*I(p.Add(a, v(u(l0))+16)) = s
	e = s
	goto d
}
func Fn43564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, c, f, t, g, h, j, d, w, x, y, l, n, o i
	var q, z, k, r, A i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, u(l0)))
	if u(s-b) < u(l3) {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+4))
	c = e - b
	if u(l3) <= u(c) {
		goto f
	}
	f = l1 + c
	if e == b {
		g = e
		goto g
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l1, c)
h:
	t = *I(p.Add(a, v(u(l0))+4))
	g = t
g:
	h = l2 - f
	if l2 == f {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryCopy(m, g, f, h)
a:
	*I(p.Add(a, v(u(l0))+4)) = g + h
	return
e:
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = d
	w = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, d, w-d)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
	*J(p.Add(a, u(l0))) = 0
i:
	if l3 <= -1 {
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, u(l0)))
	l = x - y
	n = l << 1
	if u(l3) < u(n) {
		goto k
	}
	o = l3
l:
	if u(l) < 1073741823 {
		goto m
	}
	q = 2147483647
n:
	Fn43584(m, l0, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = l2 - l1
	r = *I(p.Add(a, v(u(l0))+4))
	if l2 == l1 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, r, l1, k)
c:
	*I(p.Add(a, v(u(l0))+4)) = r + k
	return
f:
	j = l2 - l1
	if l2 == l1 {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, b, l1, j)
d:
	*I(p.Add(a, v(u(l0))+4)) = b + j
	return
j:
	Fn43585(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = n
	goto l
m:
	q = o
	goto n
b:
	return
}
func Fn44129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, c, t, w, x, y, z, e, A, d, f i
	var B, C, D, g, E, F, G, H, h, J, K, L, N, O, P, b i
	var Q, R, S, T, U, V, j, W, X, Y, Z, aa, ab, k i
	_, _ = n, w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	n = Fn25475(m, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+64))
	Fn26107(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 14904, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8560, 4)))
	t = *I(p.Add(a, v(u(l0))+64))
	w = Fn16042(m, 17823484, t, 3, 1089473, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, v(u(c))+4))
	if z < 0 {
		goto d
	}
	e = c + 8
e:
	A = *I(p.Add(a, v(u(l0))+36))
	d = e + A*136
	f = 1
	B = *I(p.Add(a, v(u(l0))+64))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 5844, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 204, 4)))
	if D != 0 {
		b = f
		goto b
	}
	g = *I(p.Add(a, v(u(l1))+1508))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = f
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+1508))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 108, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn45715(m, l1, l0, d, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		b = 0
		goto b
	}
	return 1
a:
	return 0
d:
	e = y
	goto e
b:
	Q = *I(p.Add(a, v(u(l0))+64))
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 84, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, l0, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto f
	}
	if b != 0 {
		k = 1
		goto c
	}
	Fn45716(m, l1, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 1
c:
	return k
f:
	if b == 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l1))+1508))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn45715(m, l1, l0, d, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = aa
	goto c
}
func Fn44269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, n, b, o, d, q, r, l, f, s, g, t, k, w, x, y i
	var c, z j
	e = 0
	n = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 2))) = h(e)
	*J(p.Add(a, v(u(l0))+424)) = c
	*I(p.Add(a, v(u(l0))+416)) = e
	*I(p.Add(a, v(u(l0))+408)) = 30
	*J(p.Add(a, v(u(l0))+392)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = e
	*J(p.Add(a, v(u(l0))+448)) = c
	*I(p.Add(a, v(u(l0))+352)) = 11147672
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+376)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = c
	base.MemoryFill(m, l0+472, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4))) = 0
	*J(p.Add(a, v(u(l0))+508)) = 9223372034707292159
	b = l0 + 352
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 344, 4)))
	d = Fn44193(m, l0, 11002456, l1, l2, l3, o, l4, 30, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
		if l == 0 {
		} else {
			Fn9058(m, l)
			a = m.M
			*I(p.Add(a, v(u(b))+164)) = 0
		}
		f = *I(p.Add(a, v(u(b))+144))
		if f == 0 {
		} else {
			*I(p.Add(a, v(u(b))+148)) = f
			s = *I(p.Add(a, v(u(b))+152))
			Fn9018(m, f, s-f)
			a = m.M
		}
		g = *I(p.Add(a, v(u(b))+132))
		if g == 0 {
		} else {
			*I(p.Add(a, v(u(b))+136)) = g
			t = *I(p.Add(a, v(u(b))+140))
			Fn9018(m, g, t-g)
			a = m.M
		}
		k = *I(p.Add(a, v(u(b))+120))
		if k == 0 {
		} else {
			*I(p.Add(a, v(u(b))+124)) = k
			w = *I(p.Add(a, v(u(b))+128))
			Fn9018(m, k, w-k)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11002444
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11002300
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = 11002424
	x = *I(p.Add(a, v(u(d))+40))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = y
	return d
}
func Fn44277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, n, b, o, d, q, r, l, f, s, g, t, k, w, x, y i
	var c, z j
	e = 0
	n = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 2))) = h(e)
	*J(p.Add(a, v(u(l0))+424)) = c
	*I(p.Add(a, v(u(l0))+416)) = e
	*I(p.Add(a, v(u(l0))+408)) = 32
	*J(p.Add(a, v(u(l0))+392)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 436, 8))) = 1095216660480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4))) = e
	*J(p.Add(a, v(u(l0))+448)) = c
	*I(p.Add(a, v(u(l0))+352)) = 11147672
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 4))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+376)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+368)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = c
	base.MemoryFill(m, l0+472, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 516, 4))) = 0
	*J(p.Add(a, v(u(l0))+508)) = 9223372034707292159
	b = l0 + 352
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 340, 4)))
	d = Fn44193(m, l0, 11002648, l1, l2, l3, o, l4, 32, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		z = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
		l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
		if l == 0 {
		} else {
			Fn9058(m, l)
			a = m.M
			*I(p.Add(a, v(u(b))+164)) = 0
		}
		f = *I(p.Add(a, v(u(b))+144))
		if f == 0 {
		} else {
			*I(p.Add(a, v(u(b))+148)) = f
			s = *I(p.Add(a, v(u(b))+152))
			Fn9018(m, f, s-f)
			a = m.M
		}
		g = *I(p.Add(a, v(u(b))+132))
		if g == 0 {
		} else {
			*I(p.Add(a, v(u(b))+136)) = g
			t = *I(p.Add(a, v(u(b))+140))
			Fn9018(m, g, t-g)
			a = m.M
		}
		k = *I(p.Add(a, v(u(b))+120))
		if k == 0 {
		} else {
			*I(p.Add(a, v(u(b))+124)) = k
			w = *I(p.Add(a, v(u(b))+128))
			Fn9018(m, k, w-k)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(z)
			m.ExcPending = 1
		}
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11002636
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11002492
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = 11002616
	x = *I(p.Add(a, v(u(d))+40))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4))) = y
	return d
}
func Fn44895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, n, c, f, o, g, q, r, h, s, t, k, w, x, e, y i
	var z, A, C, D, E, F, G, H i
	var l, K, L j
	_, _, _ = r, z, C
	d = 0
	n = m.G0
	c = n - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l1
	*I(p.Add(a, v(u(c))+88)) = d
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, u(c))) = 11013200
	*J(p.Add(a, v(u(c))+16)) = l
	*B(p.Add(a, v(u(c))+80)) = b(d)
	f = 17711052
	o = i(*B(p.Add(a, base.MemoryEA(m, 17711052, 0, 1))))
	if o&15 != 0 {
		goto b
	}
	g = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if q == g {
		goto c
	}
b:
	r = Fn9547(m, f, 0)
	a = m.M
c:
	h = 1
	s = Fn44886(m, c, c+92, c+88, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(c))+88))
	if s != 0 {
		e = h
		goto d
	}
	K = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(K))
	w = Fn44896(m, c, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
d:
	y = *I(p.Add(a, v(u(c))+92))
	z = Fn44887(m, c, y, k, base.B2i32(e != 0), 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn9550(m, 17711052)
	a = m.M
	*I(p.Add(a, u(c))) = 11013200
	G = *I(p.Add(a, v(u(c))+20))
	if -1 < G {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, H)
	a = m.M
e:
	m.G0 = c + 96
	return e
a:
	D = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11013200
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn9058(m, F)
	a = m.M
f:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return 0
}
func Fn44932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, R, b, S, q, e, T, r, s, t, w, x, c, f, U, V i
	var y, z, W, A, X, Y, B, Z, C, g, aa, ab, D, h, k, ac i
	var E, ad, ae, F, l, d, af, G, H, ag, ah, K, L, N, O, n i
	var ai, aj, P, Q j
	o = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	q = *I(p.Add(a, v(u(l0))+40))
	if q < o {
		goto e
	}
	e = q
f:
	if e < 1 {
		n = o
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	r = *I(p.Add(a, v(u(l1))+40))
	if r < 0 {
		goto g
	}
	s = r
h:
	t = 44
	w = *I(p.Add(a, v(u(l1))+32))
	x = 0
	c = x
	f = x
i:
	U = *I(p.Add(a, v(u(l0))+44))
	V = *I(p.Add(a, v(u(l0))+40))
	if V < 0 {
		goto j
	}
	y = l0 + t
k:
	z = y + c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = z
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if W == 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+32))
	if w != A {
		goto l
	}
	g = f + 1
m:
	if s < g {
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+44))
	ab = *I(p.Add(a, v(u(l1))+40))
	if ab < 0 {
		goto n
	}
	D = l1 + t
o:
	*I(p.Add(a, v(u(b))+8)) = D + g<<2 + -4
	h = b + 12
	k = b + 8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if E == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	F = E
	l = ae
p:
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	d = F
q:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	if ai < aj {
		goto r
	}
	af = *I(p.Add(a, u(k)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(k))) = G + 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if H == 0 {
		goto c
	}
	d = H
	goto q
b:
	m.G0 = b + 16
	return n
e:
	e = S
	goto f
g:
	s = T
	goto h
s:
	n = 0
	goto b
j:
	y = U
	goto k
a:
	O = f + 1
	if e != O {
		c = c + 4
		f = O
		goto i
	}
	goto s
l:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+c)), 0, 4)))
	B = Fn43565(m, w+20, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto t
	}
	if B == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 36, 4)))
	if C == 0 {
		goto a
	}
	g = C
	goto m
t:
	return 0
n:
	D = aa
	goto o
d:
	if N == 0 {
		goto a
	}
	n = 1
	goto b
c:
	N = 0
	goto d
u:
	N = ag
	goto d
r:
	P = *J(p.Add(a, u(d)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	ag = base.B2i32(P < Q)
	if P < Q {
		goto v
	}
	ah = *I(p.Add(a, u(h)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(h))) = K + 16
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if L != 0 {
		F = d
		l = L
		goto p
	}
v:
	goto u
}
func Fn45006(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F, G j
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
	E = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = E
d:
	Fn45013(m, l0, a, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	y = i(*S(p.Add(b, v(u(a))+19)))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(b, v(u(a))+8))
	A = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, z, A&2147483647)
	b = m.M
f:
	B = i(*S(p.Add(b, v(u(a))+31)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(b, v(u(a))+20))
	D = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, C, D&2147483647)
	b = m.M
g:
	m.G0 = a + 32
	return
a:
	return
b:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(b, v(u(a))+20))
	x = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, w, x&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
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
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < o {
		goto i
	}
	q = *I(p.Add(b, v(u(a))+8))
	r = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, q, r&2147483647)
	b = m.M
i:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
}
func Fn45007(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D i
	var E, F, G j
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
	E = *J(p.Add(b, v(u(a))+20))
	*J(p.Add(b, v(u(a))+8)) = E
d:
	Fn45013(m, l0, a, a+8)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	y = i(*S(p.Add(b, v(u(a))+19)))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(b, v(u(a))+8))
	A = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, z, A&2147483647)
	b = m.M
f:
	B = i(*S(p.Add(b, v(u(a))+31)))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(b, v(u(a))+20))
	D = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, C, D&2147483647)
	b = m.M
g:
	m.G0 = a + 32
	return
a:
	return
b:
	s = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 31, 1))))
	if -1 < t {
		goto h
	}
	w = *I(p.Add(b, v(u(a))+20))
	x = *I(p.Add(b, v(u(a))+28))
	Fn9018(m, w, x&2147483647)
	b = m.M
h:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(G)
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
	n = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	o = i(*S(p.Add(b, base.MemoryEA(m, v(u(a)), 19, 1))))
	if -1 < o {
		goto i
	}
	q = *I(p.Add(b, v(u(a))+8))
	r = *I(p.Add(b, v(u(a))+16))
	Fn9018(m, q, r&2147483647)
	b = m.M
i:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto b
}
func Fn45012(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E i
	var F, G, H j
	c = m.G0
	a = c - 32
	m.G0 = a
	Fn45010(m, a+20)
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
	l = Fn45009(m, a, a+8, l1)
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
func Fn45027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, k, w, x, y, z, e, A, d, C, D, o, q, f, E i
	var F, g, G, l, H, r, J, K, h, L, n, N, s, O, P, Q i
	var R i
	_, _, _ = A, G, L
	t = m.G0
	c = t - 512
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(512))
	k = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 14843796, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = x
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	A = base.B2i32(e < k)
	if e < k {
		d = z
	} else {
		d = e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(d)
	C = *I(p.Add(a, v(u(l0))+8))
	D = 1
	*B(p.Add(a, v(u(c))+5)) = b(D)
	o = c | 7
	if d == 0 {
	} else {
		if e < k {
			q = C
		} else {
			q = l0 + 8
		}
		base.MemoryCopy(m, o, q, d)
	}
	f = o + d
	E = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	G = base.B2i32(g < 0)
	if g < 0 {
		l = F
	} else {
		l = g
	}
	if l == 0 {
	} else {
		H = *I(p.Add(a, v(u(l0))+20))
		if g < 0 {
			r = H
		} else {
			r = l0 + 20
		}
		base.MemoryCopy(m, f+1, r, l)
	}
	J = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 33, 1))) = b(J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	L = base.B2i32(h < 0)
	if h < 0 {
		n = K
	} else {
		n = h
	}
	if n == 0 {
	} else {
		N = *I(p.Add(a, v(u(l0))+32))
		if h < 0 {
			s = N
		} else {
			s = l0 + 32
		}
		base.MemoryCopy(m, f+34, s, n)
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, j) i)(m, l1, c, 512)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		return 0
	}
	m.G0 = c + 512
	return Q
}
func Fn45271(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, w, x, y, e, z, A, B, C, g, D, E, c, F i
	var G, k, K, l, L, N, O, P, n i
	var o, q, r d
	var Q j
	_ = D
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = Fn24124(m, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	B = Fn28736(m, y+5216, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1469614
	*I(p.Add(a, u(b))) = 511
	g = l0 + 1272
	D = Fn9423(m, g, 512, 172435, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1788, 4))) = 1105
	*I(p.Add(a, v(u(l0))+1784)) = g
	n = 1
d:
	m.G0 = b + 16
	return n
c:
	c = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if u(F) < 4097 {
		goto b
	}
	G = *I(p.Add(a, v(u(c))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2324, 4)))
	if u(k) <= u(G) {
		goto e
	}
	K = i(*H(p.Add(a, v(u(l0))+2320)))
	l = K + 1
	*H(p.Add(a, v(u(l0))+2320)) = h(l)
	if l&65535 != 100 {
		goto b
	}
	Fn22355(m, c, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+2324))
	o = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_u(N), f(0.5)))
	q = d(4096)
	if base.F64_gt(o, q) != 0 {
		goto f
	}
	r = q
g:
	*I(p.Add(a, v(u(l0))+2324)) = (base.I32_trunc_sat_f64_u(r) + 7) & -8
e:
	O = 0
	*H(p.Add(a, v(u(l0))+2320)) = h(O)
b:
	Q = Fn7923(m)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 600, 8))) = Q
		n = 0
		goto d
	}
a:
	return 0
f:
	r = o
	goto g
}
func Fn46138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn46153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, z, A, g, o, h, B, C, D, E, F, G, q, H, J i
	var j, d, k, l, K, L, N, r, O, s, t, w, n, x, e, P i
	var Q, R, S, T, U, V, W, y, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	if z != A {
		goto d
	}
	if c == b {
		goto c
	}
d:
	if c == b {
		j = b
		d = c
		goto e
	}
	g = c
f:
	o = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = o
		goto b
	}
	F = Fn51878(m, h, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = o
		goto b
	}
	q = g + 4
	if q != b {
		g = q
		goto f
	}
	H = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, v(u(l0))+12))
	j = H
	d = J
e:
	if d == j {
		s = d
		goto g
	}
	k = d
h:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if l == 0 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	m.T0[L].(func(*base.Module, i))(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	r = k + 4
	if r != j {
		k = r
		goto h
	}
	O = *I(p.Add(a, v(u(l0))+12))
	s = O
g:
	*I(p.Add(a, v(u(l0))+16)) = s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	if t == w {
		goto c
	}
	n = t
j:
	x = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		f = x
		goto b
	}
	T = *I(p.Add(a, u(e)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		f = x
		goto b
	}
	y = n + 4
	if y != w {
		n = y
		goto j
	}
c:
	return 0
b:
	return f
a:
	return 0
}
func Fn47529(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	F = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47556(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	F = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47580(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	F = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47607(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	F = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47634(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027920
	F = i(*S(p.Add(a, v(u(c))+87)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+76))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 104)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47664(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	F = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47691(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	F = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47715(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	F = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn47745(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, o, q, e, r, f, A, C, D, E, g, s, h, t, w i
	var j, c, k, F, G, H, l, x, J, d, n i
	_ = z
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	z = Fn9550(m, y+128)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, v(u(l0))+4))
	if o == q {
		goto a
	}
	e = o
	r = q
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		g = r
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[C].(func(*base.Module, i))(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = *I(p.Add(a, v(u(l0))+4))
	g = E
c:
	s = e + 4
	if s != g {
		e = s
		r = g
		goto b
	}
a:
	h = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, v(u(l0))+20))
	if h == t {
		d = h
		goto e
	}
	w = t
	j = h
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if c == 0 {
		l = w
		goto g
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = 11027416
	F = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < F {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, G)
	a = m.M
h:
	Fn9018(m, c, 72)
	a = m.M
	H = *I(p.Add(a, v(u(l0))+20))
	l = H
g:
	x = j + 4
	if x != l {
		w = l
		j = x
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+16))
	d = J
e:
	if d == 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+20)) = d
	Fn9058(m, d)
	a = m.M
i:
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = n
	Fn9058(m, n)
	a = m.M
j:
	return l0
d:
	return 0
}
func Fn48545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, K j
	_, _, _, _ = t, z, D, F
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	f = Fn8127(m, b+8, H)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn9639(m, f, 1028868, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = Fn8117(m, h, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, n, 1028868, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	t = Fn8117(m, q, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	B = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < B {
		goto c
	}
	C = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, C)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	D = Fn8423(m, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn8075(m, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	m.G0 = c + 160
	return
a:
	y = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn23160(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
b:
	return
	goto b
}
func Fn49235(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, d, e, r, f, s, t, g, w, x, h, y, z i
	var k, A, C i
	var l j
	_, _, _, _ = s, w, y, A
	n = m.G0
	c = Fn52206(m, 120, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	*J(p.Add(a, v(u(c))+8)) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 11065952
	*I(p.Add(a, u(c))) = 11065772
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	base.MemoryFill(m, c+76, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	*J(p.Add(a, v(u(c))+48)) = 1099511628032
	d = 18399584
	*I(p.Add(a, v(u(c))+44)) = d
	*I(p.Add(a, v(u(c))+40)) = d
	e = 0
	*I(p.Add(a, v(u(c))+36)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 4192
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17901492, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = r
c:
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(base.B2i32(l == -1))
	f = 16
	s = Fn12400(m, c+f, l0+f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 76
	w = Fn12400(m, c+g, l0+g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 88
	y = Fn12400(m, c+h, l0+h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 100
	A = Fn12400(m, c+k, l0+k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return c + 32
b:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn49292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, e, c, f, j, k, y, l, n, o, q, z, g, d, r, s i
	var t, A, C, D, w i
	x = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))) = b(x)
	e = l4 + 3
	c = 0
a:
	f = l0 + c
	if c == 192 {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+7)), 0, 1))) = b(j)
	k = 1
	if j != 0 {
		e = e + k
		c = c + k
		goto a
	}
c:
	*H(p.Add(a, v(u(l0))+2)) = h(c)
	l = l4 + c + 3
	*H(p.Add(a, u(l0))) = h(l)
	if l4 == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l3, l4)
d:
	n = 0
	o = l & 65535
	q = l0 + 6 + o
	*B(p.Add(a, base.MemoryEA(m, v(u(q+-1)), 0, 1))) = b(n)
	z = Fn9478(m, l5)
	a = m.M
	if u(387-o) <= u(z) {
		goto e
	}
	g = l5
	d = e & 65535
f:
	r = l0 + d
	if d == 386 {
		goto g
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r+6)), 0, 1))) = b(s)
	t = 1
	if s != 0 {
		g = g + t
		d = d + t
		goto f
	}
h:
	C = i(*H(p.Add(a, u(l0))))
	w = d - C
i:
	*H(p.Add(a, v(u(l0))+4)) = h(w)
	return
b:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+7)), 0, 1))) = b(y)
	goto c
e:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
	w = n
	goto i
g:
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+6)), 0, 1))) = b(A)
	goto h
}
func Fn51312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, c, b, y, z, A, B, C, D, E, F, G, j, k, l, n i
	var d, o, H, q, e, r, J, s, f, g, t, K, h, L, N, O i
	var w i
	x = m.G0
	c = x - 16
	m.G0 = c
	b = Fn51304(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
	w = 0
d:
	m.G0 = c + 16
	return w
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, b, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	j = 0
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 4)))
	n = (l - k) >> 2
	if n == 0 {
		goto b
	}
	d = k
	o = n
g:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if H != j {
		goto h
	}
	e = d
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	if e != 0 {
		goto j
	}
	r = l
k:
	Fn51310(m, l0+388, r, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+392))
	f = *I(p.Add(a, v(u(l0))+388))
	if s == f {
		goto l
	}
	g = f
	t = 0
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4))) = h
	if (s-f)>>2 != h {
		g = g + 4
		t = h
		goto m
	}
l:
	Fn51303(m, l0, l2, l3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = *I(p.Add(a, u(b)))
		O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-164)), 0, 4)))
		w = b + O
		goto d
	}
a:
	return 0
e:
	F = Fn8999(m, l1, 11105116, 11107924, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = F
	goto f
b:
	e = 0
	goto i
h:
	q = o + -1
	if q != 0 {
		d = d + 4
		o = q
		goto g
	}
	goto b
j:
	r = e
	goto k
}
func Fn51409(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O, P i
	var Q, R, S, T, U, V, W i
	var X, Y, Z, aa j
	_ = f
	c = m.G0
	b = Fn52206(m, 464, 16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	f = Fn51257(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 60, 4)))
	Y = m.T0[l].(func(*base.Module, i) j)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = Y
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
	Z = m.T0[t].(func(*base.Module, i) j)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 88, 4)))
	m.T0[y].(func(*base.Module, i, j))(m, b, Z)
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
	H = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 196, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 200, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, b, L)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 244, 4)))
	aa = m.T0[S].(func(*base.Module, i) j)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 248, 4)))
	m.T0[V].(func(*base.Module, i, j))(m, b, aa)
	a = m.M
	W = m.ExcPending
	if W != 0 {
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
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
}
func Fn52093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var d, l, C, f, g j
	var D, E, F, G, H, h, K, L, N, n, o, e, c, k, O, q i
	var r, s, t, b, w, P, x, Q, y, z, R, S, A, B i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if v(d) <= v(l3) {
		e = l1
		c = l2
		f = l3
		k = 0
		g = d
		goto b
	}
	if v(d) < v(l3+base.I64_extend_i32_u(l2)) {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	F = Fn52217(m, D, l1, l2, l3, E|4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
b:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = O - q
	if v(g+base.I64_extend_i32_u(r)) <= v(f) {
		y = e
		z = c
		goto d
	}
	s = base.I32_wrap_i64(f - g)
	t = r - s
	if u(t) < u(c) {
		goto e
	}
	b = c
f:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, q+s, e, b)
g:
	w = c - b
	P = *I(p.Add(a, v(u(l0))+24))
	x = P + b
	Q = *I(p.Add(a, v(u(l0))+40))
	if u(x) <= u(Q) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+40)) = x
h:
	if w == 0 {
		B = k
		goto i
	}
	y = e + b
	z = w
d:
	R = Fn52083(m, l0, y, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto j
	}
	A = k
k:
	B = A
i:
	return B
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	l = d - l3
	h = base.I32_wrap_i64(l)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	L = Fn52217(m, H, l1, h, l3, K|4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto l
	}
	o = 0
m:
	C = *J(p.Add(a, u(l0)))
	e = l1 + h
	c = l2 - h
	f = l&4294967295 + l3
	k = o
	g = C
	goto b
a:
	return 0
l:
	n = -1
	*I(p.Add(a, v(u(l0))+144)) = n
	o = n
	goto m
e:
	b = t
	goto f
j:
	A = -1
	goto k
}
func Fn52191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, E, F, r, g, G, n, H, J, d, K, L, s, N i
	var O, P, h, Q, R, e, T, t, U, l, o, q, w, x, V, W i
	var X, Y, f, y, Z, z, aa, A, ab, ac, ad, ae, af, ag, ah, ai i
	var aj j
	_ = W
	C = m.G0
	c = C - 160
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, v(u(l0))+56))
	g = E
c:
	if -1 < g {
		n = g
		goto h
	}
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = 8
	n = -1
h:
	H = Fn52187(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = Fn9646(m, c+20, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn52186(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	s = Fn9373(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if -1 < s {
		goto d
	}
	O = m.G1
	P = m.G4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(O+496)), 0, 4))) = h
	if l1&24 == 0 {
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	e = c + 32
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(T)
	t = h + -120
	if 89 < u(t) {
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 11141184, 4)))
	l = e
	o = U
	q = 127
j:
	if q == 0 {
		goto k
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(w)
	x = 1
	if w != 0 {
		l = l + x
		o = o + x
		q = q + -1
		goto j
	}
e:
	X = i(*B(p.Add(a, u(e))))
	if X == 0 {
		goto l
	}
	Y = Fn9471(m, e, 276951)
	a = m.M
	if Y != 0 {
		goto f
	}
l:
	f = 0
m:
	y = e + f
	if 127 == f {
		goto n
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[38]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(Z)
	z = f + 1
	if z != 14 {
		f = z
		goto m
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	*I(p.Add(a, v(u(c))+4)) = h
	if R < 0 {
		goto o
	}
	A = d
p:
	*I(p.Add(a, u(c))) = A
	Fn52178(m, 4, 0, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
d:
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ag {
		goto q
	}
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
q:
	m.G0 = c + 160
	return s
g:
	F = Fn9369(m, l0)
	a = m.M
	r = *I(p.Add(a, v(u(l0))+56))
	if F == 0 {
		g = r
		goto c
	}
	Fn9370(m, l0)
	a = m.M
	g = r
	goto c
a:
	return 0
b:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto r
	}
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
i:
	W = Fn9475(m, h, e, 128)
	a = m.M
	goto e
k:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(V)
	goto e
n:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(aa)
	goto f
o:
	A = Q
	goto p
}
func Fn52423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, y, g, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn52439(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn52440(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	y = t + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+8)) = g
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn52438(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, y, g, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn52439(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn52440(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	y = t + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+8)) = g
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn53319(m *base.Module, l0 int32) int64 {
	a := m.M
	var P, Q, d, f, g, q, r, l, R, e, s, S, t, w, x, y i
	var T, z, n, A, V, c, C, W, D, X, E, F, Y, Z, aa, G i
	var ab, J, K, L, N, ac, ad, O i
	var ae, o j
	P = 0
	Q = m.G0
	d = Q - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(g) < 32769 {
		q = 2097152
	} else {
		q = 4194304
	}
	if u(g) < 16385 {
		r = 1048576
	} else {
		r = q
	}
	l = base.I32_div_u_s(r, g)
	if u(f) < u(l) {
		o = 0
	} else {
		R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
		e = d + 8
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
		S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))))
		t = i(u(s)>>6) & 15
		if t != 0 {
			w = i(512) << (uint(t) % 32)
		} else {
			w = 16384
		}
		x = w & 130560
		y = S<<16&-131072 | x
		T = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		z = i(u(s)>>1) & 15
		if z != 0 {
			n = y | 131072
			A = i(512) << (uint(z) % 32) & 130048
		} else {
			n = y & 16645632
			A = x
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(n)
		V = i(u(n) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d+14)), 0, 1))) = b(V)
		*I(p.Add(a, u(e))) = A | T&-131072
		c = *I(p.Add(a, k[39]))
		C = f - R
		if u(C) < u(l) {
			G = P
		} else {
			W = base.I32_div_u_s(C, l)
			D = W + -1
			X = *I(p.Add(a, u(e)))
			if u(c) < 32769 {
				E = 2097152
			} else {
				E = 4194304
			}
			if u(c) < 16385 {
				F = 1048576
			} else {
				F = E
			}
			Y = base.I32_div_u_s(F, c)
			Z = base.I32_div_u_s(X&131071, Y)
			aa = base.I32_div_u_s(D, Z)
			G = D - aa
		}
		ab = *I(p.Add(a, v(u(l0))+104))
		J = ab + G
		if u(c) < 32769 {
			K = 2097152
		} else {
			K = 4194304
		}
		if u(c) < 16385 {
			L = 1048576
		} else {
			L = K
		}
		N = base.I32_div_u_s(L, c)
		ac = base.I32_div_u_s(f, N)
		ad = base.I32_div_u_s(ac<<1, i(200))
		O = ad + 2
		if u(J) < u(O) {
			o = 0
		} else {
			ae = j(*U(p.Add(a, u(e))))
			o = base.I64_extend_i32_u(J-O) * base.I64_extend_i32_u(N) * (j(v(ae)>>10) & 127)
		}
	}
	m.G0 = d + 16
	return o
}
func Fn53408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, x, c, y, f, g, j, l, z, n, o, q, r, h, b, A i
	var d, B, C, D, E, F, s, t, w, G, H, J, K, L, N, O i
	_ = N
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = x + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn53366(m, b, 3519)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = Fn53401(m, b, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	C = *I(p.Add(a, k[39]))
	D = base.I32_div_u_s(i(16777216), C)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	t = D
	w = E
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = w
d:
	G = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(G))
	H = base.AtomicLoad32_8u(m, b, i(116))
	if H != 1 {
		goto g
	}
	J = 0
	base.AtomicStore32_8(m, b, i(116), J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[40])) = O + 1
g:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		h = y + l0&63<<2
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	g = *I(p.Add(a, u(c)))
	if f != g {
		goto h
	}
	n = 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	q = 2
	if n != 0 {
		goto j
	}
	r = o + l0&63<<(uint(q)%32)
k:
	h = r
	goto b
h:
	j = Fn9494(m, g, l0, (f-g)>>2)
	a = m.M
	if j != 0 {
		goto l
	}
	l = f
m:
	z = *I(p.Add(a, v(u(c))+4))
	n = base.B2i32(l != z)
	goto i
l:
	l = j
	goto m
j:
	r = o + l0&3<<(uint(q)%32) + 256
	goto k
a:
	return
e:
	F = *I(p.Add(a, k[39]))
	s = base.I32_div_u_s(i(16777216), F)
	t = s
	w = s
	goto f
}
func Fn53991(m *base.Module, l0 int32) int32 {
	f := m.M
	var g, C, D, E, h, k, l, a, n, o, q, b, r, s, t, c i
	var d, e, w, x, y, z i
	var A j
	_ = C
	g = i(u(l0)>>1) & 15
	if g != 0 {
		C = 0
		D = i(*H(p.Add(f, base.MemoryEA(m, 0, 18514672, 2))))
		E = i(*B(p.Add(f, base.MemoryEA(m, 0, 18514674, 1))))
		h = (D | E<<16) & 131071
		if h != 0 {
			k = h | 131072
		} else {
			k = 147456
		}
		l = i(512) << (uint(g) % 32) & 130048
		a = k
	} else {
		A = *J(p.Add(f, base.MemoryEA(m, 0, 18514668, 8)))
		l = base.I32_wrap_i64(A) & 131071
		a = base.I32_wrap_i64(j(v(A) >> 32))
	}
	n = l0 & 32
	if l0&128 != 0 {
		o = base.B2i32(n != 0) & i(u(a&131072)>>17)
	} else {
		o = i(u(n) >> 5)
	}
	q = a & 131071
	if q == 16384 {
		c = 0
	} else {
		b = 10
		r = 0
		for {
			s = r + 64
			t = 1
			if u(t<<(uint(b)%32)) < u(q) {
				b = b + t
				r = s
				continue
			}
			break
			break
		}
		c = s
	}
	if o != 0 {
		d = c | 33
	} else {
		d = c
	}
	if a&131072 == 0 {
		z = d
	} else {
		e = 10
		w = 0
		for {
			x = w + 2
			y = 1
			if u(y<<(uint(e)%32)) < u(l) {
				e = e + y
				w = x
				continue
			}
			break
			break
		}
		z = x | d
	}
	return z | l0<<4&3072
}
func Fn54207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, w, c, x, y, z, A, g, k, e, n, o, C, D, E, q i
	var r, F, G, K, f, L, N, O, s, P, t, Q, R i
	var d, S, T j
	_, _ = C, F
	l = 0
	w = m.G0
	c = w - 32
	m.G0 = c
	x = Fn54127(m, l0, l1, l4, 1, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = x
	Fn57561(m, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l5)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	k = 1
	e = 0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 544, 8))) = d
	n = l3 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 1120, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 1128, 1))) = b(k)
	*I(p.Add(a, v(u(l3))+1084)) = e
	*J(p.Add(a, v(u(l3))+1076)) = d
	o = l3 + 564
	*I(p.Add(a, v(u(l3))+548)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+560)), 0, 4))) = e
	*I(p.Add(a, u(n))) = o
	C = 556
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(556), 4)))))
	E = D + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l3, i(556), 4))), u(E))
	*J(p.Add(a, u(l3))) = d
	q = l3 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = d
	*I(p.Add(a, v(u(l3))+540)) = e
	*J(p.Add(a, v(u(l3))+532)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 4))) = e
	r = l3 + 20
	*I(p.Add(a, v(u(l3))+4)) = r
	*I(p.Add(a, u(q))) = r
	F = 12
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l3, i(12), 4)))))
	K = G + k
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l3, i(12), 4))), u(K))
	*J(p.Add(a, v(u(l3))+1104)) = 12231
	*J(p.Add(a, v(u(l3))+1096)) = d
	*H(p.Add(a, v(u(l3))+1088)) = h(e)
	*B(p.Add(a, v(u(l3))+1090)) = b(e)
	*I(p.Add(a, v(u(l3))+1112)) = l3
	Fn57559(m, l3)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 4))) = 1
	*J(p.Add(a, v(u(l2))+84)) = 4294967296
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 140, 4))) = f
	*B(p.Add(a, v(u(l2))+92)) = b(f)
	*I(p.Add(a, v(u(l2))+96)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 148, 8))) = 0
	*I(p.Add(a, v(u(l2))+76)) = f
	*I(p.Add(a, v(u(l2))+108)) = f
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 49, 1))))
	if N&128 == f {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 565
	*I(p.Add(a, v(u(c))+24)) = 338747
	S = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = S
	Fn54362(m, 1, g, l2, 0, c+16, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	t = 0
	*I(p.Add(a, v(u(l2))+136)) = t
	*B(p.Add(a, v(u(l2))+92)) = b(t)
	*I(p.Add(a, v(u(l2))+128)) = 3
	Q = Fn54205(m, l2, l3)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = c + 32
		return Q
	}
a:
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 568
	*I(p.Add(a, v(u(c))+24)) = 338747
	T = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = T
	s = 1
	Fn54360(m, s, g, s, l2, 0, c+8, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, y, g, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn54561(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn54559(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	y = t + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+8)) = g
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn54575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, q, d, f, r, g, b, s, e, t, w, x, y, z, A i
	var c, C, j, D, E, l, F, G, J, K, L, N i
	n = l2
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if q == 0 {
		goto c
	}
	d = 4
	f = 0
d:
	r = *I(p.Add(a, v(u(l0))+64))
	g = r + d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))) = h(n)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	e = Fn54566(m, b, 0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 10 {
		goto b
	}
	if e == 122 {
		goto e
	}
	if e != 43 {
		goto f
	}
e:
	w = base.AtomicLoad32_8u(m, b, i(20))
	if w == 0 {
		goto g
	}
	Fn54576(m, b, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = i(*B(p.Add(a, v(u(b))+21)))
	Fn53764(m, b, base.B2i32(y == 5))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	A = *I(p.Add(a, v(u(l0))+64))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A+d)), 0, 4)))
	if c == 0 {
		goto b
	}
	C = 0
	base.AtomicStore32_8(m, c, i(72), C)
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18424760, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if u(c) < u(D) {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if u(c) <= u(E+-76) {
		goto b
	}
h:
	Fn9058(m, c)
	a = m.M
b:
	l = f + 1
	F = *I(p.Add(a, v(u(l0))+76))
	if u(l) < u(F) {
		d = d + 8
		f = l
		goto d
	}
c:
	G = 0
	*I(p.Add(a, v(u(l0))+76)) = G
	J = *I(p.Add(a, base.MemoryEA(m, 0, 18471284, 4)))
	*I(p.Add(a, k[41])) = J + 1
	Fn57643(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 795263, 507107, 2228)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto i
j:
	return
}
func Fn54579(m *base.Module, l0 int32) {
	a := m.M
	var w, d, o, x, b, e, q, f, g, r, s, c, y, z, h, j i
	var A, t, B, l, n, C, D i
	_ = w
	w = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18407768, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18407772, 4)))
	if u(o) <= u(d) {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = d + 4
b:
	*I(p.Add(a, k[43])) = n
	return
d:
	Fn9770(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn54580(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, k[42]))
	e = d - b
	q = e >> 2
	f = q + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = o - b
	r = g >> 1
	if u(f) < u(r) {
		goto f
	}
	s = f
g:
	if u(g) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c != 0 {
		goto j
	}
	h = 0
k:
	j = h + e
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = A
	t = j - q<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, t, b, e)
l:
	B = 0
	l = j + 4
	*I(p.Add(a, k[43])) = l
	*I(p.Add(a, k[42])) = t
	*I(p.Add(a, k[44])) = h + c<<2
	if b == B {
		n = l
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	n = l
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	y = Fn9012(m, c<<2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = y
	goto k
f:
	s = r
	goto g
h:
	c = s
	goto i
a:
	return
}
func Fn54678(m *base.Module) {
	a := m.M
	var e, b, f, d, g, h, l, n, o, q, r, s, t, w, x, y i
	var c, z, A, B, C, D, E, F, G, H, K i
	var L j
	_, _, _ = t, x, E
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18407904, 4)))
	if f != 0 {
		goto c
	}
	d = Fn59020(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, k[45])) = d
	if d == 0 {
		goto d
	}
	L = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18407912, 8))) = L
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18515052, 4)))
	Fn54680(m, b, n, l, 23232, 18407904)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = *I(p.Add(a, k[46]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, k[46])) = s
	*I(p.Add(a, u(b))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = r
	t = Fn8033(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn54681(m, 18514640, b+4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+8))
	if c == 0 {
		goto b
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[B].(func(*base.Module, i))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = Fn8033(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn59063(m, 18514636)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.G0 = b + 16
	return
d:
	Fn58989(m, 205805, 504776, 3014)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 204021, 504776, 3011)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn54836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, w, x, g, y, d, k, z, e, A, f, c, C, D i
	var l, n, o, q, E i
	var F, G j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 0
	F = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, v(u(l0))+20)) = F
	G = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(l0))+12)) = G
	t = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, v(u(l0))+28)) = t
	w = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, v(u(l0))+40)) = w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))) = b(x)
	base.MemoryFill(m, l0+60, i(0), i(156))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 8))) = 2
	g = *I(p.Add(a, u(l1)))
	y = Fn9478(m, g)
	a = m.M
	d = y + 1
	k = Fn9055(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, k, g, d)
b:
	*I(p.Add(a, u(l0))) = k
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if e == 0 {
		goto c
	}
	A = Fn9478(m, e)
	a = m.M
	f = A + 1
	c = Fn9055(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, c, e, f)
d:
	*I(p.Add(a, v(u(l0))+56)) = c
	if c == 0 {
		goto e
	}
	D = Fn9478(m, c)
	a = m.M
	l = Fn9485(m, c, 47, D+1)
	a = m.M
	if l != 0 {
		goto f
	}
	n = c
g:
	q = n
h:
	*I(p.Add(a, v(u(l0))+4)) = q
	return l0
a:
	return 0
e:
	Fn58989(m, 206168, 340321, 148)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	*I(p.Add(a, v(u(l0))+56)) = o
	q = o
	goto h
f:
	n = l + 1
	goto g
}
func Fn55232(m *base.Module, l0 int32) int32 {
	var D u
	a := m.M
	var E, f, g, h, d, F, G, H, J, K, L, N, O, P, c, Q i
	var R, S, o, T, q, r, e, s, t, V, W, X, Y, Z, aa, ab i
	var ac, ad, w, j, x, ae, af, y, ag, ah, k, l, n, z, ai, A i
	var C, aj, ak, al, am i
	_ = ae
	E = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		k = f
		l = g
		goto c
	}
	h = f
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if F != 3 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	H = Fn55156(m, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if L == 3 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+16))
	O = Fn55156(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if R == 4 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = Q
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+592)), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = S
	o = 596
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(T)
	q = 0
	*B(p.Add(a, v(u(c))+597)) = b(q)
	r = c + 76
	e = q
e:
	s = r + e
	if e == 511 {
		goto f
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+76+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(t)
	if t != 0 {
		e = e + 1
		goto e
	}
g:
	W = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = 3
	*I(p.Add(a, v(u(c))+588)) = W
b:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = Fn55156(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8964, 4)))
	ab = *I(p.Add(a, v(u(l0))+16))
	ac = Fn55156(m, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(d))+52))
	if w == 0 {
		goto h
	}
	j = w
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 236, 4)))
	ae = Fn25215(m, aa, ac, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if x != 0 {
		j = x
		goto i
	}
h:
	y = h + 4
	if y != g {
		h = y
		goto d
	}
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = *I(p.Add(a, u(l0)))
	k = ah
	l = ag
c:
	if k == l {
		goto j
	}
	n = k
k:
	D++
	if D&16383 == 0 {
		base.SpinRelax()
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ai, i(0), 4)))))
	if A != 10 {
		goto l
	}
	C = n + 4
	if C != l {
		n = C
		goto k
	}
j:
	return 10
a:
	m.ExcPending = 0
	m.G0 = E
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(V)
	goto g
l:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	al = *I(p.Add(a, v(u(z))+656))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 304, 4))) = al
	return A
m:
	return 0
}
func Fn55354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, q, f, g, r, h, s, t, w, c, B, C, D, x i
	var y, j, d, z, k, l, n, A, E i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u((o-b)>>2) < u(l1) {
		goto b
	}
	if l1 == 0 {
		q = b
		goto c
	}
	e = l1 << 2
	if e == 0 {
		goto d
	}
	base.MemoryFill(m, b, i(0), e)
d:
	q = b + e
c:
	*I(p.Add(a, v(u(l0))+4)) = q
	return
b:
	f = *I(p.Add(a, u(l0)))
	g = b - f
	r = g >> 2
	h = r + l1
	if 1073741824 <= u(h) {
		goto e
	}
	s = o - f
	t = s >> 1
	if u(h) < u(t) {
		goto f
	}
	w = h
g:
	if u(s) < 2147483644 {
		goto h
	}
	c = 1073741823
i:
	if c == 0 {
		j = 0
		d = f
		z = r
		k = g
		goto j
	}
	B = Fn55345(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, u(l0)))
	y = D - x
	j = B
	d = x
	z = y >> 2
	k = y
j:
	l = j + g
	n = l1 << 2
	if n == 0 {
		goto k
	}
	base.MemoryFill(m, l, i(0), n)
k:
	A = l - z<<2
	if k == 0 {
		goto l
	}
	base.MemoryCopy(m, A, d, k)
l:
	*I(p.Add(a, v(u(l0))+8)) = j + c<<2
	*I(p.Add(a, v(u(l0))+4)) = l + n
	*I(p.Add(a, u(l0))) = A
	if d == 0 {
		goto m
	}
	Fn9058(m, d)
	a = m.M
m:
	return
e:
	Fn55346(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = t
	goto g
h:
	c = w
	goto i
a:
	return
}
func Fn55719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, l, n, o, q, c, r, s, t, w, x, y i
	var d, z, A, C, D, E, F, G i
	var H, K j
	_ = x
	e = m.G0
	b = e - 32
	m.G0 = b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f != 1 {
		goto b
	}
	g = base.AtomicLoad32_8u(m, l0, i(87))
	if g != 1 {
		goto b
	}
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17711084, 4)))
	if l == h {
		goto b
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	if n < 1048576 {
		goto c
	}
	o = base.AtomicLoad32_8u(m, l0, i(86))
	if o != 1 {
		goto c
	}
	q = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(256), 4))), u(q))
	r = base.AtomicLoad32_8u(m, c, i(284))
	if r != 1 {
		goto d
	}
	s = 0
	base.AtomicStore32_8(m, c, i(284), s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4)))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, k[40]))
	*I(p.Add(a, k[40])) = y + 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9916788
	*I(p.Add(a, v(u(b))+16)) = 22829
	d = 0
	Fn55720(m, l0, d, d, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 617
	*I(p.Add(a, v(u(b))+24)) = 338297
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = H
	A = *I(p.Add(a, k[47]))
	Fn52839(m, A+256, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(24), 8)))))
	Fn55721(m, l0+base.I32_wrap_i64(K)&1*12, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4))), base.Ui32(i(1))))
	if E != 1023 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn55737(m *base.Module, l0 int32) {
	a := m.M
	var q, e, b, r, s, t, w, x, y, z, A, B, C, D, E, F i
	var c, d, g, k, l, G, f, n, K, L, N, O, P, Q, o, R i
	var S, T, W, X, Y i
	var Z, aa, ab j
	_, _, _ = B, S, ab
	q = m.G0
	e = q - 160
	m.G0 = e
	b = Fn27255(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 257
	*H(p.Add(a, base.MemoryEA32(m, u(b), 5172, 5174))) = h(s)
	Fn55734(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 1
	base.AtomicStore32_8(m, l0, i(86), w)
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < x {
		goto c
	}
f:
	y = base.AtomicLoad32_8u(m, l0, i(85))
	if y != 0 {
		goto c
	}
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(32), 8)))))
	aa = *J(p.Add(a, base.MemoryEA32(m, u(l0), 48, 56)))
	if v(Z) < v(aa) {
		goto d
	}
	z = base.AtomicLoad32_8u(m, l0, i(40))
	if z != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA32(m, u(l0), 56, 60)))
	B = Fn57683(m, A, 100000, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = *I(p.Add(a, base.MemoryEA32(m, u(l0), 56, 60)))
	ab = Fn57690(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn55734(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+12))
	d = *I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4)))
	if d == 0 {
		goto e
	}
	g = d + 8
	*I(p.Add(a, base.MemoryEA32(m, u(c), 4, 8))) = g
	k = *I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4)))
	l = 0
	*I(p.Add(a, u(d))) = l
	G = *I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 24, 28))) = G - g
	if k == l {
		goto e
	}
	f = k
g:
	n = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if n != 0 {
		f = n
		goto g
	}
e:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if K < 5 {
		goto f
	}
c:
	L = 0
	base.AtomicStore32_8(m, l0, i(87), L)
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	if N < 1 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA32(m, 0, 18514364, 18514368)))
	if 1 < u(O) {
		goto b
	}
	Fn55734(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(80), 4)))))
	if Q < 1 {
		goto b
	}
	o = Fn52838(m, e+8, 2, 13570)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(o), 0, 4))) = 11150336
	S = Fn59015(m, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	W = 0
	base.AtomicStore32_8(m, l0, i(87), W)
	Fn27256(m, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		Y = 0
		base.AtomicStore32_8(m, l0, i(86), Y)
		m.G0 = e + 160
		return
	}
a:
	return
}
func Fn56199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, D, E, c, d, F, k, l, G, e, n, o, f, J, K, L i
	var g, N, O, q, b, P, Q, r, R, S, T, h, s, U, V, t i
	var w, x, y, z, A, C, W i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = l2
	d = j
	F = E
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	e = G
	n = k
	o = l
g:
	if e&1047552 == 0 {
		z = e
		goto e
	}
	f = 0
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	K = Fn16374(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto i
	}
	g = J + f*24
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 2))))
	if u(K) <= u(N) {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 348, 4)))
	if q == 0 {
		goto a
	}
	b = q
j:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 33, 1))))
	if P&32 == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	r = i(u(Q)>>10) & 1023
	if r == 0 {
		goto b
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 2))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+14)), 0, 1))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	h = T
	s = r
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 2))))
	if (V^(R|S<<16))&1023 == 0 {
		goto l
	}
	t = s + -1
	if t == 0 {
		goto b
	}
	h = h + 12
	s = t
	goto k
c:
	return 0
d:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if W != 0 {
		d = d + 4
		goto f
	}
	goto c
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C != 0 {
		e = z
		n = A
		o = C
		goto g
	}
	goto d
m:
	z = y
	goto e
a:
	x = f + 1
	y = *I(p.Add(a, v(u(c))+52))
	if u(x) < u(i(u(y)>>10)&1023) {
		f = x
		goto h
	}
	goto m
i:
	return 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
	if w != 0 {
		b = w
		goto j
	}
	goto a
l:
	return 1
}
func Fn56220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, y, k, l, d, f, V, c, W, X, Y, Z, aa, z, A, C i
	var D, n, E, F, ab, ac, o, ad, G, ae, J, af, g, q, ag, ah i
	var K, L, ai, aj, N, O, ak, r, s, al, P, h, e, j, am, t i
	var Q, R, S, an, ao, ap, aq, ar, as, at, au, w, av, aw, ax, ay i
	var az, aA, x, aB, aC, aD, aE, T i
	_ = Y
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 364, 4)))
	if y == 0 {
		goto h
	}
	k = 0
	l = k
	d = k
	f = k
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(V+l)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 136, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	if aa != 0 {
		goto j
	}
	D = d
	n = f - d
	E = 0
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if E == 0 {
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 68, 4)))
	o = ab + n*40
m:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if ad&64 == 0 {
		goto n
	}
	G = -1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	J = ae & 1023
	if J == 0 {
		h = G
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	g = af
	q = 0
o:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 2))))
	if ag&4095 != 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ah != o {
		goto c
	}
	e = q
d:
	if e == -1 {
		goto e
	}
	j = l2 + e*20
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 1))))
	if am != 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if t != -1 {
		goto p
	}
e:
	Q = 0
	R = *I(p.Add(a, v(u(c))+12))
	if R == Q {
		goto q
	}
	S = R + Q
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	ao = i(*B(p.Add(a, v(u(c))+106)))
	ap = an | ao
	*B(p.Add(a, u(S))) = b(ap)
f:
	T = f + 1
	if y != T {
		l = l + 4
		d = D
		f = T
		goto i
	}
h:
	return
b:
	return
j:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))))
	if z != 0 {
		goto r
	}
	A = d
s:
	C = z ^ 1
	D = d + C
	n = A
	E = C
	goto k
r:
	A = f - d
	goto s
p:
	w = *I(p.Add(a, v(u(c))+12))
	if w == 0 {
		goto t
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	aw = i(*B(p.Add(a, v(u(c))+106)))
	ax = av & (aw ^ -1)
	*B(p.Add(a, u(w))) = b(ax)
	ay = *I(p.Add(a, v(u(j))+8))
	x = ay
g:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+e*12)), 0, 4)))
	aD = *I(p.Add(a, u(j)))
	Fn56219(m, aC, aD, x, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto f
l:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 64, 4)))
	o = ac + n*24
	goto m
u:
	e = s
	goto d
a:
	e = h
	goto d
n:
	L = -1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if aj&4 != 0 {
		goto v
	}
	N = 10
w:
	O = i(u(ai)>>(uint(N)%32)) & 1023
	if O == 0 {
		h = L
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	r = ak
	s = 0
x:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if o != al {
		goto y
	}
	goto u
c:
	K = q + 1
	if J != K {
		g = g + 12
		q = K
		goto o
	}
	h = G
	goto a
v:
	N = 20
	goto w
z:
	h = L
	goto a
y:
	P = s + 1
	if O != P {
		r = r + 12
		s = P
		goto x
	}
	goto z
q:
	aq = i(*B(p.Add(a, v(u(c))+16)))
	if aq != 1 {
		goto A
	}
	ar = 1
	*B(p.Add(a, v(u(c))+17)) = b(ar)
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = au
A:
	goto f
t:
	az = i(*B(p.Add(a, v(u(c))+16)))
	if az != 1 {
		x = t
		goto g
	}
	aA = 0
	*B(p.Add(a, v(u(c))+17)) = b(aA)
	x = t
	goto g
}
func Fn56634(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, h, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, d, C, e, D, E, F, G i
	var H j
	_, _, _, _ = q, s, y, F
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 4379
	*I(p.Add(a, v(u(b))+24)) = 513745
	H = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = H
	Fn52839(m, 18410812, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18410876, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, v(u(c))+8))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	*I(p.Add(a, v(u(b))+12)) = o
	*I(p.Add(a, v(u(b))+8)) = n
	*I(p.Add(a, v(u(b))+4)) = l
	*I(p.Add(a, u(b))) = h
	q = Fn9386(m, l0, 1560218, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9391(m, 1555575, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, k[48]))
	Fn56635(m, w+32, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9391(m, 1555596, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, k[48]))
	Fn56635(m, A+44, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18410812), 4))), u(d))
	C = base.AtomicLoad32_8u(m, d, i(18410840))
	if C != 1 {
		goto b
	}
	e = 0
	base.AtomicStore32_8(m, e, i(18410840), e)
	D = *I(p.Add(a, k[49]))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[40])) = G + 1
b:
	m.G0 = b + 32
	return
a:
	return
}
func Fn56741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, s, t, w, g, x, y, z, k, d, A, e, C, D i
	var l, n, o, E i
	var F, q, G j
	_ = x
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	t = *I(p.Add(a, v(u(f))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	g = i(u(w)>>1) & 15
	if g != 0 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = F
c:
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(q)
	*I(p.Add(a, v(u(c))+16)) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	G = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = G
	e = 0
	C = Fn53750(m, c+16, c+8, 2, e, e, c, l2, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 2))))
	o = 8
	switch (n<<(uint(o)%32)|i(u(n)>>(uint(o)%32)))&65535 + -22 {
	case 0, 2:
		goto d
	default:
	}
	Fn58989(m, 762375, 504256, 483)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(g) % 32) & 130048
	x = 0
	y = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	k = (y | z<<16) & 131071
	if k != 0 {
		goto e
	}
	d = 147456
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
	A = i(u(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(A)
	goto c
e:
	d = k | 131072
	goto f
d:
	m.G0 = c + 32
	return l + base.I32_wrap_i64(j(v(q)>>32))
a:
	return 0
}
func Fn56749(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var r, d, f, g, h, k, l, n, s, e, t, w, o, c, q i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	f = base.I32_wrap_i64(l1)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 63, 1))) = b(f)
	g = base.I32_wrap_i64(j(v(l1) >> 8))
	*B(p.Add(a, v(u(d))+62)) = b(g)
	h = base.I32_wrap_i64(j(v(l1) >> 16))
	*B(p.Add(a, v(u(d))+61)) = b(h)
	k = base.I32_wrap_i64(j(v(l1) >> 24))
	*B(p.Add(a, v(u(d))+60)) = b(k)
	l = base.I32_wrap_i64(j(v(l1) >> 32))
	*B(p.Add(a, v(u(d))+59)) = b(l)
	n = base.I32_wrap_i64(j(v(l1) >> 40))
	*B(p.Add(a, v(u(d))+58)) = b(n)
	s = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))) = b(f)
	*B(p.Add(a, v(u(e))+48)) = b(g)
	*B(p.Add(a, v(u(e))+47)) = b(h)
	*B(p.Add(a, v(u(e))+46)) = b(k)
	*B(p.Add(a, v(u(e))+45)) = b(l)
	*B(p.Add(a, v(u(e))+44)) = b(n)
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	o = 0
	for {
		c = w + o
		*B(p.Add(a, base.MemoryEA(m, v(u(c+135)), 0, 1))) = b(f)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+134)), 0, 1))) = b(g)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+133)), 0, 1))) = b(h)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+132)), 0, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+131)), 0, 1))) = b(l)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+130)), 0, 1))) = b(n)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+129)), 0, 1))) = b(f)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 1))) = b(g)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+127)), 0, 1))) = b(h)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+126)), 0, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+125)), 0, 1))) = b(l)
		*B(p.Add(a, base.MemoryEA(m, v(u(c+124)), 0, 1))) = b(n)
		q = o + 60
		if q != 600 {
			o = q
			continue
		}
		break
		break
	}
	return
}
func Fn57166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, d, c, k, C, l, n, e, o, q, r, s, b, D, t, E i
	var F, G, w, f, x, y, g, H, J, z, h, j, K, A, L i
	B = m.G0
	d = B - 32
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(k) <= u(c) {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = C
	A = c + 4
c:
	*I(p.Add(a, v(u(l0))+4)) = A
	m.G0 = d + 32
	return
d:
	Fn57169(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, u(l0)))
	n = (c - l) >> 2
	e = n + 1
	if 1073741824 <= u(e) {
		goto d
	}
	o = k - l
	q = o >> 1
	if u(e) < u(q) {
		goto e
	}
	r = e
f:
	if u(o) < 2147483644 {
		goto g
	}
	s = 1073741823
h:
	b = Fn57167(m, d+12, s, n, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = E
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	w = *I(p.Add(a, u(l0)))
	f = G - w
	x = F - f
	if f == 0 {
		goto i
	}
	base.MemoryCopy(m, x, w, f)
i:
	y = t + 4
	*I(p.Add(a, v(u(l0))+4)) = y
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = x
	*I(p.Add(a, v(u(b))+8)) = g
	H = *I(p.Add(a, v(u(l0))+8))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = J
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = g
	z = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	if z == h {
		goto j
	}
	*I(p.Add(a, v(u(b))+8)) = h + (z-h+3)&-4
j:
	j = *I(p.Add(a, u(b)))
	if j == 0 {
		goto k
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, j, K-j)
	a = m.M
k:
	A = y
	goto c
e:
	r = q
	goto f
g:
	s = r
	goto h
a:
	return
}
func Fn57185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, q, r, d, s, t, h, l, w, x, y, z, g, e, A, C i
	var D, E, F, G, H, K, L, N, O, n, P, Q, R, c i
	var S, f, T j
	_ = G
	o = m.G1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+520)), 0, 1))))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	d = 10
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416393, 1))))
	if s != 0 {
		c = d
		goto a
	}
	if q&1 != 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		goto d
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 49, 1))))
	if t&1 != 0 {
		c = d
		goto a
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6224, 4)))
	l = base.I32_rotl(h+-512, i(23))
	if 7 < u(l) {
		goto c
	}
	if i(1)<<(uint(l)%32)&139 == 0 {
		goto c
	}
	if h != 4096 {
		c = d
		goto a
	}
c:
	w = *I(p.Add(a, k[50]))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 4)))
	Fn53896(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, k[50]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 80, 4)))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 288, 8)))
	f = S + 1
	if f == 0 {
		goto e
	}
	*J(p.Add(a, v(u(g))+288)) = f
e:
	e = *I(p.Add(a, v(u(g))+284))
	A = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(A))
	C = base.AtomicLoad32_8u(m, e, i(28))
	if C != 1 {
		goto f
	}
	D = 0
	base.AtomicStore32_8(m, e, i(28), D)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[40])) = H + 1
f:
	K = 1
	*B(p.Add(a, v(u(l1))+236)) = b(K)
	L = *I(p.Add(a, v(u(l1))+264))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 6208, 4)))
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	n = Fn57186(m, l1, f, N, T, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if n != 10 {
		c = n
		goto a
	}
	Q = Fn57174(m, l1, l1, f, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = Q
a:
	return c
b:
	return 0
}
func Fn57199(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, d, n, o, q, r, c, s, t, w, x i
	var y, z, A, C, D, E, f i
	var F j
	_, _ = A, D
	g = m.G0
	b = g - 624
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2412, 4)))
	if h == 0 {
		goto e
	}
	k = Fn57668(m, l0+2412, 1, b+512)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	base.MemoryFill(m, b, i(0), i(512))
	base.MemoryCopy(m, b+48, b+512, i(111))
g:
	e = l0 + 1900
	base.MemoryCopy(m, e, b, i(512))
	d = Fn57195(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	c = Fn57273(m, b+512, o, q, 2, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if t != 0 {
		goto h
	}
	Fn58989(m, 1467706, 510657, 193)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 624
	return f
i:
	D = Fn57280(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = x
	goto d
f:
	f = 11
	goto d
e:
	base.MemoryFill(m, b, i(0), i(512))
	goto g
a:
	return 0
c:
	z = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn57280(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
h:
	x = Fn57283(m, c, 1024, 512, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	goto i
b:
	goto a
}
func Fn57673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, e, l, n, o, f, q, r, g, s, t, w, h, x, y i
	var z, A, C, D, d i
	var E, F, G, H j
	k = m.G0
	c = k - 544
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		goto a
	}
	if e == 1 {
		goto d
	}
	d = 48
b:
	m.G0 = c + 544
	return d
a:
	d = 105
	goto b
d:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1+504)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+496)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = F
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 480, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1+488)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = H
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	f = 0
	q = Fn52392(m, c, 32, c+500, l, n, 5, o, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q == -1 {
		goto a
	}
	g = l1 + 12
	base.MemoryCopy(m, c+32, g, i(468))
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, v(u(l0))+12))
	h = 0
	x = Fn52392(m, c+32, 496, g, s, t, 5, w, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if x == -1 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 528, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 508, 4))) = A
	C = i(*B(p.Add(a, v(u(l1))+4)))
	D = C & 127
	*B(p.Add(a, v(u(l1))+4)) = b(D)
	d = 10
	goto b
c:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn57931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, N, w, q, x, y, z, O, A, k, f, l, b, n, C, P i
	var r, o, D, Q, c, d, R, E, F, s, G, J, K, g, h, e i
	var j, L i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if l2 != -1 {
		q = l2
		goto c
	}
	N = *I(p.Add(a, v(u(l1))+40))
	if t&67108864 != 0 {
		goto d
	}
	w = 10
e:
	q = i(u(N)>>(uint(w)%32)) & 1023
c:
	x = l0 + -6
	y = 1
	if u(y) < u(q) {
		goto f
	}
	z = y
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	A = z
	k = O
	f = x - i(u(t&1023+7)>>3)
	l = x
	b = 0
	n = 1
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 5, 1))))
	if P&1 != 0 {
		c = l
		d = n
		goto i
	}
	if n&255 == 0 {
		goto j
	}
	r = n
	o = l
k:
	D = r << 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if r&Q != 0 {
		E = o
		F = D
		goto l
	}
	c = o
	d = D
i:
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+9)), 0, 2))))
	if R&16368 == 0 {
		goto m
	}
	E = c
	F = d
l:
	g = f
	h = E
	e = b
	j = F
a:
	L = A + -1
	if L != 0 {
		A = L
		k = k + 12
		f = g
		l = h
		b = e
		n = j
		goto h
	}
	return e
d:
	w = 20
	goto e
f:
	z = q
	goto g
m:
	s = f + -1
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	if J&16711680 != 0 {
		goto b
	}
	K = J & 255
	switch K + -14 {
	case 0, 2:
		goto b
	case 1:
		g = s
		h = c
		e = b
		j = d
		goto a
	default:
	}
	if K != 5 {
		g = s
		h = c
		e = b
		j = d
		goto a
	}
b:
	if -1 < G {
		g = s
		h = c
		e = b
		j = d
		goto a
	}
	g = f + -2
	h = c
	e = b + i(u(G)>>6)&1
	j = d
	goto a
j:
	r = 1
	o = l + -1
	goto k
}
func Fn58117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, d, c, q, h, e, r, s, t, w, x, k, y, z, A i
	var b, B, C, f, D, E, F, G, H, K, l, L, N i
	var n j
	g = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	c = Fn59055(m, g, 512, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = c + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
	e = c + 24
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = r
	*I(p.Add(a, u(h))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	t = s + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(t))
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = l3
	w = Fn58323(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = Fn57815(m, w, l0, c, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4))) = 1
	A = *I(p.Add(a, v(u(k))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	Fn57890(m, b, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = C
	*I(p.Add(a, v(u(b))+56)) = b
	f = Fn56988(m, 0, l1, l2, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = f
	if f != 10 {
		goto e
	}
	Fn57891(m, b, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 10
f:
	L = *I(p.Add(a, v(u(b))+44))
	Fn57887(m, L)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		*I(p.Add(a, v(u(l0))+216)) = 9359917
		m.G0 = d + 16
		return l
	}
a:
	return 0
b:
	K = *I(p.Add(a, v(u(d))+12))
	l = K
	goto f
e:
	Fn57889(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn58085(m, d+12, l0, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn58384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, q, r, c, d, s, f, t, g, w, h, x, e, y i
	var z, A, C, k, l, D, E, F, G, H, K, L i
	var N, O j
	_, _, _ = t, G, K
	n = m.G0
	b = n - 432
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 288, 1))))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, v(u(l1))+40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	if r < 2 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c&(d-s))), 42, 1))))
	t = base.B2i32(f < d)
	if f < d {
		goto d
	}
	g = -5
e:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 1))))
	if f < d {
		goto f
	}
	h = -4
g:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 1))))
	if w<<8|x&248 == 8 {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if y&16 != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(e))+20))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 49, 1))))
	if A&129 != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 429496729600
	k = b + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 420, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 428, 4))) = 321
	*I(p.Add(a, v(u(b))+424)) = 340902
	N = *J(p.Add(a, v(u(b))+424))
	*J(p.Add(a, v(u(b))+8)) = N
	l = Fn59087(m, c, e, k, -1, b+8, b+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+420)) = l
	Fn57006(m, C, c, e, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	K = Fn53826(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
a:
	m.G0 = b + 432
	return
d:
	g = -4
	goto e
f:
	h = -3
	goto g
b:
	F = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn53826(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
c:
	return
}
func Fn58601(m *base.Module, l0 int32) {
	a := m.M
	var o, b, q, r, c, d, f, s, g, h, j, t, e, l, w, x i
	var y, z, n, A, B, C, D i
	_ = y
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18515160, 4)))
	if q != 0 {
		goto c
	}
	r = 0
	c = *I(p.Add(a, k[51]))
	if c == r {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	*I(p.Add(a, k[52])) = c
	d = c << 2
	f = Fn9055(m, d+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	g = f + 16
	if d == 0 {
		goto b
	}
	h = (d+-1)&-4 + 4
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, g, i(0), h)
b:
	j = 0
	*I(p.Add(a, k[53])) = g
	t = base.I32_div_u_s(l0+-1, c)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = t + 1
	e = j
	l = j
f:
	w = Fn58602(m, 0, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	z = *I(p.Add(a, k[53]))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+e)), 0, 4))) = w
	n = l + 1
	A = *I(p.Add(a, k[52]))
	if u(n) < u(A) {
		e = e + 4
		l = n
		goto f
	}
	m.G0 = b + 16
	return
e:
	Fn58989(m, 1083145, 507439, 945)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1083672, 507439, 944)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 203189, 507439, 943)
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
func Fn58825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, r, c, s, t, w, x, y, z, A, d, f, h, j, g, l i
	var C, D, E, F, n, G, H, J, K, L, N, o, q, O, P, Q i
	var R, S, T, b i
	_ = S
	e = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA32(m, u(c), 12, 16))) = e
	s = *I(p.Add(a, base.MemoryEA32(m, 0, 18408332, 18408336)))
	t = *I(p.Add(a, base.MemoryEA32(m, 0, 18516648, 18516652)))
	w = Fn58824(m, s, l0, t+88, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		b = e
		goto a
	}
	y = *I(p.Add(a, k[54]))
	if 4 < u(y) {
		b = 1
		goto a
	}
	z = *I(p.Add(a, k[55]))
	Fn52827(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 1
	f = *I(p.Add(a, k[55]))
	h = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA32(m, u(f), 4, 8)))
	if h == j {
		o = d
		q = f
		goto c
	}
	g = h
d:
	l = *I(p.Add(a, base.MemoryEA32(m, u(g), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA32(m, u(l), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA32(m, u(l), 28, 32)))
	E = Fn58824(m, C, l0, D, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto e
	}
	n = g + 4
	if n == j {
		goto f
	}
	g = n
	goto d
a:
	m.G0 = c + 16
	return b
b:
	return 0
c:
	Fn52836(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o != 0 {
		b = d
		goto a
	}
	P = i(*B(p.Add(a, k[56])))
	if P&1 != 0 {
		b = d
		goto a
	}
	Q = *I(p.Add(a, k[54]))
	if Q != 0 {
		b = d
		goto a
	}
	R = *I(p.Add(a, k[57]))
	S = Fn57121(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = 1
	goto a
f:
	K = *I(p.Add(a, v(u(c))+12))
	L = 0
	N = *I(p.Add(a, k[55]))
	o = base.B2i32(K == L)
	q = N
	goto c
e:
	G = 0
	H = *I(p.Add(a, k[55]))
	Fn52836(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	b = G
	goto a
}
func Fn58900(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, l, n, o, q, r, s, d, t, w, x, y i
	var z, A, C, D i
	var c, E j
	_ = z
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	if f == 0 {
		goto b
	}
	Fn58981(m, l0+384, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*J(p.Add(a, v(u(l0))+376)) = c
	h = 0
	*I(p.Add(a, v(u(l0))+368)) = h
	*J(p.Add(a, v(u(l0))+360)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+384)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 599
	*I(p.Add(a, v(u(b))+8)) = 338297
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, l+440, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 1))))
	if o == 1 {
		goto c
	}
	q = *I(p.Add(a, k[47]))
	Fn58882(m, q+536, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 0
	d = *I(p.Add(a, k[47]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(440), 4))), u(s))
	t = base.AtomicLoad32_8u(m, d, i(468))
	if t != 1 {
		goto d
	}
	w = 0
	base.AtomicStore32_8(m, d, i(468), w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 444, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, k[40]))
	*I(p.Add(a, k[40])) = A + 1
d:
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(C))
	m.G0 = b + 16
	return
a:
	return
c:
	Fn58989(m, 24515, 503479, 2301)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, q, B, C, D, l, E, F, G, J, r, s, K, L, c i
	var N, O, P, Q, t, R, S, T, U, V, W, X, f, Y, w, d i
	var Z, e, g, aa, n, o, x, k, y, ab i
	var z, ac j
	_, _, _ = C, T, W
	A = m.G0
	b = A - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if q == 0 {
		goto f
	}
	B = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(B)
	*I(p.Add(a, u(l0))) = 11515044
	C = Fn60348(m, l0, q, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	l = *I(p.Add(a, v(u(l1))+4))
	if l != 0 {
		goto g
	}
	E = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(E)
	*I(p.Add(a, u(l0))) = 11515044
	goto b
a:
	return
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	z = m.T0[G].(func(*base.Module, i) j)(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+4))
	s = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 28, 4)))
	c = m.T0[L].(func(*base.Module, i, j, j, i, i, i) i)(m, r, 0, z, s, s, b+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(O)
	*I(p.Add(a, u(l0))) = 11515044
	*I(p.Add(a, v(u(b))+12)) = 0
	P = Fn60357(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l1))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	T = m.T0[S].(func(*base.Module, i, j, j, i, i, i) i)(m, t, 0, z, P, c, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if c < -1 {
		goto d
	}
	f = i(*H(p.Add(a, v(u(l0))+4)))
	if f&16 == 0 {
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = f & 2
	if w != 0 {
		goto h
	}
	d = Y
i:
	if c != -1 {
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if w != 0 {
		goto k
	}
	e = Z
l:
	if d < 1 {
		o = e
		goto e
	}
	g = e
m:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if aa == 0 {
		o = g
		goto e
	}
	n = g + 2
	if u(n) < u(e+d<<1) {
		g = n
		goto m
	}
	o = n
e:
	k = (o - e) >> 1
n:
	if 1023 < k {
		goto o
	}
	y = k<<5 | f&31
p:
	ab = y & 65519
	*H(p.Add(a, v(u(l0))+4)) = h(ab)
d:
	goto b
c:
	V = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn60353(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
h:
	d = 29
	goto i
j:
	if c < d {
		goto q
	}
	x = d
r:
	k = x
	goto n
k:
	e = l0 + 6
	goto l
q:
	x = c
	goto r
o:
	*I(p.Add(a, v(u(l0))+8)) = k
	y = f | -32
	goto p
}
func Fn59235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, E, f, g, h, F, G, c, j, k, H, J, l, n, o, q i
	var K, r, s, L, N, t, O, P, Q, R, w, S, T, d, x, e i
	var y, U, z, A, B, V, W, X, Y, Z, C, aa, ab, D, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am i
	_ = V
	if l1 == 0 {
		goto b
	}
	b = Fn60282(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = 2
	F = base.I32_div_s(g, h)
	if g < h {
		o = f
		goto c
	}
	G = *I(p.Add(a, v(u(b))+8))
	c = G
	j = F
	k = 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = H + k - J
	n = j + -1
	if n != 0 {
		c = c + 8
		j = n
		k = l
		goto d
	}
	o = l
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if q == 0 {
		r = f
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	r = K
e:
	switch r + o {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	C = Fn60295(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 84, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	Fn60630(m, D, C, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if 0 < ag {
		goto h
	}
	ah = Fn59225(m, l0, 11, ac)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn59223(m, l0, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
b:
	return
g:
	w = -2
	S = *I(p.Add(a, v(u(b))+16))
	T = *I(p.Add(a, v(u(b))+8))
	d = T
	x = w
	e = 0
i:
	y = x + 2
	if y < S&w {
		goto j
	}
	B = -1
k:
	V = Fn60361(m, l0+280, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn60245(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn60393(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
f:
	s = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if s < N {
		goto l
	}
	t = 16777216
m:
	Fn59223(m, l0, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn60245(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn60393(m, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
l:
	t = s
	goto m
n:
	B = z + e
	goto k
j:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = U - z
	if A <= e {
		d = d + 8
		x = y
		e = e - A
		goto i
	}
	goto n
h:
	ak = Fn60245(m, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn60393(m, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn60159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, e, l, n, t, w, o, x, y, z, A, C, c, d, q i
	var D, r, E, F, f, g, G, H, J, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if l1 < h {
		goto a
	}
	j = 4
	e = h >> (uint(j) % 32)
	l = (l1 + 512) & 4193792
	n = i(u(l) >> (uint(j) % 32))
	t = *I(p.Add(a, v(u(l0))+4))
	if n <= t {
		goto b
	}
	w = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if o == w {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	y = m.T0[o].(func(*base.Module, i, i) i)(m, x, 278528)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	c = y
f:
	if c != 0 {
		goto g
	}
	return 0
a:
	return 1
b:
	f = e << 2
	g = e
h:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+g+52)), 0, 1))) = b(G)
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+f)), 0, 4))) = J
	s = g + 1
	if s < n {
		f = f + 4
		g = s
		goto h
	}
	*I(p.Add(a, v(u(l0))+40)) = l
	goto a
e:
	A = Fn9055(m, 278528)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		c = A
		goto f
	}
c:
	return 0
g:
	d = *I(p.Add(a, u(l0)))
	q = e << 2
	if q == 0 {
		goto i
	}
	base.MemoryCopy(m, c, d, q)
i:
	if d == 11206224 {
		goto d
	}
	D = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if r == D {
		goto j
	}
	E = *I(p.Add(a, k[58]))
	m.T0[r].(func(*base.Module, i, i))(m, E, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
d:
	*I(p.Add(a, v(u(l0))+4)) = 69632
	*I(p.Add(a, u(l0))) = c
	goto b
j:
	Fn9058(m, d)
	a = m.M
	goto d
}
func Fn60480(m *base.Module) int32 {
	a := m.M
	var x, y, z, A, B, f, b, g, h, C, c, l, n, e, d, o i
	var q, r, D, s, t, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, w i
	var T j
	_ = F
	x = 0
	y = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18527512, 4)))
	if z == x {
		goto b
	}
	Fn60173(m, 18527472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	f = *I(p.Add(a, k[59]))
	if f == B {
		goto c
	}
	b = f
	g = -1
	h = 0
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	c = g
	l = h
d:
	n = c
	e = c * 12
g:
	d = n + 1
	if C <= d {
		goto h
	}
	o = *I(p.Add(a, u(b)))
	q = 12
	r = e + q
	D = *I(p.Add(a, base.MemoryEA(m, v(u(o+e+q)), 0, 4)))
	if D < 0 {
		n = d
		e = r
		goto g
	}
	s = o + r
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	if E != 0 {
		c = d
		goto d
	}
	F = Fn60061(m, b, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	Fn60484(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	N = *I(p.Add(a, k[59]))
	b = N
	g = d
	h = 1
	goto f
b:
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(18527504), 4))), u(w))
	return 1
a:
	return 0
c:
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527496), 4)))))
	Fn8040(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[59]))
	Fn60054(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	*I(p.Add(a, k[59])) = S
	goto b
h:
	if l&255 != 0 {
		c = -1
		l = 0
		goto d
	}
	goto c
e:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = y
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18527496), 4)))))
	Fn8040(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn60589(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, e, t, f, w, x, b, g, c, y, h, z, A, j, B, l i
	var n, d, o, q, C, D, r i
	if l0 == 0 {
		return 0
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s != 878368812 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e&4 == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	if f == 0 {
		b = e
		goto e
	}
	m.T0[f].(func(*base.Module, i))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+4))
	b = x
e:
	g = b & -5
	*I(p.Add(a, v(u(l0))+4)) = g
	if b&2 == 0 {
		n = g
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if c == 11206224 {
		goto c
	}
	y = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if h == y {
		goto g
	}
	z = *I(p.Add(a, k[58]))
	m.T0[h].(func(*base.Module, i, i))(m, z, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	j = 0
	*I(p.Add(a, v(u(l0))+56)) = j
	*I(p.Add(a, v(u(l0))+24)) = j
	B = *I(p.Add(a, v(u(l0))+4))
	l = B & -3
	*I(p.Add(a, v(u(l0))+4)) = l
	n = l
f:
	d = 0
	*I(p.Add(a, v(u(l0))+52)) = d
	if n&1 == d {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
	if l0 == 11206224 {
		r = d
		goto d
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if q == o {
		goto h
	}
	C = *I(p.Add(a, k[58]))
	m.T0[q].(func(*base.Module, i, i))(m, C, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return 0
a:
	return l0
b:
	return 0
g:
	Fn9058(m, c)
	a = m.M
	goto c
d:
	return r
h:
	Fn9058(m, l0)
	a = m.M
	r = o
	goto d
}
func Fn61068(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var s, d, c, g, t, h, w, x, y, z, A, C, D, f, j, k i
	var E, l, F, G, H, n, J, K, L, N, O, e, P, o, Q, R i
	var S, T, V, W, X, Y, q, r i
	_, _, _ = N, R, Y
	s = m.G0
	d = s - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 464, 4)))
	if g != l2 {
		goto b
	}
	r = 0
c:
	m.G0 = d + 16
	return r
b:
	t = m.G1
	h = t + 496
	w = Fn60877(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4)))
	z = Fn52113(m, g, w, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	n = 0
e:
	J = Fn60877(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(c))+556))
	N = Fn52113(m, l2, J, L, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = c + 704
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto f
	}
	o = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if Q == o {
		goto g
	}
f:
	R = Fn9547(m, e, 0)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+464)) = l2
	S = *I(p.Add(a, v(u(c))+448))
	T = *I(p.Add(a, v(u(c))+548))
	V = Fn52125(m, S, T, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = Fn9550(m, e)
	a = m.M
	if V != 0 {
		goto h
	}
	q = n
i:
	r = q
	goto c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 456, 4)))
	j = Fn9478(m, f)
	a = m.M
	if 64 < u(j) {
		goto j
	}
	k = f
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = k
	Fn52178(m, 126, 64, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 200, 1))))
	G = F | 2
	*B(p.Add(a, v(u(l))+200)) = b(G)
	Fn60824(m, l0, 0, 515429, 90)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		n = C
		goto e
	}
a:
	return 0
j:
	k = f + j + -64
	goto k
h:
	q = X
	goto i
}
func Fn61152(m *base.Module, l0 int32, l1 int32) int64 {
	b := m.M
	var a i
	var d, e, f, g, h, k, l, n, o, q, r, s, t, w, x, y j
	var z, A, C, D, E, F, G, H, I, J, K, L, c j
	a = l1 - l0
	switch l0 + -1 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	default:
		c = -1
	}
h:
	return c
a:
	L = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	c = L << 10
	goto h
b:
	J = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	K = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	return J<<18 | K<<10
c:
	G = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	H = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	I = j(*B(p.Add(b, u(a))))
	return G<<18 | H<<10 | I<<26
d:
	C = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 1))))
	D = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	E = j(*B(p.Add(b, v(u(a))+1)))
	F = j(*B(p.Add(b, u(a))))
	return C<<18 | D<<10 | E<<26 | F<<34
e:
	w = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 3, 1))))
	x = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
	y = j(*B(p.Add(b, v(u(a))+2)))
	z = j(*B(p.Add(b, v(u(a))+1)))
	A = j(*B(p.Add(b, u(a))))
	return w<<18 | x<<10 | y<<26 | z<<34 | A<<42
f:
	n = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
	o = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 5, 1))))
	q = j(*B(p.Add(b, v(u(a))+3)))
	r = j(*B(p.Add(b, v(u(a))+2)))
	s = j(*B(p.Add(b, v(u(a))+1)))
	t = j(*B(p.Add(b, u(a))))
	return n<<18 | o<<10 | q<<26 | r<<34 | s<<42 | t<<50
g:
	d = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 5, 1))))
	e = j(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 6, 1))))
	f = j(*B(p.Add(b, v(u(a))+4)))
	g = j(*B(p.Add(b, v(u(a))+3)))
	h = j(*B(p.Add(b, v(u(a))+2)))
	k = j(*B(p.Add(b, v(u(a))+1)))
	l = j(*B(p.Add(b, u(a))))
	return d<<18 | e<<10 | f<<26 | g<<34 | h<<42 | k<<50 | l<<58
}
func Fn61164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, c, t, w, x, e, y, h, f, k, z, g, l, A, n, C i
	var o, D, j, q, r, E, F, d i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if -1 < t {
		e = 0
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 300, 4)))
	e = x
b:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if y&40 != 0 {
		goto c
	}
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 14, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = h
	f = l4 - h - e
	if u(f) <= u(l2) {
		d = f
		goto a
	}
	k = e + h
	if k == 0 {
		d = f
		goto a
	}
	base.MemoryCopy(m, l3, f, k)
	d = f
a:
	m.G0 = c + 16
	return d
c:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(z)
	g = l2 + e + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = g
	if !(u(g) < u(l4)) {
		d = g
		goto a
	}
	l = g
d:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	n = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, l1, e, c+12, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = n
	if n == 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(c))+12))
	if u(l4) <= u(o) {
		d = l
		goto a
	}
	l = o
	goto d
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 456, 4)))
	q = Fn9478(m, j)
	a = m.M
	if 64 < u(q) {
		goto g
	}
	r = j
h:
	*I(p.Add(a, u(c))) = r
	Fn52178(m, 126, 64, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = 126
		d = 0
		goto a
	}
e:
	return 0
g:
	r = j + q + -64
	goto h
}
func Fn61691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, l, b, j, k, c, n, o, q, d, r, s, t, e, w, x i
	var y, f, z, A, B, g, C, D, E, F i
	h = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = h
	*I(p.Add(a, v(u(b))+24)) = l2
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+12)) = l2
	*I(p.Add(a, v(u(b))+8)) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(b))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	*I(p.Add(a, v(u(b))+16)) = k
	*I(p.Add(a, v(u(b))+4)) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == h {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i, i, i))(m, c, b, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, d, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if e == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	m.T0[x].(func(*base.Module, i, i, i))(m, e, b, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	m.T0[A].(func(*base.Module, i, i, i))(m, f, b, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if g == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	m.T0[D].(func(*base.Module, i, i, i))(m, g, b, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = 0
	F = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(l0))+4)) = F
	m.G0 = b + 32
	return
a:
	return
}
func Fn62237(m *base.Module, l0 int32, l1 int32) {
	var l u
	a := m.M
	var ac, b, ad, ae, af, y, ag, h, z, A, ah, n, ai, j, aj, C i
	var ak, al, am, D, e, E, an, ao, ap, aq, F, c, d, G, o, ar i
	var f, H, as, K, L, N, O, P, at, Q, R, q, r, s, au, av i
	var aw, ax, ay, S, t, az, g, T, aA, V, W, X, Y, Z, aB, aa i
	var ab, w, x i
	_ = aj
	ac = m.G0
	b = ac - 32
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	y = 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if ag&y == 0 {
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	z = y
	A = 0
g:
	l++
	if l&4095 == 0 {
		base.SpinRelax()
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(A<<2)), 18543032, 4)))
	n = 0
h:
	l++
	if l&8191 == 0 {
		base.SpinRelax()
	}
	ai = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ah+148+n, i(0), 4)))))
	if j == ai {
		goto c
	}
	aj = 68
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(68), 4)))))
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(72), 4)))))
	if u(h) < u(C) {
		goto c
	}
	if u(ak+al*72) <= u(h) {
		goto c
	}
	am = base.I32_rem_u_s(h-C, i(72))
	if am == 0 {
		e = h
		goto i
	}
c:
	D = n + 4
	if D != 4096 {
		n = D
		goto h
	}
	e = 0
i:
	if z&1 == 0 {
		goto j
	}
	E = 0
	if e == E {
		z = E
		A = 1
		goto g
	}
j:
	if e == 0 {
		goto a
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4)))))
	if an&3 != 2 {
		goto a
	}
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 28, 4)))
	m.T0[ap].(func(*base.Module, i, i))(m, l1, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 0
	*I(p.Add(a, v(u(b))+12)) = 18543032
	F = 16
	c = b + F
	d = b + 20
	G = b + 28
	o = b + 24
	ar = m.G0
	f = ar - F
	m.G0 = f
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 1 < u(H) {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = H
	L = as
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2+i(k[60]))), 0, 4)))
	*I(p.Add(a, v(u(f))+8)) = N
	O = Fn62382(m, N, f+12, o)
	a = m.M
	P = *I(p.Add(a, u(c)))
	if O == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = P
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, u(d))) = at + 1
	r = O
m:
	m.G0 = f + 16
	if r == 0 {
		goto a
	}
	s = r
n:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	if au != l0 {
		goto o
	}
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	m.T0[aw].(func(*base.Module, i, i))(m, l1, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
o:
	ay = *I(p.Add(a, v(u(b))+12))
	S = b + 28
	t = b + 24
	az = m.G0
	g = az - 16
	m.G0 = g
	T = *I(p.Add(a, u(c)))
	if 1 < u(T) {
		goto d
	}
	aA = *I(p.Add(a, u(d)))
	V = T
	W = aA
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ay+V<<2)), 0, 4)))
	*I(p.Add(a, v(u(g))+8)) = X
	Y = Fn62382(m, X, g+12, t)
	a = m.M
	Z = *I(p.Add(a, u(c)))
	if Y == 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = Z
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(d))) = aB + 1
	x = Y
r:
	m.G0 = g + 16
	if x != 0 {
		s = x
		goto n
	}
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = 2
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = q
	r = q
	goto m
l:
	*I(p.Add(a, u(c))) = P + 1
	Q = 0
	*I(p.Add(a, u(d))) = Q
	R = *I(p.Add(a, u(c)))
	if u(R) < 2 {
		K = R
		L = Q
		goto k
	}
	goto e
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = 2
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = w
	*I(p.Add(a, u(d))) = w
	x = w
	goto r
q:
	*I(p.Add(a, u(c))) = Z + 1
	aa = 0
	*I(p.Add(a, u(d))) = aa
	ab = *I(p.Add(a, u(c)))
	if u(ab) < 2 {
		V = ab
		W = aa
		goto p
	}
	goto d
	goto d
}
func Fn62738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, t, w, x, y, z i
	var A, d, C, D, E, F, l i
	var G j
	_, _ = z, E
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
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
g:
	switch k & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		d = l0 + 296
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto e
	}
d:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 328
	goto a
l:
	d = l0 + 320
	goto a
k:
	d = l0 + 312
	goto a
j:
	d = l0 + 304
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto b
h:
	Fn63352(m, c, l0+24)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
c:
	return 0
}
func Fn62752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, k, l, n, e, o, g, q, r, s, t, w, x, y i
	var z, A, C, c, D, E, F, G, h i
	var K, L j
	_, _, _ = s, A, F
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto d
	}
	b = f
	d = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	g = k
g:
	switch g & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		c = l0 + 40
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		b = h
		d = d + 4
		goto e
	}
d:
	return 0
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto b
	}
	g = e
	goto g
a:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, b, L, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
m:
	c = l0 + 72
	goto a
l:
	c = l0 + 64
	goto a
k:
	c = l0 + 56
	goto a
j:
	c = l0 + 48
	goto a
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
h:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, K, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
c:
	return 0
}
func Fn62768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, t, w, x, y, z i
	var A, d, C, D, E, F, l i
	var G j
	_, _ = z, E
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
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
g:
	switch k & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		d = l0 + 136
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto e
	}
d:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 168
	goto a
l:
	d = l0 + 160
	goto a
k:
	d = l0 + 152
	goto a
j:
	d = l0 + 144
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto b
h:
	Fn63353(m, c, l0+24)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
c:
	return 0
}
func Fn63021(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var o, q, d, r, s, e, f, h, t, w, b, x, c, y, z, A i
	var C, j, D, l, E, g, F, G, H, J, K i
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18695424, 4)))
	if q == o {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(s) <= u(d) {
		goto a
	}
	e = d
d:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		goto a
	}
	h = e & 255
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	b = w + h*3904
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if x&3 != 2 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+188))
	y = *I(p.Add(a, k[61]))
	if u(y) <= u(c) {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1372, 1))))
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1376, 4)))
	if u(A) <= u(c) {
		goto b
	}
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1380, 4)))
	j = C + c*96
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	if D != 0 {
		goto f
	}
b:
	l = 0
	*I(p.Add(a, v(u(l0))+188)) = l
	E = *I(p.Add(a, v(u(l0))+184))
	g = E + 1
	*I(p.Add(a, v(u(l0))+184)) = g
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18574848), 4)))))
	if u(F) <= u(g) {
		goto a
	}
	e = g
	goto d
c:
	return 137
a:
	*I(p.Add(a, v(u(l0))+188)) = 0
	K = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = K + 1
	goto c
f:
	*I(p.Add(a, v(u(l0))+196)) = c + 1
	G = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+192)) = G
	H = Fn63011(m, l0, j)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
	return 0
}
func Fn63093(m *base.Module, l0 int32) int32 {
	var n u
	a := m.M
	var o, q, d, r, s, e, f, h, t, w, b, x, c, y, z, A i
	var C, j, D, l, E, g, F, G, H, J, K i
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18695444, 4)))
	if q == o {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4)))
	*I(p.Add(a, v(u(l0))+456)) = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4)))
	*I(p.Add(a, v(u(l0))+460)) = r
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(s) <= u(d) {
		goto a
	}
	e = d
d:
	n++
	if n&4095 == 0 {
		base.SpinRelax()
	}
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(e)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		goto a
	}
	h = e & 255
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(t) <= u(h) {
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	b = w + h*3904
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if x&3 != 2 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+460))
	y = *I(p.Add(a, k[62]))
	if u(y) <= u(c) {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1396, 1))))
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1400, 4)))
	if u(A) <= u(c) {
		goto b
	}
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1404, 4)))
	j = C + c*400
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 48, 4)))
	if D != 0 {
		goto f
	}
b:
	l = 0
	*I(p.Add(a, v(u(l0))+460)) = l
	E = *I(p.Add(a, v(u(l0))+456))
	g = E + 1
	*I(p.Add(a, v(u(l0))+456)) = g
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18574848), 4)))))
	if u(F) <= u(g) {
		goto a
	}
	e = g
	goto d
c:
	return 137
a:
	*I(p.Add(a, v(u(l0))+460)) = 0
	K = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+456)) = K + 1
	goto c
f:
	*I(p.Add(a, v(u(l0))+468)) = c + 1
	G = *I(p.Add(a, v(u(l0))+456))
	*I(p.Add(a, v(u(l0))+464)) = G
	H = Fn63082(m, l0, j)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
	return 0
}
func Fn63198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, t, w, x, y, z i
	var A, d, C, D, E, F, l i
	var G j
	_, _ = z, E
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
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
g:
	switch k & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		d = l0 + 296
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto e
	}
d:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 328
	goto a
l:
	d = l0 + 320
	goto a
k:
	d = l0 + 312
	goto a
j:
	d = l0 + 304
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 284, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto b
h:
	Fn63352(m, c, l0+24)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
c:
	return 0
}
func Fn63214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, d, k, l, n, e, o, g, q, r, s, t, w, x, y i
	var z, A, C, c, D, E, F, G, h i
	var K, L j
	_, _, _ = s, A, F
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f == 0 {
		goto d
	}
	b = f
	d = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	g = k
g:
	switch g & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		c = l0 + 40
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h != 0 {
		b = h
		d = d + 4
		goto e
	}
d:
	return 0
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto b
	}
	g = e
	goto g
a:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i, j, i) i)(m, b, L, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	goto b
m:
	c = l0 + 72
	goto a
l:
	c = l0 + 64
	goto a
k:
	c = l0 + 56
	goto a
j:
	c = l0 + 48
	goto a
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 24, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i) i)(m, b, w, x, 16044356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
h:
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	s = m.T0[r].(func(*base.Module, i, j, i) i)(m, b, K, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
c:
	return 0
}
func Fn63230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, c, e, n, o, q, f, r, k, s, t, w, x, y, z i
	var A, d, C, D, E, F, l i
	var G j
	_, _ = z, E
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
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = n
g:
	switch k & 65535 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		d = l0 + 136
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l != 0 {
		c = l
		e = e + 4
		goto e
	}
d:
	return 0
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(u(f)>>3))), 0, 1))))
	if i(u(r)>>(uint(f&7)%32))&1 == 0 {
		goto b
	}
	k = f
	goto g
a:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, j, i) i)(m, c, G, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	goto b
m:
	d = l0 + 168
	goto a
l:
	d = l0 + 160
	goto a
k:
	d = l0 + 152
	goto a
j:
	d = l0 + 144
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, c, t, w, 16044356)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	goto b
h:
	Fn63353(m, c, l0+24)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
c:
	return 0
}
func Fn63604(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, f, x, h, y, j, z, o, c, d, q, l, r, A, s i
	var t, C, g, D, n i
	_ = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	*I(p.Add(a, v(u(l0))+v(k[63]))) = e
	w = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	x = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	h = f
d:
	if u(h) <= u(e) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto e
	}
	j = l0 + 64
f:
	z = i(*B(p.Add(a, v(u(l0))+v(k[64]))))
	o = e
	c = j + e*4592
g:
	if z&base.B2i32(j != 0) == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	q = 64
	if u(d) < u(q) {
		goto i
	}
	l = q
j:
	*I(p.Add(a, v(u(l0))+v(k[65]))) = l
	r = l0 + 1003360
	if d == 0 {
		s = l
		goto k
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, r, c, d)
l:
	A = *I(p.Add(a, v(u(l0))+v(k[65])))
	s = A
k:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(t)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+1100)), 0, 4)))
	if g == t {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+1003432, c+72, g)
b:
	*I(p.Add(a, v(u(l0))+v(k[66]))) = C
	*I(p.Add(a, v(u(l0))+v(k[67]))) = g
	D = *I(p.Add(a, v(u(l0))+v(k[63])))
	*I(p.Add(a, v(u(l0))+v(k[68]))) = D + 1
	return 0
a:
	return 137
c:
	h = w
	goto d
e:
	j = y
	goto f
h:
	n = o + 1
	*I(p.Add(a, v(u(l0))+v(k[63]))) = n
	if u(n) < u(h) {
		o = n
		c = c + 4592
		goto g
	}
	goto a
i:
	l = d
	goto j
}
func Fn63710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, F, f, G, n, H, K, o, q, L, r, N, d, O, s i
	var P, Q, R, g, S, t, T, V, W, X, w, x, Y, Z, c, aa i
	var y, z, ab, h, A, ac, ad, ae i
	var C, af, D, E j
	_, _, _, _, _, _, _ = K, N, Q, V, aa, ad, ae
	l = l1 + 1516
	e = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = e
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+20, l, e)
a:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 7988, 4)))
	f = F + 1224
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if G&15 != 0 {
		goto b
	}
	n = 0
	H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if H == n {
		goto c
	}
b:
	K = Fn9547(m, f, 0)
	a = m.M
c:
	o = *I(p.Add(a, v(u(l1))+v(k[69])))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1492, 4)))
	if q != 0 {
		goto d
	}
	r = 9359917
e:
	N = Fn9550(m, o+1224)
	a = m.M
	d = l1 + 1140
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if O&15 != 0 {
		goto f
	}
	s = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if P == s {
		goto g
	}
f:
	Q = Fn9547(m, d, 0)
	a = m.M
g:
	R = *I(p.Add(a, v(u(l1))+v(k[69])))
	g = R + 1140
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if S&15 != 0 {
		goto h
	}
	t = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if T == t {
		goto i
	}
h:
	V = Fn9547(m, g, 0)
	a = m.M
i:
	W = *I(p.Add(a, v(u(l1))+v(k[69])))
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, W, i(1500), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = 0
	w = 1
	if X != 0 {
		goto j
	}
	x = 2
k:
	*I(p.Add(a, v(u(l0))+216)) = x
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 14769988, 4)))
	if r != Y {
		goto l
	}
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	C = 1000000000
	aa = Fn9115(m, 0, C, c+8)
	a = m.M
	af = *J(p.Add(a, v(u(c))+8))
	D = base.I64_div_u_s(af, C)
	m.G0 = c + 16
	y = *I(p.Add(a, v(u(l1))+v(k[69])))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 14192, 8)))
	if D < E {
		goto m
	}
	z = 0
n:
	*I(p.Add(a, v(u(l0))+220)) = z
	h = y
	A = w
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 1))) = b(A)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 7088, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = ac
	ad = Fn9550(m, h+1140)
	a = m.M
	ae = Fn9550(m, d)
	a = m.M
	return
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4320, 4)))
	r = L
	goto e
j:
	x = w
	goto k
l:
	ab = *I(p.Add(a, v(u(l1))+v(k[69])))
	h = ab
	A = 0
	goto o
m:
	z = base.I32_wrap_i64(E - D)
	goto n
}
func Fn63861(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, f, x, h, y, j, z, o, c, d, q, l, r, A, C i
	var s, t, D, g, E, n i
	_ = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297228, 4)))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = e
	w = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	x = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	h = f
d:
	if u(h) <= u(e) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto e
	}
	j = l0 + 64
f:
	z = i(*B(p.Add(a, v(u(l0))+v(k[71]))))
	o = e
	c = j + e*1056
g:
	if z&base.B2i32(j != 0) == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	q = 64
	if u(d) < u(q) {
		goto i
	}
	l = q
j:
	*I(p.Add(a, v(u(l0))+v(k[72]))) = l
	r = l0 + 296120
	if d == 0 {
		s = l
		goto k
	}
	if d == 0 {
		goto l
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	base.MemoryCopy(m, r, A, d)
l:
	C = *I(p.Add(a, v(u(l0))+v(k[72])))
	s = C
k:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(t)
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+1048)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+1036)), 0, 4)))
	if g == t {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+296192, c+8, g)
b:
	*I(p.Add(a, v(u(l0))+v(k[73]))) = D
	*I(p.Add(a, v(u(l0))+v(k[74]))) = g
	E = *I(p.Add(a, v(u(l0))+v(k[70])))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = E + 1
	return 0
a:
	return 137
c:
	h = w
	goto d
e:
	j = y
	goto f
h:
	n = o + 1
	*I(p.Add(a, v(u(l0))+v(k[70]))) = n
	if u(n) < u(h) {
		o = n
		c = c + 1056
		goto g
	}
	goto a
i:
	l = d
	goto j
}
func Fn63875(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, f, x, h, y, j, z, o, c, d, q, l, r, A, s i
	var t, C, g, D, n i
	_ = x
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	*I(p.Add(a, v(u(l0))+v(k[63]))) = e
	w = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	x = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	h = f
d:
	if u(h) <= u(e) {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto e
	}
	j = l0 + 64
f:
	z = i(*B(p.Add(a, v(u(l0))+v(k[64]))))
	o = e
	c = j + e*4592
g:
	if z&base.B2i32(j != 0) == 0 {
		goto h
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	q = 64
	if u(d) < u(q) {
		goto i
	}
	l = q
j:
	*I(p.Add(a, v(u(l0))+v(k[65]))) = l
	r = l0 + 1003360
	if d == 0 {
		s = l
		goto k
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, r, c, d)
l:
	A = *I(p.Add(a, v(u(l0))+v(k[65])))
	s = A
k:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(t)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+1100)), 0, 4)))
	if g == t {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+1003432, c+72, g)
b:
	*I(p.Add(a, v(u(l0))+v(k[66]))) = C
	*I(p.Add(a, v(u(l0))+v(k[67]))) = g
	D = *I(p.Add(a, v(u(l0))+v(k[63])))
	*I(p.Add(a, v(u(l0))+v(k[68]))) = D + 1
	return 0
a:
	return 137
c:
	h = w
	goto d
e:
	j = y
	goto f
h:
	n = o + 1
	*I(p.Add(a, v(u(l0))+v(k[63]))) = n
	if u(n) < u(h) {
		o = n
		c = c + 4592
		goto g
	}
	goto a
i:
	l = d
	goto j
}
func Fn64468(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var h, H, c, J, K, w, L, N, O, P, Q, R, S, x, d, T i
	var l, U, y, V, g, n, o, z, A, W, X, Y, Z, e, C, aa i
	var D, ab, ac, f, E i
	var q, r, s, F, t, G j
	_ = X
	h = 0
	H = m.G0
	c = H - 4240
	m.G0 = c
	q = Fn52220(m, l0, 0, 2, 24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l1 == q {
		f = h
		goto b
	}
	if v(q) <= v(l1) {
		goto f
	}
	r = 0
	if r <= l1|r {
		goto g
	}
	w = 28
h:
	if w == 0 {
		f = h
		goto b
	}
	L = m.G1
	N = m.G4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+496)), 0, 4))) = O
c:
	x = 1
	if l3&16 == 0 {
		f = x
		goto b
	}
	E = c + i(k[76])
	d = c + 4112
	T = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(T+496)), 0, 4)))
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(U)
	y = l + -120
	if 89 < u(y) {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y<<2)), 11141184, 4)))
	g = d
	n = V
	o = 127
j:
	if o == 0 {
		goto k
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		g = g + A
		n = n + A
		o = o + -1
		goto j
	}
d:
	Y = i(*B(p.Add(a, u(E))))
	if Y == 0 {
		goto l
	}
	Z = Fn9471(m, d, 276951)
	a = m.M
	if Z != 0 {
		goto e
	}
l:
	e = 0
m:
	C = d + e
	if 127 == e {
		goto n
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[38]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aa)
	D = e + 1
	if D != 14 {
		e = D
		goto m
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = d
	*I(p.Add(a, u(c))) = l
	Fn52178(m, 14, 0, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = x
b:
	m.G0 = c + 4240
	return f
a:
	return 0
f:
	base.MemoryFill(m, c+16, l2, i(4096))
	s = l1 - q
	if v(s) < 4097 {
		G = s
		goto o
	}
	F = s
p:
	P = Fn52246(m, l0, c+16, 4096, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	t = F + -4096
	if 4097 <= v(t) {
		F = t
		goto p
	}
	G = t
o:
	R = Fn52246(m, l0, c+16, base.I32_wrap_i64(G), 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		f = h
		goto b
	}
	goto c
g:
	K = Fn9117(m, l0, r, l1)
	a = m.M
	w = K
	goto h
i:
	X = Fn9475(m, l, d, 128)
	a = m.M
	goto d
k:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(W)
	goto d
n:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ab)
	goto e
}
func Fn64805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, r, e, s, t, w, x, y, z, A, C, f, D, E, F i
	var G, H, d, g, h, l, b, K, c i
	var n, L, N j
	_, _ = z, H
	o = m.G0
	q = Fn64799(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = 1227
		goto b
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = n
	if l1 == 1 {
		goto d
	}
	e = 0
e:
	s = Fn14663(m, l0, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = base.AtomicLoad32_8u(m, i(0), i(23988076))
	if w&1 != 0 {
		goto c
	}
	x = Fn8947(m, 23988076)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = Fn9255(m, 28206, 0, 1024)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn8949(m, 23988076)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	f = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 23988064, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 23988068, 4))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 480, 4)))
	m.T0[E].(func(*base.Module, i))(m, 23988064)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	H = 0
	d = *I(p.Add(a, k[77]))
	g = *I(p.Add(a, k[78]))
	if d == g {
		c = f
		goto b
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 1))))
	if h != 1 {
		c = f
		goto b
	}
	l = d + -16
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(l3))) = L
	b = l
f:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 1))))
	if K == 0 {
		goto g
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l2))) = N
	if b != g {
		b = b + -16
		goto f
	}
g:
	c = h
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 12
	goto e
h:
	return 0
}
func Fn64945(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, e, c, h, k, A, B, l, b, n, o, q, r, s, t, f i
	var C, w, x, D, E, F, y, z, G, H, J, K, L, N, O, P i
	var Q, d i
	var R j
	_ = L
	g = m.G0
	e = 1
	if l0 == 0 {
		d = e
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
		d = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 884, 4))) = 15058448
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 896, 4)))
	if h != 0 {
		l = h
		goto d
	}
	k = Fn28607(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 896, 4))) = k
	l = k
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if n != 0 {
		q = n
		goto e
	}
	o = 61030
	*I(p.Add(a, v(u(b))+32)) = o
	q = o
e:
	r = *I(p.Add(a, v(u(b))+28))
	if r != 0 {
		t = r
		goto f
	}
	s = 281690
	*I(p.Add(a, v(u(b))+28)) = s
	t = s
f:
	f = *I(p.Add(a, v(u(b))+24))
	if f != 0 {
		goto g
	}
	x = 0
h:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	y = *I(p.Add(a, v(u(b))+40))
	if y != 0 {
		goto i
	}
	z = -1
j:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	H = Fn28617(m, D, q, t, E, F, z, x, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	d = base.B2i32(H == 0)
b:
	return d
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	if K == 0 {
		goto l
	}
	m.ExcPending = 1
	goto a
g:
	C = Fn9471(m, f, 314158)
	a = m.M
	if C != 0 {
		goto m
	}
	w = 0
n:
	x = w
	goto h
m:
	w = f
	goto n
i:
	z = y
	goto j
l:
	m.G0 = g
	L = Fn9042(m, i(R))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn52473(m, 97410)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = e
	goto b
k:
	return 0
}
func Fn65734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, l, n, g, h, j, o, c, e, k, f, d, t, q, w i
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < r {
		goto c
	}
	s = *I(p.Add(a, u(l0)))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+4)) = l
d:
	g = 0
e:
	h = g + 1
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 1))))
	if base.B2i32(j == 32)|base.B2i32(u(j+-9) < 5) != 0 {
		g = h
		goto e
	}
	o = l1 + h
	c = 0
	e = j
f:
	if e&255 == 95 {
		k = 1
		goto a
	}
	if u((e&-33+-65)&255) < 26 {
		k = 1
		goto a
	}
	k = base.B2i32(c != 0) & base.B2i32(u(base.I32_extend8_s(e)+-48) < 10)
a:
	if k == 0 {
		goto g
	}
	if u(c) < 32 {
		goto h
	}
g:
	f = h + c
i:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-1+f)), 0, 1))))
	if base.B2i32(d == 32)|base.B2i32(u(d+-9) < 5) != 0 {
		f = f + 1
		goto i
	}
	if d == 0 {
		goto b
	}
	if d == 58 {
		goto b
	}
	if d != 44 {
		q = 0
		goto j
	}
b:
	Fn65731(m, l0, o+-1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto k
	}
	q = f + -1
j:
	return q
c:
	n = 0
	*B(p.Add(a, v(u(l0))+11)) = b(n)
	*B(p.Add(a, u(l0))) = b(n)
	goto d
h:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+c)), 0, 1))))
	c = c + 1
	e = w
	goto f
k:
	return 0
}
func Fn65784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var Z, b, s, aa, ab, t, ac, g, w, x, y, z, h, k, A, C i
	var D, ad, ae, E, F, G, af, e, c, J, l, n, K, o, L, N i
	var O, P, Q, q, R, S, r, d, f, T, ag, U, ah, V, W, X i
	var Y i
	_, _ = aa, ab
	Z = m.G0
	b = Z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	s = b + 12
	if 1499 < u(l2) {
		goto e
	}
	aa = Fn65808(m, l8, s, l1, l2)
	a = m.M
a:
	t = 0
	switch l0 {
	case 0:
		goto f
	case 1:
		d = t
		goto b
	default:
	}
	if l0&-2 != 2 {
		d = t
		goto b
	}
	G = *I(p.Add(a, v(u(b))+12))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	if u(af) < u(G) {
		S = -1
		goto c
	}
	e = 1
	c = i(*H(p.Add(a, u(l4))))
	if c != 0 {
		goto g
	}
	J = e
h:
	l = J<<2 + l4 + 8
	n = l8
	K = G + e
	o = 0
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if L == 0 {
		q = o
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	O = i(u(N)>>16) + 1
	P = 8
	Q = O<<(uint(P)%32) - i(u(O<<24-i(j(N)+j(e<<(uint(c)%32)))<<(uint(P)%32))>>(uint(c)%32))
	if u(Q) < u(c<<8+256) {
		goto j
	}
	r = -1
k:
	if 4294967176 < u(r) {
		goto l
	}
	d = r
b:
	if l2 == 0 {
		X = d
		goto m
	}
	f = l1
	T = d
n:
	if l5 == 0 {
		U = f
		goto o
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	U = l5 + ag
o:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	V = T + ah
	W = f + 1
	if u(W) < u(l1+l2) {
		f = W
		T = V
		goto n
	}
	X = V
m:
	Y = i(u(X) >> 3)
p:
	m.G0 = b + 16
	return Y
e:
	if l8&3 != 0 {
		goto a
	}
	if !(4096 <= u(l9)) {
		goto a
	}
	ab = Fn65810(m, l8, s, l1, l2, 0, l8)
	a = m.M
	goto a
l:
	Y = l2 * 10
	goto p
f:
	ac = *I(p.Add(a, v(u(b))+12))
	g = 1
	w = ac + g
	if u(g) < u(w) {
		goto q
	}
	x = g
r:
	y = x
	z = 0
	h = l6
	k = l8
s:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	if A == 65535 {
		goto t
	}
	C = A
u:
	D = 2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(C)<<(uint(8-l7)%32)<<(uint(D)%32))), 14726176, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	E = ad*ae + z
	F = y + -1
	if F != 0 {
		y = F
		z = E
		h = h + D
		k = k + 4
		goto s
	}
	d = i(u(E) >> 8)
	goto b
q:
	x = w
	goto r
t:
	C = 1
	goto u
c:
	r = S
	goto k
g:
	J = e << (uint(c+-1) % 32)
	goto h
v:
	S = i(u(q) >> 8)
	goto c
d:
	R = K + -1
	if R != 0 {
		l = l + 8
		n = n + 4
		K = R
		o = q
		goto i
	}
	goto v
j:
	q = Q*L + o
	goto d
}
func Fn65824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var X, b, r, Y, Z, s, t, w, x, g, h, y, z, A, aa, ab i
	var C, D, E, ac, e, c, F, k, l, G, n, J, K, L, N, O i
	var o, P, Q, q, d, f, R, ad, S, ae, T, U, V, W i
	_, _ = Y, Z
	X = m.G0
	b = X - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l2
	r = b + 12
	if 1499 < u(l3) {
		goto f
	}
	Y = Fn65808(m, l9, r, l1, l3)
	a = m.M
a:
	s = 0
	switch l0 {
	case 0:
		goto g
	case 1:
		d = s
		goto b
	default:
	}
	if l0&-2 != 2 {
		d = s
		goto b
	}
	E = *I(p.Add(a, v(u(b))+12))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 2, 2))))
	if u(ac) < u(E) {
		Q = -1
		goto c
	}
	e = 1
	c = i(*H(p.Add(a, u(l4))))
	if c != 0 {
		goto h
	}
	F = e
i:
	k = F<<2 + l4 + 8
	l = l9
	G = E + e
	n = 0
j:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if J == 0 {
		o = n
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = i(u(K)>>16) + 1
	N = 8
	O = L<<(uint(N)%32) - i(u(L<<24-i(j(K)+j(e<<(uint(c)%32)))<<(uint(N)%32))>>(uint(c)%32))
	if u(O) < u(c<<8+256) {
		goto k
	}
	q = -1
l:
	if 4294967176 < u(q) {
		goto e
	}
	d = q
b:
	if l3 == 0 {
		V = d
		goto m
	}
	f = l1
	R = d
n:
	if l5 == 0 {
		S = f
		goto o
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	S = l5 + ad
o:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	T = R + ae
	U = f + 1
	if u(U) < u(l1+l3) {
		f = U
		R = T
		goto n
	}
	V = T
m:
	W = i(u(V) >> 3)
p:
	m.G0 = b + 16
	return W
f:
	if l9&3 != 0 {
		goto a
	}
	if !(4096 <= u(l10)) {
		goto a
	}
	Z = Fn65810(m, l9, r, l1, l3, 0, l9)
	a = m.M
	goto a
e:
	W = l3 * 10
	goto p
g:
	t = *I(p.Add(a, v(u(b))+12))
	if u(l8) < u(t) {
		goto e
	}
	w = t + 1
	x = 0
	g = l6
	h = l9
q:
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if y == 65535 {
		goto r
	}
	z = y
s:
	A = 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(base.I32_extend16_s(z)<<(uint(8-l7)%32)<<(uint(A)%32))), 14726176, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = aa*ab + x
	D = w + -1
	if D != 0 {
		w = D
		x = C
		g = g + A
		h = h + 4
		goto q
	}
	d = i(u(C) >> 8)
	goto b
r:
	z = 1
	goto s
c:
	q = Q
	goto l
h:
	F = e << (uint(c+-1) % 32)
	goto i
t:
	Q = i(u(o) >> 8)
	goto c
d:
	P = G + -1
	if P != 0 {
		k = k + 8
		l = l + 4
		G = P
		n = o
		goto j
	}
	goto t
k:
	o = O*J + n
	goto d
}
func Fn66046(m *base.Module, l0 int32) {
	a := m.M
	var c, t, d, w, x, h, j, y, e, z, A, k, l, C, f, D i
	var E, n, o, F, g, G, H, q, r, s, J, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c&15 == 0 {
		goto a
	}
	if c&1 == 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = t & -4
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(d)))
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(h)
	*I(p.Add(a, v(u(d))+4)) = h
b:
	if c&2 == 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	e = y & -4
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < z {
		goto f
	}
	A = *I(p.Add(a, u(e)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(k)
	*I(p.Add(a, v(u(e))+4)) = k
c:
	if c&4 == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = C & -4
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < D {
		goto g
	}
	E = *I(p.Add(a, u(f)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(n)
	*I(p.Add(a, v(u(f))+4)) = n
d:
	if c&8 == 0 {
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = F & -4
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < G {
		goto h
	}
	H = *I(p.Add(a, u(g)))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(q)
	*I(p.Add(a, v(u(g))+4)) = q
a:
	s = 0
	*I(p.Add(a, v(u(l0))+8)) = s
	J = i(*B(p.Add(a, v(u(l0))+4)))
	if J&1 == s {
		goto i
	}
	Fn66280(m, l0+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
i:
	return
e:
	j = 0
	*B(p.Add(a, v(u(d))+11)) = b(j)
	*B(p.Add(a, u(d))) = b(j)
	goto b
f:
	l = 0
	*B(p.Add(a, v(u(e))+11)) = b(l)
	*B(p.Add(a, u(e))) = b(l)
	goto c
g:
	o = 0
	*B(p.Add(a, v(u(f))+11)) = b(o)
	*B(p.Add(a, u(f))) = b(o)
	goto d
h:
	r = 0
	*B(p.Add(a, v(u(g))+11)) = b(r)
	*B(p.Add(a, u(g))) = b(r)
	goto a
j:
	return
}
