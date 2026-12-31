package p259

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p258"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn108(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, F, b, G, n, H, K, c, o, q, L, N, r, s, t i
	var O, P, w, Q, d, R, x, S, T, e, y, z, A, U, V, W i
	var X, Y, Z, aa, f, ab, B, ac, ad, g, C, ae, af, ag, ah, D i
	var E, ai, h j
	_ = ag
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 280, 4)))
	if l != 0 {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 284, 4)))
	t = F
h:
	O = Fn109(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) <= u(t) {
		goto e
	}
	w = 0
	E = 0
	if l0 == w {
		h = E
		goto f
	}
	Q = *I(p.Add(a, u(l0)))
	if Q != 0 {
		h = E
		goto f
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	h = ai
f:
	if h&4096 != 0 {
		D = w
		goto i
	}
	d = 0
	if l0 == d {
		e = d
		goto b
	}
	R = *I(p.Add(a, u(l0)))
	if R != 0 {
		e = d
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+48))
	if x == 0 {
		goto j
	}
	S = Fn1287(m, x)
	a = m.M
	y = S
k:
	z = 0
	A = Fn1277(m, y, 40, z, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 284, 4))) = A
	W = Fn109(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if u(W) <= u(A) {
		goto e
	}
	Y = Fn109(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+924))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 284, 4))) = Y
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	ab = *I(p.Add(a, u(l0)))
	if ab != 0 {
		g = f
		goto c
	}
	B = *I(p.Add(a, v(u(l0))+48))
	if B == 0 {
		goto l
	}
	ac = Fn1287(m, B)
	a = m.M
	C = ac
m:
	ae = *I(p.Add(a, v(u(l0))+924))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 284, 4)))
	ag = Fn1277(m, C, 42, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
e:
	D = 1
i:
	return D
g:
	b = 0
	if l0 == b {
		c = b
		goto d
	}
	G = *I(p.Add(a, u(l0)))
	if G != 0 {
		c = b
		goto d
	}
	n = *I(p.Add(a, v(u(l0))+48))
	if n == 0 {
		goto n
	}
	H = Fn1287(m, n)
	a = m.M
	o = H
o:
	q = 0
	L = Fn1277(m, o, 49, q, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+924))
	s = l - L
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 284, 4))) = s
	*I(p.Add(a, v(u(r))+280)) = 0
	t = s
	goto h
d:
	o = c
	goto o
n:
	K = *I(p.Add(a, v(u(l0))+44))
	c = K
	goto d
a:
	return 0
b:
	y = e
	goto k
j:
	T = *I(p.Add(a, v(u(l0))+44))
	e = T
	goto b
c:
	C = g
	goto m
l:
	ad = *I(p.Add(a, v(u(l0))+44))
	g = ad
	goto c
}
func Fn645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, j, k, l, c, n, o, q, r, b, s, d, t, w i
	var e, x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	switch f + -20 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto b
	}
c:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 527678, 263, 235956)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn654(m, l0, 10, 443, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
b:
	j = *I(p.Add(a, u(l1)))
	if j == 771 {
		goto f
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527678, 268, 235956)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn654(m, l0, 50, 267, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2496, 4)))
	if h == 0 {
		goto c
	}
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2604, 4)))
	if g != 0 {
		goto b
	}
	goto c
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(o) < 16641 {
		d = 1
		goto g
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 527678, 274, 235956)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
	Fn654(m, l0, 22, 150, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b
g:
	return d
a:
	return 0
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, h, j, k, l, n, o, q, r, c, s, t, w, x, y, d i
	var e, z, A, B, C, f, D, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2164, 4)))
	if b == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+32))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2168, 4)))
	n = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, h, j, k, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 522350, 1480, 94107)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 40, 110, c, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
b:
	t = Fn532(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522350, 1485, 94107)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 110
	e = 0
	Fn863(m, l0, d, d, e, e)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return 0
	}
a:
	return 0
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if A == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 522350, 1489, 94107)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn863(m, l0, 50, 110, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
d:
	g = 1
	*I(p.Add(a, v(u(l0))+2104)) = g
	return g
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c, D, d, g, b, j, s, k, E, F, G, J, K, L, N, t i
	var O, w, l, P, Q, R, x, n, o, S, q, y, T, z, A, U i
	var V, W, r, C, f, X, e i
	c = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 2))) = h(c)
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	g = c
	b = l2
d:
	j = g & 65535
	if u(l4) <= u(j) {
		goto e
	}
	s = 1
	k = l3 + j<<(uint(s)%32)
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	F = Fn965(m, l0, E, l1, l2, s, d+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = b
		goto a
	}
	J = i(*H(p.Add(a, u(k))))
	K = Fn502(m, l0, J, 131076)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		e = b
		goto a
	}
	N = i(*H(p.Add(a, u(k))))
	t = 772
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = Fn495(m, O, N)
	a = m.M
	if w != 0 {
		goto f
	}
	C = 0
g:
	if C == 0 {
		e = b
		goto a
	}
	f = *I(p.Add(a, v(u(d))+12))
	if u(b) <= u(f) {
		e = b
		goto a
	}
	*I(p.Add(a, u(l6))) = j
	*I(p.Add(a, u(l5))) = f
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+f<<1)), 0, 2))))
	*H(p.Add(a, u(l7))) = h(X)
	e = f
a:
	g = g + 1
	b = e
	goto d
e:
	m.G0 = d + 16
	return
b:
	return
f:
	l = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	x = w + R&8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	if n < l {
		r = l
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	if o < 0 {
		r = l
		goto c
	}
	if o != 0 {
		goto h
	}
	q = 1
i:
	if n == 0 {
		A = q
		goto j
	}
	y = 0
	T = Fn934(m, l0, t, n)
	a = m.M
	if T < y {
		goto k
	}
	z = q
l:
	A = z
j:
	U = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 116, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 1))))
	if W&8 == 0 {
	}
	r = 1 & A
c:
	C = r
	goto g
h:
	S = Fn934(m, l0, t, o)
	a = m.M
	q = base.B2i32(S < 1)
	goto i
k:
	z = y
	goto l
}
func Fn2199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, d, e, l, H, I, g, K, h, L, x, c, f, n, y, z i
	var ad, ae, N, af, ag, ah, O, o, P, ai, A, Q, R, S, T, U j
	var C, V, aj, D, ak, E, W, X, Y, q, r, s, Z, aa, F, G j
	var al, am, t, w, ab j
	ac = m.G0
	d = ac - 80
	m.G0 = d
	base.MemoryCopy(m, d+16, l1, i(64))
	e = d + 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
	N = j(v(ae) >> 56)
	*J(p.Add(a, v(u(e))+32)) = ad + N
	l = 0
	for {
		if l == -56 {
			break
		}
		H = e + l
		I = H + 56
		af = j(*B(p.Add(a, base.MemoryEA(m, v(u(H+55)), 0, 1))))
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
		*J(p.Add(a, u(I))) = af + ag&72057594037927935
		l = l + -8
		continue
		break
	}
	ah = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(e))) = ah&72057594037927935 + N
	O = 0
	o = O
	g = 0
	P = O
	for {
		if g == 64 {
			break
		}
		K = e + g
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
		A = o + ai
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(g+i(k[0]))), 0, 8)))
		R = A - Q
		*J(p.Add(a, u(K))) = R & 72057594037927935
		S = 56
		T = P + base.I64_extend_i32_u(base.B2i32(v(A) < v(o))) - base.I64_extend_i32_u(base.B2i32(v(A) < v(Q)))
		o = j(v(R)>>(uint(S)%64)) | T<<8
		g = g + 8
		P = T >> (uint(S) % 64)
		continue
		break
	}
	U = 0
	h = 0
	C = U
	V = U
	for {
		if h == 64 {
			break
		}
		L = e + h
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
		D = C + aj
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 8)))
		E = D + ak&o
		*J(p.Add(a, u(L))) = E & 72057594037927935
		W = 56
		X = V + base.I64_extend_i32_u(base.B2i32(v(D) < v(C))) + base.I64_extend_i32_u(base.B2i32(v(E) < v(D)))
		h = h + 8
		C = j(v(E)>>(uint(W)%64)) | X<<8
		V = j(v(X) >> (uint(W) % 64))
		continue
		break
	}
	x = 0
	Y = 0
	c = x
	f = x
	q = Y
	r = Y
	n = x
	for {
		if n == 56 {
			break
		}
		if 7 < u(c) {
			y = c
			z = f
			t = q
			w = r
		} else {
			if 7 < u(f) {
				y = c
				z = f
				t = q
				w = r
			} else {
				s = *J(p.Add(a, base.MemoryEA(m, v(u(d+16+f<<3)), 0, 8)))
				Z = 0
				if c&64 == 0 {
					if c == 0 {
						F = s
						G = Z
					} else {
						aa = base.I64_extend_i32_u(c)
						F = s << (uint(aa) % 64)
						G = j(v(s)>>(uint(base.I64_extend_i32_u(64-c))%64)) | Z<<(uint(aa)%64)
					}
				} else {
					F = 0
					G = s << (uint(base.I64_extend_i32_u(c+-64)) % 64)
				}
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
				*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = G
				al = *J(p.Add(a, v(u(d))+8))
				am = *J(p.Add(a, u(d)))
				y = c | 56
				z = f + 1
				t = am | q
				w = al | r
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l0+n)), 0, 1))) = b(t)
		ab = 8
		c = y + -8
		f = z
		q = j(v(t)>>(uint(ab)%64)) | w<<56
		r = j(v(w) >> (uint(ab) % 64))
		n = n + 1
		continue
		break
	}
	m.G0 = d + 80
	return
}
func Fn2577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, k, h, l, e, j, c, f, n, o, q, r i
	d = l0 + l1<<2
	g = d + 192
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 320, 1))))
	if k&1 == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if h == 0 {
		goto c
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(l)
	j = 1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+320)), 0, 4))) = j
c:
	c = l0 + l1<<2
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4))) = -1
	n = *I(p.Add(a, v(u(c))+384))
	Fn3734(m, n, 339693, 92)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+384)) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4)))
	Fn3734(m, q, 339693, 94)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+512)) = 0
	return
b:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+256)) = e
	j = e
	goto d
a:
	return
}
func Fn2843(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, w, x, d, y, z, A, k, C, f, g, l, n, c, h i
	var e, D, E, j, o, F, G, q, r, H i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if base.B2i32(s == 0) == 0 {
		goto b
	}
	t = Fn3747(m, 1089314, 521704, 22)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
b:
	x = *I(p.Add(a, v(u(l0))+4))
	d = Fn3730(m, x<<3|2, 521704, 23)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 0 {
		k = d
		goto d
	}
	A = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(A)
	k = d + 1
d:
	C = *I(p.Add(a, v(u(l0))+4))
	f = k
	g = C
	l = 0
e:
	if g < 1 {
		goto f
	}
	n = g + -1
	c = f
	h = l
	e = 24
g:
	if e < 0 {
		f = c
		g = n
		l = h
		goto e
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+n<<2)), 0, 4)))
	j = i(u(E)>>(uint(e)%32)) & 255
	o = 0
	if h|j == o {
		q = c
		r = o
		goto h
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(j&15)), 9514224, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(F)
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(j)>>4))), 9514224, 1))))
	*B(p.Add(a, u(c))) = b(G)
	q = c + 2
	r = 1
h:
	c = q
	h = r
	e = e + -8
	goto g
f:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
	return d
}
func Fn3271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, q, r, d, g, e, s, h, t, w, x, j, y i
	var k, l, b i
	_ = q
	n = m.G0
	c = n - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	b = 0
a:
	m.G0 = c + 16
	return b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if o == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = -1
	f = 0
	q = Fn3272(m, l0, 28007, f, f, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(c))+12))
	if d == -1 {
		b = f
		goto a
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	e = Fn3730(m, d, 531237, 1474)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if e == 0 {
		b = g
		goto a
	}
	h = 0
	t = Fn3272(m, l0, 28007, e, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto e
	}
	Fn3734(m, e, 531237, 1481)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = h
	goto a
d:
	j = Fn3261(m, l0, 10, 0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = 0
	if k < j {
		goto f
	}
	l = k
g:
	b = l
	goto a
b:
	return 0
e:
	*I(p.Add(a, u(l1))) = e
	b = d
	goto a
f:
	l = j
	goto g
}
func Fn3625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, d, c, g, h, k, ag, ah, N, O, P, ai, aj, e, ak, Q i
	var r, s, t, l, R, al, S, am, w, x, y, z, n, T, an, ao i
	var U, A, V, ap, aq, ar, W, as, at, X, Y, au, av, f, aw, Z i
	var C, D, E, o, aa, ax, ab, ay, F, G, H, K, q, ac, az, aA i
	var ad, L, ae, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL j
	_, _ = aq, aC
	af = m.G0
	d = af - 16
	m.G0 = d
	c = l0 + 32
	g = l1
	h = l2
	k = l3
e:
	if u(k) < 1073741824 {
		goto f
	}
	ag = Fn2811(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = ag
	N = 1073741824
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	P = d + 12
	ai = *I(p.Add(a, v(u(l0))+8))
	aj = m.G0
	e = aj - 16
	m.G0 = e
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = ak & 7
	if ai != 0 {
		goto g
	}
	r = h
	s = g
	t = N
	l = Q
h:
	if t == 0 {
		V = l
		goto b
	}
	if l != 0 {
		goto i
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aE
	Fn3606(m, e+8, O, 1)
	a = m.M
	aF = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(c))) = aF
i:
	R = c + l
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, u(R))) = b(S)
	am = al ^ S
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(am)
	w = 1
	r = r + w
	s = s + w
	t = t + -1
	l = (l + w) & 7
	goto h
f:
	if k == 0 {
		goto c
	}
	as = Fn2811(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = as
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Y = d + 8
	au = *I(p.Add(a, v(u(l0))+8))
	av = m.G0
	f = av - 16
	m.G0 = f
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = aw & 7
	if au != 0 {
		goto j
	}
	C = h
	D = g
	E = k
	o = Z
k:
	if E == 0 {
		ae = o
		goto d
	}
	if o != 0 {
		goto l
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aI
	Fn3606(m, f+8, X, 1)
	a = m.M
	aJ = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(c))) = aJ
l:
	aa = c + o
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, u(aa))) = b(ab)
	ay = ax ^ ab
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(ay)
	F = 1
	C = C + F
	D = D + F
	E = E + -1
	o = (o + F) & 7
	goto k
a:
	return 0
m:
	ap = *I(p.Add(a, v(u(d))+12))
	aq = Fn2812(m, l0, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	W = 1073741824
	g = g + W
	h = h + W
	k = k + -1073741824
	goto e
b:
	*I(p.Add(a, u(P))) = V
	m.G0 = e + 16
	goto m
g:
	x = h
	y = g
	z = N
	n = Q
n:
	if z == 0 {
		V = n
		goto b
	}
	if n != 0 {
		goto o
	}
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aG
	Fn3606(m, e+8, O, 1)
	a = m.M
	aH = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(c))) = aH
o:
	T = c + n
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	U = an ^ ao
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(U)
	*B(p.Add(a, u(T))) = b(U)
	A = 1
	x = x + A
	y = y + A
	z = z + -1
	n = (n + A) & 7
	goto n
c:
	m.G0 = d + 16
	return 1
p:
	aB = *I(p.Add(a, v(u(d))+8))
	aC = Fn2812(m, l0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
d:
	*I(p.Add(a, u(Y))) = ae
	m.G0 = f + 16
	goto p
j:
	G = h
	H = g
	K = k
	q = Z
q:
	if K == 0 {
		ae = q
		goto d
	}
	if q != 0 {
		goto r
	}
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = aK
	Fn3606(m, f+8, X, 1)
	a = m.M
	aL = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(c))) = aL
r:
	ac = c + q
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	ad = az ^ aA
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(ad)
	*B(p.Add(a, u(ac))) = b(ad)
	L = 1
	G = G + L
	H = H + L
	K = K + -1
	q = (q + L) & 7
	goto q
}
func Fn3768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, r, s, t, b, d, e, h, w, x, j, k, l, n i
	var y, z, A, B, o, q i
	f = 86400
	g = base.I32_div_s(l2, f)
	c = g + l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	t = *I(p.Add(a, u(l0)))
	b = g*-86400 + l2 + r*3600 + s*60 + t
	if b < f {
		if -1 < b {
			d = c
			e = b
		} else {
			d = c + -1
			e = b + 86400
		}
	} else {
		d = c + 1
		e = b + -86400
	}
	h = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, v(u(l0))+16))
	k = 12
	l = base.I32_div_s(j+-13, k)
	n = x + l
	y = base.I32_div_s(n*1461+9788700, i(4))
	z = base.I32_div_s((j+l*-12)*367+-367, k)
	A = base.I32_div_s(n+6800, i(100))
	B = base.I32_div_s(A*3, i(-4))
	o = d + w + y + z + B + -32075
	if o < h {
		q = h
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = o
		q = 1
	}
	return q
}
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, c, d, f, o, g, q, e, r, s, t, h, w, j, k i
	var x, y, l, z i
	n = m.G0
	b = n - 16
	m.G0 = b
	c = l2
	d = -1
c:
	if d != -1 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2147483647
	if l3 != 0 {
		goto e
	}
	g = 1
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	e = Fn2898(m, l0, l1, f, q, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	s = Fn2852(m, e, l3, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	Fn2885(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	j = h ^ 2147483647
h:
	if s != 0 {
		goto i
	}
	k = -1
j:
	c = c + 8
	d = k
	goto c
b:
	m.G0 = b + 16
	return d
d:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 524450, 69, 485097)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 196, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	g = base.B2i32(o == 0)
	goto f
a:
	return 0
g:
	j = h
	goto h
i:
	k = j
	goto j
}
func Fn5320(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, t, c, n, o, w, j, d, x, q, r, e, y, z, A, C i
	var s, f, D, E, F, k, l, G, H, g i
	h = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	n = 47
	o = Fn9470(m, l0, n)
	a = m.M
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if w == n {
		goto e
	}
	j = h
f:
	if j == 0 {
		g = h
		goto b
	}
	d = Fn3747(m, l0, 526028, 1129)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		g = h
		goto b
	}
	q = 0
	r = d + (j - l0)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(q)
	e = Fn5315(m, c, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		k = q
		l = d
		goto c
	}
	z = Fn5315(m, c+e, r+1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3734(m, d, 526028, 1142)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	if e != z {
		goto d
	}
	f = Fn1145(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	E = Fn1864(m, f, c, e<<1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		g = f
		goto b
	}
	k = f
	l = s
c:
	Fn3734(m, l, 526028, 1157)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn1146(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
b:
	m.G0 = c + 32
	return g
e:
	j = o
	goto f
a:
	return 0
d:
	k = 0
	l = s
	goto c
}
func Fn5351(m *base.Module, l0 int32, l1 int32) int32 {
	var g, h, a, j, b, k, l, n, c, o, q, r, d, s, t, u i
	var e, v, f i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 524585, 406, 27662)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 11, 786690, a, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	b = Fn3235(m, l0, l1)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch b + 2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		f = b
		goto f
	default:
	}
g:
	f = 0
f:
	return f
a:
	return 0
c:
	Fn2571(m)
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 524585, 419, 27662)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 11, 117, e, e)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
d:
	Fn2571(m)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 524585, 416, 27662)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 11, 115, d, d)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
e:
	Fn2571(m)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 524585, 413, 27662)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 11, 116, c, c)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, c, d, j, k, e, l, n, f, o, g, q, a i
	h = m.G0
	c = h - 96
	m.G0 = c
	d = 57
	if l0 == 0 {
		a = d
		goto a
	}
	j = Fn3258(m, l0, 1004420)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		a = d
		goto a
	}
	e = 58
	l = Fn3264(m, l0, c+16, 80, c+12)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l == 0 {
		a = e
		goto a
	}
	f = Fn4151(m, c+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if f == 415 {
		goto e
	}
	if f != 715 {
		a = e
		goto a
	}
	if l1 == 795 {
		goto f
	}
	if l1 != -1 {
		goto d
	}
f:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g&131072 != 0 {
		goto g
	}
h:
	a = 60
a:
	m.G0 = c + 96
	return a
b:
	return 0
d:
	a = 59
	goto a
c:
	a = 0
	goto a
g:
	*I(p.Add(b, u(l2))) = g & -65537
	goto c
e:
	if l1 == 794 {
		goto i
	}
	if l1 != -1 {
		goto d
	}
i:
	q = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 2, 1))))
	if q&1 == 0 {
		goto h
	}
	goto c
	goto c
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, c, q, h, e, j, r, k, f, d, l, s, t, n, w i
	var x, y i
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(g)
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if q < g {
		h = l3
	} else {
		h = l3 << 3
	}
	e = 0
	for {
		if h == e {
			break
		}
		j = i(u(e) >> 3)
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+j)), 0, 1))))
		k = 7
		f = e & k
		d = 1
		l = 128
		s = (0 - i(u(r)>>(uint(f^k)%32))&d) & l
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(s)
		t = i(*B(p.Add(a, v(u(l0))+80)))
		Fn3631(m, c+15, c+14, d, d, l0+128, l0+256, l0+384, l0+32, i(u(t)>>(uint(d)%32))&d)
		a = m.M
		n = l1 + j
		w = i(*B(p.Add(a, v(u(c))+14)))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		y = i(u(w&l)>>(uint(f)%32)) | i(-129)>>(uint(f)%32)&x
		*B(p.Add(a, u(n))) = b(y)
		e = e + d
		continue
		break
	}
	m.G0 = c + 16
	return 1
}
func Fn6091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, t, A, c, B, C, n, d, w, D, e, E, F, o, f i
	var x, G, g, H, J, q, h, y, K, j, r, L, N, k, O, P i
	var s, Q, z i
	l = 0
	if l0 == l {
		c = l
		goto c
	}
	b = l0
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if t == 0 {
		c = l
		goto c
	}
	A = Fn9471(m, 359435, t)
	a = m.M
	if A != 0 {
		goto k
	}
	c = b
c:
	if c == 0 {
		goto d
	}
	B = Fn3848(m, c, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	k = 22
b:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 525017, k, 133499)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 104, s, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = s
l:
	return z
d:
	n = 0
	if l0 == n {
		e = n
		goto e
	}
	d = l0
m:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if w == 0 {
		e = n
		goto e
	}
	D = Fn9471(m, 366773, w)
	a = m.M
	if D != 0 {
		goto n
	}
	e = d
e:
	if e == 0 {
		goto f
	}
	E = Fn3848(m, e, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto f
	}
	k = 27
	goto b
k:
	b = b + 20
	goto j
a:
	return 0
f:
	o = 0
	if l0 == o {
		g = o
		goto g
	}
	f = l0
o:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if x == 0 {
		g = o
		goto g
	}
	G = Fn9471(m, 357103, x)
	a = m.M
	if G != 0 {
		goto p
	}
	g = f
g:
	if g == 0 {
		goto h
	}
	H = Fn3825(m, g, l3&1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	k = 33
	goto b
n:
	d = d + 20
	goto m
h:
	q = 0
	if l0 == q {
		j = q
		goto i
	}
	h = l0
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y == 0 {
		j = q
		goto i
	}
	K = Fn9471(m, 79609, y)
	a = m.M
	if K != 0 {
		goto r
	}
	j = h
i:
	if j != 0 {
		goto s
	}
	return 1
p:
	f = f + 20
	goto o
s:
	r = 1
	L = Fn3825(m, j, i(u(l3)>>(uint(r)%32))&r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		z = r
		goto l
	}
	k = 39
	goto b
r:
	h = h + 20
	goto q
}
func Fn6368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var g, h, d, j, k, l, e, n, b, o, q, r, s, t, c, w i
	var x, y, z, f, A i
	_ = w
	if l2 != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 520283, 1216, 429473)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 786690, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
d:
	if l6 == 0 {
		goto b
	}
	if l5 == 0 {
		goto e
	}
	k = m.T0[l5].(func(*base.Module, i, i) i)(m, l2, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
e:
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = Fn5701(m, n, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		c = e
		goto c
	}
	if l7 == 0 {
		goto f
	}
	q = Fn3888(m, l0+16, l7, l8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = e
		goto c
	}
f:
	s = m.T0[l6].(func(*base.Module, i, i, i, i, i, i, i) i)(m, b, l2, l3, l4, l9, l10, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
c:
	w = Fn1260(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return c
	}
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 520283, 1228, 429473)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 524550, f, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
}
func Fn6432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, k, b, f, l, n, o, q, r, s, t, w, g, h, d, x i
	var y, z, A, B, C, j, D, e i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = -1
	*I(p.Add(a, v(u(b))+8)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	if l == c {
		goto d
	}
	n = Fn6422(m, l0, l1, l2, b, l4, l5, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 16
	return e
d:
	if l4 == 0 {
		g = c
		h = f
		goto c
	}
	q = *I(p.Add(a, v(u(l6))+4))
	r = m.T0[l4].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, q, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	e = 0
	goto b
a:
	return 0
c:
	d = Fn6755(m, l1, l2, g, h, l5, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = Fn5573(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
g:
	Fn1088(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = j
	goto b
e:
	t = *I(p.Add(a, v(u(b))+8))
	w = *I(p.Add(a, v(u(b))+12))
	g = w
	h = t
	goto c
f:
	A = *I(p.Add(a, v(u(b))+8))
	B = *I(p.Add(a, v(u(b))+12))
	Fn6756(m, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto g
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, k, b, f, l, n, o, q, r, s, t, w, g, h, d, x i
	var y, z, A, B, C, j, D, e i
	c = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	f = -1
	*I(p.Add(a, v(u(b))+8)) = f
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 8, 4)))
	if l == c {
		goto d
	}
	n = Fn6427(m, l0, l1, l2, b, l4, l5, l6)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = n
b:
	m.G0 = b + 16
	return e
d:
	if l4 == 0 {
		g = c
		h = f
		goto c
	}
	q = *I(p.Add(a, v(u(l6))+4))
	r = m.T0[l4].(func(*base.Module, i, i, i, i, i) i)(m, l1, l2, q, b+12, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	e = 0
	goto b
a:
	return 0
c:
	d = Fn6755(m, l1, l2, g, h, l5, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = Fn4220(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = y
g:
	Fn1088(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = j
	goto b
e:
	t = *I(p.Add(a, v(u(b))+8))
	w = *I(p.Add(a, v(u(b))+12))
	g = w
	h = t
	goto c
f:
	A = *I(p.Add(a, v(u(b))+8))
	B = *I(p.Add(a, v(u(b))+12))
	Fn6756(m, A, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto g
}
func Fn6889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, c, h, t, d, j, w, x, y, k, z, l, A, n, B i
	var C, g, e, o, D, b, q, r, E, F i
	if l1 == 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if s == 0 {
		goto b
	}
	f = 0
	if l1 == f {
		d = f
		goto d
	}
	c = l1
h:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if h == 0 {
		d = f
		goto d
	}
	t = Fn9471(m, 366773, h)
	a = m.M
	if t != 0 {
		goto i
	}
	d = c
d:
	if d == 0 {
		goto e
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if w != 1 {
		n = -1
		goto f
	}
	if j != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 528873, 185, 362248)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 129, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	return 0
b:
	return 1
e:
	g = 0
	if l1 == g {
		b = g
		goto g
	}
	e = l1
k:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if o == 0 {
		b = g
		goto g
	}
	D = Fn9471(m, 256168, o)
	a = m.M
	if D != 0 {
		goto l
	}
	b = e
g:
	if b == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if q == 0 {
		goto m
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if r != 0 {
		goto n
	}
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
	return 1
i:
	c = c + 20
	goto h
f:
	B = Fn3848(m, d, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	goto e
j:
	l = Fn2821(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l < 1 {
		goto c
	}
	n = l
	goto f
a:
	return 0
l:
	e = e + 20
	goto k
n:
	E = Fn3861(m, b, q, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn6944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, l, f, n, c, o, q, g, r, s, h, t, w, j, x i
	var y, k, z, A, b i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	if l1 == 0 {
		b = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if n == 0 {
		b = d
		goto a
	}
	c = 0
	o = Fn5717(m, l0+4, l1, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		b = c
		goto a
	}
	g = Fn3819(m, l1, 116464)
	a = m.M
	if g == 0 {
		goto e
	}
	r = Fn6946(m, l0+16, l0+20, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == 0 {
		b = c
		goto a
	}
e:
	h = Fn3819(m, l1, 84770)
	a = m.M
	if h == 0 {
		goto f
	}
	t = Fn6946(m, l0+24, l0+28, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		b = c
		goto a
	}
f:
	j = Fn3819(m, l1, 459957)
	a = m.M
	if j == 0 {
		goto g
	}
	x = Fn3822(m, j, l0+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = c
		goto a
	}
g:
	k = Fn3819(m, l1, 227442)
	a = m.M
	if k == 0 {
		goto h
	}
	z = Fn3845(m, k, l0+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		b = c
		goto a
	}
h:
	b = 1
a:
	return b
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = l
	goto d
b:
	return 0
}
func Fn7069(m *base.Module, l0 int32, l1 int32) int32 {
	var c, e, f, d, g, h, j, k, l, n, o, q, r, s, t, a i
	var u, b i
	c = 0
	e = Fn7070(m, l0, l1)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if e == 0 {
		b = c
		goto c
	}
	d = Fn3819(m, l1, 208884)
	if d == 0 {
		goto d
	}
	g = Fn3822(m, d, l0+40)
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto c
	}
d:
	j = Fn3819(m, l1, 35251)
	if j != 0 {
		goto a
	}
	k = Fn3819(m, l1, 226495)
	if k != 0 {
		goto a
	}
	l = Fn3819(m, l1, 35244)
	if l != 0 {
		goto a
	}
	n = Fn3819(m, l1, 484675)
	if n != 0 {
		goto a
	}
	o = Fn3819(m, l1, 111935)
	if o != 0 {
		goto a
	}
	q = Fn3819(m, l1, 66308)
	if q != 0 {
		goto a
	}
	r = Fn3819(m, l1, 155499)
	if r != 0 {
		goto a
	}
	return 1
c:
	return b
b:
	return 0
a:
	Fn2571(m)
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn2573(m, 522599, 678, 133347)
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	a = 0
	Fn2574(m, 57, 524550, a, a)
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = a
	goto c
}
func Fn7329(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, q, r, d, s, t, e, f, w, x, y i
	var z, A, g i
	var h j
	k = m.G0
	b = k - 64
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	c = b + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 12
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, u(c))) = 226619
	*I(p.Add(a, base.MemoryEA(m, v(u(b+52)), 0, 4))) = 0
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = h
	n = Fn7338(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 528414, 117, 72587)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 57, 201, d, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(120), 4)))))
	e = t + -2
	if e != 0 {
		goto c
	}
	f = -1
d:
	g = f
e:
	m.G0 = b + 64
	return g
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i, i) i)(m, l, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+12)) = 0
f:
	Fn7339(m, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = *I(p.Add(a, v(u(b))+12))
		g = A
		goto e
	}
a:
	return 0
c:
	f = e
	goto d
}
func Fn7420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, j, k, l, c, d, n, b, o, q, r, e, s, f, t, w i
	var x, y, z, g, A i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if h == 1 {
		goto c
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn2573(m, 530645, 101, 375492)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 2 {
		goto d
	}
	c = 193
e:
	d = 0
	Fn2574(m, 57, c, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	b = Fn4504(m, l3, 1, l2, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 530645, 107, 375492)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524324, e, e)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
d:
	c = 192
	goto e
f:
	f = Fn7451(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	w = Fn4515(m, b, l5, l6)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	Fn4505(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	Fn4505(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return base.B2i32(f != 0)
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if g == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, z, g)
	goto b
}
func Fn7649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, j, c, g, k, l, n, f, o, q, r, s, t, w, h, x i
	var y, d i
	e = 0
	j = m.G0
	c = j - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = e
	if l0 == 0 {
		d = e
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if g == 0 {
		d = e
		goto a
	}
	k = i(*B(p.Add(a, v(u(l0))+16)))
	if k&16 != 0 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	Fn2573(m, 528226, 856, 313662)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = 0
	Fn2574(m, 57, 237, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = f
a:
	m.G0 = c + 80
	return d
c:
	if l1 != 0 {
		goto d
	}
	h = 0
e:
	x = Fn7651(m, l0, l1, l2, l3, c+16, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = x
		goto a
	}
b:
	return 0
d:
	q = Fn2617(m, g, c+16, c+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		d = 0
		goto a
	}
	s = i(*B(p.Add(a, v(u(l0))+16)))
	t = s & 199
	*B(p.Add(a, v(u(l0))+16)) = b(t)
	w = *I(p.Add(a, v(u(c))+12))
	h = w
	goto e
}
func Fn7974(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, f, c, d, e, h, j, o, g, k, q, l, r, s i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if f < 0 {
		goto c
	}
	c = f
d:
	d = Fn9478(m, l1)
	a = m.M
	e = c + d
	if 2147483640 <= u(e) {
		goto e
	}
	if 10 < u(e) {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(e)
	g = l0
g:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l1, d)
a:
	k = g + d
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	q = *I(p.Add(a, u(l2)))
	if f < 0 {
		goto h
	}
	l = l2
i:
	base.MemoryCopy(m, k, l, c)
b:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+c)), 0, 1))) = b(r)
	return
e:
	Fn9654(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = n
	goto d
f:
	h = e | 7
	j = Fn9012(m, h+1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
		*I(p.Add(a, u(l0))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = h + -2147483647
		g = j
		goto g
	}
j:
	return
h:
	l = q
	goto i
}
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, g, b, h, j, c, n, k, d, o, q, r, e, s, t, w i
	var f, x i
	l = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = g - b
	if g == b {
		goto d
	}
	j = h << 1
e:
	if u(h) < 2147483647 {
		goto f
	}
	c = -1
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k != 3643 {
		goto h
	}
	d = Fn9055(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = d
	if b == 0 {
		f = d
		goto c
	}
	m.T0[k].(func(*base.Module, i))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto i
	}
	w = *I(p.Add(a, u(l0)))
	f = w
c:
	*I(p.Add(a, u(l1))) = f + (n - b)
	*I(p.Add(a, v(u(l0))+4)) = 3644
	x = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l2))) = x + c&-4
	return
d:
	j = 4
	goto e
f:
	c = j
	goto g
b:
	Fn7932(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = Fn9061(m, b, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = e
	f = e
	goto c
a:
	return
i:
	m.ExcPending = 0
	m.G0 = l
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
func Fn8539(m *base.Module) {
	a := m.M
	var e, f, g, j, l, n, o, q, r, s, c, t, w, x, y, z i
	var A, d, C, D i
	_, _, _ = j, q, y
	e = base.AtomicLoad32_8u(m, i(0), i(17641624))
	if e&1 != 0 {
		goto b
	}
	f = Fn8947(m, 17641624)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	j = Fn9255(m, 3649, 0, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn8949(m, 17641624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641611, 1))))
	if -1 < o {
		goto c
	}
	q = 0
	*I(p.Add(a, k[2])) = 2
	r = *I(p.Add(a, k[3]))
	c = r
d:
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(t)
	w = 19777
	*H(p.Add(a, u(c))) = h(w)
	x = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641623, 1))))
	if -1 < x {
		goto e
	}
	y = 0
	*I(p.Add(a, k[5])) = 2
	z = *I(p.Add(a, k[6]))
	d = z
f:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(C)
	D = 19792
	*H(p.Add(a, u(d))) = h(D)
	return
a:
	return
c:
	s = 2
	*B(p.Add(a, k[1])) = b(s)
	c = 17641600
	goto d
e:
	A = 2
	*B(p.Add(a, k[4])) = b(A)
	d = 17641612
	goto f
}
func Fn8949(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, c, n, f, o, d, q, r, g, s, t, w, x, y, z, A i
	var C, D, h, e, E, F, j, G, H i
	_ = F
	l = m.G0
	c = l - 48
	m.G0 = c
	n = 1
	base.AtomicStore32_8(m, l0, i(0), n)
	f = 17641964
	o = i(*B(p.Add(a, base.MemoryEA(m, 17641964, 0, 1))))
	if o&15 != 0 {
		goto b
	}
	d = 0
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if q == d {
		g = d
		goto c
	}
b:
	r = Fn9547(m, f, 0)
	a = m.M
	g = r
c:
	if g != 0 {
		goto d
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	t = 1
	*B(p.Add(a, v(u(l0))+1)) = b(t)
	w = Fn9550(m, 17641964)
	a = m.M
	if w == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 383740
	Fn8984(m, 34987, c+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 383740
	Fn8984(m, 66605, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 383740
	Fn8984(m, 35014, c+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if s&4 == 0 {
		goto h
	}
	z = 17641988
	A = *I(p.Add(a, base.MemoryEA(m, 17641988, 0, 4)))
	if A != 0 {
		goto i
	}
	C = Fn9521(m, z, -1)
	a = m.M
	j = C
j:
	if j != 0 {
		goto g
	}
h:
	m.G0 = c + 48
	return
f:
	m.ExcPending = 0
	m.G0 = c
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
	return
i:
	D = *I(p.Add(a, base.MemoryEA(m, 17641988, 12, 4)))
	if D == 0 {
		goto k
	}
	h = 17641996
l:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17641996, 0, 4)))
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
	if e != E {
		goto l
	}
	F = Fn9368(m, h, 2147483647)
	a = m.M
k:
	j = 0
	goto j
}
func Fn9435(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, d, k, l, n, o j
	var q, r, e, x, y, z, f, s, c, g, h, t i
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	q = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, v(u(l0))+40))
	d = w + base.I64_extend_i32_s(q-r)
	k = *J(p.Add(a, v(u(l0))+104))
	if k == 0 {
		goto b
	}
	if k <= d {
		f = q
		s = r
		goto c
	}
b:
	e = Fn9379(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if -1 < e {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, v(u(l0))+40))
	f = y
	s = z
c:
	*J(p.Add(a, v(u(l0))+104)) = -1
	*I(p.Add(a, v(u(l0))+100)) = f
	*J(p.Add(a, v(u(l0))+112)) = d + base.I64_extend_i32_s(s-f)
	return -1
e:
	l = d + 1
	c = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, v(u(l0))+8))
	n = *J(p.Add(a, v(u(l0))+104))
	if n == 0 {
		h = g
		goto a
	}
	o = n - l
	if base.I64_extend_i32_s(g-c) <= o {
		h = g
		goto a
	}
	h = c + base.I32_wrap_i64(o)
a:
	*I(p.Add(a, v(u(l0))+100)) = h
	t = *I(p.Add(a, v(u(l0))+40))
	*J(p.Add(a, v(u(l0))+112)) = l + base.I64_extend_i32_s(t-c)
	if u(t) < u(c) {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))) = b(e)
f:
	return e
d:
	return 0
}
func Fn9592(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var d, e, f, g, h, a i
	var b, k, c, l j
	d = 1
	b = l1 & 9223372036854775807
	k = 9223090561878065152
	if b == k {
		goto b
	}
	e = base.B2i32(v(k) < v(b))
c:
	if e != 0 {
		a = d
		goto a
	}
	c = l3 & 9223372036854775807
	l = 9223090561878065152
	if c == l {
		goto d
	}
	f = base.B2i32(v(l) < v(c))
e:
	if f != 0 {
		a = d
		goto a
	}
	if base.B2i32(l2|l0|(c|b) == 0) == 0 {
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
	if g == 0 {
		goto j
	}
	return -1
g:
	if l1 == l3 {
		goto k
	}
	h = base.B2i32(l3 < l1)
l:
	if h == 0 {
		goto m
	}
	return -1
j:
	return base.B2i32(l0^l2|(l1^l3) != 0)
h:
	g = base.B2i32(v(l0) < v(l2))
	goto i
m:
	a = base.B2i32(l0^l2|(l1^l3) != 0)
	goto a
k:
	h = base.B2i32(v(l2) < v(l0))
	goto l
}
func Fn10035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, q, r, s, e, t, f, c, d, w, g, x i
	var y, z, A, C, D, E, F, G, H, J, K, L, N, O, P, h i
	var Q i
	j = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))) = b(j)
	k = *I(p.Add(a, u(l2)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 552, 4)))
	m.T0[l].(func(*base.Module, i))(m, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l2))+106)))
	if o != 1 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	m.T0[r].(func(*base.Module, i, i))(m, l0, 1)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
b:
	e = 0
	*B(p.Add(a, v(u(l2))+106)) = b(e)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if t == e {
		goto c
	}
	f = 0
	c = f
	d = f
d:
	w = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w+c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+c)), 0, 4)))
	z = *I(p.Add(a, u(l2)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 536, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, l2, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	m.T0[F].(func(*base.Module, i, i, i))(m, g, y, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 536, 4)))
	K = m.T0[J].(func(*base.Module, i, i) i)(m, l2, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(l2))+106)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 106, 1))))
	P = N | O
	*B(p.Add(a, v(u(l2))+106)) = b(P)
	h = d + 1
	Q = *I(p.Add(a, v(u(l0))+8))
	if u(h) < u(Q) {
		c = c + 4
		d = h
		goto d
	}
c:
	return
}
func Fn10067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, b, t, w, x, d, e, h, j, k, l, y, z, n, A, C i
	var D, E, o, q, F, r, f, g, c i
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if t != 1 {
		c = 0
		goto a
	}
	w = Fn12001(m, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		c = 1
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if e == 0 {
		goto c
	}
	h = e
	j = d
	k = d + 4
d:
	l = 1
	y = Fn10068(m, h, l1, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		c = l
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 264, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = *I(p.Add(a, v(u(b))+12))
	if D != 0 {
		r = o
		goto e
	}
	q = Fn10065(m, l1, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if q == 0 {
		c = l
		goto a
	}
	r = q
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = r
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = g
	if g != 0 {
		h = g
		j = f
		k = f + 4
		goto d
	}
c:
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn10077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, g, h, d, k, c, l, n, s, t, e, w, f, o, x i
	var y, q i
	var z, A j
	r = m.G0
	b = r - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if k == 0 {
		goto a
	}
	c = k
	l = d
	n = d + 4
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	*I(p.Add(a, v(u(b))+24)) = h
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 304, 4)))
	z = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = z
	e = m.T0[t].(func(*base.Module, i, i, i) i)(m, c, b+16, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if e != 0 {
		goto d
	}
	q = 0
e:
	m.G0 = b + 32
	return q
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	*I(p.Add(a, v(u(b))+24)) = h
	A = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = A
	x = Fn12012(m, l0, b+8, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	q = x
	goto e
d:
	if e == c {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = e
f:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o != 0 {
		c = o
		l = f
		n = f + 4
		goto c
	}
	goto a
b:
	return 0
}
func Fn10698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, j, k, l, n, o, q, r, s, t, w, e, x, y i
	var z, A, f, C, D, E, F, G, g i
	h = m.G0
	c = h - 64
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto d
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j&k != 0 {
		goto a
	}
c:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(e)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	x = Fn10683(m, l0, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	A = i(*B(p.Add(a, v(u(l0))+146)))
	if A != 0 {
		goto e
	}
	f = 0
f:
	C = i(*B(p.Add(a, v(u(l0))+145)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 44, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i, i) i)(m, l1, x, f, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = F
g:
	m.G0 = c + 64
	return g
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	g = t
	goto g
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if l != 1 {
		goto h
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if n == 0 {
		goto c
	}
	goto a
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))))
	if q != 1 {
		goto c
	}
	goto a
b:
	return 0
e:
	f = z
	goto f
}
func Fn10802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, d i
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 412, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	base.MemoryFill(m, b+8, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 1
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, l1, b+8, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
f:
	m.G0 = b + 48
	return d
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
	goto f
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto g
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if j == 0 {
		goto c
	}
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 1 {
		goto c
	}
	goto a
b:
	return 0
}
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, j, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, C, D, d i
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto d
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f&g != 0 {
		goto a
	}
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 304, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto e
	}
	base.MemoryFill(m, b+8, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 2
e:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 68, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, l1, b+8, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
f:
	m.G0 = b + 48
	return d
a:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	d = q
	goto f
d:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 1 {
		goto g
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if j == 0 {
		goto c
	}
	goto a
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1690, 1))))
	if l != 1 {
		goto c
	}
	goto a
b:
	return 0
}
func Fn10913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, c, e, k, l, n, o, q, r, s, t, w, x, y, f i
	var z, A, g, C i
	var D j
	_ = k
	d = 0
	h = m.G0
	c = h - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(d)
	*I(p.Add(a, v(u(c))+20)) = 84
	*I(p.Add(a, v(u(c))+16)) = 15078284
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = c + 25
	e = 0
	k = Fn28812(m, 30, l1, e, e, c+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(c))+8))
	o = *I(p.Add(a, v(u(c))+12))
	q = *I(p.Add(a, v(u(c))+16))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, n, o, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+24)))
	if A != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+20)) = g
	*B(p.Add(a, v(u(c))+24)) = b(g)
	C = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, C)
	a = m.M
b:
	m.G0 = c + 112
	return t
a:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if y != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+20)) = f
	*B(p.Add(a, v(u(c))+24)) = b(f)
	z = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, z)
	a = m.M
c:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn10973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, d, s, t, f, g, w, h, j, x, y, z, k, l, A, C i
	var n, o, D, c, b, q, r, E, F, G, J i
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	switch d + -1 {
	case 0:
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
		if u(l3) < u(f) {
			g = l3
		} else {
			g = f
		}
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		c = g
		b = w
	case 1:
		h = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
		if u(l3) < u(h) {
			j = l3
		} else {
			j = h
		}
		x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		c = j
		b = x
	case 2:
		y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
		k = y | z<<16
		if u(l3) < u(k) {
			l = l3
		} else {
			l = k
		}
		A = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
		C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
		c = l
		b = A | C<<16
	case 3:
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if u(l3) < u(n) {
			o = l3
		} else {
			o = n
		}
		D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		c = o
		b = D
	default:
		c = e
		b = e
	}
	q = *I(p.Add(a, v(u(l0))+144))
	if u(l3) < u(b) {
		r = l3
	} else {
		r = b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i, i, i) i)(m, q, t, c, s, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		return 0
	}
	return G
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, k, U, q, V, W, X, Y, r, s, n, Z, t, o, l, h i
	var g, e, aa, w, x, f, ab, ac, ad, ae, y i
	var c, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at j
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, d, z, A j
	var C, D, E, F, G, K, b, L, N, O, P, Q, R, S j
	_ = ac
	T = m.G0
	k = T - 16
	m.G0 = k
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if q != 0 {
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	n = V
	c = 0
c:
	switch n {
	case 0:
		K = c
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	default:
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(aa+n+-8)), 0, 8)))
	z = 56
	A = 65280
	C = 40
	D = 16711680
	E = 24
	F = 4278190080
	G = 8
	K = d<<(uint(z)%64) | d&A<<(uint(C)%64) | (d&D<<(uint(E)%64) | d&F<<(uint(G)%64)) | (j(v(d)>>(uint(G)%64))&F | j(v(d)>>(uint(E)%64))&D | (j(v(d)>>(uint(C)%64))&A | j(v(d)>>(uint(z)%64))))
d:
	b = K
a:
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = b<<(uint(L)%64) | b&N<<(uint(O)%64) | (b&P<<(uint(Q)%64) | b&R<<(uint(S)%64)) | (j(v(b)>>(uint(S)%64))&R | j(v(b)>>(uint(Q)%64))&P | (j(v(b)>>(uint(O)%64))&N | j(v(b)>>(uint(L)%64))))
	w = i(u(U+7) >> 3)
	x = 8
	if u(w) < u(x) {
		goto l
	}
	f = x
m:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(f) < u(ab) {
		goto n
	}
	ac = Fn28750(m, l1, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto o
	}
n:
	if f == 0 {
		goto p
	}
	ae = *I(p.Add(a, u(l1)))
	y = 8
	base.MemoryCopy(m, ae, k+y-f+y, f)
p:
	*I(p.Add(a, v(u(l1))+8)) = 15060140
	*I(p.Add(a, v(u(l1))+4)) = f
	m.G0 = k + 16
	return l1
b:
	W = *I(p.Add(a, v(u(l0))+144))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 2))))
	Y = i(*B(p.Add(a, v(u(l0))+148)))
	r = -1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	n = s
	c = base.I64_extend_i32_u(i(u(X)>>(uint(Y)%32))&i(j(r<<(uint(q)%32))^j(r))) << (uint(base.I64_extend_i32_u(s<<3)) % 64)
	goto c
k:
	e = *I(p.Add(a, v(u(l0))+4))
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	aC = j(*B(p.Add(a, v(u(e))+4)))
	aD = j(*B(p.Add(a, v(u(e))+3)))
	aE = j(*B(p.Add(a, v(u(e))+2)))
	aF = j(*B(p.Add(a, v(u(e))+1)))
	aG = j(*B(p.Add(a, u(e))))
	b = aA<<8 | aB | aC<<16 | aD<<24 | aE<<32 | aF<<40 | aG<<48 | c
	goto a
j:
	g = *I(p.Add(a, v(u(l0))+4))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	aw = j(*B(p.Add(a, v(u(g))+3)))
	ax = j(*B(p.Add(a, v(u(g))+2)))
	ay = j(*B(p.Add(a, v(u(g))+1)))
	az = j(*B(p.Add(a, u(g))))
	b = au<<8 | av | aw<<16 | ax<<24 | ay<<32 | az<<40 | c
	goto a
i:
	h = *I(p.Add(a, v(u(l0))+4))
	ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 3, 1))))
	aq = j(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	ar = j(*B(p.Add(a, v(u(h))+2)))
	as = j(*B(p.Add(a, v(u(h))+1)))
	at = j(*B(p.Add(a, u(h))))
	b = ap<<8 | aq | ar<<16 | as<<24 | at<<32 | c
	goto a
h:
	l = *I(p.Add(a, v(u(l0))+4))
	al = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	am = j(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	an = j(*B(p.Add(a, v(u(l))+1)))
	ao = j(*B(p.Add(a, u(l))))
	b = al<<8 | am | an<<16 | ao<<24 | c
	goto a
g:
	o = *I(p.Add(a, v(u(l0))+4))
	ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aj = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	ak = j(*B(p.Add(a, u(o))))
	b = ai<<8 | aj | ak<<16 | c
	goto a
f:
	t = *I(p.Add(a, v(u(l0))+4))
	ag = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	b = ag<<8 | ah | c
	goto a
e:
	Z = *I(p.Add(a, v(u(l0))+4))
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	b = c | af
	goto a
l:
	f = w
	goto m
o:
	return 0
}
func Fn11094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var j, F, d, l, e, a, n, o, q, r, s, t, w, x, y, z i
	var A, B, f, G, C, H, D, J, g, E, h, b i
	switch l0 + -16 {
	case 0, 8, 9, 10, 11, 12, 13, 14:
		goto k
	case 1:
		goto l
	default:
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
	D = l0 + -1
	if 30 < u(D) {
		g = 3
		goto p
	}
	J = *I(p.Add(c, base.MemoryEA(m, v(u(D<<2)), 9975628, 4)))
	g = J
p:
	switch g {
	case 0:
		h = l1
		goto c
	case 1, 13:
		goto d
	case 2:
		goto q
	case 3, 4, 7, 10:
		goto e
	case 5, 8, 12:
		goto r
	case 6:
		goto s
	case 9, 11, 14:
		goto f
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	case 18:
		goto w
	case 19:
		goto x
	default:
	}
	switch g + -244 {
	case 0:
		goto d
	case 1, 7, 11:
		goto y
	default:
	case 5:
		goto z
	case 6:
		goto A
	case 8:
		goto B
	case 9, 10:
		h = l1
		goto c
	}
s:
	h = 0
c:
	b = h
a:
	return b
m:
	s = 0
	t = l1 - base.B2i32(l4 != s) - base.B2i32(l1 != s)&(l5^1)
	w = 65
	if u(t) < u(w) {
		goto C
	}
	x = w
D:
	y = x - l4
	z = 9
	A = base.I32_div_s(y, z)
	B = -9
	f = 2
	G = *I(p.Add(c, base.MemoryEA(m, v(u((A*B+y)<<(uint(f)%32)+i(k[7]))), 0, 4)))
	C = base.I32_div_s(l4, z)
	H = *I(p.Add(c, base.MemoryEA(m, v(u((C*B+l4)<<(uint(f)%32)+i(k[7]))), 0, 4)))
	return G + (A+C)<<(uint(f)%32) + H
l:
	if l3 == 0 {
		goto E
	}
	return i(u(l1+7) >> 3)
o:
	o = 8
	q = base.I32_div_s(l2+7, o)
	if 4 < u(q) {
		goto F
	}
	r = q
G:
	return r
n:
	if l2 < 256 {
		goto H
	}
	n = 2
I:
	return n
k:
	j = l0 + -1
	if 30 < u(j) {
		d = 3
		goto J
	}
	F = *I(p.Add(c, base.MemoryEA(m, v(u(j<<2)), 9975628, 4)))
	d = F
J:
	switch d {
	case 0:
		e = l1
		goto g
	case 1, 13:
		goto h
	case 2:
		goto K
	case 3, 4, 7, 10:
		goto i
	case 5, 8, 12:
		goto L
	case 6:
		goto M
	case 9, 11, 14:
		goto j
	case 15:
		goto N
	case 16:
		goto O
	case 17:
		goto P
	case 18:
		goto Q
	case 19:
		goto R
	default:
	}
	switch d + -244 {
	case 0:
		goto h
	case 1, 7, 11:
		goto S
	default:
	case 5:
		goto T
	case 6:
		goto U
	case 8:
		goto V
	case 9, 10:
		e = l1
		goto g
	}
M:
	e = 0
g:
	a = e
b:
	return a
O:
	a = i(u(l1) >> 3)
	goto b
S:
	a = 12
	goto b
U:
	a = 11
	goto b
V:
	a = 10
	goto b
T:
	a = 9
	goto b
Q:
	if 20 <= u(l1) {
		goto W
	}
	a = 5
	goto b
L:
	a = 8
	goto b
X:
	a = i(u(l1+-19)>>1) + 4
	goto b
i:
	a = 4
	goto b
P:
	if 20 <= u(l1) {
		goto X
	}
	goto i
Y:
	a = i(u(l1+-10)>>1) + 3
	goto b
j:
	a = 3
	goto b
R:
	if 11 <= u(l1) {
		goto Y
	}
	goto j
K:
	a = 2
	goto b
h:
	a = 1
	goto b
N:
	if u(l1) < 256 {
		goto Z
	}
	l = 2
aa:
	a = l + l1
	goto b
Z:
	l = 1
	goto aa
W:
	a = i(u(l1+-19)>>1) + 5
	goto b
H:
	n = 1
	goto I
F:
	r = o
	goto G
E:
	return i(u(l1) >> 3)
C:
	x = t
	goto D
u:
	b = i(u(l1) >> 3)
	goto a
y:
	b = 12
	goto a
A:
	b = 11
	goto a
B:
	b = 10
	goto a
z:
	b = 9
	goto a
w:
	if 20 <= u(l1) {
		goto ab
	}
	b = 5
	goto a
r:
	b = 8
	goto a
ac:
	b = i(u(l1+-19)>>1) + 4
	goto a
e:
	b = 4
	goto a
v:
	if 20 <= u(l1) {
		goto ac
	}
	goto e
ad:
	b = i(u(l1+-10)>>1) + 3
	goto a
f:
	b = 3
	goto a
x:
	if 11 <= u(l1) {
		goto ad
	}
	goto f
q:
	b = 2
	goto a
d:
	b = 1
	goto a
t:
	if u(l1) < 256 {
		goto ae
	}
	E = 2
af:
	b = E + l1
	goto a
ae:
	E = 1
	goto af
ab:
	b = i(u(l1+-19)>>1) + 5
	goto a
}
func Fn11542(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var L, c, N, s, O, P, t, Q, R, S, T, U, e, f, w, x i
	var V, o, y, W, X, z, Y, A, g, C, D, Z, aa, q, r, E i
	var ab, h, l, ac, F, ad, G, d, n i
	var H, J, K j
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 232, 4)))
	t = m.T0[P].(func(*base.Module, i, i, i) i)(m, s, c+8, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		K = j(-9223372036854775807 - 1)
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	S = *I(p.Add(a, v(u(c))+28))
	T = *I(p.Add(a, v(u(c))+24))
	U = *I(p.Add(a, v(u(c))+20))
	e = *I(p.Add(a, v(u(c))+8))
	f = *I(p.Add(a, v(u(c))+12))
	w = *I(p.Add(a, v(u(c))+16))
	if f|e != 0 {
		goto e
	}
	A = 0
f:
	g = c + 8
	C = 0
	if base.B2i32(f|e|w != C) == C {
		goto g
	}
	D = 32
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if Z == 0 {
		d = D
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if aa == 0 {
		d = D
		goto a
	}
	q = 0
	r = *I(p.Add(a, v(u(g))+4))
	if r == 0 {
		n = q
		goto b
	}
	E = *I(p.Add(a, v(u(g))+8))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[8]))), 0, 1))))
	if u(E) <= u(ab) {
		n = q
		goto b
	}
	h = 2
	if r != h {
		d = h
		goto a
	}
	l = *I(p.Add(a, u(g)))
	if l&3 != 0 {
		d = h
		goto a
	}
	ac = base.I32_rem_u_s(l, i(100))
	if ac != 0 {
		G = 1
		goto h
	}
	F = 0
	ad = base.I32_rem_u_s(l, i(400))
	G = base.B2i32(l != F) & base.B2i32(ad == F)
h:
	if E != 29 {
		d = h
		goto a
	}
	if G == 0 {
		d = h
		goto a
	}
	n = q
b:
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	H = base.I64_extend_i32_u(S + (T*60 + U*3600))
	if R != 0 {
		goto i
	}
	J = H
j:
	K = base.I64_extend_i32_s(A)*86400 + J
d:
	m.G0 = c + 48
	return K
c:
	return 0
e:
	x = e*365 + f*31 + w + -31
	if 2 < u(f) {
		goto k
	}
	o = e + -1
	y = x
l:
	W = base.I32_div_s(o, i(4))
	X = base.I32_div_s(o, i(100))
	z = 3
	Y = base.I32_div_s(X*z+z, i(-4))
	A = W + y + Y
	goto f
k:
	V = base.I32_div_s(f<<2+23, i(-10))
	o = e
	y = x + V
	goto l
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = d
	n = 1
	goto b
g:
	d = 8
	goto a
i:
	J = 0 - H
	goto j
}
func Fn12018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, n, o, c, b, d, q, e, r, s, t, w, x, y, z, f i
	var A, B, C, D, E, F, g, G, h, j, H, k, J, K, L, N i
	var O i
	_, _, _, _, _ = l, w, C, E, N
	l = Fn9813(m, l2, 40)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o == 1 {
		j = 0
		goto b
	}
	c = 0
	b = c
	d = c
c:
	q = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q+b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 220, 4)))
	m.T0[s].(func(*base.Module, i, i, i, i))(m, e, l1, l2, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn9813(m, l2, 32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 664, 4)))
	f = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9478(m, f)
	a = m.M
	C = Fn28764(m, l2, f, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn9813(m, l2, 32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = d + 1
	G = *I(p.Add(a, v(u(l0))+128))
	h = G + -1
	if u(g) < u(h) {
		b = b + 4
		d = g
		goto c
	}
	j = h
b:
	H = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+j<<2)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 220, 4)))
	m.T0[K].(func(*base.Module, i, i, i, i))(m, k, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9813(m, l2, 41)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		return
	}
a:
	return
}
func Fn12050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, h, c, j, w, x, y, z, A, C, D, l, E, F, e i
	var f, d, n, g, G, o, H, q, r, J, s i
	t = m.G0
	b = t - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	h = l0
	c = l1
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 84, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto c
	}
	A = *I(p.Add(a, u(c)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 98, 1))))
	if C != 245 {
		goto c
	}
	D = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	e = 1235
	f = 0
	d = -40
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[9]))), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[10]))), 0, 4)))
	if e < g {
		goto d
	}
	if n+g <= e {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	o = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(e-g)<<(uint(o)%32)+f<<(uint(o)%32))), 0, 4)))
	r = H
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l2
	Fn25222(m, l, 1, 1235, r, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	s = h + -1
	if s != 0 {
		h = s
		c = c + 4
		goto f
	}
	goto a
b:
	return
e:
	r = 433701
	goto h
d:
	q = d + 4
	if q != 0 {
		f = n + f
		d = q
		goto g
	}
	goto e
	goto e
}
func Fn12077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q d
	var r, s, t, w, f, x, g, e, h, y, j, z, k, l, A, n i
	var C, D, c, E, F, o i
	q = Fn12073(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if s != 0 {
		o = 0
		goto c
	}
	t = Fn52026(m, q, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f&2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
d:
	if f == 4 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if y != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	A = base.I32_div_s(z+k, l)
	n = 2
	C = *I(p.Add(a, v(u(l1))+4))
	D = base.I32_div_s(C+k, l)
	c = j
f:
	if u(j+A<<(uint(n)%32)+D<<(uint(n)%32)) <= u(c) {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if E == 0 {
		c = c + 4
		goto f
	}
b:
	o = l1
c:
	return o
a:
	return 0
g:
	F = 0
	*B(p.Add(a, v(u(l1))+12)) = b(F)
	goto b
}
func Fn12402(m *base.Module, l0 int32) {
	a := m.M
	var c, e i
	var d, f j
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 2))) = h(c)
	d = 0
	*J(p.Add(a, u(l0))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = c
	e = 1
	*B(p.Add(a, v(u(l0))+40)) = b(e)
	*B(p.Add(a, v(u(l0))+30)) = b(e)
	*I(p.Add(a, v(u(l0))+60)) = c
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+44)) = c
	*J(p.Add(a, v(u(l0))+32)) = d
	*B(p.Add(a, v(u(l0))+64)) = b(c)
	*B(p.Add(a, v(u(l0))+56)) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+23)), 0, 4))) = c
	f = *J(p.Add(a, base.MemoryEA(m, 0, 9912664, 8)))
	*J(p.Add(a, v(u(l0))+72)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8))) = d
	*I(p.Add(a, v(u(l0))+112)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+124)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4))) = c
	*I(p.Add(a, v(u(l0))+128)) = 14814388
	*I(p.Add(a, v(u(l0))+132)) = l0 + 128
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(c)
	return
}
func Fn12471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, c, g, h, e, k, l, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_ = n
	f = m.G0
	d = f - 16
	m.G0 = d
	c = Fn9646(m, d+4, 412644)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	e = Fn52206(m, 12, 16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9755492
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(base.B2i32(h&255 == 5))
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
	l = m.ExcPending
	if l != 0 {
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
func Fn12661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q d
	var r, s, t, w, f, x, g, e, h, y, j, z, k, l, A, n i
	var C, D, c, E, F, o i
	q = Fn12225(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if s != 0 {
		o = 0
		goto c
	}
	t = Fn52026(m, q, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = Fn28811(m, l1, 30, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f&2 == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 65
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 99
	e = 4
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(g+e)), 0, 4))) = 999999999
	h = e + 4
	if h != 32 {
		e = h
		goto e
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
d:
	if f == 4 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if y != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = *I(p.Add(a, u(l1)))
	k = 8
	l = 9
	A = base.I32_div_s(z+k, l)
	n = 2
	C = *I(p.Add(a, v(u(l1))+4))
	D = base.I32_div_s(C+k, l)
	c = j
f:
	if u(j+A<<(uint(n)%32)+D<<(uint(n)%32)) <= u(c) {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if E == 0 {
		c = c + 4
		goto f
	}
b:
	o = l1
c:
	return o
a:
	return 0
g:
	F = 0
	*B(p.Add(a, v(u(l1))+12)) = b(F)
	goto b
}
func Fn13072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, c, e i
	var G d
	var H j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 84, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch h {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	case 4:
		goto f
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(c)
	return c
b:
	e = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = e
	return e
e:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 132, 4)))
	H = m.T0[A].(func(*base.Module, i) j)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if D != 1 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
f:
	x = Fn13069(m, l0, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
d:
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 4)))
	G = m.T0[q].(func(*base.Module, i) d)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if s != 1 {
		goto h
	}
	base.MemoryFill(m, l1, i(0), i(40))
	goto b
c:
	l = Fn13068(m, l0, l1, l2)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
a:
	return 0
h:
	t = Fn27283(m, G, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
g:
	E = Fn27284(m, H, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return E
}
func Fn13125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, f, l, g, d, n, o, q, r, e, s, t i
	var k j
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = 0
	*I(p.Add(a, v(u(c))+140)) = l4
	*I(p.Add(a, v(u(c))+136)) = l3
	*I(p.Add(a, v(u(c))+132)) = l2
	*I(p.Add(a, v(u(c))+128)) = l1
	f = 0
	*B(p.Add(a, v(u(c))+124)) = b(f)
	*I(p.Add(a, v(u(c))+120)) = l4
	*I(p.Add(a, v(u(c))+116)) = l3
	*I(p.Add(a, v(u(c))+112)) = l2
	*I(p.Add(a, u(c))) = 9927408
	if l4 == f {
		g = f
	} else {
		l = Fn9478(m, l4)
		a = m.M
		g = l
	}
	*I(p.Add(a, v(u(c))+60)) = g
	*I(p.Add(a, v(u(c))+56)) = l4
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = k
	*I(p.Add(a, u(c))) = 9921212
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	n = 65535
	*H(p.Add(a, v(u(c))+192)) = h(n)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+48)) = 2
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 76, 4)))
	if e == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 384, 4)))
		if u(s+-15) < 2 {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 400, 4)))
			*I(p.Add(a, v(u(e))+400)) = t + 1
		}
	}
	return c
}
func Fn13481(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var f, t, l, w, n, g, d, x, y, z, A, C, D, E, F, G i
	var K, c, e, L, N, O, P, Q, R, o, k, q, S, T, U, r i
	var V i
	var s, W j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	if f == 0 {
		t = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(t)
		return l0
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 164, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 168, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l == n {
		goto b
	}
	g = l
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4)))
	y = *I(p.Add(a, v(u(l0))+156))
	if x == y {
		goto c
	}
	z = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	s = m.T0[A].(func(*base.Module, i) j)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if s&l1 != s {
		goto c
	}
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(D)
	if l2 == 0 {
		goto d
	}
	E = Fn9798(m, 212)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	c = Fn13130(m, E, K, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = -1
	*J(p.Add(a, v(u(c))+164)) = 0
	W = *J(p.Add(a, v(u(l0))+156))
	*J(p.Add(a, v(u(c))+156)) = W
	*I(p.Add(a, u(c))) = 9921212
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4))) = e
	L = *I(p.Add(a, v(u(l0))+152))
	*I(p.Add(a, v(u(c))+152)) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = e
	N = *I(p.Add(a, v(u(l0))+188))
	*I(p.Add(a, v(u(c))+188)) = N
	O = i(*H(p.Add(a, v(u(l0))+192)))
	*H(p.Add(a, v(u(c))+192)) = h(O)
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))) = b(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4))) = Q
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 209, 1))) = b(e)
	*B(p.Add(a, v(u(c))+208)) = b(R)
	*I(p.Add(a, v(u(c))+48)) = 2
	o = *I(p.Add(a, v(u(l0))+180))
	if o != 0 {
		goto f
	}
	k = l0
g:
	if k != 0 {
		goto h
	}
	q = l0
i:
	*I(p.Add(a, v(u(c))+180)) = q
	S = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(c))+116)) = S
	T = *I(p.Add(a, v(u(d))+156))
	Fn13132(m, c, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return c
d:
	return l0
b:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(V)
	goto d
c:
	r = *I(p.Add(a, u(g)))
	if r != n {
		g = r
		goto e
	}
	goto b
a:
	return 0
f:
	k = o
	goto g
h:
	q = k
	goto i
}
func Fn13896(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, l, n, e, o, q, r, d, s, f, t, w, x, b, g i
	var y, z, A, B, C, D, h i
	j = m.G0
	if l1 == 0 {
		goto c
	}
	c = l1
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = Fn13890(m, l0, n, l2, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if e == r {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = *I(p.Add(a, v(u(d))+4))
	if u(s-f) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(d))+4)) = f + 8
	b = f
g:
	g = c + 12
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5884, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	if z != 3 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
e:
	h = *I(p.Add(a, u(c)))
	if h != 0 {
		c = h
		goto d
	}
c:
	return
a:
	return
f:
	t = Fn52150(m, d, 8)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		b = t
		goto g
	}
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn24138(m, l0, g, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = b
	B = *I(p.Add(a, v(u(l0))+v(k[11])))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 16, 4)))
	if C == 3 {
		goto b
	}
	Fn24138(m, l0, b, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, Z, x, k, y, z, A, B, f, C, aa, ab, ac, ad, ae i
	var l, b, n, D, af, E, F, G, ag, ah, ai, aj, ak, al, am, an i
	var ao, g, ap, H, o, aq, J, q, ar, as, K, at, h, au, L, av i
	var N, O, e, aw, P, r, Q, R, S, T, j, U, ax, ay, az, aA i
	var aB, s, c, t, V, aC, W, X, Y i
	_, _, _, _, _, _, _ = Z, af, ap, ar, au, aw, aC
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	Z = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	x = d
d:
	if x == 0 {
		G = d
		goto e
	}
	k = l0 + 8
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if d < 0 {
		goto f
	}
	z = k
g:
	A = w
	B = d
	f = z
	C = y
h:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 4)))
	if -1 < aa {
		l = A
		b = B
		n = C
		goto i
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	Fn9058(m, ab)
	a = m.M
	ac = *I(p.Add(a, v(u(l0))+12))
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	l = ac
	b = ae
	n = ad
i:
	D = f + 80
	af = base.B2i32(b < 0)
	if b < 0 {
		goto j
	}
	E = k
k:
	if b < 0 {
		goto l
	}
	F = b
m:
	if D != E+F*80 {
		A = l
		B = b
		f = D
		C = n
		goto h
	}
	G = b
e:
	if G < 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
o:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if -1 < ag {
		goto p
	}
	ah = *I(p.Add(a, v(u(l0))+4))
	if -1 < ah {
		goto q
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, ai)
	a = m.M
q:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+8)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = ak
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = al
	*I(p.Add(a, v(u(l1))+4)) = 0
	return l0
c:
	x = w
	goto d
f:
	z = y
	goto g
j:
	E = n
	goto k
l:
	F = l
	goto m
n:
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto o
p:
	am = Fn14411(m, l0, 4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = *I(p.Add(a, v(u(l1))+4))
	ap = base.B2i32(g < 0)
	if g < 0 {
		goto r
	}
	H = g
s:
	if H == 0 {
		goto t
	}
	o = l1 + 8
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if g < 0 {
		goto u
	}
	J = o
v:
	q = J
w:
	ar = Fn14412(m, l0, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	K = q + 80
	at = *I(p.Add(a, v(u(l1))+8))
	h = *I(p.Add(a, v(u(l1))+4))
	au = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	L = o
y:
	av = *I(p.Add(a, v(u(l1))+12))
	if h < 0 {
		goto z
	}
	N = h
A:
	if K != L+N*80 {
		q = K
		goto w
	}
t:
	O = *I(p.Add(a, v(u(l1))+12))
	e = *I(p.Add(a, v(u(l1))+4))
	aw = base.B2i32(e < 0)
	if e < 0 {
		goto B
	}
	P = e
C:
	if P == 0 {
		Y = e
		goto D
	}
	r = l1 + 8
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if e < 0 {
		goto E
	}
	R = r
F:
	S = O
	T = e
	j = R
	U = Q
G:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(j+8)), 0, 4)))
	if -1 < ax {
		s = S
		c = T
		t = U
		goto H
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j+12)), 0, 4)))
	Fn9058(m, ay)
	a = m.M
	az = *I(p.Add(a, v(u(l1))+12))
	aA = *I(p.Add(a, v(u(l1))+8))
	aB = *I(p.Add(a, v(u(l1))+4))
	s = az
	c = aB
	t = aA
H:
	V = j + 80
	aC = base.B2i32(c < 0)
	if c < 0 {
		goto I
	}
	W = r
J:
	if c < 0 {
		goto K
	}
	X = c
L:
	if V != W+X*80 {
		S = s
		T = c
		j = V
		U = t
		goto G
	}
	Y = c
D:
	if Y < 0 {
		goto M
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
b:
	return l0
a:
	return 0
r:
	H = ao
	goto s
u:
	J = aq
	goto v
x:
	L = at
	goto y
z:
	N = av
	goto A
B:
	P = O
	goto C
E:
	R = Q
	goto F
I:
	W = t
	goto J
K:
	X = s
	goto L
M:
	*I(p.Add(a, v(u(l1))+12)) = 0
	goto b
}
func Fn14818(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, j, k, z, c, d, A, l, n, o, q, r, B, C i
	var e, f, D, s, t, w, x, y i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9958304
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 340, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if u(k) < u(j) {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		c = z
		d = j
		for {
			A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = A
			l = 4
			n = d + l
			if u(n) <= u(k) {
				c = c + l
				d = n
				continue
			}
			break
			break
		}
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 344, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if u(r) < u(q) {
	} else {
		B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
		e = C
		f = q
		for {
			D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = D
			s = 4
			t = f + s
			if u(t) <= u(r) {
				e = e + s
				f = t
				continue
			}
			break
			break
		}
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if w == 0 {
	} else {
		Fn9058(m, w)
		a = m.M
		*I(p.Add(a, u(b))) = 0
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
	} else {
		Fn9058(m, y)
		a = m.M
		*I(p.Add(a, u(x))) = 0
	}
	return l0
}
func Fn14984(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, K, h, q, r, L, c, s, t, w, x, y, N, k, z, A i
	var O, d, C, D, E, F, G, P, H i
	var l, Q, R, S, e, T, U, V, W, X, Y, f, n, Z, aa, ab j
	var g, ac, ad, ae, af, ag, ah j
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = o
	K = m.G0
	h = K - 32
	H = 16
	q = h + H
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	r = h + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = l
	Q = *J(p.Add(a, v(u(h))+8))
	*J(p.Add(a, u(l0))) = Q
	R = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = R
	S = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 0, 8))) = S
	*I(p.Add(a, v(u(l0))+76)) = 0
	L = m.G0
	c = L - 48
	s = c + 8
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = e
	t = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = e
	w = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	x = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	y = c + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	T = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = T
	U = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = U
	V = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = V
	W = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = W
	X = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 8))) = X
	Y = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 8))) = Y
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 8))) = 2199023255808
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+122)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 8))) = -4294967296
	*J(p.Add(a, v(u(l0))+220)) = f
	N = m.G0
	k = N - 32
	z = k + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = n
	A = k + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = n
	Z = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+132)), 0, 8))) = Z
	aa = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 8))) = aa
	ab = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+148)), 0, 8))) = ab
	O = m.G0
	d = O - 48
	C = d + 8
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = g
	D = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = g
	E = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = g
	F = d + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = g
	G = d + 40
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = g
	ac = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = ac
	ad = *J(p.Add(a, u(C)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 8))) = ad
	ae = *J(p.Add(a, u(D)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 8))) = ae
	af = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+180)), 0, 8))) = af
	ag = *J(p.Add(a, u(F)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+188)), 0, 8))) = ag
	ah = *J(p.Add(a, u(G)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+196)), 0, 8))) = ah
	*J(p.Add(a, v(u(l0))+204)) = 0
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 1))) = b(P)
	return l0
}
func Fn15056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, z, b, A, C, D, E, F, G, c, d, H, e, n, K, o i
	var L, q, f, g, h, r, s, t, w, x, k, y, N, O i
	var P j
	l = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	Fn15514(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(b))+4))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if c < 0 {
		goto c
	}
	d = c
d:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if e < 0 {
		goto e
	}
	n = e
f:
	if d != n {
		y = l
		goto g
	}
	K = *I(p.Add(a, u(b)))
	if c < 0 {
		goto h
	}
	o = b
i:
	L = *I(p.Add(a, u(l1)))
	if e < 0 {
		goto j
	}
	q = l1
k:
	f = 0
	if d == f {
		k = f
		goto a
	}
	g = o
	h = q
	r = d
l:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if s != t {
		goto m
	}
	w = 1
	x = r + -1
	if x != 0 {
		g = g + w
		h = h + w
		r = x
		goto l
	}
	k = f
a:
	y = base.B2i32(k == 0)
g:
	if -1 < c {
		goto n
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, N, O&2147483647)
	a = m.M
n:
	m.G0 = b + 16
	return y
b:
	C = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto o
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	return 0
c:
	d = G
	goto d
e:
	n = H
	goto f
h:
	o = K
	goto i
j:
	q = L
	goto k
m:
	k = s - t
	goto a
}
func Fn15775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, b, c, g, h, l, d, e, n, o, q, r, s, t, w, x i
	var y j
	_, _ = h, q
	f = m.G0
	b = f - 32
	m.G0 = b
	c = Fn15774(m, l0, l1, l2, l3, l4, l5, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l6
	*I(p.Add(a, u(c))) = 9969532
	h = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901632, 4)))
	d = *I(p.Add(a, k[12]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = n
	*I(p.Add(a, v(u(b))+16)) = d
	o = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(b))+20)) = o
	*I(p.Add(a, v(u(b))+12)) = l
	q = Fn15776(m, c+60, 10, b+24, b+16, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	m.G0 = b + 32
	return c
a:
	return 0
b:
	s = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9969512
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < t {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+44))
	x = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, w, x&2147483647)
	a = m.M
c:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn16561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, w, g, c, x, h, y, z, k, d, A, l, n, o, B, C i
	var q, e, r, D, s, f i
	var t j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == b {
		goto a
	}
	if u(b) < u(l1) {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+4))
	g = b
	c = b<<4 + w + -8
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if x == 0 {
		goto e
	}
	*I(p.Add(a, u(c))) = 0
e:
	h = g + -1
	if l1 != h {
		g = h
		c = c + -16
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
	return
a:
	return
c:
	y = Fn16575(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+8))
	if l1 == k {
		goto a
	}
	d = k
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d != A {
		e = d
		goto g
	}
	l = d << 1
	n = 20
	if u(n) < u(l) {
		goto h
	}
	o = n
i:
	B = Fn16575(m, l0, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+8))
	if B != 0 {
		f = q
		goto j
	}
	e = q
g:
	r = e + 1
	*I(p.Add(a, v(u(l0))+8)) = r
	D = *I(p.Add(a, v(u(l0))+4))
	s = D + e<<4
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = t
	f = r
j:
	if l1 != f {
		d = f
		goto f
	}
	goto a
b:
	return
h:
	o = l
	goto i
}
func Fn16763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, n, o, q, r, s, t, w, d, x, e i
	var y, z, A, f, C, D, E, F, G, H i
	_ = t
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if g != 1 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if h != 0 {
		goto e
	}
	j = i(*B(p.Add(a, v(u(c))+272)))
	if j != 1 {
		goto d
	}
	k = i(*B(p.Add(a, v(u(c))+57)))
	if k != 0 {
		goto d
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 776, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if q != 0 {
		goto f
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 780, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	A = i(*B(p.Add(a, v(u(l0))+106)))
	if A != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 152, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+212))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	return E
b:
	return 0
f:
	y = Fn16758(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	goto c
e:
	d = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	if d != 0 {
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = e
	*B(p.Add(a, v(u(l1))+12)) = b(e)
	*J(p.Add(a, u(l1))) = 1
	return l1
a:
	return 0
}
func Fn16863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, c, f, t, g, d, h, j, w, x, k, l, y, z, A i
	var e, C, n, D, o, E, F, q, G, H, J, K, r, L i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	b = s + 24
d:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c != 0 {
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if f != 0 {
		b = f
		goto d
	}
e:
	if c == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if t == 0 {
		goto a
	}
	g = 0
	d = g
	h = c + 24
	j = g
f:
	w = *I(p.Add(a, v(u(l0))+236))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+d)), 0, 4)))
	k = x + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 97, 1))))
	if y != 0 {
		e = k
		goto g
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	e = A
g:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1105, 1))))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 280, 4)))
	q = m.T0[F].(func(*base.Module, i) i)(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if C != 1 {
		goto c
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 16, 4)))
	if J == 3 {
		goto c
	}
	Fn24138(m, l1, e, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = q
	r = j + 1
	L = *I(p.Add(a, v(u(l0))+240))
	if u(r) < u(L) {
		d = d + 4
		h = n
		j = r
		goto f
	}
a:
	return
b:
	return
}
func Fn16958(m *base.Module, l0 int32) {
	a := m.M
	var q, c, r, d, f, j, k, e, g, l, s, t, w, x, n, o i
	var y, z, A, C, D, h, E, F, G i
	_ = z
	q = m.G0
	c = q - 32
	m.G0 = c
	r = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(r)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if f == j {
		n = d
		goto c
	}
	k = j
d:
	e = k + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = 0
	*I(p.Add(a, u(e))) = l
	if g == l {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	m.T0[t].(func(*base.Module, i))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	if e != f {
		k = e
		goto d
	}
	*I(p.Add(a, v(u(d))+12)) = f
	x = *I(p.Add(a, v(u(l0))+256))
	n = x
c:
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(o)
	*B(p.Add(a, v(u(c))+4)) = b(o)
	*I(p.Add(a, u(c))) = n
	y = *I(p.Add(a, v(u(l0))+252))
	z = Fn28887(m, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(c))+24)))
	if C != 1 {
		goto b
	}
	D = i(*B(p.Add(a, v(u(c))+4)))
	if D&1 != 0 {
		goto b
	}
	h = *I(p.Add(a, u(c)))
	if h == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
a:
	return
}
func Fn16995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, n, o, q, r, j, s, t, k, d, w, x, y, z, A i
	var C, D, f, e, E, F, G, J, K, L, N, O, P, Q, R, S i
	var c i
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = g
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if l == g {
		goto c
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
	if n != 0 {
		goto c
	}
	o = Fn13831(m, l1, l0, l0+164)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		c = 1
		goto b
	}
	r = 1
	*B(p.Add(a, v(u(l0))+168)) = b(r)
c:
	j = 1
	s = Fn16660(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = j
		goto b
	}
	k = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 103, 1))))
	if w != 0 {
		f = d
		goto d
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i) i)(m, d, l1, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		c = j
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	f = D
d:
	e = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 544, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, f, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if G != 0 {
		c = e
		goto b
	}
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 660, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		c = e
		goto b
	}
	P = Fn16661(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		c = e
		goto b
	}
	R = 1
	*B(p.Add(a, v(u(l0))+103)) = b(R)
	S = 257
	*H(p.Add(a, v(u(l0))+105)) = h(S)
	c = 0
b:
	return c
a:
	return 0
}
func Fn17284(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, c, n, d, o, q, r, s, t, w, x, y, z, A, C, D i
	var E, F, e, f i
	var G, H, J, g, h, k j
	_ = s
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = 0
	o = Fn17285(m, n, d, l0+160, 453580, d, d, c+15)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	D = i(*B(p.Add(a, v(u(l0))+105)))
	f = D
	h = 0
d:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	k = h
e:
	m.G0 = c + 16
	return k
b:
	r = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	if r == 0 {
		goto f
	}
	m.ExcPending = 1
a:
	return 0
f:
	m.G0 = c
	s = Fn9042(m, i(G))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn25232(m, 453580)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(A)
	Fn9043(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	goto e
g:
	x = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		{
			m.ExcTag = u(x)
			m.ExcVals[0] = v(H)
			m.ExcPending = 1
		}
		goto a
	}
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
c:
	J = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 106, 1))))
	if e != 0 {
		goto h
	}
	g = J
i:
	f = e
	h = g
	goto d
h:
	g = 0
	goto i
}
func Fn18361(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, d, k, l, e, n, o, f, q i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10054720
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	l = i(*B(p.Add(a, v(u(l0))+176)))
	if l != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		n = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	o = i(*B(p.Add(a, v(u(l0))+40)))
	if o != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn18591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, n, o, g, q, r, s, t, d, w, h, x, c i
	var k, y i
	var z j
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	n = Fn18585(m, l0, f, e, l2, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		h = 1
		goto b
	}
	g = *I(p.Add(a, v(u(b))+4))
	q = *I(p.Add(a, v(u(b))+8))
	if g != q {
		goto c
	}
	c = g
	k = 0
d:
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = c
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, y-c)
	a = m.M
e:
	m.G0 = b + 16
	return k
b:
	x = *I(p.Add(a, v(u(b))+4))
	c = x
	k = h
	goto d
a:
	t = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, d, w-d)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	return 0
c:
	r = Fn18587(m, l0, f, e, b+4, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto b
}
func Fn18818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, c, y, k, l, z, A, e, n, C, f, o, g, q, h, r i
	var E, s, t, F, w i
	var G, H j
	var K d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(x) {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, v(u(c))+4))
	l = l1 << 5
	if u(y-k) < u(l) {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = k + l
	e = k
c:
	if e != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	z = Fn52150(m, c, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto c
	}
	return 0
d:
	n = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(l0))+4))
	f = 0
	o = n
f:
	g = e + f
	q = 16
	h = C + f
	r = h + q
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+q)), 0, 1))) = b(E)
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = G
	s = 8
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+s)), 0, 8))) = H
	t = 24
	K = *D(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g+t)), 0, 8))) = K
	F = 0
	*B(p.Add(a, u(r))) = b(F)
	w = o + -1
	if w != 0 {
		f = f + 32
		o = w
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = e
	goto a
}
func Fn18938(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, e, f, g, h, o, q, j, k, b i
	var x, y, z, A, B, r, l, s, n, t, C, w d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if e == 0 {
		b = c
	} else {
		x = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		f = e
		g = c
		for {
			h = i(u(f) >> 1)
			o = g + h<<5
			y = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			q = base.F64_lt(y, x)
			if q != 0 {
				j = o + 32
			} else {
				j = g
			}
			if q != 0 {
				k = f + (h ^ -1)
			} else {
				k = h
			}
			if k != 0 {
				f = k
				g = j
				continue
			}
			break
			break
		}
		b = j
	}
	if b != c+e<<5 {
		if b != c {
			B = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
			r = *D(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 8)))
			l = r
			s = base.F64_sub(B, r)
		} else {
			A = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			l = d(0)
			s = A
		}
		n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		if base.F64_lt(n, t) == 0 {
			w = l
		} else {
			C = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			w = base.F64_add(base.F64_mul(s, base.F64_div(base.F64_sub(t, n), base.F64_sub(C, n))), l)
		}
		return w
	}
	z = *D(p.Add(a, v(u(l0))+16))
	return base.F64_sub(d(1), z)
}
func Fn19339(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, g, h, k, l, n, o, q, f, r, s, t, w, x, y i
	var z, A, C, D, c i
	var E, F, G j
	d = l0 + 2056
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2616, 8)))
	F = *J(p.Add(a, v(u(l0))+2408))
	if v(E) < v(F) {
		goto f
	}
	e = 1
	g = i(*B(p.Add(a, v(u(l0))+1492)))
	if g != e {
		goto g
	}
	h = Fn18642(m, d, l0+1496)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = 1
	*B(p.Add(a, v(u(l0))+1493)) = b(l)
	*J(p.Add(a, v(u(l0))+2616)) = 0
	n = Fn18645(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	c = e
c:
	return c
e:
	c = 0
	goto c
f:
	A = Fn18649(m, d, l0+1456, l0+2628, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		c = 1
		goto c
	}
	G = *J(p.Add(a, v(u(l0))+2616))
	*J(p.Add(a, v(u(l0))+2616)) = G + 1
	Fn19336(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
d:
	f = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	if r != f {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = 3
	goto e
g:
	q = 0
	*B(p.Add(a, v(u(l0))+1493)) = b(q)
	goto d
a:
	return 0
h:
	s = Fn19329(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		c = f
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if w == 6 {
		c = 0
		goto c
	}
	x = *I(p.Add(a, v(u(l0))+2624))
	switch x {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
b:
	return 0
j:
	z = i(*B(p.Add(a, v(u(l0))+1493)))
	if z != 1 {
		goto l
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto b
k:
	y = *I(p.Add(a, v(u(l0))+1484))
	if y != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto b
i:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto b
m:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto b
l:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto b
}
func Fn19436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, H, h i
	var f, K, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 160, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	K = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = K * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	H = 0
	*B(p.Add(a, v(u(c))+132)) = b(H)
	*I(p.Add(a, u(c))) = 9859616
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn19690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, d, x, k, l, n, y, z, e, A, C, D, o, q, E, F i
	var c, g, r, G, s, h i
	var f, H, t j
	w = m.G0
	d = w - 32
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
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
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = x
	n = 0
	Fn52178(m, 1582, n, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = n
c:
	m.G0 = d + 32
	return h
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	e = Fn9693(m, 168, z, 9685386)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if e == 0 {
		h = e
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = f
	C = *I(p.Add(a, v(u(l3))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	o = 2
	q = *I(p.Add(a, v(u(l3))+24))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+q&255<<(uint(o)%32))), 0, 4)))
	c = Fn12992(m, e, d+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	g = 1
	*I(p.Add(a, v(u(c))+136)) = g
	*B(p.Add(a, v(u(c))+132)) = b(g)
	*I(p.Add(a, v(u(c))+128)) = g
	r = 0
	*I(p.Add(a, v(u(c))+112)) = r
	*I(p.Add(a, v(u(c))+120)) = F
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(r)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	H = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	t = H * 21
	if base.I32_wrap_i64(j(v(t)>>32)) != 0 {
		goto e
	}
	s = base.I32_wrap_i64(t)
f:
	*I(p.Add(a, v(u(c))+80)) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 0
	*I(p.Add(a, u(c))) = 10200572
	h = e
	goto c
b:
	return 0
e:
	s = -1
	goto f
}
func Fn20046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, q, r, f, s, t, c, w, x, y, g, d, z, e i
	var h, l j
	_ = x
	n = m.G0
	b = n - 48
	m.G0 = b
	if l3 == 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	q = *I(p.Add(a, v(u(l3))+24))
	if o == q {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = r
	f = 0
	Fn52178(m, 1582, f, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = f
c:
	m.G0 = b + 48
	return e
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn9693(m, 136, t, 9685386)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if c == 0 {
		e = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = h
	x = 0
	l = *J(p.Add(a, base.MemoryEA(m, 0, 17820984, 8)))
	*J(p.Add(a, v(u(b))+8)) = l
	y = *I(p.Add(a, k[12]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = l
	g = 3
	d = Fn12427(m, c, b+24, b+8, 1075060, 4, y, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 4))) = 13
		*I(p.Add(a, v(u(d))+124)) = 1467490
		*I(p.Add(a, u(d))) = 10178528
		e = c
		goto c
	}
b:
	return 0
}
func Fn20078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, f, q, r, s, t, g, w, x, c, y, z i
	var A, d i
	var h j
	l = m.G0
	b = l - 48
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[13])))
	if e == 512 {
		goto a
	}
	if e == 1024 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	f = 0
	Fn52178(m, 3566, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = f
c:
	m.G0 = b + 48
	return d
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	t = *I(p.Add(a, v(u(l3))+24))
	if s-t == 5 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	g = 0
	Fn52178(m, 1582, g, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = g
		goto c
	}
b:
	return 0
e:
	x = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	z = Fn11999(m, c, b+32, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10090508
	d = c
	goto c
}
func Fn20120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, e, o, f, q, r, s, t, g, w, x, c, y, z i
	var A, d i
	var h j
	l = m.G0
	b = l - 48
	m.G0 = b
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6337, 1))))
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l1))+v(k[13])))
	if e == 512 {
		goto a
	}
	if e == 1024 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	f = 0
	Fn52178(m, 3566, f, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = f
c:
	m.G0 = b + 48
	return d
a:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	t = *I(p.Add(a, v(u(l3))+24))
	if s-t == 8 {
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = r
	g = 0
	Fn52178(m, 1582, g, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		d = g
		goto c
	}
b:
	return 0
e:
	x = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 160, x, 9685386)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		d = c
		goto c
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = h
	z = Fn11999(m, c, b+32, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 10103992
	d = c
	goto c
}
func Fn20370(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, j, d, k, l, e, n, o, f, q i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if g != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+212)) = c
		*B(p.Add(a, v(u(l0))+216)) = b(c)
		h = *I(p.Add(a, v(u(l0))+200))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, v(u(l0))+200)) = 0
	}
	j = i(*B(p.Add(a, v(u(l0))+196)))
	if j != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l0))+192)) = d
		*B(p.Add(a, v(u(l0))+196)) = b(d)
		k = *I(p.Add(a, v(u(l0))+180))
		Fn9058(m, k)
		a = m.M
		*J(p.Add(a, v(u(l0))+180)) = 0
	}
	*I(p.Add(a, u(l0))) = 9822900
	l = i(*B(p.Add(a, v(u(l0))+176)))
	if l != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+172)) = e
		*B(p.Add(a, v(u(l0))+176)) = b(e)
		n = *I(p.Add(a, v(u(l0))+160))
		Fn9058(m, n)
		a = m.M
		*J(p.Add(a, v(u(l0))+160)) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	o = i(*B(p.Add(a, v(u(l0))+40)))
	if o != 1 {
	} else {
		f = 0
		*I(p.Add(a, v(u(l0))+36)) = f
		*B(p.Add(a, v(u(l0))+40)) = b(f)
		q = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, q)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn20579(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var e, f, q, r, s, t, w, g, h, x, j, y, z, A, C, E i
	var l, n, F, o, c i
	e = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if f == 0 {
		c = e
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == 0 {
		c = e
		goto a
	}
	if base.F64_le(l2, d(0)) != 0 {
		c = 3
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 112, 16043876, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i) i)(m, 16043876, 768441, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		goto c
	}
	if l3 != 0 {
		goto d
	}
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(g)
	j = g
e:
	*D(p.Add(a, v(u(l0))+8)) = l2
	return j
a:
	return c
c:
	y = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, k[14]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i) i)(m, 16043876, 768464, y)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if C != 0 {
		c = 1
		goto a
	}
	if l3 != 0 {
		goto f
	}
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))) = b(l)
	o = l
g:
	*D(p.Add(a, v(u(l0))+16)) = l2
	c = o
	goto a
b:
	return 0
d:
	h = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if x != 1 {
		c = h
		goto a
	}
	j = h
	goto e
f:
	n = 0
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 25, 1))))
	if F != 1 {
		c = n
		goto a
	}
	o = n
	goto g
}
func Fn20807(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, l, f, n, o, a, g, q, r i
	var k, d j
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(c, v(u(e))+4))
	if u(l-f) < 208 {
		goto a
	}
	*I(p.Add(c, v(u(e))+4)) = f + 208
	a = f
b:
	if a == 0 {
		goto c
	}
	g = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 72, 4))) = g
	k = 0
	*J(p.Add(c, v(u(a))+64)) = k
	*J(p.Add(c, u(a))) = k
	*B(p.Add(c, base.MemoryEA(m, v(u(a+8)), 0, 1))) = b(g)
	base.MemoryFill(m, a+12, i(0), i(49))
	base.MemoryFill(m, a+80, i(0), i(60))
	d = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 192, 8))) = d
	*I(p.Add(c, v(u(a))+140)) = a + 136
	*J(p.Add(c, v(u(a))+144)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+160)), 0, 8))) = d
	q = 0
	*H(p.Add(c, base.MemoryEA(m, v(u(a+168)), 0, 2))) = h(q)
	*J(p.Add(c, v(u(a))+172)) = d
	*J(p.Add(c, base.MemoryEA(m, v(u(a+180)), 0, 8))) = d
	r = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 1))) = b(r)
c:
	return a
a:
	n = Fn52150(m, e, 208)
	c = m.M
	o = m.ExcPending
	if o == 0 {
		a = n
		goto b
	}
	return 0
}
func Fn21391(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, s, b, t, w, e, x, y, z, A, C, f, D, g i
	var h, E, F, k, c, d, G, H, l, J, n, K, L, N, O, P i
	var Q j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if q != 1 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	if b == 0 {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4)))
	e = m.T0[w].(func(*base.Module, i) i)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Q = m.T0[z].(func(*base.Module, i) j)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 4)))
	if D == F {
		goto e
	}
	return 0
b:
	return 1
c:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 100, 4)))
	return base.B2i32(K == P)
a:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if k == 0 {
		goto b
	}
	c = h
	d = k<<2 + -4
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 1707, 1))))
	if l != 0 {
		goto g
	}
	if d != 0 {
		c = c + 4
		d = d + -4
		goto f
	}
g:
	return l ^ 1
}
func Fn21422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, t, w, x, y, h, k, z, l, f, c, d, A, C, D i
	var E, F, G, H, n, o, K, L, N, O, P, q i
	var r, g, Q j
	s = m.G0
	e = s - 16
	m.G0 = e
	t = Fn9798(m, 264)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = r
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	h = 2
	k = *I(p.Add(a, v(u(l2))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<(uint(h)%32)+i(u(k)>>6)&67108860)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(z+k&255<<(uint(h)%32))), 0, 4)))
	*J(p.Add(a, u(e))) = r
	f = 1
	c = Fn12990(m, t)
	a = m.M
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = g
	*I(p.Add(a, v(u(c))+136)) = f
	*B(p.Add(a, v(u(c))+132)) = b(f)
	*I(p.Add(a, v(u(c))+128)) = f
	d = 0
	*I(p.Add(a, v(u(c))+112)) = d
	*I(p.Add(a, v(u(c))+120)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = d
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = d
	*J(p.Add(a, v(u(c))+164)) = g
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(A)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(d)
	Q = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = Q
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, c, l1, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		q = f
		goto b
	}
	G = *I(p.Add(a, u(l2)))
	H = *I(p.Add(a, v(u(l2))+20))
	n = 2
	o = *I(p.Add(a, v(u(l2))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G+H<<(uint(n)%32)+i(u(o)>>6)&67108860)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+o&255<<(uint(n)%32))), 0, 4)))
	Fn12284(m, c, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn12285(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = O
b:
	m.G0 = e + 16
	return q
a:
	return 0
}
func Fn21496(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, h, j, k, l, f, n, o, q, r, s, t, w, x i
	var y, z, A, C, b, g, D, E, F, G i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4300, 4)))
	switch d + -4 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto e
	case 3:
		goto d
	default:
	}
	switch d + -74 {
	case 0:
		goto d
	case 1:
		goto c
	default:
	}
	if d != 41 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4304, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 312, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	if y != C {
		goto a
	}
	b = 4
b:
	g = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 32, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 300, 4))) = b
a:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4304, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 312, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	if s != x {
		goto a
	}
	b = 1
	goto b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 492, 1))))
	if o != 1 {
		goto a
	}
	q = *I(p.Add(a, u(f)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 1 {
		goto a
	}
	b = 3
	goto b
c:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 490, 1))))
	if j != 1 {
		goto a
	}
	k = *I(p.Add(a, u(e)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l == 1 {
		goto a
	}
	b = 2
	goto b
f:
	return 0
}
func Fn21695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, f, g, j, k, c, l, d, n, o, q, b, r, s, t i
	h = m.G0
	e = l0 + 24
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g != 0 {
		goto b
	}
	return -1
c:
	j = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(l-d) < 8 {
		goto d
	}
	*I(p.Add(a, v(u(c))+4)) = d + 8
	b = d
e:
	if b != 0 {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
g:
	return base.B2i32(b == 0)
b:
	if g != l2 {
		e = f
		goto a
	}
	goto c
d:
	n = Fn52150(m, c, 8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto e
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t + 1
	goto g
}
func Fn22188(m *base.Module, l0 int32) {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, f, D, E, F, G, H, K, d, L, N, O, P, Q, R, S i
	var T i
	var U, V, e, W j
	_, _, _ = C, G, P
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 1))))
	if h != 0 {
		goto b
	}
	k = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	U = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 1 <= U {
		goto b
	}
	e = 0
e:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 332, 4)))
	if x != 0 {
		goto c
	}
	y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))) = b(y)
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	C = Fn9546(m, A)
	a = m.M
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if D != 0 {
		d = f
		goto f
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, v(u(l0))+128))
	d = K
f:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(e) < v(W) {
		goto g
	}
	*J(p.Add(a, v(u(d))+16)) = e + 1
g:
	L = i(*B(p.Add(a, v(u(l0))+33)))
	if L != 1 {
		goto d
	}
	N = i(*B(p.Add(a, v(u(l0))+32)))
	if N&1 != 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(d))+8))
	P = Fn9550(m, O)
	a = m.M
	Q = 0
	*B(p.Add(a, v(u(l0))+33)) = b(Q)
d:
	R = *I(p.Add(a, u(l0)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 60, 4)))
	m.T0[S].(func(*base.Module, i, j))(m, l0, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
b:
	o = *I(p.Add(a, u(c)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	V = m.T0[q].(func(*base.Module, i) j)(m, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = V
		goto e
	}
a:
	return
}
func Fn22248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, o, c, f, g, q, h, k, r, s, t, w, x, l i
	var y, z, A, B, C, D, E, F, d i
	var G j
	e = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if c < e {
		goto d
	}
	f = c
e:
	if f == 0 {
		d = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9823728
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = g
	q = *I(p.Add(a, u(l2)))
	if c < g {
		goto f
	}
	h = l2
g:
	k = Fn9646(m, b+20, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	l = Fn28845(m, l0, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < D {
		d = l
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	F = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, E, F&2147483647)
	a = m.M
	d = l
a:
	m.G0 = b + 32
	return d
d:
	f = o
	goto e
f:
	h = q
	goto g
b:
	return 0
c:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < A {
		goto h
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, B, C&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto b
}
func Fn22393(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, f, l, t, w, x, y, e, z, A, n, o, C, D, E, F i
	var q, G, c, K, L, N, g, r, O, k i
	var d, P, Q j
	s = m.G0
	f = s - 352
	m.G0 = f
	if 30 < u(l1) {
		goto e
	}
	l = 0
	t = Fn65636(m, l0, l1, l, f, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = t
f:
	if l2 == 0 {
		goto g
	}
	z = Fn22386(m, f, e, l2, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = z
c:
	m.G0 = f + 352
	return k
e:
	x = Fn65639(m, l0, l3, 342, f, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = x
		goto f
	}
a:
	return 0
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	o = e + n + 9
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if u(o) <= u(C) {
		q = n
		goto h
	}
	D = Fn28751(m, l4, o, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		k = 1
		goto c
	}
	F = *I(p.Add(a, v(u(l4))+4))
	q = F
h:
	G = *I(p.Add(a, u(l4)))
	c = G + q
	d = base.I64_extend_i32_u(e)
	if 250 < v(d) {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	g = 1
b:
	r = c + g
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, r, f, e)
d:
	O = *I(p.Add(a, u(l4)))
	*I(p.Add(a, v(u(l4))+4)) = r + e - O
	k = 0
	goto c
i:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		K = 252
		*B(p.Add(a, u(c))) = b(K)
		g = 3
		goto b
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		L = 253
		*B(p.Add(a, u(c))) = b(L)
		P = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(P)
		Q = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(Q)
		g = 4
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	N = 254
	*B(p.Add(a, u(c))) = b(N)
	g = 9
	goto b
}
func Fn22712(m *base.Module, l0 int32) {
	a := m.M
	var f, c, g, h, j, k, l, n, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, F, b, G, H, d, e i
	_, _, _, _ = j, q, x, E
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 73, 1))))
	if f != 1 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, g)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	s = *I(p.Add(a, v(u(l0))+16))
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	*I(p.Add(a, v(u(l0))+16)) = z
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, A)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+32))
	if b == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn22713(m, b, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = *I(p.Add(a, u(b)))
	e = 0
	*I(p.Add(a, u(b))) = e
	if d == e {
		goto c
	}
	Fn9058(m, d)
	a = m.M
c:
	Fn9018(m, b, 44)
	a = m.M
b:
	return
a:
	return
}
func Fn23252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, w, x, b, y, z, A, c, B, C, D, E, F, G, g i
	var H, l, J, h, K, n, L, e, N, f, o, q, r, k, s, O i
	var P, Q, R, T, U i
	var V j
	_, _ = H, K
	t = m.G0
	d = t - 32
	m.G0 = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn9782(m, d+20, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn9782(m, d+8, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	l = b
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	K = base.B2i32(h < 0)
	if h < 0 {
		goto f
	}
	n = c
g:
	L = *I(p.Add(a, v(u(c))+4))
	if h < 0 {
		goto h
	}
	e = h
i:
	N = *I(p.Add(a, v(u(b))+4))
	if g < 0 {
		goto j
	}
	f = g
k:
	if u(e) < u(f) {
		goto l
	}
	o = f
m:
	q = Fn9463(m, l, n, o)
	a = m.M
	if q != 0 {
		k = q
		goto b
	}
	if f == e {
		k = 0
		goto b
	}
	if u(f) < u(e) {
		goto n
	}
	r = 1
o:
	k = r
b:
	s = 0
	O = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < O {
		goto p
	}
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
p:
	R = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < R {
		goto q
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, T, U&2147483647)
	a = m.M
q:
	m.G0 = d + 32
	return i(u(base.I32_extend8_s(base.B2i32(s < k)-base.B2i32(k < s))&128) >> 7)
a:
	return 0
c:
	C = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < D {
		goto r
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
d:
	l = G
	goto e
f:
	n = J
	goto g
h:
	e = L
	goto i
j:
	f = N
	goto k
l:
	o = e
	goto m
n:
	r = -1
	goto o
}
func Fn23264(m *base.Module, l0 int32) {
	a := m.M
	var n, c, o, q, r, j, k, e, s, t, w, x, y, d, f, z i
	var A, C, D, E, l, F, g, G, H, J, h i
	_, _ = w, C
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if n != 1 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1084, 4))) = 0
	Fn25478(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(c))+1084))
	Fn23201(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, v(u(c))+1084)) = j
	k = *I(p.Add(a, v(u(l0))+36))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 132, 4)))
	if e == j {
		d = k
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+36))
	d = y
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1488, 4)))
	if f == 0 {
		l = d
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+36))
	l = E
d:
	*I(p.Add(a, v(u(d))+1488)) = 0
	Fn18604(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+36))
	if g == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	m.T0[H].(func(*base.Module, i))(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
e:
	h = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = h
	*B(p.Add(a, v(u(l0))+80)) = b(h)
	*I(p.Add(a, v(u(l0))+36)) = h
b:
	return
a:
	return
}
func Fn23532(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, t, c, w, x, y, z, l, A, e, n, o, f, q, g i
	var h, r, s, j d
	k = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(k)
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 60, 4)))
	y = m.T0[x].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if y != 0 {
		g = 1
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if l == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = A + 12
	n = l
f:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(e+-8)), 0, 8)))
	r = base.F64_mul(l1, h)
	if base.F64_le(r, d(-3.141592653589793)) != 0 {
		f = l2
		j = h
		goto b
	}
	if base.F64_gt(r, d(3.141592653589793)) != 0 {
		f = l2
		j = h
		goto b
	}
	s = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if base.F64_gt(base.F64_abs(base.F64_mul(l1, s)), d(1.5707963267948966)) != 0 {
		goto d
	}
	o = n + -1
	if o == 0 {
		goto c
	}
	e = e + 16
	n = o
	goto f
a:
	m.G0 = c + 16
	return g
e:
	return 0
c:
	g = 0
	goto a
b:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = j
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(q)
	g = q
	goto a
d:
	f = l3
	j = s
	goto b
	goto d
}
func Fn23561(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, w, g, x, h, j, e, f, y, k, c, l, z, n i
	var o, A, q, r i
	var B, C d
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 4)))
	g = m.T0[w].(func(*base.Module, i, i) i)(m, l0, b+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	if g != 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		j = h + 1
		*I(p.Add(a, v(u(b))+12)) = j
		if j == 0 {
		} else {
			e = 4
			f = 0
			for {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
				k = *I(p.Add(a, base.MemoryEA(m, v(u(y+e)), 0, 4)))
				if k != 0 {
					c = e + 12
					l = k
					for {
						z = *I(p.Add(a, v(u(l0))+8))
						n = z + c
						o = n + -8
						B = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
						C = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
						*D(p.Add(a, u(o))) = C
						A = *I(p.Add(a, v(u(l0))+8))
						*D(p.Add(a, base.MemoryEA(m, v(u(A+c)), 0, 8))) = B
						q = l + -1
						if q != 0 {
							c = c + 16
							l = q
							continue
						}
						break
						break
					}
					r = c + 8
				} else {
					r = e + 4
				}
				if base.B2i32(f == h) == 0 {
					e = r
					f = f + 1
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 16
	return base.B2i32(g != 0)
}
func Fn23739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, r, e, s, t, f, b, k, w, l, n, x, c, h, o i
	var q, y, j i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(d) <= u(g) {
		b = g
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	e = g
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+1+s)), 0, 1))))
	if t&8 == 0 {
		b = e
		goto a
	}
	f = e + 1
	*I(p.Add(a, u(l0))) = f
	if f != d {
		e = f
		goto d
	}
	b = f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	if u(d) <= u(b) {
		j = 1
		goto b
	}
	k = 1
	w = *I(p.Add(a, base.MemoryEA(m, 36, 15060140, 4)))
	l = w + k
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if n == 95 {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	if x&3 == 0 {
		j = k
		goto b
	}
e:
	c = 1
c:
	h = b + c
	*I(p.Add(a, u(l0))) = h
	if u(d) <= u(h) {
		goto f
	}
	o = c + 1
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+q)), 0, 1))))
	if q == 95 {
		c = o
		goto c
	}
	if y&7 != 0 {
		c = o
		goto c
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = c
	j = 0
b:
	return j
}
func Fn24096(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, k, e, l, n, o, q, r, s, f, t, w, x, y, g i
	var z, A, B, b, C, D, E, h, j, F, G, H, J i
	_, _, _ = n, q, F
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	if d == 0 {
		goto b
	}
	Fn24109(m, l0+280, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+280))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	Fn9018(m, e, l-e)
	a = m.M
b:
	n = Fn24110(m, l0+248)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn24111(m, l0+104)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+100))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if f == 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+88))
	m.T0[f].(func(*base.Module, i))(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	y = *I(p.Add(a, v(u(l0))+84))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if g == 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(l0))+72))
	m.T0[g].(func(*base.Module, i))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
e:
	b = l0 + 36
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11014720
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, v(u(b))+24))
	E = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, D, E&2147483647)
	a = m.M
g:
	h = *I(p.Add(a, v(u(b))+4))
	j = 0
	*I(p.Add(a, v(u(b))+4)) = j
	if h == j {
		goto h
	}
	Fn9018(m, h, 16)
	a = m.M
h:
	F = Fn45202(m, l0+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn24085(m, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return H
	}
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, l, n, c, d, x, h, k, y, z, e, A, o, f, q i
	var B, r, s, t, g, C i
	var D, E j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != w {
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
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	h = *I(p.Add(a, v(u(d))+4))
	k = c << 3
	if u(x-h) < u(k) {
		goto d
	}
	*I(p.Add(a, v(u(d))+4)) = h + k
	e = h
e:
	if e != 0 {
		goto f
	}
	return 1
a:
	*I(p.Add(a, v(u(l0))+8)) = g + 1
	C = *I(p.Add(a, v(u(l0))+4))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C+g<<3)), 0, 8))) = E
	return 0
b:
	c = l
	goto c
d:
	y = Fn52150(m, d, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto e
	}
	return 0
f:
	A = *I(p.Add(a, v(u(l0))+8))
	if A != 0 {
		goto g
	}
	t = 0
h:
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+4)) = e
	g = t
	goto a
g:
	o = 0
	f = o
	q = o
i:
	B = *I(p.Add(a, v(u(l0))+4))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(B+f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+f)), 0, 8))) = D
	r = q + 1
	s = *I(p.Add(a, v(u(l0))+8))
	if u(r) < u(s) {
		f = f + 8
		q = r
		goto i
	}
	t = s
	goto h
}
func Fn25208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, b, q, r, c, s, t, d, w, x, e, y, z, f i
	var A, B, g, C, D, h, E, F, j, G, H, k, J i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	Fn25209(m, l, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+244))
	b = 20
	Fn25209(m, o, l0+b, l1+b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+244))
	c = 40
	Fn25209(m, r, l0+c, l1+c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(l0))+244))
	d = 60
	Fn25209(m, t, l0+d, l1+d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+244))
	e = 80
	Fn25209(m, x, l0+e, l1+e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l0))+244))
	f = 100
	Fn25209(m, z, l0+f, l1+f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(l0))+244))
	g = 120
	Fn25209(m, B, l0+g, l1+g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+244))
	h = 140
	Fn25209(m, D, l0+h, l1+h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+244))
	j = 160
	Fn25209(m, F, l0+j, l1+j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l0))+244))
	k = 180
	Fn25209(m, H, l0+k, l1+k)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		return
	}
a:
	return
}
func Fn25698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, l, n, o, q, d, r, s, t, w, e, x i
	var y, c i
	var z, A j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	z = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if base.B2i32(z == 0) == 0 {
		goto c
	}
	c = 1
a:
	m.G0 = b + 32
	return c
c:
	l = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1168, 4)))
	if q == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b + 19
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, v(u(b))+24)) = 14877
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 300, 4)))
	A = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = A
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, l0, b+8, 1, b+20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t != 0 {
		c = d
		goto a
	}
d:
	e = 1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if x&e == 0 {
		c = e
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 556, 1))))
	c = base.B2i32(y&128 == 0)
	goto a
b:
	return 0
}
func Fn25910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, h, k, e, l, f, c, g, n, w, x, o, y, z, q i
	var A i
	var B, r, d, s j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 100 {
		goto c
	}
	b = l0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if h == 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(b))+76))
	e = k
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 292, 4)))
	if f == 0 {
		goto a
	}
	B = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 8)))
	r = B & 2305843009213693951
	if r == 0 {
		goto a
	}
	c = 0
	d = r
g:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1+base.I32_wrap_i64(base.I64_ctz(d))<<2)), 0, 4)))
	if g == 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
	n = g
i:
	s = (d + -1) & d
	if s != 0 {
		c = n
		d = s
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 176, 4)))
	if w != 0 {
		goto a
	}
	Fn25911(m, l2, l+292)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	o = e + 4
	if o != k+h<<2 {
		e = o
		goto f
	}
e:
	y = *I(p.Add(a, v(u(b))+32))
	Fn25910(m, y, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+36))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if A != 100 {
		b = q
		goto d
	}
c:
	return
h:
	if c != g {
		goto a
	}
	n = c
	goto i
b:
	return
}
func Fn26709(m *base.Module, l0 int32) {
	a := m.M
	var r, c, s, t, w, x, y, z, j, A, C, D, E, F, G, h i
	var H, K, L, N, O, P, Q, d, k, l, R, f, S, n, g, T i
	var o, U, V, e, q i
	_, _ = D, K
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if c == 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 332, 4)))
	if t != 3 {
		goto d
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if w != 1 {
		goto a
	}
d:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1697, 1))))
	if x != 1 {
		h = c
		goto c
	}
	y = 0
	*B(p.Add(a, v(u(c))+1697)) = b(y)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1706, 1))))
	if z != 1 {
		h = c
		goto c
	}
	j = *I(p.Add(a, v(u(c))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 260, 4)))
	D = m.T0[C].(func(*base.Module, i, i) i)(m, j, 8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	h = G
c:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	K = Fn13846(m, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	Fn23914(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	k = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1784, 4)))
	*I(p.Add(a, v(u(d))+1784)) = k
	if l == k {
		goto e
	}
	Fn9058(m, l)
	a = m.M
e:
	R = 0
	*B(p.Add(a, v(u(d))+1780)) = b(R)
	f = *I(p.Add(a, v(u(d))+1768))
	if f == 0 {
		goto f
	}
	Fn16430(m, f+20)
	a = m.M
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	Fn9058(m, S)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 8))) = 0
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4))) = n
	*I(p.Add(a, v(u(d))+1768)) = n
f:
	g = *I(p.Add(a, v(u(d))+1772))
	if g == 0 {
		goto g
	}
	Fn16430(m, g+20)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	Fn9058(m, T)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8))) = 0
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 4))) = o
	*I(p.Add(a, v(u(d))+1772)) = o
g:
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 220, 4)))
	if e == 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 620, 4))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1069, 1))) = b(q)
	*I(p.Add(a, v(u(e))+612)) = 14814388
	*I(p.Add(a, v(u(e))+616)) = e + 612
a:
	return
b:
	return
}
func Fn27310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, r, s, c, j, d, t, w, x, y, k, l, z, e, A, b i
	var n, B, o, q, C, D, f, g, E, F, G i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 364, 4)))
	if r == 0 {
		e = h
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = s
	j = 0
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 2))))
	w = *I(p.Add(a, u(d)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 384, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, d, (t+1)&65535)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = j + 1
	l = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 364, 4)))
	if u(k) < u(z) {
		c = c + 4
		j = k
		goto b
	}
	e = l
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 400, 4)))
	if A == 0 {
		goto d
	}
	b = l3
	n = 0
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = 1
	*I(p.Add(a, u(b))) = B + o
	q = n + o
	C = *I(p.Add(a, v(u(e))+400))
	if u(q) < u(C) {
		b = b + 4
		n = q
		goto e
	}
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = -4
	*I(p.Add(a, base.MemoryEA(m, v(u(D+f)), 0, 4))) = l4
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+f)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4))) = g
	E = *I(p.Add(a, u(l4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 384, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, l4, g)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*I(p.Add(a, v(u(l4))+8)) = 3
		return
	}
c:
	return
}
func Fn27317(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, e, q, g, h, k, r, s, t, f, w, x, y, c, l, z i
	var A, C, n, D i
	var d, E j
	o = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e != q {
		f = e
		goto b
	}
	g = e << 1
	h = 20
	if u(h) < u(g) {
		goto c
	}
	k = h
d:
	r = Fn25201(m, l0, k)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	t = *I(p.Add(a, v(u(l0))+8))
	f = t
b:
	*I(p.Add(a, v(u(l0))+8)) = f + 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, v(u(l0))+4))
	c = y + f*36
	l = c + 8
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = 0
	*J(p.Add(a, u(c))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
	*I(p.Add(a, u(l))) = 15060140
	Fn13800(m, c, w, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
e:
	return
c:
	k = g
	goto d
a:
	return
f:
	A = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = o
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if C != 1 {
		goto g
	}
	n = 0
	*I(p.Add(a, v(u(c))+12)) = n
	*B(p.Add(a, v(u(c))+16)) = b(n)
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
	*J(p.Add(a, u(c))) = 0
g:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto a
}
func Fn27422(m *base.Module, l0 int32) {
	a := m.M
	var b, g, l, d, n, o, q, h, r, s, t, w, x, c, y, z i
	var e, A, k i
	var f j
	if l0 == 0 {
		goto e
	}
	b = l0
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	if g == 0 {
		goto g
	}
	Fn27422(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	h = *I(p.Add(a, v(u(b))+100))
	if h == 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(b))+144))
	if r != 0 {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1070, 1))))
	if s != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+156))
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(b))+120))
	if w == 0 {
		goto b
	}
c:
	Fn27324(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+100))
	y = *I(p.Add(a, v(u(b))+156))
	if y == 0 {
		goto h
	}
	Fn27325(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+100)) = 0
b:
	k = *I(p.Add(a, u(b)))
	if k != 0 {
		b = k
		goto f
	}
e:
	return
g:
	d = *I(p.Add(a, v(u(b))+120))
	if d == 0 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	m.T0[o].(func(*base.Module, i))(m, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto d
	}
a:
	return
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 408, 4))) = 0
	A = i(*B(p.Add(a, v(u(e))+392)))
	*I(p.Add(a, v(u(e))+372)) = A
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	goto b
}
func Fn28103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, n, g, o, q, r, s, d, h, a, j, e, f, t, w, c i
	var x, y, k, z, A i
	_, _, _, _ = r, t, x, z
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(b, v(u(l0))+4))
	g = l2 + n + 2
	if u(g) <= u(l) {
		goto e
	}
	o = Fn28751(m, l0, g, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto f
	}
e:
	r = Fn9813(m, l0, 39)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l2 == 0 {
		goto g
	}
	d = l1
	h = l2
h:
	a = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 38 < a {
		goto i
	}
	switch a + -10 {
	case 0:
		goto j
	case 1, 2:
		c = a
		goto b
	case 3:
		goto k
	default:
	}
	if a == 0 {
		e = 48
		f = 92
		goto c
	}
	c = a
b:
	x = Fn9813(m, l0, base.I32_extend8_s(c))
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = h + -1
	if k != 0 {
		d = d + 1
		h = k
		goto h
	}
g:
	z = Fn9813(m, l0, 39)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	return
a:
	return
c:
	t = Fn9813(m, l0, base.I32_extend8_s(f))
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = e
	goto b
d:
	e = j
	f = 92
	goto c
k:
	j = 114
	goto d
j:
	j = 110
	goto d
i:
	if a == 39 {
		goto l
	}
	if a != 92 {
		c = a
		goto b
	}
l:
	e = a
	f = a
	goto c
}
func Fn28239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, x, c, g, n, y, h, d, j, o, q, l, z, r, e, s i
	var A, C, D, f, t i
	w = 0
	x = m.G0
	c = x - 256
	m.G0 = c
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	n = g << 2
	if n == w {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	base.MemoryCopy(m, c, y, n)
d:
	if g == 0 {
		goto e
	}
	h = g
	d = 0
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+d<<2)), 0, 4)))
	if j == 0 {
		f = h
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if l2 != 4 {
		goto b
	}
	q = *I(p.Add(a, u(j)))
	if q == 0 {
		goto b
	}
	l = q
g:
	z = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1705, 1))) = b(z)
	r = *I(p.Add(a, v(u(l))+16))
	if r != 0 {
		l = r
		goto g
	}
b:
	if o == 0 {
		f = h
		goto a
	}
	e = o
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	Fn23924(m, l0+d*56, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	Fn23913(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if s != 0 {
		e = s
		goto h
	}
	D = *I(p.Add(a, k[15]))
	f = D
a:
	t = d + 1
	if u(t) < u(f) {
		h = f
		d = t
		goto f
	}
e:
	m.G0 = c + 256
	return
c:
	return
}
func Fn28285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, d, A, B, C, n, f, o, g, q, D, E, h, j, e i
	var r, l, F, s, G, t, w, H, J, K, x, L, N, O, P, y i
	var Q, b i
	c = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	if l1 == c {
		b = c
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if B != 108 {
		b = c
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(C+32)), 0, 4)))
	if n == 0 {
		b = c
		goto a
	}
	f = n
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	if q != 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+1756))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 52, 4)))
	h = 1031
	j = 0
	e = -40
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[9]))), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[10]))), 0, 4)))
	if h < l {
		goto b
	}
	if r+l <= h {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	s = 2
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F+(h-l)<<(uint(s)%32)+j<<(uint(s)%32))), 0, 4)))
	w = G
g:
	H = 0
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	K = *I(p.Add(a, k[16]))
	if K < H {
		goto h
	}
	x = 17821000
i:
	L = *I(p.Add(a, v(u(g))+8))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x+L<<2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = O
	Fn25222(m, l0, 1, 1031, w, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
j:
	if o != 0 {
		f = o
		goto d
	}
	b = 0
a:
	m.G0 = d + 16
	return b
e:
	y = m.T0[q].(func(*base.Module, i, i) i)(m, g, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if y != 0 {
		b = y
		goto a
	}
	goto j
k:
	w = 433701
	goto g
b:
	t = e + 4
	if t != 0 {
		j = r + j
		e = t
		goto f
	}
	goto k
h:
	x = J
	goto i
c:
	return 0
}
func Fn28641(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, b, q, d, r, l, c, s, t, w, x, f, g, y, z i
	var A, B, C, n, h, D, E, F, k i
	var G j
	_, _ = A, D
	e = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == e {
		k = e
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	q = Fn9478(m, l0)
	a = m.M
	d = Fn1324(m, l0, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		k = e
		goto b
	}
	l = 0
	c = Fn476(m, d, b+12, l, l)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+12)) = c
	if c == 0 {
		h = 0
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 656, 4)))
	if t == 0 {
		goto f
	}
	f = 0
e:
	g = *I(p.Add(a, v(u(b))+12))
	if f != 0 {
		h = g
		goto d
	}
	if g == 0 {
		goto g
	}
	Fn456(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
g:
	n = 0
	*I(p.Add(a, v(u(b))+12)) = n
	h = n
d:
	D = Fn1260(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	k = h
b:
	m.G0 = b + 16
	return k
a:
	return 0
c:
	z = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn1260(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
f:
	w = *I(p.Add(a, v(u(c))+584))
	if w != 0 {
		f = 1
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 736, 4)))
	f = base.B2i32(x != 0)
	goto e
i:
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
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, b, d, h, f, j, l, n, o, q, r, s, t, w, x i
	var y, c i
	_ = l
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if d != 14842256 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, 0, 18366688, 1))))
	if h&1 != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4)))
	if f == 0 {
		goto c
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 1))))
	if j != 0 {
		goto a
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 481354
	l = 0
	n = *I(p.Add(a, k[17]))
	*I(p.Add(a, v(u(b))+16)) = n
	o = *I(p.Add(a, k[18]))
	Fn28603(m, l0, 2059, 1081172, o, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	c = 1
b:
	m.G0 = b + 32
	return c
a:
	r = i(*B(p.Add(a, v(u(l1))+4)))
	if r != 1 {
		c = e
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 60, 4)))
	if s != 0 {
		c = e
		goto b
	}
	t = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 97374
	w = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14842060, 4)))
	Fn28603(m, l0, 2059, 1081172, x, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = w
		goto b
	}
d:
	return 0
}
func Fn28981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, d, q, r, e, c, g, f, s, h, t, j, l, w i
	var x, y, z i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1756, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 52, 4)))
	e = 0
	c = -40
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if l2 < f {
		goto a
	}
	if g+f <= l2 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = 2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+(l2-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = t
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8964, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 644, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = y
	*I(p.Add(a, v(u(b))+8)) = w
	*I(p.Add(a, v(u(b))+4)) = 9359917
	*I(p.Add(a, u(b))) = l1
	Fn25222(m, d, 1, l2, l, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	m.G0 = b + 16
	return
e:
	l = 433701
	goto c
a:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto b
	}
	goto e
d:
	return
}
func Fn29148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, C, D, E, k, l, n, g, F, h, o i
	var G, d, e, j, q, r, s, t, f, H i
	w = m.G0
	c = w - 32
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 1))))
	y = *I(p.Add(a, v(u(l0))+4))
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+24))
	C = *I(p.Add(a, v(u(l0))+20))
	D = *I(p.Add(a, v(u(l0))+44))
	E = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 747386
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 747483
	if D != 0 {
		goto d
	}
	k = 9359917
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 1535624
	*I(p.Add(a, u(c))) = 747484
	if A != 0 {
		goto f
	}
	l = 9359917
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	if y != 0 {
		goto h
	}
	n = 9359917
i:
	*I(p.Add(a, v(u(c))+4)) = n
	if x != 0 {
		goto j
	}
	g = 9359917
k:
	F = m.G0
	h = F - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c
	if g == 0 {
		f = l1
		goto a
	}
	o = l1 + 512
	G = *I(p.Add(a, v(u(h))+12))
	d = l1
	e = g
	j = G
b:
	if d != o {
		goto l
	}
	f = o
a:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(H)
	m.G0 = c + 32
	return f - l1
d:
	k = E
	goto e
f:
	l = C
	goto g
h:
	n = z
	goto i
j:
	g = l0 + 100
	goto k
c:
	f = d
	goto a
l:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(q)
	if q != 0 {
		r = 1
		d = d + r
		e = e + r
		goto b
	}
	s = j + 4
	*I(p.Add(a, v(u(h))+12)) = s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if t != 0 {
		e = t
		j = s
		goto b
	}
	goto c
	goto c
}
func Fn29821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, e, o, f, k, h, z, b, A, B, q, r, g, l, n, s i
	var t, w, C, c, E, F, x i
	var G, H, K, L, N, O, P, Q d
	var R, S, T, U, V, W j
	y = m.G0
	e = y - 32
	m.G0 = e
	if l0 == l1 {
	} else {
		o = e + 16
		f = l0
		k = l0 + 32
		for {
			h = f + 24
			if h == l1 {
				break
			}
			z = m.G0
			b = z - 16
			m.G0 = b
			G = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G
			H = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
			*D(p.Add(a, u(b))) = H
			A = Fn29370(m, b+8, b)
			a = m.M
			if A == 0 {
				K = *D(p.Add(a, v(u(b))+8))
				L = *D(p.Add(a, u(b)))
				q = base.F64_lt(K, L)
			} else {
				B = Fn29595(m, h, f)
				a = m.M
				q = B
			}
			m.G0 = b + 16
			if q == 0 {
			} else {
				R = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = R
				r = e + 24
				S = *J(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = S
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = 10841320
				g = k
				for {
					l = g + -24
					T = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = T
					n = 8
					s = g + -16
					U = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 8))) = U
					t = g + -56
					w = e + n
					C = m.G0
					c = C - 16
					m.G0 = c
					N = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
					*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = N
					O = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
					*D(p.Add(a, u(c))) = O
					E = Fn29370(m, c+n, c)
					a = m.M
					if E == 0 {
						P = *D(p.Add(a, v(u(c))+8))
						Q = *D(p.Add(a, u(c)))
						x = base.F64_lt(P, Q)
					} else {
						F = Fn29595(m, w, t)
						a = m.M
						x = F
					}
					m.G0 = c + 16
					if x != 0 {
						g = l
						continue
					}
					break
					break
				}
				V = *J(p.Add(a, u(o)))
				*J(p.Add(a, u(l))) = V
				W = *J(p.Add(a, u(r)))
				*J(p.Add(a, u(s))) = W
			}
			f = h
			k = k + 24
			continue
			break
		}
	}
	m.G0 = e + 32
	return
}
func Fn30090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, b, o, q, r, e, c, s, t, f i
	var g, w, h, x, j, y, k, l d
	n = m.G0
	b = n - 16
	m.G0 = b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 117, 1))))
	if o != 1 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = 0
	q = *I(p.Add(a, v(u(l0))+112))
	l = base.F64_mul(base.F64_convert_i32_s(q), d(3.141592653589793))
c:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = l
	f = 1
d:
	m.G0 = b + 16
	return f
b:
	if l5 == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	w = *D(p.Add(a, v(u(l0))+104))
	if base.F64_le(base.F64_abs(base.F64_div(g, w)), d(1)) != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(g)
	r = m.G0
	e = 16
	c = r - e
	m.G0 = c
	s = Fn29441(m, b+8, l0+104, c+15)
	a = m.M
	m.G0 = c + e
	if s == 0 {
		f = 0
		goto d
	}
a:
	h = Fn30085(m, l0+64, l1, l0+88, l0+104, l0+32)
	a = m.M
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	t = *I(p.Add(a, v(u(l0))+112))
	j = base.F64_convert_i32_s(t)
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_sub(h, x), j)
	y = *D(p.Add(a, v(u(l0))+128))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	l = base.F64_mul(base.F64_add(base.F64_add(base.F64_sub(d(3.141592653589793), y), k), base.F64_sub(k, h)), j)
	goto c
}
func Fn30400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, h, d, e, f, q, r, k, c, g, l, n, s, t i
	var w, x, y, z, A, B j
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == l1 {
		goto a
	}
	h = b + 16
	d = l0
	e = l0 + 32
c:
	f = d + 24
	if f == l1 {
		goto a
	}
	q = Fn30381(m, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto d
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = w
	k = b + 24
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	c = e
e:
	g = c + -24
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = y
	l = 8
	n = c + -16
	z = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+l)), 0, 8))) = z
	s = Fn30381(m, b+l, c+-56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		c = g
		goto e
	}
	A = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(g))) = A
	B = *J(p.Add(a, u(k)))
	*J(p.Add(a, u(n))) = B
d:
	d = f
	e = e + 24
	goto c
a:
	m.G0 = b + 32
	return
b:
	return
}
func Fn31303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, n, D, d, E, F, G, o, q, H, r, J, K, s, L i
	var f, g, N, t, O, e, P, Q, R, w, S, T, x, U, h, j i
	var V, y, z, W, k, l, X, A i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = C
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = D
d:
	if d == n {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = F + G
	q = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(o)>>(uint(q)%32))&1073741820)), 0, 4)))
	r = H + o&15*248
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if J != q {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	if K == 2 {
		goto f
	}
e:
	s = *I(p.Add(a, v(u(d))+4))
	if s == 0 {
		goto g
	}
	L = Fn31424(m, s)
	a = m.M
	t = L
h:
	d = t
	goto d
c:
	return
a:
	z = *I(p.Add(a, v(u(c))+4))
	if z == 0 {
		goto i
	}
	W = Fn31424(m, z)
	a = m.M
	A = W
j:
	c = A
	goto b
f:
	O = *I(p.Add(a, v(u(c))+20))
	e = O
k:
	if e == n {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = Q + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(w)>>2)&1073741820)), 0, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+w&15*248)), 37, 1))) = b(T)
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto l
	}
	U = Fn31424(m, x)
	a = m.M
	y = U
m:
	e = y
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != N {
		f = g
		goto n
	}
	t = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != V {
		h = j
		goto o
	}
	y = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto p
	}
	A = l
	goto j
}
func Fn31310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, x, y, z, n, o, D, A, E, q, g, h, j, r, F i
	var G, b, d, e, H, J, k, K, L, l, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, s, aa, B, f, ab, t, w i
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	x = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 16
	z = l0 + y
	*I(p.Add(a, v(u(c))+4)) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = x
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = z
	D = base.I32_div_s(o-n, i(80))
	if o == n {
		goto c
	}
	A = 62 - base.I32_clz(D)<<1
d:
	Fn31528(m, n, o, c+y, A, 1)
	a = m.M
	E = *I(p.Add(a, u(l0)))
	q = 0
	g = q
	h = q
	j = E
	r = q
e:
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(F-j, i(80))
	if u(G) <= u(g) {
		goto f
	}
	if g == 0 {
		t = j
		w = r
		goto g
	}
	b = c + 4
	d = j + h
	e = d + -80
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = Fn29558(m, H, J, e)
	a = m.M
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+4))
	l = Fn29558(m, K, L, d)
	a = m.M
	if k|l != 0 {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = Fn29555(m, N, O, e)
	a = m.M
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+4))
	S = Fn29555(m, Q, R, d)
	a = m.M
	f = base.B2i32(P < S)
a:
	ab = *I(p.Add(a, u(l0)))
	t = ab
	w = r + f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+h+24)), 0, 4))) = w
	g = g + 1
	h = h + 80
	j = t
	r = w
	goto e
c:
	A = 0
	goto d
f:
	m.G0 = c + 32
	return
h:
	if k != 0 {
		goto i
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V == -1 {
		f = 1
		goto a
	}
i:
	if l != 0 {
		goto j
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		goto b
	}
j:
	if k == l {
		goto k
	}
	f = base.B2i32(k < l)
	goto a
b:
	f = 0
	goto a
k:
	Z = *I(p.Add(a, v(u(b))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+4))
	B = Fn29558(m, aa, d, e)
	a = m.M
	f = base.B2i32(s == 0-B) & base.B2i32(B < s)
	goto a
}
func Fn31515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn31573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn31611(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn31609(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn31637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, f, d, g, h, k, n, o, q, r, s, t, w i
	var x, y, z j
	_, _ = r, t
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = 0
b:
	f = l1 + e
	if f != l2 {
		d = l3 + e
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		x = *J(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = x
		h = 16
		y = *J(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = y
		*I(p.Add(a, u(d))) = 10841320
		k = 24
		*I(p.Add(a, v(u(c))+28)) = d + k
		e = e + k
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	Fn31639(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn30471(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn30471(m, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
}
func Fn32026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn32063(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn32061(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn32207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, f, d, g, h, k, n, o, q, r, s, t, w i
	var x, y, z j
	_, _ = r, t
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = 0
b:
	f = l1 + e
	if f != l2 {
		d = l3 + e
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		x = *J(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = x
		h = 16
		y = *J(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = y
		*I(p.Add(a, u(d))) = 10841320
		k = 24
		*I(p.Add(a, v(u(c))+28)) = d + k
		e = e + k
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	Fn32209(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn29811(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn29811(m, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
}
func Fn32517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn32554(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn32552(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn32663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn32700(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn32698(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn33320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, n, D, d, E, F, G, o, q, H, r, J, K, s, L i
	var f, g, N, t, O, e, P, Q, R, w, S, T, x, U, h, j i
	var V, y, z, W, k, l, X, A i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = C
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = D
d:
	if d == n {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = F + G
	q = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(o)>>(uint(q)%32))&1073741820)), 0, 4)))
	r = H + o&15*248
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if J != q {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	if K == 2 {
		goto f
	}
e:
	s = *I(p.Add(a, v(u(d))+4))
	if s == 0 {
		goto g
	}
	L = Fn31424(m, s)
	a = m.M
	t = L
h:
	d = t
	goto d
c:
	return
a:
	z = *I(p.Add(a, v(u(c))+4))
	if z == 0 {
		goto i
	}
	W = Fn31424(m, z)
	a = m.M
	A = W
j:
	c = A
	goto b
f:
	O = *I(p.Add(a, v(u(c))+20))
	e = O
k:
	if e == n {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = Q + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(w)>>2)&1073741820)), 0, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+w&15*248)), 37, 1))) = b(T)
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto l
	}
	U = Fn31424(m, x)
	a = m.M
	y = U
m:
	e = y
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != N {
		f = g
		goto n
	}
	t = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != V {
		h = j
		goto o
	}
	y = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto p
	}
	A = l
	goto j
}
func Fn33327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, k, l, n, r, s, t, w, f, c, d, e, g, x, y i
	var o, z, A, B, h, j i
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	k = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 16
	n = l0 + l
	*I(p.Add(a, v(u(b))+4)) = n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = n
	Fn33445(m, r, s, b+l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	f = 0
	c = f
	d = f
	e = w
	g = f
b:
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(x-e, i(80))
	if u(y) <= u(c) {
		goto c
	}
	if c == 0 {
		h = e
		j = g
		goto d
	}
	o = e + d
	z = Fn33446(m, b+4, o+-80, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	h = B
	j = g + z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d+24)), 0, 4))) = j
	c = c + 1
	d = d + 80
	e = h
	g = j
	goto b
a:
	return
c:
	m.G0 = b + 32
	return
}
func Fn33455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn33509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn33546(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn33544(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn33549(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, q, r, s, t, e, l, f, h, k, w, c, x, y i
	var z, A, g, B, C, E, F, G, H, K, L, N, O, P, Q, R i
	var S, T i
	var U, V j
	var W, X d
	_ = B
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4)))
	r = m.T0[q].(func(*base.Module, i) i)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if u(r) < 4 {
		goto c
	}
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	l = 8
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = V
	f = t + -48
	h = e + 24
	k = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	x = Fn29296(m, h, f)
	a = m.M
	if x != 0 {
		g = k
		goto b
	}
	y = Fn29296(m, h, e)
	a = m.M
	if y != 0 {
		g = k
		goto b
	}
	z = Fn29296(m, f, e)
	a = m.M
	if z != 0 {
		g = k
		goto b
	}
	W = Fn30095(m, f, h, b)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = W
	X = Fn30095(m, f, e, b)
	a = m.M
	*D(p.Add(a, u(c))) = X
	A = Fn30049(m, c+8, c)
	a = m.M
	g = A
b:
	m.G0 = c + 16
	if g != 0 {
		goto c
	}
	B = Fn33555(m, l0, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 44, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn33556(m, l0+4, G+-1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+4))
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	m.T0[O].(func(*base.Module, i, i))(m, l0, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4)))
	S = m.T0[R].(func(*base.Module, i) i)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 3 < u(S) {
		goto d
	}
c:
	m.G0 = b + 16
	return
a:
	return
}
func Fn33572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, f, d, g, h, k, n, o, q, r, s, t, w i
	var x, y, z j
	_, _ = r, t
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = 0
b:
	f = l1 + e
	if f != l2 {
		d = l3 + e
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		x = *J(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = x
		h = 16
		y = *J(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = y
		*I(p.Add(a, u(d))) = 10841392
		k = 24
		*I(p.Add(a, v(u(c))+28)) = d + k
		e = e + k
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	Fn33574(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn30524(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn30524(m, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
}
func Fn33725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, s, c, t, e, B, b, C, E, w, x, f i
	var l, n, F, y, g, G, H, o, z, h, j, k, q, r d
	A = m.G0
	s = 16
	c = A - s
	m.G0 = c
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_sub(l, n)
	t = 8
	e = c + t
	B = m.G0
	b = B - s
	m.G0 = b
	F = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.F64_abs(F)
	*J(p.Add(a, u(b))) = 4614256656552045848
	C = Fn29370(m, b+t, b)
	a = m.M
	if C != 0 {
		o = d(3.141592653589793)
		goto b
	}
	y = d(3.141592653589793)
	g = *D(p.Add(a, u(e)))
	if base.F64_gt(g, y) == 0 {
		goto d
	}
	G = Fn11973(m, base.F64_add(g, d(3.141592653589793)), d(6.283185307179586))
	a = m.M
	*D(p.Add(a, u(e))) = base.F64_add(G, d(-3.141592653589793))
	*J(p.Add(a, v(u(b))+8)) = -4609115380302729960
	E = Fn29370(m, e, b+8)
	a = m.M
	if E != 0 {
		o = y
		goto b
	}
c:
	m.G0 = b + 16
	w = 1
	z = *D(p.Add(a, v(u(c))+8))
	if base.F64_eq(z, d(3.141592653589793)) != 0 {
		f = w
		goto a
	}
	if base.F64_eq(z, d(-3.141592653589793)) != 0 {
		f = w
		goto a
	}
	x = 0
	h = d(6.283185307179586)
	j = base.F64_sub(l, base.F64_mul(base.F64_floor(base.F64_div(l, h)), h))
	k = base.F64_sub(n, base.F64_mul(base.F64_floor(base.F64_div(n, h)), h))
	if base.F64_lt(k, j) != 0 {
		goto e
	}
	q = k
f:
	if base.F64_gt(q, d(3.141592653589793)) == 0 {
		f = x
		goto a
	}
	if base.F64_lt(j, k) != 0 {
		goto g
	}
	r = k
h:
	if base.F64_lt(r, d(3.141592653589793)) == 0 {
		f = x
		goto a
	}
	f = base.F64_gt(base.F64_sub(q, r), d(3.141592653589793))
a:
	m.G0 = c + 16
	return f
b:
	*D(p.Add(a, u(e))) = o
	goto c
d:
	if base.F64_lt(g, d(-3.141592653589793)) == 0 {
		goto c
	}
	H = Fn11973(m, base.F64_add(g, d(-3.141592653589793)), d(6.283185307179586))
	a = m.M
	o = base.F64_add(H, d(3.141592653589793))
	goto b
e:
	q = j
	goto f
g:
	r = j
	goto h
}
func Fn33976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn34013(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn34011(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn34166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, f, d, g, h, k, n, o, q, r, s, t, w i
	var x, y, z j
	_, _ = r, t
	l = m.G0
	c = l - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l3
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+8)) = l0
	*I(p.Add(a, v(u(c))+16)) = c + 28
	*I(p.Add(a, v(u(c))+12)) = c + 24
	e = 0
b:
	f = l1 + e
	if f != l2 {
		d = l3 + e
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10842776
		g = 8
		x = *J(p.Add(a, base.MemoryEA(m, v(u(f+g)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 8))) = x
		h = 16
		y = *J(p.Add(a, base.MemoryEA(m, v(u(f+h)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(d+h)), 0, 8))) = y
		*I(p.Add(a, u(d))) = 10841392
		k = 24
		*I(p.Add(a, v(u(c))+28)) = d + k
		e = e + k
		goto b
	}
	n = 1
	*B(p.Add(a, v(u(c))+20)) = b(n)
	Fn34168(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	t = Fn30390(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 32
	return
c:
	q = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = Fn30390(m, c+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
a:
	return
}
func Fn34501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn34538(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn34536(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn34647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, q, A, b, d, f, r, B, s, C, g, h, D, E, e i
	var F, G, H, J, K, t, w, j, k, x, L, l, n, N, y, o i
	z = m.G0
	c = z - 16
	m.G0 = c
	q = l0 + 28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = A
	d = 0
	f = 1
d:
	r = base.B2i32(b == l1+24)
	if b == l1+24 {
		o = r
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = B
	s = c + 12
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	g = l0 + 32
	h = Fn34684(m, q, s, C, g)
	a = m.M
	if h == g {
		goto e
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if E <= D {
		e = h
		goto f
	}
e:
	e = g
f:
	if e == l0+32 {
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if F == 1 {
		goto g
	}
	G = Fn34682(m, l0, l1, e+20)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	if G == 0 {
		goto b
	}
g:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	if u(J+-1) < 2 {
		j = d
		k = f
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	w = 0
	if f&1 == w {
		goto i
	}
	j = t
	k = w
c:
	x = *I(p.Add(a, v(u(b))+4))
	if x == 0 {
		goto j
	}
	L = Fn31424(m, x)
	a = m.M
	y = L
k:
	b = y
	d = j
	f = k
	goto d
a:
	m.G0 = c + 16
	return o
l:
	o = 0
	goto a
b:
	goto l
h:
	return 0
i:
	if d != t {
		o = r
		goto a
	}
	j = d
	k = 0
	goto c
j:
	l = b
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l != N {
		l = n
		goto m
	}
	y = n
	goto k
}
func Fn35172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, f, c, e, k, g, l, n, d, o i
	var q, r, s, t j
	h = m.G0
	b = h - 48
	m.G0 = b
	f = l2 + 8
	q = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = r
	s = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = s
	t = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = t
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != e {
		goto c
	}
	Fn35173(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	g = c + 24
	if g != e {
		goto d
	}
	Fn35160(m, c, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
d:
	Fn35174(m, b+24, c, g, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = c + 48
e:
	if d == e {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = d
	*I(p.Add(a, v(u(b))+40)) = d + -24
	Fn35175(m, l1, b+40, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = d + 24
	goto e
}
func Fn35210(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, k, l, d, n, o, q, r, s, e, t, w, x, y i
	var z, A, B, f, g, C, D i
	var E j
	_, _ = A, C
	c = 0
	h = m.G0
	b = h - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1028, 4)))
	*I(p.Add(a, v(u(b))+12)) = d
	base.MemoryFill(m, b+16, i(0), i(40))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 184, 4)))
	*I(p.Add(a, v(u(b))+56)) = n
	*I(p.Add(a, v(u(d))+184)) = b + 12
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(b))+8)) = q
	if l0 == 0 {
		g = c
		goto d
	}
	r = Fn43026(m, b+8, l0, b+60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		f = c
		goto b
	}
	e = *I(p.Add(a, v(u(b))+60))
	if e == 0 {
		f = c
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 192, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = x
b:
	g = f
d:
	C = Fn46843(m, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	m.G0 = b + 64
	return g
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
	return 0
}
func Fn36088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, n, C, d, D, E, F, o, G, q, H, J, r, K, f i
	var g, L, s, N, e, O, P, Q, t, R, S, w, T, h, j, U i
	var x, y, V, k, l, W, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = C
d:
	if d == n {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = E + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(u(o)>>2)&1073741820)), 0, 4)))
	q = G + o&15*248
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if H != 1 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	if J == 1 {
		goto f
	}
e:
	r = *I(p.Add(a, v(u(d))+4))
	if r == 0 {
		goto g
	}
	K = Fn31424(m, r)
	a = m.M
	s = K
h:
	d = s
	goto d
c:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto i
	}
	V = Fn31424(m, y)
	a = m.M
	z = V
j:
	c = z
	goto b
f:
	N = *I(p.Add(a, v(u(c))+20))
	e = N
k:
	if e == n {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = P + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(t)>>2)&1073741820)), 0, 4)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R+t&15*248)), 37, 1))) = b(S)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto l
	}
	T = Fn31424(m, w)
	a = m.M
	x = T
m:
	e = x
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != L {
		f = g
		goto n
	}
	s = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != U {
		h = j
		goto o
	}
	x = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != W {
		k = l
		goto p
	}
	z = l
	goto j
}
func Fn36093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, k, l, n, r, s, t, w, f, c, d, e, g, x, y i
	var o, z, A, B, h, j i
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	k = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 16
	n = l0 + l
	*I(p.Add(a, v(u(b))+4)) = n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = n
	Fn33445(m, r, s, b+l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	f = 0
	c = f
	d = f
	e = w
	g = f
b:
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(x-e, i(80))
	if u(y) <= u(c) {
		goto c
	}
	if c == 0 {
		h = e
		j = g
		goto d
	}
	o = e + d
	z = Fn33446(m, b+4, o+-80, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	h = B
	j = g + z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d+24)), 0, 4))) = j
	c = c + 1
	d = d + 80
	e = h
	g = j
	goto b
a:
	return
c:
	m.G0 = b + 32
	return
}
func Fn36098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, n, C, d, D, E, F, o, G, q, H, J, r, K, f i
	var g, L, s, N, e, O, P, Q, t, R, S, w, T, h, j, U i
	var x, y, V, k, l, W, z i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = A
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = C
d:
	if d == n {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = E + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(u(o)>>2)&1073741820)), 0, 4)))
	q = G + o&15*248
	H = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if H != 1 {
		goto e
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 144, 4)))
	if J == 1 {
		goto f
	}
e:
	r = *I(p.Add(a, v(u(d))+4))
	if r == 0 {
		goto g
	}
	K = Fn31424(m, r)
	a = m.M
	s = K
h:
	d = s
	goto d
c:
	return
a:
	y = *I(p.Add(a, v(u(c))+4))
	if y == 0 {
		goto i
	}
	V = Fn31424(m, y)
	a = m.M
	z = V
j:
	c = z
	goto b
f:
	N = *I(p.Add(a, v(u(c))+20))
	e = N
k:
	if e == n {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+4))
	P = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	t = P + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O+i(u(t)>>2)&1073741820)), 0, 4)))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R+t&15*248)), 37, 1))) = b(S)
	w = *I(p.Add(a, v(u(e))+4))
	if w == 0 {
		goto l
	}
	T = Fn31424(m, w)
	a = m.M
	x = T
m:
	e = x
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != L {
		f = g
		goto n
	}
	s = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != U {
		h = j
		goto o
	}
	x = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != W {
		k = l
		goto p
	}
	z = l
	goto j
}
func Fn36140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, x, y, z, n, o, D, A, E, q, g, h, j, r, F i
	var G, b, d, e, H, J, k, K, L, l, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, s, aa, B, f, ab, t, w i
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	x = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 16
	z = l0 + y
	*I(p.Add(a, v(u(c))+4)) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = x
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = z
	D = base.I32_div_s(o-n, i(80))
	if o == n {
		goto c
	}
	A = 62 - base.I32_clz(D)<<1
d:
	Fn31528(m, n, o, c+y, A, 1)
	a = m.M
	E = *I(p.Add(a, u(l0)))
	q = 0
	g = q
	h = q
	j = E
	r = q
e:
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(F-j, i(80))
	if u(G) <= u(g) {
		goto f
	}
	if g == 0 {
		t = j
		w = r
		goto g
	}
	b = c + 4
	d = j + h
	e = d + -80
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = Fn29558(m, H, J, e)
	a = m.M
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+4))
	l = Fn29558(m, K, L, d)
	a = m.M
	if k|l != 0 {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = Fn29555(m, N, O, e)
	a = m.M
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+4))
	S = Fn29555(m, Q, R, d)
	a = m.M
	f = base.B2i32(P < S)
a:
	ab = *I(p.Add(a, u(l0)))
	t = ab
	w = r + f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+h+24)), 0, 4))) = w
	g = g + 1
	h = h + 80
	j = t
	r = w
	goto e
c:
	A = 0
	goto d
f:
	m.G0 = c + 32
	return
h:
	if k != 0 {
		goto i
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V == -1 {
		f = 1
		goto a
	}
i:
	if l != 0 {
		goto j
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		goto b
	}
j:
	if k == l {
		goto k
	}
	f = base.B2i32(k < l)
	goto a
b:
	f = 0
	goto a
k:
	Z = *I(p.Add(a, v(u(b))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+4))
	B = Fn29558(m, aa, d, e)
	a = m.M
	f = base.B2i32(s == 0-B) & base.B2i32(B < s)
	goto a
}
func Fn36145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn36221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn36231(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, x, y, z, n, o, D, A, E, q, g, h, j, r, F i
	var G, b, d, e, H, J, k, K, L, l, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, s, aa, B, f, ab, t, w i
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	x = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 16
	z = l0 + y
	*I(p.Add(a, v(u(c))+4)) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = x
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = z
	D = base.I32_div_s(o-n, i(80))
	if o == n {
		goto c
	}
	A = 62 - base.I32_clz(D)<<1
d:
	Fn36245(m, n, o, c+y, A, 1)
	a = m.M
	E = *I(p.Add(a, u(l0)))
	q = 0
	g = q
	h = q
	j = E
	r = q
e:
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(F-j, i(80))
	if u(G) <= u(g) {
		goto f
	}
	if g == 0 {
		t = j
		w = r
		goto g
	}
	b = c + 4
	d = j + h
	e = d + -80
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = Fn29558(m, H, J, e)
	a = m.M
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+4))
	l = Fn29558(m, K, L, d)
	a = m.M
	if k|l != 0 {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = Fn29555(m, N, O, e)
	a = m.M
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+4))
	S = Fn29555(m, Q, R, d)
	a = m.M
	f = base.B2i32(P < S)
a:
	ab = *I(p.Add(a, u(l0)))
	t = ab
	w = r + f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+h+24)), 0, 4))) = w
	g = g + 1
	h = h + 80
	j = t
	r = w
	goto e
c:
	A = 0
	goto d
f:
	m.G0 = c + 32
	return
h:
	if k != 0 {
		goto i
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V == -1 {
		f = 1
		goto a
	}
i:
	if l != 0 {
		goto j
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		goto b
	}
j:
	if k == l {
		goto k
	}
	f = base.B2i32(l < k)
	goto a
b:
	f = 0
	goto a
k:
	Z = *I(p.Add(a, v(u(b))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+4))
	B = Fn29558(m, aa, d, e)
	a = m.M
	f = base.B2i32(s == 0-B) & base.B2i32(s < B)
	goto a
}
func Fn36243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841320
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn31517(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn36395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn36405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, k, l, n, r, s, t, w, f, c, d, e, g, x, y i
	var o, z, A, B, h, j i
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	k = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 16
	n = l0 + l
	*I(p.Add(a, v(u(b))+4)) = n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = n
	Fn36415(m, r, s, b+l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	f = 0
	c = f
	d = f
	e = w
	g = f
b:
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(x-e, i(80))
	if u(y) <= u(c) {
		goto c
	}
	if c == 0 {
		h = e
		j = g
		goto d
	}
	o = e + d
	z = Fn36416(m, b+4, o+-80, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	h = B
	j = g + z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d+24)), 0, 4))) = j
	c = c + 1
	d = d + 80
	e = h
	g = j
	goto b
a:
	return
c:
	m.G0 = b + 32
	return
}
func Fn36417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, b, c, e, f, g, h, k i
	var l, n, o, q, r, s j
	_ = g
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 16
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l4+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = n
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l4+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	*I(p.Add(a, v(u(b))+36)) = l2
	*I(p.Add(a, v(u(b))+32)) = l1
	*J(p.Add(a, v(u(b))+24)) = -4294967296
	*I(p.Add(a, u(b))) = 10841392
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(b))+8)) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = f
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = q
	g = Fn33457(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	if l5 == 0 {
	} else {
		r = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(l3+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = s
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		*I(p.Add(a, v(u(l0))+40)) = k + 1
	}
	m.G0 = b + 80
	return
}
func Fn36538(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, d, k, c, l, n, o, e, q, r, s, t, w i
	var x j
	_, _ = n, t
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842864
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	*J(p.Add(a, v(u(l0))+4)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = Fn36599(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if u(d) < 2 {
		goto c
	}
	c = 0
d:
	if u(d) <= u(c) {
		goto e
	}
	Fn36537(m, b+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn34728(m, l0+4, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = c + 1
	goto d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn30458(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
b:
	return
c:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
e:
	m.G0 = b + 32
	return
	goto b
}
func Fn36547(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, d, k, c, l, n, o, e, q, r, s, t, w i
	var x j
	_, _ = n, t
	f = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843052
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	*J(p.Add(a, v(u(l0))+4)) = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = h
	d = Fn36606(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if u(d) < 2 {
		goto c
	}
	c = 0
d:
	if u(d) <= u(c) {
		goto e
	}
	Fn36546(m, b+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn34734(m, l0+4, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = c + 1
	goto d
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	s = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = Fn30511(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
b:
	return
c:
	e = Fn9036(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9706668
	Fn9040(m, e, 9706680, 3542)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
e:
	m.G0 = b + 32
	return
	goto b
}
func Fn36748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, q, b, r, c, f, s, g, t, h d
	var w, x, y, z j
	var k, l, n, o i
	e = d(0)
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = w | 2199023255552
	k = *I(p.Add(a, v(u(l0))+8))
	if k == 0 {
		b = e
	} else {
		q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		b = q
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = x | 2199023255552
	l = *I(p.Add(a, v(u(l1))+8))
	if l == 0 {
		c = e
	} else {
		r = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		c = r
	}
	if base.F64_ne(b, c) != 0 {
		return base.F64_lt(b, c)
	}
	y = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = y | 2199023255552
	f = d(0)
	n = *I(p.Add(a, v(u(l0))+8))
	if n == 0 {
		g = f
	} else {
		s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
		g = s
	}
	z = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = z | 2199023255552
	o = *I(p.Add(a, v(u(l1))+8))
	if o == 0 {
		h = f
	} else {
		t = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
		h = t
	}
	return base.F64_lt(g, h)
}
func Fn36989(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, k, x, l, d, y, g, z, n, A, o, e, f, B, q i
	var C, c, D, h, E, r, s, t, F, j, G i
	_, _ = y, D
	w = m.G0
	b = w - 16
	m.G0 = b
	k = 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = l0 + k
	d = *I(p.Add(a, v(u(l0))+4))
	y = base.B2i32(d < 0)
	if d < 0 {
		g = x
	} else {
		g = l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d < 0 {
		n = z
	} else {
		n = d
	}
	A = m.G0
	o = 16
	e = A - o
	m.G0 = e
	Fn36991(m, b+k, g, g+n<<2, l1, e+15, e+14)
	a = m.M
	m.G0 = e + o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if f == B {
	} else {
		q = f + 4
		C = *I(p.Add(a, v(u(l0))+8))
		c = *I(p.Add(a, v(u(l0))+4))
		D = base.B2i32(c < 0)
		if c < 0 {
			h = C
		} else {
			h = l
		}
		E = *I(p.Add(a, v(u(l0))+12))
		if c < 0 {
			r = E
		} else {
			r = c
		}
		s = r << 2
		if q == h+s {
			j = c
		} else {
			t = s - (f - h) + -4
			if t == 0 {
			} else {
				base.MemoryCopy(m, f, q, t)
			}
			F = *I(p.Add(a, v(u(l0))+4))
			j = F
		}
		if j < 0 {
			G = *I(p.Add(a, v(u(l0))+12))
			*I(p.Add(a, v(u(l0))+12)) = G + -1
		} else {
			*I(p.Add(a, v(u(l0))+4)) = j + -1
		}
	}
	m.G0 = b + 16
	return
}
func Fn38809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var D, c, E, F, G, o, H, K, L, N, f, h, q, r, d, k i
	var O, P, Q, R, s, S, T, U, t, V, W, X, Y, g, l, w i
	var x, e, n, Z, aa, ab, ac, y, ad, ae, af, z, A, C i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av j
	_, _ = T, ae
	D = m.G0
	c = D - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	F = *I(p.Add(a, v(u(l4))+220))
	if F != 1 {
		goto a
	}
	G = Fn29563(m, l0)
	a = m.M
	if G == 2 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	L = Fn35440(m, l5)
	a = m.M
	N = Fn29558(m, H, K, L)
	a = m.M
	f = c + 8
	h = l4 + 32
	switch N + 1 {
	case 0:
		goto h
	case 1:
		r = 0
		goto i
	case 2:
		q = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = ai
	z = 136
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aj
	A = 144
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l4+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = am
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = an
	r = 1
i:
	if r == 0 {
		goto a
	}
	d = c + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if u(k+-1) < 2 {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if 1 < u(O+-1) {
		goto l
	}
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = P
l:
	Q = base.B2i32(k != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 1))) = b(Q)
	if k != 3 {
		goto m
	}
	*I(p.Add(a, v(u(d))+32)) = 4
m:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch R + -2 {
	case 0:
		goto n
	case 1:
		s = 4
		goto c
	default:
	}
o:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	T = Fn29517(m, S, c+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
a:
	if E != 1 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	X = Fn35441(m, l5)
	a = m.M
	Y = Fn29558(m, V, W, X)
	a = m.M
	g = c + 8
	l = l4 + 32
	switch Y + 1 {
	case 0:
		goto p
	case 1:
		x = 0
		goto q
	case 2:
		w = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(g))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = aq
	C = 80
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 8))) = as
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = av
	x = 1
q:
	if x == 0 {
		goto e
	}
	e = c + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(n+-1) < 2 {
		goto s
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 1 < u(Z+-1) {
		goto t
	}
s:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = aa
t:
	ab = base.B2i32(n != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))) = b(ab)
	if n != 3 {
		goto u
	}
	*I(p.Add(a, v(u(e))+32)) = 4
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch ac + -2 {
	case 0:
		goto v
	case 1:
		y = 4
		goto g
	default:
	}
w:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ae = Fn29517(m, ad, c+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = q
	goto j
h:
	q = 1
	goto b
c:
	*I(p.Add(a, v(u(d))+96)) = s
	goto o
n:
	s = 1
	goto c
d:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = w
	goto r
p:
	w = 1
	goto f
g:
	*I(p.Add(a, v(u(e))+96)) = y
	goto w
v:
	y = 1
	goto g
}
func Fn39059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var C, c, D, E, F, o, G, H, K, L, f, h, q, r, d, k i
	var N, O, P, Q, s, R, S, T, t, U, V, W, X, g, l, w i
	var x, e, n, Y, Z, aa, ab, y, ac, ad, ae, z, A i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au j
	_, _ = S, ad
	C = m.G0
	c = C - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	E = *I(p.Add(a, v(u(l4))+244))
	if E != 1 {
		goto a
	}
	F = Fn30044(m, l0)
	a = m.M
	if F == 2 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	K = Fn35833(m, l5)
	a = m.M
	L = Fn30039(m, l5, G, H, K)
	a = m.M
	f = c + 8
	h = l4 + 56
	switch L + 1 {
	case 0:
		goto h
	case 1:
		r = 0
		goto i
	case 2:
		q = 2
		goto b
	default:
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4))) = 3
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	*J(p.Add(a, u(f))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	*J(p.Add(a, v(u(f))+56)) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aj
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = ak
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = am
	r = 1
i:
	if r == 0 {
		goto a
	}
	d = c + 8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if u(k+-1) < 2 {
		goto k
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	if 1 < u(N+-1) {
		goto l
	}
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(d))+16)) = O
l:
	P = base.B2i32(k != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 1))) = b(P)
	if k != 3 {
		goto m
	}
	*I(p.Add(a, v(u(d))+32)) = 4
m:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	switch Q + -2 {
	case 0:
		goto n
	case 1:
		s = 4
		goto c
	default:
	}
o:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	S = Fn30000(m, R, c+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
a:
	if D != 1 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	W = Fn35834(m, l5)
	a = m.M
	X = Fn30039(m, l5, U, V, W)
	a = m.M
	g = c + 8
	l = l4 + 56
	switch X + 1 {
	case 0:
		goto p
	case 1:
		x = 0
		goto q
	case 2:
		w = 2
		goto f
	default:
	}
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = 3
	z = 72
	an = *J(p.Add(a, base.MemoryEA(m, v(u(l4+z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = an
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(g))) = ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = as
	A = 136
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(l4+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = au
	x = 1
q:
	if x == 0 {
		goto e
	}
	e = c + 8
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(n+-1) < 2 {
		goto s
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 1 < u(Y+-1) {
		goto t
	}
s:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = Z
t:
	aa = base.B2i32(n != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))) = b(aa)
	if n != 3 {
		goto u
	}
	*I(p.Add(a, v(u(e))+32)) = 4
u:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch ab + -2 {
	case 0:
		goto v
	case 1:
		y = 4
		goto g
	default:
	}
w:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ad = Fn30000(m, ac, c+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
e:
	m.G0 = c + 176
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = q
	goto j
h:
	q = 1
	goto b
c:
	*I(p.Add(a, v(u(d))+96)) = s
	goto o
n:
	s = 1
	goto c
d:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = w
	goto r
p:
	w = 1
	goto f
g:
	*I(p.Add(a, v(u(e))+96)) = y
	goto w
v:
	y = 1
	goto g
}
func Fn39878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn40119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn40429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn40468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn40527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn40644(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn40781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn40894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, n, s, z, A, t, o, B, h, c, b, e, k, f, w, q i
	var l, C i
	var x, g, y d
	var E, F j
	if l2 < 2 {
		goto a
	}
	r = i(u(l2+-2) >> 1)
	n = l0 + r<<4
	x = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	s = l1 + -16
	g = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	if base.F64_gt(x, g) == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	o = z
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 4)))
	c = r
	e = n
	f = s
	h = c
	b = e
	k = f
b:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = E
	w = 8
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8))) = F
	if h == 0 {
		goto c
	}
	q = i(u(h+-1) >> 1)
	l = l0 + q<<4
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	if base.F64_gt(y, g) != 0 {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
	if base.F64_ne(y, g) != 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if u(o) < u(C) {
		c = q
		e = l
		f = b
		h = c
		b = e
		k = f
		goto b
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = B
	*I(p.Add(a, v(u(b))+8)) = o
	*D(p.Add(a, u(b))) = g
a:
	return
d:
	if base.F64_ne(x, g) != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 4)))
	if u(A) <= u(t) {
		goto a
	}
	o = t
	goto e
}
func Fn41016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, n, D, d, E, F, G, o, q, H, r, J, K, s, L i
	var f, g, N, t, O, e, P, Q, R, w, S, T, x, U, h, j i
	var V, y, z, W, k, l, X, A i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = C
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = D
d:
	if d == n {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = F + G
	q = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(o)>>(uint(q)%32))&1073741820)), 0, 4)))
	r = H + o&15*248
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if J != q {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	if K == 2 {
		goto f
	}
e:
	s = *I(p.Add(a, v(u(d))+4))
	if s == 0 {
		goto g
	}
	L = Fn31424(m, s)
	a = m.M
	t = L
h:
	d = t
	goto d
c:
	return
a:
	z = *I(p.Add(a, v(u(c))+4))
	if z == 0 {
		goto i
	}
	W = Fn31424(m, z)
	a = m.M
	A = W
j:
	c = A
	goto b
f:
	O = *I(p.Add(a, v(u(c))+20))
	e = O
k:
	if e == n {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = Q + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(w)>>2)&1073741820)), 0, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+w&15*248)), 37, 1))) = b(T)
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto l
	}
	U = Fn31424(m, x)
	a = m.M
	y = U
m:
	e = y
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != N {
		f = g
		goto n
	}
	t = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != V {
		h = j
		goto o
	}
	y = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto p
	}
	A = l
	goto j
}
func Fn41021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, k, l, n, r, s, t, w, f, c, d, e, g, x, y i
	var o, z, A, B, h, j i
	q = m.G0
	b = q - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	k = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	l = 16
	n = l0 + l
	*I(p.Add(a, v(u(b))+4)) = n
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	*I(p.Add(a, v(u(b))+20)) = l1
	*I(p.Add(a, v(u(b))+16)) = n
	Fn33445(m, r, s, b+l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	f = 0
	c = f
	d = f
	e = w
	g = f
b:
	x = *I(p.Add(a, v(u(l0))+4))
	y = base.I32_div_s(x-e, i(80))
	if u(y) <= u(c) {
		goto c
	}
	if c == 0 {
		h = e
		j = g
		goto d
	}
	o = e + d
	z = Fn33446(m, b+4, o+-80, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	h = B
	j = g + z
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d+24)), 0, 4))) = j
	c = c + 1
	d = d + 80
	e = h
	g = j
	goto b
a:
	return
c:
	m.G0 = b + 32
	return
}
func Fn41026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, n, D, d, E, F, G, o, q, H, r, J, K, s, L i
	var f, g, N, t, O, e, P, Q, R, w, S, T, x, U, h, j i
	var V, y, z, W, k, l, X, A i
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = C
b:
	if c == l1+4 {
		goto c
	}
	n = c + 24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	d = D
d:
	if d == n {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = F + G
	q = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(o)>>(uint(q)%32))&1073741820)), 0, 4)))
	r = H + o&15*248
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if J != q {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	if K == 2 {
		goto f
	}
e:
	s = *I(p.Add(a, v(u(d))+4))
	if s == 0 {
		goto g
	}
	L = Fn31424(m, s)
	a = m.M
	t = L
h:
	d = t
	goto d
c:
	return
a:
	z = *I(p.Add(a, v(u(c))+4))
	if z == 0 {
		goto i
	}
	W = Fn31424(m, z)
	a = m.M
	A = W
j:
	c = A
	goto b
f:
	O = *I(p.Add(a, v(u(c))+20))
	e = O
k:
	if e == n {
		goto a
	}
	P = *I(p.Add(a, v(u(l0))+4))
	Q = *I(p.Add(a, v(u(l0))+16))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	w = Q + R
	S = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(w)>>2)&1073741820)), 0, 4)))
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(S+w&15*248)), 37, 1))) = b(T)
	x = *I(p.Add(a, v(u(e))+4))
	if x == 0 {
		goto l
	}
	U = Fn31424(m, x)
	a = m.M
	y = U
m:
	e = y
	goto k
g:
	f = d
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != N {
		f = g
		goto n
	}
	t = g
	goto h
l:
	h = e
o:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if h != V {
		h = j
		goto o
	}
	y = j
	goto m
i:
	k = c
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if k != X {
		k = l
		goto p
	}
	A = l
	goto j
}
func Fn41105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, x, y, z, n, o, D, A, E, q, g, h, j, r, F i
	var G, b, d, e, H, J, k, K, L, l, N, O, P, Q, R, S i
	var T, U, V, W, X, Y, Z, s, aa, B, f, ab, t, w i
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l1
	x = l0 + 48
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = x
	y = 16
	z = l0 + y
	*I(p.Add(a, v(u(c))+4)) = z
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = x
	*I(p.Add(a, v(u(c))+20)) = l1
	*I(p.Add(a, v(u(c))+16)) = z
	D = base.I32_div_s(o-n, i(80))
	if o == n {
		goto c
	}
	A = 62 - base.I32_clz(D)<<1
d:
	Fn31528(m, n, o, c+y, A, 1)
	a = m.M
	E = *I(p.Add(a, u(l0)))
	q = 0
	g = q
	h = q
	j = E
	r = q
e:
	F = *I(p.Add(a, v(u(l0))+4))
	G = base.I32_div_s(F-j, i(80))
	if u(G) <= u(g) {
		goto f
	}
	if g == 0 {
		t = j
		w = r
		goto g
	}
	b = c + 4
	d = j + h
	e = d + -80
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	k = Fn29558(m, H, J, e)
	a = m.M
	K = *I(p.Add(a, u(b)))
	L = *I(p.Add(a, v(u(b))+4))
	l = Fn29558(m, K, L, d)
	a = m.M
	if k|l != 0 {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	O = *I(p.Add(a, v(u(b))+4))
	P = Fn29555(m, N, O, e)
	a = m.M
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+4))
	S = Fn29555(m, Q, R, d)
	a = m.M
	f = base.B2i32(P < S)
a:
	ab = *I(p.Add(a, u(l0)))
	t = ab
	w = r + f
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(t+h+24)), 0, 4))) = w
	g = g + 1
	h = h + 80
	j = t
	r = w
	goto e
c:
	A = 0
	goto d
f:
	m.G0 = c + 32
	return
h:
	if k != 0 {
		goto i
	}
	T = *I(p.Add(a, u(b)))
	U = *I(p.Add(a, v(u(b))+4))
	V = Fn29555(m, T, U, e)
	a = m.M
	if V == -1 {
		f = 1
		goto a
	}
i:
	if l != 0 {
		goto j
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+4))
	Y = Fn29555(m, W, X, d)
	a = m.M
	if Y == -1 {
		goto b
	}
j:
	if k == l {
		goto k
	}
	f = base.B2i32(k < l)
	goto a
b:
	f = 0
	goto a
k:
	Z = *I(p.Add(a, v(u(b))+4))
	s = Fn29558(m, Z, e, d)
	a = m.M
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(b))+4))
	B = Fn29558(m, aa, d, e)
	a = m.M
	f = base.B2i32(s == 0-B) & base.B2i32(B < s)
	goto a
}
func Fn41110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41374(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, g, h, k, f, l, t, n, e, o, w, x, y, z i
	var A i
	var q j
	var C, E, F, G d
	r = m.G0
	c = r - 48
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if s != 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		h = 10841392
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = h
		q = 9221120237041090560
		*J(p.Add(a, v(u(c))+16)) = q
		*J(p.Add(a, v(u(c))+8)) = q
		*I(p.Add(a, u(c))) = h
		C = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = C
		E = *D(p.Add(a, v(u(g))+8))
		*D(p.Add(a, v(u(c))+32)) = E
		k = l0 + 16
		f = 0
		for {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			F = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8)))
			*D(p.Add(a, v(u(c))+16)) = F
			G = *D(p.Add(a, v(u(l))+8))
			*D(p.Add(a, v(u(c))+8)) = G
			t = m.G0
			n = 32
			e = t - n
			m.G0 = e
			o = e + 16
			Fn29839(m, c+24, o)
			a = m.M
			Fn29839(m, c, e)
			a = m.M
			w = Fn29840(m, o, e)
			a = m.M
			m.G0 = e + n
			if w == 0 {
				break
			}
			x = *I(p.Add(a, u(l0)))
			y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 84, 4)))
			if u(y) <= u(f) {
				break
			}
			Fn30113(m, k, 1)
			a = m.M
			f = f + 1
			continue
			break
		}
		z = 1
		*B(p.Add(a, v(u(l0))+32)) = b(z)
	}
	A = *I(p.Add(a, v(u(l0))+16))
	m.G0 = c + 48
	return A
}
func Fn41630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn41719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, k, b, l, n, o, e, f, c, t, q, w, r, x, y i
	var s i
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
	c = Fn9012(m, 36)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = g
	*J(p.Add(a, u(c))) = g
	q = c + 28
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+8)) = e
	*I(p.Add(a, v(u(c))+24)) = q
	w = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if r == 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = r
e:
	x = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, x, c)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = y + 1
	s = c
f:
	return s + 20
c:
	b = h
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if l <= d {
		goto g
	}
	n = *I(p.Add(a, u(b)))
	if n != 0 {
		b = n
		goto b
	}
	e = b
	f = b
	goto a
h:
	e = b
	f = b + 4
	goto a
g:
	if !(l < d) {
		s = b
		goto f
	}
	o = *I(p.Add(a, v(u(b))+4))
	if o != 0 {
		b = o
		goto b
	}
	goto h
d:
	return 0
}
func Fn42126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, n, o, I, J, K, L, c, N, O, q, r, P, Q d
	var R, S, f, T, w, x, U, B, C, E, g, V, s, t, W, X d
	var Y, Z, e, aa, ab, ac, F d
	var ad, h, y, ae, af, k, z, ag, ah, l, A, ai i
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ad = m.G0
	h = ad - 16
	m.G0 = h
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		if u(y) < 2146435072 {
			ae = Fn11984(m, b, h)
			a = m.M
			n = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
			o = *D(p.Add(a, u(h)))
			switch ae & 3 {
			default:
				I = Fn11985(m, o, n, 1)
				a = m.M
				c = I
			case 1:
				J = Fn11982(m, o, n)
				a = m.M
				c = J
			case 2:
				K = Fn11985(m, o, n, 1)
				a = m.M
				c = base.F64_neg(K)
			case 3:
				L = Fn11982(m, o, n)
				a = m.M
				c = base.F64_neg(L)
			}
		} else {
			c = base.F64_sub(b, b)
		}
	} else {
		if u(y) < 1045430272 {
			c = b
		} else {
			H = Fn11985(m, b, d(0), 0)
			a = m.M
			c = H
		}
	}
	m.G0 = h + 16
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	af = m.G0
	k = af - 16
	m.G0 = k
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		if u(z) < 2146435072 {
			ag = Fn11984(m, b, k)
			a = m.M
			q = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			r = *D(p.Add(a, u(k)))
			switch ag & 3 {
			default:
				P = Fn11982(m, r, q)
				a = m.M
				f = P
			case 1:
				Q = Fn11985(m, r, q, 1)
				a = m.M
				f = base.F64_neg(Q)
			case 2:
				R = Fn11982(m, r, q)
				a = m.M
				f = base.F64_neg(R)
			case 3:
				S = Fn11985(m, r, q, 1)
				a = m.M
				f = S
			}
		} else {
			f = base.F64_sub(b, b)
		}
	} else {
		if u(z) < 1044816030 {
			f = d(1)
		} else {
			O = Fn11982(m, b, d(0))
			a = m.M
			f = O
		}
	}
	m.G0 = k + 16
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	w = d(1)
	x = base.F64_mul(f, base.F64_mul(N, base.F64_div(w, base.F64_sqrt(base.F64_sub(w, base.F64_mul(c, base.F64_mul(G, c)))))))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(T, x)
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	B = *D(p.Add(a, v(u(l1))+24))
	C = *D(p.Add(a, u(l3)))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	g = base.F64_mul(base.F64_add(C, E), d(0.5))
	ah = m.G0
	l = ah - 16
	m.G0 = l
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(A) {
		if u(A) < 2146435072 {
			ai = Fn11984(m, g, l)
			a = m.M
			s = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
			t = *D(p.Add(a, u(l)))
			switch ai & 3 {
			default:
				W = Fn11985(m, t, s, 1)
				a = m.M
				e = W
			case 1:
				X = Fn11982(m, t, s)
				a = m.M
				e = X
			case 2:
				Y = Fn11985(m, t, s, 1)
				a = m.M
				e = base.F64_neg(Y)
			case 3:
				Z = Fn11982(m, t, s)
				a = m.M
				e = base.F64_neg(Z)
			}
		} else {
			e = base.F64_sub(g, g)
		}
	} else {
		if u(A) < 1045430272 {
			e = g
		} else {
			V = Fn11985(m, g, d(0), 0)
			a = m.M
			e = V
		}
	}
	m.G0 = l + 16
	aa = Fn9793(m, base.F64_sub(w, base.F64_mul(base.F64_mul(B, e), e)), d(1.5))
	a = m.M
	ab = *D(p.Add(a, v(u(l0))+304))
	ac = *D(p.Add(a, v(u(l0))+296))
	F = d(1)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(x, U), x), base.F64_sub(C, E)), base.F64_mul(ab, base.F64_add(base.F64_div(ac, base.F64_div(base.F64_sub(F, B), aa)), F)))
	return
}
func Fn42493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, ah, E, F, ai, aj, ak, al, h, b, c, am, G, H, an, ao d
	var ap, aq, k, ar, I, J, as, at, au, av, l, aw, K, L, ax, ay d
	var az, aA, n, aB, N, O, aC, aD, aE, aF, o, ad, ae, q, aG, aH d
	var P, Q, aI, aJ, aK, aL, f, e, aM, R, S, aN, aO, aP, aQ, r d
	var aR, T, U, aS, aT, aU, aV, s d
	var aW, t, V, aX, af, ag, aY, w, W, aZ, a0, x, X, a1, a2, y i
	var Y, a3, a4, z, Z, a5, a6, A, aa, a7, a8, B, ab, a9, ba, C i
	var ac, bb i
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aW = m.G0
	t = aW - 16
	m.G0 = t
	V = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(V) {
		goto i
	}
	if u(V) < 1045430272 {
		h = g
		goto a
	}
	ah = Fn11985(m, g, d(0), 0)
	a = m.M
	h = ah
a:
	m.G0 = t + 16
	af = -21
	b = g
j:
	ag = af + 1
	if ag == 0 {
		q = b
		goto k
	}
	c = base.F64_mul(b, d(0.5))
	aY = m.G0
	w = aY - 16
	m.G0 = w
	W = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(W) {
		goto l
	}
	if u(W) < 1044816030 {
		k = d(1)
		goto b
	}
	am = Fn11982(m, c, d(0))
	a = m.M
	k = am
b:
	m.G0 = w + 16
	a0 = m.G0
	x = a0 - 16
	m.G0 = x
	X = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(X) {
		goto m
	}
	if u(X) < 1044816030 {
		l = d(1)
		goto c
	}
	ar = Fn11982(m, b, d(0))
	a = m.M
	l = ar
c:
	m.G0 = x + 16
	a2 = m.G0
	y = a2 - 16
	m.G0 = y
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto n
	}
	if u(Y) < 1045430272 {
		n = c
		goto d
	}
	aw = Fn11985(m, c, d(0), 0)
	a = m.M
	n = aw
d:
	m.G0 = y + 16
	a4 = m.G0
	z = a4 - 16
	m.G0 = z
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto o
	}
	if u(Z) < 1045430272 {
		o = b
		goto e
	}
	aB = Fn11985(m, b, d(0), 0)
	a = m.M
	o = aB
e:
	m.G0 = z + 16
	ad = base.F64_div(base.F64_sub(base.F64_add(n, o), base.F64_mul(h, d(1.7071067811865475))), base.F64_add(l, base.F64_mul(k, d(0.5))))
	ae = base.F64_sub(b, ad)
	if base.F64_lt(base.F64_abs(ad), d(1e-07)) == 0 {
		af = ag
		b = ae
		goto j
	}
	q = ae
k:
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	a6 = m.G0
	A = a6 - 16
	m.G0 = A
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto p
	}
	if u(aa) < 1044816030 {
		f = d(1)
		goto f
	}
	aH = Fn11982(m, q, d(0))
	a = m.M
	f = aH
f:
	m.G0 = A + 16
	e = base.F64_mul(q, d(0.5))
	a8 = m.G0
	B = a8 - 16
	m.G0 = B
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto q
	}
	if u(ab) < 1044816030 {
		r = d(1)
		goto g
	}
	aM = Fn11982(m, e, d(0))
	a = m.M
	r = aM
g:
	m.G0 = B + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(aG, d(0.3124597141037825)), base.F64_add(base.F64_div(base.F64_add(f, f), r), d(1)))
	ba = m.G0
	C = ba - 16
	m.G0 = C
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto r
	}
	if u(ac) < 1045430272 {
		s = e
		goto h
	}
	aR = Fn11985(m, e, d(0), 0)
	a = m.M
	s = aR
h:
	m.G0 = C + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(s, d(1.874758284622695))
	return
i:
	if !(u(V) < 2146435072) {
		h = base.F64_sub(g, g)
		goto a
	}
	aX = Fn11984(m, g, t)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	F = *D(p.Add(a, u(t)))
	switch aX & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	ai = Fn11985(m, F, E, 1)
	a = m.M
	h = ai
	goto a
u:
	al = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(al)
	goto a
t:
	ak = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(ak)
	goto a
s:
	aj = Fn11982(m, F, E)
	a = m.M
	h = aj
	goto a
l:
	if !(u(W) < 2146435072) {
		k = base.F64_sub(c, c)
		goto b
	}
	aZ = Fn11984(m, c, w)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = *D(p.Add(a, u(w)))
	switch aZ & 3 {
	default:
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	}
	an = Fn11982(m, H, G)
	a = m.M
	k = an
	goto b
x:
	aq = Fn11985(m, H, G, 1)
	a = m.M
	k = aq
	goto b
w:
	ap = Fn11982(m, H, G)
	a = m.M
	k = base.F64_neg(ap)
	goto b
v:
	ao = Fn11985(m, H, G, 1)
	a = m.M
	k = base.F64_neg(ao)
	goto b
m:
	if !(u(X) < 2146435072) {
		l = base.F64_sub(b, b)
		goto c
	}
	a1 = Fn11984(m, b, x)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	J = *D(p.Add(a, u(x)))
	switch a1 & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	as = Fn11982(m, J, I)
	a = m.M
	l = as
	goto c
A:
	av = Fn11985(m, J, I, 1)
	a = m.M
	l = av
	goto c
z:
	au = Fn11982(m, J, I)
	a = m.M
	l = base.F64_neg(au)
	goto c
y:
	at = Fn11985(m, J, I, 1)
	a = m.M
	l = base.F64_neg(at)
	goto c
n:
	if !(u(Y) < 2146435072) {
		n = base.F64_sub(c, c)
		goto d
	}
	a3 = Fn11984(m, c, y)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	L = *D(p.Add(a, u(y)))
	switch a3 & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	ax = Fn11985(m, L, K, 1)
	a = m.M
	n = ax
	goto d
D:
	aA = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(aA)
	goto d
C:
	az = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(az)
	goto d
B:
	ay = Fn11982(m, L, K)
	a = m.M
	n = ay
	goto d
o:
	if !(u(Z) < 2146435072) {
		o = base.F64_sub(b, b)
		goto e
	}
	a5 = Fn11984(m, b, z)
	a = m.M
	N = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	O = *D(p.Add(a, u(z)))
	switch a5 & 3 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	}
	aC = Fn11985(m, O, N, 1)
	a = m.M
	o = aC
	goto e
G:
	aF = Fn11982(m, O, N)
	a = m.M
	o = base.F64_neg(aF)
	goto e
F:
	aE = Fn11985(m, O, N, 1)
	a = m.M
	o = base.F64_neg(aE)
	goto e
E:
	aD = Fn11982(m, O, N)
	a = m.M
	o = aD
	goto e
p:
	if !(u(aa) < 2146435072) {
		f = base.F64_sub(q, q)
		goto f
	}
	a7 = Fn11984(m, q, A)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	Q = *D(p.Add(a, u(A)))
	switch a7 & 3 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
	aI = Fn11982(m, Q, P)
	a = m.M
	f = aI
	goto f
J:
	aL = Fn11985(m, Q, P, 1)
	a = m.M
	f = aL
	goto f
I:
	aK = Fn11982(m, Q, P)
	a = m.M
	f = base.F64_neg(aK)
	goto f
H:
	aJ = Fn11985(m, Q, P, 1)
	a = m.M
	f = base.F64_neg(aJ)
	goto f
q:
	if !(u(ab) < 2146435072) {
		r = base.F64_sub(e, e)
		goto g
	}
	a9 = Fn11984(m, e, B)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 8)))
	S = *D(p.Add(a, u(B)))
	switch a9 & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	aN = Fn11982(m, S, R)
	a = m.M
	r = aN
	goto g
M:
	aQ = Fn11985(m, S, R, 1)
	a = m.M
	r = aQ
	goto g
L:
	aP = Fn11982(m, S, R)
	a = m.M
	r = base.F64_neg(aP)
	goto g
K:
	aO = Fn11985(m, S, R, 1)
	a = m.M
	r = base.F64_neg(aO)
	goto g
r:
	if !(u(ac) < 2146435072) {
		s = base.F64_sub(e, e)
		goto h
	}
	bb = Fn11984(m, e, C)
	a = m.M
	T = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	U = *D(p.Add(a, u(C)))
	switch bb & 3 {
	default:
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	}
	aS = Fn11985(m, U, T, 1)
	a = m.M
	s = aS
	goto h
P:
	aV = Fn11982(m, U, T)
	a = m.M
	s = base.F64_neg(aV)
	goto h
O:
	aU = Fn11985(m, U, T, 1)
	a = m.M
	s = base.F64_neg(aU)
	goto h
N:
	aT = Fn11982(m, U, T)
	a = m.M
	s = aT
	goto h
}
func Fn42635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Z, x, K, aa, ab, ac, ad, n, L, ae, af, o, N, ag, ah, q i
	var O, ai, P, T, U, y, r, z, aj, s, Q, ak, al i
	var V, c, am, A, B, an, ao, ap, aq, g, ar, e, as, C, E, at d
	var au, av, aw, k, ax, F, G, ay, az, aA, aB, h, f, t, aC, aD d
	var aE, w, aF, R, b, W, X, aG, H, J, aH, aI, aJ, aK, l, aL d
	var Y, S j
	Z = m.G0
	x = Z - 16
	m.G0 = x
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 4)))
	m.T0[ab].(func(*base.Module, i, i, i, i, i, i))(m, K, K+8, l2, l3, l4, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if base.F64_eq(V, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto h
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	ad = m.G0
	n = ad - 16
	m.G0 = n
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto i
	}
	if u(L) < 1045430272 {
		g = c
		goto b
	}
	am = Fn11985(m, c, d(0), 0)
	a = m.M
	g = am
b:
	m.G0 = n + 16
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 8)))
	e = base.F64_sub(V, ar)
	af = m.G0
	o = af - 16
	m.G0 = o
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto j
	}
	if u(N) < 1045430272 {
		k = e
		goto c
	}
	as = Fn11985(m, e, d(0), 0)
	a = m.M
	k = as
c:
	m.G0 = o + 16
	ah = m.G0
	q = ah - 16
	m.G0 = q
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto k
	}
	if u(O) < 1044816030 {
		h = d(1)
		goto d
	}
	ax = Fn11982(m, c, d(0))
	a = m.M
	h = ax
d:
	m.G0 = q + 16
	f = base.F64_mul(k, h)
	t = base.F64_neg(g)
	if base.F64_eq(t, t)&base.F64_eq(f, f) != 0 {
		goto l
	}
	b = base.F64_add(f, t)
a:
	if base.F64_lt(base.F64_abs(g), d(1e-50)) != 0 {
		goto m
	}
	W = b
n:
	if base.F64_lt(base.F64_abs(f), d(1e-50)) != 0 {
		goto o
	}
	X = b
p:
	*D(p.Add(a, u(l4))) = X
	aj = m.G0
	s = aj - 16
	m.G0 = s
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto q
	}
	if u(Q) < 1044816030 {
		l = d(1)
		goto e
	}
	aG = Fn11982(m, e, d(0))
	a = m.M
	l = aG
e:
	m.G0 = s + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = base.F64_mul(h, l)
	aL = Fn42012(m, x+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	*D(p.Add(a, u(l5))) = aL
h:
	m.G0 = x + 16
	return
f:
	return
i:
	if !(u(L) < 2146435072) {
		g = base.F64_sub(c, c)
		goto b
	}
	ae = Fn11984(m, c, n)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	B = *D(p.Add(a, u(n)))
	switch ae & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	an = Fn11985(m, B, A, 1)
	a = m.M
	g = an
	goto b
t:
	aq = Fn11982(m, B, A)
	a = m.M
	g = base.F64_neg(aq)
	goto b
s:
	ap = Fn11985(m, B, A, 1)
	a = m.M
	g = base.F64_neg(ap)
	goto b
r:
	ao = Fn11982(m, B, A)
	a = m.M
	g = ao
	goto b
j:
	if !(u(N) < 2146435072) {
		k = base.F64_sub(e, e)
		goto c
	}
	ag = Fn11984(m, e, o)
	a = m.M
	C = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	E = *D(p.Add(a, u(o)))
	switch ag & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	at = Fn11985(m, E, C, 1)
	a = m.M
	k = at
	goto c
w:
	aw = Fn11982(m, E, C)
	a = m.M
	k = base.F64_neg(aw)
	goto c
v:
	av = Fn11985(m, E, C, 1)
	a = m.M
	k = base.F64_neg(av)
	goto c
u:
	au = Fn11982(m, E, C)
	a = m.M
	k = au
	goto c
k:
	if !(u(O) < 2146435072) {
		h = base.F64_sub(c, c)
		goto d
	}
	ai = Fn11984(m, c, q)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	G = *D(p.Add(a, u(q)))
	switch ai & 3 {
	default:
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	}
	ay = Fn11982(m, G, F)
	a = m.M
	h = ay
	goto d
z:
	aB = Fn11985(m, G, F, 1)
	a = m.M
	h = aB
	goto d
y:
	aA = Fn11982(m, G, F)
	a = m.M
	h = base.F64_neg(aA)
	goto d
x:
	az = Fn11985(m, G, F, 1)
	a = m.M
	h = base.F64_neg(az)
	goto d
l:
	Y = base.I64_reinterpret_f64(t)
	P = base.I32_wrap_i64(j(v(Y) >> 32))
	T = base.I32_wrap_i64(Y)
	if P+-1072693248|T == 0 {
		aC = Fn11980(m, f)
		a = m.M
		b = aC
		goto a
	}
	U = i(u(P)>>30) & 2
	S = base.I64_reinterpret_f64(f)
	y = U | base.I32_wrap_i64(j(v(S)>>63))
	r = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if r|base.I32_wrap_i64(S) != 0 {
		goto A
	}
	switch y {
	default:
		R = f
	case 2:
		goto B
	case 3:
		goto C
	}
g:
	b = R
	goto a
A:
	z = P & 2147483647
	if z|T != 0 {
		goto D
	}
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
C:
	b = d(-3.141592653589793)
	goto a
B:
	b = d(3.141592653589793)
	goto a
D:
	if z != 2146435072 {
		goto E
	}
	if r == 2146435072 {
		aD = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826144, 8)))
		b = aD
		goto a
	}
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(y<<3)), 9826176, 8)))
	R = aF
	goto g
E:
	if r == 2146435072 {
		goto F
	}
	if u(r) <= u(z+67108864) {
		goto G
	}
F:
	b = base.F64_copysign(d(1.5707963267948966), f)
	goto a
G:
	if U == 0 {
		goto H
	}
	if u(r+67108864) < u(z) {
		w = d(0)
		goto I
	}
H:
	aE = Fn11980(m, base.F64_abs(base.F64_div(f, t)))
	a = m.M
	w = aE
I:
	switch y {
	default:
		R = w
		goto g
	case 1:
		goto J
	case 2:
		goto K
	case 3:
	}
	b = base.F64_add(base.F64_add(w, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
K:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(w, d(-1.2246467991473532e-16)))
	goto a
J:
	b = base.F64_neg(w)
	goto a
m:
	W = d(0)
	goto n
o:
	X = W
	goto p
q:
	if !(u(Q) < 2146435072) {
		l = base.F64_sub(e, e)
		goto e
	}
	ak = Fn11984(m, e, s)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	J = *D(p.Add(a, u(s)))
	switch ak & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	aH = Fn11982(m, J, H)
	a = m.M
	l = aH
	goto e
N:
	aK = Fn11985(m, J, H, 1)
	a = m.M
	l = aK
	goto e
M:
	aJ = Fn11982(m, J, H)
	a = m.M
	l = base.F64_neg(aJ)
	goto e
L:
	aI = Fn11985(m, J, H, 1)
	a = m.M
	l = base.F64_neg(aI)
	goto e
}
func Fn43552(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, k, l, n, o, q, d, r, s, t, w, x i
	var y, z, e, A, B, C, D i
	var E j
	f = Fn43948(m, l0+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto b
	}
	b = Fn43571(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	A = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 3
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 1
b:
	return e
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	E = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if v(l2) <= v(E) {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i, j) i)(m, d, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*J(p.Add(a, v(u(l0))+16)) = l2
f:
	if l3 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = l1
	e = 0
	goto b
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn43556(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, g, l, e, n, o, q, r, s, t, w, x, c, h, y, z i
	var j, f, d, A, C, D, E i
	_ = w
	k = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto b
	}
	Fn43558(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn43696(m, 18376512, l0+376)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 1))) = b(t)
	w = Fn44910(m, l0+256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = l0 + 192
	h = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn44942(m, l0+240, y)
	a = m.M
	z = *I(p.Add(a, v(u(c))+32))
	Fn44947(m, l0+212, z)
	a = m.M
	j = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(c))+20)) = h
	if j == h {
		goto d
	}
	Fn9058(m, j)
	a = m.M
d:
	f = *I(p.Add(a, v(u(c))+4))
	if f == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+8)) = f
	Fn9058(m, f)
	a = m.M
e:
	*I(p.Add(a, v(u(l0))+16)) = 11147356
	d = *I(p.Add(a, v(u(l0))+176))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+180)) = d
	A = *I(p.Add(a, v(u(l0))+184))
	Fn9018(m, d, A-d)
	a = m.M
f:
	C = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < C {
		goto g
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
g:
	return l0
c:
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
a:
	return 0
}
func Fn43672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, n, o, d, q, r, h, s, j, t, w, x, e, c, y, f i
	var k, l, z, A, C i
	g = 0
	n = l0 + 36
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if o == g {
		j = g
		goto a
	}
	d = l0 + 37
	q = 0
	r = o
b:
	if r&255 == 47 {
		goto c
	}
	h = q
d:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s != 0 {
		d = d + 1
		q = h
		r = s
		goto b
	}
	j = h
a:
	t = j - n + 1
	w = 511
	if u(t) < u(w) {
		goto e
	}
	x = w
f:
	if j != 0 {
		goto g
	}
	e = 0
h:
	c = g
i:
	if e == c {
		goto j
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))) = b(y)
	if y != 0 {
		c = c + 1
		goto i
	}
j:
	f = l1 + e
	k = l2
	l = e ^ 511
k:
	if l == 0 {
		goto l
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(z)
	A = 1
	if z != 0 {
		f = f + A
		k = k + A
		l = l + -1
		goto k
	}
m:
	return
c:
	h = d + -1
	goto d
e:
	x = t
	goto f
g:
	e = x
	goto h
l:
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(C)
	goto m
}
func Fn43674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, k, d, l, e, n, g i
	var h j
	switch l1 + 10 {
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
	case 6:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 9:
		c = 1373
		goto a
	case 10:
		goto j
	}
	c = 1379
a:
	f = 0
	Fn52178(m, c, f, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto k
	}
	return 1
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(l+-3) < 2 {
		g = 0
		goto l
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = h
	e = 0
	*I(p.Add(a, v(u(d))+588)) = e
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*I(p.Add(a, v(u(d))+72)) = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = h
	g = e
l:
	return g
b:
	c = 4085
	goto a
c:
	c = 1587
	goto a
d:
	c = 1378
	goto a
e:
	c = 1377
	goto a
f:
	c = 1041
	goto a
g:
	c = 1376
	goto a
h:
	c = 1375
	goto a
i:
	c = 1374
	goto a
k:
	return 0
}
func Fn43691(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var f, g, b, h, c, k, l, n, o, q, d, r, s, t, w, x i
	var y, z, e, A, B, C, D i
	var E j
	f = Fn43948(m, l0+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		e = 1
		goto b
	}
	b = Fn43802(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
e:
	A = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 3
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	m.T0[C].(func(*base.Module, i))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 1
b:
	return e
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	E = m.T0[o].(func(*base.Module, i) j)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if v(l2) <= v(E) {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	t = m.T0[s].(func(*base.Module, i, j) i)(m, d, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	*J(p.Add(a, v(u(l0))+16)) = l2
f:
	if l3 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4))) = l1
	e = 0
	goto b
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	m.T0[y].(func(*base.Module, i))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn43738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, g, w, x, y, z, A, B, C, D, E, F, d, e, c i
	var h, f, G, l, H, n, o, K, L, q, N, O, P, r i
	var s, Q, R j
	_ = O
	t = m.G0
	b = t - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	s = base.I64_extend_i32_u(l2)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = m.T0[x].(func(*base.Module, i, i, j) i)(m, g, l1, s)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto d
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 8)))
	*J(p.Add(a, v(u(l0))+1072)) = Q + s
	A = Fn43733(m, l0, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = A
e:
	m.G0 = b + 16
	return r
d:
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1756, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 52, 4)))
	d = 13122
	e = 0
	c = -40
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[9]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[10]))), 0, 4)))
	if d < f {
		goto b
	}
	if h+f <= d {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	l = 2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+(d-f)<<(uint(l)%32)+e<<(uint(l)%32))), 0, 4)))
	o = H
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 410724
	q = 1
	m.T0[L].(func(*base.Module, i, i, i, i, i))(m, l3, q, 13122, o, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	R = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8)))))
	O = Fn43735(m, l0, l3, R)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = q
		goto e
	}
a:
	return 0
c:
	o = 433701
	goto g
b:
	n = c + 4
	if n != 0 {
		e = h + e
		c = n
		goto f
	}
	goto c
	goto c
}
func Fn44183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var q, c, r, s, t, w, x, y, z, d, A, C, e, D, l, n i
	var g, E, o, F i
	var G, K, f j
	q = l10
	c = l0 + 168
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1064, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1072, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	G = *J(p.Add(a, v(u(l1))+1432))
	w = *I(p.Add(a, v(u(l1))+1464))
	x = *I(p.Add(a, v(u(l1))+1468))
	y = *I(p.Add(a, v(u(l1))+1760))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	K = *J(p.Add(a, v(u(l1))+v(k[19])))
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = f
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 2))) = h(d)
	*J(p.Add(a, v(u(c))+72)) = f
	*I(p.Add(a, v(u(c))+64)) = d
	*I(p.Add(a, v(u(c))+56)) = 2
	*J(p.Add(a, v(u(c))+40)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 8))) = 1095216660480
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 8))) = f
	*I(p.Add(a, v(u(c))+100)) = r
	*I(p.Add(a, v(u(c))+96)) = s
	*I(p.Add(a, v(u(c))+92)) = l2
	*I(p.Add(a, u(c))) = 11147688
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+200)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+284)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3288, 4))) = -65536
	*J(p.Add(a, v(u(c))+3280)) = -1
	*B(p.Add(a, v(u(c))+204)) = b(d)
	*I(p.Add(a, v(u(c))+200)) = d
	*J(p.Add(a, v(u(c))+192)) = K
	*H(p.Add(a, v(u(c))+190)) = h(d)
	*H(p.Add(a, v(u(c))+188)) = h(z)
	*I(p.Add(a, v(u(c))+180)) = d
	*H(p.Add(a, v(u(c))+170)) = h(x)
	*H(p.Add(a, v(u(c))+168)) = h(w)
	*J(p.Add(a, v(u(c))+160)) = G
	A = 1
	*B(p.Add(a, v(u(c))+150)) = b(A)
	C = 257
	*H(p.Add(a, v(u(c))+148)) = h(C)
	*I(p.Add(a, v(u(c))+144)) = l3
	*H(p.Add(a, v(u(c))+142)) = h(d)
	*H(p.Add(a, v(u(c))+140)) = h(q)
	*I(p.Add(a, v(u(c))+136)) = d
	*I(p.Add(a, v(u(c))+128)) = t
	e = Fn44045(m, l0, 11002104, l1, l1, l1, l7, l8, l9, l1, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 164, 4))) = l6
	*I(p.Add(a, v(u(e))+160)) = l5
	*I(p.Add(a, v(u(e))+156)) = l4
	*I(p.Add(a, u(e))) = 11001968
	*I(p.Add(a, u(c))) = 11002092
	*I(p.Add(a, v(u(e))+148)) = 11002072
	l = *I(p.Add(a, v(u(l1))+v(k[20])))
	*I(p.Add(a, v(u(e))+152)) = l
	n = 0
	g = *I(p.Add(a, v(u(e))+40))
	if g == n {
		o = n
	} else {
		E = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))))
		o = E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 18
	F = o & base.B2i32(l != 0)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 42, 1))) = b(F)
	return e
}
func Fn44733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, c, r, d, e, s i
	var t, w, x, y j
	_ = n
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 11012560
	f = Fn44736(m, l0+16, l1, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn44732(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	t = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), v(t))
	n = Fn44732(m, l0+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	y = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), v(y))
	return l0
a:
	return 0
b:
	r = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11012844
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11012700
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == 0 {
		goto d
	}
	Fn9016(m, d)
	a = m.M
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = e
	*I(p.Add(a, v(u(l0))+48)) = e
d:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
c:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11013000
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c == 0 {
		goto e
	}
	Fn9058(m, c)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
	*J(p.Add(a, v(u(l0))+68)) = 0
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
}
func Fn44849(m *base.Module, l0 int32) {
	a := m.M
	var o, d, q, r, s, g, t, h, w, x, f, y, k, c, e, z i
	var A i
	var C, D, E, F, l, n j
	_ = r
	o = m.G0
	d = o - 16
	m.G0 = d
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 15041312, 1))))
	if q != 1 {
		l = 0
	} else {
		r = Fn9092(m, 0, d)
		a = m.M
		C = j(*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))))
		D = base.I64_div_u_s(C, j(100))
		E = *J(p.Add(a, u(d)))
		F = base.I64_div_u_s(D+E*10000000, j(10))
		l = F
	}
	m.G0 = d + 16
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
	} else {
		g = 0
		t = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(g), base.Ui32(i(1))))
		if t == g {
		} else {
			for {
				h = Fn9143(m)
				a = m.M
				if h != 0 {
					w = m.G1
					*I(p.Add(a, base.MemoryEA(m, v(u(w+28)), 0, 4))) = h
				} else {
				}
				x = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(12), 1)), 255, base.Ui32(i(0)), base.Ui32(i(1))))
				if x != 0 {
					continue
				}
				break
				break
			}
		}
	}
	f = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = l
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 1))))
	if y == 0 {
		k = *I(p.Add(a, v(u(l0))+4))
		*I(p.Add(a, v(u(l0))+4)) = f
		*I(p.Add(a, u(l0))) = k
		c = k
	} else {
		c = f
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 1))) = b(e)
	*I(p.Add(a, v(u(c))+1088)) = e
	*J(p.Add(a, v(u(c))+1080)) = 0
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, u(c))) = e
	base.MemoryFill(m, c+8, i(0), i(42))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1104, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1112)), 0, 8))) = n
	*I(p.Add(a, v(u(c))+1096)) = 255
	z = *I(p.Add(a, v(u(l0))+8))
	if z != 0 {
	} else {
		A = 0
		base.AtomicStore32_8(m, l0, i(12), A)
	}
	return
}
func Fn44982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var e, g, a, h, l, n, o, q, r, s, c i
	var d, t, f j
	_ = s
	e = 0
	g = m.G0
	a = g - 32
	m.G0 = a
	h = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, e, i(18380632), 4)))))
	if h < 2 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l2
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = l3
	if l3 != 0 {
		f = l3
		goto e
	}
	d = Fn44979(m, l0, l2)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*J(p.Add(b, v(u(a))+8)) = d
	if d == -1 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = a
	Fn44983(m, a+24, l0, a, 9958345, a+20, a+19)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*J(p.Add(b, base.MemoryEA(m, v(u(o)), 16, 8))) = d + 1
	t = *J(p.Add(b, v(u(a))+8))
	f = t
e:
	if f == -1 {
		goto b
	}
	q = Fn44965(m, l0, l1, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = a + 32
	return c
d:
	*J(p.Add(b, base.MemoryEA(m, v(u(l1)), 6552, 8))) = 0
	*I(p.Add(b, v(u(l1))+v(k[21]))) = -2
	s = i(base.AtomicRmwAddU32(U(p.Add(b, base.AtomicEA(m, l0, i(504), 4))), base.Ui32(i(1))))
	c = e
	goto c
b:
	c = 2
	goto c
a:
	return 0
}
func Fn45209(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, l, n, c, o, q, r, s, t, w, e, f, g, h i
	var k, x, y j
	d = m.G0
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = k
	*I(p.Add(a, u(l0))) = 11014720
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = 0
	b = l0 + 4
	l = Fn9646(m, l0+24, 9359917)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn9012(m, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	g = 0
	*I(p.Add(a, u(c))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = c
	if h == g {
		goto c
	}
	Fn9018(m, h, 16)
	a = m.M
c:
	return l0
a:
	w = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = 0
	*I(p.Add(a, u(b))) = f
	if e == f {
		goto d
	}
	Fn9018(m, e, 16)
	a = m.M
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	return 0
b:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < r {
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
}
func Fn45681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, g, q, l, E, F, r, c, d, s, t, G, f, e, w i
	var x, y, J, K, L, N, z, A, C, D, O, P, Q, R, T i
	var V j
	_, _ = O, Q
	n = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
		goto a
	}
	g = 0
b:
	q = o + 860 + g<<3
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if l == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 6, 1))))
	if n != F {
		q = l + 4
		goto c
	}
a:
	return 1
e:
	c = l0 + 28
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(n)
	d = 0
f:
	s = c + d
	if d == 192 {
		goto g
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(t)
	if t != 0 {
		d = d + 1
		goto f
	}
h:
	*H(p.Add(a, v(u(c))+2)) = h(d)
	f = 0
	e = d + 8
i:
	w = c + e
	if f == 192 {
		goto j
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(x)
	y = 1
	if x != 0 {
		f = f + y
		e = e + y
		goto i
	}
k:
	K = e + -5
	*H(p.Add(a, u(c))) = h(K)
	L = i(*H(p.Add(a, v(u(c))+2)))
	N = e - L + -8
	*H(p.Add(a, v(u(c))+4)) = h(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4))) = 3379
	*I(p.Add(a, v(u(l0))+424)) = 513104
	z = 0
	*I(p.Add(a, v(u(l0))+24)) = z
	*I(p.Add(a, v(u(l0))+12)) = 2
	*I(p.Add(a, v(u(l0))+8)) = l2
	A = l0 + 8
	C = *I(p.Add(a, v(u(l0))+4))
	D = C + 776
	if l3 == z {
		goto l
	}
	V = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 1500, 4))))
	O = Fn15017(m, D, A, V)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
n:
	T = *I(p.Add(a, v(u(l0))+24))
	return base.B2i32(T == 0)
d:
	r = g + 1
	if r != 3 {
		g = r
		goto b
	}
	goto e
g:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s+7)), 0, 1))) = b(G)
	goto h
j:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(J)
	goto k
l:
	Q = Fn15008(m, D, A)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto n
	}
m:
	return 0
}
func Fn45791(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, b, e, f, g, h, j, k, q, l, r, n, s, c i
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	e = 17707704
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l0 != 0 {
		goto e
	}
	g = 17708172
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, 0, 17707708, 1))))
	if j != 1 {
		goto b
	}
	if h < 1 {
		goto b
	}
	if f != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 919527
	k = 3031
	Fn52178(m, k, 0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto g
	}
	c = k
a:
	m.G0 = b + 32
	return c
c:
	e = l0 + 14160
	goto d
e:
	g = l0 + 12908
	goto f
b:
	if l0 == 0 {
		c = d
		goto a
	}
	if h < 1 {
		c = d
		goto a
	}
	if base.B2i32(f == 1)&j != 0 {
		c = d
		goto a
	}
	l = l0 + 1516
	r = Fn9471(m, l, 230721)
	a = m.M
	if r != 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	*I(p.Add(a, v(u(b))+16)) = 856562
	n = 3139
	Fn52178(m, n, 0, b+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = n
		goto a
	}
g:
	return 0
}
func Fn45908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, c, r, d, e, s i
	var t, w, x, y j
	_ = n
	b = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = 11020052
	f = Fn45911(m, l0+16, l1, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn44732(m, l0+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	t = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), v(t))
	n = Fn44732(m, l0+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	y = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(0), 8))), v(y))
	return l0
a:
	return 0
b:
	r = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11012844
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11020172
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == 0 {
		goto d
	}
	Fn9016(m, d)
	a = m.M
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = e
	*I(p.Add(a, v(u(l0))+48)) = e
d:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	goto a
c:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11013000
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if c == 0 {
		goto e
	}
	Fn9058(m, c)
	a = m.M
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = 0
	*J(p.Add(a, v(u(l0))+68)) = 0
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto b
}
func Fn45983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, k, c, d, e, l, n, o, q, r, s, t, w, x, y, z i
	var f, A, C, g, D i
	var E j
	_, _ = o, w
	h = 0
	k = m.G0
	c = k - 800
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(h)
	d = 766
	*I(p.Add(a, v(u(c))+24)) = d
	*I(p.Add(a, v(u(c))+20)) = l3
	*I(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+12)) = c + 32
	e = c + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 76, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, l1, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn11009(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(c))+16))
	w = Fn7950(m, l2, r, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	C = i(*B(p.Add(a, v(u(c))+28)))
	if C != 1 {
		goto b
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	D = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, D)
	a = m.M
b:
	m.G0 = c + 800
	return 0
a:
	y = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if z != 1 {
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+24)) = f
	*B(p.Add(a, v(u(c))+28)) = b(f)
	A = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, A)
	a = m.M
c:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	return 0
}
func Fn46344(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, g, a, h, k, l, n, o, q, r, s, t, w, e, x, y i
	var f, z i
	var A j
	_, _, _ = h, l, r
	d = 0
	g = m.G0
	a = g - 64
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(d)
	*I(p.Add(c, v(u(a))+24)) = 21
	*I(p.Add(c, v(u(a))+20)) = 15060140
	*I(p.Add(c, v(u(a))+16)) = d
	*I(p.Add(c, v(u(a))+12)) = a + 32
	h = Fn28764(m, a+12, 836491, 17)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	l = Fn28768(m, a+12, base.I64_extend_i32_u(l1))
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *I(p.Add(c, v(u(a))+12))
	q = *I(p.Add(c, v(u(a))+16))
	r = Fn18321(m, l0, o, q)
	c = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = i(*B(p.Add(c, v(u(a))+28)))
	if y != 1 {
		goto c
	}
	f = 0
	*I(p.Add(c, v(u(a))+24)) = f
	*B(p.Add(c, v(u(a))+28)) = b(f)
	z = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, z)
	c = m.M
c:
	m.G0 = a + 64
	return
a:
	t = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	w = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))))
	if w != 1 {
		goto d
	}
	e = 0
	*I(p.Add(c, v(u(a))+24)) = e
	*B(p.Add(c, v(u(a))+28)) = b(e)
	x = *I(p.Add(c, v(u(a))+12))
	Fn9058(m, x)
	c = m.M
d:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	return
}
func Fn46360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, k, l, n, c, o, d, q, f, r, s, t, w, x i
	var y, z, A, B, C, D, e i
	var E, F j
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	k = Fn46959(m, h, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		e = 1
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+1028))
	c = Fn11138(m, b+20, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn11138(m, b+8, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	f = Fn47099(m, n, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < A {
		goto e
	}
	B = *I(p.Add(a, u(d)))
	Fn9058(m, B)
	a = m.M
e:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < C {
		e = f
		goto b
	}
	D = *I(p.Add(a, u(c)))
	Fn9058(m, D)
	a = m.M
	e = f
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	x = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(c)))
	Fn9058(m, z)
	a = m.M
f:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
d:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(d)))
	Fn9058(m, w)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
	goto c
}
func Fn46403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, g, aI, n, aJ, h, aK, aa, aL, aM, aN, D, E, ab, ac, ad i
	var ae, af, ag, o, aO, ah, d, k, c, e, ai, aj, ak, F, al, am i
	var an, aP, G, q, ao, H, r, K, s, aQ, ap, L, N, t, O, aq i
	var w, aR, ar, as, P, l, f, at, Q, au, R, av, aw, aS, ax, x i
	var y, z, T, aT, V, ay, W, aU, az, X, aV, A, aA, aB, aW, aX i
	var C, aY, aZ, aC, aD, aE, Y, a0, aF, Z i
	var a1, aG j
	_, _ = aJ, a1
	aH = m.G0
	g = aH - 16
	m.G0 = g
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	aJ = base.B2i32(n < 0)
	if n < 0 {
		goto o
	}
	h = l0
p:
	aK = *I(p.Add(a, v(u(l0))+4))
	if n < 0 {
		goto q
	}
	aa = n
r:
	switch aa + -1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	case 4:
		goto u
	}
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = 0
	o = g + 12
	aO = m.G0
	ah = aO - 16
	d = h
v:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if k == 9 {
		goto e
	}
	if k == 32 {
		goto e
	}
	if k == 0 {
		goto w
	}
	c = d + 65535
	e = ah + 12
	if k != 45 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = -1
	ai = d + 1
	if ai == c {
		A = e
		goto c
	}
	F = ai
	al = 8
	am = 368547758
	an = 92233720
y:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	G = aP
	q = F
	ao = al
	H = am
	r = an
z:
	if G&255 != 48 {
		goto A
	}
	K = q
B:
	s = K + 1
	if s != c {
		goto C
	}
	aB = c
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aB
a:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if aW == 0 {
		goto E
	}
	aX = m.G0
	C = aX - 16
	m.G0 = C
	aY = *I(p.Add(a, u(l0)))
	aZ = i(*S(p.Add(a, v(u(l0))+11)))
	if aZ < 0 {
		goto F
	}
	aC = l0
G:
	aG = Fn65659(m, aC, 0, C+12)
	a = m.M
	aD = 1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	if u(aE+-1) < 4294967294 {
		Y = aD
		goto f
	}
	if -1 < aG {
		goto H
	}
	if aE == 0 {
		Y = aD
		goto f
	}
H:
	*J(p.Add(a, u(g))) = aG
	Y = 0
f:
	m.G0 = C + 16
	if Y != 0 {
		Z = 1
		goto g
	}
E:
	a0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(a0)
I:
	Z = 0
g:
	m.G0 = g + 16
	return Z
o:
	h = aI
	goto p
h:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(aF)
	Z = aF
	goto g
u:
	D = h
	E = 383293
	ab = 5
J:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if ac != ad {
		goto K
	}
	ae = 1
	af = ab + -1
	if af != 0 {
		D = D + ae
		E = E + ae
		ab = af
		goto J
	}
	ag = 0
L:
	if ag == 0 {
		goto h
	}
	goto d
s:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aN != 48 {
		goto d
	}
	goto h
t:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if aL != 1702195828 {
		goto d
	}
	aM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(aM)
	goto I
q:
	aa = aK
	goto r
K:
	ag = ac - ad
	goto L
i:
	aB = aA
	goto D
b:
	*I(p.Add(a, u(o))) = 34
	goto a
j:
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 33
	goto j
w:
	A = ah + 12
	goto c
e:
	d = d + 1
	goto v
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 0
	aj = i(*B(p.Add(a, u(d))))
	if aj != 43 {
		G = aj
		q = d
		ao = 15
		H = 737095516
		r = 184467440
		goto z
	}
	ak = d + 1
	if ak == c {
		A = e
		goto c
	}
	F = ak
	al = 15
	am = 737095516
	an = 184467440
	goto y
k:
	if u(c) < u(N) {
		goto M
	}
	O = N
N:
	if t == O {
		l = L
		f = t
		goto O
	}
	aq = L
	w = t
P:
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	ar = (aR + -48) & 255
	if 9 < u(ar) {
		aA = w
		goto i
	}
	as = aq*10 + ar
	P = w + 1
	if P != O {
		aq = as
		w = P
		goto P
	}
	l = as
	f = P
O:
	if f == c {
		aA = f
		goto i
	}
	at = f + 9
	if u(c) < u(at) {
		goto Q
	}
	Q = at
R:
	au = 0
	R = au
	av = au
S:
	aw = f + R
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	ax = (aS + -48) & 255
	if 9 < u(ax) {
		T = aw
		goto T
	}
	x = av*10 + ax
	y = R + 1
	z = f + y
	if z != Q {
		R = y
		av = x
		goto S
	}
	if Q != c {
		goto U
	}
	if y == 9 {
		goto l
	}
	T = z
T:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = T
	a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u((T-f)<<2)), 14720672, 4))))
	goto a
A:
	ap = G + -48
	if 9 < u(ap&255) {
		A = e
		goto c
	}
	L = ap & 255
	N = q + 9
	t = q + 1
	goto k
V:
	L = 0
	N = K + 10
	t = s
	goto k
C:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if aQ == 48 {
		K = s
		goto B
	}
	goto V
M:
	O = c
	goto N
Q:
	Q = c
	goto R
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = W
	if k != 45 {
		goto j
	}
	if 9223372036854775808 < v(base.I64_extend_i32_u(x)*10+base.I64_extend_i32_u(l)*10000000000+base.I64_extend_i32_u(V)&255) {
		goto b
	}
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = z
	goto a
U:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	V = aT + -48
	if 9 < u(V&255) {
		goto l
	}
	ay = f + y
	W = ay + 1
	if W == c {
		goto m
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	az = aU + -48
	if 9 < u(az&255) {
		goto m
	}
	X = ay + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = X
	if X == c {
		goto W
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if u((aV+-48)&255) < 10 {
		goto b
	}
	if !(u(l) <= u(r)) {
		goto b
	}
X:
	if l != r {
		goto n
	}
	if u(H) < u(x) {
		goto b
	}
	if x != H {
		goto n
	}
	if u(ao) < u((az+V*10)&255) {
		goto b
	}
n:
	goto a
W:
	if u(r) < u(l) {
		goto b
	}
	goto X
F:
	aC = aY
	goto G
}
func Fn46554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, h, t, w, x, k, y, c, l, z, A, B, C i
	var D, E, n, d, o, e, f, F, g i
	var G j
	_ = D
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = m.T0[s].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	k = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	G = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = G<<32 | base.I64_extend_i32_u(l0+4)
	if h == k {
		goto b
	}
	c = h
c:
	l = c + 16
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, l0, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	D = Fn46555(m, b+8, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if n == 0 {
		goto e
	}
	d = n
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		d = o
		goto f
	}
	g = d
g:
	if g != k {
		c = g
		goto c
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
e:
	e = c
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != F {
		e = f
		goto h
	}
	g = f
	goto g
}
func Fn47548(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, al, am, r, aT, c, an, ao, ap, aq, P, Q, aU, R, ar, as i
	var aV, aW, at, au, S, av, y, aw, aX, T, U, ax, f, z, A, ay i
	var az, aY, C, V, aZ, E, a0, aA, W, a1, aB, X, o, h, aC, d i
	var q, a2, aD, s, Y, F, a3, aE, aF, a4, Z, e, j, a5, aa, a6 i
	var a7, G, a8, a9, ab, ba, aG, bb, aH, ac, H, bc, aI, ad, l, bd i
	var aJ, t, ae, J, be, bf, aK, af, K, bg, aL, aM, bh, ag, g, D i
	var bi, k, bj, bk, L, bl, bm, bn, bo, aN, ah, N, bp, aO, ai, aP i
	var bq, aQ, br, bs, aR, aj, n, bt, aS, w, ak, O, bu, bv, bw, bx i
	var by i
	_, _ = aT, bx
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if x == 0 {
		goto b
	}
	al = l0 + 4
	am = al
	r = x
l:
	aT = base.B2i32(u(r+16) < u(l1))
	if u(r+16) < u(l1) {
		goto m
	}
	c = r
n:
	if u(r+16) < u(l1) {
		goto o
	}
	an = 0
p:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(r+an)), 0, 4)))
	if ao != 0 {
		am = c
		r = ao
		goto l
	}
	if c == al {
		goto b
	}
	ap = c + 16
	if u(l1) < u(ap) {
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if aq != 0 {
		goto q
	}
	P = c
r:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != aU {
		P = Q
		goto r
	}
	as = Q
s:
	aV = *I(p.Add(a, u(l0)))
	if aV != c {
		goto t
	}
	*I(p.Add(a, u(l0))) = as
t:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = aW + -1
	at = *I(p.Add(a, u(c)))
	if at == 0 {
		y = c
		goto u
	}
	au = *I(p.Add(a, v(u(c))+4))
	if au == 0 {
		T = c
		U = at
		goto d
	}
	S = au
v:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if av != 0 {
		S = av
		goto v
	}
	y = S
u:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if aw != 0 {
		T = y
		U = aw
		goto d
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	f = y
	z = 0
	A = aX
	ay = 1
w:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f != az {
		goto x
	}
	*I(p.Add(a, u(A))) = z
	if f != x {
		goto y
	}
	C = z
	V = 0
e:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		X = C
		goto z
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(f))+8)) = E
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if c != a0 {
		goto A
	}
	*I(p.Add(a, u(E))) = f
B:
	aA = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aA
	W = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = W
	if W == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4))) = f
C:
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(f))+12)) = b(a1)
	if C == c {
		goto D
	}
	aB = C
E:
	X = aB
z:
	if X == 0 {
		goto c
	}
	if aZ&1 == 0 {
		goto c
	}
	if ay == 0 {
		goto F
	}
	o = X
	h = V
G:
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == q {
		goto H
	}
	if aC&1 != 0 {
		Z = o
		e = h
		goto I
	}
	a2 = 1
	*B(p.Add(a, v(u(h))+12)) = b(a2)
	aD = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aD)
	s = *I(p.Add(a, v(u(d))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = Y
	if Y == aD {
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4))) = d
J:
	F = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = F
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if d != a3 {
		goto K
	}
	*I(p.Add(a, u(F))) = s
L:
	*I(p.Add(a, u(s))) = d
	*I(p.Add(a, v(u(d))+8)) = s
	aE = *I(p.Add(a, u(h)))
	if o == aE {
		goto M
	}
	aF = o
N:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	Z = aF
	e = a4
I:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto O
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if a5 != 1 {
		goto P
	}
O:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if aa == 0 {
		goto Q
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 12, 1))))
	if a6 != 1 {
		aG = aa
		goto f
	}
Q:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(a7)
	G = *I(p.Add(a, v(u(e))+8))
	if G == Z {
		goto R
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 1))))
	if a8 != 0 {
		aO = Z
		ai = G
		goto g
	}
R:
	a9 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 1))) = b(a9)
a:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 8, 4)))
	bx = m.T0[bw].(func(*base.Module, i) i)(m, ap)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto S
	}
	Fn9058(m, c)
	a = m.M
b:
	return
m:
	c = am
	goto n
o:
	an = 4
	goto p
q:
	R = aq
T:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ar != 0 {
		R = ar
		goto T
	}
	as = R
	goto s
d:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4))) = ax
	f = T
	z = U
	A = ax
	ay = 0
	goto w
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = z
	C = x
	V = az
	goto e
y:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = x
	V = aY
	goto e
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = f
	goto B
D:
	aB = f
	goto E
h:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 1))) = b(bt)
	aS = 1
	*B(p.Add(a, v(u(n))+12)) = b(aS)
	w = *I(p.Add(a, u(n)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, u(n))) = ak
	*B(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 1))) = b(aS)
	if ak == 0 {
		goto U
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = n
U:
	O = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = O
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if n != bu {
		goto V
	}
	*I(p.Add(a, u(O))) = w
W:
	*I(p.Add(a, v(u(n))+8)) = w
	*I(p.Add(a, v(u(w))+4)) = n
	goto a
i:
	aR = D
	aj = g
	goto h
c:
	goto a
F:
	bs = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))) = b(bs)
	goto c
g:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	if ai == bq {
		goto X
	}
	aQ = 0
Y:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 4)))
	o = aO
	h = br
	goto G
H:
	if aC&1 != 0 {
		ag = o
		g = h
		goto Z
	}
	bf = 1
	*B(p.Add(a, v(u(h))+12)) = b(bf)
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aK)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(d))) = af
	if af == aK {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4))) = d
aa:
	K = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = K
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if d != bg {
		goto ab
	}
	*I(p.Add(a, u(K))) = q
ac:
	*I(p.Add(a, v(u(q))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = q
	aL = *I(p.Add(a, v(u(h))+4))
	if o == aL {
		goto ad
	}
	aM = o
ae:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	ag = aM
	g = bh
Z:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D == 0 {
		goto af
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bi != 1 {
		goto i
	}
af:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto ag
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bj != 1 {
		goto ah
	}
ag:
	bk = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bk)
	L = *I(p.Add(a, v(u(g))+8))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 1))))
	if bl != 1 {
		goto ai
	}
	if L != ag {
		aO = ag
		ai = L
		goto g
	}
ai:
	bm = 1
	*B(p.Add(a, v(u(L))+12)) = b(bm)
	goto a
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = s
	goto L
M:
	aF = h
	goto N
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 1))) = b(bd)
	aJ = 1
	*B(p.Add(a, v(u(l))+12)) = b(aJ)
	t = *I(p.Add(a, v(u(l))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = ae
	*B(p.Add(a, base.MemoryEA(m, v(u(aI)), 12, 1))) = b(aJ)
	if ae == 0 {
		goto aj
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = l
aj:
	J = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = J
	be = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if l != be {
		goto ak
	}
	*I(p.Add(a, u(J))) = t
al:
	*I(p.Add(a, v(u(l))+8)) = t
	*I(p.Add(a, u(t))) = l
	goto a
k:
	bb = 1
	*B(p.Add(a, v(u(j))+12)) = b(bb)
	aH = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aH)
	ac = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ac
	if ac == aH {
		goto am
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = e
am:
	H = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = H
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if e != bc {
		goto an
	}
	*I(p.Add(a, u(H))) = j
ao:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aI = e
	ad = j
	goto j
f:
	aI = aG
	ad = e
	goto j
P:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ab == 0 {
		goto k
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 1))))
	if ba == 1 {
		goto k
	}
	aG = ab
	goto f
an:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = j
	goto ao
ak:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = t
	goto al
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = q
	goto ac
ad:
	aM = h
	goto ae
ah:
	if D == 0 {
		goto ap
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bn != 1 {
		goto i
	}
ap:
	bo = 1
	*B(p.Add(a, v(u(k))+12)) = b(bo)
	aN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(aN)
	ah = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = ah
	if ah == aN {
		goto aq
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = g
aq:
	N = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = N
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if g != bp {
		goto ar
	}
	*I(p.Add(a, u(N))) = k
as:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	aR = g
	aj = k
	goto h
ar:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = k
	goto as
X:
	aQ = 4
	goto Y
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = w
	goto W
S:
	return
}
func Fn50124(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, q, e, f, r, g, s, c, h, t, w, x, d, y i
	var z, A, k, B, l i
	var C j
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if o != 0 {
		goto c
	}
	c = 1206211
a:
	h = Fn48523(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	d = m.T0[x].(func(*base.Module, i) i)(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	if A < 0 {
		goto d
	}
	k = d
e:
	*I(p.Add(a, u(b))) = k
	Fn52178(m, 3506, 0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	l = 1
f:
	m.G0 = b + 16
	return l
c:
	q = *I(p.Add(a, v(u(l0))+80))
	e = i(*S(p.Add(a, v(u(l0))+87)))
	if e < 0 {
		goto g
	}
	f = e
h:
	if f == 0 {
		c = 1133558
		goto a
	}
	C = *J(p.Add(a, v(u(l0))+40))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	g = 0
	if base.B2i32(C == -1)^base.B2i32(r == g) == g {
		goto i
	}
	c = 1133727
	goto a
g:
	f = q
	goto h
i:
	s = *I(p.Add(a, v(u(l0))+48))
	if s != -1 {
		l = 0
		goto f
	}
	c = 1133701
	goto a
b:
	return 0
d:
	k = z
	goto e
}
func Fn50638(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, c, d, h, j, k, l, n, o, q, r, s, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11083824
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11083540
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if e != 1 {
		goto a
	}
	f = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+64))
	Fn9058(m, g)
	a = m.M
a:
	c = *I(p.Add(a, v(u(l0))+60))
	d = 0
	*I(p.Add(a, v(u(l0))+60)) = d
	if c == d {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	l = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+48))
	Fn9058(m, n)
	a = m.M
e:
	o = i(*B(p.Add(a, v(u(l0))+36)))
	if o != 1 {
		goto b
	}
	q = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, r)
	a = m.M
b:
	*I(p.Add(a, u(l0))) = 11082972
	*I(p.Add(a, u(b))) = 11082844
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	Fn9058(m, t)
	a = m.M
f:
	return b
d:
	return 0
}
func Fn51163(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, e, f, j, c, k, n, l, o, g, q, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == b {
		goto c
	}
	e = 0
e:
	f = h + e
	if f == b {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if j != 48 {
		goto f
	}
	e = e + 1
	goto e
c:
	return 0
a:
	*I(p.Add(a, u(l0))) = d
	return 1
b:
	d = b
	goto a
f:
	if 9 < u((j+-48)&255) {
		goto g
	}
	c = f
h:
	k = c + 1
	if k == b {
		goto b
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if 9 < u((n+-48)&255) {
		goto d
	}
	l = c + 2
	if l == b {
		goto b
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if 9 < u((o+-48)&255) {
		goto i
	}
	g = c + 3
	if g == b {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u((q+-48)&255) < 10 {
		c = g
		goto h
	}
	d = g
	goto a
g:
	if e == 0 {
		goto c
	}
	d = f
	goto a
i:
	d = c + 2
	goto a
d:
	d = c + 1
	goto a
	goto d
}
func Fn51535(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, k, l, n, o, q, r, d, s, t, w, x, y, z i
	var A i
	var e, C, f j
	_, _ = k, r
	c = 0
	g = m.G0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = -1
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = e
	*I(p.Add(a, v(u(l0))+32)) = 11105812
	*I(p.Add(a, u(l0))) = 11105600
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = c
	k = Fn49979(m, l0+48, 18389880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		n = i(m.ExcTag)
		C = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = g
		o = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if -1 < o {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4)))
			Fn9058(m, q)
			a = m.M
		}
		r = 11105944
		d = *I(p.Add(a, base.MemoryEA(m, 11105944, 0, 4)))
		*I(p.Add(a, u(l0))) = d
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 4)))
		t = *I(p.Add(a, base.MemoryEA(m, 11105944, 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+s)), 0, 4))) = t
		w = *I(p.Add(a, u(l0)))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(w+-20)), 0, 4)))
		y = *I(p.Add(a, base.MemoryEA(m, 11105944, 16, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4))) = y
		z = i(*S(p.Add(a, v(u(l0))+27)))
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
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = f
	*I(p.Add(a, v(u(l0))+80)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8))) = f
	*I(p.Add(a, v(u(l0))+84)) = l0 + 88
	*I(p.Add(a, v(u(l0))+96)) = l0 + 100
	base.MemoryFill(m, l0+108, i(0), i(52))
	return l0
}
func Fn52017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, d, j, l, n, D, f, o, g, q, r, e, s, t, w i
	var x, h, y, z, A, E i
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))) = b(C)
	c = l0 - l1
	*I(p.Add(a, u(l2))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if l0 == l1 {
		e = d
	} else {
		j = 9
		l = base.I32_div_s(c, j)
		n = c - l*j
		if n == 0 {
			f = d
		} else {
			D = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2+i(k[23]))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = D + -1
			f = d + 4
		}
		if u(c+8) < 17 {
			e = f
		} else {
			o = l
			g = f
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 999999999
				q = g + 4
				r = o + -1
				if r != 0 {
					o = r
					g = q
					continue
				}
				break
				break
			}
			e = q
		}
	}
	*I(p.Add(a, v(u(l2))+4)) = l1
	if l1 == 0 {
	} else {
		s = 9
		t = base.I32_div_s(l1, s)
		w = l1 - t*s
		if u(l1+8) < 17 {
			A = e
		} else {
			x = t
			h = e
			for {
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 999999999
				y = h + 4
				z = x + -1
				if z != 0 {
					x = z
					h = y
					continue
				}
				break
				break
			}
			A = y
		}
		if w == 0 {
		} else {
			E = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2+i(k[24]))), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = E
		}
	}
	return
}
func Fn52030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, k, l, e, n, o, q i
	var f, r, s, t, c, w, d, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = base.I32_div_s(b+8, i(9))
	if b < 19 {
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if 8 < u(b+-10) {
			if 8 < u(b+-1) {
				c = 0
			} else {
				n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
				t = j(*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
				c = t
			}
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			r = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
			s = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))))
			c = r*1000000000 + s
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = c
		if u(l+16) < 17 {
			d = 0
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
			w = j(*I(p.Add(a, base.MemoryEA(m, v(u(o+h<<2)), 0, 4))))
			d = w
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = d
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
		if q != 1 {
		} else {
			g = 0
			*J(p.Add(a, v(u(l1))+8)) = g - d
			*J(p.Add(a, u(l1))) = g - c
		}
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 0
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if k != 0 {
		f = -1000000000000000000
	} else {
		f = 1000000000000000000
	}
	*J(p.Add(a, u(l1))) = f
	return 2
}
func Fn52176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, j, w, d, e, f, l, n, x, g, o, h, y, q, z, A i
	var c, r, C, s, D i
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(t)
	j = l2 + -120
	if 89 < u(j) {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 11141184, 4)))
	d = l0
	e = w
	f = l1 + -1
e:
	if f == 0 {
		goto f
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(l)
	n = 1
	if l != 0 {
		d = d + n
		e = e + n
		f = f + -1
		goto e
	}
a:
	z = i(*B(p.Add(a, u(l0))))
	if z == 0 {
		goto g
	}
	A = Fn9471(m, l0, 276951)
	a = m.M
	if A != 0 {
		goto b
	}
g:
	c = 0
h:
	r = l0 + c
	if l1+-1 == c {
		goto i
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[25]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(C)
	s = c + 1
	if s != 14 {
		c = s
		goto h
	}
b:
	return l0
d:
	g = Fn9253(m, l2)
	a = m.M
	o = Fn9478(m, g)
	a = m.M
	if u(o) < u(l1) {
		goto j
	}
	if l1 == 0 {
		goto c
	}
	h = l1 + -1
	if h == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, g, h)
k:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 1))) = b(y)
l:
	goto a
f:
	x = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(x)
	goto a
c:
	goto l
j:
	q = o + 1
	if q == 0 {
		goto m
	}
	base.MemoryCopy(m, l0, g, q)
m:
	goto c
i:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(D)
	goto b
}
func Fn52234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, y, z, f, d, A, l, C, g, h, j, n, o i
	var D, E, F, G, e, q, H, r, J, K, s i
	_ = E
	t = m.G0
	c = t - 144
	m.G0 = c
	w = Fn9224(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto d
	}
	s = 0
e:
	m.G0 = c + 144
	return s
d:
	y = m.G1
	z = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+496)), 0, 4))) = f
	if l2&16 != 0 {
		goto f
	}
g:
	s = -1
	goto e
a:
	return 0
f:
	d = c + 16
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(A)
	l = f + -120
	if 89 < u(l) {
		goto h
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 11141184, 4)))
	g = d
	h = C
	j = 127
i:
	if j == 0 {
		goto j
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(n)
	o = 1
	if n != 0 {
		g = g + o
		h = h + o
		j = j + -1
		goto i
	}
b:
	F = i(*B(p.Add(a, u(d))))
	if F == 0 {
		goto k
	}
	G = Fn9471(m, d, 276951)
	a = m.M
	if G != 0 {
		goto c
	}
k:
	e = 0
l:
	q = d + e
	if 127 == e {
		goto m
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[25]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(H)
	r = e + 1
	if r != 14 {
		e = r
		goto l
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*I(p.Add(a, v(u(c))+8)) = f
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, u(c))) = l1
	Fn52178(m, 25, 0, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	E = Fn9475(m, f, d, 128)
	a = m.M
	goto b
j:
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(D)
	goto b
m:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(J)
	goto c
}
func Fn52372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, X, Y, Z, aa, ab, ac, ad, ae, x, af, ag, ah, ai, aj, ak i
	var al, am, an, e, ao, y, z, ap, f, j, aq, A, C, D, l, E i
	var n, o, q, g, F, ar, G, H, as, c, r, h, J, K, at, L i
	var N, O, P, s, Q, R, T, U, au, V, t, W, d i
	w = 1
	X = *I(p.Add(a, base.MemoryEA(m, 112, 15078284, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 369366)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == 0 {
		d = w
		goto a
	}
	ab = *I(p.Add(a, k[26]))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 286652)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		d = w
		goto a
	}
	x = 0
	af = *I(p.Add(a, k[26]))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 383293)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		d = x
		goto a
	}
	aj = *I(p.Add(a, k[26]))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, i, i) i)(m, 15078284, l0, 358247)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		d = x
		goto a
	}
	an = 1409379
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, 1409379, 0, 1))))
	if ao != e&255 {
		goto g
	}
	o = an
	q = 13
c:
	g = o
	F = q
h:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if ar != e&255 {
		goto i
	}
	H = g
j:
	if H != 0 {
		goto k
	}
	as = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(as)
	return 0
a:
	return d
b:
	return 0
k:
	c = l0
d:
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = c + 1
	J = r & 255
	if J == 32 {
		c = h
		goto d
	}
	if 4294967290 < u(r+-14) {
		c = h
		goto d
	}
	switch J + -43 {
	case 0:
		K = 1
		goto e
	default:
	case 2:
		goto l
	}
	L = r
	N = c + 0
	O = 1
m:
	P = L + -48
	if 9 < u(P) {
		t = 0
		goto n
	}
	s = N + 1
	Q = P
	R = 0
o:
	T = 10
	U = R*T - Q
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	V = au + -48
	if u(V) < u(T) {
		s = s + 1
		Q = V
		R = U
		goto o
	}
	t = U
n:
	if O != 0 {
		goto p
	}
	W = t
q:
	d = base.B2i32(W != 0)
	goto a
f:
	H = 0
	goto j
r:
	ap = i(*B(p.Add(a, base.MemoryEA(m, 1409380, 0, 1))))
	if ap == e&255 {
		E = z
		n = y
		goto s
	}
	f = z
	j = y
t:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = aq ^ e&255*16843009
	C = -2139062144
	if (16843008-A|A)&C != C {
		o = f
		q = j
		goto c
	}
	D = f + 4
	l = j + -4
	if 3 < u(l) {
		f = D
		j = l
		goto t
	}
	E = D
	n = l
s:
	if n == 0 {
		goto f
	}
	o = E
	q = n
	goto c
g:
	y = 12
	z = 1409380
	goto r
i:
	G = F + -1
	if G != 0 {
		g = g + 1
		F = G
		goto h
	}
	goto f
e:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	L = at
	N = h
	O = K
	goto m
l:
	K = 0
	goto e
p:
	W = 0 - t
	goto q
}
func Fn52390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, c, d, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var B, C, D, E, F, G, g, b, f, H, J, K, h, L, N, O i
	var P, Q, R, S, T, U, V, W, X, Y, Z, e i
	j = m.G0
	c = j - 48
	m.G0 = c
	d = Fn2713(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	switch l5 {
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
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12:
		goto q
	case 13:
		goto r
	case 14:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	case 17:
		goto v
	default:
		g = 0
	}
w:
	b = g
a:
	f = -1
	H = Fn52389(m, c, l3, l4, l5, l8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if H != 0 {
		e = f
		goto c
	}
	if d == 0 {
		e = f
		goto c
	}
	if b == 0 {
		e = f
		goto c
	}
	if b != 0 {
		goto x
	}
	h = 0
y:
	if l6 != 0 {
		goto z
	}
	if 0 < h {
		e = f
		goto c
	}
z:
	L = Fn2734(m, d, b, c, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto d
	}
	O = Fn2715(m, d, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		goto d
	}
	Q = Fn2725(m, d, l2, c+44, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	T = Fn2732(m, d, l2+S, c+40)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		goto d
	}
	Fn2714(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *I(p.Add(a, v(u(c))+40))
	X = *I(p.Add(a, v(u(c))+44))
	e = W + X
c:
	m.G0 = c + 48
	return e
b:
	return 0
v:
	G = Fn2658(m)
	a = m.M
	g = G
	goto w
s:
	F = Fn2659(m)
	a = m.M
	b = F
	goto a
p:
	E = Fn2661(m)
	a = m.M
	b = E
	goto a
m:
	D = Fn2660(m)
	a = m.M
	b = D
	goto a
j:
	C = Fn2656(m)
	a = m.M
	b = C
	goto a
g:
	B = Fn2657(m)
	a = m.M
	b = B
	goto a
u:
	A = Fn2651(m)
	a = m.M
	b = A
	goto a
r:
	z = Fn2652(m)
	a = m.M
	b = z
	goto a
o:
	y = Fn2654(m)
	a = m.M
	b = y
	goto a
l:
	x = Fn2653(m)
	a = m.M
	b = x
	goto a
i:
	w = Fn2649(m)
	a = m.M
	b = w
	goto a
f:
	t = Fn2650(m)
	a = m.M
	b = t
	goto a
t:
	s = Fn2644(m)
	a = m.M
	b = s
	goto a
q:
	r = Fn2645(m)
	a = m.M
	b = r
	goto a
n:
	q = Fn2647(m)
	a = m.M
	b = q
	goto a
k:
	o = Fn2646(m)
	a = m.M
	b = o
	goto a
h:
	n = Fn2642(m)
	a = m.M
	b = n
	goto a
e:
	l = Fn2643(m)
	a = m.M
	b = l
	goto a
x:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = K
	goto y
d:
	Fn2549(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Fn2714(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = f
	goto c
}
func Fn52524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, b, h, f, k, l, n, o, q, r, s, t, w, x, y i
	var g, d i
	var z, A j
	_ = t
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == 18402920 {
		d = 1
		goto b
	}
	b = Fn9012(m, 12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = f + 16
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	*I(p.Add(a, u(b))) = k
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18402744, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	o = m.T0[n].(func(*base.Module, i, i, i) i)(m, 18402880, 499292, 56)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	*I(p.Add(a, u(l1))) = b
	if o != 0 {
		goto e
	}
	g = 18402880
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	d = 0
b:
	return d
a:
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
c:
	s = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	if s == 0 {
		goto h
	}
	m.ExcPending = 1
	goto a
d:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, b, 12)
	a = m.M
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto c
h:
	m.G0 = c
	t = Fn9042(m, i(A))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 1
	goto b
g:
	return 0
e:
	g = 0
	goto f
}
func Fn53221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, d, h, e, j, l, n, f, o, g, q, r i
	k = m.G0
	b = k - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = 512
c:
	if u(d) < u(c) {
		d = d << 1
		goto c
	}
	h = 16384
	if u(d) < u(h) {
		goto d
	}
	e = h
e:
	j = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(e) <= u(j) {
		goto f
	}
	Fn25222(m, l0, 1, 1210, 1258043, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = j
g:
	if f == c {
		g = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	Fn25222(m, l0, 1, 1210, 48872, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = f
b:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57337(m, q, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 32
	return
f:
	if e == c {
		g = c
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = 70368744178176
	Fn25222(m, l0, 1, 1210, 549799, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = e
	goto g
d:
	e = d
	goto e
a:
	return
}
func Fn53490(m *base.Module, l0 int32) {
	a := m.M
	var d, r, c, s, e, f, h, j, t, l, n, o, q, g, b, w i
	var x, y, z, A, B, C, D, E i
	_ = D
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = r + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 8164)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn53465(m, b, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(y))
	z = base.AtomicLoad32_8u(m, b, i(116))
	if z != 1 {
		goto d
	}
	A = 0
	base.AtomicStore32_8(m, b, i(116), A)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = E + 1
d:
	return
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = s + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto e
	}
	l = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 2
	if l != 0 {
		goto g
	}
	q = n + l0&63<<(uint(o)%32)
h:
	g = q
	goto b
e:
	h = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if h != 0 {
		goto i
	}
	j = e
j:
	t = *I(p.Add(a, v(u(c))+4))
	l = base.B2i32(j != t)
	goto f
i:
	j = h
	goto j
g:
	q = n + l0&3<<(uint(o)%32) + 256
	goto h
a:
	return
}
func Fn53539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, b, o, f, g, d, h, q, r, k, s, t, w, x, y i
	var z, A, B, C, l, e, D, E, F, G, H, J i
	var K j
	n = m.G0
	c = n - 32
	m.G0 = c
	b = Fn53516(m, c+8, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto d
	}
	d = f
e:
	h = d + 60
	q = Fn53519(m, h, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	k = 1
	if q != 0 {
		e = k
		goto c
	}
	s = Fn53523(m, h, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		e = k
		goto c
	}
	l = d + 84
	if l != g {
		d = l
		goto e
	}
d:
	e = 0
c:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < D {
		goto f
	}
	E = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, E, F&2147483647)
	a = m.M
f:
	G = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < G {
		goto g
	}
	H = *I(p.Add(a, u(b)))
	J = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, H, J&2147483647)
	a = m.M
g:
	m.G0 = c + 32
	return e
a:
	return 0
b:
	w = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < x {
		goto h
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, y, z&2147483647)
	a = m.M
h:
	A = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < A {
		goto i
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
i:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto a
}
func Fn53669(m *base.Module) {
	a := m.M
	var l, n, d, o, e, c, q, f, r, g, s, b, t, h, w, j i
	var x, y, z i
	_, _, _ = n, r, z
	l = 0
	n = base.AtomicFence(m)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if d == l {
		goto a
	}
	o = *I(p.Add(a, k[28]))
	e = d
	c = o + 8916
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if q != 0 {
		goto c
	}
	f = e + -1
	if f != 0 {
		e = f
		c = c + 9120
		goto b
	}
a:
	*J(p.Add(a, k[29])) = 0
	z = base.AtomicFence(m)
	return
c:
	r = 0
	g = *I(p.Add(a, k[30]))
	s = base.I32_rem_u_s(g+1, i(50))
	*I(p.Add(a, k[30])) = s
	b = g << 3
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 18406032, 4)))
	h = *I(p.Add(a, k[29]))
	*I(p.Add(a, v(u(b))+v(k[31]))) = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 18406036, 4)))
	j = *I(p.Add(a, k[32]))
	*I(p.Add(a, v(u(b))+v(k[33]))) = j
	x = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = h - t + x
	y = *I(p.Add(a, k[35]))
	*I(p.Add(a, k[35])) = j - w + y
	goto a
}
func Fn53947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, j, k, e, f, g, y, z, l, c, n, o, q, d, A, C i
	var h, r, D, s, E, F, t, G, w i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	j = i(u(x)>>20) & 1023
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	if u(j) < u(k) {
		e = j
	} else {
		e = k
	}
	if e == 0 {
	} else {
		f = 4
		g = 0
		for {
			y = *I(p.Add(a, v(u(l0))+8))
			z = i(*H(p.Add(a, v(u(l0))+2)))
			l = 20
			c = y + z*l + g
			n = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = n
			o = 8
			*I(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 4))) = -1
			q = 4
			*B(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 1))) = b(n)
			d = c + 16
			A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
			h = C + f
			r = h + q
			D = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
			s = A&-256 | D
			*I(p.Add(a, u(d))) = s
			E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = E
			F = i(*H(p.Add(a, base.MemoryEA(m, v(u(h+5)), 0, 2))))
			t = F<<(uint(o)%32) | s&-16776961
			*I(p.Add(a, u(d))) = t
			G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
			*I(p.Add(a, u(d))) = t&-520093697 | G&520093696
			w = g + l
			if e*20 != w {
				f = f + 40
				g = w
				continue
			}
			break
			break
		}
	}
	return
}
func Fn54385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, w, x, f, g, c, y, h, j, k, l, n, z, A, o i
	var q, r, s, C, t, D i
	d = l0 + 3
	if u(l1) < u(d) {
		t = 0
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 1))))
	f = w<<8 | x
	if u(e) < u(f) {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	g = i(*B(p.Add(a, u(l0))))
	c = l2 + f
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c&(0-e))), 42, 1))))
	if -1 < y {
		goto e
	}
	h = c + -5
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	k = j & 208
	l = g & 255
	if l != 0 {
		goto f
	}
	n = k
g:
	z = n | j&15
	*B(p.Add(a, u(h))) = b(z)
	if l3 == 0 {
		goto a
	}
	Fn57768(m, l3, c, base.B2i32(l != 0))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
a:
	t = d
c:
	return t
d:
	Fn58989(m, 909632, 507200, 4415)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = c + -6
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	r = q & 208
	if g&255 != 0 {
		goto h
	}
	s = r
i:
	C = s | q&15
	*B(p.Add(a, u(o))) = b(C)
	goto a
f:
	n = k | 32
	goto g
b:
	return 0
h:
	s = r | 32
	goto i
}
func Fn54494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, d, h, k, l, n, o, q, r, e, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J i
	var K j
	_, _, _, _, _, _, _, _, _ = h, n, q, t, y, A, C, F, H
	f = m.G0
	b = f - 160
	m.G0 = b
	c = Fn52838(m, b+8, 1, 13050)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150416
	d = c + 4
	h = Fn9639(m, d, 1525626, 8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = Fn8119(m, d, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn9639(m, d, 1510787, 10)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn54261(m, d, l0+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn9639(m, e, 1524434, 10)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	y = Fn54262(m, e, x+20)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	A = Fn9639(m, e, 1518777, 19)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn8123(m, e, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	H = Fn59015(m, c)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		m.G0 = b + 160
		return
	}
b:
	return
a:
	E = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = Fn59015(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	goto b
}
func Fn54535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, h, l, n, c, o, f, q, r, s, t, w, x i
	var y, z, A, B, C, D, E i
	var F j
	_, _, _, _, _ = q, w, z, B, D
	d = 0
	g = m.G0
	b = g - 160
	m.G0 = b
	e = Fn54531(m, b+156, 1, d, 132, l0, l1, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA32(m, 0, 18471944, 18471948)))
	*I(p.Add(a, k[36])) = e + l
	n = *I(p.Add(a, base.MemoryEA32(m, u(b), 156, 160)))
	if n != 43 {
		goto c
	}
	c = Fn52838(m, b+4, 1, 11966)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA32(m, u(c), 0, 4))) = 11150416
	f = c + 4
	q = Fn9639(m, f, 1525929, 20)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = Fn59032(m, f, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9639(m, s, 439665, 43)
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
c:
	D = 0
	E = *I(p.Add(a, k[29]))
	*I(p.Add(a, k[29])) = E + 1
	m.G0 = b + 160
	return e
a:
	return 0
b:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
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
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn54725(m *base.Module, l0 int32) {
	a := m.M
	var h, x, j, y, c, d, z, A, b, e, k, B, l, C, n, o i
	var D, q, E, F, f, r, s, G, g, t, w, H i
	h = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = h
	j = *I(p.Add(a, v(u(l0))+244))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if y == h {
		goto a
	}
	c = j
	d = 0
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	b = *I(p.Add(a, v(u(l0))+248))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(k) <= u(e) {
		goto c
	}
	B = *I(p.Add(a, v(u(b))+4))
	f = e
	r = B
d:
	s = 1
	*I(p.Add(a, v(u(b))+8)) = f + s
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = r + G*f
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = l0
	*I(p.Add(a, u(g))) = z + A*d
	t = d + s
	w = *I(p.Add(a, v(u(l0))+244))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if u(t) < u(H) {
		c = w
		d = t
		goto b
	}
a:
	return
c:
	l = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	o = k << 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	q = m.T0[D].(func(*base.Module, i, i, i, i) i)(m, l, C, n*e, n*o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*I(p.Add(a, v(u(b))+12)) = o
		*I(p.Add(a, v(u(b))+4)) = q
		F = *I(p.Add(a, v(u(b))+8))
		f = F
		r = q
		goto d
	}
	return
}
func Fn54820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, k, l, n, o, q, r, s, t, w, e i
	var x, y, z, A i
	f = m.G0
	c = f - 656
	m.G0 = c
	g = Fn9478(m, l2)
	a = m.M
	d = Fn57816(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if l != 0 {
		goto b
	}
	Fn58989(m, 1083487, 513599, 88)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	Fn57828(m, d, 498966, 23271, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn57823(m, d, 406314, l2, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4))) = s
	Fn54699(m, l1, c, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn57829(m, d, 1, 404565, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = Fn54700(m, l1, d, 1022053)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 371198
	y = Fn54701(m, l0, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn57887(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.G0 = c + 656
	return y
}
func Fn55004(m *base.Module, l0 int64) {
	a := m.M
	var o, q, b, r, d, e, s, c, f, t, g, h, w, l, x, y i
	var z, A, n, B i
	var C j
	_ = z
	o = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if r == o {
		goto b
	}
	d = 8928
	e = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2254
	*I(p.Add(a, v(u(b))+8)) = 515876
	C = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = C
	s = *I(p.Add(a, k[28]))
	c = s + d
	f = c + -8768
	Fn52839(m, f, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l0
	g = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(g))
	h = c + -8740
	w = base.AtomicLoad32_8u(m, h, g)
	if w != 1 {
		goto d
	}
	l = 0
	base.AtomicStore32_8(m, h, l, l)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[37]))), 0, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[27])) = A + 1
d:
	n = e + 1
	B = *I(p.Add(a, k[38]))
	if u(n) < u(B) {
		d = d + 9120
		e = n
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn55447(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, k, l, d, b, n, e, o, q, r, s, f, t, w, x i
	var y, z, g, A, B, C, D, E, F i
	var G j
	_, _, _ = y, C, E
	h = m.G0
	c = h - 192
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if l < 0 {
		goto d
	}
	d = l0
e:
	b = Fn55483(m, c, d, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if e == 0 {
		goto b
	}
	o = Fn8160(m, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if o != 0 {
		goto b
	}
	r = *I(p.Add(a, u(b)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	f = b + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	Fn8069(m, f, t|4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, 0, 9687684, 4)))
	*I(p.Add(a, u(b))) = g
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, 12, 9687684, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 4))) = B
	C = Fn8158(m, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8075(m, b+108)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	m.G0 = c + 192
	return base.B2i32(e != 0)
d:
	d = k
	goto e
a:
	return 0
c:
	x = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn24847(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn56701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, b, g, q, c, r, s, t, w, x, y, h, j, z, k i
	var d, A, C, e, l, n, D i
	f = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = g
	q = *I(p.Add(a, u(l0)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+24)) = c + 53
	*I(p.Add(a, v(u(b))+16)) = g
	*I(p.Add(a, v(u(b))+12)) = f
	*I(p.Add(a, v(u(b))+8)) = c
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 54, 1))))
	s = i(*B(p.Add(a, v(u(c))+53)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if r|s|t|w == f {
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 57, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 58, 1))))
	h = c + x<<8 + y
	*I(p.Add(a, v(u(b))+12)) = h
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, u(l1)))
	if j != 0 {
		goto b
	}
	k = 0
c:
	d = h
d:
	if u(k) < u(d-c) {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	e = A<<8 | C
	l = c + e
	if e != 0 {
		goto e
	}
	n = 0
f:
	*I(p.Add(a, v(u(b))+12)) = n
	if e != 0 {
		d = l
		goto d
	}
a:
	Fn56704(m, b+20, b+8, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	m.G0 = b + 32
	return
b:
	k = j - z
	goto c
e:
	n = l
	goto f
g:
	return
}
func Fn57524(m *base.Module, l0 int32) {
	a := m.M
	var l, n, o, q, r, s i
	var c, d, f, g, h, t, w, x, e, b, y, z j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(704), 8)))))
	d = Fn7923(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if d < f {
		goto c
	}
	g = d - f
	h = *J(p.Add(a, v(u(l0))+8))
	if v(c) <= v(h) {
		goto d
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	w = base.I64_div_u_s(g, c-h)
	x = base.I64_div_u_s(t*63000+w, j(64000))
	e = x
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = e
	o = *I(p.Add(a, u(l0)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, o, i(768), 8))), v(e))
	q = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427048, 1))))
	if r&2 == q {
		goto a
	}
	s = 0
	b = *J(p.Add(a, v(u(l0))+24))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, s, i(18448696), 8))), v(b))
	y = *J(p.Add(a, base.MemoryEA(m, 0, 18448704, 8)))
	if b <= y {
		goto f
	}
	*J(p.Add(a, k[39])) = b
f:
	z = *J(p.Add(a, base.MemoryEA(m, 0, 18448712, 8)))
	if z <= b {
		goto a
	}
	*J(p.Add(a, k[40])) = b
a:
	*J(p.Add(a, v(u(l0))+8)) = c
c:
	*J(p.Add(a, v(u(l0))+16)) = d
g:
	return
b:
	return
d:
	if g < 100000001 {
		goto g
	}
	e = 100000
	goto e
}
func Fn58248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, r, s, f, g, c, t, n, d, w, o, h, x, y i
	var z i
	var A, q j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	A = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(k)+320) <= v(A) {
		f = e
		g = k
		goto b
	}
	l = Fn59052(m, l1, 320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	f = l
	g = s
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 320
	c = f + g
	base.MemoryFill(m, c+8, i(0), i(312))
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 1))) = b(t)
	*I(p.Add(a, v(u(c))+4)) = l0
	*I(p.Add(a, u(c))) = 13
	n = 0
	d = Fn59055(m, n, 256, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = d + 16
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = q
	h = d + 24
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = x
	*I(p.Add(a, u(o))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4)))))
	z = y + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), u(z))
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 8))) = 0
	*I(p.Add(a, v(u(c))+296)) = 0
	*I(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+304)) = c + 308
	return c
a:
	return 0
}
func Fn58959(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var c, f, g, k, l, n, o, q j
	var r, d, e, s, t, w, x, y i
	c = l1
	r = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(r+-100) <= 401 {
		goto b
	}
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 2))))
	e = 8
	if (d<<(uint(e)%32)|i(u(d)>>(uint(e)%32)))&65535 != 1 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 33792
	*B(p.Add(a, v(u(l0))+93)) = b(c)
	s = 256
	*H(p.Add(a, v(u(l0))+56)) = h(s)
	*I(p.Add(a, v(u(l0))+40)) = -2080340992
	f = j(v(c) >> 8)
	*B(p.Add(a, v(u(l0))+92)) = b(f)
	g = j(v(c) >> 16)
	*B(p.Add(a, v(u(l0))+91)) = b(g)
	k = j(v(c) >> 24)
	*B(p.Add(a, v(u(l0))+90)) = b(k)
	l = j(v(c) >> 32)
	*B(p.Add(a, v(u(l0))+89)) = b(l)
	n = j(v(c) >> 40)
	*B(p.Add(a, v(u(l0))+88)) = b(n)
	o = j(v(c) >> 48)
	*B(p.Add(a, v(u(l0))+87)) = b(o)
	q = j(v(c) >> 56)
	*B(p.Add(a, v(u(l0))+86)) = b(q)
	Fn57536(m, l0, 24, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn58967(m, l2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
c:
	Fn58989(m, 771342, 510481, 896)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1081107, 510481, 886)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn59009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, h, c, k, l, f, g, n, o, d, q, r, s, t, w, x i
	var y, z, A, C i
	var D j
	_ = r
	e = 0
	h = m.G0
	c = h - 592
	m.G0 = c
	k = Fn9478(m, l2)
	a = m.M
	if l1 == e {
		f = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	f = l
b:
	g = Fn52823(m, c+16, 576, l2, k, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(o)
	d = Fn9646(m, c+4, c+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn7955(m, l0, d, 0, g-(c+16), c+3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < z {
		goto d
	}
	A = *I(p.Add(a, u(d)))
	C = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
d:
	m.G0 = c + 592
	return
a:
	return
c:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < w {
		goto e
	}
	x = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, x, y&2147483647)
	a = m.M
e:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn59123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, c, d, g, h, j, e, k, l, n, o, q, r, s, t i
	var w i
	_, _, _, _ = g, o, r, t
	f = m.G0
	a = f - 224
	m.G0 = a
	c = 112
	base.MemoryFill(m, a+c, i(0), c)
	d = 112
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 124, 4))) = d
	*I(p.Add(b, v(u(a))+112)) = 878368812
	g = Fn60590(m, a+d, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < j {
		goto b
	}
	base.MemoryFill(m, a, i(0), i(112))
	*I(p.Add(b, v(u(a))+12)) = 112
	*I(p.Add(b, u(a))) = 878368812
	e = Fn60590(m, a, l1, l3)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, u(l3)))
	if 0 < l {
		goto c
	}
	n = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(b, v(u(e))+8)) = n | 8
	o = Fn59124(m, l0, a, a+112, l3)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn60589(m, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = Fn60589(m, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return l0
a:
	return 0
}
func Fn59297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, l, c, n, f, o, q, r, d, s, g, e, h, t, w i
	j = m.G0
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if l == 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	if c == 11206224 {
		goto a
	}
	n = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if f == n {
		goto c
	}
	o = *I(p.Add(a, k[41]))
	m.T0[f].(func(*base.Module, i, i))(m, o, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
a:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = d
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*B(p.Add(a, v(u(l0))+8)) = b(s)
	g = *I(p.Add(a, u(l1)))
	e = l1 + 9
	if g != e {
		goto e
	}
	h = l0 + 9
	*I(p.Add(a, u(l0))) = h
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, h, e, d)
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = w
	*I(p.Add(a, v(u(l1))+52)) = 0
	return l0
c:
	Fn9058(m, c)
	a = m.M
	goto a
d:
	m.ExcPending = 0
	m.G0 = j
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
e:
	*I(p.Add(a, u(l0))) = g
	t = 0
	*B(p.Add(a, v(u(l1))+8)) = b(t)
	*I(p.Add(a, v(u(l1))+4)) = 40
	*I(p.Add(a, u(l1))) = e
	goto b
}
func Fn59306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, c, j, A, k, e, C, l, D, E, F, n, o, g, h i
	var q, f, G, r, s, t, J, K, w, x, y, L i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < z {
		goto a
	}
	d = l1
	c = l2
c:
	if -1 < c {
		goto d
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if j != 0 {
		k = c
		e = j
		goto b
	}
e:
	l = 1
f:
	if l != 0 {
		goto g
	}
	*I(p.Add(a, u(l3))) = 26
	return l0
a:
	return l0
g:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	E = Fn59300(m, l0, l2+D+1, 0, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	if E == 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+52))
	o = *I(p.Add(a, u(l0)))
	if l2 < 1 {
		w = n
		x = o
		goto i
	}
	g = l1
	h = o + n
	q = l2 + 1
j:
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	if 127 < u(f) {
		goto k
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>3)&8188)), 11477312, 4)))
	if i(u(G)>>(uint(f)%32))&1 != 0 {
		r = f
		goto l
	}
k:
	r = 0
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(r)
	s = 1
	t = q + -1
	if s < t {
		g = g + 2
		h = h + s
		q = t
		goto j
	}
	J = *I(p.Add(a, u(l0)))
	K = *I(p.Add(a, v(u(l0))+52))
	w = K
	x = J
i:
	y = w + l2
	*I(p.Add(a, v(u(l0))+52)) = y
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+y)), 0, 1))) = b(L)
	goto a
m:
	l = 0
	goto f
b:
	if 127 < u(e&65535) {
		goto n
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(e)>>3)&8188)), 11477312, 4)))
	if i(u(C)>>(uint(e)%32))&1 != 0 {
		d = d + 2
		c = k
		goto c
	}
n:
	goto m
d:
	if c == 0 {
		goto e
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	k = c + -1
	e = A
	goto b
h:
	return 0
}
func Fn59551(m *base.Module, l0 float32) float32 {
	a := m.M
	var c, o i
	var q, r, e f
	var s, t, g, h, l, b, w, x d
	var n, y j
	_ = o
	c = i(u(base.I32_reinterpret_f32(l0))>>20) & 2047
	if u(c) < 1067 {
		goto a
	}
	if base.F32_eq(l0, math.Float32frombits(u(0xff800000))) != 0 {
		e = f(0)
		goto b
	}
	if u(c) < 2040 {
		goto c
	}
	return base.F32_add(l0, l0)
b:
	return e
a:
	o = 0
	s = *D(p.Add(a, base.MemoryEA(m, 0, 11255440, 8)))
	t = *D(p.Add(a, k[42]))
	g = base.F64_mul(t, base.F64_promote_f32(l0))
	h = *D(p.Add(a, k[43]))
	l = base.F64_add(g, h)
	b = base.F64_sub(g, base.F64_sub(l, h))
	w = *D(p.Add(a, base.MemoryEA(m, 0, 11255448, 8)))
	x = *D(p.Add(a, base.MemoryEA(m, 0, 11255456, 8)))
	n = base.I64_reinterpret_f64(l)
	y = *J(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(n)&31<<3)), 11255136, 8)))
	e = base.F32_demote_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(s, b), w), base.F64_mul(b, b)), base.F64_add(base.F64_mul(x, b), d(1))), base.F64_reinterpret_i64(n<<47+y)))
	goto b
c:
	if base.F32_gt(l0, f(88.72283)) != 0 {
		q = Fn59548(m, 0, f(1.5845633e+29))
		a = m.M
		return q
	}
	if base.F32_lt(l0, f(-103.97208)) == 0 {
		goto a
	}
	r = Fn59548(m, 0, f(2.524355e-29))
	a = m.M
	return r
}
func Fn59928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, h, b, j, z, k, c, l, n, A, d, e, o, q, B, r i
	var f, s, g, t, w, C, x i
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = i(*H(p.Add(a, v(u(l0))+12)))
	if h&2 != 0 {
		goto b
	}
	b = y
c:
	j = 0
	z = *I(p.Add(a, v(u(l0))+16))
	k = base.I32_extend16_s(h)
	if k < j {
		goto d
	}
	c = k >> 5
e:
	l = l3 + 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n+l1<<3)), 0, 4)))
	d = l1
	e = j
	o = A
f:
	q = o + l
	if u(c) <= u(q) {
		r = 65535
		goto g
	}
	B = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+q<<1)), 0, 2))))
	r = B
g:
	f = n + 8 + d<<3
	s = d
h:
	g = s + 1
	if l2 <= g {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	w = t + l
	if u(c) <= u(w) {
		x = 65535
		goto i
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+w<<1)), 0, 2))))
	x = C
i:
	if r&65535 == x&65535 {
		f = f + 8
		s = g
		goto h
	}
	d = g
	e = e + 1
	o = t
	goto f
b:
	b = l0 + 14
	goto c
d:
	c = z
	goto e
a:
	return e + 1
	goto a
}
func Fn60230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, d, k, l, c, n, o, q, r, s, t i
	var f, w j
	_ = s
	e = 0
	g = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 2))) = h(k)
	*B(p.Add(a, v(u(l0))+20)) = b(e)
	*J(p.Add(a, v(u(l0))+12)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = 0
	*I(p.Add(a, v(u(l0))+88)) = l2
	*I(p.Add(a, v(u(l0))+24)) = 11515044
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if e < l {
		goto b
	}
	c = Fn60392(m, 20)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	*I(p.Add(a, u(c))) = 11535592
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = f
	Fn60644(m, c, 8, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+96)) = c
	return l0
b:
	return l0
c:
	*I(p.Add(a, u(l3))) = 7
	*I(p.Add(a, v(u(l0))+96)) = 0
	goto b
a:
	return 0
d:
	q = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = g
	Fn60393(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn60353(m, l0+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
	goto a
}
func Fn60269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, g, h, w, d, j, k, e, l, n, f, x, y, c, o i
	var z, A, B, q, r, s i
	t = m.G0
	b = t - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g < 1 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+8))
	if h == 0 {
		goto b
	}
	Fn60236(m, l0, h, g, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if d == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if j < 1 {
		goto c
	}
	k = 0
	e = k
	l = d
	n = j
	f = k
d:
	if n <= e {
		c = 0
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+f)), 0, 4)))
	c = y
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if o == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	z = Fn60636(m, o, b+8, 0, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if -1 < z {
		goto g
	}
f:
	Fn60270(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
g:
	q = e + 1
	r = *I(p.Add(a, v(u(l1))+44))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if q < s {
		e = q
		l = r
		n = s
		f = f + 4
		goto d
	}
c:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn61893(m *base.Module) {
	var s u
	a := m.M
	var f, e, t, l, w, x, n, y, g, z, d, o, c, A, C, D i
	var E, h, j, q, r i
	_, _ = t, y
	f = 0
d:
	s++
	if s&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18569508), 4)))))
	if e == 0 {
		goto b
	}
	t = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	n = w + x*224
	if u(n) <= u(l) {
		goto b
	}
	y = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	z = *I(p.Add(a, k[44]))
	d = l
e:
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+88)), 0, 4)))
	if u(c) < u(g) {
		goto a
	}
	if u(g+z*320) <= u(c) {
		goto a
	}
	A = base.I32_rem_u_s(c-g, i(320))
	if c == 0 {
		goto a
	}
	if A != 0 {
		h = o
		j = 0
		goto c
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	D = i(*B(p.Add(a, k[45])))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	h = C & D & 1
	j = E
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 1))) = b(j)
	q = d + 224
	if u(q) < u(n) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 256 {
		f = r
		goto d
	}
	return
a:
	h = o
	j = 0
	goto c
}
func Fn62162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, R, S, o, T, aH, V, W, q, X, aI, Y, Z, r, aa, c i
	var x, aJ, aK, ab, F, ac, aL, z, ad, aM, aN, ae, af, e, g, ag i
	var aO, aP, ah, ai, aQ, aR, G, aS, A, aj, aT, aU, aV, aW, aX, aY i
	var ak, al, s, am, aZ, an, ao, t, ap, a0, aq, ar, w, as, d, y i
	var a1, a2, at, H, au, a3, C, av, a4, a5, aw, ax, f, h, ay, a6 i
	var az, a7, a8, a9, ba, aA, bb, aB, bc i
	var K, L, aC, l, aD, D, N, O, P, aE, n, aF, E, Q j
	_, _ = aW, a7
	aG = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if R == aG {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	o = S
g:
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(o+24)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(o+16)), 0, 8))) = -1
	T = o + 32
	if u(T) < u(S+R<<5) {
		o = T
		goto g
	}
f:
	aH = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if V == aH {
		goto h
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = W
i:
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(q+24)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 8))) = -1
	X = q + 32
	if u(X) < u(W+V<<5) {
		q = X
		goto i
	}
h:
	aI = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if Y == aI {
		goto j
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = Z
k:
	aC = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8))) = aC
	*J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8))) = -1
	base.MemoryFill(m, r+24, i(0), i(192))
	aa = r + 216
	if u(aa) < u(Z+Y*216) {
		r = aa
		goto k
	}
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if c == 0 {
		goto l
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = l
	aD = -1
	*J(p.Add(a, v(u(c))+16)) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = l
	*J(p.Add(a, v(u(c))+48)) = aD
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = l
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if x == 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aJ == 0 {
		goto a
	}
	aK = *I(p.Add(a, u(x)))
	if aK == 0 {
		goto a
	}
	ab = 0
	F = ab
	ac = ab
m:
	aL = *I(p.Add(a, v(u(x))+4))
	z = aL + F
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(z+24)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(z+16)), 0, 8))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(z+8)), 0, 8))) = D
	ad = ac + 1
	aM = *I(p.Add(a, u(x)))
	if u(ad) < u(aM) {
		F = F + 32
		ac = ad
		goto m
	}
a:
	aN = 0
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if ae == aN {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 572, 4)))
	e = af
o:
	g = 0
	base.AtomicStore32_8(m, e, g, g)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+4, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+8, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+12, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+16, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+20, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+24, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+28, i(0), 4))), u(g))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e+32, i(0), 4))), u(g))
	ag = e + 36
	if u(ag) < u(af+ae*36) {
		e = ag
		goto o
	}
n:
	aO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))) = b(aO)
	base.MemoryFill(m, l1+40, i(0), i(392))
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+552)), 0, 8))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 544, 8))) = N
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(568), 4)))))
	if aP != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 488, 4)))
	if ai != 0 {
		A = ai
		goto p
	}
	aQ = 0
	aR = i(*B(p.Add(a, base.MemoryEA(m, 0, 18733392, 1))))
	if aR == aQ {
		goto b
	}
	G = Fn52043(m, 18733288)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	*I(p.Add(a, v(u(ah))+488)) = G
	if G == 0 {
		goto b
	}
	A = G
p:
	aj = l1 + 440
	aT = Fn52062(m, 18733268, A, aj, 100)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if u(aT) < 2 {
		goto d
	}
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(568), 4)))))
	if aV != 0 {
		goto d
	}
	aW = Fn52061(m, 18733268, A, aj, 100)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = 0
	ak = *I(p.Add(a, k[46]))
	if ak == aY {
		goto q
	}
	al = *I(p.Add(a, v(u(l1))+8))
	s = al
r:
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(s+8)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(s+24)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(s+16)), 0, 8))) = -1
	am = s + 32
	if u(am) < u(al+ak<<5) {
		s = am
		goto r
	}
q:
	aZ = 0
	an = *I(p.Add(a, k[47]))
	if an == aZ {
		goto s
	}
	ao = *I(p.Add(a, v(u(l1))+12))
	t = ao
t:
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(t+24)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(t+16)), 0, 8))) = -1
	ap = t + 32
	if u(ap) < u(ao+an<<5) {
		t = ap
		goto t
	}
s:
	a0 = 0
	aq = *I(p.Add(a, k[48]))
	if aq == a0 {
		goto u
	}
	ar = *I(p.Add(a, v(u(l1))+16))
	w = ar
v:
	aE = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8))) = aE
	*J(p.Add(a, base.MemoryEA(m, v(u(w+16)), 0, 8))) = -1
	base.MemoryFill(m, w+24, i(0), i(192))
	as = w + 216
	if u(as) < u(ar+aq*216) {
		w = as
		goto v
	}
u:
	d = *I(p.Add(a, v(u(l1))+20))
	if d == 0 {
		goto w
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = n
	aF = -1
	*J(p.Add(a, v(u(d))+16)) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8))) = n
	*J(p.Add(a, v(u(d))+48)) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+72)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 8))) = n
w:
	y = *I(p.Add(a, v(u(l1))+24))
	if y == 0 {
		goto e
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if a1 == 0 {
		goto e
	}
	a2 = *I(p.Add(a, u(y)))
	if a2 == 0 {
		goto e
	}
	at = 0
	H = at
	au = at
x:
	a3 = *I(p.Add(a, v(u(y))+4))
	C = a3 + H
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(C+24)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(C+16)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8))) = E
	av = au + 1
	a4 = *I(p.Add(a, u(y)))
	if u(av) < u(a4) {
		H = H + 32
		au = av
		goto x
	}
e:
	a5 = 0
	aw = *I(p.Add(a, k[49]))
	if aw == a5 {
		goto y
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 572, 4)))
	f = ax
z:
	h = 0
	base.AtomicStore32_8(m, f, h, h)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+4, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+8, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+12, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+16, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+20, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+24, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+28, i(0), 4))), u(h))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f+32, i(0), 4))), u(h))
	ay = f + 36
	if u(ay) < u(ax+aw*36) {
		f = ay
		goto z
	}
y:
	a6 = 0
	*B(p.Add(a, v(u(l1))+32)) = b(a6)
	base.MemoryFill(m, l1+40, i(0), i(392))
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+560)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+552)), 0, 8))) = Q
	*J(p.Add(a, v(u(l1))+544)) = Q
	az = *I(p.Add(a, v(u(l1))+432))
	a7 = 436
	a8 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	a9 = a8 & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4))), u(a9))
	ba = base.AtomicLoad32_8u(m, az, i(0))
	if ba != 1 {
		goto A
	}
	aA = 0
	base.AtomicStore32_8(m, az, aA, aA)
A:
	bb = base.AtomicLoad32_8u(m, i(0), i(18541653))
	if bb != 1 {
		goto d
	}
	aB = 0
	base.AtomicStore32_8(m, aB, i(18541653), aB)
d:
	bc = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, A, i(8), 4))), u(bc))
b:
	return
c:
	return
}
func Fn62164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, g i
	var c j
	e = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = 11544468
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 918440, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = 11544008
	c = 0
	*J(p.Add(a, v(u(l0))+16)) = c
	*J(p.Add(a, v(u(l0))+28)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 918444, 8))) = c
	*B(p.Add(a, v(u(l0))+v(k[50]))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[51]))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 921652, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003264, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[52]))), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[53]))), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[54]))), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[55]))), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[56]))), 0, 8))) = c
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = g
	return l0
}
func Fn62185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, g i
	var c j
	e = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	*I(p.Add(a, u(l0))) = 11544424
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211240, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = 11544008
	c = 0
	*J(p.Add(a, v(u(l0))+16)) = c
	*J(p.Add(a, v(u(l0))+28)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 211244, 8))) = c
	*B(p.Add(a, v(u(l0))+v(k[57]))) = b(d)
	*B(p.Add(a, v(u(l0))+v(k[58]))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 214452, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296064, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[59]))), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[60]))), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[61]))), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[62]))), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[63]))), 0, 8))) = c
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	*I(p.Add(a, v(u(l0))+12)) = g
	return l0
}
func Fn62569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, n, j, k, o, c, q, r, d, s, e, t, w, x, y i
	var z, A, f, B, C, g, b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if h == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, n, l1, h)
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	if j != 0 {
		e = j
		goto d
	}
	k = 134
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18527936, 4)))
	if c == o {
		b = k
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	d = m.T0[r].(func(*base.Module, i) i)(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+228)) = d
	if d == 0 {
		b = k
		goto a
	}
	e = d
d:
	*I(p.Add(a, v(u(l0))+176)) = 0
	t = *I(p.Add(a, v(u(l0))+180))
	*I(p.Add(a, v(u(l0))+184)) = t
	Fn62547(m, l0+196)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l0))+168))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	m.T0[z].(func(*base.Module, i, i, i, i, i))(m, e, l0+172, l0+40, x, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = 134
	B = *I(p.Add(a, v(u(l0))+176))
	if B != 0 {
		b = f
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+184))
	g = *I(p.Add(a, v(u(l0))+180))
	if C == g {
		b = f
		goto a
	}
	if g == 0 {
		b = f
		goto a
	}
	*I(p.Add(a, v(u(l0))+20)) = g
	b = 0
a:
	return b
b:
	return 0
}
func Fn62626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, q, h, j, c, d, r, s, t, e, w, k, l, n, x i
	var y, o i
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4)))
	if 1777 < u(g+-1) {
		h = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 18667152, 4)))
	h = q*24 + 14892656
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if j == 0 {
		goto c
	}
	c = j
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = r
f:
	l = k & 65535
	n = l + -1
	if u(n) < 7 {
		goto g
	}
	if l != 0 {
		goto a
	}
	Fn63352(m, c, l0+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		c = o
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	k = e
	goto f
g:
	Fn63372(m, l0+288, n, c, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
h:
	return 0
}
func Fn62658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, q, h, j, c, d, r, s, t, e, w, k, l, n, x i
	var y, o i
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if 1777 < u(g+-1) {
		h = f
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 18667152, 4)))
	h = q*24 + 14892656
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if j == 0 {
		goto c
	}
	c = j
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	k = r
f:
	l = k & 65535
	n = l + -1
	if u(n) < 7 {
		goto g
	}
	if l != 0 {
		goto a
	}
	Fn63353(m, c, l0+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		c = o
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	k = e
	goto f
g:
	Fn63372(m, l0+128, n, c, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
h:
	return 0
}
func Fn62671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, d, n, e, o, q, r, c, g, s i
	var f j
	h = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(n-e) < 56 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 56
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = f
	g = 0
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = g
	s = 1
	*B(p.Add(a, v(u(c))+48)) = b(s)
	*I(p.Add(a, v(u(c))+40)) = 831835
	*I(p.Add(a, u(c))) = 11551284
	*I(p.Add(a, v(u(c))+36)) = 11550536
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = c
	return 0
a:
	o = Fn52150(m, d, 56)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, d, n, e, o, q, r, c, g, s i
	var f j
	h = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(n-e) < 56 {
		goto a
	}
	*I(p.Add(a, v(u(d))+4)) = e + 56
	c = e
b:
	if c == 0 {
		goto c
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = f
	g = 0
	*I(p.Add(a, v(u(c))+12)) = g
	*J(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = g
	s = 1
	*B(p.Add(a, v(u(c))+48)) = b(s)
	*I(p.Add(a, v(u(c))+40)) = 831783
	*I(p.Add(a, u(c))) = 11553696
	*I(p.Add(a, v(u(c))+36)) = 11553504
	*I(p.Add(a, v(u(c))+16)) = c + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7280, 4))) = c
	return 0
a:
	o = Fn52150(m, d, 56)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = h
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62875(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, Q, n, o, t, R, S, c, T, w, V, W, X, Y, x, Z i
	var y, z, d, A, C, e, D, E, aa, ab, F, G, ac, q, ad, ae i
	var af i
	var r, H, K, f, L, ag, g, s, N, O, h, P, ah, k, ai, aj j
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az j
	var aA, aB, aC, aD, aE j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	*I(p.Add(a, v(u(l0))+688)) = l
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	if u(Q) <= u(l) {
		goto a
	}
	n = l
f:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>8)&16777212, i(18642268), 4)))))
	if o == 0 {
		goto a
	}
	t = n & 1023
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(R) <= u(t) {
		goto a
	}
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = S + t*704
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if T&3 != 2 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = m.T0[W].(func(*base.Module, i, i) i)(m, w, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto g
	}
	if X == 0 {
		goto d
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	*B(p.Add(a, v(u(l0))+24)) = b(Z)
	y = l0 + 28
	z = c + 16
	if y == z {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	if 191 < u(d+-1) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+220)) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, y, z, d)
b:
	A = l0 + 224
	C = c + 212
	if A == C {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 404, 4)))
	if 191 < u(e+-1) {
		goto i
	}
	*I(p.Add(a, v(u(l0))+416)) = e
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, A, C, e)
c:
	r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 624, 8)))
	*J(p.Add(a, v(u(l0))+424)) = r
	D = *I(p.Add(a, v(u(l0))+12))
	if r == 0 {
		goto e
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8)))
	if v(K) < v(H) {
		goto e
	}
	f = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(l0))+456)) = f * K
	*J(p.Add(a, v(u(l0))+440)) = f * H
	L = *J(p.Add(a, v(u(c))+632))
	*J(p.Add(a, v(u(l0))+432)) = f * L
	ag = base.I64_div_u_s(L, r)
	*J(p.Add(a, v(u(l0))+448)) = f * ag
j:
	E = l0 + 464
	s = *J(p.Add(a, v(u(c))+408))
	if s == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = s
	N = *J(p.Add(a, v(u(c))+424))
	O = *J(p.Add(a, v(u(c))+432))
	if v(O) < v(N) {
		goto l
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	*J(p.Add(a, v(u(l0))+496)) = h * O
	*J(p.Add(a, v(u(l0))+480)) = h * N
	P = *J(p.Add(a, v(u(c))+416))
	*J(p.Add(a, v(u(l0))+472)) = h * P
	ah = base.I64_div_u_s(P, s)
	*J(p.Add(a, v(u(l0))+488)) = h * ah
m:
	ai = *J(p.Add(a, v(u(c))+440))
	*J(p.Add(a, v(u(l0))+504)) = ai
	aj = *J(p.Add(a, v(u(c))+448))
	*J(p.Add(a, v(u(l0))+512)) = aj
	ak = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(l0))+520)) = ak
	al = *J(p.Add(a, v(u(c))+472))
	*J(p.Add(a, v(u(l0))+536)) = al
	am = *J(p.Add(a, v(u(c))+480))
	*J(p.Add(a, v(u(l0))+544)) = am
	an = *J(p.Add(a, v(u(c))+488))
	*J(p.Add(a, v(u(l0))+552)) = an
	ao = *J(p.Add(a, v(u(c))+496))
	*J(p.Add(a, v(u(l0))+560)) = ao
	ap = *J(p.Add(a, v(u(c))+504))
	*J(p.Add(a, v(u(l0))+568)) = ap
	aq = *J(p.Add(a, v(u(c))+464))
	*J(p.Add(a, v(u(l0))+528)) = aq * 1000000
	ar = *J(p.Add(a, v(u(c))+512))
	*J(p.Add(a, v(u(l0))+576)) = ar
	as = *J(p.Add(a, v(u(c))+520))
	*J(p.Add(a, v(u(l0))+584)) = as
	at = *J(p.Add(a, v(u(c))+528))
	*J(p.Add(a, v(u(l0))+592)) = at
	au = *J(p.Add(a, v(u(c))+536))
	*J(p.Add(a, v(u(l0))+600)) = au
	av = *J(p.Add(a, v(u(c))+544))
	*J(p.Add(a, v(u(l0))+608)) = av
	aw = *J(p.Add(a, v(u(c))+552))
	*J(p.Add(a, v(u(l0))+616)) = aw
	ax = *J(p.Add(a, v(u(c))+560))
	*J(p.Add(a, v(u(l0))+624)) = ax
	ay = *J(p.Add(a, v(u(c))+568))
	*J(p.Add(a, v(u(l0))+632)) = ay
	az = *J(p.Add(a, v(u(c))+576))
	*J(p.Add(a, v(u(l0))+640)) = az
	aA = *J(p.Add(a, v(u(c))+584))
	*J(p.Add(a, v(u(l0))+648)) = aA
	aB = *J(p.Add(a, v(u(c))+592))
	*J(p.Add(a, v(u(l0))+656)) = aB * 1000
	aC = *J(p.Add(a, v(u(c))+600))
	*J(p.Add(a, v(u(l0))+664)) = aC
	aD = *J(p.Add(a, v(u(c))+608))
	*J(p.Add(a, v(u(l0))+672)) = aD
	aE = *J(p.Add(a, v(u(c))+616))
	*J(p.Add(a, v(u(l0))+680)) = aE
n:
	if x&3 != 2 {
		G = 134
		goto o
	}
	aa = 0
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if x == ab {
		goto p
	}
	F = 134
q:
	G = F
o:
	if G == 0 {
		goto r
	}
d:
	ac = *I(p.Add(a, v(u(l0))+688))
	q = ac + 1
	*I(p.Add(a, v(u(l0))+688)) = q
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18642128), 4)))))
	if !(u(ad) <= u(q)) {
		n = q
		goto f
	}
a:
	af = *I(p.Add(a, v(u(l0))+688))
	*I(p.Add(a, v(u(l0))+688)) = af + 1
	return 137
r:
	ae = *I(p.Add(a, v(u(l0))+688))
	*I(p.Add(a, v(u(l0))+692)) = ae + 1
	return 0
g:
	return 0
h:
	*I(p.Add(a, v(u(l0))+220)) = 0
	goto b
i:
	*I(p.Add(a, v(u(l0))+416)) = 0
	goto c
e:
	g = 0
	*J(p.Add(a, v(u(l0))+432)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+440)), 0, 8))) = g
	goto j
k:
	base.MemoryFill(m, E, i(0), i(224))
	goto n
l:
	k = 0
	*J(p.Add(a, v(u(l0))+472)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+488)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+480)), 0, 8))) = k
	goto m
p:
	F = aa
	goto q
}
func Fn63119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, g, s, c, h, e, j, t, w, d, x, k, l, f, n, y i
	var o, z, A, B, q, b i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if g == 0 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, s, l1, g)
c:
	c = 134
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		b = c
		goto a
	}
	j = h & 255
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(t) <= u(j) {
		b = c
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	d = w + j*3904
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if x&3 != 2 {
		b = c
		goto a
	}
	k = d + 680
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	f = k + l*136
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4)))
	if n != k {
		goto d
	}
	if l == 0 {
		goto b
	}
	b = c
a:
	return b
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 4)))
	if y == 0 {
		b = c
		goto a
	}
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	z = Fn63115(m, l0, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	if z != 0 {
		b = c
		goto a
	}
	if o&3 != 2 {
		b = c
		goto a
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if o == B {
		goto f
	}
	q = 134
g:
	b = q
	goto a
d:
	if u(n) <= u(f) {
		b = c
		goto a
	}
	goto b
e:
	return 0
f:
	q = 0
	goto g
}
func Fn63124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, g, q, c, h, e, j, r, s, d, t, f, w, x, y, z i
	var k, A, l, C, D, E, n, b i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	if g == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, q, l1, g)
b:
	c = 134
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 4)))
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(h)>>6)&67108860, i(18574988), 4)))))
	if e == 0 {
		b = c
		goto a
	}
	j = h & 255
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	if u(r) <= u(j) {
		b = c
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	d = s + j*3904
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if t&3 != 2 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if u(w) <= u(f) {
		b = c
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1360, 1))))
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
	if u(y) <= u(f) {
		b = c
		goto a
	}
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
	k = z + f*136
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 4)))
	if A == 0 {
		b = c
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	C = Fn63115(m, l0, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		b = c
		goto a
	}
	if l&3 != 2 {
		b = c
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if l == E {
		goto e
	}
	n = 134
f:
	b = n
a:
	return b
d:
	return 0
e:
	n = 0
	goto f
}
func Fn63276(m *base.Module) int32 {
	var w u
	a := m.M
	var g, f, x, l, y, z, n, b, o, q, A, r, s, c, t i
	var d, h, e, k j
	_ = x
	g = 0
	for {
		w++
		if w&2047 == 0 {
			base.SpinRelax()
		}
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18548668), 4)))))
		if f == 0 {
		} else {
			x = 68
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
			n = y + z*704
			if u(n) <= u(l) {
			} else {
				b = l
				for {
					d = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+560)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+552)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+576)), 0, 8))) = d
					h = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+568)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+584)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+592)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+600)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+616)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+608)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+624)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+632)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+640)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+656)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+648)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+664)), 0, 8))) = d
					o = b + 704
					if u(o) < u(n) {
						b = o
						continue
					}
					break
					break
				}
			}
		}
		q = g + 1
		if q != 4096 {
			g = q
			continue
		}
		break
		break
	}
	A = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4)))
	if r == A {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
		c = s
		for {
			e = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
			k = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = e
			t = c + 320
			if u(t) < u(s+r*320) {
				c = t
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn63320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, j i
	_, _ = t, C
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto b
	}
	c = g
	d = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
e:
	switch h & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto c
	}
b:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297208, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297212, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, l0+296184, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296180, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, l0+296112, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn63336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, j i
	_, _ = t, C
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto b
	}
	c = g
	d = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
e:
	switch h & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto c
	}
b:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004456, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004460, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003432, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003360, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn63480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, j i
	_, _, _, _ = q, s, w, y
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
	case 3:
		goto j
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
j:
	y = Fn11014(m, c, l0+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
i:
	w = Fn11014(m, c, l0+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
h:
	s = Fn11014(m, c, l0+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
g:
	q = Fn10906(m, c, l0+24, 36, 16044356)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return 0
}
func Fn63608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, j i
	_, _ = t, C
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto b
	}
	c = g
	d = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
e:
	switch h & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto c
	}
b:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004456, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004460, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003432, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003360, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn63640(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, Z, s, t, C, aa, ab, c, ac, D, ad, ae, af, ag, E, d i
	var e, ah, F, G, f, H, K, g, ai, w, L, aj, ak, N, O, al i
	var x, am, an, ao i
	var ap, aq, ar, as, y, P, Q, h, R, at, k, z, S, T, l, V j
	var au, n, A, W, X, o, Y, av, q, aw, ax, ay, az, aA, aB, aC j
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2828, 4)))
	*I(p.Add(a, v(u(l0))+2824)) = r
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536684), 4)))))
	if u(Z) <= u(r) {
		goto a
	}
	s = r
i:
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(s)>>8)&16777212, i(18536824), 4)))))
	if t == 0 {
		goto a
	}
	C = s & 1023
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(72), 4)))))
	if u(aa) <= u(C) {
		goto a
	}
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(68), 4)))))
	c = ab + C*1984
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ac&3 != 2 {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2832, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, D, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto j
	}
	if af == 0 {
		goto d
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(l0))+24)) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, v(u(l0))+32)) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 8)))
	*J(p.Add(a, v(u(l0))+2096)) = ar
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1264, 8)))
	*J(p.Add(a, v(u(l0))+2104)) = as
	d = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(l0))+1064)) = d
	if d < 1 {
		goto e
	}
	if d == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+40, c+32, d)
e:
	e = *I(p.Add(a, v(u(c))+1252))
	*I(p.Add(a, v(u(l0))+2092)) = e
	if e < 1 {
		goto f
	}
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+1068, c+228, e)
f:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 1))))
	*B(p.Add(a, v(u(l0))+2112)) = b(ah)
	F = l0 + 2312
	G = c + 1472
	if F == G {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1664, 4)))
	if 191 < u(f+-1) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+2504)) = f
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, F, G, f)
b:
	H = l0 + 2116
	K = c + 1276
	if H == K {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1468, 4)))
	if 191 < u(g+-1) {
		goto l
	}
	*I(p.Add(a, v(u(l0))+2308)) = g
	if g == 0 {
		goto c
	}
	base.MemoryCopy(m, H, K, g)
c:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1736, 1))))
	*B(p.Add(a, v(u(l0))+2592)) = b(ai)
	y = *J(p.Add(a, v(u(c))+1672))
	*J(p.Add(a, v(u(l0))+2512)) = y
	w = *I(p.Add(a, v(u(l0))+12))
	if y == 0 {
		goto g
	}
	P = *J(p.Add(a, v(u(c))+1688))
	Q = *J(p.Add(a, v(u(c))+1696))
	if v(Q) < v(P) {
		goto g
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2544)) = h * Q
	*J(p.Add(a, v(u(l0))+2528)) = h * P
	R = *J(p.Add(a, v(u(c))+1680))
	*J(p.Add(a, v(u(l0))+2520)) = h * R
	at = base.I64_div_u_s(R, y)
	*J(p.Add(a, v(u(l0))+2536)) = h * at
m:
	z = *J(p.Add(a, v(u(c))+1704))
	*J(p.Add(a, v(u(l0))+2552)) = z
	if z == 0 {
		goto h
	}
	S = *J(p.Add(a, v(u(c))+1720))
	T = *J(p.Add(a, v(u(c))+1728))
	if v(T) < v(S) {
		goto h
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2584)) = l * T
	*J(p.Add(a, v(u(l0))+2568)) = l * S
	V = *J(p.Add(a, v(u(c))+1712))
	*J(p.Add(a, v(u(l0))+2560)) = l * V
	au = base.I64_div_u_s(V, z)
	*J(p.Add(a, v(u(l0))+2576)) = l * au
n:
	L = l0 + 2600
	A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1744, 8)))
	if A == 0 {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = A
	W = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1760, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1768, 8)))
	if v(X) < v(W) {
		goto p
	}
	o = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, v(u(l0))+2632)) = o * X
	*J(p.Add(a, v(u(l0))+2616)) = o * W
	Y = *J(p.Add(a, v(u(c))+1752))
	*J(p.Add(a, v(u(l0))+2608)) = o * Y
	av = base.I64_div_u_s(Y, A)
	*J(p.Add(a, v(u(l0))+2624)) = o * av
q:
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1776, 8)))
	*J(p.Add(a, v(u(l0))+2640)) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1784, 8)))
	*J(p.Add(a, v(u(l0))+2648)) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1792, 8)))
	*J(p.Add(a, v(u(l0))+2656)) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1808, 8)))
	*J(p.Add(a, v(u(l0))+2672)) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1816, 8)))
	*J(p.Add(a, v(u(l0))+2680)) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1824, 8)))
	*J(p.Add(a, v(u(l0))+2688)) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1832, 8)))
	*J(p.Add(a, v(u(l0))+2696)) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1840, 8)))
	*J(p.Add(a, v(u(l0))+2704)) = aD
	aE = *J(p.Add(a, v(u(c))+1800))
	*J(p.Add(a, v(u(l0))+2664)) = aE * 1000000
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1848, 8)))
	*J(p.Add(a, v(u(l0))+2712)) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1856, 8)))
	*J(p.Add(a, v(u(l0))+2720)) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1864, 8)))
	*J(p.Add(a, v(u(l0))+2728)) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1872, 8)))
	*J(p.Add(a, v(u(l0))+2736)) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1880, 8)))
	*J(p.Add(a, v(u(l0))+2744)) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1888, 8)))
	*J(p.Add(a, v(u(l0))+2752)) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1896, 8)))
	*J(p.Add(a, v(u(l0))+2760)) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1904, 8)))
	*J(p.Add(a, v(u(l0))+2768)) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1912, 8)))
	*J(p.Add(a, v(u(l0))+2776)) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1920, 8)))
	*J(p.Add(a, v(u(l0))+2784)) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1928, 8)))
	*J(p.Add(a, v(u(l0))+2792)) = aP * 1000
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1936, 8)))
	*J(p.Add(a, v(u(l0))+2800)) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1944, 8)))
	*J(p.Add(a, v(u(l0))+2808)) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 1952, 8)))
	*J(p.Add(a, v(u(l0))+2816)) = aS
r:
	if E&3 != 2 {
		O = 134
		goto s
	}
	aj = 0
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if E == ak {
		goto t
	}
	N = 134
u:
	O = N
s:
	if O == 0 {
		goto v
	}
d:
	al = *I(p.Add(a, v(u(l0))+2824))
	x = al + 1
	*I(p.Add(a, v(u(l0))+2824)) = x
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18536684), 4)))))
	if !(u(am) <= u(x)) {
		s = x
		goto i
	}
a:
	ao = *I(p.Add(a, v(u(l0))+2824))
	*I(p.Add(a, v(u(l0))+2824)) = ao + 1
	return 137
v:
	an = *I(p.Add(a, v(u(l0))+2824))
	*I(p.Add(a, v(u(l0))+2828)) = an + 1
	return 0
j:
	return 0
k:
	*I(p.Add(a, v(u(l0))+2504)) = 0
	goto b
l:
	*I(p.Add(a, v(u(l0))+2308)) = 0
	goto c
g:
	k = 0
	*J(p.Add(a, v(u(l0))+2520)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2544)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2536)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2528)), 0, 8))) = k
	goto m
h:
	n = 0
	*J(p.Add(a, v(u(l0))+2560)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2584)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2576)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2568)), 0, 8))) = n
	goto n
o:
	base.MemoryFill(m, L, i(0), i(224))
	goto r
p:
	q = 0
	*J(p.Add(a, v(u(l0))+2608)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2632)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2624)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+2616)), 0, 8))) = q
	goto q
t:
	N = aj
	goto u
}
func Fn63865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, j i
	_, _ = t, C
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto b
	}
	c = g
	d = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
e:
	switch h & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto c
	}
b:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297216, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297220, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, l0+296192, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296188, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, l0+296120, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn63879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, c, d, k, l, n, e, o, h, q, r, s, t, w, x i
	var y, z, A, C, D, j i
	_, _ = t, C
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if g == f {
		goto b
	}
	c = g
	d = l3 + 4
c:
	if l4 == 0 {
		goto d
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	h = k
e:
	switch h & 65535 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if j != 0 {
		c = j
		d = d + 4
		goto c
	}
b:
	return 0
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(u(e)>>3))), 0, 1))))
	if i(u(o)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	h = e
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004456, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004460, 4)))
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003432, x, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003428, 4)))
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	t = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, c, l0+1003360, q, 16044356)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto a
	}
h:
	return 0
}
func Fn63974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, f, g, c, h, j, d, o, q, k, l i
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(n)
	f = l0 + 24
	g = l1 + 8
	if f == g {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 4)))
		if 191 < u(c+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4))) = c
			if c == 0 {
			} else {
				base.MemoryCopy(m, f, g, c)
			}
		}
	}
	h = l0 + 220
	j = l1 + 204
	if h == j {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 396, 4)))
		if 191 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 412, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, h, j, d)
			}
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 420, 4))) = l1 + 401
	*I(p.Add(a, v(u(l0))+416)) = l1 + 400
	if e&3 != 2 {
		l = 134
	} else {
		o = 0
		q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(0), 4)))))
		if e == q {
			k = o
		} else {
			k = 134
		}
		l = k
	}
	return l
}
func Fn63977(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, x, g, h, k, y, z, c, A, l, C, D, E, F, n, G i
	var o, q, d, r, s, e, H, J, t, w, K, j, L, N, O i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 428, 4)))
	*I(p.Add(a, v(u(l0))+424)) = f
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18532384), 4)))))
	if u(x) <= u(f) {
		goto a
	}
	g = f
e:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>5)&134217724, i(18532524), 4)))))
	if h == 0 {
		goto a
	}
	k = g & 127
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(y) <= u(k) {
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	c = z + k*448
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if A&3 != 2 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, l, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if E == 0 {
		goto d
	}
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	*B(p.Add(a, v(u(l0))+20)) = b(G)
	o = l0 + 24
	q = c + 8
	if o == q {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	if 191 < u(d+-1) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+216)) = d
	if d == 0 {
		goto b
	}
	base.MemoryCopy(m, o, q, d)
b:
	r = l0 + 220
	s = c + 204
	if r == s {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
	if 191 < u(e+-1) {
		goto h
	}
	*I(p.Add(a, v(u(l0))+412)) = e
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, r, s, e)
c:
	*I(p.Add(a, v(u(l0))+420)) = c + 401
	*I(p.Add(a, v(u(l0))+416)) = c + 400
	if n&3 != 2 {
		w = 134
		goto i
	}
	H = 0
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if n == J {
		goto j
	}
	t = 134
k:
	w = t
i:
	if w == 0 {
		goto l
	}
d:
	K = *I(p.Add(a, v(u(l0))+424))
	j = K + 1
	*I(p.Add(a, v(u(l0))+424)) = j
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18532384), 4)))))
	if !(u(L) <= u(j)) {
		g = j
		goto e
	}
a:
	O = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+424)) = O + 1
	return 137
l:
	N = *I(p.Add(a, v(u(l0))+424))
	*I(p.Add(a, v(u(l0))+428)) = N + 1
	return 0
f:
	return 0
g:
	*I(p.Add(a, v(u(l0))+216)) = 0
	goto b
h:
	*I(p.Add(a, v(u(l0))+412)) = 0
	goto c
j:
	t = H
	goto k
}
func Fn64021(m *base.Module) int32 {
	var w u
	a := m.M
	var g, f, x, l, y, z, n, b, o, q, A, r, s, c, t i
	var d, h, e, k j
	_ = x
	g = 0
	for {
		w++
		if w&2047 == 0 {
			base.SpinRelax()
		}
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18569508), 4)))))
		if f == 0 {
		} else {
			x = 68
			l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
			y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
			n = y + z*224
			if u(n) <= u(l) {
			} else {
				b = l
				for {
					d = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = d
					h = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+176)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+200)), 0, 8))) = d
					*J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = d
					o = b + 224
					if u(o) < u(n) {
						b = o
						continue
					}
					break
					break
				}
			}
		}
		q = g + 1
		if q != 256 {
			g = q
			continue
		}
		break
		break
	}
	A = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4)))
	if r == A {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
		c = s
		for {
			e = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = e
			k = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+280)), 0, 8))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(c+272)), 0, 8))) = k
			*J(p.Add(a, base.MemoryEA(m, v(u(c+288)), 0, 8))) = e
			t = c + 320
			if u(t) < u(s+r*320) {
				c = t
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn64068(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, g, o, q, f, r, s, t i
	var e, h j
	c = Fn9012(m, 297496)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15053760
	*I(p.Add(a, u(c))) = 11572228
	*I(p.Add(a, v(u(c))+8)) = c + 297476
	d = c + 24
	n = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544424
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 211240, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 211244, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[57]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[58]))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[65]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[66]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[67]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[68]))), 0, 8))) = e
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = q
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = f
	*I(p.Add(a, u(d))) = 11543960
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296368, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296440, 4))) = f
	r = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297468, 8))) = h
	*B(p.Add(a, v(u(c))+v(k[69]))) = b(f)
	*B(p.Add(a, v(u(c))+v(k[70]))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[71]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[72]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[73]))), 0, 4))) = f
	*B(p.Add(a, v(u(c))+v(k[74]))) = b(base.B2i32(t == 16))
	return c
}
func Fn64103(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, n, g, o, q, f, r, s, t i
	var e, h j
	c = Fn9012(m, 297336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+4)) = 15054016
	*I(p.Add(a, u(c))) = 11572596
	*I(p.Add(a, v(u(c))+8)) = c + 297316
	d = c + 24
	n = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = 0
	*I(p.Add(a, u(d))) = 11544424
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 211240, 1))) = b(g)
	*I(p.Add(a, v(u(d))+24)) = 11544008
	e = 0
	*J(p.Add(a, v(u(d))+16)) = e
	*J(p.Add(a, v(u(d))+28)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 211244, 8))) = e
	*B(p.Add(a, v(u(d))+v(k[57]))) = b(g)
	*B(p.Add(a, v(u(d))+v(k[58]))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 214452, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 296064, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[64]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[65]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[66]))), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[67]))), 0, 4))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[68]))), 0, 8))) = e
	o = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
	*I(p.Add(a, v(u(d))+12)) = q
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296104, 4))) = f
	*I(p.Add(a, u(d))) = 11543960
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296208, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296280, 4))) = f
	r = *I(p.Add(a, v(u(c))+36))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 297308, 8))) = h
	*B(p.Add(a, v(u(c))+v(k[75]))) = b(f)
	*B(p.Add(a, v(u(c))+v(k[70]))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[76]))), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[77]))), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[78]))), 0, 4))) = f
	*B(p.Add(a, v(u(c))+v(k[74]))) = b(base.B2i32(t == 16))
	return c
}
func Fn64252(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, g, k, l, e, n, h, o, q, r, s, t, w i
	var x, f, y, z, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 708, 4)))
	*I(p.Add(a, v(u(l0))+704)) = b
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(j) <= u(b) {
		goto a
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>10)&4194300, i(18576192), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 4095
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(k) <= u(g) {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = l + g*704
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if n&3 != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 712, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		goto b
	}
	t = Fn64249(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto e
	}
b:
	x = *I(p.Add(a, v(u(l0))+704))
	f = x + 1
	*I(p.Add(a, v(u(l0))+704)) = f
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if !(u(y) <= u(f)) {
		c = f
		goto d
	}
a:
	A = *I(p.Add(a, v(u(l0))+704))
	*I(p.Add(a, v(u(l0))+704)) = A + 1
	return 137
e:
	z = *I(p.Add(a, v(u(l0))+704))
	*I(p.Add(a, v(u(l0))+708)) = z + 1
	return 0
c:
	return 0
}
func Fn64280(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, g, k, l, e, n, h, o, q, r, s, t, w i
	var x, f, y, z, A i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 948, 4)))
	*I(p.Add(a, v(u(l0))+944)) = b
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if u(j) <= u(b) {
		goto a
	}
	c = b
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(c)>>10)&4194300, i(18576192), 4)))))
	if d == 0 {
		goto a
	}
	g = c & 4095
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(k) <= u(g) {
		goto a
	}
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	e = l + g*704
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if n&3 != 2 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 952, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, h, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r == 0 {
		goto b
	}
	t = Fn64277(m, l0, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		goto e
	}
b:
	x = *I(p.Add(a, v(u(l0))+944))
	f = x + 1
	*I(p.Add(a, v(u(l0))+944)) = f
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18576052), 4)))))
	if !(u(y) <= u(f)) {
		c = f
		goto d
	}
a:
	A = *I(p.Add(a, v(u(l0))+944))
	*I(p.Add(a, v(u(l0))+944)) = A + 1
	return 137
e:
	z = *I(p.Add(a, v(u(l0))+944))
	*I(p.Add(a, v(u(l0))+948)) = z + 1
	return 0
c:
	return 0
}
func Fn64767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, an, e, y, z, k, l, o, g, V, A, t, C, ao, ap, aq i
	var D, ar, W, X, Y, Z, E, as, aa, F, n, c, f, at, d, ab i
	var ac, au, G, av, aw, K, ax, ad, w, L, ay, ae, af, ag, az, aA i
	var aB, aC, N, ah, O, aD, aE, P, ai, Q, q, aj, ak, r, s, x i
	var aF, al, am, R, S, aG, aH i
	var aI, T j
	U = 0
	an = m.G0
	e = an - 528
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = U
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 520, 4))) = y
	if y == U {
		goto g
	}
	base.MemoryFill(m, e+8, i(0), y)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4))) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 12, 4)))
	if u(z) <= u(l3) {
		am = l3
		goto h
	}
	k = l0
	l = l1
	o = l3
i:
	g = e + 8
	V = 4
	A = e + V
	t = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = t
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 512, 4)))
	if u(l) < u(C+V) {
		r = t
		goto a
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 516, 2))) = h(ao)
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 518, 2))) = h(ap)
	if C == 0 {
		goto j
	}
	base.MemoryCopy(m, g, k+4, C)
j:
	aq = *I(p.Add(a, v(u(g))+512))
	D = aq + 4
	ar = i(*H(p.Add(a, v(u(g))+516)))
	W = D + ar
	*I(p.Add(a, u(A))) = W
	if u(W) <= u(l) {
		goto k
	}
	X = 0
	*I(p.Add(a, u(A))) = X
	s = X
e:
	if s != 0 {
		R = o
		S = s
		goto f
	}
	x = *I(p.Add(a, v(u(e))+4))
	if u(l) <= u(x+-1) {
		R = o
		S = s
		goto f
	}
	aF = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = aF + x
	al = o + 1
	if z != al {
		k = k + x
		l = l - x
		o = al
		goto i
	}
	am = z
h:
	R = am
	S = 0
f:
	Fn64768(m, l5, R)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto l
	}
	m.G0 = e + 528
	return S
b:
	s = 1690
	goto e
a:
	s = r
	goto e
k:
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, v(u(l2))+4))
	if Y == Z {
		r = t
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	if E == 0 {
		r = t
		goto a
	}
	as = i(*H(p.Add(a, v(u(g))+518)))
	aa = 0
	F = aa
	n = l - D
	c = Y + 36
	f = k + D
m:
	at = *I(p.Add(a, u(l5)))
	d = at + E*o*24 + F*24
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))) = h(ab)
	ac = c + -31
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	if au != 1 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	G = 0
	*B(p.Add(a, v(u(d))+4)) = b(G)
	*I(p.Add(a, v(u(d))+8)) = G
	*H(p.Add(a, v(u(d))+2)) = h(G)
o:
	w = d + 2
	L = d + 8
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+-24)), 0, 4)))
	if 1 < u(ay) {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = f
	if ab&65535 != 8 {
		goto q
	}
	ae = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(ae)
	if u(ae) <= u(n) {
		goto r
	}
	goto b
s:
	r = ak
	goto a
t:
	ak = 0
	if c == Z {
		r = ak
		goto a
	}
	if u(aj) < u(E) {
		F = aj
		n = n - q
		c = c + 36
		f = f + q
		goto m
	}
	goto s
c:
	aj = F + 1
	goto t
n:
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-10)), 0, 2))))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+av)), 0, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = 0
	K = 0
	*I(p.Add(a, v(u(d))+8)) = K
	*H(p.Add(a, v(u(d))+2)) = h(K)
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-8)), 0, 2))))
	ad = i(u(aw)>>(uint(ax)%32)) & 1
	*B(p.Add(a, v(u(d))+4)) = b(ad)
	if ad != 0 {
		q = K
		goto c
	}
	goto o
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = T
	q = Q
	goto c
r:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	Q = 8
	T = aI
	goto d
p:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 1))))
	if aA != 0 {
		goto u
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-19)), 0, 1))))
	aC = i(*B(p.Add(a, u(ac))))
	if base.B2i32(as&2 != aa)&aB&(aC^1) == 0 {
		goto v
	}
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = f
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-16)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(N)
	if u(n) < u(N) {
		goto b
	}
	q = N
	goto c
q:
	af = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(af)
	if u(n) < u(af) {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-20)), 0, 1))))
	if az == 1 {
		Q = 4
		T = base.I64_extend_i32_u(ag)
		goto d
	}
	Q = 4
	T = base.I64_extend_i32_s(ag)
	goto d
v:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-18)), 0, 1))))
	if ah != 0 {
		goto w
	}
	O = 2
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = f + O
	if ah == 0 {
		goto y
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	P = aD
z:
	*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))) = h(P)
	ai = O + P&65535
	if u(n) < u(ai) {
		goto b
	}
	q = ai
	goto c
w:
	O = 1
	goto x
y:
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))))
	P = aE
	goto z
l:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	return 0
}
func Fn64823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, c, C, D, r, g, h, k, e, l, E, s, F, n, G, t i
	var H, K, y, L, j, f, o, N, w, O, q, P, x, Q, R, z i
	var T, U, V, d i
	A = m.G0
	c = A - 16
	m.G0 = c
	if l0 != 0 {
		r = l0
		goto d
	}
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+384)), 0, 4)))
	r = D
d:
	g = 1
	if l1 == 0 {
		d = g
		goto a
	}
	if l2 == 0 {
		d = g
		goto a
	}
	if l3 == 0 {
		d = g
		goto a
	}
	if l4 == 0 {
		d = g
		goto a
	}
	if l5 == 0 {
		d = g
		goto a
	}
	h = c + 4
	k = r + 3092
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if u(e) < u(l) {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	s = E - l
	if u(e) <= u(l+s+-1) {
		goto f
	}
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(F)
b:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = H
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = K
	y = 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if L != y {
		d = y
		goto a
	}
	j = c + 4
	f = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, u(k)))
	if u(f) < u(o) {
		goto g
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	w = N - o
	if u(f) <= u(o+w+-1) {
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(O)
c:
	Q = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = Q
	R = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = R
	z = 1
	T = i(*B(p.Add(a, v(u(c))+12)))
	if T != z {
		d = z
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1736, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4))) = V
	d = 0
a:
	m.G0 = c + 16
	return d
f:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(s) < u(n) {
		goto i
	}
	if u(e-l) <= u(s-n) {
		goto j
	}
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = 0
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(G)
	goto b
j:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))) = b(t)
	*I(p.Add(a, v(u(h))+4)) = n
	*I(p.Add(a, u(h))) = e + t
	*I(p.Add(a, u(l1))) = e + n + t
	goto b
h:
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if u(w) < u(q) {
		goto k
	}
	if u(f-o) <= u(w-q) {
		goto l
	}
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 8))) = 0
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))) = b(P)
	goto c
l:
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 1))) = b(x)
	*I(p.Add(a, v(u(j))+4)) = q
	*I(p.Add(a, u(j))) = f + x
	*I(p.Add(a, u(l1))) = f + q + x
	goto c
}
func Fn64942(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, k, e, f, l, g, n, b, o, c, q, r, s, t, w, x i
	var y, h i
	var z j
	_ = s
	d = m.G0
	k = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k+384)), 0, 4)))
	if e == 0 {
		goto c
	}
	f = 1
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9065, 1))))
	if l != f {
		goto c
	}
	g = 0
	Fn52178(m, 4167, g, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = f
d:
	return h
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	if c != 0 {
		goto f
	}
	Fn9058(m, b)
	a = m.M
g:
	return base.B2i32(c == 0)
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto e
b:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	if r == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
c:
	b = Fn52206(m, 4, 48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		return 1
	}
	c = Fn28615(m, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto i
j:
	m.G0 = d
	s = Fn9042(m, i(z))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn52473(m, 86181)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 1
	goto d
h:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	goto g
}
func Fn65074(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, k, l, n, o, q, r, s, t, w, e, x i
	var f i
	var y, z, A j
	_ = s
	g = m.G0
	b = g - 32
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = b + 32
	return f
b:
	h = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+384)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(d+-1) {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(b))+12)) = n
	o = Fn65069(m, c, 5, b+4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	e = o
f:
	f = e
	goto c
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	if r != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	s = Fn9042(m, i(A))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 1
	goto f
g:
	return 0
}
func Fn65083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, b, e, r, s, t, w, x, c, y, h, l, z, A i
	var B, C, D, n, E, d, o i
	var F j
	_ = B
	f = 0
	g = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18366144, 4)))
	if q == f {
		o = f
		goto c
	}
	b = 0
	e = 1
f:
	if u(l1) <= u(b) {
		goto g
	}
	r = 0
	s = *I(p.Add(a, k[79]))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+b<<2)), 0, 4)))
	w = Fn28588(m, s, t, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	b = b + 1
	e = e & w
	goto f
c:
	return o
a:
	o = d
	goto c
b:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = n
	goto a
d:
	A = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	if A == 0 {
		goto i
	}
	m.ExcPending = 1
	goto b
g:
	c = 0
	if e&1 != 0 {
		d = c
		goto a
	}
	y = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	if h == 0 {
		d = c
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 9232, 4)))
	if l == 0 {
		d = c
		goto a
	}
	Fn28592(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	n = c
	goto e
i:
	m.G0 = g
	B = Fn9042(m, i(F))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = 1
	goto e
h:
	return 0
}
func Fn65275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, k, l, b, c, w, x, n, y, o, q, z, A, r, C i
	var s, t, L, D, N, E, O, P, F, G, Q, H, R, J, K, d i
	var e, h, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == 0 {
		h = f
		j = g
		goto a
	}
	if l3 == 0 {
		h = f
		j = g
		goto a
	}
	k = f + l3
	l = g + l1
	b = f
	c = g
i:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u((w+127)&255) < 31 {
		goto j
	}
	x = 0
	if l-c < 2 {
		o = x
		goto b
	}
	if 29 <= u((w+32)&255) {
		o = x
		goto b
	}
k:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 63 <= u((n+-64)&255) {
		goto l
	}
	q = 2
d:
	if q == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u((z+127)&255) < 31 {
		goto m
	}
	A = 0
	if k-b < 2 {
		s = A
		goto c
	}
	if 29 <= u((z+32)&255) {
		s = A
		goto c
	}
n:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 63 <= u((r+-64)&255) {
		goto o
	}
	t = 2
f:
	if t == 0 {
		goto e
	}
	L = i(*B(p.Add(a, u(c))))
	D = 8
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	E = L<<(uint(D)%32) | N
	O = i(*B(p.Add(a, u(b))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	F = O<<(uint(D)%32) | P
	if E != F {
		goto p
	}
	G = 2
	d = b + G
	e = c + G
q:
	if u(l) <= u(e) {
		h = d
		j = e
		goto a
	}
	if u(d) < u(k) {
		b = d
		c = e
		goto i
	}
	h = d
	j = e
a:
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = h
	return 0
p:
	return E - F
e:
	Q = i(*B(p.Add(a, u(c))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 11687584, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 11687584, 1))))
	if H == J {
		goto r
	}
	return H - J
g:
	q = 0
	goto d
b:
	q = o
	goto d
j:
	if l-c < 2 {
		goto g
	}
	goto k
l:
	if -1 < base.I32_extend8_s(n) {
		goto g
	}
	if u(n&255) < 253 {
		goto s
	}
	y = 0
t:
	o = y
	goto b
s:
	y = 2
	goto t
h:
	t = 0
	goto f
c:
	t = s
	goto f
m:
	if k-b < 2 {
		goto h
	}
	goto n
o:
	if -1 < base.I32_extend8_s(r) {
		goto h
	}
	if u(r&255) < 253 {
		goto u
	}
	C = 0
v:
	s = C
	goto c
u:
	C = 2
	goto v
r:
	K = 1
	d = b + K
	e = c + K
	goto q
}
func Fn65318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, k, b, f, g, h, c, l, j i
	if !(u(l2) < u(l3)) {
		return -101
	}
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	e = d & 255
	if !(d < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
		return 1
	}
	if !(u(l2+2) <= u(l3)) {
		return -102
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	b = (e<<8 | k) & 32639
	f = b + -8481
	if 1335 < u(f) {
		goto b
	}
	c = f<<1 + 13175904
a:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	j = l & 65535
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = j
	if j != 0 {
		return 2
	}
c:
	return -2
b:
	g = b + -10017
	if !(590 < u(g)) {
		c = g<<1 + 13178576
		goto a
	}
	h = b + -12321
	if !(u(h) < 18270) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
		goto c
	}
	c = h<<1 + 13179760
	goto a
}
func Fn65406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, k, l, b, c, w, x, n, y, o, q, z, A, r, C i
	var s, t, L, D, N, E, O, P, F, G, Q, H, R, J, K, d i
	var e, h, j i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 == 0 {
		h = f
		j = g
		goto a
	}
	if l3 == 0 {
		h = f
		j = g
		goto a
	}
	k = f + l3
	l = g + l1
	b = f
	c = g
i:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u((w+127)&255) < 31 {
		goto j
	}
	x = 0
	if l-c < 2 {
		o = x
		goto b
	}
	if 29 <= u((w+32)&255) {
		o = x
		goto b
	}
k:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 63 <= u((n+-64)&255) {
		goto l
	}
	q = 2
d:
	if q == 0 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if u((z+127)&255) < 31 {
		goto m
	}
	A = 0
	if k-b < 2 {
		s = A
		goto c
	}
	if 29 <= u((z+32)&255) {
		s = A
		goto c
	}
n:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if 63 <= u((r+-64)&255) {
		goto o
	}
	t = 2
f:
	if t == 0 {
		goto e
	}
	L = i(*B(p.Add(a, u(c))))
	D = 8
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	E = L<<(uint(D)%32) | N
	O = i(*B(p.Add(a, u(b))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	F = O<<(uint(D)%32) | P
	if E != F {
		goto p
	}
	G = 2
	d = b + G
	e = c + G
q:
	if u(l) <= u(e) {
		h = d
		j = e
		goto a
	}
	if u(d) < u(k) {
		b = d
		c = e
		goto i
	}
	h = d
	j = e
a:
	*I(p.Add(a, u(l0))) = j
	*I(p.Add(a, u(l2))) = h
	return 0
p:
	return E - F
e:
	Q = i(*B(p.Add(a, u(c))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 13447056, 1))))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 13447056, 1))))
	if H == J {
		goto r
	}
	return H - J
g:
	q = 0
	goto d
b:
	q = o
	goto d
j:
	if l-c < 2 {
		goto g
	}
	goto k
l:
	if -1 < base.I32_extend8_s(n) {
		goto g
	}
	if u(n&255) < 253 {
		goto s
	}
	y = 0
t:
	o = y
	goto b
s:
	y = 2
	goto t
h:
	t = 0
	goto f
c:
	t = s
	goto f
m:
	if k-b < 2 {
		goto h
	}
	goto n
o:
	if -1 < base.I32_extend8_s(r) {
		goto h
	}
	if u(r&255) < 253 {
		goto u
	}
	C = 0
v:
	s = C
	goto c
u:
	C = 2
	goto v
r:
	K = 1
	d = b + K
	e = c + K
	goto q
}
func Fn65410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aa, o, D, e, E, ab, ac, ad, f, F, G, j, H, c, q, g i
	var s, J, K, L, l, N, O, P, ae, af, Q, t, w, x, R, d i
	var r, h, y, S, T, U, n, V, W, X, ag, ah, Y, z, A, C i
	var Z, ai, aj, ak i
	aa = m.G0
	o = aa - 80
	m.G0 = o
	if u(l2) < u(l4) {
		goto h
	}
	D = l4
i:
	if l5 != 0 {
		goto j
	}
	e = l2
k:
	E = l4 + e + 2
	if u(E) < 81 {
		f = o
		goto l
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 16063696, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	f = ac
l:
	if e == 0 {
		goto m
	}
	base.MemoryCopy(m, f, l1, e)
m:
	F = f + e
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(G)
	j = F + 1
	if l4 == G {
		goto n
	}
	base.MemoryCopy(m, j, l3, l4)
n:
	H = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l4)), 0, 1))) = b(H)
	if e == H {
		goto o
	}
	c = f
	q = 248
	g = e
p:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	J = base.I32_extend8_s(s)
	if -1 < J {
		goto q
	}
	K = s * 20
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 13725104, 4)))
	if L&16 != 0 {
		goto r
	}
	l = q
s:
	if g == 1 {
		goto a
	}
	if L&32 == 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if u(N+-207) < 4294967250 {
		goto a
	}
	*B(p.Add(a, v(u(c))+1)) = b(J)
	*B(p.Add(a, u(c))) = b(N)
	t = l
	w = g + -1
	x = c + 1
d:
	R = w + -1
	if R != 0 {
		c = x + 1
		q = t
		g = R
		goto p
	}
o:
	if l4 == 0 {
		goto t
	}
	d = j
	r = 248
	h = l4
u:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	S = base.I32_extend8_s(y)
	if -1 < S {
		goto v
	}
	T = y * 20
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 13725104, 4)))
	if U&16 != 0 {
		goto w
	}
	n = r
x:
	if h == 1 {
		goto b
	}
	if U&32 == 0 {
		goto b
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if u(V+-207) < 4294967250 {
		goto b
	}
	*B(p.Add(a, v(u(d))+1)) = b(S)
	*B(p.Add(a, u(d))) = b(V)
	z = n
	A = h + -1
	C = d + 1
e:
	Z = A + -1
	if Z != 0 {
		d = C + 1
		r = z
		h = Z
		goto u
	}
t:
	ai = Fn9471(m, f, j)
	a = m.M
	if f == o {
		goto y
	}
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 16063700, 4)))
	m.T0[aj].(func(*base.Module, i))(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
y:
	m.G0 = o + 80
	return ai
h:
	D = l2
	goto i
j:
	e = D
	goto k
c:
	return 0
f:
	t = Q
	w = g
	x = c
	goto d
q:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 13721744, 1))))
	*B(p.Add(a, u(c))) = b(af)
	Q = q + -8
	goto f
r:
	l = q + -8
	goto s
a:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(K+i(k[80]))), 4, 4)))
	if O < 9 {
		Q = l
		goto f
	}
	P = g + -1
	if P == 0 {
		goto z
	}
	base.MemoryCopy(m, c, c+1, P)
z:
	ae = l + O + -8
	*B(p.Add(a, base.MemoryEA(m, v(u(f+e+-1)), 0, 1))) = b(ae)
	t = l
	w = g
	x = c + -1
	goto d
g:
	z = Y
	A = h
	C = d
	goto e
v:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 13721744, 1))))
	*B(p.Add(a, u(d))) = b(ah)
	Y = r + -8
	goto g
w:
	n = r + -8
	goto x
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(k[80]))), 4, 4)))
	if W < 9 {
		Y = n
		goto g
	}
	X = h + -1
	if X == 0 {
		goto A
	}
	base.MemoryCopy(m, d, d+1, X)
A:
	ag = n + W + -8
	*B(p.Add(a, base.MemoryEA(m, v(u(j+l4+-1)), 0, 1))) = b(ag)
	z = n
	A = h
	C = d + -1
	goto e
}
func Fn65449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+61)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+68)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+68)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+68)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+68)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+61)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+61)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, e, r, g, d, h, j, s, k, t, l, w, n, x, y i
	var o, c i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 32, 4)))
	if f == 15995908 {
		c = l1
		goto a
	}
	if u(l1) < 7239 {
		c = l1
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 2))))
	if u(r) < u(l1) {
		c = l1
		goto a
	}
	g = *I(p.Add(a, v(u(e))+80))
	if g < 1 {
		c = l1
		goto a
	}
	d = e + 20
	h = g
d:
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 2))))
	if u(l1) < u(j) {
		goto b
	}
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if u(s) < u(l1) {
		goto b
	}
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	if e != 15995968 {
		goto c
	}
	if k&65535 != 0 {
		goto c
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 61, 1))))
	l = (t ^ -1) & 1
	*B(p.Add(a, v(u(l0))+61)) = b(l)
	if l != 0 {
		c = l1
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+52))
	n = 1
	*I(p.Add(a, v(u(l0))+52)) = w + n
	x = *I(p.Add(a, v(u(l0))+4))
	y = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+4)) = x - y<<(uint(n)%32)
	c = 64390
a:
	return c & 65535
e:
	c = l1
	goto a
b:
	o = h + -1
	if o != 0 {
		d = d + 8
		h = o
		goto d
	}
	goto e
c:
	c = l1 - j + k
	goto a
}
func Fn65947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, k, d, l, n, e, o, q, r, s, t, w, x i
	var c, y, z i
	var A j
	_ = q
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, u(l1)))
	if h != k {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, v(u(l0))+16))
	if d != l {
		goto a
	}
	if u(l4) < 9 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+4))
	if l3-n != d {
		goto a
	}
	e = 8
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2+e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+e)), 0, 4))) = o
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = A
	q = Fn65945(m, l0, l1, b, l3, l4, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = 0
	s = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = s
	t = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(l1))+4)) = t
	w = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = w - l4
	x = *I(p.Add(a, v(u(l0))+12))
	c = x + l4
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+16)) = c
a:
	y = Fn65945(m, l0, l1, l2, l3, l4, 0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b + 16
		return y
	}
b:
	return 0
}
func Fn66096(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, h, j, A, d, k, l, B, C, n, o, D, e, q, r i
	var E, F, s, t, G, f, w, g, x, H, J, y, b i
	c = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = 15
	if z&h != h {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = A + j<<2
	k = j + 1
b:
	l = k + -1
	if l < 1 {
		goto c
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	n = 63
	if C&n == n {
		d = d + -4
		k = l
		goto b
	}
	b = c
a:
	return b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = D + o<<2
	q = o + 1
d:
	r = q + -1
	if r < 1 {
		goto e
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	s = 15
	if F&s == s {
		e = e + -4
		q = r
		goto d
	}
	b = c
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	f = G + t<<2
	w = t + 1
f:
	g = w + -1
	x = base.B2i32(g < 1)
	if g < 1 {
		b = x
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	y = 7
	if J&y == y {
		f = f + -4
		w = g
		goto f
	}
	b = x
	goto a
}
func Fn66166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, A, c, l, d, n, o, f, q, g, C, D, h, E, r i
	var s, t, k, w, x, e, y, z j
	if u(l1) <= u(l0) {
		r = l0
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	c = l0
c:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = base.I64_extend_i32_u(l) & 255
	if -1 < l {
		o = c
		e = s
		goto b
	}
	d = c + 1
	t = s
	k = 7
d:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = (base.I64_extend_i32_u(n)&255+-1)<<(uint(k)%64) + t
	if 0 <= n {
		o = d
		e = w
		goto b
	}
	x = k + 7
	if x != 70 {
		d = d + 1
		t = w
		k = x
		goto d
	}
	return 0
a:
	return r
e:
	r = f
	goto a
b:
	f = o + 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if q != g {
		h = q
		goto f
	}
	Fn66156(m, b, g, g+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
	D = *I(p.Add(a, u(b)))
	h = D
f:
	*I(p.Add(a, u(b))) = h + 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	y = 1
	if A&1 != 0 {
		goto h
	}
	z = e
i:
	*J(p.Add(a, base.MemoryEA(m, v(u(E+h<<3)), 0, 8))) = z
	if u(f) < u(l1) {
		c = f
		goto c
	}
	goto e
g:
	return 0
h:
	z = j(v(e)>>(uint(y)%64)) ^ (0 - e&y)
	goto i
}
func Fn66274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, x, b, y, n, c, f, d, h, o, z, A, q, g, r, B i
	var C, k, s, D, E, F, G, H, t, K, L, N, O, P, e i
	var w j
	l = 0
	x = m.G0
	b = x - 112
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17636624, 4)))
	base.MemoryFill(m, b+40, i(0), i(44))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = n
	*J(p.Add(a, v(u(b))+92)) = 2147483648
	*I(p.Add(a, v(u(b))+88)) = y
	*I(p.Add(a, v(u(b))+84)) = 2147483647
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = w
	c = b + 20
	f = b + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = n
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if u(d) < 17 {
		goto e
	}
	*I(p.Add(a, v(u(c))+16)) = 16
	*I(p.Add(a, v(u(c))+8)) = b + 44
	h = *I(p.Add(a, u(f)))
	o = h + d + -16
	*I(p.Add(a, v(u(c))+4)) = o
	*I(p.Add(a, u(c))) = o
	z = *I(p.Add(a, v(u(c))+56))
	if z != 1 {
		k = h
		goto b
	}
	*I(p.Add(a, v(u(c))+56)) = 2
	s = h
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, l1, s, b+20)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F == 0 {
		e = l
		goto a
	}
	H = *I(p.Add(a, v(u(b))+80))
	if H != 0 {
		e = l
		goto a
	}
	t = 1
	if l2&2 != 0 {
		e = t
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 20, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if N != 0 {
		e = t
		goto a
	}
	Fn66275(m, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = b + 112
	return e
b:
	s = k
	goto f
e:
	if d == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	A = *I(p.Add(a, u(f)))
	base.MemoryCopy(m, b+44, A, d)
d:
	q = 0
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, v(u(c))+8)) = q
	g = b + 44
	r = g + d
	*I(p.Add(a, v(u(c))+4)) = r
	*I(p.Add(a, u(c))) = r
	B = *I(p.Add(a, v(u(c))+56))
	if B != 1 {
		k = g
		goto b
	}
	C = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+56)) = C - g
	k = g
	goto b
c:
	return 0
}
func Fn66312(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var f, g, z, A, C, h, k, c, D, r, s, l, t, d, E, F i
	var G, n, o, H, w, q i
	var e, x, y j
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	z = *I(p.Add(a, u(l2)))
	if u(g) < u(z) {
		h = g
		goto b
	}
	A = Fn66231(m, l2, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = A
b:
	if 128 <= u(f) {
		goto c
	}
	l = h
	t = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(t)
	d = l + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	E = *I(p.Add(a, u(l2)))
	if u(d) < u(E) {
		n = d
		goto e
	}
	F = Fn66231(m, l2, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
e:
	if 128 <= v(l1) {
		goto f
	}
	q = n
	y = l1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(y)
	*I(p.Add(a, v(u(l2))+48)) = q + 1
	return
a:
	return
c:
	k = h
	c = f
h:
	D = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(D)
	r = k + 1
	s = i(u(c) >> 7)
	if 16383 < u(c) {
		k = r
		c = s
		goto h
	}
	l = r
	t = s
	goto d
f:
	o = n
	e = l1
i:
	H = base.I32_wrap_i64(e) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(H)
	w = o + 1
	x = j(v(e) >> 7)
	if 16383 < v(e) {
		o = w
		e = x
		goto i
	}
	q = w
	y = x
	goto g
}
func Fn66313(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, y, z, A, h, j, c, C, q, r, k, s, d, D, E i
	var F, l, n, e, G, t, w, o, x i
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	y = *I(p.Add(a, u(l2)))
	if u(g) < u(y) {
		h = g
		goto b
	}
	z = Fn66231(m, l2, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = z
b:
	if 128 <= u(f) {
		goto c
	}
	k = h
	s = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(s)
	d = k + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	D = *I(p.Add(a, u(l2)))
	if u(d) < u(D) {
		l = d
		goto e
	}
	E = Fn66231(m, l2, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = E
e:
	if 128 <= u(l1) {
		goto f
	}
	o = l
	x = l1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(x)
	*I(p.Add(a, v(u(l2))+48)) = o + 1
	return
a:
	return
c:
	j = h
	c = f
h:
	C = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(C)
	q = j + 1
	r = i(u(c) >> 7)
	if 16383 < u(c) {
		j = q
		c = r
		goto h
	}
	k = q
	s = r
	goto d
f:
	n = l
	e = l1
i:
	G = e | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(G)
	t = n + 1
	w = i(u(e) >> 7)
	if 16383 < u(e) {
		n = t
		e = w
		goto i
	}
	o = t
	x = w
	goto g
}
func Fn66314(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var f, g, z, A, C, h, k, c, D, r, s, l, t, d, E, F i
	var G, n, o, H, w, q i
	var e, x, y j
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	z = *I(p.Add(a, u(l2)))
	if u(g) < u(z) {
		h = g
		goto b
	}
	A = Fn66231(m, l2, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = A
b:
	if 128 <= u(f) {
		goto c
	}
	l = h
	t = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(t)
	d = l + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	E = *I(p.Add(a, u(l2)))
	if u(d) < u(E) {
		n = d
		goto e
	}
	F = Fn66231(m, l2, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
e:
	if 128 <= v(l1) {
		goto f
	}
	q = n
	y = l1
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(y)
	*I(p.Add(a, v(u(l2))+48)) = q + 1
	return
a:
	return
c:
	k = h
	c = f
h:
	D = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(D)
	r = k + 1
	s = i(u(c) >> 7)
	if 16383 < u(c) {
		k = r
		c = s
		goto h
	}
	l = r
	t = s
	goto d
f:
	o = n
	e = l1
i:
	H = base.I32_wrap_i64(e) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(H)
	w = o + 1
	x = j(v(e) >> 7)
	if 16383 < v(e) {
		o = w
		e = x
		goto i
	}
	q = w
	y = x
	goto g
}
func Fn66388(m *base.Module, l0 int32) {
	a := m.M
	var b, q, e, r, f, g, h, d, s, t, w, x, y, c, z, k i
	var A, l, n, o, C, D i
	_, _, _, _ = q, r, z, A
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if u(b) < 6 {
		goto c
	}
	q = base.B2i32(u(b) < 187)
	if u(b) < 187 {
		goto d
	}
	e = 12
e:
	r = base.B2i32(u(b) < 67)
	if u(b) < 67 {
		goto f
	}
	f = e
g:
	if u(b) < 187 {
		goto h
	}
	g = -753664
i:
	if u(b) < 67 {
		goto j
	}
	h = g
k:
	Fn9018(m, l0, i(j(b<<(uint(f)%32))+j(h)))
	a = m.M
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != 5 {
		goto l
	}
	m.T0[d].(func(*base.Module, i))(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
d:
	e = 6
	goto e
f:
	f = 3
	goto g
h:
	g = -3712
	goto i
j:
	h = -16
	goto k
l:
	t = 4
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4)))))
	if w == t {
		goto m
	}
	x = 4
	y = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(x)))
	if y&-7 != 0 {
		goto b
	}
m:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	if u(c) < 6 {
		goto n
	}
	z = base.B2i32(u(c) < 187)
	if u(c) < 187 {
		goto o
	}
	k = 12
p:
	A = base.B2i32(u(c) < 67)
	if u(c) < 67 {
		goto q
	}
	l = k
r:
	if u(c) < 187 {
		goto s
	}
	n = -753664
t:
	if u(c) < 67 {
		goto u
	}
	o = n
v:
	Fn9018(m, d, i(j(c<<(uint(l)%32))+j(o)))
	a = m.M
b:
	Fn9018(m, l0, 20)
	a = m.M
	return
a:
	return
n:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	m.T0[C].(func(*base.Module, i))(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
o:
	k = 6
	goto p
q:
	l = 3
	goto r
s:
	n = -3712
	goto t
u:
	o = -16
	goto v
}
func Fn66417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, k, l, n, o, q i
	var c, d, e, f, g j
	h = m.G0
	b = h - 80
	m.G0 = b
	switch i(u(l0+127)>>7) + -1 {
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
	}
a:
	m.G0 = b + 80
	return
g:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = g
	*J(p.Add(a, v(u(b))+32)) = g
	Fn66429(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
f:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = f
	*J(p.Add(a, v(u(b))+24)) = f
	Fn66428(m, b+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
e:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*J(p.Add(a, v(u(b))+16)) = e
	Fn66427(m, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	goto a
d:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = d
	*J(p.Add(a, v(u(b))+8)) = d
	Fn66426(m, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
c:
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = c
	*J(p.Add(a, u(b))) = c
	Fn66425(m, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto a
	}
b:
	return
}
func Fn66431(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	a := m.M
	var G, c, k, r, H, d, K, s, L, t, l, N, w, O, P, Q i
	var x i
	var f, g, R, S, h, y, n, o, e, z, q, A, C, D, E, T j
	var F j
	G = m.G0
	c = G - 32
	m.G0 = c
	if base.B2i32(l0|l1 == 0) == 0 {
		f = l0
		g = l1
		for {
			k = 16
			r = c + k
			H = m.G0
			d = H - k
			m.G0 = d
			Fn9612(m, d, f, g, 10, 0, 0)
			a = m.M
			R = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
			S = *J(p.Add(a, u(d)))
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = S
			*J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = R
			m.G0 = d + k
			h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			n = 10
			o = 0
			e = 32
			z = j(v(h) >> (uint(e) % 64))
			q = 4294967295
			A = h & q
			C = n * A
			D = j(v(C)>>(uint(e)%64)) + n*z
			E = D&q + o*A
			*J(p.Add(a, v(u(c))+8)) = o*h + y*n + o*z + j(v(D)>>(uint(e)%64)) + j(v(E)>>(uint(e)%64))
			*J(p.Add(a, u(c))) = E<<(uint(e)%64) | C&q
			K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
			s = K + -1
			*I(p.Add(a, v(u(l2))+88)) = s
			T = *J(p.Add(a, u(c)))
			L = base.I32_wrap_i64(f-T) | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
			F = 0
			if g == F {
				t = base.B2i32(9 < v(f))
			} else {
				t = base.B2i32(g != F)
			}
			if t != 0 {
				f = h
				g = y
				continue
			}
			break
			break
		}
		l = *I(p.Add(a, v(u(l2))+88))
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
		w = l + -1
		*I(p.Add(a, v(u(l2))+88)) = w
		O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(N)
		P = *I(p.Add(a, v(u(l2))+88))
		Q = 46
		*B(p.Add(a, base.MemoryEA(m, v(u(P)), 1, 1))) = b(Q)
		x = O - l
	} else {
		x = 0
	}
	m.G0 = c + 32
	return x
}
func Fn66448(m *base.Module, l0 int32, l1 int32) {
	var C u
	a := m.M
	var av, q, aw, ax, ay, az, r, aA, Q, e, R, c, f, aB, S, T i
	var D, V, E, g, F, W, X, Y, Z, t, w, x, G, aa, aC, ab i
	var h, aD, H, ac, ad, ae, aE, aF, af, aG, aH, s, aI, ag, k, ah i
	var d, l, aJ, ai, aj, K, ak, L, n, N, al, am, an, ao, y, z i
	var A, O, ap, aK, aq, o, aL, P, ar, as, at, aM, aN, au, aO, aP i
	var aQ, aR i
	var aS j
	av = m.G0
	q = av - 16
	m.G0 = q
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4)))))
	if aw != 1 {
		goto k
	}
l:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	ay = Fn66462(m, aS)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto m
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if r&77 != 4 {
		goto f
	}
	aA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(r), base.Ui32(r|72)))
	if aA != r {
		goto f
	}
	Q = 0
	e = r & -256
	if e == Q {
		h = Q
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if R != l1 {
		goto n
	}
	aa = e
o:
	aC = Fn66447(m, e, aa)
	a = m.M
	ab = 0
	*I(p.Add(a, u(l1))) = ab
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), u(ab))
	h = aC
b:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	aD = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	ac = H & 18
	if h == aD {
		ae = ac
		goto p
	}
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))) = b(ad)
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 4))) = ad
	ae = ac | (h | 4)
p:
	aE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(H), base.Ui32(ae)))
	if aE != H {
		goto b
	}
f:
	aF = *I(p.Add(a, u(l1)))
	if aF == 0 {
		goto q
	}
	af = 0
r:
	aG = Fn66440(m, af, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if s&77 != 4 {
		goto g
	}
	aI = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(s), base.Ui32(s|72)))
	if aI != s {
		goto g
	}
	ag = 0
	k = s & -256
	if k == ag {
		o = ag
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ah != l1 {
		goto s
	}
	ap = k
t:
	aK = Fn66447(m, k, ap)
	a = m.M
	aq = 0
	*I(p.Add(a, u(l1))) = aq
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), u(aq))
	o = aK
c:
	C++
	if C&16383 == 0 {
		base.SpinRelax()
	}
	aL = 0
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	ar = P & 18
	if o == aL {
		at = ar
		goto u
	}
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))) = b(as)
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4))) = as
	at = ar | (o | 4)
u:
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(P), base.Ui32(at)))
	if aM != P {
		goto c
	}
g:
	aN = *I(p.Add(a, u(l1)))
	if aN != 0 {
		af = aG
		goto r
	}
q:
	au = *I(p.Add(a, v(u(l1))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 8))) = -1
	*I(p.Add(a, v(u(au))+4)) = 0
m:
	aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4)))))
	if aO == 1 {
		goto l
	}
k:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if aP != 0 {
		goto h
	}
	aQ = i(*B(p.Add(a, v(u(l1))+12)))
	if aQ != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = 433641
	*I(p.Add(a, u(q))) = 117942
	Fn66502(m, 3, 503593, 1160, 195844, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
n:
	c = R
v:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aB = Fn66446(m, l1, c)
	a = m.M
	if aB != 0 {
		goto w
	}
	if f == 0 {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if S != 0 {
		goto x
	}
	t = f
	w = f
d:
	*I(p.Add(a, v(u(c))+4)) = t
	x = w
y:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if x == e {
		goto z
	}
	if G != l1 {
		c = G
		goto v
	}
z:
	if G != l1 {
		h = e
		goto b
	}
	aa = x
	goto o
i:
	x = c
	goto y
w:
	if f != l1 {
		goto i
	}
	X = *I(p.Add(a, v(u(l1))+4))
	if X != 0 {
		t = X
		w = c
		goto d
	}
	Y = *I(p.Add(a, u(c)))
	if Y == l1 {
		goto A
	}
	Z = Y
B:
	t = Z
	w = c
	goto d
x:
	D = f
	E = c
	F = S
	T = D
	V = E
	g = F
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = g
	W = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if W != 0 {
		D = g
		E = T
		F = W
		T = D
		V = E
		g = F
		goto C
	}
	t = g
	w = g
	goto d
A:
	Z = 0
	goto B
s:
	d = ah
D:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aJ = Fn66446(m, l1, d)
	a = m.M
	if aJ != 0 {
		goto E
	}
	if l == 0 {
		goto j
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if ai != 0 {
		goto F
	}
	y = l
	z = l
e:
	*I(p.Add(a, v(u(d))+4)) = y
	A = z
G:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if A == k {
		goto H
	}
	if O != l1 {
		d = O
		goto D
	}
H:
	if O != l1 {
		o = k
		goto c
	}
	ap = A
	goto t
j:
	A = d
	goto G
E:
	if l != l1 {
		goto j
	}
	am = *I(p.Add(a, v(u(l1))+4))
	if am != 0 {
		y = am
		z = d
		goto e
	}
	an = *I(p.Add(a, u(d)))
	if an == l1 {
		goto I
	}
	ao = an
J:
	y = ao
	z = d
	goto e
F:
	K = l
	L = d
	N = ai
	aj = K
	ak = L
	n = N
K:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4))) = n
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if al != 0 {
		K = n
		L = aj
		N = al
		aj = K
		ak = L
		n = N
		goto K
	}
	y = n
	z = n
	goto e
I:
	ao = 0
	goto J
h:
	*I(p.Add(a, v(u(l1))+24)) = 0
	m.G0 = q + 16
	return
}
func Fn66480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, k, l, n, d, f, o, q, g, h, r, j, s, b, t i
	var x, y, z, w i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c < 1 {
		goto a
	}
	e = c
	k = l0
b:
	l = e + -1
	n = l << 2
	d = k
c:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+n)), 20, 4)))
	if f == 0 {
		goto d
	}
	if u(f) < u(l1) {
		d = f
		goto c
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 4))) = d
	if 1 < u(e) {
		e = l
		k = d
		goto b
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if o <= c {
		j = o
		goto e
	}
	q = c
	g = l2 + c<<2
f:
	h = q + 1
	*I(p.Add(a, v(u(l0))+16)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l0
	r = *I(p.Add(a, v(u(l1))+16))
	if h < r {
		q = h
		g = g + 4
		goto f
	}
	j = r
e:
	if j == 0 {
		goto g
	}
	s = j
	b = 20
h:
	t = l2 + b + -20
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))) = y
	z = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(z+b)), 0, 4))) = l1
	w = s + -1
	if w != 0 {
		s = w
		b = b + 4
		goto h
	}
g:
	return
}
