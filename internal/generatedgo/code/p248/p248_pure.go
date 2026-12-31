package p248

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p247"
	"sync/atomic"
	p "unsafe"
)

func Fn359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, e, k, l, n, j, o, b, q, r, s, f, t, w, x, y i
	var z, A, B, g, C, c, d, D i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	e = Fn2834(m, h)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e < 0 {
		goto c
	}
	if u(e) <= u(l2) {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 531362, 6141, 333566)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	d = 0
b:
	Fn2608(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return d
d:
	b = Fn2607(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 531362, 6147, 333566)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = f
		d = 0
		goto b
	}
a:
	return 0
e:
	w = Fn2621(m, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	y = Fn2617(m, b, l1, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 < y {
		goto g
	}
f:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531362, 6153, 333566)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = 0
	Fn863(m, l0, 80, 786691, g, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = b
	d = g
	goto b
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = e
	c = b
	d = 1
	goto b
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, o, q, d, r, s, t, w, x, e, y, f, z, A, C, g i
	var D, E, F, h, G, b, j, k, l, n i
	if l2 != 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	c = 3
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = c
	return -1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 1
	switch l2 + 3 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		b = l2
	}
b:
	j = -1
	if j < b {
		goto i
	}
	k = j
j:
	l = -3
	if b&l == l {
		goto k
	}
	n = k
l:
	return n
e:
	c = 2
	goto f
h:
	f = -2
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2332, 4)))
	A = *I(p.Add(a, v(u(l0))+2324))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	g = m.T0[C].(func(*base.Module, i) i)(m, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g == -1 {
		b = f
		goto b
	}
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, l3, l4, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn863(m, l0, g, 313, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = f
	goto b
g:
	if l1 == 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, l3, l4, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 80, 786691, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = -2
	goto b
m:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 1))))
	if s&128 == 0 {
		goto n
	}
	if l0 == 0 {
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	if t != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+72)) = 2
c:
	*I(p.Add(a, v(u(l0))+300)) = 0
	b = -3
	goto b
a:
	return 0
n:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, l3, l4, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 0
	Fn863(m, l0, 50, 294, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = -3
	goto b
i:
	k = b
	goto j
k:
	n = 0
	goto l
}
func Fn703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var d, j, b, e, k, f, l, n, o, g, q, h, r, s, c i
	d = Fn673(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l31, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d != 1 {
		c = d
		goto c
	}
	switch l2 + -768 {
	case 0:
		goto d
	case 1, 2, 3:
		goto e
	case 4:
		goto f
	default:
	}
	if l2 != 65536 {
		goto g
	}
	b = 9373460
b:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l31)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 2684, 4))) = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i, i, i, i, i, i, i, i, i, i, i) i)(m, e, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if f == 1 {
		c = 1
		goto c
	}
	h = f
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l31)), 0, 4)))
	Fn675(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l31))) = 0
	c = h
c:
	return c
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 525115, 1438, 216104)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 20, 786691, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = -2
	goto h
d:
	b = 9373188
	goto b
e:
	b = 9372972
	goto b
f:
	b = 9373116
	goto b
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, n, o, q, g, r, h, s, t, w, d, x, y, z, A, j i
	var C, D, E, F, e, G, H, J, K, k, L, N, O, P, Q, b i
	var R, S, f, T, c i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4)))
	if l != 0 {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 116, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 1))))
	if q&8 != 0 {
		goto d
	}
	g = 2
	r = *I(p.Add(a, v(u(l0))+1996))
	if 771 < r {
		c = g
		goto c
	}
	h = 0
	s = Fn218(m, l0, 9, h, 769, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+1996))
	if w < 770 {
		c = g
		goto c
	}
d:
	d = 42
	x = Fn3788(m, l1, 65281, 2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	z = Fn3774(m, l1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		goto b
	}
	j = 1
	C = Fn3788(m, l1, 0, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	E = Fn3775(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = d
		goto b
	}
	c = j
c:
	return c
b:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 522350, b, 376140)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 80, 786691, f, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = f
	goto c
e:
	e = 55
	G = Fn3788(m, l1, 65281, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = e
		goto b
	}
	J = Fn3774(m, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		b = e
		goto b
	}
	k = 1
	L = *I(p.Add(a, v(u(l0))+816))
	N = Fn3793(m, l1, l0+752, L, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		b = e
		goto b
	}
	P = Fn3775(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		c = k
		goto c
	}
	b = e
	goto b
a:
	return 0
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, d, n, g, o, h, f, q, b, r, s, t, w, j, x i
	var y, z, A, B, C, D, E, F, G, k, e i
	_ = C
	c = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = Fn1016(m, c, c, n, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	if l0 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		b = h
		goto d
	}
c:
	f = Fn1150(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		e = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = 2
	b = f
d:
	r = Fn1068(m, b, 0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 522427, 311, 830354)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 13, 524301, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l0 == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if y == b {
		goto g
	}
f:
	Fn1151(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	e = 0
b:
	m.G0 = d + 16
	return e
a:
	return 0
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = *I(p.Add(a, u(l1)))
	C = Fn1016(m, A, d+12, B, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l1))) = E + l2
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if G != 0 {
		goto h
	}
	k = 0
i:
	*I(p.Add(a, v(u(b))+4)) = F&-257 | k
	if l0 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
j:
	e = b
	goto b
h:
	k = 256
	goto i
}
func Fn1429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, g, e, h, k, l, n i
	var o, q, y, z, r, A, B, s, C, D, f, t, E, F, w, G j
	var H, x j
	if 1 <= l3 {
		b = l0
		c = l1
		d = l2
		o = 0
		g = l3
		for {
			if 3 < u(g) {
				A = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
				B = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
				s = o + A + B
				*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = u(s)
				h = 4
				C = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 4))))
				D = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 4))))
				f = 32
				t = C + D + j(v(s)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+h)), 0, 4))) = u(t)
				k = 8
				E = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+k)), 0, 4))))
				F = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+k)), 0, 4))))
				w = E + F + j(v(t)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = u(w)
				l = 12
				G = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 4))))
				H = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 4))))
				x = G + H + j(v(w)>>(uint(f)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4))) = u(x)
				n = 16
				b = b + n
				c = c + n
				d = d + n
				o = j(v(x) >> (uint(f) % 64))
				g = g + -4
				continue
			}
			break
			break
		}
		q = o
		e = 0
		for {
			if l3&3<<2 == e {
				break
			}
			y = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 4))))
			z = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+e)), 0, 4))))
			r = q + y + z
			*U(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = u(r)
			q = j(v(r) >> 32)
			e = e + 4
			continue
			break
		}
		return base.I32_wrap_i64(q)
	}
	return 0
}
func Fn1648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, b, c, g, h, j, w, x, y, z, k, l, n, A, B i
	var C, o, D, E, e, F, G, H, K, f, L, N, O, q, r, P i
	var s i
	d = 0
	t = m.G0
	b = t - 64
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
	*I(p.Add(a, v(u(b))+12)) = d
	c = l0 + 8
	g = b + 44
	h = b + 48
	j = b + 52
	if g == d {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = w
d:
	if h == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = x
e:
	if j == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = z
	k = b + 24
	l = b + 12
	n = b + 8
	if k == 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = A
g:
	if l == 0 {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = B
h:
	if n == 0 {
		goto i
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = C
i:
	o = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+16)) = o
	D = *I(p.Add(a, v(u(b))+8))
	if D == -1 {
		f = d
		goto a
	}
	E = *I(p.Add(a, v(u(b))+24))
	if E == 0 {
		f = d
		goto a
	}
	if o < 1 {
		f = d
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 8
	*I(p.Add(a, v(u(b))+32)) = b + 16
	e = Fn1365(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+36)) = e
	if e != 0 {
		goto j
	}
	s = 0
k:
	m.G0 = b + 64
	return s
c:
	Fn1363(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	s = r
	goto k
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = f
	L = Fn1646(m, b+44, l1)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		O = *I(p.Add(a, v(u(b))+36))
		q = O
		r = L
		goto c
	}
b:
	return 0
j:
	G = *I(p.Add(a, v(u(b))+8))
	H = Fn1373(m, e, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		f = b + 32
		goto a
	}
	q = e
	r = 0
	goto c
}
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, l, n, o, f, q, b, r, g, h, s, t, w, x, j, y i
	var z, c, d, A, B, k, C, D, E i
	_ = D
	if l0 != 0 {
		b = l0
		goto c
	}
	e = Fn1822(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn2573(m, 531256, 112, 488326)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 37, 524325, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if r == 0 {
		goto e
	}
	c = 110
	d = 125
b:
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531256, d, 488326)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 37, c, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 != 0 {
		goto f
	}
	D = Fn1823(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l3
	b = e
	goto c
a:
	return 0
e:
	g = 111
	h = 139
	if l1 == 0 {
		c = g
		d = h
		goto b
	}
	s = Fn1825(m, b, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = 112
		d = 134
		goto b
	}
	w = *I(p.Add(a, v(u(b))+32))
	if w == 0 {
		c = g
		d = h
		goto b
	}
	x = *I(p.Add(a, u(b)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if j == 0 {
		c = 108
		d = 143
		goto b
	}
	y = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		return b
	}
	c = 103
	d = 147
	goto b
}
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, k, c, l, d, e, n, o, q, f, r, b, g, s, t i
	var w, x, y, z, A, B, C, D i
	if l1 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 532309, 1093, 119852)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 786690, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	if l0 == 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d != 0 {
		b = d
		goto b
	}
e:
	e = Fn1985(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 532309, 1099, 119852)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 16, 524304, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
b:
	g = b + 12
	s = Fn1885(m, g, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w == b {
		goto h
	}
g:
	Fn1987(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	if A == 1172 {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		*I(p.Add(a, v(u(b))+36)) = B | 4
		C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
		*I(p.Add(a, v(u(b))+56)) = C + 1
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(b))+56)) = D + 1
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
i:
	return b
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	*I(p.Add(a, v(u(b))+56)) = y + 1
	return 0
}
func Fn2347(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, d, e, f, c, n, o, q, r, s, g, t, w, x, h i
	var y, z, A i
	var k, B, C, D j
	_ = n
	b = Fn3731(m, 32, 531158, 319)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	d = 24
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = B
	e = 16
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 8))) = C
	f = 8
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 0, 8))) = D
	c = base.I32_wrap_i64(k)
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(i(1))))
	o = Fn2373(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn3953(m, o)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	g = m.T0[s].(func(*base.Module, i) i)(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = g
	if g == 0 {
		goto d
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn3734(m, b, 531158, 340)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	Fn2571(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn2573(m, 531158, 332, 240980)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 60, 786691, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2364(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, f, c, g, h, k, aE, aF, Z, aa, aG, ab, aH, ac, ad, aI i
	var aJ, d, aK, ae, C, D, E, l, F, r, s, af, aL, ag, aM, aN i
	var aO, aP, aQ, ah, aR, ai, aS, G, H, K, L, n, N, t, w, aj i
	var aT, ak, aU, aV, aW, aX, aY, al, aZ, a0, am, O, an, a1, a2, a3 i
	var ao, a4, a5, ap, a6, aq, a7, ar, as, a8, a9, e, ba, at, P, Q i
	var R, o, S, x, y, au, bb, av, bc, bd, be, bf, bg, aw, bh, ax i
	var bi, T, U, V, W, q, X, z, A, ay, bj, az, bk, bl, bm, bn i
	var bo, aA, bp, bq, aB, Y, aC, br, bs, bt i
	var bu, bv, bw, bx j
	_, _ = a2, bs
	aD = m.G0
	f = aD - 16
	m.G0 = f
	c = l0 + 32
	g = l1
	h = l2
	k = l3
e:
	if u(k) < 1073741824 {
		goto f
	}
	aE = Fn2811(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = aE
	Z = 1073741824
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	aG = *I(p.Add(a, v(u(l0))+100))
	ab = aG + 128
	aH = *I(p.Add(a, v(u(l0))+100))
	ac = aH + 256
	ad = f + 12
	aI = *I(p.Add(a, v(u(l0))+8))
	aJ = m.G0
	d = aJ - 16
	m.G0 = d
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = aK & 7
	if aI != 0 {
		goto g
	}
	C = h
	D = g
	E = Z
	l = ae
h:
	if E == 0 {
		an = l
		goto b
	}
	if l != 0 {
		goto i
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bu
	F = 8
	Fn3608(m, d+F, aa, ab, ac)
	a = m.M
	r = *I(p.Add(a, v(u(d))+12))
	*B(p.Add(a, v(u(c))+4)) = b(r)
	s = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, u(c))) = b(s)
	af = 24
	aL = i(u(r) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(aL)
	ag = 16
	aM = i(u(r) >> (uint(ag) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(aM)
	aN = i(u(r) >> (uint(F) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(aN)
	aO = i(u(s) >> (uint(af) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(aO)
	aP = i(u(s) >> (uint(ag) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(aP)
	aQ = i(u(s) >> (uint(F) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(aQ)
i:
	ah = c + l
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, u(ah))) = b(ai)
	aS = aR ^ ai
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aS)
	G = 1
	C = C + G
	D = D + G
	E = E + -1
	l = (l + G) & 7
	goto h
f:
	if k == 0 {
		goto c
	}
	a4 = Fn2811(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = a4
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	a6 = *I(p.Add(a, v(u(l0))+100))
	aq = a6 + 128
	a7 = *I(p.Add(a, v(u(l0))+100))
	ar = a7 + 256
	as = f + 8
	a8 = *I(p.Add(a, v(u(l0))+8))
	a9 = m.G0
	e = a9 - 16
	m.G0 = e
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = ba & 7
	if a8 != 0 {
		goto j
	}
	P = h
	Q = g
	R = k
	o = at
k:
	if R == 0 {
		aC = o
		goto d
	}
	if o != 0 {
		goto l
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bw
	S = 8
	Fn3608(m, e+S, ap, aq, ar)
	a = m.M
	x = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, v(u(c))+4)) = b(x)
	y = *I(p.Add(a, v(u(e))+8))
	*B(p.Add(a, u(c))) = b(y)
	au = 24
	bb = i(u(x) >> (uint(au) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(bb)
	av = 16
	bc = i(u(x) >> (uint(av) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(bc)
	bd = i(u(x) >> (uint(S) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(bd)
	be = i(u(y) >> (uint(au) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(be)
	bf = i(u(y) >> (uint(av) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(bf)
	bg = i(u(y) >> (uint(S) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(bg)
l:
	aw = c + o
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	*B(p.Add(a, u(aw))) = b(ax)
	bi = bh ^ ax
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bi)
	T = 1
	P = P + T
	Q = Q + T
	R = R + -1
	o = (o + T) & 7
	goto k
a:
	return 0
m:
	a1 = *I(p.Add(a, v(u(f))+12))
	a2 = Fn2812(m, l0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ao = 1073741824
	g = g + ao
	h = h + ao
	k = k + -1073741824
	goto e
b:
	*I(p.Add(a, u(ad))) = an
	m.G0 = d + 16
	goto m
g:
	H = h
	K = g
	L = Z
	n = ae
n:
	if L == 0 {
		an = n
		goto b
	}
	if n != 0 {
		goto o
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = bv
	N = 8
	Fn3608(m, d+N, aa, ab, ac)
	a = m.M
	t = *I(p.Add(a, v(u(d))+12))
	*B(p.Add(a, v(u(c))+4)) = b(t)
	w = *I(p.Add(a, v(u(d))+8))
	*B(p.Add(a, u(c))) = b(w)
	aj = 24
	aT = i(u(t) >> (uint(aj) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(aT)
	ak = 16
	aU = i(u(t) >> (uint(ak) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(aU)
	aV = i(u(t) >> (uint(N) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(aV)
	aW = i(u(w) >> (uint(aj) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(aW)
	aX = i(u(w) >> (uint(ak) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(aX)
	aY = i(u(w) >> (uint(N) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(aY)
o:
	al = c + n
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	am = aZ ^ a0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(am)
	*B(p.Add(a, u(al))) = b(am)
	O = 1
	H = H + O
	K = K + O
	L = L + -1
	n = (n + O) & 7
	goto n
c:
	m.G0 = f + 16
	return 1
p:
	br = *I(p.Add(a, v(u(f))+8))
	bs = Fn2812(m, l0, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
d:
	*I(p.Add(a, u(as))) = aC
	m.G0 = e + 16
	goto p
j:
	U = h
	V = g
	W = k
	q = at
q:
	if W == 0 {
		aC = q
		goto d
	}
	if q != 0 {
		goto r
	}
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bx
	X = 8
	Fn3608(m, e+X, ap, aq, ar)
	a = m.M
	z = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, v(u(c))+4)) = b(z)
	A = *I(p.Add(a, v(u(e))+8))
	*B(p.Add(a, u(c))) = b(A)
	ay = 24
	bj = i(u(z) >> (uint(ay) % 32))
	*B(p.Add(a, v(u(c))+7)) = b(bj)
	az = 16
	bk = i(u(z) >> (uint(az) % 32))
	*B(p.Add(a, v(u(c))+6)) = b(bk)
	bl = i(u(z) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(bl)
	bm = i(u(A) >> (uint(ay) % 32))
	*B(p.Add(a, v(u(c))+3)) = b(bm)
	bn = i(u(A) >> (uint(az) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(bn)
	bo = i(u(A) >> (uint(X) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(bo)
r:
	aA = c + q
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	aB = bp ^ bq
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(aB)
	*B(p.Add(a, u(aA))) = b(aB)
	Y = 1
	U = U + Y
	V = V + Y
	W = W + -1
	q = (q + Y) & 7
	goto q
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, P, b, l, n, d, Q, R, S, c, e, f, o, T, U, q i
	var r, s, t, V, W, X, Y, w, x, Z, y, z, A, B, aa, C i
	var D, E, ab, F, G, H, J, g, ac, K, L, N, h, O, ad, ae i
	var j i
	k = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	l = 86400
	n = base.I32_div_s(l2, l)
	d = n + l1
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(l0)))
	c = n*-86400 + l2 + Q*3600 + R*60 + S
	if c < l {
		if -1 < c {
			e = d
			f = c
		} else {
			e = d + -1
			f = c + 86400
		}
	} else {
		e = d + 1
		f = c + -86400
	}
	o = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	q = *I(p.Add(a, v(u(l0))+16))
	r = 12
	s = base.I32_div_s(q+-13, r)
	t = U + s
	V = base.I32_div_s(t*1461+9788700, i(4))
	W = base.I32_div_s((q+s*-12)*367+-367, r)
	X = base.I32_div_s(t+6800, i(100))
	Y = base.I32_div_s(X*3, i(-4))
	w = e + T + V + W + Y + -32075
	if w < o {
		x = o
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = f
		*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = w
		x = 1
	}
	if x == 0 {
		j = k
	} else {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		y = Z + 68569
		z = 146097
		A = base.I32_div_s(y<<2, z)
		B = -4
		aa = base.I32_div_s(A*z+3, B)
		C = aa + y
		D = 4000
		E = base.I32_div_s(C*D+D, i(1461001))
		ab = base.I32_div_s(E*1461, B)
		F = C + ab + 31
		G = F * 80
		H = base.I32_div_s(G, i(26917))
		J = A*100 + E + H
		if u(J+-14900) < 4294959196 {
			j = k
		} else {
			*I(p.Add(a, v(u(l0))+20)) = J + -6800
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
			ac = base.I32_div_s(g, i(3600))
			*I(p.Add(a, v(u(l0))+8)) = ac
			K = 1
			L = 2447
			N = base.I32_div_s(G, L)
			*I(p.Add(a, v(u(l0))+16)) = N + H*-12 + K
			h = 60
			O = base.I32_div_s(g, h)
			ad = base.I32_rem_s(O, h)
			*I(p.Add(a, v(u(l0))+4)) = ad
			ae = base.I32_div_s(N*L, i(-80))
			*I(p.Add(a, v(u(l0))+12)) = ae + F
			*I(p.Add(a, u(l0))) = g - O*h
			j = K
		}
	}
	m.G0 = b + 16
	return j
}
func Fn4136(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, q, d, r, g, h, s, t, e, w, x i
	var y, z, A, f, B, c i
	_ = x
	j = m.G0
	b = j - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	if 1486 < u(l0) {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0*24)), 9518088, 4)))
	if k == 0 {
		goto c
	}
d:
	c = l0*24 + 9518080
b:
	m.G0 = b + 32
	return c
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 3
	*I(p.Add(a, v(u(b))+8)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b
	l = Fn4137(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 523176, 340, 322872)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 8, 786703, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = d
	goto b
e:
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17638420, 4)))
	if h == g {
		e = g
		goto f
	}
	s = Fn3458(m, h, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
f:
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
	x = Fn4028(m, w)
	a = m.M
	if e == 0 {
		goto g
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	c = y
	goto b
a:
	return 0
g:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 523176, 349, 322872)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 8, 101, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = f
	goto b
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, j, c, k, d, l, n, e, o, q, r, s, f, t i
	var w, x, y, z, A, B i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = *I(p.Add(a, v(u(l0))+4))
	if u(l2) <= u(g-b) {
		goto d
	}
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 526336, 302, 487621)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 36, 106, c, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 526336, 307, 487621)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 36, 786691, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if u(q) <= u(b) {
		goto c
	}
	if d+b != l1 {
		goto c
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 526336, 321, 487621)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 36, 786691, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	return 1
c:
	w = Fn4511(m, l0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		return 0
	}
	if l2 == 0 {
		goto f
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, y+z, l1, l2)
f:
	A = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = A + l2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = B + l3
	goto b
}
func Fn4541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, o, q, r, h, j, s, t, w, x, f, y, z, c i
	var A, B, C, k, d, g, D, l i
	e = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, v(u(b))+4)) = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = Fn4149(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 912 {
		l = e
		goto e
	}
	h = 0
	j = Fn4570(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn4520(m, j, b+4, b+8, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		g = h
		goto c
	}
	x = *I(p.Add(a, v(u(b))+4))
	f = Fn2821(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f < 1 {
		g = h
		goto c
	}
	z = *I(p.Add(a, v(u(b))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if 2 < u(c+-672) {
		goto d
	}
	A = *I(p.Add(a, v(u(b))+8))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if c != B {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if C == f {
		k = 2
		goto f
	}
d:
	k = 0
f:
	if c == 4 {
		goto g
	}
	if c == 64 {
		d = c
		goto b
	}
	if c != 114 {
		goto h
	}
	d = 68
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = 912
	*I(p.Add(a, u(l0))) = c
	g = 1
c:
	Fn4554(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = g
e:
	m.G0 = b + 16
	return l
a:
	return 0
h:
	d = f << 2
	goto b
g:
	d = 39
	goto b
}
func Fn4565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, n, z, e, A, f, B, g, C, o, b, q, D, E, r, h i
	var c, s, F, G, t, j, d, w, H, J, x, l, K, L, N, O i
	var P, Q, R, S i
	if l0 != 0 {
		goto c
	}
	n = 1
d:
	if n != 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	e = 64
g:
	if l0 != 0 {
		goto h
	}
	f = 911
i:
	if l0 != 0 {
		goto j
	}
	g = 64
k:
	if l0 != 0 {
		goto l
	}
	o = 20
m:
	if e == 64 {
		h = 0
		goto n
	}
	b = -64
o:
	q = b + 8
	if q != 0 {
		goto p
	}
	r = 0
q:
	h = r
n:
	if f == 911 {
		j = 0
		goto r
	}
	c = -64
s:
	s = c + 8
	if s != 0 {
		goto t
	}
	t = 0
u:
	j = t
r:
	if g == 64 {
		l = 0
		goto v
	}
	d = -64
w:
	w = d + 8
	if w != 0 {
		goto x
	}
	x = 0
y:
	l = x
v:
	if h == 0 {
		goto z
	}
	K = Fn3814(m, l1, l2, 66308, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
z:
	if j == 0 {
		goto A
	}
	N = Fn3814(m, l1, l2, 357878, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
A:
	if l == 0 {
		goto B
	}
	P = Fn3814(m, l1, l2, 66041, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
B:
	R = Fn3812(m, l1, l2, 294250, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
e:
	return 1
b:
	return 0
c:
	y = Fn9463(m, l0, 17638484, 20)
	a = m.M
	n = base.B2i32(y == 0)
	goto d
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = z
	goto g
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = A
	goto i
j:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = B
	goto k
l:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = C
	goto m
C:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	r = E
	goto q
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[1]))), 0, 4)))
	if e != D {
		b = q
		goto o
	}
	goto C
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4)))
	t = G
	goto u
t:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	if f != F {
		c = s
		goto s
	}
	goto D
E:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
	x = J
	goto y
x:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[1]))), 0, 4)))
	if g != H {
		d = w
		goto w
	}
	goto E
a:
	return 0
}
func Fn4602(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, e, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O, P, Q, R, S, T i
	_, _, _ = f, g, k
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), base.Ui32(b)))
	if c != b {
		goto d
	}
	f = base.AtomicFence(m)
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if e == 0 {
		goto c
	}
	g = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn2430(m, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn3576(m, 9, l0, l0+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn4029(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+20))
	Fn1363(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+24))
	Fn1363(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+28))
	Fn1360(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+32))
	Fn1360(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+36))
	Fn1360(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+40))
	Fn1360(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+44))
	Fn1360(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+48))
	Fn1360(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+72))
	Fn4554(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+76))
	Fn4796(m, N, 1345)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+108))
	Fn4580(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+112))
	Fn4580(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn3734(m, l0, 531642, 186)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	return
d:
	if 1 < c {
		goto b
	}
	goto e
a:
	return
}
func Fn5733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, e, j, k, c, l, n, d, o, q, f, r, g, s, t i
	_, _ = n, q
	b = Fn3731(m, 44, 530774, 339)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(44))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if e == 0 {
		goto c
	}
	j = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(88), 4))), base.Ui32(i(1))))
	if 0 < j {
		goto c
	}
	Fn3734(m, b, 530774, 345)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
d:
	return b
b:
	return 0
a:
	return 0
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if c == 0 {
		goto e
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if l != 0 {
		goto e
	}
	n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4))), base.Ui32(i(1))))
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if d == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if o != 0 {
		goto f
	}
	q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	g = Fn3750(m, f, r, 530774, 363)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = g
	if g != 0 {
		goto d
	}
	Fn5732(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5848(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var H, a, D, h, I i
	var d, k, l, n, o, q, r, s, e, f, t, F, g, w, x, y j
	var z, A, C, G, E j
	H = m.G0
	a = H - 16
	m.G0 = a
	if (l1|a)&7 == 0 {
		d = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
		k = 56
		l = 65280
		n = 40
		o = 16711680
		q = 24
		r = 4278190080
		s = 8
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = d<<(uint(k)%64) | d&l<<(uint(n)%64) | (d&o<<(uint(q)%64) | d&r<<(uint(s)%64)) | (j(v(d)>>(uint(s)%64))&r | j(v(d)>>(uint(q)%64))&o | (j(v(d)>>(uint(n)%64))&l | j(v(d)>>(uint(k)%64))))
		e = *J(p.Add(c, u(l1)))
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = e<<(uint(k)%64) | e&l<<(uint(n)%64) | (e&o<<(uint(q)%64) | e&r<<(uint(s)%64)) | (j(v(e)>>(uint(s)%64))&r | j(v(e)>>(uint(q)%64))&o | (j(v(e)>>(uint(n)%64))&l | j(v(e)>>(uint(k)%64))))
	} else {
		D = a
		h = 15
		for {
			if h == -1 {
				break
			}
			I = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1+h)), 0, 1))))
			*B(p.Add(c, base.MemoryEA(m, v(u(D)), 0, 1))) = b(I)
			D = D + 1
			h = h + -1
			continue
			break
		}
	}
	f = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8)))
	t = 56
	F = j(v(f) >> (uint(t) % 64))
	g = *J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8)))
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	C = 8
	G = g<<(uint(t)%64) | g&w<<(uint(x)%64) | (g&y<<(uint(z)%64) | g&A<<(uint(C)%64)) | (j(v(g)>>(uint(C)%64))&A | j(v(g)>>(uint(z)%64))&y | (j(v(g)>>(uint(x)%64))&w | j(v(g)>>(uint(t)%64))))
	E = 1
	*J(p.Add(c, v(u(a))+8)) = F<<63 | j(v(G)>>(uint(E)%64))
	*J(p.Add(c, u(a))) = (0-G&E)&-2233785415175766016 ^ j(v(f<<(uint(t)%64)|f&w<<(uint(x)%64)|(f&y<<(uint(z)%64)|f&A<<(uint(C)%64))|(j(v(f)>>(uint(C)%64))&A|j(v(f)>>(uint(z)%64))&y|(j(v(f)>>(uint(x)%64))&w|F)))>>(uint(E)%64))
	Fn4079(m, l0, a)
	c = m.M
	m.G0 = a + 16
	return
}
func Fn6846(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, c, e, t, w, f, g, x, y, h, d, z, A, B, k i
	var l, n, o, C, D, q i
	var r j
	_ = A
	b = Fn3731(m, 36, 527889, 195)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		q = 0
		goto d
	}
	base.MemoryCopy(m, b, l0, i(36))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = r
	*J(p.Add(a, v(u(b))+4)) = r
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == c {
		f = c
		goto e
	}
	t = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < t) == 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	f = w
e:
	*I(p.Add(a, v(u(b))+4)) = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		h = c
		goto f
	}
	x = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(32), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < x) == 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+8))
	h = y
f:
	*I(p.Add(a, v(u(b))+8)) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if d != 0 {
		goto g
	}
	k = 0
h:
	*I(p.Add(a, v(u(b))+20)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if l == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if n == 0 {
		goto b
	}
	o = Fn3750(m, l, n, 527889, 228)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = o
	if o != 0 {
		goto b
	}
c:
	Fn6845(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
d:
	return q
b:
	return b
a:
	return 0
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if z != 0 {
		goto i
	}
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4))), base.Ui32(i(1))))
i:
	B = *I(p.Add(a, v(u(l0))+20))
	k = B
	goto h
}
func Fn7144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, o, L, g, N, q, O, P, b, w, x, y, Q, R, h, c i
	var d, z, A, r, j, S, k, B, C, l, D, E, T, F, U, G i
	var n, s, H, e, f, J, V, K i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	g = Fn1416(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if g == 0 {
		K = 0
		goto i
	}
	if l2&4 == 0 {
		b = 1
		goto d
	}
	q = 0
	if t == q {
		b = q
		goto d
	}
	if o == 0 {
		b = q
		goto d
	}
	O = Fn2060(m, t, o, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	b = base.B2i32(O == 0)
d:
	if l2&3 == 0 {
		J = b
		goto j
	}
	if l2&2 == 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(l0))+16))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if w == 0 {
		goto e
	}
	if x == 0 {
		goto e
	}
	y = 1
	if b == 0 {
		H = y
		goto g
	}
	Q = Fn2061(m, o, w, x, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	e = base.B2i32(Q == 0)
	f = y
a:
	J = f & e
j:
	Fn1420(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	K = J
i:
	return K
b:
	return 0
g:
	e = 0
	f = H
	goto a
e:
	h = 0
	if l2&1 == h {
		e = b
		f = h
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+20))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c == 0 {
		e = b
		f = h
		goto a
	}
	if d == 0 {
		e = b
		f = h
		goto a
	}
	z = 1
	if b == 0 {
		H = z
		goto g
	}
	if c == 0 {
		goto k
	}
	if d != 0 {
		goto l
	}
k:
	if c != 0 {
		goto m
	}
	A = base.B2i32(d != 0)
n:
	s = A
h:
	e = base.B2i32(s == 0)
	f = z
	goto a
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if r != 0 {
		goto o
	}
	j = 1
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if r != S {
		n = j
		goto c
	}
	k = *I(p.Add(a, v(u(c))+4))
	B = *I(p.Add(a, v(u(d))+4))
	if B < k {
		n = j
		goto c
	}
	if r != 0 {
		goto q
	}
	C = -1
r:
	if k < B {
		goto f
	}
	l = k<<2 + -4
	D = k + 1
s:
	E = D + -1
	if 1 <= E {
		goto t
	}
	s = 0
	goto h
m:
	A = -1
	goto n
o:
	j = -1
	goto p
c:
	s = n
	goto h
q:
	C = 1
	goto r
f:
	n = C
	goto c
t:
	T = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(T+l)), 0, 4)))
	U = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U+l)), 0, 4)))
	if u(G) < u(F) {
		n = j
		goto c
	}
	if u(G) <= u(F) {
		l = l + -4
		D = E
		goto s
	}
	goto f
	goto f
}
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, q, c, r, s, t, e, w, g, x, y, h, z, A, B i
	var j, k, l, C, n, f, D, E, d i
	o = m.G0
	b = o - 544
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	c = Fn2820(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 4294966786 < u(l2+-513) {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 521300, 269, 26638)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 105, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
b:
	m.G0 = b + 544
	return d
a:
	return 0
d:
	g = 0
	if g < c {
		goto e
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 521300, 292, 26638)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 166, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = g
	goto b
e:
	A = Fn7322(m, b+16, b+12, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	j = 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	l = c + k + j
	C = base.I32_rem_u_s(l, c)
	n = l - C
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = n
	if 673 <= u(n) {
		goto c
	}
	f = 0
	D = Fn7315(m, l0+36, f, b+16, k, f, f, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		d = j
		goto b
	}
c:
	d = 0
	goto b
}
func Fn7971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, t, w, g, h, j, k, l, c, b, d, x, n, o, q, e i
	var r, s, y, z i
	f = 1073741815
	if u(f-l1) < u(l2) {
		goto d
	}
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	w = *I(p.Add(a, u(l0)))
	if 536870898 < u(l1) {
		c = f
		goto e
	}
	g = l2 + l1
	h = l1 << 1
	if u(h) < u(g) {
		goto f
	}
	j = h
g:
	k = 1
	l = j | k + k
	if 1073741824 <= u(l) {
		goto h
	}
	c = l
e:
	if t < 0 {
		goto i
	}
	b = l0
j:
	d = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	n = l4 << 2
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, d, b, n)
b:
	o = l5 + l4
	if l3 == o {
		goto c
	}
	q = (l3 - o) << 2
	if q == 0 {
		goto c
	}
	e = 2
	r = l4 << (uint(e) % 32)
	base.MemoryCopy(m, d+r+l6<<(uint(e)%32), b+r+l5<<(uint(e)%32), q)
c:
	s = l1 + 1
	if s == 2 {
		goto k
	}
	Fn9018(m, b, s<<2)
	a = m.M
k:
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+8)) = c | -2147483648
	return
h:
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
	Fn7970(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = g
	goto g
i:
	b = w
	goto j
a:
	return
}
func Fn8468(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, d, f, z, j, l, n, g, b, A, B, o, e, C, q, r i
	var s, h, c, D, t, E, F, w, x i
	_, _ = B, F
	y = m.G0
	d = y - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17643488, 4)))
	if f == z {
	} else {
		if f == -1 {
			l = 17643464
		} else {
			l = f
		}
		*I(p.Add(a, k[2])) = l
	}
	n = -1
	if j != 0 {
		g = j
	} else {
		g = n
	}
	if g == 17643464 {
		b = n
	} else {
		b = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = b
	if b == 0 {
	} else {
		A = 0
		B = *I(p.Add(a, k[2]))
		if b == A {
		} else {
			if b == -1 {
				o = 17643464
			} else {
				o = b
			}
			*I(p.Add(a, k[2])) = o
		}
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if e != 0 {
		C = 0
		q = *I(p.Add(a, k[2]))
		if e == C {
		} else {
			if e == -1 {
				r = 17643464
			} else {
				r = e
			}
			*I(p.Add(a, k[2])) = r
		}
		s = -1
		if q != 0 {
			h = q
		} else {
			h = s
		}
		if h == 17643464 {
			c = s
		} else {
			c = h
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
		D = *I(p.Add(a, k[3]))
		if D != 0 {
			t = 4
		} else {
			t = 1
		}
		if c == 0 {
		} else {
			E = 0
			F = *I(p.Add(a, k[2]))
			if c == E {
			} else {
				if c == -1 {
					w = 17643464
				} else {
					w = c
				}
				*I(p.Add(a, k[2])) = w
			}
		}
		x = base.B2i32(t == 1)
	} else {
		x = 1
	}
	m.G0 = d + 16
	return x
}
func Fn8798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, q, r, d, e, D, E, s, t, F, G, f, w, b i
	var x, y, z, A, g, k, K, L, B, C, N, O i
	var l j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+2) <= u(o) {
		s = n
		t = c
		goto c
	}
	q = o << 1
	r = c + 994
	if u(r) < u(q) {
		goto d
	}
	d = r
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, n, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	E = *I(p.Add(a, v(u(l1))+4))
	s = e
	t = E
c:
	F = 28774
	*H(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 2))) = h(F)
	G = *I(p.Add(a, v(u(l1))+4))
	f = G + 2
	*I(p.Add(a, v(u(l1))+4)) = f
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(l) < 4294967296 {
		goto f
	}
	w = *I(p.Add(a, u(l1)))
	b = base.I32_wrap_i64(j(v(l) >> 32))
	x = f + b
	y = *I(p.Add(a, v(u(l1))+8))
	if u(x) <= u(y) {
		B = w
		C = f
		goto g
	}
	z = y << 1
	A = x + 992
	if u(A) < u(z) {
		goto h
	}
	g = A
i:
	*I(p.Add(a, v(u(l1))+8)) = g
	k = Fn9061(m, w, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto b
	}
	L = *I(p.Add(a, v(u(l1))+4))
	B = k
	C = L
g:
	if b == 0 {
		goto j
	}
	base.MemoryCopy(m, B+C, base.I32_wrap_i64(l), b)
j:
	N = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = N + b
f:
	return
b:
	Fn9185(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = q
	goto e
a:
	return
h:
	g = z
	goto i
}
func Fn8850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, j, k, c, l, n, o, q, d, e, J, r, s, t, w, K i
	var L, N, x, f, y, z, A, C, g, h, O, D, E, F, G, P i
	var Q i
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	j = 1
	*I(p.Add(a, v(u(l1))+20)) = H + j
	k = *I(p.Add(a, u(l1)))
	c = *I(p.Add(a, v(u(l1))+4))
	l = c + j
	n = *I(p.Add(a, v(u(l1))+8))
	if u(l) <= u(n) {
		s = k
		t = c
		w = l
		goto c
	}
	o = n << 1
	q = c + 993
	if u(q) < u(o) {
		goto d
	}
	d = q
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, k, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l1))+4))
	s = e
	t = r
	w = r + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = w
	K = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 1))) = b(K)
	Fn8741(m, l0+8, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = N + -1
	x = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	y = f + 1
	z = *I(p.Add(a, v(u(l1))+8))
	if u(y) <= u(z) {
		E = x
		F = f
		G = y
		goto f
	}
	A = z << 1
	C = f + 993
	if u(C) < u(A) {
		goto g
	}
	g = C
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, x, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+4))
	E = h
	F = D
	G = D + 1
f:
	*I(p.Add(a, v(u(l1))+4)) = G
	P = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(P)
	return
b:
	Fn9185(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = o
	goto e
a:
	return
g:
	g = A
	goto h
}
func Fn8881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, d, e, G, H, q, r, s, K, t, L, N i
	var O, w, f, x, y, z, A, g, h, P, C, D, E, F, Q, R i
	var S j
	_ = K
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+12) <= u(l) {
		q = k
		r = c
		goto c
	}
	n = l << 1
	o = c + 1004
	if u(o) < u(n) {
		goto d
	}
	d = o
e:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, k, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l1))+4))
	q = e
	r = H
c:
	s = q + r
	K = 0
	S = *J(p.Add(a, base.MemoryEA(m, 0, 1027659, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = S
	t = 8
	L = *I(p.Add(a, base.MemoryEA(m, 0, 1027667, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s+t)), 0, 4))) = L
	N = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = N + 12
	Fn8741(m, l0+t, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	x = f + 1
	y = *I(p.Add(a, v(u(l1))+8))
	if u(x) <= u(y) {
		D = x
		E = w
		F = f
		goto f
	}
	z = y << 1
	A = f + 993
	if u(A) < u(z) {
		goto g
	}
	g = A
h:
	*I(p.Add(a, v(u(l1))+8)) = g
	h = Fn9061(m, w, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = h
	if h == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l1))+4))
	D = C + 1
	E = h
	F = C
f:
	*I(p.Add(a, v(u(l1))+4)) = D
	Q = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(E+F)), 0, 1))) = b(Q)
	return
b:
	Fn9185(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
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
g:
	g = z
	goto h
}
func Fn8933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, w, x, y, z, j, A, d, k, C, D, E, F, l, e i
	var n, o, q, f, g, G, J, r, s, K, L, t, N, O, P, Q i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	switch i(u(h)>>8) & 3 {
	case 0:
		goto b
	default:
		d = c
		k = i(u(h) >> 10)
	case 2:
		goto d
	}
e:
	switch k & 3 {
	case 0:
		goto b
	default:
	case 2:
		goto f
	}
c:
	t = *I(p.Add(a, v(u(l0))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, t, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
g:
	Fn9185(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(e+1) <= u(n) {
		r = l
		s = e
		goto h
	}
	o = n << 1
	q = e + 993
	if u(q) < u(o) {
		goto i
	}
	f = q
j:
	*I(p.Add(a, v(u(l1))+8)) = f
	g = Fn9061(m, l, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = g
	if g == 0 {
		goto g
	}
	J = *I(p.Add(a, v(u(l1))+4))
	r = g
	s = J
h:
	K = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(r+s)), 0, 1))) = b(K)
	L = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = L + 1
	goto c
d:
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+12))
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(j)), 5, 2))))
	d = j
	k = i(u(A) >> 10)
	goto e
a:
	return
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	goto b
i:
	f = o
	goto j
}
func Fn8947(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, k, c, l, g, n, e, o, q, h, d, r, s, t, w, x i
	var y, z, j i
	_ = s
	f = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	l = base.AtomicLoad32_8u(m, l0, f)
	if l != 0 {
		j = f
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 387466
	g = 17641964
	n = i(*B(p.Add(a, base.MemoryEA(m, 17641964, 0, 1))))
	if n&15 != 0 {
		goto c
	}
	e = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if o == e {
		h = e
		goto d
	}
c:
	q = Fn9547(m, g, 0)
	a = m.M
	h = q
d:
	if h != 0 {
		goto e
	}
f:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if d&2 == 0 {
		goto g
	}
	r = d | 4
	*B(p.Add(a, v(u(l0))+1)) = b(r)
	s = Fn9520(m, 17641988, 17641964, 0)
	a = m.M
	goto f
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return j
g:
	if d == 1 {
		goto i
	}
	w = 2
	*B(p.Add(a, v(u(l0))+1)) = b(w)
i:
	x = Fn9550(m, 17641964)
	a = m.M
	if x == 0 {
		goto j
	}
	*I(p.Add(a, u(c))) = 387466
	Fn8984(m, 34987, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto k
	}
	goto h
e:
	*I(p.Add(a, v(u(c))+16)) = 387466
	Fn8984(m, 35014, c+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
j:
	j = base.B2i32(d != 1)
	goto a
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9827(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, e, q, r, s, t, w, f, x, y, z, A, C, D i
	var E, g, F, h, G, H, J, K, d i
	var k, l j
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	k = m.T0[s].(func(*base.Module, i, i, i, i, i) j)(m, e, l0, l0+40, r, c+15)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if w != 1 {
		goto c
	}
	f = -1
	x = i(*B(p.Add(a, v(u(l0))+48)))
	if x != 1 {
		d = f
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 106, 1))) = b(z)
	d = f
a:
	m.G0 = c + 16
	return d
b:
	return 0
c:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = m.T0[D].(func(*base.Module, i, i, i, i, i) j)(m, e, l0+4, l0+44, C, c+14)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = i(*B(p.Add(a, v(u(l0))+48)))
	F = i(*B(p.Add(a, v(u(c))+14)))
	if F != 1 {
		goto d
	}
	h = -1
	if g&1 == 0 {
		d = h
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+16))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))) = b(H)
	d = h
	goto a
d:
	if g&1 == 0 {
		goto e
	}
	J = *I(p.Add(a, v(u(l0))+16))
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 106, 1))) = b(K)
e:
	d = base.B2i32(l < k) - base.B2i32(k < l)
	goto a
}
func Fn9928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, t, f, w, x, y, z, c, h, A, C, D, E, j, l i
	var F, G, H, d, n, o, q, J, r, K, g i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = s + 4
	*I(p.Add(a, v(u(l0))+116)) = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	f = t + -1
	*I(p.Add(a, v(u(l0))+128)) = f
	if f != 0 {
		goto c
	}
	c = e
	h = 1
d:
	*I(p.Add(a, v(u(l0))+128)) = h
	*I(p.Add(a, v(u(l0))+116)) = c + -4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 105, 1))))
	if C != 0 {
		j = 1
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 105, 1))))
	j = E
e:
	l = 1
	F = j & l
	*B(p.Add(a, v(u(l0))+105)) = b(F)
	G = Fn13018(m, l0, 357875, c, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		g = l
		goto b
	}
	d = i(*B(p.Add(a, v(u(l0))+98)))
	n = d + -14
	o = n & 255
	if 5 < u(o) {
		goto f
	}
	if i(base.Ui32(i(57))>>(uint(o)%32))&1 != 0 {
		goto g
	}
f:
	if u(d) < 17 {
		goto h
	}
	q = d + -226
i:
	r = q
j:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r<<2+i(k[4]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = K
	g = 0
b:
	return g
c:
	w = Fn12008(m, l1, f, e, 15)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = 1
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+128))
	z = *I(p.Add(a, v(u(l0))+116))
	c = z
	h = y + 1
	goto d
a:
	return 0
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9762852, 4)))
	r = J
	goto j
h:
	q = d
	goto i
}
func Fn10959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, c, l, n, o, q, r, s, d, e, f, t, w, x, g i
	var y, z, h, A, C, D, E, F, G i
	var K, L, N, O j
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if l&n != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if t != 1 {
		goto e
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	g = w
f:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 308, 4)))
	h = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	K = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = K
	L = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))))
	*J(p.Add(a, u(b))) = L
	C = *I(p.Add(a, v(u(l0))+4))
	D = *I(p.Add(a, v(u(l0))+156))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	m.T0[F].(func(*base.Module, i, i, i, i, i))(m, h, C+D, g, b+8, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	N = *J(p.Add(a, v(u(b))+8))
	*U(p.Add(a, u(l1))) = u(N)
	O = *J(p.Add(a, u(b)))
	*U(p.Add(a, u(l2))) = u(O)
g:
	m.G0 = b + 16
	return
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 1
	*I(p.Add(a, u(l1))) = d<<(uint(e)%32) | e ^ d
	goto g
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if o != 1 {
		goto h
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if q == 0 {
		goto b
	}
	goto a
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1690, 1))))
	if s != 1 {
		goto b
	}
	goto a
e:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	g = x
	goto f
c:
	return
}
func Fn12015(m *base.Module, l0 int32) {
	a := m.M
	var o, q, r, s, t, w, x, d, e, c, f, g, y, z, A, C i
	var h, D, E, F, G, H, k, K, L, N, O, l, P, Q, R, n i
	var S i
	var T, U, V, W, X j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 692, 4)))
	T = m.T0[q].(func(*base.Module, i) j)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	*J(p.Add(a, v(u(l0))+144)) = T
	s = i(*B(p.Add(a, v(u(l0))+111)))
	t = s & 16
	*B(p.Add(a, v(u(l0))+111)) = b(t)
	w = *I(p.Add(a, v(u(l0))+128))
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+116))
	d = 0
	e = x
	c = d
	f = d
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 224, 4)))
	m.T0[z].(func(*base.Module, i))(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(C+c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 188, 4)))
	U = m.T0[E].(func(*base.Module, i) j)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	V = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = U | V
	G = i(*B(p.Add(a, v(u(l0))+132)))
	if G != 1 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+c)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 192, 4)))
	W = m.T0[L].(func(*base.Module, i) j)(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	X = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = W | X
d:
	O = i(*B(p.Add(a, v(u(l0))+111)))
	l = *I(p.Add(a, v(u(l0))+116))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 111, 1))))
	R = O | Q
	*B(p.Add(a, v(u(l0))+111)) = b(R)
	n = f + 1
	S = *I(p.Add(a, v(u(l0))+128))
	if u(n) < u(S) {
		e = l
		c = c + 4
		f = n
		goto c
	}
b:
	return
a:
	return
}
func Fn12957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, q, c, r, f, s, e, g, j, k, l, n, h, t, w i
	var x, y, z i
	_ = q
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	q = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	c = d
d:
	if u(c) < u(l1) {
		goto e
	}
	r = *I(p.Add(a, v(u(l0))+8))
	if d < 0 {
		goto f
	}
	f = 10
g:
	if u(f-c) < u(l3) {
		goto h
	}
	if l3 == 0 {
		goto a
	}
	s = *I(p.Add(a, u(l0)))
	if d < 0 {
		goto i
	}
	e = l0
j:
	if c == l1 {
		n = l2
		goto k
	}
	g = e + l1
	j = c - l1
	if j == 0 {
		goto l
	}
	base.MemoryCopy(m, g+l3, g, j)
l:
	if u(l2) < u(e+c) {
		goto m
	}
	k = 0
n:
	if u(g) <= u(l2) {
		goto o
	}
	l = 0
p:
	n = l2 + l
k:
	if l3 == 0 {
		goto q
	}
	base.MemoryCopy(m, e+l1, n, l3)
q:
	h = c + l3
	t = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < t {
		goto r
	}
	*I(p.Add(a, v(u(l0))+4)) = h
s:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+h)), 0, 1))) = b(x)
	return l0
e:
	Fn12959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = o
	goto d
a:
	return l0
h:
	Fn12958(m, l0, f, c+l3-f, c, l1, 0, l3, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
f:
	f = r&2147483647 + -1
	goto g
i:
	e = s
	goto j
m:
	k = l3
	goto n
o:
	l = k
	goto p
r:
	w = h & 127
	*B(p.Add(a, v(u(l0))+11)) = b(w)
	goto s
b:
	return 0
}
func Fn13012(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, b, h, k, l, n, o, d, q, r, e, s, f, t, w, x i
	var y, z, A i
	var C, c j
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 232, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, b+4, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		c = 0
		goto b
	}
	o = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1436, 1))))
	if q&1 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 0
	C = Fn65689(m, b+4, b+44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn27277(m, d, b+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = C
b:
	m.G0 = b + 48
	return c
a:
	return 0
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = 100
	s = *I(p.Add(a, v(u(b))+4))
	f = 10000
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	x = *I(p.Add(a, v(u(b))+16))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	c = base.I64_extend_i32_u(r*e+s*f+t)*1000000 + base.I64_extend_i32_u(w*e+x*f+y)
	goto b
}
func Fn13165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, bc, bd, aj, be, R, bf, ak, bg, al, bh, am, c, bi, s, an i
	var ao, ap, f, aq, A, T, ar, C, U, bj, V, g, bk, bl, W, X i
	var t, as, Y, l, d, D, E, n, w, at, o, au, bm, av, aw, bn i
	var ax, ay, az, bo, bp, aA, aB, F, aC, aD, aE, q, aF, bq, aG, br i
	var aH, Z, G, aI, x, aa, ab, K, aJ, aK, aL, aM, bs, ac, ad, ae i
	var L, aN, af, ag, ah, N, aO, aP, aQ, aR, aS, ai, aT, e, bt, bu i
	var aU, aV, aW, bv, bw, aX, aY, O, aZ, a0, a1, y, bx, a2, by, bz i
	var P, a3, a4, a5, bA, bB, bC, bD, a6, bE, bF, Q, a7, a8, bG, a9 i
	var ba i
	var r, bb, bH j
	_ = bA
	z = 0
	bc = m.G0
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = r
	bd = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+bd)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	aj = 15060140
	*I(p.Add(a, v(u(l0))+44)) = aj
	*B(p.Add(a, v(u(l0))+40)) = b(z)
	*I(p.Add(a, v(u(l0))+36)) = z
	*I(p.Add(a, v(u(l0))+32)) = aj
	*I(p.Add(a, v(u(l0))+28)) = z
	*J(p.Add(a, v(u(l0))+20)) = r
	*I(p.Add(a, u(l0))) = 9948048
	be = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(be)
	*H(p.Add(a, v(u(l0))+96)) = h(z)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = r
	R = 1
	*B(p.Add(a, v(u(l0))+76)) = b(R)
	*J(p.Add(a, v(u(l0))+68)) = r
	*B(p.Add(a, v(u(l0))+64)) = b(R)
	*J(p.Add(a, v(u(l0))+56)) = r
	bf = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if bf&4096 != 0 {
		goto h
	}
	ak = 3
i:
	*I(p.Add(a, v(u(l0))+52)) = ak
	bb = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = bb
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = bb
	bg = m.G1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(bg+384)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = bh
	*I(p.Add(a, v(u(al))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = am
	*I(p.Add(a, v(u(l0))+128)) = 9
	*I(p.Add(a, u(l0))) = 9921888
	*B(p.Add(a, v(u(l0))+132)) = b(am)
	*J(p.Add(a, v(u(l0))+120)) = 1
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	c = l0 + 120
	bi = m.G0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	ao = l2 - l3
	ap = 9
	f = base.I32_div_s(ao, ap)
	aq = -9
	A = f*aq + ao
	T = 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A<<(uint(T)%32)+i(k[5]))), 0, 4)))
	C = base.I32_div_s(l3, ap)
	U = C*aq + l3
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(U<<(uint(T)%32)+i(k[5]))), 0, 4)))
	V = ar + (f+C)<<(uint(T)%32) + bj
	g = bi - (V+15)&-16
	if V == 0 {
		goto j
	}
	base.MemoryCopy(m, g, l1, V)
j:
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	bl = bk ^ 128
	*B(p.Add(a, u(g))) = b(bl)
	W = 0
	X = f + base.B2i32(W < A)
	t = *I(p.Add(a, v(u(c))+8))
	if C+base.B2i32(W < U)+X <= t {
		l = A
		d = g
		D = f
		E = C
		n = U
		w = W
		goto d
	}
	if t < X {
		goto k
	}
	l = A
	d = g
	D = f
	E = t - X
	n = 0
	w = 1
d:
	at = -1
	o = an>>7 ^ at
	au = 9
	*I(p.Add(a, v(u(c))+4)) = E*au + n
	*I(p.Add(a, u(c))) = D*au + l
	bm = i(u((an^at)&128) >> 7)
	*B(p.Add(a, v(u(c))+12)) = b(bm)
	if l == 0 {
		aH = d
		goto e
	}
	av = l << 2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+i(k[5]))), 0, 4)))
	switch aw + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		q = 0
	}
a:
	aF = q ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = aF
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(av+i(k[6]))), 0, 4)))
	if u(bq) <= u(aF) {
		goto f
	}
	aG = d + aw
	if q == o {
		goto p
	}
	Z = s + 4
	G = aG
q:
	aI = D << 2
	if aI == 0 {
		ae = Z
		L = G
		goto r
	}
	x = Z
	aa = G
s:
	ab = 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aJ = 24
	aK = 65280
	aL = K<<(uint(aJ)%32) | K&aK<<(uint(ab)%32) | (i(u(K)>>(uint(ab)%32))&aK | i(u(K)>>(uint(aJ)%32)))
	aM = aL ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = aM
	if 999999999 < u(aM) {
		P = ab
		goto b
	}
	if u(s) < u(x) {
		goto t
	}
	if aL == o {
		goto u
	}
t:
	ac = x + 4
v:
	ad = aa + 4
	if u(ad) < u(G+aI) {
		x = ac
		aa = ad
		goto s
	}
	ae = ac
	L = ad
r:
	aN = E << 2
	if aN == 0 {
		aT = ae
		e = L
		goto w
	}
	af = ae
	ag = L
x:
	ah = 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	aO = 24
	aP = 65280
	aQ = N<<(uint(aO)%32) | N&aP<<(uint(ah)%32) | (i(u(N)>>(uint(ah)%32))&aP | i(u(N)>>(uint(aO)%32))) ^ o
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = aQ
	if 999999999 < u(aQ) {
		P = ah
		goto b
	}
	aR = 4
	aS = af + aR
	ai = ag + aR
	if u(ai) < u(L+aN) {
		af = aS
		ag = ai
		goto x
	}
	aT = aS
	e = ai
w:
	if n == 0 {
		goto y
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2+i(k[5]))), 0, 4)))
	switch bt + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		y = 0
	}
c:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u((9-n)<<2+i(k[7]))), 0, 4)))
	a2 = (y ^ o) * bx
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = a2
	if 999999999 < u(a2) {
		goto f
	}
y:
	by = *I(p.Add(a, u(c)))
	if by == 0 {
		goto D
	}
	a5 = w
E:
	bA = Fn28811(m, c, 30, a5)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto F
	}
	bF = 246
	*B(p.Add(a, v(u(l0))+98)) = b(bF)
	Q = 1
	*B(p.Add(a, v(u(l0))+103)) = b(Q)
	a7 = i(*B(p.Add(a, v(u(l0))+124)))
	*B(p.Add(a, v(u(l0))+104)) = b(a7)
	a8 = 0
	bG = i(*B(p.Add(a, v(u(l0))+107)))
	a9 = l2 + base.B2i32(a7 != a8) + base.B2i32(l2 != a8)&(bG^Q)
	if u(Q) < u(a9) {
		goto G
	}
	ba = Q
H:
	*I(p.Add(a, v(u(l0))+80)) = ba
	return l0
h:
	ak = R
	goto i
F:
	bC = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = bc
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if bD != 1 {
		goto I
	}
	a6 = 0
	*I(p.Add(a, v(u(l0))+36)) = a6
	*B(p.Add(a, v(u(l0))+40)) = b(a6)
	bE = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bE)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
I:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	return 0
k:
	as = 2
	Y = 0
	l = Y
	d = g + ar + (f-t)<<(uint(as)%32)
	D = t
	E = Y
	n = Y
	w = as
	goto d
g:
	a5 = a4
	goto E
b:
	a3 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = a3
	*B(p.Add(a, v(u(c))+12)) = b(a3)
	*J(p.Add(a, u(c))) = 1
	a4 = P
	goto g
f:
	P = 8
	goto b
e:
	Z = s
	G = aH
	goto q
o:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aC = 24
	aD = 65280
	aE = 8
	q = F<<(uint(aC)%32) | F&aD<<(uint(aE)%32) | (i(u(F)>>(uint(aE)%32))&aD | i(u(F)>>(uint(aC)%32)))
	goto a
n:
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bp = i(*B(p.Add(a, v(u(d))+1)))
	aA = az&255<<16 | bo | bp<<8
	if az < 0 {
		goto J
	}
	aB = aA
K:
	q = aB
	goto a
m:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	ay = 8
	q = base.I32_extend16_s(ax<<(uint(ay)%32) | i(u(ax)>>(uint(ay)%32)))
	goto a
l:
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = bn
	goto a
J:
	aB = aA | -16777216
	goto K
p:
	br = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = br - l
	aH = aG
	goto e
u:
	bs = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = bs + -9
	ac = x
	goto v
C:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aZ = 24
	a0 = 65280
	a1 = 8
	y = O<<(uint(aZ)%32) | O&a0<<(uint(a1)%32) | (i(u(O)>>(uint(a1)%32))&a0 | i(u(O)>>(uint(aZ)%32)))
	goto c
B:
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bw = i(*B(p.Add(a, v(u(e))+1)))
	aX = aW&255<<16 | bv | bw<<8
	if aW < 0 {
		goto L
	}
	aY = aX
M:
	y = aY
	goto c
A:
	aU = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	aV = 8
	y = base.I32_extend16_s(aU<<(uint(aV)%32) | i(u(aU)>>(uint(aV)%32)))
	goto c
z:
	bu = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = bu
	goto c
L:
	aY = aX | -16777216
	goto M
D:
	bz = *I(p.Add(a, v(u(c))+4))
	if bz != 0 {
		a4 = w
		goto g
	}
	P = w
	goto b
G:
	ba = a9
	goto H
}
func Fn13428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, s, t, w, x, y, z, A, C, h, E, j, f, k, F i
	var l, G, n, o, H, q, J, K, c, L, N, e i
	var O d
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))))
	if r != 0 {
		goto e
	}
	g = 0
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 672, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		e = g
		goto b
	}
	y = i(*B(p.Add(a, v(u(l0))+106)))
	if y&1 == 0 {
		goto d
	}
	e = g
b:
	return e
d:
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	A = Fn52026(m, O, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = Fn28811(m, l1, 30, A)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h&2 == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = 99
	f = 4
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(j+f)), 0, 4))) = 999999999
	k = f + 4
	if k != 32 {
		f = k
		goto g
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
f:
	if h == 4 {
		goto c
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if F != 1 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	G = *I(p.Add(a, u(l1)))
	n = 8
	o = 9
	H = base.I32_div_s(G+n, o)
	q = 2
	J = *I(p.Add(a, v(u(l1))+4))
	K = base.I32_div_s(J+n, o)
	c = l
h:
	if u(l+H<<(uint(q)%32)+K<<(uint(q)%32)) <= u(c) {
		goto i
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if L == 0 {
		c = c + 4
		goto h
	}
c:
	e = l1
	goto b
e:
	z = i(*B(p.Add(a, v(u(l0))+106)))
	if z != 0 {
		e = 0
		goto b
	}
	goto d
a:
	return 0
i:
	N = 0
	*B(p.Add(a, v(u(l1))+12)) = b(N)
	goto c
}
func Fn13471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, c, h, k, l, n, o, q, r, s, t, w, x, y, e i
	var z, A, f, C i
	var D j
	_ = r
	d = 0
	g = m.G0
	c = g - 288
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = 256
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = h
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, l0, l, c+12, 1024)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, c+12, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+4)) = t
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 1690, 0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		goto b
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
b:
	m.G0 = c + 288
	return
a:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if y != 1 {
		goto c
	}
	e = 0
	*I(p.Add(a, v(u(c))+24)) = e
	*B(p.Add(a, v(u(c))+28)) = b(e)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return
}
func Fn13833(m *base.Module, l0 int32) {
	a := m.M
	var f, w, c, g, h, x, y, z, A, j, k, l, n, o, B, b i
	var q, C, r, D, E, F, G, H, d, J, K, L, N, e, O, P i
	var Q, R, s, t i
	_, _ = z, Q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if f == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+112))
	c = w
	g = f << 2
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = g + -4
	if j != 0 {
		c = c + 4
		g = j
		goto c
	}
b:
	k = 0
	l = 1
d:
	n = l0 + 292 + k<<3
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == 0 {
		goto e
	}
	B = *I(p.Add(a, u(n)))
	b = B + 4
	q = o * 120
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(b)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if F == 17 {
		e = d
		goto g
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 676, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, d, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
g:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 672, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = q + -120
	if s != 0 {
		b = b + 120
		q = s
		goto f
	}
e:
	t = 1
	if l&t != 0 {
		k = t
		l = 0
		goto d
	}
	return
a:
	return
}
func Fn13861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, g, h, j, k, l, b, n, o, q, r, s, t, c, w, x i
	var y, z, A, d, C, D, E, F, e, G, H, J, K, L, N i
	_, _, _, _, _, _, _, _ = g, k, r, x, z, G, J, L
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	switch f {
	case 0:
		goto b
	case 1, 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
	}
f:
	return
d:
	L = Fn28764(m, l2, 902266, 19)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
e:
	J = Fn28764(m, l2, 896797, 19)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
c:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 1))))
	if j != 1 {
		goto g
	}
	k = Fn28764(m, l2, 1533440, 9)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l3))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 220, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, l2, 32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(t<<2)), 14770912, 4)))
	w = Fn9478(m, c)
	a = m.M
	x = Fn28764(m, l2, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9813(m, l2, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	F = *I(p.Add(a, v(u(l3))+24))
	if F == 1 {
		goto i
	}
	e = 896806
j:
	G = Fn28764(m, l2, e, 10)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
b:
	g = Fn28764(m, l2, 764408, 11)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
a:
	return
g:
	d = *I(p.Add(a, v(u(l3))+20))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 220, 4)))
	m.T0[D].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	e = 902275
	goto j
}
func Fn15093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, l, c, n, o, q, r, s, t, w, x, d, g, y, z, A i
	var e, C, D, E, F, h, G, H, k, K i
	var L j
	_, _ = r, C
	f = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn26874(m, c+12, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9813(m, c+12, 64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn26874(m, c+12, t, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(c))+12))
	if d != 0 {
		goto c
	}
	e = 0
b:
	C = Fn9646(m, l0, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	H = i(*B(p.Add(a, v(u(c))+28)))
	if H != 1 {
		goto d
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
d:
	m.G0 = c + 32
	return
a:
	E = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if F != 1 {
		goto e
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	G = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, G)
	a = m.M
e:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	return
c:
	g = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+24))
	if u(y) <= u(g) {
		e = d
		goto b
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(z)
	A = *I(p.Add(a, v(u(c))+12))
	e = A
	goto b
}
func Fn15141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, b, n, o, q, g, c, r, s, t, w, x, y, z, A i
	var h, C, D, E, F, G, f, H, d i
	var J j
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708380, 1))))
	if n != 1 {
		d = e
		goto a
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if o != 0 {
		d = e
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+v(k[8]))))
	if q != 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+v(k[9])))
	c = Fn9646(m, b+4, 9359917)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if s&128 != 0 {
		h = 0
		goto c
	}
	Fn15659(m, b+2, g, 859347, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	h = A ^ 1
c:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		goto e
	}
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
e:
	F = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708381, 1))))
	f = h | G
	if l1 == F {
		d = f
		goto a
	}
	if f&1 == 0 {
		d = f
		goto a
	}
	Fn15142(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 16
	return d & 1
b:
	return 0
d:
	w = i(m.ExcTag)
	J = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto b
}
func Fn15154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn15155(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn15156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, b, n, A, C, D, e, f, c, o, g, E, q, F, r, s i
	var G, H, J, K, h, d, t, j, L, w, N, x, y, O, P, Q i
	var l i
	z = m.G0
	b = z - 64
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	if l1 != 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1025, 1))))
	if A != 1 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 52, 4)))
	e = 3162
	f = 0
	c = -40
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[11]))), 0, 4)))
	if e < g {
		goto c
	}
	if o+g <= e {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	q = 2
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+(e-g)<<(uint(q)%32)+f<<(uint(q)%32))), 0, 4)))
	s = F
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l2
	Fn25222(m, l0, 1, 3162, s, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
d:
	m.G0 = b + 64
	return l
b:
	if l4 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l4
	*I(p.Add(a, v(u(b))+36)) = l3
	*I(p.Add(a, v(u(b))+32)) = l2
	Fn52178(m, l5, 0, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	l = 1
	goto d
g:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 1))))
	if H != 1 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 52, 4)))
	h = 0
	d = -40
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[11]))), 0, 4)))
	if l5 < j {
		goto f
	}
	if t+j <= l5 {
		goto f
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	w = 2
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+(l5-j)<<(uint(w)%32)+h<<(uint(w)%32))), 0, 4)))
	y = N
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l4
	*I(p.Add(a, v(u(b))+4)) = l3
	*I(p.Add(a, u(b))) = l2
	Fn25222(m, l0, 1, l5, y, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	goto d
m:
	s = 433701
	goto i
c:
	r = c + 4
	if r != 0 {
		f = o + f
		c = r
		goto h
	}
	goto m
a:
	return 0
n:
	y = 433701
	goto l
f:
	x = d + 4
	if x != 0 {
		h = t + h
		d = x
		goto k
	}
	goto n
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l3
	*I(p.Add(a, v(u(b))+16)) = l2
	Fn52178(m, l5, 0, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn15761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, G, h, H, r, c, j, s, t, d, a, k, e, J, K, w i
	var l, x, y, z, f, n, A, C, o, q, D, E, F i
	g = 0
	G = m.G0
	h = G - 16
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = l1
	if l0 == g {
		F = g
		goto f
	}
	H = *I(p.Add(b, v(u(h))+12))
	r = l0
	c = g
	j = H
g:
	s = j + 4
	*I(p.Add(b, v(u(h))+12)) = s
	t = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d == t {
		x = t
		goto b
	}
	a = d
	k = 0
h:
	e = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 1))))
	switch e + -92 {
	case 0:
		goto i
	case 1, 2:
		l = a
		goto a
	case 3:
		goto j
	default:
	}
	if e == 0 {
		x = k
		goto b
	}
	if e != 37 {
		l = a
		goto a
	}
j:
	if a != d {
		goto k
	}
	if e != 37 {
		goto c
	}
	J = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 1, 1))))
	if J != 0 {
		goto c
	}
	f = 1
	n = c << 8
d:
	A = 127
	if u(f) < u(A) {
		goto l
	}
	C = A
m:
	o = C
	q = n
e:
	D = o + q
	E = r + -1
	if E != 0 {
		r = E
		c = D
		j = s
		goto g
	}
	F = D
f:
	return F
k:
	y = c << 8
	z = a - d + 2
	if z == 0 {
		o = k
		q = y
		goto e
	}
	f = z
	n = y
	goto d
c:
	f = 2
	n = c << 8
	goto d
b:
	o = x
	q = c << 8
	goto e
a:
	a = l + 1
	k = 128
	goto h
i:
	K = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 1, 1))))
	if K != 0 {
		goto n
	}
	w = a
o:
	l = w
	goto a
n:
	w = a + 1
	goto o
l:
	C = f
	goto m
}
func Fn16003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn16004(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn16213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, F, r, G, J, d, b, f, s, t, K, L, N, c, e, O i
	var P, Q, R, w, g, h, j, k, x, y, z, A, C, l, D, S i
	var T, U, V, W, n, o, E i
	if l3 == 0 {
		goto e
	}
	q = l1 + l3
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	r = F + l2*112
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 52, 4)))
	d = l1
	b = J
f:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 2))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	if s == 0 {
		c = d
		e = f
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	K = *I(p.Add(a, v(u(l0))+56))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))))
	if t != base.B2i32(N&s != 0) {
		goto a
	}
	if t != 0 {
		n = d
		o = f
		goto c
	}
	c = d + 1
	e = f + -1
g:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+22)), 0, 1))))
	if O != 1 {
		goto b
	}
	if G&524288 != 0 {
		goto b
	}
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 2))))
	if P&1064 != 0 {
		goto b
	}
	Q = *I(p.Add(a, v(u(l0))+56))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	w = q - c
	if u(e) < u(w) {
		goto h
	}
	g = w
i:
	h = 0
	if g == h {
		l = h
		goto d
	}
	j = c
	k = Q + R
	x = g
j:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if y != z {
		goto k
	}
	A = 1
	C = x + -1
	if C != 0 {
		j = j + A
		k = k + A
		x = C
		goto j
	}
	l = h
d:
	if l != 0 {
		goto a
	}
	n = c
	o = e
c:
	E = n + o
	if u(E) < u(q) {
		d = E
		b = b + 24
		goto f
	}
e:
	return 0
a:
	return 1
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 2))))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 204, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, D, c, S)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto l
	}
	if V != 0 {
		goto a
	}
	n = c
	o = e
	goto c
h:
	g = e
	goto i
k:
	l = y - z
	goto d
l:
	return 0
}
func Fn16439(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, k, t, l, n, b, w, x, y, z, A, B, C, D i
	var E, d, F, G, e, o, f, H, q, g, h, K i
	var L, N j
	_ = y
	r = m.G0
	c = r - 32
	m.G0 = c
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	l = t - k
	if u(s-k) <= u(l) {
		goto a
	}
	n = l >> 2
	b = Fn14592(m, c+12, n, n, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	D = *I(p.Add(a, u(b)))
	E = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, u(l0)))
	if u(E-d) <= u(C-D) {
		goto d
	}
	F = *I(p.Add(a, v(u(b))+4))
	G = *I(p.Add(a, v(u(l0))+4))
	e = G - d
	o = F - e
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, o, d, e)
e:
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = f
	*I(p.Add(a, u(l0))) = o
	N = *J(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = f
	H = *I(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+4)) = N
	*I(p.Add(a, v(u(b))+12)) = H
	*I(p.Add(a, u(b))) = f
d:
	q = *I(p.Add(a, v(u(b))+4))
	g = *I(p.Add(a, v(u(b))+8))
	if q == g {
		goto f
	}
	*I(p.Add(a, v(u(b))+8)) = g + (q-g+3)&-4
f:
	h = *I(p.Add(a, u(b)))
	if h == 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, h, K-h)
	a = m.M
a:
	m.G0 = c + 32
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	if x != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	y = Fn9042(m, i(L))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
g:
	return
}
func Fn17274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, l, n, f, o, g, h, q, r, s, t, w, x, y, z i
	var k, A i
	var c, C, D j
	_ = x
	d = 0
	e = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = c
	*B(p.Add(a, v(u(l0))+16)) = b(d)
	*I(p.Add(a, v(u(l0))+12)) = d
	*I(p.Add(a, v(u(l0))+8)) = 15060140
	*J(p.Add(a, u(l0))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4))) = d
	*J(p.Add(a, v(u(l0))+704)) = c
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(l0))+20)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+700)) = n
	f = l0 + 20
	Fn17275(m, l0+700, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+708))
	if g < 1 {
		goto b
	}
	h = g << 3
	if h == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+704))
	base.MemoryFill(m, q, i(0), h)
b:
	Fn17276(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	return l0
a:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	x = Fn17277(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if z != 1 {
		goto e
	}
	k = 0
	*I(p.Add(a, v(u(l0))+12)) = k
	*B(p.Add(a, v(u(l0))+16)) = b(k)
	A = *I(p.Add(a, u(l0)))
	Fn9058(m, A)
	a = m.M
	*J(p.Add(a, u(l0))) = 0
e:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
d:
	return 0
c:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	if t == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+708)) = 0
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn17627(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var q, d, r, e, g, s, t, b, w, k, x, y, z, c, l, A i
	var n i
	var f, o j
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	e = *I(p.Add(a, v(u(l0))+44))
	g = r - e
	if l3 == 0 {
		goto b
	}
	if 23 < g {
		b = e
		goto c
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+44))
	b = t
c:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	w = *I(p.Add(a, v(u(l0))+24))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l2 & 4294967295
	if l1 != 0 {
		goto d
	}
	k = 10036784
e:
	*I(p.Add(a, u(d))) = k
	Fn17631(m, b, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	return 1
b:
	if 23 < g {
		c = e
		goto g
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+44))
	c = z
g:
	*I(p.Add(a, v(u(l0))+44)) = c + 24
	l = c + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = o
	*J(p.Add(a, u(c))) = l2 & 4294967295
	A = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(A)
	if l1 != 0 {
		goto h
	}
	n = 10036784
i:
	*I(p.Add(a, u(l))) = n
	goto f
a:
	return 0
d:
	k = l1
	goto e
h:
	n = l1
	goto i
}
func Fn17675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, y, z, g, h, A, B, k, l, n, d, C, D i
	var E, F, G, K, L, o, q, N, O, P, Q, R, r, s i
	var T, U, t, w, V, W, x, X j
	_, _ = C, F
	b = 0
	c = m.G0
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if e&1024 == b {
		s = b
		goto c
	}
	f = Fn9055(m, 40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		k = b
		goto b
	}
	z = *I(p.Add(a, v(u(l1))+16))
	g = e & 4096
	if g != 0 {
		goto d
	}
	h = z
e:
	T = j(*S(p.Add(a, v(u(l1))+21)))
	U = *J(p.Add(a, u(l1)))
	if g != 0 {
		goto f
	}
	t = U
g:
	A = Fn17728(m, f, h, base.I32_wrap_i64(t), 512)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		k = f
		goto b
	}
	r = A
h:
	s = r
c:
	return s
b:
	l = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	if l == 0 {
		goto i
	}
	m.ExcPending = 1
a:
	return 0
d:
	h = l1
	goto e
f:
	t = 21 - T
	goto g
i:
	n = i(w)
	m.G0 = c
	d = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = 10036508
	*I(p.Add(a, u(d))) = 0
	C = Fn9026(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if E != 1 {
		goto j
	}
	F = Fn9042(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	o = L & 4096
	if o != 0 {
		goto k
	}
	q = K
l:
	V = j(*S(p.Add(a, v(u(l1))+21)))
	W = *J(p.Add(a, u(l1)))
	if o != 0 {
		goto m
	}
	x = W
n:
	Fn17608(m, l2, 9, l3, q, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	Fn9058(m, k)
	a = m.M
	Fn9043(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = 0
	goto h
j:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
o:
	O = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto p
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
k:
	q = l1
	goto l
m:
	x = 21 - V
	goto n
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, q, h, r, s, g, c, j, t, k, w, f, x, l, y i
	var z, d, A, n i
	if l1 != l2 {
		goto c
	}
	n = l1
d:
	return n
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if o != 94 {
		g = l1
		goto e
	}
	e = Fn9012(m, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = r
	*I(p.Add(a, u(e))) = 10037992
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(h))+4)) = e
	s = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(s&2032 == 1536))
	g = l1 + 1
e:
	if g != l2 {
		goto f
	}
	d = g
b:
	if d == l2 {
		n = d
		goto d
	}
	Fn17751(m)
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
f:
	c = g
g:
	j = Fn17750(m, l0, c, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c != j {
		c = j
		goto g
	}
	if c == l2 {
		d = c
		goto b
	}
	k = c + 1
	if k != l2 {
		d = c
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if w != 36 {
		d = c
		goto b
	}
	f = Fn9012(m, 12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = y
	*I(p.Add(a, u(f))) = 10038064
	*I(p.Add(a, v(u(l0))+36)) = f
	*I(p.Add(a, v(u(l))+4)) = f
	z = *I(p.Add(a, v(u(l0))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 1))) = b(base.B2i32(z&2032 == 1536))
	d = k
	goto b
}
func Fn18191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, n, o, q, r, s, t, h, w, x, j, y, z, A, C i
	var c, D, E, d, F, G, H, J, K, L, N, k, O, P, Q, R i
	var e, S, T, U, f i
	g = 1
	l = Fn12006(m, l0, l1, 0, -1, g, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	w = Fn13022(m, l0+44, s, o, h, 11, h, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = 1
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+44))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 81, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = A
	C = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if E == 5 {
		goto d
	}
	d = D
e:
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		k = d
		goto f
	}
	K = *I(p.Add(a, v(u(c))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	N = base.I32_div_u_s(d, L)
	k = N
f:
	O = 31
	*B(p.Add(a, v(u(l0))+104)) = b(O)
	P = *I(p.Add(a, v(u(l0))+160))
	Q = *I(p.Add(a, v(u(l0))+44))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	e = P * k * R
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto g
	}
	S = 15
	*B(p.Add(a, v(u(l0))+98)) = b(S)
c:
	f = 0
b:
	return f
a:
	return 0
d:
	d = 22
	goto e
g:
	if !(16777215 < u(e)) {
		T = 250
		*B(p.Add(a, v(u(l0))+98)) = b(T)
		goto c
	}
	U = 251
	*B(p.Add(a, v(u(l0))+98)) = b(U)
	goto c
}
func Fn18192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, n, o, q, r, s, t, h, w, x, j, y, z, A, C i
	var c, D, E, d, F, G, H, J, K, L, N, k, O, P, Q, R i
	var e, S, T, U, f i
	g = 1
	l = Fn12006(m, l0, l1, 0, -1, g, 15)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		f = g
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	q = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 664, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 1
	w = Fn13022(m, l0+44, s, o, h, 11, h, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		f = 1
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+44))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 80, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 108, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = A
	C = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if E == 5 {
		goto d
	}
	d = D
e:
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		k = d
		goto f
	}
	K = *I(p.Add(a, v(u(c))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 88, 4)))
	N = base.I32_div_u_s(d, L)
	k = N
f:
	O = 31
	*B(p.Add(a, v(u(l0))+104)) = b(O)
	P = *I(p.Add(a, v(u(l0))+160))
	Q = *I(p.Add(a, v(u(l0))+44))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 88, 4)))
	e = P * k * R
	*I(p.Add(a, v(u(l0))+80)) = e
	if 65535 < u(e) {
		goto g
	}
	S = 15
	*B(p.Add(a, v(u(l0))+98)) = b(S)
c:
	f = 0
b:
	return f
a:
	return 0
d:
	d = 22
	goto e
g:
	if !(16777215 < u(e)) {
		T = 250
		*B(p.Add(a, v(u(l0))+98)) = b(T)
		goto c
	}
	U = 251
	*B(p.Add(a, v(u(l0))+98)) = b(U)
	goto c
}
func Fn18263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, l, n, o, d, q, r, s, t, w, e, x, f, y, z i
	var A, C, D, E, F, G, H, g, K, L, h, N i
	var O j
	_, _, _ = l, t, E
	k = m.G0
	c = k - 32
	m.G0 = c
	l = Fn9813(m, l2, 40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 220, 4)))
	m.T0[r].(func(*base.Module, i, i, i, i))(m, d, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn28764(m, l2, 1521518, 9)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	x = *I(p.Add(a, v(u(l0))+116))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 144, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, f, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn28778(m, A, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = Fn9813(m, l2, 41)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(c))+28)))
	if L != 1 {
		goto c
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	N = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, N)
	a = m.M
c:
	m.G0 = c + 32
	return
a:
	return
b:
	G = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if H != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	K = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, K)
	a = m.M
d:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn18715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, x, d, y, o, z, g, h, A, q, C, D, e, E, r, F i
	var j, k, G, s, H, K, f, L, t, N, l, n, O, w, P i
	_, _, _ = y, E, L
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+40)) = l6
	*I(p.Add(a, v(u(l0))+36)) = l5
	*I(p.Add(a, v(u(l0))+32)) = l1
	*J(p.Add(a, v(u(l0))+24)) = 0
	*J(p.Add(a, v(u(l0))+16)) = -4616189618054758400
	*I(p.Add(a, u(l0))) = 10109040
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	y = base.B2i32(d < c)
	if d < c {
		goto c
	}
	o = l2
d:
	z = *I(p.Add(a, v(u(l2))+4))
	if d < c {
		goto e
	}
	g = d
f:
	h = Fn52155(m, l1, o, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = h
	if h != 0 {
		goto g
	}
	q = 0
h:
	*I(p.Add(a, v(u(l0))+48)) = q
	if h == 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+32))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	E = base.B2i32(e < 0)
	if e < 0 {
		goto i
	}
	r = l3
j:
	F = *I(p.Add(a, v(u(l3))+4))
	if e < 0 {
		goto k
	}
	j = e
l:
	k = Fn52155(m, C, r, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = k
	if k != 0 {
		goto m
	}
	s = 0
n:
	*I(p.Add(a, v(u(l0))+56)) = s
	if k == 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+32))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l4)), 11, 1))))
	L = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	t = l4
p:
	N = *I(p.Add(a, v(u(l4))+4))
	if f < 0 {
		goto q
	}
	l = f
r:
	n = Fn52155(m, H, t, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = n
	if n != 0 {
		goto s
	}
	w = 0
t:
	*I(p.Add(a, v(u(l0))+64)) = w
	if n != 0 {
		goto u
	}
b:
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(P)
u:
	return l0
c:
	o = x
	goto d
e:
	g = z
	goto f
a:
	return 0
g:
	q = g
	goto h
i:
	r = D
	goto j
k:
	j = F
	goto l
m:
	s = j
	goto n
o:
	t = K
	goto p
q:
	l = N
	goto r
s:
	w = l
	goto t
}
func Fn19123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, n, z, g, A, o, C, q, D, k, E, F, f, l, r i
	var G, K, s, t, w, L, N i
	var c, x, d j
	base.MemoryFill(m, l0, i(0), i(116))
	e = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	y = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+y)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	n = 15060140
	*I(p.Add(a, v(u(l0))+44)) = n
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*I(p.Add(a, v(u(l0))+36)) = e
	*I(p.Add(a, v(u(l0))+32)) = n
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	z = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(z)
	*H(p.Add(a, v(u(l0))+96)) = h(e)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = c
	A = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if A&4096 != 0 {
		o = g
	} else {
		o = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = o
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	C = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D
	*I(p.Add(a, v(u(q))+8)) = l0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = d
	*J(p.Add(a, v(u(l0))+124)) = d
	*J(p.Add(a, v(u(l0))+112)) = -8589934592
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4))) = k
	*J(p.Add(a, v(u(l0))+180)) = 25769803776
	*J(p.Add(a, v(u(l0))+172)) = 4294967296
	*J(p.Add(a, v(u(l0))+164)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 2))) = h(k)
	*I(p.Add(a, u(l0))) = 10112556
	E = i(*B(p.Add(a, v(u(l0))+111)))
	F = E | 1
	*B(p.Add(a, v(u(l0))+111)) = b(F)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	*I(p.Add(a, v(u(l0))+120)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	if r == k {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 384, 4)))
		t = s
		w = s
	} else {
		G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 384, 4)))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 156, 4)))
		t = K
		w = G
	}
	*I(p.Add(a, v(u(f))+112)) = l0
	*I(p.Add(a, v(u(l0))+156)) = t
	if w != 15 {
	} else {
		L = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 497, 1))) = b(L)
	}
	*I(p.Add(a, v(u(l0))+152)) = -1
	N = 0
	*H(p.Add(a, v(u(l0))+105)) = h(N)
	return l0
}
func Fn19256(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, s, t, w, x, y, z, A, C, D, c, E, F, G i
	var f, K, g, L, k, N, O, P, l, Q, R, n, S, T, U, V i
	var d, W, X, Y, Z, aa, ab, ac, e i
	var ad j
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if o != 1 {
		goto c
	}
	q = 0
	*B(p.Add(a, v(u(l0))+36)) = b(q)
	r = *I(p.Add(a, v(u(l0))+12))
	s = Fn19251(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 1689, 2))) = h(x)
	return -1
b:
	e = *I(p.Add(a, v(u(l0))+32))
	if e == 0 {
		goto e
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(e))) = ad + 1
e:
	return 0
c:
	l = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 4)))
	n = Fn14722(m, Q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	T = Fn18612(m, l0, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
d:
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+8))
	A = *I(p.Add(a, v(u(l0))+12))
	C = Fn25299(m, y, z, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	if C == 0 {
		goto g
	}
	E = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1689, 2))) = h(E)
	return -1
a:
	return 0
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	f = *I(p.Add(a, v(u(l0))+12))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	g = -1
	L = *I(p.Add(a, v(u(f))+4))
	k = Fn14720(m, F, G, K, i(j(g<<(uint(L)%32))^j(g)))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	O = Fn18612(m, l0, k)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
f:
	V = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, v(u(l0))+12))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	X = *I(p.Add(a, v(u(d))+12))
	Y = *I(p.Add(a, v(u(d))+8))
	Z = Fn16213(m, V, W, X, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+8))
	ac = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 1689, 2))) = h(ac)
	return -1
}
func Fn19534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, F, o, q, G i
	var H, c, g, r, s, K, t, h i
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
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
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
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10074064
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, d, w, x, y, l, z, A, c, C, n, f, D, o, E, F i
	var g, G, q, K, L, N, k i
	var e, r, O, P, s j
	t = m.G0
	d = t - 32
	m.G0 = d
	if l3 == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	x = *I(p.Add(a, v(u(l3))+24))
	if w == x {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = y
	l = 0
	Fn52178(m, 1582, l, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	k = l
c:
	m.G0 = d + 32
	return k
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 144, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		k = c
		goto c
	}
	n = d + 24
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = e
	f = 0
	r = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	O = *J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = O
	D = 12
	P = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	o = 15060140
	*I(p.Add(a, v(u(c))+44)) = o
	*B(p.Add(a, v(u(c))+40)) = b(f)
	*I(p.Add(a, v(u(c))+36)) = f
	*I(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*I(p.Add(a, u(c))) = 9948048
	E = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(E)
	F = 256
	*H(p.Add(a, v(u(c))+96)) = h(F)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = e
	g = 1
	*B(p.Add(a, v(u(c))+76)) = b(g)
	*J(p.Add(a, v(u(c))+68)) = e
	*B(p.Add(a, v(u(c))+64)) = b(g)
	*J(p.Add(a, v(u(c))+56)) = e
	G = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if G&4096 != 0 {
		goto d
	}
	q = 3
e:
	*I(p.Add(a, v(u(c))+52)) = q
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8))) = 4614256656552045848
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, v(u(c))+112)) = 0
	*J(p.Add(a, v(u(c))+120)) = r
	K = 5
	*B(p.Add(a, v(u(c))+98)) = b(K)
	L = 1
	*B(p.Add(a, v(u(c))+64)) = b(L)
	*J(p.Add(a, v(u(c))+56)) = r
	N = 1537
	*H(p.Add(a, v(u(c))+103)) = h(N)
	*I(p.Add(a, v(u(c))+80)) = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4))) = 4
	*I(p.Add(a, v(u(c))+136)) = 1468408
	*I(p.Add(a, u(c))) = 9939744
	k = c
	goto c
b:
	return 0
d:
	q = g
	goto e
}
func Fn19831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, F, o, q, G i
	var H, c, g, r, s, K, t, h i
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
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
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
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10865764
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, F, o, q, G i
	var H, c, g, r, s, K, t, h i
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
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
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
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10864216
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, F, o, q, G i
	var H, c, g, r, s, K, t, h i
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
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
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
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10864988
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, d, y, k, l, n, z, A, e, C, D, E, F, o, q, G i
	var H, c, g, r, s, K, t, h i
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
	e = Fn9693(m, 168, A, 9685386)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	D = 8
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	E = *I(p.Add(a, v(u(l3))+20))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = H
	*B(p.Add(a, v(u(c))+98)) = b(D)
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
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(t)
	*B(p.Add(a, v(u(c))+104)) = b(t)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 10866540
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn20212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, g, s, t, w, x, y, z, c, d, A, C, D, h i
	var k, l, E, n, F, o, G, f, H, K, e, L i
	var N j
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 0
	*J(p.Add(a, v(u(b))+20)) = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 732, 4)))
	m.T0[t].(func(*base.Module, i, i))(m, g, b+20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = x
	y = *I(p.Add(a, v(u(b))+24))
	z = *I(p.Add(a, v(u(b))+20))
	c = z
c:
	if c != y {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+20))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+24)) = d
	A = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, d, A-d)
	a = m.M
e:
	m.G0 = b + 32
	return
a:
	K = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn9018(m, e, L-e)
	a = m.M
f:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = D + h*24
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if E != 42 {
		goto g
	}
	f = 1
b:
	if f == 0 {
		goto h
	}
	*J(p.Add(a, v(u(b))+12)) = 0
	*I(p.Add(a, v(u(b))+8)) = h
	Fn20209(m, l1, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	c = c + 12
	goto c
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	o = *I(p.Add(a, v(u(k))+12))
	if n != F-o {
		f = 0
		goto b
	}
	G = Fn9463(m, l, o, n)
	a = m.M
	f = base.B2i32(G == 0)
	goto b
}
func Fn20540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var a, c, d, e, f, g, E, n, o, q, F, r, J, s, t, w i
	var h, x, y, z, G, A, K, B, C, j, H, D, k, l i
	_, _ = J, K
	if l2 != l1 {
		goto b
	}
	k = l1
	l = l1
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(b, u(l0))) = k
	return
b:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = l1
	d = l2
	e = (l2 - l1) >> 2
c:
	f = i(u(e) >> 1)
	g = c + f<<2
	E = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(a) <= u(E) {
		goto d
	}
	j = g + 4
	H = d
	D = e + (f ^ -1)
e:
	if D != 0 {
		c = j
		d = H
		e = D
		goto c
	}
	k = j
	l = j
	goto a
d:
	if !(u(E) <= u(a)) {
		j = c
		H = g
		D = f
		goto e
	}
	if e == 1 {
		w = c
		goto f
	}
	n = c
	o = f
g:
	q = i(u(o) >> 1)
	F = n + q<<2
	r = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = base.B2i32(u(r) < u(a))
	if u(r) < u(a) {
		goto h
	}
	s = n
i:
	if u(r) < u(a) {
		goto j
	}
	t = q
k:
	if t != 0 {
		n = s
		o = t
		goto g
	}
	w = s
f:
	h = g + 4
	if d == h {
		k = w
		l = h
		goto a
	}
	x = h
	y = (d - h) >> 2
l:
	z = i(u(y) >> 1)
	G = x + z<<2
	A = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = base.B2i32(u(a) < u(A))
	if u(a) < u(A) {
		goto m
	}
	B = G + 4
n:
	if u(a) < u(A) {
		goto o
	}
	C = y + (z ^ -1)
p:
	if C != 0 {
		x = B
		y = C
		goto l
	}
	k = w
	l = B
	goto a
h:
	s = F + 4
	goto i
j:
	t = o + (q ^ -1)
	goto k
m:
	B = x
	goto n
o:
	C = z
	goto p
}
func Fn20546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var a, c, d, e, f, g, E, n, o, q, F, r, J, s, t, w i
	var h, x, y, z, G, A, K, B, C, j, H, D, k, l i
	_, _ = J, K
	if l2 != l1 {
		goto b
	}
	k = l1
	l = l1
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(b, u(l0))) = k
	return
b:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = l1
	d = l2
	e = (l2 - l1) >> 2
c:
	f = i(u(e) >> 1)
	g = c + f<<2
	E = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(a) <= u(E) {
		goto d
	}
	j = g + 4
	H = d
	D = e + (f ^ -1)
e:
	if D != 0 {
		c = j
		d = H
		e = D
		goto c
	}
	k = j
	l = j
	goto a
d:
	if !(u(E) <= u(a)) {
		j = c
		H = g
		D = f
		goto e
	}
	if e == 1 {
		w = c
		goto f
	}
	n = c
	o = f
g:
	q = i(u(o) >> 1)
	F = n + q<<2
	r = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = base.B2i32(u(r) < u(a))
	if u(r) < u(a) {
		goto h
	}
	s = n
i:
	if u(r) < u(a) {
		goto j
	}
	t = q
k:
	if t != 0 {
		n = s
		o = t
		goto g
	}
	w = s
f:
	h = g + 4
	if d == h {
		k = w
		l = h
		goto a
	}
	x = h
	y = (d - h) >> 2
l:
	z = i(u(y) >> 1)
	G = x + z<<2
	A = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = base.B2i32(u(a) < u(A))
	if u(a) < u(A) {
		goto m
	}
	B = G + 4
n:
	if u(a) < u(A) {
		goto o
	}
	C = y + (z ^ -1)
p:
	if C != 0 {
		x = B
		y = C
		goto l
	}
	k = w
	l = B
	goto a
h:
	s = F + 4
	goto i
j:
	t = o + (q ^ -1)
	goto k
m:
	B = x
	goto n
o:
	C = z
	goto p
}
func Fn20862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, k, n, f, o, q, b, r, s, t, w, e, x, g, y i
	var z, A, c, h i
	var B j
	_ = o
	l = m.G0
	d = l - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = 10
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 232
	f = l0 + 24
	o = Fn20863(m, f, d+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	s = Fn26118(m, n, l1, r, b, 1, 5, 6, b, b, b, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		h = b
		goto b
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	*J(p.Add(a, v(u(l0))+188)) = B
	w = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 1048, 4))) = f
	e = *I(p.Add(a, v(u(l1))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(x-g) < 24 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = g + 24
	c = g
d:
	if c == 0 {
		h = b
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	*I(p.Add(a, v(u(c))+12)) = 0
	*J(p.Add(a, v(u(c))+4)) = 281474976710656
	*I(p.Add(a, u(c))) = 10221852
	h = c
b:
	m.G0 = d + 16
	return h
a:
	return 0
c:
	y = Fn52150(m, e, 24)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto d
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
}
func Fn20900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, e, t, w, x, k, y, z, f, b, l, g, A, B, C i
	var n, D, E, h, F, G, H, K, L, N, O, P, d i
	var o, q, r j
	s = m.G0
	c = s - 48
	m.G0 = c
	e = 1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = Fn16390(m, t, 20000, c+47)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if k == 0 {
		goto c
	}
	y = Fn10068(m, k, l1, l0+56)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		d = e
		goto b
	}
c:
	f = *I(p.Add(a, v(u(l1))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8964, 4)))
	l = b + 52
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g == 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 220, 4)))
	if A != 4119 {
		l = g + 236
		goto d
	}
	B = *I(p.Add(a, v(u(f))+1024))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 1096, 4)))
	if C != 2 {
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 648, 4))) = n
	D = *I(p.Add(a, v(u(b))+632))
	E = *I(p.Add(a, v(u(b))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 652, 4))) = n + D + E
f:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = h
	*I(p.Add(a, v(u(b))+44)) = h
	*I(p.Add(a, v(u(b))+52)) = h
	*I(p.Add(a, v(u(b))+56)) = 14814388
	*I(p.Add(a, v(u(b))+48)) = b + 52
	*I(p.Add(a, v(u(b))+60)) = b + 56
	Fn52153(m, b+4)
	a = m.M
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+636)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4))) = 1
e:
	F = Fn20898(m, l1, l0+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	H = *I(p.Add(a, v(u(l1))+4))
	Fn24163(m, H, l0+24, 1149, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = e
b:
	m.G0 = c + 48
	return d
a:
	return 0
g:
	q = *J(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = q
	L = *I(p.Add(a, v(u(l0))+20))
	N = *I(p.Add(a, v(u(l0))+56))
	r = *J(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(c))+8)) = r
	*J(p.Add(a, v(u(c))+16)) = q
	*J(p.Add(a, v(u(c))+24)) = r
	O = Fn20720(m, f, c+16, c+8, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = O
	goto b
}
func Fn21925(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, h, d, f, r, e, s, g, t, w, x, b, k, y, z, l i
	var n, o, A, B, C i
	var c j
	q = m.G0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1024, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	if f == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = r
	o = f
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	m.T0[A].(func(*base.Module, i))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(d))+232))
	return C
b:
	e = *I(p.Add(a, v(u(h))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = *I(p.Add(a, v(u(e))+4))
	if u(s-g) < 72 {
		goto d
	}
	*I(p.Add(a, v(u(e))+4)) = g + 72
	b = g
e:
	if b != 0 {
		goto f
	}
	k = 0
	*I(p.Add(a, v(u(d))+232)) = k
	return k
d:
	t = Fn52150(m, e, 72)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = t
		goto e
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+41)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+61)), 0, 8))) = c
	*J(p.Add(a, v(u(b))+4)) = c
	*I(p.Add(a, v(u(b))+52)) = 0
	l = 10213404
	*I(p.Add(a, u(b))) = l
	*I(p.Add(a, v(u(b))+32)) = z
	*I(p.Add(a, v(u(d))+232)) = b
	n = l
	o = b
	goto c
}
func Fn22749(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, o, q, r, c, s, t, w, e, x, f, y, z, g i
	var d, A, C, D, E i
	var F, h, G, k j
	_, _, _ = q, y, G
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if n != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 919026
	*I(p.Add(a, v(u(b))+4)) = 308417
	*I(p.Add(a, u(b))) = 4
	Fn52178(m, 1243, 0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
b:
	q = Fn22750(m, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+76))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 2352, 8)))
	h = 1
	*J(p.Add(a, v(u(c))+2352)) = F + h
	s = *I(p.Add(a, v(u(l0))+220))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6208, 4)))
	G = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, t&63*1680, i(17711232), 8))), base.Ui64(h)))
	Fn24149(m, c+3304, s)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+76))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4500, 4)))
	f = 0
	y = Fn16042(m, 17823484, e, x, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+76))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 9020, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	if A != 1 {
		goto d
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 24, 4)))
	*J(p.Add(a, v(u(b))+16)) = k
	m.T0[D].(func(*base.Module, i, i, i))(m, d, g, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 8))) = 0
	goto c
a:
	return
}
func Fn23178(m *base.Module, l0 int32) {
	a := m.M
	var e, t, g, d, w, b, x, c, h, j, y, k, z, A, l, n i
	var C, f, o, q, r, s i
	_ = w
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = e
	t = *I(p.Add(a, v(u(l0))+32))
	g = l0 + 32
	d = i(*S(p.Add(a, v(u(l0))+43)))
	w = base.B2i32(d < e)
	if d < e {
		goto b
	}
	b = g
c:
	x = *I(p.Add(a, v(u(l0))+36))
	if d < e {
		goto d
	}
	c = d
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if h&8 == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	*I(p.Add(a, v(u(l0))+8)) = b
	j = b + c
	*I(p.Add(a, v(u(l0))+16)) = j
	*I(p.Add(a, v(u(l0))+44)) = j
f:
	if h&16 == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+44)) = b + c
	y = *I(p.Add(a, v(u(l0))+40))
	if d < 0 {
		goto g
	}
	k = 10
h:
	Fn23175(m, g, k, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto i
	}
	*I(p.Add(a, v(u(l0))+24)) = b
	*I(p.Add(a, v(u(l0))+20)) = b
	A = *I(p.Add(a, v(u(l0))+36))
	l = i(*S(p.Add(a, v(u(l0))+43)))
	if l < 0 {
		goto j
	}
	n = l
k:
	*I(p.Add(a, v(u(l0))+28)) = b + n
	C = i(*B(p.Add(a, v(u(l0))+48)))
	if C&3 == 0 {
		goto a
	}
	if -1 < c {
		goto l
	}
	f = c + -2147483647
	o = b
m:
	q = o + 2147483647
	if f < 0 {
		f = 1
		o = q
		goto m
	}
	r = f
	s = q
n:
	*I(p.Add(a, v(u(l0))+24)) = s + r
a:
	return
b:
	b = t
	goto c
d:
	c = x
	goto e
g:
	k = y&2147483647 + -1
	goto h
i:
	return
j:
	n = A
	goto k
l:
	if c == 0 {
		goto a
	}
	r = c
	s = b
	goto n
}
func Fn23274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, e, d, f, t, g, w, x, y, z, A i
	var C, h, l, D, E, F, G, H, K, L i
	n = m.G0
	c = n - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6244, 4))) = 2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = o + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9976296
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 4294967296
	q = i(*B(p.Add(a, v(u(l1))+1434)))
	if q&96 == 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l1))+1024))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 1042, 1))))
	if s != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	if e == 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = e
d:
	*I(p.Add(a, v(u(l1))+v(k[12]))) = c + 4
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	f = Fn13379(m, d, l1, 0, l0+116)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f != 0 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 232, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 364, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	h = *I(p.Add(a, v(u(d))+228))
	l = C + i(u(h)>>3)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	E = i(j(D) | j(i(1)<<(uint(h&7)%32)))
	*B(p.Add(a, u(l))) = b(E)
e:
	F = i(*B(p.Add(a, v(u(l1))+1434)))
	if F&96 == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l1))+1024))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1042, 1))))
	if H != 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6944, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(l1))+v(k[12]))) = L
c:
	m.G0 = c + 16
	return f
b:
	return 0
}
func Fn23558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, h, z, e, l, n, f, k, o, q, A, C, D, r, E i
	var s, F, t, G, H, w, x, K, L, y, N, O, c i
	var P j
	d = 1
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	g = base.I32_wrap_i64(j(v(P)>>9)) & 1073741823
	if u(g) < 4 {
		c = d
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if z == 0 {
		c = d
		goto a
	}
	if u(g) < 8 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if e == 0 {
		c = d
		goto a
	}
	if u(i(u(g+-8)>>4)) < u(e) {
		c = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	n = *I(p.Add(a, v(u(l1))+4))
	f = e << 4
	k = f | 9
	if u(n+k) <= u(l) {
		r = n
		goto b
	}
	o = 512
	if u(o) < u(k) {
		goto c
	}
	q = o
d:
	A = Fn28751(m, l1, q+l+-1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	if A != 0 {
		c = d
		goto a
	}
	D = *I(p.Add(a, v(u(l1))+4))
	r = D
b:
	E = *I(p.Add(a, u(l1)))
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(E+r)), 0, 1))) = b(s)
	F = *I(p.Add(a, v(u(l1))+4))
	t = F + s
	*I(p.Add(a, v(u(l1))+4)) = t
	G = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+t)), 0, 4))) = 2
	H = *I(p.Add(a, v(u(l1))+4))
	w = 4
	x = H + w
	*I(p.Add(a, v(u(l1))+4)) = x
	K = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(K+x)), 0, 4))) = e
	L = *I(p.Add(a, v(u(l1))+4))
	y = L + w
	*I(p.Add(a, v(u(l1))+4)) = y
	if f == 0 {
		goto f
	}
	N = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, N+y, h+8, f)
f:
	O = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = O + f
	c = 0
a:
	return c
c:
	q = k
	goto d
e:
	return 0
}
func Fn23859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, d, f, n, o, c, q, r, s, h, t, w, x, y, z i
	var A, C, D, E, F, G, H, K, e i
	var L, N j
	g = 0
	l = m.G0
	d = l - 16
	m.G0 = d
	f = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 132, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	r = Fn15060(m, l1, 8192, q, c+452, c+456, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		e = f
		goto c
	}
	h = 0
	t = Fn15134(m, l1, 8192, c, h, -1, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		e = f
		goto c
	}
	x = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818736, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6335, 1))) = b(y)
	z = Fn16048(m, 17823484, c, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	switch z {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
b:
	F = *I(p.Add(a, v(u(c))+12))
	Fn43759(m, l1, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn27107(m, l0, l1, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = H
c:
	m.G0 = d + 16
	return e
a:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 826343
	Fn52178(m, 1580, 0, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = f
	goto c
f:
	D = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818892, 1))))
	if D != 1 {
		goto b
	}
	N = *J(p.Add(a, k[13]))
	if N&4 == 0 {
		goto b
	}
	goto d
e:
	C = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818893, 1))))
	if C != 1 {
		goto b
	}
	L = *J(p.Add(a, k[13]))
	if L&4 != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn24118(m *base.Module, l0 int32) {
	a := m.M
	var q, C, r, D, E, F, l, f, s, G, K, g, L, N, t, O i
	var P, n, Q, R, S, T, V, d, W, e, X, c, Y, Z, aa, w i
	var ab, ac, o, x, y i
	var ad, ae, z, A j
	_, _, _ = E, F, O
	q = 17820884
	C = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if C&15 != 0 {
		goto b
	}
	r = 0
	D = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if D == r {
		goto c
	}
b:
	E = Fn9547(m, q, 0)
	a = m.M
c:
	F = 17704448
	l = l0 + 2024
	f = 0
d:
	x = f + i(k[14])
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l+f)), 0, 8)))
	*J(p.Add(a, u(x))) = ad + ae
	s = f + 8
	if s != 392 {
		f = s
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, 17704448, 392, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 392, 4)))
	*I(p.Add(a, k[15])) = G + K
	g = 0
e:
	y = g + i(k[16])
	L = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0+2420+g)), 0, 4)))
	*I(p.Add(a, u(y))) = L + N
	t = g + 4
	if t != 640 {
		g = t
		goto e
	}
	base.MemoryFill(m, l, i(0), i(1056))
	O = Fn9550(m, 17820884)
	a = m.M
	Fn24119(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4))), u(n))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6536, 4))) = n
	*B(p.Add(a, v(u(l0))+v(k[17]))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6888, 4))) = 5
	Fn24088(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn24120(m, l0+3304)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn24089(m, l0+1264)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn23179(m, l0+6344)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn23179(m, l0+6348)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if W != 3 {
		c = d
		goto f
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = z
	e = 0
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	X = *I(p.Add(a, v(u(l0))+v(k[18])))
	c = X
f:
	Y = 0
	*B(p.Add(a, v(u(l0))+v(k[19]))) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+1024))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 1096, 4)))
	if aa != 2 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = w
	ab = *I(p.Add(a, v(u(c))+632))
	ac = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = w + ab + ac
g:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = o
	*I(p.Add(a, v(u(c))+44)) = o
	*I(p.Add(a, v(u(c))+52)) = o
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	return
a:
	return
}
func Fn24205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, c, E, F, G, H, K, k, ah, L, N, l, n, O, P i
	var Q, o, R, ai, S, T, q, U, aj, r, V, d, W, ak, s, t i
	var w, al, X, x, y, Y, Z, z, aa, e, am, A, f, B, g, h i
	var C, ab, an, ao, ap, ac, aq, ad, ae, ar, D, af, ag i
	j = 0
	b = l0 + 4
	c = l0 + 20
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if E != -1 {
		n = E
		goto d
	}
	F = 0
	G = *I(p.Add(a, v(u(b))+4))
	H = *I(p.Add(a, v(u(b))+8))
	if G == H {
		l = F
		goto e
	}
	K = F
	k = G
f:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	L = ah + K
	N = k + 12
	if N != H {
		K = L
		k = N
		goto f
	}
	l = L
e:
	*I(p.Add(a, v(u(b))+12)) = l
	n = l
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if O != -1 {
		U = O
		goto g
	}
	P = *I(p.Add(a, v(u(c))+4))
	Q = *I(p.Add(a, v(u(c))+8))
	if P != Q {
		goto h
	}
	q = 0
i:
	*I(p.Add(a, v(u(c))+12)) = q
	U = q
g:
	aj = Fn24215(m, b, c)
	a = m.M
	r = aj + n
	V = U + n
	if u(V) < u(j) {
		goto j
	}
	d = j
k:
	if u(r) <= u(d) {
		t = r
		goto l
	}
	W = r
m:
	ak = Fn24216(m, b, c)
	a = m.M
	s = W - ak
	if u(d) < u(s) {
		W = s
		goto m
	}
	t = s
l:
	if u(d) <= u(t) {
		goto n
	}
	w = t
o:
	al = Fn24217(m, b, c, d-w)
	a = m.M
	X = al + w
	if u(X) < u(d) {
		w = X
		goto o
	}
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	y = *I(p.Add(a, v(u(l0))+24))
	if l1 == 0 {
		goto b
	}
	if y == x {
		goto b
	}
	Y = 0
	Z = Y
	z = y
	aa = Y
p:
	e = aa + 1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 4)))
	A = am + Z
	f = z + 12
	if f == x {
		B = A
		g = f
		h = e
		goto a
	}
	if u(l1) <= u(e) {
		B = A
		g = f
		h = e
		goto a
	}
	Z = A
	z = f
	aa = e
	goto p
h:
	o = P
	R = 0
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	S = ai + R
	T = o + 12
	if T != Q {
		o = T
		R = S
		goto q
	}
	q = S
	goto i
j:
	d = V
	goto k
a:
	if g == x {
		goto r
	}
	C = g
s:
	ab = C + 4
	an = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, l0+80, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 0
	ac = C + 12
	aq = *I(p.Add(a, v(u(l0))+28))
	if ac != aq {
		C = ac
		goto s
	}
r:
	ad = h + 2
	if u(ad) < u(l2) {
		goto t
	}
	ae = ad
u:
	Fn24208(m, l0+96, ae)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = B
	*I(p.Add(a, v(u(l0))+16)) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, v(u(l0))+12)) = D
	*I(p.Add(a, v(u(l0))+8)) = D
	af = 12
	ag = D + af
	*I(p.Add(a, v(u(l0))+24)) = ag
	*I(p.Add(a, v(u(l0))+28)) = ag + h*af
	return
b:
	B = j
	g = y
	h = 0
	goto a
c:
	return
t:
	ae = l2
	goto u
}
func Fn24214(m *base.Module, l0 int32) {
	a := m.M
	var o, b, g, d, c, q, r, h, k, l, s, t, w, x, n, e i
	var f, y, z, A, B, C, D, E, F, G, H, J i
	var K, L j
	_, _, _ = A, D, H
	o = m.G0
	b = o - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	c = g - d
	q = base.I32_div_s(c, i(12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = r - d
	if u(h) <= u(c) {
		goto c
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	l = l0 + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l
	if g == d {
		n = h
		e = k
		goto e
	}
	s = Fn24220(m, l, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+8))
	x = *I(p.Add(a, u(l0)))
	n = w - x
	e = s
e:
	*I(p.Add(a, v(u(b))+12)) = e
	f = e + c
	*I(p.Add(a, v(u(b))+20)) = f
	*I(p.Add(a, v(u(b))+24)) = f
	*I(p.Add(a, v(u(b))+16)) = f
	if u(n) <= u(c) {
		goto f
	}
	Fn24221(m, l0, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto g
	}
f:
	H = Fn24222(m, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
c:
	m.G0 = b + 32
	return
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	if C == 0 {
		goto h
	}
	m.ExcPending = 1
	goto b
g:
	z = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn24222(m, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
h:
	m.G0 = b
	D = Fn9042(m, i(L))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto c
d:
	return
}
func Fn24215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, l, n, o, f, C, q, r, g, s, h, c, t, j, w i
	var D, x, y, k, z, d, A, E, B i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l != -1 {
		s = l
	} else {
		n = 0
		if e == b {
			g = n
		} else {
			o = n
			f = e
			for {
				C = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
				q = C + o
				r = f + 12
				if r != b {
					o = q
					f = r
					continue
				}
				break
				break
			}
			g = q
		}
		*I(p.Add(a, v(u(l0))+12)) = g
		s = g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if t != -1 {
		z = t
	} else {
		if c != h {
			j = c
			w = 0
			for {
				D = *I(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 4)))
				x = D + w
				y = j + 12
				if y != h {
					j = y
					w = x
					continue
				}
				break
				break
			}
			k = x
		} else {
			k = 0
		}
		*I(p.Add(a, v(u(l1))+12)) = k
		z = k
	}
	if b != c {
		B = 0
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
		A = b + -4
		E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
		*I(p.Add(a, u(A))) = d + E
		*I(p.Add(a, v(u(l0))+12)) = d + s
		*I(p.Add(a, v(u(l0))+8)) = b
		*I(p.Add(a, v(u(l0))+4)) = e
		*I(p.Add(a, v(u(l1))+12)) = z - d
		*I(p.Add(a, v(u(l1))+8)) = h
		*I(p.Add(a, v(u(l1))+4)) = c + 12
		B = d
	}
	return B
}
func Fn24377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, o, d, g, f j
	var c, e, k, l, q, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	c = l0 + 24
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e
	*I(p.Add(a, v(u(c))+108)) = e
	d = 0
	*J(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = l2
	*I(p.Add(a, v(u(c))+92)) = e
	*J(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+80)) = l2
	*I(p.Add(a, v(u(c))+76)) = e
	*J(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+64)) = l2
	*I(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = l2
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	*I(p.Add(a, v(u(c))+116)) = l0 + 136
	k = 14814388
	*I(p.Add(a, v(u(c))+112)) = k
	*J(p.Add(a, v(u(c))+124)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+152)) = l0 + 172
	*I(p.Add(a, v(u(c))+148)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = d
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = l
	g = 0
	*J(p.Add(a, v(u(l0))+304)) = g
	*I(p.Add(a, v(u(l0))+232)) = l7
	*I(p.Add(a, v(u(l0))+228)) = l6
	*I(p.Add(a, v(u(l0))+224)) = l5
	*I(p.Add(a, v(u(l0))+220)) = l4
	*I(p.Add(a, v(u(l0))+216)) = l3
	*I(p.Add(a, u(l0))) = 10223948
	*J(p.Add(a, v(u(l0))+240)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 1))) = b(l)
	base.MemoryFill(m, l0+252, i(0), i(49))
	base.MemoryFill(m, l0+320, i(0), i(60))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = f
	*I(p.Add(a, v(u(l0))+380)) = l0 + 376
	*J(p.Add(a, v(u(l0))+384)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = f
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 2))) = h(q)
	*J(p.Add(a, v(u(l0))+412)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+420)), 0, 8))) = f
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 1))) = b(r)
	return l0
}
func Fn24378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var n, o, d, g, f j
	var c, e, k, l, q, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223024
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = o
	c = l0 + 24
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4))) = e
	*I(p.Add(a, v(u(c))+108)) = e
	d = 0
	*J(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = l2
	*I(p.Add(a, v(u(c))+92)) = e
	*J(p.Add(a, v(u(c))+84)) = d
	*I(p.Add(a, v(u(c))+80)) = l2
	*I(p.Add(a, v(u(c))+76)) = e
	*J(p.Add(a, v(u(c))+68)) = d
	*I(p.Add(a, v(u(c))+64)) = l2
	*I(p.Add(a, v(u(c))+60)) = e
	*J(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = l2
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+32)) = l2
	*I(p.Add(a, v(u(c))+28)) = e
	*J(p.Add(a, v(u(c))+20)) = d
	*I(p.Add(a, v(u(c))+16)) = l2
	*I(p.Add(a, v(u(c))+12)) = e
	*J(p.Add(a, v(u(c))+4)) = d
	*I(p.Add(a, u(c))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = e
	*I(p.Add(a, v(u(c))+116)) = l0 + 136
	k = 14814388
	*I(p.Add(a, v(u(c))+112)) = k
	*J(p.Add(a, v(u(c))+124)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = d
	*I(p.Add(a, v(u(c))+152)) = l0 + 172
	*I(p.Add(a, v(u(c))+148)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+208)), 0, 8))) = d
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4))) = l
	g = 0
	*J(p.Add(a, v(u(l0))+304)) = g
	*I(p.Add(a, v(u(l0))+232)) = l7
	*I(p.Add(a, v(u(l0))+228)) = l6
	*I(p.Add(a, v(u(l0))+224)) = l5
	*I(p.Add(a, v(u(l0))+220)) = l4
	*I(p.Add(a, v(u(l0))+216)) = l3
	*I(p.Add(a, u(l0))) = 10223924
	*J(p.Add(a, v(u(l0))+240)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 1))) = b(l)
	base.MemoryFill(m, l0+252, i(0), i(49))
	base.MemoryFill(m, l0+320, i(0), i(60))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 8))) = f
	*I(p.Add(a, v(u(l0))+380)) = l0 + 376
	*J(p.Add(a, v(u(l0))+384)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+392)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = f
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 2))) = h(q)
	*J(p.Add(a, v(u(l0))+412)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+420)), 0, 8))) = f
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 440, 1))) = b(r)
	return l0
}
func Fn25936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, y, z, A, B, C, k, D, aA, l, n, E, F, G, H, K i
	var o, L, aB, aC, N, aD, O, P, Q, R, q, S, aE, aF, T, b i
	var U, aG, V, W, X, Y, r, Z, aH, s, t, aa, ab, ac, ad, ae i
	var w, af, aI, aJ, ag, aK, ah, ai, aj, ak, x, al, aL, aM, am, c i
	var an, d i
	var ao, ap, aN, aq, ar, aO, as, e, at, au, f, av, aw, aP, ax, g j
	var ay, az j
	h = 1
	if l1 == l2 {
		d = h
		goto a
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	ap = j(1) << (uint(base.I64_extend_i32_u(l1)) % 64)
	if ao&ap != 0 {
		goto d
	}
	*J(p.Add(a, u(l4))) = ao | ap
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = l1 << 6
	A = y + z
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	if B == C {
		V = y
		goto j
	}
	k = B
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if D == l3 {
		goto l
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(aA+D<<4)), 8, 8)))
	l = base.I32_wrap_i64(base.I64_ctz(aN))
	n = 1
	if l == l2 {
		b = n
		goto b
	}
	aq = *J(p.Add(a, u(l4)))
	ar = j(1) << (uint(base.I64_extend_i32_u(l)) % 64)
	if aq&ar != 0 {
		goto e
	}
	*J(p.Add(a, u(l4))) = aq | ar
	E = *I(p.Add(a, v(u(l0))+4))
	F = l << 6
	G = E + F
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	if H == K {
		O = E
		goto m
	}
	o = H
n:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if L == l3 {
		goto o
	}
	aB = *I(p.Add(a, v(u(l0))+20))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(aB+L<<4)), 8, 8)))
	aC = Fn25936(m, l0, base.I32_wrap_i64(base.I64_ctz(aO)), l2, l3, l4)
	a = m.M
	if aC != 0 {
		b = n
		goto b
	}
o:
	N = o + 4
	if N != K {
		o = N
		goto n
	}
	aD = *I(p.Add(a, v(u(l0))+4))
	O = aD
m:
	P = O + F
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if Q == R {
		goto e
	}
	q = Q
p:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if S == l3 {
		goto f
	}
	aE = *I(p.Add(a, v(u(l0))+20))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(aE+S<<4)), 8, 8)))
	if as == 0 {
		goto f
	}
	e = as
q:
	aF = Fn25936(m, l0, base.I32_wrap_i64(base.I64_ctz(e)), l2, l3, l4)
	a = m.M
	if aF != 0 {
		b = n
		goto b
	}
	at = (e + -1) & e
	if at != 0 {
		e = at
		goto q
	}
f:
	T = q + 4
	if T != R {
		q = T
		goto p
	}
e:
	b = 0
b:
	if b != 0 {
		d = h
		goto a
	}
l:
	U = k + 4
	if U != C {
		k = U
		goto k
	}
	aG = *I(p.Add(a, v(u(l0))+4))
	V = aG
j:
	W = V + z
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	if X == Y {
		goto d
	}
	r = X
r:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Z == l3 {
		goto g
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(aH+Z<<4)), 8, 8)))
	if au == 0 {
		goto g
	}
	f = au
s:
	s = base.I32_wrap_i64(base.I64_ctz(f))
	t = 1
	if s == l2 {
		c = t
		goto c
	}
	av = *J(p.Add(a, u(l4)))
	aw = j(1) << (uint(base.I64_extend_i32_u(s)) % 64)
	if av&aw != 0 {
		goto h
	}
	*J(p.Add(a, u(l4))) = av | aw
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = s << 6
	ac = aa + ab
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	if ad == ae {
		ah = aa
		goto t
	}
	w = ad
u:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if af == l3 {
		goto v
	}
	aI = *I(p.Add(a, v(u(l0))+20))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(aI+af<<4)), 8, 8)))
	aJ = Fn25936(m, l0, base.I32_wrap_i64(base.I64_ctz(aP)), l2, l3, l4)
	a = m.M
	if aJ != 0 {
		c = t
		goto c
	}
v:
	ag = w + 4
	if ag != ae {
		w = ag
		goto u
	}
	aK = *I(p.Add(a, v(u(l0))+4))
	ah = aK
t:
	ai = ah + ab
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	if aj == ak {
		goto h
	}
	x = aj
w:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if al == l3 {
		goto i
	}
	aL = *I(p.Add(a, v(u(l0))+20))
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(aL+al<<4)), 8, 8)))
	if ax == 0 {
		goto i
	}
	g = ax
x:
	aM = Fn25936(m, l0, base.I32_wrap_i64(base.I64_ctz(g)), l2, l3, l4)
	a = m.M
	if aM != 0 {
		c = t
		goto c
	}
	ay = (g + -1) & g
	if ay != 0 {
		g = ay
		goto x
	}
i:
	am = x + 4
	if am != ak {
		x = am
		goto w
	}
h:
	c = 0
c:
	if c != 0 {
		d = h
		goto a
	}
	az = (f + -1) & f
	if az != 0 {
		f = az
		goto s
	}
g:
	an = r + 4
	if an != Y {
		r = an
		goto r
	}
d:
	d = 0
a:
	return d
}
func Fn26236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, b, e, q, r, s, t, w, x, d, y, f, g, z, A i
	var B, k, C, D, E, F, h, j, G, H, J, l, n i
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	e = *I(p.Add(a, v(u(l0))+56))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn16212(m, l1, q, l2, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e != l1 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, b, l4, c+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = w
c:
	m.G0 = c + 16
	return base.B2i32(n != 0)
a:
	return 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = y
	g = d + 4
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 256, 4)))
	m.T0[A].(func(*base.Module, i, i))(m, f, l1-e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k != 0 {
		f = k
		g = g + 4
		goto d
	}
	C = *I(p.Add(a, v(u(b))+52))
	D = m.T0[C].(func(*base.Module, i, i, i) i)(m, b, l4, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(d)))
	h = F
	j = d + 4
e:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 256, 4)))
	m.T0[H].(func(*base.Module, i, i))(m, h, e-l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if l != 0 {
		h = l
		j = j + 4
		goto e
	}
	n = D
	goto c
}
func Fn26359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, t, w, x, d, g, y, h, e, l, z, A, C, n i
	var f, o, q i
	var D j
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906097, 1))))
	if s != 0 {
		goto c
	}
	t = Fn26331(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		q = 1
		goto d
	}
	x = 1
	*B(p.Add(a, k[20])) = b(x)
c:
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	*J(p.Add(a, v(u(c))+20)) = 17592186048512
	g = 18399584
	*I(p.Add(a, v(u(c))+16)) = g
	*I(p.Add(a, v(u(c))+12)) = g
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = d
	*I(p.Add(a, v(u(c))+40)) = 4192
	Fn26332(m, c+8, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(c))+8))
	if h == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	e = h
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, e)
	a = m.M
	if l != 0 {
		e = l
		goto f
	}
e:
	z = Fn26333(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	q = z
d:
	m.G0 = c + 48
	return q
a:
	return 0
b:
	C = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n == 0 {
		goto g
	}
	f = n
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, f)
	a = m.M
	if o != 0 {
		f = o
		goto h
	}
g:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn26505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, g, d, r, e, s, t, w, c, h, x, y, z, A, C i
	var k, D, E, l, n, F, f i
	var o j
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4))) = 81471
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if g == 0 {
		goto c
	}
	d = g
d:
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 364, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = o
	r = *I(p.Add(a, v(u(l0))+132))
	*J(p.Add(a, v(u(b))+16)) = o
	e = 1
	s = Fn26527(m, l1, b+16, r, d, l0+32, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		f = e
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	if h&12 == 0 {
		goto e
	}
	x = *I(p.Add(a, u(c)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = z
f:
	*I(p.Add(a, u(b))) = n
	Fn52178(m, 1056, 0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = e
b:
	m.G0 = b + 32
	return f
c:
	f = 0
	goto b
a:
	return 0
e:
	if h&32 != 0 {
		n = 268697
		goto f
	}
	C = i(*B(p.Add(a, v(u(c))+98)))
	if C != 243 {
		goto g
	}
	k = 0
	D = Fn9863(m, c, l1, 15, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = e
		goto b
	}
g:
	l = *I(p.Add(a, u(d)))
	if l == 0 {
		goto c
	}
	d = l
	goto d
}
func Fn26522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, h, s, e, t, w, f, k, x, l, y, d, z, n, A i
	var C, D, E, o, F, G, H, K, L, N, q, O, g i
	var P j
	_ = H
	r = m.G0
	c = r - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if h == s {
		g = 0
		goto a
	}
	e = h
d:
	t = *I(p.Add(a, v(u(l0))+32))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	f = 2
	k = i(u(e)>>8) << (uint(f) % 32)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+w<<(uint(f)%32)+k)), 0, 4)))
	l = e & 255 << (uint(f) % 32)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+l)), 0, 4)))
	d = Fn26509(m, l0, l1, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = base.B2i32(d == 0)
	if d == 0 {
		g = n
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+32))
	C = *I(p.Add(a, v(u(l0))+52))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A+C<<2+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+l)), 0, 4))) = d
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 105, 1))))
	if E != 0 {
		goto c
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 23, 1))) = b(o)
	*I(p.Add(a, v(u(c))+16)) = c + 23
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = o
	*I(p.Add(a, v(u(c))+24)) = 15030
	F = *I(p.Add(a, u(d)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 300, 4)))
	P = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = P
	H = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, d, c+8, 2, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = i(*B(p.Add(a, v(u(c))+23)))
	if L != 1 {
		goto c
	}
	N = 1
	*B(p.Add(a, v(u(d))+105)) = b(N)
c:
	q = e + 1
	O = *I(p.Add(a, v(u(l0))+40))
	if q != O {
		e = q
		goto d
	}
	g = n
a:
	m.G0 = c + 32
	return g
b:
	return 0
}
func Fn27346(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, e, o, q, r, s, t, w, x, y, b, z, f, A, h i
	var C, D, E, F, j, d, c, G, g, k, H, J i
	l = m.G0
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if n != 0 {
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	Fn27343(m, e, q, s, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if f == 0 {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 193, 1))))
	if A&16 == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if D == 0 {
		goto b
	}
	E = Fn23836(m, b+6388, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6428, 4)))
	if j == 0 {
		goto b
	}
	d = j
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 100, 4)))
	if G != 0 {
		goto e
	}
	g = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = c
	if c != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6432, 4))) = g
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if k == 0 {
		goto d
	}
	Fn15036(m, k, 9)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+16)) = 0
d:
	return l0
a:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto b
e:
	if c != 0 {
		d = c
		goto f
	}
	goto i
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	goto e
h:
	return 0
}
func Fn27434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d, e, f, g, E, n, o, q, F, r, J, s, t, w i
	var h, x, y, z, G, A, K, B, C, j, H, D, k, l i
	_, _ = J, K
	if l2 != l1 {
		goto b
	}
	k = l1
	l = l1
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(b, u(l0))) = k
	return
b:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = l1
	d = l2
	e = (l2 - l1) >> 2
c:
	f = i(u(e) >> 1)
	g = c + f<<2
	E = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(a) <= u(E) {
		goto d
	}
	j = g + 4
	H = d
	D = e + (f ^ -1)
e:
	if D != 0 {
		c = j
		d = H
		e = D
		goto c
	}
	k = j
	l = j
	goto a
d:
	if !(u(E) <= u(a)) {
		j = c
		H = g
		D = f
		goto e
	}
	if e == 1 {
		w = c
		goto f
	}
	n = c
	o = f
g:
	q = i(u(o) >> 1)
	F = n + q<<2
	r = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = base.B2i32(u(r) < u(a))
	if u(r) < u(a) {
		goto h
	}
	s = n
i:
	if u(r) < u(a) {
		goto j
	}
	t = q
k:
	if t != 0 {
		n = s
		o = t
		goto g
	}
	w = s
f:
	h = g + 4
	if d == h {
		k = w
		l = h
		goto a
	}
	x = h
	y = (d - h) >> 2
l:
	z = i(u(y) >> 1)
	G = x + z<<2
	A = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = base.B2i32(u(a) < u(A))
	if u(a) < u(A) {
		goto m
	}
	B = G + 4
n:
	if u(a) < u(A) {
		goto o
	}
	C = y + (z ^ -1)
p:
	if C != 0 {
		x = B
		y = C
		goto l
	}
	k = w
	l = B
	goto a
h:
	s = F + 4
	goto i
j:
	t = o + (q ^ -1)
	goto k
m:
	B = x
	goto n
o:
	C = z
	goto p
}
func Fn27649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var o, c, q, r, e, s, t, w, x, y, z, A, C, D, f, E i
	var g, F, G, H, K, L, N, O, P, Q, R, h, l, S, n, T i
	var V, W, d i
	var X j
	_, _, _, _, _ = x, y, G, L, V
	o = m.G0
	c = o - 16
	m.G0 = c
	if l3 != 0 {
		goto c
	}
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14844548, 4)))
	if l1 != r {
		goto d
	}
	e = 0
	Fn52178(m, 1438, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = c + 16
	return d
c:
	K = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1260, 1))) = b(K)
	*J(p.Add(a, v(u(l1))+1184)) = l3
	L = Fn9550(m, 17820852)
	a = m.M
	N = i(*B(p.Add(a, u(l1))))
	if N != 0 {
		goto e
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, u(c))) = X
	O = Fn14765(m, c, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = O
f:
	l = 17820852
	S = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if S&15 != 0 {
		goto g
	}
	n = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(4), 4))), base.Ui32(n), base.Ui32(i(10))))
	if T == n {
		goto h
	}
g:
	V = Fn9547(m, l, 0)
	a = m.M
h:
	W = 0
	*B(p.Add(a, v(u(l1))+1260)) = b(W)
	d = h
	goto b
d:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if t != 1 {
		d = q
		goto b
	}
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1260, 1))) = b(w)
	x = Fn9550(m, 17820852)
	a = m.M
	*J(p.Add(a, v(u(l1))+1184)) = 0
	y = Fn14766(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, k[21]))
	Fn61069(m, l1, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 17820852
	E = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if E&15 != 0 {
		goto i
	}
	g = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if F == g {
		goto j
	}
i:
	G = Fn9547(m, f, 0)
	a = m.M
j:
	H = 0
	*B(p.Add(a, v(u(l1))+1260)) = b(H)
	d = A
	goto b
a:
	return 0
e:
	Q = Fn14766(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = Q
	goto f
}
func Fn28524(m *base.Module, l0 int32) {
	a := m.M
	var h, b, k, l, f, n, g, o, q, r, s, e, c, t, w, x i
	var y, z, A, C, d, D i
	var E j
	_, _, _, _ = k, q, t, A
	h = m.G0
	b = h - 16
	m.G0 = b
	k = Fn28510(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*J(p.Add(a, u(l0))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 214
	*I(p.Add(a, v(u(b))+8)) = 515514
	*I(p.Add(a, v(u(b))+4)) = 18365852
	f = 18365852
	n = i(*B(p.Add(a, base.MemoryEA(m, 18365852, 0, 1))))
	if n&15 != 0 {
		goto d
	}
	g = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(g), base.Ui32(i(10))))
	if o == g {
		goto e
	}
d:
	q = Fn9547(m, f, 0)
	a = m.M
e:
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18365924, 4)))
	Fn28525(m, l0, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 18365916
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c != 0 {
		goto f
	}
	t = Fn9550(m, 18365852)
	a = m.M
	m.G0 = b + 16
	return
a:
	return
b:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn12971(m, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9018(m, d, D-d)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if w != 0 {
		e = c
		goto c
	}
	x = *I(p.Add(a, v(u(c))+20))
	Fn28526(m, l0, x+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = c
	goto c
}
func Fn28559(m *base.Module) int32 {
	a := m.M
	var e, k, b, c, l, n, o, q, r, s, t, w, x, f, g, h i
	var d i
	var y, z j
	_ = s
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+16)) = 10835000
	*I(p.Add(a, v(u(b))+12)) = 15966
	c = Fn9012(m, 12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = b + 20
	*I(p.Add(a, v(u(c))+4)) = b + 28
	*I(p.Add(a, u(c))) = b + 24
	*I(p.Add(a, v(u(b))+4)) = c
	n = Fn28545(m, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	Fn9018(m, c, 12)
	a = m.M
	if n != 0 {
		d = 0
		goto a
	}
	f = *I(p.Add(a, v(u(b))+28))
	if f == 0 {
		goto e
	}
	Fn9058(m, f)
	a = m.M
e:
	g = 1
	h = *I(p.Add(a, v(u(b))+24))
	if h == 0 {
		d = g
		goto a
	}
	Fn9058(m, h)
	a = m.M
	d = g
a:
	m.G0 = b + 32
	return d
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if r == 0 {
		goto g
	}
	m.ExcPending = 1
	goto b
d:
	q = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, c, 12)
	a = m.M
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto c
g:
	m.G0 = b
	s = Fn9042(m, i(z))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = 0
	goto a
f:
	return 0
}
func Fn28577(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, k, d, l, n, o, q, r, s, t, e, w, f, x i
	var y, z, A, B i
	var g, C, D j
	h = m.G0
	b = h - 32
	m.G0 = b
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 1065353216
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = g
	c = 0
b:
	if 12 <= u(c) {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 14841760, 4)))
	d = Fn9646(m, b+4, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = d
	Fn15076(m, b+24, l0, d, 9958345, b+20, b+19)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4))) = c
	z = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, A, B&2147483647)
	a = m.M
e:
	c = c + 1
	goto b
c:
	m.G0 = b + 32
	return l0
a:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn15369(m, l0, w)
	a = m.M
	f = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	if f == e {
		goto f
	}
	x = *I(p.Add(a, v(u(l0))+4))
	Fn9018(m, f, x<<2)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
d:
	o = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < q {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, r, s&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(o)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
}
func Fn28582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn28583(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn28586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn28587(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn28899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, f, h, d, z, c, l, j, A, n, C, o, q, D, e, E i
	var F, r, g, G, s, H, t, w, x, y, I i
	if l1 == 0 {
		y = l2
	} else {
		k = 0
		f = l2
		h = k
		d = k
		for {
			if h != 76 {
				c = f
				l = h
			} else {
				z = 10
				*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(z)
				c = f + 1
				l = 0
			}
			j = l0 + d
			A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
			n = A << 8
			if u(l1) <= u(d+1) {
				o = n
			} else {
				C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+1)), 0, 1))))
				o = n | C
			}
			q = o << 8
			if u(l1) <= u(d+2) {
				e = q
			} else {
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+2)), 0, 1))))
				e = q | D
			}
			E = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>18))), 10838304, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(E)
			F = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>12)&63)), 10838304, 1))))
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(F)
			r = 61
			g = d + 3
			if u(l1+1) < u(g) {
				s = r
			} else {
				G = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>6)&63)), 10838304, 1))))
				s = G
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(s)
			if u(l1) < u(g) {
				t = r
			} else {
				H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e&63)), 10838304, 1))))
				t = H
			}
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(t)
			w = 4
			x = c + w
			if u(g) < u(l1) {
				f = x
				h = l + w
				d = g
				continue
			}
			break
			break
		}
		y = x
	}
	I = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(I)
	return
}
func Fn29113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, b, n, o, f, g, h, q, r, s, B, c, k, t, w i
	var x, C, d, y, z, D, A, E i
	var F, G, H, K j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = l1
	b = l1
e:
	n = 1
	o = b << (uint(n) % 32)
	f = o + 2
	g = o | n
	if u(l2) <= u(g) {
		c = l
		goto a
	}
	h = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e+g<<(uint(h)%32))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 76, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+b<<(uint(h)%32))), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 76, 4)))
	if B != h {
		goto f
	}
	if r != 2 {
		goto b
	}
	c = b
a:
	if u(l2) <= u(f) {
		d = c
		goto c
	}
	k = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+f<<(uint(k)%32))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 76, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e+c<<(uint(k)%32))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 76, 4)))
	if C != k {
		goto g
	}
	if w != 2 {
		goto d
	}
	d = c
c:
	if d != b {
		y = 2
		z = e + b<<(uint(y)%32)
		D = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
		A = e + d<<(uint(y)%32)
		E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
		*I(p.Add(a, u(z))) = E
		*I(p.Add(a, u(A))) = D
		l = d
		b = d
		goto e
	}
h:
	return
b:
	c = g
	goto a
f:
	if r == 2 {
		goto b
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 96, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 8)))
	if F <= G {
		c = b
		goto a
	}
	goto b
d:
	d = f
	goto c
g:
	if w == 2 {
		goto d
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 96, 8)))
	if H <= K {
		d = c
		goto c
	}
	goto d
	goto h
}
func Fn32287(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, q, c, r, s, d, t, w, x, g, y, h, e, f, k, z i
	var A i
	var C, D, E, F, l, n, G, H, K, L, N j
	o = 0
	q = m.G0
	c = q - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(o)
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = r
	for {
		if d != s {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
			if w == x {
			} else {
				g = 8
				y = m.G0
				h = 16
				e = y - h
				m.G0 = e
				G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = G
				Fn32291(m, e+g, c+g)
				a = m.M
				m.G0 = e + h
				f = c + 40
				k = c + 8
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 1))))
				if z != 0 {
					Fn29477(m, f, k)
					a = m.M
				} else {
					H = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(f))) = H
					K = *J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = K
					L = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = L
					N = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = N
					A = 1
					*B(p.Add(a, v(u(f))+32)) = b(A)
				}
			}
			d = d + 24
			continue
		}
		break
		break
	}
	t = i(*B(p.Add(a, v(u(c))+72)))
	if t != 1 {
		l = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = l
		n = 9218868437227405311
		*J(p.Add(a, u(l1))) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = l
		*J(p.Add(a, v(u(l1))+8)) = n
	} else {
		C = *J(p.Add(a, v(u(c))+40))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = C
		D = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = D
		E = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = E
		F = *J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = F
	}
	m.G0 = c + 80
	return
}
func Fn36704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, f, o, q, g, r, s, t, h, c, w, x, y, z i
	var A, C, D, E, F, j, G, k, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, e i
	_ = T
	l = m.G0
	d = l - 48
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 4)))
	g = m.T0[q].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	s = *I(p.Add(a, v(u(l0))+116))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(h)
	if h != 0 {
		e = 0
		goto b
	}
	c = Fn36690(m, d+16, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 664, 4)))
	z = m.T0[y].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = z
	Fn52178(m, 3037, 0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	if j != 0 {
		k = 0
		goto f
	}
	G = Fn9923(m, l0)
	a = m.M
	k = G
f:
	e = k
b:
	m.G0 = d + 48
	return e
d:
	V = 1
	*B(p.Add(a, v(u(l0))+106)) = b(V)
	e = 0
	goto b
a:
	return 0
g:
	H = *I(p.Add(a, u(c)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	T = Fn28756(m, l1, N, S, 15078284)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = l1
	goto b
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	E = Fn36655(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn37021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37024(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37464(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, c, r, f, s, t, h, w, x, k, l, g, d, y, n i
	var z i
	var o, A j
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = o
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*J(p.Add(a, v(u(l0))+20)) = o
	*I(p.Add(a, v(u(l0))+8)) = l0 + 12
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = l0 + 20
	if l1 == e {
		goto a
	}
	if u(l1) < 357913942 {
		goto c
	}
	Fn37426(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = 1
	*B(p.Add(a, v(u(c))+12)) = b(y)
	n = c + 8
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if z != 0 {
		goto d
	}
	Fn37437(m, n)
	a = m.M
d:
	m.G0 = c + 16
	return l0
e:
	*I(p.Add(a, v(u(l0))+24)) = f
	*I(p.Add(a, v(u(l0))+20)) = f
	k = l1 * 12
	l = f + k
	*I(p.Add(a, v(u(l0))+28)) = l
	g = k
	d = f
f:
	if g == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = d + 4
	g = g + -12
	d = d + 12
	goto f
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if w != 0 {
		goto h
	}
	Fn37437(m, h)
	a = m.M
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 4, 4)))
	Fn37439(m, x)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
c:
	f = Fn37427(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto e
g:
	*I(p.Add(a, v(u(l0))+24)) = l
	goto a
}
func Fn37095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37495(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37397(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37313(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, c, r, f, s, t, h, w, x, k, l, g, d, y, n i
	var z i
	var o, A j
	e = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = o
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = e
	*J(p.Add(a, v(u(l0))+20)) = o
	*I(p.Add(a, v(u(l0))+8)) = l0 + 12
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	*I(p.Add(a, v(u(c))+8)) = l0 + 20
	if l1 == e {
		goto a
	}
	if u(l1) < 357913942 {
		goto c
	}
	Fn37270(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = 1
	*B(p.Add(a, v(u(c))+12)) = b(y)
	n = c + 8
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if z != 0 {
		goto d
	}
	Fn37282(m, n)
	a = m.M
d:
	m.G0 = c + 16
	return l0
e:
	*I(p.Add(a, v(u(l0))+24)) = f
	*I(p.Add(a, v(u(l0))+20)) = f
	k = l1 * 12
	l = f + k
	*I(p.Add(a, v(u(l0))+28)) = l
	g = k
	d = f
f:
	if g == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = d + 4
	g = g + -12
	d = d + 12
	goto f
b:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	h = c + 8
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if w != 0 {
		goto h
	}
	Fn37282(m, h)
	a = m.M
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 4, 4)))
	Fn37284(m, x)
	a = m.M
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return 0
c:
	f = Fn37271(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto e
g:
	*I(p.Add(a, v(u(l0))+24)) = l
	goto a
}
func Fn37125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37344(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37132(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn37174(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn37516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, d, n, o, q, c, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, K, L, N, O i
	var P, Q j
	e = m.G0
	b = Fn9012(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842616
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	*J(p.Add(a, v(u(b))+4)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = *I(p.Add(a, v(u(l1))+4))
	d = l
d:
	if d == k {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	c = m.T0[q].(func(*base.Module, i, i) i)(m, l0, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w != 0 {
		goto f
	}
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
f:
	L = *I(p.Add(a, u(c)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	m.T0[N].(func(*base.Module, i))(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		d = d + 4
		goto d
	}
a:
	return 0
e:
	return b
b:
	F = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
c:
	B = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	m.T0[D].(func(*base.Module, i))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn38011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38031(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 160
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38034(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 160
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38117(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 168
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, e, A, C, f, k, d, h, D, E i
	var F, G, l, H, J, K, L, N, n, O, o, g, q, r, P i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	e = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = l0
d:
	if f != l1 {
		goto e
	}
	k = 0
	d = k
	h = k
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(D) <= u(d) {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(d)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(d)%32))&1 != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = G + h
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if J != K {
		goto h
	}
	n = 1
i:
	if n == 0 {
		goto b
	}
g:
	d = d + 1
	h = h + 44
	goto f
a:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(P))
	f = f + 168
	goto d
b:
	O = m.G0
	o = 16
	g = O - o
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + o
	m.G0 = c + 16
	return
c:
	n = 0
	goto i
h:
	L = *I(p.Add(a, u(l3)))
	Fn37992(m, L)
	a = m.M
	N = *I(p.Add(a, u(l3)))
	Fn37919(m, N)
	a = m.M
	goto c
}
func Fn38269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn37930(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 44
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 144
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38302(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 44
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 144
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38350(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 160
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38351(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 160
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38424(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 20
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 168
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, e, A, C, f, k, d, h, D, E i
	var F, G, l, H, J, K, L, N, n, O, o, g, q, r, P i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	e = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = l0
d:
	if f != l1 {
		goto e
	}
	k = 0
	d = k
	h = k
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(D) <= u(d) {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(d)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(d)%32))&1 != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = G + h
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if J != K {
		goto h
	}
	n = 1
i:
	if n == 0 {
		goto b
	}
g:
	d = d + 1
	h = h + 44
	goto f
a:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(P))
	f = f + 168
	goto d
b:
	O = m.G0
	o = 16
	g = O - o
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + o
	m.G0 = c + 16
	return
c:
	n = 0
	goto i
h:
	L = *I(p.Add(a, u(l3)))
	Fn37992(m, L)
	a = m.M
	N = *I(p.Add(a, u(l3)))
	Fn37919(m, N)
	a = m.M
	goto c
}
func Fn38583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38611(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 44
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 144
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, d, A, C, f, l, e, k, D, E i
	var F, G, H, J, K, L, n, g, N, o, h, q, r, O i
	var P j
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	d = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = l0
c:
	if f != l1 {
		goto d
	}
	l = 0
	e = l
	k = l
e:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(D) <= u(e) {
		goto b
	}
	E = *I(p.Add(a, u(d)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(e)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(e)%32))&1 != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = Fn38612(m, l3, G+k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if H == 0 {
		goto b
	}
f:
	e = e + 1
	k = k + 44
	goto e
a:
	return
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(O))
	f = f + 144
	goto c
b:
	N = m.G0
	o = 16
	h = N - o
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = d
	Fn29780(m, h+12)
	a = m.M
	m.G0 = h + o
	m.G0 = c + 16
	return
g:
	K = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = m.G0
	n = 16
	g = L - n
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = d
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + n
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn38660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, e, A, C, f, k, d, h, D, E i
	var F, G, l, H, J, K, L, N, n, O, o, g, q, r, P i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	e = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = l0
d:
	if f != l1 {
		goto e
	}
	k = 0
	d = k
	h = k
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(D) <= u(d) {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(d)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(d)%32))&1 != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = G + h
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if J != K {
		goto h
	}
	n = 1
i:
	if n == 0 {
		goto b
	}
g:
	d = d + 1
	h = h + 44
	goto f
a:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(P))
	f = f + 168
	goto d
b:
	O = m.G0
	o = 16
	g = O - o
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + o
	m.G0 = c + 16
	return
c:
	n = 0
	goto i
h:
	L = *I(p.Add(a, u(l3)))
	Fn37992(m, L)
	a = m.M
	N = *I(p.Add(a, u(l3)))
	Fn37919(m, N)
	a = m.M
	goto c
}
func Fn38903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, w, x, y, z, e, A, C, f, k, d, h, D, E i
	var F, G, l, H, J, K, L, N, n, O, o, g, q, r, P i
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(z)
	e = Fn13838(m, c+4, x, c+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = l0
d:
	if f != l1 {
		goto e
	}
	k = 0
	d = k
	h = k
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(D) <= u(d) {
		goto b
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(d)>>3)&536870908)), 0, 4)))
	if i(u(F)>>(uint(d)%32))&1 != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = G + h
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if J != K {
		goto h
	}
	n = 1
i:
	if n == 0 {
		goto b
	}
g:
	d = d + 1
	h = h + 44
	goto f
a:
	return
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f+104)), 0, 4)))
	r = C + i(u(q)>>3)&536870908
	P = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = i(j(i(1)<<(uint(q)%32)) | j(P))
	f = f + 168
	goto d
b:
	O = m.G0
	o = 16
	g = O - o
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = e
	Fn29780(m, g+12)
	a = m.M
	m.G0 = g + o
	m.G0 = c + 16
	return
c:
	n = 0
	goto i
h:
	L = *I(p.Add(a, u(l3)))
	Fn37992(m, L)
	a = m.M
	N = *I(p.Add(a, u(l3)))
	Fn37919(m, N)
	a = m.M
	goto c
}
func Fn39857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn39958(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn39859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn39959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn40056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40073(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn40099(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40210(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn40101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn40211(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn40366(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var N, q, O, P, Q, R, b, r, s, S, t, e, T, w, f, c i
	var j, x, U, y, g, z, A, k, l, V, B, h i
	var W, X, Y, Z, aa, ab, ac, ad, C, E, n, ae, af, ag, ah, F d
	var G, o, H, ai, aj, ak, al, J, K, L d
	_, _, _, _ = W, X, Y, Z
	N = m.G0
	q = N - 16
	m.G0 = q
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	L = d(0)
d:
	m.G0 = q + 16
	return L
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = b + 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r != s {
		goto e
	}
	S = m.G0
	t = 16
	e = S - t
	m.G0 = e
	Fn37549(m, e, l0, b, b)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	m.G0 = e + t
	k = b
	l = b
a:
	V = m.G0
	B = 16
	h = V - B
	m.G0 = h
	Fn37549(m, h, l0, l, k)
	a = m.M
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ak = *D(p.Add(a, v(u(l0))+16))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	m.G0 = h + B
	J = base.F64_sub(ak, al)
	K = base.F64_sub(ai, aj)
	L = base.F64_sqrt(base.F64_add(base.F64_mul(J, J), base.F64_add(base.F64_mul(K, K), d(0))))
	goto d
b:
	return d(0)
e:
	T = m.G0
	w = 16
	f = T - w
	m.G0 = f
	Fn37549(m, f, l0, b, r)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	m.G0 = f + w
	C = base.F64_sub(ac, ad)
	E = base.F64_sub(aa, ab)
	c = b + 48
	n = base.F64_add(base.F64_mul(C, C), base.F64_add(base.F64_mul(E, E), d(0)))
	j = b
f:
	if c == s {
		goto g
	}
	x = c + -24
	U = m.G0
	y = 16
	g = U - y
	m.G0 = g
	Fn37549(m, g, l0, x, c)
	a = m.M
	ae = *D(p.Add(a, v(u(l0))+8))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	ag = *D(p.Add(a, v(u(l0))+16))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	m.G0 = g + y
	F = base.F64_sub(ag, ah)
	G = base.F64_sub(ae, af)
	o = base.F64_add(base.F64_mul(F, F), base.F64_add(base.F64_mul(G, G), d(0)))
	if base.F64_eq(o, d(0)) != 0 {
		goto h
	}
	z = base.F64_lt(o, n)
	if z != 0 {
		goto i
	}
	A = j
j:
	if z != 0 {
		goto k
	}
	H = n
l:
	c = c + 24
	n = H
	j = A
	goto f
h:
	k = c
	l = c + -24
	goto a
g:
	k = j + 24
	l = j
	goto a
i:
	A = x
	goto j
k:
	H = o
	goto l
}
func Fn40485(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var N, q, O, P, Q, R, b, r, s, S, t, e, T, w, f, c i
	var j, x, U, y, g, z, A, k, l, V, B, h i
	var W, X, Y, Z, aa, ab, ac, ad, C, E, n, ae, af, ag, ah, F d
	var G, o, H, ai, aj, ak, al, J, K, L d
	_, _, _, _ = W, X, Y, Z
	N = m.G0
	q = N - 16
	m.G0 = q
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 44, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto c
	}
	L = d(0)
d:
	m.G0 = q + 16
	return L
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = b + 24
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r != s {
		goto e
	}
	S = m.G0
	t = 16
	e = S - t
	m.G0 = e
	Fn37549(m, e, l0, b, b)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	X = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	m.G0 = e + t
	k = b
	l = b
a:
	V = m.G0
	B = 16
	h = V - B
	m.G0 = h
	Fn37549(m, h, l0, l, k)
	a = m.M
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	ak = *D(p.Add(a, v(u(l0))+16))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	m.G0 = h + B
	J = base.F64_sub(ak, al)
	K = base.F64_sub(ai, aj)
	L = base.F64_sqrt(base.F64_add(base.F64_mul(J, J), base.F64_add(base.F64_mul(K, K), d(0))))
	goto d
b:
	return d(0)
e:
	T = m.G0
	w = 16
	f = T - w
	m.G0 = f
	Fn37549(m, f, l0, b, r)
	a = m.M
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	m.G0 = f + w
	C = base.F64_sub(ac, ad)
	E = base.F64_sub(aa, ab)
	c = b + 48
	n = base.F64_add(base.F64_mul(C, C), base.F64_add(base.F64_mul(E, E), d(0)))
	j = b
f:
	if c == s {
		goto g
	}
	x = c + -24
	U = m.G0
	y = 16
	g = U - y
	m.G0 = g
	Fn37549(m, g, l0, x, c)
	a = m.M
	ae = *D(p.Add(a, v(u(l0))+8))
	af = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	ag = *D(p.Add(a, v(u(l0))+16))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	m.G0 = g + y
	F = base.F64_sub(ag, ah)
	G = base.F64_sub(ae, af)
	o = base.F64_add(base.F64_mul(F, F), base.F64_add(base.F64_mul(G, G), d(0)))
	if base.F64_eq(o, d(0)) != 0 {
		goto h
	}
	z = base.F64_lt(o, n)
	if z != 0 {
		goto i
	}
	A = j
j:
	if z != 0 {
		goto k
	}
	H = n
l:
	c = c + 24
	n = H
	j = A
	goto f
h:
	k = c
	l = c + -24
	goto a
g:
	k = j + 24
	l = j
	goto a
i:
	A = x
	goto j
k:
	H = o
	goto l
}
func Fn40817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, f, h, k, s, l, c, n, o, t, q, e, w i
	var x, y, z, A, B, C, E, F, G, H, K, L, N, O, P, Q d
	var R, S, g j
	r = m.G0
	b = r - 112
	m.G0 = b
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	*I(p.Add(a, u(b))) = f
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = x
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(a, v(u(b))+16)) = y
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = z
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = A
	h = 8
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = S
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = g
	*J(p.Add(a, v(u(b))+96)) = g
	*I(p.Add(a, v(u(b))+88)) = f
	*J(p.Add(a, v(u(b))+80)) = g
	*J(p.Add(a, v(u(b))+72)) = g
	*I(p.Add(a, v(u(b))+64)) = f
	k = b + 88
	s = m.G0
	l = 16
	c = s - l
	m.G0 = c
	B = *D(p.Add(a, v(u(b))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = B
	C = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, u(c))) = C
	Fn29842(m, c+h, c)
	a = m.M
	E = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = E
	F = *D(p.Add(a, u(c)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8))) = F
	m.G0 = c + l
	n = b + 24
	o = b + 64
	t = m.G0
	q = 16
	e = t - q
	m.G0 = e
	G = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = G
	H = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8)))
	*D(p.Add(a, u(e))) = H
	Fn29842(m, e+8, e)
	a = m.M
	K = *D(p.Add(a, v(u(e))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = K
	L = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = L
	m.G0 = e + q
	N = *D(p.Add(a, v(u(b))+96))
	O = *D(p.Add(a, v(u(b))+104))
	P = *D(p.Add(a, v(u(b))+72))
	Q = *D(p.Add(a, v(u(b))+80))
	Fn40826(m, N, O, P, Q, l1, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn42001(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var F, c, y, z, G, g, r, H, K, h, s, L, k, N, O, P i
	var Q, R i
	var t, A, B, b, S, l, n, T, U, V, W, e, C, X, o, q d
	var Y, Z, aa, ab, f, ac, ad, w, ae, af, ag, ah, E, x d
	var ai j
	_, _ = Q, R
	F = m.G0
	c = F - 48
	m.G0 = c
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = t
	A = d(1)
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	y = -11
	b = t
d:
	z = y + 1
	if z == 0 {
		goto e
	}
	G = m.G0
	g = G - 16
	m.G0 = g
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto f
	}
	if u(r) < 1045430272 {
		e = b
		goto a
	}
	S = Fn11985(m, b, d(0), 0)
	a = m.M
	e = S
a:
	m.G0 = g + 16
	C = base.F64_sub(d(1), base.F64_mul(base.F64_mul(B, e), e))
	K = m.G0
	h = K - 16
	m.G0 = h
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto g
	}
	if u(s) < 1044816030 {
		f = d(1)
		goto b
	}
	X = Fn11982(m, b, d(0))
	a = m.M
	f = X
b:
	m.G0 = h + 16
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
	w = base.F64_mul(e, e)
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	af = *D(p.Add(a, v(u(l2))+24))
	ag = *D(p.Add(a, v(u(l2))+16))
	ah = *D(p.Add(a, v(u(l2))+8))
	E = base.F64_mul(base.F64_div(A, base.F64_sub(A, B)), base.F64_mul(base.F64_mul(C, base.F64_sqrt(C)), base.F64_sub(base.F64_sub(base.F64_mul(ac, ad), base.F64_mul(base.F64_mul(e, f), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, ae), af)), ag)), ah))), t)))
	x = base.F64_sub(b, E)
	*D(p.Add(a, v(u(c))+40)) = x
	if base.F64_lt(base.F64_abs(E), d(1e-11)) == 0 {
		y = z
		b = x
		goto d
	}
	m.G0 = c + 48
	return x
e:
	k = Fn41819(m, c+24, -17)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*J(p.Add(a, v(u(c))+16)) = 339302416512
	*I(p.Add(a, v(u(c))+12)) = 561154
	*I(p.Add(a, v(u(c))+8)) = 244306
	Fn41820(m, k, c+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if !(u(r) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	H = Fn11984(m, b, g)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	n = *D(p.Add(a, u(g)))
	switch H & 3 {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	}
	T = Fn11985(m, n, l, 1)
	a = m.M
	e = T
	goto a
k:
	W = Fn11982(m, n, l)
	a = m.M
	e = base.F64_neg(W)
	goto a
j:
	V = Fn11985(m, n, l, 1)
	a = m.M
	e = base.F64_neg(V)
	goto a
i:
	U = Fn11982(m, n, l)
	a = m.M
	e = U
	goto a
g:
	if !(u(s) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	L = Fn11984(m, b, h)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	q = *D(p.Add(a, u(h)))
	switch L & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	Y = Fn11982(m, q, o)
	a = m.M
	f = Y
	goto b
n:
	ab = Fn11985(m, q, o, 1)
	a = m.M
	f = ab
	goto b
m:
	aa = Fn11982(m, q, o)
	a = m.M
	f = base.F64_neg(aa)
	goto b
l:
	Z = Fn11985(m, q, o, 1)
	a = m.M
	f = base.F64_neg(Z)
	goto b
c:
	return d(0)
h:
	P = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 10891920
	Q = Fn8971(m, k+8)
	a = m.M
	R = Fn8959(m, k)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
}
func Fn42410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, A, B, C, E, F, G, H, I, f, r, K, L, g i
	var s, N i
	var O, P, Q, h, k, b, t, R, l, n, S, T, U, V, c, w d
	var W, o, q, X, Y, Z, aa, e d
	_ = H
	x = base.AtomicLoad32_8u(m, i(0), i(18374448))
	if x&1 != 0 {
		goto d
	}
	y = Fn8947(m, 18374448)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		goto d
	}
	O = Fn41901(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, 0, 18374440, 8))) = O
	Fn8949(m, 18374448)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
d:
	C = base.AtomicLoad32_8u(m, i(0), i(18374464))
	if C&1 != 0 {
		goto e
	}
	E = Fn8947(m, 18374464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374456, 8))) = 4618760256179416344
	Fn8949(m, 18374464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
e:
	H = 0
	P = *D(p.Add(a, base.MemoryEA(m, 0, 18374440, 8)))
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, 0, 18374456, 8)))
	k = base.F64_mul(P, base.F64_neg(Q))
f:
	if base.F64_ge(k, h) != 0 {
		goto g
	}
	b = k
h:
	if base.F64_le(b, base.F64_neg(h)) == 0 {
		goto i
	}
	b = base.F64_add(h, b)
	goto h
c:
	return
g:
	k = base.F64_sub(k, h)
	goto f
i:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	I = m.G0
	f = I - 16
	m.G0 = f
	r = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(r) {
		goto j
	}
	if u(r) < 1045430272 {
		c = b
		goto a
	}
	R = Fn11985(m, b, d(0), 0)
	a = m.M
	c = R
a:
	m.G0 = f + 16
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	L = m.G0
	g = L - 16
	m.G0 = g
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto k
	}
	if u(s) < 1044816030 {
		e = d(1)
		goto b
	}
	W = Fn11982(m, b, d(0))
	a = m.M
	e = W
b:
	m.G0 = g + 16
	*D(p.Add(a, v(u(l0))+8)) = base.F64_sub(base.F64_mul(w, e), base.F64_mul(t, c))
	*D(p.Add(a, u(l0))) = base.F64_add(base.F64_mul(t, e), base.F64_mul(c, w))
	return
j:
	if !(u(r) < 2146435072) {
		c = base.F64_sub(b, b)
		goto a
	}
	K = Fn11984(m, b, f)
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	n = *D(p.Add(a, u(f)))
	switch K & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	S = Fn11985(m, n, l, 1)
	a = m.M
	c = S
	goto a
n:
	V = Fn11982(m, n, l)
	a = m.M
	c = base.F64_neg(V)
	goto a
m:
	U = Fn11985(m, n, l, 1)
	a = m.M
	c = base.F64_neg(U)
	goto a
l:
	T = Fn11982(m, n, l)
	a = m.M
	c = T
	goto a
k:
	if !(u(s) < 2146435072) {
		e = base.F64_sub(b, b)
		goto b
	}
	N = Fn11984(m, b, g)
	a = m.M
	o = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	q = *D(p.Add(a, u(g)))
	switch N & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	X = Fn11982(m, q, o)
	a = m.M
	e = X
	goto b
q:
	aa = Fn11985(m, q, o, 1)
	a = m.M
	e = aa
	goto b
p:
	Z = Fn11982(m, q, o)
	a = m.M
	e = base.F64_neg(Z)
	goto b
o:
	Y = Fn11985(m, q, o, 1)
	a = m.M
	e = base.F64_neg(Y)
	goto b
}
func Fn43488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, g, z, h, A, j, k, C, c, E, F, l, n, G i
	var H, o, J, K, q, r, s, L, N, O, P, Q, R, S, T, U i
	var t, V, f, W, X, e i
	var Y, Z d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == 3 {
		e = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	g = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if u(g) < 2 {
		e = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = A + -24
	k = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = Z
	E = Fn29370(m, c+8, c)
	a = m.M
	if E == k {
		l = k
		goto f
	}
	F = Fn29440(m, h, j)
	a = m.M
	l = F
f:
	m.G0 = c + 16
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 6, 1))))
	if 245 < u((G+-58)&255) {
		goto d
	}
	H = 48
	*B(p.Add(a, v(u(n))+6)) = b(H)
d:
	V = *I(p.Add(a, v(u(l0))+8))
	f = V
e:
	if f == 3 {
		e = 0
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 9, 1))))
	e = X ^ 1
a:
	return e & 1
b:
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6, 1))))
	if 246 < u((J+-58)&255) {
		goto g
	}
	K = 49
	*B(p.Add(a, v(u(o))+6)) = b(K)
g:
	q = *I(p.Add(a, v(u(l0))+8))
	r = 1
	s = q | r
	*I(p.Add(a, v(u(l0))+8)) = s
	if u(r) < u(q) {
		f = s
		goto e
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = Fn29384(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	S = Fn29384(m, Q, R+-24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto d
	}
h:
	U = *I(p.Add(a, v(u(l0))+8))
	t = U | 2
	*I(p.Add(a, v(u(l0))+8)) = t
	f = t
	goto e
}
func Fn43498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, g, z, h, A, j, k, C, c, E, F, l, n, G i
	var H, o, J, K, q, r, s, L, N, O, P, Q, R, S, T, U i
	var t, V, f, W, X, e i
	var Y, Z d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if w == 3 {
		e = 0
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	g = m.T0[y].(func(*base.Module, i) i)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if u(g) < 2 {
		e = 1
		goto a
	}
	if g != 2 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = A + -24
	k = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = Y
	Z = *D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8)))
	*D(p.Add(a, u(c))) = Z
	E = Fn29370(m, c+8, c)
	a = m.M
	if E == k {
		l = k
		goto f
	}
	F = Fn29440(m, h, j)
	a = m.M
	l = F
f:
	m.G0 = c + 16
	if l == 0 {
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if 245 < u((G+-58)&255) {
		goto d
	}
	H = 48
	*B(p.Add(a, v(u(n))+2)) = b(H)
d:
	V = *I(p.Add(a, v(u(l0))+8))
	f = V
e:
	if f == 3 {
		e = 0
		goto a
	}
	W = *I(p.Add(a, u(l0)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 9, 1))))
	e = X ^ 1
a:
	return e & 1
b:
	return 0
c:
	o = *I(p.Add(a, u(l0)))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	if 246 < u((J+-58)&255) {
		goto g
	}
	K = 49
	*B(p.Add(a, v(u(o))+2)) = b(K)
g:
	q = *I(p.Add(a, v(u(l0))+8))
	r = 1
	s = q | r
	*I(p.Add(a, v(u(l0))+8)) = s
	if u(r) < u(q) {
		f = s
		goto e
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	O = Fn29384(m, L, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto h
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	S = Fn29384(m, Q, R+-24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto d
	}
h:
	U = *I(p.Add(a, v(u(l0))+8))
	t = U | 2
	*I(p.Add(a, v(u(l0))+8)) = t
	f = t
	goto e
}
func Fn43515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, x, y, z, g, c, h, A, j, C, D, k i
	var E, F, l, n, o, G, H, J, K, L, N, O, P, Q, q, R i
	var e, S, T, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		d = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		d = 1
		goto a
	}
	if f != 2 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = m.G0
	g = 32
	c = z - g
	m.G0 = c
	h = c + 16
	Fn29839(m, x, h)
	a = m.M
	Fn29839(m, y+-24, c)
	a = m.M
	A = Fn29840(m, h, c)
	a = m.M
	m.G0 = c + g
	if A == 0 {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))))
	if 245 < u((C+-58)&255) {
		goto d
	}
	D = 48
	*B(p.Add(a, v(u(j))+6)) = b(D)
d:
	R = *I(p.Add(a, v(u(l0))+8))
	e = R
e:
	if e == 3 {
		d = 0
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	d = T ^ 1
a:
	return d & 1
b:
	return 0
c:
	k = *I(p.Add(a, u(l0)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 6, 1))))
	if 246 < u((E+-58)&255) {
		goto f
	}
	F = 49
	*B(p.Add(a, v(u(k))+6)) = b(F)
f:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	J = Fn29337(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29337(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
g:
	Q = *I(p.Add(a, v(u(l0))+8))
	q = Q | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
	goto e
}
func Fn43525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, f, w, x, y, z, g, c, h, A, j, C, D, k i
	var E, F, l, n, o, G, H, J, K, L, N, O, P, Q, q, R i
	var e, S, T, d i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if r == 3 {
		d = 0
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	f = m.T0[t].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if u(f) < 2 {
		d = 1
		goto a
	}
	if f != 2 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	z = m.G0
	g = 32
	c = z - g
	m.G0 = c
	h = c + 16
	Fn29839(m, x, h)
	a = m.M
	Fn29839(m, y+-24, c)
	a = m.M
	A = Fn29840(m, h, c)
	a = m.M
	m.G0 = c + g
	if A == 0 {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	if 245 < u((C+-58)&255) {
		goto d
	}
	D = 48
	*B(p.Add(a, v(u(j))+2)) = b(D)
d:
	R = *I(p.Add(a, v(u(l0))+8))
	e = R
e:
	if e == 3 {
		d = 0
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 9, 1))))
	d = T ^ 1
a:
	return d & 1
b:
	return 0
c:
	k = *I(p.Add(a, u(l0)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if 246 < u((E+-58)&255) {
		goto f
	}
	F = 49
	*B(p.Add(a, v(u(k))+2)) = b(F)
f:
	l = *I(p.Add(a, v(u(l0))+8))
	n = 1
	o = l | n
	*I(p.Add(a, v(u(l0))+8)) = o
	if u(n) < u(l) {
		e = o
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	J = Fn29337(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto g
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = Fn29337(m, L, N+-24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
g:
	Q = *I(p.Add(a, v(u(l0))+8))
	q = Q | 2
	*I(p.Add(a, v(u(l0))+8)) = q
	e = q
	goto e
}
func Fn43565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, t, w, x, y, c, b, f, l, z, j, A, n, o, d i
	var g, B, k, C, D, q, r, e i
	s = m.G0
	h = s - 16
	m.G0 = h
	t = Fn43595(m, h+14, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12247(m, h+15, l1+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		e = c
		goto a
	}
	f = x ^ t
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	j = (b + -1) & f
c:
	A = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+j<<2)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		e = c
		goto a
	}
	d = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if f == g {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
d:
	if k != j {
		e = c
		goto a
	}
i:
	r = *I(p.Add(a, u(d)))
	if r != 0 {
		d = r
		goto f
	}
	e = c
a:
	m.G0 = h + 16
	return e
b:
	return 0
e:
	if u(f) < u(b) {
		j = f
		goto c
	}
	z = base.I32_rem_u_s(f, b)
	j = z
	goto c
g:
	C = Fn9463(m, d+8, l1, 16)
	a = m.M
	if C != 0 {
		q = 0
		goto j
	}
	D = Fn65735(m, d+24, l1+16)
	a = m.M
	q = D
j:
	if q == 0 {
		goto i
	}
	e = d
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto d
	}
	B = base.I32_rem_u_s(g, b)
	k = B
	goto d
}
func Fn44726(m *base.Module, l0 int32) int64 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, d, z, e, A, f, B, C i
	var D, E i
	var g, k, b, F, l, G, J, K, c, L, N j
	_ = s
	n = Fn44727(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(q)
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	s = 0
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8)))))
	k = 9223372036854775807
	b = g & k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8)))))
	if b == F&k {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+76))
	l = g + 1
	G = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), base.Ui64(b), base.Ui64(l|j(-9223372036854775807-1))))
	if G != b {
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+48))
	y = *I(p.Add(a, v(u(l0))+28))
	J = j(*U(p.Add(a, v(u(l0))+4)))
	K = base.I64_rem_u_s(b, J)
	d = x + y*base.I32_wrap_i64(K)
f:
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8)))))
	if c == -1 {
		goto b
	}
	L = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, d, i(0), 8))), base.Ui64(c), base.Ui64(j(-1))))
	if L != c {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+76))
	N = l & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, z, i(0), 8))), v(N))
	return c
a:
	return 0
d:
	C = Fn44727(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(E)
	return -1
e:
	f = Fn9143(m)
	a = m.M
	if f != 0 {
		goto g
	}
h:
	goto c
b:
	e = Fn9143(m)
	a = m.M
	if e != 0 {
		goto i
	}
j:
	goto f
i:
	A = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(A+28)), 0, 4))) = e
	goto j
g:
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = f
	goto h
}
func Fn44951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, h, t, w, x, y, c, b, f, l, z, j, A, n, o, d i
	var g, B, k, C, D, q, r, e i
	s = m.G0
	h = s - 16
	m.G0 = h
	t = Fn43595(m, h+14, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12247(m, h+15, l1+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == c {
		e = c
		goto a
	}
	f = x ^ t
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto e
	}
	j = (b + -1) & f
c:
	A = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A+j<<2)), 0, 4)))
	if n == 0 {
		e = c
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		e = c
		goto a
	}
	d = o
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if g == f {
		goto g
	}
	if 1 < u(l) {
		goto h
	}
	k = g & (b + -1)
d:
	if k != j {
		e = c
		goto a
	}
i:
	r = *I(p.Add(a, u(d)))
	if r != 0 {
		d = r
		goto f
	}
	e = c
a:
	m.G0 = h + 16
	return e
b:
	return 0
e:
	if u(f) < u(b) {
		j = f
		goto c
	}
	z = base.I32_rem_u_s(f, b)
	j = z
	goto c
g:
	C = Fn9463(m, d+8, l1, 16)
	a = m.M
	if C != 0 {
		q = 0
		goto j
	}
	D = Fn65735(m, d+24, l1+16)
	a = m.M
	q = D
j:
	if q == 0 {
		goto i
	}
	e = d
	goto a
h:
	if u(g) < u(b) {
		k = g
		goto d
	}
	B = base.I32_rem_u_s(g, b)
	k = B
	goto d
}
func Fn45044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, d, f, g, b, h, k, l, c, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G i
	var H, J j
	e = m.G0
	d = e - 32
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA32(m, u(l2), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA32(m, u(l2), 4, 8)))
	b = Fn9782(m, d+20, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA32(m, u(l3), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA32(m, u(l3), 4, 8)))
	c = Fn9782(m, d+8, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = Fn45045(m, l0, l1, b, c, l4, l5, l6, l7)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	B = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 11, 12))))
	if -1 < B {
		goto d
	}
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, C, D&2147483647)
	a = m.M
d:
	E = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
e:
	m.G0 = d + 32
	return o
a:
	return 0
b:
	x = i(m.ExcTag)
	J = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = i(*S(p.Add(a, base.MemoryEA32(m, u(b), 11, 12))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(J)
		m.ExcPending = 1
	}
	goto a
c:
	r = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = i(*S(p.Add(a, base.MemoryEA32(m, u(c), 11, 12))))
	if -1 < s {
		goto g
	}
	t = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, t, w&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	goto b
}
func Fn45489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var a, c, d, e, f, g, E, n, o, q, F, r, J, s, t, w i
	var h, x, y, z, G, A, K, B, C, j, H, D, k, l i
	_, _ = J, K
	if l2 != l1 {
		goto b
	}
	k = l1
	l = l1
a:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l
	*I(p.Add(b, u(l0))) = k
	return
b:
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = l1
	d = l2
	e = (l2 - l1) >> 2
c:
	f = i(u(e) >> 1)
	g = c + f<<2
	E = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(a) <= u(E) {
		goto d
	}
	j = g + 4
	H = d
	D = e + (f ^ -1)
e:
	if D != 0 {
		c = j
		d = H
		e = D
		goto c
	}
	k = j
	l = j
	goto a
d:
	if !(u(E) <= u(a)) {
		j = c
		H = g
		D = f
		goto e
	}
	if e == 1 {
		w = c
		goto f
	}
	n = c
	o = f
g:
	q = i(u(o) >> 1)
	F = n + q<<2
	r = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = base.B2i32(u(r) < u(a))
	if u(r) < u(a) {
		goto h
	}
	s = n
i:
	if u(r) < u(a) {
		goto j
	}
	t = q
k:
	if t != 0 {
		n = s
		o = t
		goto g
	}
	w = s
f:
	h = g + 4
	if d == h {
		k = w
		l = h
		goto a
	}
	x = h
	y = (d - h) >> 2
l:
	z = i(u(y) >> 1)
	G = x + z<<2
	A = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = base.B2i32(u(a) < u(A))
	if u(a) < u(A) {
		goto m
	}
	B = G + 4
n:
	if u(a) < u(A) {
		goto o
	}
	C = y + (z ^ -1)
p:
	if C != 0 {
		x = B
		y = C
		goto l
	}
	k = w
	l = B
	goto a
h:
	s = F + 4
	goto i
j:
	t = o + (q ^ -1)
	goto k
m:
	B = x
	goto n
o:
	C = z
	goto p
}
func Fn45913(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, q, r, s, t, w, x, y, d, b, z, A, e, B, f i
	var C, D, E, F i
	var g, k, c, G, l, J, K, L, N j
	_ = s
	n = Fn45914(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 2))) = h(q)
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	s = 0
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(0), 8)))))
	k = 9223372036854775807
	c = g & k
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(0), 8)))))
	if c == G&k {
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+76))
	l = g + 1
	J = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, w, i(0), 8))), base.Ui64(c), base.Ui64(l|j(-9223372036854775807-1))))
	if J != c {
		goto e
	}
	x = *I(p.Add(a, v(u(l0))+48))
	y = *I(p.Add(a, v(u(l0))+28))
	K = j(*U(p.Add(a, v(u(l0))+4)))
	L = base.I64_rem_u_s(c, K)
	d = x + y*base.I32_wrap_i64(L)
f:
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if b == -1 {
		goto b
	}
	z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(b), base.Ui32(i(-1))))
	if z != b {
		goto b
	}
	A = *I(p.Add(a, v(u(l0))+76))
	N = l & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, A, i(0), 8))), v(N))
	return b
a:
	return 0
d:
	D = Fn45914(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 65535
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(F)
	return -1
e:
	f = Fn9143(m)
	a = m.M
	if f != 0 {
		goto g
	}
h:
	goto c
b:
	e = Fn9143(m)
	a = m.M
	if e != 0 {
		goto i
	}
j:
	goto f
i:
	B = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = e
	goto j
g:
	C = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = f
	goto h
}
func Fn45916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, y, z, A, c, B, d, C i
	var e, D, E i
	var f, g, b, F, G, k, J, K, L, N j
	_ = r
	l = Fn45914(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(o)
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	r = 0
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, q, i(0), 8)))))
	g = 9223372036854775807
	b = f & g
	s = *I(p.Add(a, v(u(l0))+76))
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8)))))
	G = j(*U(p.Add(a, v(u(l0))+4)))
	if b != F&g+G {
		goto c
	}
	t = Fn45914(m, l0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		x = 65534
		*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))) = h(x)
		return l0
	}
a:
	return 0
d:
	E = *I(p.Add(a, v(u(l0))+92))
	N = k & 9223372036854775807
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, E, i(0), 8))), v(N))
	return l0
c:
	y = *I(p.Add(a, v(u(l0))+92))
	k = f + 1
	J = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, y, i(0), 8))), base.Ui64(b), base.Ui64(k|j(-9223372036854775807-1))))
	if J != b {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+48))
	A = *I(p.Add(a, v(u(l0))+28))
	K = j(*U(p.Add(a, v(u(l0))+4)))
	L = base.I64_rem_u_s(b, K)
f:
	c = -1
	B = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z+A*base.I32_wrap_i64(L), i(0), 4))), base.Ui32(c), base.Ui32(l1)))
	if B == c {
		goto d
	}
	d = Fn9143(m)
	a = m.M
	if d != 0 {
		goto g
	}
h:
	goto f
e:
	e = Fn9143(m)
	a = m.M
	if e != 0 {
		goto i
	}
j:
	goto b
g:
	C = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(C+28)), 0, 4))) = d
	goto h
i:
	D = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = e
	goto j
}
func Fn46537(m *base.Module) int32 {
	a := m.M
	var q, b, c, r, e, s, f, t, w, g, x, y, z, h, A, d i
	var B, C, D, l, n, E, F, G, H, J, o, K, L i
	var N j
	_, _ = H, K
	q = m.G0
	b = q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 10213084
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	c = Fn27255(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6944, 4)))
	if e == 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+8)) = e
c:
	*I(p.Add(a, v(u(c))+v(k[12]))) = b + 4
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17821152, 4)))
	f = Fn14662(m, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != 0 {
		goto d
	}
	g = 0
e:
	x = *I(p.Add(a, v(u(b))+12))
	y = Fn47839(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		o = 1
		goto f
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	if h == 0 {
		goto g
	}
	m.T0[h].(func(*base.Module))(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	d = 0
	B = Fn23894(m, d, d, d, 31536000)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+12))
	l = D + 776
	n = 0
	Fn15023(m, l, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15023(m, l, 1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = B
f:
	K = Fn20532(m, b+4)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 16
		return o
	}
b:
	return 0
a:
	G = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	H = Fn20532(m, b+4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto b
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	g = w
	goto e
}
func Fn46586(m *base.Module, l0 int32) {
	a := m.M
	var n, d, b, f, r, s, t, w, x, y, z, o, g, q, h, j i
	var A, l, B, c, C, D, E, e, F, G i
	_ = F
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385308, 4)))
	if n == 18385312 {
		goto a
	}
	d = n
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i))(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
d:
	w = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, x)
	a = m.M
f:
	y = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	Fn9058(m, z)
	a = m.M
g:
	Fn9018(m, b, 32)
	a = m.M
c:
	o = *I(p.Add(a, v(u(d))+4))
	if o == 0 {
		goto h
	}
	g = o
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		g = q
		goto i
	}
	l = g
j:
	if l != 18385312 {
		d = l
		goto b
	}
a:
	B = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18385312, 4)))
	if c == B {
		goto k
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46587(m, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46587(m, D)
	a = m.M
	Fn46609(m, c+16)
	a = m.M
	Fn9018(m, c, 44)
	a = m.M
k:
	E = 0
	e = *I(p.Add(a, k[22]))
	if e == E {
		goto l
	}
	F = 0
	*I(p.Add(a, k[23])) = e
	G = *I(p.Add(a, k[24]))
	Fn9018(m, e, G-e)
	a = m.M
l:
	return
e:
	return
h:
	h = d
m:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != A {
		h = j
		goto m
	}
	l = j
	goto j
}
func Fn46589(m *base.Module, l0 int32) {
	a := m.M
	var n, d, b, f, r, s, t, w, x, y, z, o, g, q, h, j i
	var A, l, B, c, C, D, E, e, F, G i
	_ = F
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385336, 4)))
	if n == 18385340 {
		goto a
	}
	d = n
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if b == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if f == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	m.T0[s].(func(*base.Module, i))(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
d:
	w = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, v(u(b))+12))
	Fn9058(m, x)
	a = m.M
f:
	y = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < y {
		goto g
	}
	z = *I(p.Add(a, u(b)))
	Fn9058(m, z)
	a = m.M
g:
	Fn9018(m, b, 32)
	a = m.M
c:
	o = *I(p.Add(a, v(u(d))+4))
	if o == 0 {
		goto h
	}
	g = o
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if q != 0 {
		g = q
		goto i
	}
	l = g
j:
	if l != 18385340 {
		d = l
		goto b
	}
a:
	B = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18385340, 4)))
	if c == B {
		goto k
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn46590(m, C)
	a = m.M
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn46590(m, D)
	a = m.M
	Fn46611(m, c+16)
	a = m.M
	Fn9018(m, c, 44)
	a = m.M
k:
	E = 0
	e = *I(p.Add(a, k[25]))
	if e == E {
		goto l
	}
	F = 0
	*I(p.Add(a, k[26])) = e
	G = *I(p.Add(a, k[27]))
	Fn9018(m, e, G-e)
	a = m.M
l:
	return
e:
	return
h:
	h = d
m:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != A {
		h = j
		goto m
	}
	l = j
	goto j
}
func Fn46627(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, n, r, o, k, s, l, G, H, t, J, q, w, K, x, b i
	var L, N, O, P, y, c, Q, R, T, U, z, d, V, W, X, Y i
	var A, e, Z, aa, ab, ac, B, f, ad, ae, af, ag, C, g, ah, ai i
	var aj, ak, D, h, al, am, an, ao, E, j, ap, aq, ar, as, at, au i
	var av, aw, ax, ay i
	F = m.G0
	n = F - 16
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11074352
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = l0 + 136
	r = n + 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if k == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
		if k == s {
			q = k
			w = o
		} else {
			l = s + -12
			for {
				G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+11)), 0, 1))))
				if -1 < G {
				} else {
					H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
					Fn9058(m, H)
					a = m.M
				}
				if l != k {
					l = l + -12
					continue
				}
				break
				break
			}
			t = *I(p.Add(a, u(r)))
			J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
			q = J
			w = t
		}
		*I(p.Add(a, v(u(o))+4)) = k
		K = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
		Fn9018(m, q, K-q)
		a = m.M
	}
	x = l0 + 124
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if b == 0 {
	} else {
		L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46651(m, x, L)
		a = m.M
		N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46651(m, x, N)
		a = m.M
		O = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
		if -1 < O {
		} else {
			P = *I(p.Add(a, v(u(b))+20))
			Fn9058(m, P)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	y = l0 + 112
	c = *I(p.Add(a, v(u(l0))+116))
	if c == 0 {
	} else {
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn46652(m, y, Q)
		a = m.M
		R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn46652(m, y, R)
		a = m.M
		T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < T {
		} else {
			U = *I(p.Add(a, v(u(c))+16))
			Fn9058(m, U)
			a = m.M
		}
		Fn9018(m, c, 32)
		a = m.M
	}
	z = l0 + 100
	d = *I(p.Add(a, v(u(l0))+104))
	if d == 0 {
	} else {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn46651(m, z, V)
		a = m.M
		W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		Fn46651(m, z, W)
		a = m.M
		X = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
		if -1 < X {
		} else {
			Y = *I(p.Add(a, v(u(d))+20))
			Fn9058(m, Y)
			a = m.M
		}
		Fn9018(m, d, 32)
		a = m.M
	}
	A = l0 + 88
	e = *I(p.Add(a, v(u(l0))+92))
	if e == 0 {
	} else {
		Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn46652(m, A, Z)
		a = m.M
		aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn46652(m, A, aa)
		a = m.M
		ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
		if -1 < ab {
		} else {
			ac = *I(p.Add(a, v(u(e))+16))
			Fn9058(m, ac)
			a = m.M
		}
		Fn9018(m, e, 32)
		a = m.M
	}
	B = l0 + 76
	f = *I(p.Add(a, v(u(l0))+80))
	if f == 0 {
	} else {
		ad = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn46651(m, B, ad)
		a = m.M
		ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
		Fn46651(m, B, ae)
		a = m.M
		af = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 31, 1))))
		if -1 < af {
		} else {
			ag = *I(p.Add(a, v(u(f))+20))
			Fn9058(m, ag)
			a = m.M
		}
		Fn9018(m, f, 32)
		a = m.M
	}
	C = l0 + 64
	g = *I(p.Add(a, v(u(l0))+68))
	if g == 0 {
	} else {
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		Fn46652(m, C, ah)
		a = m.M
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
		Fn46652(m, C, ai)
		a = m.M
		aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 27, 1))))
		if -1 < aj {
		} else {
			ak = *I(p.Add(a, v(u(g))+16))
			Fn9058(m, ak)
			a = m.M
		}
		Fn9018(m, g, 32)
		a = m.M
	}
	D = l0 + 52
	h = *I(p.Add(a, v(u(l0))+56))
	if h == 0 {
	} else {
		al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		Fn46651(m, D, al)
		a = m.M
		am = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
		Fn46651(m, D, am)
		a = m.M
		an = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 31, 1))))
		if -1 < an {
		} else {
			ao = *I(p.Add(a, v(u(h))+20))
			Fn9058(m, ao)
			a = m.M
		}
		Fn9018(m, h, 32)
		a = m.M
	}
	E = l0 + 40
	j = *I(p.Add(a, v(u(l0))+44))
	if j == 0 {
	} else {
		ap = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
		Fn46652(m, E, ap)
		a = m.M
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
		Fn46652(m, E, aq)
		a = m.M
		ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 27, 1))))
		if -1 < ar {
		} else {
			as = *I(p.Add(a, v(u(j))+16))
			Fn9058(m, as)
			a = m.M
		}
		Fn9018(m, j, 32)
		a = m.M
	}
	at = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < at {
	} else {
		au = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, au)
		a = m.M
	}
	av = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < av {
	} else {
		aw = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, aw)
		a = m.M
	}
	ax = i(*S(p.Add(a, v(u(l0))+15)))
	if -1 < ax {
	} else {
		ay = *I(p.Add(a, v(u(l0))+4))
		Fn9058(m, ay)
		a = m.M
	}
	m.G0 = n + 16
	return l0
}
func Fn46777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, l, n, o, q, r, s, c, b, t, w, x, y, z i
	var A, d, e, C, D, E, F, G, H, J, K, f i
	_, _, _, _ = j, y, C, F
	g = i(*B(p.Add(a, base.MemoryEA32(m, 0, 17818900, 17818901))))
	if g != 0 {
		goto c
	}
	h = *I(p.Add(a, k[28]))
	if h == -1 {
		goto c
	}
	j = Fn9639(m, 17902020, 1558957, 41)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *I(p.Add(a, base.MemoryEA32(m, 0, 17821152, 17821156)))
	q = Fn14662(m, l0, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(q), 24, 28)))
	c = *I(p.Add(a, base.MemoryEA32(m, u(s), 176, 180)))
	if c != 0 {
		goto d
	}
	return 1
a:
	return 0
d:
	b = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, k[29])))
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, k[28]))
	if x == -1 {
		goto b
	}
	y = Fn9639(m, 17902020, 1509866, 29)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, k[28]))
	if A == -1 {
		goto b
	}
	if b != 0 {
		goto e
	}
	d = 304564
f:
	if b != 0 {
		goto g
	}
	e = 10
h:
	C = Fn9639(m, 17902020, d, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, k[28]))
	if E == -1 {
		goto b
	}
	F = Fn9639(m, 17902020, 9359890, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn22860(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	if l1 != 1 {
		f = b
		goto i
	}
	J = Fn46675(m, l0, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = J
i:
	return f
e:
	d = 304506
	goto f
g:
	e = 12
	goto h
}
func Fn47856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, e, w, x, f, y, z, A i
	var B, C, b, D, E, F, G, H, J, K, g, L, N, O, P, Q i
	var R, S, T, U, h, V, W, d i
	var X j
	_, _ = T, V
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47857(m, o, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	e = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn51272(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn51702(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn47146(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		h = 1
		goto e
	}
	J = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+-48)), 0, 4)))
	g = l1 + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn51878(m, O, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = Q
e:
	V = Fn47150(m, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	S = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn47150(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn47879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, c, n, o, q, r, s, t, e, w, x, f, y, z, A i
	var B, C, b, D, E, F, G, H, J, K, L, g, N, O, P, Q i
	var R, S, T, U, V, h, W, X, d i
	var Y j
	_, _ = U, W
	k = 0
	l = m.G0
	c = l - 256
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18385924, 4)))
	if 3 < n {
		goto d
	}
	o = Fn47844(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn47880(m, o, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = k
c:
	m.G0 = c + 256
	return d
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-48)), 0, 4)))
	e = l1 + t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 32, 4)))
	f = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	B = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		d = 1
		goto c
	}
	b = Fn47148(m, c+8, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn48388(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn47144(m, b, E+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn47146(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		h = 1
		goto e
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-48)), 0, 4)))
	g = l1 + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn51878(m, P, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	h = R
e:
	W = Fn47150(m, b)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		d = h
		goto c
	}
a:
	return 0
b:
	T = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = Fn47150(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto a
}
func Fn48572(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var f, d, b, g, c, h, e, k, l, n, o, q, r, s, t, w i
	var x, y i
	var z, A, B j
	f = m.G0
	d = f - 16
	m.G0 = d
	b = Fn9013(m, 40, 9685386)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	c = Fn11138(m, d+4, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l0
	*J(p.Add(a, v(u(b))+4)) = 8589934593
	*I(p.Add(a, u(b))) = 11027476
	e = b + 24
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if k < 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 16043876
	z = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = l
a:
	m.G0 = d + 16
	return b
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 16043876
	x = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < x {
		goto a
	}
	y = *I(p.Add(a, u(c)))
	Fn9058(m, y)
	a = m.M
	goto a
c:
	w = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9016(m, b)
	a = m.M
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	goto b
d:
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+4))
	Fn16351(m, e, n, o)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, u(c)))
	Fn9058(m, t)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto c
}
func Fn49264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, d, q, r, s, c, t, w, x, y, z, e, A i
	var B, C, D, f, g, E, F, h, G, H, K, k, L i
	var N, O j
	_ = E
	l = m.G0
	b = l - 1072
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	d = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	N = m.T0[B].(func(*base.Module, i) j)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	if z < 0 {
		goto b
	}
	f = l0 + 8
c:
	*I(p.Add(a, v(u(b))+4)) = f
	if x < 0 {
		goto d
	}
	g = c
e:
	*I(p.Add(a, u(b))) = g
	E = Fn9424(m, b+48, 53378, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn11138(m, b+36, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < H {
		goto f
	}
	K = *I(p.Add(a, u(l1)))
	Fn9058(m, K)
	a = m.M
f:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l1))) = O
	k = 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4))) = L
	m.G0 = b + 1072
	return
a:
	return
b:
	f = y
	goto c
d:
	g = w
	goto e
}
func Fn50092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, d, q, r, s, c, t, w, x, y, z, e, A i
	var B, C, D, f, g, E, F, h, G, H, K, k, L i
	var N, O j
	_ = E
	l = m.G0
	b = l - 1072
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	d = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	c = m.T0[s].(func(*base.Module, i) i)(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	N = m.T0[B].(func(*base.Module, i) j)(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = N
	if z < 0 {
		goto b
	}
	f = l0 + 8
c:
	*I(p.Add(a, v(u(b))+4)) = f
	if x < 0 {
		goto d
	}
	g = c
e:
	*I(p.Add(a, u(b))) = g
	E = Fn9424(m, b+48, 53318, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn11138(m, b+36, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < H {
		goto f
	}
	K = *I(p.Add(a, u(l1)))
	Fn9058(m, K)
	a = m.M
f:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l1))) = O
	k = 8
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4))) = L
	m.G0 = b + 1072
	return
a:
	return
b:
	f = y
	goto c
d:
	g = w
	goto e
}
func Fn51502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, d, o, q, r, s, e, t, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var K, L, N, O j
	_ = B
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	K = Fn47993(m, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn51879(m, l0, g, K)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	L = m.T0[q].(func(*base.Module, i) j)(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+8)) = u(L)
	Fn47992(m, b+4, l1, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = l0 + 12
	t = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, w)
	a = m.M
c:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = N
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = x
	Fn47992(m, b+4, l1, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 88, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l0, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < G {
		goto b
	}
	H = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, H)
	a = m.M
b:
	m.G0 = b + 16
	return c
a:
	return 0
d:
	D = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < E {
		goto e
	}
	F = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, F)
	a = m.M
e:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto a
}
func Fn52007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, c, T, V, y, W, z, X, n, Y, o, l, Z, d, A, e i
	var C, D, aa, ab, E, ac, ad, ae, F, q, af, r, G, s, K, ag i
	var t, L, w, ah, ai, aj, f i
	var ak, g, N, O, P, x, Q, R j
	_, _ = ab, ac
	S = m.G0
	c = S - 576
	m.G0 = c
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18398240), 4)))))
	if T == -1 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 22515
	*I(p.Add(a, v(u(c))+16)) = c + 48
	Fn7918(m, 18398240, c+16, 22516)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14844168, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if l0 == W {
		f = y
		goto a
	}
	if u(l0+-2048) < 4294965249 {
		f = 0
		goto a
	}
	z = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 23988284, 4)))
	n = Fn65229(m, X, l0, z, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if l1&16 == 0 {
		f = n
		goto a
	}
	if n != 0 {
		f = n
		goto a
	}
	o = 0
	l = c + 48
	Z = m.G0
	d = Z - 16
	m.G0 = d
	A = *I(p.Add(a, k[30]))
	if A == o {
		goto e
	}
	e = o
f:
	C = l + e
	if e == 511 {
		goto g
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(A+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(D)
	if D != 0 {
		e = e + 1
		goto f
	}
c:
	E = Fn52068(m, l, l, 0)
	a = m.M
	m.G0 = d + 16
	ac = 0
	ad = i(*H(p.Add(a, k[31])))
	*H(p.Add(a, base.MemoryEA(m, v(u(E+8)), 0, 2))) = h(ad)
	ak = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ak
	ae = 35
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(ae)
	g = base.I64_extend_i32_u(l0)
	F = 16
	q = c + F | 1
	af = m.G0
	r = af - F
	m.G0 = r
	if !(-1 < g) {
	}
	G = Fn65655(m, r+15, g)
	a = m.M
	s = q + G
	if G&1 != 0 {
		goto h
	}
	t = s
	P = g
i:
	if u(t) <= u(q) {
		goto j
	}
	L = t
	x = P
k:
	w = L + -2
	Q = 100
	R = base.I64_div_u_s(x, Q)
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(x-R*Q)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(ah)
	if u(q) < u(w) {
		L = w
		x = R
		goto k
	}
j:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(ai)
	m.G0 = r + 16
	*I(p.Add(a, v(u(c))+4)) = c + 48
	*I(p.Add(a, u(c))) = c + 16
	Fn52178(m, 22, 0, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	f = o
a:
	m.G0 = c + 576
	return f
b:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 0
	*I(p.Add(a, v(u(d))+4)) = 1089362
	*I(p.Add(a, u(d))) = 1089853
	ab = Fn52296(m, l, 388203, d)
	a = m.M
	goto c
g:
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aa)
	goto c
h:
	K = s + -1
	N = 10
	O = base.I64_div_u_s(g, N)
	ag = base.I32_wrap_i64(g-O*N) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(ag)
	t = K
	P = O
	goto i
}
func Fn52062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, j, w, c, x, k, y, l, d, z, A, C, D, E, F i
	var e, G, n, o, H, q, J, K, L, N, r, f, g, s, h i
	t = m.G0
	b = t - 16
	m.G0 = b
	j = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	c = m.T0[w].(func(*base.Module, i, i, i) i)(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = c & 2147483647
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	l = base.I32_rem_u_s(k, y)
	d = Fn52052(m, l0, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		h = j
		goto b
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if A != 0 {
		goto c
	}
	C = Fn52058(m, l0, d, l, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		h = j
		goto b
	}
c:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	F = *I(p.Add(a, v(u(l0))+84))
	e = 255
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c&e)), 11140576, 1))))
	n = 24
	o = 8
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>(uint(o)%32))&e)), 11140576, 1))))
	q = 16
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(c)>>(uint(q)%32))&e)), 11140576, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>(uint(n)%32)))), 11140576, 1))))
	L = Fn52060(m, d, E, F, G<<(uint(n)%32)|H<<(uint(q)%32)|J<<(uint(o)%32)|K|1, l2, l3, b+4, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		f = 0
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), u(r))
	f = r
d:
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), u(g))
	if f != 0 {
		goto e
	}
	s = g
f:
	h = s
b:
	m.G0 = b + 16
	return h
a:
	return 0
e:
	s = f + 16
	goto f
}
func Fn52368(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var c, f, g, h, k, l, n j
	var o, q, r, s, t, w, x, d, e, y, z, A, C i
	c = l2
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	switch o&127 + -2 {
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
	case 7, 14:
		goto j
	case 8:
		goto k
	default:
	case 10:
		goto l
	case 11, 12, 13:
		goto m
	}
b:
	return
k:
	e = base.I32_wrap_i64(c)
	if e == 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn9058(m, y)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18401536, 4)))
	A = Fn52209(m, z, e, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = A
	goto b
j:
	d = base.I32_wrap_i64(c)
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	return
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
	return
i:
	n = Fn52375(m, c, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	return
h:
	l = Fn52374(m, c, l0, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = l
	return
g:
	k = Fn52375(m, c&4294967295, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(k)
	return
f:
	h = Fn52374(m, base.I64_extend32_s(c), l0, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(h)
	return
e:
	g = Fn52375(m, c&4294967295, l0, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(g)
	return
l:
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(c)
	return
d:
	f = Fn52374(m, base.I64_extend32_s(c), l0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(f)
	return
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(base.B2i32(c != 0))
	return
a:
	return
}
func Fn52877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, f, g, h, j, k, d, l, n, o, q, r, s i
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	c = Fn52177(m, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	g = Fn9427(m, b+24, c, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= -1 {
		goto e
	}
	switch l1 + -1 {
	case 0, 2:
		goto f
	case 1:
		goto g
	default:
		d = 0
	}
h:
	l = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, u(b))) = l
	Fn25222(m, l0, d, l2, 197209, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, o)
	a = m.M
	if l1 == 3 {
		goto i
	}
e:
	m.G0 = b + 32
	return
a:
	return
i:
	Fn58989(m, 0, 518332, 24236)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 205284, 518332, 24173)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 207020, 518332, 24170)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = l1
	goto h
g:
	j = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+16)) = j
	Fn52179(m, l2, 202486, 0, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn53028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, g, h, j, k, l, n, o, q, r, F, G, J, s, t i
	var w, b, c, d, e, K, L, N, O, x, y, P, Q, R, S, T i
	var U, V, W, X, Y, f, Z, z, A, C i
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 1))))
	if E&2 == 0 {
		goto c
	}
	g = l1
	h = l2
	j = 6
d:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if k != l {
		goto e
	}
	n = 1
	o = j + -1
	if o != 0 {
		g = g + n
		h = h + n
		j = o
		goto d
	}
	q = 0
f:
	return q
c:
	r = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 160, 4)))
	G = *I(p.Add(a, u(r)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 444, 4)))
	s = F + J*112
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if t == 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	b = w
	c = l1
	d = l2
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 168, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if 3 < u(N+-249) {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 4)))
	y = 2
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i, i, i) i)(m, x, c+y, P, d+y, Q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	f = T
i:
	if f == 0 {
		goto j
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+18)), 0, 1))))
	if Z&128 != 0 {
		goto k
	}
	z = f
l:
	return z
e:
	q = k - l
	goto f
a:
	return 0
h:
	V = *I(p.Add(a, u(e)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 200, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i) i)(m, e, c, d)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		f = X
		goto i
	}
b:
	return 0
j:
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+14)), 0, 2))))
	C = b + 24
	if C != w+t*24 {
		b = C
		c = c + A
		d = d + A
		goto g
	}
	goto a
k:
	z = 0 - f
	goto l
}
func Fn53035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, y, l, r, z, A, C, o, d, g, D, E, F, c, s, e i
	var t, w i
	var f, n, k, x j
	q = m.G0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	l = *I(p.Add(a, v(u(l3))+4))
	r = y - l
	if l2 == 0 {
		goto b
	}
	if u(r) < 736 {
		goto c
	}
	*I(p.Add(a, v(u(l3))+4)) = l + 736
	o = l
d:
	if o != 0 {
		d = Fn52816(m, o, l0, l1)
		a = m.M
		f = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 664, 8))) = f
		*J(p.Add(a, v(u(d))+628)) = f
		g = 0
		*H(p.Add(a, v(u(d))+624)) = h(g)
		*I(p.Add(a, v(u(d))+580)) = g
		*J(p.Add(a, v(u(d))+572)) = f
		*I(p.Add(a, v(u(d))+564)) = g
		*B(p.Add(a, v(u(d))+548)) = b(g)
		*J(p.Add(a, v(u(d))+540)) = 1095216660480
		*B(p.Add(a, v(u(d))+536)) = b(g)
		*J(p.Add(a, v(u(d))+504)) = f
		*J(p.Add(a, v(u(d))+476)) = f
		*I(p.Add(a, u(d))) = 11169988
		*I(p.Add(a, v(u(d))+552)) = 11170788
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 684, 4))) = 11170936
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 728, 4))) = g
		*J(p.Add(a, v(u(d))+720)) = f
		*J(p.Add(a, base.MemoryEA(m, v(u(d+672)), 0, 8))) = f
		*I(p.Add(a, v(u(d))+556)) = d
		*I(p.Add(a, v(u(d))+472)) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(d+700)), 0, 8))) = f
		*J(p.Add(a, v(u(d))+692)) = f
		*J(p.Add(a, v(u(d))+528)) = 40525816760861830
		*I(p.Add(a, v(u(d))+512)) = g
		return d
	}
e:
	return 0
b:
	if u(r) < 552 {
		goto f
	}
	*I(p.Add(a, v(u(l3))+4)) = l + 552
	c = l
g:
	if c == 0 {
		goto e
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = n
	s = 0
	*I(p.Add(a, v(u(c))+8)) = s
	*I(p.Add(a, v(u(c))+4)) = l1
	*I(p.Add(a, u(c))) = 9958364
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = n
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = n
	base.MemoryFill(m, c+80, i(0), i(36))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 4))) = e
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8))) = k
	*I(p.Add(a, v(u(c))+280)) = 8
	*J(p.Add(a, v(u(c))+272)) = 274877907008
	*B(p.Add(a, v(u(c))+264)) = b(e)
	*I(p.Add(a, v(u(c))+260)) = e
	*B(p.Add(a, v(u(c))+257)) = b(e)
	*I(p.Add(a, v(u(c))+248)) = e
	*I(p.Add(a, v(u(c))+240)) = e
	*I(p.Add(a, v(u(c))+220)) = e
	*J(p.Add(a, v(u(c))+144)) = -4616189618054758400
	*J(p.Add(a, v(u(c))+284)) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(c+292)), 0, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = e
	*J(p.Add(a, v(u(c))+392)) = k
	*I(p.Add(a, v(u(c))+384)) = e
	*I(p.Add(a, v(u(c))+368)) = e
	*J(p.Add(a, v(u(c))+360)) = k
	*I(p.Add(a, v(u(c))+304)) = 64
	base.MemoryFill(m, c+312, i(0), i(44))
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 468, 4))) = t
	*B(p.Add(a, v(u(c))+464)) = b(t)
	*J(p.Add(a, v(u(c))+456)) = 2
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 1))) = b(w)
	*J(p.Add(a, v(u(c))+540)) = 1095216660480
	*B(p.Add(a, v(u(c))+536)) = b(w)
	*J(p.Add(a, v(u(c))+528)) = 40526366518772886
	x = 0
	*J(p.Add(a, v(u(c))+504)) = x
	*J(p.Add(a, v(u(c))+476)) = x
	*I(p.Add(a, u(c))) = 11149676
	*I(p.Add(a, v(u(c))+472)) = c
	return c
c:
	z = Fn52150(m, l3, 736)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		o = z
		goto d
	}
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	D = Fn52150(m, l3, 552)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		c = D
		goto g
	}
	m.ExcPending = 0
	m.G0 = q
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
func Fn53294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, g, F, l, G, n, K, d, o, L, q, r, s, t, N i
	var w, k, x, O, e, P, Q, y, f, z, A, C, D, R i
	var S, T j
	E = m.G0
	c = E - 48
	m.G0 = c
	g = Fn53374(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 1180
	*I(p.Add(a, v(u(c))+40)) = 509650
	S = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = S
	l = g + 128
	Fn58611(m, l, 0, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = Fn53755(m, l2, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 128
	d = c + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))))
	q = i(u(o)>>6) & 15
	if q != 0 {
		goto b
	}
	r = 16384
c:
	s = r & 130560
	t = L<<16&-131072 | s
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = i(u(o)>>1) & 15
	if w != 0 {
		goto d
	}
	k = t & 16645632
	x = s
e:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(k)
	O = i(u(k) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+30)), 0, 1))) = b(O)
	*I(p.Add(a, u(d))) = x | N&-131072
	e = 0
	*I(p.Add(a, v(u(c))+36)) = e
	*I(p.Add(a, v(u(c))+32)) = l0
	*I(p.Add(a, v(u(c))+44)) = 204
	*I(p.Add(a, v(u(c))+40)) = 509650
	T = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = T
	P = Fn53750(m, c+32, d, 4, e, e, c+8, l2, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 46, 4)))
	z = 24
	A = 65280
	C = 8
	D = f<<(uint(z)%32) | f&A<<(uint(C)%32) | (i(u(f)>>(uint(C)%32))&A | i(u(f)>>(uint(z)%32))) + l1
	Fn57541(m, y+46, D, 4, l2)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*I(p.Add(a, v(u(g))+92)) = D
		m.G0 = c + 48
		return
	}
a:
	return
b:
	r = i(512) << (uint(q) % 32)
	goto c
d:
	k = t | 131072
	x = i(512) << (uint(w) % 32) & 130048
	goto e
}
func Fn53587(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, e, h, k, l, n, o, d, q, b, r, s, f, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	var O j
	_, _, _, _, _, _, _, _ = r, w, y, A, D, F, J, L
	g = m.G0
	c = g - 160
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e == 0 {
		goto b
	}
	h = Fn9471(m, e, l1)
	a = m.M
	if h == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = Fn53467(m, k, l, e, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n == 10 {
		goto b
	}
	d = Fn52838(m, c+8, 2, 12212)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150336
	b = d + 4
	r = Fn9639(m, b, 1497052, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+16))
	t = Fn9478(m, f)
	a = m.M
	w = Fn9639(m, b, f, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, b, 253460, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, b, 1498851, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn9478(m, l1)
	a = m.M
	D = Fn9639(m, b, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9639(m, b, 1507706, 9)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	L = Fn59015(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
b:
	m.G0 = c + 160
	return
c:
	return
a:
	H = i(m.ExcTag)
	O = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	J = Fn59015(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(O)
		m.ExcPending = 1
	}
	goto c
}
func Fn54055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, q, r, s, t, w, x, d, y, z, e, f, A, b i
	var B, C, g, D, c, E, F, G, H, h, J, K, L, N, O, j i
	var P, k i
	l = m.G0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = *I(p.Add(a, v(u(l0))+4))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	x = *I(p.Add(a, v(u(l1))+72))
	d = Fn58296(m, 2, o, q, r, s, t, w, x, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+12)) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
	if e == f {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = e
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+B*20)), 8, 4)))
	if C == -1 {
		goto f
	}
	g = b + 4
	if g == f {
		goto b
	}
	b = g
	goto e
d:
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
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
b:
	c = *I(p.Add(a, v(u(l1))+20))
	if c == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l1))+20))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 28, 4)))
	m.T0[K].(func(*base.Module, i))(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *I(p.Add(a, v(u(l1))+76))
	if N == -1 {
		goto g
	}
	O = *I(p.Add(a, v(u(l0))+12))
	j = Fn55161(m, l1, O, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if j != 10 {
		k = j
		goto h
	}
g:
	k = 10
h:
	return k
f:
	D = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 304, 4))) = 0
	return 49
}
func Fn54123(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, g, h, k, d, l, n, o, q, r, e, s, t, w i
	var x, y, z, A, B, C, D i
	var E j
	_, _, _ = x, A, C
	f = m.G0
	b = f - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(b))+12)) = c
	base.MemoryFill(m, b+16, i(0), i(40))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, v(u(c))+184)) = b + 12
	*I(p.Add(a, v(u(b))+56)) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if k < 0 {
		goto d
	}
	d = l2
e:
	l = Fn54125(m, d, 0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	Fn58989(m, 0, 517148, 6860)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = Fn46843(m, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	m.G0 = b + 64
	return
a:
	z = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn46843(m, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
c:
	return
d:
	d = h
	goto e
f:
	q = Fn46979(m, c, l1, b+60)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+60))
	if q|base.B2i32(e == 0) != 1 {
		goto h
	}
	Fn58989(m, 0, 517148, 6865)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto g
h:
	Fn54126(m, e, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(b))+60))
	x = Fn46989(m, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn54160(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn54161(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn54610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, c, o, q, r, s, f, t, g, w, k, l, x, y, h i
	var d, z j
	e = 0
	n = m.G0
	c = n - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(e)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+21)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = e
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*J(p.Add(a, v(u(c))+8)) = d
	o = Fn18096(m, l3, l0, l1, c+8, 4160)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn43879(m, l2, l0, l1, c+8, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+8))
	if g == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+12)) = g
	w = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, g, w-g)
	a = m.M
c:
	k = 0
	if o == k {
		h = k
		goto b
	}
	l = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 1))))
	if x != l {
		h = l
		goto b
	}
	y = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = y
	h = 0
b:
	m.G0 = c + 64
	return h
a:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn9018(m, f, t-f)
	a = m.M
d:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
}
func Fn54682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, k, e, l, n, c, o, q, f, r, s, t, w, x i
	var y i
	var z, A, B, g, C, D, E j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = Fn9012(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn8057(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn9012(m, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+4)) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	g = 0
	*J(p.Add(a, v(u(l1))+8)) = g
	*J(p.Add(a, v(u(c))+12)) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = g
	*J(p.Add(a, v(u(c))+20)) = C
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = q
	*I(p.Add(a, v(u(b))+12)) = 0
	f = Fn9533(m, l0, 0, 23233, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f != 0 {
		goto f
	}
	m.G0 = b + 16
	return l0
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 4)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+12, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
c:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn54687(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
f:
	Fn8001(m, f, 476932)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn54798(m *base.Module, l0 int32) {
	a := m.M
	var h, w, e, b, x, y, j, z, A, k, l, B, n, C, f, c i
	var D, E, o, F, G, q, r, H, d, s, J, g, t, K, L, N i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if w == 0 {
		goto c
	}
	e = h
	b = 0
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	j = x + y*b
	if b != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if z != 0 {
		goto f
	}
e:
	Fn54799(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = b + 1
	l = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(k) < u(B) {
		e = l
		b = k
		goto d
	}
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if C == 0 {
		goto g
	}
	f = n
	c = 0
h:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	o = D + E*c
	if c != 0 {
		goto i
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if F != 0 {
		goto j
	}
i:
	Fn54799(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = c + 1
	r = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if u(q) < u(H) {
		f = r
		c = q
		goto h
	}
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn59059(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	g = s
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	Fn59057(m, d, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		g = t
		goto k
	}
b:
	return
f:
	Fn58989(m, 204486, 505868, 5206)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn58989(m, 204486, 505868, 5220)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, h, r, s, t, f, w, x, y, z, A, l, C, D, g i
	var E, n, o, e, F, G, H, J, K, L, N, O, c i
	var P j
	_, _, _ = G, K, N
	q = m.G0
	d = q - 160
	m.G0 = d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(s)
	f = 1317
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if w == 8 {
		c = f
		goto b
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if x == 9 {
		c = f
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	if z == 5 {
		c = f
		goto b
	}
	A = i(*B(p.Add(a, u(l2))))
	if A != 1 {
		c = 0
		goto b
	}
	l = 0
	C = *I(p.Add(a, k[33]))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l1 == 0 {
		c = l
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	n = E + 1
	*I(p.Add(a, u(g))) = n
	if n != 12 {
		c = l
		goto b
	}
	o = 0
	*I(p.Add(a, u(g))) = o
	e = Fn52838(m, d+8, 3, 11847)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	G = Fn9639(m, e+4, 332987, 47)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	N = Fn59015(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = o
b:
	m.G0 = d + 160
	return c
a:
	return 0
c:
	J = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	K = Fn59015(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
}
func Fn55323(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, f, o, q, c, r, s, g, h, t, w, x, y i
	var z, A, d, B, e i
	var C j
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l == 10 {
		goto d
	}
	Fn58989(m, 795220, 509275, 456)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 16
	return e
e:
	*I(p.Add(a, v(u(l0))+52)) = 0
	B = *I(p.Add(a, v(u(l0))+8))
	e = B
	goto b
f:
	x = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = 1502
	*I(p.Add(a, v(u(l0))+52)) = 0
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, v(u(l0))+24))
	if z == A {
		goto g
	}
	d = 10
h:
	*I(p.Add(a, v(u(l0))+8)) = d
	e = d
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	c = m.T0[q].(func(*base.Module, i) i)(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c == 1502 {
		goto f
	}
	if c != 10 {
		e = c
		goto b
	}
	Fn55312(m, l0+20, l0+52)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+24))
	h = *I(p.Add(a, v(u(l0))+20))
	C = *J(p.Add(a, v(u(l0))+32))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = C
	Fn55316(m, h, g, b+8, (g-h)>>2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto e
c:
	return 0
g:
	d = y
	goto h
}
func Fn55487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, g, n, o, h, q, r, b, s, d, t, w, x i
	var y, e, z, A, B, C, D, E, F, f, G, H, J, K, L, N i
	var O i
	_, _, _, _, _, _ = t, A, C, H, K, N
	j = m.G0
	c = j - 160
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if l < 0 {
		goto c
	}
	g = l0
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if o < 0 {
		goto e
	}
	h = l1
f:
	q = Fn9225(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	b = Fn52838(m, c, 1, 11976)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = 86
	*I(p.Add(a, v(u(b))+152)) = 513028
	*I(p.Add(a, u(b))) = 11200404
	d = b + 4
	t = Fn9639(m, d, 1541213, 26)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	y = i(*S(p.Add(a, v(u(l0))+11)))
	if y < 0 {
		goto h
	}
	e = l0
i:
	z = Fn9478(m, e)
	a = m.M
	A = Fn9639(m, d, e, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn9639(m, d, 1540135, 5)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *I(p.Add(a, u(l1)))
	F = i(*S(p.Add(a, v(u(l1))+11)))
	if F < 0 {
		goto j
	}
	f = l1
k:
	G = Fn9478(m, f)
	a = m.M
	H = Fn9639(m, d, f, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	N = Fn59017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = c + 160
	return
c:
	g = k
	goto d
e:
	h = n
	goto f
a:
	return
b:
	m.ExcPending = 0
	m.G0 = c
	K = Fn59017(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = x
	goto i
j:
	f = E
	goto k
}
func Fn55537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, j, f, c, d, e, g, h, n, o, q, r, s, y, z i
	var k, A, t, B, C, D, E, F, w, G, l i
	x = m.G0
	b = x - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l2
	if l1 != 0 {
		goto c
	}
	r = 100
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = r
	s = Fn55535(m, l0, l2, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if s != 0 {
		l = s
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18516952, 4)))
	k = Fn55538(m, z, b+16, b+20, b+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	if k != 0 {
		goto e
	}
	*I(p.Add(a, u(b))) = 6960
	t = 1037
	Fn52178(m, t, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = t
b:
	m.G0 = b + 32
	return l
c:
	j = b + 20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = 24
	d = 65280
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = f<<(uint(c)%32) | f&d<<(uint(e)%32) | (i(u(f)>>(uint(e)%32))&d | i(u(f)>>(uint(c)%32)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = g<<(uint(c)%32) | g&d<<(uint(e)%32) | (i(u(g)>>(uint(e)%32))&d | i(u(g)>>(uint(c)%32)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4))) = h<<(uint(c)%32) | h&d<<(uint(e)%32) | (i(u(h)>>(uint(e)%32))&d | i(u(h)>>(uint(c)%32)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = 100
	if u(n) < u(o) {
		goto f
	}
	q = o
g:
	r = q
	goto d
f:
	q = n
	goto g
a:
	return 0
e:
	C = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+C<<2)), 0, 4))) = k
	D = *I(p.Add(a, v(u(b))+16))
	if D != 1 {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = E + 1
i:
	w = *I(p.Add(a, u(l3)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 168, 4)))
	*I(p.Add(a, v(u(w))+168)) = G + 1
	l = 0
	goto b
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = F + 1
	goto i
}
func Fn55560(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, k, l, e, n, o, d, q, c, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P j
	_, _, _, _, _, _, _, _ = r, w, y, B, D, G, K, N
	f = m.G0
	b = f - 160
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6772, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k == 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = l1 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = e
	Fn44266(m, b, l0+44, e, 9958345, b+156, b+155)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = l
	d = Fn52838(m, b, 3, 13459)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150376
	c = d + 4
	r = Fn9639(m, c, 1536198, 35)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = Fn8119(m, c, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, c, 1536255, 9)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+8))
	B = Fn8119(m, c, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9639(m, c, 1536189, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, u(l1)))
	G = Fn8119(m, c, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	N = Fn59015(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	m.G0 = b + 160
	return
b:
	return
a:
	J = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto b
}
func Fn55574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, h, r, s, t, w, x, d, y, z, A, l, C, n i
	var f, D, E, F, G, H, J, K, L, N, O, P, Q, R, S, o i
	var T, U, g i
	var V j
	_, _, _ = E, H, K
	q = m.G0
	e = q - 160
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 6744, 4)))
	s = *I(p.Add(a, v(u(h))+v(k[34])))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(r != s))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 38, 1))))
	d = Fn55555(m, h, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = d
	if l1 == 0 {
		g = d
		goto b
	}
	if d != 0 {
		g = d
		goto b
	}
	A = i(*B(p.Add(a, u(l2))))
	if A&255 == 0 {
		g = d
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = C + 1
	*I(p.Add(a, u(l))) = n
	if n != 12 {
		goto c
	}
	*I(p.Add(a, u(l))) = 0
	f = Fn52838(m, e+8, 3, 11975)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	E = Fn9639(m, f+4, 1533513, 42)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	K = Fn59015(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, v(u(c))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	o = Fn55703(m, O, Q, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = o
	g = o
b:
	m.G0 = e + 160
	return g
a:
	return 0
d:
	G = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	H = Fn59015(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn55578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, n, e, o, q, r, s, f, t, d, g, h, c, w, x i
	var y, z, A, C, D i
	var E j
	_ = C
	l = m.G0
	b = l - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1865
	*I(p.Add(a, v(u(b))+8)) = 514833
	E = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = E
	Fn52839(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = e
	if l4 == e {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4)))
	if o != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+v(k[35]))) = l4
d:
	q = *I(p.Add(a, v(u(l0))+v(k[36])))
	if q == 0 {
		c = l4
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+v(k[37])))
	*I(p.Add(a, v(u(l0))+v(k[37]))) = r + 1
	c = l4
a:
	w = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(w))
	x = base.AtomicLoad32_8u(m, l0, i(28))
	if x != 1 {
		goto e
	}
	y = 0
	base.AtomicStore32_8(m, l0, i(28), y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn57688(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = D + 1
e:
	m.G0 = b + 16
	return c
b:
	return 0
c:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 38, 1))))
	f = Fn55555(m, l0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6748, 4)))
	if g == d {
		c = d
		goto a
	}
	if l2 != g {
		c = d
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+v(k[37])))
	*I(p.Add(a, u(l5))) = h
	if l3 == 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6756, 4))) = 1815
	*I(p.Add(a, v(u(l0))+v(k[37]))) = h + 1
	c = d
	goto a
}
func Fn55686(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, f, g, b, h, k, w, x, c, d, l, e, n, o, y, z i
	var q, A, r i
	var B, s j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if t == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8))) = 0
		f = 0
		*I(p.Add(a, v(u(l0))+340)) = f
		*I(p.Add(a, v(u(l0))+348)) = f
		return 1815
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4))) = 512
	*I(p.Add(a, v(u(l0))+340)) = 2048
	g = *I(p.Add(a, v(u(l0))+76))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	B = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(h)+3072) <= v(B) {
		c = b
		d = h
		goto b
	}
	k = Fn59052(m, g, 3072)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	c = k
	d = x
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d + 3072
	l = c + d
	base.MemoryFill(m, l, i(0), i(3072))
	e = (l + 511) & -512
	*I(p.Add(a, v(u(l0))+336)) = e
	n = *I(p.Add(a, v(u(l0))+340))
	*I(p.Add(a, v(u(l0))+344)) = e + n
	o = Fn55112(m, l0+288, e, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8))) = 0
	return o
a:
	return 0
c:
	z = *I(p.Add(a, v(u(l0))+292))
	s = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 8))) = s
	if 65535 < v(s) {
		r = 0
		goto d
	}
	q = 0
	Fn52178(m, 1815, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = 786691
d:
	return r
}
func Fn55739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, d, k, e, l, n, c, o, q, f, r, s, t, w, x i
	var y i
	var z, A, B, g, C, D, E j
	h = m.G0
	b = h - 16
	m.G0 = b
	d = Fn9012(m, 4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn8057(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	c = Fn9012(m, 36)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+4)) = A
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	g = 0
	*J(p.Add(a, v(u(l1))+8)) = g
	*J(p.Add(a, v(u(c))+12)) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = g
	*J(p.Add(a, v(u(c))+20)) = C
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = q
	*I(p.Add(a, v(u(b))+12)) = 0
	f = Fn9533(m, l0, 0, 23496, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if f != 0 {
		goto f
	}
	m.G0 = b + 16
	return l0
e:
	n = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, d, 4)
	a = m.M
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn53170(m, b+12, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
c:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn55744(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto b
f:
	Fn8001(m, f, 476932)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn55805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, l, e, f, n, g, o, q, r, h, s, t, w, j i
	var x, y, c, z, A i
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if u(e+-3) < 3 {
		goto c
	}
	if e != 0 {
		goto d
	}
c:
	f = *I(p.Add(a, v(u(l0))+120))
	if f == 0 {
		g = d
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	g = n
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto f
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	c = q
b:
	m.G0 = b + 16
	return c
g:
	Fn58989(m, 165175, 513946, 1314)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 897519, 513946, 1274)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn55814(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 23513
	*I(p.Add(a, v(u(b))+4)) = l0
	h = Fn54663(m, l, b, l0+56, l1, b+4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 10 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = h
h:
	t = *I(p.Add(a, u(b)))
	Fn57887(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if j != 10 {
		c = j
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+120))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if u(y) < u(g) {
		goto g
	}
	c = 10
	goto b
a:
	return 0
}
func Fn56058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, l, b, f, n, o, q, r, s, g, t, c, h, w, x, y i
	var z, A, B, j, e, k, C, D, E, F, G i
	d = 0
	Fn54189(m, l2, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	if b == 0 {
		g = d
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if f == 0 {
		goto d
	}
	n = Fn9471(m, b, f)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = Fn9478(m, b)
	a = m.M
	r = Fn52155(m, o+1724, b, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4))) = g
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = 0
	Fn54319(m, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if c == 0 {
		goto f
	}
	h = *I(p.Add(a, v(u(l1))+52))
	if h == 0 {
		goto g
	}
	w = Fn9471(m, c, h)
	a = m.M
	if w == 0 {
		goto b
	}
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	y = Fn9478(m, c)
	a = m.M
	z = Fn52155(m, x+1724, c, y)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*I(p.Add(a, v(u(l1))+52)) = z
		return
	}
a:
	return
b:
	return
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if B != 0 {
		goto h
	}
	j = 14853760
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	k = *I(p.Add(a, v(u(l1))+52))
	if k == 0 {
		goto j
	}
	C = Fn9471(m, k, e)
	a = m.M
	if C == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+52)) = 0
	return
h:
	j = 14853764
	goto i
j:
	if l3 == 0 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	E = Fn9478(m, e)
	a = m.M
	F = Fn52155(m, D+1724, e, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+52)) = F
	goto b
}
func Fn56335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn56343(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn56372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn56373(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn56376(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, f, s, c, t, w, x, y, g, d, z, A, k, C i
	var D, l, E, F, n, G, K i
	var e j
	o = Fn56377(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = r
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	A = *I(p.Add(a, v(u(l0))+28))
	k = Fn56379(m, z, base.B2i32(A == 0), g+4, d+304, d+320)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 10 {
		goto d
	}
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(D)
	l = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, u(l))) = E
	F = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = F + 1
d:
	return k
e:
	n = Fn9036(m, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 9706628
	Fn9040(m, n, 9706744, 3542)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	s = *I(p.Add(a, v(u(l0))+28))
	c = Fn9055(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = e
	w = 256
	*H(p.Add(a, v(u(c))+29)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = f
	*J(p.Add(a, v(u(c))+16)) = e
	*J(p.Add(a, v(u(c))+8)) = 4294967295
	*J(p.Add(a, u(c))) = -1
	*B(p.Add(a, v(u(c))+28)) = b(base.B2i32(s == 0))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
	Fn56378(m, f, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 0
		base.AtomicStore32_8(m, c, i(29), y)
		*I(p.Add(a, u(l0))) = c
		g = c
		goto c
	}
a:
	return 0
}
func Fn56385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn56386(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn56432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn56434(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn56766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, g, q, r, s, k, t, w, x, l, d, y, z, e, f i
	var A, C i
	var D, n, E j
	_ = t
	o = m.G0
	c = o - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	g = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	r = *I(p.Add(a, v(u(g))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	k = i(u(s)>>1) & 15
	if k != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(k) % 32) & 130048
		t = 0
		w = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		l = (w | x<<16) & 131071
		if l != 0 {
			d = l | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
		y = i(u(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(y)
	} else {
		D = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = D
	}
	z = *I(p.Add(a, v(u(l0))+4))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(n)
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	E = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = E
	e = 0
	f = Fn53750(m, c+16, c+8, 2, e, e, c, z, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+12)) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, u(l0))) = C + base.I32_wrap_i64(j(v(n)>>32))
	m.G0 = c + 32
	return f
}
func Fn56830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, g, q, r, s, k, t, w, x, l, d, y, z, e, f i
	var A, C, D i
	var E, n, F j
	_ = t
	o = m.G0
	c = o - 32
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	r = *I(p.Add(a, v(u(g))+20))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	k = i(u(s)>>1) & 15
	if k != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(k) % 32) & 130048
		t = 0
		w = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
		x = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
		l = (w | x<<16) & 131071
		if l != 0 {
			d = l | 131072
		} else {
			d = 147456
		}
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(d)
		y = i(u(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(y)
	} else {
		E = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	}
	z = *I(p.Add(a, v(u(l0))+4))
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = u(n)
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 57
	*I(p.Add(a, v(u(c))+24)) = 500576
	F = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = F
	e = 0
	f = Fn53750(m, c+16, c+8, 2, e, e, c, z, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	*I(p.Add(a, u(l0))) = D + base.I32_wrap_i64(j(v(n)>>32))
	m.G0 = c + 32
	return
}
func Fn57125(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, d, e j
	var f, b, g, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E i
	_, _ = w, D
	c = l1
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1148
	*I(p.Add(a, v(u(b))+24)) = 510257
	d = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = d
	Fn52839(m, l0+1600, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 1149
	*I(p.Add(a, v(u(b))+16)) = 510257
	e = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(b))) = e
	Fn52839(m, l0+2688, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2776), 8))), v(c))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57111(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(2688), 4))), u(o))
	q = base.AtomicLoad32_8u(m, l0, i(2716))
	if q != 1 {
		goto b
	}
	r = 0
	base.AtomicStore32_8(m, l0, i(2716), r)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2692, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = x + 1
b:
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(y))
	z = base.AtomicLoad32_8u(m, l0, i(1628))
	if z != 1 {
		goto c
	}
	A = 0
	base.AtomicStore32_8(m, l0, i(1628), A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = E + 1
c:
	m.G0 = b + 32
	return
a:
	return
}
func Fn57327(m *base.Module, l0 int32) {
	a := m.M
	var h, c, k, l, n, o, q, r, s, b, t, w, x, y, e, z i
	var A, f, B, C, D, E, F i
	var G, H, K, L, d, g, N j
	h = m.G0
	c = h - 16
	m.G0 = c
	k = base.AtomicLoad32_8u(m, l0, i(320))
	if k != 1 {
		goto b
	}
	l = 0
	base.AtomicStore32_8(m, l0, i(320), l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4)))
	Fn57688(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8))), v(G))
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8))), v(H))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	Fn57688(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	K = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2568), 8)))))
	if K != 0 {
		goto g
	}
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8)))))
	if L == 0 {
		goto b
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 1000000
	s = m.G0
	b = s - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8)))
	if d < 1 {
		goto c
	}
	g = base.I64_div_u_s(d, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	N = g*3294967296 + d
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = u(N)
	t = m.G1
h:
	w = Fn9094(m, b, b)
	a = m.M
	if w != -1 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4)))
	if x == 27 {
		goto h
	}
c:
	m.G0 = b + 16
	y = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18514444, 4)))
	if e == y {
		goto d
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if z&-2 != 2 {
		goto d
	}
	A = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18514456, 4)))
	if f == A {
		goto e
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if B&-2 != 2 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+2564))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
e:
	Fn58989(m, 1469303, 513418, 1120)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 1469335, 513418, 1119)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 16
	return
a:
	return
}
func Fn57390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, f, t, w, x, y, z, c, A, g, k, l, n, C i
	var h, j, o, q, D, d, E, F, e, G, H i
	r = m.G0
	b = r - 96
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 80
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	f = m.T0[s].(func(*base.Module, i, i, i) i)(m, l3, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f != b+16 {
		c = f
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, v(u(b))+12))
	y = Fn52155(m, w, f, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
f:
	if c == 0 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if A == 0 {
		goto b
	}
	g = 1
	k = c
g:
	l = 58
	n = Fn9470(m, k, l)
	a = m.M
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if C == l {
		goto h
	}
	h = 0
i:
	if h == 0 {
		e = g
		goto c
	}
	j = h + 1
	o = 59
	q = Fn9470(m, j, o)
	a = m.M
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if D == o {
		goto j
	}
	d = 0
k:
	if d == 0 {
		goto l
	}
	if d == j {
		e = g
		goto c
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if E == 0 {
		goto b
	}
	k = d + 1
	goto g
e:
	Fn58989(m, 206350, 518255, 769)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 206334, 518255, 768)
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
c:
	m.G0 = b + 96
	return e
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 0
	goto c
l:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if F == 0 {
		e = g
		goto c
	}
	goto b
h:
	h = n
	goto i
j:
	d = q
	goto k
}
func Fn57548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn57549(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn57584(m *base.Module) int32 {
	a := m.M
	var n, b, o, q, c, r, h, s, d, t, e, w, x, k, y, z i
	var A, B, C, D, E, F, G, H, J, K, L, N, O, f, l, P i
	var g i
	var Q j
	_, _, _, _, _, _ = w, A, C, G, K, N
	n = m.G0
	b = n - 160
	m.G0 = b
	o = Fn52143(m, 17820760)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = Fn52805(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c < 0 {
		goto d
	}
	h = Fn9358(m, c, 535571)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != 0 {
		g = h
		goto c
	}
d:
	d = Fn52838(m, b+8, 1, 12576)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	e = d + 4
	w = Fn9639(m, e, 1500614, 40)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = Fn52143(m, 17820760)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn9478(m, k)
	a = m.M
	A = Fn9639(m, e, k, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn9639(m, e, 1540263, 10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = m.G4
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	G = Fn8117(m, e, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	N = Fn59015(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = 0
	if c < f {
		g = f
		goto c
	}
	l = Fn9118(m, c)
	a = m.M
	if l != 0 {
		goto e
	}
f:
	g = f
c:
	m.G0 = b + 160
	return g
a:
	return 0
b:
	J = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = Fn59015(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto a
e:
	P = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(P+28)), 0, 4))) = l
	goto f
}
func Fn57678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, b, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H i
	var K, L j
	_, _, _, _, _, _, _, _, _ = h, l, o, r, t, y, A, D, F
	f = m.G0
	e = f - 160
	m.G0 = e
	c = Fn9520(m, l0+40, l0+16, l1)
	a = m.M
	if c == 0 {
		goto c
	}
	if c == 27 {
		goto c
	}
	if c == 73 {
		goto c
	}
	d = Fn52838(m, e+8, 1, 12567)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	b = d + 4
	h = Fn9639(m, b, 1546642, 35)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn8117(m, b, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn9639(m, b, 10551, 11)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	r = Fn8125(m, b, K)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, b, 1409934, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	y = Fn8121(m, b, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn53381(m, d, 10485)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	F = Fn59015(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn58989(m, 0, 505084, 338)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = e + 160
	return base.B2i32(c == 73)
b:
	return 0
a:
	C = i(m.ExcTag)
	L = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	D = Fn59015(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(L)
		m.ExcPending = 1
	}
	goto b
}
func Fn57712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, k, b, d, l, n, o, e, q, f, r, s, t, g, w, h i
	var x i
	var y j
	c = 0
	k = m.G0
	b = k - 448
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+440)), 0, 4))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 432, 8))) = 0
	d = l0 + 2
	if u(l1) < u(d) {
		h = c
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	e = n<<8 | o
	if u(l) < u(e) {
		goto d
	}
	if l2 == 0 {
		goto b
	}
	*I(p.Add(a, v(u(b))+12)) = 2310
	*I(p.Add(a, v(u(b))+8)) = 507245
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 444, 4))) = l2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 4)))
	*I(p.Add(a, v(u(b))+428)) = 0
	y = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = y
	f = q + e
	*I(p.Add(a, v(u(b))+436)) = f
	*I(p.Add(a, v(u(b))+16)) = 100
	r = Fn59087(m, f, l3, b+16, -1, b, b+428)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn57713(m, b+432, l3, r, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+428))
	if g == 0 {
		goto b
	}
	Fn57697(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	h = d
c:
	m.G0 = b + 448
	return h
d:
	Fn58989(m, 909632, 507245, 2290)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn57803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, n, c, o, d, z, A, e, f, b, B, C, g, q, h i
	var r, s, k, t, l, w i
	var D j
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	D = j(*U(p.Add(a, v(u(c))+28)))
	if v(base.I64_extend_i32_u(o)+56) <= v(D) {
		e = c
		f = o
		goto c
	}
	d = Fn59052(m, n, 52)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if d == 0 {
		b = x
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	e = d
	f = A
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4))) = f + 56
	b = e + f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = l0
	*I(p.Add(a, u(b))) = 1043
	Fn57792(m, 0, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = l1
	if l2 != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 8))) = 0
a:
	if l1 == 0 {
		goto f
	}
	l = l1
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if w != 0 {
		l = w
		goto g
	}
f:
	return b
b:
	return 0
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if C != 27 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = l2
	*I(p.Add(a, v(u(b))+44)) = 0
	g = l2
i:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if q == 0 {
		goto j
	}
	h = q
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if r != 0 {
		h = r
		goto k
	}
j:
	s = *I(p.Add(a, v(u(g))+8))
	if s != 0 {
		g = s
		goto i
	}
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*I(p.Add(a, v(u(b))+44)) = l2
	k = l2
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if t != 0 {
		k = t
		goto l
	}
	goto a
	goto a
}
func Fn57814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, t, l, c, w, x, y, n, z, o, A, C, D, d, E i
	var F, G, e, q, f, H, r, K, g, L i
	var s j
	_ = E
	h = 0
	b = Fn59055(m, h, 16000, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = b + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	c = b + 24
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = w
	*I(p.Add(a, u(l))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	y = x + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(y))
c:
	n = Fn57862(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4))) = n
	o = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = o
	A = Fn59051(m, b, l1, o+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	d = *I(p.Add(a, k[39]))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l0
	*I(p.Add(a, v(u(d))+12)) = D
	*I(p.Add(a, v(u(d))+4)) = A
	E = Fn57844(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	e = *I(p.Add(a, k[39]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if q == G {
		goto b
	}
	f = q
d:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 1))))
	if H == 0 {
		goto e
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 108, 4)))
	if r == 0 {
		goto b
	}
	f = r
	goto d
a:
	return 0
b:
	g = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4))) = l0
	*I(p.Add(a, v(u(g))+72)) = e
	L = 0
	*I(p.Add(a, k[39])) = L
	return g
e:
	Fn58989(m, 462005, 506371, 1711)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, n, o, q, r, d, s, t, e, w, x, h, j, l i
	_ = s
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18425428, 4)))
	g = m.G4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(c)
	q = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))) = b(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = c
	*I(p.Add(a, v(u(l0))+28)) = 1
	r = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = r
	if f == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l0 != d {
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 18425460, 4))) = t
	e = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, k[40])) = e
	*I(p.Add(a, k[41])) = e
	w = *I(p.Add(a, u(d)))
	*I(p.Add(a, k[42])) = w
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, k[43])) = b(x)
	*I(p.Add(a, u(l0))) = l1
	j = 1
	l = 40
b:
	*I(p.Add(a, v(u(l0))+24)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4))) = j
	*I(p.Add(a, u(g))) = n
	return
a:
	h = 1
	*I(p.Add(a, v(u(l0))+40)) = h
	*I(p.Add(a, u(l0))) = l1
	*I(p.Add(a, v(u(l0))+32)) = h
	j = c
	l = 36
	goto b
}
func Fn58581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, g, c, t, w, x, h, j, y, z, A, e, l, d, C i
	var n, D, o, q, r, E, F i
	s = m.G0
	f = s - 16
	m.G0 = f
	if l1 == 0 {
		goto b
	}
	g = l1
c:
	c = Fn9055(m, 16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	w = 0
	*B(p.Add(a, v(u(c))+4)) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870660, 4)))
	h = x + 1
	*I(p.Add(a, u(c))) = h
	*I(p.Add(a, k[44])) = h
	j = Fn58576(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j == 10 {
		goto e
	}
	z = Fn58573(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9058(m, z)
	a = m.M
	q = j
f:
	m.G0 = f + 16
	return q
d:
	r = Fn9036(m, 4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 9706628
	Fn9040(m, r, 9706744, 3542)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 10
	goto f
a:
	return 0
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l
	d = Fn58582(m, f+4, l, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = c
	*I(p.Add(a, u(d))) = 0
	*I(p.Add(a, v(u(d))+4)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, u(d))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = d
	*I(p.Add(a, u(e))) = d
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = D + 1
	o = g + -1
	if o != 0 {
		g = o
		goto c
	}
	goto b
	goto b
}
func Fn58587(m *base.Module) {
	a := m.M
	var t, h, b, c, w, d, l, e, n, x, y, z, o, f, q, g i
	var r, A, C, D, s, E, F, G, H, K, L, N i
	var O j
	_ = L
	t = m.G0
	h = 16
	b = t - h
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18515120, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 192
	*I(p.Add(a, v(u(b))+8)) = 339256
	O = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = O
	Fn52839(m, c+h, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l == d {
		goto b
	}
	e = l
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 1))))
	if x != 1 {
		goto d
	}
	y = *I(p.Add(a, u(n)))
	Fn53412(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	o = *I(p.Add(a, v(u(e))+4))
	if o != d {
		e = o
		goto c
	}
b:
	f = *I(p.Add(a, v(u(c))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if q == f {
		goto e
	}
	g = q
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 1))))
	if A != 1 {
		goto g
	}
	C = *I(p.Add(a, u(r)))
	Fn53412(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	s = *I(p.Add(a, v(u(g))+4))
	if s != f {
		g = s
		goto f
	}
e:
	E = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), u(E))
	F = base.AtomicLoad32_8u(m, c, i(44))
	if F != 1 {
		goto h
	}
	G = 0
	base.AtomicStore32_8(m, c, i(44), G)
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	Fn57688(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = N + 1
h:
	m.G0 = b + 16
	return
a:
	return
}
func Fn58808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, t, b, e, o, f, g, q, r, c, w, x, h, j, y i
	var s, k, l, z, A i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(d) {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = t
	l = d + 4
b:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn9770(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58809(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *I(p.Add(a, u(l0)))
	e = d - b
	o = e >> 2
	f = o + 1
	if 1073741824 <= u(f) {
		goto e
	}
	g = n - b
	q = g >> 1
	if u(f) < u(q) {
		goto f
	}
	r = f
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
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = y
	s = j - o<<2
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, s, b, e)
l:
	*I(p.Add(a, v(u(l0))+8)) = h + c<<2
	k = j + 4
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = s
	if b == 0 {
		l = k
		goto b
	}
	Fn9018(m, b, g)
	a = m.M
	l = k
	goto b
j:
	if 1073741824 <= u(c) {
		goto d
	}
	w = Fn9012(m, c<<2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = w
	goto k
f:
	r = q
	goto g
h:
	c = r
	goto i
a:
	return
}
func Fn59477(m *base.Module, l0 int32) {
	a := m.M
	var g, l, n, c, o, h, q, r, s, t, w, d, e, x, f, y i
	var b, z, A, j, C, D, E, F, G, H i
	_ = x
	g = 9359917
	if l0 == 0 {
		f = g
		goto c
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l == 0 {
		f = g
		goto c
	}
	n = Fn9478(m, l0)
	a = m.M
	c = n + 2
	if c != 0 {
		goto d
	}
	e = 11206224
e:
	x = Fn9465(m, e, l0)
	a = m.M
	f = e
c:
	y = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525676, 4)))
	if b == y {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if z == 0 {
		goto b
	}
	A = 0
	j = *I(p.Add(a, k[46]))
	if j == A {
		goto f
	}
	C = *I(p.Add(a, k[47]))
	m.T0[j].(func(*base.Module, i, i))(m, C, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	*I(p.Add(a, k[45])) = f
	Fn60173(m, 18526348)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18526144, 4))) = 24504
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(18526372), 4)))))
	Fn8040(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	return
d:
	o = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if h == o {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	r = m.T0[h].(func(*base.Module, i, i) i)(m, q, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
i:
	if d == 0 {
		goto g
	}
	e = d
	goto e
h:
	t = Fn9055(m, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = t
		goto i
	}
a:
	return
f:
	Fn9058(m, b)
	a = m.M
	goto b
}
func Fn59859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, w, e, x, n, d, f, y, o, z, A, B, W, c, C i
	var D, q, X, E, g, Y, r, s, F, G, k, K, l, Z, aa, L i
	var ab, N, ac, t, O, P, ad, Q, ae, af, R, ag, S, U, ah, ai i
	var aj, ak, al, am, an i
	var ao, ap j
	_, _, _, _ = ae, ah, ak, am
	V = m.G0
	b = V - 224
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if w == -1 {
		goto b
	}
	e = b + 80
	x = 64
	n = 10
	d = 0
	f = w
	y = d
	o = e
c:
	z = base.I32_div_u_s(f, n)
	A = f - z*n
	if A < 10 {
		goto d
	}
	B = 55
e:
	W = B + A
	*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))) = h(W)
	c = y + 1
	C = o + 2
	if u(f) < u(n) {
		goto f
	}
	if c < x {
		f = z
		y = c
		o = C
		goto c
	}
f:
	if d <= c {
		g = c
		goto g
	}
	D = d - c
	q = C
h:
	X = 48
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 2))) = h(X)
	E = D + -1
	if E != 0 {
		D = E
		q = q + 2
		goto h
	}
	g = d
g:
	if x <= g {
		goto i
	}
	Y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e+g<<1)), 0, 2))) = h(Y)
i:
	if u(g) < 2 {
		goto j
	}
	if c < d {
		goto k
	}
	r = c
l:
	s = 1
	F = i(u(r) >> (uint(s) % 32))
	if u(s) < u(F) {
		goto m
	}
	G = s
n:
	k = e
	K = G
	l = e + r<<1 + -2
o:
	Z = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	*H(p.Add(a, u(l))) = h(aa)
	*H(p.Add(a, u(k))) = h(Z)
	L = K + -1
	if L != 0 {
		k = k + 2
		K = L
		l = l + -2
		goto o
	}
j:
	ab = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 2))) = h(ab)
	*I(p.Add(a, v(u(b))+16)) = 11515044
	N = 0
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 2))))
	if ac == N {
		Q = N
		goto p
	}
	t = b + 80 | 2
	O = 0
q:
	P = O + 1
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if ad != 0 {
		t = t + 2
		O = P
		goto q
	}
	Q = P
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 220, 4))) = Q
	*I(p.Add(a, v(u(b))+216)) = b + 80
	ao = *J(p.Add(a, v(u(b))+216))
	*J(p.Add(a, v(u(b))+8)) = ao
	ae = Fn60384(m, b+16, b+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	R = 0
	ag = *I(p.Add(a, v(u(b))+24))
	S = i(*T(p.Add(a, v(u(b))+20)))
	if S < R {
		goto r
	}
	U = S >> 5
s:
	ah = Fn60383(m, l1, b+16, R, U)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto t
	}
	am = Fn60353(m, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 224
	return l1
d:
	B = 48
	goto e
k:
	r = d
	goto l
m:
	G = F
	goto n
a:
	return 0
t:
	aj = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn60353(m, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
r:
	U = ag
	goto s
}
func Fn60071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, w, d, e, x, f, j, k, l, n, g, y, o, h, z, q i
	var r, s, t, a i
	c = 0
	if l1 == c {
		a = c
		goto a
	}
	if l2 < -1 {
		a = c
		goto a
	}
	if l3 == 0 {
		a = c
		goto a
	}
	if l4 < -1 {
		a = c
		goto a
	}
	if -1 < l2 {
		d = l2
		goto b
	}
	w = Fn9478(m, l1)
	b = m.M
	d = w
b:
	if -1 < l4 {
		f = l4
		goto c
	}
	e = 0
d:
	x = i(*H(p.Add(b, base.MemoryEA(m, v(u(l3+e)), 0, 2))))
	if x != 0 {
		e = e + 2
		goto d
	}
	f = (e + 0) >> 1
c:
	if d < f {
		goto e
	}
	j = f
f:
	if j < 1 {
		goto g
	}
	k = l1
	l = l3
	n = j + 1
h:
	g = i(*S(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 1))))
	if g < 0 {
		goto i
	}
	y = *I(p.Add(b, base.MemoryEA(m, v(u(i(u(g)>>3)&536870908)), 11477312, 4)))
	if i(u(y)>>(uint(g)%32))&1 != 0 {
		o = g
		goto j
	}
i:
	o = -1
j:
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 2))))
	if 127 < u(h) {
		goto k
	}
	z = *I(p.Add(b, base.MemoryEA(m, v(u(i(u(h)>>3)&8188)), 11477312, 4)))
	if i(u(z)>>(uint(h)%32))&1 != 0 {
		q = h
		goto l
	}
k:
	q = -2
l:
	r = o - q
	if r != 0 {
		a = r
		goto a
	}
	s = 2
	t = n + -1
	if s <= t {
		k = k + 1
		l = l + s
		n = t
		goto h
	}
g:
	a = d - f
a:
	return a
e:
	j = d
	goto f
}
func Fn60213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, h, x, b, y, z, j, A, C, l, n, o, c, q, d, e i
	var f, r, D, E, F, g, s, t, G, H, J i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < w {
		goto b
	}
	h = 0
	Fn60617(m, 11486188, h, 1114112, h, 24851, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -160
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[48]))), 0, 4)))
	j = z & 2097151
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	m.T0[A].(func(*base.Module, i, i, i))(m, y, j, j+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = b + 4
	if l != 0 {
		b = l
		goto c
	}
	n = 11486480
	o = 1568
	c = 2251
	q = 1
d:
	d = n
	e = o
	f = 0
e:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if r == f&255 {
		g = f
		goto f
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+4))
	m.T0[E].(func(*base.Module, i, i))(m, D, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = r
f:
	s = 1
	t = e + s
	if c != t {
		d = d + s
		e = t
		f = g
		goto e
	}
	if g&255 == 0 {
		goto g
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, v(u(l0))+4))
	m.T0[H].(func(*base.Module, i, i))(m, G, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	if q&1 != 0 {
		n = 11487168
		o = 68288
		c = 69317
		q = 0
		goto d
	}
b:
	return
a:
	return
}
func Fn60788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var n, b, o, q, c, r, h, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, J, K i
	var L, d, N, O, e, f, k, l, g j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 5
	c = q + l1*480
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(b))+4)) = r
	h = c + 112
	if l2 != 0 {
		goto c
	}
	d = 0
d:
	if l3 == 0 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	F = Fn60789(m, c, C, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = F
	H = *I(p.Add(a, v(u(l0))+44))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	N = Fn52317(m, h, H, J, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = N
f:
	f = -1
	if d == f {
		g = f
		goto b
	}
	if e == -1 {
		g = f
		goto b
	}
	if e == d {
		goto g
	}
	k = e - d
h:
	if v(e) < v(d) {
		goto i
	}
	l = k
j:
	g = l
b:
	m.G0 = b + 16
	return g
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	x = Fn60789(m, c, s, t, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = x
	z = *I(p.Add(a, v(u(l0))+44))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	L = Fn52317(m, h, z, A, b+4)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		d = L
		goto d
	}
a:
	return 0
e:
	O = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 388, 4))))
	e = O + 1
	goto f
g:
	k = 1
	goto h
i:
	l = 0
	goto j
}
func Fn60965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, c, E, F, aj, ak, G, z, K, L, N, k, O, P, al i
	var am, an, f, Q, R, ao, ap, S, T, aq, ar, as, at, au, o, av i
	var aw, q, d, U, l, V, W, ax, ay, az, g, X, Y, aA, aB, Z i
	var aa, aC, aD, aE, aF, aG, r, aH, aI, s, A, C, D, aJ, aK, aL i
	var aM, aN, aO, e, ab, n, ac, ad, aP, aQ, aR, h, ae, af, aS, aT i
	var ag, ah, aU, aV, aW, aX, aY, t, aZ, a0, w, x i
	var y j
	ai = m.G0
	b = ai - 48
	m.G0 = b
	c = b + 28
	E = b + 40
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = y
	F = b + 20
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = y
	*I(p.Add(a, u(E))) = l2
	*I(p.Add(a, u(F))) = l3
	*J(p.Add(a, v(u(b))+12)) = y
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 412, 4)))
	G = ak + l1*68
	z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	*I(p.Add(a, v(u(b))+36)) = z
	K = i(*H(p.Add(a, v(u(G))+4)))
	*I(p.Add(a, v(u(b))+28)) = K
	*I(p.Add(a, v(u(b))+16)) = z
	*I(p.Add(a, v(u(b))+8)) = K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if N != 0 {
		goto o
	}
	q = 0
a:
	if q == 0 {
		goto h
	}
p:
	d = b + 8
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if U != 0 {
		goto q
	}
	s = 0
b:
	if s == 0 {
		goto h
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	C = *I(p.Add(a, v(u(b))+24))
	if A == C {
		goto r
	}
	D = 1
	if A == 0 {
		x = D
		goto g
	}
	if C == 0 {
		x = D
		goto g
	}
	aJ = *I(p.Add(a, v(u(b))+32))
	aK = *I(p.Add(a, v(u(b))+12))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 112, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i, i) i)(m, L, A, aJ, C, aK)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto s
	}
	if aN != 0 {
		x = D
		goto g
	}
r:
	e = b + 28
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ab != 0 {
		goto t
	}
	w = 0
c:
	if w != 0 {
		goto p
	}
h:
	x = 0
g:
	m.G0 = b + 48
	return x
o:
	*I(p.Add(a, u(c))) = N + -1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if k == 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+8)) = k + -28
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-7)), 0, 1))))
	if P == 0 {
		goto j
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k+-20)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+al)), 0, 1))))
	if am&P == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 0
	q = 1
	goto a
i:
	q = 1
	goto a
j:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k+-24)), 0, 4)))
	f = O + an
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-14)), 0, 2))))
	if Q&8 == 0 {
		goto u
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	if R != 1 {
		goto v
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	S = ao
w:
	*I(p.Add(a, v(u(c))+4)) = S
	*I(p.Add(a, v(u(c))+16)) = f + R
	q = 1
	goto a
u:
	if Q&32 == 0 {
		goto x
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+-6)), 0, 1))))
	switch T + -1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
		o = 0
	}
d:
	*I(p.Add(a, v(u(c))+4)) = o
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f+T)), 0, 4)))
	*I(p.Add(a, v(u(c))+16)) = av
	q = 1
	goto a
v:
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	S = ap
	goto w
x:
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 2))))
	*I(p.Add(a, v(u(c))+4)) = aw
	goto i
B:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = au
	goto d
A:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))))
	o = as | at<<16
	goto d
z:
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	o = ar
	goto d
y:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = aq
	goto d
q:
	*I(p.Add(a, u(d))) = U + -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, v(u(d))+8)) = l + -28
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-7)), 0, 1))))
	if W == 0 {
		goto l
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l+-20)), 0, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+ax)), 0, 1))))
	if ay&W == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 0
	s = 1
	goto b
k:
	s = 1
	goto b
l:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 4)))
	g = V + az
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = g
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-14)), 0, 2))))
	if X&8 == 0 {
		goto C
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-6)), 0, 1))))
	if Y != 1 {
		goto D
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	Z = aA
E:
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, v(u(d))+16)) = g + Y
	s = 1
	goto b
C:
	if X&32 == 0 {
		goto F
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+-6)), 0, 1))))
	switch aa + -1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
		r = 0
	}
e:
	*I(p.Add(a, v(u(d))+4)) = r
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g+aa)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = aH
	s = 1
	goto b
D:
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	Z = aB
	goto E
F:
	aI = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 2))))
	*I(p.Add(a, v(u(d))+4)) = aI
	goto k
J:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	r = aG
	goto e
I:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	r = aE | aF<<16
	goto e
H:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	r = aD
	goto e
G:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	r = aC
	goto e
s:
	return 0
t:
	*I(p.Add(a, u(e))) = ab + -1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if n == 0 {
		goto m
	}
	*I(p.Add(a, v(u(e))+8)) = n + -28
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-7)), 0, 1))))
	if ad == 0 {
		goto n
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(n+-20)), 0, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+aP)), 0, 1))))
	if aQ&ad == 0 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 0
	w = 1
	goto c
m:
	w = 1
	goto c
n:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 4)))
	h = ac + aR
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = h
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-14)), 0, 2))))
	if ae&8 == 0 {
		goto K
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-6)), 0, 1))))
	if af != 1 {
		goto L
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	ag = aS
M:
	*I(p.Add(a, v(u(e))+4)) = ag
	*I(p.Add(a, v(u(e))+16)) = h + af
	w = 1
	goto c
K:
	if ae&32 == 0 {
		goto N
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+-6)), 0, 1))))
	switch ah + -1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	default:
		t = 0
	}
f:
	*I(p.Add(a, v(u(e))+4)) = t
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h+ah)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = aZ
	w = 1
	goto c
L:
	aT = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	ag = aT
	goto M
N:
	a0 = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+-12)), 0, 2))))
	*I(p.Add(a, v(u(e))+4)) = a0
	goto m
R:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = aY
	goto f
Q:
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 2, 1))))
	t = aW | aX<<16
	goto f
P:
	aV = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 2))))
	t = aV
	goto f
O:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	t = aU
	goto f
}
func Fn61256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, y, k, l, z, n, c, A, o, C, d, D, e, E, F, f i
	var q, G, H, J, r, s, t, K, L, g, h, N, O, P, w, x i
	var Q, R, S, T i
	_ = S
	j = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 320, 4)))
	if l == j {
		n = j
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	n = z
d:
	c = Fn14665(m, k, 0, l2, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 1))) = b(o)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	d = *I(p.Add(a, v(u(l2))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	e = (D<<(uint(o)%32) + 14) & -16
	if u(C-d) < u(e) {
		goto e
	}
	*I(p.Add(a, v(u(l2))+4)) = d + e
	f = d
f:
	*I(p.Add(a, v(u(c))+36)) = f
	if f == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1676, 4)))
	H = Fn14702(m, c, q, l1, G, 2, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if u(t) <= u(s) {
		goto g
	}
	K = *I(p.Add(a, v(u(c))+472))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	g = L
	h = s
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = P
	w = 16
	x = h + w
	if u(x) < u(t) {
		g = g + w
		h = x
		goto h
	}
g:
	return c
b:
	return 0
a:
	return 0
e:
	E = Fn52150(m, l2, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = E
	goto f
c:
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn61879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, z, k, A, e, l, n, h, C, f, o, q, r, s, t, w i
	var x, y i
	var D, E, F, G, c, d, H, K, L, N, O, P, Q, R, S j
	Fn61880(m, l0, l1, l2, l3)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3752, 4)))
	if g == 0 {
		goto b
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3088, 1))))
	if z != 0 {
		goto b
	}
	k = g + 2024
	if l1 != 0 {
		h = l1
		goto d
	}
	if l2 == 0 {
		goto e
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 1))) = b(A)
	e = 0
f:
	l = l2 + 40 + e
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(k+e)), 0, 8)))
	*J(p.Add(a, u(l))) = D + E
	n = e + 8
	if n != 392 {
		e = n
		goto f
	}
e:
	if l3 == 0 {
		goto b
	}
	h = l3
d:
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 1))) = b(C)
	f = 0
g:
	o = h + 40 + f
	F = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(k+f)), 0, 8)))
	*J(p.Add(a, u(o))) = F + G
	q = f + 8
	if q != 392 {
		f = q
		goto g
	}
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3872, 4)))
	s = *I(p.Add(a, v(u(l0))+3864))
	if u(s) < u(r) {
		goto h
	}
	t = s
i:
	c = base.I64_extend_i32_u(t)
	w = *I(p.Add(a, v(u(l0))+3856))
	x = *I(p.Add(a, v(u(l0))+3848))
	if u(x) < u(w) {
		goto j
	}
	y = x
k:
	d = base.I64_extend_i32_u(y)
	if l1 == 0 {
		goto l
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 816, 8)))
	*J(p.Add(a, v(u(l1))+816)) = H + 1
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 8)))
	if v(d) <= v(K) {
		goto m
	}
	*J(p.Add(a, v(u(l1))+824)) = d
m:
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 832, 8)))
	if v(c) <= v(L) {
		goto a
	}
	*J(p.Add(a, v(u(l1))+832)) = c
	return
h:
	t = r
	goto i
j:
	y = w
	goto k
a:
	return
l:
	if l2 == 0 {
		goto c
	}
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 544, 8)))
	*J(p.Add(a, v(u(l2))+544)) = N + 1
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 552, 8)))
	if v(d) <= v(O) {
		goto n
	}
	*J(p.Add(a, v(u(l2))+552)) = d
n:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 560, 8)))
	if v(c) <= v(P) {
		goto c
	}
	*J(p.Add(a, v(u(l2))+560)) = c
c:
	if l3 == 0 {
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 704, 8)))
	*J(p.Add(a, v(u(l3))+704)) = Q + 1
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 712, 8)))
	if v(d) <= v(R) {
		goto o
	}
	*J(p.Add(a, v(u(l3))+712)) = d
o:
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 720, 8)))
	if v(c) <= v(S) {
		goto a
	}
	*J(p.Add(a, v(u(l3))+720)) = c
	goto a
}
func Fn61929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, s, g, d, t, h, w, l, n, x, y, z, o, A, B i
	var c, q, r i
	var e, C, D, E j
	b = 0
	f = 1
	base.AtomicStore32_8(m, l0, i(4), f)
	base.AtomicStore32_8(m, l0, i(5), f)
	s = 67108864
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4))), u(s))
	g = 8192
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
		if h != 32768 {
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
			l = i(u(l1) >> 13)
			n = l1 & 8191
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
			if u(z) < 8193 {
			} else {
				o = 8192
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
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[49]))), 0, 8))) = C
	D = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[50]))), 0, 8))) = D
	E = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[51]))), 0, 8))) = E
	return 0
}
func Fn62640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, e, q, r, s, c, f, h i
	var g j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(o-e) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 88
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11550892
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = f
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 831835
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11550536
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn62750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 728 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 728
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11552708
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928361
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11552320
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 728)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 728 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 728
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11554648
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928361
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11552320
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 728)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 728 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 728
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11555668
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928361
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11552320
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 728)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11556552
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11556552
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11557112
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050376, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11557112
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1050376, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11557604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 464, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11557604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11558604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1000, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, d, o, f, q, r, s, c, g, h i
	var e j
	k = m.G0
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(o-f) < 88 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = f + 88
	c = f
b:
	if c == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = g
	e = 0
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = e
	h = 1
	*B(p.Add(a, v(u(c))+52)) = b(h)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11558604
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = e
	*B(p.Add(a, v(u(c))+76)) = b(h)
	*I(p.Add(a, v(u(c))+68)) = 964893
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*I(p.Add(a, v(u(c))+64)) = 11549208
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1000, 4))) = c
	return 0
a:
	q = Fn52150(m, d, 88)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = k
	Fn8954(m)
	a = m.M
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
func Fn63212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 728 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 728
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11559652
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928361
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11552320
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 728)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63327(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, d, o, g, q, r, l, f i
	var e, h j
	c = Fn9012(m, 1004480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15047988
	*I(p.Add(a, u(c))) = 11561464
	*I(p.Add(a, v(u(c))+8)) = c + 1004464
	d = c + 24
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544468
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 918440, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 918444, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[52]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[53]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 921652, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1003264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[54]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 8))) = e
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = r
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1003324, 8))) = h
	*J(p.Add(a, v(u(c))+v(k[59]))) = 2199023256064
	l = 18399584
	*I(p.Add(a, v(u(c))+v(k[60]))) = l
	*I(p.Add(a, v(u(c))+v(k[61]))) = l
	f = 0
	*I(p.Add(a, v(u(c))+v(k[62]))) = f
	*I(p.Add(a, u(d))) = 11543916
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003340, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1004456, 8))) = h
	*I(p.Add(a, v(u(c))+v(k[63]))) = f
	*B(p.Add(a, v(u(c))+v(k[64]))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[65]))) = f
	*J(p.Add(a, v(u(c))+v(k[66]))) = h
	*I(p.Add(a, v(u(c))+v(k[67]))) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[68]))), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[69]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[70]))), 0, 4))) = f
	return c
}
func Fn63539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 728 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 728
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11563892
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 720, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928361
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11552320
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 728)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63600(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, d, o, g, q, r, l, f i
	var e, h j
	c = Fn9012(m, 1004480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15049780
	*I(p.Add(a, u(c))) = 11564676
	*I(p.Add(a, v(u(c))+8)) = c + 1004464
	d = c + 24
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544468
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 918440, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 918444, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[52]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[53]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 921652, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1003264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[54]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 8))) = e
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = r
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1003324, 8))) = h
	*J(p.Add(a, v(u(c))+v(k[59]))) = 2199023256064
	l = 18399584
	*I(p.Add(a, v(u(c))+v(k[60]))) = l
	*I(p.Add(a, v(u(c))+v(k[61]))) = l
	f = 0
	*I(p.Add(a, v(u(c))+v(k[62]))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003340, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003352, 4))) = f
	*J(p.Add(a, v(u(c))+v(k[66]))) = h
	*I(p.Add(a, v(u(c))+v(k[67]))) = 4192
	*I(p.Add(a, u(d))) = 11544240
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1004456, 8))) = h
	*I(p.Add(a, v(u(c))+v(k[63]))) = f
	*B(p.Add(a, v(u(c))+v(k[64]))) = b(f)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[68]))), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[69]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[70]))), 0, 4))) = f
	return c
}
func Fn63714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, e, t, w, x, f, y, n, z, A, C, D, E, F i
	var g, G, K, L, N, O, P, Q, o, q, r, R, S, T, V, W i
	var X, Y, Z, aa, ab, ac, ad, s i
	var d, ae, af, ag, ah j
	_, _, _ = A, P, ac
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if l == k {
		goto d
	}
	c = l
	e = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	n = t
g:
	switch n & 65535 {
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
a:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if s != 0 {
		c = s
		e = e + 4
		goto e
	}
d:
	return 0
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(f)>>3))), 0, 1))))
	if i(u(y)>>(uint(f&7)%32))&1 == 0 {
		goto a
	}
	n = f
	goto g
k:
	ah = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))))
	aa = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, j, i) i)(m, c, ah, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	goto a
j:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 1))))
	if L != 1 {
		goto l
	}
	ag = j(*U(p.Add(a, v(u(l0))+220)))
	N = *I(p.Add(a, u(c)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, c, ag, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto a
i:
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch D + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	case 7:
		goto q
	}
b:
	goto a
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	A = Fn10906(m, c, l0+20, z, 16044356)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto a
	}
c:
	return 0
q:
	K = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = d
	goto b
p:
	G = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = u(d)
	goto b
o:
	g = *I(p.Add(a, v(u(c))+4))
	ae = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))) = b(ae)
	af = j(v(d) >> 8)
	*B(p.Add(a, v(u(g))+1)) = b(af)
	*B(p.Add(a, u(g))) = b(d)
	goto b
n:
	F = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(d)
	goto b
m:
	E = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(d)
	goto b
l:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto r
	}
	r = q + o
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	T = R | S
	*B(p.Add(a, u(r))) = b(T)
s:
	goto a
r:
	V = i(*B(p.Add(a, v(u(c))+16)))
	if V != 1 {
		goto t
	}
	W = 1
	*B(p.Add(a, v(u(c))+17)) = b(W)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = Z
t:
	goto s
}
func Fn63845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 408 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 408
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 964796
	*I(p.Add(a, u(c))) = 11568720
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 928481
	*I(p.Add(a, v(u(c))+40)) = 11565980
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11550292
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4284, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 408)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63871(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, d, o, g, q, r, l, f i
	var e, h j
	c = Fn9012(m, 1004480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15051828
	*I(p.Add(a, u(c))) = 11569128
	*I(p.Add(a, v(u(c))+8)) = c + 1004464
	d = c + 24
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544468
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 918440, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 918444, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[52]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[53]))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 921652, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1003264, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[54]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[55]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[56]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 8))) = e
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = r
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1003324, 8))) = h
	*J(p.Add(a, v(u(c))+v(k[59]))) = 2199023256064
	l = 18399584
	*I(p.Add(a, v(u(c))+v(k[60]))) = l
	*I(p.Add(a, v(u(c))+v(k[61]))) = l
	f = 0
	*I(p.Add(a, v(u(c))+v(k[62]))) = f
	*I(p.Add(a, u(d))) = 11543916
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1003340, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1004456, 8))) = h
	*I(p.Add(a, v(u(c))+v(k[63]))) = f
	*B(p.Add(a, v(u(c))+v(k[64]))) = b(f)
	*I(p.Add(a, v(u(c))+v(k[65]))) = f
	*J(p.Add(a, v(u(c))+v(k[66]))) = h
	*I(p.Add(a, v(u(c))+v(k[67]))) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[68]))), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[69]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[70]))), 0, 4))) = f
	return c
}
func Fn64076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, d, c, l, f, n, t, w, o, q, x, e, y, r i
	var s i
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	h = l0 + 296112
	j = l1 + 440
	if h == j {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 696, 4)))
		if 254 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296368, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296368, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, h, j, d)
			}
		}
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = 64
	if u(c) < u(l) {
		f = c
	} else {
		f = l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296440, 4))) = f
	n = l0 + 296372
	if c == 0 {
		o = f
	} else {
		if c == 0 {
		} else {
			t = *I(p.Add(a, u(l2)))
			base.MemoryCopy(m, n, t, c)
		}
		w = *I(p.Add(a, v(u(l0))+v(k[71])))
		o = w
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))) = b(q)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1048, 4)))
	e = *I(p.Add(a, v(u(l2))+1036))
	if e == q {
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, l0+296444, l2+8, e)
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297472, 4))) = x
	*I(p.Add(a, v(u(l0))+v(k[72]))) = e
	if g&3 != 2 {
		s = 134
	} else {
		y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if g == y {
			r = 0
		} else {
			r = 134
		}
		s = r
	}
	return s
}
func Fn64111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, j, d, c, l, f, n, t, w, o, q, x, e, y, r i
	var s i
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	h = l0 + 296112
	j = l1 + 440
	if h == j {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296208, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296208, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, h, j, d)
			}
		}
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = 64
	if u(c) < u(l) {
		f = c
	} else {
		f = l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296280, 4))) = f
	n = l0 + 296212
	if c == 0 {
		o = f
	} else {
		if c == 0 {
		} else {
			t = *I(p.Add(a, u(l2)))
			base.MemoryCopy(m, n, t, c)
		}
		w = *I(p.Add(a, v(u(l0))+v(k[73])))
		o = w
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n+o)), 0, 1))) = b(q)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1048, 4)))
	e = *I(p.Add(a, v(u(l2))+1036))
	if e == q {
	} else {
		if e == 0 {
		} else {
			base.MemoryCopy(m, l0+296284, l2+8, e)
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297312, 4))) = x
	*I(p.Add(a, v(u(l0))+v(k[74]))) = e
	if g&3 != 2 {
		s = 134
	} else {
		y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if g == y {
			r = 0
		} else {
			r = 134
		}
		s = r
	}
	return s
}
func Fn64322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, d, q, e, r, s, t, c, f, k i
	var g j
	l = m.G0
	n = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(q-e) < 408 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 408
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = f
	g = 0
	*J(p.Add(a, v(u(c))+24)) = g
	*I(p.Add(a, v(u(c))+12)) = f
	*J(p.Add(a, v(u(c))+4)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = g
	k = 1
	*B(p.Add(a, v(u(c))+52)) = b(k)
	*I(p.Add(a, v(u(c))+44)) = 967186
	*I(p.Add(a, u(c))) = 11576296
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 400, 4))) = f
	*I(p.Add(a, v(u(c))+68)) = 930576
	*I(p.Add(a, v(u(c))+40)) = 11549156
	*H(p.Add(a, v(u(c))+76)) = h(k)
	*I(p.Add(a, v(u(c))+64)) = 11561408
	*I(p.Add(a, v(u(c))+20)) = c + 64
	*I(p.Add(a, v(u(c))+16)) = c + 40
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8080, 4))) = c
	return 0
a:
	r = Fn52150(m, d, 408)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, t, w, x, e, y, h, z, A, C, D, k, E i
	var F, G, K, L, l, n, N, O, P, Q, R, o, q, r, S, T i
	var U, V, W, X, Y, Z, s i
	var aa j
	_, _, _ = C, K, Q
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
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = t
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
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		c = s
		d = d + 4
		goto d
	}
c:
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>3))), 0, 1))))
	if i(u(y)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto f
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8060, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto j
	}
	N = *I(p.Add(a, u(l)))
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i, i, i, i) i)(m, c, N, n, 16044356)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8056, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 68, 4)))
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 24, 4)))
	K = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, c, k, E, 16044356)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
g:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8048, 8)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, j, i) i)(m, c, aa, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return 0
j:
	o = 0
	q = *I(p.Add(a, v(u(c))+12))
	if q == o {
		goto k
	}
	r = q + o
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	U = S | T
	*B(p.Add(a, u(r))) = b(U)
l:
	goto a
k:
	V = i(*B(p.Add(a, v(u(c))+16)))
	if V != 1 {
		goto m
	}
	W = 1
	*B(p.Add(a, v(u(c))+17)) = b(W)
	X = m.G1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = Z
m:
	goto l
}
func Fn64925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, c, k, f, l, n, o, q, d, r, s, t, w, x, y i
	var z, A, B, C, D, E, F, G, H, J, K, L, N, e, O, P i
	var g i
	var Q, R j
	_, _, _, _ = y, E, H, O
	h = m.G0
	b = h - 1536
	m.G0 = b
	c = Fn65061(m, b, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	f = 1
	if l4 == 0 {
		e = f
		goto d
	}
	l = Fn64926(m, c, l1, l3, b+1532)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = f
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	d = Fn9693(m, 128, q, 9685386)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	s = Fn11009(m, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	y = Fn11994(m, d, s, w, x, 4, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1532, 4)))
	B = Fn64927(m, c, A, l2, l3, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = B
d:
	O = Fn65062(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	g = e
g:
	m.G0 = b + 1536
	return g
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto h
	}
	m.ExcPending = 1
	goto b
a:
	D = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = Fn65062(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto c
h:
	m.G0 = b
	H = Fn9042(m, i(R))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn52473(m, 348733)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	g = 1
	goto g
e:
	return 0
}
func Fn65212(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
	} else {
		Fn9016(m, a)
		b = m.M
	}
	return l0
}
func Fn65328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var j, l, n, c, e, d, C, D, E, F, o, G, q, r, s, J i
	var t, w, K, x, L, y, f, z, A, g, h, N, O i
	j = l1 + l2
	if l2 != 0 {
		goto c
	}
	g = l1
	h = l3
a:
	N = Fn65360(m, l0, l1, g, j, h, l6)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	return N
c:
	l = l4 + l5
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = l1
	e = l3
	d = l4
d:
	if u(l) <= u(d) {
		g = c
		h = e
		goto a
	}
	if e == 0 {
		g = c
		h = e
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l0, d, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		goto e
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	G = i(*B(p.Add(a, u(d))))
	if o < 0 {
		goto f
	}
	q = -64
g:
	r = 1
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u((o&255+G*190+q)<<(uint(r)%32)+i(k[75]))), 0, 2))))
	J = i(u(s+-32512) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(J)
	t = c + r
	if u(j) <= u(t) {
		w = t
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(s)
	w = c + 2
h:
	f = w
	z = d + 2
i:
	A = e + -1
	if u(f) < u(j) {
		c = f
		e = A
		d = z
		goto d
	}
	g = f
	h = A
	goto a
e:
	if n == 0 {
		x = d
		goto j
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	x = n + K
j:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(L)
	y = 1
	f = c + y
	z = d + y
	goto i
b:
	return 0
f:
	q = -65
	goto g
}
func Fn65550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, b, c, d, t, w, h, j, k, l, n, o, x, y, z i
	var A, C, e, D, P, E, F, Q, G, H, R, I, J, S, K, T i
	var U, V, W, L, N, q, r, s, O i
	f = l3 + l4
	g = l1 + l2
	if l2 == 0 {
		r = l1
		s = l3
		goto a
	}
	if l4 == 0 {
		r = l1
		s = l3
		goto a
	}
	b = 0
c:
	c = l3 + b
	d = l1 + b
	t = d + 4
	if u(g) < u(t) {
		goto d
	}
	w = c + 4
	if u(w) <= u(f) {
		goto e
	}
d:
	h = l4 - b
	j = l2 - b
	if h < j {
		goto f
	}
	k = j
g:
	l = 0
	if k == l {
		e = l
		goto b
	}
	n = d
	o = c
	x = k
h:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if y != z {
		goto i
	}
	A = 1
	C = x + -1
	if C != 0 {
		n = n + A
		o = o + A
		x = C
		goto h
	}
	e = l
b:
	if e != 0 {
		goto j
	}
	D = j - h
k:
	return D
a:
	if l5 != 0 {
		goto l
	}
	O = g - r
m:
	return s - f + O
n:
	r = l1 + q
	s = l3 + q
	goto a
e:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = 24
	F = 1
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+F)), 0, 1))))
	G = 16
	H = 2
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+H)), 0, 1))))
	I = 8
	J = 3
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+J)), 0, 1))))
	K = P<<(uint(E)%32) | Q<<(uint(G)%32) | R<<(uint(I)%32) | S
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+F)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+J)), 0, 1))))
	L = T<<(uint(E)%32) | U<<(uint(G)%32) | V<<(uint(I)%32) | W
	if K == L {
		goto o
	}
	if u(L) < u(K) {
		goto p
	}
	N = -1
q:
	return N
f:
	k = h
	goto g
i:
	e = y - z
	goto b
j:
	D = e
	goto k
o:
	q = b + 4
	if u(g) <= u(t) {
		goto r
	}
	if u(w) < u(f) {
		b = q
		goto c
	}
r:
	goto n
p:
	N = 1
	goto q
l:
	O = 0
	goto m
}
func Fn65673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, g, e, h, j, y, k, l, n, o, q, r, s, f, t i
	var w, x, a i
	if u(l1) < 6 {
		a = 1
		goto a
	}
	b = 1
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d == 45 {
		goto c
	}
	g = 0
d:
	if d == 43 {
		goto e
	}
	e = g
f:
	if e == 0 {
		a = b
		goto a
	}
	h = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if 9 < u(h+-48) {
		a = b
		goto a
	}
	j = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 2, 1))))
	if 9 < u(j+-48) {
		a = b
		goto a
	}
	y = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if y != 58 {
		a = b
		goto a
	}
	k = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if 9 < u(k+-48) {
		a = b
		goto a
	}
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 5, 1))))
	if 9 < u(l+-48) {
		a = b
		goto a
	}
	n = k*10 + l
	if 107 < u(n+-480) {
		a = b
		goto a
	}
	o = -528
	q = n + o
	r = h*10 + j + o
	s = q*60 + r*3600
	if 50400 < u(s) {
		a = b
		goto a
	}
	if d != 45 {
		goto b
	}
	if r != 0 {
		goto b
	}
	if q == 0 {
		a = b
		goto a
	}
b:
	if l1 == 6 {
		goto g
	}
	f = l0 + 6
	t = l1 + -6
h:
	w = i(*S(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 1))))
	if base.B2i32(w == 32)|base.B2i32(u(w+-9) < 5) == 0 {
		a = 1
		goto a
	}
	x = t + -1
	if x != 0 {
		f = f + 1
		t = x
		goto h
	}
g:
	*I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4))) = s * e
	a = 0
a:
	return a
c:
	g = -1
	goto d
e:
	e = b
	goto f
}
func Fn66350(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	a := m.M
	var t, w, n, o, q, x, L, r, y, N j
	var z, A, C, c, d, g, s, D, E, e, h, F, f, G, k, O i
	var H, P, Q, l, R, J, S, T, U, V, W, X, K i
	t = l0 << 3
	w = t | 2
	z = 1
	if v(t) < 128 {
		c = z
	} else {
		n = w
		A = 1
		for {
			C = A + 1
			if 16383 < v(n) {
				n = j(v(n) >> 7)
				A = C
				continue
			}
			break
			break
		}
		c = C
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(d) < u(g) {
		s = d
	} else {
		s = g
	}
	if u(s) < 128 {
		e = z
	} else {
		o = base.I64_extend_i32_u(s)
		D = 1
		for {
			E = D + 1
			if 16383 < v(o) {
				o = j(v(o) >> 7)
				D = E
				continue
			}
			break
			break
		}
		e = E
	}
	h = e + c
	if u(d) < u(h+g) {
		F = d - h
	} else {
		F = g
	}
	if u(h) <= u(d) {
		f = F
	} else {
		f = g
	}
	G = f + h
	if u(d) < u(G) {
		K = 0
	} else {
		if c == 0 {
		} else {
			q = w
			k = 0
			for {
				O = *I(p.Add(a, u(l2)))
				if c+-1 == k {
					x = 0
				} else {
					x = 128
				}
				L = x | q&127
				*B(p.Add(a, base.MemoryEA(m, v(u(O+k)), 0, 1))) = b(L)
				H = k + 1
				if c != H {
					q = j(v(q) >> 7)
					k = H
					continue
				}
				break
				break
			}
		}
		P = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l2))) = P + c
		Q = *I(p.Add(a, v(u(l2))+4))
		*I(p.Add(a, v(u(l2))+4)) = Q - c
		if e == 0 {
		} else {
			r = base.I64_extend_i32_u(f)
			l = 0
			for {
				R = *I(p.Add(a, u(l2)))
				if e+-1 == l {
					y = 0
				} else {
					y = 128
				}
				N = y | r&127
				*B(p.Add(a, base.MemoryEA(m, v(u(R+l)), 0, 1))) = b(N)
				J = l + 1
				if e != J {
					r = j(v(r) >> 7)
					l = J
					continue
				}
				break
				break
			}
		}
		S = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l2))) = S + e
		T = *I(p.Add(a, v(u(l2))+4))
		*I(p.Add(a, v(u(l2))+4)) = T - e
		if f == 0 {
		} else {
			U = *I(p.Add(a, u(l2)))
			V = *I(p.Add(a, u(l1)))
			base.MemoryCopy(m, U, V, f)
		}
		W = *I(p.Add(a, u(l2)))
		*I(p.Add(a, u(l2))) = W + f
		X = *I(p.Add(a, v(u(l2))+4))
		K = X - f
	}
	*I(p.Add(a, v(u(l2))+4)) = K
	return base.B2i32(u(G) <= u(d))
}
func Fn66476(m *base.Module, l0 int32) {
	a := m.M
	var k, c, d, l, e, g, n, o, q, r, h, s, f, t, w, x i
	var y, z, A, C, D, E i
	var F j
	_, _, _ = t, z, D
	k = m.G0
	c = k - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	l = 0
	*B(p.Add(a, v(u(c))+8)) = b(l)
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if e&1 != 0 {
		goto e
	}
	g = 1
	n = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(e), base.Ui32(e|g)))
	if o&g == n {
		goto f
	}
e:
	Fn66496(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
f:
	Fn66477(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	if 0 < h {
		goto g
	}
	*I(p.Add(a, v(u(c))+4)) = 427604
	*I(p.Add(a, u(c))) = 1082518
	Fn66502(m, 3, 517768, 515, 195844, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
a:
	return
b:
	C = 1
	*B(p.Add(a, v(u(c))+8)) = b(C)
	D = Fn66478(m, c+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
d:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn66478(m, c+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
g:
	*I(p.Add(a, v(u(d))+144)) = h + -1
	f = *I(p.Add(a, v(u(c))+12))
	t = 0
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	x = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(w&2)))
	if u(x) < 8 {
		goto b
	}
	Fn66506(m, f, 0)
	a = m.M
	goto b
	goto b
}
