package p208

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p207"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, E, b, n, o, F, f, G, H, e, K, L, N, O, P, Q i
	var q, R, S, r, s, T, U, V, t, w, W, x, y, z, A, c i
	var B, h, X, Y, Z, aa, C, ab, ac, k, D, ad, ae, af, ag, l i
	var ah, ai, d i
	var aj j
	_, _ = G, L
	g = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l3
	*I(p.Add(a, v(u(b))+72)) = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l0 == g {
		f = g
		goto d
	}
	o = Fn3257(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto d
	}
	d = 0
b:
	m.G0 = b + 80
	return d
d:
	G = Fn2576(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = Fn1085(m, 0, l2, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn2578(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
	x = 500248
	y = f
g:
	*I(p.Add(a, u(l2))) = n
	if l1 != 0 {
		goto h
	}
	c = b + 72
	B = 0
i:
	h = Fn2407(m, c, 831768, x, y, 135, l4, l5)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l1 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = B
j:
	if h == 0 {
		goto c
	}
	Y = Fn2340(m, h, l2, b+76)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2384(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if C == 0 {
		goto c
	}
	ab = Fn2967(m, C, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto c
	}
	k = *I(p.Add(a, u(c)))
	if l1 == 0 {
		d = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = k
	d = k
	goto b
a:
	return 0
e:
	*I(p.Add(a, u(l2))) = n
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 524138, 61, 235273)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 13, 203, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn1088(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l
	goto b
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = Fn1017(m, b, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	aj = *J(p.Add(a, u(b)))
	if 1 < v(aj) {
		goto e
	}
	if f != 0 {
		w = f
		goto k
	}
	q = b + 12
	if q == 0 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = S
l:
	r = b + 16
	s = 0
	T = *I(p.Add(a, v(u(b))+12))
	U = Fn4148(m, r, 50, T, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
	t = s
n:
	w = t
k:
	Fn1088(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 256934
	y = w
	goto g
m:
	t = r
	goto n
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z != 0 {
		goto o
	}
	A = b + 72
p:
	c = A
	B = z
	goto i
o:
	A = l1
	goto p
c:
	D = 0
	if c == l1 {
		d = D
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn3229(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	d = D
	goto b
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, B, f, T, U, V, W, l, C, n, o, q, X, D, Y, E i
	var b, d, e, h, g, r, s, F, c, G, H, Z, J, j, aa, k i
	var t, ab, w, K, ac, ad, x, L, ae, N, af, y, O, P, Q, z i
	var A, ag, ah, R i
	Fn1421(m, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	B = 0
	f = Fn1423(m, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if f == 0 {
		x = B
		goto b
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	V = Fn1370(m, f, U<<1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		x = B
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+4))
	C = -4
	n = l
	o = l<<2 + C
	q = l<<3 + C
e:
	if n < 1 {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	D = X + q
	Y = *I(p.Add(a, u(l1)))
	E = Y + o
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	d = 16
	e = 1
	h = 64
	g = 4
	r = 24
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = i(u(b)>>14)&d | i(u(b)>>(uint(d)%32))&e | i(u(b)>>13)&h | i(u(b)>>15)&g | (i(u(b)>>22)&d|i(u(b)>>(uint(r)%32))&e|i(u(b)>>21)&h|i(u(b)>>23)&g)<<(uint(d)%32) | (i(u(b)>>26)&d|i(u(b)>>28)&e|i(u(b)>>25)&h|i(u(b)>>27)&g)<<(uint(r)%32) | (i(u(b)>>18)&d|i(u(b)>>20)&e|i(u(b)>>17)&h|i(u(b)>>19)&g)<<(uint(s)%32)
	F = -4
	c = *I(p.Add(a, u(E)))
	G = 2
	H = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(D+F)), 0, 4))) = c<<(uint(G)%32)&d | c&e | c<<(uint(H)%32)&h | c<<(uint(e)%32)&g | (i(u(c)>>6)&d|i(u(c)>>(uint(s)%32))&e|i(u(c)>>5)&h|i(u(c)>>7)&g)<<(uint(d)%32) | (i(u(c)>>10)&d|i(u(c)>>12)&e|i(u(c)>>9)&h|i(u(c)>>11)&g)<<(uint(r)%32) | (i(u(c)>>(uint(G)%32))&d|i(u(c)>>(uint(g)%32))&e|i(u(c)>>(uint(e)%32))&h|i(u(c)>>(uint(H)%32))&g)<<(uint(s)%32)
	n = n + -1
	o = o + F
	q = q + -8
	goto e
a:
	return 0
b:
	if l3 == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4)))
	if L == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l3))+36)) = L + -1
h:
	return x
f:
	Z = *I(p.Add(a, v(u(l1))+4))
	J = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = Z << (uint(J) % 32)
	j = *I(p.Add(a, v(u(f))+4))
	if j < J {
		K = j
		goto i
	}
	aa = *I(p.Add(a, u(f)))
	k = j
	t = j<<2 + aa + -4
j:
	if 1 <= k {
		goto k
	}
	w = 0
l:
	*I(p.Add(a, v(u(f))+4)) = w
	K = w
i:
	if K != 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = 0
m:
	ac = Fn1939(m, l0, f, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	x = ac
	goto b
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ab != 0 {
		w = k
		goto l
	}
	k = k + -1
	t = t + -4
	goto j
c:
	goto h
g:
	ae = *I(p.Add(a, v(u(l3))+24))
	N = ae + -1
	*I(p.Add(a, v(u(l3))+24)) = N
	af = *I(p.Add(a, v(u(l3))+20))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(af+N<<2)), 0, 4)))
	O = *I(p.Add(a, v(u(l3))+32))
	if u(O) <= u(y) {
		goto d
	}
	P = *I(p.Add(a, v(u(l3))+12))
	Q = y - O
	*I(p.Add(a, v(u(l3))+12)) = P + Q
	z = Q
	A = (P + -1) & 15
n:
	if z == 0 {
		goto d
	}
	if A != 0 {
		goto o
	}
	ag = *I(p.Add(a, v(u(l3))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 320, 4)))
	*I(p.Add(a, v(u(l3))+4)) = ah
	R = 15
p:
	z = z + 1
	A = R
	goto n
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4))) = 0
	*I(p.Add(a, v(u(l3))+32)) = y
	goto c
o:
	R = A + -1
	goto p
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, b, l, n, e, o, q, f, r, c, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var g, Q, R, S, T, V, h, W, X, Y, Z i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if l2 != 0 {
		goto e
	}
	d = 0
f:
	b = Fn3731(m, 60, 527519, 42)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	n = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), u(n))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	e = Fn3507(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	if e == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	q = *I(p.Add(a, v(u(l1))+4))
	f = Fn4404(m, d, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	if f == 0 {
		goto c
	}
	c = j
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch s {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	default:
	case 10:
		goto o
	case 11:
		goto p
	case 20:
		goto q
	}
a:
	c = c + 8
	goto g
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	d = k
	goto f
d:
	return 0
b:
	return 0
c:
	Fn2364(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto d
h:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	g = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if base.B2i32(P == g)^base.B2i32(Q == g) != 0 {
		goto r
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if R != 0 {
		goto s
	}
r:
	Fn2364(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	Fn2573(m, 527519, 280, 300452)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	h = 0
	Fn2574(m, 60, 786696, h, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	return 0
q:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+56)) = O
	goto a
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+52)) = L
	goto a
o:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+48)) = J
	goto a
n:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+44)) = G
	goto a
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = E
	goto a
l:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+36)) = C
	goto a
k:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+32)) = A
	goto a
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = y
	goto a
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+24)) = w
	goto a
s:
	if l2 == 0 {
		goto t
	}
	X = Fn3937(m, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		goto c
	}
t:
	*I(p.Add(a, u(b))) = l2
	return b
}
func Fn4729(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, S, h, b, T, o, g, U, C, D, E, j, c, q, r, F i
	var V, s, W, X, Y, G, H, Z, aa, ab, k, ac, ad, t, ae, J i
	var af, ag, ah, K, ai, aj, w, ak, L, al, am, an, N, ao, ap, x i
	var aq, O, ar, l, as, d, at, au, av, aw, P, ax, ay, az, aA, y i
	var aB, aC, z, aD, A, aE, aF, aG, Q, aH, aI, R, aJ, e, aK, aL i
	var f i
	_ = V
	n = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == n {
		f = n
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if T == 0 {
		f = n
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = o + -1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if U&4 == 0 {
		goto g
	}
	C = *I(p.Add(a, v(u(b))+8))
	D = 0
	if D < C {
		goto h
	}
	E = D
i:
	j = 0
	c = j
	q = j
	r = j
	F = j
j:
	if E == c {
		goto k
	}
	V = base.B2i32(g == c)
	if g == c {
		goto l
	}
	s = F
m:
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+q)), 0, 4)))
	Y = Fn1357(m, X)
	a = m.M
	if g == c {
		goto n
	}
	G = 0
o:
	c = c + 1
	q = q + 4
	r = (s^-1)&32 + r + G
	F = s
	goto j
b:
	m.G0 = h + 16
	return f
p:
	J = *I(p.Add(a, v(u(l0))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if 1 <= af {
		goto q
	}
	K = 0
r:
	if K != 0 {
		goto s
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn2573(m, 526757, 309, 499818)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 174, w, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = w
	goto b
d:
	if k < 16385 {
		goto p
	}
	Fn2571(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn2573(m, 526757, 294, 499818)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 105, t, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = t
	goto b
g:
	if o != 0 {
		goto t
	}
	k = 0
	goto d
h:
	E = C
	goto i
k:
	if o != 0 {
		goto u
	}
	H = 0
v:
	k = H
	goto d
l:
	s = -1
	goto m
n:
	G = Y
	goto o
u:
	H = r
	goto v
t:
	Z = *I(p.Add(a, u(b)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+g<<2)), 0, 4)))
	ab = Fn1357(m, aa)
	a = m.M
	k = ab + g<<5
	goto d
a:
	return 0
s:
	L = *I(p.Add(a, v(u(l0))+24))
	al = Fn1406(m, L)
	a = m.M
	if al != 0 {
		goto w
	}
	N = 0
x:
	if N != 0 {
		goto y
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 526757, 314, 499818)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 4, 178, x, x)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = x
	goto b
q:
	ag = *I(p.Add(a, u(J)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	K = ah & 1
	goto r
y:
	O = 0
	ar = *I(p.Add(a, v(u(l0))+4))
	l = Fn1416(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	d = Fn1365(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l == 0 {
		e = O
		goto c
	}
	if d == 0 {
		e = O
		goto c
	}
	au = *I(p.Add(a, v(u(l0))+20))
	av = Fn1454(m, d, au, 9394056, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto z
	}
	P = 0
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if ax != 1 {
		y = P
		goto e
	}
	ay = *I(p.Add(a, u(d)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	if az != 1 {
		y = P
		goto e
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	y = base.B2i32(aA == 0)
e:
	if y != 0 {
		goto A
	}
z:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 526757, 329, 499818)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 4, 174, z, z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = z
c:
	Fn1363(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn1420(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = e
	goto b
w:
	am = Fn1356(m)
	a = m.M
	an = Fn1390(m, L, am)
	a = m.M
	N = base.B2i32(0 < an)
	goto x
A:
	A = 1
	aE = *I(p.Add(a, v(u(l0))+20))
	aF = Fn1687(m, aE, 5, l, 0, A, h+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 1 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if Q == 2 {
		e = A
		goto c
	}
	if 511 < k {
		goto f
	}
	if Q == 1 {
		e = A
		goto c
	}
f:
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 526757, 340, 499818)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 4, 174, R, R)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn5068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, T, c, r, l, s, j, U, V, t, W, w, x, y, z, A i
	var C, D, X, Y, Z, aa, ab, ac, n, o, k, ad, ae, E, af, F i
	var G, H, J, K, L, N, f, ag, O, ah, d, P, Q, ai, aj, ak i
	var al, q, am, an, ao, ap, g, R, aq, ar, S, as, at, au, av, aw i
	var ax, e i
	_, _, _, _, _, _ = ab, ak, am, ao, as, aw
	h = 0
	T = m.G0
	c = T - 80
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if r < h {
		e = h
		goto a
	}
	switch l1 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	g = 0
	R = r
i:
	if R <= g {
		goto j
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+g)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = ar
	if g != 0 {
		goto k
	}
	S = 9359917
l:
	*I(p.Add(a, u(c))) = S
	as = Fn1302(m, l0, 39982, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, u(l3)))
	g = g + 1
	R = au
	goto i
a:
	m.G0 = c + 80
	return e
c:
	e = 1
	goto a
h:
	n = 16
	o = c + 64
	k = *I(p.Add(a, u(l3)))
	if u(n) < u(k) {
		N = 0
		goto m
	}
	if k == 0 {
		goto d
	}
	if k == 0 {
		goto n
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	base.MemoryCopy(m, o, ad, k)
n:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	E = ae & 7
	if E == 0 {
		goto d
	}
	af = *I(p.Add(a, u(l3)))
	F = o + af + -1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	H = 8 - E
	if l2 != 0 {
		goto o
	}
	J = G & (i(-256) >> (uint(H) % 32))
p:
	*B(p.Add(a, u(F))) = b(J)
d:
	K = *I(p.Add(a, u(l3)))
	L = n - K
	if L == 0 {
		goto q
	}
	base.MemoryFill(m, o+K, l2, L)
q:
	N = 1
m:
	if N == 0 {
		e = h
		goto a
	}
	f = n
r:
	if f == 0 {
		goto e
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+64+f+-1)), 0, 1))))
	if ag != 0 {
		goto e
	}
	O = f + -2
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(O+(c+64))), 0, 1))))
	if ah == 0 {
		f = O
		goto r
	}
e:
	d = 0
s:
	if u(f) <= u(d) {
		goto t
	}
	if u(d) < 14 {
		goto u
	}
	P = 9359917
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = P
	Q = c + 64 + d
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+1)), 0, 1))))
	*I(p.Add(a, v(u(c))+48)) = ai<<8 | aj
	ak = Fn1302(m, l0, 172540, c+48)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = d + 2
	goto s
g:
	l = c + 64
	s = 4
	j = *I(p.Add(a, u(l3)))
	if u(s) < u(j) {
		D = 0
		goto w
	}
	if j == 0 {
		goto f
	}
	if j == 0 {
		goto x
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	base.MemoryCopy(m, l, U, j)
x:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	t = V & 7
	if t == 0 {
		goto f
	}
	W = *I(p.Add(a, u(l3)))
	w = l + W + -1
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	y = 8 - t
	if l2 != 0 {
		goto y
	}
	z = x & (i(-256) >> (uint(y) % 32))
z:
	*B(p.Add(a, u(w))) = b(z)
f:
	A = *I(p.Add(a, u(l3)))
	C = s - A
	if C == 0 {
		goto A
	}
	base.MemoryFill(m, l+A, l2, C)
A:
	D = 1
w:
	if D == 0 {
		e = h
		goto a
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	*I(p.Add(a, v(u(c))+32)) = X
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 65, 1))))
	*I(p.Add(a, v(u(c))+36)) = Y
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 66, 1))))
	*I(p.Add(a, v(u(c))+40)) = Z
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	*I(p.Add(a, v(u(c))+44)) = aa
	ab = Fn1302(m, l0, 494107, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
y:
	z = x | i(base.Ui32(i(255))>>(uint(y)%32))
	goto z
b:
	return 0
o:
	J = G | i(base.Ui32(i(255))>>(uint(H)%32))
	goto p
t:
	q = 1
	if 15 < u(d) {
		e = q
		goto a
	}
	am = Fn1278(m, l0, 1028868)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if d != 0 {
		e = q
		goto a
	}
	ao = Fn1278(m, l0, 1028868)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	e = q
	goto a
u:
	P = 1028868
	goto v
j:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = av & 7
	aw = Fn1302(m, l0, 568699, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto c
k:
	S = 1028868
	goto l
}
func Fn5174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, c, z, A, h, ao, J, ap, aq, ar, as, K, L, at, U, N i
	var au, b, C, d, av, aw, V, W, o, ax, q, X, r, ay, s, Y i
	var Z, t, az, w, aa, ab, ac, x, aA, ad, g, e, f, aB, D, O i
	var aC, ae, af, ag, P, Q, E, j, k, F, ah, aD, ai, aj, R, ak i
	var l, n, S, G, al, aE, y, aF, aG, am, aH, aI, H, T i
	_ = av
	an = m.G0
	c = an - 32
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 0
	*I(p.Add(a, v(u(c))+16)) = 22
	*I(p.Add(a, v(u(c))+4)) = 2
	*I(p.Add(a, v(u(c))+8)) = c + 12
	A = -1
f:
	h = Fn5549(m, z, 13, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if h != -1 {
		goto m
	}
	H = 0
g:
	m.G0 = c + 32
	return H
n:
	H = am
	goto g
m:
	if z != 0 {
		goto o
	}
	L = 0
p:
	if L != 0 {
		goto q
	}
	U = 0
r:
	N = Fn4280(m, c+28, U)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= N {
		goto s
	}
	H = 17
	goto g
b:
	return 0
s:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	C = N
	d = N + -1
t:
	av = base.B2i32(d == -1)
	if d == -1 {
		goto i
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 1))))
	if aw != 0 {
		goto i
	}
	V = -1
	C = C + V
	d = d + V
	goto t
o:
	J = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aq = Fn4797(m, ap)
	a = m.M
	if h < J {
		K = J
		goto j
	}
	if aq <= h {
		K = J
		goto j
	}
	ar = *I(p.Add(a, u(z)))
	as = Fn4798(m, ar, h)
	a = m.M
	K = as
j:
	L = K
	goto p
q:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	U = at
	goto r
i:
	W = 0
	o = d + 1
	if b&3 == W {
		goto k
	}
	if o == 0 {
		goto k
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if ax != 0 {
		goto u
	}
	j = b
	k = o
d:
	F = j
	ah = k
v:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if aD != 0 {
		goto w
	}
	aj = F
x:
	if aj != 0 {
		goto y
	}
	R = 0
	if R < C {
		goto z
	}
	ak = R
A:
	l = R
	n = 0
B:
	if ak == l {
		goto C
	}
	S = b + l
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if u((G&223+-65)&255) < 26 {
		y = n
		goto e
	}
	if G == 95 {
		y = n
		goto e
	}
	if u((G+-48)&255) < 10 {
		y = n
		goto e
	}
	if l == 0 {
		goto c
	}
	if d <= l {
		goto c
	}
	switch G + -45 {
	case 0:
		y = n
		goto e
	case 1:
		goto D
	default:
	}
c:
	Fn3734(m, b, 523480, 430)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	A = h
	goto f
E:
	if d == -1 {
		A = h
		goto f
	}
	*I(p.Add(a, v(u(c))+20)) = b
	*I(p.Add(a, v(u(c))+12)) = o
	am = Fn5171(m, c+4, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn3734(m, b, 523480, 472)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if am == 0 {
		A = h
		goto f
	}
	goto n
y:
	Fn3734(m, b, 523480, 382)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	H = 53
	goto g
h:
	aj = 0
	goto x
a:
	if g == 0 {
		goto h
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aB == 0 {
		Q = e
		E = f
		goto l
	}
	if u(f) < 4 {
		Q = e
		E = f
		goto l
	}
	D = e
	O = f
F:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ae = aC ^ 0
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		j = D
		k = O
		goto d
	}
	ag = D + 4
	P = O + -4
	if 3 < u(P) {
		D = ag
		O = P
		goto F
	}
	Q = ag
	E = P
l:
	if E == 0 {
		goto h
	}
	j = Q
	k = E
	goto d
k:
	g = base.B2i32(o != W)
	e = b
	f = o
	goto a
u:
	T = 0
	q = d + T
	X = base.B2i32(q != T)
	r = b + 1
	if r&3 == T {
		g = X
		e = r
		f = q
		goto a
	}
	if q == 0 {
		g = X
		e = r
		f = q
		goto a
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if ay == 0 {
		j = r
		k = q
		goto d
	}
	s = d + -1
	Y = 0
	Z = base.B2i32(s != Y)
	t = b + 2
	if t&3 == Y {
		g = Z
		e = t
		f = s
		goto a
	}
	if s == 0 {
		g = Z
		e = t
		f = s
		goto a
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if az == 0 {
		j = t
		k = s
		goto d
	}
	w = d + -2
	aa = 0
	ab = base.B2i32(w != aa)
	ac = 3
	x = b + ac
	if x&ac == aa {
		g = ab
		e = x
		f = w
		goto a
	}
	if w == 0 {
		g = ab
		e = x
		f = w
		goto a
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if aA == 0 {
		j = x
		k = w
		goto d
	}
	ad = d + -3
	g = base.B2i32(ad != 0)
	e = b + 4
	f = ad
	goto a
w:
	ai = ah + -1
	if ai != 0 {
		F = F + 1
		ah = ai
		goto v
	}
	goto h
z:
	ak = C
	goto A
C:
	if n != 0 {
		goto E
	}
	goto c
e:
	l = l + 1
	n = y
	goto B
D:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+1)), 0, 1))))
	if al == 46 {
		goto c
	}
	if al == 45 {
		goto c
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(S+-1)), 0, 1))))
	if aE&255 == 45 {
		goto c
	}
	y = 1
	goto e
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, c, Q, aj, n, ak, R, d, S, T, al, am, g, r, F, G i
	var V, an, h, s, H, o, W, X, K, ao, k, t, L, Y, Z, ap i
	var l, w, N, q, aa, aq, ar, as, ab, at, au, av, aw, ax, ay, az i
	var aA, aB, ac, ad, aC, aD, ae i
	var O, af, aE, e, x, ag, f, y, z, A, C, D, E, ah, P, aF j
	var aG j
	ai = m.G0
	c = ai - 80
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 1))))
	aj = Q & 251
	*B(p.Add(a, v(u(l0))+408)) = b(aj)
	if Q&40 == 8 {
		ae = 0
		goto a
	}
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = O
	af = 3
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = base.I64_extend_i32_u(l3) << (uint(af) % 64)
	aE = j(*U(p.Add(a, v(u(l0))+20)))
	*J(p.Add(a, v(u(c))+64)) = aE << (uint(af) % 64)
	n = l0 + 152
	ak = m.G0
	R = 16
	d = ak - R
	m.G0 = d
	Fn5849(m, d, l0+92)
	a = m.M
	e = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	x = 56
	ag = j(v(e) >> (uint(x) % 64))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	y = 65280
	z = 40
	A = 16711680
	C = 24
	D = 4278190080
	E = 8
	ah = f<<(uint(x)%64) | f&y<<(uint(z)%64) | (f&A<<(uint(C)%64) | f&D<<(uint(E)%64)) | (j(v(f)>>(uint(E)%64))&D | j(v(f)>>(uint(C)%64))&A | (j(v(f)>>(uint(z)%64))&y | j(v(f)>>(uint(x)%64))))
	P = 1
	*J(p.Add(a, v(u(d))+8)) = ag<<63 | j(v(ah)>>(uint(P)%64))
	*J(p.Add(a, u(d))) = (O-ah&P)&-2233785415175766016 ^ j(v(e<<(uint(x)%64)|e&y<<(uint(z)%64)|(e&A<<(uint(C)%64)|e&D<<(uint(E)%64))|(j(v(e)>>(uint(E)%64))&D|j(v(e)>>(uint(C)%64))&A|(j(v(e)>>(uint(z)%64))&y|ag)))>>(uint(P)%64))
	Fn4078(m, n, d)
	a = m.M
	m.G0 = d + R
	S = *I(p.Add(a, v(u(l0))+8))
	if S == 0 {
		goto b
	}
	T = c + 48
	al = *I(p.Add(a, v(u(l0))+20))
	am = m.G0
	g = am - 32
	m.G0 = g
	Fn5849(m, g+16, T)
	a = m.M
	r = 0
e:
	if u((al+15)&-16) <= u(r) {
		goto f
	}
	Fn5849(m, g, S+r)
	a = m.M
	F = 16
	Fn4081(m, g+F, n, g, F)
	a = m.M
	r = r + F
	goto e
a:
	m.G0 = c + 80
	return ae
b:
	G = l3 & -16
	if G == 0 {
		goto c
	}
	V = c + 48
	an = m.G0
	h = an - 32
	m.G0 = h
	Fn5849(m, h+16, V)
	a = m.M
	s = 0
g:
	if u(G) <= u(s) {
		goto h
	}
	Fn5849(m, h, l1+s)
	a = m.M
	H = 16
	Fn4081(m, h+H, n, h, H)
	a = m.M
	s = s + H
	goto g
f:
	Fn5849(m, T, g+16)
	a = m.M
	m.G0 = g + 32
	goto b
c:
	o = l3 & 15
	if o == 0 {
		goto d
	}
	W = 16 - o
	if W == 0 {
		goto i
	}
	base.MemoryFill(m, c+16|o, i(0), W)
i:
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, c+16, l1+G, o)
j:
	X = c + 48
	K = 16
	ao = m.G0
	k = ao - 32
	m.G0 = k
	Fn5849(m, k+K, X)
	a = m.M
	t = 0
k:
	if u(K) <= u(t) {
		goto l
	}
	Fn5849(m, k, c+K+t)
	a = m.M
	L = 16
	Fn4081(m, k+L, n, k, L)
	a = m.M
	t = t + L
	goto k
h:
	Fn5849(m, V, h+16)
	a = m.M
	m.G0 = h + 32
	goto c
d:
	Y = c + 48
	Z = 16
	ap = m.G0
	l = ap - 32
	m.G0 = l
	Fn5849(m, l+Z, Y)
	a = m.M
	w = 0
m:
	if u(Z) <= u(w) {
		goto n
	}
	Fn5849(m, l, c+64+w)
	a = m.M
	N = 16
	Fn4081(m, l+N, n, l, N)
	a = m.M
	w = w + N
	goto m
l:
	Fn5849(m, X, k+16)
	a = m.M
	m.G0 = k + 32
	goto d
o:
	q = 0
p:
	if q == 12 {
		goto q
	}
	aa = c + 48 + q
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+q+140)), 0, 1))))
	as = aq ^ ar
	*B(p.Add(a, u(aa))) = b(as)
	q = q + 1
	goto p
n:
	Fn5849(m, Y, l+16)
	a = m.M
	m.G0 = l + 32
	goto o
q:
	ab = 16
	*I(p.Add(a, v(u(c))+12)) = ab
	at = i(*B(p.Add(a, v(u(c))+63)))
	au = at & 127
	*B(p.Add(a, v(u(c))+63)) = b(au)
	av = *I(p.Add(a, u(l0)))
	aw = Fn2725(m, av, l0+108, c+12, c+48, ab)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto r
	}
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = aF
	aG = *J(p.Add(a, v(u(l0))+108))
	*J(p.Add(a, v(u(c))+32)) = aG
	ay = i(*B(p.Add(a, v(u(c))+47)))
	az = ay | 128
	*B(p.Add(a, v(u(c))+47)) = b(az)
	aA = Fn5847(m, l0, c+32, l2, l1, l3)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		ac = 1
		ad = aA ^ ac | base.B2i32(aw == 0) ^ ac
		aC = i(*B(p.Add(a, v(u(l0))+408)))
		aD = ad<<2 | aC&243 | 8
		*B(p.Add(a, v(u(l0))+408)) = b(aD)
		ae = ad
		goto a
	}
r:
	return 0
}
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, c, t, g, w, x, y, z, A, k, B, C, D, E, l, F i
	var h, G, H, b, J, K, L, N, j, O, P, Q, n, R, S, T i
	var U, V, W, o, X, q, Y, Z, aa, ab, d, e, ac, ad, ae, r i
	var af, f i
	s = m.G0
	c = s - 160
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if t != 1 {
		goto e
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 != 0 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = w
	f = 1
b:
	m.G0 = c + 160
	return f
e:
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 525656, 793, 375916)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 125, r, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = -2
	goto b
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(y) <= u(x) {
		goto g
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 525656, 739, 252418)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 57, 142, 309219, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = k
	goto b
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if l4 == C {
		goto h
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 525656, 743, 252418)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 158, 29728, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = l
		goto b
	}
a:
	return 0
h:
	h = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	b = Fn1986(m, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	K = *I(p.Add(a, v(u(h))+12))
	L = Fn2006(m, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	j = 0
	O = Fn2019(m, b, l3, l4, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto i
	}
d:
	Fn1987(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	d = n
	e = n
c:
	Fn1987(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = d
	goto b
i:
	R = *I(p.Add(a, u(l0)))
	S = Fn7021(m, R, c+16, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		d = j
		e = b
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if U == l4 {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 525656, 754, 252418)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 57, 158, 29396, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = o
	e = b
	goto c
j:
	q = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = Fn7022(m, l0, l1, q, b, q, Y, l3, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		d = j
		e = b
		goto c
	}
	ab = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, u(l2))) = ab
	d = 1
	e = b
	goto c
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, b, s, l, c, D, E, t, o, F, G, J, w, K, d, x i
	var y, L, n, N, O, P, Q, e, R, f, z, A, S, B, T, U i
	var V, W, X, Y, q, r, g, j, k, Z, aa i
	_ = L
	C = m.G0
	b = C - 368
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	D = Fn7051(m, l2, l3, b+176, 112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
	t = 0
	q = t
	r = t
c:
	g = q
	j = r
	k = 0
b:
	Fn3737(m, b+176, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2927(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	m.G0 = b + 368
	return k
f:
	o = 0
	if s == o {
		d = c
		x = o
		goto g
	}
	F = Fn7051(m, l4, l5, b+176+c, 112-c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	J = *I(p.Add(a, v(u(l0))+4))
	w = Fn7040(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	d = c << 1
	x = w
g:
	y = d + c
	if 168 < u(y) {
		q = o
		r = d
		goto c
	}
	L = base.B2i32(c == 0)
	if c == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l6, c)
h:
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, b+c, l7, c)
i:
	if s == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	base.MemoryCopy(m, b+c<<1, x, c)
e:
	n = 0
	N = *I(p.Add(a, v(u(l0))+32))
	O = *I(p.Add(a, v(u(l))+12))
	P = *I(p.Add(a, v(u(l0))+8))
	Q = *I(p.Add(a, v(u(l0))+12))
	e = Fn7014(m, N, O, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if e != 0 {
		goto j
	}
	g = 0
	j = d
	k = n
	goto b
a:
	return 0
d:
	q = 0
	r = c
	goto c
j:
	f = *I(p.Add(a, v(u(l))+16))
	if 64 < u(f) {
		g = e
		j = d
		k = n
		goto b
	}
	z = i(*H(p.Add(a, u(l))))
	A = 8
	S = z<<(uint(A)%32) | i(u(z&65280)>>(uint(A)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 366, 2))) = h(S)
	B = 0
	T = Fn7012(m, e, b+288, f, B, B, 9658428, b+366, 2, 315463, b+176, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	V = Fn7013(m, e, l1, f, b+288, f, 9658428, b+366, 2, 93116, b, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn3737(m, b+288, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if V == 0 {
		g = e
		j = d
		k = n
		goto b
	}
	g = e
	j = d
	k = 1
	goto b
k:
	Fn3737(m, b+288, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = e
	j = d
	k = n
	goto b
}
func Fn7988(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var C, c, E, F, G, g, H, K, L, N, h, s, t, f, O, w i
	var d, P, Q, k, l, R, T, U, V, x, W, y, X, n, Y, Z i
	var aa, z, e, ab, o, q, ac, ad, ae, r, af, ag, ah, ai, aj, A i
	var ak, al i
	var am, an, ao j
	_, _, _ = E, R, ac
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	E = Fn7960(m, c+16, 10, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(c))+20))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if h < 0 {
		goto c
	}
	s = h
d:
	t = h
	f = s
e:
	*D(p.Add(a, u(c))) = l1
	O = *I(p.Add(a, v(u(c))+16))
	if base.I32_extend8_s(t) < 0 {
		goto f
	}
	w = c + 16
g:
	d = Fn9423(m, w, f+1, 359404, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d < 0 {
		goto h
	}
	if u(d) <= u(f) {
		goto i
	}
	e = d
j:
	ab = *I(p.Add(a, v(u(c))+20))
	o = i(*S(p.Add(a, v(u(c))+27)))
	if o < 0 {
		goto k
	}
	q = o
l:
	if u(e) <= u(q) {
		goto m
	}
	ac = Fn7960(m, c+16, e-q, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
n:
	al = i(*B(p.Add(a, v(u(c))+27)))
	t = al
	f = e
	goto e
b:
	G = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	g = c + 16
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < H {
		goto o
	}
	K = *I(p.Add(a, u(g)))
	L = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
p:
	return
c:
	s = N
	goto d
m:
	if -1 < o {
		goto q
	}
	*I(p.Add(a, v(u(c))+20)) = e
	ai = *I(p.Add(a, v(u(c))+16))
	A = ai
r:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+e)), 0, 1))) = b(ak)
	goto n
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	r = c + 16
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < af {
		goto s
	}
	ag = *I(p.Add(a, u(r)))
	ah = *I(p.Add(a, v(u(r))+8))
	Fn9018(m, ag, ah&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto p
h:
	z = 1
	e = f<<(uint(z)%32) | z
	goto j
f:
	w = O
	goto g
i:
	Q = *I(p.Add(a, v(u(c))+20))
	k = i(*S(p.Add(a, v(u(c))+27)))
	if k < 0 {
		goto t
	}
	l = k
u:
	if u(d) <= u(l) {
		goto v
	}
	R = Fn7960(m, c+16, d-l, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
w:
	an = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = an
	y = c + 24
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = X
	*I(p.Add(a, u(y))) = 0
	*J(p.Add(a, v(u(c))+16)) = 0
	n = c + 16
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < Y {
		goto x
	}
	Z = *I(p.Add(a, u(n)))
	aa = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
x:
	m.G0 = c + 32
	return
v:
	if -1 < k {
		goto y
	}
	*I(p.Add(a, v(u(c))+20)) = d
	U = *I(p.Add(a, v(u(c))+16))
	x = U
z:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+d)), 0, 1))) = b(W)
	goto w
t:
	l = Q
	goto u
y:
	V = d & 127
	*B(p.Add(a, v(u(c))+27)) = b(V)
	x = c + 16
	goto z
k:
	q = ab
	goto l
q:
	aj = e & 127
	*B(p.Add(a, v(u(c))+27)) = b(aj)
	A = c + 16
	goto r
}
func Fn8132(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var l, c, n, o, q, r, s, t, e, w, x, y, z, A, C, D i
	var E, d, F, G, H, J, f, K, L, N, g, O, P, Q, R, S i
	var T, U, h, V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar i
	var as, at, au, av, aw j
	_, _, _, _, _, _, _, _, _, _ = n, t, y, A, J, Q, S, ae, ah, aq
	l = m.G0
	c = l - 16
	m.G0 = c
	n = Fn8111(m, c+4, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if q != 1 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-12)), 0, 4)))
	t = Fn8422(m, c+12, l0+s+28)
	a = m.M
	e = Fn8427(m, c+12, 17640096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	A = Fn8423(m, c+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+-12)), 0, 4)))
	d = l0 + E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	if G != 1 {
		goto g
	}
	H = *I(p.Add(a, v(u(d))+76))
	h = H
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 36, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, j, j) i)(m, e, F, d, base.I32_extend8_s(h), l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto d
	}
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+-12)), 0, 4)))
	k = l0 + aa
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Fn8069(m, k, ab|5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
d:
	aq = Fn8112(m, c+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	return l0
c:
	ag = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	if ag == 0 {
		goto j
	}
	m.ExcPending = 1
b:
	return 0
a:
	ad = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = Fn8112(m, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto c
f:
	x = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn8423(m, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
g:
	J = Fn8422(m, c+12, d+28)
	a = m.M
	f = Fn8427(m, c+12, 17640416)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	g = m.T0[N].(func(*base.Module, i, i) i)(m, f, 32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto e
	}
	S = Fn8423(m, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+76)) = g
	U = 1
	*B(p.Add(a, v(u(d))+80)) = b(U)
	h = g
	goto h
e:
	P = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Q = Fn8423(m, c+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
j:
	m.G0 = c
	ah = Fn9042(m, i(av))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+-12)), 0, 4)))
	Fn8073(m, l0+ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto k
	}
	Fn9043(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto i
k:
	am = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		{
			m.ExcTag = u(am)
			m.ExcVals[0] = v(aw)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, W, X, Y, s, t, c, w, x, y, d, e, Z, aa, z, A i
	var C, ab, ac, ad, ae, af, f, D, g, E, F, G, k, l, ag, ah i
	var K, L, N, ai, aj, ak, al, O, P, n, Q, R, S, o, q, am i
	var an, T, U, V, ao, ap, aq, ar i
	var as, at j
	_, _, _ = ab, ai, ao
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, r, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+8))
	if s&1 == 0 {
		f = s
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(c+6) <= u(w) {
		z = t
		A = c
		goto d
	}
	x = w << 1
	y = c + 998
	if u(y) < u(x) {
		goto e
	}
	d = y
f:
	*I(p.Add(a, v(u(l1))+8)) = d
	e = Fn9061(m, t, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = e
	if e == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	z = e
	A = aa
d:
	C = z + A
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 61806, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ac
	ad = i(*H(p.Add(a, base.MemoryEA(m, 0, 61810, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 2))) = h(ad)
	ae = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ae + 6
	af = *I(p.Add(a, v(u(l0))+8))
	f = af
c:
	if f&2 == 0 {
		O = f
		goto g
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(g+9) <= u(E) {
		K = D
		L = g
		goto h
	}
	F = E << 1
	G = g + 1001
	if u(G) < u(F) {
		goto i
	}
	k = G
j:
	*I(p.Add(a, v(u(l1))+8)) = k
	l = Fn9061(m, D, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = l
	if l == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l1))+4))
	K = l
	L = ah
h:
	N = K + L
	ai = 0
	as = *J(p.Add(a, base.MemoryEA(m, 0, 407616, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = as
	aj = i(*B(p.Add(a, base.MemoryEA(m, 0, 407624, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(N+8)), 0, 1))) = b(aj)
	ak = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ak + 9
	al = *I(p.Add(a, v(u(l0))+8))
	O = al
g:
	if O&4 == 0 {
		goto k
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(n+9) <= u(Q) {
		T = P
		U = n
		goto l
	}
	R = Q << 1
	S = n + 1001
	if u(S) < u(R) {
		goto m
	}
	o = S
n:
	*I(p.Add(a, v(u(l1))+8)) = o
	q = Fn9061(m, P, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = q
	if q == 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(l1))+4))
	T = q
	U = an
l:
	V = T + U
	ao = 0
	at = *J(p.Add(a, base.MemoryEA(m, 0, 96797, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = at
	ap = i(*B(p.Add(a, base.MemoryEA(m, 0, 96805, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V+8)), 0, 1))) = b(ap)
	aq = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aq + 9
k:
	return
a:
	return
b:
	Fn9185(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = x
	goto f
i:
	k = F
	goto j
m:
	o = R
	goto n
}
func Fn9284(m *base.Module, l0 float64) float64 {
	var c, l j
	var e, n, o, a, q, g, h, r, k, b, s d
	var f i
	c = base.I64_reinterpret_f64(l0)
	if 4601133429810003967 < c {
		goto d
	}
	if v(c) < 13830554455654793216 {
		goto e
	}
	if base.F64_eq(l0, d(-1)) != 0 {
		s = math.Float64frombits(v(0xfff0000000000000))
		goto a
	}
	return base.F64_div(base.F64_sub(l0, l0), d(0))
a:
	return s
b:
	h = base.F64_div(a, base.F64_add(a, d(2)))
	r = base.F64_mul(a, base.F64_mul(a, d(0.5)))
	k = base.F64_mul(h, h)
	b = base.F64_mul(k, k)
	s = base.F64_add(base.F64_mul(g, d(0.6931471803691238)), base.F64_add(a, base.F64_sub(base.F64_add(base.F64_mul(h, base.F64_add(r, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.15313837699209373)), d(0.22222198432149784))), d(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.14798198605116586)), d(0.1818357216161805))), d(0.2857142874366239))), d(0.6666666666666735)))))), base.F64_add(base.F64_mul(g, d(1.9082149292705877e-10)), q)), r)))
	goto a
c:
	e = base.F64_add(l0, d(1))
	l = base.I64_reinterpret_f64(e)
	f = base.I32_wrap_i64(j(v(l)>>32)) + 614242
	if 1129316351 < u(f) {
		o = d(0)
		goto f
	}
	if 1074790399 < u(f) {
		goto g
	}
	n = base.F64_sub(l0, base.F64_add(e, d(-1)))
h:
	o = base.F64_div(n, e)
f:
	a = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(f&1048575+1072079006)<<32|l&4294967295), d(-1))
	q = o
	g = base.F64_convert_i32_s(i(u(f)>>20) + -1023)
	goto b
d:
	if v(c) <= 9218868437227405311 {
		goto c
	}
	return l0
e:
	if !(2034237440 <= u(base.I32_wrap_i64(j(v(c)>>31)))) {
		return l0
	}
	if 13822319959671308288 <= v(c) {
		goto c
	}
	a = l0
	q = d(0)
	g = d(0)
	goto b
g:
	n = base.F64_add(base.F64_sub(l0, e), d(1))
	goto h
}
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var l u
	a := m.M
	var F, c, r, G, s, t, n, H, K, L, N, o, O, P, f, w i
	var x, Q, y, e, z, A, R, S, T, V, C, W, g, X, Y, q i
	var d, Z, D, h i
	var aa, E, ab j
	_, _, _ = O, P, Y
	F = m.G0
	c = F - 48
	m.G0 = c
	if l1 == 0 {
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if 1 < u(r) {
			s = l0 + -1
			t = i(u(s)>>3) & 536870908
			for {
				l++
				if l&16383 == 0 {
					base.SpinRelax()
				}
				n = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[0]))), 0, 4)))
				H = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t+17687984, i(0), 4))), base.Ui32(n), base.Ui32(i(j(n)|j(i(1)<<(uint(s)%32))))))
				if n != H {
					continue
				}
				break
				break
			}
			K = i(*B(p.Add(a, base.MemoryEA(m, 0, 17643456, 1))))
			if K != 0 {
			} else {
				L = i(*B(p.Add(a, base.MemoryEA(m, 0, 17687996, 1))))
				if L&1 != 0 {
				} else {
					N = 1
					*B(p.Add(a, k[1])) = b(N)
				}
			}
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			if o&268435456 != 0 {
				f = o
			} else {
				O = base.AtomicFence(m)
				*I(p.Add(a, base.MemoryEA(m, 0, 17688000, 4))) = 1
				P = base.AtomicFence(m)
				f = o
			}
		} else {
			G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
			f = G
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = r
		*I(p.Add(a, v(u(c))+40)) = f | 67108864
		aa = *J(p.Add(a, v(u(l1))+4))
		*J(p.Add(a, v(u(c))+24)) = aa
		if f&4 != 0 {
			w = 4178
		} else {
			w = 4179
		}
		*I(p.Add(a, v(u(c))+36)) = w
	}
	x = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, x, i(17687992), 4))), base.Ui32(x), base.Ui32(i(1))))
	if Q != 0 {
	} else {
		Fn9154(m, 313766)
		a = m.M
	}
	y = 28
	if u(l0+-32) < 3 {
		d = y
	} else {
		if u(l0+-65) < 4294967232 {
			d = y
		} else {
			Fn9501(m, 17688004)
			a = m.M
			e = l0 * 20
			z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 17688016, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = z
			A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 17688020, 4)))
			*I(p.Add(a, v(u(c))+16)) = A
			R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 17688024, 4)))
			*I(p.Add(a, v(u(c))+8)) = R
			E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 17688028, 8)))
			*J(p.Add(a, u(c))) = E
			if l1 == 0 {
			} else {
				h = e + i(k[2])
				S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = S
				T = *I(p.Add(a, v(u(c))+40))
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = T
				V = *I(p.Add(a, v(u(c))+36))
				*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = V
				ab = *J(p.Add(a, v(u(c))+24))
				*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = ab
			}
			C = 17688004
			W = *I(p.Add(a, base.MemoryEA(m, 17688004, 0, 4)))
			if -1 < W {
			} else {
				for {
					l++
					if l&16383 == 0 {
						base.SpinRelax()
					}
					g = *I(p.Add(a, k[3]))
					X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), base.Ui32(g), base.Ui32(g+2147483647)))
					if g != X {
						continue
					}
					break
					break
				}
				if g == -2147483647 {
				} else {
					Y = Fn9368(m, C, 1)
					a = m.M
				}
			}
			q = 0
			if l2 == q {
				d = q
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = A
				*I(p.Add(a, u(l2))) = z
				*J(p.Add(a, v(u(l2))+4)) = E
				d = q
			}
		}
	}
	if u(d) < 4294963201 {
		D = d
	} else {
		Z = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = 0 - d
		D = -1
	}
	m.G0 = c + 48
	return D
}
func Fn9377(m *base.Module) {
	a := m.M
	var y, b, ar, as, at, au, s, n, z, av, A, B, C, f, D, aw i
	var E, ax, F, ay, az, G, aA, aB, aC, H, J, aD, K, aE, c, aF i
	var aG, aH, aI, t, o, L, aJ, N, O, P, g, Q, aK, R, aL, S i
	var aM, aN, T, aO, aP, aQ, V, W, aR, aS, d, aT, aU, aV, aW, w i
	var q, X, aX, Y, Z, aa, h, ab, aY, ac, aZ, ad, a0, a1, ae, a2 i
	var a3, a4, af, ag, a5, a6, e, a7, a8, a9, ba, x, r, ah, bb, ai i
	var aj, ak, l, al, bc, am, bd, an, be, bf, ao, bg, bh, bi, ap, aq i
	var bj i
	var bk, bl, bm, bn j
	_, _, _, _, _, _, _, _ = aB, aP, a3, bh, bk, bl, bm, bn
	Fn9501(m, 17689320)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, 17689324, 0, 4)))
	if y == 0 {
		goto m
	}
	b = y
n:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if ar < 0 {
		goto b
	}
	as = *I(p.Add(a, v(u(b))+72))
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+376)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	if as&-1073741825 != s {
		goto o
	}
b:
	ay = *I(p.Add(a, v(u(b))+20))
	az = *I(p.Add(a, v(u(b))+24))
	if ay == az {
		goto p
	}
	G = 0
	aA = *I(p.Add(a, v(u(b))+32))
	aB = m.T0[aA].(func(*base.Module, i, i, i) i)(m, b, G, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
p:
	H = *I(p.Add(a, v(u(b))+4))
	J = *I(p.Add(a, v(u(b))+8))
	if H == J {
		goto q
	}
	aD = *I(p.Add(a, v(u(b))+36))
	bk = m.T0[aD].(func(*base.Module, i, j, i) j)(m, b, base.I64_extend_i32_s(H-J), 1)
	a = m.M
q:
	K = *I(p.Add(a, v(u(b))+52))
	if K != 0 {
		b = K
		goto n
	}
m:
	aE = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14762136, 4)))
	if c == aE {
		goto c
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if aF < 0 {
		goto d
	}
	aG = *I(p.Add(a, v(u(c))+72))
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+376)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	if aG&-1073741825 != t {
		goto r
	}
d:
	aM = *I(p.Add(a, v(u(c))+20))
	aN = *I(p.Add(a, v(u(c))+24))
	if aM == aN {
		goto s
	}
	T = 0
	aO = *I(p.Add(a, v(u(c))+32))
	aP = m.T0[aO].(func(*base.Module, i, i, i) i)(m, c, T, T)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
s:
	V = *I(p.Add(a, v(u(c))+4))
	W = *I(p.Add(a, v(u(c))+8))
	if V == W {
		goto c
	}
	aR = *I(p.Add(a, v(u(c))+36))
	bl = m.T0[aR].(func(*base.Module, i, j, i) j)(m, c, base.I64_extend_i32_s(V-W), 1)
	a = m.M
c:
	aS = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 14762280, 4)))
	if d == aS {
		goto e
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if aT < 0 {
		goto f
	}
	aU = *I(p.Add(a, v(u(d))+72))
	aV = m.G1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV+376)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	if aU&-1073741825 != w {
		goto t
	}
f:
	a0 = *I(p.Add(a, v(u(d))+20))
	a1 = *I(p.Add(a, v(u(d))+24))
	if a0 == a1 {
		goto u
	}
	ae = 0
	a2 = *I(p.Add(a, v(u(d))+32))
	a3 = m.T0[a2].(func(*base.Module, i, i, i) i)(m, d, ae, ae)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
u:
	af = *I(p.Add(a, v(u(d))+4))
	ag = *I(p.Add(a, v(u(d))+8))
	if af == ag {
		goto e
	}
	a5 = *I(p.Add(a, v(u(d))+36))
	bm = m.T0[a5].(func(*base.Module, i, j, i) j)(m, d, base.I64_extend_i32_s(af-ag), 1)
	a = m.M
e:
	a6 = 0
	e = *I(p.Add(a, k[4]))
	if e == a6 {
		goto g
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if a7 < 0 {
		goto h
	}
	a8 = *I(p.Add(a, v(u(e))+72))
	a9 = m.G1
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9+376)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 20, 4)))
	if a8&-1073741825 != x {
		goto v
	}
h:
	be = *I(p.Add(a, v(u(e))+20))
	bf = *I(p.Add(a, v(u(e))+24))
	if be == bf {
		goto w
	}
	ao = 0
	bg = *I(p.Add(a, v(u(e))+32))
	bh = m.T0[bg].(func(*base.Module, i, i, i) i)(m, e, ao, ao)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
w:
	ap = *I(p.Add(a, v(u(e))+4))
	aq = *I(p.Add(a, v(u(e))+8))
	if ap == aq {
		goto g
	}
	bj = *I(p.Add(a, v(u(e))+36))
	bn = m.T0[bj].(func(*base.Module, i, j, i) j)(m, e, base.I64_extend_i32_s(ap-aq), 1)
	a = m.M
g:
	return
o:
	n = b + 72
	z = 0
	av = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(z), base.Ui32(s)))
	if av == z {
		goto i
	}
	A = 0
	B = s | 1073741824
	C = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(A), base.Ui32(B)))
	if C == A {
		goto i
	}
	f = C
x:
	if f&1073741824 == 0 {
		goto y
	}
	E = f
z:
	Fn9503(m, n, 0, E, 1)
	a = m.M
A:
	ax = 0
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(ax), base.Ui32(B)))
	if F != 0 {
		f = F
		goto x
	}
i:
	goto b
y:
	D = f | 1073741824
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), base.Ui32(f), base.Ui32(D)))
	if aw != f {
		goto A
	}
	E = D
	goto z
a:
	return
r:
	o = c + 72
	L = 0
	aJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(L), base.Ui32(t)))
	if aJ == L {
		goto j
	}
	N = 0
	O = t | 1073741824
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(N), base.Ui32(O)))
	if P == N {
		goto j
	}
	g = P
B:
	if g&1073741824 == 0 {
		goto C
	}
	R = g
D:
	Fn9503(m, o, 0, R, 1)
	a = m.M
E:
	aL = 0
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(aL), base.Ui32(O)))
	if S != 0 {
		g = S
		goto B
	}
j:
	goto d
C:
	Q = g | 1073741824
	aK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), base.Ui32(g), base.Ui32(Q)))
	if aK != g {
		goto E
	}
	R = Q
	goto D
t:
	q = d + 72
	X = 0
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(X), base.Ui32(w)))
	if aX == X {
		goto k
	}
	Y = 0
	Z = w | 1073741824
	aa = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(Y), base.Ui32(Z)))
	if aa == Y {
		goto k
	}
	h = aa
F:
	if h&1073741824 == 0 {
		goto G
	}
	ac = h
H:
	Fn9503(m, q, 0, ac, 1)
	a = m.M
I:
	aZ = 0
	ad = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(aZ), base.Ui32(Z)))
	if ad != 0 {
		h = ad
		goto F
	}
k:
	goto f
G:
	ab = h | 1073741824
	aY = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(h), base.Ui32(ab)))
	if aY != h {
		goto I
	}
	ac = ab
	goto H
v:
	r = e + 72
	ah = 0
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(ah), base.Ui32(x)))
	if bb == ah {
		goto l
	}
	ai = 0
	aj = x | 1073741824
	ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(ai), base.Ui32(aj)))
	if ak == ai {
		goto l
	}
	l = ak
J:
	if l&1073741824 == 0 {
		goto K
	}
	am = l
L:
	Fn9503(m, r, 0, am, 1)
	a = m.M
M:
	bd = 0
	an = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(bd), base.Ui32(aj)))
	if an != 0 {
		l = an
		goto J
	}
l:
	goto h
K:
	al = l | 1073741824
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(l), base.Ui32(al)))
	if bc != l {
		goto M
	}
	am = al
	goto L
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, O, t, j, P, w, Q, R, x, k, S, y, T, z, A i
	var l, U, C, V, W, X, e, c, d, h, aj, n, D, o, E, Y i
	var Z, aa, ab, F, G, q, r, ac, ad, ae, H, J, s, af, ag, ah i
	var ai, K, f, g i
	if (l1^l0)&3 == 0 {
		goto i
	}
	G = l1
	q = l2
	r = l0
d:
	if q == 0 {
		K = r
		goto c
	}
	ac = G
	ad = q
	ae = r
j:
	H = ac
	J = ad
	s = ae
k:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(af)
	if af != 0 {
		goto l
	}
	f = s
	g = J
a:
	if g == 0 {
		goto m
	}
	base.MemoryFill(m, f, i(0), g)
m:
	return f
c:
	f = K
	g = 0
	goto a
i:
	L = base.B2i32(l2 != 0)
	if l1&3 != 0 {
		goto n
	}
	e = l1
	c = l2
	d = l0
	h = L
b:
	if h == 0 {
		K = d
		goto c
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aj != 0 {
		goto o
	}
	f = d
	g = c
	goto a
n:
	if l2 == 0 {
		e = l1
		c = l2
		d = l0
		h = L
		goto b
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(N)
	if N == 0 {
		f = l0
		g = l2
		goto a
	}
	O = 1
	t = l0 + O
	j = l2 + -1
	P = 0
	w = l1 + O
	if w&3 == P {
		goto e
	}
	if j == 0 {
		goto e
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(Q)
	if Q == 0 {
		f = t
		g = j
		goto a
	}
	R = 2
	x = l0 + R
	k = l2 + -2
	S = 0
	y = l1 + R
	if y&3 == S {
		goto f
	}
	if k == 0 {
		goto f
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(T)
	if T == 0 {
		f = x
		g = k
		goto a
	}
	z = 3
	A = l0 + z
	l = l2 + -3
	U = 0
	C = l1 + z
	if C&z == U {
		goto g
	}
	if l == 0 {
		goto g
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(V)
	if V == 0 {
		f = A
		g = l
		goto a
	}
	W = 4
	X = l2 + -4
	e = l1 + W
	c = X
	d = l0 + W
	h = base.B2i32(X != 0)
	goto b
e:
	e = w
	c = j
	d = t
	h = base.B2i32(j != P)
	goto b
f:
	e = y
	c = k
	d = x
	h = base.B2i32(k != S)
	goto b
g:
	e = C
	c = l
	d = A
	h = base.B2i32(l != U)
	goto b
o:
	if u(c) < 4 {
		G = e
		q = c
		r = d
		goto d
	}
	n = e
	D = c
	o = d
p:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Y = -2139062144
	if (16843008-E|E)&Y != Y {
		ac = n
		ad = D
		ae = o
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = E
	Z = 4
	aa = o + Z
	ab = n + Z
	F = D + -4
	if 3 < u(F) {
		n = ab
		D = F
		o = aa
		goto p
	}
	G = ab
	q = F
	r = aa
	goto d
h:
	K = ah
	goto c
l:
	ag = 1
	ah = s + ag
	ai = J + -1
	if ai != 0 {
		H = H + ag
		J = ai
		s = ah
		goto k
	}
	goto h
	goto h
}
func Fn9674(m *base.Module, l0 int32) {
	a := m.M
	var h, l, n, o, c, q, r, s, t, w, d, x, y, z, A, C i
	var e, D, E, F, G, H, f, K, L, N, O, P, g, Q i
	var R, T, U, V, W, X j
	_, _, _, _, _ = l, s, z, F, N
	h = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697811, 1))))
	if -1 < h {
	} else {
		l = 0
		n = *I(p.Add(a, k[5]))
		o = *I(p.Add(a, k[6]))
		Fn9018(m, n, o&2147483647)
		a = m.M
	}
	c = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	*I(p.Add(a, k[6])) = q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, k[5])) = R
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(c)
	*B(p.Add(a, u(l0))) = b(c)
	r = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697823, 1))))
	if -1 < r {
	} else {
		s = 0
		t = *I(p.Add(a, k[7]))
		w = *I(p.Add(a, k[8]))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	d = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	*I(p.Add(a, k[8])) = x
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8)))
	*J(p.Add(a, k[7])) = T
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))) = b(d)
	*B(p.Add(a, v(u(l0))+12)) = b(d)
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, 0, 17697824, 8))) = U
	y = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697843, 1))))
	if -1 < y {
	} else {
		z = 0
		A = *I(p.Add(a, k[9]))
		C = *I(p.Add(a, k[10]))
		Fn9018(m, A, C&2147483647)
		a = m.M
	}
	e = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4)))
	*I(p.Add(a, k[10])) = D
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, k[9])) = V
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))) = b(e)
	*B(p.Add(a, v(u(l0))+32)) = b(e)
	E = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697855, 1))))
	if -1 < E {
	} else {
		F = 0
		G = *I(p.Add(a, k[11]))
		H = *I(p.Add(a, k[12]))
		Fn9018(m, G, H&2147483647)
		a = m.M
	}
	f = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4)))
	*I(p.Add(a, k[12])) = K
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8)))
	*J(p.Add(a, k[11])) = W
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))) = b(f)
	*B(p.Add(a, v(u(l0))+44)) = b(f)
	L = i(*S(p.Add(a, base.MemoryEA(m, 0, 17697867, 1))))
	if -1 < L {
	} else {
		N = 0
		O = *I(p.Add(a, k[13]))
		P = *I(p.Add(a, k[14]))
		Fn9018(m, O, P&2147483647)
		a = m.M
	}
	g = 0
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4)))
	*I(p.Add(a, k[14])) = Q
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	*J(p.Add(a, k[13])) = X
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 67, 1))) = b(g)
	*B(p.Add(a, v(u(l0))+56)) = b(g)
	return
}
func Fn9862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, k, A, C, c, D, E, F, G, H, K, d, L, N, O, P i
	var Q, R, S, T, l, U, V, W, X, Y, Z, n, aa, ab, ac, o i
	var ad, ae, q, af, e, r, ag, ah, g, ai, aj, ak, s, al, am, an i
	var ao, ap, aq, t, ar, as, w, x, at, au, av, aw, ax, ay, y, az i
	var aA, aB, z, aC, aD, aE, f i
	var aF, aG, aH, aI, aJ j
	_ = P
	h = 0
	k = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 164, 4)))
	D = Fn9863(m, c, l1, 15, h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		f = k
		goto b
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 84, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn13322(m, c, H)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = d
	if d == 0 {
		f = k
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 664, 4)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, d, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 188, 4)))
	aF = m.T0[S].(func(*base.Module, i) j)(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+144)) = aF
	l = *I(p.Add(a, v(u(l0))+164))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 532, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 1 {
		goto d
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 280, 4)))
	n = m.T0[Z].(func(*base.Module, i) i)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+164))
	aG = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 112, 8))) = aG
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 92, 4)))
	*I(p.Add(a, v(u(n))+92)) = ac + 1
c:
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 192, 4)))
	aI = m.T0[au].(func(*base.Module, i) j)(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+152)) = aI
	aw = i(*B(p.Add(a, v(u(l0))+111)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	ay = aw | ax
	*B(p.Add(a, v(u(l0))+111)) = b(ay)
	y = 0
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 188, 4)))
	aJ = m.T0[aA].(func(*base.Module, i) j)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aJ != 0 {
		f = y
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+164))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 668, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, z, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = y
b:
	return f
a:
	return 0
d:
	o = *I(p.Add(a, v(u(l0))+164))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 532, 4)))
	q = m.T0[ae].(func(*base.Module, i) i)(m, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	e = 0
e:
	r = *I(p.Add(a, v(u(l0))+164))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 536, 4)))
	g = m.T0[ah].(func(*base.Module, i, i) i)(m, r, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 536, 4)))
	s = m.T0[ak].(func(*base.Module, i, i) i)(m, c, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 188, 4)))
	aH = m.T0[an].(func(*base.Module, i) j)(m, s)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 112, 8))) = aH
	ap = *I(p.Add(a, u(g)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 280, 4)))
	t = m.T0[aq].(func(*base.Module, i) i)(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 4)))
	w = 1
	*I(p.Add(a, v(u(t))+92)) = as + w
	x = e + w
	if q != x {
		e = x
		goto e
	}
	goto c
	goto c
}
func Fn11064(m *base.Module, l0 int32) int64 {
	a := m.M
	var l, C, D, E, F, n, o, h, G, q, k, g, f, e, d, K i
	var b, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa j
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, c, r, s j
	var t, w, x, y, z, A j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if l != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	h = C
	b = 0
b:
	switch h {
	case 0:
		A = b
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
	default:
	}
	K = *I(p.Add(a, v(u(l0))+4))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(K+h+-8)), 0, 8)))
	r = 56
	s = 65280
	t = 40
	w = 16711680
	x = 24
	y = 4278190080
	z = 8
	A = c<<(uint(r)%64) | c&s<<(uint(t)%64) | (c&w<<(uint(x)%64) | c&y<<(uint(z)%64)) | (j(v(c)>>(uint(z)%64))&y | j(v(c)>>(uint(x)%64))&w | (j(v(c)>>(uint(t)%64))&s | j(v(c)>>(uint(r)%64))))
c:
	return A
a:
	D = *I(p.Add(a, v(u(l0))+144))
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	F = i(*B(p.Add(a, v(u(l0))+148)))
	n = -1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	h = o
	b = base.I64_extend_i32_u(i(u(E)>>(uint(F)%32))&i(j(n<<(uint(l)%32))^j(n))) << (uint(base.I64_extend_i32_u(o<<3)) % 64)
	goto b
j:
	d = *I(p.Add(a, v(u(l0))+4))
	ah = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	ai = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	aj = j(*B(p.Add(a, v(u(d))+4)))
	ak = j(*B(p.Add(a, v(u(d))+3)))
	al = j(*B(p.Add(a, v(u(d))+2)))
	am = j(*B(p.Add(a, v(u(d))+1)))
	an = j(*B(p.Add(a, u(d))))
	return ah<<8 | ai | aj<<16 | ak<<24 | al<<32 | am<<40 | an<<48 | b
i:
	e = *I(p.Add(a, v(u(l0))+4))
	ab = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	ad = j(*B(p.Add(a, v(u(e))+3)))
	ae = j(*B(p.Add(a, v(u(e))+2)))
	af = j(*B(p.Add(a, v(u(e))+1)))
	ag = j(*B(p.Add(a, u(e))))
	return ab<<8 | ac | ad<<16 | ae<<24 | af<<32 | ag<<40 | b
h:
	f = *I(p.Add(a, v(u(l0))+4))
	W = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))))
	X = j(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	Y = j(*B(p.Add(a, v(u(f))+2)))
	Z = j(*B(p.Add(a, v(u(f))+1)))
	aa = j(*B(p.Add(a, u(f))))
	return W<<8 | X | Y<<16 | Z<<24 | aa<<32 | b
g:
	g = *I(p.Add(a, v(u(l0))+4))
	S = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	T = j(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 3, 1))))
	U = j(*B(p.Add(a, v(u(g))+1)))
	V = j(*B(p.Add(a, u(g))))
	return S<<8 | T | U<<16 | V<<24 | b
f:
	k = *I(p.Add(a, v(u(l0))+4))
	P = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	Q = j(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	R = j(*B(p.Add(a, u(k))))
	return P<<8 | Q | R<<16 | b
e:
	q = *I(p.Add(a, v(u(l0))+4))
	N = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	O = j(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	return N<<8 | O | b
d:
	G = *I(p.Add(a, v(u(l0))+4))
	L = j(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	return b | L
}
func Fn11624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, X, c, Y, w, Z, aa, d, ab, x, ac, ad, y, e, h, ae i
	var af, ag, z, ah, ai, aj, A, ak, al, am, C, n, an, ao, ap, aq i
	var D, E, ar, f, as, F, G, H, K, at, au, av, aw, ax, ay, az i
	var L, N, aA, aB, O, o, aC, aD, aE, aF, g, P i
	var Q, aG, aH, aI, k, aJ, q, R, aK, aL, r, s, S, T, l, V j
	var W j
	_, _, _, _ = an, aw, ax, aC
	t = 0
	X = m.G0
	c = X - 624
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4))) = t
	*I(p.Add(a, v(u(c))+572)) = 9
	*B(p.Add(a, v(u(c))+576)) = b(t)
	*J(p.Add(a, v(u(c))+564)) = 1
	*I(p.Add(a, v(u(c))+580)) = c + 584
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 152, 4)))
	d = m.T0[aa].(func(*base.Module, i, i) i)(m, w, c+564)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if d != 0 {
		goto d
	}
	x = 1
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	g = x
a:
	m.G0 = c + 624
	return g
d:
	ac = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y != 0 {
		g = 1
		goto a
	}
	e = c + 544
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ae = base.I32_div_s(h+8, i(9))
	if h < 19 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if af != 0 {
		goto f
	}
	Q = 1000000000000000000
g:
	*J(p.Add(a, u(e))) = Q
	A = 2
h:
	if A == 0 {
		goto i
	}
	ak = i(*B(p.Add(a, v(u(d))+12)))
	base.MemoryFill(m, l1, i(0), i(40))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 1))) = b(ak)
	*I(p.Add(a, v(u(l1))+20)) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	al = m.G1
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = 512
	C = c + 28
	n = 0
	an = Fn52019(m, d, C, c+620, n, n)
	a = m.M
	ao = *I(p.Add(a, v(u(c))+620))
	*I(p.Add(a, v(u(c))+540)) = ao
	ap = Fn27278(m, am, 1, C, 2, n)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		g = ap
		goto a
	}
b:
	return 0
i:
	D = c + 8
	P = 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = aK
	aL = *J(p.Add(a, v(u(c))+544))
	*J(p.Add(a, v(u(c))+8)) = aL
	E = 0
	ar = m.G0
	f = ar - P
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = E
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	r = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	s = *J(p.Add(a, u(D)))
	if s < 0 {
		goto j
	}
	if -1 < r {
		T = r
		l = s
		goto k
	}
j:
	as = 1
	*B(p.Add(a, v(u(l1))+28)) = b(as)
	S = 0
	T = S - r
	l = S - s
k:
	if l < 3020400 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+20)) = 59
	*J(p.Add(a, v(u(l1))+12)) = 253403071302
	N = 1
m:
	m.G0 = f + 16
	if N == 0 {
		g = E
		goto a
	}
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 620, 4))) = 512
	O = c + 28
	o = 0
	aC = Fn52019(m, d, O, c+620, o, o)
	a = m.M
	aD = *I(p.Add(a, v(u(c))+620))
	*I(p.Add(a, v(u(c))+540)) = aD
	aE = Fn27278(m, aB, 1, O, 2, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	g = aE
	goto a
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 8 < u(h+-10) {
		goto n
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aG = j(*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
	aH = j(*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))))
	k = aG*1000000000 + aH
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = k
	if u(ag+16) < 17 {
		q = 0
		goto o
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aJ = j(*I(p.Add(a, base.MemoryEA(m, v(u(ai+ae<<2)), 0, 4))))
	q = aJ
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = q
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if aj != 1 {
		goto p
	}
	R = 0
	*J(p.Add(a, v(u(e))+8)) = R - q
	*J(p.Add(a, u(e))) = R - k
p:
	A = 0
	goto h
f:
	Q = -1000000000000000000
	goto g
n:
	if 8 < u(h+-1) {
		k = 0
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	aI = j(*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))))
	k = aI
	goto c
l:
	V = 3600
	W = base.I64_div_s(l, V)
	*U(p.Add(a, v(u(l1))+12)) = u(W)
	F = base.I32_wrap_i64(l - W*V)
	G = 60
	H = base.I32_div_u_s(F, G)
	*I(p.Add(a, v(u(l1))+16)) = H
	*I(p.Add(a, v(u(l1))+20)) = F - H*G
	K = base.I32_wrap_i64(T)
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 1436, 1))))
	if av&1 == 0 {
		goto q
	}
	aw = Fn65695(m, l1, K, f+12)
	a = m.M
r:
	ay = Fn65671(m, l1)
	a = m.M
	if ay != 0 {
		goto s
	}
	az = *I(p.Add(a, v(u(f))+12))
	L = az
t:
	N = base.B2i32(L != 0)
	goto m
q:
	ax = Fn65693(m, l1, K, f+12)
	a = m.M
	goto r
s:
	*J(p.Add(a, v(u(l1))+16)) = 253403070523
	*J(p.Add(a, v(u(l1))+8)) = 3599182594048
	*I(p.Add(a, v(u(l1))+24)) = 0
	L = 1
	goto t
}
func Fn11980(m *base.Module, l0 float64) float64 {
	s := m.M
	var k j
	var e, f, l i
	var c, a, g, b, n, o, t, w, q, r, h d
	k = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(j(v(k)>>32)) & 2147483647
	if u(e) < 1141899264 {
		goto c
	}
	if base.F64_ne(l0, l0) != 0 {
		h = l0
		goto b
	}
	return base.F64_copysign(d(1.5707963267948966), l0)
b:
	return h
c:
	if 1071382527 < u(e) {
		goto d
	}
	if 1044381696 <= u(e) {
		a = l0
		f = -1
		goto a
	}
	h = l0
	goto b
a:
	g = base.F64_mul(a, a)
	b = base.F64_mul(g, g)
	n = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	o = base.F64_mul(g, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(e) {
		goto e
	}
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(n, o)))
d:
	c = base.F64_abs(l0)
	if 1072889855 < u(e) {
		goto f
	}
	if 1072037887 < u(e) {
		goto g
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), d(-1)), base.F64_add(c, d(2)))
	f = 0
	goto a
f:
	if 1073971199 < u(e) {
		goto h
	}
	a = base.F64_div(base.F64_add(c, d(-1.5)), base.F64_add(base.F64_mul(c, d(1.5)), d(1)))
	f = 2
	goto a
g:
	a = base.F64_div(base.F64_add(c, d(-1)), base.F64_add(c, d(1)))
	f = 1
	goto a
h:
	a = base.F64_div(d(-1), c)
	f = 3
	goto a
e:
	l = f << 3
	t = *D(p.Add(s, base.MemoryEA(m, v(u(l)), 9826080, 8)))
	w = *D(p.Add(s, base.MemoryEA(m, v(u(l)), 9826112, 8)))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(n, o)), w), a))
	if k < 0 {
		goto i
	}
	r = q
j:
	h = r
	goto b
i:
	r = base.F64_neg(q)
	goto j
}
func Fn13162(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var d, S, T, r, U, k, V, s, W, t, X, w, l, Y, Z, x i
	var aa, ab, ac, y, ad, z, ae, af, A, n, C, D, e, ag, E, o i
	var F, G, ah, K, ai, f, aj, ak, q, al, g, L, N, O, am, P i
	var Q i
	var c, R, an j
	d = 0
	S = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	T = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+T)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	r = 15060140
	*I(p.Add(a, v(u(l0))+44)) = r
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = r
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	U = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(U)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	k = 1
	*B(p.Add(a, v(u(l0))+76)) = b(k)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(k)
	*J(p.Add(a, v(u(l0))+56)) = c
	V = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if V&4096 != 0 {
		goto c
	}
	s = 3
d:
	*I(p.Add(a, v(u(l0))+52)) = s
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = R
	W = m.G1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(W+384)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = X
	*I(p.Add(a, v(u(t))+8)) = l0
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = 0
	w = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = w
	*I(p.Add(a, v(u(l0))+128)) = 9
	*I(p.Add(a, u(l0))) = 9921888
	*B(p.Add(a, v(u(l0))+132)) = b(w)
	*J(p.Add(a, v(u(l0))+120)) = 1
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	l = l0 + 120
	Y = Fn52026(m, l1, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = Fn28811(m, l, 30, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+132)))
	if x&2 != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(l0))+124))
	e = ae
f:
	if x == 4 {
		goto g
	}
	if z&1 != 0 {
		goto h
	}
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	q = ag
b:
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	al = 246
	*B(p.Add(a, v(u(l0))+98)) = b(al)
	g = 1
	*B(p.Add(a, v(u(l0))+103)) = b(g)
	L = e & 255
	N = q + L
	O = 0
	am = i(*B(p.Add(a, v(u(l0))+107)))
	P = N + base.B2i32(L != O) + base.B2i32(N != O)&(am^g)
	if u(g) < u(P) {
		goto i
	}
	Q = g
j:
	*I(p.Add(a, v(u(l0))+80)) = Q
	return l0
c:
	s = k
	goto d
a:
	ab = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = S
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if ac != 1 {
		goto k
	}
	y = 0
	*I(p.Add(a, v(u(l0))+36)) = y
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	ad = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ad)
	a = m.M
	*J(p.Add(a, v(u(l0))+24)) = 0
k:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	return 0
e:
	*I(p.Add(a, v(u(l0))+120)) = 65
	af = 0
	*B(p.Add(a, v(u(l0))+132)) = b(af)
	A = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 99
	n = 4
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(A+n)), 0, 4))) = 999999999
	C = n + 4
	if C != 32 {
		n = C
		goto l
	}
	*B(p.Add(a, v(u(l0))+132)) = b(z)
	D = 0
	*I(p.Add(a, v(u(l0))+124)) = D
	e = D
	goto f
h:
	E = *I(p.Add(a, v(u(l0))+136))
	o = *I(p.Add(a, v(u(l0))+120))
	F = 8
	G = 9
	ah = base.I32_div_s(o+F, G)
	K = 2
	ai = base.I32_div_s(e+F, G)
	f = E
m:
	if u(E+ah<<(uint(K)%32)+ai<<(uint(K)%32)) <= u(f) {
		goto n
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if aj == 0 {
		f = f + 4
		goto m
	}
	q = o
	goto b
n:
	ak = 0
	*B(p.Add(a, v(u(l0))+132)) = b(ak)
	q = o
	goto b
i:
	Q = P
	goto j
}
func Fn15238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, O, y, P, Q, z, R, S, T, U, V, q, W, X, Y i
	var h, A, C, D, d, r, E, e, f, Z, F, aa, G, H, s, J i
	var l, ab, ac, t, ad, ae, K, w, af, ag, ah, g, L, ai, x, aj i
	var ak, al, am, an, ao, ap, aq, ar, as, n, at, au, av, aw, o i
	var ax j
	_ = Z
	N = m.G0
	c = N - 32
	m.G0 = c
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6321, 1))))
	if O != 0 {
		o = 0
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+v(k[15])))
	P = Fn9471(m, y+100, l2)
	a = m.M
	if P != 0 {
		goto g
	}
	Q = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, z, l1, y+564)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		o = Q
		goto c
	}
g:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(V)
	q = 1
	*I(p.Add(a, v(u(c))+20)) = q
	*I(p.Add(a, v(u(c))+16)) = l0
	W = Fn15792(m, c+16, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if W == 0 {
		n = q
		goto e
	}
	Y = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17822324, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	C = *I(p.Add(a, v(u(h))+4))
	if C < Y {
		goto h
	}
	D = h + 8
i:
	d = D
	r = h
	E = A
	e = C
j:
	f = *I(p.Add(a, v(u(l0))+v(k[15])))
	Z = base.B2i32(e < 0)
	if e < 0 {
		goto k
	}
	F = r + 8
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if e < 0 {
		goto m
	}
	G = e
n:
	if d == F+G*60 {
		goto o
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	s = *I(p.Add(a, u(f)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	l = 0
	ab = Fn15752(m, d, H, J)
	a = m.M
	if ab == l {
		g = l
		goto a
	}
	ac = Fn15752(m, d+32, H, J)
	a = m.M
	if ac == 0 {
		g = l
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if t == 0 {
		goto p
	}
	if s == 0 {
		g = l
		goto a
	}
	ad = Fn9478(m, s)
	a = m.M
	ae = Fn9478(m, t)
	a = m.M
	K = Fn52146(m, s, ad, t, ae, 1, 92, 95, 37)
	a = m.M
	if K != 0 {
		g = base.B2i32(K == 0)
		goto a
	}
p:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if w == 0 {
		goto q
	}
	af = Fn9478(m, l2)
	a = m.M
	ag = Fn9478(m, w)
	a = m.M
	ah = Fn52146(m, l2, af, w, ag, 1, 92, 95, 37)
	a = m.M
	L = base.B2i32(ah == 0)
r:
	if L == 0 {
		goto f
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 1))))
	if ai == 0 {
		goto f
	}
	n = 0
e:
	at = i(*B(p.Add(a, v(u(c))+24)))
	if at != 1 {
		o = n
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	au = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, au+776, c+28)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto s
	}
	o = n
c:
	m.G0 = c + 32
	return o
b:
	return 0
d:
	ao = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ap != 1 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	aq = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, aq+776, c+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto u
	}
t:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto b
h:
	D = A
	goto i
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	*I(p.Add(a, v(u(c))+4)) = am
	*I(p.Add(a, u(c))) = al
	Fn52178(m, 1698, 0, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	n = q
	goto e
k:
	F = E
	goto l
m:
	G = aa
	goto n
a:
	L = g
	goto r
q:
	g = 1
	goto a
f:
	x = *I(p.Add(a, k[16]))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	ak = *I(p.Add(a, v(u(x))+4))
	d = d + 60
	r = x
	E = aj
	e = ak
	goto j
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, Z, d, f, aa, r, g, ab, E, ac, F, ad, ae, s, h, af i
	var G, ag, H, ah, ai, t, k, K, w, aj, L, x, l, y, N, O i
	var ak, P, al, n, am, o, Q, z, an, R, A, q, C, T, U, ao i
	var V, D, ap, W, X, Y i
	var e j
	_, _, _ = ab, af, am
	c = Fn9012(m, 876)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 872, 4))) = d
	*I(p.Add(a, v(u(c))+864)) = d
	*I(p.Add(a, v(u(c))+860)) = 9968728
	*I(p.Add(a, v(u(c))+856)) = d
	*I(p.Add(a, v(u(c))+844)) = d
	e = 0
	*J(p.Add(a, v(u(c))+836)) = e
	*B(p.Add(a, v(u(c))+96)) = b(d)
	*I(p.Add(a, v(u(c))+92)) = d
	f = 15060140
	*I(p.Add(a, v(u(c))+88)) = f
	*J(p.Add(a, v(u(c))+80)) = e
	*B(p.Add(a, v(u(c))+76)) = b(d)
	*I(p.Add(a, v(u(c))+72)) = d
	*I(p.Add(a, v(u(c))+68)) = f
	*J(p.Add(a, v(u(c))+60)) = e
	*B(p.Add(a, v(u(c))+56)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = d
	*I(p.Add(a, v(u(c))+48)) = f
	*J(p.Add(a, v(u(c))+40)) = e
	*B(p.Add(a, v(u(c))+36)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = d
	*I(p.Add(a, v(u(c))+28)) = f
	*J(p.Add(a, v(u(c))+20)) = e
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*I(p.Add(a, v(u(c))+12)) = d
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, u(c))) = e
	Fn15629(m, c)
	a = m.M
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = l1 + 4
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 15, 1))))
	ab = base.B2i32(g < 0)
	if g < 0 {
		goto d
	}
	E = r
e:
	ac = *I(p.Add(a, v(u(l1))+8))
	if g < 0 {
		goto f
	}
	F = g
g:
	Fn15636(m, c, E, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	s = l1 + 16
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
	af = base.B2i32(h < 0)
	if h < 0 {
		goto h
	}
	G = s
i:
	ag = *I(p.Add(a, v(u(l1))+20))
	if h < 0 {
		goto j
	}
	H = h
k:
	Fn15637(m, c, G, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l1))+8))
	t = i(*S(p.Add(a, v(u(l1))+15)))
	if t < 0 {
		goto l
	}
	k = t
m:
	if k == 0 {
		goto n
	}
	K = 95
	if u(k) < u(K) {
		goto o
	}
	w = K
p:
	*I(p.Add(a, v(u(c))+196)) = w
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if t < 0 {
		goto q
	}
	L = r
r:
	x = w
	l = c + 100
	y = L
s:
	if x == 0 {
		goto t
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(N)
	O = 1
	if N != 0 {
		x = x + -1
		l = l + O
		y = y + O
		goto s
	}
b:
	al = *I(p.Add(a, v(u(l1))+20))
	n = i(*S(p.Add(a, v(u(l1))+27)))
	am = base.B2i32(n < 0)
	if n < 0 {
		goto u
	}
	o = n
v:
	if o == 0 {
		goto w
	}
	Q = 255
	if u(o) < u(Q) {
		goto x
	}
	z = Q
y:
	*I(p.Add(a, v(u(c))+820)) = z
	an = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if n < 0 {
		goto z
	}
	R = s
A:
	A = z
	q = c + 564
	C = R
B:
	if A == 0 {
		goto C
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(T)
	U = 1
	if T != 0 {
		A = A + -1
		q = q + U
		C = C + U
		goto B
	}
c:
	D = Fn15290(m, l1, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if D != 0 {
		goto D
	}
	W = 9968036
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = W
	if D != 0 {
		goto F
	}
	X = 8679
G:
	*I(p.Add(a, v(u(l0))+12)) = X
	if D != 0 {
		goto H
	}
	Y = c
I:
	*I(p.Add(a, u(l0))) = Y
	return
a:
	return
d:
	E = aa
	goto e
f:
	F = ac
	goto g
h:
	G = ae
	goto i
j:
	H = ag
	goto k
n:
	P = 0
	*I(p.Add(a, v(u(c))+196)) = P
	*B(p.Add(a, v(u(c))+100)) = b(P)
	goto b
l:
	k = ai
	goto m
o:
	w = k
	goto p
q:
	L = aj
	goto r
t:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(ak)
	goto b
w:
	V = 0
	*I(p.Add(a, v(u(c))+820)) = V
	*B(p.Add(a, v(u(c))+564)) = b(V)
	goto c
u:
	o = al
	goto v
x:
	z = o
	goto y
z:
	R = an
	goto A
C:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(ao)
	goto c
D:
	W = 9916788
	goto E
F:
	X = 8678
	goto G
H:
	Y = 0
	goto I
}
func Fn15508(m *base.Module, l0 int32) {
	a := m.M
	var x, b, g, h, c, y, k, l, z, A, B, C, D, E, d, F i
	var n, G, o, H, K, L, N, O, P, Q, R, T, U, q, e, V i
	var r, s, W, X, Y, Z, aa, ab, f, ac, t, ad, w, ae, af, ag i
	var ah, ai, aj, ak, al, am i
	var an, ao, ap, aq j
	_, _, _, _, _, _, _, _ = y, C, F, H, V, Z, ac, ae
	x = m.G0
	b = x - 16
	m.G0 = b
	g = l0 + 24
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	y = base.B2i32(c < 0)
	if c < 0 {
		goto d
	}
	k = c
e:
	if k == 0 {
		goto f
	}
	if c < 0 {
		goto g
	}
	l = 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4))) = z
	an = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = an
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	F = base.B2i32(d < 0)
	if d < 0 {
		goto h
	}
	n = b
i:
	G = *I(p.Add(a, v(u(b))+4))
	if d < 0 {
		goto j
	}
	o = d
k:
	H = Fn7953(m, g, n, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto l
	}
	Q = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < Q {
		goto m
	}
	R = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, R, T&2147483647)
	a = m.M
m:
	Fn7959(m, g, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	V = base.B2i32(e < 0)
	if e < 0 {
		goto n
	}
	r = e
o:
	if r == 0 {
		goto p
	}
	s = l0 + 12
	if e < 0 {
		goto q
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = W
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, u(b))) = ap
c:
	ab = *I(p.Add(a, u(b)))
	f = i(*S(p.Add(a, v(u(b))+11)))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto r
	}
	t = b
s:
	ad = *I(p.Add(a, v(u(b))+4))
	if f < 0 {
		goto t
	}
	w = f
u:
	ae = Fn7953(m, g, t, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto v
	}
	ak = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ak {
		goto w
	}
	al = *I(p.Add(a, u(b)))
	am = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
w:
	m.G0 = b + 16
	return
f:
	C = Fn9646(m, b, 9359917)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	k = h
	goto e
g:
	A = *I(p.Add(a, u(l0)))
	Fn7948(m, b, A, h)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
l:
	L = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < N {
		goto x
	}
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, O, P&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
h:
	n = E
	goto i
j:
	o = G
	goto k
p:
	Z = Fn9646(m, b, 9359917)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
n:
	r = q
	goto o
q:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn7948(m, b, X, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
v:
	ag = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ah {
		goto y
	}
	ai = *I(p.Add(a, u(b)))
	aj = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
r:
	t = ab
	goto s
t:
	w = ad
	goto u
}
func Fn16473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, e, n, f, h, o, q, r, s, t, b, k, w, x, y, z i
	var A, C, c, l, D, E, F, G, H, K, L, N i
	var d j
	_, _ = F, L
	g = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = *I(p.Add(a, v(u(e))+4))
	h = n - f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 1))))
	if q != 1 {
		goto b
	}
	if u(h) < 128 {
		goto c
	}
	*I(p.Add(a, v(u(e))+4)) = f + 128
	b = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, v(u(b))+4)) = l0
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = d
	k = 9957064
	*I(p.Add(a, v(u(b))+32)) = k
	*I(p.Add(a, v(u(b))+28)) = l6
	*I(p.Add(a, v(u(b))+24)) = l5
	*I(p.Add(a, v(u(b))+20)) = l2
	*I(p.Add(a, v(u(b))+16)) = l4
	*I(p.Add(a, v(u(b))+12)) = l1
	*I(p.Add(a, u(b))) = 9977860
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8))) = d
	*I(p.Add(a, v(u(b))+80)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+96)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8))) = d
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, l4, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return b
b:
	if u(h) < 40 {
		goto e
	}
	*I(p.Add(a, v(u(e))+4)) = f + 40
	c = f
f:
	if c == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, v(u(c))+4)) = l0
	l = 9977776
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = l6
	*I(p.Add(a, v(u(c))+24)) = l5
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+16)) = l4
	*I(p.Add(a, v(u(c))+12)) = l1
	*I(p.Add(a, u(c))) = 9977984
	return c
c:
	r = Fn52150(m, e, 128)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto d
	}
	m.ExcPending = 0
	m.G0 = g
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
e:
	z = Fn52150(m, e, 40)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto f
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if l4 == 0 {
		goto h
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	if l1 == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	return 0
}
func Fn17369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, n, x, S, T, c, U, o, V, y, W, q, X, z, Y, A i
	var Z, C, aa, ab, ac, D, E, F, ad, r, ae, af, ag, G, ah, ai i
	var aj, ak, al, K, am, an, d, ao, e, L, s, N, g, ap, aq, O i
	var ar, as, P, at, au, av, aw, t, ax, w, ay, az, aA, aB, aC, aD i
	var k i
	var l, Q, aE, f j
	_ = aA
	R = m.G0
	n = R - 16
	m.G0 = n
	x = 1
	S = Fn12002(m, l0, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		k = x
		goto b
	}
	c = Fn9798(m, 128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4))) = 0
	k = x
b:
	m.G0 = n + 16
	return k
a:
	return 0
d:
	o = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = l
	V = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	*B(p.Add(a, v(u(c))+40)) = b(o)
	*I(p.Add(a, v(u(c))+36)) = o
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = o
	*J(p.Add(a, v(u(c))+20)) = l
	*I(p.Add(a, u(c))) = 9948048
	W = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(W)
	*H(p.Add(a, v(u(c))+96)) = h(o)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = l
	q = 1
	*B(p.Add(a, v(u(c))+76)) = b(q)
	*J(p.Add(a, v(u(c))+68)) = l
	*B(p.Add(a, v(u(c))+64)) = b(q)
	*J(p.Add(a, v(u(c))+56)) = l
	X = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if X&4096 != 0 {
		goto e
	}
	z = 3
f:
	*I(p.Add(a, v(u(c))+52)) = z
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = Q
	Y = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = Z
	*I(p.Add(a, v(u(A))+8)) = c
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 1))) = b(C)
	*I(p.Add(a, u(c))) = 9947380
	*J(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, v(u(c))+48)) = 4
	*I(p.Add(a, v(u(c))+44)) = 16044356
	aa = 15
	*B(p.Add(a, v(u(c))+98)) = b(aa)
	*I(p.Add(a, v(u(c))+80)) = C
	ab = 7937
	*H(p.Add(a, v(u(c))+103)) = h(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4))) = c
	ac = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if ac&4096 != 0 {
		goto g
	}
	D = 3
h:
	*I(p.Add(a, v(u(c))+52)) = D
	E = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, v(u(l0))+128))
	if u(ad) < 4 {
		goto i
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 188, 4)))
	aE = m.T0[af].(func(*base.Module, i) j)(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if aE != 0 {
		goto j
	}
	G = Fn9798(m, 296)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if G == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l0))+964))
	aj = Fn17370(m, G, ai, F, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
k:
	ap = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 289, 2))) = h(ap)
	*I(p.Add(a, u(g))) = 9751424
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4))) = g
	aq = *I(p.Add(a, v(u(g))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 280, 4)))
	P = m.T0[as].(func(*base.Module, i) i)(m, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	m.T0[av].(func(*base.Module, i))(m, P)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = Fn12002(m, g, l1, n+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if t != 0 {
		k = t
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+968))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 668, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	*I(p.Add(a, v(u(l0))+964)) = aD
	k = t
	goto b
e:
	z = q
	goto f
g:
	D = 1
	goto h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4))) = 0
	k = 1
	goto b
i:
	K = Fn9798(m, 296)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l0))+964))
	d = Fn10571(m, K, an, F)
	a = m.M
	ao = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 98, 1))) = b(ao)
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 1))) = b(e)
	*B(p.Add(a, v(u(d))+104)) = b(e)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	L = 1
	*I(p.Add(a, v(u(d))+80)) = L
	*I(p.Add(a, u(d))) = 9758276
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 1))) = b(e)
	*I(p.Add(a, v(u(d))+284)) = -1
	*J(p.Add(a, v(u(d))+276)) = f
	*B(p.Add(a, v(u(d))+272)) = b(e)
	*I(p.Add(a, v(u(d))+268)) = e
	s = 15060140
	*I(p.Add(a, v(u(d))+264)) = s
	*J(p.Add(a, v(u(d))+256)) = f
	*B(p.Add(a, v(u(d))+252)) = b(e)
	*I(p.Add(a, v(u(d))+248)) = e
	*I(p.Add(a, v(u(d))+244)) = s
	*J(p.Add(a, v(u(d))+236)) = f
	*J(p.Add(a, v(u(d))+228)) = 12884901889
	*I(p.Add(a, v(u(d))+224)) = s
	*I(p.Add(a, v(u(d))+220)) = e
	*B(p.Add(a, v(u(d))+216)) = b(L)
	N = *I(p.Add(a, v(u(d))+116))
	*I(p.Add(a, v(u(d))+168)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = f
	*H(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 2))) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+172)) = N + 4
	g = d
	goto k
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 924724
	Fn52178(m, 1210, 0, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = 1
	goto b
}
func Fn18070(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var E, d, F, G, H, K, k, l, n, L, N, O, P, Q, o, R i
	var q, S, T, f, U, V, r, W, c, s, X, Y, Z, g, aa, ab i
	var ac, ad, ae, h, af, ag, ah, ai, t, aj, ak, al, w, am, e, x i
	var an, y, z, ao, ap, A, C, aq j
	_, _, _ = X, ac, ah
	E = m.G0
	d = E - 16
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		x = 0
		goto f
	}
	G = Fn18080(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if K&1 == 0 {
		goto h
	}
g:
	k = *I(p.Add(a, v(u(l0))+40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-96)), 0, 4)))
	n = k + -104
	L = Fn18128(m, l, n, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	O = Fn18087(m, l, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Q&1 != 0 {
		goto b
	}
h:
	o = 0
	R = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < R-q {
		f = q
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+64))
	f = T
j:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = V + -1
	e = o
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	x = e
f:
	m.G0 = d + 16
	return x
b:
	r = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	if r == W {
		goto k
	}
	c = r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.F64_convert_i64_s(l1)
	*J(p.Add(a, u(d))) = l1
	X = Fn18091(m, s, 6, d, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Z == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if an == 0 {
		goto d
	}
	g = 0
	y = 0
n:
	aa = *I(p.Add(a, v(u(c))+36))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 4)))
	ac = Fn18070(m, ab+-4, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = y + 1
	ao = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(ao) {
		g = g + 4
		y = z
		goto n
	}
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ae == 0 {
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ap == 0 {
		goto e
	}
	h = 0
	A = 0
o:
	af = *I(p.Add(a, v(u(c))+48))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	ah = Fn18070(m, ag+-4, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = A + 1
	aq = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(aq) {
		h = h + 4
		A = C
		goto o
	}
e:
	t = c + 104
	aj = *I(p.Add(a, v(u(l0))+40))
	if t != aj {
		c = t
		goto l
	}
k:
	ak = Fn18083(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto p
	}
	w = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if am&1 == w {
		e = w
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn18071(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var E, d, F, G, H, K, k, l, n, L, N, O, P, Q, o, R i
	var q, S, T, f, U, V, r, W, c, s, X, Y, Z, g, aa, ab i
	var ac, ad, ae, h, af, ag, ah, ai, t, aj, ak, al, w, am, e, x i
	var an, y, z, ao, ap, A, C, aq j
	_, _, _ = X, ac, ah
	E = m.G0
	d = E - 16
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		x = 0
		goto f
	}
	G = Fn18080(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if K&1 == 0 {
		goto h
	}
g:
	k = *I(p.Add(a, v(u(l0))+40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-96)), 0, 4)))
	n = k + -104
	L = Fn18129(m, l, n, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	O = Fn18087(m, l, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Q&1 != 0 {
		goto b
	}
h:
	o = 0
	R = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < R-q {
		f = q
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+64))
	f = T
j:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = V + -1
	e = o
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	x = e
f:
	m.G0 = d + 16
	return x
b:
	r = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	if r == W {
		goto k
	}
	c = r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.F64_convert_i64_u(l1)
	*J(p.Add(a, u(d))) = l1
	X = Fn18091(m, s, 6, d, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Z == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if an == 0 {
		goto d
	}
	g = 0
	y = 0
n:
	aa = *I(p.Add(a, v(u(c))+36))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 4)))
	ac = Fn18071(m, ab+-4, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = y + 1
	ao = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(ao) {
		g = g + 4
		y = z
		goto n
	}
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ae == 0 {
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ap == 0 {
		goto e
	}
	h = 0
	A = 0
o:
	af = *I(p.Add(a, v(u(c))+48))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	ah = Fn18071(m, ag+-4, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = A + 1
	aq = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(aq) {
		h = h + 4
		A = C
		goto o
	}
e:
	t = c + 104
	aj = *I(p.Add(a, v(u(l0))+40))
	if t != aj {
		c = t
		goto l
	}
k:
	ak = Fn18083(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto p
	}
	w = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if am&1 == w {
		e = w
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn18273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, c, R, r, S, T, U, V, W, n, s, X, Y, Z, aa, t i
	var w, x, o, ab, d, ac, ad, ae, af, ag, y, ah, q, z, ai, e i
	var aj, A, ak, C, D, E, al, am, an, ao, F, G, H, J, ap, f i
	var g, K, aq, ar, L, as, at, N, O, P, au, av, h i
	var aw, l j
	Q = m.G0
	c = Q - 160
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 84, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if U == 0 {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	aw = m.T0[X].(func(*base.Module, i) j)(m, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(t)
	if t != 0 {
		h = 0
		goto b
	}
	w = 0
	x = c + 145
	l = aw
e:
	o = x + -1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l)&15)), 14720596, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ab)
	d = w + 1
	if 15 < v(l) {
		w = d
		x = o
		l = j(v(l) >> 4)
		goto e
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, c, o, d)
f:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 1))) = b(ac)
	ad = Fn28756(m, l1, c, d, 15078284)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		z = l1
		goto g
	}
	af = *I(p.Add(a, v(u(l0))+44))
	ag = i(*B(p.Add(a, v(u(l0))+40)))
	if ag != 1 {
		goto h
	}
	y = 0
	*I(p.Add(a, v(u(l0))+36)) = y
	*B(p.Add(a, v(u(l0))+40)) = b(y)
	ah = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, ah)
	a = m.M
h:
	q = 0
	*B(p.Add(a, v(u(l0))+40)) = b(q)
	*I(p.Add(a, v(u(l0))+36)) = q
	*I(p.Add(a, v(u(l0))+28)) = q
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = af
	z = l0 + 24
g:
	h = z
b:
	m.G0 = c + 160
	return h
a:
	return 0
d:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 4)))
	e = m.T0[ai].(func(*base.Module, i, i) i)(m, n, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	A = l0 + 180
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = 1
	D = ak << (uint(C) % 32)
	E = D | C
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if u(E) < u(al) {
		F = D
		goto i
	}
	am = Fn28750(m, A, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(e))+4))
	F = ao << 1
i:
	*I(p.Add(a, v(u(l0))+184)) = F
	G = 0
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	*I(p.Add(a, v(u(l0))+188)) = 15078284
	H = *I(p.Add(a, v(u(l0))+180))
	J = *I(p.Add(a, v(u(e))+4))
	if J == G {
		P = H
		goto j
	}
	ap = *I(p.Add(a, u(e)))
	f = H
	g = ap
	K = J
k:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(aq)>>4))), 10108264, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(ar)
	L = 1
	as = i(*B(p.Add(a, u(g))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(as&15+i(k[17]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+L)), 0, 1))) = b(at)
	N = f + 2
	O = K + -1
	if O != 0 {
		f = N
		g = g + L
		K = O
		goto k
	}
	P = N
j:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))) = b(au)
	h = A
	goto b
c:
	av = 1
	*B(p.Add(a, v(u(l0))+106)) = b(av)
	h = 0
	goto b
}
func Fn21984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, c, l, z, A, C, d, D, E, f, n, F, G, H, K, g i
	var L, o, N, O, h, P, q, Q, R, r, S, T, U, s, t, V i
	var W, k, X, Y, Z, aa, ab, ac, ad, w, ae, af, x, ag, ah, ai i
	var e i
	var aj j
	y = m.G0
	c = y - 544
	m.G0 = c
	l = 1
	z = Fn13023(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		e = l
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = l0 + 120
	D = Fn10068(m, C, l1, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		e = l
		goto c
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 116, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 5 {
		goto d
	}
	g = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	if L != 1 {
		goto d
	}
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))) = b(o)
	*I(p.Add(a, v(u(c))+536)) = o
	*I(p.Add(a, v(u(c))+532)) = 15060140
	*J(p.Add(a, v(u(c))+524)) = 0
	N = *I(p.Add(a, u(g)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	h = m.T0[O].(func(*base.Module, i, i) i)(m, g, c+524)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if 143 < u(q) {
		goto a
	}
	Q = *I(p.Add(a, u(h)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	r = Fn25226(m, c+8, 512, Q, q, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+520)) = r
	T = *I(p.Add(a, v(u(l0))+116))
	switch T + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	af = i(*B(p.Add(a, v(u(c))+540)))
	if af != 1 {
		goto d
	}
	x = 0
	*I(p.Add(a, v(u(c))+536)) = x
	*B(p.Add(a, v(u(c))+540)) = b(x)
	ag = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, ag)
	a = m.M
d:
	ah = *I(p.Add(a, u(l2)))
	if ah != 0 {
		e = f
		goto c
	}
	ai = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(l2))) = ai
	e = f
c:
	m.G0 = c + 544
	return e
b:
	return 0
i:
	*I(p.Add(a, u(l2))) = aa
	goto a
e:
	ac = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 540, 1))))
	if ad != 1 {
		goto j
	}
	w = 0
	*I(p.Add(a, v(u(c))+536)) = w
	*B(p.Add(a, v(u(c))+540)) = b(w)
	ae = *I(p.Add(a, v(u(c))+524))
	Fn9058(m, ae)
	a = m.M
j:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto b
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Y = 0
	Z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aa = Fn19392(m, X, c+8, r, Z, k, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	goto i
h:
	t = *I(p.Add(a, v(u(l0))+112))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if V != 116 {
		goto a
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1, 1))))
	if W != 115 {
		goto a
	}
	k = 12
	goto f
g:
	U = *I(p.Add(a, v(u(l0))+112))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if s == 100 {
		k = 10
		goto f
	}
	if s != 116 {
		goto a
	}
	k = 11
	goto f
}
func Fn23594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, O, q, P, Q, d, r, s, f, t, w, x, y, z i
	var R, S, T, A, C, U, V, W, D, g, E, F, h, G, e, X i
	var H, Y, Z, aa, J, ab, ac, ad, K, ae, af, ag, L, ah, ai, aj i
	var ak, al, j, N, am, an, ao, ap, aq, k, ar, as, at, c i
	_ = P
	l = 1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	o = n + 4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(O) < u(o) {
		c = l
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(l2))) = o
	if q == 0 {
		c = l
		goto a
	}
	P = Fn9813(m, l1, 40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	d = 1
	r = q
c:
	s = *I(p.Add(a, u(l2)))
	f = s + 5
	t = *I(p.Add(a, v(u(l2))+4))
	if u(t) < u(f) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l2))) = f
	w = s + 9
	if u(t) < u(w) {
		c = d
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(l2))) = w
	if x == 0 {
		c = d
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = *I(p.Add(a, v(u(l1))+4))
	if u(z+1) <= u(y) {
		A = z
		goto d
	}
	R = Fn28751(m, l1, y+511, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		c = d
		goto a
	}
	T = *I(p.Add(a, v(u(l1))+4))
	A = T
d:
	C = r + -1
	U = *I(p.Add(a, u(l1)))
	V = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(U+A)), 0, 1))) = b(V)
	W = *I(p.Add(a, v(u(l1))+4))
	D = W + 1
	*I(p.Add(a, v(u(l1))+4)) = D
	g = D
	E = x
e:
	F = *I(p.Add(a, u(l2)))
	h = F + 4
	G = *I(p.Add(a, v(u(l2))+4))
	if u(G) < u(h) {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(l2))) = h
	if e == 0 {
		c = d
		goto a
	}
	if u(i(u(G-h)>>4)) < u(e) {
		c = d
		goto a
	}
	X = *I(p.Add(a, v(u(l1))+12))
	H = g + e*53 + 2
	if u(H) <= u(X) {
		J = g
		goto f
	}
	Y = Fn28751(m, l1, H, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 0 {
		c = d
		goto a
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	J = aa
f:
	ab = *I(p.Add(a, u(l1)))
	ac = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(ab+J)), 0, 1))) = b(ac)
	ad = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ad + 1
	K = 0
	Fn23504(m, l1, e, l2, K, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, v(u(l1))+4))
	L = -1
	ah = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(af+ag+L)), 0, 1))) = b(ah)
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, v(u(l1))+4))
	ak = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+aj)), 0, 1))) = b(ak)
	al = *I(p.Add(a, v(u(l1))+4))
	j = al + 1
	*I(p.Add(a, v(u(l1))+4)) = j
	N = E + L
	if N != 0 {
		g = j
		E = N
		goto e
	}
	am = *I(p.Add(a, u(l1)))
	an = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(am+j+-1)), 0, 1))) = b(an)
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, v(u(l1))+4))
	aq = 44
	*B(p.Add(a, base.MemoryEA(m, v(u(ao+ap)), 0, 1))) = b(aq)
	k = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = k + 1
	if C != 0 {
		r = C
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = k
	ar = *I(p.Add(a, u(l1)))
	as = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+k)), 0, 1))) = b(as)
	at = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = at + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn24844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, K, L, N, O, P, Q, f, R, T, U, b, V, h, k, l i
	var W, X, Y, Z, n, o, aa, ab, ac, q, ad, ae, af, g, ag, ah i
	var r, s, ai, aj, ak, al, t, w, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, e i
	var x, aA, aB, y, z, A, B, C, E, aC, aD, F, G j
	var aE d
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	switch c & 7 {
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
	if c&512 == 0 {
		goto i
	}
	aE = *D(p.Add(a, u(l0)))
	ao = Fn24860(m, l1, aE)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return ao
b:
	return e
h:
	al = *I(p.Add(a, v(u(l0))+16))
	t = c & 4096
	if t != 0 {
		goto j
	}
	w = al
k:
	aC = j(*S(p.Add(a, v(u(l0))+21)))
	aD = *J(p.Add(a, u(l0)))
	if t != 0 {
		goto l
	}
	F = aD
m:
	am = Fn24859(m, l1, w, F, i(u(c&2048)>>11))
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return am
g:
	q = 0
	ad = Fn24857(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		e = q
		goto b
	}
	B = *J(p.Add(a, u(l0)))
	if base.I32_wrap_i64(B) == 0 {
		E = B
		goto n
	}
	af = *I(p.Add(a, v(u(l0))+16))
	g = af
o:
	ag = Fn24844(m, g, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		e = q
		goto b
	}
	r = 24
	s = g + r
	ai = *I(p.Add(a, v(u(l0))+16))
	C = *J(p.Add(a, u(l0)))
	if s != ai+base.I32_wrap_i64(C)*r {
		g = s
		goto o
	}
	E = C
n:
	aj = Fn24858(m, l1, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return aj
f:
	f = 0
	R = Fn24854(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R == 0 {
		e = f
		goto b
	}
	x = *J(p.Add(a, u(l0)))
	if base.I32_wrap_i64(x) == 0 {
		A = x
		goto p
	}
	U = *I(p.Add(a, v(u(l0))+16))
	b = U
q:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+22)), 0, 2))))
	k = h & 4096
	if k != 0 {
		goto r
	}
	l = V
s:
	aA = j(*S(p.Add(a, base.MemoryEA(m, v(u(b+21)), 0, 1))))
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if k != 0 {
		goto t
	}
	y = aB
u:
	W = Fn24855(m, l1, l, y, i(u(h&2048)>>11))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = f
		goto b
	}
	Y = Fn24844(m, b+24, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = f
		goto b
	}
	n = 48
	o = b + n
	aa = *I(p.Add(a, v(u(l0))+16))
	z = *J(p.Add(a, u(l0)))
	if o != aa+base.I32_wrap_i64(z)*n {
		b = o
		goto q
	}
	A = z
p:
	ab = Fn24856(m, l1, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return ab
e:
	P = Fn24853(m, l1, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
d:
	N = Fn24853(m, l1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
c:
	K = Fn24852(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		return K
	}
a:
	return 0
r:
	l = b
	goto s
t:
	y = 21 - aA
	goto u
j:
	w = l0
	goto k
l:
	F = 21 - aC
	goto m
i:
	if c&32 == 0 {
		goto v
	}
	aq = *I(p.Add(a, u(l0)))
	ar = Fn24861(m, l1, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return ar
v:
	if c&64 == 0 {
		goto w
	}
	at = *I(p.Add(a, u(l0)))
	au = Fn24862(m, l1, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return au
w:
	G = *J(p.Add(a, u(l0)))
	if c&128 == 0 {
		goto x
	}
	aw = Fn24863(m, l1, G)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return aw
x:
	ay = Fn24864(m, l1, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = ay
	goto b
}
func Fn24863(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var E, d, F, G, H, K, k, l, n, L, N, O, P, Q, o, R i
	var q, S, T, f, U, V, r, W, c, s, X, Y, Z, g, aa, ab i
	var ac, ad, ae, h, af, ag, ah, ai, t, aj, ak, al, w, am, e, x i
	var an, y, z, ao, ap, A, C, aq j
	_, _, _ = X, ac, ah
	E = m.G0
	d = E - 16
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		x = 0
		goto f
	}
	G = Fn24985(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if K&1 == 0 {
		goto h
	}
g:
	k = *I(p.Add(a, v(u(l0))+40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-96)), 0, 4)))
	n = k + -104
	L = Fn18128(m, l, n, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	O = Fn18087(m, l, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Q&1 != 0 {
		goto b
	}
h:
	o = 0
	R = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < R-q {
		f = q
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+64))
	f = T
j:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = V + -1
	e = o
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	x = e
f:
	m.G0 = d + 16
	return x
b:
	r = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	if r == W {
		goto k
	}
	c = r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.F64_convert_i64_s(l1)
	*J(p.Add(a, u(d))) = l1
	X = Fn18091(m, s, 6, d, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Z == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if an == 0 {
		goto d
	}
	g = 0
	y = 0
n:
	aa = *I(p.Add(a, v(u(c))+36))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 4)))
	ac = Fn24863(m, ab+-4, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = y + 1
	ao = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(ao) {
		g = g + 4
		y = z
		goto n
	}
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ae == 0 {
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ap == 0 {
		goto e
	}
	h = 0
	A = 0
o:
	af = *I(p.Add(a, v(u(c))+48))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	ah = Fn24863(m, ag+-4, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = A + 1
	aq = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(aq) {
		h = h + 4
		A = C
		goto o
	}
e:
	t = c + 104
	aj = *I(p.Add(a, v(u(l0))+40))
	if t != aj {
		c = t
		goto l
	}
k:
	ak = Fn24986(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto p
	}
	w = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if am&1 == w {
		e = w
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn24864(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var E, d, F, G, H, K, k, l, n, L, N, O, P, Q, o, R i
	var q, S, T, f, U, V, r, W, c, s, X, Y, Z, g, aa, ab i
	var ac, ad, ae, h, af, ag, ah, ai, t, aj, ak, al, w, am, e, x i
	var an, y, z, ao, ap, A, C, aq j
	_, _, _ = X, ac, ah
	E = m.G0
	d = E - 16
	m.G0 = d
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		x = 0
		goto f
	}
	G = Fn24985(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto g
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if K&1 == 0 {
		goto h
	}
g:
	k = *I(p.Add(a, v(u(l0))+40))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+-96)), 0, 4)))
	n = k + -104
	L = Fn18129(m, l, n, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	O = Fn18087(m, l, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
i:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if Q&1 != 0 {
		goto b
	}
h:
	o = 0
	R = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < R-q {
		f = q
		goto j
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+64))
	f = T
j:
	*I(p.Add(a, v(u(l0))+64)) = f + 1
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = V + -1
	e = o
c:
	*B(p.Add(a, v(u(l0))+152)) = b(e)
	x = e
f:
	m.G0 = d + 16
	return x
b:
	r = *I(p.Add(a, v(u(l0))+36))
	W = *I(p.Add(a, v(u(l0))+40))
	if r == W {
		goto k
	}
	c = r
l:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if s == 0 {
		goto m
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = base.F64_convert_i64_u(l1)
	*J(p.Add(a, u(d))) = l1
	X = Fn18091(m, s, 6, d, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Z == 0 {
		goto d
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if an == 0 {
		goto d
	}
	g = 0
	y = 0
n:
	aa = *I(p.Add(a, v(u(c))+36))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g)), 0, 4)))
	ac = Fn24864(m, ab+-4, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	z = y + 1
	ao = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(ao) {
		g = g + 4
		y = z
		goto n
	}
d:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ae == 0 {
		goto e
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ap == 0 {
		goto e
	}
	h = 0
	A = 0
o:
	af = *I(p.Add(a, v(u(c))+48))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h)), 0, 4)))
	ah = Fn24864(m, ag+-4, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = A + 1
	aq = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(aq) {
		h = h + 4
		A = C
		goto o
	}
e:
	t = c + 104
	aj = *I(p.Add(a, v(u(l0))+40))
	if t != aj {
		c = t
		goto l
	}
k:
	ak = Fn24986(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto p
	}
	w = 0
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if am&1 == w {
		e = w
		goto c
	}
p:
	e = 1
	goto c
a:
	return 0
}
func Fn25241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, h, E, g, l, d, n, F, G, H, J, K, o, L, q i
	var r, s, t, e, j, N, O, P, Q, R, S, T, U, V, w, x i
	var y, z, A, f, k, W, X, Y, Z, aa, ab, ac, ad, ae, C, c i
	var af, ag i
	_, _, _ = U, ad, af
	D = m.G0
	b = D - 16
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if h != 0 {
		goto d
	}
	g = 0
e:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	d = *I(p.Add(a, v(u(l0))+48))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 228, 4)))
	if F == 0 {
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	if G == 0 {
		goto c
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 81, 1))))
	if H != 0 {
		goto c
	}
	J = *I(p.Add(a, u(n)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 372, 4)))
	if K == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+44)) = 4
	c = 40395
b:
	af = Fn14572(m, l1, 443780, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
d:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	g = E
	goto e
c:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 81, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 1))))
	if L != 1 {
		goto g
	}
	if o&1 == 0 {
		goto h
	}
	if 3 < u(l) {
		goto i
	}
	q = 2
j:
	*I(p.Add(a, v(u(l0))+44)) = q
k:
	y = 101631
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 264, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if A == 0 {
		c = y
		goto b
	}
	f = A
	k = z + 4
l:
	W = *I(p.Add(a, v(u(d))+20))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 260, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = Z
	*I(p.Add(a, u(b))) = f
	ab = Fn27303(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = ab
	ad = Fn13908(m, W, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if C != 0 {
		f = C
		k = k + 4
		goto l
	}
	c = y
	goto b
g:
	if 3 < u(l) {
		goto m
	}
	x = 2
n:
	*I(p.Add(a, v(u(l0))+44)) = x
	if o&1 == 0 {
		c = 101631
		goto b
	}
	goto k
h:
	*I(p.Add(a, v(u(l0))+44)) = 3
	r = 373818
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 264, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == 0 {
		c = r
		goto b
	}
	e = t
	j = s + 4
o:
	N = *I(p.Add(a, v(u(d))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 260, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = Q
	*I(p.Add(a, u(b))) = e
	S = Fn27303(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = S
	U = Fn13908(m, N, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if w != 0 {
		e = w
		j = j + 4
		goto o
	}
	c = r
	goto b
i:
	q = 5
	goto j
a:
	return
m:
	x = 5
	goto n
}
func Fn25632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, b, H, h, l, K, aa, ab, L, n, N, o, q, O, ac, ad i
	var P, r, ae, d, af, ag, s, t, e, Q, w, ah, R, ai, S, T i
	var aj, ak, c, al, am, x, U, an, y, V, ao, z, W, f, X, A i
	var Y, C, ap, D, E, aq, F, G, ar, as, at, au, av, aw, ax, ay i
	var g i
	var az j
	_, _, _ = as, av, ax
	Z = m.G0
	b = Z - 48
	m.G0 = b
	H = *I(p.Add(a, base.MemoryEA(m, 14824640, 0, 4)))
	if H == 0 {
		goto e
	}
	h = 14824644
	l = H
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	aa = Fn9478(m, K)
	a = m.M
	if l2 != aa {
		goto g
	}
	ab = Fn9479(m, K, l1, l2)
	a = m.M
	if ab == 0 {
		n = l
		goto h
	}
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if L != 0 {
		h = h + 4
		l = L
		goto f
	}
e:
	n = 0
h:
	if n != 0 {
		g = n
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, 14825088, 0, 4)))
	if N == 0 {
		goto i
	}
	o = 14825092
	q = N
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	ac = Fn9478(m, O)
	a = m.M
	if l2 != ac {
		goto k
	}
	ad = Fn9479(m, O, l1, l2)
	a = m.M
	if ad == 0 {
		r = q
		goto l
	}
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if P != 0 {
		o = o + 4
		q = P
		goto j
	}
i:
	r = 0
l:
	if r != 0 {
		goto m
	}
	g = 0
b:
	m.G0 = b + 48
	return g
m:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ae<<2)), 14824640, 4)))
	if l0 == 0 {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	s = 1287
	t = 0
	e = -40
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[18]))), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 4)))
	if s < w {
		goto c
	}
	if Q+w <= s {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	R = 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+(s-w)<<(uint(R)%32)+t<<(uint(R)%32))), 0, 4)))
	T = ai
p:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = aj
	*I(p.Add(a, v(u(b))+16)) = l1
	Fn25222(m, l0, 1, 1287, T, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = d
	goto b
n:
	c = Fn9626(m, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = 0
	U = Fn64572(m, am, 65536, x, x)
	a = m.M
	if U == x {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = 2
q:
	an = *I(p.Add(a, u(c)))
	y = 0
	V = Fn64572(m, an, 2, y, y)
	a = m.M
	if V == y {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 10918
r:
	ao = *I(p.Add(a, u(c)))
	z = 0
	W = Fn64572(m, ao, 128, z, z)
	a = m.M
	if W == z {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 2908
s:
	f = 30
t:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if X == 47 {
		goto d
	}
	if X == 92 {
		goto d
	}
	A = -1
	Y = f + A
	if Y != A {
		f = Y
		goto t
	}
	C = A
u:
	ap = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, ap, 64, D, D)
	a = m.M
	if E == D {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 29 - C
	*I(p.Add(a, u(E))) = C + 515399
v:
	aq = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, aq, 256, F, F)
	a = m.M
	if G == F {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 17
	*I(p.Add(a, u(G))) = 399383
w:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = ar
	*I(p.Add(a, u(b))) = l1
	as = Fn9627(m, c, 10918, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto x
	}
	ax = Fn9629(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = d
	goto b
y:
	T = 433701
	goto p
c:
	S = e + 4
	if S != 0 {
		t = Q + t
		e = S
		goto o
	}
	goto y
a:
	return 0
d:
	C = f
	goto u
x:
	au = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	av = Fn9629(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn26029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, o, f, e, g, K, q, r, L, N, s, t, w, O, P, x i
	var y, h, k, z, d, b, Q, A, B, R, S, C, D, E, T, U i
	var F, G, H i
	var l, V, W, X, c, Y, Z, aa, ab, ac, ad, ae, af, ag j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	e = *I(p.Add(a, u(l1)))
	if f == e {
		g = base.B2i32(n < o)
	} else {
		g = base.B2i32(f < e)
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	q = *I(p.Add(a, u(l0)))
	if e == q {
		r = base.B2i32(o < K)
	} else {
		r = base.B2i32(e < q)
	}
	if r != 0 {
		c = *J(p.Add(a, u(l0)))
		if g == 0 {
			Z = *J(p.Add(a, u(l1)))
			*J(p.Add(a, u(l0))) = Z
			*J(p.Add(a, u(l1))) = c
			x = *I(p.Add(a, v(u(l2))+4))
			y = base.I32_wrap_i64(j(v(c) >> 32))
			h = *I(p.Add(a, u(l2)))
			k = base.I32_wrap_i64(c)
			if h == k {
				z = base.B2i32(x < y)
			} else {
				z = base.B2i32(h < k)
			}
			if z != 1 {
				d = x
				b = h
			} else {
				aa = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = aa
				*J(p.Add(a, u(l2))) = c
				d = y
				b = k
			}
		} else {
			Y = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l0))) = Y
			*J(p.Add(a, u(l2))) = c
			d = base.I32_wrap_i64(j(v(c) >> 32))
			b = base.I32_wrap_i64(c)
		}
	} else {
		if g == 0 {
			d = n
			b = f
		} else {
			l = *J(p.Add(a, u(l1)))
			V = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = V
			*J(p.Add(a, u(l2))) = l
			L = *I(p.Add(a, v(u(l1))+4))
			N = *I(p.Add(a, v(u(l0))+4))
			s = *I(p.Add(a, u(l1)))
			t = *I(p.Add(a, u(l0)))
			if s == t {
				w = base.B2i32(L < N)
			} else {
				w = base.B2i32(s < t)
			}
			if w == 1 {
				W = *J(p.Add(a, u(l0)))
				X = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = X
				*J(p.Add(a, u(l1))) = W
				O = *I(p.Add(a, v(u(l2))+4))
				P = *I(p.Add(a, u(l2)))
				d = O
				b = P
			} else {
				d = base.I32_wrap_i64(j(v(l) >> 32))
				b = base.I32_wrap_i64(l)
			}
		}
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	A = *I(p.Add(a, u(l3)))
	if A == b {
		B = base.B2i32(Q < d)
	} else {
		B = base.B2i32(A < b)
	}
	if B != 1 {
	} else {
		ab = *J(p.Add(a, u(l2)))
		ac = *J(p.Add(a, u(l3)))
		*J(p.Add(a, u(l2))) = ac
		*J(p.Add(a, u(l3))) = ab
		R = *I(p.Add(a, v(u(l2))+4))
		S = *I(p.Add(a, v(u(l1))+4))
		C = *I(p.Add(a, u(l2)))
		D = *I(p.Add(a, u(l1)))
		if C == D {
			E = base.B2i32(R < S)
		} else {
			E = base.B2i32(C < D)
		}
		if E != 1 {
		} else {
			ad = *J(p.Add(a, u(l1)))
			ae = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = ae
			*J(p.Add(a, u(l2))) = ad
			T = *I(p.Add(a, v(u(l1))+4))
			U = *I(p.Add(a, v(u(l0))+4))
			F = *I(p.Add(a, u(l1)))
			G = *I(p.Add(a, u(l0)))
			if F == G {
				H = base.B2i32(T < U)
			} else {
				H = base.B2i32(F < G)
			}
			if H != 1 {
			} else {
				af = *J(p.Add(a, u(l0)))
				ag = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = ag
				*J(p.Add(a, u(l1))) = af
			}
		}
	}
	return
}
func Fn26174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, f, o, q, r, s, t, w, x, y, z, A, C, g, D, j i
	var E, F, G, d, H, K, L, N, c, O, n, P, Q, R, S, T i
	var h, U, k, V, W, X, e, Y, Z, aa i
	_, _, _, _ = q, t, y, Q
	l = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	N = *I(p.Add(a, v(u(l0))+12))
	c = Fn16850(m, 20, N, 9685386)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(n)
	*I(p.Add(a, v(u(c))+12)) = n
	*I(p.Add(a, v(u(c))+8)) = 15060140
	*J(p.Add(a, u(c))) = 0
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	Q = Fn28106(m, f, P, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = m.G1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+380)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, v(u(h))+4))
	if u(U-k) < 8 {
		goto f
	}
	*I(p.Add(a, v(u(h))+4)) = k + 8
	e = k
g:
	if e != 0 {
		goto h
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = 0
	return
d:
	A = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	j = *I(p.Add(a, v(u(g))+4))
	if u(D-j) < 8 {
		goto i
	}
	*I(p.Add(a, v(u(g))+4)) = j + 8
	d = j
j:
	if d != 0 {
		goto k
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
	goto b
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	q = Fn28106(m, f, o, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	t = Fn28106(m, f, s, l5)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	y = Fn28106(m, f, x, l6)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
i:
	E = Fn52150(m, g, 8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto j
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(l3))+8)) = L + 1
	goto b
f:
	V = Fn52150(m, h, 8)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		e = V
		goto g
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	*I(p.Add(a, v(u(l3))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = e
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*I(p.Add(a, v(u(l3))+8)) = aa + 1
	return
}
func Fn26547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, c, n, B, C, D, E, d, F, G, K, L, N, e, O i
	var P, Q, R, o, f, g, q, S, T, U, V, W, X, Y, Z, aa i
	var r, s, ab, ac, ad, ae, af, ag, ah, ai, t, aj, ak, al, am, k i
	var w, an, ao, ap, x, y, aq, ar, as, at, z, au, av, aw, ax, ay i
	var az, aA i
	var l j
	_, _, _, _, _ = W, Z, ao, ax, az
	A = m.G0
	b = A - 48
	m.G0 = b
	c = l3 + 164
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 164, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 116, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l3))+164))
	if D != 15 {
		e = d
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 672, 4)))
	K = m.T0[G].(func(*base.Module, i) i)(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = N
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 532, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	o = 0
	f = o
	g = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 536, 4)))
	U = m.T0[T].(func(*base.Module, i, i) i)(m, q, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = U
	W = Fn12335(m, l1, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 364, 4)))
	Z = Fn12335(m, l2, Y+f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = g + 1
	s = *I(p.Add(a, u(c)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 532, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if u(r) < u(ad) {
		f = f + 4
		g = r
		goto e
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = l
	af = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(af)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 364, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 532, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, t)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u(al) < 2 {
		goto f
	}
	k = 4
	w = 1
g:
	an = *I(p.Add(a, v(u(l4))+364))
	ao = Fn12335(m, b+16, an+k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	x = w + 1
	y = *I(p.Add(a, u(c)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 532, 4)))
	as = m.T0[ar].(func(*base.Module, i) i)(m, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if u(x) < u(as) {
		k = k + 4
		w = x
		goto g
	}
f:
	z = Fn9798(m, 144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	av = Fn20406(m, z, ai, b+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn12335(m, l1, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = av
	az = Fn12334(m, l2, b+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn27794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, c, l, n, A, o, q, C, r, s, D, E, d, F, e i
	var k, G, t, g, H, J, K, L, N, O, P, Q, R, f, h, S i
	var T, U, V, W, X, Y, Z, w, aa, ab, ac, ad, ae, x, af i
	var ag j
	_ = P
	y = 0
	z = m.G0
	c = z - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(y)
	l = 80
	*I(p.Add(a, v(u(c))+40)) = l
	*I(p.Add(a, v(u(c))+32)) = l
	n = l1 + 1732
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if A != 0 {
		goto d
	}
	o = 17820880
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, v(u(c))+36)) = q
	*I(p.Add(a, v(u(c))+28)) = c + 128
	C = 0
	*B(p.Add(a, v(u(c))+24)) = b(C)
	r = 80
	*I(p.Add(a, v(u(c))+20)) = r
	*I(p.Add(a, v(u(c))+16)) = q
	*I(p.Add(a, v(u(c))+12)) = r
	*I(p.Add(a, v(u(c))+8)) = c + 48
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 144, 4)))
	d = m.T0[E].(func(*base.Module, i, i) i)(m, s, c+28)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if d != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 0
c:
	ae = i(*B(p.Add(a, v(u(c))+44)))
	if ae != 1 {
		goto g
	}
	x = 0
	*I(p.Add(a, v(u(c))+40)) = x
	*B(p.Add(a, v(u(c))+44)) = b(x)
	af = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, af)
	a = m.M
g:
	m.G0 = c + 208
	return 0
d:
	o = n
	goto e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = U
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = ab
	ac = i(*B(p.Add(a, v(u(c))+24)))
	if ac != 1 {
		goto c
	}
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, ad)
	a = m.M
	goto c
b:
	W = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if X != 1 {
		goto i
	}
	Y = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, Y)
	a = m.M
i:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if Z != 1 {
		goto j
	}
	w = 0
	*I(p.Add(a, v(u(c))+40)) = w
	*B(p.Add(a, v(u(c))+44)) = b(w)
	aa = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aa)
	a = m.M
j:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	return 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	G = i(*B(p.Add(a, v(u(l0))+136)))
	if G != 0 {
		goto k
	}
	t = 17820880
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if k == g {
		f = d
		h = e
		goto a
	}
	if g == 0 {
		f = d
		h = e
		goto a
	}
	if g == 15060140 {
		f = d
		h = e
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	K = Fn9471(m, H, J)
	a = m.M
	if K == 0 {
		f = d
		h = e
		goto a
	}
	if k != 15060140 {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 84, 4)))
	N = base.I32_rem_u_s(e, L)
	if N == 0 {
		f = d
		h = e
		goto a
	}
m:
	O = *I(p.Add(a, u(d)))
	P = Fn28755(m, c+8, O, e, k, g, c+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(c))+12))
	f = c + 8
	h = R
a:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	U = Fn52155(m, S, T, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto h
k:
	t = n
	goto l
}
func Fn27929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, c, h, z, k, A, C, D, E, f, l, F, e, G, n i
	var H, K, L, o, N, O, P, Q, R, S, T, U, V, W, q, X i
	var r, Y, Z, aa, d, ab, s, ac i
	var ad, g, ae, t, w j
	x = 0
	y = m.G0
	c = y - 640
	m.G0 = c
	h = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 4))) = h
	*I(p.Add(a, v(u(c))+544)) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))) = b(x)
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+548)) = z
	*I(p.Add(a, v(u(c))+540)) = c + 560
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 84, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l2))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if D != 0 {
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	e = m.T0[F].(func(*base.Module, i, i) i)(m, f, c+540)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 1
	if e == 0 {
		d = n
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ad = Fn27602(m, l0+960, H, K, 0, c+536, c+532, c+531)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = ad
	o = *I(p.Add(a, v(u(c))+532))
	if o == 0 {
		goto c
	}
	N = *I(p.Add(a, v(u(c))+536))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	P = Fn25226(m, c+12, 512, N, o, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+524)) = P
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, u(c))) = R
	*I(p.Add(a, v(u(c))+4)) = c + 12
	Fn52178(m, 1231, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = n
b:
	ab = i(*B(p.Add(a, v(u(c))+556)))
	if ab != 1 {
		goto f
	}
	s = 0
	*I(p.Add(a, v(u(c))+552)) = s
	*B(p.Add(a, v(u(c))+556)) = b(s)
	ac = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, ac)
	a = m.M
f:
	m.G0 = c + 640
	return d
c:
	d = 0
	goto b
d:
	if -1 < g {
		goto g
	}
	r = 1
	Y = *I(p.Add(a, v(u(l2))+4))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 107, 1))))
	if Z != r {
		d = r
		goto b
	}
g:
	t = -1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	w = 1
	if v((t<<(uint(base.I64_extend_i32_u(aa+-1))%64)^t)<<(uint(w)%64)|w) < v(g) {
		d = 1
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = g
	goto c
a:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 1))))
	if W != 1 {
		goto h
	}
	q = 0
	*I(p.Add(a, v(u(c))+552)) = q
	*B(p.Add(a, v(u(c))+556)) = b(q)
	X = *I(p.Add(a, v(u(c))+540))
	Fn9058(m, X)
	a = m.M
h:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return 0
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 132, 4)))
	g = m.T0[T].(func(*base.Module, i) j)(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn28503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, e, c, f, t, n, g, o, H, K, w, L, x, N, O, h i
	var y, P, z, Q, R, S, T, U, A, V, W, X, q, Y, Z, C i
	var D, aa, ab, ac, ad, r, ae, af, ag, ah, E, ai, aj, d, ak, s i
	var al, l i
	var F j
	_ = ae
	G = m.G0
	e = G - 16
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	f = c + 40
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	if n != 2 {
		goto e
	}
	if t != 2 {
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+16))
	o = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if H != K {
		h = o
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if w != L {
		h = o
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if x != N {
		h = o
		goto c
	}
	O = Fn9463(m, g+12, c+52, x+w)
	a = m.M
	h = base.B2i32(O == 0)
c:
	if h != 0 {
		goto g
	}
	y = 0
	Fn52178(m, 1397, y, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	l = 1
d:
	m.G0 = e + 16
	return l
f:
	Fn24167(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if 2 <= u(ak+-3) {
		goto i
	}
	l = 0
	goto d
j:
	E = 1
	ai = *I(p.Add(a, v(u(c))+204))
	if ai != E {
		l = E
		goto d
	}
	goto f
e:
	if t == 0 {
		goto k
	}
	z = 0
	Fn52178(m, 1398, z, z)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 72, 4)))
	if ah != 3 {
		goto j
	}
	goto h
g:
	*I(p.Add(a, v(u(c))+204)) = 1
	goto f
a:
	return 0
k:
	if n == 0 {
		goto l
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n<<2)), 14841520, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = R
	Fn52178(m, 1399, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
l:
	T = *I(p.Add(a, v(u(l1))+64))
	if T != 0 {
		goto m
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 1))))
	if U&1 == 0 {
		goto n
	}
m:
	A = 0
	Fn52178(m, 1400, A, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	W = Fn28311(m, l1, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+204)) = 1
	q = *I(p.Add(a, v(u(l0))+16))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	C = Y + Z + 12
	if C == 0 {
		goto o
	}
	base.MemoryCopy(m, f, q, C)
o:
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 212, 4))) = D
	*B(p.Add(a, v(u(c))+208)) = b(D)
	aa = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, v(u(l1))+v(k[21])))
	ac = Fn28520(m, aa, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 1))) = b(r)
	*B(p.Add(a, v(u(c))+208)) = b(r)
	*I(p.Add(a, v(u(c))+40)) = -1
	*I(p.Add(a, v(u(c))+204)) = r
	ae = Fn28314(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
i:
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = F
	s = 0
	*I(p.Add(a, v(u(d))+588)) = s
	*B(p.Add(a, v(u(d))+76)) = b(s)
	*I(p.Add(a, v(u(d))+72)) = 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = al
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = F
	l = s
	goto d
}
func Fn28545(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, h, k, f, d, l, e, w, n, x, y, z, o, A, C i
	var g, D, q, E, F, G, H, J, K, L, N, r, O, P, Q, R i
	var S, s, T, U, V i
	var W, X j
	_ = J
	t = m.G0
	c = t - 32
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = f
	g = f
b:
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))) = b(D)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if q == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, i))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	G = m.G1
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+384)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 15961
	J = Fn26360(m, H, c+24, 10, 8, c+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto f
	}
	R = i(*B(p.Add(a, v(u(c))+20)))
	S = *I(p.Add(a, v(u(c))+16))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if s == 0 {
		goto g
	}
	T = *I(p.Add(a, v(u(c))+4))
	m.T0[s].(func(*base.Module, i))(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
g:
	m.G0 = c + 32
	return R & 1
c:
	e = m.T0[l].(func(*base.Module, i) i)(m, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = d
	n = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+12)) = h
	*I(p.Add(a, v(u(c))+8)) = k
	*I(p.Add(a, v(u(c))+4)) = e
	if n == 0 {
		g = e
		goto b
	}
	x = m.T0[n].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = x
	g = e
	goto b
a:
	return 0
i:
	z = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto j
	}
	m.T0[o].(func(*base.Module, i))(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto a
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if r == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+4))
	m.T0[r].(func(*base.Module, i))(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
m:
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
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn29673(m, l2, a, l0)
	P = Fn29673(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn29673(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn29673(m, l2, c, l0)
	ac = Fn29673(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn29673(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn29675(m, l0, q, r, s, l2)
	ao = Fn29673(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn29673(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn29673(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn29673(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn29674(m, l0, n, o, l2)
	ak = Fn29673(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn29673(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn29673(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn29685(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn29673(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn29685(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn29685(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn29673(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn29722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn29713(m, l2, a, l0)
	P = Fn29713(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn29713(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 100
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn29713(m, l2, c, l0)
	ac = Fn29713(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn29713(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn29715(m, l0, q, r, s, l2)
	ao = Fn29713(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn29713(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn29713(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn29713(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn29714(m, l0, n, o, l2)
	ak = Fn29713(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn29713(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn29713(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -60
	L = l0 + 100
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn29723(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn29713(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn29723(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 100
	W = v + 260
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn29723(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn29713(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn29890(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, t, b, w, P, x, k, Q, R, y, l, S, T, z, e, U i
	var V, A, f, c, n, g, W, B, o, X, Y, q, Z, r, aa, C i
	var E, F, G, ab, s, ac, H, ad, ae, af, ag, ah, ai, aj, ak, K i
	var h i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, L, ax, ay, az d
	var aA, aB, aC d
	var N, aD j
	_, _, _ = ad, af, ah
	O = m.G0
	t = 64
	b = O - t
	m.G0 = b
	w = l0 + t
	P = m.G0
	x = 16
	k = P - x
	m.G0 = k
	Q = Fn29904(m, l0, w, k+15)
	a = m.M
	m.G0 = k + x
	R = m.G0
	y = 16
	l = R - y
	m.G0 = l
	S = Fn29905(m, l0, w, l+15)
	a = m.M
	m.G0 = l + y
	al = Fn29895(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 4614256656552045848
	z = 0
	*I(p.Add(a, v(u(b))+52)) = z
	*J(p.Add(a, v(u(b))+44)) = 0
	e = z
e:
	if e != 64 {
		goto f
	}
	N = 0
	*J(p.Add(a, u(b))) = N
	*J(p.Add(a, v(u(b))+32)) = N
	Fn29896(m, b+44, b, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	am = *D(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = an
	ao = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(S)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = ap
	V = m.G0
	A = 16
	f = V - A
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 44
	Fn29909(m, f+12)
	a = m.M
	m.G0 = f + A
	m.G0 = b + 64
	return
d:
	return
a:
	e = e + 32
	goto e
b:
	aj = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = m.G0
	K = 16
	h = ak - K
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 44
	Fn29909(m, h+12)
	a = m.M
	m.G0 = h + K
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto d
f:
	c = l0 + e
	n = 0
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if base.F64_ne(aq, d(1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(ar, d(1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_ne(as, d(-1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	g = base.F64_eq(at, d(-1.7976931348623157e+308))
c:
	if g != 0 {
		goto a
	}
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, v(u(b))+32)) = au
	av = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*D(p.Add(a, v(u(b))+24)) = av
	*J(p.Add(a, u(b))) = 4609753056924675352
	W = m.G0
	B = 16
	o = W - B
	m.G0 = o
	X = Fn29441(m, b+32, b, o+15)
	a = m.M
	m.G0 = o + B
	if X != 0 {
		goto a
	}
	aw = Fn29898(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*D(p.Add(a, v(u(b))+16)) = aw
	q = 16
	Z = m.G0
	r = Z - q
	m.G0 = r
	aa = Fn29441(m, b+24, b+q, r+15)
	a = m.M
	m.G0 = r + q
	if aa != 0 {
		goto a
	}
	L = *D(p.Add(a, u(c)))
	ax = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(b))+16)) = ax
	C = b + 56
	E = 16
	F = b + E
	G = 0
	ab = m.G0
	s = ab - E
	m.G0 = s
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	if base.F64_lt(ay, az) == G {
		H = G
		goto g
	}
	ac = Fn29441(m, F, C, s+15)
	a = m.M
	H = ac ^ 1
g:
	m.G0 = s + 16
	if H == 0 {
		goto h
	}
	*D(p.Add(a, u(b))) = L
	aA = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, v(u(b))+8)) = aA
	ad = Fn29899(m, b+44, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aB = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(aB, d(-6.283185307179586))
	*D(p.Add(a, u(b))) = al
	af = Fn29899(m, b+44, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
h:
	*D(p.Add(a, u(b))) = L
	aC = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = aC
	ah = Fn29899(m, b+44, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn30125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn30116(m, l2, a, l0)
	P = Fn30116(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn30116(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn30116(m, l2, c, l0)
	ac = Fn30116(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn30116(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn30118(m, l0, q, r, s, l2)
	ao = Fn30116(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn30116(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn30116(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn30116(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn30117(m, l0, n, o, l2)
	ak = Fn30116(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn30116(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn30116(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn30126(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn30116(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn30126(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn30126(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn30116(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn30160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn30151(m, l2, a, l0)
	P = Fn30151(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn30151(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 100
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn30151(m, l2, c, l0)
	ac = Fn30151(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn30151(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn30153(m, l0, q, r, s, l2)
	ao = Fn30151(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn30151(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn30151(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn30151(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn30152(m, l0, n, o, l2)
	ak = Fn30151(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn30151(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn30151(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -60
	L = l0 + 100
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn30161(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn30151(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn30161(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 100
	W = v + 260
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn30161(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn30151(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn30314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 144
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 144
	a = l0 + O
	f = l0 + 288
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn30305(m, l2, a, l0)
	P = Fn30305(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	au = Fn30305(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
b:
	m.G0 = b + 144
	Q = 0
	B = f
	C = l0 + 432
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(144))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+432, v+288, i(144))
	if u != -288 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(144))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+144 == l1)
a:
	m.G0 = g + 144
	return l
k:
	ab = 144
	c = l0 + ab
	k = l1 + -144
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn30305(m, l2, c, l0)
	ac = Fn30305(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	aE = Fn30305(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
c:
	m.G0 = d + 144
	l = t
	goto a
m:
	N = 144
	q = l0 + N
	r = l0 + 288
	s = l0 + 432
	z = l1 + -144
	an = m.G0
	e = an - N
	m.G0 = e
	Fn30307(m, l0, q, r, s, l2)
	ao = Fn30305(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(144))
	base.MemoryCopy(m, s, z, i(144))
	base.MemoryCopy(m, z, e, i(144))
	ap = Fn30305(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(144))
	base.MemoryCopy(m, r, s, i(144))
	base.MemoryCopy(m, s, e, i(144))
	aq = Fn30305(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(144))
	base.MemoryCopy(m, q, r, i(144))
	base.MemoryCopy(m, r, e, i(144))
	ar = Fn30305(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(144))
	base.MemoryCopy(m, l0, q, i(144))
	base.MemoryCopy(m, q, e, i(144))
d:
	m.G0 = e + 144
	l = t
	goto a
l:
	M = 144
	n = l0 + M
	o = l0 + 288
	y = l1 + -144
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn30306(m, l0, n, o, l2)
	ak = Fn30305(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(144))
	base.MemoryCopy(m, o, y, i(144))
	base.MemoryCopy(m, y, h, i(144))
	al = Fn30305(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(144))
	base.MemoryCopy(m, n, o, i(144))
	base.MemoryCopy(m, o, h, i(144))
	am = Fn30305(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(144))
	base.MemoryCopy(m, l0, n, i(144))
	base.MemoryCopy(m, n, h, i(144))
e:
	m.G0 = h + 144
	l = t
	goto a
j:
	w = l1 + -144
	K = l1 + -108
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(144))
	base.MemoryCopy(m, l0, w, i(144))
	base.MemoryCopy(m, w, g, i(144))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn30315(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(144))
		base.MemoryCopy(m, l0, f, i(144))
		base.MemoryCopy(m, f, b, i(144))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
	av = Fn30305(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	goto b
g:
	aa = 144
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn30315(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 432
	goto s
r:
	U = u + -144
	V = g + 36
	W = v + 180
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn30315(m, g, v+144)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(144))
		base.MemoryCopy(m, l0, k, i(144))
		base.MemoryCopy(m, k, d, i(144))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
	aF = Fn30305(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	goto c
}
func Fn30347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 144
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 144
	a = l0 + O
	f = l0 + 288
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn30338(m, l2, a, l0)
	P = Fn30338(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	au = Fn30338(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
b:
	m.G0 = b + 144
	Q = 0
	B = f
	C = l0 + 432
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 92
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(144))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+432, v+288, i(144))
	if u != -288 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(144))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+144 == l1)
a:
	m.G0 = g + 144
	return l
k:
	ab = 144
	c = l0 + ab
	k = l1 + -144
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn30338(m, l2, c, l0)
	ac = Fn30338(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	aE = Fn30338(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
c:
	m.G0 = d + 144
	l = t
	goto a
m:
	N = 144
	q = l0 + N
	r = l0 + 288
	s = l0 + 432
	z = l1 + -144
	an = m.G0
	e = an - N
	m.G0 = e
	Fn30340(m, l0, q, r, s, l2)
	ao = Fn30338(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(144))
	base.MemoryCopy(m, s, z, i(144))
	base.MemoryCopy(m, z, e, i(144))
	ap = Fn30338(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(144))
	base.MemoryCopy(m, r, s, i(144))
	base.MemoryCopy(m, s, e, i(144))
	aq = Fn30338(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(144))
	base.MemoryCopy(m, q, r, i(144))
	base.MemoryCopy(m, r, e, i(144))
	ar = Fn30338(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(144))
	base.MemoryCopy(m, l0, q, i(144))
	base.MemoryCopy(m, q, e, i(144))
d:
	m.G0 = e + 144
	l = t
	goto a
l:
	M = 144
	n = l0 + M
	o = l0 + 288
	y = l1 + -144
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn30339(m, l0, n, o, l2)
	ak = Fn30338(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(144))
	base.MemoryCopy(m, o, y, i(144))
	base.MemoryCopy(m, y, h, i(144))
	al = Fn30338(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(144))
	base.MemoryCopy(m, n, o, i(144))
	base.MemoryCopy(m, o, h, i(144))
	am = Fn30338(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(144))
	base.MemoryCopy(m, l0, n, i(144))
	base.MemoryCopy(m, n, h, i(144))
e:
	m.G0 = h + 144
	l = t
	goto a
j:
	w = l1 + -144
	K = l1 + -52
	L = l0 + 92
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(144))
	base.MemoryCopy(m, l0, w, i(144))
	base.MemoryCopy(m, w, g, i(144))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn30348(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(144))
		base.MemoryCopy(m, l0, f, i(144))
		base.MemoryCopy(m, f, b, i(144))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
	av = Fn30338(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	goto b
g:
	aa = 144
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn30348(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 432
	goto s
r:
	U = u + -144
	V = g + 92
	W = v + 236
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn30348(m, g, v+144)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(144))
		base.MemoryCopy(m, l0, k, i(144))
		base.MemoryCopy(m, k, d, i(144))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
	aF = Fn30338(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	goto c
}
func Fn30760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn30751(m, l2, a, l0)
	P = Fn30751(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn30751(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn30751(m, l2, c, l0)
	ac = Fn30751(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn30751(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn30753(m, l0, q, r, s, l2)
	ao = Fn30751(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn30751(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn30751(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn30751(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn30752(m, l0, n, o, l2)
	ak = Fn30751(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn30751(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn30751(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn30761(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn30751(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn30761(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn30761(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn30751(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn30964(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -24
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn30966(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn30967(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn30973(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn30966(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn30968(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4032)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 24
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn30969(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn30976(m, b+16, 0)
	a = m.M
	Fn30977(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn30977(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn30976(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn30972(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn31173(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 16 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -16
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn31174(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 3968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn31175(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 3968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn31181(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn31174(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn31176(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 3968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 16
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn31177(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn31184(m, b+16, 0)
	a = m.M
	Fn31185(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31185(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31184(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn31180(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn31623(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 170 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -170
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn31678(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4080)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn31679(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4080)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn31685(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn31678(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn31680(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 170
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn31681(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn31688(m, b+16, 0)
	a = m.M
	Fn31689(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31689(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31688(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn31684(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn31752(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 26 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -26
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn31754(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 3952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn31755(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 3952)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn31761(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn31754(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn31756(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 3952)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 26
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn31757(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn31764(m, b+16, 0)
	a = m.M
	Fn31765(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31765(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn31764(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn31760(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn32136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, C, D, E, F, G, H, o, q, K, r, c, L, N, O i
	var P, Q, R, s, d, S, t, e, T, f, U, V, W, l, X, Y i
	var w, Z, aa, ab, ac, x, g, ad, y, h, n i
	var z, k, ae j
	A = m.G0
	b = A - 80
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) <= u(l7) {
		goto c
	}
	G = Fn32137(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if u(G) <= u(l7) {
		goto c
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = o
	z = 0
	*J(p.Add(a, v(u(b))+64)) = z
	*I(p.Add(a, v(u(b))+60)) = o
	*J(p.Add(a, v(u(b))+52)) = z
	k = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = k
	*J(p.Add(a, v(u(b))+8)) = k
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = k
	q = 10841320
	*I(p.Add(a, u(b))) = q
	*I(p.Add(a, v(u(b))+24)) = q
	K = m.G0
	r = 32
	c = K - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn32138(m, l0, b, b+64, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn32139(m, l1, b, b+52, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn32140(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	ac = m.G0
	x = 16
	g = ac - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 52
	Fn32158(m, g+12)
	a = m.M
	m.G0 = g + x
	ad = m.G0
	y = 16
	h = ad - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 64
	Fn32159(m, h+12)
	a = m.M
	m.G0 = h + y
	n = O
d:
	m.G0 = b + 80
	return n
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = T
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != U {
		goto f
	}
	n = 1
	goto d
a:
	return 0
b:
	Q = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = m.G0
	s = 16
	d = R - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn32158(m, d+12)
	a = m.M
	m.G0 = d + s
	S = m.G0
	t = 16
	e = S - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn32159(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
f:
	Fn32143(m, b, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	Fn32144(m, b+64, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if l == X {
		goto h
	}
	Y = i(*B(p.Add(a, v(u(b))+4)))
	*I(p.Add(a, v(u(b))+64)) = l
	if Y != 0 {
		goto i
	}
	w = 24
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l + w
	Z = Fn32145(m, l2, f, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	n = 0
	goto d
h:
	f = f + 24
	goto e
i:
	w = 0
	goto j
k:
	ab = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = ab + 24
	goto g
}
func Fn32191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, b, q, X, r, g, Y, Z, s, aa, t, h, ab, ac, w, ad i
	var x, j, ae, af, y, z, A, B, C, E, k i
	var F, G, n, f, c, H, e, ag, ah, J, K, L, l, N, o, O d
	var P, ai, Q, R, S, aj, ak, al, T, U, V d
	W = m.G0
	b = W - 16
	m.G0 = b
	F = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	G = *D(p.Add(a, v(u(l2))+16))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_ge(n, f) == 0 {
		goto c
	}
	c = base.F64_sub(G, f)
	H = base.F64_sub(n, f)
	e = base.F64_sub(F, f)
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = H
	*I(p.Add(a, v(u(b))+4)) = 0
	q = 8
	X = m.G0
	r = 16
	g = X - r
	m.G0 = g
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = base.F64_convert_i32_s(Y)
	Z = Fn29441(m, b+q, g+q, g+7)
	a = m.M
	m.G0 = g + r
	if Z != 0 {
		goto e
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	K = ag
f:
	E = 1
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	l = *D(p.Add(a, v(u(b))+8))
	N = base.F64_mul(L, l)
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	if base.F64_gt(N, base.F64_mul(e, o)) != 0 {
		k = E
		goto a
	}
	O = base.F64_mul(l, K)
	P = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 8)))
	if base.F64_lt(O, base.F64_mul(c, P)) != 0 {
		k = E
		goto a
	}
	if base.F64_gt(base.F64_mul(c, o), N) == 0 {
		Q = o
		R = P
		S = L
		goto g
	}
	*D(p.Add(a, v(u(l3))+8)) = l
	*D(p.Add(a, u(l3))) = c
	ai = *D(p.Add(a, v(u(l4))+8))
	Q = l
	R = ai
	S = c
g:
	if base.F64_lt(base.F64_mul(e, R), O) != 0 {
		goto h
	}
	aj = *D(p.Add(a, u(l4)))
	T = Q
	U = aj
	V = S
i:
	k = base.F64_gt(V, T) | base.F64_lt(U, d(0))
a:
	m.G0 = b + 16
	return k
c:
	c = base.F64_sub(f, F)
	H = base.F64_sub(f, n)
	e = base.F64_sub(f, G)
	goto d
b:
	k = 1
	goto a
e:
	*I(p.Add(a, v(u(b))+4)) = 0
	s = 8
	aa = m.G0
	t = 16
	h = aa - t
	m.G0 = h
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = base.F64_convert_i32_s(ab)
	ac = Fn29441(m, l3+s, h+s, h+7)
	a = m.M
	m.G0 = h + t
	if ac == 0 {
		goto j
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_gt(ah, e) != 0 {
		goto b
	}
j:
	*I(p.Add(a, u(b))) = 0
	w = 8
	ad = m.G0
	x = 16
	j = ad - x
	m.G0 = j
	ae = *I(p.Add(a, u(b)))
	*D(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 8))) = base.F64_convert_i32_s(ae)
	af = Fn29441(m, l4+w, j+w, j+7)
	a = m.M
	m.G0 = j + x
	J = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if af == 0 {
		goto k
	}
	if base.F64_lt(J, c) != 0 {
		goto b
	}
k:
	y = 1
	if base.F64_lt(e, d(0)) != 0 {
		goto l
	}
	z = 0
m:
	if base.F64_gt(e, d(0)) != 0 {
		goto n
	}
	A = z
o:
	if base.F64_lt(c, d(0)) != 0 {
		goto p
	}
	B = 0
q:
	if base.F64_gt(c, d(0)) != 0 {
		goto r
	}
	C = B
s:
	if 0 < A*C {
		k = y
		goto a
	}
	K = J
	goto f
l:
	z = -1
	goto m
n:
	A = y
	goto o
p:
	B = -1
	goto q
r:
	C = 1
	goto s
h:
	*D(p.Add(a, v(u(l4))+8)) = l
	*D(p.Add(a, u(l4))) = e
	ak = *D(p.Add(a, v(u(l3))+8))
	al = *D(p.Add(a, u(l3)))
	T = ak
	U = e
	V = al
	goto i
}
func Fn32797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn32788(m, l2, a, l0)
	P = Fn32788(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn32788(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn32788(m, l2, c, l0)
	ac = Fn32788(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn32788(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn32790(m, l0, q, r, s, l2)
	ao = Fn32788(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn32788(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn32788(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn32788(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn32789(m, l0, n, o, l2)
	ak = Fn32788(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn32788(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn32788(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn32798(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn32788(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn32798(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn32798(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn32788(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn32874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, t, O, w, k, P, Q, x, l, R, S, y, e, T, U i
	var z, f, c, n, g, V, A, o, W, X, q, Y, r, Z, B, C i
	var E, F, aa, s, ab, G, ac, ad, ae, af, ag, ah, ai, aj, H, h i
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, K, aw, ax, ay d
	var az, aA, aB d
	var L, aC j
	_, _, _ = ac, ae, ag
	N = m.G0
	b = N - 64
	m.G0 = b
	t = l0 + 96
	O = m.G0
	w = 16
	k = O - w
	m.G0 = k
	P = Fn32879(m, l0, t, k+15)
	a = m.M
	m.G0 = k + w
	Q = m.G0
	x = 16
	l = Q - x
	m.G0 = l
	R = Fn32880(m, l0, t, l+15)
	a = m.M
	m.G0 = l + x
	ak = Fn29895(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = 4614256656552045848
	y = 0
	*I(p.Add(a, v(u(b))+52)) = y
	*J(p.Add(a, v(u(b))+44)) = 0
	e = y
e:
	if e != 96 {
		goto f
	}
	L = 0
	*J(p.Add(a, u(b))) = L
	*J(p.Add(a, v(u(b))+32)) = L
	Fn29896(m, b+44, b, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	al = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = al
	am = *D(p.Add(a, u(b)))
	*D(p.Add(a, v(u(l1))+8)) = am
	an = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = ao
	U = m.G0
	z = 16
	f = U - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 44
	Fn29909(m, f+12)
	a = m.M
	m.G0 = f + z
	m.G0 = b + 64
	return
d:
	return
a:
	e = e + 48
	goto e
b:
	ai = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aj = m.G0
	H = 16
	h = aj - H
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 44
	Fn29909(m, h+12)
	a = m.M
	m.G0 = h + H
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto d
f:
	c = l0 + e
	n = 0
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_ne(ap, d(1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	if base.F64_ne(aq, d(1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if base.F64_ne(ar, d(-1.7976931348623157e+308)) != 0 {
		g = n
		goto c
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	g = base.F64_eq(as, d(-1.7976931348623157e+308))
c:
	if g != 0 {
		goto a
	}
	at = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, v(u(b))+32)) = at
	au = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*D(p.Add(a, v(u(b))+24)) = au
	*J(p.Add(a, u(b))) = 4609753056924675352
	V = m.G0
	A = 16
	o = V - A
	m.G0 = o
	W = Fn29441(m, b+32, b, o+15)
	a = m.M
	m.G0 = o + A
	if W != 0 {
		goto a
	}
	av = Fn29898(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*D(p.Add(a, v(u(b))+16)) = av
	q = 16
	Y = m.G0
	r = Y - q
	m.G0 = r
	Z = Fn29441(m, b+24, b+q, r+15)
	a = m.M
	m.G0 = r + q
	if Z != 0 {
		goto a
	}
	K = *D(p.Add(a, v(u(c))+8))
	aw = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, v(u(b))+16)) = aw
	B = b + 56
	C = 16
	E = b + C
	F = 0
	aa = m.G0
	s = aa - C
	m.G0 = s
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ay = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if base.F64_lt(ax, ay) == F {
		G = F
		goto g
	}
	ab = Fn29441(m, E, B, s+15)
	a = m.M
	G = ab ^ 1
g:
	m.G0 = s + 16
	if G == 0 {
		goto h
	}
	*D(p.Add(a, u(b))) = K
	az = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, v(u(b))+8)) = az
	ac = Fn29899(m, b+44, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	aA = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = base.F64_add(aA, d(-6.283185307179586))
	*D(p.Add(a, u(b))) = ak
	ae = Fn29899(m, b+44, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
h:
	*D(p.Add(a, u(b))) = K
	aB = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, v(u(b))+8)) = aB
	ag = Fn29899(m, b+44, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn32998(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 24 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -24
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn33000(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn33001(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn33007(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn33000(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn33002(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4032)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 24
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn33003(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn33010(m, b+16, 0)
	a = m.M
	Fn33011(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33011(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33010(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn33006(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn33202(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 16 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -16
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn33203(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 3968)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn33204(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 3968)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn33210(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn33203(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn33205(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 3968)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 16
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn33206(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn33213(m, b+16, 0)
	a = m.M
	Fn33214(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33214(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33213(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn33209(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn33558(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 170 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -170
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn33613(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4080)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn33614(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4080)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn33620(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn33613(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn33615(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4080)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 170
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn33616(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn33623(m, b+16, 0)
	a = m.M
	Fn33624(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33624(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33623(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn33619(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn33678(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 26 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -26
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn33680(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 3952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn33681(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 3952)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn33687(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn33680(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn33682(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 3952)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 26
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn33683(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn33690(m, b+16, 0)
	a = m.M
	Fn33691(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33691(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn33690(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn33686(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn34086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var A, b, C, D, E, F, G, H, o, q, K, r, c, L, N, O i
	var P, Q, R, s, d, S, t, e, T, f, U, V, W, l, X, Y i
	var w, Z, aa, ab, ac, x, g, ad, y, h, n i
	var z, k, ae j
	A = m.G0
	b = A - 80
	m.G0 = b
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 44, 4)))
	E = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u(E) <= u(l7) {
		goto c
	}
	G = Fn34087(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if u(G) <= u(l7) {
		goto c
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = o
	z = 0
	*J(p.Add(a, v(u(b))+64)) = z
	*I(p.Add(a, v(u(b))+60)) = o
	*J(p.Add(a, v(u(b))+52)) = z
	k = 9221120237041090560
	*J(p.Add(a, v(u(b))+16)) = k
	*J(p.Add(a, v(u(b))+8)) = k
	*J(p.Add(a, v(u(b))+40)) = k
	*J(p.Add(a, v(u(b))+32)) = k
	q = 10841392
	*I(p.Add(a, u(b))) = q
	*I(p.Add(a, v(u(b))+24)) = q
	K = m.G0
	r = 32
	c = K - r
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + 8
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + r
	Fn34088(m, l0, b, b+64, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	Fn34089(m, l1, b, b+52, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn34090(m, b, b+64, b+52, 0, l7, l2, l3, l4, l5, l6, b+79)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	ac = m.G0
	x = 16
	g = ac - x
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 52
	Fn34109(m, g+12)
	a = m.M
	m.G0 = g + x
	ad = m.G0
	y = 16
	h = ad - y
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 64
	Fn34110(m, h+12)
	a = m.M
	m.G0 = h + y
	n = O
d:
	m.G0 = b + 80
	return n
c:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = T
e:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != U {
		goto f
	}
	n = 1
	goto d
a:
	return 0
b:
	Q = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = m.G0
	s = 16
	d = R - s
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b + 52
	Fn34109(m, d+12)
	a = m.M
	m.G0 = d + s
	S = m.G0
	t = 16
	e = S - t
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 64
	Fn34110(m, e+12)
	a = m.M
	m.G0 = e + t
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
f:
	Fn34093(m, b, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	Fn34094(m, b+64, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	if l == X {
		goto h
	}
	Y = i(*B(p.Add(a, v(u(b))+4)))
	*I(p.Add(a, v(u(b))+64)) = l
	if Y != 0 {
		goto i
	}
	w = 24
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4))) = l + w
	Z = Fn34095(m, l2, f, b+64)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto k
	}
	n = 0
	goto d
h:
	f = f + 24
	goto e
i:
	w = 0
	goto j
k:
	ab = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(b))) = ab + 24
	goto g
}
func Fn35362(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 25 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -25
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn35364(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4000)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn35365(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn35371(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn35364(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn35366(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4000)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 25
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn35367(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn35374(m, b+16, 0)
	a = m.M
	Fn35375(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35375(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35374(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn35370(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn35466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var E, c, F, G, H, K, L, N, r, s, O, t, d, P, Q, R i
	var S, T, U, w, e, V, x, f, W, g, X, Y, Z, n, aa, ab i
	var y, z, ac, ad, ae, af, o, ag, ah, A, h, ai, C, k, q i
	var D, l, aj j
	E = m.G0
	c = E - 80
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(H) <= u(l7) {
		goto c
	}
	L = Fn35467(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u(L) <= u(l7) {
		goto c
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = r
	D = 0
	*J(p.Add(a, v(u(c))+64)) = D
	*I(p.Add(a, v(u(c))+60)) = r
	*J(p.Add(a, v(u(c))+52)) = D
	l = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, v(u(c))+8)) = l
	*J(p.Add(a, v(u(c))+40)) = l
	*J(p.Add(a, v(u(c))+32)) = l
	s = 10841320
	*I(p.Add(a, u(c))) = s
	*I(p.Add(a, v(u(c))+24)) = s
	O = m.G0
	t = 32
	d = O - t
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(d))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = d
	*I(p.Add(a, v(u(d))+20)) = d + 8
	Fn30816(m, d+16)
	a = m.M
	m.G0 = d + t
	Fn35468(m, l0, c, c+64, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn35469(m, l1, c, c+52, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn35470(m, c, c+64, c+52, 0, l7, l2, l3, l4, l5, l6, c+79)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	ah = m.G0
	A = 16
	h = ah - A
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 52
	Fn32158(m, h+12)
	a = m.M
	m.G0 = h + A
	ai = m.G0
	C = 16
	k = ai - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 64
	Fn32159(m, k+12)
	a = m.M
	m.G0 = k + C
	q = R
d:
	m.G0 = c + 80
	return q
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = W
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != X {
		goto g
	}
	q = 1
	goto d
a:
	return 0
b:
	T = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = m.G0
	w = 16
	e = U - w
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c + 52
	Fn32158(m, e+12)
	a = m.M
	m.G0 = e + w
	V = m.G0
	x = 16
	f = V - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn32159(m, f+12)
	a = m.M
	m.G0 = f + x
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
g:
	Fn35471(m, c, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	Fn35472(m, c+64, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if n == aa {
		goto i
	}
	ab = i(*B(p.Add(a, v(u(c))+4)))
	*I(p.Add(a, v(u(c))+64)) = n
	if ab != 0 {
		goto j
	}
	y = 24
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = n + y
	z = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ac != 0 {
		o = z
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ae = Fn32200(m, g, c+64, ad)
	a = m.M
	if ae != 0 {
		o = z
		goto e
	}
	af = 1
	*B(p.Add(a, u(l2))) = b(af)
	o = 0
e:
	if o != 0 {
		goto l
	}
	q = 0
	goto d
i:
	g = g + 24
	goto f
j:
	y = 0
	goto k
l:
	ag = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ag + 24
	goto h
}
func Fn35582(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 28 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -28
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn35584(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn35585(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn35591(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn35584(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn35586(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4032)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 28
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn35587(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn35594(m, b+16, 0)
	a = m.M
	Fn35595(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35595(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35594(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn35590(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn35750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aa, c, l, n, ab, E, ac, ad, ae, af, g, o, F, G, ag, ah i
	var H, e, K, q, r, L, s, t, ai, N, aj, ak, al, O, am, an i
	var ao, ap, h, w, P, Q, aq, ar, R, f, S, x, y, T, z, A i
	var as, U, at, au, V, W, k, C, d, av, D, aw, ax, X, Y, Z i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN j
	var aO, aP, aQ, aR, aS, aT, aU, aV j
	aa = m.G0
	c = aa - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	n = *I(p.Add(a, v(u(l4))+244))
	if n != 1 {
		goto c
	}
	ab = Fn30044(m, l0)
	a = m.M
	if ab == 2 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn30035(m, l5)
	a = m.M
	af = Fn30039(m, l5, ac, ad, ae)
	a = m.M
	g = c + 8
	o = l4 + 56
	F = af + 1
	if 2 < u(F) {
		H = 3
		goto h
	}
	G = F << 2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = ag
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 10845148, 4)))
	H = ah
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = H
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	*J(p.Add(a, u(g))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8)))
	*J(p.Add(a, v(u(g))+56)) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aF
	e = c + 8
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	switch K + -2 {
	case 0:
		goto i
	case 1:
		q = 2
		goto d
	default:
		r = K
	}
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch L + -2 {
	case 0:
		goto k
	case 1:
		s = 2
		goto e
	default:
		t = L
	}
l:
	if u(r+-1) < 2 {
		goto m
	}
	if 1 < u(t+-1) {
		goto n
	}
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = ai
n:
	N = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 1))) = b(base.B2i32(t != N))
	*B(p.Add(a, v(u(e))+92)) = b(base.B2i32(r != N))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, aj, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	if l != 1 {
		goto o
	}
	al = Fn30044(m, l1)
	a = m.M
	if al == 2 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ao = Fn30038(m, l5)
	a = m.M
	ap = Fn30039(m, l5, am, an, ao)
	a = m.M
	h = c + 8
	w = l4 + 56
	P = ap + 1
	if 2 < u(P) {
		R = 3
		goto p
	}
	Q = P << 2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 10845148, 4)))
	R = ar
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = R
	X = 72
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l4+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, u(h))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8))) = aL
	Y = 136
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l4+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aN
	f = c + 8
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	switch S + -2 {
	case 0:
		goto q
	case 1:
		x = 2
		goto f
	default:
		y = S
	}
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	switch T + -2 {
	case 0:
		goto s
	case 1:
		z = 2
		goto g
	default:
		A = T
	}
t:
	if u(y+-1) < 2 {
		goto u
	}
	if 1 < u(A+-1) {
		goto v
	}
u:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(f))+16)) = as
v:
	U = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 1))) = b(base.B2i32(A != U))
	*B(p.Add(a, v(u(f))+92)) = b(base.B2i32(y != U))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, at, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
a:
	m.G0 = c + 176
	return
d:
	*I(p.Add(a, v(u(e))+32)) = q
	r = q
	goto j
i:
	q = 1
	goto d
e:
	*I(p.Add(a, v(u(e))+96)) = s
	t = s
	goto l
k:
	s = 1
	goto e
b:
	return
o:
	if n != 0 {
		goto w
	}
	if l == -1 {
		goto x
	}
w:
	if n != -1 {
		goto a
	}
	if l != 0 {
		goto a
	}
x:
	V = 5
	*I(p.Add(a, v(u(c))+104)) = V
	*I(p.Add(a, v(u(c))+40)) = V
	W = 64
	k = l4 + W
	C = 0
	d = l4 + 120
y:
	av = *I(p.Add(a, v(u(l4))+56))
	if u(av) <= u(C) {
		goto a
	}
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aO
	D = 8
	Z = 16
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(k+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Z)), 0, 8))) = aP
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = aQ
	aR = *J(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aR
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aS
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aT
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aU
	*I(p.Add(a, v(u(c))+24)) = 5
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = aV
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, aw, c+D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	k = k + 16
	C = C + 1
	d = d + 56
	goto y
f:
	*I(p.Add(a, v(u(f))+32)) = x
	y = x
	goto r
q:
	x = 1
	goto f
g:
	*I(p.Add(a, v(u(f))+96)) = z
	A = z
	goto t
s:
	z = 1
	goto g
}
func Fn35761(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 25 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -25
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn35763(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4000)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn35764(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn35770(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn35763(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn35765(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4000)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 25
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn35766(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn35773(m, b+16, 0)
	a = m.M
	Fn35774(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35774(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35773(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn35769(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn35840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var E, c, F, G, H, K, L, N, r, s, O, t, d, P, Q, R i
	var S, T, U, w, e, V, x, f, W, g, X, Y, Z, n, aa, ab i
	var y, z, ac, ad, ae, af, o, ag, ah, A, h, ai, C, k, q i
	var D, l, aj j
	E = m.G0
	c = E - 80
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 44, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u(H) <= u(l7) {
		goto c
	}
	L = Fn35841(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if u(L) <= u(l7) {
		goto c
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = r
	D = 0
	*J(p.Add(a, v(u(c))+64)) = D
	*I(p.Add(a, v(u(c))+60)) = r
	*J(p.Add(a, v(u(c))+52)) = D
	l = 9221120237041090560
	*J(p.Add(a, v(u(c))+16)) = l
	*J(p.Add(a, v(u(c))+8)) = l
	*J(p.Add(a, v(u(c))+40)) = l
	*J(p.Add(a, v(u(c))+32)) = l
	s = 10841392
	*I(p.Add(a, u(c))) = s
	*I(p.Add(a, v(u(c))+24)) = s
	O = m.G0
	t = 32
	d = O - t
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(d))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = d
	*I(p.Add(a, v(u(d))+20)) = d + 8
	Fn32855(m, d+16)
	a = m.M
	m.G0 = d + t
	Fn35842(m, l0, c, c+64, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn35843(m, l1, c, c+52, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn35844(m, c, c+64, c+52, 0, l7, l2, l3, l4, l5, l6, c+79)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	ah = m.G0
	A = 16
	h = ah - A
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = c + 52
	Fn34109(m, h+12)
	a = m.M
	m.G0 = h + A
	ai = m.G0
	C = 16
	k = ai - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = c + 64
	Fn34110(m, k+12)
	a = m.M
	m.G0 = k + C
	q = R
d:
	m.G0 = c + 80
	return q
c:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = W
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g != X {
		goto g
	}
	q = 1
	goto d
a:
	return 0
b:
	T = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = m.G0
	w = 16
	e = U - w
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c + 52
	Fn34109(m, e+12)
	a = m.M
	m.G0 = e + w
	V = m.G0
	x = 16
	f = V - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 64
	Fn34110(m, f+12)
	a = m.M
	m.G0 = f + x
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
g:
	Fn35845(m, c, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
h:
	Fn35846(m, c+64, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if n == aa {
		goto i
	}
	ab = i(*B(p.Add(a, v(u(c))+4)))
	*I(p.Add(a, v(u(c))+64)) = n
	if ab != 0 {
		goto j
	}
	y = 24
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = n + y
	z = 1
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ac != 0 {
		o = z
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ae = Fn34159(m, g, c+64, ad)
	a = m.M
	if ae != 0 {
		o = z
		goto e
	}
	af = 1
	*B(p.Add(a, u(l2))) = b(af)
	o = 0
e:
	if o != 0 {
		goto l
	}
	q = 0
	goto d
i:
	g = g + 24
	goto f
j:
	y = 0
	goto k
l:
	ag = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ag + 24
	goto h
}
func Fn35922(m *base.Module, l0 int32) {
	a := m.M
	var z, b, h, k, A, B, l, C, n, d, o, q, D, E, F, r i
	var s, c, G, t, H, K, L, e, w, N, f, O, x, P, Q, R i
	var g, S, T, U, V, y, W, X i
	var Y, Z, aa, ab, ac j
	z = m.G0
	b = z - 48
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(h) < 28 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+16)) = h + -28
	k = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = k + 4
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = A
	Fn35924(m, l0, b+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	l = *I(p.Add(a, v(u(l0))+8))
	C = *I(p.Add(a, v(u(l0))+4))
	n = l - C
	d = *I(p.Add(a, v(u(l0))+12))
	o = *I(p.Add(a, u(l0)))
	q = d - o
	if u(q) <= u(n) {
		goto f
	}
	if d == l {
		goto g
	}
	D = Fn9012(m, 4032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = D
	Fn35925(m, l0, b+28)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
g:
	T = Fn9012(m, 4032)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = T
	Fn35931(m, l0, b+28)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = y + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = W
	Fn35924(m, l0, b+28)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
f:
	r = 1
	if d == o {
		goto h
	}
	s = q >> (uint(r) % 32)
i:
	c = Fn35926(m, b+28, s, n>>2, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = Fn9012(m, 4032)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 28
	*I(p.Add(a, v(u(b))+20)) = l0
	*I(p.Add(a, v(u(b))+16)) = t
	*I(p.Add(a, v(u(b))+12)) = t
	Fn35927(m, c, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+16)) = 0
	L = *I(p.Add(a, v(u(l0))+8))
	e = L
j:
	w = *I(p.Add(a, v(u(l0))+4))
	if e != w {
		goto k
	}
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	N = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(c))) = N
	*I(p.Add(a, v(u(c))+4)) = w
	*J(p.Add(a, u(l0))) = Y
	Z = *J(p.Add(a, v(u(l0))+8))
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	*J(p.Add(a, v(u(c))+8)) = Z
	Fn35934(m, b+16, 0)
	a = m.M
	Fn35935(m, c)
	a = m.M
	f = *I(p.Add(a, u(c)))
	if f == 0 {
		goto l
	}
	O = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, f, O-f)
	a = m.M
l:
	goto b
h:
	s = r
	goto i
c:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35935(m, c)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto m
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, g, S-g)
	a = m.M
m:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
d:
	Q = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn35934(m, b+16, 0)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto c
k:
	x = e + -4
	Fn35930(m, c, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	e = x
	goto j
}
func Fn36720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, H, e, K, f, g, L, h, N, k, b, O, l, n, o, P d
	var q, r, Q, s, R, t, S, w, T, x, U d
	var V, W, X, Y, Z, aa, ab, ac j
	var y, z, A, B, C, E, F, G i
	c = d(0)
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = V | 2199023255552
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		e = c
	} else {
		H = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
		e = H
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, v(u(l1))+16)) = W | 2199023255552
	z = *I(p.Add(a, v(u(l1))+8))
	if z == 0 {
		f = c
	} else {
		K = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
		f = K
	}
	X = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = X | 2199023255552
	g = d(0)
	A = *I(p.Add(a, v(u(l0))+8))
	if A == 0 {
		h = g
	} else {
		L = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		h = L
	}
	Y = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = Y | 2199023255552
	B = *I(p.Add(a, v(u(l1))+8))
	if B == 0 {
		k = g
	} else {
		N = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
		k = N
	}
	b = d(0)
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = base.F64_sub(e, f)
	n = base.F64_sub(h, k)
	o = base.F64_sqrt(base.F64_add(base.F64_mul(l, l), base.F64_add(base.F64_mul(n, n), b)))
	*D(p.Add(a, u(l2))) = base.F64_add(O, o)
	Z = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = Z | 2199023255552
	C = *I(p.Add(a, v(u(l0))+8))
	if C == 0 {
		q = b
	} else {
		P = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		q = P
	}
	r = base.F64_mul(o, d(0.5))
	aa = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = aa | 2199023255552
	E = *I(p.Add(a, v(u(l1))+8))
	if E == 0 {
		s = b
	} else {
		Q = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
		s = Q
	}
	R = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, v(u(l2))+8)) = base.F64_add(R, base.F64_mul(r, base.F64_add(q, s)))
	ab = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ab | 2199023255552
	t = d(0)
	F = *I(p.Add(a, v(u(l0))+8))
	if F == 0 {
		w = t
	} else {
		S = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
		w = S
	}
	ac = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, v(u(l1))+16)) = ac | 2199023255552
	G = *I(p.Add(a, v(u(l1))+8))
	if G == 0 {
		x = t
	} else {
		T = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
		x = T
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, v(u(l2))+16)) = base.F64_add(U, base.F64_mul(r, base.F64_add(w, x)))
	return
}
func Fn37238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 144
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 144
	a = l0 + O
	f = l0 + 288
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn37229(m, l2, a, l0)
	P = Fn37229(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	au = Fn37229(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
b:
	m.G0 = b + 144
	Q = 0
	B = f
	C = l0 + 432
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(144))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+432, v+288, i(144))
	if u != -288 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(144))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+144 == l1)
a:
	m.G0 = g + 144
	return l
k:
	ab = 144
	c = l0 + ab
	k = l1 + -144
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn37229(m, l2, c, l0)
	ac = Fn37229(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	aE = Fn37229(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
c:
	m.G0 = d + 144
	l = t
	goto a
m:
	N = 144
	q = l0 + N
	r = l0 + 288
	s = l0 + 432
	z = l1 + -144
	an = m.G0
	e = an - N
	m.G0 = e
	Fn37231(m, l0, q, r, s, l2)
	ao = Fn37229(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(144))
	base.MemoryCopy(m, s, z, i(144))
	base.MemoryCopy(m, z, e, i(144))
	ap = Fn37229(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(144))
	base.MemoryCopy(m, r, s, i(144))
	base.MemoryCopy(m, s, e, i(144))
	aq = Fn37229(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(144))
	base.MemoryCopy(m, q, r, i(144))
	base.MemoryCopy(m, r, e, i(144))
	ar = Fn37229(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(144))
	base.MemoryCopy(m, l0, q, i(144))
	base.MemoryCopy(m, q, e, i(144))
d:
	m.G0 = e + 144
	l = t
	goto a
l:
	M = 144
	n = l0 + M
	o = l0 + 288
	y = l1 + -144
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn37230(m, l0, n, o, l2)
	ak = Fn37229(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(144))
	base.MemoryCopy(m, o, y, i(144))
	base.MemoryCopy(m, y, h, i(144))
	al = Fn37229(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(144))
	base.MemoryCopy(m, n, o, i(144))
	base.MemoryCopy(m, o, h, i(144))
	am = Fn37229(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(144))
	base.MemoryCopy(m, l0, n, i(144))
	base.MemoryCopy(m, n, h, i(144))
e:
	m.G0 = h + 144
	l = t
	goto a
j:
	w = l1 + -144
	K = l1 + -108
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(144))
	base.MemoryCopy(m, l0, w, i(144))
	base.MemoryCopy(m, w, g, i(144))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn37239(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(144))
		base.MemoryCopy(m, l0, f, i(144))
		base.MemoryCopy(m, f, b, i(144))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
	av = Fn37229(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	goto b
g:
	aa = 144
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn37239(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 432
	goto s
r:
	U = u + -144
	V = g + 36
	W = v + 180
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn37239(m, g, v+144)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(144))
		base.MemoryCopy(m, l0, k, i(144))
		base.MemoryCopy(m, k, d, i(144))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
	aF = Fn37229(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	goto c
}
func Fn37260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 144
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 144
	a = l0 + O
	f = l0 + 288
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn37251(m, l2, a, l0)
	P = Fn37251(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	au = Fn37251(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
b:
	m.G0 = b + 144
	Q = 0
	B = f
	C = l0 + 432
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 92
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(144))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+432, v+288, i(144))
	if u != -288 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(144))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+144 == l1)
a:
	m.G0 = g + 144
	return l
k:
	ab = 144
	c = l0 + ab
	k = l1 + -144
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn37251(m, l2, c, l0)
	ac = Fn37251(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	aE = Fn37251(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
c:
	m.G0 = d + 144
	l = t
	goto a
m:
	N = 144
	q = l0 + N
	r = l0 + 288
	s = l0 + 432
	z = l1 + -144
	an = m.G0
	e = an - N
	m.G0 = e
	Fn37253(m, l0, q, r, s, l2)
	ao = Fn37251(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(144))
	base.MemoryCopy(m, s, z, i(144))
	base.MemoryCopy(m, z, e, i(144))
	ap = Fn37251(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(144))
	base.MemoryCopy(m, r, s, i(144))
	base.MemoryCopy(m, s, e, i(144))
	aq = Fn37251(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(144))
	base.MemoryCopy(m, q, r, i(144))
	base.MemoryCopy(m, r, e, i(144))
	ar = Fn37251(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(144))
	base.MemoryCopy(m, l0, q, i(144))
	base.MemoryCopy(m, q, e, i(144))
d:
	m.G0 = e + 144
	l = t
	goto a
l:
	M = 144
	n = l0 + M
	o = l0 + 288
	y = l1 + -144
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn37252(m, l0, n, o, l2)
	ak = Fn37251(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(144))
	base.MemoryCopy(m, o, y, i(144))
	base.MemoryCopy(m, y, h, i(144))
	al = Fn37251(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(144))
	base.MemoryCopy(m, n, o, i(144))
	base.MemoryCopy(m, o, h, i(144))
	am = Fn37251(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(144))
	base.MemoryCopy(m, l0, n, i(144))
	base.MemoryCopy(m, n, h, i(144))
e:
	m.G0 = h + 144
	l = t
	goto a
j:
	w = l1 + -144
	K = l1 + -52
	L = l0 + 92
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(144))
	base.MemoryCopy(m, l0, w, i(144))
	base.MemoryCopy(m, w, g, i(144))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn37261(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(144))
		base.MemoryCopy(m, l0, f, i(144))
		base.MemoryCopy(m, f, b, i(144))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(144))
	base.MemoryCopy(m, l0, a, i(144))
	base.MemoryCopy(m, a, b, i(144))
	av = Fn37251(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(144))
	base.MemoryCopy(m, a, f, i(144))
	base.MemoryCopy(m, f, b, i(144))
	goto b
g:
	aa = 144
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn37261(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 432
	goto s
r:
	U = u + -144
	V = g + 92
	W = v + 236
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn37261(m, g, v+144)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(144))
		base.MemoryCopy(m, l0, k, i(144))
		base.MemoryCopy(m, k, d, i(144))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(144))
	base.MemoryCopy(m, l0, c, i(144))
	base.MemoryCopy(m, c, d, i(144))
	aF = Fn37251(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(144))
	base.MemoryCopy(m, c, k, i(144))
	base.MemoryCopy(m, k, d, i(144))
	goto c
}
func Fn38236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, h, w, an, z, O, P, ao, ap, Q, R, aq, ar, as, at, au i
	var A, o, q, E, av, k, aw, ax, ay, r, s, t, F, az, f, aA i
	var aB, aC, aD, b, j, aE, c, aF, S, aG, aH, T, g, G, x, H i
	var J, K, L, N, U, V, W, aI, aJ, X, Y, Z, aK, aL, aM, aN i
	var aO, B, C, y, aa, ab, ac, ad, ae, aP, aQ, af, ag, aR, aS, aT i
	var aU, aV, D, ah, ai, aj, ak, d, l, aW, e, aX, al, aY, aZ, n i
	am = m.G0
	h = am - 176
	m.G0 = h
	w = 1
	an = base.I32_div_s(l1-l0, i(168))
	switch an {
	case 0, 1:
		n = w
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	b = l0 + 168
	j = l0 + 336
	aE = m.G0
	c = aE - 176
	m.G0 = c
	aF = Fn38231(m, b, l0)
	a = m.M
	S = Fn38231(m, j, b)
	a = m.M
	if aF != 0 {
		goto n
	}
	if S == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	aG = Fn38231(m, b, l0)
	a = m.M
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
b:
	m.G0 = c + 176
	T = 0
	G = l0 + 504
	H = j
	K = T
	N = T
	g = G
	x = H
	J = K
	L = N
o:
	if g == l1 {
		n = 1
		goto a
	}
	U = 36
	V = g + U
	W = x + U
	aI = Fn29683(m, V, W)
	a = m.M
	if aI == 0 {
		goto p
	}
	B = 1
e:
	if B == 0 {
		aj = L
		goto i
	}
	base.MemoryCopy(m, h+8, g, i(168))
	C = J
q:
	y = l0 + C
	base.MemoryCopy(m, y+504, y+336, i(164))
	if C != -336 {
		goto r
	}
	ah = l0
s:
	base.MemoryCopy(m, ah, h+8, i(164))
	ai = L + 1
	if ai != 8 {
		aj = ai
		goto i
	}
	n = base.B2i32(g+168 == l1)
a:
	m.G0 = h + 176
	return n
k:
	d = l0 + 168
	l = l1 + -168
	aW = m.G0
	e = aW - 176
	m.G0 = e
	aX = Fn38231(m, d, l0)
	a = m.M
	al = Fn38231(m, l, d)
	a = m.M
	if aX != 0 {
		goto t
	}
	if al == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	aY = Fn38231(m, d, l0)
	a = m.M
	if aY == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
c:
	m.G0 = e + 176
	n = w
	goto a
m:
	r = l0 + 168
	s = l0 + 336
	t = l0 + 504
	F = l1 + -168
	az = m.G0
	f = az - 176
	m.G0 = f
	Fn38232(m, l0, r, s, t)
	a = m.M
	aA = Fn38231(m, F, t)
	a = m.M
	if aA == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, t, i(168))
	base.MemoryCopy(m, t, F, i(164))
	base.MemoryCopy(m, F, f+8, i(164))
	aB = Fn38231(m, t, s)
	a = m.M
	if aB == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, f+8, i(164))
	aC = Fn38231(m, s, r)
	a = m.M
	if aC == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, r, i(168))
	base.MemoryCopy(m, r, s, i(164))
	base.MemoryCopy(m, s, f+8, i(164))
	aD = Fn38231(m, r, l0)
	a = m.M
	if aD == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, r, i(164))
	base.MemoryCopy(m, r, f+8, i(164))
d:
	m.G0 = f + 176
	n = w
	goto a
l:
	o = l0 + 168
	q = l0 + 336
	E = l1 + -168
	av = m.G0
	k = av - 176
	m.G0 = k
	Fn38235(m, l0, o, q)
	a = m.M
	aw = Fn38231(m, E, q)
	a = m.M
	if aw == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, E, i(164))
	base.MemoryCopy(m, E, k+8, i(164))
	ax = Fn38231(m, q, o)
	a = m.M
	if ax == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
	ay = Fn38231(m, o, l0)
	a = m.M
	if ay == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, o, i(164))
	base.MemoryCopy(m, o, k+8, i(164))
f:
	m.G0 = k + 176
	n = w
	goto a
j:
	z = l1 + -168
	O = l1 + -132
	P = l0 + 36
	ao = Fn29683(m, O, P)
	a = m.M
	if ao == 0 {
		goto u
	}
	A = 1
g:
	if A == 0 {
		n = w
		goto a
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, z, i(164))
	base.MemoryCopy(m, z, h+8, i(164))
	n = w
	goto a
u:
	ap = Fn29684(m, O, P)
	a = m.M
	if ap == 0 {
		A = 0
		goto g
	}
	Q = l1 + -112
	R = l0 + 56
	aq = Fn29687(m, Q, R)
	a = m.M
	if aq == 0 {
		goto v
	}
	ar = Fn29651(m, z, l0)
	a = m.M
	if ar != 0 {
		as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
		at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		A = base.B2i32(as < at)
		goto g
	}
v:
	au = Fn29606(m, Q, R)
	a = m.M
	A = au
	goto g
n:
	if S != 0 {
		base.MemoryCopy(m, c+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, c+8, i(164))
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
	aH = Fn38231(m, j, b)
	a = m.M
	if aH == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	goto b
i:
	ak = 168
	G = g + ak
	H = g
	K = J + ak
	N = aj
	g = G
	x = H
	J = K
	L = N
	goto o
p:
	aJ = Fn29684(m, V, W)
	a = m.M
	if aJ == 0 {
		B = 0
		goto e
	}
	X = 56
	Y = g + X
	Z = x + X
	aK = Fn29687(m, Y, Z)
	a = m.M
	if aK == 0 {
		goto w
	}
	aL = Fn29651(m, g, x)
	a = m.M
	if aL != 0 {
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
		B = base.B2i32(aM < aN)
		goto e
	}
w:
	aO = Fn29606(m, Y, Z)
	a = m.M
	B = aO
	goto e
x:
	ah = l0 + aa + 504
	goto s
r:
	aa = C + -168
	ab = h + 8
	ac = y + 168
	ad = h + 44
	ae = y + 204
	aP = Fn29683(m, ad, ae)
	a = m.M
	if aP == 0 {
		goto y
	}
	D = 1
h:
	if D != 0 {
		C = aa
		goto q
	}
	goto x
y:
	aQ = Fn29684(m, ad, ae)
	a = m.M
	if aQ == 0 {
		D = 0
		goto h
	}
	af = h + 64
	ag = y + 224
	aR = Fn29687(m, af, ag)
	a = m.M
	if aR == 0 {
		goto z
	}
	aS = Fn29651(m, ab, ac)
	a = m.M
	if aS != 0 {
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 104, 4)))
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 104, 4)))
		D = base.B2i32(aT < aU)
		goto h
	}
z:
	aV = Fn29606(m, af, ag)
	a = m.M
	D = aV
	goto h
t:
	if al != 0 {
		base.MemoryCopy(m, e+8, l0, i(168))
		base.MemoryCopy(m, l0, l, i(164))
		base.MemoryCopy(m, l, e+8, i(164))
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	aZ = Fn38231(m, l, d)
	a = m.M
	if aZ == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	goto c
}
func Fn38243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, g, x, aA, y, aB, aC, Q, R, aD, aE, S, T, aF, aG, U i
	var V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, aP, z, q, r, G i
	var aQ, k, aR, aS, aT, s, t, w, H, aU, h, aV, aW, aX, aY, c i
	var j, aZ, d, a0, Y, a1, a2, Z, b, J, l, K, L, N, O, P i
	var a3, a4, aa, ab, ac, a5, a6, ad, ae, af, a7, a8, ag, ah, ai, a9 i
	var ba, aj, bb, bc, ak, bd, be, bf, bg, bh, A, D, B, al, E, F i
	var bi, bj, am, an, bk, bl, ao, ap, bm, bn, aq, ar, bo, bp, as, bq i
	var br, at, bs, bt, bu, bv, bw, C, au, av, aw, ax, e, n, bx, f i
	var by, ay, bz, bA, o i
	az = m.G0
	g = az - 176
	m.G0 = g
	x = 1
	aA = base.I32_div_s(l1-l0, i(168))
	switch aA {
	case 0, 1:
		o = x
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	c = l0 + 168
	j = l0 + 336
	aZ = m.G0
	d = aZ - 176
	m.G0 = d
	a0 = Fn38238(m, c, l0)
	a = m.M
	Y = Fn38238(m, j, c)
	a = m.M
	if a0 != 0 {
		goto q
	}
	if Y == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, c, i(168))
	base.MemoryCopy(m, c, j, i(164))
	base.MemoryCopy(m, j, d+8, i(164))
	a1 = Fn38238(m, c, l0)
	a = m.M
	if a1 == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, d+8, i(164))
b:
	m.G0 = d + 176
	Z = 0
	J = l0 + 504
	K = j
	N = Z
	P = Z
	b = J
	l = K
	L = N
	O = P
r:
	if b == l1 {
		o = 1
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if a3 != a4 {
		goto s
	}
	aa = 36
	ab = b + aa
	ac = l + aa
	a5 = Fn29683(m, ab, ac)
	a = m.M
	if a5 == 0 {
		goto t
	}
	A = 1
c:
	if A == 0 {
		aw = O
		goto i
	}
	base.MemoryCopy(m, g+8, b, i(168))
	D = L
u:
	B = l0 + D
	base.MemoryCopy(m, B+504, B+336, i(164))
	if D != -336 {
		goto v
	}
	au = l0
w:
	base.MemoryCopy(m, au, g+8, i(164))
	av = O + 1
	if av != 8 {
		aw = av
		goto i
	}
	o = base.B2i32(b+168 == l1)
a:
	m.G0 = g + 176
	return o
n:
	e = l0 + 168
	n = l1 + -168
	bx = m.G0
	f = bx - 176
	m.G0 = f
	by = Fn38238(m, e, l0)
	a = m.M
	ay = Fn38238(m, n, e)
	a = m.M
	if by != 0 {
		goto x
	}
	if ay == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, e, i(168))
	base.MemoryCopy(m, e, n, i(164))
	base.MemoryCopy(m, n, f+8, i(164))
	bz = Fn38238(m, e, l0)
	a = m.M
	if bz == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, e, i(164))
	base.MemoryCopy(m, e, f+8, i(164))
d:
	m.G0 = f + 176
	o = x
	goto a
p:
	s = l0 + 168
	t = l0 + 336
	w = l0 + 504
	H = l1 + -168
	aU = m.G0
	h = aU - 176
	m.G0 = h
	Fn38239(m, l0, s, t, w)
	a = m.M
	aV = Fn38238(m, H, w)
	a = m.M
	if aV == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, w, i(168))
	base.MemoryCopy(m, w, H, i(164))
	base.MemoryCopy(m, H, h+8, i(164))
	aW = Fn38238(m, w, t)
	a = m.M
	if aW == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, t, i(168))
	base.MemoryCopy(m, t, w, i(164))
	base.MemoryCopy(m, w, h+8, i(164))
	aX = Fn38238(m, t, s)
	a = m.M
	if aX == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, h+8, i(164))
	aY = Fn38238(m, s, l0)
	a = m.M
	if aY == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, s, i(164))
	base.MemoryCopy(m, s, h+8, i(164))
g:
	m.G0 = h + 176
	o = x
	goto a
o:
	q = l0 + 168
	r = l0 + 336
	G = l1 + -168
	aQ = m.G0
	k = aQ - 176
	m.G0 = k
	Fn38242(m, l0, q, r)
	a = m.M
	aR = Fn38238(m, G, r)
	a = m.M
	if aR == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, r, i(168))
	base.MemoryCopy(m, r, G, i(164))
	base.MemoryCopy(m, G, k+8, i(164))
	aS = Fn38238(m, r, q)
	a = m.M
	if aS == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, r, i(164))
	base.MemoryCopy(m, r, k+8, i(164))
	aT = Fn38238(m, q, l0)
	a = m.M
	if aT == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
h:
	m.G0 = k + 176
	o = x
	goto a
m:
	y = l1 + -168
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if aB != aC {
		goto y
	}
	Q = l1 + -132
	R = l0 + 36
	aD = Fn29683(m, Q, R)
	a = m.M
	if aD == 0 {
		goto z
	}
	z = 1
e:
	if z == 0 {
		o = x
		goto a
	}
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, y, i(164))
	base.MemoryCopy(m, y, g+8, i(164))
	o = x
	goto a
y:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 160, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	z = base.B2i32(aO < aP)
	goto e
z:
	aE = Fn29684(m, Q, R)
	a = m.M
	if aE == 0 {
		z = 0
		goto e
	}
	S = l1 + -112
	T = l0 + 56
	aF = Fn29687(m, S, T)
	a = m.M
	if aF == 0 {
		goto j
	}
	aG = Fn29651(m, y, l0)
	a = m.M
	if aG == 0 {
		goto j
	}
	U = l0 + 32
	V = l1 + -136
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH != aI {
		goto A
	}
	W = 18368059
	aJ = Fn29689(m, W, V)
	a = m.M
	aK = Fn29689(m, W, U)
	a = m.M
	z = base.B2i32(aJ < aK)
	goto e
j:
	aN = Fn29606(m, S, T)
	a = m.M
	z = aN
	goto e
A:
	X = 18368060
	aL = Fn38159(m, X, V)
	a = m.M
	aM = Fn38159(m, X, U)
	a = m.M
	z = base.B2i32(aL < aM)
	goto e
q:
	if Y != 0 {
		base.MemoryCopy(m, d+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, d+8, i(164))
		goto b
	}
	base.MemoryCopy(m, d+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, d+8, i(164))
	a2 = Fn38238(m, j, c)
	a = m.M
	if a2 == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, c, i(168))
	base.MemoryCopy(m, c, j, i(164))
	base.MemoryCopy(m, j, d+8, i(164))
	goto b
i:
	ax = 168
	J = b + ax
	K = b
	N = L + ax
	P = aw
	b = J
	l = K
	L = N
	O = P
	goto r
s:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	A = base.B2i32(bg < bh)
	goto c
t:
	a6 = Fn29684(m, ab, ac)
	a = m.M
	if a6 == 0 {
		A = 0
		goto c
	}
	ad = 56
	ae = b + ad
	af = l + ad
	a7 = Fn29687(m, ae, af)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = Fn29651(m, b, l)
	a = m.M
	if a8 == 0 {
		goto k
	}
	ag = 32
	ah = l + ag
	ai = b + ag
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if a9 != ba {
		goto B
	}
	aj = 18368059
	bb = Fn29689(m, aj, ai)
	a = m.M
	bc = Fn29689(m, aj, ah)
	a = m.M
	A = base.B2i32(bb < bc)
	goto c
k:
	bf = Fn29606(m, ae, af)
	a = m.M
	A = bf
	goto c
B:
	ak = 18368060
	bd = Fn38159(m, ak, ai)
	a = m.M
	be = Fn38159(m, ak, ah)
	a = m.M
	A = base.B2i32(bd < be)
	goto c
C:
	au = l0 + al + 504
	goto w
v:
	al = D + -168
	E = g + 8
	F = B + 168
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 4)))
	if bi != bj {
		goto D
	}
	am = g + 44
	an = B + 204
	bk = Fn29683(m, am, an)
	a = m.M
	if bk == 0 {
		goto E
	}
	C = 1
f:
	if C != 0 {
		D = al
		goto u
	}
	goto C
D:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 160, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	C = base.B2i32(bv < bw)
	goto f
E:
	bl = Fn29684(m, am, an)
	a = m.M
	if bl == 0 {
		C = 0
		goto f
	}
	ao = g + 64
	ap = B + 224
	bm = Fn29687(m, ao, ap)
	a = m.M
	if bm == 0 {
		goto l
	}
	bn = Fn29651(m, E, F)
	a = m.M
	if bn == 0 {
		goto l
	}
	aq = B + 200
	ar = g + 40
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	if bo != bp {
		goto F
	}
	as = 18368059
	bq = Fn29689(m, as, ar)
	a = m.M
	br = Fn29689(m, as, aq)
	a = m.M
	C = base.B2i32(bq < br)
	goto f
l:
	bu = Fn29606(m, ao, ap)
	a = m.M
	C = bu
	goto f
F:
	at = 18368060
	bs = Fn38159(m, at, ar)
	a = m.M
	bt = Fn38159(m, at, aq)
	a = m.M
	C = base.B2i32(bs < bt)
	goto f
x:
	if ay != 0 {
		base.MemoryCopy(m, f+8, l0, i(168))
		base.MemoryCopy(m, l0, n, i(164))
		base.MemoryCopy(m, n, f+8, i(164))
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, e, i(164))
	base.MemoryCopy(m, e, f+8, i(164))
	bA = Fn38238(m, n, e)
	a = m.M
	if bA == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, e, i(168))
	base.MemoryCopy(m, e, n, i(164))
	base.MemoryCopy(m, n, f+8, i(164))
	goto d
}
func Fn38254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, h, w, aC, z, O, P, aD, aE, Q, R, aF, aG, S, T, aH i
	var U, V, aI, W, aJ, A, o, q, E, aK, k, aL, aM, aN, r, s i
	var t, F, aO, f, aP, aQ, aR, aS, b, j, aT, c, aU, X, aV, aW i
	var Y, g, G, x, H, J, K, L, N, Z, aa, ab, aX, aY, ac, ad i
	var ae, aZ, a0, af, ag, a1, ah, ai, a2, aj, a3, B, C, y, ak, al i
	var am, an, ao, a4, a5, ap, aq, a6, a7, ar, as, a8, at, au, a9, av i
	var ba, D, aw, ax, ay, az, d, l, bb, e, bc, aA, bd, be, n i
	aB = m.G0
	h = aB - 176
	m.G0 = h
	w = 1
	aC = base.I32_div_s(l1-l0, i(168))
	switch aC {
	case 0, 1:
		n = w
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	b = l0 + 168
	j = l0 + 336
	aT = m.G0
	c = aT - 176
	m.G0 = c
	aU = Fn38249(m, b, l0)
	a = m.M
	X = Fn38249(m, j, b)
	a = m.M
	if aU != 0 {
		goto q
	}
	if X == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	aV = Fn38249(m, b, l0)
	a = m.M
	if aV == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
b:
	m.G0 = c + 176
	Y = 0
	G = l0 + 504
	H = j
	K = Y
	N = Y
	g = G
	x = H
	J = K
	L = N
r:
	if g == l1 {
		n = 1
		goto a
	}
	Z = 100
	aa = g + Z
	ab = x + Z
	aX = Fn29683(m, aa, ab)
	a = m.M
	if aX == 0 {
		goto s
	}
	B = 1
e:
	if B == 0 {
		ay = L
		goto i
	}
	base.MemoryCopy(m, h+8, g, i(168))
	C = J
t:
	y = l0 + C
	base.MemoryCopy(m, y+504, y+336, i(164))
	if C != -336 {
		goto u
	}
	aw = l0
v:
	base.MemoryCopy(m, aw, h+8, i(164))
	ax = L + 1
	if ax != 8 {
		ay = ax
		goto i
	}
	n = base.B2i32(g+168 == l1)
a:
	m.G0 = h + 176
	return n
n:
	d = l0 + 168
	l = l1 + -168
	bb = m.G0
	e = bb - 176
	m.G0 = e
	bc = Fn38249(m, d, l0)
	a = m.M
	aA = Fn38249(m, l, d)
	a = m.M
	if bc != 0 {
		goto w
	}
	if aA == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	bd = Fn38249(m, d, l0)
	a = m.M
	if bd == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
c:
	m.G0 = e + 176
	n = w
	goto a
p:
	r = l0 + 168
	s = l0 + 336
	t = l0 + 504
	F = l1 + -168
	aO = m.G0
	f = aO - 176
	m.G0 = f
	Fn38250(m, l0, r, s, t)
	a = m.M
	aP = Fn38249(m, F, t)
	a = m.M
	if aP == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, t, i(168))
	base.MemoryCopy(m, t, F, i(164))
	base.MemoryCopy(m, F, f+8, i(164))
	aQ = Fn38249(m, t, s)
	a = m.M
	if aQ == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, f+8, i(164))
	aR = Fn38249(m, s, r)
	a = m.M
	if aR == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, r, i(168))
	base.MemoryCopy(m, r, s, i(164))
	base.MemoryCopy(m, s, f+8, i(164))
	aS = Fn38249(m, r, l0)
	a = m.M
	if aS == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, r, i(164))
	base.MemoryCopy(m, r, f+8, i(164))
d:
	m.G0 = f + 176
	n = w
	goto a
o:
	o = l0 + 168
	q = l0 + 336
	E = l1 + -168
	aK = m.G0
	k = aK - 176
	m.G0 = k
	Fn38253(m, l0, o, q)
	a = m.M
	aL = Fn38249(m, E, q)
	a = m.M
	if aL == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, E, i(164))
	base.MemoryCopy(m, E, k+8, i(164))
	aM = Fn38249(m, q, o)
	a = m.M
	if aM == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
	aN = Fn38249(m, o, l0)
	a = m.M
	if aN == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, o, i(164))
	base.MemoryCopy(m, o, k+8, i(164))
f:
	m.G0 = k + 176
	n = w
	goto a
m:
	z = l1 + -168
	O = l1 + -68
	P = l0 + 100
	aD = Fn29683(m, O, P)
	a = m.M
	if aD == 0 {
		goto x
	}
	A = 1
g:
	if A == 0 {
		n = w
		goto a
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, z, i(164))
	base.MemoryCopy(m, z, h+8, i(164))
	n = w
	goto a
x:
	aE = Fn29684(m, O, P)
	a = m.M
	if aE == 0 {
		A = 0
		goto g
	}
	Q = l1 + -48
	R = l0 + 120
	aF = Fn29687(m, Q, R)
	a = m.M
	if aF == 0 {
		goto j
	}
	aG = Fn29651(m, z, l0)
	a = m.M
	if aG == 0 {
		goto j
	}
	S = -1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 4)))
	if 5 < u(T) {
		U = S
		goto y
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 10889172, 4)))
	U = aH
y:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(V) {
		W = S
		goto z
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(V<<2)), 10889172, 4)))
	W = aI
z:
	A = base.B2i32(U < W)
	goto g
j:
	aJ = Fn29606(m, Q, R)
	a = m.M
	A = aJ
	goto g
q:
	if X != 0 {
		base.MemoryCopy(m, c+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, c+8, i(164))
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
	aW = Fn38249(m, j, b)
	a = m.M
	if aW == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	goto b
i:
	az = 168
	G = g + az
	H = g
	K = J + az
	N = ay
	g = G
	x = H
	J = K
	L = N
	goto r
s:
	aY = Fn29684(m, aa, ab)
	a = m.M
	if aY == 0 {
		B = 0
		goto e
	}
	ac = 120
	ad = g + ac
	ae = x + ac
	aZ = Fn29687(m, ad, ae)
	a = m.M
	if aZ == 0 {
		goto k
	}
	a0 = Fn29651(m, g, x)
	a = m.M
	if a0 == 0 {
		goto k
	}
	af = -1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	if 5 < u(ag) {
		ah = af
		goto A
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag<<2)), 10889172, 4)))
	ah = a1
A:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(ai) {
		aj = af
		goto B
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ai<<2)), 10889172, 4)))
	aj = a2
B:
	B = base.B2i32(ah < aj)
	goto e
k:
	a3 = Fn29606(m, ad, ae)
	a = m.M
	B = a3
	goto e
C:
	aw = l0 + ak + 504
	goto v
u:
	ak = C + -168
	al = h + 8
	am = y + 168
	an = h + 108
	ao = y + 268
	a4 = Fn29683(m, an, ao)
	a = m.M
	if a4 == 0 {
		goto D
	}
	D = 1
h:
	if D != 0 {
		C = ak
		goto t
	}
	goto C
D:
	a5 = Fn29684(m, an, ao)
	a = m.M
	if a5 == 0 {
		D = 0
		goto h
	}
	ap = h + 128
	aq = y + 288
	a6 = Fn29687(m, ap, aq)
	a = m.M
	if a6 == 0 {
		goto l
	}
	a7 = Fn29651(m, al, am)
	a = m.M
	if a7 == 0 {
		goto l
	}
	ar = -1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 96, 4)))
	if 5 < u(as) {
		at = ar
		goto E
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 10889172, 4)))
	at = a8
E:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 96, 4)))
	if 5 < u(au) {
		av = ar
		goto F
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(au<<2)), 10889172, 4)))
	av = a9
F:
	D = base.B2i32(at < av)
	goto h
l:
	ba = Fn29606(m, ap, aq)
	a = m.M
	D = ba
	goto h
w:
	if aA != 0 {
		base.MemoryCopy(m, e+8, l0, i(168))
		base.MemoryCopy(m, l0, l, i(164))
		base.MemoryCopy(m, l, e+8, i(164))
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	be = Fn38249(m, l, d)
	a = m.M
	if be == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	goto c
}
func Fn38549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, h, w, an, z, O, P, ao, ap, Q, R, aq, ar, as, at, au i
	var A, o, q, E, av, k, aw, ax, ay, r, s, t, F, az, f, aA i
	var aB, aC, aD, b, j, aE, c, aF, S, aG, aH, T, g, G, x, H i
	var J, K, L, N, U, V, W, aI, aJ, X, Y, Z, aK, aL, aM, aN i
	var aO, B, C, y, aa, ab, ac, ad, ae, aP, aQ, af, ag, aR, aS, aT i
	var aU, aV, D, ah, ai, aj, ak, d, l, aW, e, aX, al, aY, aZ, n i
	am = m.G0
	h = am - 176
	m.G0 = h
	w = 1
	an = base.I32_div_s(l1-l0, i(168))
	switch an {
	case 0, 1:
		n = w
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	b = l0 + 168
	j = l0 + 336
	aE = m.G0
	c = aE - 176
	m.G0 = c
	aF = Fn38544(m, b, l0)
	a = m.M
	S = Fn38544(m, j, b)
	a = m.M
	if aF != 0 {
		goto n
	}
	if S == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	aG = Fn38544(m, b, l0)
	a = m.M
	if aG == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
b:
	m.G0 = c + 176
	T = 0
	G = l0 + 504
	H = j
	K = T
	N = T
	g = G
	x = H
	J = K
	L = N
o:
	if g == l1 {
		n = 1
		goto a
	}
	U = 36
	V = g + U
	W = x + U
	aI = Fn29683(m, V, W)
	a = m.M
	if aI == 0 {
		goto p
	}
	B = 1
e:
	if B == 0 {
		aj = L
		goto i
	}
	base.MemoryCopy(m, h+8, g, i(168))
	C = J
q:
	y = l0 + C
	base.MemoryCopy(m, y+504, y+336, i(164))
	if C != -336 {
		goto r
	}
	ah = l0
s:
	base.MemoryCopy(m, ah, h+8, i(164))
	ai = L + 1
	if ai != 8 {
		aj = ai
		goto i
	}
	n = base.B2i32(g+168 == l1)
a:
	m.G0 = h + 176
	return n
k:
	d = l0 + 168
	l = l1 + -168
	aW = m.G0
	e = aW - 176
	m.G0 = e
	aX = Fn38544(m, d, l0)
	a = m.M
	al = Fn38544(m, l, d)
	a = m.M
	if aX != 0 {
		goto t
	}
	if al == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	aY = Fn38544(m, d, l0)
	a = m.M
	if aY == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
c:
	m.G0 = e + 176
	n = w
	goto a
m:
	r = l0 + 168
	s = l0 + 336
	t = l0 + 504
	F = l1 + -168
	az = m.G0
	f = az - 176
	m.G0 = f
	Fn38545(m, l0, r, s, t)
	a = m.M
	aA = Fn38544(m, F, t)
	a = m.M
	if aA == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, t, i(168))
	base.MemoryCopy(m, t, F, i(164))
	base.MemoryCopy(m, F, f+8, i(164))
	aB = Fn38544(m, t, s)
	a = m.M
	if aB == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, f+8, i(164))
	aC = Fn38544(m, s, r)
	a = m.M
	if aC == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, r, i(168))
	base.MemoryCopy(m, r, s, i(164))
	base.MemoryCopy(m, s, f+8, i(164))
	aD = Fn38544(m, r, l0)
	a = m.M
	if aD == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, r, i(164))
	base.MemoryCopy(m, r, f+8, i(164))
d:
	m.G0 = f + 176
	n = w
	goto a
l:
	o = l0 + 168
	q = l0 + 336
	E = l1 + -168
	av = m.G0
	k = av - 176
	m.G0 = k
	Fn38548(m, l0, o, q)
	a = m.M
	aw = Fn38544(m, E, q)
	a = m.M
	if aw == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, E, i(164))
	base.MemoryCopy(m, E, k+8, i(164))
	ax = Fn38544(m, q, o)
	a = m.M
	if ax == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
	ay = Fn38544(m, o, l0)
	a = m.M
	if ay == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, o, i(164))
	base.MemoryCopy(m, o, k+8, i(164))
f:
	m.G0 = k + 176
	n = w
	goto a
j:
	z = l1 + -168
	O = l1 + -132
	P = l0 + 36
	ao = Fn29683(m, O, P)
	a = m.M
	if ao == 0 {
		goto u
	}
	A = 1
g:
	if A == 0 {
		n = w
		goto a
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, z, i(164))
	base.MemoryCopy(m, z, h+8, i(164))
	n = w
	goto a
u:
	ap = Fn29684(m, O, P)
	a = m.M
	if ap == 0 {
		A = 0
		goto g
	}
	Q = l1 + -112
	R = l0 + 56
	aq = Fn29687(m, Q, R)
	a = m.M
	if aq == 0 {
		goto v
	}
	ar = Fn30112(m, z, l0)
	a = m.M
	if ar != 0 {
		as = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 104, 4)))
		at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
		A = base.B2i32(as < at)
		goto g
	}
v:
	au = Fn29606(m, Q, R)
	a = m.M
	A = au
	goto g
n:
	if S != 0 {
		base.MemoryCopy(m, c+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, c+8, i(164))
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
	aH = Fn38544(m, j, b)
	a = m.M
	if aH == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	goto b
i:
	ak = 168
	G = g + ak
	H = g
	K = J + ak
	N = aj
	g = G
	x = H
	J = K
	L = N
	goto o
p:
	aJ = Fn29684(m, V, W)
	a = m.M
	if aJ == 0 {
		B = 0
		goto e
	}
	X = 56
	Y = g + X
	Z = x + X
	aK = Fn29687(m, Y, Z)
	a = m.M
	if aK == 0 {
		goto w
	}
	aL = Fn30112(m, g, x)
	a = m.M
	if aL != 0 {
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 4)))
		B = base.B2i32(aM < aN)
		goto e
	}
w:
	aO = Fn29606(m, Y, Z)
	a = m.M
	B = aO
	goto e
x:
	ah = l0 + aa + 504
	goto s
r:
	aa = C + -168
	ab = h + 8
	ac = y + 168
	ad = h + 44
	ae = y + 204
	aP = Fn29683(m, ad, ae)
	a = m.M
	if aP == 0 {
		goto y
	}
	D = 1
h:
	if D != 0 {
		C = aa
		goto q
	}
	goto x
y:
	aQ = Fn29684(m, ad, ae)
	a = m.M
	if aQ == 0 {
		D = 0
		goto h
	}
	af = h + 64
	ag = y + 224
	aR = Fn29687(m, af, ag)
	a = m.M
	if aR == 0 {
		goto z
	}
	aS = Fn30112(m, ab, ac)
	a = m.M
	if aS != 0 {
		aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 104, 4)))
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 104, 4)))
		D = base.B2i32(aT < aU)
		goto h
	}
z:
	aV = Fn29606(m, af, ag)
	a = m.M
	D = aV
	goto h
t:
	if al != 0 {
		base.MemoryCopy(m, e+8, l0, i(168))
		base.MemoryCopy(m, l0, l, i(164))
		base.MemoryCopy(m, l, e+8, i(164))
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	aZ = Fn38544(m, l, d)
	a = m.M
	if aZ == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	goto c
}
func Fn38556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, g, x, aA, y, aB, aC, Q, R, aD, aE, S, T, aF, aG, U i
	var V, aH, aI, W, aJ, aK, X, aL, aM, aN, aO, aP, z, q, r, G i
	var aQ, k, aR, aS, aT, s, t, w, H, aU, h, aV, aW, aX, aY, c i
	var j, aZ, d, a0, Y, a1, a2, Z, b, J, l, K, L, N, O, P i
	var a3, a4, aa, ab, ac, a5, a6, ad, ae, af, a7, a8, ag, ah, ai, a9 i
	var ba, aj, bb, bc, ak, bd, be, bf, bg, bh, A, D, B, al, E, F i
	var bi, bj, am, an, bk, bl, ao, ap, bm, bn, aq, ar, bo, bp, as, bq i
	var br, at, bs, bt, bu, bv, bw, C, au, av, aw, ax, e, n, bx, f i
	var by, ay, bz, bA, o i
	az = m.G0
	g = az - 176
	m.G0 = g
	x = 1
	aA = base.I32_div_s(l1-l0, i(168))
	switch aA {
	case 0, 1:
		o = x
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	c = l0 + 168
	j = l0 + 336
	aZ = m.G0
	d = aZ - 176
	m.G0 = d
	a0 = Fn38551(m, c, l0)
	a = m.M
	Y = Fn38551(m, j, c)
	a = m.M
	if a0 != 0 {
		goto q
	}
	if Y == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, c, i(168))
	base.MemoryCopy(m, c, j, i(164))
	base.MemoryCopy(m, j, d+8, i(164))
	a1 = Fn38551(m, c, l0)
	a = m.M
	if a1 == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, d+8, i(164))
b:
	m.G0 = d + 176
	Z = 0
	J = l0 + 504
	K = j
	N = Z
	P = Z
	b = J
	l = K
	L = N
	O = P
r:
	if b == l1 {
		o = 1
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	if a3 != a4 {
		goto s
	}
	aa = 36
	ab = b + aa
	ac = l + aa
	a5 = Fn29683(m, ab, ac)
	a = m.M
	if a5 == 0 {
		goto t
	}
	A = 1
c:
	if A == 0 {
		aw = O
		goto i
	}
	base.MemoryCopy(m, g+8, b, i(168))
	D = L
u:
	B = l0 + D
	base.MemoryCopy(m, B+504, B+336, i(164))
	if D != -336 {
		goto v
	}
	au = l0
w:
	base.MemoryCopy(m, au, g+8, i(164))
	av = O + 1
	if av != 8 {
		aw = av
		goto i
	}
	o = base.B2i32(b+168 == l1)
a:
	m.G0 = g + 176
	return o
n:
	e = l0 + 168
	n = l1 + -168
	bx = m.G0
	f = bx - 176
	m.G0 = f
	by = Fn38551(m, e, l0)
	a = m.M
	ay = Fn38551(m, n, e)
	a = m.M
	if by != 0 {
		goto x
	}
	if ay == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, e, i(168))
	base.MemoryCopy(m, e, n, i(164))
	base.MemoryCopy(m, n, f+8, i(164))
	bz = Fn38551(m, e, l0)
	a = m.M
	if bz == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, e, i(164))
	base.MemoryCopy(m, e, f+8, i(164))
d:
	m.G0 = f + 176
	o = x
	goto a
p:
	s = l0 + 168
	t = l0 + 336
	w = l0 + 504
	H = l1 + -168
	aU = m.G0
	h = aU - 176
	m.G0 = h
	Fn38552(m, l0, s, t, w)
	a = m.M
	aV = Fn38551(m, H, w)
	a = m.M
	if aV == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, w, i(168))
	base.MemoryCopy(m, w, H, i(164))
	base.MemoryCopy(m, H, h+8, i(164))
	aW = Fn38551(m, w, t)
	a = m.M
	if aW == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, t, i(168))
	base.MemoryCopy(m, t, w, i(164))
	base.MemoryCopy(m, w, h+8, i(164))
	aX = Fn38551(m, t, s)
	a = m.M
	if aX == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, h+8, i(164))
	aY = Fn38551(m, s, l0)
	a = m.M
	if aY == 0 {
		goto g
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, s, i(164))
	base.MemoryCopy(m, s, h+8, i(164))
g:
	m.G0 = h + 176
	o = x
	goto a
o:
	q = l0 + 168
	r = l0 + 336
	G = l1 + -168
	aQ = m.G0
	k = aQ - 176
	m.G0 = k
	Fn38555(m, l0, q, r)
	a = m.M
	aR = Fn38551(m, G, r)
	a = m.M
	if aR == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, r, i(168))
	base.MemoryCopy(m, r, G, i(164))
	base.MemoryCopy(m, G, k+8, i(164))
	aS = Fn38551(m, r, q)
	a = m.M
	if aS == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, r, i(164))
	base.MemoryCopy(m, r, k+8, i(164))
	aT = Fn38551(m, q, l0)
	a = m.M
	if aT == 0 {
		goto h
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
h:
	m.G0 = k + 176
	o = x
	goto a
m:
	y = l1 + -168
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 104, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if aB != aC {
		goto y
	}
	Q = l1 + -132
	R = l0 + 36
	aD = Fn29683(m, Q, R)
	a = m.M
	if aD == 0 {
		goto z
	}
	z = 1
e:
	if z == 0 {
		o = x
		goto a
	}
	base.MemoryCopy(m, g+8, l0, i(168))
	base.MemoryCopy(m, l0, y, i(164))
	base.MemoryCopy(m, y, g+8, i(164))
	o = x
	goto a
y:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 160, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	z = base.B2i32(aO < aP)
	goto e
z:
	aE = Fn29684(m, Q, R)
	a = m.M
	if aE == 0 {
		z = 0
		goto e
	}
	S = l1 + -112
	T = l0 + 56
	aF = Fn29687(m, S, T)
	a = m.M
	if aF == 0 {
		goto j
	}
	aG = Fn30112(m, y, l0)
	a = m.M
	if aG == 0 {
		goto j
	}
	U = l0 + 32
	V = l1 + -136
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 108, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aH != aI {
		goto A
	}
	W = 18368062
	aJ = Fn30129(m, W, V)
	a = m.M
	aK = Fn30129(m, W, U)
	a = m.M
	z = base.B2i32(aJ < aK)
	goto e
j:
	aN = Fn29606(m, S, T)
	a = m.M
	z = aN
	goto e
A:
	X = 18368063
	aL = Fn38466(m, X, V)
	a = m.M
	aM = Fn38466(m, X, U)
	a = m.M
	z = base.B2i32(aL < aM)
	goto e
q:
	if Y != 0 {
		base.MemoryCopy(m, d+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, d+8, i(164))
		goto b
	}
	base.MemoryCopy(m, d+8, l0, i(168))
	base.MemoryCopy(m, l0, c, i(164))
	base.MemoryCopy(m, c, d+8, i(164))
	a2 = Fn38551(m, j, c)
	a = m.M
	if a2 == 0 {
		goto b
	}
	base.MemoryCopy(m, d+8, c, i(168))
	base.MemoryCopy(m, c, j, i(164))
	base.MemoryCopy(m, j, d+8, i(164))
	goto b
i:
	ax = 168
	J = b + ax
	K = b
	N = L + ax
	P = aw
	b = J
	l = K
	L = N
	O = P
	goto r
s:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 160, 4)))
	A = base.B2i32(bg < bh)
	goto c
t:
	a6 = Fn29684(m, ab, ac)
	a = m.M
	if a6 == 0 {
		A = 0
		goto c
	}
	ad = 56
	ae = b + ad
	af = l + ad
	a7 = Fn29687(m, ae, af)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = Fn30112(m, b, l)
	a = m.M
	if a8 == 0 {
		goto k
	}
	ag = 32
	ah = l + ag
	ai = b + ag
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	if a9 != ba {
		goto B
	}
	aj = 18368062
	bb = Fn30129(m, aj, ai)
	a = m.M
	bc = Fn30129(m, aj, ah)
	a = m.M
	A = base.B2i32(bb < bc)
	goto c
k:
	bf = Fn29606(m, ae, af)
	a = m.M
	A = bf
	goto c
B:
	ak = 18368063
	bd = Fn38466(m, ak, ai)
	a = m.M
	be = Fn38466(m, ak, ah)
	a = m.M
	A = base.B2i32(bd < be)
	goto c
C:
	au = l0 + al + 504
	goto w
v:
	al = D + -168
	E = g + 8
	F = B + 168
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 4)))
	if bi != bj {
		goto D
	}
	am = g + 44
	an = B + 204
	bk = Fn29683(m, am, an)
	a = m.M
	if bk == 0 {
		goto E
	}
	C = 1
f:
	if C != 0 {
		D = al
		goto u
	}
	goto C
D:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 160, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 160, 4)))
	C = base.B2i32(bv < bw)
	goto f
E:
	bl = Fn29684(m, am, an)
	a = m.M
	if bl == 0 {
		C = 0
		goto f
	}
	ao = g + 64
	ap = B + 224
	bm = Fn29687(m, ao, ap)
	a = m.M
	if bm == 0 {
		goto l
	}
	bn = Fn30112(m, E, F)
	a = m.M
	if bn == 0 {
		goto l
	}
	aq = B + 200
	ar = g + 40
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 108, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	if bo != bp {
		goto F
	}
	as = 18368062
	bq = Fn30129(m, as, ar)
	a = m.M
	br = Fn30129(m, as, aq)
	a = m.M
	C = base.B2i32(bq < br)
	goto f
l:
	bu = Fn29606(m, ao, ap)
	a = m.M
	C = bu
	goto f
F:
	at = 18368063
	bs = Fn38466(m, at, ar)
	a = m.M
	bt = Fn38466(m, at, aq)
	a = m.M
	C = base.B2i32(bs < bt)
	goto f
x:
	if ay != 0 {
		base.MemoryCopy(m, f+8, l0, i(168))
		base.MemoryCopy(m, l0, n, i(164))
		base.MemoryCopy(m, n, f+8, i(164))
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, e, i(164))
	base.MemoryCopy(m, e, f+8, i(164))
	bA = Fn38551(m, n, e)
	a = m.M
	if bA == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, e, i(168))
	base.MemoryCopy(m, e, n, i(164))
	base.MemoryCopy(m, n, f+8, i(164))
	goto d
}
func Fn38567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, h, w, aC, z, O, P, aD, aE, Q, R, aF, aG, S, T, aH i
	var U, V, aI, W, aJ, A, o, q, E, aK, k, aL, aM, aN, r, s i
	var t, F, aO, f, aP, aQ, aR, aS, b, j, aT, c, aU, X, aV, aW i
	var Y, g, G, x, H, J, K, L, N, Z, aa, ab, aX, aY, ac, ad i
	var ae, aZ, a0, af, ag, a1, ah, ai, a2, aj, a3, B, C, y, ak, al i
	var am, an, ao, a4, a5, ap, aq, a6, a7, ar, as, a8, at, au, a9, av i
	var ba, D, aw, ax, ay, az, d, l, bb, e, bc, aA, bd, be, n i
	aB = m.G0
	h = aB - 176
	m.G0 = h
	w = 1
	aC = base.I32_div_s(l1-l0, i(168))
	switch aC {
	case 0, 1:
		n = w
		goto a
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	default:
	}
	b = l0 + 168
	j = l0 + 336
	aT = m.G0
	c = aT - 176
	m.G0 = c
	aU = Fn38562(m, b, l0)
	a = m.M
	X = Fn38562(m, j, b)
	a = m.M
	if aU != 0 {
		goto q
	}
	if X == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	aV = Fn38562(m, b, l0)
	a = m.M
	if aV == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
b:
	m.G0 = c + 176
	Y = 0
	G = l0 + 504
	H = j
	K = Y
	N = Y
	g = G
	x = H
	J = K
	L = N
r:
	if g == l1 {
		n = 1
		goto a
	}
	Z = 100
	aa = g + Z
	ab = x + Z
	aX = Fn29683(m, aa, ab)
	a = m.M
	if aX == 0 {
		goto s
	}
	B = 1
e:
	if B == 0 {
		ay = L
		goto i
	}
	base.MemoryCopy(m, h+8, g, i(168))
	C = J
t:
	y = l0 + C
	base.MemoryCopy(m, y+504, y+336, i(164))
	if C != -336 {
		goto u
	}
	aw = l0
v:
	base.MemoryCopy(m, aw, h+8, i(164))
	ax = L + 1
	if ax != 8 {
		ay = ax
		goto i
	}
	n = base.B2i32(g+168 == l1)
a:
	m.G0 = h + 176
	return n
n:
	d = l0 + 168
	l = l1 + -168
	bb = m.G0
	e = bb - 176
	m.G0 = e
	bc = Fn38562(m, d, l0)
	a = m.M
	aA = Fn38562(m, l, d)
	a = m.M
	if bc != 0 {
		goto w
	}
	if aA == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	bd = Fn38562(m, d, l0)
	a = m.M
	if bd == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
c:
	m.G0 = e + 176
	n = w
	goto a
p:
	r = l0 + 168
	s = l0 + 336
	t = l0 + 504
	F = l1 + -168
	aO = m.G0
	f = aO - 176
	m.G0 = f
	Fn38563(m, l0, r, s, t)
	a = m.M
	aP = Fn38562(m, F, t)
	a = m.M
	if aP == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, t, i(168))
	base.MemoryCopy(m, t, F, i(164))
	base.MemoryCopy(m, F, f+8, i(164))
	aQ = Fn38562(m, t, s)
	a = m.M
	if aQ == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, s, i(168))
	base.MemoryCopy(m, s, t, i(164))
	base.MemoryCopy(m, t, f+8, i(164))
	aR = Fn38562(m, s, r)
	a = m.M
	if aR == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, r, i(168))
	base.MemoryCopy(m, r, s, i(164))
	base.MemoryCopy(m, s, f+8, i(164))
	aS = Fn38562(m, r, l0)
	a = m.M
	if aS == 0 {
		goto d
	}
	base.MemoryCopy(m, f+8, l0, i(168))
	base.MemoryCopy(m, l0, r, i(164))
	base.MemoryCopy(m, r, f+8, i(164))
d:
	m.G0 = f + 176
	n = w
	goto a
o:
	o = l0 + 168
	q = l0 + 336
	E = l1 + -168
	aK = m.G0
	k = aK - 176
	m.G0 = k
	Fn38566(m, l0, o, q)
	a = m.M
	aL = Fn38562(m, E, q)
	a = m.M
	if aL == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, q, i(168))
	base.MemoryCopy(m, q, E, i(164))
	base.MemoryCopy(m, E, k+8, i(164))
	aM = Fn38562(m, q, o)
	a = m.M
	if aM == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, o, i(168))
	base.MemoryCopy(m, o, q, i(164))
	base.MemoryCopy(m, q, k+8, i(164))
	aN = Fn38562(m, o, l0)
	a = m.M
	if aN == 0 {
		goto f
	}
	base.MemoryCopy(m, k+8, l0, i(168))
	base.MemoryCopy(m, l0, o, i(164))
	base.MemoryCopy(m, o, k+8, i(164))
f:
	m.G0 = k + 176
	n = w
	goto a
m:
	z = l1 + -168
	O = l1 + -68
	P = l0 + 100
	aD = Fn29683(m, O, P)
	a = m.M
	if aD == 0 {
		goto x
	}
	A = 1
g:
	if A == 0 {
		n = w
		goto a
	}
	base.MemoryCopy(m, h+8, l0, i(168))
	base.MemoryCopy(m, l0, z, i(164))
	base.MemoryCopy(m, z, h+8, i(164))
	n = w
	goto a
x:
	aE = Fn29684(m, O, P)
	a = m.M
	if aE == 0 {
		A = 0
		goto g
	}
	Q = l1 + -48
	R = l0 + 120
	aF = Fn29687(m, Q, R)
	a = m.M
	if aF == 0 {
		goto j
	}
	aG = Fn30112(m, z, l0)
	a = m.M
	if aG == 0 {
		goto j
	}
	S = -1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 96, 4)))
	if 5 < u(T) {
		U = S
		goto y
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 10889172, 4)))
	U = aH
y:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 5 < u(V) {
		W = S
		goto z
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(V<<2)), 10889172, 4)))
	W = aI
z:
	A = base.B2i32(U < W)
	goto g
j:
	aJ = Fn29606(m, Q, R)
	a = m.M
	A = aJ
	goto g
q:
	if X != 0 {
		base.MemoryCopy(m, c+8, l0, i(168))
		base.MemoryCopy(m, l0, j, i(164))
		base.MemoryCopy(m, j, c+8, i(164))
		goto b
	}
	base.MemoryCopy(m, c+8, l0, i(168))
	base.MemoryCopy(m, l0, b, i(164))
	base.MemoryCopy(m, b, c+8, i(164))
	aW = Fn38562(m, j, b)
	a = m.M
	if aW == 0 {
		goto b
	}
	base.MemoryCopy(m, c+8, b, i(168))
	base.MemoryCopy(m, b, j, i(164))
	base.MemoryCopy(m, j, c+8, i(164))
	goto b
i:
	az = 168
	G = g + az
	H = g
	K = J + az
	N = ay
	g = G
	x = H
	J = K
	L = N
	goto r
s:
	aY = Fn29684(m, aa, ab)
	a = m.M
	if aY == 0 {
		B = 0
		goto e
	}
	ac = 120
	ad = g + ac
	ae = x + ac
	aZ = Fn29687(m, ad, ae)
	a = m.M
	if aZ == 0 {
		goto k
	}
	a0 = Fn30112(m, g, x)
	a = m.M
	if a0 == 0 {
		goto k
	}
	af = -1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4)))
	if 5 < u(ag) {
		ah = af
		goto A
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ag<<2)), 10889172, 4)))
	ah = a1
A:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 96, 4)))
	if 5 < u(ai) {
		aj = af
		goto B
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ai<<2)), 10889172, 4)))
	aj = a2
B:
	B = base.B2i32(ah < aj)
	goto e
k:
	a3 = Fn29606(m, ad, ae)
	a = m.M
	B = a3
	goto e
C:
	aw = l0 + ak + 504
	goto v
u:
	ak = C + -168
	al = h + 8
	am = y + 168
	an = h + 108
	ao = y + 268
	a4 = Fn29683(m, an, ao)
	a = m.M
	if a4 == 0 {
		goto D
	}
	D = 1
h:
	if D != 0 {
		C = ak
		goto t
	}
	goto C
D:
	a5 = Fn29684(m, an, ao)
	a = m.M
	if a5 == 0 {
		D = 0
		goto h
	}
	ap = h + 128
	aq = y + 288
	a6 = Fn29687(m, ap, aq)
	a = m.M
	if a6 == 0 {
		goto l
	}
	a7 = Fn30112(m, al, am)
	a = m.M
	if a7 == 0 {
		goto l
	}
	ar = -1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 96, 4)))
	if 5 < u(as) {
		at = ar
		goto E
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(as<<2)), 10889172, 4)))
	at = a8
E:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 96, 4)))
	if 5 < u(au) {
		av = ar
		goto F
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(au<<2)), 10889172, 4)))
	av = a9
F:
	D = base.B2i32(at < av)
	goto h
l:
	ba = Fn29606(m, ap, aq)
	a = m.M
	D = ba
	goto h
w:
	if aA != 0 {
		base.MemoryCopy(m, e+8, l0, i(168))
		base.MemoryCopy(m, l0, l, i(164))
		base.MemoryCopy(m, l, e+8, i(164))
		goto c
	}
	base.MemoryCopy(m, e+8, l0, i(168))
	base.MemoryCopy(m, l0, d, i(164))
	base.MemoryCopy(m, d, e+8, i(164))
	be = Fn38562(m, l, d)
	a = m.M
	if be == 0 {
		goto c
	}
	base.MemoryCopy(m, e+8, d, i(168))
	base.MemoryCopy(m, d, l, i(164))
	base.MemoryCopy(m, l, e+8, i(164))
	goto c
}
func Fn38824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn38815(m, l2, a, l0)
	P = Fn38815(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn38815(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn38815(m, l2, c, l0)
	ac = Fn38815(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn38815(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn38817(m, l0, q, r, s, l2)
	ao = Fn38815(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn38815(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn38815(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn38815(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn38816(m, l0, n, o, l2)
	ak = Fn38815(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn38815(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn38815(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn38825(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn38815(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn38825(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn38825(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn38815(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn39074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn39065(m, l2, a, l0)
	P = Fn39065(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn39065(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn39065(m, l2, c, l0)
	ac = Fn39065(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn39065(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn39067(m, l0, q, r, s, l2)
	ao = Fn39065(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn39065(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn39065(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn39065(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn39066(m, l0, n, o, l2)
	ak = Fn39065(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn39065(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn39065(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn39075(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn39065(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn39075(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn39075(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn39065(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn39288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var h, j, P, o, q, Q, R, S, T, U, V, W, X, r, Y, Z i
	var aa, ab, ac, k, l, ad, s, t, ae, af, ag, ah, ai, w, aj, ak i
	var al, x, am, n, an, ao, e i
	var ap, aq d
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != A {
		goto g
	}
	e = 1
a:
	m.G0 = c + 16
	return e & 1
g:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn29356(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if F < 1 {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((H+-58)&255) {
		goto i
	}
	J = 50
	*B(p.Add(a, u(g))) = b(J)
i:
	K = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = K | 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	N = *I(p.Add(a, v(u(l1))+28))
	O = base.I32_div_s(L-N, i(24))
	h = O
	j = 8
j:
	if h == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+28))
	o = P + j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == Q {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn29357(m, q, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if -1 < T {
		goto d
	}
	V = *I(p.Add(a, u(l0)))
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))) = b(W)
	X = *I(p.Add(a, v(u(l0))+12))
	r = X | 2
	*I(p.Add(a, v(u(l0))+12)) = r
	n = r
e:
	if n != 3 {
		goto k
	}
	e = 0
	goto a
b:
	return 0
c:
	am = *I(p.Add(a, v(u(l0))+12))
	n = am
	goto e
h:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Z | 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = *I(p.Add(a, v(u(l1))+28))
	ac = base.I32_div_s(aa-ab, i(24))
	k = ac
	l = 8
l:
	if k == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+28))
	s = ad + l
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == ae {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn29357(m, t, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 1 {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 247 < u((aj+-58)&255) {
		goto m
	}
	ak = 50
	*B(p.Add(a, u(w))) = b(ak)
m:
	al = *I(p.Add(a, v(u(l0))+12))
	x = al | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	n = x
	goto e
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	an = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 9, 1))))
	e = ao ^ 1
	goto a
}
func Fn39336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var h, j, P, o, q, Q, R, S, T, U, V, W, X, r, Y, Z i
	var aa, ab, ac, k, l, ad, s, t, ae, af, ag, ah, ai, w, aj, ak i
	var al, x, am, n, an, ao, e i
	var ap, aq d
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != A {
		goto g
	}
	e = 1
a:
	m.G0 = c + 16
	return e & 1
g:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn35449(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if F < 1 {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((H+-58)&255) {
		goto i
	}
	J = 50
	*B(p.Add(a, u(g))) = b(J)
i:
	K = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = K | 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	N = *I(p.Add(a, v(u(l1))+28))
	O = base.I32_div_s(L-N, i(24))
	h = O
	j = 8
j:
	if h == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+28))
	o = P + j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == Q {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn30703(m, q, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if -1 < T {
		goto d
	}
	V = *I(p.Add(a, u(l0)))
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))) = b(W)
	X = *I(p.Add(a, v(u(l0))+12))
	r = X | 2
	*I(p.Add(a, v(u(l0))+12)) = r
	n = r
e:
	if n != 3 {
		goto k
	}
	e = 0
	goto a
b:
	return 0
c:
	am = *I(p.Add(a, v(u(l0))+12))
	n = am
	goto e
h:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Z | 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = *I(p.Add(a, v(u(l1))+28))
	ac = base.I32_div_s(aa-ab, i(24))
	k = ac
	l = 8
l:
	if k == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+28))
	s = ad + l
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == ae {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn30703(m, t, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 1 {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 247 < u((aj+-58)&255) {
		goto m
	}
	ak = 50
	*B(p.Add(a, u(w))) = b(ak)
m:
	al = *I(p.Add(a, v(u(l0))+12))
	x = al | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	n = x
	goto e
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	an = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 9, 1))))
	e = ao ^ 1
	goto a
}
func Fn39389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var h, j, P, o, q, Q, R, S, T, U, V, W, X, r, Y, Z i
	var aa, ab, ac, k, l, ad, s, t, ae, af, ag, ah, ai, w, aj, ak i
	var al, x, am, n, an, ao, e i
	var ap, aq d
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != A {
		goto g
	}
	e = 1
a:
	m.G0 = c + 16
	return e & 1
g:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn35519(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if F < 1 {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((H+-58)&255) {
		goto i
	}
	J = 50
	*B(p.Add(a, u(g))) = b(J)
i:
	K = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = K | 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	N = *I(p.Add(a, v(u(l1))+28))
	O = base.I32_div_s(L-N, i(24))
	h = O
	j = 8
j:
	if h == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+28))
	o = P + j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == Q {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn30711(m, q, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if -1 < T {
		goto d
	}
	V = *I(p.Add(a, u(l0)))
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))) = b(W)
	X = *I(p.Add(a, v(u(l0))+12))
	r = X | 2
	*I(p.Add(a, v(u(l0))+12)) = r
	n = r
e:
	if n != 3 {
		goto k
	}
	e = 0
	goto a
b:
	return 0
c:
	am = *I(p.Add(a, v(u(l0))+12))
	n = am
	goto e
h:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Z | 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = *I(p.Add(a, v(u(l1))+28))
	ac = base.I32_div_s(aa-ab, i(24))
	k = ac
	l = 8
l:
	if k == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+28))
	s = ad + l
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == ae {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn30711(m, t, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 1 {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 247 < u((aj+-58)&255) {
		goto m
	}
	ak = 50
	*B(p.Add(a, u(w))) = b(ak)
m:
	al = *I(p.Add(a, v(u(l0))+12))
	x = al | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	n = x
	goto e
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	an = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 9, 1))))
	e = ao ^ 1
	goto a
}
func Fn39521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var h, j, P, o, q, Q, R, S, T, U, V, W, X, r, Y, Z i
	var aa, ab, ac, k, l, ad, s, t, ae, af, ag, ah, ai, w, aj, ak i
	var al, x, am, n, an, ao, e i
	var ap, aq d
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if z == 3 {
		e = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if f != A {
		goto g
	}
	e = 1
a:
	m.G0 = c + 16
	return e & 1
g:
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ap
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = aq
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn30372(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	if F < 1 {
		goto h
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if 247 < u((H+-58)&255) {
		goto i
	}
	J = 50
	*B(p.Add(a, u(g))) = b(J)
i:
	K = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = K | 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	N = *I(p.Add(a, v(u(l1))+28))
	O = base.I32_div_s(L-N, i(24))
	h = O
	j = 8
j:
	if h == 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(l1))+28))
	o = P + j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-4)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q == Q {
		goto d
	}
	R = *I(p.Add(a, v(u(l0))+8))
	S = *I(p.Add(a, v(u(l0))+4))
	T = Fn30373(m, q, R, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if -1 < T {
		goto d
	}
	V = *I(p.Add(a, u(l0)))
	W = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 9, 1))) = b(W)
	X = *I(p.Add(a, v(u(l0))+12))
	r = X | 2
	*I(p.Add(a, v(u(l0))+12)) = r
	n = r
e:
	if n != 3 {
		goto k
	}
	e = 0
	goto a
b:
	return 0
c:
	am = *I(p.Add(a, v(u(l0))+12))
	n = am
	goto e
h:
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(Y)
	Z = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = Z | 2
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	ab = *I(p.Add(a, v(u(l1))+28))
	ac = base.I32_div_s(aa-ab, i(24))
	k = ac
	l = 8
l:
	if k == 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(l1))+28))
	s = ad + l
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-4)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if t == ae {
		goto f
	}
	af = *I(p.Add(a, v(u(l0))+8))
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn30373(m, t, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah < 1 {
		goto f
	}
	w = *I(p.Add(a, u(l0)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if 247 < u((aj+-58)&255) {
		goto m
	}
	ak = 50
	*B(p.Add(a, u(w))) = b(ak)
m:
	al = *I(p.Add(a, v(u(l0))+12))
	x = al | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	n = x
	goto e
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	an = *I(p.Add(a, u(l0)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 9, 1))))
	e = ao ^ 1
	goto a
}
func Fn39707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn39698(m, l2, a, l0)
	P = Fn39698(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn39698(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 36
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn39698(m, l2, c, l0)
	ac = Fn39698(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn39698(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn39700(m, l0, q, r, s, l2)
	ao = Fn39698(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn39698(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn39698(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn39698(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn39699(m, l0, n, o, l2)
	ak = Fn39698(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn39698(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn39698(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -124
	L = l0 + 36
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn39708(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn39698(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn39708(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 36
	W = v + 196
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn39708(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn39698(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn39726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ad, J, g, t, ae, w, K, L, af, ag, ah, x, M, n, o, y i
	var ai, h, aj, ak, al, am, N, q, r, s, z, an, e, ao, ap, aq i
	var ar, O, a, f, as, b, at, P, au, av, Q, A, B, j, C, D i
	var E, F, G, R, S, T, aw, ax, ay, H, u, v, U, V, W, az i
	var aA, aB, I, X, Y, Z, aa, ab, c, k, aC, d, aD, ac, aE, aF i
	var l i
	_ = aj
	ad = m.G0
	J = 160
	g = ad - J
	m.G0 = g
	t = 1
	ae = base.I32_div_s(l1-l0, J)
	switch ae {
	case 0, 1:
		l = t
		goto a
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	default:
	}
	O = 160
	a = l0 + O
	f = l0 + 320
	as = m.G0
	b = as - O
	m.G0 = b
	at = Fn39717(m, l2, a, l0)
	P = Fn39717(m, l2, f, a)
	if at != 0 {
		goto n
	}
	if P == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	au = Fn39717(m, l2, a, l0)
	if au == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
b:
	m.G0 = b + 160
	Q = 0
	B = f
	C = l0 + 480
	E = Q
	G = Q
	A = B
	j = C
	D = E
	F = G
o:
	if j == l1 {
		l = 1
		goto a
	}
	R = 100
	S = j + R
	T = A + R
	aw = Fn29683(m, S, T)
	if aw == 0 {
		goto p
	}
	H = 1
f:
	if H == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, g, j, i(160))
	u = D
q:
	v = l0 + u
	base.MemoryCopy(m, v+480, v+320, i(160))
	if u != -320 {
		goto r
	}
	X = l0
s:
	base.MemoryCopy(m, X, g, i(160))
	Y = F + 1
	if Y != 8 {
		Z = Y
		goto g
	}
	l = base.B2i32(j+160 == l1)
a:
	m.G0 = g + 160
	return l
k:
	ab = 160
	c = l0 + ab
	k = l1 + -160
	aC = m.G0
	d = aC - ab
	m.G0 = d
	aD = Fn39717(m, l2, c, l0)
	ac = Fn39717(m, l2, k, c)
	if aD != 0 {
		goto t
	}
	if ac == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	aE = Fn39717(m, l2, c, l0)
	if aE == 0 {
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
c:
	m.G0 = d + 160
	l = t
	goto a
m:
	N = 160
	q = l0 + N
	r = l0 + 320
	s = l0 + 480
	z = l1 + -160
	an = m.G0
	e = an - N
	m.G0 = e
	Fn39719(m, l0, q, r, s, l2)
	ao = Fn39717(m, l2, z, s)
	if ao == 0 {
		goto d
	}
	base.MemoryCopy(m, e, s, i(160))
	base.MemoryCopy(m, s, z, i(160))
	base.MemoryCopy(m, z, e, i(160))
	ap = Fn39717(m, l2, s, r)
	if ap == 0 {
		goto d
	}
	base.MemoryCopy(m, e, r, i(160))
	base.MemoryCopy(m, r, s, i(160))
	base.MemoryCopy(m, s, e, i(160))
	aq = Fn39717(m, l2, r, q)
	if aq == 0 {
		goto d
	}
	base.MemoryCopy(m, e, q, i(160))
	base.MemoryCopy(m, q, r, i(160))
	base.MemoryCopy(m, r, e, i(160))
	ar = Fn39717(m, l2, q, l0)
	if ar == 0 {
		goto d
	}
	base.MemoryCopy(m, e, l0, i(160))
	base.MemoryCopy(m, l0, q, i(160))
	base.MemoryCopy(m, q, e, i(160))
d:
	m.G0 = e + 160
	l = t
	goto a
l:
	M = 160
	n = l0 + M
	o = l0 + 320
	y = l1 + -160
	ai = m.G0
	h = ai - M
	m.G0 = h
	aj = Fn39718(m, l0, n, o, l2)
	ak = Fn39717(m, l2, y, o)
	if ak == 0 {
		goto e
	}
	base.MemoryCopy(m, h, o, i(160))
	base.MemoryCopy(m, o, y, i(160))
	base.MemoryCopy(m, y, h, i(160))
	al = Fn39717(m, l2, o, n)
	if al == 0 {
		goto e
	}
	base.MemoryCopy(m, h, n, i(160))
	base.MemoryCopy(m, n, o, i(160))
	base.MemoryCopy(m, o, h, i(160))
	am = Fn39717(m, l2, n, l0)
	if am == 0 {
		goto e
	}
	base.MemoryCopy(m, h, l0, i(160))
	base.MemoryCopy(m, l0, n, i(160))
	base.MemoryCopy(m, n, h, i(160))
e:
	m.G0 = h + 160
	l = t
	goto a
j:
	w = l1 + -160
	K = l1 + -60
	L = l0 + 100
	af = Fn29683(m, K, L)
	if af == 0 {
		goto u
	}
	x = 1
h:
	if x == 0 {
		l = t
		goto a
	}
	base.MemoryCopy(m, g, l0, i(160))
	base.MemoryCopy(m, l0, w, i(160))
	base.MemoryCopy(m, w, g, i(160))
	l = t
	goto a
u:
	ag = Fn29684(m, K, L)
	if ag == 0 {
		x = 0
		goto h
	}
	ah = Fn39727(m, w, l0)
	x = ah
	goto h
n:
	if P != 0 {
		base.MemoryCopy(m, b, l0, i(160))
		base.MemoryCopy(m, l0, f, i(160))
		base.MemoryCopy(m, f, b, i(160))
		goto b
	}
	base.MemoryCopy(m, b, l0, i(160))
	base.MemoryCopy(m, l0, a, i(160))
	base.MemoryCopy(m, a, b, i(160))
	av = Fn39717(m, l2, f, a)
	if av == 0 {
		goto b
	}
	base.MemoryCopy(m, b, a, i(160))
	base.MemoryCopy(m, a, f, i(160))
	base.MemoryCopy(m, f, b, i(160))
	goto b
g:
	aa = 160
	B = j
	C = j + aa
	E = D + aa
	G = Z
	A = B
	j = C
	D = E
	F = G
	goto o
p:
	ax = Fn29684(m, S, T)
	if ax == 0 {
		H = 0
		goto f
	}
	ay = Fn39727(m, j, A)
	H = ay
	goto f
v:
	X = l0 + U + 480
	goto s
r:
	U = u + -160
	V = g + 100
	W = v + 260
	az = Fn29683(m, V, W)
	if az == 0 {
		goto w
	}
	I = 1
i:
	if I != 0 {
		u = U
		goto q
	}
	goto v
w:
	aA = Fn29684(m, V, W)
	if aA == 0 {
		I = 0
		goto i
	}
	aB = Fn39727(m, g, v+160)
	I = aB
	goto i
t:
	if ac != 0 {
		base.MemoryCopy(m, d, l0, i(160))
		base.MemoryCopy(m, l0, k, i(160))
		base.MemoryCopy(m, k, d, i(160))
		goto c
	}
	base.MemoryCopy(m, d, l0, i(160))
	base.MemoryCopy(m, l0, c, i(160))
	base.MemoryCopy(m, c, d, i(160))
	aF = Fn39717(m, l2, k, c)
	if aF == 0 {
		goto c
	}
	base.MemoryCopy(m, d, c, i(160))
	base.MemoryCopy(m, c, k, i(160))
	base.MemoryCopy(m, k, d, i(160))
	goto c
}
func Fn40055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, c, Q, R, q, S, T, U, e, V, r, s, t, w, g, x i
	var h, f, W, X, y, k, z, l i
	var n, Y, Z, aa, ab, A, C, o, E, F, ac, ad, ae, af, G, H j
	var K, L, N, O d
	P = m.G0
	c = P - 112
	m.G0 = c
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if Q != R {
		y = l0 + 4
		k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
		if k != z {
			N = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = N
			O = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
			*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = O
			*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = O
			*D(p.Add(a, v(u(l1))+32)) = N
			l = k + 24
			for {
				if l == z {
					break
				}
				Fn30812(m, l1, l)
				a = m.M
				l = l + 24
				continue
				break
			}
		} else {
			G = -4503599627370497
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = G
			H = 9218868437227405311
			*J(p.Add(a, v(u(l1))+8)) = H
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = G
			*J(p.Add(a, v(u(l1))+16)) = H
		}
	} else {
		n = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = n
		*J(p.Add(a, v(u(c))+56)) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = n
		*J(p.Add(a, v(u(c))+80)) = n
		q = 10841320
		*I(p.Add(a, v(u(c))+48)) = q
		S = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 1))) = b(S)
		*I(p.Add(a, v(u(c))+72)) = q
		T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
		e = T
		for {
			if e != U {
				r = *I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
				if r == s {
				} else {
					o = 9221120237041090560
					*J(p.Add(a, v(u(c))+16)) = o
					*J(p.Add(a, v(u(c))+8)) = o
					*J(p.Add(a, v(u(c))+40)) = o
					*J(p.Add(a, v(u(c))+32)) = o
					t = 10841320
					*I(p.Add(a, u(c))) = t
					*I(p.Add(a, v(u(c))+24)) = t
					*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = s
					*I(p.Add(a, v(u(c))+104)) = r
					w = c + 104
					g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
					x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
					if g != x {
						K = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
						*D(p.Add(a, v(u(c))+8)) = K
						L = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8)))
						*D(p.Add(a, v(u(c))+16)) = L
						*D(p.Add(a, v(u(c))+40)) = L
						*D(p.Add(a, v(u(c))+32)) = K
						h = g + 24
						for {
							if h == x {
								break
							}
							Fn30812(m, c, h)
							a = m.M
							h = h + 24
							continue
							break
						}
					} else {
						E = -4503599627370497
						*J(p.Add(a, v(u(c))+32)) = E
						F = 9218868437227405311
						*J(p.Add(a, v(u(c))+8)) = F
						*J(p.Add(a, v(u(c))+40)) = E
						*J(p.Add(a, v(u(c))+16)) = F
					}
					f = c + 48
					W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 1))))
					if W != 0 {
						Fn30839(m, f, c)
						a = m.M
					} else {
						ac = *J(p.Add(a, v(u(c))+8))
						*J(p.Add(a, v(u(f))+8)) = ac
						ad = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = ad
						ae = *J(p.Add(a, v(u(c))+32))
						*J(p.Add(a, v(u(f))+32)) = ae
						af = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
						*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = af
						X = 1
						*B(p.Add(a, v(u(f))+48)) = b(X)
					}
				}
				e = e + 24
				continue
			}
			break
			break
		}
		V = i(*B(p.Add(a, v(u(c))+96)))
		if V != 1 {
			A = -4503599627370497
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = A
			C = 9218868437227405311
			*J(p.Add(a, v(u(l1))+8)) = C
			*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = A
			*J(p.Add(a, v(u(l1))+16)) = C
		} else {
			Y = *J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = Y
			Z = *J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = Z
			aa = *J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = aa
			ab = *J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = ab
		}
	}
	m.G0 = c + 112
	return
}
func Fn41017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, H, af, c, K, y, q, ag, ah, h, ai, k, L, aj, z i
	var A, ak, N, al, O, am, P, an, B, C, ao, Q, ap, aq, R, S i
	var ar, r, T, U, V, W, d, e, as, l, s, at, au, X, av, t i
	var w, x, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, f, aG, o i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, aR, Y, aS, D, E i
	var aT, Z, aa, aU, F, G, aV, ab, aW, ac, aX, ad, aY i
	var aZ j
	_ = am
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	H = b + 8
	*I(p.Add(a, v(u(b))+4)) = H
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = af
f:
	if c == l1+4 {
		goto g
	}
	K = c + 24
	y = c + 20
	q = b + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn31411(m, q, ag)
	a = m.M
	*I(p.Add(a, u(q))) = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = ah
h:
	if h != K {
		goto i
	}
	ai = *I(p.Add(a, v(u(b))+4))
	k = ai
j:
	if k != H {
		goto k
	}
	L = *I(p.Add(a, v(u(c))+4))
	if L == 0 {
		goto l
	}
	aj = Fn31424(m, L)
	a = m.M
	N = aj
m:
	c = N
	goto f
g:
	ad = b + 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	Fn31411(m, ad, aY)
	a = m.M
	m.G0 = b + 16
	return
c:
	aW = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = b + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	Fn31411(m, ac, aX)
	a = m.M
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	return
i:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	S = aq + R
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(S)>>2)&1073741820)), 0, 4)))
	r = ar + S&15*248
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	U = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	W = base.B2i32(V == U)
	if base.B2i32(T == U)&(W|base.B2i32(V == 3)) != 0 {
		goto n
	}
	if base.B2i32(T == 3)&W == 0 {
		goto d
	}
n:
	d = r + 148
	e = r + 44
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	l = as
o:
	if l == K {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if R == s {
		goto e
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, v(u(l0))+16))
	X = au + s
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(X)>>2)&1073741820)), 0, 4)))
	t = av + X&15*248
	w = t + 44
	x = t + 148
	n = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aw == ax {
		f = n
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ay != az {
		f = n
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aA != aB {
		f = n
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if -1 < aC {
		f = n
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aD < 0 {
		f = n
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	f = base.B2i32(aE == aF)
a:
	if f == 0 {
		goto p
	}
	Fn41441(m, t, b+4, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
p:
	o = 0
	aH = *I(p.Add(a, u(d)))
	aI = *I(p.Add(a, u(e)))
	if aH == aI {
		g = o
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aJ != aK {
		g = o
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if aL != aM {
		g = o
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if -1 < aN {
		g = o
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if aO < 0 {
		g = o
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	g = base.B2i32(aP == aQ)
b:
	if g == 0 {
		goto e
	}
	Fn41441(m, t, b+4, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
e:
	Y = *I(p.Add(a, v(u(l))+4))
	if Y == 0 {
		goto q
	}
	aS = Fn31424(m, Y)
	a = m.M
	Z = aS
r:
	l = Z
	goto o
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, u(b))) = al
	O = Fn31447(m, y, b)
	a = m.M
	if O != c+24 {
		goto s
	}
t:
	P = *I(p.Add(a, v(u(k))+4))
	if P == 0 {
		goto u
	}
	an = Fn31424(m, P)
	a = m.M
	Q = an
v:
	k = Q
	goto j
l:
	z = c
w:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != ak {
		z = A
		goto w
	}
	N = A
	goto m
s:
	am = Fn31315(m, y, O)
	a = m.M
	goto t
u:
	B = k
x:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if B != ao {
		B = C
		goto x
	}
	Q = C
	goto v
d:
	aa = *I(p.Add(a, v(u(h))+4))
	if aa == 0 {
		goto y
	}
	aU = Fn31424(m, aa)
	a = m.M
	ab = aU
z:
	h = ab
	goto h
q:
	D = l
A:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != aT {
		D = E
		goto A
	}
	Z = E
	goto r
y:
	F = h
B:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != aV {
		F = G
		goto B
	}
	ab = G
	goto z
}
func Fn41101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, b, H, af, c, K, y, q, ag, ah, h, ai, k, L, aj, z i
	var A, ak, N, al, O, am, P, an, B, C, ao, Q, ap, aq, R, S i
	var ar, r, T, U, V, W, d, e, as, l, s, at, au, X, av, t i
	var w, x, n, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, f, aG, o i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g, aR, Y, aS, D, E i
	var aT, Z, aa, aU, F, G, aV, ab, aW, ac, aX, ad, aY i
	var aZ j
	_ = am
	ae = m.G0
	b = ae - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 0
	H = b + 8
	*I(p.Add(a, v(u(b))+4)) = H
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = af
f:
	if c == l1+4 {
		goto g
	}
	K = c + 24
	y = c + 20
	q = b + 4
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	Fn31411(m, q, ag)
	a = m.M
	*I(p.Add(a, u(q))) = b + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 8))) = 0
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	h = ah
h:
	if h != K {
		goto i
	}
	ai = *I(p.Add(a, v(u(b))+4))
	k = ai
j:
	if k != H {
		goto k
	}
	L = *I(p.Add(a, v(u(c))+4))
	if L == 0 {
		goto l
	}
	aj = Fn31424(m, L)
	a = m.M
	N = aj
m:
	c = N
	goto f
g:
	ad = b + 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	Fn31411(m, ad, aY)
	a = m.M
	m.G0 = b + 16
	return
c:
	aW = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = b + 4
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	Fn31411(m, ac, aX)
	a = m.M
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	return
i:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	S = aq + R
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(S)>>2)&1073741820)), 0, 4)))
	r = ar + S&15*248
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	U = 1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 144, 4)))
	W = base.B2i32(V == U)
	if base.B2i32(T == U)&(W|base.B2i32(V == 3)) != 0 {
		goto n
	}
	if base.B2i32(T == 3)&W == 0 {
		goto d
	}
n:
	d = r + 148
	e = r + 44
	as = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	l = as
o:
	if l == K {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if R == s {
		goto e
	}
	at = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, v(u(l0))+16))
	X = au + s
	av = *I(p.Add(a, base.MemoryEA(m, v(u(at+i(u(X)>>2)&1073741820)), 0, 4)))
	t = av + X&15*248
	w = t + 44
	x = t + 148
	n = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aw == ax {
		f = n
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if ay != az {
		f = n
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aA != aB {
		f = n
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if -1 < aC {
		f = n
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aD < 0 {
		f = n
		goto a
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	f = base.B2i32(aE == aF)
a:
	if f == 0 {
		goto p
	}
	Fn41234(m, t, b+4, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
p:
	o = 0
	aH = *I(p.Add(a, u(d)))
	aI = *I(p.Add(a, u(e)))
	if aH == aI {
		g = o
		goto b
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aJ != aK {
		g = o
		goto b
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if aL != aM {
		g = o
		goto b
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if -1 < aN {
		g = o
		goto b
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if aO < 0 {
		g = o
		goto b
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	g = base.B2i32(aP == aQ)
b:
	if g == 0 {
		goto e
	}
	Fn41234(m, t, b+4, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
e:
	Y = *I(p.Add(a, v(u(l))+4))
	if Y == 0 {
		goto q
	}
	aS = Fn31424(m, Y)
	a = m.M
	Z = aS
r:
	l = Z
	goto o
k:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	*I(p.Add(a, u(b))) = al
	O = Fn31447(m, y, b)
	a = m.M
	if O != c+24 {
		goto s
	}
t:
	P = *I(p.Add(a, v(u(k))+4))
	if P == 0 {
		goto u
	}
	an = Fn31424(m, P)
	a = m.M
	Q = an
v:
	k = Q
	goto j
l:
	z = c
w:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if z != ak {
		z = A
		goto w
	}
	N = A
	goto m
s:
	am = Fn31315(m, y, O)
	a = m.M
	goto t
u:
	B = k
x:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 8, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if B != ao {
		B = C
		goto x
	}
	Q = C
	goto v
d:
	aa = *I(p.Add(a, v(u(h))+4))
	if aa == 0 {
		goto y
	}
	aU = Fn31424(m, aa)
	a = m.M
	ab = aU
z:
	h = ab
	goto h
q:
	D = l
A:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if D != aT {
		D = E
		goto A
	}
	Z = E
	goto r
y:
	F = h
B:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if F != aV {
		F = G
		goto B
	}
	ab = G
	goto z
}
func Fn42343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, n, ak, o, A i
	var al, am, an, q, B, ao i
	var b, e, f, F, c, G, l, H, I, r, K, C, L, N, s, t d
	var ap, aq, w, x, ar, as, at, au, g, O, av, aw, P, Q, R, ax d
	var y, z, ay, az, aA, aB, h, S, T, U, V, W, X d
	var E j
	_ = am
	Y = base.AtomicLoad32_8u(m, i(0), i(18373184))
	if Y&1 != 0 {
		goto e
	}
	Z = Fn8947(m, 18373184)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373176, 8))) = 4614256656552045848
	Fn8949(m, 18373184)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = base.AtomicLoad32_8u(m, i(0), i(18373200))
	if ac&1 != 0 {
		goto f
	}
	ad = Fn8947(m, 18373200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373192, 8))) = 4609753056924675352
	Fn8949(m, 18373200)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	ag = base.AtomicLoad32_8u(m, i(0), i(18373216))
	if ag&1 != 0 {
		goto g
	}
	ah = Fn8947(m, 18373216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373208, 8))) = 4605249457297304856
	Fn8949(m, 18373216)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
g:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = d(0.6666666666666666)
	E = base.I64_reinterpret_f64(e)
	n = base.I32_wrap_i64(j(v(E)>>32)) & 2147483647
	if u(n) < 1072693248 {
		goto i
	}
	if n+-1072693248|base.I32_wrap_i64(E) != 0 {
		goto j
	}
	s = base.F64_add(base.F64_mul(e, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_le(base.F64_abs(b), s) == 0 {
		goto k
	}
	ap = *D(p.Add(a, base.MemoryEA(m, 0, 18373176, 8)))
	ak = m.G0
	o = ak - 16
	m.G0 = o
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto l
	}
	if u(A) < 1045430272 {
		g = b
		goto b
	}
	aq = Fn11985(m, b, d(0), 0)
	a = m.M
	g = aq
b:
	m.G0 = o + 16
	W = base.F64_mul(g, base.F64_mul(base.F64_mul(ap, d(3)), d(0.125)))
	X = t
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = X
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = W
	return
a:
	return
i:
	if 1071644671 < u(n) {
		goto n
	}
	if u(n+-1048576) < 1044381696 {
		N = e
		goto h
	}
	f = base.F64_mul(e, e)
	s = base.F64_add(base.F64_mul(e, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), e)
	goto d
j:
	s = base.F64_div(d(0), base.F64_sub(e, e))
	goto d
h:
	s = N
	goto d
n:
	F = d(1)
	c = base.F64_mul(base.F64_sub(F, base.F64_abs(e)), d(0.5))
	G = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), F))
	l = base.F64_sqrt(c)
	if u(n) < 1072640819 {
		goto o
	}
	H = base.F64_add(base.F64_mul(l, G), l)
	C = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(H, H), d(-6.123233995736766e-17)))
p:
	if E < 0 {
		goto q
	}
	L = C
r:
	N = L
	goto h
o:
	I = d(0.7853981633974483)
	r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(l) & -4294967296)
	K = base.F64_div(base.F64_sub(c, base.F64_mul(r, r)), base.F64_add(l, r))
	C = base.F64_add(base.F64_sub(base.F64_sub(I, base.F64_add(r, r)), base.F64_sub(base.F64_mul(base.F64_add(l, l), G), base.F64_sub(d(6.123233995736766e-17), base.F64_add(K, K)))), I)
	goto p
q:
	L = base.F64_neg(C)
	goto r
k:
	am = 0
	O = *D(p.Add(a, base.MemoryEA(m, 0, 18373208, 8)))
	av = *D(p.Add(a, k[22]))
	aw = *D(p.Add(a, k[23]))
	P = base.F64_floor(base.F64_add(base.F64_div(base.F64_add(t, t), aw), d(2)))
	if base.F64_ge(P, d(4)) != 0 {
		goto s
	}
	Q = P
t:
	R = base.F64_add(base.F64_mul(O, d(-3)), base.F64_mul(av, Q))
	an = m.G0
	q = an - 16
	m.G0 = q
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto u
	}
	if u(B) < 1045430272 {
		h = b
		goto c
	}
	ax = Fn11985(m, b, d(0), 0)
	a = m.M
	h = ax
c:
	m.G0 = q + 16
	S = base.F64_sqrt(base.F64_mul(base.F64_sub(d(1), base.F64_abs(h)), d(3)))
	T = d(0)
	if base.F64_lt(b, T) != 0 {
		goto v
	}
	U = T
w:
	if base.F64_gt(b, d(0)) != 0 {
		goto x
	}
	V = U
y:
	W = base.F64_mul(base.F64_sub(d(2), S), base.F64_mul(O, V))
	X = base.F64_add(base.F64_mul(base.F64_sub(t, R), S), R)
	goto m
l:
	if !(u(A) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	al = Fn11984(m, b, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch al & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	ar = Fn11985(m, x, w, 1)
	a = m.M
	g = ar
	goto b
B:
	au = Fn11982(m, x, w)
	a = m.M
	g = base.F64_neg(au)
	goto b
A:
	at = Fn11985(m, x, w, 1)
	a = m.M
	g = base.F64_neg(at)
	goto b
z:
	as = Fn11982(m, x, w)
	a = m.M
	g = as
	goto b
s:
	Q = d(3)
	goto t
u:
	if !(u(B) < 2146435072) {
		h = base.F64_sub(b, b)
		goto c
	}
	ao = Fn11984(m, b, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch ao & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	ay = Fn11985(m, z, y, 1)
	a = m.M
	h = ay
	goto c
E:
	aB = Fn11982(m, z, y)
	a = m.M
	h = base.F64_neg(aB)
	goto c
D:
	aA = Fn11985(m, z, y, 1)
	a = m.M
	h = base.F64_neg(aA)
	goto c
C:
	az = Fn11982(m, z, y)
	a = m.M
	h = az
	goto c
v:
	U = d(-1)
	goto w
x:
	V = d(1)
	goto y
}
func Fn42459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var V, e, W, X, Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai i
	var aj, ak, al, n, E, am, an, o, F, ao, ap, q, G, aq, ar, r i
	var H, as i
	var at, c, au, N, O, K, av, aw, t, w, ax, ay, az, aA, f, aB d
	var P, Q, R, S, aC, aD, aE, aF, l, aG, aH, aI, aJ, x, aK, T d
	var L, U, b, aL, y, z, aM, aN, aO, aP, g, aQ, aR, A, C, aS d
	var aT, aU, aV, h, aW, aX d
	var aY j
	_, _ = ai, aj
	V = m.G0
	e = V - 32
	m.G0 = e
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	W = base.AtomicLoad32_8u(m, i(0), i(18374688))
	if W&1 != 0 {
		goto f
	}
	X = Fn8947(m, 18374688)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374680, 8))) = 4605249457297304856
	Fn8949(m, 18374688)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	aa = base.AtomicLoad32_8u(m, i(0), i(18374704))
	if aa&1 != 0 {
		goto g
	}
	ab = Fn8947(m, 18374704)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374696, 8))) = 4609753056924675352
	Fn8949(m, 18374704)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
g:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ae = 0
	au = *D(p.Add(a, base.MemoryEA(m, 0, 18374696, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(base.F64_abs(c), au)), d(1e-10)) == ae {
		goto i
	}
	N = d(0)
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	if base.F64_le(base.F64_mul(c, O), N) == 0 {
		L = N
		U = O
		goto h
	}
	s = Fn41819(m, e+16, -20)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 429496729693
	*I(p.Add(a, v(u(e))+4)) = 575089
	*I(p.Add(a, u(e))) = 247105
	Fn41820(m, s, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	b = base.F64_mul(at, U)
	ap = m.G0
	q = ap - 16
	m.G0 = q
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(G) {
		goto k
	}
	if u(G) < 1045430272 {
		g = b
		goto b
	}
	aL = Fn11985(m, b, d(0), 0)
	a = m.M
	g = aL
b:
	m.G0 = q + 16
	aQ = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(aQ, base.F64_mul(L, g))
	ar = m.G0
	r = ar - 16
	m.G0 = r
	H = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(H) {
		goto l
	}
	if u(H) < 1044816030 {
		h = d(1)
		goto c
	}
	aR = Fn11982(m, b, d(0))
	a = m.M
	h = aR
c:
	m.G0 = r + 16
	aW = *D(p.Add(a, v(u(l1))+96))
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(aW, base.F64_sub(aX, base.F64_mul(L, h)))
	m.G0 = e + 32
	return
i:
	K = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 8)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 1))))
	if ak != 1 {
		goto m
	}
	al = m.G0
	n = al - 16
	m.G0 = n
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if 1072243195 < u(E) {
		goto n
	}
	if u(E) < 1045430272 {
		f = c
		goto d
	}
	aw = Fn11985(m, c, d(0), 0)
	a = m.M
	f = aw
d:
	m.G0 = n + 16
	aB = *D(p.Add(a, u(l3)))
	P = d(1)
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	R = base.F64_mul(f, Q)
	S = d(0.5)
	aC = Fn9793(m, base.F64_div(base.F64_sub(P, R), base.F64_add(R, P)), base.F64_mul(Q, S))
	a = m.M
	aD = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), aB), S))
	a = m.M
	aE = Fn9793(m, base.F64_div(aD, aC), K)
	a = m.M
	T = aE
o:
	L = base.F64_mul(av, T)
	U = K
	goto h
j:
	ah = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	ai = Fn8971(m, s+8)
	a = m.M
	aj = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto a
m:
	aF = *D(p.Add(a, k[24]))
	l = base.F64_add(base.F64_mul(c, d(0.5)), aF)
	an = m.G0
	o = an - 16
	m.G0 = o
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(F) {
		goto p
	}
	if u(F) < 1044381696 {
		x = l
		goto e
	}
	aG = Fn11988(m, l, d(0), 0)
	a = m.M
	x = aG
e:
	m.G0 = o + 16
	aK = Fn9793(m, x, base.F64_neg(K))
	a = m.M
	T = aK
	goto o
n:
	if !(u(E) < 2146435072) {
		f = base.F64_sub(c, c)
		goto d
	}
	am = Fn11984(m, c, n)
	a = m.M
	t = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	w = *D(p.Add(a, u(n)))
	switch am & 3 {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	}
	ax = Fn11985(m, w, t, 1)
	a = m.M
	f = ax
	goto d
s:
	aA = Fn11982(m, w, t)
	a = m.M
	f = base.F64_neg(aA)
	goto d
r:
	az = Fn11985(m, w, t, 1)
	a = m.M
	f = base.F64_neg(az)
	goto d
q:
	ay = Fn11982(m, w, t)
	a = m.M
	f = ay
	goto d
p:
	if !(u(F) < 2146435072) {
		x = base.F64_sub(l, l)
		goto e
	}
	ao = Fn11984(m, l, o)
	a = m.M
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	aJ = Fn11988(m, aH, aI, ao&1)
	a = m.M
	x = aJ
	goto e
k:
	if !(u(G) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	aq = Fn11984(m, b, q)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	z = *D(p.Add(a, u(q)))
	switch aq & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aM = Fn11985(m, z, y, 1)
	a = m.M
	g = aM
	goto b
v:
	aP = Fn11982(m, z, y)
	a = m.M
	g = base.F64_neg(aP)
	goto b
u:
	aO = Fn11985(m, z, y, 1)
	a = m.M
	g = base.F64_neg(aO)
	goto b
t:
	aN = Fn11982(m, z, y)
	a = m.M
	g = aN
	goto b
l:
	if !(u(H) < 2146435072) {
		h = base.F64_sub(b, b)
		goto c
	}
	as = Fn11984(m, b, r)
	a = m.M
	A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	C = *D(p.Add(a, u(r)))
	switch as & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	aS = Fn11982(m, C, A)
	a = m.M
	h = aS
	goto c
y:
	aV = Fn11985(m, C, A, 1)
	a = m.M
	h = aV
	goto c
x:
	aU = Fn11982(m, C, A)
	a = m.M
	h = base.F64_neg(aU)
	goto c
w:
	aT = Fn11985(m, C, A, 1)
	a = m.M
	h = base.F64_neg(aT)
	goto c
}
func Fn42460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ac, c, ad, ae, af, ag, ah, y, ai, O, aj, s, ak, al, am, an i
	var ao, l, o, P, z, Q, R, t, q, w i
	var ap, aq, S, A, ar, C, E, F, G, as, at, T, au, h, k, e d
	var H, f, U, V, av, aw, W, X, K, x, ax, ay, g, n, az, aA d
	var aB, r, aC, L, b, Y, aD, Z d
	var aE, aa, ab, N j
	_, _ = an, ao
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	ad = base.AtomicLoad32_8u(m, i(0), i(18374720))
	if ad&1 != 0 {
		goto e
	}
	ae = Fn8947(m, 18374720)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18374712, 8))) = 4609753056924675352
	Fn8949(m, 18374720)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
e:
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	A = base.F64_div(aq, S)
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	C = base.F64_sub(ar, base.F64_div(ap, S))
	E = Fn33775(m, A, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if base.F64_eq(E, d(0)) != 0 {
		goto j
	}
	F = *D(p.Add(a, v(u(l0))+312))
	y = base.F64_lt(F, d(0))
	if y != 0 {
		goto k
	}
	G = E
l:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 1))))
	if ai != 1 {
		goto m
	}
	as = *D(p.Add(a, v(u(l0))+328))
	at = Fn9793(m, base.F64_div(G, as), base.F64_div(d(1), F))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = at
	O = 16
	T = Fn42322(m, c+O, l1+O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = T
	if base.F64_ne(T, math.Float64frombits(v(0x7ff0000000000000))) != 0 {
		goto f
	}
	s = Fn41819(m, c+16, -20)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*J(p.Add(a, v(u(c))+8)) = 446676598912
	*I(p.Add(a, v(u(c))+4)) = 570243
	*I(p.Add(a, u(c))) = 247105
	Fn41820(m, s, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	m.G0 = c + 32
	return
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	Y = *D(p.Add(a, base.MemoryEA(m, 0, 18374712, 8)))
	aD = *D(p.Add(a, v(u(l0))+312))
	if base.F64_gt(aD, d(0)) != 0 {
		goto o
	}
	Z = base.F64_neg(Y)
p:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = Z
	goto g
k:
	G = base.F64_neg(E)
	goto l
f:
	ay = *D(p.Add(a, v(u(l0))+312))
	if y != 0 {
		goto q
	}
	g = A
r:
	if y != 0 {
		goto s
	}
	n = C
t:
	if base.F64_eq(n, n)&base.F64_eq(g, g) != 0 {
		goto u
	}
	b = base.F64_add(g, n)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b, ay)
	goto g
m:
	au = *D(p.Add(a, v(u(l0))+328))
	h = Fn9793(m, base.F64_div(au, G), base.F64_div(d(1), F))
	a = m.M
	aa = base.I64_reinterpret_f64(h)
	l = base.I32_wrap_i64(j(v(aa)>>32)) & 2147483647
	if u(l) < 1141899264 {
		goto v
	}
	if base.F64_ne(h, h) != 0 {
		K = h
		goto d
	}
	x = base.F64_copysign(d(1.5707963267948966), h)
h:
	ax = *D(p.Add(a, base.MemoryEA(m, 0, 18374712, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(base.F64_add(x, x), ax)
	goto f
n:
	am = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 10891920
	an = Fn8971(m, s+8)
	a = m.M
	ao = Fn8959(m, s)
	a = m.M
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto b
d:
	x = K
	goto h
v:
	if 1071382527 < u(l) {
		goto w
	}
	if 1044381696 <= u(l) {
		e = h
		o = -1
		goto c
	}
	K = h
	goto d
c:
	H = base.F64_mul(e, e)
	f = base.F64_mul(H, H)
	U = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	V = base.F64_mul(H, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(l) {
		goto x
	}
	x = base.F64_sub(e, base.F64_mul(e, base.F64_add(U, V)))
	goto h
w:
	k = base.F64_abs(h)
	if 1072889855 < u(l) {
		goto y
	}
	if 1072037887 < u(l) {
		goto z
	}
	e = base.F64_div(base.F64_add(base.F64_add(k, k), d(-1)), base.F64_add(k, d(2)))
	o = 0
	goto c
y:
	if 1073971199 < u(l) {
		goto A
	}
	e = base.F64_div(base.F64_add(k, d(-1.5)), base.F64_add(base.F64_mul(k, d(1.5)), d(1)))
	o = 2
	goto c
z:
	e = base.F64_div(base.F64_add(k, d(-1)), base.F64_add(k, d(1)))
	o = 1
	goto c
A:
	e = base.F64_div(d(-1), k)
	o = 3
	goto c
x:
	P = o << 3
	av = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 9826080, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 9826112, 8)))
	W = base.F64_sub(av, base.F64_sub(base.F64_sub(base.F64_mul(e, base.F64_add(U, V)), aw), e))
	if aa < 0 {
		goto B
	}
	X = W
C:
	K = X
	goto d
B:
	X = base.F64_neg(W)
	goto C
q:
	g = base.F64_neg(A)
	goto r
s:
	n = base.F64_neg(C)
	goto t
u:
	ab = base.I64_reinterpret_f64(n)
	z = base.I32_wrap_i64(j(v(ab) >> 32))
	Q = base.I32_wrap_i64(ab)
	if z+-1072693248|Q == 0 {
		az = Fn11980(m, g)
		a = m.M
		b = az
		goto a
	}
	R = i(u(z)>>30) & 2
	N = base.I64_reinterpret_f64(g)
	t = R | base.I32_wrap_i64(j(v(N)>>63))
	q = base.I32_wrap_i64(j(v(N)>>32)) & 2147483647
	if q|base.I32_wrap_i64(N) != 0 {
		goto D
	}
	switch t {
	default:
		L = g
	case 2:
		goto E
	case 3:
		goto F
	}
i:
	b = L
	goto a
D:
	w = z & 2147483647
	if w|Q != 0 {
		goto G
	}
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto a
F:
	b = d(-3.141592653589793)
	goto a
E:
	b = d(3.141592653589793)
	goto a
G:
	if w != 2146435072 {
		goto H
	}
	if q == 2146435072 {
		aA = *D(p.Add(a, base.MemoryEA(m, v(u(t<<3)), 9826144, 8)))
		b = aA
		goto a
	}
	aC = *D(p.Add(a, base.MemoryEA(m, v(u(t<<3)), 9826176, 8)))
	L = aC
	goto i
H:
	if q == 2146435072 {
		goto I
	}
	if u(q) <= u(w+67108864) {
		goto J
	}
I:
	b = base.F64_copysign(d(1.5707963267948966), g)
	goto a
J:
	if R == 0 {
		goto K
	}
	if u(q+67108864) < u(w) {
		r = d(0)
		goto L
	}
K:
	aB = Fn11980(m, base.F64_abs(base.F64_div(g, n)))
	a = m.M
	r = aB
L:
	switch t {
	default:
		L = r
		goto i
	case 1:
		goto M
	case 2:
		goto N
	case 3:
	}
	b = base.F64_add(base.F64_add(r, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
N:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(r, d(-1.2246467991473532e-16)))
	goto a
M:
	b = base.F64_neg(r)
	goto a
o:
	Z = Y
	goto p
}
func Fn43759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, e, N, O, b, y, P, j, Q, R, S, c, z, T, U, V i
	var l, n, g, A, o, W, B, X, C, D, Y, Z, q, aa, d, ab i
	var r, E, F, h, s, G, H, t, w, J, K, ac, x, ad, ae, af i
	var f, ag, ah, ai i
	L = m.G0
	e = L - 16
	m.G0 = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 4)))
	if O != 0 {
		goto e
	}
	b = N
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5192, 4)))
	if y != 0 {
		z = y
		goto g
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = *I(p.Add(a, v(u(b))+4))
	if u(P-j) < 16 {
		goto h
	}
	*I(p.Add(a, v(u(b))+4)) = j + 16
	c = j
i:
	if c == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	*I(p.Add(a, v(u(c))+4)) = c
j:
	*I(p.Add(a, v(u(l0))+v(k[25]))) = c
	z = c
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if u(T) < 17 {
		goto k
	}
	U = *I(p.Add(a, v(u(l0))+1756))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 52, 4)))
	l = 1754
	n = 0
	g = -40
l:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[19]))), 0, 4)))
	if l < o {
		goto c
	}
	if A+o <= l {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	B = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W+(l-o)<<(uint(B)%32)+n<<(uint(B)%32))), 0, 4)))
	D = X
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 16
	Fn25222(m, l0, 1, 1754, D, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
e:
	b = l0 + 6948
	goto f
h:
	Q = Fn52150(m, b, 16)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = Q
		goto i
	}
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
a:
	return
k:
	Z = Fn9478(m, l1)
	a = m.M
	q = Fn52155(m, b, l1, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+v(k[25])))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if ab == 0 {
		goto d
	}
	r = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if E == 0 {
		goto d
	}
	F = r
	h = q
	s = E
	G = r + 4
n:
	H = Fn9471(m, h, s)
	a = m.M
	if H == 0 {
		goto b
	}
	if H < 1 {
		t = h
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = h
	t = s
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if J != 0 {
		F = w
		h = t
		s = J
		G = w + 4
		goto n
	}
	K = t
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	x = *I(p.Add(a, v(u(b))+4))
	if u(ac-x) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(b))+4)) = x + 8
	f = x
r:
	if f != 0 {
		goto s
	}
	ag = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = 0
	goto b
t:
	D = 433701
	goto m
c:
	C = g + 4
	if C != 0 {
		n = A + n
		g = C
		goto l
	}
	goto t
d:
	if q == 0 {
		goto b
	}
	K = q
	goto p
q:
	ad = Fn52150(m, b, 8)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		f = ad
		goto r
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = K
	ah = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = f
	ai = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = ai + 1
	goto b
}
func Fn44959(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, h, d, l, x, y, z, n, c, A, C, D, E, F, G i
	var H, K, L, N, o, O, P, Q, R, T, U, q, r, e, V, W i
	var X, Y, Z, aa, s, ab, ac, f, t, ad, ae, g i
	var af, ag, ah j
	w = m.G0
	b = w - 64
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, 40, 16043876, 4)))
	d = 0
d:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 1))))
	if l == 0 {
		goto b
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[26]))), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+x)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 1))))
	if y != z {
		goto b
	}
	n = d + 1
	if n != 10 {
		d = n
		goto d
	}
	c = Fn9646(m, b+52, 9359917)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn44836(m, b, l0, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto e
	}
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < Y {
		goto f
	}
	Z = *I(p.Add(a, u(c)))
	aa = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
f:
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(c))) = ah
	s = 8
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4))) = ab
	ac = *I(p.Add(a, v(u(c))+4))
	f = i(*S(p.Add(a, v(u(c))+11)))
	if f < 0 {
		goto g
	}
	t = f
h:
	if -1 < f {
		goto i
	}
	ad = *I(p.Add(a, u(c)))
	ae = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
i:
	g = base.B2i32(t != 0)
c:
	m.G0 = b + 64
	return g
b:
	Fn44838(m, b, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if K != 0 {
		e = 0
		goto j
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	o = m.T0[N].(func(*base.Module, i) i)(m, b+8)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto k
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 27, 1))))
	if q < 0 {
		goto l
	}
	r = q
m:
	e = base.B2i32(r != 0)
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 14721240
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < V {
		g = e
		goto c
	}
	W = *I(p.Add(a, v(u(b))+28))
	X = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, W, X&2147483647)
	a = m.M
	g = e
	goto c
a:
	return 0
e:
	D = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < E {
		goto n
	}
	F = *I(p.Add(a, u(c)))
	G = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
k:
	P = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 14721240
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < Q {
		goto o
	}
	R = *I(p.Add(a, v(u(b))+28))
	T = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, R, T&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
l:
	r = U
	goto m
g:
	t = ac
	goto h
}
func Fn45243(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, aK, Z, aL, aa, e, f, z, A, ab, B, ac, ad, k, ae i
	var af, C, ag, s, ah, ai, aM, aN, aO, l, aP, aQ, D, aj, t, ak i
	var al, aR, n, am, an, c, aS, ao, ap, E, F, aT, aU, aq, aV, aW i
	var g, h, G, H, ar, K, as, at, o, au, av, L, aw, ax, N, ay i
	var O, P, aX, q, Q, r, aY, aZ, R, az, w, aA, aB, a0, S, x i
	var a1, a2, aC, aD, d, a3, aE, aF, T, U, a4, y, a5, aG, a6, a7 i
	var aH, V, aI, W, X, a8, Y i
	var a9 j
	_ = aM
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if aK != 0 {
		goto k
	}
	S = l1
l:
	if S == l2 {
		goto m
	}
	x = S
n:
	Fn15371(m, b+4, l0, x+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto o
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aC = *I(p.Add(a, v(u(l0))+4))
	if aC != 0 {
		goto p
	}
	aD = l0 + 4
	T = aD
	U = aD
c:
	*I(p.Add(a, u(b))) = T
	a4 = *I(p.Add(a, u(b)))
	y = *I(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4))) = a4
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = y
	a5 = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	if aG == 0 {
		goto q
	}
	*I(p.Add(a, u(l0))) = aG
q:
	a6 = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, a6, y)
	a = m.M
	a7 = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = a7 + 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if aH == 0 {
		goto r
	}
	V = aH
s:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if aI != 0 {
		V = aI
		goto s
	}
	Y = V
t:
	if Y != l2 {
		x = Y
		goto n
	}
m:
	m.G0 = b + 16
	return
k:
	Z = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = l0 + 4
	aL = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa != 0 {
		goto u
	}
	e = Z
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	*I(p.Add(a, v(u(b))+8)) = e
	if e == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if f != 0 {
		goto w
	}
	ag = 0
x:
	*I(p.Add(a, v(u(b))+8)) = ag
	if l1 == l2 {
		goto d
	}
	s = l1
	ah = e
y:
	ai = 16
	aM = Fn9696(m, ah+ai, s+ai)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto z
	}
	n = *I(p.Add(a, v(u(b))+12))
	am = *I(p.Add(a, v(u(l0))+4))
	if am != 0 {
		goto A
	}
	an = l0 + 4
	E = an
	F = an
e:
	*I(p.Add(a, u(b))) = E
	aT = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = aT
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = n
	aU = *I(p.Add(a, u(l0)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if aq == 0 {
		goto B
	}
	*I(p.Add(a, u(l0))) = aq
B:
	aV = *I(p.Add(a, v(u(l0))+4))
	Fn13373(m, aV, n)
	a = m.M
	aW = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = aW + 1
	g = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+12)) = g
	if g == 0 {
		goto C
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if h != 0 {
		goto D
	}
	aw = 0
E:
	*I(p.Add(a, v(u(b))+8)) = aw
C:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if ax == 0 {
		goto F
	}
	N = ax
G:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if ay != 0 {
		N = ay
		goto G
	}
	q = N
H:
	if g == 0 {
		Q = q
		goto f
	}
	if q != l2 {
		s = q
		ah = g
		goto y
	}
	Q = q
f:
	r = b + 4
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	Fn15219(m, aY, aZ)
	a = m.M
	R = *I(p.Add(a, v(u(r))+4))
	if R == 0 {
		goto I
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	if az == 0 {
		aB = R
		goto J
	}
	w = az
K:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if aA != 0 {
		w = aA
		goto K
	}
	*I(p.Add(a, v(u(r))+4)) = w
	aB = w
J:
	a0 = *I(p.Add(a, u(r)))
	Fn15219(m, a0, aB)
	a = m.M
I:
	S = Q
	goto l
u:
	e = aa
	goto v
d:
	Q = l1
	goto f
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != z {
		goto L
	}
	*I(p.Add(a, u(f))) = 0
	A = f
M:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if ab == 0 {
		C = A
		goto a
	}
	B = ab
N:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ac != 0 {
		B = ac
		goto N
	}
	A = B
	goto M
a:
	ag = C
	goto x
L:
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = ad
	if z == ad {
		C = f
		goto a
	}
	k = z
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if ae != 0 {
		k = ae
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if af != 0 {
		k = af
		goto g
	}
	C = k
	goto a
z:
	aO = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = b + 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	Fn15219(m, aP, aQ)
	a = m.M
	D = *I(p.Add(a, v(u(l))+4))
	if D == 0 {
		goto O
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	if aj == 0 {
		al = D
		goto P
	}
	t = aj
Q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if ak != 0 {
		t = ak
		goto Q
	}
	*I(p.Add(a, v(u(l))+4)) = t
	al = t
P:
	aR = *I(p.Add(a, u(l)))
	Fn15219(m, aR, al)
	a = m.M
O:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
o:
	return
A:
	c = am
h:
	aS = Fn15126(m, n+16, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(aS) {
		goto R
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ao != 0 {
		c = ao
		goto h
	}
	E = c
	F = c
	goto e
S:
	E = c
	F = c + 4
	goto e
R:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if ap != 0 {
		c = ap
		goto h
	}
	goto S
D:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != G {
		goto T
	}
	*I(p.Add(a, u(h))) = 0
	H = h
U:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if ar == 0 {
		L = H
		goto b
	}
	K = ar
V:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if as != 0 {
		K = as
		goto V
	}
	H = K
	goto U
b:
	aw = L
	goto E
T:
	at = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = at
	if G == at {
		L = h
		goto b
	}
	o = G
i:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if au != 0 {
		o = au
		goto i
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if av != 0 {
		o = av
		goto i
	}
	L = o
	goto b
F:
	O = s
W:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if O != aX {
		O = P
		goto W
	}
	q = P
	goto H
p:
	d = aC
j:
	a3 = Fn15126(m, a2+16, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(a3) {
		goto X
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aE != 0 {
		d = aE
		goto j
	}
	T = d
	U = d
	goto c
Y:
	T = d
	U = d + 4
	goto c
X:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aF != 0 {
		d = aF
		goto j
	}
	goto Y
r:
	W = x
Z:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if W != a8 {
		W = X
		goto Z
	}
	Y = X
	goto t
}
func Fn45738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, b, n, d, E, F, o, G, q, r, e, H, K, L, f, s i
	var N, g, O, P, t, h, Q, R, w, l, x, c, y, S, T, z i
	var U, V, W, X, Y, Z, A, aa, ab, ac, ad, ae i
	var C j
	_, _, _, _, _ = K, U, W, aa, ac
	D = m.G0
	b = D - 1216
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8560, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	F = *I(p.Add(a, v(u(d))+4))
	if F < 0 {
		goto e
	}
	o = d + 8
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16088, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+G*136)), 72, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16096, 8)))
	r = Fn9471(m, n+1516, 230721)
	a = m.M
	e = *I(p.Add(a, v(u(l0))+1492))
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	K = Fn44961(m, l3, H, b+96, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		goto g
	}
	f = l0 + 15520
h:
	if l1 != 1 {
		goto c
	}
	s = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6323, 1))))
	if N != 0 {
		c = s
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	if l2 != 0 {
		goto i
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 4)))
	if O != 3 {
		c = s
		goto b
	}
i:
	if l2 != 0 {
		t = l2
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 600, 4)))
	t = P
j:
	h = 1
	Q = 0
	R = *I(p.Add(a, k[27]))
	if R == Q {
		goto k
	}
	if t&-9 == 1205 {
		c = h
		goto b
	}
k:
	w = g + 52
l:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if l != 0 {
		goto m
	}
	y = 0
n:
	if y == 0 {
		goto o
	}
	S = *I(p.Add(a, v(u(e))+v(k[21])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+36)), 0, 4)))
	if T == 0 {
		goto c
	}
o:
	z = *I(p.Add(a, v(u(l0))+1512))
	if r != 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = b + 96
	U = Fn9423(m, b+192, 1024, 1099717, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
q:
	Y = *I(p.Add(a, v(u(l0))+v(k[28])))
	Fn45640(m, Y, 1, l2, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	A = *I(p.Add(a, v(u(l0))+1512))
	if r != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = b + 96
	aa = Fn9423(m, b+192, 1024, 1486822, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	Fn45624(m, l0, l1, l2, b+192, l4, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 1216
	return
e:
	o = E
	goto f
a:
	return
g:
	f = q
	goto h
b:
	y = c
	goto n
s:
	c = h
	goto b
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 220, 4)))
	if x == 1297 {
		c = h
		goto b
	}
	if x != 1806 {
		w = l + 236
		goto l
	}
	goto s
p:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = f
	*I(p.Add(a, v(u(b))+64)) = z
	*I(p.Add(a, v(u(b))+68)) = b + 96
	W = Fn9423(m, b+192, 1024, 1099402, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = f
	*I(p.Add(a, v(u(b))+16)) = A
	*I(p.Add(a, v(u(b))+20)) = b + 96
	ac = Fn9423(m, b+192, 1024, 46165, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn45766(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var l, e, t, ae, w, x, y, z, A, C, af, ag, ah, ai, n, D j
	var E, F, aj, G, H, K, ak, al, L, am, an, o, N, O, ao, ap j
	var aq, b, f, c, ar, P, as, at, au, av, aw, ax, d, q, ay, Q i
	var R, S, az, T, aA, aB, aC, aD, W, X, Y, r, aE, g, Z, aF i
	var aa, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ab, ac, s, aR i
	var h, ad, aS, aT, aU, aV, aW i
	_, _, _, _, _ = ao, at, aJ, aN, aT
	l = l2
	aq = m.G0
	b = aq - 32
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	c = l1 + 1768
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ar&15 != 0 {
		goto e
	}
	P = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(P), base.Ui32(i(10))))
	if as == P {
		goto f
	}
e:
	at = Fn9547(m, c, 0)
	a = m.M
f:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(56), 8))), v(l))
	au = *I(p.Add(a, v(u(l1))+1492))
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, au, i(6288), 4)))))
	if av != 0 {
		goto a
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	if aw != 0 {
		goto a
	}
	ax = m.G0
	d = ax - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8560, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 288, 8)))
	if e == 0 {
		Q = q
		goto g
	}
	t = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	if t == 0 {
		goto h
	}
	if e < t {
		goto i
	}
h:
	ay = *I(p.Add(a, v(u(l1))+v(k[29])))
	Q = ay
g:
	R = Q + 152
	S = base.B2i32(e != 0)
j:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	T = Fn45735(m, q, d+12, az)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = T
	aA = *I(p.Add(a, v(u(l1))+v(k[29])))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 144, 4)))
	if T == aB {
		goto k
	}
	aC = *I(p.Add(a, v(u(d))+12))
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 120, 8)))
	w = ae
l:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8))), v(w))
m:
	aD = 16
	x = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	m.G0 = d + aD
	if x == 0 {
		goto n
	}
	if l <= x {
		goto a
	}
n:
	W = 8
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+W)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = y
	X = 0
	Y = 16
	r = b + Y
	aE = m.G0
	g = aE - Y
	m.G0 = g
	Z = Fn9115(m, X, 1, g+W)
	a = m.M
	if Z == X {
		goto o
	}
	aF = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+28)), 0, 4))) = Z
p:
	m.G0 = g + 16
	ag = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))))
	ah = *J(p.Add(a, v(u(b))+16))
	aa = l1 + 1796
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 4)))
	m.T0[aH].(func(*base.Module, i, i, i, i, i, i, i, i))(m, f, aa, c, 14769332, b, 34012, 516154, 547)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	ai = base.I64_div_u_s(ag, j(100))
	n = 10000000
	D = ai + ah*n
	E = base.I64_div_u_s(D, n)
c:
	aJ = Fn9520(m, aa, c, 0)
	a = m.M
	aK = *I(p.Add(a, v(u(l1))+1492))
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aK, i(6288), 4)))))
	if aL != 0 {
		goto d
	}
	aM = i(*B(p.Add(a, v(u(l0))+52)))
	if aM&1 != 0 {
		goto d
	}
	F = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(16), 8)))))
	if F == 0 {
		goto c
	}
	if F < l {
		goto c
	}
d:
	aj = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(56), 8))), v(aj))
	aN = Fn9550(m, c)
	a = m.M
	aO = *I(p.Add(a, u(f)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	m.T0[aP].(func(*base.Module, i, i, i, i, i))(m, f, b, 34012, 516154, 554)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ab = 0
	ac = 16
	s = b + ac
	aR = m.G0
	h = aR - ac
	m.G0 = h
	ad = Fn9115(m, ab, 1, h+8)
	a = m.M
	if ad == ab {
		goto q
	}
	aS = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4))) = ad
r:
	m.G0 = h + 16
	al = j(*I(p.Add(a, v(u(b))+24)))
	L = 100
	am = base.I64_div_u_s(al, L)
	an = *J(p.Add(a, v(u(b))+16))
	o = 10000000
	N = am + an*o
	O = base.I64_div_u_s(N, o)
	ao = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l1, i(13016), 8))), base.Ui64((N-O*o-(D-E*n))*L+(O-E)*1000000000)))
s:
	aU = *I(p.Add(a, v(u(l1))+1492))
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aU, i(6288), 4)))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 1))))
	m.G0 = b + 32
	return (aW | base.B2i32(aV != 0)) & 1
a:
	ap = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(56), 8))), v(ap))
	aT = Fn9550(m, c)
	a = m.M
	goto s
i:
	R = l0 + 24
	S = 0
	goto j
k:
	if S == 0 {
		goto m
	}
	w = e
	goto l
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = 0
	z = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	A = 1000000000
	C = base.I64_div_u_s(z, A)
	*J(p.Add(a, u(r))) = C
	af = z - C*A
	*U(p.Add(a, v(u(r))+8)) = u(af)
	goto p
b:
	return 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = 0
	G = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	H = 1000000000
	K = base.I64_div_u_s(G, H)
	*J(p.Add(a, u(s))) = K
	ak = G - K*H
	*U(p.Add(a, v(u(s))+8)) = u(ak)
	goto r
}
func Fn46903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, c, s, t, w, h, d, l, f, x, y, n, z, g, A i
	var C, e, D, E, F, o, G, H, K, L, N, O, P, Q, R, T i
	var U i
	var V, W j
	_, _, _ = t, K, Q
	q = 0
	r = m.G0
	c = r - 112
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8))) = 0
	*I(p.Add(a, v(u(c))+64)) = 11027476
	*J(p.Add(a, v(u(c))+80)) = 1
	*J(p.Add(a, v(u(c))+68)) = 8589934593
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	t = Fn12400(m, c+88, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	h = 16044116
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = h
	*I(p.Add(a, v(u(c))+16)) = l0
	base.MemoryFill(m, c+20, i(0), i(40))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4)))
	f = 0
	x = *I(p.Add(a, k[30]))
	*I(p.Add(a, v(u(d))+1764)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+60)) = y
	*I(p.Add(a, v(u(l0))+184)) = c + 16
	*I(p.Add(a, v(u(c))+12)) = f
	*B(p.Add(a, v(u(c))+11)) = b(f)
	*B(p.Add(a, v(u(c))+10)) = b(f)
	n = Fn46844(m, l0, c+64, c+12, c+11, c+10)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if n != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+12))
	if g != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
c:
	*I(p.Add(a, v(u(d))+1764)) = l
	Q = Fn46843(m, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+64)) = 11027476
	T = i(*S(p.Add(a, v(u(c))+99)))
	if -1 < T {
		goto h
	}
	U = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, U)
	a = m.M
h:
	m.G0 = c + 112
	return n
a:
	N = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 11027476
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 1))))
	if -1 < O {
		goto i
	}
	P = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, P)
	a = m.M
i:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
g:
	return 0
d:
	h = 16043996
	goto e
b:
	H = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 1764, 4))) = l
	K = Fn46843(m, c+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 144, 4)))
	e = m.T0[C].(func(*base.Module, i) i)(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	if e != 0 {
		goto j
	}
	o = 0
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = o
	Fn46851(m, l0, c+108)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto c
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	o = e + F
	goto k
}
func Fn47866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, c, w, l, n, x, y, z, o, A, C, D, f, E, F i
	var G, H, K, L, N, g, O, P, Q, q, R, e, S, r, T, V i
	var W, X, Y, Z, aa i
	var h, ab, s, ac j
	_, _, _, _ = F, V, Y, aa
	t = m.G0
	d = t - 16
	m.G0 = d
	c = Fn9012(m, 128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	l = 1
	*B(p.Add(a, v(u(c))+8)) = b(l)
	*J(p.Add(a, u(c))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(l)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = h
	n = 40
	base.MemoryFill(m, c+n, i(0), n)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(x)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y+-48)), 0, 4)))
	o = l2 + z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	ab = m.T0[C].(func(*base.Module, i) j)(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if ab != -1 {
		goto b
	}
	f = Fn8999(m, l2, 10282788, 11066436, -2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	s = *J(p.Add(a, base.MemoryEA(m, 0, 14843944, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = s
	*J(p.Add(a, k[31])) = s + 1
	G = *I(p.Add(a, u(f)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 56, 4)))
	m.T0[H].(func(*base.Module, i))(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 236, 4)))
	g = m.T0[N].(func(*base.Module, i) i)(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g != 0 {
		goto c
	}
	q = 0
d:
	*I(p.Add(a, u(c))) = q
	Fn46858(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 293
	*I(p.Add(a, v(u(d))+8)) = 507941
	e = l0 + 40
	*I(p.Add(a, v(u(d))+4)) = e
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if S&15 != 0 {
		goto e
	}
	r = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(r), base.Ui32(i(10))))
	if T == r {
		goto f
	}
e:
	V = Fn9547(m, e, 0)
	a = m.M
f:
	Fn46848(m, l0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto g
	}
	aa = Fn9550(m, e)
	a = m.M
	m.G0 = d + 16
	return
a:
	return
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-148)), 0, 4)))
	q = g + Q
	goto d
g:
	X = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Y = Fn12971(m, d+4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
}
func Fn48359(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var F, c, d, G, n, H, J, K, o, L, N, O, P, Q, R, T i
	var U, V, q, f, W, e, X, Y, Z, aa, ab, ac, r, ad, ae, af i
	var s, ag, ah, t, ai, k, w, h, x, aj, y, g, z, ak, A, al i
	var C, am, an, D, ao, ap, aq, ar, as, at, au, l, av, aw, ax, E i
	var ay, az i
	var aA, aB, aC, aD j
	_, _ = at, ay
	F = m.G0
	c = F - 64
	m.G0 = c
	d = Fn46828(m, c+16, l0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = Fn48356(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+-60)), 0, 4)))
	o = n + K
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn47144(m, d, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn47146(m, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if R != 0 {
		E = 1
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if V < 0 {
		goto f
	}
	q = l2
g:
	f = Fn11138(m, c+4, q)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = Fn48358(m, l1, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto h
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ab {
		goto i
	}
	ac = *I(p.Add(a, u(f)))
	Fn9058(m, ac)
	a = m.M
i:
	r = Fn48356(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+-60)), 0, 4)))
	s = r + af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	t = m.T0[ah].(func(*base.Module, i) i)(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	k = d + 16
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 4, 4)))
	if w == 0 {
		goto d
	}
	h = w
	x = k
j:
	aj = Fn25398(m, h+16, t)
	a = m.M
	y = base.I32_extend8_s(aj)
	if y < 0 {
		goto k
	}
	g = h
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(y)>>29)&4)), 0, 4)))
	if z != 0 {
		h = z
		x = g
		goto j
	}
	if g == k {
		goto d
	}
	ak = Fn25398(m, t, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ak) {
		A = g
		goto m
	}
d:
	A = k
m:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 0
	C = Fn47999(m, al, e, c+4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto n
	}
	l = *I(p.Add(a, v(u(c))+4))
	if C != 0 {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(l != 0))
o:
	if l == 0 {
		goto p
	}
	Fn9018(m, l, 4)
	a = m.M
p:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 12, 4)))
	m.T0[aw].(func(*base.Module, i))(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	E = C
e:
	ay = Fn46829(m, d)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		m.G0 = c + 64
		return E
	}
b:
	return 0
a:
	as = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn46829(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
f:
	q = U
	goto g
h:
	Y = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto q
	}
	aa = *I(p.Add(a, u(f)))
	Fn9058(m, aa)
	a = m.M
q:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
c:
	ao = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if e == 0 {
		goto r
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	m.T0[aq].(func(*base.Module, i))(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
r:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
k:
	g = x
	goto l
n:
	an = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if D == 0 {
		goto s
	}
	Fn9018(m, D, 4)
	a = m.M
s:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto c
	goto b
}
func Fn48965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, c, K, L, o, N, O, P, Q, R, T, V, W, X, q, Y i
	var Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai, aj, d, ak, al, am i
	var an, ao, ap, s, aq, ar, as, t, at, e, f, au, g, w, av, x i
	var aw, y, h, k, l, z, A, C, D, E, n, F, ax, ay, G, az i
	var aA, aB, aC, aD, aE, aF j
	H = m.G0
	c = H - 32
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	aA = m.T0[O].(func(*base.Module, i) j)(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aA
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 4)))
	m.T0[R].(func(*base.Module, i))(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 52, 4)))
	aB = m.T0[Z].(func(*base.Module, i) j)(m, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(base.B2i32(aB != 0))
	ab = *I(p.Add(a, u(l1)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 52, 4)))
	aC = m.T0[ae].(func(*base.Module, i) j)(m, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = u(aC)
	aD = Fn47993(m, l1, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = aD
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if ah != 0 {
		goto b
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if 80011 < u(ai) {
		goto b
	}
	Fn47992(m, c+20, l1, 5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = Fn11138(m, c+8, 953036)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	t = 0
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if e < t {
		goto f
	}
	f = e
g:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if g < 0 {
		goto h
	}
	w = g
i:
	if f != w {
		F = t
		goto j
	}
	av = *I(p.Add(a, v(u(c))+20))
	if e < 0 {
		goto k
	}
	x = c + 20
l:
	aw = *I(p.Add(a, u(d)))
	if g < 0 {
		goto m
	}
	y = d
n:
	h = 0
	if f == h {
		n = h
		goto c
	}
	k = x
	l = y
	z = f
o:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if A != C {
		goto p
	}
	D = 1
	E = z + -1
	if E != 0 {
		k = k + D
		l = l + D
		z = E
		goto o
	}
	n = h
c:
	F = base.B2i32(n == 0)
j:
	if -1 < g {
		G = e
		goto q
	}
	ax = *I(p.Add(a, u(d)))
	Fn9058(m, ax)
	a = m.M
	ay = i(*B(p.Add(a, v(u(c))+31)))
	G = ay
q:
	if -1 < base.I32_extend8_s(G) {
		goto r
	}
	az = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, az)
	a = m.M
r:
	if F == 0 {
		goto s
	}
	*I(p.Add(a, v(u(l0))+44)) = 1
d:
	m.G0 = c + 32
	return 0
a:
	return 0
b:
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	aF = m.T0[ar].(func(*base.Module, i) j)(m, s)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+44)) = u(aF)
	goto d
e:
	al = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < am {
		goto t
	}
	an = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, an)
	a = m.M
t:
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
f:
	f = at
	goto g
h:
	w = au
	goto i
k:
	x = av
	goto l
m:
	y = aw
	goto n
p:
	n = A - C
	goto c
s:
	*I(p.Add(a, v(u(l0))+44)) = 2
	goto d
}
func Fn50112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, g, d, o, e, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, T, U, V i
	var h, W, X, Y, Z, aa, ab, ac i
	var f, k, ad, ae j
	_, _, _, _ = z, C, E, V
	l = m.G0
	c = l - 16
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	f = -1
	*J(p.Add(a, v(u(l0))+8)) = f
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = f
	*I(p.Add(a, v(u(l0))+48)) = -1
	*J(p.Add(a, v(u(l0))+40)) = f
	*I(p.Add(a, v(u(l0))+32)) = 11076328
	*I(p.Add(a, u(l0))) = 11076040
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = 0
	g = l0 + 64
	base.MemoryFill(m, g, i(0), i(36))
	d = Fn49979(m, l0+100, 18389784)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 8))) = k
	*I(p.Add(a, v(u(l0))+132)) = 11021644
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = l1
	*I(p.Add(a, v(u(l0))+160)) = 0
	*I(p.Add(a, v(u(l0))+136)) = l0 + 140
	*I(p.Add(a, v(u(l0))+148)) = l0 + 152
	base.MemoryFill(m, l0+168, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 8))) = -1
	e = l0 + 132
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 300, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+164))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0 + 32
	Fn50113(m, w+376, c+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return l0
a:
	N = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	if -1 < O {
		goto d
	}
	P = *I(p.Add(a, v(u(l0))+88))
	Fn9058(m, P)
	a = m.M
d:
	Q = i(*S(p.Add(a, v(u(l0))+87)))
	if -1 < Q {
		goto e
	}
	R = *I(p.Add(a, v(u(l0))+76))
	Fn9058(m, R)
	a = m.M
e:
	T = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < T {
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn9058(m, U)
	a = m.M
f:
	V = 11076512
	h = *I(p.Add(a, base.MemoryEA(m, 11076512, 0, 4)))
	*I(p.Add(a, u(l0))) = h
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h+-24)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, 11076512, 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+W)), 0, 4))) = X
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+-20)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, 11076512, 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Z)), 0, 4))) = aa
	ab = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < ab {
		goto g
	}
	ac = *I(p.Add(a, v(u(l0))+16))
	Fn9058(m, ac)
	a = m.M
g:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return 0
b:
	y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn50109(m, l0+220)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn50110(m, l0+196)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn50111(m, l0+172)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11021644
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	Fn46572(m, l0+148, G)
	a = m.M
	H = *I(p.Add(a, v(u(e))+8))
	Fn46564(m, l0+136, H)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11021644
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn46572(m, d+16, K)
	a = m.M
	L = *I(p.Add(a, v(u(d))+8))
	Fn46564(m, d+4, L)
	a = m.M
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
}
func Fn50235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, e, k, l, n, o, q, r, s, c, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, d, O, P i
	var Q, R, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae i
	var af, ag, ah, ai, aj, ak, al j
	_, _ = z, T
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	af = Fn47993(m, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	e = Fn51879(m, l0, g, af)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+72))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 164, 4)))
	ag = Fn47993(m, l1, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn51290(m, n, ag)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = q
	ah = Fn47993(m, l1, 4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = ah
	c = Fn11138(m, b+8, 9359917)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, 2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < H {
		goto f
	}
	K = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, K)
	a = m.M
f:
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < L {
		goto g
	}
	N = *I(p.Add(a, u(c)))
	Fn9058(m, N)
	a = m.M
g:
	d = Fn11138(m, b+8, 9359917)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn48761(m, b+20, l1, 3, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 112, 4)))
	T = m.T0[R].(func(*base.Module, i, i) i)(m, l0, b+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto h
	}
	ab = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < ab {
		goto i
	}
	ac = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, ac)
	a = m.M
i:
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < ad {
		goto b
	}
	ae = *I(p.Add(a, u(d)))
	Fn9058(m, ae)
	a = m.M
b:
	m.G0 = b + 32
	return e
a:
	return 0
c:
	E = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < F {
		goto j
	}
	G = *I(p.Add(a, u(c)))
	Fn9058(m, G)
	a = m.M
j:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	goto a
e:
	B = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < C {
		goto k
	}
	D = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, D)
	a = m.M
k:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto c
d:
	Y = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, u(d)))
	Fn9058(m, aa)
	a = m.M
l:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
h:
	V = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < W {
		goto m
	}
	X = *I(p.Add(a, v(u(b))+20))
	Fn9058(m, X)
	a = m.M
m:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto d
}
func Fn53295(m *base.Module) int32 {
	a := m.M
	var f, E, c, F, q, r, G, K, s, L, t, w, N, O, P, d i
	var n, g, x, y, Q, R, S, z, A, T, V, W, C, X, D, Y i
	var o, Z, aa, l, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var k, e, al, am, an j
	_, _, _, _, _, _ = G, N, Q, T, ah, aj
	f = 0
	E = m.G0
	c = E - 1168
	m.G0 = c
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18406000, 4)))
	q = c + 24
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = f
	r = c + 36
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = f
	*J(p.Add(a, v(u(c))+548)) = k
	*I(p.Add(a, v(u(c))+20)) = r
	G = 28
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	L = K + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(L))
	t = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = f
	w = c + 580
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = f
	*J(p.Add(a, v(u(c))+1092)) = k
	*I(p.Add(a, v(u(c))+564)) = w
	N = 572
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	P = O + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(P))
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
	Q = 556
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	S = R + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(S))
	*J(p.Add(a, u(d))) = e
	z = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = g
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	A = c + 36
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	T = 12
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	W = V + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(W))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(g)
	*B(p.Add(a, v(u(d))+1090)) = b(g)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1211
	*I(p.Add(a, v(u(c))+1160)) = 509650
	al = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = al
	C = F + 128
	Fn58611(m, C, 0, c+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = Fn53755(m, c+16, 8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = 128
	*J(p.Add(a, v(u(c))+1152)) = 0
	*I(p.Add(a, v(u(c))+1164)) = 204
	*I(p.Add(a, v(u(c))+1160)) = 509650
	am = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = am
	o = 0
	Z = Fn53750(m, c+1152, 18514668, 4, o, o, c, c+16, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 184, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 49, 1))))
	ac = i(*B(p.Add(a, v(u(l))+48)))
	ad = i(*B(p.Add(a, v(u(l))+47)))
	ae = i(*B(p.Add(a, v(u(l))+46)))
	Fn57561(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	aj = Fn53157(m, c+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	m.G0 = c + 1168
	return ad<<16 | ae<<24 | ac<<8 | ab
a:
	ag = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ah = Fn53157(m, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn53733(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Z, b, t, aa, w, ab, ac, x, c, l, f, n, ad, ae, af, ag i
	var ah, y, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, z, A, ay i
	var o, B, d, C, D, g, E, F, G, H, K, q, az, L, N, aA j
	var r, O, e, P, Q, h, R, S, T, V, W, s, aB, X, Y j
	_, _, _, _ = al, ao, as, at
	Z = m.G0
	b = Z - 80
	m.G0 = b
	t = l1 + 16
	Fn52871(m, b+56, t, b+79)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = b + 32
	o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	B = 0
	d = 32
	C = j(v(l2) >> (uint(d) % 64))
	D = j(v(o) >> (uint(d) % 64))
	g = 4294967295
	E = l2 & g
	F = o & g
	G = E * F
	H = j(v(G)>>(uint(d)%64)) + E*D
	K = H&g + C*F
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = B*o + B*l2 + C*D + j(v(H)>>(uint(d)%64)) + j(v(K)>>(uint(d)%64))
	*J(p.Add(a, u(w))) = K<<(uint(d)%64) | G&g
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	ac = *I(p.Add(a, v(u(l1))+44))
	q = *J(p.Add(a, v(u(b))+56))
	az = *J(p.Add(a, v(u(b))+40))
	L = l2 - q*az
	if v(L) < v(q) {
		goto c
	}
	N = q
d:
	x = ab + (ac+-1)&base.I32_wrap_i64(L-N)*72
	if x == l0 {
		A = l0
		goto e
	}
	l = l0
	n = x
	c = l
	f = n
f:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ad != 0 {
		goto g
	}
	ae = 0
	base.AtomicStore32_8(m, c, i(5), ae)
g:
	af = 0
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ag == af {
		goto h
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ah != -268435456 {
		goto i
	}
h:
	y = 536870912
	ai = 0
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(y)))
	if aj+y <= ai {
		goto j
	}
	ak = base.AtomicLoad32_8u(m, c, i(4))
	if ak != 1 {
		goto b
	}
	al = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, c, i(4), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	Fn57688(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = ap + 1
b:
	*I(p.Add(a, v(u(b))+60)) = 162
	*I(p.Add(a, v(u(b))+56)) = 501319
	aA = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = aA
	Fn58611(m, f, 0, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn52871(m, b+56, t, b+79)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = *J(p.Add(a, v(u(b))+64))
	O = 0
	e = 32
	P = j(v(l2) >> (uint(e) % 64))
	Q = j(v(r) >> (uint(e) % 64))
	h = 4294967295
	R = l2 & h
	S = r & h
	T = R * S
	V = j(v(T)>>(uint(e)%64)) + R*Q
	W = V&h + P*S
	*J(p.Add(a, v(u(b))+8)) = O*r + O*l2 + P*Q + j(v(V)>>(uint(e)%64)) + j(v(W)>>(uint(e)%64))
	*J(p.Add(a, u(b))) = W<<(uint(e)%64) | T&h
	aw = *I(p.Add(a, v(u(l1))+48))
	ax = *I(p.Add(a, v(u(l1))+44))
	s = *J(p.Add(a, v(u(b))+56))
	aB = *J(p.Add(a, v(u(b))+8))
	X = l2 - s*aB
	if v(X) < v(s) {
		goto k
	}
	Y = s
l:
	z = aw + (ax+-1)&base.I32_wrap_i64(X-Y)*72
	if z != f {
		l = f
		n = z
		c = l
		f = n
		goto f
	}
	A = f
e:
	m.G0 = b + 80
	return A
a:
	return 0
j:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = 0
	goto d
i:
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if aq == -536870912 {
		goto m
	}
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if ar != -805306368 {
		goto n
	}
m:
	as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(536870912))))
	goto b
n:
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(i(1))))
	goto b
k:
	Y = 0
	goto l
}
func Fn53931(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var A, al, l, B, am, e, C, n, D, c, E, F, g, G, H, K j
	var L, N, o, an, O, P, Q, q, R, ao, f, S, r, T, d, U j
	var V, h, W, X, Y, Z, aa, s, ap, ab, ac j
	var aq, b, t, ar, ad, as, ae, at, af, ag, au, w, x, av, aw, y i
	var ax, ay, ah, az, aA, ai, aj, z, ak i
	A = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	l = A
	t = 14870720
	B = A
b:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(t+base.I32_wrap_i64(j(v(al)>>(uint(l)%64)))&255<<6)), 0, 8)))
	e = am ^ B
	C = l + 8
	if C != 64 {
		l = C
		t = t + 8
		B = e
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 44, 4)))
	Fn52871(m, b+40, ad+16, b+63)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ae = b + 16
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	D = 0
	c = 32
	E = j(v(e) >> (uint(c) % 64))
	F = j(v(n) >> (uint(c) % 64))
	g = 4294967295
	G = e & g
	H = n & g
	K = G * H
	L = j(v(K)>>(uint(c)%64)) + G*F
	N = L&g + E*H
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = D*n + D*e + E*F + j(v(L)>>(uint(c)%64)) + j(v(N)>>(uint(c)%64))
	*J(p.Add(a, u(ae))) = N<<(uint(c)%64) | K&g
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	o = *J(p.Add(a, v(u(b))+40))
	an = *J(p.Add(a, v(u(b))+24))
	O = e - o*an
	if v(O) < v(o) {
		goto c
	}
	P = o
d:
	af = at + base.I32_wrap_i64(O-P)<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag != l0 {
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, u(af))) = au
f:
	*J(p.Add(a, v(u(l0))+8)) = l1
	Q = 0
	q = Q
	y = 14870720
	R = Q
g:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(y+base.I32_wrap_i64(j(v(l1)>>(uint(q)%64)))&255<<6)), 0, 8)))
	f = ao ^ R
	S = q + 8
	if S != 64 {
		q = S
		y = y + 8
		R = f
		goto g
	}
	ax = 0
	*I(p.Add(a, v(u(l0))+92)) = ax
	ay = *I(p.Add(a, k[33]))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 44, 4)))
	Fn52871(m, b+40, ah+16, b+63)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = *J(p.Add(a, v(u(b))+48))
	T = 0
	d = 32
	U = j(v(f) >> (uint(d) % 64))
	V = j(v(r) >> (uint(d) % 64))
	h = 4294967295
	W = f & h
	X = r & h
	Y = W * X
	Z = j(v(Y)>>(uint(d)%64)) + W*V
	aa = Z&h + U*X
	*J(p.Add(a, v(u(b))+8)) = T*r + T*f + U*V + j(v(Z)>>(uint(d)%64)) + j(v(aa)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = aa<<(uint(d)%64) | Y&h
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 40, 4)))
	s = *J(p.Add(a, v(u(b))+40))
	ap = *J(p.Add(a, v(u(b))+8))
	ab = f - s*ap
	if v(ab) < v(s) {
		goto h
	}
	ac = s
i:
	ai = aA + base.I32_wrap_i64(ab-ac)<<2
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aj != 0 {
		goto j
	}
	*I(p.Add(a, u(ai))) = l0
k:
	m.G0 = b + 64
	return
a:
	return
e:
	w = ag
l:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 92, 4)))
	if x == l0 {
		goto m
	}
	if x != 0 {
		w = x
		goto l
	}
	Fn58989(m, 1059465, 505635, 1872)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	P = 0
	goto d
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, v(u(w))+92)) = aw
	goto f
j:
	z = aj
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 92, 4)))
	if ak != 0 {
		z = ak
		goto n
	}
	*I(p.Add(a, v(u(z))+92)) = l0
	goto k
h:
	ac = 0
	goto i
}
func Fn54035(m *base.Module) {
	a := m.M
	var g, c, e, h, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U i
	var V, W, X, Y, Z, aa, f i
	var ab, d j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h, n, q, s, w, y, A, D, F, H, L, O, Q, S, U, W
	_ = Z
	g = m.G0
	c = g - 112
	m.G0 = c
	base.MemoryCopy(m, c+8, i(11153036), i(96))
	e = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = e
	*I(p.Add(a, v(u(c))+104)) = c + e
	ab = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, u(c))) = ab
	h = Fn52780(m, 18406648, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9255(m, 23122, 0, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn11138(m, 18406668, 404434)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn9255(m, 23123, 0, 1024)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn11138(m, 18406680, 404450)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 23124, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn11138(m, 18406692, 152595)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9255(m, 23125, 0, 1024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn11138(m, 18406704, 125528)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9255(m, 23126, 0, 1024)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn11138(m, 18406716, 161942)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9255(m, 23127, 0, 1024)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11138(m, 18406728, 141385)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn9255(m, 23128, 0, 1024)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn11138(m, 18406740, 130403)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9255(m, 23129, 0, 1024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18406844, 4))) = 18406848
	*J(p.Add(a, base.MemoryEA(m, 0, 18406848, 8))) = 0
	Z = Fn9255(m, 23130, Y, 1024)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		f = 0
		d = 0
		*J(p.Add(a, base.MemoryEA(m, 0, 18406856, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18406864, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, 0, 18406869, 8))) = d
		*B(p.Add(a, base.MemoryEA(m, 0, 18406884, 1))) = b(f)
		*I(p.Add(a, k[34])) = f
		m.G0 = c + 112
		return
	}
a:
	return
}
func Fn54136(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var k, b, c, l, n, o, q, r, s, t, w, x, y, d, z, A i
	var B, C, D, E, F, G, e, H, K, L, N, O, P, Q, R, f i
	var T, U, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, g, h, ag j
	_, _ = K, U
	k = m.G0
	b = k - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 0
	c = Fn11138(m, b+12, 499137)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto d
	}
	y = *I(p.Add(a, u(c)))
	Fn9058(m, y)
	a = m.M
d:
	if q == 0 {
		goto b
	}
	d = Fn11138(m, b+12, 284586)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn46407(m, l0, d, b+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < F {
		goto f
	}
	G = *I(p.Add(a, u(d)))
	Fn9058(m, G)
	a = m.M
f:
	if A != 0 {
		goto b
	}
	ad = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+24)) = ad + 1
b:
	e = Fn11138(m, b+12, 284586)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *J(p.Add(a, v(u(b))+24))
	K = Fn27204(m, l0, e, ae)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	g = l1 + -1
	if v(l1) < v(g) {
		goto h
	}
	h = g
i:
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Q {
		goto j
	}
	R = *I(p.Add(a, u(e)))
	Fn9058(m, R)
	a = m.M
j:
	f = Fn11138(m, b+12, 499137)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn27204(m, l0, f, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto k
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, u(f)))
	Fn9058(m, aa)
	a = m.M
l:
	m.G0 = b + 32
	return
c:
	s = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto m
	}
	w = *I(p.Add(a, u(c)))
	Fn9058(m, w)
	a = m.M
m:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
a:
	return
e:
	C = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < D {
		goto n
	}
	E = *I(p.Add(a, u(d)))
	Fn9058(m, E)
	a = m.M
n:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
g:
	N = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto o
	}
	P = *I(p.Add(a, u(e)))
	Fn9058(m, P)
	a = m.M
o:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
h:
	h = 0
	goto i
k:
	W = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto p
	}
	Y = *I(p.Add(a, u(f)))
	Fn9058(m, Y)
	a = m.M
p:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn54384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, c, ab, w, ac, x, y, ad, z, A, ae, af, ag, C, ah, ai i
	var aj, D, ak, al, l, am, an, n, ao, o, ap, aq, ar, as, E, F i
	var at, au, G, av, K, aw, L, q, ax, r, d, ay, az, N, s, aA i
	var O, aB, P, aC, Q, R, aD, t, aE, aF, T, aG, U, g i
	var e, aH, f, V, aI, W, aJ, X, aK, Y, aL, Z, aM, aN, aO, aP j
	var aQ, aR, aS, aT, aU j
	aa = m.G0
	c = aa - 16
	m.G0 = c
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	if ab < 0 {
		goto e
	}
	w = -6
f:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+w)), 0, 1))))
	if ac&32 != 0 {
		g = 10
		goto a
	}
	x = 0
	y = Fn58753(m, l0, 2, l5, l3, l6, x, x, l2, l4, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if y != 10 {
		g = y
		goto a
	}
	z = l1 + 64
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4)))
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u((ae-af)&l2)), 42, 1))))
	if -1 < ag {
		goto g
	}
	C = l2 + -5
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ai = ah | 32
	*B(p.Add(a, u(C))) = b(ai)
	if A == 0 {
		goto c
	}
	Fn57768(m, z, l2, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
c:
	l = 10
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 49, 1))))
	if an&128 != 0 {
		g = l
		goto a
	}
	if A != 0 {
		goto h
	}
	n = 0
i:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 44, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 46, 1))))
	if ap&192 == 0 {
		goto j
	}
	Fn58148(m, l2, l6, l3, l4, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
j:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if n == 0 {
		goto k
	}
	ar = Fn54282(m, l3, 1)
	a = m.M
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	Fn57767(m, n, l2, l4, ar, aH, e)
	a = m.M
l:
	aT = *J(p.Add(a, v(u(o))+48))
	aU = *J(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 0
	ay = Fn57547(m, l7, l2, l3, 68, 25, c+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		g = l
		goto a
	}
	N = *I(p.Add(a, v(u(c))+12))
	s = 1
	*I(p.Add(a, v(u(c))+12)) = N + s
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(aA)
	O = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = O + s
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(s)
	aB = *I(p.Add(a, v(u(c))+12))
	P = Fn58427(m, l3, aT, aU, aB, l7)
	a = m.M
	*I(p.Add(a, v(u(c))+12)) = P
	aC = *I(p.Add(a, k[35]))
	Q = (aC + -1) & l2
	R = 8
	aD = Q<<(uint(R)%32) | i(u(Q&65280)>>(uint(R)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 2))) = h(aD)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 552, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 520, 4)))
	aF = *I(p.Add(a, v(u(c))+12))
	T = aF - t + 2
	*I(p.Add(a, v(u(t))+520)) = T
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 560, 4)))
	U = -16777217
	*I(p.Add(a, v(u(l7))+560)) = aG - aE&U + T&U
	g = l
a:
	m.G0 = c + 16
	return g
e:
	w = -5
	goto f
b:
	return 0
g:
	D = l2 + -6
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	al = ak | 32
	*B(p.Add(a, u(D))) = b(al)
	goto c
h:
	n = z
	goto i
k:
	as = i(*H(p.Add(a, v(u(l3))+34)))
	E = as & 4095
	if E != 0 {
		r = E
		goto d
	}
	F = Fn54282(m, l3, 1)
	a = m.M
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 47, 1))))
	if at&4 == 0 {
		q = F
		goto m
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 4)))
	G = au + F*12
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	aw = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 2))))
	if aw&4095 != 0 {
		goto n
	}
	L = K & 32767
o:
	q = L
m:
	if q != 0 {
		goto p
	}
	r = 0
d:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	d = l2 + r
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(e)
	V = 8
	aI = j(v(e) >> (uint(V) % 64))
	*B(p.Add(a, v(u(d))+11)) = b(aI)
	W = 16
	aJ = j(v(e) >> (uint(W) % 64))
	*B(p.Add(a, v(u(d))+10)) = b(aJ)
	X = 24
	aK = j(v(e) >> (uint(X) % 64))
	*B(p.Add(a, v(u(d))+9)) = b(aK)
	Y = 32
	aL = j(v(e) >> (uint(Y) % 64))
	*B(p.Add(a, v(u(d))+8)) = b(aL)
	Z = 40
	aM = j(v(e) >> (uint(Z) % 64))
	*B(p.Add(a, v(u(d))+7)) = b(aM)
	aN = j(v(e) >> 48)
	*B(p.Add(a, v(u(d))+6)) = b(aN)
	*B(p.Add(a, v(u(d))+5)) = b(f)
	aO = j(v(f) >> (uint(V) % 64))
	*B(p.Add(a, v(u(d))+4)) = b(aO)
	aP = j(v(f) >> (uint(W) % 64))
	*B(p.Add(a, v(u(d))+3)) = b(aP)
	aQ = j(v(f) >> (uint(X) % 64))
	*B(p.Add(a, v(u(d))+2)) = b(aQ)
	aR = j(v(f) >> (uint(Y) % 64))
	*B(p.Add(a, v(u(d))+1)) = b(aR)
	aS = j(v(f) >> (uint(Z) % 64))
	*B(p.Add(a, u(d))) = b(aS)
	goto l
n:
	L = i(u(K) >> 16)
	goto o
p:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l4+q<<2)), 8, 4)))
	r = ax & 268435455
	goto d
}
func Fn54659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, S, y, g, T, V, W, z, h, A, C, k, X, Y, l i
	var n, o, D, Z, aa, ab, f, E, F, ac, ad, G, q, r, s, d i
	var H, K, L, ae, af, ag, t, w, N, e, ah, ai i
	var O, P, aj, Q, ak, R j
	x = 0
	c = Fn59055(m, x, 40, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	y = c + 16
	O = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = O
	g = c + 24
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = T
	*I(p.Add(a, u(y))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	W = V + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), u(W))
c:
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	z = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 8))) = P
	*I(p.Add(a, v(u(l0))+4)) = l2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	C = l2&504 + z
	aj = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(A)+base.I64_extend_i32_u(C)) <= v(aj) {
		l = A
		n = h
		goto b
	}
	k = Fn59052(m, c, l2+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if k != 0 {
		goto d
	}
	o = 0
e:
	*I(p.Add(a, u(l0))) = o
	D = *I(p.Add(a, v(u(l0))+4))
	if D == 0 {
		goto f
	}
	base.MemoryCopy(m, o, l1, D)
f:
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z+aa)), 0, 1))) = b(ab)
	f = *I(p.Add(a, v(u(c))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	Q = j(*U(p.Add(a, v(u(f))+28)))
	if v(base.I64_extend_i32_u(E)+16) <= v(Q) {
		q = f
		r = E
		s = f
		R = Q
		goto g
	}
	F = Fn59052(m, c, 16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	G = *I(p.Add(a, v(u(c))+20))
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(G)), 28, 4))))
	q = G
	r = ad
	s = F
	R = ak
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = r + 16
	d = s + r
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	*I(p.Add(a, v(u(d))+4)) = 23225
	*I(p.Add(a, v(u(d))+8)) = 23226
	H = 23227
	*I(p.Add(a, u(d))) = H
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if v(base.I64_extend_i32_u(K)+24) <= v(R) {
		t = q
		w = K
		N = H
		goto h
	}
	L = Fn59052(m, c, 20)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 40, 4)))
	ag = *I(p.Add(a, u(d)))
	t = L
	w = af
	N = ag
h:
	e = t + w
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 274877906944
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4))) = w + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 40
	*I(p.Add(a, u(e))) = d
	ah = m.T0[N].(func(*base.Module, i, i) i)(m, d, 2560)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		*I(p.Add(a, v(u(l0))+12)) = e
		*I(p.Add(a, v(u(e))+4)) = ah
		return l0
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4))) = l + C
	o = n + l
	goto e
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	l = Y
	n = k
	goto b
}
func Fn54807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, d, D, n, E, c, g, o, F, G, q, j, r, s, H i
	var t, J, K, e, L, w, k, x, y, f, h, z, N, A, O, l i
	var B, P, Q, R, S, T i
	if l1 == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	switch d {
	case 0:
		goto e
	case 1:
		goto b
	default:
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	E = *I(p.Add(a, v(u(b))+4))
	c = 0
	g = E
f:
	o = g + n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = Fn9471(m, l1, F)
	a = m.M
	if G == 0 {
		goto g
	}
	q = c + 1
	if d+-1 != q {
		c = q
		g = o
		goto f
	}
b:
	return
c:
	Fn58989(m, 1084364, 505868, 5667)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 470030, 501720, 116)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 206519, 505868, 5638)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1084364, 505868, 5642)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if c == -2 {
		goto b
	}
	if u(d) <= u(c+1) {
		goto j
	}
	j = g + n
	if d+-2 != c {
		goto k
	}
	if u(d) <= u(c) {
		goto i
	}
	r = 4
	s = j + r
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = g + r
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(s))) = J
	*I(p.Add(a, u(t))) = H
k:
	Fn54799(m, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+8))
	if e == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = e + -1
	k = *I(p.Add(a, v(u(b))+16))
	x = *I(p.Add(a, v(u(b))+4))
	y = 0
	f = y
	h = y
l:
	z = x + f
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if N != L {
		goto m
	}
	if e+-1 == h {
		l = w
		goto n
	}
	if u(e) <= u(h+1) {
		goto h
	}
	A = k*w - f
	if A == 0 {
		goto o
	}
	base.MemoryCopy(m, z, x+k+f, A)
o:
	O = *I(p.Add(a, v(u(b))+8))
	l = O + -1
n:
	*I(p.Add(a, v(u(b))+8)) = l
	if l != 0 {
		goto b
	}
	goto c
m:
	B = h + 1
	if e != B {
		f = f + k
		h = B
		goto l
	}
	goto b
	goto b
}
func Fn54911(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, O, c, q, r, P, Q, s, R, t, w, S, T, V, d, n i
	var k, x, y, W, X, Y, z, A, Z, aa, ab, o, ac, ad, C, ae i
	var af, ag, ah, ai, aj, ak, al, am i
	var l, e, an, f, D, E, F, G, K, L, N, ao j
	_, _, _, _, _, _ = P, S, W, Z, aj, al
	g = 0
	l = 0
	O = m.G0
	c = O - 1168
	m.G0 = c
	q = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	r = c + 36
	*I(p.Add(a, u(q))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = g
	*J(p.Add(a, v(u(c))+548)) = l
	*I(p.Add(a, v(u(c))+20)) = r
	P = 28
	Q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	s = 1
	R = Q + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(R))
	t = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	w = c + 580
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = g
	*J(p.Add(a, v(u(c))+1092)) = l
	*I(p.Add(a, v(u(c))+564)) = w
	S = 572
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	V = T + s
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(V))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = g
	d = c + 16
	n = 1
	k = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	x = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(n)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = e
	y = c + 580
	*I(p.Add(a, v(u(d))+548)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = k
	*I(p.Add(a, u(x))) = y
	W = 556
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	Y = X + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(Y))
	*J(p.Add(a, u(d))) = e
	z = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = k
	A = c + 36
	*I(p.Add(a, v(u(d))+4)) = A
	*I(p.Add(a, u(z))) = A
	Z = 12
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ab = aa + n
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ab))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1152, 8))) = 30064771072
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 56
	*I(p.Add(a, v(u(c))+1160)) = 504868
	an = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, v(u(c))+8)) = an
	o = 0
	ac = Fn53750(m, c+1152, 18514668, 2, o, o, c+8, c+16, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 184, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 46, 8)))
	D = 56
	E = 65280
	F = 40
	G = 16711680
	K = 24
	L = 4278190080
	N = 8
	Fn57542(m, C+46, f<<(uint(D)%64)|f&E<<(uint(F)%64)|(f&G<<(uint(K)%64)|f&L<<(uint(N)%64))|(j(v(f)>>(uint(N)%64))&L|j(v(f)>>(uint(K)%64))&G|(j(v(f)>>(uint(F)%64))&E|j(v(f)>>(uint(D)%64))))+1024, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57097(m, ag, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	al = Fn53157(m, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	m.G0 = c + 1168
	return 0
a:
	ai = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = Fn53157(m, c+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn55013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, x, y, z, A, C, g, h, D, E, F i
	var G, H, e, K, L, N, O, P, Q, R, S, T, W, c, X, d i
	var Y, Z, aa, ab, ac, ad, l, ae, af, ag, ah, ai, aj, ak, n i
	var al, am, an, o, ao, f, ap, aq j
	_, _, _, _, _, _, _, _, _ = A, E, T, Y, aa, ac, ae, ah, aj
	q = m.G0
	b = q - 320
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 235
	*I(p.Add(a, v(u(b))+16)) = 340505
	al = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = al
	Fn52839(m, l0+72, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s == 1 {
		goto c
	}
	t = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(t))
	w = base.AtomicLoad32_8u(m, l0, i(100))
	if w != 1 {
		goto d
	}
	x = 0
	base.AtomicStore32_8(m, l0, i(100), x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = C + 1
d:
	g = 3802
	h = Fn52838(m, b+168, 1, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150416
	E = Fn59015(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = g
e:
	m.G0 = b + 320
	return n
a:
	return 0
c:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = l0 + 24
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	L = Fn55014(m, G, H, e, l0+56, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 2
	if l1 == 0 {
		goto f
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = am
f:
	O = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), u(O))
	P = base.AtomicLoad32_8u(m, l0, i(100))
	if P != 1 {
		goto g
	}
	Q = 0
	base.AtomicStore32_8(m, l0, i(100), Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn57688(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[32])) = W + 1
g:
	c = Fn52838(m, b+16, 3, 11846)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11150376
	d = c + 4
	Y = Fn9639(m, d, 1549807, 36)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	aa = Fn8127(m, d, an)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = Fn9639(m, d, 1549756, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(64), 8)))))
	if -1 < o {
		f = o
		goto h
	}
	ao = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(72), 8)))))
	f = ao
h:
	ap = base.I64_div_u_s(f, j(496))
	ae = Fn8127(m, d, f+ap<<4+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	aj = Fn59015(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = L
	goto e
b:
	ag = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = Fn59015(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
}
func Fn56403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, f, c, w, g, x, y, z, k, A, C, l, D, E, F, G i
	var n, e, o, K, q, L, r, s, N, O, P i
	var d, Q j
	_, _ = y, E
	t = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 8))) = 0
	base.MemoryFill(m, l0, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = l2
	*I(p.Add(a, v(u(l0))+84)) = 0
	*I(p.Add(a, v(u(l0))+80)) = l1
	*J(p.Add(a, v(u(l0))+72)) = 0
	*I(p.Add(a, v(u(l0))+68)) = 1
	f = l0 + 112
	base.MemoryFill(m, f, i(0), i(86))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+100)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 204, 8))) = d
	*I(p.Add(a, v(u(l0))+200)) = 10
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+212)), 0, 8))) = d
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+220)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 268, 4))) = c
	w = 1
	*B(p.Add(a, v(u(l0))+264)) = b(w)
	*I(p.Add(a, v(u(l0))+260)) = c
	g = l0 + 252
	*I(p.Add(a, v(u(l0))+256)) = g
	*I(p.Add(a, v(u(l0))+252)) = g
	*I(p.Add(a, v(u(l0))+248)) = l5
	*J(p.Add(a, v(u(l0))+240)) = d
	*J(p.Add(a, v(u(l0))+232)) = 4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	y = Fn55255(m, l0+272, l1, c, base.B2i32(x&64 == c))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4))) = l3
	*I(p.Add(a, v(u(l0))+288)) = 0
	k = *I(p.Add(a, v(u(l0))+80))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	l = i(u(C)>>1) & 15
	if l != 0 {
		goto b
	}
	Q = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8))) = Q
c:
	r = 9916788
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4))) = r
	s = 18245
	*I(p.Add(a, v(u(l0))+328)) = s
	*I(p.Add(a, v(u(l0))+316)) = r
	*I(p.Add(a, v(u(l0))+312)) = s
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4)))
	Fn56361(m, f, N, l3, l4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	return l0
a:
	return 0
b:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
	*I(p.Add(a, v(u(l0))+296)) = D&-131072 | i(512)<<(uint(l)%32)&130048
	E = 0
	F = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	n = (F | G<<16) & 131071
	if n != 0 {
		goto e
	}
	e = 147456
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 2))) = h(e)
	o = l0 + 302
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	q = 16
	L = i(u(K<<(uint(q)%32)&16515072|e) >> (uint(q) % 32))
	*B(p.Add(a, u(o))) = b(L)
	goto c
e:
	e = n | 131072
	goto f
d:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56763(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, d, C, l, n, o, D, E, q, F, G, K, r, e i
	var L, N, f, s, O, P, t, w, Q, R, S, T, U, V, W, X i
	var Y, Z, g, x, aa, ab, k, y, ac, ad, ae, af, ag, ah, ai, aj i
	var ak, al j
	_ = F
	z = m.G0
	c = z - 32
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = C
	l = 24
	n = 65280
	o = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = d<<(uint(l)%32) | d&n<<(uint(o)%32) | (i(u(d)>>(uint(o)%32))&n | i(u(d)>>(uint(l)%32)))
	D = *I(p.Add(a, v(u(l1))+20))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 4)))
	q = i(u(E)>>1) & 15
	if q != 0 {
		goto b
	}
	ak = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, v(u(c))+8)) = ak
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 92
	*I(p.Add(a, v(u(c))+24)) = 503674
	al = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, u(c))) = al
	f = 0
	s = Fn53750(m, c+16, c+8, 2, f, f, c, N, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(P)), 24, 2))))
	w = 8
	if (t<<(uint(w)%32)|i(u(t)>>(uint(w)%32)))&65535 == 24 {
		goto d
	}
	Q = *I(p.Add(a, v(u(l0))+4))
	Fn54452(m, l1, s, -1, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	Fn56738(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn56739(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(l0)))
	V = *I(p.Add(a, v(u(l0))+4))
	Fn56760(m, U+12, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, X+48, -1, 4, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4))) = x
	*H(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 2))) = h(x)
	aa = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, g+28, 6, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = *I(p.Add(a, u(l0)))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 34, 4))) = y
	*H(p.Add(a, base.MemoryEA(m, v(u(k+38)), 0, 2))) = h(y)
	ac = *I(p.Add(a, v(u(l0))+4))
	Fn57544(m, k+34, 6, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, ae+40, 0, 4, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(l0))+4))
	Fn57541(m, ah+52, 0, 2, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	m.G0 = c + 32
	return
b:
	*I(p.Add(a, v(u(c))+8)) = i(512) << (uint(q) % 32) & 130048
	F = 0
	G = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	K = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	r = (G | K<<16) & 131071
	if r != 0 {
		goto e
	}
	e = 147456
f:
	*H(p.Add(a, v(u(c))+12)) = h(e)
	L = i(u(e) >> 16)
	*B(p.Add(a, v(u(c))+14)) = b(L)
	goto c
e:
	e = r | 131072
	goto f
a:
	return
}
func Fn56818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, b, ad, x, e, y, z, ae, k, l, af, ag, ah, n, ai, o i
	var aj, ak, al, am, an, q, ao, f, r, ap, s, A, C, g, D, t i
	var aq, d, E, F, ar, as, at, G, K, au, L, N, av, O, aw, w i
	var ax, ay, az, P, aA, aB, aC, Q, R, aD, aE, aF, aG, aH, aI, c i
	var aJ, S, aK, T, aL, U, aM, aN, V, aO, W, aP, X, aQ, aR, Y i
	var h, Z, aa, ab, aS, aT, aU i
	var aV, aW j
	_, _ = aj, aq
	ac = m.G0
	b = ac - 16
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	e = l0 + 8
	y = 1
	Fn57558(m, e, y)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1108, 4)))
	ae = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1100, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(z<<2+l)), 14862256, 1))))
	if af != y {
		goto d
	}
	*I(p.Add(a, v(u(l0))+1108)) = l
d:
	if l != 2 {
		n = k
		goto c
	}
	if z != 2 {
		n = k
		goto c
	}
	Fn57556(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+1108)) = 2
	ag = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	n = ah
c:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1108, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1116, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 38
	*I(p.Add(a, v(u(b))+8)) = 506617
	aV = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = aV
	o = 0
	aj = Fn53750(m, x, x+8, 2, o, o, b, e, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn56777(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 46, 1))))
	if ao&192 == 0 {
		G = q
		goto e
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1152, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 356, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 60, 4)))
	if ap != 10 {
		goto b
	}
	s = *I(p.Add(a, v(u(r))+36))
	if s == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if A == 0 {
		goto b
	}
	C = s + 4
	g = A
	D = C
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	aq = base.B2i32(u(t) < u(f))
	if u(t) < u(f) {
		goto g
	}
	d = g
h:
	if u(t) < u(f) {
		goto i
	}
	E = 0
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 4)))
	if F != 0 {
		g = F
		D = d
		goto f
	}
	if d == C {
		goto b
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(f) < u(ar) {
		goto b
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 65624, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = aW
b:
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	G = at
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 184, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	if au&16384 != 0 {
		goto k
	}
	L = 11
l:
	N = l0 + 8
	Fn57541(m, K+24, L, 2, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	O = Fn56819(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	ay = *I(p.Add(a, v(u(w))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aA = Fn56642(m, ay, az, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1168, 4)))
	Q = ax + aA
	*I(p.Add(a, v(u(b))+8)) = Q
	if O != 0 {
		goto m
	}
	R = 0
n:
	Fn57541(m, Q+16, R, 4, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	aH = *I(p.Add(a, v(u(l0))+1152))
	Fn56689(m, b+8, aG, aH, 12, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if aJ == 3 {
		Y = c
		goto o
	}
	S = *I(p.Add(a, v(u(c))+20))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 64, 4)))
	if aK != 0 {
		goto p
	}
	T = 0
q:
	aL = *I(p.Add(a, v(u(c))+12))
	U = *I(p.Add(a, v(u(c))+8))
	aM = *I(p.Add(a, v(u(c))+16))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 60, 4)))
	V = aN + P*12
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 16, 4)))
	aP = i(*H(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 2))))
	if aP&4095 != 0 {
		goto r
	}
	X = W & 32767
s:
	Fn57764(m, T, aL, U, aM, X, N)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, u(l0)))
	Y = aR
o:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	Z = 24
	aa = 65280
	ab = 8
	*I(p.Add(a, v(u(l0))+1144)) = h<<(uint(Z)%32) | h&aa<<(uint(ab)%32) | (i(u(h)>>(uint(ab)%32))&aa | i(u(h)>>(uint(Z)%32)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	aT = *I(p.Add(a, v(u(l0))+1148))
	Fn56666(m, aS, aT, 0, e)
	a = m.M
	aU = m.ExcPending
	if aU == 0 {
		m.G0 = b + 16
		return O
	}
a:
	return 0
g:
	d = D
	goto h
i:
	E = 4
	goto j
k:
	L = 19
	goto l
m:
	R = aC
	goto n
p:
	T = S + 64
	goto q
r:
	X = i(u(W) >> 16)
	goto s
}
func Fn57828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var T, d, x, V, W, y, g, X, Y, z, k, f, h, A, B, Z i
	var aa, C, l, n, o, c, D, E, F, ab, ac, ad, q, r, G, e i
	var ae, af, b, s, H, ag, K, ah, L, N, ai, O, aj, ak, P, t i
	var al, Q, w i
	var R, am, S j
	if l0 != 0 {
		goto c
	}
	T = *I(p.Add(a, base.MemoryEA(m, 0, 4, 4)))
	k = T
d:
	if k != 0 {
		b = k
		goto b
	}
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	R = j(*U(p.Add(a, v(u(h))+28)))
	if v(base.I64_extend_i32_u(A)+16) <= v(R) {
		l = h
		n = A
		o = h
		S = R
		goto f
	}
	B = Fn59052(m, f, 16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 40, 4)))
	C = *I(p.Add(a, v(u(f))+20))
	am = j(*U(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4))))
	l = B
	n = aa
	o = C
	S = am
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 16
	c = l + n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	*I(p.Add(a, v(u(c))+4)) = 24030
	*I(p.Add(a, v(u(c))+8)) = 24031
	D = 24032
	*I(p.Add(a, u(c))) = D
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	if v(base.I64_extend_i32_u(E)+24) <= v(S) {
		q = E
		r = o
		G = D
		goto g
	}
	F = Fn59052(m, f, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	ad = *I(p.Add(a, u(c)))
	q = ac
	r = F
	G = ad
g:
	e = r + q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 34359738368
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = q + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 12
	*I(p.Add(a, u(e))) = c
	ae = m.T0[G].(func(*base.Module, i, i) i)(m, c, 96)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, v(u(e))+4)) = ae
	b = e
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(H) <= u(s) {
		goto h
	}
	ag = *I(p.Add(a, v(u(b))+4))
	P = ag
	t = s
i:
	*I(p.Add(a, v(u(b))+8)) = t + 1
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Q = P + al*t
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = l1
	w = Q
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = l3
	return
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if x == 0 {
		b = d
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	W = *I(p.Add(a, v(u(d))+4))
	y = x
	g = W
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Y = Fn9471(m, X, l1)
	a = m.M
	if Y == 0 {
		w = g
		goto j
	}
	z = y + -1
	if z != 0 {
		y = z
		g = g + V
		goto k
	}
	k = d
	goto d
a:
	return
h:
	K = *I(p.Add(a, u(b)))
	ah = *I(p.Add(a, v(u(b))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	N = H << 1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	O = m.T0[ai].(func(*base.Module, i, i, i, i) i)(m, K, ah, L*s, L*N)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = N
	*I(p.Add(a, v(u(b))+4)) = O
	ak = *I(p.Add(a, v(u(b))+8))
	P = O
	t = ak
	goto i
}
func Fn57981(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, r, Q, c, d, s, t, R, e, w, f, x, g, y, z, A i
	var S, h, B, T, C, D, j, k, l, E, F, U, V, n, o, G i
	var H, J, K, L, b, N, W, q, O, X, Y i
	P = m.G0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if r == 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(l0))+84))
	if Q == 0 {
		goto a
	}
	c = r
	d = 0
e:
	s = d * 72
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 8, 4)))
	if t == 0 {
		e = c
		goto f
	}
	Fn9058(m, t+-16)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+88))
	e = R
f:
	w = e + s
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 44, 4)))
	if f == 0 {
		h = e
		goto g
	}
	x = *I(p.Add(a, v(u(w))+40))
	if x == 0 {
		goto h
	}
	g = f + 4
	y = x
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if z == 0 {
		goto j
	}
	Fn9058(m, z+-16)
	a = m.M
j:
	A = y + -1
	if A != 0 {
		g = g + 12
		y = A
		goto i
	}
h:
	Fn9058(m, f+-16)
	a = m.M
	S = *I(p.Add(a, v(u(l0))+88))
	h = S
g:
	if h == 0 {
		goto a
	}
	B = d + 1
	T = *I(p.Add(a, v(u(l0))+84))
	if u(B) < u(T) {
		c = h
		d = B
		goto e
	}
a:
	C = *I(p.Add(a, v(u(l0))+80))
	if C == 0 {
		goto b
	}
	D = *I(p.Add(a, v(u(l0))+44))
	if D == 0 {
		goto b
	}
	j = 0
	k = 1
	l = C
	E = D
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l+j)), 0, 4)))
	if F == 0 {
		n = l
		o = E
		goto l
	}
	Fn9058(m, F+-16)
	a = m.M
	U = *I(p.Add(a, v(u(l0))+44))
	V = *I(p.Add(a, v(u(l0))+80))
	n = V
	o = U
l:
	if n == 0 {
		goto b
	}
	if u(k) < u(o) {
		j = j + 4
		k = k + 1
		l = n
		E = o
		goto k
	}
b:
	G = *I(p.Add(a, v(u(l0))+76))
	if G == 0 {
		goto m
	}
	Fn9058(m, G+-16)
	a = m.M
m:
	H = *I(p.Add(a, v(u(l0))+88))
	if H == 0 {
		goto n
	}
	Fn9058(m, H+-16)
	a = m.M
n:
	J = *I(p.Add(a, v(u(l0))+80))
	if J == 0 {
		goto o
	}
	Fn9058(m, J+-16)
	a = m.M
o:
	K = *I(p.Add(a, v(u(l0))+12))
	if K == 0 {
		goto p
	}
	Fn9058(m, K+-16)
	a = m.M
p:
	L = *I(p.Add(a, v(u(l0))+8))
	if L == 0 {
		goto q
	}
	Fn9058(m, L+-16)
	a = m.M
q:
	b = *I(p.Add(a, v(u(l0))+16))
	if b == 0 {
		goto c
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn59059(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	if N == 0 {
		goto c
	}
	q = N
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, b, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	if O != 0 {
		q = O
		goto r
	}
c:
	return l0
d:
	m.ExcPending = 0
	m.G0 = P
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	return 0
}
func Fn58439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, n, x, o, y, z, q, P, Q, r, s, t, R, A, C, g i
	var d, S, D, T, E, V, k, F, W, X, G, Y, f, J, Z, c i
	var K, aa, ab, ac, ad, ae, af, ag, ah, L, ai, aj, e, N, ak, al i
	var am, w, O, an i
	var ao j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 20, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	y = o << 2
	z = (y + 7) & 524280
	ao = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(x)+base.I64_extend_i32_u(z)) <= v(ao) {
		r = n
		s = x
		goto c
	}
	q = Fn59052(m, l4, y)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if q != 0 {
		goto g
	}
	t = 0
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	*H(p.Add(a, u(l0))) = h(R)
	A = 0
	if o == A {
		w = A
		goto d
	}
	C = 0
	g = C
	d = C
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	D = S & 1023
	if D == 0 {
		e = d
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4)))
	E = T + g*24
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	k = 0
j:
	F = V + k
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(F+8)), 0, 2))))
	if W&4095 != 0 {
		goto k
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if X == E {
		goto l
	}
k:
	G = k + 12
	if D*12 != G {
		k = G
		goto j
	}
	e = d
a:
	N = g + 1
	if N != o {
		g = N
		d = e
		goto i
	}
	if e != 0 {
		goto m
	}
	w = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = w
	O = 0
	Fn58437(m, l0, l, l3, 1, O, O)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	return
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = s + z
	t = r + s
	goto h
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	r = q
	s = Q
	goto c
b:
	return
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Y + g*20
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 4)))
	if J == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	c = Z
	K = J
n:
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if aa*12 != k {
		goto f
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 1))))
	if ab&32 != 0 {
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = ad
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 1))))
	*B(p.Add(a, v(u(f))+4)) = b(ae)
	af = i(*B(p.Add(a, v(u(f))+5)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+33)), 0, 1))))
	ah = af&252 | ag&3
	*B(p.Add(a, v(u(f))+5)) = b(ah)
e:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))))
	if ai != 1 {
		e = d
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 13, 1))))
	if aj&4 == 0 {
		e = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t+d<<2)), 0, 4))) = g
	e = d + 1
	goto a
f:
	L = K + -1
	if L != 0 {
		c = c + 96
		K = L
		goto n
	}
	goto e
m:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 1))))
	al = Fn58313(m, l2, e, t, ak, l0, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	w = al
	goto d
}
func Fn58692(m *base.Module) {
	a := m.M
	var E, F, G, H, f, g, K, L, N, O, P, q, c, r, Q, s i
	var R, S, T, V, W, t, d, h, X, w, x, Y, Z, y, l, z i
	var aa, n, A, ab, B, o, C, ac, b, e, ad, ae, D, af, ag, ah i
	var ai j
	_ = R
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18516460, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	Fn57887(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	f = *I(p.Add(a, k[36]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 8)))
	if base.B2i32(ai == 0) == H {
		goto b
	}
	K = *I(p.Add(a, u(f)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if L != g {
		goto c
	}
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(64), 4))), u(N))
	O = *I(p.Add(a, u(f)))
	Fn58986(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	c = *I(p.Add(a, k[36]))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = -1
	*I(p.Add(a, u(c))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4)))
	if r == q {
		s = c
		goto d
	}
	Fn9058(m, r+-16)
	a = m.M
	Q = *I(p.Add(a, k[36]))
	s = Q
d:
	R = Fn58607(m, s+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *I(p.Add(a, k[36]))
	Fn53150(m, T+328)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 0
	t = *I(p.Add(a, k[36]))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 324, 4)))
	if d == W {
		x = t
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
	Fn9058(m, h)
	a = m.M
f:
	Fn9058(m, d)
	a = m.M
	X = 0
	w = *I(p.Add(a, k[36]))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 324, 4))) = X
	x = w
e:
	Fn57691(m, x+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 0
	y = *I(p.Add(a, k[36]))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 80, 4))) = Z
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 376, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	Fn59059(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	n = z
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	Fn59057(m, l, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A != 0 {
		n = A
		goto h
	}
g:
	B = 0
	o = *I(p.Add(a, k[36]))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 376, 4))) = B
	C = *I(p.Add(a, v(u(o))+320))
	if C == B {
		b = o
		goto i
	}
	Fn9058(m, C)
	a = m.M
	ac = *I(p.Add(a, k[36]))
	b = ac
i:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 380, 4)))
	if e == 0 {
		D = b
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4))) = e
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 388, 4)))
	Fn9018(m, e, ad-e)
	a = m.M
	ae = *I(p.Add(a, k[36]))
	D = ae
j:
	Fn9058(m, D)
	a = m.M
	af = 0
	*I(p.Add(a, k[36])) = af
	return
a:
	return
c:
	Fn58989(m, 34067, 515630, 274)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 1086029, 515630, 273)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn58836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, V, c, D, E, W, X, F, Y, G, K, Z, aa, ab, d, y i
	var k, L, N, ac, ad, ae, O, P, af, ag, ah, z, ai, aj, ak, A i
	var al, Q, C, R, S, T, f, n, o, q, am, r, s, t, w, x i
	var an, ao, ap, aq, ar, as, at, au, av, aw i
	var l, g, ax, ay, az, aA j
	_, _, _, _, _, _, _ = W, Z, ac, af, aq, at, av
	e = 0
	V = m.G0
	c = V - 1184
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = e
	*I(p.Add(a, v(u(c))+1160)) = e
	*I(p.Add(a, v(u(c))+1156)) = e
	D = c + 24
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = e
	E = c + 36
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, v(u(c))+16)) = l
	*I(p.Add(a, v(u(c))+556)) = e
	*J(p.Add(a, v(u(c))+548)) = l
	*I(p.Add(a, v(u(c))+20)) = E
	W = 28
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	F = 1
	Y = X + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(Y))
	G = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = e
	K = c + 580
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, v(u(c))+560)) = l
	*I(p.Add(a, v(u(c))+1100)) = e
	*J(p.Add(a, v(u(c))+1092)) = l
	*I(p.Add(a, v(u(c))+564)) = K
	Z = 572
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	ab = aa + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(ab))
	*I(p.Add(a, v(u(c))+1108)) = e
	*B(p.Add(a, v(u(c))+1106)) = b(e)
	*I(p.Add(a, v(u(c))+1120)) = e
	d = c + 16
	y = 1
	k = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	L = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(y)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = g
	N = c + 580
	*I(p.Add(a, v(u(d))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = k
	*I(p.Add(a, u(L))) = N
	ac = 556
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ae = ad + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ae))
	*J(p.Add(a, u(d))) = g
	O = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = k
	P = c + 36
	*I(p.Add(a, v(u(d))+4)) = P
	*I(p.Add(a, u(O))) = P
	af = 12
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ah = ag + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ah))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1168, 8))) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 78
	*I(p.Add(a, v(u(c))+1176)) = 500776
	ax = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, v(u(c))+8)) = ax
	z = 0
	ai = Fn53750(m, c+1168, 18514668, 2, z, z, c+8, c+16, z)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 184, 4)))
	A = 0
	al = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	Q = ak + al
	C = Q + -962
	R = c + 1164
	S = c + 1160
	T = c + 1156
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = A
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	n = 24
	o = 65280
	q = 8
	am = base.B2i32(f<<(uint(n)%32)|f&o<<(uint(q)%32)|(i(u(f)>>(uint(q)%32))&o|i(u(f)>>(uint(n)%32))) != 873422344)
	if f<<(uint(n)%32)|f&o<<(uint(q)%32)|(i(u(f)>>(uint(q)%32))&o|i(u(f)>>(uint(n)%32))) != 873422344 {
		goto d
	}
	*I(p.Add(a, u(R))) = Q + -950
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	s = 24
	t = 65280
	w = 8
	*I(p.Add(a, u(S))) = r<<(uint(s)%32) | r&t<<(uint(w)%32) | (i(u(r)>>(uint(w)%32))&t | i(u(r)>>(uint(s)%32)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	*I(p.Add(a, u(T))) = x<<(uint(s)%32) | x&t<<(uint(w)%32) | (i(u(x)>>(uint(w)%32))&t | i(u(x)>>(uint(s)%32)))
d:
	if am == 0 {
		goto e
	}
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(an)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	Fn57561(m, c+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	av = Fn53157(m, c+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	m.G0 = c + 1184
	return
a:
	as = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = Fn53157(m, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
c:
	return
e:
	ap = *I(p.Add(a, v(u(c))+1164))
	aq = Fn9466(m, l0, ap, 512)
	a = m.M
	ay = j(*U(p.Add(a, v(u(c))+1160)))
	az = j(*U(p.Add(a, v(u(c))+1156)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = ay<<32 | az
	Fn57561(m, c+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn59708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, c, ad, K, L, ae, z, n, af, ag, ah, ai, aj, N, O, A i
	var ak, al, am, P, Q, an, ao, ap, aq, R, d, ar, o, q, as, S i
	var f, at, g, r, au, C, D, U, s, V, av, W, e, aw, t, w i
	var ax, X, k, ay, l, x, az, E, F, Y, y, Z, aA, aB, aC, aa i
	var G, aD, aE, aF, aG, aH, aI, aJ i
	var ab, aK, aL j
	_, _, _ = aD, aG, aI
	ac = m.G0
	c = ac - 112
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < ad {
		goto a
	}
	K = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 2))))
	if K&1 == 0 {
		goto j
	}
	*I(p.Add(a, u(l4))) = 1
a:
	m.G0 = c + 112
	return l1
j:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 2))))
	if L&17 != 0 {
		goto d
	}
	if l1 == l2 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	z = base.I32_extend16_s(L)
	if z&2 != 0 {
		goto k
	}
	n = ae
l:
	if n != 0 {
		goto m
	}
d:
	*I(p.Add(a, u(l4))) = 1
	goto a
m:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	ag = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 2))) = h(ag)
	*I(p.Add(a, v(u(c))+48)) = 11515044
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = ab
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(ah)
	*J(p.Add(a, v(u(c))+20)) = ab
	*I(p.Add(a, v(u(c))+16)) = l1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, v(u(c))+12)) = ai
	aj = *I(p.Add(a, v(u(l2))+8))
	if z < 0 {
		goto n
	}
	N = z >> 5
o:
	O = base.I32_extend16_s(K)
	if O < 0 {
		goto p
	}
	A = O >> 5
q:
	ak = Fn59628(m, c+12, N+A, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	if ak == 0 {
		goto r
	}
	am = *I(p.Add(a, v(u(l2))+8))
	P = i(*T(p.Add(a, v(u(l2))+4)))
	if P < 0 {
		goto s
	}
	Q = P >> 5
t:
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 76, 4)))
	m.T0[ao].(func(*base.Module, i, i, i, i, i, i, i))(m, l0, n, n+Q<<1, l3, c+48, c+12, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
r:
	W = *I(p.Add(a, v(u(c))+20))
	if W == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(c))+16))
	aw = *I(p.Add(a, v(u(c))+28))
	t = (aw - W) >> 1
	if t < -1 {
		goto b
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))))
	if w&16 == 0 {
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	X = w & 2
	if X != 0 {
		goto u
	}
	k = ax
v:
	if t != -1 {
		goto w
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if X != 0 {
		goto x
	}
	l = ay
y:
	if k < 1 {
		F = l
		goto f
	}
	x = l
z:
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 2))))
	if az == 0 {
		F = x
		goto f
	}
	E = x + 2
	if u(E) < u(l+k<<1) {
		x = E
		goto z
	}
	F = E
f:
	y = (F - l) >> 1
A:
	if 1023 < y {
		goto B
	}
	Z = y<<5 | w&31
C:
	aA = Z & 65519
	*H(p.Add(a, v(u(e))+4)) = h(aA)
b:
	aB = *I(p.Add(a, u(l4)))
	if aB < 1 {
		goto D
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	aa = i(*T(p.Add(a, v(u(c))+52)))
	if aa < 0 {
		goto E
	}
	G = aa >> 5
F:
	aD = Fn60351(m, l1, A-G, 2147483647, c+48, 0, G)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
D:
	aI = Fn60353(m, c+48)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto h
	}
	goto a
k:
	n = l2 + 6
	goto l
g:
	aF = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = Fn60353(m, c+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto h
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
h:
	return 0
e:
	aq = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	if R == 0 {
		goto c
	}
	d = *I(p.Add(a, v(u(c))+16))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	o = (ar - R) >> 1
	if o < -1 {
		goto c
	}
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))))
	if q&16 == 0 {
		goto c
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	S = q & 2
	if S != 0 {
		goto G
	}
	f = as
H:
	if o != -1 {
		goto I
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if S != 0 {
		goto J
	}
	g = at
K:
	if f < 1 {
		D = g
		goto i
	}
	r = g
L:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	if au == 0 {
		D = r
		goto i
	}
	C = r + 2
	if u(C) < u(g+f<<1) {
		r = C
		goto L
	}
	D = C
i:
	s = (D - g) >> 1
M:
	if 1023 < s {
		goto N
	}
	V = s<<5 | q&31
O:
	av = V & 65519
	*H(p.Add(a, v(u(d))+4)) = h(av)
c:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto g
n:
	N = aj
	goto o
p:
	A = af
	goto q
s:
	Q = am
	goto t
G:
	f = 29
	goto H
I:
	if o < f {
		goto P
	}
	U = f
Q:
	s = U
	goto M
J:
	g = d + 6
	goto K
P:
	U = o
	goto Q
N:
	*I(p.Add(a, v(u(d))+8)) = s
	V = q | -32
	goto O
u:
	k = 29
	goto v
w:
	if t < k {
		goto R
	}
	Y = k
S:
	y = Y
	goto A
x:
	l = e + 6
	goto y
R:
	Y = t
	goto S
B:
	*I(p.Add(a, v(u(e))+8)) = y
	Z = w | -32
	goto C
E:
	G = aC
	goto F
}
func Fn61600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, n, o, b, d, e, c, L, N, O, P, Q, R, q, S, T i
	var V, r, W, X, Y, Z, aa, ab, ac, f, ad, s, ae, af, ag, g i
	var h, t, ah, w, x, y, z, ai, aj, ak, al, am, an, ao, ap, aq i
	var A, ar, as, at, C, au, av, aw, ax, ay, az, aA, j, aB, D, aC i
	var aD, aE, k, l, E, aF, F, G, H, J, aG, aH, aI i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, N, O, P, Q, R, S, T, V, X, Y, Z, aa, ab, ac, ad
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if K != 1 {
	} else {
		n = 1
		o = 0
		base.AtomicStore32_8(m, l1, o, n)
		base.AtomicStore32_8(m, l2, o, n)
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		d = *I(p.Add(a, v(u(l0))+12))
		e = *I(p.Add(a, v(u(l0))+4))
		c = *I(p.Add(a, v(u(l0))+8))
		if u(c) < u(e) {
			W = 1
			base.AtomicStore32_8(m, l3, i(0), W)
			X = 4
			Y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(c)))
			Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(c)))
			aa = 8
			ab = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(c)))
			ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), base.Ui32(c)))
			f = e - c
			ad = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l3, i(4), 4))), base.Ui32(f)))
			s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			ae = 20
			af = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(s)))
			ag = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(s)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			if u(f) < u(g) {
				h = f
			} else {
				h = g
			}
			t = g - h
			ah = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(24), 4))), base.Ui32(t)))
			w = l3
			x = l2
			y = t
			z = h
		} else {
			L = 4
			N = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(e)))
			O = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(4), 4))), base.Ui32(e)))
			P = 8
			Q = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(c)))
			R = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(8), 4))), base.Ui32(c)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
			S = 20
			T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(20), 4))), base.Ui32(q)))
			V = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(20), 4))), base.Ui32(q)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
			w = l2
			x = l1
			y = r
			z = r
		}
		ai = 24
		aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, x, i(24), 4))), base.Ui32(y)))
		ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, w, i(24), 4))), base.Ui32(z)))
		if u(b) < u(d) {
			au = 1
			base.AtomicStore32_8(m, l3, i(0), au)
			av = 12
			aw = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(b)))
			ax = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(b)))
			ay = 16
			az = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(b)))
			j = d - b
			aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l3, i(12), 4))), base.Ui32(j)))
			D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			aC = 28
			aD = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(D)))
			aE = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(28), 4))), base.Ui32(D)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			if u(j) < u(k) {
				l = j
			} else {
				l = k
			}
			E = k - l
			aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(32), 4))), base.Ui32(E)))
			F = E
			G = l2
			H = l3
			J = l
		} else {
			al = 12
			am = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(12), 4))), base.Ui32(d)))
			an = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(12), 4))), base.Ui32(d)))
			ao = 16
			ap = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(16), 4))), base.Ui32(b)))
			aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(16), 4))), base.Ui32(b)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			ar = 28
			as = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(28), 4))), base.Ui32(A)))
			at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l2, i(28), 4))), base.Ui32(A)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
			F = C
			G = l1
			H = l2
			J = C
		}
		aG = 32
		aH = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, G, i(32), 4))), base.Ui32(F)))
		aI = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, H, i(32), 4))), base.Ui32(J)))
	}
	return
}
func Fn63211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, n, x, c, o, f, q, y, z, r, A, B, g, C, D, h i
	var E, F, j, G, H, k, J, K, s, l, L, N, O, P, t, d i
	var e, Q, R, b i
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	if n == 0 {
		goto d
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, x, l1, n)
d:
	c = 134
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(o)>>6)&67108860, i(18574988), 4)))))
	if f == 0 {
		b = c
		goto a
	}
	q = o & 255
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(72), 4)))))
	if u(y) <= u(q) {
		b = c
		goto a
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(68), 4)))))
	r = z + q*3904
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(464), 4)))))
	if A&3 != 2 {
		b = c
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	switch B + -1 {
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
	default:
		b = c
	}
a:
	return b
c:
	Q = Fn63210(m, l0, r, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto m
	}
	b = Q
	goto a
b:
	if d == 0 {
		b = c
		goto a
	}
	e = d
	goto c
n:
	if s == 2 {
		goto o
	}
	t = 0
p:
	d = t
	goto b
l:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if P != 1 {
		b = c
		goto a
	}
	e = 18700608
	goto c
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if O != 1 {
		b = c
		goto a
	}
	e = 18700416
	goto c
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if l == 0 {
		b = c
		goto a
	}
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(L) < u(l) {
		b = c
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	d = N + l*320 + -320
	goto b
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if s != 1 {
		goto n
	}
	e = 18700032
	goto c
h:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if k == 0 {
		b = c
		goto a
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(J) < u(k) {
		b = c
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	d = K + k*320 + -320
	goto b
g:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if j == 0 {
		b = c
		goto a
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(G) < u(j) {
		b = c
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	d = H + j<<8 + -256
	goto b
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if h == 0 {
		b = c
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(E) < u(h) {
		b = c
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	d = F + h<<8 + -256
	goto b
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if g == 0 {
		b = c
		goto a
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(C) < u(g) {
		b = c
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	d = D + g<<8 + -256
	goto b
o:
	t = 18700224
	goto p
m:
	return 0
}
func Fn64897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, b, K, L, g, z, N, h, A, c, C, l, O, P, Q i
	var R, D, e, S, n, o, T, U, q, E, f, F, r, G, s, V i
	var t, w, W, x, y, X, Y, Z, aa, ab, ac, ad, ae i
	var af j
	_, _, _ = Y, ab, ad
	H = m.G0
	d = H - 32
	m.G0 = d
	if l0 != 0 {
		goto c
	}
	b = Fn9626(m, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	z = Fn64572(m, L, 65536, g, g)
	a = m.M
	if z == g {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = 2
g:
	N = *I(p.Add(a, u(b)))
	h = 0
	A = Fn64572(m, N, 2, h, h)
	a = m.M
	if A == h {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = 13712
h:
	c = 510215
i:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 1))))
	if C == 47 {
		goto d
	}
	if C == 92 {
		goto d
	}
	c = c + -1
	goto i
c:
	m.G0 = d + 32
	return base.B2i32(l0 == 0)
a:
	return 0
d:
	l = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-3)), 0, 1))))
	if O != 114 {
		e = l
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 1))))
	if P != 112 {
		e = l
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-1)), 0, 1))))
	if Q != 108 {
		e = l
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if R == 95 {
		goto j
	}
	D = 0
k:
	e = D
b:
	if e == 0 {
		goto e
	}
	S = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, S, 512, n, n)
	a = m.M
	if o == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = e
	T = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = T
e:
	U = *I(p.Add(a, u(b)))
	q = 0
	E = Fn64572(m, U, 128, q, q)
	a = m.M
	if E == q {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 211
l:
	f = 70
m:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[37]))), 0, 1))))
	if F == 47 {
		goto f
	}
	if F == 92 {
		goto f
	}
	r = -1
	G = f + r
	if G != r {
		f = G
		goto m
	}
	s = r
n:
	V = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, V, 64, t, t)
	a = m.M
	if w == t {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 69 - s
	*I(p.Add(a, u(w))) = s + 510142
o:
	W = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, W, 256, x, x)
	a = m.M
	if y == x {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 13
	*I(p.Add(a, u(y))) = 437439
p:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2)), 11581648, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = X
	Y = Fn9627(m, b, 13712, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
	ad = Fn9629(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
j:
	D = 305676
	goto k
q:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ab = Fn9629(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
f:
	s = f
	goto n
}
func Fn65648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, y, z, A, B, V, C, k, l, D, E, F, n, W, X, b i
	var e, Y, f, Z, g, aa, o, q, ab, r, G, s, c, d, t, H i
	var J, h, w, K, x, L, N, ac i
	var O, ad, ae, P, Q, R, af, S j
	_ = Y
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	z = T - y
	if z != 0 {
		b = z
		goto b
	}
	A = *I(p.Add(a, u(l0)))
	B = y << 2
	V = *I(p.Add(a, u(l1)))
	C = A + B
	k = B + V + -4
c:
	l = C + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if D == E {
		goto d
	}
	if u(D) < u(E) {
		goto e
	}
	F = 1
f:
	b = F
b:
	e = 0
	Y = base.B2i32(b < e)
	if b < e {
		goto g
	}
	f = l0
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = Fn65647(m, Z, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = i(u(b) >> 31)
	if b < e {
		goto i
	}
	o = l1
j:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	r = *I(p.Add(a, u(g)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	s = *I(p.Add(a, u(f)))
	c = e
	O = 0
k:
	ad = j(*U(p.Add(a, base.MemoryEA(m, v(u(s+c)), 0, 4))))
	ae = j(*U(p.Add(a, base.MemoryEA(m, v(u(q+c)), 0, 4))))
	P = ad - (O + ae)
	*U(p.Add(a, base.MemoryEA(m, v(u(r+c)), 0, 4))) = u(P)
	Q = j(v(P)>>32) & 1
	d = c + 4
	if u(q+d) < u(q+ab<<2) {
		c = d
		O = Q
		goto k
	}
	t = s + d
	H = s + G<<2
	if u(t) < u(H) {
		goto l
	}
	K = r + d
m:
	x = K + -4
	L = G + 1
n:
	N = L + -1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ac == 0 {
		x = x + -4
		L = N
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = N
	return g
o:
	n = Fn65647(m, 0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 1
	X = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = 0
	return n
d:
	if u(A) < u(l) {
		C = l
		k = k + -4
		goto c
	}
	goto o
e:
	F = -1
	goto f
a:
	return 0
g:
	f = l1
	goto h
i:
	o = l0
	goto j
l:
	J = r + d
	h = 0
	R = Q
p:
	af = j(*U(p.Add(a, base.MemoryEA(m, v(u(t+h)), 0, 4))))
	S = af - R
	*U(p.Add(a, base.MemoryEA(m, v(u(J+h)), 0, 4))) = u(S)
	w = h + 4
	if u(w+t) < u(H) {
		h = w
		R = j(v(S)>>32) & 1
		goto p
	}
	K = J + w
	goto m
}
func Fn66452(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, d, c, s, t, w, x, y, f, g, z, A, C, D, j, E i
	var F, e, l, n, G, J, K, o, q, L, N, O, P i
	_, _ = w, L
	r = m.G0
	d = r - 1152
	m.G0 = d
	c = Fn66457(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 1))))
	if t != 1 {
		goto f
	}
e:
	w = 0
	x = i(*B(p.Add(a, base.MemoryEA(m, 0, 1015364, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 34, 1))) = b(x)
	y = i(*H(p.Add(a, k[38])))
	*H(p.Add(a, v(u(d))+32)) = h(y)
	*I(p.Add(a, v(u(d))+4)) = l0
	if c != 0 {
		goto g
	}
	f = 9359917
h:
	*I(p.Add(a, v(u(d))+8)) = f
	g = l1 << 3
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 14735796, 4)))
	*I(p.Add(a, u(d))) = z
	*I(p.Add(a, v(u(d))+12)) = d + 32
	Fn66502(m, 0, 503593, 453, 178313, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	C = *I(p.Add(a, v(u(g))+v(k[39])))
	if C&2 != 0 {
		goto c
	}
i:
	if c != 0 {
		goto b
	}
d:
	m.G0 = d + 1152
	return
b:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(23992604), 4)))))
	if e&1 != 0 {
		goto j
	}
	l = 0
	n = 1
	G = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(23992604), 4))), base.Ui32(e), base.Ui32(e|n)))
	if G&n == l {
		goto k
	}
j:
	Fn66496(m, 23992604)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = K + -1
	*I(p.Add(a, u(c))) = o
	q = 0
	L = 23992604
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(23992604), 4)))))
	O = i(base.AtomicRmwXchgU32(U(p.Add(a, base.AtomicEA(m, q, i(23992604), 4))), base.Ui32(N&2)))
	if !(u(O) < 8) {
		Fn66506(m, 23992604, 0)
		a = m.M
	}
	if o != 0 {
		goto d
	}
	Fn66476(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto d
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[j].(func(*base.Module, i))(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
f:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1<<3)), 14735792, 1))))
	if D&2 == 0 {
		goto b
	}
	goto c
a:
	return
g:
	f = c + 21
	goto h
}
