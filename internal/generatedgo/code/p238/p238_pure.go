package p238

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p237"
	"sync/atomic"
	p "unsafe"
)

func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, f, l, s, t, g, n, h, o, j, k, c, d, w, q, x i
	var y, e, z, A, C, D, b i
	r = m.G0
	f = r - 16
	m.G0 = f
	l = f + 12
	if l1 == 0 {
		goto e
	}
	s = Fn362(m, l1)
	a = m.M
	g = s
f:
	n = 0
	if n < g {
		goto g
	}
	h = n
h:
	o = 5
	if h < o {
		goto i
	}
	j = o
j:
	if l == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = j
k:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 9361648, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if c != 0 {
		goto l
	}
	b = base.B2i32(l2 != 262151) | base.B2i32(79 < l3)
a:
	m.G0 = f + 16
	return b
e:
	t = Fn361(m, l0)
	a = m.M
	g = t
	goto f
g:
	h = g
	goto h
i:
	j = h
	goto j
l:
	switch l2 + -9 {
	case 0:
		goto m
	case 1:
		goto n
	case 2, 3, 4, 5:
		goto d
	case 6:
		goto o
	default:
	}
	if 3 <= u(l2+-65537) {
		goto d
	}
	d = 0
	if l3 < k {
		b = d
		goto a
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 1))))
	if w&4 != 0 {
		b = d
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 28, 4)))
	if q&1 != 0 {
		b = d
		goto a
	}
	if k < 161 {
		goto p
	}
	if q&2 != 0 {
		b = d
		goto a
	}
p:
	if c < 3 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 32, 4)))
	if x == 772 {
		goto b
	}
	y = i(*H(p.Add(a, v(u(l5))+16)))
	if y&390 != 0 {
		goto b
	}
	b = d
	goto a
c:
	b = 0
	goto a
b:
	b = 1
	goto a
d:
	if l3 < k {
		goto c
	}
	goto b
n:
	if 2 < c {
		goto c
	}
	goto b
o:
	if c <= 1 {
		goto b
	}
	goto c
m:
	e = 0
	if l0 == e {
		b = e
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if z != 0 {
		b = e
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 116, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 1))))
	if D&8 != 0 {
		goto q
	}
	if 770 < l4 {
		goto b
	}
	if c <= 0 {
		goto b
	}
	b = e
	goto a
q:
	if base.B2i32(l4 != 256)&base.B2i32(l4 < 65278) != 0 {
		goto b
	}
	if c <= 0 {
		goto b
	}
	b = e
	goto a
}
func Fn462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, H, K, L, N, O, b, P, c, d, f, h, t, Q, R, S i
	var T, V, w, k, W, X, x, Y, Z, y, aa, ab, z, ac, ad, ae i
	var af, ag, ah, ai, aj, l, g, n, o, A, e, C, ak, D, al, am i
	var E i
	var q, an, F, G, r, ao, ap, aq j
	_, _ = ah, am
	s = 1
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(788), 4))), base.Ui32(s)))
	if H < s {
		E = 0
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
	L = Fn9564(m, K)
	a = m.M
	if L == 0 {
		goto k
	}
	Fn456(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return 0
e:
	return E
k:
	O = *I(p.Add(a, v(u(l0))+24))
	b = Fn3455(m, O, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if b == l1 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 784, 4)))
	if c == 0 {
		goto g
	}
	d = *I(p.Add(a, v(u(b))+780))
	if d == 0 {
		goto g
	}
	f = l0 + 32
	h = l0 + 36
	if c != h {
		goto l
	}
	if d != f {
		goto m
	}
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
c:
	*I(p.Add(a, v(u(b))+784)) = 0
	*J(p.Add(a, v(u(b))+776)) = 0
g:
	Fn456(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
h:
	W = i(*B(p.Add(a, v(u(l0))+41)))
	if W&4 == 0 {
		goto n
	}
	q = Fn4041(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 688, 8))) = q
	an = *J(p.Add(a, v(u(l1))+680))
	F = q + an
	if v(F) < v(q) {
		goto o
	}
	G = F
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 8))) = G
n:
	if k != 0 {
		goto q
	}
	x = 0
	Y = Fn311(m, l0, 43, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto d
	}
r:
	y = 0
	aa = Fn311(m, l0, 20, y, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	ac = Fn311(m, l0, 43, z, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aa < ac {
		goto d
	}
	ae = *I(p.Add(a, v(u(l0))+36))
	af = Fn464(m, l0, ae, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto d
	}
	ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(100), 4))), base.Ui32(i(1))))
	goto r
a:
	return 0
f:
	if b != 0 {
		k = b
		goto h
	}
	S = *I(p.Add(a, v(u(l0))+24))
	T = Fn3458(m, S, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if T != 0 {
		goto s
	}
	w = l1
t:
	k = w
	goto h
l:
	if d != f {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	goto c
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 784, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = d
	goto c
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4))) = d
	Q = *I(p.Add(a, v(u(b))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 784, 4))) = c
	goto c
s:
	w = 0
	goto t
o:
	G = -1
	goto p
i:
	al = *I(p.Add(a, v(u(l0))+492))
	am = Fn9562(m, al)
	a = m.M
	E = D
	goto e
q:
	Fn456(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	goto i
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 784, 4)))
	if ai == 0 {
		goto j
	}
	aj = *I(p.Add(a, v(u(l1))+780))
	if aj == 0 {
		goto j
	}
	Fn463(m, l0, l1)
	a = m.M
j:
	l = l0 + 32
	g = *I(p.Add(a, v(u(l0))+32))
	if g != 0 {
		goto v
	}
	*I(p.Add(a, v(u(l0))+36)) = l1
	*I(p.Add(a, v(u(l0))+32)) = l1
	*I(p.Add(a, v(u(l1))+780)) = l
	*I(p.Add(a, v(u(l1))+784)) = l0 + 36
b:
	*I(p.Add(a, v(u(l1))+776)) = l0
	D = 1
	goto i
v:
	r = *J(p.Add(a, v(u(l1))+696))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 696, 8)))
	if !(v(r) < v(ao)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 780, 4))) = l1
		*I(p.Add(a, v(u(l1))+784)) = g
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = l1
		*I(p.Add(a, v(u(l1))+780)) = l
		goto b
	}
	n = l0 + 36
	o = *I(p.Add(a, v(u(l0))+36))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 696, 8)))
	if !(v(ap) <= v(r)) {
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 784, 4))) = l1
		*I(p.Add(a, v(u(l1))+780)) = o
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l1
		*I(p.Add(a, v(u(l1))+784)) = n
		goto b
	}
	A = g
w:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 784, 4)))
	if e == n {
		goto b
	}
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 696, 8)))
	if v(r) < v(aq) {
		A = e
		goto w
	}
	*I(p.Add(a, v(u(l1))+784)) = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 780, 4)))
	*I(p.Add(a, v(u(l1))+780)) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 784, 4))) = l1
	*I(p.Add(a, v(u(e))+780)) = l1
	goto b
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, s, t, b, w, x, y, z, e, A, c, f, B, o, C, D i
	var g, h, q, E, j, r, F, G, J, K, L, N, k, O, P, l i
	var Q, d i
	n = 2
	s = Fn532(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = n
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	w = *I(p.Add(a, v(u(l0))+64))
	if w != 0 {
		goto g
	}
	if b == 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
	if x == 0 {
		goto d
	}
	y = *I(p.Add(a, u(b)))
	if y == 772 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 4)))
	g = z
h:
	if g != 0 {
		j = g
		goto e
	}
b:
	h = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2160, 4)))
	if q == h {
		j = h
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if E == 0 {
		d = n
		goto c
	}
	j = h
e:
	r = 316
	F = Fn3788(m, l1, 35, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		k = r
		goto f
	}
	J = *I(p.Add(a, v(u(l0))+1880))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 732, 4)))
	L = Fn3793(m, l1, K, j, 2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		d = 1
		goto c
	}
	k = r
f:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 522350, k, 94009)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 80, 786691, l, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = l
c:
	return d
a:
	return 0
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2160, 4)))
	if e == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if A == 0 {
		goto b
	}
	c = i(*H(p.Add(a, u(e))))
	f = Fn3730(m, c, 522350, 299)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+1880))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 732, 4))) = f
	if f != 0 {
		goto i
	}
	k = 301
	goto f
g:
	if b == 0 {
		goto b
	}
	goto d
i:
	if c == 0 {
		goto j
	}
	C = *I(p.Add(a, v(u(l0))+2160))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	base.MemoryCopy(m, f, D, c)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 736, 4))) = c
	g = c
	goto h
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, j, k, l, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch b + -13 {
	case 0:
		goto c
	case 1:
		goto d
	case 2, 6:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 7:
		goto i
	default:
	}
	switch b + -47 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	case 5:
		goto l
	}
e:
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn2573(m, 522379, 956, 425719)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	c = 0
	Fn863(m, l0, 80, 236, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return 0
a:
	return 1
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 338
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 20
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 337
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 15
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 336
	goto a
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 335
	goto a
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 334
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 333
	goto a
c:
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 332
	return e
h:
	j = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 257
	if l&8 != 0 {
		goto m
	}
	d = 331
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	goto a
b:
	return 0
m:
	d = 330
	goto n
}
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, f, h, g, e, r, s, t, w, x, y, z, A, B i
	var j, C, k, D, l, E, n, F, o, G, q, H i
	if 1 <= l3 {
		b = l0
		c = l1
		d = l2
		f = 0
		h = l3
		for {
			if 3 < u(h) {
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				x = w - f
				y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = x - y
				if u(w) < u(f) {
					z = -1
				} else {
					z = 0
				}
				A = 4
				B = *I(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 4)))
				j = z - base.B2i32(u(x) < u(y)) + B
				C = *I(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = j - C
				k = 8
				D = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
				l = D - base.B2i32(u(j) < u(C)) - base.B2i32(u(B) < u(j))
				E = *I(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = l - E
				n = 12
				F = *I(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 4)))
				o = F - base.B2i32(u(l) < u(E)) - base.B2i32(u(D) < u(l))
				G = *I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(b+n)), 0, 4))) = o - G
				q = 16
				b = b + q
				c = c + q
				d = d + q
				f = base.B2i32(u(F) < u(o)) + base.B2i32(u(o) < u(G))
				h = h + -4
				continue
			}
			break
			break
		}
		g = f
		e = 0
		for {
			if l3&3<<2 == e {
				H = g
				break
			}
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4)))
			s = r - g
			t = *I(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = s - t
			g = base.B2i32(u(s) < u(t)) + base.B2i32(u(r) < u(g))
			e = e + 4
			continue
			break
		}
	} else {
		H = 0
	}
	return H
}
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, e, l, c, n, o, b, q, r, s, t, w, x, y, f, z i
	var A, g, d i
	var C, D j
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17636712, 4)))
	if h != 0 {
		goto d
	}
	e = Fn4783(m, 455)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, k[0])) = e
	if e == 0 {
		goto b
	}
d:
	c = Fn1566(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if o&1 == 0 {
		goto c
	}
	d = c
e:
	if l1 < 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
f:
	if l2 < 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l2
g:
	if l3 == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l3
h:
	if l4 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l4 | 1
i:
	return 1
j:
	if c == 0 {
		goto k
	}
	C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = C
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = D
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	g = A | 1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = g
	d = b
	goto e
b:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 530394, 195, 487695)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 13, 524301, f, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
c:
	b = Fn3731(m, 20, 530394, 166)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = *I(p.Add(a, k[0]))
	s = Fn4792(m, r, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto j
	}
	Fn3734(m, b, 530394, 169)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = -1
	*I(p.Add(a, u(b))) = l0
	g = 1
	goto l
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, f, al, L, t, g, am, h, N, O, l, P, Q, an, R, ao i
	var S, n, w, ap, aq, ar, T, as, at, V, au, av, W, x, e, aw i
	var X, Y, Z, o, c, y, z, aa, ax, A, ay, az, aA, ab, ac, aB i
	var aC, aD, d, ad, q, r, s, ae, C, D, aE, E, aF, aG, F, af i
	var aH, aI, G, aJ, ag, J, aK, aL, ah, aM, ai, aj, aN, b i
	var K, aO, aP j
	_, _ = al, ax
	ak = m.G0
	f = ak - 16
	m.G0 = f
	al = 9391864
	if l0 == 0 {
		goto k
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if t != 0 {
		goto l
	}
	g = 1
m:
	am = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if t != am {
		n = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, k[1]))
	if N < h {
		n = g
		goto b
	}
	if t != 0 {
		goto n
	}
	O = -1
o:
	if h < N {
		goto f
	}
	l = h<<2 + -4
	P = h + 1
p:
	Q = P + -1
	if 1 <= Q {
		goto q
	}
	w = 0
g:
	if 1 <= w {
		goto r
	}
	b = 0
a:
	m.G0 = f + 16
	return b
r:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 <= ap {
		goto s
	}
	T = 0
t:
	if T == 0 {
		goto u
	}
	as = Fn1402(m, l0, 3)
	a = m.M
	if as != 0 {
		goto v
	}
	V = 0
w:
	if V == 0 {
		goto x
	}
	b = 1
	goto a
k:
	if l0 != 0 {
		goto y
	}
	L = 1
z:
	w = L
	goto g
y:
	L = -1
	goto z
l:
	g = -1
	goto m
b:
	w = n
	goto g
n:
	O = 1
	goto o
f:
	n = O
	goto b
q:
	an = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(an+l)), 0, 4)))
	ao = *I(p.Add(a, k[2]))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(ao+l)), 0, 4)))
	if u(S) < u(R) {
		n = g
		goto b
	}
	if u(S) <= u(R) {
		l = l + -4
		P = Q
		goto p
	}
	goto f
x:
	if l3 == 0 {
		goto h
	}
	x = *I(p.Add(a, v(u(l0))+4))
	e = x + -1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if aw&4 == 0 {
		goto A
	}
	X = *I(p.Add(a, v(u(l0))+8))
	Y = 0
	if Y < X {
		goto B
	}
	Z = Y
C:
	o = 0
	c = o
	y = o
	z = o
	aa = o
D:
	if Z == c {
		goto E
	}
	ax = base.B2i32(e == c)
	if e == c {
		goto F
	}
	A = aa
G:
	ay = *I(p.Add(a, u(l0)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+y)), 0, 4)))
	aA = Fn1357(m, az)
	a = m.M
	if e == c {
		goto H
	}
	ab = 0
I:
	c = c + 1
	y = y + 4
	z = (A^-1)&32 + z + ab
	aa = A
	goto D
u:
	au = Fn1402(m, l0, 2)
	a = m.M
	if au != 0 {
		goto J
	}
	W = 0
K:
	b = W
	goto a
s:
	aq = *I(p.Add(a, u(l0)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	T = ar & 1
	goto t
v:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = base.B2i32(at == 0)
	goto w
J:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = base.B2i32(av == 0)
	goto K
h:
	if l2 != 0 {
		ag = l2
		J = 0
		goto i
	}
	G = Fn1417(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	if G != 0 {
		ag = G
		J = G
		goto i
	}
	ah = 0
L:
	ai = -1
	aj = ah
M:
	Fn1420(m, aj)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	b = ai
	goto a
d:
	if 513 <= d {
		goto N
	}
	q = 64
e:
	r = 2
O:
	if q<<1 == r {
		goto P
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+i(k[3]))), 0, 2))))
	if s != 0 {
		goto Q
	}
	E = -1
R:
	switch E + 1 {
	case 0:
		b = E
		goto a
	case 1:
		goto S
	default:
	}
	r = r + 2
	goto O
A:
	if x != 0 {
		goto T
	}
	d = 0
	goto d
B:
	Z = X
	goto C
E:
	if x != 0 {
		goto U
	}
	ac = 0
V:
	d = ac
	goto d
F:
	A = -1
	goto G
H:
	ab = aA
	goto I
U:
	ac = z
	goto V
T:
	aB = *I(p.Add(a, u(l0)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+e<<2)), 0, 4)))
	aD = Fn1357(m, aC)
	a = m.M
	d = aD + e<<5
	goto d
N:
	if !(1025 <= u(d)) {
		q = 128
		goto e
	}
	if !(2049 <= u(d)) {
		q = 384
		goto e
	}
	if u(d) < 4097 {
		goto W
	}
	ad = 2048
X:
	q = ad
	goto e
W:
	ad = 1024
	goto X
P:
	af = -1
	aH = Fn1683(m, l4, 1, af)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH == 0 {
		b = af
		goto a
	}
	goto h
S:
	aF = Fn1402(m, l0, s)
	a = m.M
	if aF != 0 {
		goto Y
	}
	F = 0
j:
	b = F
	goto a
Q:
	ae = *I(p.Add(a, v(u(l0))+4))
	C = ae
	D = ae<<2 + -4
	K = 0
Z:
	if !(C < 1) {
		aE = *I(p.Add(a, u(l0)))
		aO = j(*U(p.Add(a, base.MemoryEA(m, v(u(aE+D)), 0, 4))))
		aP = base.I64_rem_u_s(K<<32|aO, base.I64_extend_i32_u(s))
		C = C + -1
		D = D + -4
		K = aP
		goto Z
	}
	E = base.I32_wrap_i64(K)
	goto R
Y:
	if s == 0 {
		F = 1
		goto j
	}
	aG = *I(p.Add(a, v(u(l0))+12))
	F = base.B2i32(aG == 0)
	goto j
c:
	return 0
aa:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ai = base.B2i32(aM == 3)
	aj = J
	goto M
i:
	aK = Fn1687(m, l0, l1, ag, l4, 0, f+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		goto aa
	}
	ah = J
	goto L
}
func Fn1692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, av, aw, n, ax, b, ay, az, c, aA, S, aB, aC, aD, T, aE i
	var aF, aG, aH, aI, x, U, aJ, aK, aL, aM, y, aN, aO, aP, aQ, aR i
	var aS, g, V, z, o, aT, q, W, X, r, Y, Z, aU, aa, aV, ab i
	var s, A, aW, h, C, j, aX, ac, ad, ae, t, d, D, E, af, aY i
	var F, aZ, a0, a1, ag, ah, a2, a3, a4, G, a5, ai, k, H, l, a6 i
	var aj, ak, al, w, e, J, K, am, a7, L, a8, a9, ba, an, ao, bb i
	var bc, bd, N, be, f, ap, bf, aq, bg, O, ar, as, at, P, Q, bh i
	var bi, au, bj i
	_, _ = aY, a7
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = R
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if av == R {
		goto m
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if aw != 0 {
		goto n
	}
m:
	*I(p.Add(a, u(l1))) = 9
	return 1
n:
	n = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	b = Fn1416(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if b == 0 {
		f = n
		goto a
	}
	Fn1421(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	c = Fn1423(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if c == 0 {
		f = n
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+8))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if 1 <= aB {
		goto o
	}
	T = 0
p:
	if T != 0 {
		goto q
	}
	aE = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aE | 1
q:
	aF = *I(p.Add(a, v(u(l0))+16))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
	if aG != 0 {
		goto f
	}
	aH = *I(p.Add(a, v(u(l0))+16))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if aI == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+16))
	U = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aJ != 1 {
		y = U
		goto g
	}
	aK = *I(p.Add(a, u(x)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	if aL != 1 {
		y = U
		goto g
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	y = base.B2i32(aM == 0)
g:
	if y == 0 {
		goto r
	}
f:
	aN = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aN | 8
r:
	aO = *I(p.Add(a, v(u(l0))+8))
	aP = Fn1369(m, c, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		f = n
		goto a
	}
	aR = Fn1486(m, c, 1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if aR == 0 {
		f = n
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+16))
	if g == 0 {
		goto s
	}
	if c != 0 {
		goto t
	}
s:
	if g != 0 {
		goto u
	}
	V = base.B2i32(c != 0)
v:
	A = V
h:
	if A < 0 {
		goto w
	}
	aW = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = aW | 8
w:
	h = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = C + -1
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aX&4 == 0 {
		goto x
	}
	ac = *I(p.Add(a, v(u(h))+8))
	ad = 0
	if ad < ac {
		goto y
	}
	ae = ad
z:
	t = 0
	d = t
	D = t
	E = t
	af = t
A:
	if ae == d {
		goto B
	}
	aY = base.B2i32(j == d)
	if j == d {
		goto C
	}
	F = af
D:
	aZ = *I(p.Add(a, u(h)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+D)), 0, 4)))
	a1 = Fn1357(m, a0)
	a = m.M
	if j == d {
		goto E
	}
	ag = 0
F:
	d = d + 1
	D = D + 4
	E = (F^-1)&32 + E + ag
	af = F
	goto A
a:
	if b == 0 {
		goto i
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if ap == 0 {
		goto G
	}
	*I(p.Add(a, v(u(b))+36)) = ap + -1
H:
	Fn1420(m, b)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		return f
	}
b:
	return 0
o:
	aC = *I(p.Add(a, u(S)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	T = aD & 1
	goto p
t:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if z != 0 {
		goto I
	}
	o = 1
J:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if z != aT {
		s = o
		goto c
	}
	q = *I(p.Add(a, v(u(g))+4))
	W = *I(p.Add(a, v(u(c))+4))
	if W < q {
		s = o
		goto c
	}
	if z != 0 {
		goto K
	}
	X = -1
L:
	if q < W {
		goto j
	}
	r = q<<2 + -4
	Y = q + 1
M:
	Z = Y + -1
	if 1 <= Z {
		goto N
	}
	A = 0
	goto h
u:
	V = -1
	goto v
I:
	o = -1
	goto J
c:
	A = s
	goto h
K:
	X = 1
	goto L
j:
	s = X
	goto c
N:
	aU = *I(p.Add(a, u(g)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aU+r)), 0, 4)))
	aV = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aV+r)), 0, 4)))
	if u(ab) < u(aa) {
		s = o
		goto c
	}
	if u(ab) <= u(aa) {
		r = r + -4
		Y = Z
		goto M
	}
	goto j
k:
	ai = 1
	k = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = H + -1
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if a6&4 == 0 {
		goto O
	}
	aj = *I(p.Add(a, v(u(k))+8))
	ak = 0
	if ak < aj {
		goto P
	}
	al = ak
Q:
	w = 0
	e = w
	J = w
	K = w
	am = w
R:
	if al == e {
		goto S
	}
	a7 = base.B2i32(l == e)
	if l == e {
		goto T
	}
	L = am
U:
	a8 = *I(p.Add(a, u(k)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8+J)), 0, 4)))
	ba = Fn1357(m, a9)
	a = m.M
	if l == e {
		goto V
	}
	an = 0
W:
	e = e + 1
	J = J + 4
	K = (L^-1)&32 + K + an
	am = L
	goto R
d:
	if 511 < G {
		goto k
	}
	a5 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = a5 | 128
	goto k
x:
	if C != 0 {
		goto X
	}
	G = 0
	goto d
y:
	ae = ac
	goto z
B:
	if C != 0 {
		goto Y
	}
	ah = 0
Z:
	G = ah
	goto d
C:
	F = -1
	goto D
E:
	ag = a1
	goto F
Y:
	ah = E
	goto Z
X:
	a2 = *I(p.Add(a, u(h)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+j<<2)), 0, 4)))
	a4 = Fn1357(m, a3)
	a = m.M
	G = a4 + j<<5
	goto d
e:
	if N < 10001 {
		f = ai
		goto a
	}
	be = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = be | 256
	f = ai
	goto a
O:
	if H != 0 {
		goto aa
	}
	N = 0
	goto e
P:
	al = aj
	goto Q
S:
	if H != 0 {
		goto ab
	}
	ao = 0
ac:
	N = ao
	goto e
T:
	L = -1
	goto U
V:
	an = ba
	goto W
ab:
	ao = K
	goto ac
aa:
	bb = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb+l<<2)), 0, 4)))
	bd = Fn1357(m, bc)
	a = m.M
	N = bd + l<<5
	goto e
i:
	goto H
G:
	bf = *I(p.Add(a, v(u(b))+24))
	aq = bf + -1
	*I(p.Add(a, v(u(b))+24)) = aq
	bg = *I(p.Add(a, v(u(b))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(bg+aq<<2)), 0, 4)))
	ar = *I(p.Add(a, v(u(b))+32))
	if u(ar) <= u(O) {
		goto l
	}
	as = *I(p.Add(a, v(u(b))+12))
	at = O - ar
	*I(p.Add(a, v(u(b))+12)) = as + at
	P = at
	Q = (as + -1) & 15
ad:
	if P == 0 {
		goto l
	}
	if Q != 0 {
		goto ae
	}
	bh = *I(p.Add(a, v(u(b))+4))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 320, 4)))
	*I(p.Add(a, v(u(b))+4)) = bi
	au = 15
af:
	P = P + 1
	Q = au
	goto ad
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 0
	*I(p.Add(a, v(u(b))+32)) = O
	goto i
ae:
	au = Q + -1
	goto af
}
func Fn2703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, l, g, n, h, o, q, j, r, s, d, k, t, w i
	var c i
	e = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	switch l1 + -8 {
	case 0:
		goto d
	case 1:
		goto e
	case 2, 3, 4, 5, 6, 7:
		c = e
		goto a
	case 8:
		goto f
	case 9:
		goto g
	default:
	}
	if l1 == 37 {
		goto h
	}
	if l1 != 0 {
		c = e
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 496, 8))) = 0
	f = *I(p.Add(a, u(l0)))
	if f != 0 {
		goto i
	}
	g = 0
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4))) = 16
	*I(p.Add(a, v(u(b))+656)) = l0 + 32
	*I(p.Add(a, v(u(b))+716)) = g
	*J(p.Add(a, v(u(b))+708)) = 0
b:
	return 1
c:
	return 0
a:
	return c
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 100, 4)))
	k = 504
	t = Fn4095(m, d+k, b+k, d, d+248)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto k
	}
	c = t
	goto a
f:
	j = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	if l2 != r {
		c = j
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+8))
	if s == 0 {
		c = j
		goto a
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, l3, b+660, l2)
	goto b
g:
	if l3 != 0 {
		goto l
	}
	if 16 < u(l2) {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4))) = l2
	goto b
e:
	if u(l2+-16) < 4294967281 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4))) = l2
	goto b
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 716, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	goto b
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	g = l
	goto j
l:
	h = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 720, 4)))
	if l2 != o {
		c = h
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+8))
	if q != 0 {
		c = h
		goto a
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, b+660, l3, l2)
	goto b
k:
	return 0
}
func Fn3310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, b, q, h, N, O, ba, P, Q, R, T, r, U, V, W, X i
	var bb, Y, s, Z, bc, bd, be, c, t, j, aa, ab, bf, ac, ad, ae i
	var af, w, ag, ah, ai, aj, bg, ak, x, y, bh, bi, bj, al, bk, bl i
	var bm, am, bn, bo, d, z, k, an, ao, bp, ap, aq, ar, as, A, at i
	var au, av, aw, bq, ax, B, ay, br, bs, bt, e, C, l, az, aA, bu i
	var aB, aC, aD, aE, D, aF, aG, aH, aI, bv, aJ, E, aK, bw, bx, by i
	var f, F, n, aL, aM, bz, aN, aO, aP, aQ, G, aR, aS, aT, aU, bA i
	var aV, H, aW, bB, bC, bD, g, J, o, aX, aY, bE, aZ, a0, a1, a2 i
	var K, a3, a4, a5, a6, bF, a7, L, a8, bG, bH i
	a9 = Fn9471(m, l1, 294951)
	a = m.M
	if a9 != 0 {
		goto o
	}
	b = l2
c:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	h = b + 1
	N = q & 255
	if N == 32 {
		b = h
		goto c
	}
	if 4294967290 < u(q+-14) {
		b = h
		goto c
	}
	switch N + -43 {
	case 0:
		O = 1
		goto d
	default:
	case 2:
		goto p
	}
	P = q
	Q = b + 0
	R = 1
q:
	T = P + -48
	if 9 < u(T) {
		s = 0
		goto r
	}
	r = Q + 1
	U = T
	V = 0
s:
	W = 10
	X = V*W - U
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Y = bb + -48
	if u(Y) < u(W) {
		r = r + 1
		U = Y
		V = X
		goto s
	}
	s = X
r:
	if R != 0 {
		goto t
	}
	Z = s
u:
	bc = Fn2597(m, l0, Z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return bc
o:
	be = Fn9471(m, l1, 1056191)
	a = m.M
	if be != 0 {
		goto v
	}
	c = l2
e:
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = c + 1
	aa = t & 255
	if aa == 32 {
		c = j
		goto e
	}
	if 4294967290 < u(t+-14) {
		c = j
		goto e
	}
	switch aa + -43 {
	case 0:
		ab = 1
		goto f
	default:
	case 2:
		goto w
	}
	ac = t
	ad = c + 0
	ae = 1
x:
	af = ac + -48
	if 9 < u(af) {
		x = 0
		goto y
	}
	w = ad + 1
	ag = af
	ah = 0
z:
	ai = 10
	aj = ah*ai - ag
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ak = bg + -48
	if u(ak) < u(ai) {
		w = w + 1
		ag = ak
		ah = aj
		goto z
	}
	x = aj
y:
	if ae != 0 {
		goto A
	}
	y = x
B:
	if 3 < u(y) {
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bh)), 24, 4))) = y
	return 1
d:
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	P = ba
	Q = h
	R = O
	goto q
p:
	O = 0
	goto d
t:
	Z = 0 - s
	goto u
a:
	return 0
b:
	return -2
v:
	bi = Fn9471(m, l1, 303851)
	a = m.M
	if bi != 0 {
		goto C
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	al = Fn4143(m, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if al != 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn2573(m, 527149, 243, 203046)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	am = 0
	Fn2574(m, 5, 110, am, am)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
f:
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ac = bf
	ad = j
	ae = ab
	goto x
w:
	ab = 0
	goto f
A:
	y = 0 - x
	goto B
C:
	bo = Fn9471(m, l1, 208844)
	a = m.M
	if bo != 0 {
		goto E
	}
	d = l2
g:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = d + 1
	an = z & 255
	if an == 32 {
		d = k
		goto g
	}
	if 4294967290 < u(z+-14) {
		d = k
		goto g
	}
	switch an + -43 {
	case 0:
		ao = 1
		goto h
	default:
	case 2:
		goto F
	}
	ap = z
	aq = d + 0
	ar = 1
G:
	as = ap + -48
	if 9 < u(as) {
		B = 0
		goto H
	}
	A = aq + 1
	at = as
	au = 0
I:
	av = 10
	aw = au*av - at
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ax = bq + -48
	if u(ax) < u(av) {
		A = A + 1
		at = ax
		au = aw
		goto I
	}
	B = aw
H:
	if ar != 0 {
		goto J
	}
	ay = B
K:
	br = Fn2599(m, l0, ay)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	return br
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(bj)), 24, 4))) = al
	return 1
E:
	bt = Fn9471(m, l1, 294926)
	a = m.M
	if bt != 0 {
		goto L
	}
	e = l2
i:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	l = e + 1
	az = C & 255
	if az == 32 {
		e = l
		goto i
	}
	if 4294967290 < u(C+-14) {
		e = l
		goto i
	}
	switch az + -43 {
	case 0:
		aA = 1
		goto j
	default:
	case 2:
		goto M
	}
	aB = C
	aC = e + 0
	aD = 1
N:
	aE = aB + -48
	if 9 < u(aE) {
		E = 0
		goto O
	}
	D = aC + 1
	aF = aE
	aG = 0
P:
	aH = 10
	aI = aG*aH - aF
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	aJ = bv + -48
	if u(aJ) < u(aH) {
		D = D + 1
		aF = aJ
		aG = aI
		goto P
	}
	E = aI
O:
	if aD != 0 {
		goto Q
	}
	aK = E
R:
	bw = Fn2598(m, l0, aK)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	return bw
h:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	ap = bp
	aq = k
	ar = ao
	goto G
F:
	ao = 0
	goto h
J:
	ay = 0 - B
	goto K
L:
	by = Fn9471(m, l1, 389425)
	a = m.M
	if by != 0 {
		goto S
	}
	f = l2
k:
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	n = f + 1
	aL = F & 255
	if aL == 32 {
		f = n
		goto k
	}
	if 4294967290 < u(F+-14) {
		f = n
		goto k
	}
	switch aL + -43 {
	case 0:
		aM = 1
		goto l
	default:
	case 2:
		goto T
	}
	aN = F
	aO = f + 0
	aP = 1
U:
	aQ = aN + -48
	if 9 < u(aQ) {
		H = 0
		goto V
	}
	G = aO + 1
	aR = aQ
	aS = 0
W:
	aT = 10
	aU = aS*aT - aR
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	aV = bA + -48
	if u(aV) < u(aT) {
		G = G + 1
		aR = aV
		aS = aU
		goto W
	}
	H = aU
V:
	if aP != 0 {
		goto X
	}
	aW = H
Y:
	bB = Fn2596(m, l0, aW)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	return bB
j:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aB = bu
	aC = l
	aD = aA
	goto N
M:
	aA = 0
	goto j
Q:
	aK = 0 - E
	goto R
S:
	bD = Fn9471(m, l1, 487969)
	a = m.M
	if bD != 0 {
		goto b
	}
	g = l2
m:
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	o = g + 1
	aX = J & 255
	if aX == 32 {
		g = o
		goto m
	}
	if 4294967290 < u(J+-14) {
		g = o
		goto m
	}
	switch aX + -43 {
	case 0:
		aY = 1
		goto n
	default:
	case 2:
		goto Z
	}
	aZ = J
	a0 = g + 0
	a1 = 1
aa:
	a2 = aZ + -48
	if 9 < u(a2) {
		L = 0
		goto ab
	}
	K = a0 + 1
	a3 = a2
	a4 = 0
ac:
	a5 = 10
	a6 = a4*a5 - a3
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	a7 = bF + -48
	if u(a7) < u(a5) {
		K = K + 1
		a3 = a7
		a4 = a6
		goto ac
	}
	L = a6
ab:
	if a1 != 0 {
		goto ad
	}
	a8 = L
ae:
	bG = Fn2600(m, l0, a8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	return bG
l:
	bz = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	aN = bz
	aO = n
	aP = aM
	goto U
T:
	aM = 0
	goto l
X:
	aW = 0 - H
	goto Y
n:
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	aZ = bE
	a0 = o
	a1 = aY
	goto aa
Z:
	aY = 0
	goto n
ad:
	a8 = 0 - L
	goto ae
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, f, t, l, w, g, x, c, n, y, o, d, h, z, k i
	var e, A, B, C, D, E, q, F i
	var G, H, K, L, r, N, O j
	s = m.G0
	b = s - 112
	m.G0 = b
	f = Fn2817(m, l6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = Fn2934(m, l7, 905926, l8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn2926(m, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	q = 0
c:
	Fn2939(m, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 112
		return q
	}
a:
	return 0
b:
	c = b + 32
	n = 0
	if f == n {
		o = n
		goto d
	}
	y = Fn9478(m, f)
	a = m.M
	o = y
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = -1
	*I(p.Add(a, v(u(c))+12)) = o
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = 4
	*I(p.Add(a, u(c))) = 66308
	d = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = l3
	*I(p.Add(a, v(u(d))+8)) = l2
	*I(p.Add(a, v(u(d))+4)) = 5
	*I(p.Add(a, u(d))) = 30181
	h = b + 28
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = z
	k = b + 20
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = H
	e = b + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = l5
	*I(p.Add(a, v(u(e))+8)) = l4
	*I(p.Add(a, v(u(e))+4)) = 5
	*I(p.Add(a, u(e))) = 256168
	A = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = A
	K = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = K
	L = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = L
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = r
	B = *I(p.Add(a, u(h)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+108)), 0, 4))) = B
	N = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+100)), 0, 8))) = N
	O = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 8))) = O
	C = Fn2931(m, g, l0, l1, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2927(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = base.B2i32(0 < C)
	goto c
}
func Fn4247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, b, c, l, n, o, d, q, e, r, f, s, t, g, w, x i
	var y, z, A, h, B, C, D, E, F, G, H, J, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = Fn1145(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 524406, 200, 37593)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 524301, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn1146(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
d:
	m.G0 = b + 16
	return j
e:
	if l5 == 0 {
		goto f
	}
	F = *I(p.Add(a, v(u(b))+12))
	Fn3737(m, F, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	H = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, H, 524406, 216)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = c
	goto d
c:
	e = Fn1124(m, l4, b+12, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+12))
	if f != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 524406, 205, 37593)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 35, 102, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return 0
g:
	x = Fn4244(m, l0, l2, l3, f, e, c+8, c, 1, l6, l7)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 524406, 210, 37593)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 35, 103, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, C, 524406, 211)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, x, g, b, y, z, n, A, o, B, C, D, E, F, G, H i
	var j, K, L, N, e, q, O, r, k, l, P, Q, R, f, S, T i
	var U, V, W, X, c, s, Y, Z, aa, ab, ac, t, w, ad, ae, d i
	_, _ = C, N
	h = 0
	x = m.G0
	g = x - 16
	m.G0 = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == h {
		d = h
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	z = Fn4026(m, y)
	a = m.M
	if z == 0 {
		d = h
		goto a
	}
	n = *I(p.Add(a, v(u(b))+4))
	if n != 0 {
		goto g
	}
	o = 1
h:
	if o != 0 {
		goto i
	}
	B = *I(p.Add(a, v(u(b))+76))
	C = Fn4028(m, B)
	a = m.M
	D = *I(p.Add(a, v(u(b))+76))
	E = Fn4027(m, D)
	a = m.M
	if E == 0 {
		d = h
		goto a
	}
	F = *I(p.Add(a, v(u(b))+4))
	Fn4800(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
i:
	H = *I(p.Add(a, v(u(b))+4))
	j = Fn5398(m, H, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(b))+76))
	N = Fn4028(m, L)
	a = m.M
	if l1 == 2 {
		goto j
	}
	if j != 0 {
		c = j
		goto d
	}
j:
	e = 0
k:
	q = *I(p.Add(a, v(u(b))+8))
	if q != 0 {
		goto l
	}
	r = -1
m:
	if r <= e {
		goto n
	}
	k = *I(p.Add(a, v(u(b))+8))
	l = 0
	if k == l {
		f = l
		goto c
	}
	if e < 0 {
		f = l
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if P <= e {
		f = 0
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+e<<2)), 0, 4)))
	f = R
c:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if S != 0 {
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if T == 0 {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	W = Fn5385(m, f, l1, l2, g+8, U, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto e
	}
	c = g + 8
d:
	s = 1
	if l3 == 0 {
		d = s
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch Y + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		t = 1
	}
q:
	w = t
r:
	if w == 0 {
		goto f
	}
	ad = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = ae
	d = s
a:
	m.G0 = g + 16
	return d
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	o = A
	goto h
b:
	return 0
f:
	d = -1
	goto a
n:
	if j != 0 {
		c = j
		goto d
	}
	d = 0
	goto a
l:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = O
	goto m
e:
	e = e + 1
	goto k
p:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	ac = Fn5540(m, ab)
	a = m.M
	t = ac
	goto q
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aa = Fn5418(m, Z)
	a = m.M
	w = aa
	goto r
}
func Fn5409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, b, t, w, x, y, z, n, A, B, C, o, q, D, r i
	var E, F, G, H, J, K, L, h, e, N, f, O, j, k, l, P i
	var Q, R, g, S, T, U, V, W, X, Y, Z, aa, ab, d i
	_, _, _ = C, W, Z
	s = m.G0
	c = s - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	w = Fn4027(m, t)
	a = m.M
	if w == 0 {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+4))
	Fn4800(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(b))+4))
	n = Fn5407(m, z, 1, l1, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if -1 < n {
		h = n
		goto g
	}
	B = *I(p.Add(a, v(u(b))+76))
	C = Fn4028(m, B)
	a = m.M
	o = 0
	q = Fn5397(m, l0, 1, l1, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < q {
		goto h
	}
	r = 0
	if r <= q {
		goto e
	}
	d = r
b:
	m.G0 = c + 16
	return d
e:
	aa = Fn4780(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = aa
	goto b
f:
	d = 0
	goto b
a:
	return 0
g:
	e = Fn4780(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h < 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	f = 0
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if O <= f {
		goto c
	}
	j = *I(p.Add(a, v(u(b))+4))
	k = h + f
	l = 0
	if j == l {
		g = l
		goto d
	}
	if k < 0 {
		g = l
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if P <= k {
		g = 0
		goto d
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+k<<2)), 0, 4)))
	g = R
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	T = Fn5346(m, e, S, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(b))+76))
	W = Fn4028(m, V)
	a = m.M
	Fn4942(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto f
h:
	E = *I(p.Add(a, v(u(b))+76))
	F = Fn4027(m, E)
	a = m.M
	if F == 0 {
		d = o
		goto b
	}
	G = *I(p.Add(a, v(u(b))+4))
	Fn4800(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, v(u(b))+4))
	K = Fn5407(m, J, 1, l1, c+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto g
c:
	Y = *I(p.Add(a, v(u(b))+76))
	Z = Fn4028(m, Y)
	a = m.M
	d = e
	goto b
j:
	f = f + 1
	goto i
}
func Fn6835(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, c, e, x, y, f, g, z, A, h, d, B, C, D, k i
	var l, n, o, E, q, r, F, G, s i
	var t j
	_ = C
	b = Fn3731(m, 40, 527936, 297)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		s = 0
		goto e
	}
	base.MemoryCopy(m, b, l0, i(36))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	t = 0
	*J(p.Add(a, v(u(b))+20)) = t
	*J(p.Add(a, v(u(b))+4)) = t
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == c {
		f = c
		goto f
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(84), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < x) == 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+4))
	f = y
f:
	*I(p.Add(a, v(u(b))+4)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		h = c
		goto g
	}
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(84), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < z) == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+8))
	h = A
g:
	*I(p.Add(a, v(u(b))+8)) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		goto h
	}
	k = 0
i:
	*I(p.Add(a, v(u(b))+20)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if n == 0 {
		goto c
	}
	o = Fn3750(m, l, n, 527936, 326)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = o
	if o == 0 {
		goto b
	}
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if q == 0 {
		goto d
	}
	r = Fn3747(m, q, 527936, 332)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+36)) = r
	if r != 0 {
		goto d
	}
b:
	Fn6834(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 0
e:
	return s
d:
	return b
a:
	return 0
h:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if B != 0 {
		goto j
	}
	C = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
j:
	D = *I(p.Add(a, v(u(l0))+20))
	k = D
	goto i
}
func Fn7170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, t, l, w, x, d, g, y, h, z, n, o, A, q, C i
	var D, r, E, j, F, G, H, J, s, K, e, L, N, O, P, k i
	var Q, R, b i
	c = 0
	if l0 == c {
		b = c
		goto b
	}
	f = Fn3819(m, l1, 240467)
	a = m.M
	if f == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch t {
	case 0:
		l = 1030714
		goto e
	case 1:
		goto g
	default:
	}
f:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 522553, 602, 133328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 524550, r, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
b:
	return b
d:
	j = Fn3819(m, l1, 155499)
	a = m.M
	if j == 0 {
		goto h
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if F != 4 {
		b = c
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, G, 522553, 610)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	s = Fn3747(m, J, 522553, 611)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = s
	if s == 0 {
		b = c
		goto b
	}
h:
	e = Fn3819(m, l1, 300129)
	a = m.M
	if e == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if L == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(e))+8))
	if N == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, O, 522553, 618)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = 0
	*I(p.Add(a, v(u(l0))+16)) = k
	Q = Fn3858(m, e, l0+16, k, l0+20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		b = k
		goto b
	}
c:
	b = 1
	goto b
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if w != 4 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	d = x
	g = l
i:
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = Fn3556(m, y)
	a = m.M
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	n = Fn3556(m, z)
	a = m.M
	if h != n {
		q = n
		goto j
	}
	o = 1
	A = i(*B(p.Add(a, u(d))))
	if A != 0 {
		d = d + o
		g = g + o
		goto i
	}
	q = h
j:
	if h-q == 0 {
		goto d
	}
	goto f
g:
	l = 1034484
	goto e
a:
	return 0
}
func Fn9091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, c, e, n, o, q i
	var f, g, h, r, s j
	k = m.G0
	b = k - 16
	m.G0 = b
	if l0 == 0 {
	} else {
		d = 0
		l = m.G0
		c = l - 16
		m.G0 = c
		e = Fn9115(m, d, 1, c+8)
		a = m.M
		if e == d {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
			f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			g = 1000000000
			h = base.I64_div_u_s(f, g)
			*J(p.Add(a, u(b))) = h
			r = f - h*g
			*U(p.Add(a, v(u(b))+8)) = u(r)
		} else {
			n = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = e
		}
		m.G0 = c + 16
		s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = s
		o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		q = base.I32_div_s(o, i(1000))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_s(q)
	}
	m.G0 = b + 16
	return 0
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, C, D, l, E, F, g, G, K, n, L, N, O, P, o, Q i
	var R, S, q, r, T, U, V, W, X, Y, s, Z, t, aa, ab, c i
	var ac, d, w, k, x, y, z, ad, ae, af, e i
	var ag, ah, f, ai j
	A = Fn12002(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		e = 1
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 76, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 416, 4)))
	*I(p.Add(a, v(u(l))+416)) = E + 1
	Fn9907(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if G != 0 {
		e = g
		goto b
	}
	K = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	ag = m.T0[N].(func(*base.Module, i) j)(m, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if ag != 0 {
		e = g
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 188, 4)))
	ah = m.T0[R].(func(*base.Module, i) j)(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if ah != 0 {
		e = g
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 80, 4)))
	W = m.T0[V].(func(*base.Module, i, i, i) i)(m, r, T, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+12))
	s = Fn9693(m, 296, Y, 9685386)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	return 1
b:
	return e
a:
	return 0
c:
	t = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	c = Fn10571(m, s, aa, ab)
	a = m.M
	ac = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	w = 1
	*I(p.Add(a, v(u(c))+80)) = w
	*I(p.Add(a, u(c))) = 9758276
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
	*I(p.Add(a, v(u(c))+284)) = -1
	*J(p.Add(a, v(u(c))+276)) = f
	*B(p.Add(a, v(u(c))+272)) = b(d)
	*I(p.Add(a, v(u(c))+268)) = d
	k = 15060140
	*I(p.Add(a, v(u(c))+264)) = k
	*J(p.Add(a, v(u(c))+256)) = f
	*B(p.Add(a, v(u(c))+252)) = b(d)
	*I(p.Add(a, v(u(c))+248)) = d
	*I(p.Add(a, v(u(c))+244)) = k
	*J(p.Add(a, v(u(c))+236)) = f
	*J(p.Add(a, v(u(c))+228)) = 12884901889
	*I(p.Add(a, v(u(c))+224)) = k
	*I(p.Add(a, v(u(c))+220)) = d
	*B(p.Add(a, v(u(c))+216)) = b(w)
	x = *I(p.Add(a, v(u(c))+116))
	*I(p.Add(a, v(u(c))+168)) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = f
	*I(p.Add(a, v(u(c))+172)) = x + 4
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = y
	*I(p.Add(a, v(u(c))+136)) = y
	*I(p.Add(a, u(c))) = 9757524
	ai = *J(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, v(u(c))+56)) = ai
	z = 64
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 1))) = b(ad)
	ae = Fn12002(m, c, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		e = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 0
	goto b
}
func Fn9950(m *base.Module, l0 int32) float64 {
	a := m.M
	var q, c, h, r, k, s, t, e, w, x, y, z, A, C, l, D i
	var E, F, G, H, J, f, K, n, L i
	var N, o, g d
	var O j
	q = m.G0
	c = q - 784
	m.G0 = c
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(h)
	*I(p.Add(a, v(u(c))+12)) = 766
	*I(p.Add(a, v(u(c))+4)) = h
	*I(p.Add(a, u(c))) = c + 17
	r = m.G1
	k = r + 384
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 1752, 4)))
	*I(p.Add(a, v(u(c))+8)) = t
	e = Fn9947(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 128, 4)))
	N = m.T0[y].(func(*base.Module, i) d)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	f = J
	g = N
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	K = i(*B(p.Add(a, v(u(c))+16)))
	if K != 1 {
		goto d
	}
	n = 0
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+16)) = b(n)
	L = *I(p.Add(a, u(c)))
	Fn9058(m, L)
	a = m.M
d:
	m.G0 = c + 784
	return g
c:
	o = d(0)
	E = *I(p.Add(a, u(k)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G != 3 {
		f = 1
		g = o
		goto b
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	f = H
	g = o
	goto b
a:
	A = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if C != 1 {
		goto e
	}
	l = 0
	*I(p.Add(a, v(u(c))+12)) = l
	*B(p.Add(a, v(u(c))+16)) = b(l)
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
e:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	return d(0)
}
func Fn10093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, h, n, o, q, r, s, e, t, w, x, y, z, A, C i
	var D, E, F, G, k, H, K, L, N, O, P, Q, f, R, S, T i
	var U, V, l, W, X, Y, c i
	var Z, aa, ab, ac, ad j
	g = 0
	d = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if h == g {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = Fn12008(m, l1, h, n, 15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = d
		goto b
	}
e:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))) = b(r)
	s = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 105, 1))))
	if t != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 162, 1))) = b(w)
	*J(p.Add(a, v(u(l0))+144)) = 0
c:
	Q = 1
	*B(p.Add(a, v(u(l0))+161)) = b(Q)
d:
	*J(p.Add(a, v(u(l0))+152)) = 0
	f = 0
	R = i(*B(p.Add(a, v(u(l0))+132)))
	if R != 1 {
		c = f
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 188, 4)))
	ab = m.T0[T].(func(*base.Module, i) j)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if ab == 0 {
		c = f
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 192, 4)))
	ac = m.T0[X].(func(*base.Module, i) j)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ad = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = ac | ad
	c = f
b:
	return c
a:
	return 0
f:
	x = *I(p.Add(a, u(e)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 188, 4)))
	Z = m.T0[y].(func(*base.Module, i) j)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+144)) = Z
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 188, 4)))
	aa = m.T0[C].(func(*base.Module, i) j)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 1022, 1))))
	if F&2 != 0 {
		goto d
	}
	G = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 244, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 162, 1))) = b(L)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 72, 4)))
	if P == 3 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn10173(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var l, h, n, o, q, r, k, s, t, w, x, y, z, A, C, D i
	var E, F, G, H, J, K, L, N i
	var c, d, f, e, g j
	_, _ = y, A
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 188, 4)))
	c = m.T0[o].(func(*base.Module, i) j)(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 188, 4)))
	d = m.T0[t].(func(*base.Module, i) j)(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(x)
	return
b:
	return
g:
	f = d & l2
	e = c & l1
	y = base.B2i32(e != c)
	if e != c {
		goto c
	}
	if f != d {
		goto c
	}
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(z)
a:
	if l3 == 0 {
		goto h
	}
	Fn12015(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
h:
	return
c:
	g = d & l1
	A = base.B2i32(c&l2 != c)
	if c&l2 != c {
		goto i
	}
	if g == d {
		C = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(C)
		goto a
	}
i:
	if e != c {
		goto d
	}
	if f == d {
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+116))
	Fn10174(m, D, 1, l2, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
d:
	if c&l2 != c {
		goto j
	}
	if g == d {
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+116))
	Fn10174(m, F, 1, l1, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
e:
	if e == c {
		goto a
	}
	if f != d {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+116))
	Fn10174(m, K, 0, l1, l3, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
j:
	if g != d {
		goto e
	}
	H = *I(p.Add(a, v(u(l0))+116))
	Fn10174(m, H, 0, l2, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10722(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, y, z, l, d, A, C j
	var D, n, g, o, E, F, e, G, J, q, r, K, L, s, N, k i
	var t, O, P, f, Q, R, w, x, S, T i
	_, _, _, _ = E, K, O, S
	c = l1
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if D != 1 {
		goto d
	}
	if -1 < c {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+4))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))) = b(g)
	*H(p.Add(a, u(n))) = h(g)
	o = 1
	E = Fn10626(m, l0, o, 1264, o, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 3
c:
	return 0
d:
	if l2 != 0 {
		goto e
	}
	l = c
f:
	if c < 0 {
		goto g
	}
	d = c
h:
	if -8388609 < d {
		goto i
	}
	s = *I(p.Add(a, v(u(l0))+4))
	N = 128
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(N)
	k = 0
	*H(p.Add(a, u(s))) = h(k)
	t = 1
	O = Fn10626(m, l0, t, 1264, t, k, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 3
b:
	e = *I(p.Add(a, v(u(l0))+4))
	if v(c) < 16777216 {
		goto j
	}
	G = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(G)
	J = 65535
	*H(p.Add(a, u(e))) = h(J)
	q = 1
	r = 0
	K = Fn10626(m, l0, q, 1264, q, r, r)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return 3
	}
a:
	return 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
	y = j(v(c) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(y)
	z = j(v(c) >> 8)
	*B(p.Add(a, v(u(e))+1)) = b(z)
	goto c
i:
	f = *I(p.Add(a, v(u(l0))+4))
	if d < 8388608 {
		goto k
	}
	Q = 127
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(Q)
	R = 65535
	*H(p.Add(a, u(f))) = h(R)
	w = 1
	x = 0
	S = Fn10626(m, l0, w, 1264, w, x, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 3
e:
	l = 16777216
	goto f
g:
	d = l
	goto h
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
	A = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(A)
	C = j(v(d) >> 8)
	*B(p.Add(a, v(u(f))+1)) = b(C)
	goto c
}
func Fn13038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, h, q, j, k, d, r, s, t, w, x, l, y, z, A, e i
	var C, D, f, E, g, F, G, H, c, J, K, L, n i
	o = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != l0 {
		goto c
	}
	*I(p.Add(a, u(l1))) = 0
c:
	if h != 0 {
		n = 0
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	j = q
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if d == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 80, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, d, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		j = k
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	l = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 1))))
	z = base.B2i32(x != l) & y
	*B(p.Add(a, v(u(d))+184)) = b(z)
	return l
a:
	return n
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 1))) = b(base.B2i32(A != 0))
	e = *I(p.Add(a, v(u(l1))+4))
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+380)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = *I(p.Add(a, v(u(f))+4))
	if u(E-g) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(f))+4)) = g + 8
	c = g
g:
	if c != 0 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4))) = 0
	return 1
b:
	return 0
f:
	F = Fn52150(m, f, 8)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto g
	}
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, v(u(e))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = L + 1
	n = 0
	goto a
}
func Fn13207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, z, A, C, E, F, h, G, H, k, l, K, L, N, O i
	var e, n, o, P, Q, f, R, q, r, s, t, w, S, T, x, U i
	var V, W, c i
	var X j
	var Y d
	_, _ = A, E
	g = 17820960
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	switch y + -1 {
	case 0:
		c = g
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3, 5:
		goto f
	case 4:
		goto g
	case 6:
		goto h
	default:
	}
a:
	c = l2
c:
	return c
f:
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = x
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
	V = Fn44023(m, l1, U, l0+24, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		c = x
		goto c
	}
	goto a
g:
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if 38 < u(l) {
		e = k
		n = l
		goto i
	}
	K = Fn28751(m, l2, 39, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l2))+12))
	O = *I(p.Add(a, v(u(l2))+4))
	e = O
	n = N
i:
	o = *I(p.Add(a, u(l2)))
	if u(n) <= u(e) {
		f = o
		goto j
	}
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+e)), 0, 1))) = b(P)
	Q = *I(p.Add(a, u(l2)))
	f = Q
j:
	R = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(R)
	q = f + 1
	r = i(*B(p.Add(a, v(u(l0))+104)))
	s = 6
	if u(r) < u(s) {
		goto k
	}
	t = s
l:
	w = Fn65686(m, l0+192, q, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = 39
	*B(p.Add(a, base.MemoryEA(m, v(u(q+w)), 0, 1))) = b(T)
	*I(p.Add(a, v(u(l2))+4)) = w + 2
	goto a
h:
	h = 0
	G = Fn28812(m, 30, l0+136, h, h, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G <= 1 {
		goto a
	}
	c = g
	goto c
e:
	Y = *D(p.Add(a, v(u(l0))+192))
	E = Fn28754(m, l2, Y, 31, 15060140)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
d:
	X = *J(p.Add(a, v(u(l0))+192))
	z = i(*B(p.Add(a, v(u(l0))+244)))
	A = Fn28753(m, l2, X, z, 15060140)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
b:
	return 0
k:
	t = r
	goto l
}
func Fn13946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, H, n, o, d, J, q, r, s, t, b, K, L, N, O i
	var P, Q, R, w, e, x, y, S, f, T, U, V, z, W, X, A i
	var g, Y, B, h, C, Z, aa, D, k, E, F, ab, l, ac i
	var ad j
	_ = P
	G = m.G0
	c = G - 32
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, u(l0)))
	o = base.I32_div_s(H-n, i(40))
	d = o + 1
	if 107374183 <= u(d) {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = base.I32_div_s(J-n, i(40))
	r = q << 1
	if u(d) < u(r) {
		goto c
	}
	s = d
d:
	if u(q) < 53687091 {
		goto e
	}
	t = 107374182
f:
	b = Fn13949(m, c+12, t, o, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	P = Fn10171(m, L, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	V = *I(p.Add(a, v(u(b))+8))
	z = 40
	*I(p.Add(a, v(u(b))+8)) = V + z
	W = *I(p.Add(a, v(u(b))+4))
	X = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, u(l0)))
	g = X - A
	Y = base.I32_div_s(g, i(-40))
	B = W + Y*z
	if g == 0 {
		goto h
	}
	base.MemoryCopy(m, B, A, g)
h:
	h = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, u(l0))) = B
	C = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(l0))+4)) = C
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(b))+12)) = Z
	*I(p.Add(a, u(b))) = h
	D = *I(p.Add(a, v(u(b))+4))
	k = *I(p.Add(a, v(u(b))+8))
	if D == k {
		goto i
	}
	E = -40
	F = k - D + E
	ab = base.I32_rem_u_s(F, i(40))
	*I(p.Add(a, v(u(b))+8)) = k + (ab - F) + E
i:
	l = *I(p.Add(a, u(b)))
	if l == 0 {
		goto j
	}
	ac = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, l, ac-l)
	a = m.M
j:
	m.G0 = c + 32
	return C
b:
	Fn13951(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if w == e {
		goto k
	}
	x = -40
	y = e - w + x
	S = base.I32_rem_u_s(y, i(40))
	*I(p.Add(a, v(u(b))+8)) = e + (S - y) + x
k:
	f = *I(p.Add(a, u(b)))
	if f == 0 {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, f, T-f)
	a = m.M
l:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
a:
	return 0
c:
	s = r
	goto d
e:
	t = s
	goto f
}
func Fn14597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, w, x, g, h, c, l, y, z, A, B, C, n, e, o i
	var D, q, b, E, F, r, G, H, K, L, N, s, f i
	var O, k j
	t = m.G0
	d = t - 4096
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	x = *I(p.Add(a, u(l2)))
	g = x + l3
	h = w - g
	if u(l4) < u(h) {
		goto e
	}
	c = h
f:
	if c == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(y) < u(l+c) {
		goto g
	}
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, l, g, c)
h:
	z = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = z + c
c:
	if u(l4) <= u(h) {
		goto i
	}
	O = *J(p.Add(a, v(u(l2))+8))
	n = l4 - c
	e = n
	k = O - base.I64_extend_i32_u(n)
j:
	o = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	q = 4096
	if u(e) < u(q) {
		goto k
	}
	b = q
l:
	E = Fn52216(m, D, d, b, k, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = o
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(G) < u(r+b) {
		goto m
	}
	if b == 0 {
		goto n
	}
	base.MemoryCopy(m, r, d, b)
n:
	H = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+40)) = H + b
d:
	s = e - b
	if s != 0 {
		e = s
		k = k + base.I64_extend_i32_u(b)
		goto j
	}
i:
	f = 0
b:
	m.G0 = d + 4096
	return f
e:
	c = l4
	goto f
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	B = m.T0[A].(func(*base.Module, i, i, i) i)(m, l0, g, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	f = 1
	goto b
a:
	return 0
k:
	b = e
	goto l
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	L = m.T0[K].(func(*base.Module, i, i, i) i)(m, l0, d, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		f = o
		goto b
	}
	goto d
	goto d
}
func Fn15194(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, q, r, s, t, c, k, w, x, l, n, y i
	var z, o, A, C, D, E, F, G, H, K i
	var L, N j
	_, _ = D, H
	d = 0
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = d
	f = 9687192
	*I(p.Add(a, v(u(l0))+64)) = f
	g = 9687172
	*I(p.Add(a, v(u(l0))+8)) = g
	h = *I(p.Add(a, base.MemoryEA(m, 8, 9687200, 4)))
	*I(p.Add(a, u(l0))) = h
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, 12, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4))) = r
	*I(p.Add(a, v(u(l0))+4)) = d
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	c = l0 + t
	k = l0 + 12
	Fn8070(m, c, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(x)
	*J(p.Add(a, v(u(c))+72)) = -4294967296
	l = *I(p.Add(a, base.MemoryEA(m, 16, 9687200, 4)))
	*I(p.Add(a, v(u(l0))+8)) = l
	n = -12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 20, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8+y)), 0, 4))) = z
	o = *I(p.Add(a, base.MemoryEA(m, 4, 9687200, 4)))
	*I(p.Add(a, u(l0))) = o
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, 24, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+A)), 0, 4))) = C
	*I(p.Add(a, v(u(l0))+64)) = f
	*I(p.Add(a, u(l0))) = 9687152
	*I(p.Add(a, v(u(l0))+8)) = g
	D = Fn15198(m, k, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	return l0
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn8075(m, l0+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
c:
	return 0
b:
	F = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
}
func Fn15254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, d, N, k, l, e, O, n, o, q, r, c, P, Q, R, S i
	var T, U, s, t, w, V, W, x, X, Y, y, z, A, C, Z, D i
	var f, aa, ab, g, E, ac, ad, F, G, H, J, ae, K, h, af i
	var ag j
	_, _ = Z, ae
	L = m.G0
	d = L - 32
	m.G0 = d
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, u(l0)))
	l = base.I32_div_s(N-k, i(40))
	e = l + 1
	if 107374183 <= u(e) {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = base.I32_div_s(O-k, i(40))
	o = n << 1
	if u(e) < u(o) {
		goto d
	}
	q = e
e:
	if u(n) < 53687091 {
		goto f
	}
	r = 107374182
g:
	c = Fn15360(m, d+12, r, l, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	R = Fn15512(m, Q, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 36, 1))) = b(T)
	U = *I(p.Add(a, v(u(c))+8))
	s = 40
	*I(p.Add(a, v(u(c))+8)) = U + s
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, v(u(l0))+4))
	V = *I(p.Add(a, v(u(c))+4))
	W = base.I32_div_s(w-t, i(-40))
	x = V + W*s
	Fn15361(m, l0, t, w, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(l0))) = x
	E = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = E
	ac = *I(p.Add(a, v(u(l0))+8))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = ad
	*I(p.Add(a, v(u(c))+12)) = ac
	*I(p.Add(a, u(c))) = g
	F = *I(p.Add(a, v(u(c))+4))
	G = *I(p.Add(a, v(u(c))+8))
	if F == G {
		goto h
	}
	H = G
i:
	J = H + -40
	*I(p.Add(a, v(u(c))+8)) = J
	ae = Fn15513(m, J)
	a = m.M
	K = *I(p.Add(a, v(u(c))+8))
	if F != K {
		H = K
		goto i
	}
h:
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto j
	}
	af = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, h, af-h)
	a = m.M
j:
	m.G0 = d + 32
	return E
c:
	Fn15363(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if y == z {
		goto k
	}
	A = z
l:
	C = A + -40
	*I(p.Add(a, v(u(c))+8)) = C
	Z = Fn15513(m, C)
	a = m.M
	D = *I(p.Add(a, v(u(c))+8))
	if y != D {
		A = D
		goto l
	}
k:
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto m
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, f, aa-f)
	a = m.M
m:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
a:
	return 0
d:
	q = o
	goto e
f:
	r = q
	goto g
}
func Fn15716(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, b, s, e, t, h, c, w, f, x, k, y, z, A, B i
	var C, D, l, n, o, E, F, G, H, J, K, L, N, q, O, d i
	var P j
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	e = l0 + 132
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 143, 1))))
	if t < g {
		goto f
	}
	h = e
g:
	c = Fn9646(m, b+4, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+108))
	if f == 0 {
		l = g
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if x == 0 {
		goto c
	}
	k = Fn15680(m, f, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	if k == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	n = D
	o = 1
i:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
j:
	if o == 0 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+124))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = H
	Fn15706(m, l0, e, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+4))
	L = Fn15703(m, l0, K, n, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	d = 0
e:
	*I(p.Add(a, v(u(l0))+88)) = d
	m.G0 = b + 16
	return d
f:
	h = s
	goto g
a:
	return 0
b:
	n = l
	o = 0
	goto i
c:
	l = 0
	goto b
h:
	z = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto k
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
d:
	q = *I(p.Add(a, v(u(l0))+108))
	if q == 0 {
		goto l
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if O != 0 {
		goto m
	}
l:
	d = 4
	goto e
m:
	d = 2
	goto e
}
func Fn16775(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, z, A, C, D, f, E, F, G, g, H, J, d, h, j i
	var k, l, K, L, n, o, N, q, O, r, P, s, t, Q, R, S i
	var w, T, U, V, W, X, Y, Z, x, c i
	_, _ = A, V
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 672, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = m.G1
	f = D + 384
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8964, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 72, 4)))
	if G == 3 {
		c = 1
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+216))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	if H != 0 {
		c = 0
		goto b
	}
	J = i(*B(p.Add(a, v(u(l0))+106)))
	if J != 0 {
		s = g
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	j = 1
	k = d + h>>(uint(j)%32)
	l = *I(p.Add(a, v(u(d))+8))
	if h&j == 0 {
		n = l
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+l)), 0, 4)))
	n = L
d:
	o = m.T0[n].(func(*base.Module, i) i)(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	O = i(*B(p.Add(a, v(u(l0))+211)))
	if O != 0 {
		goto e
	}
	r = base.B2i32(q < o)
f:
	if r != 1 {
		c = 0
		goto b
	}
	P = *I(p.Add(a, v(u(l0))+216))
	s = P
c:
	t = *I(p.Add(a, v(u(l0))+212))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 668, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, t, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+212))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 672, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(f)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8964, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 72, 4)))
	if Z == 3 {
		c = 1
		goto b
	}
	x = 0
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	c = x
b:
	return c
a:
	return 0
e:
	r = base.B2i32(o < q)
	goto f
}
func Fn17249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, b, q, h, c, d, r, s, t, w, x, y, z, A, k i
	var C, D, E, F, f, G, H, K, L, N, O, l, g i
	var n j
	e = 0
	o = m.G0
	b = o - 64
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	if h == e {
		g = e
		goto d
	}
	c = h
	d = 1
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(c))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	x = Fn23985(m, l1, t, w+32, b+52, b+60, b+56)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	n = 4294967696
	*J(p.Add(a, v(u(b))+44)) = n
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 300, 4)))
	*J(p.Add(a, v(u(b))+32)) = n
	E = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, k, b+32, 7, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 184, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = 786194
	*I(p.Add(a, v(u(b))+20)) = K
	*I(p.Add(a, v(u(b))+16)) = d
	Fn52178(m, 3065, 0, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	g = 1
d:
	m.G0 = b + 64
	return g
g:
	g = e
	goto d
b:
	l = *I(p.Add(a, u(c)))
	if l != 0 {
		c = l
		d = d + 1
		goto e
	}
	goto g
a:
	return 0
f:
	*I(p.Add(a, v(u(b))+4)) = 786194
	*I(p.Add(a, u(b))) = d
	Fn52178(m, 3066, 0, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn18272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, f, l, n, o, q, r, s, t, g, w, d, x, y i
	var z, A, C, D, E, F, G, h, H, e, J, K, L i
	c = Fn12006(m, l0, l1, 0, -1, 1, 15)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = 31
	*B(p.Add(a, v(u(l0))+104)) = b(r)
	s = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	d = w << 4
	*I(p.Add(a, v(u(l0))+80)) = d
	if 65535 < u(d) {
		goto d
	}
	x = 15
	*B(p.Add(a, v(u(l0))+98)) = b(x)
	return c
b:
	return c
a:
	return 0
c:
	A = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 80, 4)))
	E = 31
	*B(p.Add(a, v(u(l0))+104)) = b(E)
	F = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+384)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = h
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	e = H * (D << 1)
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto e
	}
	J = 15
	*B(p.Add(a, v(u(l0))+98)) = b(J)
	return c
d:
	if !(16777215 < u(d)) {
		y = 250
		*B(p.Add(a, v(u(l0))+98)) = b(y)
		return c
	}
	z = 251
	*B(p.Add(a, v(u(l0))+98)) = b(z)
	return c
e:
	if !(16777215 < u(e)) {
		K = 250
		*B(p.Add(a, v(u(l0))+98)) = b(K)
		return c
	}
	L = 251
	*B(p.Add(a, v(u(l0))+98)) = b(L)
	goto b
}
func Fn18683(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var W, b, y, n, o, z, A, C, D, E, X, Y, F, G, Z, H i
	var aa, ab, h, ac, q, ad, ae, af, ag, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au i
	var c, K, L, f, r, s, N, O, P, t, w, g, Q, R, l d
	var e, T, V, x, av j
	_, _, _, _, _, _ = X, aa, ae, ak, am, at
	W = m.G0
	b = W - 80
	m.G0 = b
	c = base.F64_abs(l1)
	e = base.I64_reinterpret_f64(c)
	if 4503599627370495 < e {
		goto f
	}
	if base.F64_ne(c, d(0)) != 0 {
		goto g
	}
	l = base.F64_div(d(-1), base.F64_mul(c, c))
b:
	A = 2 - base.I32_trunc_sat_f64_s(base.F64_floor(l))
	C = 0
	if C < A {
		goto h
	}
	D = C
i:
	E = 0
	X = Fn65636(m, l1, D, E, b+48, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	F = 46
	G = Fn9470(m, b+48, F)
	a = m.M
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if Z == F {
		goto j
	}
	H = 0
k:
	if H != 0 {
		goto l
	}
	aa = Fn9646(m, l0, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	m.G0 = b + 80
	return
d:
	l = R
	goto b
c:
	z = o + 614242
	K = base.F64_convert_i32_s(n + i(u(z)>>20))
	L = base.F64_mul(K, d(0.30102999566361177))
	f = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(z&1048575+1072079006)<<32|x&4294967295), d(-1))
	r = base.F64_mul(f, base.F64_mul(f, d(0.5)))
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(f, r)) & -4294967296)
	N = d(0.4342944818781689)
	O = base.F64_mul(s, N)
	P = base.F64_add(L, O)
	t = base.F64_div(f, base.F64_add(f, d(2)))
	w = base.F64_mul(t, t)
	g = base.F64_mul(w, w)
	Q = base.F64_add(base.F64_mul(t, base.F64_add(r, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(w, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_sub(base.F64_sub(f, s), r))
	R = base.F64_add(P, base.F64_add(base.F64_add(O, base.F64_sub(L, P)), base.F64_add(base.F64_mul(Q, N), base.F64_add(base.F64_mul(K, d(3.694239077158931e-13)), base.F64_mul(base.F64_add(Q, s), d(2.5082946711645275e-11))))))
	goto d
n:
	V = base.I64_reinterpret_f64(base.F64_mul(c, d(1.8014398509481984e+16)))
	x = V
	n = -1077
	o = base.I32_wrap_i64(j(v(V) >> 32))
	goto c
f:
	if 9218868437227405311 < v(e) {
		R = c
		goto d
	}
	y = -1023
	T = j(v(e) >> 32)
	if T == 1072693248 {
		goto o
	}
	x = e
	n = y
	o = base.I32_wrap_i64(T)
	goto c
g:
	if -1 < e {
		goto n
	}
	l = base.F64_div(base.F64_sub(c, c), d(0))
	goto b
o:
	if base.I32_wrap_i64(e) != 0 {
		x = e
		n = y
		o = 1072693248
		goto c
	}
	l = d(0)
	goto b
h:
	D = A
	goto i
a:
	return
l:
	h = Fn18684(m, b+8, 1499071, 512)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	q = b + 48
	ad = Fn9478(m, q)
	a = m.M
	ae = Fn18685(m, l0, q, q+ad, h, 9359917, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4)))
	if k == 0 {
		goto e
	}
	ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(4), 4))), base.Ui32(i(-1))))
	if ao != 0 {
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	m.T0[aq].(func(*base.Module, i))(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn7929(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
e:
	at = Fn8423(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto m
j:
	H = G
	goto k
p:
	ag = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < ah {
		goto q
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
q:
	ak = Fn17566(m, h+28)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn8423(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
}
func Fn19412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, o, q, r, E, F, c, G, s, K, L, t, w, N i
	var O, P, x, f, Q, R, g, S, y, k, l, n i
	var e, T, U, z, A j
	C = m.G0
	d = C - 32
	m.G0 = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto a
	}
	if u(o-q) < 2 {
		goto d
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D
	r = 0
	Fn52178(m, 1582, r, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	n = r
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 168, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
		goto c
	}
	s = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	K = *I(p.Add(a, v(u(l3))+20))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	t = 2
	w = *I(p.Add(a, v(u(l3))+24))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<(uint(t)%32)+i(u(w)>>6)&67108860)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+w&255<<(uint(t)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	T = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = T
	P = 12
	U = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = U
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	x = 15060140
	*I(p.Add(a, v(u(c))+44)) = x
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = x
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	S = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if S&4096 != 0 {
		goto e
	}
	y = 3
f:
	*I(p.Add(a, v(u(c))+52)) = y
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = z
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = A
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = k
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, v(u(c))+132)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 1))) = b(l)
	*I(p.Add(a, u(c))) = 9746300
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = A
	n = c
	goto c
b:
	return 0
e:
	y = g
	goto f
}
func Fn19438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10084988
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10201352
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 200, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10202136
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10050032
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10015672
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 192, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(l)
	*I(p.Add(a, v(u(c))+180)) = l
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*J(p.Add(a, v(u(c))+168)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, u(c))) = 10057032
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10077964
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10079512
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10053948
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10065564
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10861052
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10861876
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10156540
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10157468
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10854816
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10163644
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10856372
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10862656
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10881480
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, d, F, G, K, o, L, N, c, O, q, P, Q, g, r, k i
	var s, t, R, w, S, f, x, T, U, V, y, l, W, X, Y, z i
	var A, n i
	var e, Z, aa, C, D j
	E = m.G0
	d = E - 32
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	K = *I(p.Add(a, v(u(l3))+24))
	if G-K == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = F
	o = 0
	Fn52178(m, 1582, o, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = o
b:
	m.G0 = d + 32
	return n
d:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 160, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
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
	P = *I(p.Add(a, v(u(l3))+20))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	r = P + Q<<(uint(g)%32)
	k = *I(p.Add(a, v(u(l3))+24))
	s = 6
	t = 67108860
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(k)>>(uint(s)%32))&t)), 0, 4)))
	w = 255
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+k&w<<(uint(g)%32))), 0, 4)))
	f = 1
	x = k + f
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(u(x)>>(uint(s)%32))&t)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T+x&w<<(uint(g)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = Z
	V = 12
	aa = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = aa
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
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	X = 256
	*H(p.Add(a, v(u(c))+96)) = h(X)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(f)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(f)
	*J(p.Add(a, v(u(c))+56)) = e
	Y = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if Y&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = C
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	A = 1
	*I(p.Add(a, v(u(c))+136)) = A
	*B(p.Add(a, v(u(c))+132)) = b(A)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+124)) = U
	*I(p.Add(a, v(u(c))+120)) = S
	*I(p.Add(a, u(c))) = 10863440
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	n = c
	goto b
a:
	return 0
e:
	z = f
	goto f
}
func Fn19960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10855596
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 192, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(l)
	*I(p.Add(a, v(u(c))+180)) = l
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*J(p.Add(a, v(u(c))+168)) = o
	*I(p.Add(a, v(u(c))+120)) = O
	*I(p.Add(a, u(c))) = 10057804
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn19988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, d, D, q, r, s, E, F, c, G, t, K, L, w, x, N i
	var O, P, y, f, Q, R, g, S, z, k, l, n i
	var e, T, U, A, o j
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
	n = s
c:
	m.G0 = d + 32
	return n
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 184, F, 9685386)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if c == 0 {
		n = c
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
	f = 0
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	Q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(Q)
	R = 256
	*H(p.Add(a, v(u(c))+96)) = h(R)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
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
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = o
	k = 1
	*I(p.Add(a, v(u(c))+136)) = k
	*B(p.Add(a, v(u(c))+132)) = b(k)
	*I(p.Add(a, v(u(c))+128)) = k
	l = 0
	*I(p.Add(a, v(u(c))+112)) = l
	*I(p.Add(a, v(u(c))+120)) = O
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(l)
	*I(p.Add(a, v(u(c))+172)) = l
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = o
	*I(p.Add(a, u(c))) = 10085764
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = o
	n = c
	goto c
b:
	return 0
e:
	z = g
	goto f
}
func Fn20159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, q, r, s, t, w, x, y, f, g, z, A, C, D, E i
	var h, F, G, H, J, K, j, L, N, O, P, Q, k, l, R, S i
	var n, T, e, d i
	o = m.G0
	c = o - 32
	m.G0 = c
	Fn20152(m, c+24, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn20153(m, c+16, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn20147(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if w&1 == 0 {
		goto c
	}
	x = i(*B(p.Add(a, v(u(c))+20)))
	if x&1 != 0 {
		goto d
	}
c:
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(y)
	d = 0
b:
	m.G0 = c + 32
	return d
a:
	return 0
d:
	f = 0
	g = *I(p.Add(a, v(u(c))+24))
	if f < g {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 664, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = C
	Fn52178(m, 1583, 0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(h)
	if h != 0 {
		d = f
		goto b
	}
f:
	R = *I(p.Add(a, v(u(l0))+44))
	S = i(*B(p.Add(a, v(u(l0))+40)))
	if S != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(l0))+36)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(n)
	T = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, T)
	a = m.M
g:
	e = 0
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = R
	d = l0 + 24
	goto b
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	H = *I(p.Add(a, v(u(l0))+116))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = *I(p.Add(a, v(u(c))+16))
	j = Fn22694(m, G, J, g, K, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 72, 4)))
	if Q != 3 {
		goto h
	}
	k = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(k)
	l = 0
	if k == l {
		goto f
	}
	d = l
	goto b
h:
	*B(p.Add(a, v(u(l0))+106)) = b(base.B2i32(j == 0))
	d = j
	goto b
}
func Fn20801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, c, d, B, C, D, b, E, l, F, G, H, J, K, n i
	var o, e, q, L, N, f, g, r, O, h, P, s, t, w, x, y i
	var Q, z, R i
	var S j
	_ = J
	k = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = B
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 588, 4))) = C
	D = *I(p.Add(a, v(u(d))+76))
	b = Fn20689(m, c, l1, D, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if l != 0 {
		goto b
	}
	o = l0 + 36
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == q {
		goto d
	}
	L = *I(p.Add(a, v(u(b))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = e
	g = e * 40
e:
	r = base.I32_div_u_s(f, i(25))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<2+r<<2)), 0, 4)))
	h = O + (g - r*1000)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	s = 1
	t = i(u(P) >> (uint(s) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = t
	w = f + s
	if q != w {
		f = w
		g = g + 40
		goto e
	}
d:
	x = *I(p.Add(a, u(b)))
	y = 0
	*I(p.Add(a, u(b))) = y
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	z = i(u(Q) >> 1)
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+20)) = z
	if x == y {
		goto f
	}
	Fn20692(m, b, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	return o
a:
	return 0
b:
	F = Fn10178(m, l, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	if F != 0 {
		goto h
	}
	n = l0 + 36
i:
	o = n
	goto c
g:
	H = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = Fn20728(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
h:
	n = 0
	goto i
}
func Fn20820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, c, d, B, C, b, D, l, E, F, G, H, J, n, o i
	var e, q, K, L, f, g, r, N, h, O, s, t, w, x, y, P i
	var z, Q i
	var R j
	_ = H
	k = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1096, 4))) = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(d))+4)) = B
	C = *I(p.Add(a, v(u(d))+76))
	b = Fn20689(m, c, l1, C, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != 0 {
		goto b
	}
	o = l0 + 28
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == q {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = e
	g = e * 40
e:
	r = base.I32_div_u_s(f, i(25))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2+r<<2)), 0, 4)))
	h = N + (g - r*1000)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	s = 1
	t = i(u(O) >> (uint(s) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = t
	w = f + s
	if q != w {
		f = w
		g = g + 40
		goto e
	}
d:
	x = *I(p.Add(a, u(b)))
	y = 0
	*I(p.Add(a, u(b))) = y
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	z = i(u(P) >> 1)
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+20)) = z
	if x == y {
		goto f
	}
	Fn20692(m, b, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	return o
a:
	return 0
b:
	E = Fn10178(m, l, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
	n = l0 + 28
i:
	o = n
	goto c
g:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn20728(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
h:
	n = 0
	goto i
}
func Fn20842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, c, d, B, C, b, D, l, E, F, G, H, J, n, o i
	var e, q, K, L, f, g, r, N, h, O, s, t, w, x, y, P i
	var z, Q i
	var R j
	_ = H
	k = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1096, 4))) = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(d))+4)) = B
	C = *I(p.Add(a, v(u(d))+76))
	b = Fn20689(m, c, l1, C, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l != 0 {
		goto b
	}
	o = l0 + 28
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == q {
		goto d
	}
	K = *I(p.Add(a, v(u(b))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	f = e
	g = e * 40
e:
	r = base.I32_div_u_s(f, i(25))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2+r<<2)), 0, 4)))
	h = N + (g - r*1000)
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 4)))
	s = 1
	t = i(u(O) >> (uint(s) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 4))) = t
	w = f + s
	if q != w {
		f = w
		g = g + 40
		goto e
	}
d:
	x = *I(p.Add(a, u(b)))
	y = 0
	*I(p.Add(a, u(b))) = y
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	z = i(u(P) >> 1)
	*I(p.Add(a, v(u(b))+24)) = z
	*I(p.Add(a, v(u(b))+20)) = z
	if x == y {
		goto f
	}
	Fn20692(m, b, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	m.G0 = c + 48
	return o
a:
	return 0
b:
	E = Fn10178(m, l, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	if E != 0 {
		goto h
	}
	n = l0 + 28
i:
	o = n
	goto c
g:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = Fn20728(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
h:
	n = 0
	goto i
}
func Fn20894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, t, w, x, y, z, A, B, h, C, D, E, e, F, G i
	var j, H, J, K, L, k, f, N, l, O, P, n, b, o, Q, R i
	var q, g, S, T, r, U, c i
	d = 1
	s = Fn20711(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = d
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	y = Fn26141(m, l1, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn24163(m, A, l0+28, 1149, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 1
b:
	return c
a:
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 384, 4))) = 13
	C = Fn20891(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		c = d
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = l0 + 60
	F = Fn10068(m, E, l1, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 264, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = *I(p.Add(a, u(e)))
	if K != 0 {
		l = k
		goto e
	}
	f = Fn10065(m, l1, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(e))) = f
	if f == 0 {
		c = d
		goto b
	}
	l = f
e:
	O = *I(p.Add(a, v(u(l0))+56))
	Fn26142(m, O, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 448, 4)))
	if o == 14814388 {
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(b))+448)) = Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 456, 4)))
	q = R + -1
	*I(p.Add(a, v(u(b))+456)) = q
	if q != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+452)) = b + 448
c:
	*I(p.Add(a, v(u(h))+384)) = 0
	g = *I(p.Add(a, v(u(l1))+12))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 340, 4)))
	T = *I(p.Add(a, v(u(g))+336))
	r = Fn26140(m, n, g, S, T, 2, 1427773)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = r
	c = base.B2i32(r == 0)
	goto b
}
func Fn21545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, l, f, n, o, q, r, d, s, t, g, w, x, y, z i
	var A, B, b, h, C, D, E, F, G, H, J, K, e, L, N, O i
	var j, P, Q, R, S, T, U, V, W, X, Y, Z, aa i
	_, _, _ = J, R, V
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if c == 0 {
		goto e
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
	f = c + l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
c:
	return 1
b:
	return 0
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if d == 0 {
		goto f
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	g = d + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, g, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto c
	}
	goto b
a:
	return 0
f:
	A = *I(p.Add(a, v(u(l0))+120))
	if A == 0 {
		goto d
	}
	B = *I(p.Add(a, v(u(l0))+112))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+C+4)), 0, 4)))
	if D != 1 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 124, 4)))
	J = Fn14572(m, l2, 10231488, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 280, 4)))
	if N == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	j = b + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, j, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 44, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto c
	}
	goto b
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if T == 0 {
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22195(m *base.Module, l0 int32) {
	a := m.M
	var c, N, O, d, l, P, n, Q, o, q, r, s, t, g, e, w i
	var k, R, S, x, y, T, z, U, A, C, D, E, h, F, V, W i
	var G, X, H, Y, J, f, K, L i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 4)))
	if N != 0 {
		O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 4)))
		d = O
	} else {
		d = 1
	}
	l = *I(p.Add(a, v(u(c))+20))
	P = *I(p.Add(a, v(u(c))+136))
	n = i(u(P+31)>>3) & 536870908
	if n == 0 {
	} else {
		Q = *I(p.Add(a, v(u(c))+132))
		base.MemoryFill(m, Q, i(0), n)
	}
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if q == 0 {
	} else {
		r = l * d
		s = q
		t = o
		g = 0
		e = 1
		for {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 72, 4)))
			if 1 < u(w+-5) {
				C = 1
				D = e ^ C | base.B2i32(l == 0) | base.B2i32(w != 3)
				E = D & e
				if D&C != 0 {
					f = E
				} else {
					if r == 0 {
						f = E
					} else {
						h = g
						F = r
						for {
							V = *I(p.Add(a, v(u(l0))+12))
							W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 132, 4)))
							G = W + i(u(h)>>3)
							X = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
							H = 1
							Y = i(j(X) | j(H<<(uint(h&7)%32)))
							*B(p.Add(a, u(G))) = b(Y)
							J = F + -1
							if J != 0 {
								h = h + H
								F = J
								continue
							}
							break
							break
						}
						f = 0
					}
				}
			} else {
				if d == 0 {
					f = e
				} else {
					k = 0
					for {
						R = *I(p.Add(a, v(u(l0))+12))
						S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 132, 4)))
						x = g + k
						y = S + i(u(x)>>3)
						T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
						z = 1
						U = i(j(T) | j(z<<(uint(x&7)%32)))
						*B(p.Add(a, u(y))) = b(U)
						A = k + z
						if d != A {
							k = A
							continue
						}
						break
						break
					}
					f = e
				}
			}
			K = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
			if L != 0 {
				s = L
				t = K
				g = g + d
				e = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn22953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var h, c, j, d, e, f, g i
	h = l17
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+132)) = l14
	*I(p.Add(a, v(u(l0))+128)) = l13
	*I(p.Add(a, v(u(l0))+124)) = c
	*I(p.Add(a, v(u(l0))+120)) = l12
	*I(p.Add(a, v(u(l0))+116)) = l5
	*I(p.Add(a, v(u(l0))+112)) = l10
	*I(p.Add(a, v(u(l0))+36)) = l8
	*I(p.Add(a, v(u(l0))+32)) = l15
	*I(p.Add(a, v(u(l0))+28)) = l4
	*I(p.Add(a, v(u(l0))+24)) = l11
	*B(p.Add(a, v(u(l0))+20)) = b(h)
	*I(p.Add(a, v(u(l0))+16)) = l16
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = 10272720
	*I(p.Add(a, v(u(l0))+8)) = l2
	j = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, v(u(l0))+12)) = j
	d = 56
	base.MemoryFill(m, l0+d, i(0), d)
	*I(p.Add(a, v(u(l0))+68)) = l7
	*I(p.Add(a, v(u(l0))+48)) = l3
	*I(p.Add(a, v(u(l0))+44)) = l6
	*I(p.Add(a, v(u(l0))+40)) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 8))) = 0
	*I(p.Add(a, v(u(l0))+652)) = 1
	*J(p.Add(a, v(u(l0))+72)) = l9
	*I(p.Add(a, v(u(l0))+52)) = l5 + 17709728
	e = 0
	*B(p.Add(a, v(u(l0))+689)) = b(e)
	*B(p.Add(a, v(u(l0))+656)) = b(e)
	f = l0 + 140
	base.MemoryFill(m, f, i(0), i(512))
	*I(p.Add(a, v(u(l0))+96)) = f
	if l16 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l16)), 16, 4))) = l0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g == 0 {
		*I(p.Add(a, u(l1))) = l0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = l0
	}
	*I(p.Add(a, v(u(l1))+4)) = l0
	return l0
}
func Fn22998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, n, o, q, r, s, t, w, x i
	var y, e, z, A, C, D, E, F, G, H, J, K, L, N, O, P i
	var d i
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 29, 1))))
	if g&4 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h == 4 {
		goto d
	}
	j = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 24936
	*I(p.Add(a, v(u(b))+32)) = j
	Fn52178(m, 1238, 0, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 48
	return d
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 84, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l2, C)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto e
	}
	J = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = J
	Fn52178(m, 1232, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = -1
	goto b
d:
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, v(u(c))+8))
	t = Fn23080(m, r, l2, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 24797
	*I(p.Add(a, v(u(b))+16)) = x
	Fn52178(m, 1238, 0, b+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = -1
		goto b
	}
a:
	return 0
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if L == 4 {
		d = 0
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	O = Fn22957(m, l2, N, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0 - O
	goto b
}
func Fn23993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, l, n, e, o, f, q, g, r, s, h, b, t, w, x i
	var y, z, A, C, j, D, k, E, F, G i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	if d == c {
		goto b
	}
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<(uint(e)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o+c&255<<(uint(e)%32))), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 473, 1))))
	if q != 0 {
		goto c
	}
	g = d
d:
	r = *I(p.Add(a, u(l1)))
	s = *I(p.Add(a, v(u(l1))+20))
	h = 2
	b = g + -1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r+s<<(uint(h)%32)+i(u(b)>>6)&67108860)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+b&255<<(uint(h)%32))), 0, 4)))
	Fn24032(m, l0, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l1))+4))
	if b != y {
		g = b
		goto d
	}
b:
	return
c:
	Fn24032(m, l0, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, v(u(l1))+20))
	j = 2
	D = *I(p.Add(a, v(u(l1))+8))
	k = D + -1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<(uint(j)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+k&255<<(uint(j)%32))), 0, 4)))
	Fn24032(m, l0, F)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
}
func Fn24032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, c, h, j, k i
	d = m.G0
	b = d - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if e != 0 {
		goto a
	}
	f = i(*B(p.Add(a, v(u(l1))+76)))
	if f&1 != 0 {
		goto a
	}
	g = i(*B(p.Add(a, v(u(l1))+88)))
	if g&1 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if c != 0 {
		goto b
	}
a:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn15138(m, h, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	Fn23993(m, l0, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto d
	}
c:
	return
}
func Fn24395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, k, l j
	var e, d, b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = f
	e = 8
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l4
	*I(p.Add(a, v(u(l0))+24)) = l3
	*I(p.Add(a, v(u(l0))+20)) = l2
	*I(p.Add(a, u(l0))) = 10266464
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = k
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l5+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = l
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4))) = d
	*I(p.Add(a, v(u(l0))+224)) = d
	*I(p.Add(a, v(u(l0))+112)) = d
	*J(p.Add(a, v(u(l0))+104)) = 0
	*I(p.Add(a, v(u(l0))+48)) = l6
	base.MemoryFill(m, l0+124, i(0), i(97))
	base.MemoryFill(m, l0+240, i(0), i(106))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 8))) = 0
	b = 0
	*I(p.Add(a, v(u(l0))+64)) = b
	*I(p.Add(a, v(u(l0))+352)) = 16843009
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+364)), 0, 2))) = h(b)
	*I(p.Add(a, v(u(l0))+76)) = b
	*I(p.Add(a, v(u(l0))+60)) = l0 + 56
	c = 14814388
	*I(p.Add(a, v(u(l0))+56)) = c
	*I(p.Add(a, v(u(l0))+88)) = b
	*I(p.Add(a, v(u(l0))+72)) = l0 + 68
	*I(p.Add(a, v(u(l0))+68)) = c
	*I(p.Add(a, v(u(l0))+100)) = b
	*I(p.Add(a, v(u(l0))+84)) = l0 + 80
	*I(p.Add(a, v(u(l0))+80)) = c
	*I(p.Add(a, v(u(l0))+96)) = l0 + 92
	*I(p.Add(a, v(u(l0))+92)) = c
	return l0
}
func Fn24856(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var z, h, k, c, l, A, C, D, e, E, F, G, H, K, f, L i
	var N, O, P, n, o, g, Q, R, S, q, T, U, V, r, W, d i
	var s i
	var X, t, w, Y, Z, x, y, aa j
	_, _, _ = A, G, O
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto e
	}
	h = *I(p.Add(a, v(u(l0))+36))
	k = *I(p.Add(a, v(u(l0))+40))
	if h == k {
		g = k
		goto f
	}
	c = h
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if l == 0 {
		goto h
	}
	A = Fn18122(m, l, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if D == 0 {
		goto b
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if X == 0 {
		goto b
	}
	e = 0
	t = 0
i:
	E = *I(p.Add(a, v(u(c))+36))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+e)), 0, 4)))
	G = Fn24856(m, F+-4, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = t + 1
	Y = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(Y) {
		e = e + 4
		t = w
		goto i
	}
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if K == 0 {
		goto c
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if Z == 0 {
		goto c
	}
	f = 0
	x = 0
j:
	L = *I(p.Add(a, v(u(c))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+f)), 0, 4)))
	O = Fn24856(m, N+-4, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = x + 1
	aa = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(aa) {
		f = f + 4
		x = y
		goto j
	}
c:
	n = c + 104
	o = *I(p.Add(a, v(u(l0))+40))
	if n != o {
		c = n
		goto g
	}
	g = o
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g+-96)), 0, 4)))
	R = Fn18123(m, Q, g+-104, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
	q = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if T&1 == q {
		d = q
		goto d
	}
k:
	U = Fn24986(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	r = 0
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if W&1 == r {
		d = r
		goto d
	}
l:
	d = 1
d:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	s = d
e:
	return s
a:
	return 0
}
func Fn24858(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var z, h, k, c, l, A, C, D, e, E, F, G, H, K, f, L i
	var N, O, P, n, o, g, Q, R, S, q, T, U, V, r, W, d i
	var s i
	var X, t, w, Y, Z, x, y, aa j
	_, _, _ = A, G, O
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if z != 1 {
		s = 0
		goto e
	}
	h = *I(p.Add(a, v(u(l0))+36))
	k = *I(p.Add(a, v(u(l0))+40))
	if h == k {
		g = k
		goto f
	}
	c = h
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if l == 0 {
		goto h
	}
	A = Fn18125(m, l, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if D == 0 {
		goto b
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if X == 0 {
		goto b
	}
	e = 0
	t = 0
i:
	E = *I(p.Add(a, v(u(c))+36))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+e)), 0, 4)))
	G = Fn24858(m, F+-4, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = t + 1
	Y = *J(p.Add(a, v(u(c))+40))
	if v(w) < v(Y) {
		e = e + 4
		t = w
		goto i
	}
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if K == 0 {
		goto c
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if Z == 0 {
		goto c
	}
	f = 0
	x = 0
j:
	L = *I(p.Add(a, v(u(c))+48))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+f)), 0, 4)))
	O = Fn24858(m, N+-4, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	y = x + 1
	aa = *J(p.Add(a, v(u(c))+56))
	if v(y) < v(aa) {
		f = f + 4
		x = y
		goto j
	}
c:
	n = c + 104
	o = *I(p.Add(a, v(u(l0))+40))
	if n != o {
		c = n
		goto g
	}
	g = o
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g+-96)), 0, 4)))
	R = Fn18126(m, Q, g+-104, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto k
	}
	q = 0
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if T&1 == q {
		d = q
		goto d
	}
k:
	U = Fn24986(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto l
	}
	r = 0
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if W&1 == r {
		d = r
		goto d
	}
l:
	d = 1
d:
	*B(p.Add(a, v(u(l0))+152)) = b(d)
	s = d
e:
	return s
a:
	return 0
}
func Fn25307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, e, F, G, H, K, L, N, O, P, g, Q, q, h, k, R i
	var S, T, U, r, l, s, V, W, X, t, Y, Z, aa, d, ab, c i
	var f, w, x, ac, ad, y, ae, af, ag, ah, ai, aj, z, ak, al, am i
	var an, A, C, n, o i
	var D, ao, ap j
	E = m.G0
	e = E - 16
	m.G0 = e
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 2 {
		goto d
	}
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 672, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 54 {
		goto e
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 2
f:
	m.G0 = e + 16
	return
e:
	g = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 160, 4)))
	if q == g {
		l = g
		goto b
	}
	h = q
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if k == 0 {
		goto h
	}
	R = *I(p.Add(a, u(l2)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 80, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, l2, k, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		l = k
		goto b
	}
h:
	r = *I(p.Add(a, u(h)))
	if r != 0 {
		h = r
		goto g
	}
	l = 0
b:
	s = Fn9798(m, 168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if s != 0 {
		goto i
	}
	n = g
	o = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = o
	*I(p.Add(a, u(l0))) = n
	goto f
a:
	return
i:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 288, 4)))
	d = m.T0[aa].(func(*base.Module, i, i) i)(m, t, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	c = Fn12990(m, s)
	a = m.M
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	f = 1
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+120)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = 2147483647
	*I(p.Add(a, v(u(c))+160)) = W
	*I(p.Add(a, u(c))) = 9917552
	*I(p.Add(a, v(u(c))+116)) = c + 120
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(w)
	ao = *J(p.Add(a, v(u(d))+56))
	*J(p.Add(a, v(u(c))+56)) = ao
	x = 64
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 1))) = b(ac)
	ad = i(*B(p.Add(a, v(u(d))+98)))
	*B(p.Add(a, v(u(c))+98)) = b(ad)
	y = 52
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = ae
	ap = *J(p.Add(a, v(u(d))+44))
	*J(p.Add(a, v(u(c))+44)) = ap
	af = *I(p.Add(a, v(u(d))+80))
	*I(p.Add(a, v(u(c))+80)) = af
	ag = i(*B(p.Add(a, v(u(d))+104)))
	*B(p.Add(a, v(u(c))+104)) = b(ag)
	ah = i(*B(p.Add(a, v(u(d))+107)))
	*B(p.Add(a, v(u(c))+107)) = b(ah)
	ai = i(*B(p.Add(a, v(u(d))+109)))
	*B(p.Add(a, v(u(c))+109)) = b(ai)
	aj = w | 16
	*B(p.Add(a, v(u(c))+111)) = b(aj)
	*B(p.Add(a, v(u(c))+105)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	z = 0
	ak = *I(p.Add(a, v(u(l1))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 300, 4)))
	am = Fn25317(m, al+464, e+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		n = z
		o = z
		goto c
	}
	A = 1
	C = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 103, 1))) = b(A)
	n = A
	o = C
	goto c
}
func Fn25476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, t, w, d, x, y, n, o, z, e, c, A, q, C, D, E i
	var f, F, G, H, K, g, L, N, r, s, O, h, P, Q, R, S i
	var k, T, U, V, W, X, l i
	j = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if l1 == j {
		d = j
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 384, 4)))
	d = w
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	y = *I(p.Add(a, v(u(l0))+228))
	n = 0
	o = Fn25482(m, l0, y, l1, n, n, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o == 0 {
		l = j
		goto b
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(e)
	*B(p.Add(a, v(u(c))+280)) = b(e)
	*J(p.Add(a, v(u(c))+268)) = 0
	*I(p.Add(a, v(u(c))+256)) = e
	*I(p.Add(a, v(u(c))+276)) = c
	A = *I(p.Add(a, v(u(c))+236))
	q = c + 256
	C = Fn20750(m, A, q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		l = e
		goto b
	}
	if d == 0 {
		goto c
	}
	if d != 6 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 1 {
		k = f
		goto f
	}
	g = f
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	r = 2
	s = *I(p.Add(a, v(u(g))+36))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(L+N<<(uint(r)%32)+i(u(s)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(O+s&255<<(uint(r)%32))), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 1 {
		g = h
		goto g
	}
	k = h
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if u(V+-2) < 3 {
		goto c
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = x
c:
	X = 1
	*B(p.Add(a, v(u(c))+288)) = b(X)
	l = c
b:
	return l
a:
	return 0
}
func Fn25904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, f, n, o, d, g, e, q, r, s, t, c, w, x i
	var y, z, A, B, C, D, E, F, G, H, h, K, L, N, O i
	var P, Q, R, S j
	_, _ = E, G
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l == 100 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(b))+16)) = n
	o = *I(p.Add(a, v(u(l1))+60))
	d = o
	g = f << 2
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = e
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 116, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 2 {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 724, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = c
	A = *I(p.Add(a, v(u(l1))+32))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	B = *I(p.Add(a, v(u(l1))+36))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	C = Fn25740(m, c, P, Q)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = Fn13955(m, l1+72, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	h = g + -4
	if h != 0 {
		d = d + 4
		g = h
		goto e
	}
	if l1+56 == b+16 {
		goto c
	}
	R = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(l1))+56)) = R
	S = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = S
c:
	K = *I(p.Add(a, v(u(l1))+32))
	Fn25904(m, l0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+36))
	Fn25904(m, l0, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	m.G0 = b + 32
	return
b:
	G = Fn13954(m, b+16, b+12)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto f
	}
a:
	return
}
func Fn26066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, w, q, e, f, r, x, g, s, b, h, j, k, y, c, l i
	var z, A, B, C, D, n, o, t i
	if l1 == 0 {
		goto e
	}
	d = Fn26067(m, l0+8, l1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = d
	q = l1 << 2
	if q == 0 {
		goto g
	}
	base.MemoryFill(m, d, i(0), q)
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	r = base.I32_popcnt(l1)
	if 1 < u(r) {
		goto h
	}
	g = f & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	s = *I(p.Add(a, u(e)))
	if s == 0 {
		goto a
	}
	b = s
	h = e
	j = g
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(r) {
		goto j
	}
	c = k & (l1 + -1)
c:
	if c != j {
		goto k
	}
	n = b
	o = j
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if t != 0 {
		b = t
		h = n
		j = o
		goto i
	}
a:
	return
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	goto a
f:
	return
h:
	if u(f) < u(l1) {
		g = f
		goto b
	}
	x = base.I32_rem_u_s(f, l1)
	g = x
	goto b
j:
	if u(k) < u(l1) {
		c = k
		goto c
	}
	y = base.I32_rem_u_s(k, l1)
	c = y
	goto c
k:
	l = d + c<<2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if z == 0 {
		*I(p.Add(a, u(l))) = h
		n = b
		o = c
		goto d
	}
	A = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = A
	B = *I(p.Add(a, u(l)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	*I(p.Add(a, u(b))) = C
	D = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = b
	n = h
	o = j
	goto d
}
func Fn26086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n f
	var z, c, o, q, r, A, B, b, s, C, e, D, t, E, g, j i
	var h, d, G, k, H, w, x, y i
	l = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *I(p.Add(a, v(u(l0))+20))
	n = base.F32_convert_i32_u(z + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto d
	}
	if base.F32_lt(base.F32_mul(l, base.F32_convert_i32_u(c)), n) == 0 {
		b = c
		goto e
	}
d:
	o = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	q = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(n, l)))
	if u(q) < u(o) {
		goto f
	}
	r = q
g:
	Fn26075(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	B = *I(p.Add(a, v(u(l0))+4))
	b = B
e:
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	e = (b + -1) & l1
a:
	D = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(D+e<<2)), 0, 4)))
	if t != 0 {
		goto j
	}
	return 0
f:
	r = o
	goto g
h:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto a
	}
	C = base.I32_rem_u_s(l1, b)
	e = C
	goto a
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 0
	j = t
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(s) {
		goto l
	}
	k = d & (b + -1)
c:
	if k != e {
		goto b
	}
	if d != l1 {
		w = 0
		goto m
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	w = base.B2i32(H == E)
m:
	x = 1
	y = base.B2i32(w != g&x)
	if g&y != x {
		g = g | y
		j = h
		goto k
	}
b:
	return j
l:
	if u(d) < u(b) {
		k = d
		goto c
	}
	G = base.I32_rem_u_s(d, b)
	k = G
	goto c
}
func Fn27128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, f, F, G, r, H, K, L, N, O, P, Q, R, s, T i
	var U, V, W, X, Y, t, n, w, o, g, d, h, x, Z, y, aa i
	var z, A, l, k, e, C, ab, ac, D, ad, ae, af, ag, q, ah, ai i
	var aj, ak i
	var al, am j
	_, _ = K, O
	E = m.G0
	c = E - 16
	m.G0 = c
	f = Fn18799(m, l1, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = f
	r = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = Fn9646(m, f+16, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	s = f
i:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(Y)
	t = s + 16
	n = l1 + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w != 0 {
		goto j
	}
	l = n
	k = n
a:
	*I(p.Add(a, u(c))) = l
	e = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C != 0 {
		goto k
	}
	ab = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ab
	*I(p.Add(a, u(k))) = e
	ac = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if D == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = D
l:
	ad = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, ad, e)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ae + 1
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(af)
	ag = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l0))) = ag
e:
	m.G0 = c + 16
	return
d:
	return
b:
	T = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if U != 1 {
		goto m
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < V {
		goto f
	}
	W = *I(p.Add(a, v(u(f))+16))
	X = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
f:
	Fn9058(m, f)
	a = m.M
n:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
h:
	N = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if N != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	O = Fn9042(m, i(al))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = R
	goto i
m:
	if f == 0 {
		goto n
	}
	goto f
j:
	g = n
	h = w
	o = g
	d = h
g:
	x = d + 16
	Z = Fn15126(m, t, x)
	a = m.M
	if -1 < base.I32_extend8_s(Z) {
		goto o
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != 0 {
		g = d
		h = y
		o = g
		d = h
		goto g
	}
	l = d
	k = d
	goto a
p:
	l = d
	k = z
	goto a
o:
	aa = Fn15126(m, x, t)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		l = d
		k = o
		goto a
	}
	z = d + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A != 0 {
		g = z
		h = A
		o = g
		d = h
		goto g
	}
	goto p
k:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = C
	*I(p.Add(a, v(u(c))+4)) = q
	if e == q {
		goto e
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if ah != 1 {
		goto q
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < ai {
		goto c
	}
	aj = *I(p.Add(a, v(u(e))+16))
	ak = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
r:
	goto e
q:
	if e == 0 {
		goto r
	}
	goto c
	goto c
}
func Fn27129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, f, F, G, r, H, K, L, N, O, P, Q, R, s, T i
	var U, V, W, X, Y, t, n, w, o, g, d, h, x, Z, y, aa i
	var z, A, l, k, e, C, ab, ac, D, ad, ae, af, ag, q, ah, ai i
	var aj, ak i
	var al, am j
	_, _ = K, O
	E = m.G0
	c = E - 16
	m.G0 = c
	f = Fn18799(m, l1, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(G)
	*I(p.Add(a, v(u(c))+8)) = l1
	*I(p.Add(a, v(u(c))+4)) = f
	r = c + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = Fn9646(m, f+16, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	s = f
i:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(Y)
	t = s + 16
	n = l1 + 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if w != 0 {
		goto j
	}
	l = n
	k = n
a:
	*I(p.Add(a, u(c))) = l
	e = *I(p.Add(a, v(u(c))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C != 0 {
		goto k
	}
	ab = *I(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = ab
	*I(p.Add(a, u(k))) = e
	ac = *I(p.Add(a, u(l1)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if D == 0 {
		goto l
	}
	*I(p.Add(a, u(l1))) = D
l:
	ad = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, ad, e)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = ae + 1
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(af)
	ag = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, u(l0))) = ag
e:
	m.G0 = c + 16
	return
d:
	return
b:
	T = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if U != 1 {
		goto m
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < V {
		goto f
	}
	W = *I(p.Add(a, v(u(f))+16))
	X = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, W, X&2147483647)
	a = m.M
f:
	Fn9058(m, f)
	a = m.M
n:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
h:
	N = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if N != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	O = Fn9042(m, i(al))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	s = R
	goto i
m:
	if f == 0 {
		goto n
	}
	goto f
j:
	g = n
	h = w
	o = g
	d = h
g:
	x = d + 16
	Z = Fn15126(m, t, x)
	a = m.M
	if -1 < base.I32_extend8_s(Z) {
		goto o
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y != 0 {
		g = d
		h = y
		o = g
		d = h
		goto g
	}
	l = d
	k = d
	goto a
p:
	l = d
	k = z
	goto a
o:
	aa = Fn15126(m, x, t)
	a = m.M
	if -1 < base.I32_extend8_s(aa) {
		l = d
		k = o
		goto a
	}
	z = d + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if A != 0 {
		g = z
		h = A
		o = g
		d = h
		goto g
	}
	goto p
k:
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = C
	*I(p.Add(a, v(u(c))+4)) = q
	if e == q {
		goto e
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if ah != 1 {
		goto q
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
	if -1 < ai {
		goto c
	}
	aj = *I(p.Add(a, v(u(e))+16))
	ak = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
c:
	Fn9058(m, e)
	a = m.M
r:
	goto e
q:
	if e == 0 {
		goto r
	}
	goto c
	goto c
}
func Fn27461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, x, c, W, X, Y, g, f, Z, d, y, e, h, aa, ab, ac i
	var ad, k, z, A, C, ae, l, D, af, E, F, G, ag, n, H, ah i
	var K, L, N, ai, o, O, aj, P, q, r, Q, s, ak, R, al, am i
	var an, t, S, ao, ap, aq, ar, w, T, as, at, au, av i
	var aw, ax, ay, U, az j
	_, _ = aq, au
	V = m.G0
	x = 32
	c = V - x
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l3
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 97, 1))))
	if X != 1 {
		U = 0
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 36, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = 0
	*I(p.Add(a, v(u(c))+20)) = c + 24
	f = c + 20
	Z = m.G0
	d = Z - 32
	m.G0 = d
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if y == 28 {
		s = g
		goto c
	}
	e = g
	h = y
e:
	switch h&255 + -13 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	case 12:
		goto k
	case 13:
		goto l
	case 14:
		goto m
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		q = 96
		goto d
	case 19:
		goto n
	case 22:
		goto o
	case 29:
		goto b
	}
a:
	m.G0 = d + 32
	ay = *J(p.Add(a, v(u(c))+24))
	U = ay
g:
	*J(p.Add(a, v(u(c))+8)) = U
	al = Fn27462(m, l1, l2, c+16, l0+40, l0+44, l0+28, l0+x, l0+76, l0+64, l0+80, l0+56, l0+60, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto p
	}
	w = *I(p.Add(a, v(u(c))+16))
	T = 0
	*I(p.Add(a, v(u(c))+16)) = T
	if w == T {
		goto q
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, w)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto f
	}
q:
	m.G0 = c + 32
	return al
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	*I(p.Add(a, v(u(d))+4)) = d + 8
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))) = b(ak)
	*I(p.Add(a, v(u(d))+24)) = d + 31
	*I(p.Add(a, v(u(d))+20)) = d + 4
	Fn13914(m, s, d+20)
	a = m.M
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	ax = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, u(R))) = aw | ax
	goto a
r:
	s = r
	goto c
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+q)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if Q != 28 {
		e = r
		h = Q
		goto e
	}
	goto r
b:
	q = 100
	goto d
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	if N == 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(L))+4))
	o = ai
	O = N << 2
s:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn13960(m, aj, f)
	a = m.M
	P = O + -4
	if P != 0 {
		o = o + 4
		O = P
		goto s
	}
	goto a
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if G == 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(F))+4))
	n = ag
	H = G << 2
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn13960(m, ah, f)
	a = m.M
	K = H + -4
	if K != 0 {
		n = n + 4
		H = K
		goto t
	}
	goto a
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(A))+4))
	l = ae
	D = C << 2
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn13960(m, af, f)
	a = m.M
	E = D + -4
	if E != 0 {
		l = l + 4
		D = E
		goto u
	}
	goto a
o:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z != 28 {
		e = k
		h = z
		goto e
	}
	s = k
	goto c
n:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn13960(m, ad, f)
	a = m.M
	q = 108
	goto d
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn13960(m, ac, f)
	a = m.M
	goto b
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn13960(m, ab, f)
	a = m.M
	goto b
k:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	Fn13960(m, aa, f)
	a = m.M
	goto b
p:
	an = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	S = 0
	*I(p.Add(a, v(u(c))+16)) = S
	if t == S {
		goto v
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, t)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
v:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
f:
	return 0
}
func Fn27669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ae u
	a := m.M
	var af, J, ag, ah, c, t, l, K, n, w, ai, e, L, N, aj, ak i
	var o, O, x, al, f, P, Q, am, y, an, d, g, z, q, R, S i
	var h, T, ao, r, V, A, ap, W, aq, X, Y, ar, as, at, au, C i
	var Z, D, aa, E, F, av, aw, ab, s, j, ax, ac, G, ad, H, ay i
	var az i
	_, _, _, _, _, _, _ = ag, ai, al, ap, ar, at, az
	af = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	ag = Fn9563(m, J+4, af)
	a = m.M
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(ah)
	c = 0
	t = *I(p.Add(a, base.MemoryEA(m, 18381844, 4, 4)))
	if t == c {
		goto a
	}
	l = 18381848
	K = l
	n = t
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	ai = base.B2i32(w < c)
	if w < c {
		goto g
	}
	e = n
h:
	if w < c {
		goto i
	}
	L = 0
j:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n+L)), 0, 4)))
	if N != 0 {
		K = e
		n = N
		goto f
	}
	if e != l {
		goto k
	}
l:
	o = t
	O = l
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	al = base.B2i32(x < c)
	if x < c {
		goto n
	}
	f = o
o:
	if x < c {
		goto p
	}
	P = 0
q:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o+P)), 0, 4)))
	if Q != 0 {
		o = Q
		O = f
		goto m
	}
	if f == l {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if c < am {
		goto a
	}
	y = f + 24
c:
	an = *I(p.Add(a, k[4]))
	d = y
	g = an
d:
	z = 18382896
	if g == 0 {
		r = z
		goto b
	}
	q = g
	R = 18381848
r:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	if S < 0 {
		goto s
	}
	h = q
t:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(S)>>29)&4)), 0, 4)))
	if T != 0 {
		q = T
		R = h
		goto r
	}
	if h == 18381848 {
		r = z
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if 0 < ao {
		r = z
		goto b
	}
	r = h + 24
b:
	if d == r {
		goto u
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if V == 0 {
		C = g
		goto v
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 7988, 4)))
	ap = 0
	W = *I(p.Add(a, k[5]))
	aq = *I(p.Add(a, k[6]))
	if W != 0 {
		goto w
	}
	X = aq
x:
	Y = A + 1860
	ar = Fn9546(m, Y)
	a = m.M
	as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A+1856, i(3336), 4)))))
	if as == 1 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[7]))), 3168, 4))) = X
y:
	at = Fn9550(m, Y)
	a = m.M
	au = *I(p.Add(a, k[4]))
	C = au
v:
	Z = *I(p.Add(a, v(u(d))+4))
	if Z == 0 {
		goto z
	}
	D = Z
A:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aa != 0 {
		D = aa
		goto A
	}
	d = D
	g = C
	goto d
a:
	y = 18382896
	goto c
g:
	e = K
	goto h
i:
	L = 4
	goto j
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if c < aj {
		goto l
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	y = ak
	goto c
n:
	f = O
	goto o
p:
	P = 4
	goto q
u:
	aw = 0
	ab = *I(p.Add(a, k[8]))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aw)
	s = ab + 4
B:
	ae++
	if ae&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = 0
	G = j & 2147483647
	if G == 1 {
		goto C
	}
	ad = j + -1
D:
	if G == 2147483647 {
		goto E
	}
	H = ad
F:
	ay = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4))), base.Ui32(j), base.Ui32(H)))
	if j != ay {
		goto B
	}
	if H != 0 {
		goto e
	}
	if ax != 0 {
		goto G
	}
	if -1 < j {
		goto e
	}
G:
	az = Fn9368(m, s, G)
	a = m.M
e:
	return 0
s:
	h = R
	goto t
w:
	X = W
	goto x
z:
	E = d
H:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if base.B2i32(E == av) == 0 {
		E = F
		goto H
	}
	d = F
	g = C
	goto d
C:
	ad = ac
	goto D
E:
	H = ac
	goto F
}
func Fn27784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, G, H, K, d i
	var L, N j
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1952, 1))))
	if g != 1 {
		d = e
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	if L == 1 {
		d = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	c = Fn9646(m, b+20, 9359917)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 825, 1))))
	if n&128 != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l1))+v(k[9])))
	Fn15659(m, b+18, o, 859149, 22)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 1))))
	if r != 0 {
		goto c
	}
	s = *I(p.Add(a, v(u(l1))+v(k[9])))
	Fn15659(m, b+16, s, 859068, 23)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	E = i(*B(p.Add(a, v(u(b))+16)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, u(c)))
	H = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	if E&1 != 0 {
		d = e
		goto a
	}
	*I(p.Add(a, u(b))) = 858976
	Fn52178(m, 1227, 0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 32
	return d
b:
	return 0
c:
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		d = e
		goto a
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
	d = e
	goto a
d:
	w = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto f
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
}
func Fn28119(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, n, b, o, q, r, s, t, e, w, x, f, y, z i
	var g, A, C, h, D, c, E, j, F i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 464, 4)))
	d = l << 1
	if d == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	base.MemoryFill(m, n, i(0), d)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 4))) = l0 + 260
	*I(p.Add(a, v(u(l0))+340)) = l0 + 244
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1706, 1))))
	if o&1 == 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 152, 4)))
	m.T0[r].(func(*base.Module, i))(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
a:
	t = *I(p.Add(a, v(u(l0))+328))
	e = i(u(t+31)>>3) & 536870908
	if e == 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+324))
	base.MemoryFill(m, w, i(0), e)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 4))) = l0 + 324
	x = *I(p.Add(a, v(u(l0))+280))
	f = i(u(x+31)>>3) & 536870908
	if f == 0 {
		goto f
	}
	y = *I(p.Add(a, v(u(l0))+276))
	base.MemoryFill(m, y, i(0), f)
f:
	z = *I(p.Add(a, v(u(l0))+312))
	g = i(u(z+31)>>3) & 536870908
	if g == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+308))
	base.MemoryFill(m, A, i(0), g)
g:
	C = *I(p.Add(a, v(u(l0))+352))
	h = i(u(C+31)>>3) & 536870908
	if h == 0 {
		goto h
	}
	D = *I(p.Add(a, v(u(l0))+348))
	base.MemoryFill(m, D, i(0), h)
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	if c == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = i(u(E+31)>>3) & 536870908
	if j == 0 {
		goto b
	}
	F = *I(p.Add(a, u(c)))
	base.MemoryFill(m, F, i(0), j)
b:
	return
d:
	return
}
func Fn28191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, o, q, E, e, F, G, K, c, L, f, N, O, g, P, Q i
	var h, r, R, S, k, s, t, d, w, l, T, x, U, y, V, z i
	var A, W, X, n i
	var C j
	D = m.G0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1824, 4)))
	if o != 0 {
		y = o
		goto d
	}
	q = l0 + 1724
	E = *I(p.Add(a, v(u(l0))+1732))
	e = *I(p.Add(a, v(u(l0))+1728))
	if u(E-e) < 16 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+1728)) = e + 16
	c = e
f:
	if c == 0 {
		goto g
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = C
g:
	L = *I(p.Add(a, v(u(l0))+1732))
	f = *I(p.Add(a, v(u(l0))+1728))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 464, 4)))
	g = (O + 7) & -8
	if u(L-f) < u(g) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+1728)) = f + g
	h = f
i:
	r = 1
	if c == 0 {
		n = r
		goto b
	}
	if h == 0 {
		n = r
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 364, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = S
	k = *I(p.Add(a, v(u(c))+4))
	s = 7
	t = k + s
	d = i(-2) << (uint(t&s) % 32)
	w = *I(p.Add(a, u(c)))
	if k != 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = w
k:
	*I(p.Add(a, v(u(c))+8)) = 0
	*B(p.Add(a, v(u(c))+11)) = b(d)
a:
	T = *I(p.Add(a, v(u(c))+4))
	x = i(u(T+31)>>3) & 536870908
	if x == 0 {
		goto l
	}
	U = *I(p.Add(a, u(c)))
	base.MemoryFill(m, U, i(0), x)
l:
	*I(p.Add(a, v(u(l0))+1824)) = c
	y = c
d:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 2))))
	A = V + i(u(z)>>3)
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	X = i(j(W) | j(i(1)<<(uint(z&7)%32)))
	*B(p.Add(a, u(A))) = b(X)
	n = 0
b:
	return n
e:
	F = Fn52150(m, q, 16)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		c = F
		goto f
	}
	m.ExcPending = 0
	m.G0 = D
	Fn8954(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
h:
	P = Fn52150(m, q, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	h = P
	goto i
j:
	l = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = w + i(u(k+31)>>(uint(l)%32))&536870908 + -4
	switch i(u(t)>>(uint(l)%32)) & l {
	default:
		goto k
	case 1:
		goto m
	case 2:
		goto n
	case 3:
	}
	*I(p.Add(a, v(u(c))+8)) = -16777216
	*B(p.Add(a, v(u(c))+10)) = b(d)
	goto a
n:
	*I(p.Add(a, v(u(c))+8)) = -256
	*B(p.Add(a, v(u(c))+9)) = b(d)
	goto a
m:
	*I(p.Add(a, v(u(c))+8)) = -1
	*B(p.Add(a, v(u(c))+8)) = b(d)
	goto a
}
func Fn28861(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, x, y, o, d, z, q, r, s, c, e, A, B, C, D i
	var E, F, G, H, J, t, f, w, g, h, K, k, L, N, l i
	var O j
	n = m.G0
	b = Fn52206(m, 24, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	if b == 0 {
		goto b
	}
	o = 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = b + o
	*I(p.Add(a, u(b))) = 10836904
	d = 0
	*I(p.Add(a, v(u(b))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	*I(p.Add(a, v(u(b))+12)) = d
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(b))+16)) = z
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = l0 + o
	if q == r {
		l = b
		goto c
	}
	s = b + 8
	c = q
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if e == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	E = Fn28845(m, b, c+16, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	if E != 0 {
		goto d
	}
	t = *I(p.Add(a, v(u(c))+4))
	if t == 0 {
		goto h
	}
	f = t
i:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w != 0 {
		f = w
		goto i
	}
	k = f
j:
	if k != r {
		c = k
		goto g
	}
	l = b
c:
	return l
f:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	l = 0
	goto c
d:
	L = *I(p.Add(a, v(u(b))+12))
	Fn15689(m, s, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	goto b
e:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn15689(m, s, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
h:
	g = c
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != K {
		g = h
		goto k
	}
	k = h
	goto j
}
func Fn29117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, l, h, d, n, o, q, r, s, t, e, f, w, x, y i
	var z, A, C, D, j, E, F, G, k, H i
	_, _, _, _ = s, t, w, F
	c = l4
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+116)) = c
	l = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 138, 1))) = b(l)
	h = 397052
	*I(p.Add(a, v(u(l0))+128)) = h
	d = l0 + 28
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i, i, i, i))(m, l1, d, l0, l3, g, h, 514082, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(6288), 4)))))
	if r != 0 {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	s = Fn9520(m, d, l0, 0)
	a = m.M
b:
	e = 0
	*B(p.Add(a, v(u(l0))+138)) = b(e)
	*I(p.Add(a, v(u(l0))+112)) = c
	f = 397052
	*I(p.Add(a, v(u(l0))+124)) = f
	*B(p.Add(a, v(u(l0))+136)) = b(e)
	*I(p.Add(a, v(u(l0))+116)) = c
	*I(p.Add(a, v(u(l0))+128)) = f
	w = Fn9550(m, l0)
	a = m.M
	x = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	m.T0[y].(func(*base.Module, i, i, i, i, i))(m, l1, e, f, 514082, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 397052
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(A))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(c))
	C = 1
	base.AtomicStore32_8(m, l0, i(137), C)
	D = i(*B(p.Add(a, u(l0))))
	if D&15 != 0 {
		goto d
	}
	j = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(j), base.Ui32(i(10))))
	if E == j {
		goto e
	}
d:
	F = Fn9547(m, l0, 0)
	a = m.M
e:
	G = 9359917
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(132), 4))), u(G))
	k = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4))), u(k))
	base.AtomicStore32_8(m, l0, i(137), k)
	H = 1
	*B(p.Add(a, v(u(l0))+136)) = b(H)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+124)) = 397052
	return
a:
	return
c:
	t = Fn9520(m, d, l0, l2)
	a = m.M
	goto b
}
func Fn29616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, g, G, H, h, j, J, K, k, l i
	var n, o, q, r, s, L, t, w, x, y, N, z, A, B, e, f d
	var c, O, C, E, P, Q, R, S, T, U, V d
	F = m.G0
	b = F - 32
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(base.F64_mul(q, q), base.F64_mul(r, r))
	s = d(1)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	t = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(L, d(1e+06))))
	w = base.F64_add(t, t)
	if base.F64_gt(w, s) != 0 {
		goto b
	}
	x = w
c:
	*D(p.Add(a, v(u(b))+8)) = x
	y = d(1)
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	z = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(N, d(1e+06))))
	A = base.F64_add(z, z)
	if base.F64_gt(A, y) != 0 {
		goto d
	}
	B = A
e:
	*D(p.Add(a, u(b))) = B
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_lt(f, e) != 0 {
		goto f
	}
	c = f
g:
	if base.F64_le(c, d(0)) != 0 {
		g = 1
		goto h
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	C = d(5)
	E = d(1)
	P = *D(p.Add(a, u(b)))
	g = base.F64_gt(base.F64_add(base.F64_mul(O, C), base.F64_sub(E, base.F64_div(f, c))), base.F64_add(base.F64_mul(P, C), base.F64_sub(E, base.F64_div(e, c))))
h:
	if g == 0 {
		goto i
	}
	Fn29621(m, l0, l1, l2, l0, l0+8, l0+32)
	a = m.M
j:
	Q = *D(p.Add(a, v(u(l0))+40))
	if base.F64_lt(base.F64_abs(Q), d(0.001)) == 0 {
		goto a
	}
	R = *D(p.Add(a, v(u(l0))+64))
	if base.F64_lt(base.F64_abs(R), d(0.001)) == 0 {
		goto a
	}
	G = Fn29622(m, l1, l2)
	a = m.M
	if G != 0 {
		h = l2
		goto k
	}
	H = Fn29623(m, l1, l2)
	a = m.M
	if H == 0 {
		goto l
	}
	h = l2 + 4
k:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = T
l:
	J = Fn29622(m, l1, l3)
	a = m.M
	if J != 0 {
		k = l3
		goto m
	}
	K = Fn29623(m, l1, l3)
	a = m.M
	if K == 0 {
		goto a
	}
	k = l3 + 4
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = V
a:
	m.G0 = b + 32
	return
b:
	x = s
	goto c
d:
	B = y
	goto e
i:
	Fn29621(m, l0, l1, l3, l0+16, l0+24, l0+56)
	a = m.M
	goto j
f:
	c = e
	goto g
}
func Fn29692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn29685(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn29685(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn29685(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn29685(m, h, a)
	s = ai
	goto e
}
func Fn29727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 100
	C = b + 260
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 100
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 100
	P = c + 260
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 100
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn29723(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn29723(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn29723(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn29723(m, h, a)
	s = ai
	goto e
}
func Fn29772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, b, E, F, G, q, k, H, I, r, ab, c, ac, ad, s, K i
	var L, n, N, ae, e, af, ag, O, P, t, w, h, x, y, z, Q i
	var R, S, A, l, T, U, B, ah, f, ai, aj, C, V, W, o, X i
	var ak, g, al, am, Y, Z i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC d
	var aD, aE, aF, aG, aH, aI j
	aa = m.G0
	b = aa - 16
	m.G0 = b
	if l2 < 2 {
		goto a
	}
	E = i(u(l2+-2) >> 1)
	F = l3 - l0
	if E < F>>4 {
		goto a
	}
	G = F >> 3
	q = G + 1
	k = l0 + q<<4
	H = G + 2
	if l2 <= H {
		n = k
		N = q
		goto b
	}
	I = 16
	r = k + I
	ab = m.G0
	c = ab - I
	m.G0 = c
	an = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*D(p.Add(a, u(c))) = ao
	ac = Fn29370(m, c+8, c)
	a = m.M
	if ac == 0 {
		goto c
	}
	ad = Fn29770(m, k, r)
	a = m.M
	s = ad
d:
	m.G0 = c + 16
	if s != 0 {
		goto e
	}
	K = k
f:
	if s != 0 {
		goto g
	}
	L = q
h:
	n = K
	N = L
b:
	ae = m.G0
	e = ae - 16
	m.G0 = e
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = ar
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, u(e))) = as
	af = Fn29370(m, e+8, e)
	a = m.M
	if af == 0 {
		goto i
	}
	ag = Fn29770(m, n, l3)
	a = m.M
	O = ag
j:
	m.G0 = e + 16
	if O != 0 {
		goto a
	}
	P = 8
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l3+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8))) = aD
	aE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aE
	w = l3
	x = n
	z = N
	t = w
	h = x
	y = z
k:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = aF
	Q = 8
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(h+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+Q)), 0, 8))) = aG
	if E < y {
		goto l
	}
	R = 1
	S = y << (uint(R) % 32)
	A = S | R
	l = l0 + A<<4
	T = S + 2
	if l2 <= T {
		o = l
		X = A
		goto m
	}
	U = 16
	B = l + U
	ah = m.G0
	f = ah - U
	m.G0 = f
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = av
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*D(p.Add(a, u(f))) = aw
	ai = Fn29370(m, f+8, f)
	a = m.M
	if ai == 0 {
		goto n
	}
	aj = Fn29770(m, l, B)
	a = m.M
	C = aj
o:
	m.G0 = f + 16
	if C != 0 {
		goto p
	}
	V = l
q:
	if C != 0 {
		goto r
	}
	W = A
s:
	o = V
	X = W
m:
	ak = m.G0
	g = ak - 16
	m.G0 = g
	az = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = az
	aA = *D(p.Add(a, u(b)))
	*D(p.Add(a, u(g))) = aA
	al = Fn29370(m, g+8, g)
	a = m.M
	if al == 0 {
		goto t
	}
	am = Fn29770(m, o, b)
	a = m.M
	Y = am
u:
	m.G0 = g + 16
	if Y == 0 {
		w = h
		x = o
		z = X
		t = w
		h = x
		y = z
		goto k
	}
l:
	aH = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(h))) = aH
	Z = 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(b+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+Z)), 0, 8))) = aI
a:
	m.G0 = b + 16
	return
c:
	ap = *D(p.Add(a, v(u(c))+8))
	aq = *D(p.Add(a, u(c)))
	s = base.F64_lt(ap, aq)
	goto d
e:
	K = r
	goto f
g:
	L = H
	goto h
i:
	at = *D(p.Add(a, v(u(e))+8))
	au = *D(p.Add(a, u(e)))
	O = base.F64_lt(at, au)
	goto j
n:
	ax = *D(p.Add(a, v(u(f))+8))
	ay = *D(p.Add(a, u(f)))
	C = base.F64_lt(ax, ay)
	goto o
p:
	V = B
	goto q
r:
	W = T
	goto s
t:
	aB = *D(p.Add(a, v(u(g))+8))
	aC = *D(p.Add(a, u(g)))
	Y = base.F64_lt(aB, aC)
	goto u
}
func Fn30131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn30126(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn30126(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn30126(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn30126(m, h, a)
	s = ai
	goto e
}
func Fn30165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 100
	C = b + 260
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 100
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 100
	P = c + 260
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 100
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn30161(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn30161(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn30161(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn30161(m, h, a)
	s = ai
	goto e
}
func Fn30214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, s, t, w, f, d, x, y, z, R, A, B, g, C, S i
	var T, D, h, k, c, l, n, o, E, F, G, q, e, H, I, K i
	var U, L, N, r, O, V, W, P i
	var X, Y, Z, aa, ab, ac j
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l2 < 2 {
		goto b
	}
	s = i(u(l2+-2) >> 1)
	t = l3 - l0
	if s < t>>4 {
		goto b
	}
	w = t >> 3
	f = w + 1
	d = l0 + f<<4
	x = w + 2
	if l2 <= x {
		g = d
		C = f
		goto c
	}
	y = d + 16
	z = Fn30197(m, d, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	A = d
e:
	if z != 0 {
		goto f
	}
	B = f
g:
	g = A
	C = B
c:
	S = Fn30197(m, g, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	D = 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Y
	k = l3
	l = g
	o = C
	h = k
	c = l
	n = o
h:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Z
	E = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 8))) = aa
	if s < n {
		goto i
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	e = l0 + q<<4
	H = G + 2
	if l2 <= H {
		r = e
		O = q
		goto j
	}
	I = e + 16
	K = Fn30197(m, e, I)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	L = e
l:
	if K != 0 {
		goto m
	}
	N = q
n:
	r = L
	O = N
j:
	V = Fn30197(m, r, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		k = c
		l = r
		o = O
		h = k
		c = l
		n = o
		goto h
	}
i:
	ab = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(c))) = ab
	P = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ac
b:
	m.G0 = b + 16
	return
a:
	return
d:
	A = y
	goto e
f:
	B = x
	goto g
k:
	L = I
	goto l
m:
	N = H
	goto n
}
func Fn30321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 144
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*144
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 144
	B = b + 36
	C = b + 180
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(144))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(144))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*144
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 144
	O = c + 36
	P = c + 180
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(144))
a:
	m.G0 = a + 144
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn30315(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn30315(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn30315(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn30315(m, h, a)
	s = ai
	goto e
}
func Fn30352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 144
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*144
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 144
	B = b + 92
	C = b + 236
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 92
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(144))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(144))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*144
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 144
	O = c + 92
	P = c + 236
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 92
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(144))
a:
	m.G0 = a + 144
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn30348(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn30348(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn30348(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn30348(m, h, a)
	s = ai
	goto e
}
func Fn30767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn30761(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn30761(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn30761(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn30761(m, h, a)
	s = ai
	goto e
}
func Fn30949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, g, G, H, h, j, J, K, k, l i
	var n, o, q, r, s, L, t, w, x, y, N, z, A, B, e, f d
	var c, O, C, E, P, Q, R, S, T, U, V d
	F = m.G0
	b = F - 32
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = base.F64_add(base.F64_mul(n, n), base.F64_mul(o, o))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*D(p.Add(a, v(u(b))+16)) = base.F64_add(base.F64_mul(q, q), base.F64_mul(r, r))
	s = d(1)
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	t = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(L, d(1e+06))))
	w = base.F64_add(t, t)
	if base.F64_gt(w, s) != 0 {
		goto b
	}
	x = w
c:
	*D(p.Add(a, v(u(b))+8)) = x
	y = d(1)
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8)))
	z = base.F64_abs(base.F64_sub(d(0.5), base.F64_div(N, d(1e+06))))
	A = base.F64_add(z, z)
	if base.F64_gt(A, y) != 0 {
		goto d
	}
	B = A
e:
	*D(p.Add(a, u(b))) = B
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	if base.F64_lt(f, e) != 0 {
		goto f
	}
	c = f
g:
	if base.F64_le(c, d(0)) != 0 {
		g = 1
		goto h
	}
	O = *D(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8)))
	C = d(5)
	E = d(1)
	P = *D(p.Add(a, u(b)))
	g = base.F64_gt(base.F64_add(base.F64_mul(O, C), base.F64_sub(E, base.F64_div(f, c))), base.F64_add(base.F64_mul(P, C), base.F64_sub(E, base.F64_div(e, c))))
h:
	if g == 0 {
		goto i
	}
	Fn30953(m, l0, l1, l2, l0, l0+8, l0+32)
	a = m.M
j:
	Q = *D(p.Add(a, v(u(l0))+40))
	if base.F64_lt(base.F64_abs(Q), d(0.001)) == 0 {
		goto a
	}
	R = *D(p.Add(a, v(u(l0))+64))
	if base.F64_lt(base.F64_abs(R), d(0.001)) == 0 {
		goto a
	}
	G = Fn30954(m, l1, l2)
	a = m.M
	if G != 0 {
		h = l2
		goto k
	}
	H = Fn30955(m, l1, l2)
	a = m.M
	if H == 0 {
		goto l
	}
	h = l2 + 4
k:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = S
	T = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = T
l:
	J = Fn30954(m, l1, l3)
	a = m.M
	if J != 0 {
		k = l3
		goto m
	}
	K = Fn30955(m, l1, l3)
	a = m.M
	if K == 0 {
		goto a
	}
	k = l3 + 4
m:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = V
a:
	m.G0 = b + 32
	return
b:
	x = s
	goto c
d:
	B = y
	goto e
i:
	Fn30953(m, l0, l1, l3, l0+16, l0+24, l0+56)
	a = m.M
	goto j
f:
	c = e
	goto g
}
func Fn31013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, h, d, w, ai, k, aj, ak, e, x, y, z, al, A i
	var B, C, D, am, E, F, G, H, l, n, K, an, o, ao, ap, f i
	var L, N, O, aq, P, Q, R, S, ar, T, U, V, W, X, Y, as i
	var at, au, q, Z, r, s, av, aa, aw, ab, g, c, ac, ad i
	var t, ae, ax, ay, az, af j
	ag = m.G0
	b = ag - 16
	m.G0 = b
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	ah = base.I32_div_s(l3+-2, i(2))
	h = 0
	ae = t
d:
	d = b + 8
	w = h + 1
	if w == 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = base.I32_div_s(ai-aj, i(168))
	e = ak + w
	if e < 1 {
		goto f
	}
	x = 24
	y = base.I32_div_u_s(e, x)
	z = k + y<<2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	E = al + (e-y*x)*168
	F = z
g:
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(d))) = F
e:
	G = 1
	H = h << (uint(G) % 32)
	l = base.I32_wrap_i64(j(v(ae) >> 32))
	n = H + 2
	if l3 <= n {
		goto h
	}
	ax = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ax
	K = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, u(b)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ap = base.I32_div_s(an-ao, i(168))
	f = ap + 1
	if f < 1 {
		goto i
	}
	L = 24
	N = base.I32_div_u_s(f, L)
	O = o + N<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	T = aq + (f-N*L)*168
	U = O
j:
	*I(p.Add(a, v(u(b))+4)) = T
	*I(p.Add(a, u(b))) = U
	V = *I(p.Add(a, v(u(b))+4))
	W = 44
	X = K + W
	Y = V + W
	as = Fn29683(m, X, Y)
	a = m.M
	if as == 0 {
		goto k
	}
	q = 1
a:
	Z = *I(p.Add(a, v(u(b))+12))
	if q == 0 {
		ab = Z
		goto b
	}
	r = Z + 168
	*I(p.Add(a, v(u(b))+12)) = r
	s = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r-av != 4032 {
		g = n
		c = r
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = s + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = aa
	g = n
	c = aa
c:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ay
	ac = 16
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+ac)), 0, 8))) = az
	ad = 24
	base.MemoryCopy(m, l+ad, c+ad, i(144))
	af = *J(p.Add(a, v(u(b))+8))
	if g <= ah {
		h = g
		ae = af
		goto d
	}
	*J(p.Add(a, u(l0))) = af
	m.G0 = b + 16
	return
f:
	A = 23 - e
	B = 24
	C = base.I32_div_u_s(A, B)
	D = k - C<<2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = (C*B-A)*168 + am + 3864
	F = D
	goto g
b:
	g = H | G
	c = ab
	goto c
h:
	aw = *I(p.Add(a, v(u(b))+12))
	ab = aw
	goto b
i:
	P = 23 - f
	Q = 24
	R = base.I32_div_u_s(P, Q)
	S = o - R<<2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = (R*Q-P)*168 + ar + 3864
	U = S
	goto j
k:
	at = Fn29684(m, X, Y)
	a = m.M
	if at == 0 {
		q = 0
		goto a
	}
	au = Fn31003(m, K, V)
	a = m.M
	q = au
	goto a
}
func Fn32804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var W, t, a, v, w, x, y, j, b, z, A, B, C, X, Y, Z i
	var d, D, E, e, F, G, H, I, aa, ab, ac, k, J, l, f, n i
	var o, q, K, L, r, c, M, N, O, P, ad, ae, af, g, Q, R i
	var h, S, T, U, V, ag, ah, ai, s i
	W = m.G0
	t = 160
	a = W - t
	m.G0 = a
	v = base.I32_div_s(l3-l0, t)
	if l2 < 2 {
		goto a
	}
	w = i(u(l2+-2) >> 1)
	if w < v {
		goto a
	}
	x = 1
	y = v << (uint(x) % 32)
	j = y | x
	b = l0 + j*160
	z = y + 2
	if l2 <= z {
		e = b
		F = j
		goto f
	}
	A = b + 160
	B = b + 36
	C = b + 196
	X = Fn29683(m, B, C)
	if X == 0 {
		goto g
	}
	d = 1
b:
	if d != 0 {
		goto h
	}
	D = b
i:
	if d != 0 {
		goto j
	}
	E = j
k:
	e = D
	F = E
f:
	G = 36
	H = e + G
	I = l3 + G
	aa = Fn29683(m, H, I)
	if aa == 0 {
		goto l
	}
	k = 1
c:
	if k != 0 {
		goto a
	}
	base.MemoryCopy(m, a, l3, i(160))
	l = l3
	n = e
	q = F
	J = l
	f = n
	o = q
m:
	base.MemoryCopy(m, J, f, i(160))
	if w < o {
		goto n
	}
	K = 1
	L = o << (uint(K) % 32)
	r = L | K
	c = l0 + r*160
	M = L + 2
	if l2 <= M {
		h = c
		S = r
		goto o
	}
	N = c + 160
	O = c + 36
	P = c + 196
	ad = Fn29683(m, O, P)
	if ad == 0 {
		goto p
	}
	g = 1
d:
	if g != 0 {
		goto q
	}
	Q = c
r:
	if g != 0 {
		goto s
	}
	R = r
t:
	h = Q
	S = R
o:
	T = 36
	U = h + T
	V = a + T
	ag = Fn29683(m, U, V)
	if ag == 0 {
		goto u
	}
	s = 1
e:
	if s == 0 {
		l = f
		n = h
		q = S
		J = l
		f = n
		o = q
		goto m
	}
n:
	base.MemoryCopy(m, f, a, i(160))
a:
	m.G0 = a + 160
	return
g:
	Y = Fn29684(m, B, C)
	if Y == 0 {
		d = 0
		goto b
	}
	Z = Fn32798(m, b, A)
	d = Z
	goto b
h:
	D = A
	goto i
j:
	E = z
	goto k
l:
	ab = Fn29684(m, H, I)
	if ab == 0 {
		k = 0
		goto c
	}
	ac = Fn32798(m, e, l3)
	k = ac
	goto c
p:
	ae = Fn29684(m, O, P)
	if ae == 0 {
		g = 0
		goto d
	}
	af = Fn32798(m, c, N)
	g = af
	goto d
q:
	Q = N
	goto r
s:
	R = M
	goto t
u:
	ah = Fn29684(m, U, V)
	if ah == 0 {
		s = 0
		goto e
	}
	ai = Fn32798(m, h, a)
	s = ai
	goto e
}
func Fn33045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ag, b, ah, h, d, w, ai, k, aj, ak, e, x, y, z, al, A i
	var B, C, D, am, E, F, G, H, l, n, K, an, o, ao, ap, f i
	var L, N, O, aq, P, Q, R, S, ar, T, U, V, W, X, Y, as i
	var at, au, q, Z, r, s, av, aa, aw, ab, g, c, ac, ad i
	var t, ae, ax, ay, az, af j
	ag = m.G0
	b = ag - 16
	m.G0 = b
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
	ah = base.I32_div_s(l3+-2, i(2))
	h = 0
	ae = t
d:
	d = b + 8
	w = h + 1
	if w == 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ak = base.I32_div_s(ai-aj, i(168))
	e = ak + w
	if e < 1 {
		goto f
	}
	x = 24
	y = base.I32_div_u_s(e, x)
	z = k + y<<2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	E = al + (e-y*x)*168
	F = z
g:
	*I(p.Add(a, v(u(d))+4)) = E
	*I(p.Add(a, u(d))) = F
e:
	G = 1
	H = h << (uint(G) % 32)
	l = base.I32_wrap_i64(j(v(ae) >> 32))
	n = H + 2
	if l3 <= n {
		goto h
	}
	ax = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ax
	K = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, u(b)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ap = base.I32_div_s(an-ao, i(168))
	f = ap + 1
	if f < 1 {
		goto i
	}
	L = 24
	N = base.I32_div_u_s(f, L)
	O = o + N<<2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	T = aq + (f-N*L)*168
	U = O
j:
	*I(p.Add(a, v(u(b))+4)) = T
	*I(p.Add(a, u(b))) = U
	V = *I(p.Add(a, v(u(b))+4))
	W = 44
	X = K + W
	Y = V + W
	as = Fn29683(m, X, Y)
	a = m.M
	if as == 0 {
		goto k
	}
	q = 1
a:
	Z = *I(p.Add(a, v(u(b))+12))
	if q == 0 {
		ab = Z
		goto b
	}
	r = Z + 168
	*I(p.Add(a, v(u(b))+12)) = r
	s = *I(p.Add(a, v(u(b))+8))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if r-av != 4032 {
		g = n
		c = r
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = s + 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = aa
	g = n
	c = aa
c:
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = ay
	ac = 16
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+ac)), 0, 8))) = az
	ad = 24
	base.MemoryCopy(m, l+ad, c+ad, i(144))
	af = *J(p.Add(a, v(u(b))+8))
	if g <= ah {
		h = g
		ae = af
		goto d
	}
	*J(p.Add(a, u(l0))) = af
	m.G0 = b + 16
	return
f:
	A = 23 - e
	B = 24
	C = base.I32_div_u_s(A, B)
	D = k - C<<2
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = (C*B-A)*168 + am + 3864
	F = D
	goto g
b:
	g = H | G
	c = ab
	goto c
h:
	aw = *I(p.Add(a, v(u(b))+12))
	ab = aw
	goto b
i:
	P = 23 - f
	Q = 24
	R = base.I32_div_u_s(P, Q)
	S = o - R<<2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	T = (R*Q-P)*168 + ar + 3864
	U = S
	goto j
k:
	at = Fn29684(m, X, Y)
	a = m.M
	if at == 0 {
		q = 0
		goto a
	}
	au = Fn33035(m, K, V)
	a = m.M
	q = au
	goto a
}
func Fn34967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, e, c, r, f, g, A, h, s, j, k, B, C, D, E, b i
	var F, t, w, l, n, G, o, x, q, d, y, H, J, K, L, N i
	var O, P, Q i
	z = m.G0
	e = z - 32
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, u(l0)))
	f = c - r
	g = f >> 2
	if u(l1) <= u(g) {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = l1 - g
	if u((A-c)>>2) < u(h) {
		goto d
	}
	s = 2
	j = c
	k = l1<<(uint(s)%32) - f
e:
	if k == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 0
	j = j + 4
	k = k + -4
	goto e
a:
	m.G0 = e + 32
	return
g:
	Fn35105(m, b)
	a = m.M
	Q = *I(p.Add(a, u(b)))
	Fn9058(m, Q)
	a = m.M
	goto a
c:
	if u(g) <= u(l1) {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = r + l1<<2
	goto a
d:
	B = Fn35099(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+4))
	E = *I(p.Add(a, u(l0)))
	b = Fn35100(m, e+12, B, (D-E)>>2, l0+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	w = 2
	l = l1<<(uint(w)%32) - f
	n = t
h:
	if l == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	l = l + -4
	n = n + 4
	goto h
f:
	*I(p.Add(a, v(u(l0))+4)) = c + h<<(uint(s)%32)
	goto a
b:
	return
i:
	*I(p.Add(a, v(u(b))+8)) = t + h<<(uint(w)%32)
	G = *I(p.Add(a, v(u(b))+4))
	o = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, v(u(l0))+4))
	q = G + (o - x)
	d = 0
j:
	y = o + d
	if y != x {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 4))) = H
		d = d + 4
		goto j
	}
	*I(p.Add(a, v(u(b))+4)) = q
	*I(p.Add(a, v(u(l0))+4)) = o
	J = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = q
	*I(p.Add(a, v(u(b))+4)) = J
	K = *I(p.Add(a, v(u(l0))+4))
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(l0))+4)) = L
	*I(p.Add(a, v(u(b))+8)) = K
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+8)) = O
	*I(p.Add(a, v(u(b))+12)) = N
	P = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, u(b))) = P
	goto g
}
func Fn35149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, g, o, q, d, r, s, t, h, k, w, x, y i
	var e, f j
	l = 0
	n = m.G0
	c = n - 128
	m.G0 = c
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = e
	*J(p.Add(a, v(u(c))+80)) = e
	*I(p.Add(a, v(u(c))+64)) = 10841228
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = e
	*J(p.Add(a, v(u(c))+104)) = e
	g = 10841320
	*I(p.Add(a, v(u(c))+72)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(l)
	*I(p.Add(a, v(u(c))+96)) = g
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = o
b:
	if d == q {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if r != s {
		h = 0
		goto d
	}
	t = Fn31106(m, d+28)
	a = m.M
	h = t
d:
	if h != 0 {
		goto e
	}
	f = 9221120237041090560
	*J(p.Add(a, v(u(c))+32)) = f
	*J(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+8)) = 10841228
	*J(p.Add(a, v(u(c))+56)) = f
	*J(p.Add(a, v(u(c))+48)) = f
	k = 10841320
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+40)) = k
	Fn35165(m, d, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn35166(m, c+64, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	d = d + 44
	goto b
c:
	Fn35167(m, c+64, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = c + 128
		return
	}
a:
	return
}
func Fn36072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, t, w, h, x, k, y, z, A, C, E i
	var F, G, H, J, K, L, N, O, P, Q, e i
	var l, R, S, f, g d
	var T j
	_ = K
	n = m.G0
	c = n - 48
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	h = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(h)
	k = 0
	if h != 0 {
		e = k
		goto c
	}
	if l0 != 0 {
		goto e
	}
	l = d(0)
	f = l
	g = l
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = g
	*D(p.Add(a, v(u(c))+32)) = f
	*D(p.Add(a, v(u(c))+24)) = g
	*D(p.Add(a, v(u(c))+16)) = f
	*I(p.Add(a, v(u(c))+8)) = 10845168
	G = Fn36064(m, c+8, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(G)
	e = k
c:
	m.G0 = c + 48
	return e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(P)
	e = 0
	goto c
a:
	J = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	if J == 0 {
		goto h
	}
	m.ExcPending = 1
	goto b
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 116, 4)))
	R = m.T0[z].(func(*base.Module, i) d)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 120, 4)))
	S = m.T0[E].(func(*base.Module, i) d)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = R
	g = S
	goto f
h:
	m.G0 = c
	K = Fn9042(m, i(T))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn25233(m, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	e = 1
	goto c
g:
	return 0
}
func Fn36530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, l, o, q, r, s, d, t, e, w, x, y, z, A, f i
	var B, C, D, E, g, F, h, G, H, J, K, L, N, O, P, Q i
	var k, R, S, T, b i
	var U, V j
	_, _ = y, J
	n = m.G0
	c = n - 48
	m.G0 = c
	l = l2 + l3
	if l1 == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
e:
	d = Fn36531(m, c+8, l0, l1, l4, l2, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	e = Fn36532(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e == 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if P == Q {
		b = e
		goto b
	}
	k = e
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	b = 0
b:
	m.G0 = c + 48
	return b
f:
	f = 0
	B = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 108, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = f
		goto b
	}
	g = Fn36533(m, c+8, l0, l1, l4, l2, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	h = Fn36534(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	if h == 0 {
		b = f
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if N == O {
		b = h
		goto b
	}
	k = h
	goto h
a:
	return 0
c:
	x = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	if x != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	y = Fn9042(m, i(U))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = 0
	goto b
d:
	H = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	if H != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = c
	J = Fn9042(m, i(V))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = f
	goto b
}
func Fn38234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, d, y, z, A, B, n, b, C, o, D, E, aj, ak, F, G i
	var al, am, an, ao, ap, g, H, J, e, K, L, N, O, aq, ar, P i
	var Q, R, as, at, au, av, aw, j, S, q, k, r, s, t, T, U i
	var w, c, V, x, W, X, ax, ay, Y, Z, az, aA, aB, aC, aD, h i
	var aa, ab, f, ac, ad, ae, af, aE, aF, ag, ah, aG, aH, aI, aJ, aK i
	var l i
	ai = m.G0
	d = ai - 176
	m.G0 = d
	y = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto a
	}
	z = i(u(l1+-2) >> 1)
	if z < y {
		goto a
	}
	A = 1
	B = y << (uint(A) % 32)
	n = B | A
	b = l0 + n*168
	C = B + 2
	if l1 <= C {
		e = b
		K = n
		goto f
	}
	o = b + 168
	D = b + 36
	E = b + 204
	aj = Fn29683(m, D, E)
	a = m.M
	if aj == 0 {
		goto g
	}
	g = 1
b:
	if g != 0 {
		goto h
	}
	H = b
i:
	if g != 0 {
		goto j
	}
	J = n
k:
	e = H
	K = J
f:
	L = 36
	N = e + L
	O = l2 + L
	aq = Fn29683(m, N, O)
	a = m.M
	if aq == 0 {
		goto l
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l2, i(168))
	q = l2
	r = e
	t = K
	S = q
	k = r
	s = t
m:
	base.MemoryCopy(m, S, k, i(164))
	if z < s {
		goto n
	}
	T = 1
	U = s << (uint(T) % 32)
	w = U | T
	c = l0 + w*168
	V = U + 2
	if l1 <= V {
		f = c
		ac = w
		goto o
	}
	x = c + 168
	W = c + 36
	X = c + 204
	ax = Fn29683(m, W, X)
	a = m.M
	if ax == 0 {
		goto p
	}
	h = 1
d:
	if h != 0 {
		goto q
	}
	aa = c
r:
	if h != 0 {
		goto s
	}
	ab = w
t:
	f = aa
	ac = ab
o:
	ad = d + 8
	ae = f + 36
	af = d + 44
	aE = Fn29683(m, ae, af)
	a = m.M
	if aE == 0 {
		goto u
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = ac
		S = q
		k = r
		s = t
		goto m
	}
n:
	base.MemoryCopy(m, k, d+8, i(164))
a:
	m.G0 = d + 176
	return
g:
	ak = Fn29684(m, D, E)
	a = m.M
	if ak == 0 {
		g = 0
		goto b
	}
	F = b + 56
	G = b + 224
	al = Fn29687(m, F, G)
	a = m.M
	if al == 0 {
		goto v
	}
	am = Fn29651(m, b, o)
	a = m.M
	if am != 0 {
		an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
		g = base.B2i32(an < ao)
		goto b
	}
v:
	ap = Fn29606(m, F, G)
	a = m.M
	g = ap
	goto b
h:
	H = o
	goto i
j:
	J = C
	goto k
l:
	ar = Fn29684(m, N, O)
	a = m.M
	if ar == 0 {
		j = 0
		goto c
	}
	P = 56
	Q = e + P
	R = l2 + P
	as = Fn29687(m, Q, R)
	a = m.M
	if as == 0 {
		goto w
	}
	at = Fn29651(m, e, l2)
	a = m.M
	if at != 0 {
		au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
		av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		j = base.B2i32(au < av)
		goto c
	}
w:
	aw = Fn29606(m, Q, R)
	a = m.M
	j = aw
	goto c
p:
	ay = Fn29684(m, W, X)
	a = m.M
	if ay == 0 {
		h = 0
		goto d
	}
	Y = c + 56
	Z = c + 224
	az = Fn29687(m, Y, Z)
	a = m.M
	if az == 0 {
		goto x
	}
	aA = Fn29651(m, c, x)
	a = m.M
	if aA != 0 {
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
		h = base.B2i32(aB < aC)
		goto d
	}
x:
	aD = Fn29606(m, Y, Z)
	a = m.M
	h = aD
	goto d
q:
	aa = x
	goto r
s:
	ab = V
	goto t
u:
	aF = Fn29684(m, ae, af)
	a = m.M
	if aF == 0 {
		l = 0
		goto e
	}
	ag = f + 56
	ah = d + 64
	aG = Fn29687(m, ag, ah)
	a = m.M
	if aG == 0 {
		goto y
	}
	aH = Fn29651(m, f, ad)
	a = m.M
	if aH != 0 {
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 104, 4)))
		l = base.B2i32(aI < aJ)
		goto e
	}
y:
	aK = Fn29606(m, ag, ah)
	a = m.M
	l = aK
	goto e
}
func Fn38241(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, f, z, A, B, C, r, b, D, l, aA, aB, E, F, aC, aD i
	var G, H, aE, aF, J, K, aG, aH, L, aI, aJ, N, aK, aL, aM, aN i
	var aO, g, O, P, d, Q, aP, aQ, R, S, T, aR, aS, U, V, W i
	var aT, aU, X, Y, Z, aV, aW, aa, aX, aY, ab, aZ, a0, a1, a2, a3 i
	var j, ac, s, o, t, w, x, ad, ae, y, c, af, n, a4, a5, ag i
	var ah, a6, a7, ai, aj, a8, a9, ak, al, ba, bb, am, bc, bd, an, be i
	var bf, bg, bh, bi, h, ao, ap, e, aq, q, bj, bk, ar, as, bl, bm i
	var at, au, bn, bo, av, aw, bp, bq, ax, br, bs, ay, bt, bu, bv, bw i
	var bx, k i
	az = m.G0
	f = az - 176
	m.G0 = f
	z = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto e
	}
	A = i(u(l1+-2) >> 1)
	if A < z {
		goto e
	}
	B = 1
	C = z << (uint(B) % 32)
	r = C | B
	b = l0 + r*168
	D = C + 2
	if l1 <= D {
		d = b
		Q = r
		goto j
	}
	l = b + 168
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if aA != aB {
		goto k
	}
	E = b + 36
	F = b + 204
	aC = Fn29683(m, E, F)
	a = m.M
	if aC == 0 {
		goto l
	}
	g = 1
a:
	if g != 0 {
		goto m
	}
	O = b
n:
	if g != 0 {
		goto o
	}
	P = r
p:
	d = O
	Q = P
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if aP != aQ {
		goto q
	}
	R = 36
	S = d + R
	T = l2 + R
	aR = Fn29683(m, S, T)
	a = m.M
	if aR == 0 {
		goto r
	}
	j = 1
b:
	if j != 0 {
		goto e
	}
	base.MemoryCopy(m, f+8, l2, i(168))
	s = l2
	t = d
	x = Q
	ac = s
	o = t
	w = x
s:
	base.MemoryCopy(m, ac, o, i(164))
	if A < w {
		goto t
	}
	ad = 1
	ae = w << (uint(ad) % 32)
	y = ae | ad
	c = l0 + y*168
	af = ae + 2
	if l1 <= af {
		e = c
		aq = y
		goto u
	}
	n = c + 168
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if a4 != a5 {
		goto v
	}
	ag = c + 36
	ah = c + 204
	a6 = Fn29683(m, ag, ah)
	a = m.M
	if a6 == 0 {
		goto w
	}
	h = 1
c:
	if h != 0 {
		goto x
	}
	ao = c
y:
	if h != 0 {
		goto z
	}
	ap = y
A:
	e = ao
	aq = ap
u:
	q = f + 8
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if bj != bk {
		goto B
	}
	ar = e + 36
	as = f + 44
	bl = Fn29683(m, ar, as)
	a = m.M
	if bl == 0 {
		goto C
	}
	k = 1
d:
	if k == 0 {
		s = o
		t = e
		x = aq
		ac = s
		o = t
		w = x
		goto s
	}
t:
	base.MemoryCopy(m, o, f+8, i(164))
e:
	m.G0 = f + 176
	return
k:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	g = base.B2i32(aN < aO)
	goto a
l:
	aD = Fn29684(m, E, F)
	a = m.M
	if aD == 0 {
		g = 0
		goto a
	}
	G = b + 56
	H = b + 224
	aE = Fn29687(m, G, H)
	a = m.M
	if aE == 0 {
		goto f
	}
	aF = Fn29651(m, b, l)
	a = m.M
	if aF == 0 {
		goto f
	}
	J = b + 200
	K = b + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aG != aH {
		goto D
	}
	L = 18368059
	aI = Fn29689(m, L, K)
	a = m.M
	aJ = Fn29689(m, L, J)
	a = m.M
	g = base.B2i32(aI < aJ)
	goto a
f:
	aM = Fn29606(m, G, H)
	a = m.M
	g = aM
	goto a
D:
	N = 18368060
	aK = Fn38159(m, N, K)
	a = m.M
	aL = Fn38159(m, N, J)
	a = m.M
	g = base.B2i32(aK < aL)
	goto a
m:
	O = l
	goto n
o:
	P = D
	goto p
q:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	j = base.B2i32(a2 < a3)
	goto b
r:
	aS = Fn29684(m, S, T)
	a = m.M
	if aS == 0 {
		j = 0
		goto b
	}
	U = 56
	V = d + U
	W = l2 + U
	aT = Fn29687(m, V, W)
	a = m.M
	if aT == 0 {
		goto g
	}
	aU = Fn29651(m, d, l2)
	a = m.M
	if aU == 0 {
		goto g
	}
	X = 32
	Y = l2 + X
	Z = d + X
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aV != aW {
		goto E
	}
	aa = 18368059
	aX = Fn29689(m, aa, Z)
	a = m.M
	aY = Fn29689(m, aa, Y)
	a = m.M
	j = base.B2i32(aX < aY)
	goto b
g:
	a1 = Fn29606(m, V, W)
	a = m.M
	j = a1
	goto b
E:
	ab = 18368060
	aZ = Fn38159(m, ab, Z)
	a = m.M
	a0 = Fn38159(m, ab, Y)
	a = m.M
	j = base.B2i32(aZ < a0)
	goto b
v:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	h = base.B2i32(bh < bi)
	goto c
w:
	a7 = Fn29684(m, ag, ah)
	a = m.M
	if a7 == 0 {
		h = 0
		goto c
	}
	ai = c + 56
	aj = c + 224
	a8 = Fn29687(m, ai, aj)
	a = m.M
	if a8 == 0 {
		goto h
	}
	a9 = Fn29651(m, c, n)
	a = m.M
	if a9 == 0 {
		goto h
	}
	ak = c + 200
	al = c + 32
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if ba != bb {
		goto F
	}
	am = 18368059
	bc = Fn29689(m, am, al)
	a = m.M
	bd = Fn29689(m, am, ak)
	a = m.M
	h = base.B2i32(bc < bd)
	goto c
h:
	bg = Fn29606(m, ai, aj)
	a = m.M
	h = bg
	goto c
F:
	an = 18368060
	be = Fn38159(m, an, al)
	a = m.M
	bf = Fn38159(m, an, ak)
	a = m.M
	h = base.B2i32(be < bf)
	goto c
x:
	ao = n
	goto y
z:
	ap = af
	goto A
B:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 160, 4)))
	k = base.B2i32(bw < bx)
	goto d
C:
	bm = Fn29684(m, ar, as)
	a = m.M
	if bm == 0 {
		k = 0
		goto d
	}
	at = e + 56
	au = f + 64
	bn = Fn29687(m, at, au)
	a = m.M
	if bn == 0 {
		goto i
	}
	bo = Fn29651(m, e, q)
	a = m.M
	if bo == 0 {
		goto i
	}
	av = f + 40
	aw = e + 32
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if bp != bq {
		goto G
	}
	ax = 18368059
	br = Fn29689(m, ax, aw)
	a = m.M
	bs = Fn29689(m, ax, av)
	a = m.M
	k = base.B2i32(br < bs)
	goto d
i:
	bv = Fn29606(m, at, au)
	a = m.M
	k = bv
	goto d
G:
	ay = 18368060
	bt = Fn38159(m, ay, aw)
	a = m.M
	bu = Fn38159(m, ay, av)
	a = m.M
	k = base.B2i32(bt < bu)
	goto d
}
func Fn38252(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, d, y, z, A, B, n, b, C, o, D, E, aD, aE, F, G i
	var aF, aG, H, J, aH, K, L, aI, N, aJ, g, O, P, e, Q, R i
	var S, T, aK, aL, U, V, W, aM, aN, X, Y, aO, Z, aa, aP, ab i
	var aQ, j, ac, q, k, r, s, t, ad, ae, w, c, af, x, ag, ah i
	var aR, aS, ai, aj, aT, aU, ak, al, aV, am, an, aW, ao, aX, h, ap i
	var aq, f, ar, as, at, au, aY, aZ, av, aw, a0, a1, ax, ay, a2, az i
	var aA, a3, aB, a4, l i
	aC = m.G0
	d = aC - 176
	m.G0 = d
	y = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto a
	}
	z = i(u(l1+-2) >> 1)
	if z < y {
		goto a
	}
	A = 1
	B = y << (uint(A) % 32)
	n = B | A
	b = l0 + n*168
	C = B + 2
	if l1 <= C {
		e = b
		Q = n
		goto j
	}
	o = b + 168
	D = b + 100
	E = b + 268
	aD = Fn29683(m, D, E)
	a = m.M
	if aD == 0 {
		goto k
	}
	g = 1
b:
	if g != 0 {
		goto l
	}
	O = b
m:
	if g != 0 {
		goto n
	}
	P = n
o:
	e = O
	Q = P
j:
	R = 100
	S = e + R
	T = l2 + R
	aK = Fn29683(m, S, T)
	a = m.M
	if aK == 0 {
		goto p
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l2, i(168))
	q = l2
	r = e
	t = Q
	ac = q
	k = r
	s = t
q:
	base.MemoryCopy(m, ac, k, i(164))
	if z < s {
		goto r
	}
	ad = 1
	ae = s << (uint(ad) % 32)
	w = ae | ad
	c = l0 + w*168
	af = ae + 2
	if l1 <= af {
		f = c
		ar = w
		goto s
	}
	x = c + 168
	ag = c + 100
	ah = c + 268
	aR = Fn29683(m, ag, ah)
	a = m.M
	if aR == 0 {
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto u
	}
	ap = c
v:
	if h != 0 {
		goto w
	}
	aq = w
x:
	f = ap
	ar = aq
s:
	as = d + 8
	at = f + 100
	au = d + 108
	aY = Fn29683(m, at, au)
	a = m.M
	if aY == 0 {
		goto y
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = ar
		ac = q
		k = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, k, d+8, i(164))
a:
	m.G0 = d + 176
	return
k:
	aE = Fn29684(m, D, E)
	a = m.M
	if aE == 0 {
		g = 0
		goto b
	}
	F = b + 120
	G = b + 288
	aF = Fn29687(m, F, G)
	a = m.M
	if aF == 0 {
		goto f
	}
	aG = Fn29651(m, b, o)
	a = m.M
	if aG == 0 {
		goto f
	}
	H = -1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(J) {
		K = H
		goto z
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 10889172, 4)))
	K = aH
z:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	if 5 < u(L) {
		N = H
		goto A
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L<<2)), 10889172, 4)))
	N = aI
A:
	g = base.B2i32(K < N)
	goto b
f:
	aJ = Fn29606(m, F, G)
	a = m.M
	g = aJ
	goto b
l:
	O = o
	goto m
n:
	P = C
	goto o
p:
	aL = Fn29684(m, S, T)
	a = m.M
	if aL == 0 {
		j = 0
		goto c
	}
	U = 120
	V = e + U
	W = l2 + U
	aM = Fn29687(m, V, W)
	a = m.M
	if aM == 0 {
		goto g
	}
	aN = Fn29651(m, e, l2)
	a = m.M
	if aN == 0 {
		goto g
	}
	X = -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 5 < u(Y) {
		Z = X
		goto B
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y<<2)), 10889172, 4)))
	Z = aO
B:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(aa) {
		ab = X
		goto C
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 10889172, 4)))
	ab = aP
C:
	j = base.B2i32(Z < ab)
	goto c
g:
	aQ = Fn29606(m, V, W)
	a = m.M
	j = aQ
	goto c
t:
	aS = Fn29684(m, ag, ah)
	a = m.M
	if aS == 0 {
		h = 0
		goto d
	}
	ai = c + 120
	aj = c + 288
	aT = Fn29687(m, ai, aj)
	a = m.M
	if aT == 0 {
		goto h
	}
	aU = Fn29651(m, c, x)
	a = m.M
	if aU == 0 {
		goto h
	}
	ak = -1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(al) {
		am = ak
		goto D
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(al<<2)), 10889172, 4)))
	am = aV
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(an) {
		ao = ak
		goto E
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(an<<2)), 10889172, 4)))
	ao = aW
E:
	h = base.B2i32(am < ao)
	goto d
h:
	aX = Fn29606(m, ai, aj)
	a = m.M
	h = aX
	goto d
u:
	ap = x
	goto v
w:
	aq = af
	goto x
y:
	aZ = Fn29684(m, at, au)
	a = m.M
	if aZ == 0 {
		l = 0
		goto e
	}
	av = f + 120
	aw = d + 128
	a0 = Fn29687(m, av, aw)
	a = m.M
	if a0 == 0 {
		goto i
	}
	a1 = Fn29651(m, f, as)
	a = m.M
	if a1 == 0 {
		goto i
	}
	ax = -1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 5 < u(ay) {
		az = ax
		goto F
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ay<<2)), 10889172, 4)))
	az = a2
F:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 96, 4)))
	if 5 < u(aA) {
		aB = ax
		goto G
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 10889172, 4)))
	aB = a3
G:
	l = base.B2i32(az < aB)
	goto e
i:
	a4 = Fn29606(m, av, aw)
	a = m.M
	l = a4
	goto e
}
func Fn38547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ai, d, y, z, A, B, n, b, C, o, D, E, aj, ak, F, G i
	var al, am, an, ao, ap, g, H, J, e, K, L, N, O, aq, ar, P i
	var Q, R, as, at, au, av, aw, j, S, q, k, r, s, t, T, U i
	var w, c, V, x, W, X, ax, ay, Y, Z, az, aA, aB, aC, aD, h i
	var aa, ab, f, ac, ad, ae, af, aE, aF, ag, ah, aG, aH, aI, aJ, aK i
	var l i
	ai = m.G0
	d = ai - 176
	m.G0 = d
	y = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto a
	}
	z = i(u(l1+-2) >> 1)
	if z < y {
		goto a
	}
	A = 1
	B = y << (uint(A) % 32)
	n = B | A
	b = l0 + n*168
	C = B + 2
	if l1 <= C {
		e = b
		K = n
		goto f
	}
	o = b + 168
	D = b + 36
	E = b + 204
	aj = Fn29683(m, D, E)
	a = m.M
	if aj == 0 {
		goto g
	}
	g = 1
b:
	if g != 0 {
		goto h
	}
	H = b
i:
	if g != 0 {
		goto j
	}
	J = n
k:
	e = H
	K = J
f:
	L = 36
	N = e + L
	O = l2 + L
	aq = Fn29683(m, N, O)
	a = m.M
	if aq == 0 {
		goto l
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l2, i(168))
	q = l2
	r = e
	t = K
	S = q
	k = r
	s = t
m:
	base.MemoryCopy(m, S, k, i(164))
	if z < s {
		goto n
	}
	T = 1
	U = s << (uint(T) % 32)
	w = U | T
	c = l0 + w*168
	V = U + 2
	if l1 <= V {
		f = c
		ac = w
		goto o
	}
	x = c + 168
	W = c + 36
	X = c + 204
	ax = Fn29683(m, W, X)
	a = m.M
	if ax == 0 {
		goto p
	}
	h = 1
d:
	if h != 0 {
		goto q
	}
	aa = c
r:
	if h != 0 {
		goto s
	}
	ab = w
t:
	f = aa
	ac = ab
o:
	ad = d + 8
	ae = f + 36
	af = d + 44
	aE = Fn29683(m, ae, af)
	a = m.M
	if aE == 0 {
		goto u
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = ac
		S = q
		k = r
		s = t
		goto m
	}
n:
	base.MemoryCopy(m, k, d+8, i(164))
a:
	m.G0 = d + 176
	return
g:
	ak = Fn29684(m, D, E)
	a = m.M
	if ak == 0 {
		g = 0
		goto b
	}
	F = b + 56
	G = b + 224
	al = Fn29687(m, F, G)
	a = m.M
	if al == 0 {
		goto v
	}
	am = Fn30112(m, b, o)
	a = m.M
	if am != 0 {
		an = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
		ao = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 104, 4)))
		g = base.B2i32(an < ao)
		goto b
	}
v:
	ap = Fn29606(m, F, G)
	a = m.M
	g = ap
	goto b
h:
	H = o
	goto i
j:
	J = C
	goto k
l:
	ar = Fn29684(m, N, O)
	a = m.M
	if ar == 0 {
		j = 0
		goto c
	}
	P = 56
	Q = e + P
	R = l2 + P
	as = Fn29687(m, Q, R)
	a = m.M
	if as == 0 {
		goto w
	}
	at = Fn30112(m, e, l2)
	a = m.M
	if at != 0 {
		au = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
		av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
		j = base.B2i32(au < av)
		goto c
	}
w:
	aw = Fn29606(m, Q, R)
	a = m.M
	j = aw
	goto c
p:
	ay = Fn29684(m, W, X)
	a = m.M
	if ay == 0 {
		h = 0
		goto d
	}
	Y = c + 56
	Z = c + 224
	az = Fn29687(m, Y, Z)
	a = m.M
	if az == 0 {
		goto x
	}
	aA = Fn30112(m, c, x)
	a = m.M
	if aA != 0 {
		aB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
		aC = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
		h = base.B2i32(aB < aC)
		goto d
	}
x:
	aD = Fn29606(m, Y, Z)
	a = m.M
	h = aD
	goto d
q:
	aa = x
	goto r
s:
	ab = V
	goto t
u:
	aF = Fn29684(m, ae, af)
	a = m.M
	if aF == 0 {
		l = 0
		goto e
	}
	ag = f + 56
	ah = d + 64
	aG = Fn29687(m, ag, ah)
	a = m.M
	if aG == 0 {
		goto y
	}
	aH = Fn30112(m, f, ad)
	a = m.M
	if aH != 0 {
		aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
		aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 104, 4)))
		l = base.B2i32(aI < aJ)
		goto e
	}
y:
	aK = Fn29606(m, ag, ah)
	a = m.M
	l = aK
	goto e
}
func Fn38554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var az, f, z, A, B, C, r, b, D, l, aA, aB, E, F, aC, aD i
	var G, H, aE, aF, J, K, aG, aH, L, aI, aJ, N, aK, aL, aM, aN i
	var aO, g, O, P, d, Q, aP, aQ, R, S, T, aR, aS, U, V, W i
	var aT, aU, X, Y, Z, aV, aW, aa, aX, aY, ab, aZ, a0, a1, a2, a3 i
	var j, ac, s, o, t, w, x, ad, ae, y, c, af, n, a4, a5, ag i
	var ah, a6, a7, ai, aj, a8, a9, ak, al, ba, bb, am, bc, bd, an, be i
	var bf, bg, bh, bi, h, ao, ap, e, aq, q, bj, bk, ar, as, bl, bm i
	var at, au, bn, bo, av, aw, bp, bq, ax, br, bs, ay, bt, bu, bv, bw i
	var bx, k i
	az = m.G0
	f = az - 176
	m.G0 = f
	z = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto e
	}
	A = i(u(l1+-2) >> 1)
	if A < z {
		goto e
	}
	B = 1
	C = z << (uint(B) % 32)
	r = C | B
	b = l0 + r*168
	D = C + 2
	if l1 <= D {
		d = b
		Q = r
		goto j
	}
	l = b + 168
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if aA != aB {
		goto k
	}
	E = b + 36
	F = b + 204
	aC = Fn29683(m, E, F)
	a = m.M
	if aC == 0 {
		goto l
	}
	g = 1
a:
	if g != 0 {
		goto m
	}
	O = b
n:
	if g != 0 {
		goto o
	}
	P = r
p:
	d = O
	Q = P
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if aP != aQ {
		goto q
	}
	R = 36
	S = d + R
	T = l2 + R
	aR = Fn29683(m, S, T)
	a = m.M
	if aR == 0 {
		goto r
	}
	j = 1
b:
	if j != 0 {
		goto e
	}
	base.MemoryCopy(m, f+8, l2, i(168))
	s = l2
	t = d
	x = Q
	ac = s
	o = t
	w = x
s:
	base.MemoryCopy(m, ac, o, i(164))
	if A < w {
		goto t
	}
	ad = 1
	ae = w << (uint(ad) % 32)
	y = ae | ad
	c = l0 + y*168
	af = ae + 2
	if l1 <= af {
		e = c
		aq = y
		goto u
	}
	n = c + 168
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 104, 4)))
	if a4 != a5 {
		goto v
	}
	ag = c + 36
	ah = c + 204
	a6 = Fn29683(m, ag, ah)
	a = m.M
	if a6 == 0 {
		goto w
	}
	h = 1
c:
	if h != 0 {
		goto x
	}
	ao = c
y:
	if h != 0 {
		goto z
	}
	ap = y
A:
	e = ao
	aq = ap
u:
	q = f + 8
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	if bj != bk {
		goto B
	}
	ar = e + 36
	as = f + 44
	bl = Fn29683(m, ar, as)
	a = m.M
	if bl == 0 {
		goto C
	}
	k = 1
d:
	if k == 0 {
		s = o
		t = e
		x = aq
		ac = s
		o = t
		w = x
		goto s
	}
t:
	base.MemoryCopy(m, o, f+8, i(164))
e:
	m.G0 = f + 176
	return
k:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	g = base.B2i32(aN < aO)
	goto a
l:
	aD = Fn29684(m, E, F)
	a = m.M
	if aD == 0 {
		g = 0
		goto a
	}
	G = b + 56
	H = b + 224
	aE = Fn29687(m, G, H)
	a = m.M
	if aE == 0 {
		goto f
	}
	aF = Fn30112(m, b, l)
	a = m.M
	if aF == 0 {
		goto f
	}
	J = b + 200
	K = b + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if aG != aH {
		goto D
	}
	L = 18368062
	aI = Fn30129(m, L, K)
	a = m.M
	aJ = Fn30129(m, L, J)
	a = m.M
	g = base.B2i32(aI < aJ)
	goto a
f:
	aM = Fn29606(m, G, H)
	a = m.M
	g = aM
	goto a
D:
	N = 18368063
	aK = Fn38466(m, N, K)
	a = m.M
	aL = Fn38466(m, N, J)
	a = m.M
	g = base.B2i32(aK < aL)
	goto a
m:
	O = l
	goto n
o:
	P = D
	goto p
q:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
	j = base.B2i32(a2 < a3)
	goto b
r:
	aS = Fn29684(m, S, T)
	a = m.M
	if aS == 0 {
		j = 0
		goto b
	}
	U = 56
	V = d + U
	W = l2 + U
	aT = Fn29687(m, V, W)
	a = m.M
	if aT == 0 {
		goto g
	}
	aU = Fn30112(m, d, l2)
	a = m.M
	if aU == 0 {
		goto g
	}
	X = 32
	Y = l2 + X
	Z = d + X
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if aV != aW {
		goto E
	}
	aa = 18368062
	aX = Fn30129(m, aa, Z)
	a = m.M
	aY = Fn30129(m, aa, Y)
	a = m.M
	j = base.B2i32(aX < aY)
	goto b
g:
	a1 = Fn29606(m, V, W)
	a = m.M
	j = a1
	goto b
E:
	ab = 18368063
	aZ = Fn38466(m, ab, Z)
	a = m.M
	a0 = Fn38466(m, ab, Y)
	a = m.M
	j = base.B2i32(aZ < a0)
	goto b
v:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 160, 4)))
	h = base.B2i32(bh < bi)
	goto c
w:
	a7 = Fn29684(m, ag, ah)
	a = m.M
	if a7 == 0 {
		h = 0
		goto c
	}
	ai = c + 56
	aj = c + 224
	a8 = Fn29687(m, ai, aj)
	a = m.M
	if a8 == 0 {
		goto h
	}
	a9 = Fn30112(m, c, n)
	a = m.M
	if a9 == 0 {
		goto h
	}
	ak = c + 200
	al = c + 32
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	if ba != bb {
		goto F
	}
	am = 18368062
	bc = Fn30129(m, am, al)
	a = m.M
	bd = Fn30129(m, am, ak)
	a = m.M
	h = base.B2i32(bc < bd)
	goto c
h:
	bg = Fn29606(m, ai, aj)
	a = m.M
	h = bg
	goto c
F:
	an = 18368063
	be = Fn38466(m, an, al)
	a = m.M
	bf = Fn38466(m, an, ak)
	a = m.M
	h = base.B2i32(be < bf)
	goto c
x:
	ao = n
	goto y
z:
	ap = af
	goto A
B:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 160, 4)))
	k = base.B2i32(bw < bx)
	goto d
C:
	bm = Fn29684(m, ar, as)
	a = m.M
	if bm == 0 {
		k = 0
		goto d
	}
	at = e + 56
	au = f + 64
	bn = Fn29687(m, at, au)
	a = m.M
	if bn == 0 {
		goto i
	}
	bo = Fn30112(m, e, q)
	a = m.M
	if bo == 0 {
		goto i
	}
	av = f + 40
	aw = e + 32
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	if bp != bq {
		goto G
	}
	ax = 18368062
	br = Fn30129(m, ax, aw)
	a = m.M
	bs = Fn30129(m, ax, av)
	a = m.M
	k = base.B2i32(br < bs)
	goto d
i:
	bv = Fn29606(m, at, au)
	a = m.M
	k = bv
	goto d
G:
	ay = 18368063
	bt = Fn38466(m, ay, aw)
	a = m.M
	bu = Fn38466(m, ay, av)
	a = m.M
	k = base.B2i32(bt < bu)
	goto d
}
func Fn38565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aC, d, y, z, A, B, n, b, C, o, D, E, aD, aE, F, G i
	var aF, aG, H, J, aH, K, L, aI, N, aJ, g, O, P, e, Q, R i
	var S, T, aK, aL, U, V, W, aM, aN, X, Y, aO, Z, aa, aP, ab i
	var aQ, j, ac, q, k, r, s, t, ad, ae, w, c, af, x, ag, ah i
	var aR, aS, ai, aj, aT, aU, ak, al, aV, am, an, aW, ao, aX, h, ap i
	var aq, f, ar, as, at, au, aY, aZ, av, aw, a0, a1, ax, ay, a2, az i
	var aA, a3, aB, a4, l i
	aC = m.G0
	d = aC - 176
	m.G0 = d
	y = base.I32_div_s(l2-l0, i(168))
	if l1 < 2 {
		goto a
	}
	z = i(u(l1+-2) >> 1)
	if z < y {
		goto a
	}
	A = 1
	B = y << (uint(A) % 32)
	n = B | A
	b = l0 + n*168
	C = B + 2
	if l1 <= C {
		e = b
		Q = n
		goto j
	}
	o = b + 168
	D = b + 100
	E = b + 268
	aD = Fn29683(m, D, E)
	a = m.M
	if aD == 0 {
		goto k
	}
	g = 1
b:
	if g != 0 {
		goto l
	}
	O = b
m:
	if g != 0 {
		goto n
	}
	P = n
o:
	e = O
	Q = P
j:
	R = 100
	S = e + R
	T = l2 + R
	aK = Fn29683(m, S, T)
	a = m.M
	if aK == 0 {
		goto p
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	base.MemoryCopy(m, d+8, l2, i(168))
	q = l2
	r = e
	t = Q
	ac = q
	k = r
	s = t
q:
	base.MemoryCopy(m, ac, k, i(164))
	if z < s {
		goto r
	}
	ad = 1
	ae = s << (uint(ad) % 32)
	w = ae | ad
	c = l0 + w*168
	af = ae + 2
	if l1 <= af {
		f = c
		ar = w
		goto s
	}
	x = c + 168
	ag = c + 100
	ah = c + 268
	aR = Fn29683(m, ag, ah)
	a = m.M
	if aR == 0 {
		goto t
	}
	h = 1
d:
	if h != 0 {
		goto u
	}
	ap = c
v:
	if h != 0 {
		goto w
	}
	aq = w
x:
	f = ap
	ar = aq
s:
	as = d + 8
	at = f + 100
	au = d + 108
	aY = Fn29683(m, at, au)
	a = m.M
	if aY == 0 {
		goto y
	}
	l = 1
e:
	if l == 0 {
		q = k
		r = f
		t = ar
		ac = q
		k = r
		s = t
		goto q
	}
r:
	base.MemoryCopy(m, k, d+8, i(164))
a:
	m.G0 = d + 176
	return
k:
	aE = Fn29684(m, D, E)
	a = m.M
	if aE == 0 {
		g = 0
		goto b
	}
	F = b + 120
	G = b + 288
	aF = Fn29687(m, F, G)
	a = m.M
	if aF == 0 {
		goto f
	}
	aG = Fn30112(m, b, o)
	a = m.M
	if aG == 0 {
		goto f
	}
	H = -1
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if 5 < u(J) {
		K = H
		goto z
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(J<<2)), 10889172, 4)))
	K = aH
z:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 4)))
	if 5 < u(L) {
		N = H
		goto A
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L<<2)), 10889172, 4)))
	N = aI
A:
	g = base.B2i32(K < N)
	goto b
f:
	aJ = Fn29606(m, F, G)
	a = m.M
	g = aJ
	goto b
l:
	O = o
	goto m
n:
	P = C
	goto o
p:
	aL = Fn29684(m, S, T)
	a = m.M
	if aL == 0 {
		j = 0
		goto c
	}
	U = 120
	V = e + U
	W = l2 + U
	aM = Fn29687(m, V, W)
	a = m.M
	if aM == 0 {
		goto g
	}
	aN = Fn30112(m, e, l2)
	a = m.M
	if aN == 0 {
		goto g
	}
	X = -1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 5 < u(Y) {
		Z = X
		goto B
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y<<2)), 10889172, 4)))
	Z = aO
B:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 96, 4)))
	if 5 < u(aa) {
		ab = X
		goto C
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 10889172, 4)))
	ab = aP
C:
	j = base.B2i32(Z < ab)
	goto c
g:
	aQ = Fn29606(m, V, W)
	a = m.M
	j = aQ
	goto c
t:
	aS = Fn29684(m, ag, ah)
	a = m.M
	if aS == 0 {
		h = 0
		goto d
	}
	ai = c + 120
	aj = c + 288
	aT = Fn29687(m, ai, aj)
	a = m.M
	if aT == 0 {
		goto h
	}
	aU = Fn30112(m, c, x)
	a = m.M
	if aU == 0 {
		goto h
	}
	ak = -1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if 5 < u(al) {
		am = ak
		goto D
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(al<<2)), 10889172, 4)))
	am = aV
D:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(an) {
		ao = ak
		goto E
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(an<<2)), 10889172, 4)))
	ao = aW
E:
	h = base.B2i32(am < ao)
	goto d
h:
	aX = Fn29606(m, ai, aj)
	a = m.M
	h = aX
	goto d
u:
	ap = x
	goto v
w:
	aq = af
	goto x
y:
	aZ = Fn29684(m, at, au)
	a = m.M
	if aZ == 0 {
		l = 0
		goto e
	}
	av = f + 120
	aw = d + 128
	a0 = Fn29687(m, av, aw)
	a = m.M
	if a0 == 0 {
		goto i
	}
	a1 = Fn30112(m, f, as)
	a = m.M
	if a1 == 0 {
		goto i
	}
	ax = -1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 5 < u(ay) {
		az = ax
		goto F
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ay<<2)), 10889172, 4)))
	az = a2
F:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 96, 4)))
	if 5 < u(aA) {
		aB = ax
		goto G
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(aA<<2)), 10889172, 4)))
	aB = a3
G:
	l = base.B2i32(az < aB)
	goto e
i:
	a4 = Fn29606(m, av, aw)
	a = m.M
	l = a4
	goto e
}
func Fn39418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, c, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var d, E, F, G, g, H, n, J, K, L, o, N, O, h, P, Q i
	var q, R i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30703(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = d
		goto j
	}
	F = 50
	*B(p.Add(a, u(d))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	q = Q
m:
	R = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	h = O | 2
	goto l
}
func Fn39442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, c, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var d, E, F, G, g, H, n, J, K, L, o, N, O, h, P, Q i
	var q, R i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30711(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = d
		goto j
	}
	F = 50
	*B(p.Add(a, u(d))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	q = Q
m:
	R = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	h = O | 2
	goto l
}
func Fn39446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, s, c, e, t, w, x, k, y, f, l, z, A, C, D, E i
	var g, F, G, H, d, J, n, K, L, N, O, o, q, P, Q, h i
	var R, S, r, T i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if t == 7 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	k = x + s*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == z {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+16))
	D = Fn30711(m, l, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	if D < 1 {
		goto i
	}
	g = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = g
		goto j
	}
	G = 50
	*B(p.Add(a, u(g))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	d = H
j:
	J = *I(p.Add(a, v(u(l0))+20))
	n = J | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		o = d
		q = n
		goto k
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	o = O
	q = N
k:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 9, 1))) = b(P)
	h = q | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		r = 1
		goto m
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	r = S
m:
	T = r & 1
	*B(p.Add(a, v(u(l0))+8)) = b(T)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = y + e
	goto g
i:
	Q = *I(p.Add(a, v(u(l0))+20))
	h = Q | 2
	goto l
h:
	return
}
func Fn39550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, c, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var d, E, F, G, g, H, n, J, K, L, o, N, O, h, P, Q i
	var q, R i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn29357(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = d
		goto j
	}
	F = 50
	*B(p.Add(a, u(d))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	q = Q
m:
	R = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	h = O | 2
	goto l
}
func Fn39574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, r, c, e, s, t, w, k, x, f, l, y, z, A, C, D i
	var d, E, F, G, g, H, n, J, K, L, o, N, O, h, P, Q i
	var q, R i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s == 7 {
		goto a
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	k = w + r*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == y {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+4))
	A = *I(p.Add(a, v(u(l0))+16))
	C = Fn30373(m, l, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if C < 1 {
		goto i
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 247 < u((E+-58)&255) {
		g = d
		goto j
	}
	F = 50
	*B(p.Add(a, u(d))) = b(F)
	G = *I(p.Add(a, v(u(l0))+12))
	g = G
j:
	H = *I(p.Add(a, v(u(l0))+20))
	n = H | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	if 246 < u((J+-58)&255) {
		o = n
		goto k
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
	L = *I(p.Add(a, v(u(l0))+20))
	o = L
k:
	h = o | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		q = 1
		goto m
	}
	P = *I(p.Add(a, v(u(l0))+12))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 9, 1))))
	q = Q
m:
	R = q & 1
	*B(p.Add(a, v(u(l0))+8)) = b(R)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = x + e
	goto g
h:
	return
i:
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 9, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	h = O | 2
	goto l
}
func Fn39578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, s, c, e, t, w, x, k, y, f, l, z, A, C, D, E i
	var g, F, G, H, d, J, n, K, L, N, O, o, q, P, Q, h i
	var R, S, r, T i
	if l2 < l3 {
		goto b
	}
	j = l2
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	c = l2
	e = l2 * 24
d:
	if j == c {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if t == 7 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	k = x + s*44
	if -1 < c {
		goto f
	}
	f = k + 4
g:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if l == z {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+4))
	C = *I(p.Add(a, v(u(l0))+16))
	D = Fn30373(m, l, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	if D < 1 {
		goto i
	}
	g = *I(p.Add(a, v(u(l0))+12))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((F+-58)&255) {
		d = g
		goto j
	}
	G = 50
	*B(p.Add(a, u(g))) = b(G)
	H = *I(p.Add(a, v(u(l0))+12))
	d = H
j:
	J = *I(p.Add(a, v(u(l0))+20))
	n = J | 1
	*I(p.Add(a, v(u(l0))+20)) = n
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if 246 < u((K+-58)&255) {
		o = d
		q = n
		goto k
	}
	L = 49
	*B(p.Add(a, v(u(d))+1)) = b(L)
	N = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+12))
	o = O
	q = N
k:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 9, 1))) = b(P)
	h = q | 4
l:
	*I(p.Add(a, v(u(l0))+20)) = h
	if h == 7 {
		r = 1
		goto m
	}
	R = *I(p.Add(a, v(u(l0))+12))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 9, 1))))
	r = S
m:
	T = r & 1
	*B(p.Add(a, v(u(l0))+8)) = b(T)
a:
	c = c + 1
	e = e + 24
	goto d
b:
	j = l3
	goto c
e:
	return
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 4)))
	f = y + e
	goto g
i:
	Q = *I(p.Add(a, v(u(l0))+20))
	h = Q | 2
	goto l
h:
	return
}
func Fn42276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, c, A, B, C, E, t, F, G, H, g, r, K, L, h, s i
	var N, k, O, P, Q, R, S i
	var b, w, x, T, U, l, n, V, W, X, Y, e, Z, aa, o, q d
	var ab, ac, ad, ae, f, y d
	var af j
	_, _ = R, S
	z = m.G0
	c = z - 32
	m.G0 = c
	A = base.AtomicLoad32_8u(m, i(0), i(18373088))
	if A&1 != 0 {
		goto d
	}
	B = Fn8947(m, 18373088)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373080, 8))) = 4609753056924675352
	Fn8949(m, 18373088)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
d:
	t = l1 + 24
	b = Fn42001(m, l3, t, l0+296)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	w = base.F64_abs(b)
	G = 0
	x = *D(p.Add(a, base.MemoryEA(m, 0, 18373080, 8)))
	if base.F64_lt(w, x) == G {
		goto e
	}
	T = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	H = m.G0
	g = H - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto f
	}
	if u(r) < 1045430272 {
		e = b
		goto a
	}
	U = Fn11985(m, b, d(0), 0)
	a = m.M
	e = U
a:
	m.G0 = g + 16
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	L = m.G0
	h = L - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto g
	}
	if u(s) < 1044816030 {
		f = d(1)
		goto b
	}
	aa = Fn11982(m, b, d(0))
	a = m.M
	f = aa
b:
	m.G0 = h + 16
	y = base.F64_div(base.F64_mul(Z, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(e, base.F64_mul(T, e))))), f)
h:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = y
	m.G0 = c + 32
	return
c:
	return
e:
	if base.F64_lt(base.F64_add(w, d(-1e-10)), x) != 0 {
		y = d(0)
		goto h
	}
	k = Fn41819(m, c+16, -20)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 412316860525
	*I(p.Add(a, v(u(c))+4)) = 576147
	*I(p.Add(a, u(c))) = 242063
	Fn41820(m, k, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if !(u(r) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	K = Fn11984(m, b, g)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	n = *D(p.Add(a, u(g)))
	switch K & 3 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	V = Fn11985(m, n, l, 1)
	a = m.M
	e = V
	goto a
l:
	Y = Fn11982(m, n, l)
	a = m.M
	e = base.F64_neg(Y)
	goto a
k:
	X = Fn11985(m, n, l, 1)
	a = m.M
	e = base.F64_neg(X)
	goto a
j:
	W = Fn11982(m, n, l)
	a = m.M
	e = W
	goto a
g:
	if !(u(s) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	N = Fn11984(m, b, h)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, u(h)))
	switch N & 3 {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	}
	ab = Fn11982(m, q, o)
	a = m.M
	f = ab
	goto b
o:
	ae = Fn11985(m, q, o, 1)
	a = m.M
	f = ae
	goto b
n:
	ad = Fn11982(m, q, o)
	a = m.M
	f = base.F64_neg(ad)
	goto b
m:
	ac = Fn11985(m, q, o, 1)
	a = m.M
	f = base.F64_neg(ac)
	goto b
i:
	Q = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	R = Fn8971(m, k+8)
	a = m.M
	S = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto c
}
func Fn42498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, ai, E, F, aj, ak, al, am, g, an, b, c, ao, G, H, ap d
	var aq, ar, as, h, at, I, K, au, av, aw, ax, k, ay, L, N, az d
	var aA, aB, aC, l, aD, O, P, aE, aF, aG, aH, n, ae, af, o, aI d
	var Q, R, aJ, aK, aL, aM, q, e, aN, S, T, aO, aP, aQ, aR, r d
	var aS, aT, U, V, aU, aV, aW, aX, s d
	var aY, aZ, a0, a1, a2, t, W, a3, ag, ah, a4, w, X, a5, a6, x i
	var Y, a7, a8, y, Z, a9, ba, z, aa, bb, bc, A, ab, bd, be, B i
	var ac, bf, bg, C, ad, bh i
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aY = base.AtomicLoad32_8u(m, i(0), i(18375056))
	if aY&1 != 0 {
		goto i
	}
	aZ = Fn8947(m, 18375056)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto j
	}
	if aZ == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375048, 8))) = 4599676419421066581
	Fn8949(m, 18375056)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto j
	}
i:
	a2 = m.G0
	t = a2 - 16
	m.G0 = t
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto k
	}
	if u(W) < 1045430272 {
		g = f
		goto a
	}
	ai = Fn11985(m, f, d(0), 0)
	a = m.M
	g = ai
a:
	m.G0 = t + 16
	an = *D(p.Add(a, base.MemoryEA(m, 0, 18375048, 8)))
	ag = -11
	b = f
l:
	ah = ag + 1
	if ah == 0 {
		o = b
		goto m
	}
	c = base.F64_div(b, d(1.36509))
	a4 = m.G0
	w = a4 - 16
	m.G0 = w
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto n
	}
	if u(X) < 1044816030 {
		h = d(1)
		goto b
	}
	ao = Fn11982(m, c, d(0))
	a = m.M
	h = ao
b:
	m.G0 = w + 16
	a6 = m.G0
	x = a6 - 16
	m.G0 = x
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto o
	}
	if u(Y) < 1044816030 {
		k = d(1)
		goto c
	}
	at = Fn11982(m, b, d(0))
	a = m.M
	k = at
c:
	m.G0 = x + 16
	a8 = m.G0
	y = a8 - 16
	m.G0 = y
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto p
	}
	if u(Z) < 1045430272 {
		l = c
		goto d
	}
	ay = Fn11985(m, c, d(0), 0)
	a = m.M
	l = ay
d:
	m.G0 = y + 16
	ba = m.G0
	z = ba - 16
	m.G0 = z
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto q
	}
	if u(aa) < 1045430272 {
		n = b
		goto e
	}
	aD = Fn11985(m, b, d(0), 0)
	a = m.M
	n = aD
e:
	m.G0 = z + 16
	ae = base.F64_div(base.F64_sub(base.F64_add(base.F64_mul(l, d(0.45503)), n), base.F64_mul(g, d(1.41546))), base.F64_add(k, base.F64_mul(an, h)))
	af = base.F64_sub(b, ae)
	if base.F64_lt(base.F64_abs(ae), d(1e-07)) == 0 {
		ag = ah
		b = af
		goto l
	}
	o = af
m:
	bc = m.G0
	A = bc - 16
	m.G0 = A
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto r
	}
	if u(ab) < 1044816030 {
		q = d(1)
		goto f
	}
	aI = Fn11982(m, o, d(0))
	a = m.M
	q = aI
f:
	m.G0 = A + 16
	e = base.F64_div(o, d(1.36509))
	be = m.G0
	B = be - 16
	m.G0 = B
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto s
	}
	if u(ac) < 1044816030 {
		r = d(1)
		goto g
	}
	aN = Fn11982(m, e, d(0))
	a = m.M
	r = aN
g:
	m.G0 = B + 16
	aS = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(aS, d(0.22248)), base.F64_add(base.F64_div(base.F64_mul(q, d(3)), r), d(1)))
	bg = m.G0
	C = bg - 16
	m.G0 = C
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto t
	}
	if u(ad) < 1045430272 {
		s = e
		goto h
	}
	aT = Fn11985(m, e, d(0), 0)
	a = m.M
	s = aT
h:
	m.G0 = C + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(s, d(1.44492))
	return
j:
	return
k:
	if !(u(W) < 2146435072) {
		g = base.F64_sub(f, f)
		goto a
	}
	a3 = Fn11984(m, f, t)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	F = *D(p.Add(a, u(t)))
	switch a3 & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aj = Fn11985(m, F, E, 1)
	a = m.M
	g = aj
	goto a
w:
	am = Fn11982(m, F, E)
	a = m.M
	g = base.F64_neg(am)
	goto a
v:
	al = Fn11985(m, F, E, 1)
	a = m.M
	g = base.F64_neg(al)
	goto a
u:
	ak = Fn11982(m, F, E)
	a = m.M
	g = ak
	goto a
n:
	if !(u(X) < 2146435072) {
		h = base.F64_sub(c, c)
		goto b
	}
	a5 = Fn11984(m, c, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch a5 & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ap = Fn11982(m, H, G)
	a = m.M
	h = ap
	goto b
z:
	as = Fn11985(m, H, G, 1)
	a = m.M
	h = as
	goto b
y:
	ar = Fn11982(m, H, G)
	a = m.M
	h = base.F64_neg(ar)
	goto b
x:
	aq = Fn11985(m, H, G, 1)
	a = m.M
	h = base.F64_neg(aq)
	goto b
o:
	if !(u(Y) < 2146435072) {
		k = base.F64_sub(b, b)
		goto c
	}
	a7 = Fn11984(m, b, x)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	K = *D(p.Add(a, u(x)))
	switch a7 & 3 {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	}
	au = Fn11982(m, K, I)
	a = m.M
	k = au
	goto c
C:
	ax = Fn11985(m, K, I, 1)
	a = m.M
	k = ax
	goto c
B:
	aw = Fn11982(m, K, I)
	a = m.M
	k = base.F64_neg(aw)
	goto c
A:
	av = Fn11985(m, K, I, 1)
	a = m.M
	k = base.F64_neg(av)
	goto c
p:
	if !(u(Z) < 2146435072) {
		l = base.F64_sub(c, c)
		goto d
	}
	a9 = Fn11984(m, c, y)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	N = *D(p.Add(a, u(y)))
	switch a9 & 3 {
	default:
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	}
	az = Fn11985(m, N, L, 1)
	a = m.M
	l = az
	goto d
F:
	aC = Fn11982(m, N, L)
	a = m.M
	l = base.F64_neg(aC)
	goto d
E:
	aB = Fn11985(m, N, L, 1)
	a = m.M
	l = base.F64_neg(aB)
	goto d
D:
	aA = Fn11982(m, N, L)
	a = m.M
	l = aA
	goto d
q:
	if !(u(aa) < 2146435072) {
		n = base.F64_sub(b, b)
		goto e
	}
	bb = Fn11984(m, b, z)
	a = m.M
	O = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	P = *D(p.Add(a, u(z)))
	switch bb & 3 {
	default:
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	}
	aE = Fn11985(m, P, O, 1)
	a = m.M
	n = aE
	goto e
I:
	aH = Fn11982(m, P, O)
	a = m.M
	n = base.F64_neg(aH)
	goto e
H:
	aG = Fn11985(m, P, O, 1)
	a = m.M
	n = base.F64_neg(aG)
	goto e
G:
	aF = Fn11982(m, P, O)
	a = m.M
	n = aF
	goto e
r:
	if !(u(ab) < 2146435072) {
		q = base.F64_sub(o, o)
		goto f
	}
	bd = Fn11984(m, o, A)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	R = *D(p.Add(a, u(A)))
	switch bd & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	aJ = Fn11982(m, R, Q)
	a = m.M
	q = aJ
	goto f
L:
	aM = Fn11985(m, R, Q, 1)
	a = m.M
	q = aM
	goto f
K:
	aL = Fn11982(m, R, Q)
	a = m.M
	q = base.F64_neg(aL)
	goto f
J:
	aK = Fn11985(m, R, Q, 1)
	a = m.M
	q = base.F64_neg(aK)
	goto f
s:
	if !(u(ac) < 2146435072) {
		r = base.F64_sub(e, e)
		goto g
	}
	bf = Fn11984(m, e, B)
	a = m.M
	S = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	T = *D(p.Add(a, u(B)))
	switch bf & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	aO = Fn11982(m, T, S)
	a = m.M
	r = aO
	goto g
O:
	aR = Fn11985(m, T, S, 1)
	a = m.M
	r = aR
	goto g
N:
	aQ = Fn11982(m, T, S)
	a = m.M
	r = base.F64_neg(aQ)
	goto g
M:
	aP = Fn11985(m, T, S, 1)
	a = m.M
	r = base.F64_neg(aP)
	goto g
t:
	if !(u(ad) < 2146435072) {
		s = base.F64_sub(e, e)
		goto h
	}
	bh = Fn11984(m, e, C)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	V = *D(p.Add(a, u(C)))
	switch bh & 3 {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	}
	aU = Fn11985(m, V, U, 1)
	a = m.M
	s = aU
	goto h
R:
	aX = Fn11982(m, V, U)
	a = m.M
	s = base.F64_neg(aX)
	goto h
Q:
	aW = Fn11985(m, V, U, 1)
	a = m.M
	s = base.F64_neg(aW)
	goto h
P:
	aV = Fn11982(m, V, U)
	a = m.M
	s = aV
	goto h
}
func Fn42552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, b, l, n, o, q, r, s, t, e, w i
	var x j
	var y, f, z, g d
	h = m.G0
	c = Fn9012(m, 320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10942160
	o = base.AtomicLoad32_8u(m, i(0), i(18375280))
	if o&1 != 0 {
		goto b
	}
	q = Fn8947(m, 18375280)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	y = Fn41901(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375272, 8))) = y
	Fn8949(m, 18375280)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = 5
	f = *D(p.Add(a, base.MemoryEA(m, 0, 18375272, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(f, d(64))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(f, d(-152))
	z = *D(p.Add(a, v(u(b))+32))
	if base.F64_ne(z, d(0)) != 0 {
		goto d
	}
	e = 14843136
	g = d(6.370997e+06)
e:
	*D(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+312)) = e
	Fn42527(m, b+8, b+296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10941792
	return b
c:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
d:
	*J(p.Add(a, v(u(b))+24)) = 4590592733412547365
	*J(p.Add(a, v(u(b))+32)) = 4574453755825055125
	e = 14843040
	g = d(6.3782064e+06)
	goto e
}
func Fn42559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, b, l, n, o, q, r, s, t, e, w i
	var x j
	var y, f, z, g d
	h = m.G0
	c = Fn9012(m, 320)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10942692
	o = base.AtomicLoad32_8u(m, i(0), i(18375296))
	if o&1 != 0 {
		goto b
	}
	q = Fn8947(m, 18375296)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	y = Fn41901(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18375288, 8))) = y
	Fn8949(m, 18375296)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 316, 4))) = 9
	f = *D(p.Add(a, base.MemoryEA(m, 0, 18375288, 8)))
	*D(p.Add(a, v(u(b))+80)) = base.F64_mul(f, d(45))
	*D(p.Add(a, v(u(b))+72)) = base.F64_mul(f, d(-120))
	z = *D(p.Add(a, v(u(b))+32))
	if base.F64_ne(z, d(0)) != 0 {
		goto d
	}
	e = 14843392
	g = d(6.370997e+06)
e:
	*D(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(b))+312)) = e
	Fn42527(m, b+8, b+296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 10942324
	return b
c:
	n = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = h
	Fn9018(m, c, 320)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
d:
	*J(p.Add(a, v(u(b))+24)) = 4590592733412547365
	*J(p.Add(a, v(u(b))+32)) = 4574453755825055125
	e = 14843232
	g = d(6.3782064e+06)
	goto e
}
func Fn42746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, E, g, P, k, t, Q, R, l, w, S, x, F, G, H, y i
	var z i
	var b, T, o, q, U, V, W, X, e, Y, r, s, Z, aa, ab, ac d
	var c, ad, ae, af, A, ag, ah, J, ai, aj, B, K, C, ak, L, al d
	var h, n, am, an, N, f, ao, ap, aq, ar, as, at, au, av, aw, ax d
	var ay, az, aA d
	O = m.G0
	E = 16
	g = O - E
	m.G0 = g
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	P = m.G0
	k = P - E
	m.G0 = k
	t = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(t) {
		if u(t) < 2146435072 {
			Q = Fn11984(m, b, k)
			a = m.M
			o = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			q = *D(p.Add(a, u(k)))
			switch Q & 3 {
			default:
				U = Fn11982(m, q, o)
				a = m.M
				e = U
			case 1:
				V = Fn11985(m, q, o, 1)
				a = m.M
				e = base.F64_neg(V)
			case 2:
				W = Fn11982(m, q, o)
				a = m.M
				e = base.F64_neg(W)
			case 3:
				X = Fn11985(m, q, o, 1)
				a = m.M
				e = X
			}
		} else {
			e = base.F64_sub(b, b)
		}
	} else {
		if u(t) < 1044816030 {
			e = d(1)
		} else {
			T = Fn11982(m, b, d(0))
			a = m.M
			e = T
		}
	}
	m.G0 = k + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = e
	R = m.G0
	l = R - 16
	m.G0 = l
	w = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(w) {
		if u(w) < 2146435072 {
			S = Fn11984(m, b, l)
			a = m.M
			r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			s = *D(p.Add(a, u(l)))
			switch S & 3 {
			default:
				Z = Fn11985(m, s, r, 1)
				a = m.M
				c = Z
			case 1:
				aa = Fn11982(m, s, r)
				a = m.M
				c = aa
			case 2:
				ab = Fn11985(m, s, r, 1)
				a = m.M
				c = base.F64_neg(ab)
			case 3:
				ac = Fn11982(m, s, r)
				a = m.M
				c = base.F64_neg(ac)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(w) < 1045430272 {
			c = b
		} else {
			Y = Fn11985(m, b, d(0), 0)
			a = m.M
			c = Y
		}
	}
	m.G0 = l + 16
	*D(p.Add(a, u(g))) = c
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	af = *D(p.Add(a, v(u(l1))+24))
	A = base.F64_div(base.F64_mul(e, ae), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, base.F64_mul(c, af)))))
	x = l0 + 568
	F = l0 + 576
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 176, 4)))
	H = G << 3
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(x+H+16)), 0, 8)))
	J = *D(p.Add(a, u(x)))
	ai = *D(p.Add(a, u(l3)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8)))
	B = *D(p.Add(a, u(g)))
	K = base.F64_mul(B, B)
	y = G
	z = F + H
	C = ah
	for {
		if y == 0 {
			break
		}
		ak = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		y = y + -1
		z = z + -8
		C = base.F64_add(base.F64_mul(K, C), ak)
		continue
		break
	}
	L = base.F64_mul(B, aj)
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	h = base.F64_sub(base.F64_add(base.F64_mul(L, C), base.F64_sub(base.F64_mul(ai, ag), base.F64_div(base.F64_mul(J, L), base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(J, K)))))), al)
	n = base.F64_mul(h, h)
	am = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	an = *D(p.Add(a, v(u(l0))+304))
	N = d(1)
	f = base.F64_mul(A, A)
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 344, 8)))
	ap = *D(p.Add(a, v(u(l0))+336))
	aq = *D(p.Add(a, v(u(l0))+320))
	ar = *D(p.Add(a, v(u(l0))+312))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(ad, A), base.F64_sub(base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, am), an)), N), base.F64_mul(f, base.F64_add(base.F64_mul(f, ao), base.F64_add(base.F64_mul(n, ap), base.F64_add(base.F64_mul(h, aq), ar))))))
	as = *D(p.Add(a, v(u(l1))+96))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 376, 8)))
	au = *D(p.Add(a, v(u(l0))+352))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 8)))
	aw = *D(p.Add(a, v(u(l0))+384))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8)))
	ay = *D(p.Add(a, v(u(l0))+360))
	az = *D(p.Add(a, v(u(l0))+368))
	aA = *D(p.Add(a, v(u(l0))+392))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(as, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, at), au)), base.F64_mul(h, base.F64_add(base.F64_mul(base.F64_mul(h, f), base.F64_add(base.F64_mul(h, av), aw)), base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, ax), ay)), base.F64_add(base.F64_mul(f, base.F64_sub(az, base.F64_mul(f, aA))), N))))))
	m.G0 = g + 16
	return
}
func Fn43227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, s, t, w, f, d, x, y, z, R, A, B, g, C, S i
	var T, D, h, k, c, l, n, o, E, F, G, q, e, H, I, K i
	var U, L, N, r, O, V, W, P i
	var X, Y, Z, aa, ab, ac j
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l1 < 2 {
		goto b
	}
	s = i(u(l1+-2) >> 1)
	t = l2 - l0
	if s < t>>4 {
		goto b
	}
	w = t >> 3
	f = w + 1
	d = l0 + f<<4
	x = w + 2
	if l1 <= x {
		g = d
		C = f
		goto c
	}
	y = d + 16
	z = Fn30197(m, d, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	A = d
e:
	if z != 0 {
		goto f
	}
	B = f
g:
	g = A
	C = B
c:
	S = Fn30197(m, g, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
	D = 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l2+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Y
	k = l2
	l = g
	o = C
	h = k
	c = l
	n = o
h:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Z
	E = 8
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+E)), 0, 8))) = aa
	if s < n {
		goto i
	}
	F = 1
	G = n << (uint(F) % 32)
	q = G | F
	e = l0 + q<<4
	H = G + 2
	if l1 <= H {
		r = e
		O = q
		goto j
	}
	I = e + 16
	K = Fn30197(m, e, I)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	L = e
l:
	if K != 0 {
		goto m
	}
	N = q
n:
	r = L
	O = N
j:
	V = Fn30197(m, r, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		k = c
		l = r
		o = O
		h = k
		c = l
		n = o
		goto h
	}
i:
	ab = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(c))) = ab
	P = 8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(b+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = ac
b:
	m.G0 = b + 16
	return
a:
	return
d:
	A = y
	goto e
f:
	B = x
	goto g
k:
	L = I
	goto l
m:
	N = H
	goto n
}
func Fn43426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43466(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+6)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+2)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, c, e, f, D, E, n, F, o, q, g, G, H, J i
	var K, h, r, s, L, N, O, t, w, j, x, P, Q, R, y, z i
	var A, S, T, C, U i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = 6
	if d&k == k {
		goto a
	}
	l = 0
	c = l1
	e = l
	f = l
c:
	if c == l2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4)))
	switch D + -1 {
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
		j = d
		goto g
	}
	g = *I(p.Add(a, v(u(l0))+12))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((G+-58)&255) {
		h = g
		r = d
		goto h
	}
	H = 50
	*B(p.Add(a, u(g))) = b(H)
	J = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, v(u(l0))+20))
	h = J
	r = K
h:
	s = r | 1
	*I(p.Add(a, v(u(l0))+20)) = s
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	if 247 < u((L+-58)&255) {
		t = s
		goto i
	}
	N = 50
	*B(p.Add(a, v(u(h))+2)) = b(N)
	O = *I(p.Add(a, v(u(l0))+20))
	t = O
i:
	w = t | 4
	*I(p.Add(a, v(u(l0))+20)) = w
	j = w
g:
	if f&1 == 0 {
		A = j
		goto j
	}
	x = *I(p.Add(a, v(u(l0))+12))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 6, 1))))
	if 247 < u((P+-58)&255) {
		y = j
		goto k
	}
	Q = 50
	*B(p.Add(a, v(u(x))+6)) = b(Q)
	R = *I(p.Add(a, v(u(l0))+20))
	y = R
k:
	z = y | 2
	*I(p.Add(a, v(u(l0))+20)) = z
	A = z
j:
	if A == 7 {
		C = 1
		goto l
	}
	S = *I(p.Add(a, v(u(l0))+12))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	C = T
l:
	U = C & 1
	*B(p.Add(a, v(u(l0))+8)) = b(U)
	goto a
b:
	c = c + 144
	e = o
	f = q
	goto c
e:
	n = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if F != n {
		goto a
	}
	o = e
	q = n
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4)))
	if E == 2 {
		o = 1
		q = f
		goto b
	}
	goto a
	goto a
}
func Fn43730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, c, n, e, o, q, r, s, f, g, t, w, x, h, k i
	var y, z, A, C, D, E, F, d, G i
	var H j
	_, _, _ = q, E, G
	l = m.G0
	b = l - 1120
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1116, 4))) = 0
	*J(p.Add(a, v(u(b))+1108)) = 0
	base.MemoryFill(m, b+568, i(0), i(537))
	*I(p.Add(a, v(u(b))+564)) = 0
	*J(p.Add(a, v(u(b))+556)) = 0
	base.MemoryFill(m, b+16, i(0), i(537))
	*I(p.Add(a, v(u(b))+12)) = 6038
	*I(p.Add(a, v(u(b))+8)) = 513227
	c = l0 + 844
	*I(p.Add(a, v(u(b))+4)) = c
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if n&15 != 0 {
		goto c
	}
	e = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if o == e {
		goto d
	}
c:
	q = Fn9547(m, c, 0)
	a = m.M
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if s < 0 {
		goto e
	}
	f = l1
f:
	g = Fn43631(m, l0, b+568, f, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if g != 0 {
		d = g
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if x < 0 {
		goto g
	}
	h = l2
h:
	k = Fn43631(m, l0, b+16, h, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	A = Fn43679(m, l0, b+568, z, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = A
b:
	G = Fn9550(m, c)
	a = m.M
	m.G0 = b + 1120
	return d
a:
	D = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn12971(m, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
i:
	return 0
e:
	f = r
	goto f
g:
	h = w
	goto h
}
func Fn44961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, A, l, q, C, D, E, F, r, n, G, K, f, d, s i
	var L, N, O, P, Q, t, R, T, U, V, W, X, Y, w, g, Z i
	var aa, ab, ac, ad, ae, af, ag, x, e, ah, ai, aj, y i
	var ak, al, am, o, an, ao, ap, aq, ar, as j
	_, _, _, _, _, _ = E, K, R, aa, ac, af
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch A + -1 {
	case 0, 2:
		goto e
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	t = c + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = o
	R = Fn9646(m, t, 9359917)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
c:
	U = *I(p.Add(a, u(l0)))
	switch U {
	case 0:
		goto g
	case 1, 3:
		goto h
	case 2:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
		x = 0
	}
l:
	e = x
a:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ah {
		goto m
	}
	ai = *I(p.Add(a, v(u(c))+16))
	aj = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
m:
	m.G0 = c + 32
	return e
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if q != 0 {
		goto n
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = C + l<<2 + -4
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = al
	s = c + 16
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
	if L < 0 {
		goto o
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = am
	y = 24
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 4))) = N
	goto c
n:
	if l3 == 0 {
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		f = D + l<<2 + -4
		goto b
	}
	E = Fn9558(m, q+4)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = F + l<<2 + -4
	n = *I(p.Add(a, u(l1)))
	if n == 0 {
		f = r
		goto b
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(G)
	K = Fn9562(m, n+4)
	a = m.M
	f = r
	goto b
o:
	O = *I(p.Add(a, v(u(d))+16))
	P = *I(p.Add(a, v(u(d))+20))
	Fn7948(m, s, O, P)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto c
	}
f:
	return 0
d:
	e = 9
	goto a
k:
	af = 0
	ag = i(*H(p.Add(a, base.MemoryEA(m, 0, 968952, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 2))) = h(ag)
	ar = *J(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ar
	as = *J(p.Add(a, k[13]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = as
	x = 17
	goto l
h:
	ae = Fn44840(m, l0+8, c, l2)
	a = m.M
	e = ae
	goto a
i:
	ac = 0
	ad = i(*H(p.Add(a, base.MemoryEA(m, 0, 791124, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 2))) = h(ad)
	aq = *J(p.Add(a, k[11]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = aq
	goto d
j:
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 982844, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+15)), 0, 4))) = ab
	ao = *J(p.Add(a, k[14]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8))) = ao
	ap = *J(p.Add(a, k[15]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ap
	e = 18
	goto a
g:
	V = 0
	W = i(*H(p.Add(a, base.MemoryEA(m, 0, 1003787, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 2))) = h(W)
	an = *J(p.Add(a, k[10]))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = an
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if X == V {
		goto d
	}
	Y = 58
	*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 9, 2))) = h(Y)
	w = l0 + 24
	g = Fn9478(m, w)
	a = m.M
	if g == 0 {
		goto p
	}
	base.MemoryCopy(m, l2+10, w, g)
p:
	Z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2+g+10)), 0, 1))) = b(Z)
	e = g + 11
	goto a
}
func Fn45078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n f
	var z, c, o, q, r, A, B, b, s, C, e, D, t, E, g, j i
	var h, d, G, k, H, w, x, y i
	l = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	z = *I(p.Add(a, v(u(l0))+20))
	n = base.F32_convert_i32_u(z + 1)
	c = *I(p.Add(a, v(u(l0))+4))
	if c == 0 {
		goto d
	}
	if base.F32_lt(base.F32_mul(l, base.F32_convert_i32_u(c)), n) == 0 {
		b = c
		goto e
	}
d:
	o = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	q = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(n, l)))
	if u(q) < u(o) {
		goto f
	}
	r = q
g:
	Fn44642(m, l0, r)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	B = *I(p.Add(a, v(u(l0))+4))
	b = B
e:
	s = base.I32_popcnt(b)
	if 1 < u(s) {
		goto i
	}
	e = (b + -1) & l1
a:
	D = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(D+e<<2)), 0, 4)))
	if t != 0 {
		goto j
	}
	return 0
f:
	r = o
	goto g
h:
	return 0
i:
	if u(l1) < u(b) {
		e = l1
		goto a
	}
	C = base.I32_rem_u_s(l1, b)
	e = C
	goto a
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = 0
	j = t
k:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 1 < u(s) {
		goto l
	}
	k = d & (b + -1)
c:
	if k != e {
		goto b
	}
	if d != l1 {
		w = 0
		goto m
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	w = base.B2i32(H == E)
m:
	x = 1
	y = base.B2i32(w != g&x)
	if g&y != x {
		g = g | y
		j = h
		goto k
	}
b:
	return j
l:
	if u(d) < u(b) {
		k = d
		goto c
	}
	G = base.I32_rem_u_s(d, b)
	k = G
	goto c
}
func Fn45448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, c, t, w, x, e, y, z, A, C, D, E, l, F, n i
	var o, G, f, g, H, q, r i
	var h, s j
	_ = C
	d = 0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = h
	*B(p.Add(a, v(u(l0))+16)) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = 11016712
	k = 28
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = d
	c = Fn9012(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = s
	*I(p.Add(a, u(c))) = 11017084
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 0
	w = Fn45504(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+4))
	if e == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	C = Fn52159(m, l0+32, 0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	l = i(u(E+31)>>3) & 536870908
	if l == 0 {
		goto e
	}
	F = *I(p.Add(a, v(u(l0))+32))
	base.MemoryFill(m, F, i(0), l)
e:
	if l2 == 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+32))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(o) < u(n) {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = G
	g = n
f:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = H
	q = 4
	r = g + q
	if u(r) <= u(o) {
		f = f + q
		g = r
		goto f
	}
b:
	return l0
a:
	return 0
}
func Fn45856(m *base.Module, l0 int32) int32 {
	var z u
	a := m.M
	var A, C, c, g, n, D, o, E, q, F, G, H, J, K, h, L i
	var r, N, O, P, Q, R, S, T, V, s, t, W, X, d, Y, w i
	var f, e, Z, x, j, y, l, aa, ab i
	_, _ = D, ab
	A = 0
	C = m.G0
	c = C - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	D = Fn9563(m, n+4, A)
	a = m.M
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	E = *I(p.Add(a, k[16]))
	if E != 0 {
		goto e
	}
	q = 0
	Fn52178(m, 1794, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = o
b:
	Y = 0
	w = *I(p.Add(a, k[8]))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(Y)
	f = w + 4
f:
	z++
	if z&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	x = 0
	j = e & 2147483647
	if j == 1 {
		goto g
	}
	y = e + -1
h:
	if j == 2147483647 {
		goto i
	}
	l = y
j:
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(e), base.Ui32(l)))
	if e != aa {
		goto f
	}
	if l != 0 {
		goto c
	}
	if Z != 0 {
		goto k
	}
	if -1 < e {
		goto c
	}
k:
	ab = Fn9368(m, f, j)
	a = m.M
c:
	m.G0 = c + 32
	return d
e:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 650, 1))))
	if G != 0 {
		goto l
	}
	H = Fn45855(m, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		d = base.B2i32(H != 0)
		goto b
	}
a:
	return 0
l:
	K = *I(p.Add(a, v(u(g))+640))
	h = Fn45594(m, 18381844, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto m
	}
	r = h + 1516
	N = Fn9471(m, r, 230721)
	a = m.M
	if N != 0 {
		goto d
	}
	O = Fn23811(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = r
	*I(p.Add(a, v(u(c))+16)) = 881135
	Fn52178(m, 3139, 0, c+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 1
	goto b
m:
	s = 1
	t = *I(p.Add(a, v(u(g))+640))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if W == 0 {
		d = s
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = t
	Fn52178(m, 3074, 0, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = s
	goto b
d:
	R = *I(p.Add(a, v(u(l0))+1024))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 904, 1))))
	T = Fn45790(m, l0, h, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = base.B2i32(T != 0)
	goto b
g:
	y = x
	goto h
i:
	l = x
	goto j
}
func Fn46397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, o, e, h, q, r, s, t, w, x, k, y, f, z, A, C i
	var D, l, E, F, G, H, J, K, c, L, N, O, P, Q, d, R i
	var S, T, U, n, V, W, X i
	var Y j
	g = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 15, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18385280, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i, i) i)(m, h, q, r, e+15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		d = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if w == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 140, 4)))
	f = m.T0[y].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		d = g
		goto a
	}
	A = i(*B(p.Add(a, v(u(e))+15)))
	if A != 1 {
		c = f
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-148)), 0, 4)))
	l = f + D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		d = f
		goto a
	}
	c = f
b:
	L = Fn46395(m, l0, c, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		d = c
		goto a
	}
	if L != 0 {
		n = 1
		goto e
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	P = Fn46998(m, O, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		d = c
		goto a
	}
	n = P
e:
	if c == 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	m.T0[W].(func(*base.Module, i))(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
f:
	m.G0 = e + 16
	return n
a:
	R = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	if d == 0 {
		goto g
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 8, 4)))
	m.T0[T].(func(*base.Module, i))(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
g:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
c:
	return 0
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 136, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		d = g
		goto a
	}
	c = J
	goto b
}
func Fn46595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, d, h, e, k, f, l, n, b, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q j
	g = m.G0
	c = g - 64
	m.G0 = c
	d = Fn46380(m, c+32, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	e = Fn9013(m, 32, 9685386)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	f = Fn46614(m, e, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = l3
	*I(p.Add(a, v(u(f))+24)) = l4
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	b = Fn46614(m, c, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	Fn46615(m, c+56, l0+12, b, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	y = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, z)
	a = m.M
f:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, u(b)))
	Fn9058(m, B)
	a = m.M
g:
	Fn46616(m, l0, c+28)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < J {
		goto h
	}
	K = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, K)
	a = m.M
h:
	L = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < L {
		goto i
	}
	N = *I(p.Add(a, u(d)))
	Fn9058(m, N)
	a = m.M
i:
	m.G0 = c + 64
	return
b:
	return
a:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if -1 < E {
		goto j
	}
	F = *I(p.Add(a, v(u(d))+12))
	Fn9058(m, F)
	a = m.M
j:
	G = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < G {
		goto k
	}
	H = *I(p.Add(a, u(d)))
	Fn9058(m, H)
	a = m.M
k:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto b
d:
	n = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, e)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
e:
	r = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < s {
		goto l
	}
	t = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, t)
	a = m.M
l:
	w = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < w {
		goto m
	}
	x = *I(p.Add(a, u(b)))
	Fn9058(m, x)
	a = m.M
m:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn47944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, b, n, o, d, q, f, r, g, s, t, w, x, y, e i
	var z, h, A, k, B, C, D, E, F, G, H, J, K, L, N, O i
	var P j
	_, _, _, _, _, _ = q, z, B, F, K, N
	l = m.G0
	c = l - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 23, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	f = l1 + 12
d:
	r = *I(p.Add(a, v(u(l1))+16))
	if d < 0 {
		goto e
	}
	g = d
f:
	s = Fn9639(m, b+8, f, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9639(m, s, 1028868, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 39, 1))))
	z = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	h = l1 + 28
h:
	A = *I(p.Add(a, v(u(l1))+32))
	if e < 0 {
		goto i
	}
	k = e
j:
	B = Fn9639(m, w, h, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	H = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < H {
		goto k
	}
	J = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, J)
	a = m.M
k:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	K = Fn8423(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn8075(m, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	E = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = Fn23160(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
a:
	return
c:
	f = o
	goto d
e:
	g = r
	goto f
g:
	h = y
	goto h
i:
	k = A
	goto j
}
func Fn50576(m *base.Module) {
	a := m.M
	var d, b, e, f, g, h, l, n, o, c, q, r, s, t, w, x i
	var y, z, A, B i
	var C, D, E j
	_, _, _, _, _ = e, g, n, r, A
	d = m.G0
	b = d - 80
	m.G0 = b
	base.MemoryCopy(m, b+24, i(11081680), i(44))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 11
	*I(p.Add(a, v(u(b))+72)) = b + 24
	C = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+16)) = C
	e = Fn46662(m, 18389796, b+16, b+71)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn9255(m, 21369, 0, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389812, 8))) = 0
	*I(p.Add(a, k[17])) = 18389812
	n = Fn9255(m, 21370, l, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn11138(m, b+24, 24521)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+76)) = 1
	*I(p.Add(a, v(u(b))+72)) = c
	D = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = D
	r = Fn48750(m, 18389820, b+8, b+71)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto c
	}
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
c:
	A = Fn9255(m, 21371, 0, 1024)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
b:
	t = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < w {
		goto d
	}
	x = *I(p.Add(a, u(c)))
	Fn9058(m, x)
	a = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn51358(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, n, o, f, q, d, r, s, t, w, x, y, z, A i
	var C, D, g, E, F, G, H, e, J, K, L, N, O, P, Q, R i
	var T, h i
	var U, V j
	_ = K
	k = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(k)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 96, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = Fn11138(m, c, 438499)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, f, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, u(d)))
	Fn9058(m, D)
	a = m.M
e:
	g = 0
	if w == g {
		h = g
		goto f
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	e = Fn11138(m, c, 438499)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = Fn46402(m, G, e, c+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto h
	}
	R = *I(p.Add(a, u(e)))
	Fn9058(m, R)
	a = m.M
h:
	T = i(*B(p.Add(a, v(u(c))+15)))
	h = T
f:
	m.G0 = c + 16
	return h & 1
d:
	y = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto i
	}
	A = *I(p.Add(a, u(d)))
	Fn9058(m, A)
	a = m.M
i:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
a:
	return 0
b:
	goto a
g:
	N = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto j
	}
	P = *I(p.Add(a, u(e)))
	Fn9058(m, P)
	a = m.M
j:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
}
func Fn51937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, b, k, l, n, o, q, r, s, t, w, g, c, x, y i
	var z, A, B, C, d, D, E, F, G, H, K, L i
	var f, N, O, P, Q, R j
	_, _, _, _ = o, r, t, K
	h = m.G0
	e = h - 48
	m.G0 = e
	b = Fn17736(m, e+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, v(u(b))+12)) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	Fn17737(m, b, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	t = Fn8424(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = P
	g = 20
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8)))
	*J(p.Add(a, v(u(b))+28)) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*J(p.Add(a, v(u(l0))+28)) = R
	if c == 0 {
		goto b
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	m.T0[z].(func(*base.Module, i))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = C
	d = *I(p.Add(a, v(u(b))+32))
	if d == 0 {
		goto c
	}
	D = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if D != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	m.T0[F].(func(*base.Module, i))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	K = Fn8423(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = e + 48
		return l0
	}
a:
	return 0
d:
	n = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	o = Fn17566(m, b+28)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn8423(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn52018(m *base.Module, l0 int32) int32 {
	f := m.M
	var d, B, w, g, C, x, D, E, F, h, e, y, a, j, c, z i
	var G, k, H, l, J, n, K, o, L, q, N, r, O, s, P, A i
	var Q, b, t i
	d = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		return 0
	}
	if d < 1 {
		t = d
		goto b
	}
	B = *I(p.Add(f, u(l0)))
	w = 8
	g = 9
	C = base.I32_div_s(B+w, g)
	x = 2
	D = base.I32_div_u_s(d+w, g)
	E = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = base.I32_rem_u_s(d+-1, g)
	h = C<<(uint(x)%32) + D<<(uint(x)%32) + E + -4
	e = d
	y = F + 1
j:
	a = *I(p.Add(f, base.MemoryEA(m, v(u(h)), 0, 4)))
	if a != 0 {
		goto k
	}
	j = e - y
	if 0 < j {
		h = h + -4
		e = j
		y = 9
		goto j
	}
	t = j
b:
	return t
k:
	c = 0
	z = base.I32_rem_u_s(e+-1, i(9))
	switch z {
	default:
		A = z
	case 1:
		s = c
		goto c
	case 2:
		r = c
		goto d
	case 3:
		q = c
		goto e
	case 4:
		o = c
		goto f
	case 5:
		n = c
		goto g
	case 6:
		l = c
		goto h
	case 7:
		k = c
		goto i
	case 8:
		goto l
	}
m:
	Q = base.I32_rem_u_s(a, i(1000000000))
	b = A + base.B2i32(Q == 0)
a:
	t = e - b
	goto b
c:
	P = base.I32_rem_u_s(a, i(100000000))
	if P != 0 {
		b = s
		goto a
	}
	A = s + 1
	goto m
d:
	O = base.I32_rem_u_s(a, i(10000000))
	if O != 0 {
		b = r
		goto a
	}
	s = r + 1
	goto c
e:
	N = base.I32_rem_u_s(a, i(1000000))
	if N != 0 {
		b = q
		goto a
	}
	r = q + 1
	goto d
f:
	L = base.I32_rem_u_s(a, i(100000))
	if L != 0 {
		b = o
		goto a
	}
	q = o + 1
	goto e
g:
	K = base.I32_rem_u_s(a, i(10000))
	if K != 0 {
		b = n
		goto a
	}
	o = n + 1
	goto f
h:
	J = base.I32_rem_u_s(a, i(1000))
	if J != 0 {
		b = l
		goto a
	}
	n = l + 1
	goto g
i:
	H = base.I32_rem_u_s(a, i(100))
	if H != 0 {
		b = k
		goto a
	}
	l = k + 1
	goto h
l:
	G = base.I32_rem_u_s(a, i(10))
	if G != 0 {
		b = 0
		goto a
	}
	k = 1
	goto i
}
func Fn52063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, k, b, f, w, x, y, g, z, l, A, n, c, C, D, E i
	var F, o, h, G, q, H, J, K, d, r, j, s, e i
	t = m.G0
	k = 16
	b = t - k
	m.G0 = b
	f = 255
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3&f)), 11140576, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l3)>>8)&f)), 11140576, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l3)>>(uint(k)%32))&f)), 11140576, 1))))
	g = l3 & 2147483647
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(g)>>24))), 11140576, 1))))
	l = 1
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	n = base.I32_rem_u_s(g, A)
	c = Fn52052(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		e = l
		goto b
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if D != 0 {
		goto d
	}
	E = Fn52058(m, l0, c, n, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		e = l
		goto b
	}
d:
	o = x<<16 | w<<24 | y<<8 | z
	h = Fn52064(m, c, o|1, -1, l2, b+4, l1, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		d = h
		goto c
	}
	if h != 0 {
		d = h
		goto c
	}
	q = Fn52052(m, l0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	e = 1
b:
	m.G0 = b + 16
	return e
a:
	return 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if d == 0 {
		goto f
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), u(r))
f:
	j = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), u(j))
	if d != 0 {
		goto g
	}
	s = j
h:
	e = s
	goto b
e:
	J = Fn52064(m, q, 1, o, l2, b+4, l1, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = J
	goto c
g:
	s = r + 16
	goto h
}
func Fn52064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var r u
	a := m.M
	var d, s, t, j, w, k, x, c, y, z, f, l, A, B, C, g i
	var D, E, b, F, G, H, h, e, J, K, n, L, N, o, q, O i
	_, _ = t, z
	d = l0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
f:
	r++
	if r&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, u(l4)))
	t = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(0), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4))) = j
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(4), 4))), u(j))
	w = *I(p.Add(a, u(l4)))
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	x = *I(p.Add(a, v(u(l4))+4))
	if k != x {
		goto f
	}
	if k == 0 {
		goto b
	}
	c = d
c:
	y = *I(p.Add(a, v(u(l4))+4))
	z = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4)))))
	l = f & -2
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4))) = l
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(0), 4))), u(l))
	A = *I(p.Add(a, v(u(l4))+4))
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4)))))
	if f != B {
		goto c
	}
	C = *I(p.Add(a, v(u(l4))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	D = *I(p.Add(a, u(l4)))
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4)))))
	b = *I(p.Add(a, v(u(l4))+4))
	if E != b {
		d = c
		goto a
	}
	if f&1 != 0 {
		goto g
	}
	if u(g) < u(l1) {
		h = c
		e = b
		goto d
	}
	if u(l2) < u(g) {
		goto b
	}
	if g&1 != 0 {
		goto h
	}
	h = b
	e = b
d:
	*I(p.Add(a, u(l4))) = e
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(8), 4))), u(e))
	o = h
i:
	q = *I(p.Add(a, v(u(l4))+8))
	*I(p.Add(a, v(u(l4))+4)) = q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l5, i(4), 4))), u(q))
	O = *I(p.Add(a, v(u(l4))+4))
	if O != 0 {
		c = o
		goto c
	}
b:
	return 0
g:
	J = *I(p.Add(a, u(l4)))
	K = *I(p.Add(a, v(u(l4))+8))
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, J, i(0), 4))), base.Ui32(b), base.Ui32(K)))
	if n == b {
		goto j
	}
	*I(p.Add(a, v(u(l4))+4)) = n
	d = c
	goto a
h:
	F = m.T0[l3].(func(*base.Module, i, i) i)(m, b+16, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F != 0 {
		return 1
	}
	H = *I(p.Add(a, v(u(l4))+4))
	h = c
	e = H
	goto d
e:
	return 0
j:
	L = *I(p.Add(a, v(u(l4))+4))
	Fn52047(m, l5, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	o = c
	goto i
}
func Fn53109(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, e, h, z, A, j, B, k, l, n, o, c, C, b, D i
	var E, F, G, H, J, K, L, N, O, P, Q, R, S, T, U, d i
	var q, V, W, r, s, t, w, x, y i
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 444, 4)))
	if h == 64 {
		goto c
	}
	z = *I(p.Add(a, v(u(e))+120))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+h*112)), 0, 4)))
	j = f - A + -315
d:
	B = *I(p.Add(a, v(u(e))+364))
	if B != 0 {
		goto e
	}
	w = 65537
f:
	x = j + -5
	y = base.I32_div_u_s(x, w)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = x - y<<1
	return
c:
	j = f + -321
	goto d
e:
	k = 0
	l = k
	n = g
	o = k
	c = 65535
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(C+o<<2)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 376, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 168, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 15 {
		goto h
	}
	t = 1
i:
	w = t&65535 + 2
	goto f
j:
	t = d
	goto i
b:
	q = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 364, 4)))
	r = l + 1
	s = r & 65535
	if u(s) < u(W) {
		l = r
		n = q
		o = s
		c = d
		goto g
	}
	goto j
a:
	return
h:
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 164, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if u(c&65535) <= u(P) {
		d = c
		goto b
	}
	R = *I(p.Add(a, u(b)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 164, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto b
}
func Fn53138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, s, e, c, d, h, g, t, w, x, y, k, l, z, n, o i
	var q, r, A, C, D, E, F i
	var G, H, K, L, N, O, P j
	f = 0
	s = m.G0
	e = s - 32
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = 8
	g = d + h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, u(g))) = f
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	x = *I(p.Add(a, u(d)))
	*J(p.Add(a, u(d))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4)))
	*I(p.Add(a, u(g))) = y
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(d))) = G
	k = 28
	l = d + k
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = 20
	o = d + n
	H = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))) = b(f)
	*B(p.Add(a, u(c))) = b(f)
	q = e + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = H
	r = e + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4)))
	*I(p.Add(a, u(l))) = A
	L = *J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8)))
	*J(p.Add(a, u(o))) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, v(u(d))+12)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = K
	C = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < C {
	} else {
		D = *I(p.Add(a, u(c)))
		E = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, D, E&2147483647)
		a = m.M
	}
	*I(p.Add(a, v(u(c))+8)) = t
	*I(p.Add(a, v(u(c))+4)) = w
	*I(p.Add(a, u(c))) = x
	O = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = O
	P = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = P
	F = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = F
	m.G0 = e + 32
	return
}
func Fn53139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bf, c, al, K, L, bg, z, d, o, am, N, bh, bi, bj, bk, an i
	var ao, bl, ap, aq, ar, bm, bn, bo, bp, bq, O, as, P, br, A, e i
	var q, at, Q, bs, bt, bu, bv, au, bw, av, aw, ax, ay, bx, by, bz i
	var bA, bB, R, T, U, bC, C, f, r, az, V, bD, bE, bF, bG, aA i
	var bH, aB, aC, aD, bI, bJ, bK, bL, bM, W, aE, X, bN, D, g, s i
	var aF, Y, bO, bP, bQ, bR, aG, bS, aH, aI, aJ, aK, bT, bU, bV, bW i
	var bX, aL, Z, aa, bY, E, h, t, aM, ab, bZ, b0, b1, b2, aN, aO i
	var b3, aP, aQ, aR, b4, b5, b6, b7, b8, ac, ad, b9, F, k, w, ae i
	var ca, cb, cc, cd, aS, aT, ce, aU, aV, aW, aX, cf, cg, ch, ci, cj i
	var aY, af, ag, ck, G, l, x, ah, cl, cm, cn, co, aZ, a0, cp, a1 i
	var a2, a3, a4, cq, cr, cs, ct, cu, a5, a6, ai, cv, H, n, y, a7 i
	var aj, cw, cx, cy, cz, a8, a9, cA, ba, bb, bc, bd, cB, cC, cD, cE i
	var cF i
	var be, cG, ak, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT j
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 j
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp j
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF j
	var dG, dH, dI, dJ, dK j
	bf = m.G0
	c = bf - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0
	*I(p.Add(a, v(u(c))+8)) = l2
	*I(p.Add(a, v(u(c))+4)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	*I(p.Add(a, v(u(c))+24)) = l1
	*I(p.Add(a, v(u(c))+20)) = l2
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if v(cG) < v(ak) {
		if v(be) <= v(ak) {
			W = 28
			aE = 24
			X = 0
			bN = m.G0
			D = bN - 32
			m.G0 = D
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 4)))
			aF = 8
			Y = s + aF
			bO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
			*I(p.Add(a, u(Y))) = X
			bP = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
			bQ = *I(p.Add(a, u(s)))
			*J(p.Add(a, u(s))) = 0
			bR = *I(p.Add(a, base.MemoryEA(m, v(u(g+aF)), 0, 4)))
			*I(p.Add(a, u(Y))) = bR
			c4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
			*J(p.Add(a, u(s))) = c4
			aG = s + W
			bS = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
			aH = 20
			aI = s + aH
			c5 = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
			c6 = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8)))
			*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))) = b(X)
			*B(p.Add(a, u(g))) = b(X)
			aJ = D + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = c5
			aK = D + aE
			*I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4))) = bS
			bT = *I(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 4)))
			*I(p.Add(a, u(aG))) = bT
			c7 = *J(p.Add(a, base.MemoryEA(m, v(u(g+aH)), 0, 8)))
			*J(p.Add(a, u(aI))) = c7
			c8 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 8)))
			*J(p.Add(a, v(u(s))+12)) = c8
			*J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8))) = c6
			bU = i(*S(p.Add(a, v(u(g))+11)))
			if -1 < bU {
			} else {
				bV = *I(p.Add(a, u(g)))
				bW = *I(p.Add(a, v(u(g))+8))
				Fn9018(m, bV, bW&2147483647)
				a = m.M
			}
			*I(p.Add(a, v(u(g))+8)) = bO
			*I(p.Add(a, v(u(g))+4)) = bP
			*I(p.Add(a, u(g))) = bQ
			c9 = *J(p.Add(a, v(u(D))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 8))) = c9
			da = *J(p.Add(a, u(aJ)))
			*J(p.Add(a, base.MemoryEA(m, v(u(g+20)), 0, 8))) = da
			bX = *I(p.Add(a, u(aK)))
			*I(p.Add(a, base.MemoryEA(m, v(u(g+28)), 0, 4))) = bX
			m.G0 = D + 32
			db = *J(p.Add(a, v(u(l1))+16))
			dc = *J(p.Add(a, v(u(l2))+16))
			if v(dc) <= v(db) {
			} else {
				aL = 24
				Z = 20
				aa = 0
				bY = m.G0
				E = bY - 32
				m.G0 = E
				h = *I(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 4)))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c+aL)), 0, 4)))
				aM = 8
				ab = t + aM
				bZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
				*I(p.Add(a, u(ab))) = aa
				b0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
				b1 = *I(p.Add(a, u(t)))
				*J(p.Add(a, u(t))) = 0
				b2 = *I(p.Add(a, base.MemoryEA(m, v(u(h+aM)), 0, 4)))
				*I(p.Add(a, u(ab))) = b2
				dd = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				*J(p.Add(a, u(t))) = dd
				aN = 28
				aO = t + aN
				b3 = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
				aP = t + Z
				de = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
				df = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 8)))
				*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))) = b(aa)
				*B(p.Add(a, u(h))) = b(aa)
				aQ = E + 16
				*J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8))) = de
				aR = E + aL
				*I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4))) = b3
				b4 = *I(p.Add(a, base.MemoryEA(m, v(u(h+aN)), 0, 4)))
				*I(p.Add(a, u(aO))) = b4
				dg = *J(p.Add(a, base.MemoryEA(m, v(u(h+Z)), 0, 8)))
				*J(p.Add(a, u(aP))) = dg
				dh = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8)))
				*J(p.Add(a, v(u(t))+12)) = dh
				*J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8))) = df
				b5 = i(*S(p.Add(a, v(u(h))+11)))
				if -1 < b5 {
				} else {
					b6 = *I(p.Add(a, u(h)))
					b7 = *I(p.Add(a, v(u(h))+8))
					Fn9018(m, b6, b7&2147483647)
					a = m.M
				}
				*I(p.Add(a, v(u(h))+8)) = bZ
				*I(p.Add(a, v(u(h))+4)) = b0
				*I(p.Add(a, u(h))) = b1
				di = *J(p.Add(a, v(u(E))+8))
				*J(p.Add(a, base.MemoryEA(m, v(u(h+12)), 0, 8))) = di
				dj = *J(p.Add(a, u(aQ)))
				*J(p.Add(a, base.MemoryEA(m, v(u(h+20)), 0, 8))) = dj
				b8 = *I(p.Add(a, u(aR)))
				*I(p.Add(a, base.MemoryEA(m, v(u(h+28)), 0, 4))) = b8
				m.G0 = E + 32
			}
		} else {
			R = 28
			T = 20
			U = 0
			bC = m.G0
			C = bC - 32
			m.G0 = C
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c+T)), 0, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(c+R)), 0, 4)))
			az = 8
			V = r + az
			bD = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
			*I(p.Add(a, u(V))) = U
			bE = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
			bF = *I(p.Add(a, u(r)))
			*J(p.Add(a, u(r))) = 0
			bG = *I(p.Add(a, base.MemoryEA(m, v(u(f+az)), 0, 4)))
			*I(p.Add(a, u(V))) = bG
			cX = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			*J(p.Add(a, u(r))) = cX
			aA = r + R
			bH = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
			aB = r + T
			cY = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
			cZ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 8)))
			*B(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))) = b(U)
			*B(p.Add(a, u(f))) = b(U)
			aC = C + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = cY
			aD = C + 24
			*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = bH
			bI = *I(p.Add(a, base.MemoryEA(m, v(u(f+R)), 0, 4)))
			*I(p.Add(a, u(aA))) = bI
			c0 = *J(p.Add(a, base.MemoryEA(m, v(u(f+T)), 0, 8)))
			*J(p.Add(a, u(aB))) = c0
			c1 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 8)))
			*J(p.Add(a, v(u(r))+12)) = c1
			*J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = cZ
			bJ = i(*S(p.Add(a, v(u(f))+11)))
			if -1 < bJ {
			} else {
				bK = *I(p.Add(a, u(f)))
				bL = *I(p.Add(a, v(u(f))+8))
				Fn9018(m, bK, bL&2147483647)
				a = m.M
			}
			*I(p.Add(a, v(u(f))+8)) = bD
			*I(p.Add(a, v(u(f))+4)) = bE
			*I(p.Add(a, u(f))) = bF
			c2 = *J(p.Add(a, v(u(C))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 8))) = c2
			c3 = *J(p.Add(a, u(aC)))
			*J(p.Add(a, base.MemoryEA(m, v(u(f+20)), 0, 8))) = c3
			bM = *I(p.Add(a, u(aD)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f+28)), 0, 4))) = bM
			m.G0 = C + 32
		}
	} else {
		if v(be) <= v(ak) {
		} else {
			al = 24
			K = 20
			L = 0
			bg = m.G0
			z = bg - 32
			m.G0 = z
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 4)))
			am = 8
			N = o + am
			bh = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
			*I(p.Add(a, u(N))) = L
			bi = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
			bj = *I(p.Add(a, u(o)))
			*J(p.Add(a, u(o))) = 0
			bk = *I(p.Add(a, base.MemoryEA(m, v(u(d+am)), 0, 4)))
			*I(p.Add(a, u(N))) = bk
			cH = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
			*J(p.Add(a, u(o))) = cH
			an = 28
			ao = o + an
			bl = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
			ap = o + K
			cI = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
			cJ = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8)))
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))) = b(L)
			*B(p.Add(a, u(d))) = b(L)
			aq = z + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = cI
			ar = z + al
			*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = bl
			bm = *I(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 4)))
			*I(p.Add(a, u(ao))) = bm
			cK = *J(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 8)))
			*J(p.Add(a, u(ap))) = cK
			cL = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8)))
			*J(p.Add(a, v(u(o))+12)) = cL
			*J(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8))) = cJ
			bn = i(*S(p.Add(a, v(u(d))+11)))
			if -1 < bn {
			} else {
				bo = *I(p.Add(a, u(d)))
				bp = *I(p.Add(a, v(u(d))+8))
				Fn9018(m, bo, bp&2147483647)
				a = m.M
			}
			*I(p.Add(a, v(u(d))+8)) = bh
			*I(p.Add(a, v(u(d))+4)) = bi
			*I(p.Add(a, u(d))) = bj
			cM = *J(p.Add(a, v(u(z))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = cM
			cN = *J(p.Add(a, u(aq)))
			*J(p.Add(a, base.MemoryEA(m, v(u(d+20)), 0, 8))) = cN
			bq = *I(p.Add(a, u(ar)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4))) = bq
			m.G0 = z + 32
			cO = *J(p.Add(a, v(u(l0))+16))
			cP = *J(p.Add(a, v(u(l1))+16))
			if v(cP) <= v(cO) {
			} else {
				O = 28
				as = 24
				P = 0
				br = m.G0
				A = br - 32
				m.G0 = A
				e = *I(p.Add(a, base.MemoryEA(m, v(u(c+as)), 0, 4)))
				q = *I(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 4)))
				at = 8
				Q = q + at
				bs = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
				*I(p.Add(a, u(Q))) = P
				bt = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
				bu = *I(p.Add(a, u(q)))
				*J(p.Add(a, u(q))) = 0
				bv = *I(p.Add(a, base.MemoryEA(m, v(u(e+at)), 0, 4)))
				*I(p.Add(a, u(Q))) = bv
				cQ = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				*J(p.Add(a, u(q))) = cQ
				au = q + O
				bw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
				av = 20
				aw = q + av
				cR = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
				cS = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 8)))
				*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(P)
				*B(p.Add(a, u(e))) = b(P)
				ax = A + 16
				*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = cR
				ay = A + as
				*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = bw
				bx = *I(p.Add(a, base.MemoryEA(m, v(u(e+O)), 0, 4)))
				*I(p.Add(a, u(au))) = bx
				cT = *J(p.Add(a, base.MemoryEA(m, v(u(e+av)), 0, 8)))
				*J(p.Add(a, u(aw))) = cT
				cU = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 8)))
				*J(p.Add(a, v(u(q))+12)) = cU
				*J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = cS
				by = i(*S(p.Add(a, v(u(e))+11)))
				if -1 < by {
				} else {
					bz = *I(p.Add(a, u(e)))
					bA = *I(p.Add(a, v(u(e))+8))
					Fn9018(m, bz, bA&2147483647)
					a = m.M
				}
				*I(p.Add(a, v(u(e))+8)) = bs
				*I(p.Add(a, v(u(e))+4)) = bt
				*I(p.Add(a, u(e))) = bu
				cV = *J(p.Add(a, v(u(A))+8))
				*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = cV
				cW = *J(p.Add(a, u(ax)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 8))) = cW
				bB = *I(p.Add(a, u(ay)))
				*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = bB
				m.G0 = A + 32
			}
		}
	}
	dk = *J(p.Add(a, v(u(l2))+16))
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	if v(dl) <= v(dk) {
	} else {
		ac = 8
		ad = 0
		b9 = m.G0
		F = b9 - 32
		m.G0 = F
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 4)))
		ae = w + ac
		ca = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
		*I(p.Add(a, u(ae))) = ad
		cb = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
		cc = *I(p.Add(a, u(w)))
		*J(p.Add(a, u(w))) = 0
		cd = *I(p.Add(a, base.MemoryEA(m, v(u(k+ac)), 0, 4)))
		*I(p.Add(a, u(ae))) = cd
		dm = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		*J(p.Add(a, u(w))) = dm
		aS = 28
		aT = w + aS
		ce = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
		aU = 20
		aV = w + aU
		dn = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
		do = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 8)))
		*B(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))) = b(ad)
		*B(p.Add(a, u(k))) = b(ad)
		aW = F + 16
		*J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8))) = dn
		aX = F + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4))) = ce
		cf = *I(p.Add(a, base.MemoryEA(m, v(u(k+aS)), 0, 4)))
		*I(p.Add(a, u(aT))) = cf
		dp = *J(p.Add(a, base.MemoryEA(m, v(u(k+aU)), 0, 8)))
		*J(p.Add(a, u(aV))) = dp
		dq = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8)))
		*J(p.Add(a, v(u(w))+12)) = dq
		*J(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8))) = do
		cg = i(*S(p.Add(a, v(u(k))+11)))
		if -1 < cg {
		} else {
			ch = *I(p.Add(a, u(k)))
			ci = *I(p.Add(a, v(u(k))+8))
			Fn9018(m, ch, ci&2147483647)
			a = m.M
		}
		*I(p.Add(a, v(u(k))+8)) = ca
		*I(p.Add(a, v(u(k))+4)) = cb
		*I(p.Add(a, u(k))) = cc
		dr = *J(p.Add(a, v(u(F))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 8))) = dr
		ds = *J(p.Add(a, u(aW)))
		*J(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 8))) = ds
		cj = *I(p.Add(a, u(aX)))
		*I(p.Add(a, base.MemoryEA(m, v(u(k+28)), 0, 4))) = cj
		m.G0 = F + 32
		dt = *J(p.Add(a, v(u(l1))+16))
		du = *J(p.Add(a, v(u(l2))+16))
		if v(du) <= v(dt) {
		} else {
			aY = 12
			af = 8
			ag = 0
			ck = m.G0
			G = ck - 32
			m.G0 = G
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(c+aY)), 0, 4)))
			ah = x + af
			cl = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
			*I(p.Add(a, u(ah))) = ag
			cm = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
			cn = *I(p.Add(a, u(x)))
			*J(p.Add(a, u(x))) = 0
			co = *I(p.Add(a, base.MemoryEA(m, v(u(l+af)), 0, 4)))
			*I(p.Add(a, u(ah))) = co
			dv = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
			*J(p.Add(a, u(x))) = dv
			aZ = 28
			a0 = x + aZ
			cp = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
			a1 = 20
			a2 = x + a1
			dw = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
			dx = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 8)))
			*B(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))) = b(ag)
			*B(p.Add(a, u(l))) = b(ag)
			a3 = G + 16
			*J(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 8))) = dw
			a4 = G + 24
			*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4))) = cp
			cq = *I(p.Add(a, base.MemoryEA(m, v(u(l+aZ)), 0, 4)))
			*I(p.Add(a, u(a0))) = cq
			dy = *J(p.Add(a, base.MemoryEA(m, v(u(l+a1)), 0, 8)))
			*J(p.Add(a, u(a2))) = dy
			dz = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8)))
			*J(p.Add(a, v(u(x))+12)) = dz
			*J(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8))) = dx
			cr = i(*S(p.Add(a, v(u(l))+11)))
			if -1 < cr {
			} else {
				cs = *I(p.Add(a, u(l)))
				ct = *I(p.Add(a, v(u(l))+8))
				Fn9018(m, cs, ct&2147483647)
				a = m.M
			}
			*I(p.Add(a, v(u(l))+8)) = cl
			*I(p.Add(a, v(u(l))+4)) = cm
			*I(p.Add(a, u(l))) = cn
			dA = *J(p.Add(a, v(u(G))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(l+aY)), 0, 8))) = dA
			dB = *J(p.Add(a, u(a3)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l+20)), 0, 8))) = dB
			cu = *I(p.Add(a, u(a4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l+28)), 0, 4))) = cu
			m.G0 = G + 32
			dC = *J(p.Add(a, v(u(l0))+16))
			dD = *J(p.Add(a, v(u(l1))+16))
			if v(dD) <= v(dC) {
			} else {
				a5 = 16
				a6 = 12
				ai = 0
				cv = m.G0
				H = cv - 32
				m.G0 = H
				n = *I(p.Add(a, base.MemoryEA(m, v(u(c+a6)), 0, 4)))
				y = *I(p.Add(a, base.MemoryEA(m, v(u(c+a5)), 0, 4)))
				a7 = 8
				aj = y + a7
				cw = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
				*I(p.Add(a, u(aj))) = ai
				cx = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
				cy = *I(p.Add(a, u(y)))
				*J(p.Add(a, u(y))) = 0
				cz = *I(p.Add(a, base.MemoryEA(m, v(u(n+a7)), 0, 4)))
				*I(p.Add(a, u(aj))) = cz
				dE = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
				*J(p.Add(a, u(y))) = dE
				a8 = 28
				a9 = y + a8
				cA = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
				ba = 20
				bb = y + ba
				dF = *J(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
				dG = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 8)))
				*B(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))) = b(ai)
				*B(p.Add(a, u(n))) = b(ai)
				bc = H + a5
				*J(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 8))) = dF
				bd = H + 24
				*I(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 4))) = cA
				cB = *I(p.Add(a, base.MemoryEA(m, v(u(n+a8)), 0, 4)))
				*I(p.Add(a, u(a9))) = cB
				dH = *J(p.Add(a, base.MemoryEA(m, v(u(n+ba)), 0, 8)))
				*J(p.Add(a, u(bb))) = dH
				dI = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 8)))
				*J(p.Add(a, v(u(y))+12)) = dI
				*J(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 8))) = dG
				cC = i(*S(p.Add(a, v(u(n))+11)))
				if -1 < cC {
				} else {
					cD = *I(p.Add(a, u(n)))
					cE = *I(p.Add(a, v(u(n))+8))
					Fn9018(m, cD, cE&2147483647)
					a = m.M
				}
				*I(p.Add(a, v(u(n))+8)) = cw
				*I(p.Add(a, v(u(n))+4)) = cx
				*I(p.Add(a, u(n))) = cy
				dJ = *J(p.Add(a, v(u(H))+8))
				*J(p.Add(a, base.MemoryEA(m, v(u(n+a6)), 0, 8))) = dJ
				dK = *J(p.Add(a, u(bc)))
				*J(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 8))) = dK
				cF = *I(p.Add(a, u(bd)))
				*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = cF
				m.G0 = H + 32
			}
		}
	}
	m.G0 = c + 32
	return
}
func Fn53375(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, j, q, O, y, P, l, Q, r, s, z, A, R, B, C, D i
	var E, F, t, S, T, n, G, d, b, e, H, V, o, W, J, K i
	var g, h, X, w, Y, L, c, Z, x, f, aa, ab, ac, ad, ae, af i
	var ag i
	_ = af
	N = m.G0
	j = N - 16
	m.G0 = j
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(O+l0&3<<2)), 256, 4)))
	Fn53366(m, y, 2250)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	n = y
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4))) = l0
	G = n + 4
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	H = base.I32_popcnt(b)
	if 1 < u(H) {
		goto h
	}
	o = (b + -1) & e
c:
	W = *I(p.Add(a, u(G)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(W+o<<2)), 0, 4)))
	if J == 0 {
		c = d
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if K == 0 {
		c = d
		goto a
	}
	g = K
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if e == h {
		goto j
	}
	if 1 < u(H) {
		goto k
	}
	w = h & (b + -1)
d:
	if w != o {
		c = d
		goto a
	}
l:
	L = *I(p.Add(a, u(g)))
	if L != 0 {
		g = L
		goto i
	}
	c = d
a:
	if c != 0 {
		goto m
	}
	x = 0
	f = n
e:
	aa = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(88), 4))), u(aa))
	ab = base.AtomicLoad32_8u(m, f, i(116))
	if ab != 1 {
		goto n
	}
	ac = 0
	base.AtomicStore32_8(m, f, i(116), ac)
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 4)))
	Fn57688(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = 0
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = ag + 1
n:
	m.G0 = j + 16
	return x + 128
f:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if l != 0 {
		goto o
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	F = Q + l0&63<<2
p:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn53366(m, t, 2250)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l0 != 0 {
		n = t
		goto g
	}
	T = *I(p.Add(a, k[19]))
	x = T
	f = t
	goto e
b:
	return 0
o:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	s = *I(p.Add(a, u(l)))
	if r != s {
		goto q
	}
	B = 0
r:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	D = 2
	if B != 0 {
		goto s
	}
	E = C + l0&63<<(uint(D)%32)
t:
	F = E
	goto p
q:
	z = Fn9494(m, s, l0, (r-s)>>2)
	a = m.M
	if z != 0 {
		goto u
	}
	A = r
v:
	R = *I(p.Add(a, v(u(l))+4))
	B = base.B2i32(A != R)
	goto r
u:
	A = z
	goto v
s:
	E = C + l0&3<<(uint(D)%32) + 256
	goto t
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	x = Z
	f = n
	goto e
h:
	if u(e) < u(b) {
		o = e
		goto c
	}
	V = base.I32_rem_u_s(e, b)
	o = V
	goto c
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Y != e {
		goto l
	}
	c = g
	goto a
k:
	if u(h) < u(b) {
		w = h
		goto d
	}
	X = base.I32_rem_u_s(h, b)
	w = X
	goto d
}
func Fn53376(m *base.Module, l0 int32) {
	a := m.M
	var P, l, r, Q, z, R, n, S, s, t, A, C, T, D, E, F i
	var G, H, w, V, W, o, J, e, c, f, K, X, q, Y, L, N i
	var h, j, Z, x, aa, O, d, ab, y, g, ac, ad, ae, af, ag, ah i
	var ai, aj i
	_ = ai
	P = m.G0
	l = P - 16
	m.G0 = l
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Q+l0&3<<2)), 256, 4)))
	Fn53366(m, z, 2281)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	o = z
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l0
	J = o + 4
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if c == e {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	K = base.I32_popcnt(c)
	if 1 < u(K) {
		goto h
	}
	q = (c + -1) & f
c:
	Y = *I(p.Add(a, u(J)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(Y+q<<2)), 0, 4)))
	if L == 0 {
		d = e
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if N == 0 {
		d = e
		goto a
	}
	h = N
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if f == j {
		goto j
	}
	if 1 < u(K) {
		goto k
	}
	x = j & (c + -1)
d:
	if x != q {
		d = e
		goto a
	}
l:
	O = *I(p.Add(a, u(h)))
	if O != 0 {
		h = O
		goto i
	}
	d = e
a:
	if d != 0 {
		goto m
	}
	y = 0
	g = o
e:
	ac = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 73, 1))) = b(ac)
	ad = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(88), 4))), u(ad))
	ae = base.AtomicLoad32_8u(m, g, i(116))
	if ae != 1 {
		goto n
	}
	af = 0
	base.AtomicStore32_8(m, g, i(116), af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4)))
	Fn57688(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = aj + 1
n:
	m.G0 = l + 16
	return
f:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n != 0 {
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	H = S + l0&63<<2
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	Fn53366(m, w, 2281)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if l0 != 0 {
		o = w
		goto g
	}
	W = *I(p.Add(a, k[19]))
	y = W
	g = w
	goto e
b:
	return
o:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	t = *I(p.Add(a, u(n)))
	if s != t {
		goto q
	}
	D = 0
r:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	F = 2
	if D != 0 {
		goto s
	}
	G = E + l0&63<<(uint(F)%32)
t:
	H = G
	goto p
q:
	A = Fn9494(m, t, l0, (s-t)>>2)
	a = m.M
	if A != 0 {
		goto u
	}
	C = s
v:
	T = *I(p.Add(a, v(u(n))+4))
	D = base.B2i32(C != T)
	goto r
u:
	C = A
	goto v
s:
	G = E + l0&3<<(uint(F)%32) + 256
	goto t
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = ab
	g = o
	goto e
h:
	if u(f) < u(c) {
		q = f
		goto c
	}
	X = base.I32_rem_u_s(f, c)
	q = X
	goto c
j:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if aa != f {
		goto l
	}
	d = h
	goto a
k:
	if u(j) < u(c) {
		x = j
		goto d
	}
	Z = base.I32_rem_u_s(j, c)
	x = Z
	goto d
}
func Fn54191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, c, k, d, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, J j
	_ = D
	e = m.G0
	b = e - 32
	m.G0 = b
	Fn54187(m, l0, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn53926(m, b+20, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = Fn9646(m, b+8, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = Fn53440(m, b+20, c, 2, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto d
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
d:
	x = Fn9478(m, d)
	a = m.M
	if u(x+1) <= u(l3) {
		goto e
	}
	Fn58989(m, 1077362, 517148, 4757)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	D = Fn9465(m, l2, d)
	a = m.M
	Fn9058(m, d)
	a = m.M
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < E {
		goto f
	}
	F = *I(p.Add(a, v(u(b))+20))
	G = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, F, G&2147483647)
	a = m.M
f:
	m.G0 = b + 32
	return
b:
	z = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
c:
	n = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < o {
		goto h
	}
	q = *I(p.Add(a, u(c)))
	r = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto b
}
func Fn54284(m *base.Module, l0 int32) {
	a := m.M
	var g, S, T, x, V, y, W, X, k, z, l, Y, A, Z, aa, ab i
	var ac, b, ad, n, C, ae, D, o, E, q, af, F, G, h, j, r i
	var ag, H, ah, d, J, c, ai, K, L, aj, ak, al, e, f, N, O i
	var s, P, am, an, ao, t, Q, ap, w, R, aq i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if g == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = g
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn9018(m, g, S-g)
	a = m.M
g:
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(468), 4)))))
	if T != 2 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	if x == 0 {
		goto b
	}
	Fn54285(m, x)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+448))
	if y == 0 {
		goto b
	}
	Fn9058(m, y)
	a = m.M
b:
	W = i(*B(p.Add(a, v(u(l0))+33)))
	if W&16 == 0 {
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if z == k {
		goto h
	}
	l = z
i:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 916, 4))) = 0
	A = *I(p.Add(a, v(u(l))+4))
	if A != k {
		l = A
		goto i
	}
h:
	Fn53150(m, l0+396)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+432))
	Fn53150(m, aa+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+432))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if b == 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if ad == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = 0
	n = *I(p.Add(a, v(u(b))+4))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ae = *I(p.Add(a, u(b)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C
	if n == b {
		goto f
	}
	o = n
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn9058(m, o)
	a = m.M
	if E != b {
		o = E
		goto j
	}
f:
	Fn9058(m, b)
	a = m.M
e:
	q = *I(p.Add(a, v(u(l0))+44))
	if q&1048576 == 0 {
		goto c
	}
	af = i(*B(p.Add(a, v(u(l0))+33)))
	if af&32 == 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(l0))+40))
	if q&67108864 != 0 {
		goto k
	}
	G = 1047552
l:
	if F&G == 0 {
		goto c
	}
	h = q
	j = F
	r = 0
m:
	ag = *I(p.Add(a, v(u(l0))+60))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ag+r*12)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 5, 1))))
	if ah&32 == 0 {
		e = h
		f = j
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 36, 4)))
	if d == 0 {
		e = h
		f = j
		goto d
	}
	J = d
n:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if c == d {
		e = h
		f = j
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if ai != l0 {
		J = c
		goto n
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = K
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, v(u(d))+8)) = aj + -1
	Fn9058(m, c)
	a = m.M
	ak = *I(p.Add(a, v(u(l0))+40))
	al = *I(p.Add(a, v(u(l0))+44))
	e = al
	f = ak
d:
	N = r + 1
	if e&67108864 != 0 {
		goto o
	}
	O = 10
p:
	if u(N) < u(i(u(f)>>(uint(O)%32))&1023) {
		h = e
		j = f
		r = N
		goto m
	}
c:
	s = *I(p.Add(a, v(u(l0))+56))
	P = 0
	*I(p.Add(a, v(u(l0))+56)) = P
	if s == P {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	m.T0[an].(func(*base.Module, i))(m, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	t = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	Fn59059(m, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if Q == 0 {
		goto r
	}
	w = Q
s:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn59057(m, t, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if R != 0 {
		w = R
		goto s
	}
r:
	return
a:
	return
k:
	G = 1072693248
	goto l
o:
	O = 20
	goto p
}
func Fn54443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, q, r, s, l, t, w, x, n, e, y, f, g, z i
	var k, A, C, D, E, F, G, K, L i
	var N, O j
	_ = t
	o = m.G0
	c = o - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA32(m, u(l0), 24, 28)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 16, 20))) = d
	q = *I(p.Add(a, base.MemoryEA32(m, u(l0), 28, 32)))
	*I(p.Add(a, base.MemoryEA32(m, u(c), 20, 24))) = q
	r = *I(p.Add(a, v(u(l0))+20))
	s = *I(p.Add(a, base.MemoryEA32(m, u(r), 48, 52)))
	l = i(u(s)>>1) & 15
	if l != 0 {
		goto b
	}
	N = *J(p.Add(a, base.MemoryEA32(m, 0, 18514668, 18514676)))
	*J(p.Add(a, v(u(c))+8)) = N
c:
	*I(p.Add(a, base.MemoryEA32(m, u(c), 28, 32))) = 176
	*I(p.Add(a, v(u(c))+24)) = 507366
	O = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = O
	f = 0
	g = Fn53750(m, c+16, c+8, l1, f, f, c, l2, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA32(m, u(g), 184, 188)))
	A = i(*S(p.Add(a, base.MemoryEA32(m, u(k), 42, 43))))
	C = *I(p.Add(a, v(u(l0))+20))
	D = i(*B(p.Add(a, base.MemoryEA32(m, u(C), 48, 49))))
	if base.B2i32(A < 0) != D&1 {
		goto d
	}
	E = i(*B(p.Add(a, base.MemoryEA32(m, u(l0), 33, 34))))
	if E&2 != 0 {
		goto e
	}
	Fn54444(m, k+74, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn54444(m, k+84, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	return g
b:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(l) % 32) & 130048
	t = 0
	w = i(*H(p.Add(a, base.MemoryEA32(m, 0, 18514672, 18514674))))
	x = i(*B(p.Add(a, base.MemoryEA32(m, 0, 18514674, 18514675))))
	n = (w | x<<16) & 131071
	if n != 0 {
		goto f
	}
	e = 147456
g:
	*H(p.Add(a, v(u(c))+12)) = h(e)
	y = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+14)) = b(y)
	goto c
f:
	e = n | 131072
	goto g
d:
	Fn54441(m, g, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn58989(m, 0, 338796, 159)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn54574(m *base.Module, l0 int32, l1 int32) int32 {
	var r u
	a := m.M
	var s, b, g, t, w, x, y, l, c, z, d, A, B, h, f, k i
	var n, C, D, E, F, o, G, e, K, L, N, O, P, Q, R, S i
	var T, V, W, X, Y, Z, q, aa i
	var ab j
	_ = X
	s = m.G0
	b = s - 16
	m.G0 = b
	g = l0 + 48
	t = Fn54544(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	Fn58989(m, 1464817, 507107, 2165)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	if l1 != 0 {
		goto f
	}
	l = 18407756
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
h:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	d = z
b:
	r++
	if r&8191 == 0 {
		base.SpinRelax()
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	h = A + B&d<<3
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	k = d + 1
	if f != k {
		goto i
	}
	n = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4))), base.Ui32(d), base.Ui32(f)))
	if n == d {
		goto j
	}
	d = n
	goto b
a:
	return 0
e:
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
f:
	l = 18407760
	goto g
k:
	e = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4))) = l0
	K = 1
	base.AtomicStore32_8(m, l0, i(44), K)
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	N = Fn54544(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn54546(m, e, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn54544(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = S
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	*J(p.Add(a, v(u(l0))+80)) = ab + base.I64_extend_i32_u(Q)
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if 4294967293 < u(T+-6) {
		goto l
	}
	V = *I(p.Add(a, v(u(e))+4))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	X = Fn57595(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto m
	}
l:
	q = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4))) = q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(172), 4))), u(q))
	aa = i(*H(p.Add(a, v(u(e))+32)))
	m.G0 = b + 16
	return aa
n:
	if f == k {
		goto k
	}
	o = Fn9143(m)
	a = m.M
	if o != 0 {
		goto o
	}
p:
	goto h
c:
	goto n
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = D
	E = *I(p.Add(a, v(u(c))+68))
	F = E + f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(F))
	goto c
i:
	if f < k {
		goto c
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(204), 4)))))
	d = C
	goto b
o:
	G = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(G+28)), 0, 4))) = o
	goto p
m:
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
func Fn54592(m *base.Module) int32 {
	a := m.M
	var r, b, s, t, w, x, y, z, g, c, h, A, l, B, d, C i
	var D, n, o, E, F, G, H, K, e i
	var q, L, f, N j
	_, _, _ = s, G, N
	r = m.G0
	b = r - 176
	m.G0 = b
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18407740, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18407744, 4)))
	if t == w {
		goto e
	}
	Fn58989(m, 1464623, 507107, 2714)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 176
	return e
d:
	Fn54569(m, c, g, 8192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	e = 10
	goto b
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150336
	G = Fn59015(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn54593(m, 18407740, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	g = *I(p.Add(a, k[20]))
	c = *I(p.Add(a, k[21]))
	h = Fn54594(m, z, c, 106, 7)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 10 {
		e = h
		goto b
	}
	l = Fn54570(m, c, g, 8192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 10 {
		e = l
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = 0
	L = Fn9101(m, d, q, 1)
	a = m.M
	f = Fn9101(m, d, q, 2)
	a = m.M
	N = Fn9101(m, d, L, 0)
	a = m.M
	if f == 0 {
		goto g
	}
	if f&8191 == 0 {
		goto d
	}
g:
	C = *I(p.Add(a, v(u(c))+4))
	D = i(*S(p.Add(a, v(u(c))+15)))
	if D < 0 {
		goto h
	}
	n = c + 4
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = n
	*J(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = 8192
	o = Fn54595(m, b+24, 2, 13564, b+20, b+8, b+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
h:
	n = C
	goto i
c:
	return 0
}
func Fn54998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, q, N, O, P j
	var r, Q, f, g, b, s, t, w, x, l, y, c, d, z, e, h i
	var R, A, B, C, S, n, D, E, F, k, o, T, U, G, H, K i
	if l1 != l2 {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		r = base.I32_wrap_i64(q)
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		f = l1
		g = base.I32_wrap_i64(j(v(q) >> 32))
		b = r
		s = Q
		for {
			t = 5
			w = (l2 - f) >> (uint(t) % 32)
			x = (s - g + 4096) >> (uint(t) % 32)
			if w < x {
				l = w
			} else {
				l = x
			}
			if l == 0 {
				k = f
				o = g
			} else {
				y = f + l<<5
				c = f
				d = g
				for {
					N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = N
					z = 8
					O = *J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(d+z)), 0, 8))) = O
					e = d + 16
					h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					if h == 0 {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = h
						R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
						Fn9018(m, h, R-h)
						a = m.M
						*I(p.Add(a, v(u(e))+8)) = 0
						*J(p.Add(a, u(e))) = 0
					}
					A = c + 16
					P = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
					B = 24
					C = c + B
					S = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
					*I(p.Add(a, base.MemoryEA(m, v(u(d+B)), 0, 4))) = S
					n = 0
					*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = n
					*I(p.Add(a, u(C))) = n
					*I(p.Add(a, u(A))) = n
					D = 32
					E = d + D
					F = c + D
					if F != y {
						c = F
						d = E
						continue
					}
					break
					break
				}
				k = y
				o = E
			}
			if k != l2 {
				K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
				f = k
				g = K
				b = b + 4
				s = K
				continue
			}
			break
			break
		}
		T = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if o == T+4096 {
			U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			G = U
			H = b + 4
		} else {
			G = o
			H = b
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = G
		*I(p.Add(a, v(u(l0))+4)) = H
		*I(p.Add(a, u(l0))) = k
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = L
	return
}
func Fn55071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var z, h, A, k, l, d, b, B, C, D, E, F, G, H, e, n i
	var K, L, o, N, O, q, P, r, c i
	var Q, R, f, s, t, g, w, S, T, x, U, V, y j
	_, _, _ = B, K, N
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if z != -1 {
		goto d
	}
	h = Fn55067(m, l0, 0, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 10 {
		c = h
		goto b
	}
d:
	if l3 == 0 {
		goto e
	}
	k = l0 + 88
	if l4 != 0 {
		goto f
	}
	l = 1
g:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8)))
	R = *J(p.Add(a, v(u(l0))+128))
	d = l3
	f = Q - R
	s = 0
h:
	t = base.I64_extend_i32_u(d)
	if v(f) < v(t) {
		goto i
	}
	g = t
j:
	b = base.I32_wrap_i64(g)
	if l5 == 0 {
		goto k
	}
	B = Fn54979(m, l1, l2, b, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	if l4 == 0 {
		goto l
	}
	D = *I(p.Add(a, v(u(l0))+128))
	E = Fn54980(m, k, l1, l2, D, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
m:
	if e != 10 {
		c = e
		goto b
	}
	if l5 == 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+112))
	if n == -1 {
		goto c
	}
	K = Fn57595(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	w = g + s
	S = *J(p.Add(a, v(u(l0))+136))
	T = *J(p.Add(a, v(u(l0))+128))
	x = S - T
	if x != 0 {
		y = x
		goto n
	}
	o = *I(p.Add(a, v(u(l0))+112))
	if o == -1 {
		goto o
	}
	N = Fn57604(m, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+112)) = -1
o:
	q = Fn55067(m, l0, w, l6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if q != 10 {
		c = q
		goto b
	}
	U = *J(p.Add(a, v(u(l0))+136))
	V = *J(p.Add(a, v(u(l0))+128))
	y = U - V
n:
	r = d - b
	if r != 0 {
		d = r
		f = y
		s = w
		goto h
	}
e:
	c = 10
b:
	return c
a:
	return 0
f:
	l = 2
	goto g
i:
	g = f
	goto j
l:
	G = Fn55070(m, k, l1, l2, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto m
}
func Fn55407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, b, e, h, q, E, r, s, F, t, w, f, j, G, g i
	var x, k, y, l, n, z, H, A, B, o, C, J, d, K i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != D {
		d = c
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(b) <= u(e) {
		goto b
	}
	h = c - b
	q = 2
	E = base.I32_div_s((b-e)>>(uint(q)%32)+1, i(-2))
	r = E << (uint(q) % 32)
	s = b + r
	if c == b {
		t = b
		goto c
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, s, b, h)
d:
	F = *I(p.Add(a, v(u(l0))+4))
	t = F
c:
	*I(p.Add(a, v(u(l0))+4)) = t + r
	d = s + h
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = K
	return
b:
	w = 1
	if c == e {
		goto e
	}
	f = (c - e) >> (uint(w) % 32)
f:
	j = Fn55409(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto g
	}
	g = j + f&-4
	x = *I(p.Add(a, v(u(l0))+8))
	k = *I(p.Add(a, v(u(l0))+4))
	if x == k {
		o = g
		goto h
	}
	y = x - k
	l = k
	n = g
	z = y
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = H
	A = 4
	B = z + -4
	if B != 0 {
		l = l + A
		n = n + A
		z = B
		goto i
	}
	o = g + y
h:
	*I(p.Add(a, v(u(l0))+12)) = j + f<<2
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = g
	C = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = j
	if C == 0 {
		d = o
		goto a
	}
	Fn9058(m, C)
	a = m.M
	J = *I(p.Add(a, v(u(l0))+8))
	d = J
	goto a
e:
	f = w
	goto f
g:
	return
}
func Fn55461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, d, l, n, o, q, r, s, t, w, x, y i
	var z, A, B, C, e, D, E, F, G, H, K, L, N, O i
	var P, Q j
	_, _, _, _, _, _, _, _ = l, o, r, w, z, B, D, N
	f = m.G0
	b = f - 176
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 222
	*I(p.Add(a, v(u(b))+168)) = 340269
	P = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+8)) = P
	Fn52839(m, l0, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = Fn52838(m, b+16, 3, 13458)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	d = c + 4
	l = Fn9639(m, d, 1545744, 22)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn8117(m, d, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = Fn9639(m, d, 1545767, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4)))
	w = Fn8117(m, d, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	B = Fn59015(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+v(k[22])))
	if u(e+-1158) < 4 {
		goto c
	}
	if e == 13417 {
		goto c
	}
	if e != 0 {
		goto d
	}
c:
	*I(p.Add(a, v(u(l0))+v(k[22]))) = l1
	if l2 == 0 {
		goto d
	}
	D = Fn7951(m, l0+6760, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	F = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(F))
	G = base.AtomicLoad32_8u(m, l0, i(28))
	if G != 1 {
		goto e
	}
	H = 0
	base.AtomicStore32_8(m, l0, i(28), H)
	K = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = O + 1
e:
	m.G0 = b + 176
	return
a:
	return
b:
	y = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = Fn59015(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
}
func Fn55712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, g, w, x, h, y, k, l, z, n, o, A, C, q, D i
	var e, E, r, s, F, G, f, H, J, K, L, N, O, P, Q, d i
	var R j
	_, _, _ = J, N, P
	t = m.G0
	c = t - 160
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(w != 3))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if h != 0 {
		l = h
		goto d
	}
	y = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	if k == 0 {
		goto c
	}
	l = k
d:
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(6288), 4)))))
	if z == 0 {
		goto c
	}
	n = 1317
	o = 0
	Fn52178(m, n, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = n
b:
	m.G0 = c + 160
	return d
c:
	C = *I(p.Add(a, v(u(g))+4))
	if C != 4 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 465195
	q = 1815
	Fn52178(m, q, 0, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		d = q
		goto b
	}
a:
	return 0
e:
	e = 0
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(18409552), 4)))))
	if E != 2 {
		goto f
	}
	r = 3633
	s = 0
	Fn52178(m, r, s, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = r
	goto b
f:
	if l1 == 0 {
		d = e
		goto b
	}
	G = i(*B(p.Add(a, u(l2))))
	if G&255 == 0 {
		d = e
		goto b
	}
	f = Fn52838(m, c+8, 3, 11975)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	J = Fn9639(m, f+4, 374865, 40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	P = Fn59015(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
	goto b
g:
	L = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = Fn59015(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn55956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, A, l, W, X, C, n, o, q, e, D, r, E, F, G i
	var Y, Z, s, t, c, g, J, aa, w, x, K, ab, d, L, ac, ad i
	var y, N, ae, O, af, ag, P, ah, Q, ai, R, aj, z, S, ak i
	var T, al, V j
	k = l1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	T = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(A)+16) <= v(T) {
		n = f
		o = f
		q = A
		V = T
		goto b
	}
	l = Fn59052(m, l2, 16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	C = *I(p.Add(a, v(u(l2))+20))
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4))))
	n = C
	o = l
	q = X
	V = al
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + 16
	e = o + q
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = l0
	*I(p.Add(a, u(e))) = l2
	*I(p.Add(a, v(u(e))+4)) = 0
	D = k * 20
	r = D + 28
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	F = (D + 35) & -8
	if v(base.I64_extend_i32_u(E)+base.I64_extend_i32_u(F)) <= v(V) {
		s = n
		t = E
		goto d
	}
	G = Fn59052(m, l2, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	s = G
	t = Z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = t + F
	c = s + t
	if r == 0 {
		goto e
	}
	base.MemoryFill(m, c, i(0), r)
e:
	g = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(g)
	*H(p.Add(a, v(u(c))+2)) = h(k)
	*H(p.Add(a, u(c))) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(k)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aa = i(*H(p.Add(a, v(u(c))+2)))
	if aa == g {
		goto f
	}
	w = 16
	x = 4
	K = 0
g:
	ab = *I(p.Add(a, v(u(c))+8))
	d = ab + w
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = -1
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 1))) = b(L)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4))) = L
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 64, 4)))
	y = ad + x
	N = y + 4
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	O = ac&-256 | ae
	*I(p.Add(a, u(d))) = O
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = af
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+5)), 0, 2))))
	P = ag<<8 | O&-16776961
	*I(p.Add(a, u(d))) = P
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(d))) = P&-520093697 | ah&520093696
	Q = K + 1
	ai = i(*H(p.Add(a, v(u(c))+2)))
	if u(Q) < u(ai) {
		w = w + 20
		x = x + 24
		K = Q
		goto g
	}
f:
	Fn53947(m, c, J)
	a = m.M
	return e
c:
	R = *I(p.Add(a, v(u(l2))+20))
	Fn59059(m, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if R == 0 {
		goto h
	}
	z = R
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	Fn59057(m, l2, z)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if S != 0 {
		z = S
		goto i
	}
h:
	return 0
a:
	return 0
}
func Fn56448(m *base.Module, l0 int32) {
	a := m.M
	var q, b, r, c, g, h, d, l, e, s, n, t, w, x, y, z i
	var f, A, o, B, C, D, E, F, G i
	var H, K, L j
	_, _ = x, D
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 124
	*I(p.Add(a, v(u(b))+8)) = 513693
	H = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = H
	Fn52839(m, 18410472, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18410504, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g == h {
		goto c
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	d = g
d:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if L == K {
		goto e
	}
	l = d + 8
	if l == h {
		goto c
	}
	d = l
	goto d
a:
	return
b:
	m.G0 = b + 16
	return
c:
	Fn55791(m, c, l0+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(18410472), 4))), u(f))
	A = base.AtomicLoad32_8u(m, f, i(18410500))
	if A != 1 {
		goto f
	}
	o = 0
	base.AtomicStore32_8(m, o, i(18410500), o)
	B = *I(p.Add(a, k[23]))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = E + 1
f:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18410508, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18410472), 4))), u(e))
	s = base.AtomicLoad32_8u(m, e, i(18410500))
	if s != 1 {
		goto b
	}
	n = 0
	base.AtomicStore32_8(m, n, i(18410500), n)
	t = *I(p.Add(a, k[23]))
	Fn57688(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[18])) = y + 1
	goto b
}
func Fn56772(m *base.Module, l0 int32) {
	a := m.M
	var b, c, n, f, o, g, q, r, h, s, l, t, w, x, y, z i
	var A i
	var d, e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57541(m, b+12, 0, 4, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *J(p.Add(a, base.MemoryEA(m, 0, 18405928, 8)))
	f = base.I32_wrap_i64(d)
	if 163208757247 < v(d) {
		goto b
	}
	if f != -1 {
		goto c
	}
b:
	o = *I(p.Add(a, k[24]))
	g = b + 16
	if u((o+-1)&g) <= 37 {
		goto d
	}
	Fn57541(m, g, f, 4, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn57541(m, b+20, base.I32_wrap_i64(j(v(d)>>32)), 2, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *J(p.Add(a, k[25]))
	h = base.I32_wrap_i64(e)
	if 163208757247 < v(e) {
		goto e
	}
	if h != -1 {
		goto f
	}
e:
	s = *I(p.Add(a, k[24]))
	l = b + 22
	if u((s+-1)&l) <= 37 {
		goto g
	}
	Fn57541(m, l, h, 4, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn57541(m, b+26, base.I32_wrap_i64(j(v(e)>>32)), 2, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
g:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1009765, 500625, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 1009710, 500625, 63)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57275(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, c, q, e, r, f, d, s, t, w, x, y i
	var z, A, B, C, g, h, D, E, F, G, H, K, L i
	var N, O, P j
	_ = q
	k = m.G0
	b = k - 32
	m.G0 = b
	Fn57278(m, b+20, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn57279(m, b+8, l1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	q = base.B2i32(c < 0)
	if c < 0 {
		goto c
	}
	e = b + 8
d:
	r = *I(p.Add(a, v(u(b))+12))
	if c < 0 {
		goto e
	}
	f = c
f:
	d = Fn7953(m, b+20, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(d))) = 0
	g = 8
	h = d + g
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, u(h))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = D
	E = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < E {
		goto h
	}
	F = *I(p.Add(a, v(u(b))+8))
	G = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, F, G&2147483647)
	a = m.M
h:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < H {
		goto i
	}
	K = *I(p.Add(a, v(u(b))+20))
	L = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, K, L&2147483647)
	a = m.M
i:
	m.G0 = b + 32
	return
a:
	return
b:
	z = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < A {
		goto j
	}
	B = *I(p.Add(a, v(u(b))+20))
	C = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, B, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
g:
	t = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < w {
		goto k
	}
	x = *I(p.Add(a, v(u(b))+8))
	y = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, x, y&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
c:
	e = o
	goto d
e:
	f = r
	goto f
}
func Fn57573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, l, n, d, o, q, r, s, t, w, c, x, y, z, A i
	var B, C, D, E, F, G, H, K, L, N, O, P, e, Q, R, S i
	var f, g i
	var T j
	_, _, _, _, _ = B, E, H, L, R
	h = m.G0
	b = h - 176
	m.G0 = b
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if l != 0 {
		goto b
	}
	g = 0
c:
	m.G0 = b + 176
	return g
b:
	n = 2
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(n))
	d = Fn57574(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		f = 3
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = 599
	*I(p.Add(a, v(u(b))+168)) = 338297
	T = *J(p.Add(a, v(u(b))+168))
	*J(p.Add(a, v(u(b))+8)) = T
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, r+440, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn58833(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	c = *I(p.Add(a, k[26]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(440), 4))), u(w))
	x = base.AtomicLoad32_8u(m, c, i(468))
	if x != 1 {
		goto e
	}
	y = 0
	base.AtomicStore32_8(m, c, i(468), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *I(p.Add(a, k[18]))
	*I(p.Add(a, k[18])) = C + 1
e:
	D = *I(p.Add(a, k[27]))
	E = Fn57121(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 1
	H = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(G))
	K = *I(p.Add(a, k[27]))
	L = Fn57121(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, k[27]))
	Fn57342(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = Fn52838(m, b+16, 2, 13601)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	R = Fn59015(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = q
d:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(f))
	g = d
	goto c
a:
	return 0
}
func Fn57710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, c, l, n, o, q, d, r, f, z, s, A, b, C, D i
	var E, F, t, G, J, w, K, x, L, y, N, O, g, P i
	j = 0
	e = l0 + 4
	if u(l1) < u(e) {
		g = j
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = 24
	n = 65280
	o = 8
	q = c<<(uint(l)%32) | c&n<<(uint(o)%32) | (i(u(c)>>(uint(o)%32))&n | i(u(c)>>(uint(l)%32))) + 4
	d = l0 + q
	if u(l1) < u(d) {
		g = j
		goto b
	}
	if l2 == 0 {
		goto a
	}
	if q < 5 {
		s = e
		goto d
	}
	r = e
e:
	f = Fn57702(m, 1, r, l1, l2, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if u(f) < u(d) {
		r = f
		goto e
	}
	s = f
d:
	if s != d {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 64, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	C = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 2))) = h(C)
	if A != 0 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	if D&16 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 4))) = 1280
a:
	g = d
b:
	return g
f:
	Fn58989(m, 446946, 507245, 2056)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
g:
	E = *I(p.Add(a, v(u(l2))+64))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	t = b + 48
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(E+(F+-1)&t)), 0, 2))) = h(G)
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
	if J&16 != 0 {
		goto a
	}
	w = 1280
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 50, 2))) = h(w)
	K = *I(p.Add(a, v(u(l2))+64))
	x = 0
	L = *I(p.Add(a, k[24]))
	y = -1
	*H(p.Add(a, base.MemoryEA(m, v(u(K+(L+y)&(b+50))), 0, 2))) = h(w)
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 2))) = h(x)
	N = *I(p.Add(a, v(u(l2))+64))
	O = *I(p.Add(a, k[24]))
	*H(p.Add(a, base.MemoryEA(m, v(u(N+(O+y)&(b+52))), 0, 2))) = h(x)
	goto a
}
func Fn58518(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var d, e, A, C, D, E, F, G i
	var H j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch c {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
b:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if w == 1 {
		goto g
	}
	x = 1
	*B(p.Add(a, v(u(l0))+5)) = b(x)
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	d = z + c<<2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if e == y {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+84)), 0, 4))) = e + -1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	H = Fn57690(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return H
h:
	Fn58989(m, 1084269, 503904, 1006)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 485015, 503904, 1003)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1084269, 503904, 999)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 1076182, 503904, 998)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870628, 4)))
	if u(q) <= 1 {
		goto j
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 88, 4)))
	if t == r {
		goto i
	}
	goto b
e:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 4)))
	if n == 1 {
		goto b
	}
	Fn58989(m, 1076470, 503904, 994)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18459480, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	if h == 1 {
		goto b
	}
	Fn58989(m, 1076470, 503904, 988)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 0, 503904, 983)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn58564(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, b, g, h, k, c, l, d, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var J, K j
	_ = E
	e = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	Fn54187(m, l0, e, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn53926(m, b+20, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = Fn9646(m, b+8, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = Fn53440(m, b+20, c, 3, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto d
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
d:
	y = Fn9478(m, d)
	a = m.M
	if u(y) <= u(l2) {
		goto e
	}
	Fn58989(m, 295491, 504676, 3145)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	E = Fn9465(m, l1, d)
	a = m.M
	Fn9058(m, d)
	a = m.M
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, v(u(b))+20))
	H = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, G, H&2147483647)
	a = m.M
f:
	m.G0 = b + 32
	return
b:
	A = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < B {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+20))
	D = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, C, D&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
c:
	o = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto h
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto b
}
func Fn58832(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var h, c, k, l, n, e, o, d, q, r, s, t, w, x, y, z i
	var A, C, D, E, F, G, H, J, f, g, K, L, N, O, P i
	var Q, R j
	_, _, _, _, _, _, _ = q, s, w, y, A, E, G
	h = m.G0
	c = h - 672
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 84, 4)))
	if l1 == l+20 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, n, i(184), 8)))))
	if v(l0) < v(Q) {
		goto c
	}
	e = Fn52838(m, c+16, 2, 13021)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150336
	d = e + 4
	q = Fn9639(m, d, 459462, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn9639(m, d, 1524422, 22)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn54262(m, d, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = Fn9639(m, d, 421013, 18)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = Fn9639(m, d, 1231061, 21)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	G = Fn59015(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(J+384)), 0, 4)))
	if f == 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = Fn9478(m, g)
	a = m.M
	L = Fn52823(m, c+16, 655, g, K, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = c + 16
	Fn25222(m, f, 1, 1642, 1231001, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = c + 672
	return
a:
	return
b:
	D = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = Fn59015(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
}
func Fn58917(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, y, z, n, A, o, b, B, C, D, d, h, E, F, q i
	var G, r, H, s, K, e, t, w, L, f, N, g, O, P, Q, R i
	var S, T, l i
	var V j
	_ = S
	x = m.G0
	c = x - 16
	m.G0 = c
	if l0 != 0 {
		goto g
	}
	l = 0
c:
	m.G0 = c + 16
	return l
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	V = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = V
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, y+440, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	n = 0
	A = *I(p.Add(a, k[26]))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 536, 4)))
	if o == n {
		f = n
		goto e
	}
	b = o
h:
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4)))))
	if 3 <= u(B+-2) {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	if C != 0 {
		goto a
	}
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(64), 4)))))
	if D != 3 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	h = 0
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E != F {
		e = h
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q != G {
		e = h
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r != H {
		e = h
		goto b
	}
	s = 12
	K = Fn9463(m, d+s, l0+s, r+q)
	a = m.M
	e = base.B2i32(K == 0)
b:
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+472))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = -1
	base.MemoryFill(m, t+4, i(0), i(136))
	f = b
e:
	N = 0
	g = *I(p.Add(a, k[26]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(440), 4))), u(N))
	O = base.AtomicLoad32_8u(m, g, i(468))
	if O != 1 {
		l = f
		goto c
	}
	P = 0
	base.AtomicStore32_8(m, g, i(468), P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		S = 0
		T = *I(p.Add(a, k[18]))
		*I(p.Add(a, k[18])) = T + 1
		l = f
		goto c
	}
d:
	return 0
i:
	Fn58989(m, 0, 337518, 1168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 0
	goto e
a:
	w = *I(p.Add(a, v(u(b))+80))
	if w != 0 {
		b = w
		goto h
	}
	goto f
	goto f
}
func Fn59955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, d, k, l, n, f, o, q, r, s, g, t, w, x i
	var y, z, A, B, e, C, D, E, F, G, c i
	h = m.G0
	b = h - 32
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if j < 1 {
		goto d
	}
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	m.T0[l].(func(*base.Module, i))(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = d
b:
	m.G0 = b + 32
	return c
d:
	if l1 != 0 {
		goto e
	}
	*I(p.Add(a, u(l2))) = 7
c:
	c = 0
	goto b
a:
	return 0
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+24)) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+16)) = l1
	q = m.T0[o].(func(*base.Module, i) i)(m, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+12)) = s
	g = Fn60056(m, f, b+12, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if w < 0 {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	c = A
	goto b
f:
	B = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(b))+8)) = l1
	e = 1
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, v(u(b))+24)) = l1
	*I(p.Add(a, v(u(b))+20)) = e
	Fn60059(m, b+28, B, b+8, b+4, e, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l2)))
	if !(1 <= D) {
		c = l1
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn60166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, C, q, g, r, D, h, s, j, t, E, c, w, F, x i
	var k, d, l, n, y, G, J, z, o, A, B, e, K, L i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = l2 + l3<<2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = C
	g = f + 4
	r = l3 + 1
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = q*37 + D
	s = r + 1
	if s < b+l3 {
		q = h
		g = g + 4
		r = s
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+8))
	E = base.I32_rem_u_s(h, t+-1)
	c = E + 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j+c<<2)), 0, 4)))
	if w != 0 {
		goto d
	}
	B = c
e:
	e = B ^ -1
b:
	if 0 <= e {
		goto f
	}
	return -1
d:
	F = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, v(u(l0))+16))
	k = w
	d = c
g:
	if k&(x^-1) != h<<(uint(F)%32) {
		goto a
	}
	if b < 1 {
		goto h
	}
	l = f
	n = l1 + -2 + k&x<<1
	y = b + 1
i:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))))
	if G != J {
		goto a
	}
	z = y + -1
	if z <= 1 {
		e = d
		goto b
	}
	l = l + 4
	n = n + 2
	y = z
	goto i
j:
	B = o
	goto e
a:
	o = base.I32_rem_s(d+c, t)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j+o<<2)), 0, 4)))
	if A != 0 {
		k = A
		d = o
		goto g
	}
	goto j
h:
	if b == 0 {
		e = d
		goto b
	}
	goto a
f:
	K = *I(p.Add(a, v(u(l0))+16))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j+e<<2)), 0, 4)))
	return K&L + -1
}
func Fn60235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, t, l, n, o, e, f, w, q, x, y, z, A, C, g i
	var D, E, F, h, d, G, r, H, s, J, K i
	j = 1114113
	if l1 < j {
		goto d
	}
	c = j
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c <= t {
		goto f
	}
	if 24 < l1 {
		goto g
	}
	e = c + 25
c:
	f = e << 2
	if f != 0 {
		goto h
	}
	h = 11206224
i:
	d = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	r = G << 2
	if r == 0 {
		goto j
	}
	base.MemoryCopy(m, h, d, r)
j:
	if d == l0+52 {
		goto a
	}
	if d == 11206224 {
		goto a
	}
	H = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == H {
		goto k
	}
	J = *I(p.Add(a, k[28]))
	m.T0[s].(func(*base.Module, i, i))(m, J, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+12)) = e
	*I(p.Add(a, v(u(l0))+8)) = h
f:
	return 1
d:
	c = l1
	goto e
g:
	if !(2500 < u(l1)) {
		e = c * 5
		goto c
	}
	l = c << 1
	n = 1114113
	if u(l) < u(n) {
		goto l
	}
	o = n
m:
	e = o
	goto c
l:
	o = l
	goto m
h:
	w = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if q == w {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	y = m.T0[q].(func(*base.Module, i, i) i)(m, x, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	g = y
o:
	if g != 0 {
		h = g
		goto i
	}
	D = Fn60243(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 1))) = b(F)
	return 0
n:
	A = Fn9055(m, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		g = A
		goto o
	}
b:
	return 0
k:
	Fn9058(m, d)
	a = m.M
	goto a
}
func Fn60303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, q, d, k, r, E, e, c, f, s, F, t, l, w, G, x i
	var n, g, y, o, z, H, A, B, h, C, J, D i
	b = l1 & 63
	q = 1
	d = l1 >> 6
	k = q << (uint(d) % 32)
	if l1+q != l2 {
		e = l2 & 63
		c = l2 >> 6
		if d != c {
			if b == 0 {
				n = d
			} else {
				l = b << 2
				for {
					w = l0 + l
					G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					*I(p.Add(a, u(w))) = i(j(G) | j(k))
					x = l + 4
					if x != 256 {
						l = x
						continue
					}
					break
					break
				}
				n = d + 1
			}
			if c <= n {
			} else {
				g = -1
				if c < 32 {
					y = i(j(g<<(uint(c)%32)) ^ j(g))
				} else {
					y = g
				}
				o = 0
				for {
					z = l0 + o
					H = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
					*I(p.Add(a, u(z))) = H | g<<(uint(n)%32)&y
					A = o + 4
					if A != 256 {
						o = A
						continue
					}
					break
					break
				}
			}
			if e == 0 {
			} else {
				if c == 32 {
					B = -2147483648
				} else {
					B = i(1) << (uint(c) % 32)
				}
				h = l0
				C = e
				for {
					J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
					*I(p.Add(a, u(h))) = J | B
					D = C + -1
					if D != 0 {
						h = h + 4
						C = D
						continue
					}
					break
					break
				}
			}
		} else {
			if u(e) <= u(b) {
			} else {
				f = l0 + b<<2
				s = e - b
				for {
					F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(f))) = i(j(F) | j(k))
					t = s + -1
					if t != 0 {
						f = f + 4
						s = t
						continue
					}
					break
					break
				}
			}
		}
		return
	}
	r = l0 + b<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(E) | j(k))
	return
}
func Fn60492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, j, o, q, a, c, k, g, r, l, s, t, w, n, x, h i
	var y, d, e i
	if l1&-268435456 != 1610612736 {
		n = 0
		if 268435455 < u(l1) {
			d = n
			e = n
		} else {
			if l1 != 0 {
				x = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
				h = x + l1<<2
			} else {
				h = 11533088
			}
			y = *I(p.Add(b, base.MemoryEA(m, v(u(h)), 0, 4)))
			d = h + 4
			e = y
		}
	} else {
		f = l1 & 268435455
		j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
		if j <= f {
			q = *I(p.Add(b, v(u(l0))+8))
			a = q + (f-j)<<1
		} else {
			o = *I(p.Add(b, v(u(l0))+24))
			a = o + f<<1
		}
		c = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 2))))
		if c&64512 == 56320 {
			if 57326 < u(c) {
				if 57342 < u(c) {
					t = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 2))))
					w = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 2))))
					d = a + 6
					e = t<<16 | w
				} else {
					s = i(*H(p.Add(b, base.MemoryEA(m, v(u(a)), 2, 2))))
					d = a + 4
					e = c<<16 | s + 537985024
				}
			} else {
				d = a + 2
				e = c & 1023
			}
		} else {
			if c == 0 {
				l = a
			} else {
				k = a
				for {
					g = k + 2
					r = i(*H(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 2))))
					if r != 0 {
						k = g
						continue
					}
					break
					break
				}
				l = g
			}
			d = a
			e = (l - a) >> 1
		}
	}
	if l2 == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	}
	return d
}
func Fn60527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, n, o, z, d, q, j, r, e, s, f, t, w, k, x i
	var g, y, c i
	h = l1
	if -1 < h {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(h)
	l = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+8)) = l
	d = l
e:
	q = *I(p.Add(a, v(u(l0))+4))
	if d <= q {
		goto b
	}
	j = d + -1
	*I(p.Add(a, v(u(l0))+8)) = j
	r = *I(p.Add(a, u(l0)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+j<<1)), 0, 2))))
	if j <= q {
		c = e
		goto a
	}
	if e&64512 != 56320 {
		c = e
		goto a
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+d<<1+-4)), 0, 2))))
	if s&64512 != 55296 {
		c = e
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = d + -2
	c = e + s<<10 + -56613888
a:
	return c
b:
	return -1
c:
	t = *I(p.Add(a, v(u(l0))+12))
	if t <= f {
		goto b
	}
	w = 1
	k = f + w
	*I(p.Add(a, v(u(l0))+8)) = k
	x = *I(p.Add(a, u(l0)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+f<<(uint(w)%32))), 0, 2))))
	if g&64512 != 55296 {
		c = g
		goto a
	}
	if k == t {
		c = g
		goto a
	}
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(x+k<<1)), 0, 2))))
	if y&64512 != 56320 {
		c = g
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = f + 2
	return g<<10 + y + -56613888
d:
	if h != 0 {
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(h)
		n = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+8)) = n
		f = n
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if -1 < z {
		f = o
		goto c
	}
	d = o
	goto e
}
func Fn60807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, w, b, x, h, d, j, c, k, g, l, n, y, e, z, A i
	var C, o, q, r, D, s, E, F, t, G, H i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l2
	f = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	b = w + l2*480
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if x != 1 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	d = b + 116
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = d
	j = l0 + 52
	if h == d {
		goto d
	}
	c = h
	k = j
e:
	g = k + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if l != d {
		c = l
		k = g
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = g
	if c == d {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	if n == 0 {
		goto f
	}
	e = c + n
g:
	if e == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, b, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 136, 4)))
	if q == 0 {
		goto h
	}
	base.MemoryCopy(m, l1, o, q)
h:
	*I(p.Add(a, v(u(l0))+36)) = 2
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = r
	return r
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	if E != 0 {
		goto i
	}
	F = m.G1
	t = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = t
	return t
a:
	D = m.G1
	s = 137
	*I(p.Add(a, base.MemoryEA(m, v(u(D+496)), 0, 4))) = s
	return s
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = j
	goto a
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = y
	goto g
b:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 32
	*J(p.Add(a, v(u(l0))+8)) = 0
	G = Fn60810(m, l0, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	return G
}
func Fn60962(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, n, o, q, b, h, j, r, s, k, l, t, w i
	var x, y, z, d, A, C i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = e + -1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = c + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-7)), 0, 1))))
	if g == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 1))))
	if o&g == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	return 1
b:
	return 1
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
	b = f + q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-14)), 0, 2))))
	if h&8 == 0 {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-6)), 0, 1))))
	if j != 1 {
		goto e
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	k = r
f:
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, v(u(l0))+16)) = b + j
	return 1
d:
	if h&32 == 0 {
		goto g
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-6)), 0, 1))))
	switch l + -1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
		d = 0
	}
a:
	*I(p.Add(a, v(u(l0))+4)) = d
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4)))
	*I(p.Add(a, v(u(l0))+16)) = A
	return 1
e:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	k = s
	goto f
g:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 2))))
	*I(p.Add(a, v(u(l0))+4)) = C
	goto b
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = z
	goto a
j:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	d = x | y<<16
	goto a
i:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	d = w
	goto a
h:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = t
	goto a
}
func Fn61012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, A, d, C, D, q, g, E, e, F, r, c, G, s, H, h i
	var l, n, t, w, J, K, L, N, f, x, O, y, P, z, Q, j i
	_ = K
	o = 0
	A = m.G0
	d = A - 144
	m.G0 = d
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 18400692, 1))))
	if C != 0 {
		j = o
		goto a
	}
	if u(l1) < 3 {
		goto e
	}
	g = 28
f:
	E = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = g
	switch g {
	case 0:
		goto g
	default:
	case 2:
		e = 6
		goto b
	}
	e = g
b:
	F = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(F+496)), 0, 4))) = e
	r = -1
	if l2&16 == 0 {
		j = r
		goto a
	}
	c = d + 16
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(G)
	s = e + -120
	if 89 < u(s) {
		goto h
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	h = c
	l = H
	n = 127
i:
	if n == 0 {
		goto j
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		h = h + w
		l = l + w
		n = n + -1
		goto i
	}
c:
	L = i(*B(p.Add(a, u(c))))
	if L == 0 {
		goto k
	}
	N = Fn9471(m, c, 276951)
	a = m.M
	if N != 0 {
		goto d
	}
k:
	f = 0
l:
	x = c + f
	if 127 == f {
		goto m
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[29]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(O)
	y = f + 1
	if y != 14 {
		f = y
		goto l
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = c
	*I(p.Add(a, u(d))) = e
	if l1 == 2 {
		goto n
	}
	z = 10
o:
	Fn52178(m, z, 0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto p
	}
	j = r
a:
	m.G0 = d + 144
	return j
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 11538120, 4)))
	q = m.Wasi_snapshot_preview1.Fd_flock(m, l0, D, i(u(l2^-1)>>6)&1)
	a = m.M
	if q == 0 {
		j = o
		goto a
	}
	g = 0 - q
	goto f
g:
	e = -1
	goto b
h:
	K = Fn9475(m, e, c, 128)
	a = m.M
	goto c
j:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(J)
	goto c
m:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(P)
	goto d
n:
	z = 11
	goto o
p:
	return 0
}
func Fn61283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, x, f j
	var g, h, y, k, d, l, n, z, b, c, A, B, C, o, D, q i
	var E, F, r, G, H, K, s, L, N, t, O, w, P, Q i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8)))
	if e&4 != 0 {
		f = e
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4))) = g
	h = l1 + 136
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4))) = h
	y = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 532, 4)))
	if k == g {
		w = h
		goto d
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	l = d + 4
	n = Fn13441(m, l, 1200)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	b = n
	c = k
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 4)))
	o = Fn52155(m, A, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	if o == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(c))+12))
	if q == 0 {
		goto f
	}
	E = *I(p.Add(a, v(u(d))+12))
	F = *I(p.Add(a, v(u(c))+480))
	r = Fn52155(m, E, q, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = r
	if r == 0 {
		goto b
	}
f:
	H = *I(p.Add(a, v(u(l1))+140))
	*I(p.Add(a, v(u(l1))+140)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = b
	K = *I(p.Add(a, v(u(l1))+132))
	*I(p.Add(a, v(u(l1))+132)) = K + 1
	s = c + 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 536, 4)))
	if s == L {
		w = b
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = Fn13441(m, l, 1200)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		b = t
		c = N
		goto e
	}
b:
	*J(p.Add(a, v(u(l1))+132)) = 0
	return
c:
	if f&8 != 0 {
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4))) = Q
g:
	return
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 0
	x = *J(p.Add(a, v(u(l1))+112))
	f = x
	goto c
a:
	return
}
func Fn61863(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, c, b, d, o, q, f, r, s, g, t, w, h, e, x i
	var y, z, A i
	var B, H, K, L, N, C, O, D, E, P, Q, R, S, F, T, G j
	var k j
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if n == l {
	} else {
		c = l
		for {
			b = l0 + c
			B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if B == 0 {
			} else {
				d = l1 + c
				H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
				*J(p.Add(a, u(d))) = H + B
				o = 8
				q = d + o
				K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				f = b + o
				L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				*J(p.Add(a, u(q))) = K + L
				r = 16
				s = d + r
				N = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				g = b + r
				C = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				if v(N) <= v(C) {
				} else {
					*J(p.Add(a, u(s))) = C
				}
				t = 24
				w = d + t
				O = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				h = b + t
				D = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				if v(D) <= v(O) {
				} else {
					*J(p.Add(a, u(w))) = D
				}
				E = *J(p.Add(a, u(b)))
				if E == 0 {
				} else {
					e = l2 + c
					P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, u(e))) = P + E
					x = e + 8
					Q = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
					R = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(x))) = Q + R
					y = e + 16
					S = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
					F = *J(p.Add(a, u(g)))
					if v(S) <= v(F) {
					} else {
						*J(p.Add(a, u(y))) = F
					}
					z = e + 24
					T = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
					G = *J(p.Add(a, u(h)))
					if v(G) <= v(T) {
					} else {
						*J(p.Add(a, u(z))) = G
					}
				}
				k = 0
				*J(p.Add(a, u(b))) = k
				*J(p.Add(a, u(f))) = k
				*J(p.Add(a, u(g))) = -1
				*J(p.Add(a, u(h))) = k
			}
			A = c + 32
			if u(l0+A) < u(l0+n<<5) {
				c = A
				continue
			}
			break
			break
		}
	}
	return
}
func Fn61865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, c, b, d, o, q, f, r, s, g, t, w, h, e, x i
	var y, z, A i
	var B, H, K, L, N, C, O, D, E, P, Q, R, S, F, T, G j
	var k j
	l = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if n == l {
	} else {
		c = l
		for {
			b = l0 + c
			B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
			if B == 0 {
			} else {
				d = l1 + c
				H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
				*J(p.Add(a, u(d))) = H + B
				o = 8
				q = d + o
				K = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				f = b + o
				L = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
				*J(p.Add(a, u(q))) = K + L
				r = 16
				s = d + r
				N = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
				g = b + r
				C = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
				if v(N) <= v(C) {
				} else {
					*J(p.Add(a, u(s))) = C
				}
				t = 24
				w = d + t
				O = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
				h = b + t
				D = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				if v(D) <= v(O) {
				} else {
					*J(p.Add(a, u(w))) = D
				}
				E = *J(p.Add(a, u(b)))
				if E == 0 {
				} else {
					e = l2 + c
					P = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, u(e))) = P + E
					x = e + 8
					Q = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
					R = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(x))) = Q + R
					y = e + 16
					S = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
					F = *J(p.Add(a, u(g)))
					if v(S) <= v(F) {
					} else {
						*J(p.Add(a, u(y))) = F
					}
					z = e + 24
					T = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
					G = *J(p.Add(a, u(h)))
					if v(G) <= v(T) {
					} else {
						*J(p.Add(a, u(z))) = G
					}
				}
				k = 0
				*J(p.Add(a, u(b))) = k
				*J(p.Add(a, u(f))) = k
				*J(p.Add(a, u(g))) = -1
				*J(p.Add(a, u(h))) = k
			}
			A = c + 32
			if u(l0+A) < u(l0+n<<5) {
				c = A
				continue
			}
			break
			break
		}
	}
	return
}
func Fn62794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, q, d, r, f, s, t, w, c, e, g i
	var l j
	n = m.G0
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(r-f) < 15776 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 15776
	c = f
b:
	if c == 0 {
		goto c
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = l
	e = 0
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 930948
	*I(p.Add(a, u(c))) = 11553300
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 15752, 4))) = e
	*I(p.Add(a, v(u(c))+380)) = 770143
	*I(p.Add(a, v(u(c))+36)) = 11553360
	*H(p.Add(a, v(u(c))+388)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 15772, 4))) = e
	*B(p.Add(a, v(u(c))+v(k[30]))) = b(g)
	*I(p.Add(a, v(u(c))+v(k[31]))) = 831783
	*I(p.Add(a, v(u(c))+376)) = 11553412
	*I(p.Add(a, v(u(c))+24)) = c + 15756
	*I(p.Add(a, v(u(c))+20)) = c + 376
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*I(p.Add(a, v(u(c))+v(k[32]))) = 11553504
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7576, 4))) = c
	return 0
a:
	s = Fn52150(m, d, 15776)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto b
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63508(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var c, t, w, d, e, j, x, y, k, z, l, f, A, n, C, o i
	var q, D, E, g, r, F, h, G, H, J, K, L, s, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	*I(p.Add(a, v(u(l0))+444)) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	*I(p.Add(a, v(u(l0))+448)) = t
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if u(w) <= u(c) {
		goto b
	}
	d = c
c:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(d)>>5)&134217724, i(18541104), 4)))))
	if e == 0 {
		goto b
	}
	j = d & 127
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(x) <= u(j) {
		goto b
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	k = y + j*896
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(436), 4)))))
	if z&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+448))
	if l == 0 {
		goto a
	}
	f = l
d:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(A) < u(f) {
		goto a
	}
	n = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18701436), 4)))))
	o = C + f*192
	q = o + -192
	if q == n {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-184)), 0, 1))))
	if D&128 == 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+448))
	g = E + 1
	*I(p.Add(a, v(u(l0))+448)) = g
	if g != 0 {
		f = g
		goto d
	}
a:
	r = 1
	*I(p.Add(a, v(u(l0))+448)) = r
	F = *I(p.Add(a, v(u(l0))+444))
	h = F + r
	*I(p.Add(a, v(u(l0))+444)) = h
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18540964), 4)))))
	if !(u(G) <= u(h)) {
		d = h
		goto c
	}
b:
	s = 1
	*I(p.Add(a, v(u(l0))+448)) = s
	N = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+444)) = N + s
	return 137
e:
	H = *I(p.Add(a, v(u(l0))+444))
	*I(p.Add(a, v(u(l0))+452)) = H
	J = *I(p.Add(a, v(u(l0))+448))
	*I(p.Add(a, v(u(l0))+456)) = J + 1
	K = Fn63509(m, l0, k, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
	return 0
}
func Fn63523(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var c, t, w, d, e, j, x, y, k, z, l, f, A, n, C, o i
	var q, D, E, g, r, F, h, G, H, J, K, L, s, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 4)))
	*I(p.Add(a, v(u(l0))+344)) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 356, 4)))
	*I(p.Add(a, v(u(l0))+348)) = t
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if u(w) <= u(c) {
		goto b
	}
	d = c
c:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(d)>>5)&134217724, i(18542488), 4)))))
	if e == 0 {
		goto b
	}
	j = d & 127
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(x) <= u(j) {
		goto b
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	k = y + j*768
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(436), 4)))))
	if z&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+348))
	if l == 0 {
		goto a
	}
	f = l
d:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(A) < u(f) {
		goto a
	}
	n = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18701436), 4)))))
	o = C + f*192
	q = o + -192
	if q == n {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-184)), 0, 1))))
	if D&128 == 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+348))
	g = E + 1
	*I(p.Add(a, v(u(l0))+348)) = g
	if g != 0 {
		f = g
		goto d
	}
a:
	r = 1
	*I(p.Add(a, v(u(l0))+348)) = r
	F = *I(p.Add(a, v(u(l0))+344))
	h = F + r
	*I(p.Add(a, v(u(l0))+344)) = h
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542348), 4)))))
	if !(u(G) <= u(h)) {
		d = h
		goto c
	}
b:
	s = 1
	*I(p.Add(a, v(u(l0))+348)) = s
	N = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+344)) = N + s
	return 137
e:
	H = *I(p.Add(a, v(u(l0))+344))
	*I(p.Add(a, v(u(l0))+352)) = H
	J = *I(p.Add(a, v(u(l0))+348))
	*I(p.Add(a, v(u(l0))+356)) = J + 1
	K = Fn63524(m, l0, k, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
	return 0
}
func Fn63551(m *base.Module, l0 int32) int32 {
	var b u
	a := m.M
	var c, t, w, d, e, j, x, y, k, z, l, f, A, n, C, o i
	var q, D, E, g, r, F, h, G, H, J, K, L, s, N i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	*I(p.Add(a, v(u(l0))+184)) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	*I(p.Add(a, v(u(l0))+188)) = t
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if u(w) <= u(c) {
		goto b
	}
	d = c
c:
	b++
	if b&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(d)>>5)&134217724, i(18541796), 4)))))
	if e == 0 {
		goto b
	}
	j = d & 127
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(x) <= u(j) {
		goto b
	}
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	k = y + j*576
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(436), 4)))))
	if z&3 != 2 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+188))
	if l == 0 {
		goto a
	}
	f = l
d:
	b++
	if b&8191 == 0 {
		base.SpinRelax()
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701428), 4)))))
	if u(A) < u(f) {
		goto a
	}
	n = 0
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18701436), 4)))))
	o = C + f*192
	q = o + -192
	if q == n {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+-184)), 0, 1))))
	if D&128 == 0 {
		goto e
	}
	E = *I(p.Add(a, v(u(l0))+188))
	g = E + 1
	*I(p.Add(a, v(u(l0))+188)) = g
	if g != 0 {
		f = g
		goto d
	}
a:
	r = 1
	*I(p.Add(a, v(u(l0))+188)) = r
	F = *I(p.Add(a, v(u(l0))+184))
	h = F + r
	*I(p.Add(a, v(u(l0))+184)) = h
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541656), 4)))))
	if !(u(G) <= u(h)) {
		d = h
		goto c
	}
b:
	s = 1
	*I(p.Add(a, v(u(l0))+188)) = s
	N = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+184)) = N + s
	return 137
e:
	H = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(l0))+192)) = H
	J = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(l0))+196)) = J + 1
	K = Fn63552(m, l0, k, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
	return 0
}
func Fn63606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, o, q, g, r, s, t, w, x, y, c, z, e, A i
	var C, D, b, k, E i
	var f j
	_ = t
	l = m.G0
	n = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	if d == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != o {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if q&1 != 0 {
		goto a
	}
c:
	g = l0 + 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, g, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(z-e) < 376 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = e + 376
	b = e
e:
	if b == 0 {
		goto f
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = f
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	*J(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = k
	*I(p.Add(a, v(u(b))+40)) = 930576
	*I(p.Add(a, u(b))) = 11564752
	E = 1
	*H(p.Add(a, v(u(b))+48)) = h(E)
	*I(p.Add(a, v(u(b))+36)) = 11561408
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4))) = b
	return 0
b:
	return 0
d:
	A = Fn52150(m, c, 376)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, o, q, g, r, s, t, w, x, y, c, z, e, A i
	var C, D, b, k, E i
	var f j
	_ = t
	l = m.G0
	n = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	if d == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != o {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211266, 1))))
	if q&1 != 0 {
		goto a
	}
c:
	g = l0 + 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, g, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(z-e) < 376 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = e + 376
	b = e
e:
	if b == 0 {
		goto f
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = f
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	*J(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = k
	*I(p.Add(a, v(u(b))+40)) = 930576
	*I(p.Add(a, u(b))) = 11569028
	E = 1
	*H(p.Add(a, v(u(b))+48)) = h(E)
	*I(p.Add(a, v(u(b))+36)) = 11561408
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297232, 4))) = b
	return 0
b:
	return 0
d:
	A = Fn52150(m, c, 376)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, d, o, q, g, r, s, t, w, x, y, c, z, e, A i
	var C, D, b, k, E i
	var f j
	_ = t
	l = m.G0
	n = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n+384)), 0, 4)))
	if d == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if d != o {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918466, 1))))
	if q&1 != 0 {
		goto a
	}
c:
	g = l0 + 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	t = m.T0[s].(func(*base.Module, i, i) i)(m, g, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	x = m.G1
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, v(u(c))+4))
	if u(z-e) < 376 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = e + 376
	b = e
e:
	if b == 0 {
		goto f
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = f
	k = 0
	*I(p.Add(a, v(u(b))+12)) = k
	*J(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = k
	*I(p.Add(a, v(u(b))+40)) = 930576
	*I(p.Add(a, u(b))) = 11569204
	E = 1
	*H(p.Add(a, v(u(b))+48)) = h(E)
	*I(p.Add(a, v(u(b))+36)) = 11561408
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = f
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4))) = b
	return 0
b:
	return 0
d:
	A = Fn52150(m, c, 376)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		b = A
		goto e
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64058(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, N, f, l, O, n, t, w, x, P, Q, y, R, z, g, c i
	var S, T, A, V, h, W, C, X, o, d, D, E, Y, e, F, q i
	var G, Z, aa, H, J, ab, j, ac, K, r, ad, ae, af, L i
	_ = W
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297584, 4)))
	*I(p.Add(a, v(u(l0))+v(k[33]))) = s
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297588, 4)))
	*I(p.Add(a, v(u(l0))+v(k[34]))) = N
	f = s
e:
	l = 0
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(18540964), 4)))))
	if u(O) <= u(f) {
		g = l
		c = l
		goto b
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541104), 4)))))
	if n != 0 {
		goto f
	}
	t = 0
	g = t
	c = t
b:
	S = Fn62192(m, l0+24, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	if S != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[34])))
	V = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	W = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	C = h
i:
	if u(C) <= u(A) {
		goto a
	}
	X = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto j
	}
	o = l0 + 64
k:
	if o == 0 {
		goto a
	}
	d = o + A*1056
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	E = 134
	Y = Fn63356(m, l0+296112, c)
	a = m.M
	if Y != 0 {
		r = E
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	F = 64
	if u(e) < u(F) {
		goto l
	}
	q = F
m:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = q
	G = l0 + 296472
	if e == 0 {
		H = q
		goto n
	}
	if e == 0 {
		goto o
	}
	Z = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, G, Z, e)
o:
	aa = *I(p.Add(a, v(u(l0))+v(k[35])))
	H = aa
n:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G+H)), 0, 1))) = b(J)
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	j = *I(p.Add(a, v(u(d))+1036))
	if j == J {
		goto d
	}
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296544, d+8, j)
d:
	*I(p.Add(a, v(u(l0))+v(k[36]))) = ab
	*I(p.Add(a, v(u(l0))+v(k[37]))) = j
	if D&3 != 2 {
		r = E
		goto c
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if D == ac {
		goto p
	}
	K = 134
q:
	r = K
c:
	if r != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+v(k[33])))
	*I(p.Add(a, v(u(l0))+v(k[38]))) = ad
	ae = *I(p.Add(a, v(u(l0))+v(k[34])))
	*I(p.Add(a, v(u(l0))+v(k[39]))) = ae + 1
	return 0
r:
	return 137
f:
	w = 0
	x = f & 127
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(72), 4)))))
	if u(P) <= u(x) {
		g = w
		c = w
		goto b
	}
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(68), 4)))))
	y = Q + x*896
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(436), 4)))))
	if R&3 == 2 {
		goto s
	}
	z = 0
t:
	g = 1
	c = z
	goto b
s:
	z = y
	goto t
a:
	*I(p.Add(a, v(u(l0))+v(k[34]))) = 0
	af = *I(p.Add(a, v(u(l0))+v(k[33])))
	L = af + 1
	*I(p.Add(a, v(u(l0))+v(k[33]))) = L
	if g != 0 {
		f = L
		goto e
	}
	goto r
g:
	return 0
h:
	C = V
	goto i
j:
	o = X
	goto k
l:
	q = e
	goto m
p:
	K = 0
	goto q
}
func Fn64075(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, P, f, n, Q, o, t, w, x, R, S, y, T, z, g, c i
	var V, W, A, X, h, Y, C, Z, q, d, D, E, F, j, e, G i
	var r, H, aa, ab, J, K, ac, l, ad, L, N, ae, af, ag, O i
	_ = Y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297484, 4)))
	*I(p.Add(a, v(u(l0))+v(k[40]))) = s
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297488, 4)))
	*I(p.Add(a, v(u(l0))+v(k[41]))) = P
	f = s
e:
	n = 0
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18542348), 4)))))
	if u(Q) <= u(f) {
		g = n
		c = n
		goto b
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18542488), 4)))))
	if o != 0 {
		goto f
	}
	t = 0
	g = t
	c = t
b:
	V = Fn62190(m, l0+24, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	if V != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[41])))
	X = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	Y = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	C = h
i:
	if u(C) <= u(A) {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto j
	}
	q = l0 + 64
k:
	if q == 0 {
		goto a
	}
	d = q + A*1056
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	E = l0 + 296112
	F = c + 440
	if E == F {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4)))
	if 254 < u(j+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+v(k[42]))) = j
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, E, F, j)
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	r = G
n:
	*I(p.Add(a, v(u(l0))+v(k[43]))) = r
	H = l0 + 296372
	if e == 0 {
		J = r
		goto o
	}
	if e == 0 {
		goto p
	}
	aa = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, H, aa, e)
p:
	ab = *I(p.Add(a, v(u(l0))+v(k[43])))
	J = ab
o:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(K)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	l = *I(p.Add(a, v(u(d))+1036))
	if l == K {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296444, d+8, l)
d:
	*I(p.Add(a, v(u(l0))+v(k[44]))) = ac
	*I(p.Add(a, v(u(l0))+v(k[45]))) = l
	if D&3 != 2 {
		N = 134
		goto q
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if D == ad {
		goto r
	}
	L = 134
s:
	N = L
q:
	if N != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+v(k[40])))
	*I(p.Add(a, v(u(l0))+v(k[46]))) = ae
	af = *I(p.Add(a, v(u(l0))+v(k[41])))
	*I(p.Add(a, v(u(l0))+v(k[47]))) = af + 1
	return 0
t:
	return 137
f:
	w = 0
	x = f & 127
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(R) <= u(x) {
		g = w
		c = w
		goto b
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	y = S + x*768
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(436), 4)))))
	if T&3 == 2 {
		goto u
	}
	z = 0
v:
	g = 1
	c = z
	goto b
u:
	z = y
	goto v
a:
	*I(p.Add(a, v(u(l0))+v(k[41]))) = 0
	ag = *I(p.Add(a, v(u(l0))+v(k[40])))
	O = ag + 1
	*I(p.Add(a, v(u(l0))+v(k[40]))) = O
	if g != 0 {
		f = O
		goto e
	}
	goto t
g:
	return 0
h:
	C = X
	goto i
j:
	q = Z
	goto k
l:
	*I(p.Add(a, v(u(l0))+v(k[42]))) = 0
	goto c
m:
	r = e
	goto n
r:
	L = 0
	goto s
}
func Fn64078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, d, y, f, z, A, C, c i
	var e, g i
	var k j
	_ = s
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211264, 1))))
	if n != 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296101, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(y-f) < 1672 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = f + 1672
	c = f
d:
	if c == 0 {
		goto e
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1324, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 768276
	*I(p.Add(a, u(c))) = 11572304
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1664, 4))) = e
	*I(p.Add(a, v(u(c))+1332)) = 930576
	*I(p.Add(a, v(u(c))+36)) = 11547572
	*H(p.Add(a, v(u(c))+1340)) = h(g)
	*I(p.Add(a, v(u(c))+1328)) = 11561408
	*I(p.Add(a, v(u(c))+20)) = c + 1328
	*I(p.Add(a, v(u(c))+16)) = c + 36
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297492, 4))) = c
	return 0
a:
	return 0
c:
	z = Fn52150(m, d, 1672)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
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
func Fn64092(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, P, f, n, Q, o, w, x, y, R, S, z, T, A, g, c i
	var V, W, C, X, h, Y, D, Z, q, d, E, aa, F, e, G, r i
	var H, ab, ac, K, L, ad, l, ae, N, s, af, ag, ah, O i
	var ai j
	_ = Y
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297232, 4)))
	*I(p.Add(a, v(u(l0))+v(k[48]))) = t
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297236, 4)))
	*I(p.Add(a, v(u(l0))+v(k[49]))) = P
	f = t
e:
	n = 0
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18574848), 4)))))
	if u(Q) <= u(f) {
		g = n
		c = n
		goto b
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>6)&67108860, i(18574988), 4)))))
	if o != 0 {
		goto f
	}
	w = 0
	g = w
	c = w
b:
	V = Fn64093(m, l0+24, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	if V != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+v(k[49])))
	X = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	Y = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	D = h
i:
	if u(D) <= u(C) {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto j
	}
	q = l0 + 64
k:
	if q == 0 {
		goto a
	}
	d = q + C*1056
	E = 134
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1052, 1))))
	if aa != 1 {
		s = E
		goto c
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[50]))) = ai
	e = *I(p.Add(a, v(u(d))+4))
	G = 64
	if u(e) < u(G) {
		goto l
	}
	r = G
m:
	*I(p.Add(a, v(u(l0))+v(k[51]))) = r
	H = l0 + 296120
	if e == 0 {
		K = r
		goto n
	}
	if e == 0 {
		goto o
	}
	ab = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, H, ab, e)
o:
	ac = *I(p.Add(a, v(u(l0))+v(k[51])))
	K = ac
n:
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+K)), 0, 1))) = b(L)
	ad = *I(p.Add(a, v(u(d))+1048))
	l = *I(p.Add(a, v(u(d))+1036))
	if l == L {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296192, d+8, l)
d:
	*I(p.Add(a, v(u(l0))+v(k[52]))) = ad
	*I(p.Add(a, v(u(l0))+v(k[53]))) = l
	if F&3 != 2 {
		s = E
		goto c
	}
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if F == ae {
		goto p
	}
	N = 134
q:
	s = N
c:
	if s != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+v(k[48])))
	*I(p.Add(a, v(u(l0))+v(k[54]))) = af
	ag = *I(p.Add(a, v(u(l0))+v(k[49])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = ag + 1
	return 0
r:
	return 137
f:
	x = 0
	y = f & 255
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(R) <= u(y) {
		g = x
		c = x
		goto b
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	z = S + y*3904
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(464), 4)))))
	if T&3 == 2 {
		goto s
	}
	A = 0
t:
	g = 1
	c = A
	goto b
s:
	A = z
	goto t
a:
	*I(p.Add(a, v(u(l0))+v(k[49]))) = 0
	ah = *I(p.Add(a, v(u(l0))+v(k[48])))
	O = ah + 1
	*I(p.Add(a, v(u(l0))+v(k[48]))) = O
	if g != 0 {
		f = O
		goto e
	}
	goto r
g:
	return 0
h:
	D = X
	goto i
j:
	q = Z
	goto k
l:
	r = e
	goto m
p:
	N = 0
	goto q
}
func Fn64110(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, P, f, n, Q, o, t, w, x, R, S, y, T, z, g, c i
	var V, W, A, X, h, Y, C, Z, q, d, D, E, F, j, e, G i
	var r, H, aa, ab, J, K, ac, l, ad, L, N, ae, af, ag, O i
	_ = Y
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297324, 4)))
	*I(p.Add(a, v(u(l0))+v(k[56]))) = s
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297328, 4)))
	*I(p.Add(a, v(u(l0))+v(k[57]))) = P
	f = s
e:
	n = 0
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(18541656), 4)))))
	if u(Q) <= u(f) {
		g = n
		c = n
		goto b
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(f)>>5)&134217724, i(18541796), 4)))))
	if o != 0 {
		goto f
	}
	t = 0
	g = t
	c = t
b:
	V = Fn62186(m, l0+24, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	if V != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+v(k[57])))
	X = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	Y = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	C = h
i:
	if u(C) <= u(A) {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto j
	}
	q = l0 + 64
k:
	if q == 0 {
		goto a
	}
	d = q + A*1056
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	E = l0 + 296112
	F = c + 440
	if E == F {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 536, 4)))
	if 95 < u(j+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+v(k[58]))) = j
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, E, F, j)
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = 64
	if u(e) < u(G) {
		goto m
	}
	r = G
n:
	*I(p.Add(a, v(u(l0))+v(k[59]))) = r
	H = l0 + 296212
	if e == 0 {
		J = r
		goto o
	}
	if e == 0 {
		goto p
	}
	aa = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, H, aa, e)
p:
	ab = *I(p.Add(a, v(u(l0))+v(k[59])))
	J = ab
o:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(H+J)), 0, 1))) = b(K)
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1048, 4)))
	l = *I(p.Add(a, v(u(d))+1036))
	if l == K {
		goto d
	}
	if l == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+296284, d+8, l)
d:
	*I(p.Add(a, v(u(l0))+v(k[60]))) = ac
	*I(p.Add(a, v(u(l0))+v(k[61]))) = l
	if D&3 != 2 {
		N = 134
		goto q
	}
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(436), 4)))))
	if D == ad {
		goto r
	}
	L = 134
s:
	N = L
q:
	if N != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+v(k[56])))
	*I(p.Add(a, v(u(l0))+v(k[62]))) = ae
	af = *I(p.Add(a, v(u(l0))+v(k[57])))
	*I(p.Add(a, v(u(l0))+v(k[63]))) = af + 1
	return 0
t:
	return 137
f:
	w = 0
	x = f & 127
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(R) <= u(x) {
		g = w
		c = w
		goto b
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	y = S + x*576
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(436), 4)))))
	if T&3 == 2 {
		goto u
	}
	z = 0
v:
	g = 1
	c = z
	goto b
u:
	z = y
	goto v
a:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = 0
	ag = *I(p.Add(a, v(u(l0))+v(k[56])))
	O = ag + 1
	*I(p.Add(a, v(u(l0))+v(k[56]))) = O
	if g != 0 {
		f = O
		goto e
	}
	goto t
g:
	return 0
h:
	C = X
	goto i
j:
	q = Z
	goto k
l:
	*I(p.Add(a, v(u(l0))+v(k[58]))) = 0
	goto c
m:
	r = e
	goto n
r:
	L = 0
	goto s
}
func Fn64113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, d, y, f, z, A, C, c i
	var e, g i
	var k j
	_ = s
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211264, 1))))
	if n != 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296101, 1))) = b(o)
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(y-f) < 880 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = f + 880
	c = f
d:
	if c == 0 {
		goto e
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = e
	k = 0
	*J(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 532, 4))) = e
	*I(p.Add(a, v(u(c))+40)) = 827964
	*I(p.Add(a, u(c))) = 11572672
	g = 1
	*H(p.Add(a, v(u(c))+48)) = h(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = e
	*I(p.Add(a, v(u(c))+540)) = 930576
	*I(p.Add(a, v(u(c))+36)) = 11547456
	*H(p.Add(a, v(u(c))+548)) = h(g)
	*I(p.Add(a, v(u(c))+536)) = 11561408
	*I(p.Add(a, v(u(c))+20)) = c + 536
	*I(p.Add(a, v(u(c))+16)) = c + 36
e:
	*I(p.Add(a, v(u(l0))+16)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297332, 4))) = c
	return 0
a:
	return 0
c:
	z = Fn52150(m, d, 880)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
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
func Fn64186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, t, w, x, e, y, h, k, z, A, C, D, E i
	var F, G, K, L, N, O, P, Q, l, n, o, R, S, T, U, V i
	var W, X, Y, Z, aa, ab, ac, q i
	var ad, r, s j
	_, _, _ = D, K, P
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto d
	}
	c = g
	d = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = t
g:
	k = h & 65535
	switch k {
	case 0, 1, 2:
		goto h
	case 3:
		goto i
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
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if q != 0 {
		c = q
		d = d + 4
		goto e
	}
d:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>3))), 0, 1))))
	if i(u(y)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto g
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 452, 4)))
	Fn63373(m, c, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto a
l:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	Fn63373(m, c, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	goto a
c:
	l = 0
	n = *I(p.Add(a, v(u(c))+12))
	if n == l {
		goto n
	}
	o = n + l
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	T = R | S
	*B(p.Add(a, u(o))) = b(T)
o:
	goto a
k:
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 8)))
	if s == 0 {
		goto c
	}
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, c, s, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
j:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8)))
	if r == 0 {
		goto c
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	K = m.T0[G].(func(*base.Module, i, j, i) i)(m, c, r, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
i:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 8)))
	A = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	D = m.T0[C].(func(*base.Module, i, j, i) i)(m, c, ad, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
h:
	Fn63363(m, l0+24, k, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
b:
	return 0
n:
	U = i(*B(p.Add(a, v(u(c))+16)))
	if U != 1 {
		goto p
	}
	V = 1
	*B(p.Add(a, v(u(c))+17)) = b(V)
	W = m.G1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = Y
p:
	goto o
}
func Fn64460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, k, l, b, n, t, w, x, y, z, c, A, B, C, D i
	var E, F, G, g, h, H, o, K, d, j, q, r, L, s, N, O i
	if l1 == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f != 0 {
		goto d
	}
	k = (l1 + 23) & -4
	l = 1048576
	if u(l) < u(k) {
		goto e
	}
	b = l
f:
	n = Fn64461(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if n != 1 {
		goto g
	}
	w = Fn64462(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
h:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 68719476736
	*I(p.Add(a, v(u(c))+4)) = b
	*I(p.Add(a, u(c))) = n
	A = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = c
	B = *I(p.Add(a, v(u(l0))+8))
	g = B
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	o = H + l1
	K = *I(p.Add(a, u(h)))
	if u(K) < u(o) {
		goto i
	}
	*I(p.Add(a, v(u(h))+4)) = o
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	q = d + j
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = j
	r = 4
	*I(p.Add(a, v(u(d))+12)) = j + (l1+3)&-4 + r
	L = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = L + 1
	return q + r
b:
	E = *I(p.Add(a, u(l0)))
	F = Fn64464(m, E, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = F
	goto c
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	D = *I(p.Add(a, v(u(f))+4))
	if u((l1+3)&-4+C+4) <= u(D) {
		g = e
		goto c
	}
	goto b
g:
	y = Fn64463(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto h
e:
	b = k
	goto f
a:
	return 0
i:
	s = Fn9036(m, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 135
	Fn9040(m, s, 11578000, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, c, r, e, s, f, t, d, w, x, y, z, g, A i
	var B, C, D, h, E, F, G, k, l, H, n i
	var K, L j
	_ = r
	o = m.G0
	b = o - 448
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	r = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = e
	s = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto d
	}
	f = l1
e:
	*I(p.Add(a, v(u(b))+32)) = f
	K = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+8)) = K
	Fn22977(m, b+40, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 11581036
	*I(p.Add(a, v(u(b))+24)) = 28200
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l0
	d = 0
	w = Fn22968(m, b+40, l0, b+16, 1, d, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(b))+28))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if h == 0 {
		goto g
	}
	E = *I(p.Add(a, v(u(b))+16))
	m.T0[h].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
g:
	k = 0
	if w == k {
		n = k
		goto i
	}
	*I(p.Add(a, u(b))) = 1187985
	l = 1815
	Fn52178(m, l, 0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = l
i:
	m.G0 = b + 448
	return n
b:
	e = q
	goto c
d:
	f = s
	goto e
a:
	return 0
f:
	y = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if g == 0 {
		goto j
	}
	A = *I(p.Add(a, v(u(b))+16))
	m.T0[g].(func(*base.Module, i))(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto a
k:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn64756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, n, e, x, y, z, A, C, D, E, F, G, K, g, L, o i
	var N, O, q, P, d, Q, f, R, c, S, T, V, r, W, X, l i
	var Y i
	var s, t j
	_, _, _, _ = C, D, O, P
	w = m.G0
	if l2 != 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 884, 4)))
	if n == 0 {
		goto d
	}
	e = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	y = m.T0[x].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l1, 31, e, e, e, e, e, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
b:
	Fn28610(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	Fn28622(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	g = l0 + 3128
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if L&15 != 0 {
		goto f
	}
	o = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(o), base.Ui32(i(10))))
	if N == o {
		goto g
	}
f:
	O = Fn9547(m, g, 0)
	a = m.M
g:
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5868, 4))) = q
	P = Fn9550(m, g)
	a = m.M
	if l3 == q {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if Q != 3 {
		c = d
		goto h
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = s
	f = 0
	*B(p.Add(a, v(u(d))+76)) = b(f)
	*H(p.Add(a, v(u(d))+68)) = h(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = f
	*I(p.Add(a, v(u(d))+600)) = f
	*I(p.Add(a, v(u(d))+588)) = f
	*I(p.Add(a, v(u(d))+72)) = f
	R = *I(p.Add(a, v(u(l0))+v(k[64])))
	c = R
h:
	S = 0
	*B(p.Add(a, v(u(l0))+v(k[65]))) = b(S)
	T = *I(p.Add(a, v(u(l0))+1024))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 1096, 4)))
	if V != 2 {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = r
	W = *I(p.Add(a, v(u(c))+632))
	X = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = r + W + X
i:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = l
	*I(p.Add(a, v(u(c))+44)) = l
	*I(p.Add(a, v(u(c))+52)) = l
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
c:
	return
a:
	m.ExcPending = 0
	m.G0 = w
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, v(u(l1))+80)) = 2014
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	C = Fn9465(m, l1+85, A)
	a = m.M
	D = 0
	E = i(*H(p.Add(a, k[66])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+601)), 0, 2))) = h(E)
	F = *I(p.Add(a, k[67]))
	*I(p.Add(a, v(u(l1))+597)) = F
	goto b
j:
	return
}
func Fn64993(m *base.Module, l0 int32) {
	a := m.M
	var n, g, b, h, j, k, o, f, l, q, r, s, t, w, c, x i
	var y, z, d, A, B, C, e, D, E, F i
	if l0 == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
		if g == 0 {
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if h == 0 {
			} else {
				j = 0
				*I(p.Add(a, u(b))) = j
				*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = j
				k = 18399584
				*I(p.Add(a, v(u(b))+8)) = k
				*I(p.Add(a, v(u(b))+4)) = k
				o = *I(p.Add(a, v(u(b))+16))
				*I(p.Add(a, v(u(b))+12)) = o
				f = h
				for {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					Fn9058(m, f)
					a = m.M
					if l != 0 {
						f = l
						continue
					}
					break
					break
				}
			}
			q = *I(p.Add(a, v(u(l0))+4))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
			Fn9058(m, s)
			a = m.M
			t = *I(p.Add(a, v(u(l0))+4))
			w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			Fn9058(m, w)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
		if c == 0 {
		} else {
			x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
			if -1 < x {
			} else {
				y = *I(p.Add(a, u(c)))
				z = *I(p.Add(a, v(u(c))+8))
				Fn9018(m, y, z&2147483647)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if d == 0 {
		} else {
			A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
			if -1 < A {
			} else {
				B = *I(p.Add(a, u(d)))
				C = *I(p.Add(a, v(u(d))+8))
				Fn9018(m, B, C&2147483647)
				a = m.M
			}
			Fn9018(m, d, 12)
			a = m.M
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		if e == 0 {
		} else {
			D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
			if -1 < D {
			} else {
				E = *I(p.Add(a, u(e)))
				F = *I(p.Add(a, v(u(e))+8))
				Fn9018(m, E, F&2147483647)
				a = m.M
			}
			Fn9018(m, e, 12)
			a = m.M
		}
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn65499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	a := m.M
	var H, J, c, s, t, w, g, K, x, y, h, n, z, L, N, k i
	var A, O, C, D, o, d, E, P, Q, F, R, q, l i
	var e, f, r, G j
	H = 0
	J = m.G0
	c = J - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(H)
	s = base.B2i32(-1 < l3) | base.B2i32(-1 < l4)
	if s != 0 {
		goto c
	}
	e = 0 - l4
d:
	if e == 0 {
		goto e
	}
	t = c + 64
	if v(e) < 2147483648 {
		x = t
		G = e
		goto f
	}
	w = t
	f = e
g:
	g = w + -1
	r = base.I64_div_u_s(f, j(10))
	K = base.I32_wrap_i64(f+r*246) + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(K)
	if 21474836479 < v(f) {
		w = g
		f = r
		goto g
	}
	if v(f) < 10 {
		k = g
		goto b
	}
	x = g
	G = r
f:
	y = x
	h = base.I32_wrap_i64(G)
h:
	n = y + -1
	z = base.I32_div_u_s(h, i(10))
	L = z*246 + h + 48
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(L)
	if 9 < u(h) {
		y = n
		h = z
		goto h
	}
	k = n
b:
	if s != 0 {
		C = k
		goto i
	}
	A = k + -1
	O = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(O)
	C = A
i:
	if l2 == 0 {
		l = l1
		goto a
	}
	D = l1 + l2
	o = C
	d = l1
j:
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if E == 0 {
		l = d
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 36, 4)))
	F = m.T0[Q].(func(*base.Module, i, i, i, i) i)(m, l0, E, d, D)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	if F < 1 {
		l = d
		goto a
	}
	q = d + F
	if u(q) < u(D) {
		o = o + 1
		d = q
		goto j
	}
	l = q
a:
	m.G0 = c + 80
	return l - l1
e:
	N = 48
	*B(p.Add(a, v(u(c))+63)) = b(N)
	k = c + 63
	goto b
c:
	e = l4
	goto d
k:
	return 0
}
func Fn65706(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, l, g, n, o, E, q, a, c, F, G, r, s, d, t, w i
	var x, e, h, y, z, A, j, C, D i
	if 18446744073705899481 < v(l0+-3652500) {
		l = 100
		g = base.I32_div_u_s(base.I32_wrap_i64(l0)*l, i(36525))
		n = g + -1
		o = 2
		E = base.I32_div_u_s(n&65535, l)
		q = 3
		a = g
		c = base.I32_wrap_i64(base.I64_extend_i32_u(g)*4294966931+l0) - i(u(n)>>(uint(o)%32)) + i(u(E*q+q)>>(uint(o)%32))
		for {
			F = base.I32_div_u_s(a, i(100))
			G = base.I32_div_u_s(a, i(400))
			if a&3 != 0 {
				d = 365
			} else {
				if F*100 != a {
					d = 366
				} else {
					if G*400 == a {
						r = 366
					} else {
						r = 365
					}
					if a != 0 {
						s = r
					} else {
						s = 365
					}
					d = s
				}
			}
			if u(c) <= u(d) {
				break
			}
			a = a + 1
			c = c - d
			continue
			break
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = 1
		t = 59
		w = base.B2i32(d == 366) & base.B2i32(u(t) < u(c))
		x = c + -1
		if w != 0 {
			e = x
		} else {
			e = c
		}
		if u(e) < 32 {
			D = e
		} else {
			h = 1
			y = e
			z = 31
			for {
				A = h + 1
				*I(p.Add(b, u(l2))) = A
				j = y - z
				C = i(*B(p.Add(b, base.MemoryEA(m, v(u(h+i(k[68]))), 0, 1))))
				if u(C) < u(j) {
					h = A
					y = j
					z = C
					continue
				}
				break
				break
			}
			D = j
		}
		*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = a
		*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = D + w&base.B2i32(x == t)
		return
	}
	f = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	*I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	return
}
func Fn65838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, q, e, r, s, f, t, g, w, K, L, x, y, z, A, c i
	var h, N, d, C, k, O, D, E, l, F, G i
	var H, n, P, Q j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+4))
	e = l1 - q
	if u(e) <= u(o) {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
		s = 4
		if u(s) < u(r) {
			f = r
		} else {
			f = s
		}
		t = 6
		if u(f) < u(t) {
			g = f
		} else {
			g = t
		}
		w = i(j(i(-1)<<(uint(g)%32)) ^ j(i(-1)))
		K = *I(p.Add(a, v(u(l0))+40))
		L = *I(p.Add(a, v(u(l0))+92))
		x = *I(p.Add(a, v(u(l0))+36))
		H = base.I64_extend_i32_u(56 - x)
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
		z = 6
		if u(y) < u(z) {
			A = y
		} else {
			A = z
		}
		c = o
		for {
			h = q + c
			n = *J(p.Add(a, v(u(l0))+80))
			switch A + -5 {
			case 0:
				P = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				d = base.I32_wrap_i64(j(v(P*-3523014627271114752^n) >> (uint(H) % 64)))
			case 1:
				Q = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
				d = base.I32_wrap_i64(j(v(Q*-3523014627193847808^n) >> (uint(H) % 64)))
			default:
				N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
				d = i(u(N*-1640531535^base.I32_wrap_i64(n)) >> (uint(24-x) % 32))
			}
			C = i(u(d)>>8) << (uint(g) % 32)
			k = i(j(K) + j(C))
			O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
			D = (O + 63) & w
			if D != 0 {
				E = 0
			} else {
				E = w
			}
			l = E + D
			*B(p.Add(a, u(k))) = b(l)
			*B(p.Add(a, base.MemoryEA(m, v(u(k+l)), 0, 1))) = b(d)
			F = 2
			*I(p.Add(a, base.MemoryEA(m, v(u(L+C<<(uint(F)%32)+l<<(uint(F)%32))), 0, 4))) = c
			G = c + 1
			if u(G) < u(e) {
				c = G
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+28)) = e
	return
}
func Fn66167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, b, B, C, D, E, d, o, e, q, r, g, c, F, G i
	var J, s, h, K, L, k, N, t i
	var w, x, l, y, z, A j
	if u(l1) <= u(l0) {
		t = l0
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = base.I32_extend16_s(f)
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	B = *I(p.Add(a, v(u(l2))+24))
	C = *I(p.Add(a, v(u(l2))+16))
	D = *I(p.Add(a, v(u(l2))+12))
	E = i(*H(p.Add(a, u(l2))))
	d = l0
e:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = base.I64_extend_i32_u(o) & 255
	if -1 < o {
		r = d
		A = w
		goto d
	}
	e = d + 1
	x = w
	l = 7
f:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = (base.I64_extend_i32_u(q)&255+-1)<<(uint(l)%64) + x
	if 0 <= q {
		r = e
		A = y
		goto d
	}
	z = l + 7
	if z != 70 {
		e = e + 1
		x = y
		l = z
		goto f
	}
	return 0
c:
	return t
g:
	t = g
	goto c
d:
	g = r + 1
	c = base.I32_wrap_i64(A)
	if E&65535 != 1536 {
		goto h
	}
	if c < n {
		goto a
	}
	if n+i(u(f)>>16) <= c {
		goto a
	}
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if s != h {
		k = s
		goto j
	}
	Fn66157(m, b, h, h+1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, u(b)))
	k = L
j:
	*I(p.Add(a, u(b))) = k + 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N+k<<2)), 0, 4))) = c
k:
	if u(g) < u(l1) {
		d = g
		goto e
	}
	goto g
a:
	Fn66148(m, D, C, B, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto k
h:
	F = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto i
	}
	goto a
b:
	return 0
}
func Fn66182(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, k, c, o, f, B, C, D, g, q, h, d, r i
	var E, s, F, G, e, H, K, t, L, l, w, N, n i
	var x j
	y = m.G0
	b = y - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = -4294967296
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = (A + -1) & l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+k<<2)), 0, 4)))
	if c == l2 {
		h = k
		d = c
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&1 != 0 {
		goto c
	}
	o = c
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f == l2 {
		goto e
	}
	if f != 0 {
		o = f
		goto d
	}
e:
	if f != 0 {
		h = k
		d = c
		goto b
	}
c:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn66181(m, b+24, l0, B, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	D = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D+g<<2)), 0, 4)))
	if q&1 != 0 {
		goto g
	}
	h = g
	d = q
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if d != l2 {
		goto h
	}
	s = r
i:
	F = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(F+h<<2)), 0, 4))) = s
	e = h
j:
	H = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = H + -1
	K = *I(p.Add(a, v(u(l0))+12))
	if e != K {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	if u(t) <= u(e) {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+16))
	l = L + e<<2
	w = e
k:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if N != 0 {
		goto a
	}
	n = w + 1
	*I(p.Add(a, v(u(l0))+12)) = n
	if t != n {
		l = l + 4
		w = n
		goto k
	}
a:
	m.G0 = b + 32
	return
g:
	x = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = x
	*J(p.Add(a, u(b))) = x
	Fn66250(m, l0, g, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = g
		goto j
	}
f:
	return
h:
	E = Fn66217(m, l2, r)
	a = m.M
	*I(p.Add(a, u(d))) = E
	s = d
	goto i
}
func Fn66186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, k, c, o, f, B, C, g, q, h, d, r, D i
	var s, E, F, e, G, H, t, K, l, w, L, n i
	var N, x j
	y = m.G0
	b = y - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = -4294967296
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	k = (A + -1) & l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+k<<2)), 0, 4)))
	if c == l2 {
		h = k
		d = c
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&1 != 0 {
		goto c
	}
	o = c
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if f == l2 {
		goto e
	}
	if f != 0 {
		o = f
		goto d
	}
e:
	if f != 0 {
		h = k
		d = c
		goto b
	}
c:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	Fn66185(m, b+24, l0, N, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
	C = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C+g<<2)), 0, 4)))
	if q&1 != 0 {
		goto g
	}
	h = g
	d = q
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if d != l2 {
		goto h
	}
	s = r
i:
	E = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+h<<2)), 0, 4))) = s
	e = h
j:
	G = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = G + -1
	H = *I(p.Add(a, v(u(l0))+12))
	if e != H {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+4))
	if u(t) <= u(e) {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+16))
	l = K + e<<2
	w = e
k:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if L != 0 {
		goto a
	}
	n = w + 1
	*I(p.Add(a, v(u(l0))+12)) = n
	if t != n {
		l = l + 4
		w = n
		goto k
	}
a:
	m.G0 = b + 32
	return
g:
	x = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = x
	*J(p.Add(a, u(b))) = x
	Fn66250(m, l0, g, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		e = g
		goto j
	}
f:
	return
h:
	D = Fn66217(m, l2, r)
	a = m.M
	*I(p.Add(a, u(d))) = D
	s = d
	goto i
}
func Fn66328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, c, w, ab, ac, x, y, ad, z, A, b, g, B, C, D, d i
	var h, ae, E, F, G, H, K, l, L, N, O, e, n, af, P, Q i
	var R, S, o, ag, T, ah, ai, V, aj, ak, al, am i
	var f, W, X, q, r, an, Y, Z, s, t, ao, ap j
	_ = al
	aa = m.G0
	c = aa - 16
	m.G0 = c
	w = 9686480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = w
	ab = Fn8421(m, l0+4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = l0 + 24
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	*I(p.Add(a, u(l0))) = 14734976
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 15248, 4)))
	ad = *I(p.Add(a, v(u(l1))+v(k[69])))
	z = l0 + 52
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = f
	*I(p.Add(a, v(u(l0))+36)) = ad
	*I(p.Add(a, v(u(l0))+40)) = y
	A = c + 8
	W = base.I64_extend_i32_u(y)
	b = l0 + 36
	g = 1
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	X = base.I64_extend_i32_u(B)
	if v(W) < v(X) {
		goto b
	}
	q = X
c:
	if v(q) < 128 {
		d = g
		goto d
	}
	r = q
	C = 1
e:
	D = C + 1
	if 16383 < v(r) {
		r = j(v(r) >> 7)
		C = D
		goto e
	}
	d = D
d:
	if u(d+g) <= u(B) {
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(b))+4)) = h
	G = h
	H = h
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = G
	*I(p.Add(a, u(A))) = H
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+44)) = an
	K = c + 8
	Y = j(*U(p.Add(a, v(u(l0))+40)))
	l = 1
	L = *I(p.Add(a, v(u(b))+4))
	Z = base.I64_extend_i32_u(L)
	if v(Y) < v(Z) {
		goto h
	}
	s = Z
i:
	if v(s) < 128 {
		e = l
		goto j
	}
	t = s
	N = 1
k:
	O = N + 1
	if 16383 < v(t) {
		t = j(v(t) >> 7)
		N = O
		goto k
	}
	e = O
j:
	if u(e+l) <= u(L) {
		goto l
	}
	n = 0
	*I(p.Add(a, v(u(b))+4)) = n
	R = n
	S = n
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = R
	*I(p.Add(a, u(K))) = S
	ao = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(z))) = ao
	o = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, u(x))) = o
	*I(p.Add(a, v(u(l0))+20)) = o
	ag = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, v(u(l0))+28)) = o + ag
	T = *I(p.Add(a, v(u(l0))+32))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 156, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-12)), 0, 4)))
	V = T + 156 + ai
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4))) = l0
	Fn8069(m, V, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto n
	}
	m.G0 = c + 16
	return l0
a:
	return 0
b:
	q = W
	goto c
f:
	Fn66349(m, 58, g, b)
	a = m.M
	ae = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(b))+4))
	Fn66349(m, 0, d, b)
	a = m.M
	if u(d) < u(E) {
		goto o
	}
	F = E
p:
	G = F
	H = ae
	goto g
o:
	F = d
	goto p
h:
	s = Y
	goto i
l:
	Fn66349(m, 10, l, b)
	a = m.M
	af = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+4))
	Fn66349(m, 0, e, b)
	a = m.M
	if u(e) < u(P) {
		goto q
	}
	Q = P
r:
	R = Q
	S = af
	goto m
q:
	Q = e
	goto r
n:
	ak = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = w
	al = Fn8423(m, ab)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
}
