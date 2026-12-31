package p147

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p146"
	"sync/atomic"
	p "unsafe"
)

func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, aC, aD, aE, aF, X, c, e, Y, f, K, r, j, s, Z, h i
	var aa, ab, ac, ad, n, aG, L, N, t, w, aH, k, x, ae, o, aI i
	var aJ, aK, af, ag, ah, ai, aL, y, O, aM, aj, z, ak, al, am, an i
	var ao, A, g, ap, q, aq, aN, aO, ar, aP, aQ, as, C, P, aR, at i
	var aS, aT, au, aU, aV, aW, aX, aY, aZ, Q, R, D, l, av, T, aw i
	var a0, U, V, a1, a2, a3, ax, a4, a5, E, W, ay, a6, az, F, G i
	var a7, a8, aA, a9, J, ba, aB, bb i
	d = Fn1489(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if d == 0 {
		aB = 0
		goto i
	}
	aD = Fn9478(m, l3)
	a = m.M
	aE = Fn1491(m, d, aD+1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto j
	}
	X = 0
	c = l3
	e = X
	Y = X
b:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f < 0 {
		goto e
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+f<<1)), 0, 2))))
	if r&64 == 0 {
		goto r
	}
	j = c
	s = e
s:
	Z = j + 1
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 1, 1))))
	if h < 0 {
		t = Z
		w = h
		goto c
	}
	aa = 1
	if h == f {
		L = h
		N = aa
		goto k
	}
	ab = *I(p.Add(a, v(u(l0))+4))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(ab+h<<1)), 0, 2))))
	if ac&8 != 0 {
		L = h
		N = aa
		goto k
	}
	if ac&32 == 0 {
		t = Z
		w = h
		goto c
	}
	ad = j + 2
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 2, 1))))
	if n < 0 {
		t = ad
		w = n
		goto c
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+n<<1)), 0, 1))))
	if aG&8 == 0 {
		t = ad
		w = n
		goto c
	}
	L = n
	N = 2
k:
	c = j + N + base.B2i32(L == f)
	e = s
	goto b
j:
	Fn1490(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	return 0
i:
	return aB
a:
	return 0
d:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ba+e)), 0, 1))) = b(J)
	c = c + 2
	e = e + 1
	goto b
t:
	J = 8
	goto d
l:
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(a0)
	if ao != 0 {
		U = l
		goto m
	}
	if an == D {
		goto u
	}
	F = 738
	G = 102
f:
	Fn2571(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn2573(m, 528731, F, 23337)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aA = 0
	Fn2574(m, 14, G, aA, aA)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto j
g:
	R = Y
	D = Q
	l = g
	av = A
	T = ap
	aw = l1
	goto l
h:
	R = 58
	D = P
	l = C
	av = as
	T = g
	aw = A
	goto l
n:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aV = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aU+e)), 0, 1))) = b(aV)
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Fn3734(m, aW, 528731, 790)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, u(l2))) = aY
	Fn3734(m, d, 528731, 792)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aB = 1
	goto i
e:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aT+e)), 0, 1))) = b(f)
	au = 1
	c = c + au
	e = e + au
	goto b
r:
	if r&1024 == 0 {
		goto v
	}
	k = c
	x = e
w:
	ae = k + 1
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 1, 1))))
	if o < 0 {
		goto x
	}
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aI+o<<1)), 0, 1))))
	if aJ&8 != 0 {
		af = o
		goto o
	}
x:
	if o == f {
		goto y
	}
	ah = ae
	ai = o
z:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+x)), 0, 1))) = b(ai)
	k = ah
	x = x + 1
	goto w
c:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+s)), 0, 1))) = b(w)
	j = t
	s = s + 1
	goto s
v:
	if r&32 == 0 {
		goto A
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	O = base.I32_extend8_s(y)
	if O < 0 {
		goto B
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+y<<1)), 0, 1))))
	if aM&8 != 0 {
		goto n
	}
B:
	switch y + -110 {
	case 0:
		goto C
	case 1, 2, 3:
		goto D
	case 4:
		J = 13
		goto d
	default:
	}
	if y == 98 {
		goto t
	}
D:
	if O == 116 {
		goto E
	}
	aj = O
F:
	J = aj
	goto d
G:
	ah = k + 2
	ai = f
	goto z
o:
	if af == f {
		goto H
	}
	ag = ae
I:
	c = ag
	e = x
	goto b
y:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	if aK == f&255 {
		goto G
	}
	af = f
	goto o
H:
	ag = k + 2
	goto I
A:
	if r&8 != 0 {
		goto n
	}
	if f != 36 {
		goto e
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if ak == 0 {
		goto p
	}
	if z == 123 {
		goto p
	}
	if z != 40 {
		goto e
	}
p:
	if z != 123 {
		goto J
	}
	am = 125
K:
	an = am
	ao = 0
	A = c + 2
L:
	g = A
M:
	ap = 0
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q < ap {
		Q = q
		goto g
	}
	aq = K + q<<1
	aN = i(*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))))
	if aN&263 != 0 {
		goto N
	}
	if ak == 0 {
		goto q
	}
	aO = i(*B(p.Add(a, v(u(aq))+1)))
	if aO&16 == 0 {
		goto q
	}
N:
	g = g + 1
	goto M
C:
	J = 10
	goto d
E:
	aj = 9
	goto F
J:
	if z != 40 {
		al = 1
		an = 0
		ao = al
		A = c + al
		goto L
	}
	am = 41
	goto K
O:
	if q != 58 {
		Q = q
		goto g
	}
	ar = 58
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+1)), 0, 1))))
	if aP != ar {
		Q = ar
		goto g
	}
	aQ = 0
	*B(p.Add(a, u(g))) = b(aQ)
	as = g + 2
	C = as
P:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if P < 0 {
		goto h
	}
	aR = *I(p.Add(a, v(u(l0))+4))
	at = i(*H(p.Add(a, base.MemoryEA(m, v(u(aR+P<<1)), 0, 2))))
	if at&263 != 0 {
		goto Q
	}
	aS = *I(p.Add(a, v(u(l0))+12))
	if aS == 0 {
		goto h
	}
	if at&4096 == 0 {
		goto h
	}
Q:
	C = C + 1
	goto P
q:
	goto O
m:
	V = Fn1498(m, l0, aw, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if T == 0 {
		goto R
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(R)
R:
	*B(p.Add(a, u(l))) = b(D)
	if V != 0 {
		goto S
	}
	F = 758
	G = 104
	goto f
u:
	U = l + 1
	goto m
S:
	a2 = Fn9478(m, V)
	a = m.M
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ax = c - U + a2 + a3
	if !(u(ax) <= 65536) {
		F = 763
		G = 116
		goto f
	}
	a4 = Fn1493(m, d, ax)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		F = 767
		G = 524295
		goto f
	}
	E = e
	W = V
T:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if ay != 0 {
		a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(a6+E)), 0, 1))) = b(ay)
		az = 1
		E = E + az
		W = W + az
		goto T
	}
	*B(p.Add(a, u(l))) = b(D)
	c = U
	e = E
	Y = R
	goto b
}
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, f, o, b, c, q, r, s, t, w, x, y, g, z i
	var d, A, h, B, C, j, D, E, F, G, k, H, J i
	if l2 == 0 {
		return 1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e&2048 == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 522186, 391, 377833)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 189, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c&49648 == 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if q == 0 {
		goto b
	}
	if c == 256 {
		goto e
	}
	if c != 128 {
		goto f
	}
	r = Fn3060(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
b:
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
		goto c
	}
	if e&256 != 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	if A == 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	if h != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 522186, 422, 377833)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 189, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
f:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 522186, 412, 377833)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 189, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
e:
	t = Fn3061(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if k != 0 {
		goto h
	}
	return 0
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	F = m.T0[h].(func(*base.Module, i, i, i) i)(m, E, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
h:
	H = m.T0[k].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return H
}
func Fn2626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, b, E, F, G, s, H, K, L, N, O, P, t, Q i
	var w, R, S, d, f, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, e, ay, az, aA, x, aB, aC, aD, g, h, k, l i
	var aE, n, o, aF, q, aG, aH, aI, aJ, y, z, aK, aL, aM, aN, aO i
	var aP, A, aQ, aR, r i
	var aS, aT, aU, aV, aW, aX, B, aY, aZ j
	C = m.G0
	c = C - 160
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = Fn2634(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn2573(m, 522186, 1025, 300628)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	s = 0
	Fn2574(m, 6, 524294, s, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = s
d:
	m.G0 = c + 160
	return r
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	K = Fn2768(m, l2, l0, 792, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto h
	}
	N = *I(p.Add(a, u(b)))
	if N != -1 {
		goto i
	}
h:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn2573(m, 522186, 1033, 300628)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	t = 0
	Fn2574(m, 6, 786691, t, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	Fn2603(m, b)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		r = 0
		goto d
	}
b:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = l0
	w = Fn3507(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = w
	if w == 0 {
		goto c
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = S
	d = 0
	f = D
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch T {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	case 5:
		goto p
	case 6:
		goto q
	case 7:
		goto r
	case 8:
		goto s
	case 9:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14:
		goto y
	case 15:
		goto z
	default:
		e = d
	}
a:
	d = e
	f = f + 8
	goto j
k:
	switch d {
	case 0:
		goto A
	default:
	case 5, 6:
		goto f
	}
B:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Fn2573(m, 522186, 1129, 300628)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	x = 0
	Fn2574(m, 6, 193, x, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto c
z:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if aw != 0 {
		e = d
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+100)) = ax
	e = d
	goto a
x:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	if au != 0 {
		e = d
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+128)) = av
	e = d
	goto a
w:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	if as != 0 {
		e = d
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+124)) = at
	e = d
	goto a
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4)))
	if aq != 0 {
		e = d
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+120)) = ar
	e = d
	goto a
u:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if ao != 0 {
		e = d
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+116)) = ap
	e = d
	goto a
t:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	if am != 0 {
		e = d
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+112)) = an
	e = d
	goto a
s:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if ak != 0 {
		e = d
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+108)) = al
	e = d
	goto a
r:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if ai != 0 {
		e = d
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+104)) = aj
	e = d
	goto a
q:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	if ag != 0 {
		e = d
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+96)) = ah
	e = d + 1
	goto a
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if ae != 0 {
		e = d
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+92)) = af
	e = d
	goto a
y:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if ac != 0 {
		e = d
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+88)) = ad
	e = d + 1
	goto a
o:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if aa != 0 {
		e = d
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+84)) = ab
	e = d + 1
	goto a
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	if Y != 0 {
		e = d
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+80)) = Z
	e = d + 1
	goto a
m:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	if W != 0 {
		e = d
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+76)) = X
	e = d + 1
	goto a
l:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if U != 0 {
		e = d
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, v(u(b))+72)) = V
	e = d + 1
	goto a
f:
	if l2 == 0 {
		goto C
	}
	aC = Fn3937(m, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC == 0 {
		goto c
	}
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = l2
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4))) = g
	*I(p.Add(a, v(u(c))+152)) = g
	*I(p.Add(a, v(u(c))+148)) = g
	*I(p.Add(a, v(u(c))+144)) = g
	h = c + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(h))+8)) = c + 148
	*I(p.Add(a, v(u(h))+4)) = 2
	*I(p.Add(a, u(h))) = 359435
	k = c + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(k))+8)) = c + 144
	*I(p.Add(a, v(u(k))+4)) = 2
	*I(p.Add(a, u(k))) = 366773
	l = c + 28
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = aE
	n = c + 20
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = aS
	aT = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+52)) = aT
	o = c + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(o))+8)) = c + 156
	*I(p.Add(a, v(u(o))+4)) = 1
	*I(p.Add(a, u(o))) = 357103
	aF = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = aF
	aU = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aU
	aV = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+72)) = aV
	q = c + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(q))+8)) = c + 152
	*I(p.Add(a, v(u(q))+4)) = 1
	*I(p.Add(a, u(q))) = 79609
	aG = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = aG
	aW = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = aW
	aX = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+92)) = aX
	B = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = B
	aH = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = aH
	aY = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = aY
	aZ = *J(p.Add(a, v(u(c))+12))
	*J(p.Add(a, v(u(c))+112)) = aZ
	aI = Fn2912(m, b, c+32)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(c))+144))
	if y < 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(c))+148))
	if z < 0 {
		goto e
	}
	if aI < 1 {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = y
	*I(p.Add(a, v(u(b))+40)) = z
	aK = *I(p.Add(a, v(u(c))+156))
	if aK == 0 {
		goto D
	}
	aL = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = aL | 2
D:
	aM = *I(p.Add(a, v(u(c))+152))
	if aM == 0 {
		r = b
		goto d
	}
	aN = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = aN | 8
	r = b
	goto d
A:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	if ay != 0 {
		goto f
	}
	goto B
e:
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	Fn2573(m, 522186, 1138, 300628)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	A = 0
	Fn2574(m, 6, 225, A, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, q, r, s, g, t, c, w, x, e, j, h, y, z, A i
	var C, D, E, F, G, H, k, J, K, L, N, O, P, Q, R, S i
	var l, T, U, V, W, X, n, Y, Z, aa, f i
	_, _ = E, R
	o = m.G0
	d = o - 32
	m.G0 = d
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if q&8 == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 524202, 411, 377922)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 189, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
b:
	m.G0 = d + 32
	return f
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w != 128 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if x == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+20))
	if e == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if j != 0 {
		goto h
	}
	h = 9359917
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 76, 4)))
	if y != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 524202, 424, 377922)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
	*I(p.Add(a, u(d))) = C
	Fn2574(m, 6, 237, 174667, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	f = 0
	goto b
a:
	return 0
d:
	Z = Fn2615(m, l0, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
	goto b
e:
	Y = n & 254
	*B(p.Add(a, v(u(c))+84)) = b(Y)
	goto d
l:
	X = i(*B(p.Add(a, v(u(c))+84)))
	n = X
	goto e
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	if l&1 == 0 {
		n = l
		goto e
	}
	T = *I(p.Add(a, v(u(c))+64))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 128, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	goto k
h:
	h = j
	goto i
j:
	E = Fn2576(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+24))
	H = *I(p.Add(a, v(u(e))+76))
	k = m.T0[H].(func(*base.Module, i, i, i) i)(m, G, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < k {
		goto f
	}
	K = Fn2579(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 524202, 432, 377922)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h
	*I(p.Add(a, v(u(d))+16)) = P
	Fn2574(m, 6, 234, 174667, d+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	R = Fn2580(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = k
	goto b
}
func Fn3061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, q, r, s, g, t, c, w, x, e, j, h, y, z, A i
	var C, D, E, F, G, H, k, J, K, L, N, O, P, Q, R, S i
	var l, T, U, V, W, X, n, Y, Z, aa, f i
	_, _ = E, R
	o = m.G0
	d = o - 32
	m.G0 = d
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 13, 1))))
	if q&8 == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 524202, 457, 377777)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 189, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
b:
	m.G0 = d + 32
	return f
g:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if w != 256 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if x == 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+20))
	if e == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if j != 0 {
		goto h
	}
	h = 9359917
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 4)))
	if y != 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 524202, 470, 377777)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = h
	*I(p.Add(a, u(d))) = C
	Fn2574(m, 6, 237, 174640, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
k:
	f = 0
	goto b
a:
	return 0
d:
	Z = Fn2615(m, l0, l1, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
	goto b
e:
	Y = n & 254
	*B(p.Add(a, v(u(c))+84)) = b(Y)
	goto d
l:
	X = i(*B(p.Add(a, v(u(c))+84)))
	n = X
	goto e
c:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	if l&1 == 0 {
		n = l
		goto e
	}
	T = *I(p.Add(a, v(u(c))+64))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 128, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, c, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto l
	}
	goto k
h:
	h = j
	goto i
j:
	E = Fn2576(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(c))+24))
	H = *I(p.Add(a, v(u(e))+92))
	k = m.T0[H].(func(*base.Module, i, i, i) i)(m, G, l1, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 < k {
		goto f
	}
	K = Fn2579(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 524202, 478, 377777)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = h
	*I(p.Add(a, v(u(d))+16)) = P
	Fn2574(m, 6, 234, 174640, d+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
f:
	R = Fn2580(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = k
	goto b
}
func Fn4757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bc, bd, be, bf, ae, q, bg, bh, bi, bj, af, r, bk, bl, bm, bn j
	var ag, s, bo, bp, bq, br, ah, t, bs, bt, bu, bv, ai, w, d, aj j
	var x, e, ak, y, z, f, al, A, g, h, am, B, C, k, D, bw j
	var bx, by, an, E, bz, bA, ao, F, G, bB, ap, H, aq, ar, I, K j
	var as, L, N, bC, bD, bE, at, O, bF, au, P, bG, av, b, Q, l j
	var aw, R, ax, S, bH, ay, T, bI, bJ, az, U, bK, aA, c, V, n j
	var bL, aB, W, aC, X, bM, aD, Y, bN, bO, bP, aE, Z, aa, bQ, aF j
	var ab, aG, ac, o, aH, aI, ad j
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 8)))
	ae = *J(p.Add(a, v(u(l1))+48))
	q = bc ^ bd ^ be ^ bf ^ ae
	aJ = base.I32_wrap_i64(j(v(q) >> 32))
	bg = *J(p.Add(a, v(u(l1))+56))
	bh = *J(p.Add(a, v(u(l1))+16))
	bi = *J(p.Add(a, v(u(l1))+136))
	bj = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	af = *J(p.Add(a, v(u(l1))+96))
	r = bg ^ bh ^ bi ^ bj ^ af
	aK = base.I32_wrap_i64(j(v(r) >> 32))
	bk = *J(p.Add(a, v(u(l1))+64))
	bl = *J(p.Add(a, v(u(l1))+24))
	bm = *J(p.Add(a, v(u(l1))+104))
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 184, 8)))
	ag = *J(p.Add(a, v(u(l1))+144))
	s = bk ^ bl ^ bm ^ bn ^ ag
	aL = base.I32_wrap_i64(j(v(s) >> 32))
	bo = *J(p.Add(a, v(u(l1))+72))
	bp = *J(p.Add(a, v(u(l1))+32))
	bq = *J(p.Add(a, v(u(l1))+112))
	br = *J(p.Add(a, v(u(l1))+152))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 8)))
	t = bo ^ bp ^ bq ^ br ^ ah
	aM = base.I32_wrap_i64(j(v(t) >> 32))
	bs = *J(p.Add(a, v(u(l1))+40))
	bt = *J(p.Add(a, v(u(l1))+80))
	bu = *J(p.Add(a, v(u(l1))+120))
	bv = *J(p.Add(a, v(u(l1))+160))
	ai = *J(p.Add(a, u(l1)))
	w = bs ^ bt ^ bu ^ bv ^ ai
	aN = base.I32_wrap_i64(j(v(w) >> 32))
	d = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(s), i(0)))<<32 | base.I64_extend_i32_u(aL<<1|i(u(aL)>>31)) ^ q
	aj = d ^ af
	aO = base.I32_wrap_i64(j(v(aj) >> 32))
	x = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aj), i(21)))<<32 | base.I64_extend_i32_u(aO<<22|i(u(aO)>>10))
	e = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(r), i(0)))<<32 | base.I64_extend_i32_u(aK<<1|i(u(aK)>>31)) ^ w
	ak = e ^ ae
	y = 32
	aP = 22
	z = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(ak)>>(uint(y)%64))), aP))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ak), aP))
	f = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t), i(0)))<<32 | base.I64_extend_i32_u(aM<<1|i(u(aM)>>31)) ^ r
	al = f ^ ag
	aQ = base.I32_wrap_i64(j(v(al) >> (uint(y) % 64)))
	A = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(al), i(10)))<<32 | base.I64_extend_i32_u(aQ<<11|i(u(aQ)>>21))
	g = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = z ^ A&(x^g)
	h = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w), i(0)))<<32 | base.I64_extend_i32_u(aN<<1|i(u(aN)>>31)) ^ s
	am = ah ^ h
	B = 32
	aR = 7
	C = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(am)>>(uint(B)%64))), aR))<<(uint(B)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(am), aR))
	k = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(q), i(0)))<<32 | base.I64_extend_i32_u(aJ<<1|i(u(aJ)>>31)) ^ t
	D = ai ^ k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = C ^ z&(D^g)
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l2<<3)), 9589056, 8)))
	*J(p.Add(a, u(l0))) = bw ^ x&(z^g) ^ D
	*J(p.Add(a, v(u(l0))+16)) = x ^ C&(A^g)
	*J(p.Add(a, v(u(l0))+24)) = D&(C^g) ^ A
	bx = *J(p.Add(a, v(u(l1))+24))
	by = *J(p.Add(a, v(u(l1))+80))
	an = by ^ k
	aS = base.I32_wrap_i64(j(v(an) >> (uint(B) % 64)))
	E = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(an), i(1)))<<32 | base.I64_extend_i32_u(aS<<2|i(u(aS)>>30))
	bz = *J(p.Add(a, v(u(l1))+176))
	bA = *J(p.Add(a, v(u(l1))+72))
	ao = bA ^ h
	F = 32
	aT = 10
	G = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(ao)>>(uint(F)%64))), aT))<<(uint(F)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ao), aT))
	bB = *J(p.Add(a, v(u(l1))+128))
	ap = bB ^ e
	aU = base.I32_wrap_i64(j(v(ap) >> (uint(F) % 64)))
	H = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ap), i(22)))<<32 | base.I64_extend_i32_u(aU<<23|i(u(aU)>>9))
	aq = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = G ^ H&(E^aq)
	ar = bx ^ f
	I = 32
	aV = 14
	K = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(ar)>>(uint(I)%64))), aV))<<(uint(I)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ar), aV))
	as = bz ^ d
	aW = base.I32_wrap_i64(j(v(as) >> (uint(I) % 64)))
	L = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(as), i(30)))<<32 | base.I64_extend_i32_u(aW<<31|i(u(aW)>>1))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = G&(K^aq) ^ L
	N = -1
	*J(p.Add(a, v(u(l0))+56)) = E ^ L&(H^N)
	*J(p.Add(a, v(u(l0))+40)) = E&(G^N) ^ K
	*J(p.Add(a, v(u(l0))+64)) = H ^ K&(L^N)
	bC = *J(p.Add(a, v(u(l1))+152))
	bD = *J(p.Add(a, v(u(l1))+160))
	bE = *J(p.Add(a, v(u(l1))+8))
	at = bE ^ e
	aX = base.I32_wrap_i64(j(v(at) >> 32))
	O = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(at), i(0)))<<32 | base.I64_extend_i32_u(aX<<1|i(u(aX)>>31))
	bF = *J(p.Add(a, v(u(l1))+104))
	au = bF ^ f
	aY = base.I32_wrap_i64(j(v(au) >> 32))
	P = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(au), i(12)))<<32 | base.I64_extend_i32_u(aY<<13|i(u(aY)>>19))
	bG = *J(p.Add(a, v(u(l1))+56))
	av = bG ^ d
	b = 32
	aZ = 3
	Q = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(av)>>(uint(b)%64))), aZ))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(av), aZ))
	l = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = O ^ P&(Q^l)
	aw = bD ^ k
	a0 = 9
	R = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aw)>>(uint(b)%64))), a0))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aw), a0))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = R ^ Q&(O^l)
	ax = bC ^ h
	a1 = 4
	S = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(ax)>>(uint(b)%64))), a1))<<(uint(b)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ax), a1))
	*J(p.Add(a, v(u(l0))+88)) = S&(P^l) ^ Q
	*J(p.Add(a, v(u(l0))+104)) = O&(R^l) ^ S
	*J(p.Add(a, v(u(l0))+96)) = R&(S^l) ^ P
	bH = *J(p.Add(a, v(u(l1))+32))
	ay = bH ^ h
	a2 = base.I32_wrap_i64(j(v(ay) >> (uint(b) % 64)))
	T = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ay), i(13)))<<32 | base.I64_extend_i32_u(a2<<14|i(u(a2)>>18))
	bI = *J(p.Add(a, v(u(l1))+184))
	bJ = *J(p.Add(a, v(u(l1))+136))
	az = bJ ^ d
	a3 = base.I32_wrap_i64(j(v(az) >> 32))
	U = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(az), i(7)))<<32 | base.I64_extend_i32_u(a3<<8|i(u(a3)>>24))
	bK = *J(p.Add(a, v(u(l1))+88))
	aA = bK ^ e
	c = 32
	a4 = 5
	V = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aA)>>(uint(c)%64))), a4))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aA), a4))
	n = -1
	bL = *J(p.Add(a, v(u(l1))+40))
	aB = bL ^ k
	a5 = 18
	W = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aB)>>(uint(c)%64))), a5))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aB), a5))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = U&(V^n) ^ W
	*J(p.Add(a, v(u(l0))+120)) = T ^ V&(W^n)
	aC = bI ^ f
	a6 = 28
	X = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aC)>>(uint(c)%64))), a6))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aC), a6))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = X ^ W&(T^n)
	*J(p.Add(a, v(u(l0))+136)) = X&(U^n) ^ V
	*J(p.Add(a, v(u(l0))+144)) = T&(X^n) ^ U
	bM = *J(p.Add(a, v(u(l1))+64))
	aD = bM ^ f
	a7 = base.I32_wrap_i64(j(v(aD) >> (uint(c) % 64)))
	Y = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aD), i(27)))<<32 | base.I64_extend_i32_u(a7<<28|i(u(a7)>>4))
	bN = *J(p.Add(a, v(u(l1))+120))
	bO = *J(p.Add(a, v(u(l1))+168))
	bP = *J(p.Add(a, v(u(l1))+16))
	aE = bP ^ d
	Z = 32
	a8 = 31
	aa = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aE)>>(uint(Z)%64))), a8))<<(uint(Z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aE), a8))
	bQ = *J(p.Add(a, v(u(l1))+112))
	aF = bQ ^ h
	a9 = base.I32_wrap_i64(j(v(aF) >> (uint(Z) % 64)))
	ab = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aF), i(19)))<<32 | base.I64_extend_i32_u(a9<<20|i(u(a9)>>12))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = aa ^ ab&(Y^-1)
	aG = bN ^ k
	ba = base.I32_wrap_i64(j(v(aG) >> 32))
	ac = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aG), i(20)))<<32 | base.I64_extend_i32_u(ba<<21|i(u(ba)>>11))
	o = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8))) = Y ^ ac&(ab^o)
	aH = bO ^ e
	aI = 32
	bb = 1
	ad = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(j(v(aH)>>(uint(aI)%64))), bb))<<(uint(aI)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(aH), bb))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = ad ^ Y&(aa^o)
	*J(p.Add(a, v(u(l0))+176)) = ab ^ ad&(ac^o)
	*J(p.Add(a, v(u(l0))+184)) = aa&(ad^o) ^ ac
	return
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, x, b, y, z, A, B, C, D, E, r, F, G, f, H, J i
	var K, L, g, N, O, P, Q, h, R, S, T, U, V, W, s, X i
	var Y, Z, aa, ab, ac, ad, t, j, ae, af, ag, w, ah, ai, aj, ak i
	var al, am, an, ao, k, l, ap, aq, ar, as, at, au, av, aw, ax, ay i
	var e, n, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, o, aL i
	var aM, aN, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, c i
	d = 0
	x = m.G0
	b = x - 416
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	z = Fn4148(m, b+256, 80, y, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 1 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 244, 4))) = 9359917
	*I(p.Add(a, v(u(b))+240)) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4))) = b + 256
	B = Fn1302(m, l2, 1562101, b+240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 1 {
		c = d
		goto b
	}
	*I(p.Add(a, v(u(b))+228)) = 9359917
	*I(p.Add(a, v(u(b))+224)) = l3
	D = Fn1302(m, l2, 9324500, b+224)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 1 {
		c = d
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, v(u(b))+220)) = G
	*I(p.Add(a, v(u(b))+216)) = F
	*I(p.Add(a, v(u(b))+212)) = 9359917
	f = l3 + 4
	*I(p.Add(a, v(u(b))+208)) = f
	H = Fn1302(m, l2, 172102, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H < 1 {
		c = d
		goto b
	}
	K = Fn1278(m, l2, 9359889)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K < 1 {
		c = d
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if g == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(b))+204)) = O
	*I(p.Add(a, v(u(b))+200)) = N
	*I(p.Add(a, v(u(b))+196)) = 9359917
	*I(p.Add(a, v(u(b))+192)) = l3
	P = Fn1302(m, l2, 1561172, b+192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 1 {
		c = d
		goto b
	}
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if h == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, v(u(b))+188)) = S
	*I(p.Add(a, v(u(b))+184)) = R
	*I(p.Add(a, v(u(b))+180)) = 9359917
	*I(p.Add(a, v(u(b))+176)) = l3
	T = Fn1302(m, l2, 1561127, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 1 {
		c = d
		goto b
	}
e:
	*I(p.Add(a, v(u(b))+164)) = 9359917
	*I(p.Add(a, v(u(b))+160)) = l3
	V = Fn1302(m, l2, 9325768, b+160)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V < 1 {
		c = d
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = Fn4148(m, b+336, 80, X, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 1 {
		goto c
	}
	*I(p.Add(a, v(u(b))+148)) = 9359917
	*I(p.Add(a, v(u(b))+144)) = f
	*I(p.Add(a, v(u(b))+152)) = b + 336
	aa = Fn1302(m, l2, 1562120, b+144)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa < 1 {
		goto c
	}
	*I(p.Add(a, v(u(b))+132)) = 9359917
	*I(p.Add(a, v(u(b))+128)) = f
	ac = Fn1302(m, l2, 9324512, b+128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 1 {
		goto c
	}
	t = l3 + 8
	j = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	switch ae {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = 0
	}
b:
	m.G0 = b + 416
	return c
a:
	return 0
c:
	c = 0
	goto b
g:
	*I(p.Add(a, v(u(b))+116)) = 9359917
	*I(p.Add(a, v(u(b))+112)) = t
	an = Fn1302(m, l2, 9325217, b+112)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 1 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, v(u(b))+100)) = 9359917
	l = l3 + 12
	*I(p.Add(a, v(u(b))+96)) = l
	ap = Fn1302(m, l2, 9324852, b+96)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 1 {
		goto c
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = Fn5323(m, l2, ar, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as < 1 {
		goto c
	}
	au = Fn1278(m, l2, 9359890)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au < 1 {
		goto c
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if aw == 0 {
		goto h
	}
	*I(p.Add(a, v(u(b))+84)) = 9359917
	*I(p.Add(a, v(u(b))+80)) = l
	ax = Fn1302(m, l2, 9325383, b+80)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 1 {
		goto c
	}
	e = *I(p.Add(a, v(u(k))+4))
	*I(p.Add(a, v(u(b))+68)) = 9359917
	n = l3 + 16
	*I(p.Add(a, v(u(b))+64)) = n
	az = Fn1302(m, l2, 1541293, b+64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 1 {
		goto c
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aD = Fn1106(m, l2, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 1 {
		goto c
	}
	aF = Fn1278(m, l2, 9359890)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 1 {
		goto c
	}
	aH = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	if aI == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+52)) = 9359917
	*I(p.Add(a, v(u(b))+48)) = n
	aJ = Fn1302(m, l2, 1539675, b+48)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 1 {
		goto c
	}
	o = 0
	aL = *I(p.Add(a, u(e)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	aN = Fn5578(m, l2, o, aM, l3+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 1 {
		c = o
		goto b
	}
	aP = Fn1278(m, l2, 9359890)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP < 1 {
		c = o
		goto b
	}
i:
	*I(p.Add(a, v(u(b))+36)) = 9359917
	*I(p.Add(a, v(u(b))+32)) = n
	aR = Fn1302(m, l2, 1543391, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR < 1 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if q == 0 {
		goto c
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	aU = *I(p.Add(a, u(q)))
	aV = Fn5324(m, l2, aT, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV < 1 {
		c = 0
		goto b
	}
h:
	c = 1
	goto b
f:
	*I(p.Add(a, v(u(b))+20)) = 9359917
	*I(p.Add(a, v(u(b))+16)) = t
	af = Fn1302(m, l2, 1537638, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 1 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	*I(p.Add(a, v(u(b))+4)) = ai
	*I(p.Add(a, u(b))) = ah
	aj = Fn1302(m, l2, 172435, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 1 {
		c = 0
		goto b
	}
	al = Fn1278(m, l2, 9359890)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = base.B2i32(0 < al)
	goto b
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, ao, ap, aq, ar, as, w, at, q, H, K, L, au, av, aw i
	var x, ax, ay, az, aA, N, aB, aC, y, aD, z, O, aE, r, P, Q i
	var R, S, A, aF, T, U, V, B, W, X, aG, aH, n, o, Y, aI i
	var aJ, aK, Z, s, aL, aM, aN, aa, ab, aO, ac, g, aP, aQ, h, aR i
	var ad, C, t, k, l, ae, af, ag, c, aS, D, aT, aU, aV, aW, aX i
	var aY, ah, aZ, a0, ai, a1, a2, a3, a4, a5, E, a6, a7, a8, a9, ba i
	var bb, bc, aj, e, f, bd, F, G, be, ak, al, bf, d i
	var am, bg, bh, bi, bj j
	an = m.G0
	b = an - 96
	m.G0 = b
	ao = Fn6964(m, l0, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		d = 0
		goto b
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if aq != 0 {
		goto m
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 528754, 422, 368692)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 132, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = w
b:
	m.G0 = b + 96
	return d
a:
	return 0
m:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4)))
	H = *I(p.Add(a, v(u(l0))+4))
	if H == 0 {
		goto n
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = Fn3078(m, K, 1005045)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L == 0 {
		goto o
	}
	if q != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 528754, 439, 368692)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 129, x, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = x
	goto b
h:
	Fn3067(m, ak)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = al
	goto b
e:
	Fn3737(m, b, 64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ak = F
	al = G
	goto h
c:
	if g == 0 {
		F = e
		G = f
		goto e
	}
	Fn3736(m, g, o, 528754, 301)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ak = e
	al = f
	goto h
i:
	e = 0
	f = aj
	goto c
j:
	aj = 0
	goto i
f:
	e = c
	f = 1
	goto c
n:
	if q != 0 {
		goto q
	}
	Fn2571(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn2573(m, 528754, 473, 368692)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 57, 129, E, E)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = E
	goto b
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if R == 0 {
		goto r
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if S != 0 {
		U = R
		V = S
		goto s
	}
r:
	A = Fn3731(m, r, 528754, 459)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = A
	T = 0
	if A == T {
		d = T
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = r
	U = A
	V = r
s:
	B = 0
	if u(l2+-1073741825) < 3221225472 {
		d = B
		goto b
	}
	W = *I(p.Add(a, v(u(l0))+24))
	if 1073741824 < u(W) {
		d = B
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+32))
	if 1073741824 < u(X) {
		d = B
		goto b
	}
	aG = *I(p.Add(a, v(u(l0))+28))
	aH = *I(p.Add(a, v(u(l0))+20))
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = o
	Y = 0
	if L != 0 {
		g = Y
		goto g
	}
	*I(p.Add(a, v(u(b))+16)) = -1
	*I(p.Add(a, v(u(b))+12)) = P
	*I(p.Add(a, v(u(b))+8)) = Q
	*I(p.Add(a, v(u(b))+4)) = 5
	*I(p.Add(a, u(b))) = 299278
	am = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = am
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 4))) = aI
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = bg
	bh = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+20)) = bh
	aJ = Fn3076(m, n, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto d
	}
	if o != 0 {
		goto t
	}
	*I(p.Add(a, v(u(b))+92)) = l2
l:
	s = b + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(s))+8)) = b + 92
	*I(p.Add(a, v(u(s))+4)) = 2
	*I(p.Add(a, u(s))) = 366773
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aL
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = bi
	bj = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, u(b))) = bj
	aM = Fn3076(m, n, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM < 1 {
		goto d
	}
	aa = *I(p.Add(a, v(u(b))+92))
	if u(aa) < 65 {
		g = 0
		goto g
	}
	ab = Fn3731(m, aa, 528754, 222)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		g = ab
		goto g
	}
d:
	ac = 0
	F = ac
	G = ac
	goto e
p:
	z = 0
	O = Fn2821(m, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if O < 1 {
		d = z
		goto b
	}
	r = O
	P = z
	Q = z
	goto k
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ay == 0 {
		goto u
	}
	az = Fn3078(m, K, 1035486)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto v
	}
	N = 132
w:
	r = N
	P = 3
	Q = 9656880
	goto k
u:
	Fn2571(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn2573(m, 528754, 454, 368692)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 137, y, y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = y
	goto b
v:
	N = 164
	goto w
g:
	aP = Fn3072(m, n, U, V, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		aj = Y
		goto i
	}
	h = Fn3070(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	if g != 0 {
		goto x
	}
	ad = 0
	if 64 < u(h) {
		F = ad
		G = ad
		goto e
	}
x:
	if g != 0 {
		goto y
	}
	C = b
z:
	t = l1
	k = l2
	l = 1
A:
	ae = 24
	af = 65280
	ag = 8
	*I(p.Add(a, v(u(b))+72)) = l<<(uint(ae)%32) | l&af<<(uint(ag)%32) | (i(u(l)>>(uint(ag)%32))&af | i(u(l)>>(uint(ae)%32)))
	c = Fn3068(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	D = 0
	aT = Fn3073(m, c, b+72, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		e = c
		f = D
		goto c
	}
	aV = Fn3073(m, c, aH, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		e = c
		f = D
		goto c
	}
	aX = Fn3073(m, c, aG, X)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		e = c
		f = D
		goto c
	}
	if u(k) < u(h) {
		goto B
	}
	ah = 0
	aZ = Fn3074(m, c, t, ah, k)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		e = c
		f = ah
		goto c
	}
	if k != h {
		goto C
	}
	goto f
t:
	if o == l2 {
		goto l
	}
	Z = base.I32_rotl(o+-20, i(30))
	if 11 < u(Z) {
		goto d
	}
	if i(1)<<(uint(Z)%32)&2189 == 0 {
		goto d
	}
	goto l
y:
	C = g
	goto z
C:
	Fn3067(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	t = t + h
	k = k - h
	l = l + 1
	goto A
B:
	ai = 0
	a1 = Fn3074(m, c, C, ai, h)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		e = c
		f = ai
		goto c
	}
	if k == 0 {
		goto f
	}
	base.MemoryCopy(m, t, C, k)
	goto f
q:
	a7 = *I(p.Add(a, v(u(l0))+20))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	bb = Fn6965(m, q, a7, a8, a9, ba, 0, l1, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto b
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d u
	a := m.M
	var ap, bf, c, aq, bg, bh, bi, bj, bk, bl, o, bm, O, bn, bo, e i
	var ar, bp, bq, q, as, br, bs, bt, bu, at, bv, bw, bx, by, bz, au i
	var bA, av, P, bB, bC, Q, bD, bE, y, aw, bF, ax, n, k, bG, bH i
	var ay, bI, az, bJ, bK, bL, bM, bN, bO, bP, g, aA, bQ, bR, bS, bT i
	var z, aB, aC, R, aD, S, aE, aF, aG, r, bU, A, bV, h, aH, bW i
	var bX, bY, bZ, C, aI, aJ, T, aK, V, aL, aM, aN, s, b0, D, l i
	var b1, aO, W, X, E, b2, b3, b4, f, aP, b5, b6, t, aQ, b7, b8 i
	var b9, ca, aR, cb, cc, cd, ce, cf, cg, ch, aS, ci, cj, ck, aT, cl i
	var Y, cm, cn, co, cp, F, aU, cq, aV, Z, G, cr, cs, aW, ct, cu i
	var w, cv, x, aX, cw, cx, cy, cz, aY, cA, cB, cC, cD, cE, aa, cF i
	var cG, ab, cH, cI, ac, cJ, ad, aZ, ae, cK, cL, af, cM, a0, cN, cO i
	var H, a1, cP, a2, cQ, ag, cR, a3, cS, a4, a5, cT, cU, K, a6, cV i
	var a7, L, cW, ah, cX, cY, ai, a8, cZ, c0, aj, ak, a9, c1, c2, N i
	var ba, c3, c4, al, bb, am, bc, c5, c6, an, bd, ao, be j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bq, bs, bu, bw, bG, bO, b6, b8, ca, cc, cv, cx, cz, cB, cK, cM
	_ = cN
	ap = 0
	bf = m.G0
	c = bf - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = ap
	ba = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ba
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ba
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if bg&15 == ap {
		goto j
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bi = m.G1
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi+376)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	if bh&2147483647 == bk {
		goto j
	}
	N = 63
b:
	m.G0 = c + 32
	return N
j:
	if l2 == 0 {
		goto u
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if !(u(bl) <= 999999999) {
		N = 28
		goto b
	}
u:
	Fn9571(m)
	a = m.M
	o = *I(p.Add(a, u(l0)))
	if o == 0 {
		goto v
	}
	bm = *I(p.Add(a, v(u(l0))+8))
w:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	O = *I(p.Add(a, v(u(l0))+12))
	bn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), base.Ui32(O), base.Ui32(O+1)))
	if O != bn {
		goto w
	}
	n = l0 + 8
	k = bm
k:
	bG = Fn9550(m, l1)
	a = m.M
	bH = 2
	ay = c + 4
	bI = m.G1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bI+376)), 0, 4)))
	if ay == 0 {
		goto x
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 36, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = bJ
x:
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 36, 1))) = b(bH)
	bK = *I(p.Add(a, v(u(c))+4))
	if bK == 1 {
		bL = 1
		bM = m.G1
		bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM+376)), 0, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(bN)), 36, 1))) = b(bL)
	}
	bO = base.B2i32(o == 0)
	bP = m.G0
	g = bP - 16
	m.G0 = g
	if l2 != 0 {
		goto y
	}
	bc = -1
z:
	R = 0
	if o == 0 {
		goto A
	}
	aD = R
B:
	S = Fn9367(m, n, aD, k, bc)
	a = m.M
	aE = R - S
	if S&-17 != -27 {
		goto C
	}
	aF = aE
D:
	if S != -73 {
		goto E
	}
	aG = aE
F:
	r = aG
c:
	m.G0 = g + 16
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bU != k {
		D = r
		goto l
	}
	A = r
G:
	if A == 27 {
		goto H
	}
	if A != 0 {
		D = A
		goto l
	}
H:
	bV = m.G0
	h = bV - 16
	m.G0 = h
	if l2 != 0 {
		goto I
	}
	be = -1
J:
	T = 0
	if o == 0 {
		goto K
	}
	aK = T
L:
	V = Fn9367(m, n, aK, k, be)
	a = m.M
	aL = T - V
	if V&-17 != -27 {
		goto M
	}
	aM = aL
N:
	if V != -73 {
		goto O
	}
	aN = aL
P:
	s = aN
d:
	m.G0 = h + 16
	b0 = *I(p.Add(a, u(n)))
	if b0 == k {
		A = s
		goto G
	}
	D = s
l:
	if D == 27 {
		goto Q
	}
	l = D
R:
	if o == 0 {
		goto S
	}
	if l != 11 {
		W = l
		goto T
	}
	b1 = *I(p.Add(a, v(u(l0))+8))
	if b1 == k {
		goto U
	}
	aO = 0
V:
	W = aO
T:
	X = l0 + 12
W:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	b2 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4))), base.Ui32(E), base.Ui32(E+-1)))
	if E != b2 {
		goto W
	}
	if E != -2147483647 {
		L = W
		goto a
	}
	a4 = X
	a5 = W
X:
	cT = 0
	cU = m.G0
	K = cU - 16
	m.G0 = K
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 15, 1))) = b(cT)
	a6 = 1
Y:
	cV = Fn9158(m, a4, K+15)
	a = m.M
	if cV != 0 {
		goto m
	}
	a7 = a6 + -1
	if a7 == 0 {
		goto m
	}
	a6 = a7
	goto Y
v:
	bo = 32
	e = l0 + bo
	ar = 0
	bp = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(ar), base.Ui32(i(1))))
	if bp == ar {
		goto Z
	}
	bq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1)), base.Ui32(i(2))))
aa:
	q = 2
	as = -100
ab:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if br != q {
		goto e
	}
	bs = base.AtomicFence(m)
	bt = *I(p.Add(a, u(e)))
	if bt != q {
		goto e
	}
	bu = base.AtomicFence(m)
	at = as + 2
	if at != 0 {
		as = at
		goto ab
	}
	bv = *I(p.Add(a, u(e)))
	if bv != q {
		goto e
	}
ac:
	bw = Fn9367(m, e, 0, q, -1)
	a = m.M
	bx = *I(p.Add(a, u(e)))
	if bx == q {
		goto ac
	}
e:
	by = 0
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(by), base.Ui32(i(2))))
	if bz != 0 {
		goto aa
	}
Z:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 2
	*I(p.Add(a, v(u(c))+16)) = 0
	au = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = c + 8
	*I(p.Add(a, v(u(c))+12)) = au
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if bA != 0 {
		goto ad
	}
	*I(p.Add(a, v(u(l0))+20)) = c + 8
ae:
	av = c + 20
af:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	bB = 0
	bC = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(P), base.Ui32(bB)))
	if P != bC {
		goto af
	}
	Q = 2
	if P != Q {
		n = av
		k = Q
		goto k
	}
	bD = 0
	bE = m.G0
	y = bE - 16
	m.G0 = y
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 15, 1))) = b(bD)
	aw = 1
ag:
	bF = Fn9158(m, e, y+15)
	a = m.M
	if bF != 0 {
		goto n
	}
	ax = aw + -1
	if ax == 0 {
		goto n
	}
	aw = ax
	goto ag
ad:
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4))) = c + 8
	goto ae
ah:
	n = av
	k = Q
	goto k
n:
	m.G0 = y + 16
	goto ah
y:
	aA = 28
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 999999999 < u(bQ) {
		r = aA
		goto c
	}
	bR = Fn9092(m, aq, g)
	a = m.M
	if bR != 0 {
		r = aA
		goto c
	}
	c3 = *J(p.Add(a, u(l2)))
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	al = c3 - c4
	*J(p.Add(a, u(g))) = al
	bS = *I(p.Add(a, v(u(l2))+8))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	z = bS - bT
	*I(p.Add(a, v(u(g))+8)) = z
	if -1 < z {
		aC = z
		am = al
		goto ai
	}
	aB = z + 1000000000
	*I(p.Add(a, v(u(g))+8)) = aB
	bb = al + -1
	*J(p.Add(a, u(g))) = bb
	aC = aB
	am = bb
ai:
	if !(0 <= am) {
		r = 73
		goto c
	}
	bc = am*1000000000 + base.I64_extend_i32_s(aC)
	goto z
A:
	aD = 128
	goto B
C:
	aF = R
	goto D
E:
	aG = aF
	goto F
I:
	aH = 28
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if 999999999 < u(bW) {
		s = aH
		goto d
	}
	bX = Fn9092(m, aq, h)
	a = m.M
	if bX != 0 {
		s = aH
		goto d
	}
	c5 = *J(p.Add(a, u(l2)))
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	an = c5 - c6
	*J(p.Add(a, u(h))) = an
	bY = *I(p.Add(a, v(u(l2))+8))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	C = bY - bZ
	*I(p.Add(a, v(u(h))+8)) = C
	if -1 < C {
		aJ = C
		ao = an
		goto aj
	}
	aI = C + 1000000000
	*I(p.Add(a, v(u(h))+8)) = aI
	bd = an + -1
	*J(p.Add(a, u(h))) = bd
	aJ = aI
	ao = bd
aj:
	if !(0 <= ao) {
		s = 73
		goto d
	}
	be = ao*1000000000 + base.I64_extend_i32_s(aJ)
	goto J
K:
	aK = 128
	goto L
M:
	aM = T
	goto N
O:
	aN = aM
	goto P
Q:
	l = 0
	goto R
o:
	if 2 < u(ak) {
		goto ak
	}
	c1 = m.G1
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(c1+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c2)), 36, 1))) = b(ak)
ak:
	N = a9
	goto b
a:
	cW = i(*B(p.Add(a, u(l1))))
	if cW&15 != 0 {
		goto al
	}
	ah = 0
	cX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(ah), base.Ui32(i(10))))
	if cX == ah {
		ai = ah
		goto am
	}
al:
	cY = Fn9547(m, l1, 0)
	a = m.M
	ai = cY
am:
	a8 = *I(p.Add(a, v(u(c))+4))
	if 2 < u(a8) {
		goto an
	}
	cZ = m.G1
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(cZ+376)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 36, 1))) = b(a8)
an:
	if ai != 0 {
		goto ao
	}
	aj = L
ap:
	if aj != 11 {
		N = aj
		goto b
	}
	Fn9571(m)
	a = m.M
	ak = 1
	a9 = 11
	goto o
S:
	b3 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4))), base.Ui32(i(0)), base.Ui32(i(2))))
	if b3 != 0 {
		goto aq
	}
	b4 = 32
	f = l0 + b4
	aP = 0
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4))), base.Ui32(aP), base.Ui32(i(1))))
	if b5 == aP {
		goto ar
	}
	b6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(i(1)), base.Ui32(i(2))))
as:
	t = 2
	aQ = -100
at:
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b7 != t {
		goto f
	}
	b8 = base.AtomicFence(m)
	b9 = *I(p.Add(a, u(f)))
	if b9 != t {
		goto f
	}
	ca = base.AtomicFence(m)
	aR = aQ + 2
	if aR != 0 {
		aQ = aR
		goto at
	}
	cb = *I(p.Add(a, u(f)))
	if cb != t {
		goto f
	}
au:
	cc = Fn9367(m, f, 0, t, -1)
	a = m.M
	cd = *I(p.Add(a, u(f)))
	if cd == t {
		goto au
	}
f:
	ce = 0
	cf = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(ce), base.Ui32(i(2))))
	if cf != 0 {
		goto as
	}
ar:
	cg = *I(p.Add(a, v(u(l0))+4))
	if cg != c+8 {
		goto av
	}
	ch = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+4)) = ch
p:
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if cj != c+8 {
		goto aw
	}
	ck = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+20)) = ck
g:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cm = 0
	cn = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(Y), base.Ui32(cm)))
	if Y != cn {
		goto g
	}
	if Y != 2 {
		goto q
	}
	co = 0
	cp = m.G0
	F = cp - 16
	m.G0 = F
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 15, 1))) = b(co)
	aU = 1
ax:
	cq = Fn9158(m, f, F+15)
	a = m.M
	if cq != 0 {
		goto r
	}
	aV = aU + -1
	if aV == 0 {
		goto r
	}
	aU = aV
	goto ax
U:
	aO = 11
	goto V
aq:
	aW = 0
	ct = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(aW), base.Ui32(i(1))))
	if ct == aW {
		goto ay
	}
	cu = 20
	w = c + cu
	cv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(i(1)), base.Ui32(i(2))))
az:
	x = 2
	aX = -100
aA:
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if cw != x {
		goto h
	}
	cx = base.AtomicFence(m)
	cy = *I(p.Add(a, u(w)))
	if cy != x {
		goto h
	}
	cz = base.AtomicFence(m)
	aY = aX + 2
	if aY != 0 {
		aX = aY
		goto aA
	}
	cA = *I(p.Add(a, u(w)))
	if cA != x {
		goto h
	}
aB:
	cB = Fn9367(m, w, 0, x, -1)
	a = m.M
	cC = *I(p.Add(a, u(w)))
	if cC == x {
		goto aB
	}
h:
	cD = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), base.Ui32(i(0)), base.Ui32(i(2))))
	if cD != 0 {
		goto az
	}
ay:
	cE = i(*B(p.Add(a, u(l1))))
	if cE&15 != 0 {
		goto aC
	}
	aa = 0
	cF = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(aa), base.Ui32(i(10))))
	if cF == aa {
		ab = aa
		goto aD
	}
aC:
	cG = Fn9547(m, l1, 0)
	a = m.M
	ab = cG
aD:
	cH = *I(p.Add(a, v(u(c))+12))
	if cH != 0 {
		goto s
	}
	cI = i(*B(p.Add(a, u(l1))))
	if cI&8 != 0 {
		goto s
	}
aE:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	cJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(ac), base.Ui32(ac+1)))
	if ac != cJ {
		goto aE
	}
s:
	if ab != 0 {
		goto aF
	}
	ad = l
aG:
	aZ = *I(p.Add(a, v(u(c))+8))
	if aZ == 0 {
		goto aH
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if ae < 1 {
		af = aZ
		goto aI
	}
	cK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(ae), base.Ui32(ae|-2147483648)))
	cL = *I(p.Add(a, v(u(c))+8))
	af = cL
aI:
	cM = base.AtomicFence(m)
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 4))) = a0
	cN = base.AtomicFence(m)
	cO = m.G0
	H = cO - 16
	m.G0 = H
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 15, 1))) = b(a0)
	a1 = 1
aJ:
	cP = Fn9158(m, af+12, H+15)
	a = m.M
	if cP != 0 {
		goto t
	}
	a2 = a1 + -1
	if a2 == 0 {
		goto t
	}
	a1 = a2
	goto aJ
av:
	aS = *I(p.Add(a, v(u(c))+8))
	if aS == 0 {
		goto p
	}
	ci = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4))) = ci
	goto p
aw:
	aT = *I(p.Add(a, v(u(c))+12))
	if aT == 0 {
		goto g
	}
	cl = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4))) = cl
	goto g
q:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if Z == 0 {
		L = l
		goto a
	}
aK:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	cr = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Z, i(0), 4))), base.Ui32(G), base.Ui32(G+-1)))
	if G != cr {
		goto aK
	}
	if G != 1 {
		L = l
		goto a
	}
	cs = *I(p.Add(a, v(u(c))+24))
	a4 = cs
	a5 = l
	goto X
r:
	m.G0 = F + 16
	goto q
aF:
	ad = ab
	goto aG
i:
	if ad == 11 {
		goto aL
	}
	a3 = ad
aM:
	cS = *I(p.Add(a, v(u(c))+4))
	ak = cS
	a9 = a3
	goto o
aH:
	cQ = i(*B(p.Add(a, u(l1))))
	if cQ&8 != 0 {
		goto i
	}
aN:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	cR = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(8), 4))), base.Ui32(ag), base.Ui32(ag+-1)))
	if ag != cR {
		goto aN
	}
	goto i
t:
	m.G0 = H + 16
	goto i
aL:
	a3 = 0
	goto aM
aO:
	L = a5
	goto a
m:
	m.G0 = K + 16
	goto aO
ao:
	aj = ai
	goto ap
}
func Fn12414(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, aa, c, g, ab, w, ac, ad, k, ae, af, x, ag, ah, l, ai i
	var aj, y, ak, al, n, am, an, z, ao, ap, o, aq, ar, A, as, at i
	var au, av, C, aw, ax, ay, az, D, aA, aB, q, aC, aD, E, aE, aF i
	var aG, aH, F, aI, aJ, aK, aL, G, aM, aN, aO, aP, H, aQ, aR, aS i
	var r, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 i
	var a8, a9, K, ba, s, L, bb, bc, bd, N, be, bf, O, bg, bh, P i
	var bi, bj, Q, bk, bl, R, bm, bn, bo, S, bp, bq, T, br, bs, U i
	var bt, bu, V, bv, bw, W, bx i
	var h, by, bz, bA, bB, bC, bD, f, t, X, bE, Y, e, Z j
	_, _, _, _, _ = aZ, a1, a3, a5, a7
	d = 0
	h = 0
	aa = m.G0
	c = aa - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(d)
	*I(p.Add(a, v(u(c))+120)) = d
	g = 15060140
	*I(p.Add(a, v(u(c))+116)) = g
	*J(p.Add(a, v(u(c))+108)) = h
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*I(p.Add(a, v(u(c))+100)) = d
	*I(p.Add(a, v(u(c))+96)) = g
	*J(p.Add(a, v(u(c))+88)) = h
	*B(p.Add(a, v(u(c))+84)) = b(d)
	*I(p.Add(a, v(u(c))+80)) = d
	*I(p.Add(a, v(u(c))+76)) = g
	*J(p.Add(a, v(u(c))+68)) = h
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*I(p.Add(a, v(u(c))+60)) = d
	*I(p.Add(a, v(u(c))+56)) = g
	*J(p.Add(a, v(u(c))+48)) = h
	*B(p.Add(a, v(u(c))+44)) = b(d)
	*I(p.Add(a, v(u(c))+40)) = d
	*I(p.Add(a, v(u(c))+36)) = g
	*J(p.Add(a, v(u(c))+28)) = h
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 144, 4)))
	k = m.T0[ad].(func(*base.Module, i, i) i)(m, w, c+108)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+116))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 144, 4)))
	l = m.T0[ah].(func(*base.Module, i, i) i)(m, x, c+88)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+116))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 144, 4)))
	n = m.T0[al].(func(*base.Module, i, i) i)(m, y, c+68)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, v(u(l0))+116))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 144, 4)))
	o = m.T0[ap].(func(*base.Module, i, i) i)(m, z, c+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, v(u(l0))+116))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 132, 4)))
	by = m.T0[at].(func(*base.Module, i) j)(m, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 132, 4)))
	bz = m.T0[ax].(func(*base.Module, i) j)(m, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 144, 4)))
	q = m.T0[aB].(func(*base.Module, i, i) i)(m, D, c+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 28, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 132, 4)))
	bA = m.T0[aF].(func(*base.Module, i) j)(m, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 32, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 132, 4)))
	bB = m.T0[aJ].(func(*base.Module, i) j)(m, F)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l0))+116))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 132, 4)))
	bC = m.T0[aN].(func(*base.Module, i) j)(m, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = bC
	aP = *I(p.Add(a, v(u(l0))+116))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 132, 4)))
	bD = m.T0[aR].(func(*base.Module, i) j)(m, H)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = bD
	f = 0
	if o == 0 {
		e = f
		goto b
	}
	if k == 0 {
		e = f
		goto b
	}
	if l == 0 {
		e = f
		goto b
	}
	if n == 0 {
		e = f
		goto b
	}
	if q == 0 {
		e = f
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+116))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 106, 1))))
	if aU != 0 {
		e = f
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 106, 1))))
	if aW != 0 {
		e = f
		goto b
	}
	t = 0
	if bB != t {
		e = t
		goto b
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 32, 4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 106, 1))))
	if aY&1 != 0 {
		e = t
		goto b
	}
	aZ = Fn11009(m, k)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn11009(m, l)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn11009(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn11009(m, o)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn11009(m, q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = m.G1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(a9+384)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 1024, 4)))
	s = 0
	L = -1
	X = Fn51984(m, ba+1184, K, k, l, n, s, o, base.I32_wrap_i64(by)+L, base.I32_wrap_i64(bz)+L, q, bA, s, s, c+16, c+8, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Y = -1
	if X != Y {
		Z = X
		goto c
	}
	e = Y
b:
	bn = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bn)
	Z = e
c:
	bo = i(*B(p.Add(a, v(u(c))+44)))
	if bo != 1 {
		goto d
	}
	S = 0
	*I(p.Add(a, v(u(c))+40)) = S
	*B(p.Add(a, v(u(c))+44)) = b(S)
	bp = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bp)
	a = m.M
d:
	bq = i(*B(p.Add(a, v(u(c))+64)))
	if bq != 1 {
		goto e
	}
	T = 0
	*I(p.Add(a, v(u(c))+60)) = T
	*B(p.Add(a, v(u(c))+64)) = b(T)
	br = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, br)
	a = m.M
e:
	bs = i(*B(p.Add(a, v(u(c))+84)))
	if bs != 1 {
		goto f
	}
	U = 0
	*I(p.Add(a, v(u(c))+80)) = U
	*B(p.Add(a, v(u(c))+84)) = b(U)
	bt = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, bt)
	a = m.M
f:
	bu = i(*B(p.Add(a, v(u(c))+104)))
	if bu != 1 {
		goto g
	}
	V = 0
	*I(p.Add(a, v(u(c))+100)) = V
	*B(p.Add(a, v(u(c))+104)) = b(V)
	bv = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, bv)
	a = m.M
g:
	bw = i(*B(p.Add(a, v(u(c))+124)))
	if bw != 1 {
		goto h
	}
	W = 0
	*I(p.Add(a, v(u(c))+120)) = W
	*B(p.Add(a, v(u(c))+124)) = b(W)
	bx = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, bx)
	a = m.M
h:
	m.G0 = c + 128
	return Z
a:
	bc = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bd != 1 {
		goto i
	}
	N = 0
	*I(p.Add(a, v(u(c))+40)) = N
	*B(p.Add(a, v(u(c))+44)) = b(N)
	be = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, be)
	a = m.M
i:
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if bf != 1 {
		goto j
	}
	O = 0
	*I(p.Add(a, v(u(c))+60)) = O
	*B(p.Add(a, v(u(c))+64)) = b(O)
	bg = *I(p.Add(a, v(u(c))+48))
	Fn9058(m, bg)
	a = m.M
j:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))))
	if bh != 1 {
		goto k
	}
	P = 0
	*I(p.Add(a, v(u(c))+80)) = P
	*B(p.Add(a, v(u(c))+84)) = b(P)
	bi = *I(p.Add(a, v(u(c))+68))
	Fn9058(m, bi)
	a = m.M
k:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	if bj != 1 {
		goto l
	}
	Q = 0
	*I(p.Add(a, v(u(c))+100)) = Q
	*B(p.Add(a, v(u(c))+104)) = b(Q)
	bk = *I(p.Add(a, v(u(c))+88))
	Fn9058(m, bk)
	a = m.M
l:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))))
	if bl != 1 {
		goto m
	}
	R = 0
	*I(p.Add(a, v(u(c))+120)) = R
	*B(p.Add(a, v(u(c))+124)) = b(R)
	bm = *I(p.Add(a, v(u(c))+108))
	Fn9058(m, bm)
	a = m.M
m:
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	return 0
}
func Fn16080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, r, W, e, C, f, g, k, aN, X, Y, D, aO, aP, aQ, aR i
	var s, Z, aS, aT, aa, aU, aV, ab, aW, ac, ad, l, E, j, ae, aX i
	var F, n, aY, t, af, ag, aZ, ah, ai, a0, a1, a2, a3, a4, a5, a6 i
	var w, aj, a7, a8, ak, a9, ba, o, q, al, bb, am, an, G, H, bc i
	var J, K, bd, ao, ap, aq, be, bf, bg, bh, bi, x, ar, bj, bk, as i
	var bl, bm, at, bn, au, av, L, N, bo, O, P, bp, aw, ax, ay, bq i
	var br, bs, bt, bu, bv, bw, bx, by, y, az, bz, bA, aA, bB, bC, aB i
	var bD, aC, aD, Q, z, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO i
	var R, S, bP, aE, aF, aG, bQ, bR, bS, A, aH, bT, bU, aI, bV, bW i
	var aJ, c, d, aK, bX, bY, T, h, aL, U, bZ, aM, b0, b1, b2, b3 i
	var b4, b5, b6, b7 i
	_, _ = be, bq
	V = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if r != W {
		goto h
	}
	T = V
	h = r
	aL = r
	U = 0
i:
	switch (aL-h)>>2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
c:
	return
j:
	if (T|U)&1 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+8)) = h
	goto c
k:
	if T&1 == 0 {
		goto l
	}
	*I(p.Add(a, v(u(l1))+8)) = h
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b0)), 40, 4))) = 2
	b1 = *I(p.Add(a, u(l1)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 28, 4)))
	m.T0[b2].(func(*base.Module, i, i))(m, l1, aM)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	return
m:
	bZ = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+8)) = bZ
	return
h:
	e = V
	C = r
	f = 0
n:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 49, 1))))
	if aN != 1 {
		goto o
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if X == Y {
		c = e
		d = f
		goto a
	}
	D = X
p:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aP = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 28, 4)))
	m.T0[aQ].(func(*base.Module, i, i))(m, l1, aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l1))+4))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 40, 4)))
	if u(aT) <= u(aV) {
		goto q
	}
	*I(p.Add(a, v(u(s))+4)) = Z
	*I(p.Add(a, u(s))) = aa
q:
	ab = D + 4
	if ab != Y {
		D = ab
		goto p
	}
	c = e
	d = f
a:
	aK = C + 4
	if aK != W {
		e = c
		C = aK
		f = d
		goto n
	}
	if c&d&1 != 0 {
		goto m
	}
	bX = *I(p.Add(a, v(u(l1))+4))
	bY = *I(p.Add(a, v(u(l1))+8))
	T = c
	h = bX
	aL = bY
	U = d
	goto i
o:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 51, 1))))
	if aW != 1 {
		goto r
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if ac == ad {
		c = e
		d = f
		goto a
	}
	l = e
	E = ac
	j = f
s:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 40, 4)))
	n = 2
	aY = *I(p.Add(a, v(u(g))+8))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 40, 4)))
	af = 3
	ag = base.B2i32(t == af)
	aZ = base.B2i32(t == n)
	if t == n {
		goto t
	}
	ah = (ag ^ base.B2i32(F != af)) & base.B2i32(F != n)
u:
	if ah != 1 {
		goto v
	}
	if t == n {
		goto w
	}
	ai = ag | j
x:
	o = aZ | l
	q = ai
d:
	al = E + 4
	if al != ad {
		l = o
		E = al
		j = q
		goto s
	}
	c = o
	d = q
	goto a
b:
	return
r:
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 1))))
	if bb != 1 {
		goto y
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if am == an {
		c = e
		d = f
		goto a
	}
	G = am
z:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 4)))
	K = 2
	bd = *I(p.Add(a, v(u(g))+8))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 40, 4)))
	ap = 3
	if ao == K {
		goto A
	}
	aq = (base.B2i32(ao == ap) ^ base.B2i32(J != ap)) & base.B2i32(J != K)
B:
	if aq != 1 {
		goto C
	}
	be = Fn16081(m, g, H)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
f:
	at = G + 4
	if at != an {
		G = at
		goto z
	}
	c = e
	d = f
	goto a
v:
	a0 = *I(p.Add(a, v(u(l1))+8))
	a1 = *I(p.Add(a, v(u(l1))+4))
	a2 = *I(p.Add(a, v(u(l0))+8))
	a3 = *I(p.Add(a, v(u(l0))+4))
	if u(a2-a3) <= u(a0-a1) {
		o = l
		q = j
		goto d
	}
	a4 = *I(p.Add(a, u(l1)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 28, 4)))
	m.T0[a5].(func(*base.Module, i, i))(m, l1, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l1))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 40, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 40, 4)))
	if u(a8) <= u(ba) {
		o = l
		q = j
		goto d
	}
	*I(p.Add(a, v(u(w))+4)) = aj
	*I(p.Add(a, u(w))) = ak
	o = l
	q = j
	goto d
t:
	ah = base.B2i32(F == n)
	goto u
w:
	ai = j
	goto x
y:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 53, 1))))
	if bn != 1 {
		goto D
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if au == av {
		c = e
		d = f
		goto a
	}
	L = au
E:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 40, 4)))
	P = 2
	bp = *I(p.Add(a, v(u(g))+8))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 40, 4)))
	ax = 3
	if aw == P {
		goto F
	}
	ay = (base.B2i32(aw == ax) ^ base.B2i32(O != ax)) & base.B2i32(O != P)
G:
	if ay != 1 {
		goto H
	}
	bq = Fn16081(m, g, N)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
e:
	aB = L + 4
	if aB != av {
		L = aB
		goto E
	}
	c = e
	d = f
	goto a
C:
	bg = *I(p.Add(a, u(l1)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 28, 4)))
	m.T0[bh].(func(*base.Module, i, i))(m, l1, H)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(l1))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 40, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 40, 4)))
	if u(bk) <= u(bm) {
		goto f
	}
	*I(p.Add(a, v(u(x))+4)) = ar
	*I(p.Add(a, u(x))) = as
	goto f
A:
	aq = base.B2i32(J == K)
	goto B
D:
	bD = i(*B(p.Add(a, v(u(k))+50)))
	if bD != 1 {
		c = e
		d = f
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if aC == aD {
		c = e
		d = f
		goto a
	}
	Q = aC
I:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 48, 4)))
	bG = m.T0[bF].(func(*base.Module, i) i)(m, z)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if bG == 0 {
		goto J
	}
	bI = *I(p.Add(a, v(u(g))+8))
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 48, 1))) = b(bJ)
	c = e
	d = f
	goto a
H:
	bs = *I(p.Add(a, v(u(l1))+8))
	bt = *I(p.Add(a, v(u(l1))+4))
	bu = *I(p.Add(a, v(u(l0))+8))
	bv = *I(p.Add(a, v(u(l0))+4))
	if u(bu-bv) <= u(bs-bt) {
		goto e
	}
	bw = *I(p.Add(a, u(l1)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 28, 4)))
	m.T0[bx].(func(*base.Module, i, i))(m, l1, N)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	y = *I(p.Add(a, v(u(l1))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 40, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 40, 4)))
	if u(bA) <= u(bC) {
		goto e
	}
	*I(p.Add(a, v(u(y))+4)) = az
	*I(p.Add(a, u(y))) = aA
	goto e
F:
	ay = base.B2i32(O == P)
	goto G
K:
	c = e
	d = f
	goto a
J:
	bK = *I(p.Add(a, v(u(l1))+8))
	bL = *I(p.Add(a, v(u(l1))+4))
	bM = *I(p.Add(a, v(u(l0))+8))
	bN = *I(p.Add(a, v(u(l0))+4))
	if bK-bL == bM-bN {
		c = e
		d = f
		goto a
	}
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 40, 4)))
	S = 2
	bP = *I(p.Add(a, v(u(g))+8))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 40, 4)))
	aF = 3
	if aE == S {
		goto L
	}
	aG = (base.B2i32(aE == aF) ^ base.B2i32(R != aF)) & base.B2i32(R != S)
M:
	if aG != 0 {
		goto g
	}
	bQ = *I(p.Add(a, u(l1)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 28, 4)))
	m.T0[bR].(func(*base.Module, i, i))(m, l1, z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+4))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 40, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 40, 4)))
	if u(bU) <= u(bW) {
		goto g
	}
	*I(p.Add(a, v(u(A))+4)) = aH
	*I(p.Add(a, u(A))) = aI
g:
	aJ = Q + 4
	if aJ != aD {
		Q = aJ
		goto I
	}
	goto K
L:
	aG = base.B2i32(R == S)
	goto M
l:
	if U&1 == 0 {
		goto c
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, v(u(l1))+8)) = h
	b5 = *I(p.Add(a, u(l1)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 28, 4)))
	m.T0[b6].(func(*base.Module, i, i))(m, l1, b4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	return
}
func Fn16970(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, c, am, an, H, ao, ap, aq, ar, as, K, at, au, av, aw, ax i
	var d, ay, az, aA, aB, f, aC, aD, L, aE, aF, aG, s, aH, aI, aJ i
	var aK, g, z, N, t, O, aL, P, o, Q, aM, e, R, T, A, C i
	var aN, D, U, V, aO, aP, W, aQ, aR, aS, aT, aU, aV, aW, X, Y i
	var Z, aX, aY, aZ, a0, h, a1, a2, aa, a3, a4, a5, ab, a6, a7, ac i
	var a8, a9, ba, ad, bb, bc, bd, be, bf, ae, E, af, w, ag, bg, ah i
	var q, ai, bh, x, bi, bj, aj, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, F, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH i
	var bI, bJ, bK, bL, bM, bN, bO, ak, bP, k, r, bQ, bR, G, bS, bT i
	var bU, l, n, bV, bW, bX, y i
	var bY, bZ, b0, b1, b2, b3, b4 j
	_, _, _ = aJ, aU, bE
	al = m.G0
	c = al - 80
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 236, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 228, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8964, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 72, 4)))
	if ap != 3 {
		goto n
	}
	aq = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	y = 1
g:
	m.G0 = c + 80
	return y
n:
	ar = *I(p.Add(a, v(u(l0))+116))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	K = l0 + 232
	at = Fn17272(m, H, as, l0+260, K, c+68, c+64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto h
	}
	if at == 0 {
		goto o
	}
	av = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(av)
	y = 1
	goto g
a:
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bV {
		goto p
	}
	bW = *I(p.Add(a, u(d)))
	bX = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
p:
	y = l & n
	goto g
i:
	r = 1
	bQ = i(*B(p.Add(a, v(u(c))+40)))
	if bQ != r {
		l = k
		n = r
		goto a
	}
	bR = i(*B(p.Add(a, v(u(c))+20)))
	if bR&1 != 0 {
		l = k
		n = r
		goto a
	}
	G = *I(p.Add(a, v(u(c))+16))
	if G == 0 {
		l = k
		n = r
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bS)), 4, 4)))
	m.T0[bT].(func(*base.Module, i))(m, G)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	l = k
	n = r
	goto a
d:
	ak = 0
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	bP = 1
	*B(p.Add(a, v(u(c))+20)) = b(bP)
	k = ak
	goto i
q:
	bM = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bM {
		goto d
	}
	bN = *I(p.Add(a, u(c)))
	bO = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
	goto d
h:
	bD = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	if bD == 0 {
		goto r
	}
	m.ExcPending = 1
b:
	return 0
o:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	ax = *I(p.Add(a, v(u(c))+64))
	d = Fn9782(m, c+52, aw, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	az = i(*B(p.Add(a, v(u(l0))+108)))
	if az != 1 {
		goto k
	}
	aA = *I(p.Add(a, v(u(l0))+164))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 370, 1))))
	if aB != 1 {
		goto k
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 1))))
	if aC != 1 {
		goto s
	}
	aD = *I(p.Add(a, u(f)))
	s = aD
t:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 1))))
	if aH != 1 {
		goto u
	}
	aI = *I(p.Add(a, v(u(l0))+164))
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 256, 8)))
	if bY == 0 {
		goto e
	}
	aJ = Fn28858(m, s, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto f
	}
e:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4)))
	if aW != 0 {
		goto v
	}
	X = 1
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	l = X
	n = 0
	goto a
f:
	bz = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bA {
		goto w
	}
	bB = *I(p.Add(a, u(d)))
	bC = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bB, bC&2147483647)
	a = m.M
w:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto h
k:
	Z = 1
	*B(p.Add(a, v(u(c))+40)) = b(Z)
	*B(p.Add(a, v(u(c))+20)) = b(Z)
	*I(p.Add(a, v(u(c))+16)) = 0
	aX = *I(p.Add(a, v(u(l0))+116))
	aY = Fn17339(m, aX, 1, 355670, l0+212, K, c+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	if aY == 0 {
		goto x
	}
	a0 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a0)
	k = 1
	goto i
s:
	L = Fn28850(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = 1
	*B(p.Add(a, v(u(f))+24)) = b(aF)
	*I(p.Add(a, u(f))) = L
	aG = 0
	*B(p.Add(a, v(u(f))+4)) = b(aG)
	s = L
	goto t
u:
	g = l0 + 280
	z = l0 + 284
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if N == 0 {
		goto l
	}
	t = N
	O = z
y:
	aL = Fn15126(m, t+16, d)
	a = m.M
	P = base.I32_extend8_s(aL)
	if P < 0 {
		goto z
	}
	o = t
A:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(P)>>29)&4)), 0, 4)))
	if Q != 0 {
		t = Q
		O = o
		goto y
	}
	if o == z {
		goto l
	}
	aM = Fn15126(m, d, o+16)
	a = m.M
	if -1 < base.I32_extend8_s(aM) {
		e = o
		goto B
	}
l:
	e = z
B:
	if e == l0+284 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if R < 2 {
		goto C
	}
	*I(p.Add(a, v(u(e))+28)) = R + -1
	goto e
z:
	o = O
	goto A
C:
	T = *I(p.Add(a, v(u(e))+4))
	if T != 0 {
		goto D
	}
	A = e
E:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if A != aN {
		A = C
		goto E
	}
	V = C
F:
	aO = *I(p.Add(a, u(g)))
	if aO != e {
		goto G
	}
	*I(p.Add(a, u(g))) = V
G:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	W = -1
	*I(p.Add(a, v(u(g))+8)) = aP + W
	aQ = *I(p.Add(a, v(u(g))+4))
	Fn15374(m, aQ, e)
	a = m.M
	aR = i(*S(p.Add(a, v(u(e))+27)))
	if W < aR {
		goto H
	}
	aS = *I(p.Add(a, v(u(e))+16))
	aT = *I(p.Add(a, v(u(e))+24))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
H:
	Fn9018(m, e, 32)
	a = m.M
	aU = Fn28858(m, s, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto f
	}
	goto e
D:
	D = T
I:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if U != 0 {
		D = U
		goto I
	}
	V = D
	goto F
v:
	Y = 0
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	l = 1
	n = Y
	goto a
c:
	bt = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if bu != 1 {
		goto j
	}
	bv = i(*B(p.Add(a, v(u(c))+20)))
	if bv&1 != 0 {
		goto j
	}
	F = *I(p.Add(a, v(u(c))+16))
	if F == 0 {
		goto j
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	m.T0[bx].(func(*base.Module, i))(m, F)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
j:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto f
x:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 1))))
	if a1 != 1 {
		goto J
	}
	a2 = *I(p.Add(a, u(h)))
	ab = a2
K:
	a6 = i(*B(p.Add(a, v(u(c))+40)))
	if a6 != 1 {
		goto L
	}
	a7 = *I(p.Add(a, v(u(c))+16))
	ad = a7
M:
	bb = Fn28845(m, ab, d, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb == 0 {
		goto N
	}
	bd = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bd)
	k = 1
	goto i
J:
	aa = Fn28850(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	a4 = 1
	*B(p.Add(a, v(u(h))+24)) = b(a4)
	*I(p.Add(a, u(h))) = aa
	a5 = 0
	*B(p.Add(a, v(u(h))+4)) = b(a5)
	ab = aa
	goto K
L:
	ac = Fn28850(m, c+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = 1
	*B(p.Add(a, v(u(c))+40)) = b(a9)
	*I(p.Add(a, v(u(c))+16)) = ac
	ba = 0
	*B(p.Add(a, v(u(c))+20)) = b(ba)
	ad = ac
	goto M
N:
	be = i(*B(p.Add(a, v(u(l0))+108)))
	if be != 1 {
		goto d
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 1))))
	if bf&1 != 0 {
		goto d
	}
	ae = l0 + 280
	E = l0 + 284
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if af == 0 {
		goto m
	}
	w = af
	ag = E
O:
	bg = Fn15126(m, w+16, d)
	a = m.M
	ah = base.I32_extend8_s(bg)
	if ah < 0 {
		goto P
	}
	q = w
Q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(u(ah)>>29)&4)), 0, 4)))
	if ai != 0 {
		w = ai
		ag = q
		goto O
	}
	if q == E {
		goto m
	}
	bh = Fn15126(m, d, q+16)
	a = m.M
	if -1 < base.I32_extend8_s(bh) {
		x = q
		goto R
	}
m:
	x = E
R:
	if x != l0+284 {
		bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
		*I(p.Add(a, v(u(x))+28)) = bi + 1
		goto d
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if bj < 0 {
		goto S
	}
	aj = 8
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(d+aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4))) = bk
	bZ = *J(p.Add(a, u(d)))
	*J(p.Add(a, u(c))) = bZ
T:
	*I(p.Add(a, v(u(c))+12)) = 1
	Fn16973(m, c+72, ae, c, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto U
	}
	goto q
P:
	q = ag
	goto Q
S:
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, v(u(d))+4))
	Fn7948(m, c, bl, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	goto T
U:
	bp = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < bq {
		goto V
	}
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto c
r:
	m.G0 = c
	bE = Fn9042(m, i(b3))
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	Fn25232(m, 355670)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto W
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(bK)
	Fn9043(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	y = 1
	goto g
W:
	bH = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		{
			m.ExcTag = u(bH)
			m.ExcVals[0] = v(b4)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, ay, c, y, z, az, A, aA, C, aB, D, aC, aD, g, aE, E i
	var aF, F, aG, aH, l, aI, G, aJ, aK, H, aL, n, aM, aN, K, aO i
	var aP, aQ, aR, h, aS, aT, aU, L, aV, aW, N, aX, o, q, O, aY i
	var aZ, a0, P, a1, a2, Q, a3, r, a4, R, a5, a6, a7, a8, a9, ba i
	var bb, bc, d, S, T, bd, be, s, U, V, W, X, Y, bf, bg, Z i
	var bh, bi, aa, bj, t, bk, bl, bm, bn, bo, bp, bq, ab, ac, br, ad i
	var ae, bs, bt, af, bu, w, bv, bw, ag, bx, ah, ai, aj, ak, al, by i
	var bz, bA, am, bB, x, bC, bD, an, bE, bF, ao, bG, f, bH, ap, bI i
	var aq, ar, as, at, au, bJ, e, bK, av, bL, bM, aw, bN i
	var bO, bP, bQ j
	ax = 0
	ay = m.G0
	c = ay - 464
	m.G0 = c
	y = 80
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 4))) = y
	*I(p.Add(a, v(u(c))+352)) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))) = b(ax)
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+356)) = z
	*I(p.Add(a, v(u(c))+348)) = c + 368
	az = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(az+384)), 0, 4)))
	aA = 0
	*B(p.Add(a, v(u(c))+344)) = b(aA)
	C = 17
	*I(p.Add(a, v(u(c))+340)) = C
	*I(p.Add(a, v(u(c))+336)) = z
	*I(p.Add(a, v(u(c))+332)) = C
	*I(p.Add(a, v(u(c))+328)) = c + 308
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 144, 4)))
	g = m.T0[aD].(func(*base.Module, i, i) i)(m, D, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
	E = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(E)
	if E == 0 {
		goto h
	}
d:
	e = 0
b:
	bK = i(*B(p.Add(a, v(u(c))+344)))
	if bK != 1 {
		goto i
	}
	av = 0
	*I(p.Add(a, v(u(c))+340)) = av
	*B(p.Add(a, v(u(c))+344)) = b(av)
	bL = *I(p.Add(a, v(u(c))+328))
	Fn9058(m, bL)
	a = m.M
i:
	bM = i(*B(p.Add(a, v(u(c))+364)))
	if bM != 1 {
		goto j
	}
	aw = 0
	*I(p.Add(a, v(u(c))+360)) = aw
	*B(p.Add(a, v(u(c))+364)) = b(aw)
	bN = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bN)
	a = m.M
j:
	m.G0 = c + 464
	return e
c:
	bH = i(*B(p.Add(a, v(u(c))+292)))
	if bH != 1 {
		goto k
	}
	ap = 0
	*I(p.Add(a, v(u(c))+288)) = ap
	*B(p.Add(a, v(u(c))+292)) = b(ap)
	bI = *I(p.Add(a, v(u(c))+276))
	Fn9058(m, bI)
	a = m.M
k:
	*I(p.Add(a, v(u(c))+20)) = c + 296
	aq = c + 20
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if as == 0 {
		goto l
	}
	Fn14958(m, ar, as)
	a = m.M
	at = *I(p.Add(a, u(aq)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 4)))
	Fn9018(m, au, bJ-au)
	a = m.M
l:
	e = f
	goto b
a:
	bC = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 1))))
	if bD != 1 {
		goto m
	}
	an = 0
	*I(p.Add(a, v(u(c))+340)) = an
	*B(p.Add(a, v(u(c))+344)) = b(an)
	bE = *I(p.Add(a, v(u(c))+328))
	Fn9058(m, bE)
	a = m.M
m:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 364, 1))))
	if bF != 1 {
		goto n
	}
	ao = 0
	*I(p.Add(a, v(u(c))+360)) = ao
	*B(p.Add(a, v(u(c))+364)) = b(ao)
	bG = *I(p.Add(a, v(u(c))+348))
	Fn9058(m, bG)
	a = m.M
n:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	return 0
h:
	bz = *I(p.Add(a, v(u(l0))+44))
	bA = i(*B(p.Add(a, v(u(l0))+40)))
	if bA != 1 {
		goto o
	}
	am = 0
	*I(p.Add(a, v(u(l0))+36)) = am
	*B(p.Add(a, v(u(l0))+40)) = b(am)
	bB = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bB)
	a = m.M
o:
	x = 0
	*B(p.Add(a, v(u(l0))+40)) = b(x)
	*I(p.Add(a, v(u(l0))+36)) = x
	*I(p.Add(a, v(u(l0))+28)) = x
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bz
	e = l0 + 24
	goto b
g:
	aF = *I(p.Add(a, v(u(l0))+116))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 144, 4)))
	l = m.T0[aH].(func(*base.Module, i, i) i)(m, F, c+348)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	G = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	if G != 0 {
		goto d
	}
	aJ = *I(p.Add(a, v(u(l0))+44))
	aK = i(*B(p.Add(a, v(u(l0))+40)))
	if aK != 1 {
		goto q
	}
	H = 0
	*I(p.Add(a, v(u(l0))+36)) = H
	*B(p.Add(a, v(u(l0))+40)) = b(H)
	aL = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aL)
	a = m.M
q:
	n = 0
	*B(p.Add(a, v(u(l0))+40)) = b(n)
	*I(p.Add(a, v(u(l0))+36)) = n
	*I(p.Add(a, v(u(l0))+28)) = n
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aJ
	e = l0 + 24
	goto b
p:
	aM = *I(p.Add(a, v(u(l0))+116))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1700, 4)))
	aO = *I(p.Add(a, u(l0)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 664, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	h = l0 + 106
	aS = Fn18148(m, c+308, K, aN, aM, aQ, A, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aU != 1 {
		goto r
	}
	L = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(L)
	if L != 0 {
		goto d
	}
	aV = *I(p.Add(a, v(u(l0))+44))
	aW = i(*B(p.Add(a, v(u(l0))+40)))
	if aW != 1 {
		goto s
	}
	N = 0
	*I(p.Add(a, v(u(l0))+36)) = N
	*B(p.Add(a, v(u(l0))+40)) = b(N)
	aX = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, aX)
	a = m.M
s:
	o = 0
	*B(p.Add(a, v(u(l0))+40)) = b(o)
	*I(p.Add(a, v(u(l0))+36)) = o
	*I(p.Add(a, v(u(l0))+28)) = o
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = aV
	e = l0 + 24
	goto b
r:
	*I(p.Add(a, v(u(l0))+32)) = 15060140
	q = l0 + 24
	O = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aY = *I(p.Add(a, v(u(l0))+36))
	if u(O) < u(aY) {
		goto f
	}
	aZ = Fn28750(m, q, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto f
	}
	P = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		goto d
	}
	a1 = *I(p.Add(a, v(u(l0))+44))
	a2 = i(*B(p.Add(a, v(u(l0))+40)))
	if a2 != 1 {
		goto t
	}
	Q = 0
	*I(p.Add(a, v(u(l0))+36)) = Q
	*B(p.Add(a, v(u(l0))+40)) = b(Q)
	a3 = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, a3)
	a = m.M
t:
	r = 0
	*B(p.Add(a, v(u(l0))+40)) = b(r)
	*I(p.Add(a, v(u(l0))+36)) = r
	*I(p.Add(a, v(u(l0))+28)) = r
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = a1
	e = l0 + 24
	goto b
f:
	*I(p.Add(a, v(u(c))+304)) = 0
	*J(p.Add(a, v(u(c))+296)) = 0
	base.MemoryFill(m, c+20, i(0), i(256))
	a4 = 0
	*B(p.Add(a, v(u(c))+292)) = b(a4)
	R = 256
	*I(p.Add(a, v(u(c))+288)) = R
	*I(p.Add(a, v(u(c))+280)) = R
	a5 = *I(p.Add(a, k[0]))
	*I(p.Add(a, v(u(c))+284)) = a5
	*I(p.Add(a, v(u(c))+276)) = c + 20
	a6 = *I(p.Add(a, v(u(l0))+116))
	a7 = *I(p.Add(a, v(u(l0))+128))
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 664, 4)))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
	Fn18149(m, c+8, c+20, a7, a6, ba, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	d = c + 296
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if S == 0 {
		goto u
	}
	Fn14958(m, d, S)
	a = m.M
	T = *I(p.Add(a, u(d)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	Fn9018(m, T, bd-T)
	a = m.M
	*I(p.Add(a, v(u(d))+8)) = 0
	*J(p.Add(a, u(d))) = 0
u:
	be = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+296)) = be
	bO = *J(p.Add(a, v(u(c))+12))
	s = 0
	*I(p.Add(a, v(u(c))+16)) = s
	*J(p.Add(a, v(u(c))+300)) = bO
	*J(p.Add(a, v(u(c))+8)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = c + 8
	U = c + 460
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if W == s {
		goto v
	}
	Fn14958(m, V, W)
	a = m.M
	X = *I(p.Add(a, u(U)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Fn9018(m, Y, bf-Y)
	a = m.M
v:
	bg = i(*B(p.Add(a, u(h))))
	if bg != 1 {
		goto w
	}
	Z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Z)
	if Z != 0 {
		f = s
		goto c
	}
	bh = *I(p.Add(a, v(u(l0))+44))
	bi = i(*B(p.Add(a, v(u(l0))+40)))
	if bi != 1 {
		goto x
	}
	aa = 0
	*I(p.Add(a, v(u(l0))+36)) = aa
	*B(p.Add(a, v(u(l0))+40)) = b(aa)
	bj = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bj)
	a = m.M
x:
	t = 0
	*B(p.Add(a, v(u(l0))+40)) = b(t)
	*I(p.Add(a, v(u(l0))+36)) = t
	*I(p.Add(a, v(u(l0))+28)) = t
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bh
	f = l0 + 24
	goto c
e:
	bv = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 1))))
	if bw != 1 {
		goto y
	}
	ag = 0
	*I(p.Add(a, v(u(c))+288)) = ag
	*B(p.Add(a, v(u(c))+292)) = b(ag)
	bx = *I(p.Add(a, v(u(c))+276))
	Fn9058(m, bx)
	a = m.M
y:
	*I(p.Add(a, v(u(c))+20)) = c + 296
	ah = c + 20
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aj == 0 {
		goto z
	}
	Fn14958(m, ai, aj)
	a = m.M
	ak = *I(p.Add(a, u(ah)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4)))
	Fn9018(m, al, by-al)
	a = m.M
z:
	{
		m.ExcTag = u(bv)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
w:
	bk = *I(p.Add(a, u(g)))
	bl = *I(p.Add(a, v(u(g))+4))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bp = *I(p.Add(a, v(u(c))+300))
	bq = *I(p.Add(a, v(u(c))+296))
	if bp == bq {
		goto A
	}
	ab = c + 296
B:
	ac = Fn52392(m, bk, bl, bm, bn, bo, K, aS, 1, ab)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto e
	}
	ad = 0
	if ac < ad {
		goto C
	}
	*I(p.Add(a, v(u(l0))+28)) = ac
	f = q
	goto c
A:
	ab = 0
	goto B
C:
	ae = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ae)
	if ae != 0 {
		f = ad
		goto c
	}
	bs = *I(p.Add(a, v(u(l0))+44))
	bt = i(*B(p.Add(a, v(u(l0))+40)))
	if bt != 1 {
		goto D
	}
	af = 0
	*I(p.Add(a, v(u(l0))+36)) = af
	*B(p.Add(a, v(u(l0))+40)) = b(af)
	bu = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, bu)
	a = m.M
D:
	w = 0
	*B(p.Add(a, v(u(l0))+40)) = b(w)
	*I(p.Add(a, v(u(l0))+36)) = w
	*I(p.Add(a, v(u(l0))+28)) = w
	*I(p.Add(a, v(u(l0))+24)) = 9359917
	*I(p.Add(a, v(u(l0))+32)) = bs
	f = l0 + 24
	goto c
}
func Fn18668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, g, ag, ah, ai, L, n, e, o, aj, q, ak, x, y, al i
	var am, r, h, N, an, O, z, A, ao, f, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, C, P, E, az, Q, aA, aB, s, aC, R, aD, T i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var U, F, c, G, aR, V, t, W, aS, aT, X, H, aU, Y, w, Z d
	var aV, K, aW, k, l, aa, aX, aY, ab, ac, ad, aZ, ae d
	var a0, a1 j
	_, _ = aC, aE
	af = m.G0
	b = af - 48
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	U = *D(p.Add(a, v(u(l1))+56))
	if base.F64_ne(U, d(-1)) != 0 {
		aa = U
		goto i
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 596, 1))))
	if ah != 1 {
		goto j
	}
	ai = *I(p.Add(a, v(u(l2))+156))
	if ai == 0 {
		l = d(1)
		goto d
	}
j:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 8)))
	if base.F64_lt(F, d(1)) != 0 {
		l = F
		goto d
	}
	L = 0
	n = *I(p.Add(a, v(u(l2))+300))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	o = e << 2
	if u(o) < u(e) {
		h = L
		goto e
	}
	aj = *I(p.Add(a, v(u(n))+4))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	x = *I(p.Add(a, v(u(q))+4))
	y = (o + 7) & -8
	if u(ak-x) < u(y) {
		goto k
	}
	*I(p.Add(a, v(u(q))+4)) = x + y
	r = x
l:
	if r == 0 {
		h = L
		goto e
	}
	if e == 0 {
		goto f
	}
	if o == 0 {
		goto f
	}
	base.MemoryFill(m, r, i(0), o)
f:
	h = r
e:
	N = *I(p.Add(a, v(u(n))+228))
	an = *I(p.Add(a, v(u(n))+232))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if N == O {
		goto m
	}
	z = e<<2 + h + -4
	A = N
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 116, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 2 {
		C = f
		goto g
	}
	at = *I(p.Add(a, u(f)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 672, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 54 {
		C = f
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	C = ay
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	P = *I(p.Add(a, u(A)))
	if P != O {
		z = z + -4
		A = P
		goto n
	}
m:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6936, 4)))
	if E == 0 {
		goto b
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if az == 0 {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 244, 4)))
	if Q == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = e
	Fn18676(m, b+32, 9328160, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	aC = base.B2i32(s < 0)
	if s < 0 {
		goto o
	}
	R = b + 32
p:
	aD = *I(p.Add(a, v(u(b))+36))
	if s < 0 {
		goto q
	}
	T = s
r:
	aE = Fn9639(m, Q+56, R, T)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto s
	}
	aK = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aK {
		goto b
	}
	aL = *I(p.Add(a, v(u(b))+32))
	aM = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = h
	a1 = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = a1
	c = Fn18663(m, l0, F, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ag != 1 {
		l = c
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 8))) = base.I64_extend_i32_u(e)<<32 | base.I64_extend_i32_u(h)
	if base.F64_le(c, d(50)) == 0 {
		goto t
	}
	if base.F64_le(c, d(1.01)) == 0 {
		goto u
	}
	k = base.F64_mul(c, base.F64_convert_i32_u(e))
c:
	l = base.F64_add(c, k)
d:
	*D(p.Add(a, v(u(l1))+56)) = l
	aa = l
i:
	*D(p.Add(a, v(u(l1))+16)) = aa
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 72, 8)))
	*D(p.Add(a, v(u(l1))+72)) = aX
	aY = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 80, 8)))
	*D(p.Add(a, v(u(l1))+80)) = aY
	aQ = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(l1))+4)) = aQ
	ab = *D(p.Add(a, v(u(g))+56))
	ac = d(0)
	if base.F64_gt(ab, ac) != 0 {
		goto v
	}
	ad = ac
w:
	aZ = *D(p.Add(a, v(u(g))+64))
	ae = base.F64_add(base.F64_mul(ad, d(0.1)), aZ)
	*D(p.Add(a, v(u(l1))+64)) = ae
	*D(p.Add(a, v(u(l1))+88)) = ae
	m.G0 = b + 48
	return
k:
	al = Fn52150(m, q, y)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		r = al
		goto l
	}
a:
	return
s:
	aG = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aH {
		goto x
	}
	aI = *I(p.Add(a, v(u(b))+32))
	aJ = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
o:
	R = aB
	goto p
q:
	T = aD
	goto r
t:
	if base.F64_ge(c, d(55.00000000000001)) == 0 {
		goto y
	}
	aT = Fn18669(m, b+32, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = aT
	goto c
u:
	if base.F64_ge(c, d(1.02)) != 0 {
		G = d(1)
		aR = Fn9793(m, c, base.F64_div(G, base.F64_convert_i32_u(e)))
		a = m.M
		k = base.F64_div(base.F64_sub(G, c), base.F64_sub(G, aR))
		goto c
	}
	V = base.F64_convert_i32_u(e)
	t = d(1)
	W = base.F64_div(base.F64_add(c, d(-1.01)), d(0.010000000000000009))
	aS = Fn9793(m, c, base.F64_div(t, V))
	a = m.M
	k = base.F64_add(base.F64_mul(base.F64_mul(c, V), base.F64_sub(t, W)), base.F64_mul(W, base.F64_div(base.F64_sub(t, c), base.F64_sub(t, aS))))
	goto c
y:
	X = base.F64_div(base.F64_add(c, d(-50)), d(5.000000000000007))
	if base.F64_le(c, d(1.01)) == 0 {
		goto z
	}
	K = base.F64_mul(c, base.F64_convert_i32_u(e))
h:
	aW = Fn18669(m, b+32, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	k = base.F64_add(base.F64_mul(K, base.F64_sub(d(1), X)), base.F64_mul(X, aW))
	goto c
z:
	if base.F64_ge(c, d(1.02)) != 0 {
		H = d(1)
		aU = Fn9793(m, c, base.F64_div(H, base.F64_convert_i32_u(e)))
		a = m.M
		K = base.F64_div(base.F64_sub(H, c), base.F64_sub(H, aU))
		goto h
	}
	Y = base.F64_convert_i32_u(e)
	w = d(1)
	Z = base.F64_div(base.F64_add(c, d(-1.01)), d(0.010000000000000009))
	aV = Fn9793(m, c, base.F64_div(w, Y))
	a = m.M
	K = base.F64_add(base.F64_mul(base.F64_mul(c, Y), base.F64_sub(w, Z)), base.F64_mul(Z, base.F64_div(base.F64_sub(w, c), base.F64_sub(w, aV))))
	goto h
v:
	ad = ab
	goto w
}
func Fn18814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, k, G, am, an, l, ao, t, H, n, J, K, o, L, w, ap i
	var x, aq, b, ar, as, at, e, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, N, aF, aG, aH, aI, aJ, O, P, Q, y, R, f, aK, aL i
	var aM, aN, aO, aP, T, aQ, c, aR, aS, aT, aU, aV, aW, h, aX, aY i
	var aZ, a0, a1, a2, a3, z, a4, a5, a6, a7, a8, a9, ba, bb, q, bc i
	var U, bd, be, bf, V, W, X, bg, bh, bi, A, bj, Y, Z, bk, aa i
	var r, ab, s, B, C, E, ac, bl, ad, bm, ae, bn, bo, bp, bq, g i
	var br j
	var af, F, bs, bt, bu, ag, ah, bv, bw, ai, bx, by, aj, ak d
	al = m.G0
	k = al - 16
	m.G0 = k
	G = 1
	am = Fn18721(m, l0, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = G
		goto c
	}
	l = Fn9646(m, k+4, 113420)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = l1 + 12
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if H == 0 {
		goto e
	}
	n = H
	J = t
h:
	K = Fn28863(m, n, n+16, l)
	a = m.M
	if K != 0 {
		goto i
	}
	o = n
j:
	if K != 0 {
		goto k
	}
	L = 0
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n+L)), 0, 4)))
	if w != 0 {
		n = w
		J = o
		goto h
	}
	if o == t {
		goto e
	}
	ap = Fn28863(m, w, l, o+16)
	a = m.M
	if ap == 0 {
		x = o
		goto m
	}
e:
	x = t
m:
	if x != l1+12 {
		goto n
	}
	b = 0
o:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, u(l)))
	at = *I(p.Add(a, v(u(l))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
p:
	if b != 0 {
		goto q
	}
	e = Fn9646(m, k+4, 113420)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn18711(m, l2, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto r
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bo {
		goto b
	}
	bp = *I(p.Add(a, u(e)))
	bq = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bp, bq&2147483647)
	a = m.M
b:
	g = 1
c:
	m.G0 = k + 16
	return g
a:
	return 0
i:
	o = J
	goto j
k:
	L = 4
	goto l
n:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4)))
	b = aq
	goto o
q:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	aC = m.T0[aB].(func(*base.Module, i) i)(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 7 {
		goto s
	}
	Fn18714(m, l2, b, 16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
r:
	aw = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = k
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ax {
		goto t
	}
	ay = *I(p.Add(a, u(e)))
	az = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ay, az&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto a
s:
	N = l0 + 72
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	aG = *I(p.Add(a, v(u(b))+8))
	aH = Fn18804(m, N, (aF-aG)>>2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		g = G
		goto c
	}
	aJ = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, v(u(b))+8))
	if aJ == O {
		goto f
	}
	P = 0
	Q = O
	y = P
	R = P
u:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Q+y)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 7 {
		goto v
	}
	Fn18714(m, l2, f, 16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
f:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	ab = r << 4
	s = *I(p.Add(a, v(u(l0))+76))
	if r == 0 {
		ac = s
		goto w
	}
	B = s
	C = ab + -16
x:
	if C == 0 {
		goto g
	}
	E = B + 16
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	if base.F64_lt(bw, bv) == 0 {
		B = E
		C = C + -16
		goto x
	}
	ac = E
w:
	if ac == s+ab {
		goto g
	}
	Fn18714(m, l2, b, 29)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
v:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	T = *I(p.Add(a, v(u(f))+8))
	if aP-T == 8 {
		goto y
	}
	Fn18714(m, l2, f, 17)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
y:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 4 {
		goto z
	}
	Fn18714(m, l2, c, 16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
z:
	aW = *I(p.Add(a, v(u(f))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 4 {
		goto A
	}
	Fn18714(m, l2, h, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
A:
	af = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	if base.F64_lt(af, d(0)) != 0 {
		goto B
	}
	if base.F64_gt(af, d(1)) == 0 {
		goto C
	}
B:
	Fn18714(m, l2, c, 25)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
C:
	F = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if a3 == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if z == 0 {
		goto d
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 28, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, d) i)(m, z, F)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto D
	}
	a8 = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8964, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 72, 4)))
	if ba != 3 {
		goto d
	}
D:
	Fn18714(m, l2, h, 28)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
d:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if q != 0 {
		goto E
	}
	bs = *D(p.Add(a, v(u(c))+8))
	ah = bs
F:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if q != bf {
		A = q
		goto G
	}
	V = q << 1
	W = 20
	if u(W) < u(V) {
		goto H
	}
	X = W
I:
	bg = Fn18804(m, N, X)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto J
	}
	bi = *I(p.Add(a, v(u(l0))+80))
	A = bi
G:
	*I(p.Add(a, v(u(l0))+80)) = A + 1
	bj = *I(p.Add(a, v(u(l0))+76))
	Y = bj + A<<4
	*D(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8))) = ah
	*D(p.Add(a, u(Y))) = F
J:
	Z = R + 1
	bk = *I(p.Add(a, v(u(b))+12))
	aa = *I(p.Add(a, v(u(b))+8))
	if u(Z) < u((bk-aa)>>2) {
		Q = aa
		y = y + 4
		R = Z
		goto u
	}
	goto f
E:
	bc = *I(p.Add(a, v(u(l0))+76))
	U = bc + q<<4
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(U+-16)), 0, 8)))
	if base.F64_lt(bt, F) != 0 {
		goto K
	}
	Fn18714(m, l2, h, 29)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
K:
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(U+-8)), 0, 8)))
	ag = *D(p.Add(a, v(u(c))+8))
	if base.F64_gt(bu, ag) == 0 {
		ah = ag
		goto F
	}
	Fn18714(m, l2, c, 32)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
H:
	X = V
	goto I
g:
	if r != 0 {
		goto L
	}
	ad = 0
	ai = *D(p.Add(a, v(u(l0))+16))
	if base.F64_eq(ai, d(1)) != 0 {
		g = ad
		goto c
	}
	if base.F64_eq(ai, d(0)) != 0 {
		g = ad
		goto c
	}
	Fn18709(m, l2, 33)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
L:
	ae = 1
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(s+r<<4+-8)), 0, 8)))
	by = *D(p.Add(a, v(u(l0))+16))
	aj = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bx, by))), d(-1))
	ak = d(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != ae {
		g = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = ae
	goto c
}
func Fn21475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a9, c, ba, bb, bc, bd, be, bf, ab, bg, bh, bi, r, bj, ac, bk i
	var s, t, ad, ae, af, w, ag, x, ah, ai, bl, bm, bn, y, aj, ak i
	var bo, al, am, bp, bq, d, br, z, an, n, ao, bs, A, ap, C, bt i
	var bu, bv, bw, bx, by, bz, bA, bB, aq, bC, bD, bE, D, bF, ar, bG i
	var E, F, as, at, au, G, av, J, aw, ax, bH, bI, bJ, K, ay, az i
	var bK, aA, aB, bL, bM, e, bN, L, aC, o, aD, bO, N, aE, O, bP i
	var bQ, bR, bS, bT, bU, aF, bV, bW, bX, P, bY, aG, bZ, Q, R, aH i
	var aI, aJ, S, aK, T, aL, aM, b0, b1, b2, U, aN, aO, b3, aP, aQ i
	var b4, b5, f, b6, V, aR, q, aS, b7, W, aT, X, b8, b9, ca, cb i
	var g, aU, aV, aW, Y, aX, aY, k, aZ, a0, a1, Z, a2, a3, l, a4 j
	var a5, a6, aa, a7, a8 j
	_, _, _, _, _, _ = bh, bv, bD, bR, bW, ca
	a9 = m.G0
	c = a9 - 64
	m.G0 = c
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	switch ba + -12 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
b:
	m.G0 = c + 64
	return
k:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 48, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 56, 4)))
	bV = Fn9478(m, aF)
	a = m.M
	bW = Fn28764(m, l1, aF, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	P = 0
	bY = i(*B(p.Add(a, u(l0))))
	switch bY + -12 {
	case 0:
		goto l
	default:
		f = P
	case 4:
		goto m
	case 5:
		goto n
	}
c:
	l = base.I64_extend_i32_u(f)
	b6 = m.G0
	V = b6 - 16
	m.G0 = V
	if !(-1 < l) {
	}
	aR = Fn65655(m, V+15, l)
	a = m.M
	q = c + aR
	if aR&1 != 0 {
		goto o
	}
	W = q
	a6 = l
p:
	if u(W) <= u(c) {
		goto q
	}
	aT = W
	aa = a6
r:
	X = aT + -2
	a7 = 100
	a8 = base.I64_div_u_s(aa, a7)
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aa-a8*a7)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(b8)
	if u(c) < u(X) {
		aT = X
		aa = a8
		goto r
	}
q:
	b9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(b9)
	m.G0 = V + 16
	ca = Fn28764(m, l2, c, q-c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto b
j:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 56, 4)))
	bC = Fn9478(m, aq)
	a = m.M
	bD = Fn28764(m, l1, aq, bC)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	D = 0
	bF = i(*B(p.Add(a, u(l0))))
	switch bF + -12 {
	case 0:
		goto s
	default:
		e = D
	case 4:
		goto t
	case 5:
		goto u
	}
d:
	k = base.I64_extend_i32_u(e)
	bN = m.G0
	L = bN - 16
	m.G0 = L
	if !(-1 < k) {
	}
	aC = Fn65655(m, L+15, k)
	a = m.M
	o = c + aC
	if aC&1 != 0 {
		goto v
	}
	N = o
	a1 = k
w:
	if u(N) <= u(c) {
		goto x
	}
	aE = N
	Z = a1
y:
	O = aE + -2
	a2 = 100
	a3 = base.I64_div_u_s(Z, a2)
	bP = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(Z-a3*a2)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))) = h(bP)
	if u(c) < u(O) {
		aE = O
		Z = a3
		goto y
	}
x:
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(bQ)
	m.G0 = L + 16
	bR = Fn28764(m, l2, c, o-c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
i:
	Fn22621(m, l0, l1, l2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
h:
	Fn22620(m, l0, l1, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
g:
	Fn22480(m, l0, l1, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
f:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 12, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 24, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 160, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(be+bf*112)), 56, 4)))
	bg = Fn9478(m, ab)
	a = m.M
	bh = Fn28764(m, l1, ab, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	r = 0
	bj = i(*B(p.Add(a, u(l0))))
	switch bj + -12 {
	case 0:
		goto z
	default:
		d = r
	case 4:
		goto A
	case 5:
		goto B
	}
e:
	g = base.I64_extend_i32_u(d)
	br = m.G0
	z = br - 16
	m.G0 = z
	if !(-1 < g) {
	}
	an = Fn65655(m, z+15, g)
	a = m.M
	n = c + an
	if an&1 != 0 {
		goto C
	}
	A = n
	aW = g
D:
	if u(A) <= u(c) {
		goto E
	}
	ap = A
	Y = aW
F:
	C = ap + -2
	aX = 100
	aY = base.I64_div_u_s(Y, aX)
	bt = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(Y-aY*aX)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(bt)
	if u(c) < u(C) {
		ap = C
		Y = aY
		goto F
	}
E:
	bu = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bu)
	m.G0 = z + 16
	bv = Fn28764(m, l2, c, n-c)
	a = m.M
	bw = m.ExcPending
	if bw == 0 {
		goto b
	}
a:
	return
B:
	bp = *I(p.Add(a, v(u(l0))+112))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 72, 4)))
	d = bq
	goto e
A:
	ai = *I(p.Add(a, v(u(l0))+104))
	if ai == 0 {
		d = r
		goto e
	}
	bl = *I(p.Add(a, v(u(l0))+112))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 52, 4)))
	y = bn + 14
	aj = 0
	ak = ai
G:
	bo = i(*H(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 2))))
	al = aj + bo
	am = ak + -1
	if am != 0 {
		y = y + 24
		aj = al
		ak = am
		goto G
	}
	d = al
	goto e
z:
	ac = *I(p.Add(a, v(u(l0))+104))
	if ac == 0 {
		d = r
		goto e
	}
	bk = *I(p.Add(a, v(u(l0))+100))
	s = bk
	t = 0
	ad = ac << 2
H:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 2))))
	if af < t {
		goto I
	}
	w = af
J:
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae)), 10, 2))))
	if u(ag) < u(w) {
		goto K
	}
	x = ag
L:
	ah = ad + -4
	if ah != 0 {
		s = s + 4
		t = x
		ad = ah
		goto H
	}
	d = x
	goto e
I:
	w = t
	goto J
K:
	x = w
	goto L
C:
	ao = n + -1
	aU = 10
	aV = base.I64_div_u_s(g, aU)
	bs = base.I32_wrap_i64(g-aV*aU) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 1))) = b(bs)
	A = ao
	aW = aV
	goto D
u:
	bL = *I(p.Add(a, v(u(l0))+112))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 72, 4)))
	e = bM
	goto d
t:
	ax = *I(p.Add(a, v(u(l0))+104))
	if ax == 0 {
		e = D
		goto d
	}
	bH = *I(p.Add(a, v(u(l0))+112))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 52, 4)))
	K = bJ + 14
	ay = 0
	az = ax
M:
	bK = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	aA = ay + bK
	aB = az + -1
	if aB != 0 {
		K = K + 24
		ay = aA
		az = aB
		goto M
	}
	e = aA
	goto d
s:
	ar = *I(p.Add(a, v(u(l0))+104))
	if ar == 0 {
		e = D
		goto d
	}
	bG = *I(p.Add(a, v(u(l0))+100))
	E = bG
	F = 0
	as = ar << 2
N:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 2))))
	if au < F {
		goto O
	}
	G = au
P:
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(at)), 10, 2))))
	if u(av) < u(G) {
		goto Q
	}
	J = av
R:
	aw = as + -4
	if aw != 0 {
		E = E + 4
		F = J
		as = aw
		goto N
	}
	e = J
	goto d
O:
	G = F
	goto P
Q:
	J = G
	goto R
v:
	aD = o + -1
	aZ = 10
	a0 = base.I64_div_u_s(k, aZ)
	bO = base.I32_wrap_i64(k-a0*aZ) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))) = b(bO)
	N = aD
	a1 = a0
	goto w
n:
	b4 = *I(p.Add(a, v(u(l0))+112))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 72, 4)))
	f = b5
	goto c
m:
	aM = *I(p.Add(a, v(u(l0))+104))
	if aM == 0 {
		f = P
		goto c
	}
	b0 = *I(p.Add(a, v(u(l0))+112))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 52, 4)))
	U = b2 + 14
	aN = 0
	aO = aM
S:
	b3 = i(*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))))
	aP = aN + b3
	aQ = aO + -1
	if aQ != 0 {
		U = U + 24
		aN = aP
		aO = aQ
		goto S
	}
	f = aP
	goto c
l:
	aG = *I(p.Add(a, v(u(l0))+104))
	if aG == 0 {
		f = P
		goto c
	}
	bZ = *I(p.Add(a, v(u(l0))+100))
	Q = bZ
	R = 0
	aH = aG << 2
T:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 2))))
	if aJ < R {
		goto U
	}
	S = aJ
V:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(aI)), 10, 2))))
	if u(aK) < u(S) {
		goto W
	}
	T = aK
X:
	aL = aH + -4
	if aL != 0 {
		Q = Q + 4
		R = T
		aH = aL
		goto T
	}
	f = T
	goto c
U:
	S = R
	goto V
W:
	T = S
	goto X
o:
	aS = q + -1
	a4 = 10
	a5 = base.I64_div_u_s(l, a4)
	b7 = base.I32_wrap_i64(l-a5*a4) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(b7)
	W = aS
	a6 = a5
	goto p
}
func Fn22176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, P, ax, c, Q, D, R, E, ay, az, aA, k, aB, g, d, aC i
	var T, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, q, aO, aP i
	var aQ, t, aR, V, aS, W, aT, aU, aV, aW, aX, X, Y, aY, aZ, a0 i
	var a1, a2, w, a3, Z, a4, aa, a5, a6, o, h, ab, a7, x, a8, ac i
	var ad, l, r, a9, G, ba, bb, y, bc, ae, bd, af, be, z, bf, ag i
	var bg, ah, bh, bi, bj, ai, bk, aj, ak, al, bl, bm, am, an, bn, bo i
	var bp, s, bq, ao, ap, br, bs, bt, A, n, aq, bu, H, ar, as, K i
	var bv, at, C, bw, L, bx, by, N, O i
	var bz, bA, bB, bC, bD j
	var au, av f
	_, _, _, _, _, _ = aH, aK, aR, a3, bc, bf
	aw = l3
	P = 0
	ax = m.G0
	c = ax - 64
	m.G0 = c
	Q = Fn9478(m, l1)
	a = m.M
	D = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(c+D)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = D
	R = 1
	E = Q + R
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = E
	*I(p.Add(a, v(u(c))+8)) = c + 32
	*I(p.Add(a, u(c))) = c + 36
	ay = Fn52147(m, P, D, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if ay == 0 {
		O = R
		goto e
	}
	if E == 0 {
		goto p
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	base.MemoryCopy(m, aA, l1, E)
p:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))) = b(aw)
	*I(p.Add(a, v(u(k))+8)) = l2
	*I(p.Add(a, v(u(k))+4)) = Q
	aB = *I(p.Add(a, v(u(c))+32))
	*I(p.Add(a, u(k))) = aB
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = Fn52206(m, 24, 1040)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		s = k
		goto a
	}
	if d != 0 {
		goto q
	}
	T = Fn9036(m, 4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		s = k
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 64
	return O
d:
	return 0
g:
	if q == 0 {
		O = N
		goto e
	}
	Fn9058(m, q)
	a = m.M
	O = N
	goto e
h:
	A = *I(p.Add(a, v(u(d))+4))
	n = *I(p.Add(a, v(u(g))+4))
	aq = base.I32_popcnt(n)
	if 1 < u(aq) {
		goto r
	}
	H = (n + -1) & A
i:
	ar = *I(p.Add(a, u(g)))
	as = ar + H<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if K != 0 {
		goto s
	}
	bv = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, u(d))) = bv
	*I(p.Add(a, v(u(g))+12)) = d
	*I(p.Add(a, u(as))) = g + 12
	at = *I(p.Add(a, u(d)))
	if at == 0 {
		goto j
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if 1 < u(aq) {
		goto t
	}
	L = C & (n + -1)
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(ar+L<<2)), 0, 4))) = d
j:
	by = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = by + 1
	N = 0
	goto g
u:
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = ao
	if ap == ao {
		goto v
	}
	Fn9058(m, ap)
	a = m.M
v:
	br = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < br {
		goto w
	}
	bs = *I(p.Add(a, u(e)))
	bt = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bs, bt&2147483647)
	a = m.M
w:
	Fn9058(m, d)
	a = m.M
	N = 1
	goto g
a:
	bq = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if s == 0 {
		goto x
	}
	Fn9058(m, s)
	a = m.M
x:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto d
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = k
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))) = b(aF)
	e = d + 8
	aG = *I(p.Add(a, v(u(c))+32))
	aH = Fn9646(m, e, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = k
	q = 0
z:
	*J(p.Add(a, v(u(c))+48)) = 1
	*I(p.Add(a, v(u(c))+56)) = q
	aO = 1
	*B(p.Add(a, v(u(c))+63)) = b(aO)
	*J(p.Add(a, v(u(c))+40)) = 4
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	aR = base.B2i32(t < 0)
	if t < 0 {
		goto A
	}
	V = e
B:
	aS = *I(p.Add(a, v(u(d))+12))
	if t < 0 {
		goto C
	}
	W = t
D:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	m.T0[aT].(func(*base.Module, i, i, i, i, i))(m, aP, V, W, c+48, c+40)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	bB = *J(p.Add(a, v(u(c))+48))
	*U(p.Add(a, v(u(d))+4)) = u(bB)
	*J(p.Add(a, v(u(c))+48)) = 1
	*J(p.Add(a, v(u(c))+40)) = 4
	a1 = *I(p.Add(a, v(u(g))+24))
	a2 = *I(p.Add(a, v(u(d))+8))
	w = i(*S(p.Add(a, v(u(d))+19)))
	a3 = base.B2i32(w < 0)
	if w < 0 {
		goto E
	}
	Z = e
F:
	a4 = *I(p.Add(a, v(u(d))+12))
	if w < 0 {
		goto G
	}
	aa = w
H:
	a5 = *I(p.Add(a, v(u(g))+28))
	m.T0[a5].(func(*base.Module, i, i, i, i, i))(m, a1, Z, aa, c+48, c+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto f
	}
	o = *I(p.Add(a, v(u(c))+48))
	*I(p.Add(a, v(u(d))+4)) = o
	h = *I(p.Add(a, v(u(g))+4))
	if h == 0 {
		goto c
	}
	ab = base.I32_popcnt(h)
	if 1 < u(ab) {
		goto I
	}
	x = (h + -1) & o
l:
	a8 = *I(p.Add(a, u(g)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(a8+x<<2)), 0, 4)))
	if ac == 0 {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if ad == 0 {
		goto c
	}
	l = ad
J:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if r == o {
		goto K
	}
	if 1 < u(ab) {
		goto L
	}
	G = r & (h + -1)
m:
	if G == x {
		goto n
	}
c:
	au = *F(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	bk = *I(p.Add(a, v(u(g))+20))
	av = base.F32_convert_i32_u(bk + 1)
	if h == 0 {
		goto M
	}
	if base.F32_lt(base.F32_mul(au, base.F32_convert_i32_u(h)), av) == 0 {
		goto h
	}
M:
	aj = h<<1 | (base.B2i32(u(h) < 3) | base.B2i32(h&(h+-1) != 0))
	ak = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(av, au)))
	if u(ak) < u(aj) {
		goto N
	}
	al = ak
O:
	Fn22174(m, g, al)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto f
	}
	goto h
b:
	aV = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))))
	if aX == 0 {
		goto o
	}
	X = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = X
	if Y == X {
		goto P
	}
	Fn9058(m, Y)
	a = m.M
P:
	aY = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aY {
		goto o
	}
	aZ = *I(p.Add(a, u(e)))
	a0 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
o:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	s = aW
	goto a
y:
	aJ = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	if aJ != 0 {
		m.ExcPending = 1
		goto b
	}
	m.G0 = c
	aK = Fn9042(m, i(bz))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 63, 1))) = b(aM)
	*I(p.Add(a, v(u(c))+56)) = k
	Fn9043(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	q = k
	goto z
A:
	V = aQ
	goto B
C:
	W = aS
	goto D
f:
	bm = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, v(u(e))+12)) = am
	if an == am {
		goto Q
	}
	Fn9058(m, an)
	a = m.M
Q:
	bn = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bn {
		goto R
	}
	bo = *I(p.Add(a, u(e)))
	bp = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
R:
	Fn9058(m, d)
	a = m.M
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	s = q
	goto a
E:
	Z = a2
	goto F
G:
	aa = a4
	goto H
I:
	if u(o) < u(h) {
		x = o
		goto l
	}
	a7 = base.I32_rem_u_s(o, h)
	x = a7
	goto l
n:
	ai = *I(p.Add(a, u(l)))
	if ai != 0 {
		l = ai
		goto J
	}
	goto c
K:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	bc = base.B2i32(y < 0)
	if y < 0 {
		goto S
	}
	ae = l + 8
T:
	bd = *I(p.Add(a, v(u(l))+12))
	if y < 0 {
		goto U
	}
	af = y
V:
	be = *I(p.Add(a, v(u(d))+8))
	z = i(*S(p.Add(a, v(u(d))+19)))
	bf = base.B2i32(z < 0)
	if z < 0 {
		goto W
	}
	ag = e
X:
	bg = *I(p.Add(a, v(u(d))+12))
	if z < 0 {
		goto Y
	}
	ah = z
Z:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i, i, i, i) i)(m, ba, ae, af, ag, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
	if bi == 0 {
		goto u
	}
	goto n
L:
	if u(r) < u(h) {
		G = r
		goto m
	}
	a9 = base.I32_rem_u_s(r, h)
	G = a9
	goto m
S:
	ae = bb
	goto T
U:
	af = bd
	goto V
W:
	ag = be
	goto X
Y:
	ah = bg
	goto Z
N:
	al = aj
	goto O
r:
	if u(A) < u(n) {
		H = A
		goto i
	}
	bu = base.I32_rem_u_s(A, n)
	H = bu
	goto i
s:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	*I(p.Add(a, u(d))) = bx
	*I(p.Add(a, u(K))) = d
	goto j
t:
	if u(C) < u(n) {
		L = C
		goto k
	}
	bw = base.I32_rem_u_s(C, n)
	L = bw
	goto k
}
func Fn22308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dD, c, d, dE, V, W, dF, cn, Z, dG, aa, dH, ab, dI, co, e i
	var dJ, ac, dK, cp, dL, cq, bn, bo, bp, cr, cs, ct, cu, cv, bq, cw i
	var dM, dN, dO, ad, ae, l, af, dP, A, cx, cy, dQ, C, cz, ag, dR i
	var br, ah, dS, bs, dT, bt, bu, ai, dU, aj, dV, bv, dW, dX, dY, cA i
	var ak, dZ, al, d0, am, d1, cB, f, d2, an, d3, cC, d4, cD, bw, bx i
	var by, cE, cF, cG, cH, cI, bz, cJ, d5, d6, d7, ao, ap, n, aq, d8 i
	var D, cK, cL, d9, E, cM, ar, ea, bA, as, eb, bB, ec, bC, bD, at i
	var ed, au, ee, bE, ef, eg, eh, cN, av, ei, aw, ej, ax, ek, cO, g i
	var el, ay, em, cP, en, cQ, bF, bG, bH, cR, cS, cT, cU, cV, bI, cW i
	var eo, ep, eq, az, aA, o, aB, er, F, cX, cY, es, G, cZ, aC, et i
	var bJ, aD, eu, bK, ev, bL, bM, aE, ew, aF, ex, bN, ey, ez, eA, c0 i
	var aG, eB, aH, eC, aI, eD, c1, h, eE, aJ, eF, c2, eG, c3, bO, bP i
	var bQ, c4, c5, c6, c7, c8, bR, c9, eH, eI, eJ, aK, aL, q, aM, eK i
	var H, da, db, eL, J, dc, aN, eM, bS, aO, eN, bT, eO, bU, bV, aP i
	var eP, aQ, eQ, bW, eR, eS, eT, dd, aR, eU, aS, eV, aT, eW, de, k i
	var eX, aU, eY, df, eZ, dg, bX, bY, bZ, dh, di, dj, dk, dl, b0, dm i
	var e0, e1, e2, aV, aW, r, aX, e3, K, dn, do, e4, L, dp, aY, e5 i
	var b1, aZ, e6, b2, e7, b3, b4, a0, e8, a1, e9, b5, fa, fb, b6, b7 i
	var X, x, fc, dq, fd, fe, ff, a2, a3, s, a4, fg, N, dr, ds, fh i
	var O, dt, a5, fi, b8, a6, fj, b9, fk, ca, cb, a7, fl, a8, fm, cc i
	var fn, fo, Y, y, fp, du, fq, fr, fs, a9, ba, t, bb, ft, P, dv i
	var dw, fu, Q, dx, bc, fv, cd, bd, fw, ce, fx, cf, cg, be, fy, bf i
	var fz, ch, fA, fB, z, fC, dy, dz, fD, fE, fF, fG, fH, fI, fJ, bg i
	var bh, w, bi, fK, R, dA, dB, fL, T, dC, bj, fM, ci, bk, fN, cj i
	var fO, ck, cl, bl, fP, bm, fQ, cm, fR, fS, U, fT, fU, fV i
	var fW j
	_, _, _, _, _, _, _, _, _, _ = dH, dK, d0, d3, ej, em, eC, eF, eV, eY
	dD = m.G0
	c = dD - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn22311(m, c+4, l1)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, u(l0)))
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	if dF == 0 {
		goto d
	}
	cn = *I(p.Add(a, v(u(d))+152))
	if cn == 0 {
		goto d
	}
	Z = d + 140
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	dH = base.B2i32(aa < 0)
	if aa < 0 {
		goto ak
	}
	ab = aa
al:
	dI = *I(p.Add(a, v(u(c))+4))
	if aa < 0 {
		goto am
	}
	co = c + 4
an:
	e = cn
ao:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 19, 1))))
	dK = base.B2i32(ac < 0)
	if ac < 0 {
		goto ap
	}
	cp = ac
aq:
	if cp != ab {
		goto ar
	}
	dL = *I(p.Add(a, v(u(e))+8))
	if ac < 0 {
		goto as
	}
	cq = e + 8
at:
	bn = 0
	if ab == bn {
		bq = bn
		goto j
	}
	bo = cq
	bp = co
	cr = ab
au:
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 1))))
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	if cs != ct {
		goto av
	}
	cu = 1
	cv = cr + -1
	if cv != 0 {
		bo = bo + cu
		bp = bp + cu
		cr = cv
		goto au
	}
	bq = bn
j:
	if bq == 0 {
		goto aw
	}
ar:
	cw = *I(p.Add(a, u(e)))
	if cw != 0 {
		e = cw
		goto ao
	}
d:
	dY = *I(p.Add(a, v(u(d))+104))
	if dY == 0 {
		goto e
	}
	cA = *I(p.Add(a, v(u(d))+96))
	if cA == 0 {
		goto e
	}
	ak = d + 84
	dZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	d0 = base.B2i32(al < 0)
	if al < 0 {
		goto ax
	}
	am = al
ay:
	d1 = *I(p.Add(a, v(u(c))+4))
	if al < 0 {
		goto az
	}
	cB = c + 4
aA:
	f = cA
aB:
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 19, 1))))
	d3 = base.B2i32(an < 0)
	if an < 0 {
		goto aC
	}
	cC = an
aD:
	if cC != am {
		goto aE
	}
	d4 = *I(p.Add(a, v(u(f))+8))
	if an < 0 {
		goto aF
	}
	cD = f + 8
aG:
	bw = 0
	if am == bw {
		bz = bw
		goto k
	}
	bx = cD
	by = cB
	cE = am
aH:
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bx)), 0, 1))))
	cG = i(*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))))
	if cF != cG {
		goto aI
	}
	cH = 1
	cI = cE + -1
	if cI != 0 {
		bx = bx + cH
		by = by + cH
		cE = cI
		goto aH
	}
	bz = bw
k:
	if bz == 0 {
		goto aJ
	}
aE:
	cJ = *I(p.Add(a, u(f)))
	if cJ != 0 {
		f = cJ
		goto aB
	}
e:
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 4)))
	if eh == 0 {
		goto f
	}
	cN = *I(p.Add(a, v(u(d))+208))
	if cN == 0 {
		goto f
	}
	av = d + 196
	ei = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	ej = base.B2i32(aw < 0)
	if aw < 0 {
		goto aK
	}
	ax = aw
aL:
	ek = *I(p.Add(a, v(u(c))+4))
	if aw < 0 {
		goto aM
	}
	cO = c + 4
aN:
	g = cN
aO:
	el = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	em = base.B2i32(ay < 0)
	if ay < 0 {
		goto aP
	}
	cP = ay
aQ:
	if cP != ax {
		goto aR
	}
	en = *I(p.Add(a, v(u(g))+8))
	if ay < 0 {
		goto aS
	}
	cQ = g + 8
aT:
	bF = 0
	if ax == bF {
		bI = bF
		goto l
	}
	bG = cQ
	bH = cO
	cR = ax
aU:
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 1))))
	cT = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 0, 1))))
	if cS != cT {
		goto aV
	}
	cU = 1
	cV = cR + -1
	if cV != 0 {
		bG = bG + cU
		bH = bH + cU
		cR = cV
		goto aU
	}
	bI = bF
l:
	if bI == 0 {
		goto aW
	}
aR:
	cW = *I(p.Add(a, u(g)))
	if cW != 0 {
		g = cW
		goto aO
	}
f:
	eA = *I(p.Add(a, v(u(d))+132))
	if eA == 0 {
		goto g
	}
	c0 = *I(p.Add(a, v(u(d))+124))
	if c0 == 0 {
		goto g
	}
	aG = d + 112
	eB = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	eC = base.B2i32(aH < 0)
	if aH < 0 {
		goto aX
	}
	aI = aH
aY:
	eD = *I(p.Add(a, v(u(c))+4))
	if aH < 0 {
		goto aZ
	}
	c1 = c + 4
a0:
	h = c0
a1:
	eE = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 19, 1))))
	eF = base.B2i32(aJ < 0)
	if aJ < 0 {
		goto a2
	}
	c2 = aJ
a3:
	if c2 != aI {
		goto a4
	}
	eG = *I(p.Add(a, v(u(h))+8))
	if aJ < 0 {
		goto a5
	}
	c3 = h + 8
a6:
	bO = 0
	if aI == bO {
		bR = bO
		goto m
	}
	bP = c3
	bQ = c1
	c4 = aI
a7:
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bP)), 0, 1))))
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bQ)), 0, 1))))
	if c5 != c6 {
		goto a8
	}
	c7 = 1
	c8 = c4 + -1
	if c8 != 0 {
		bP = bP + c7
		bQ = bQ + c7
		c4 = c8
		goto a7
	}
	bR = bO
m:
	if bR == 0 {
		goto a9
	}
a4:
	c9 = *I(p.Add(a, u(h)))
	if c9 != 0 {
		h = c9
		goto a1
	}
g:
	eT = *I(p.Add(a, v(u(d))+188))
	if eT == 0 {
		goto h
	}
	dd = *I(p.Add(a, v(u(d))+180))
	if dd == 0 {
		goto h
	}
	aR = d + 168
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	eV = base.B2i32(aS < 0)
	if aS < 0 {
		goto ba
	}
	aT = aS
bb:
	eW = *I(p.Add(a, v(u(c))+4))
	if aS < 0 {
		goto bc
	}
	de = c + 4
bd:
	k = dd
be:
	eX = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 19, 1))))
	eY = base.B2i32(aU < 0)
	if aU < 0 {
		goto bf
	}
	df = aU
bg:
	if df != aT {
		goto bh
	}
	eZ = *I(p.Add(a, v(u(k))+8))
	if aU < 0 {
		goto bi
	}
	dg = k + 8
bj:
	bX = 0
	if aT == bX {
		b0 = bX
		goto n
	}
	bY = dg
	bZ = de
	dh = aT
bk:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 1))))
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 0, 1))))
	if di != dj {
		goto bl
	}
	dk = 1
	dl = dh + -1
	if dl != 0 {
		bY = bY + dk
		bZ = bZ + dk
		dh = dl
		goto bk
	}
	b0 = bX
n:
	if b0 == 0 {
		goto bm
	}
bh:
	dm = *I(p.Add(a, u(k)))
	if dm != 0 {
		k = dm
		goto be
	}
h:
	b6 = *I(p.Add(a, v(u(l0))+4))
	b7 = *I(p.Add(a, u(l0)))
	X = d + 56
	x = Fn22312(m, X, c+4)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	if x == 0 {
		goto bn
	}
	dq = 1
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	fe = Fn22952(m, fd, dq)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe != 0 {
		U = dq
		goto b
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	a3 = *I(p.Add(a, u(x)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	a4 = base.I32_popcnt(s)
	if 1 < u(a4) {
		goto bo
	}
	N = (s + -1) & a2
o:
	dr = *I(p.Add(a, u(X)))
	ds = dr + N<<2
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 0, 4)))
	O = fh
bp:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if dt != x {
		O = dt
		goto bp
	}
	if O == d+68 {
		goto bq
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	if 1 < u(a4) {
		goto br
	}
	b8 = a5 & (s + -1)
p:
	if b8 == N {
		ca = a3
		goto bs
	}
bq:
	if a3 == 0 {
		goto bt
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	if 1 < u(a4) {
		goto bu
	}
	b9 = a6 & (s + -1)
q:
	if b9 == N {
		cb = a3
		goto r
	}
bt:
	*I(p.Add(a, u(ds))) = 0
	fk = *I(p.Add(a, u(x)))
	ca = fk
bs:
	if ca != 0 {
		cb = ca
		goto r
	}
	cc = 0
s:
	*I(p.Add(a, u(O))) = cc
	*I(p.Add(a, u(x))) = 0
	fn = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	*I(p.Add(a, v(u(X))+20)) = fn + -1
	Fn9758(m, x+8)
	a = m.M
	Fn9058(m, x)
	a = m.M
	fo = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))) = b(fo)
bn:
	Y = d + 28
	y = Fn22312(m, Y, c+4)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if y == 0 {
		goto bv
	}
	du = 1
	fq = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	fr = Fn22952(m, fq, du)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 0 {
		U = du
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ba = *I(p.Add(a, u(y)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	bb = base.I32_popcnt(t)
	if 1 < u(bb) {
		goto bw
	}
	P = (t + -1) & a9
t:
	dv = *I(p.Add(a, u(Y)))
	dw = dv + P<<2
	fu = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 0, 4)))
	Q = fu
bx:
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if dx != y {
		Q = dx
		goto bx
	}
	if Q == d+40 {
		goto by
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if 1 < u(bb) {
		goto bz
	}
	cd = bc & (t + -1)
u:
	if cd == P {
		cf = ba
		goto bA
	}
by:
	if ba == 0 {
		goto bB
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 4, 4)))
	if 1 < u(bb) {
		goto bC
	}
	ce = bd & (t + -1)
v:
	if ce == P {
		cg = ba
		goto w
	}
bB:
	*I(p.Add(a, u(dw))) = 0
	fx = *I(p.Add(a, u(y)))
	cf = fx
bA:
	if cf != 0 {
		cg = cf
		goto w
	}
	ch = 0
x:
	*I(p.Add(a, u(Q))) = ch
	*I(p.Add(a, u(y))) = 0
	fA = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	*I(p.Add(a, v(u(Y))+20)) = fA + -1
	Fn9758(m, y+8)
	a = m.M
	Fn9058(m, y)
	a = m.M
	fB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))) = b(fB)
bv:
	z = Fn22312(m, d, c+4)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dy = 0
	if z == dy {
		U = dy
		goto b
	}
	dz = 1
	fD = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4)))
	fE = Fn22952(m, fD, dz)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if fE != 0 {
		U = dz
		goto b
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	bh = *I(p.Add(a, u(z)))
	w = *I(p.Add(a, v(u(d))+4))
	bi = base.I32_popcnt(w)
	if 1 < u(bi) {
		goto bD
	}
	R = (w + -1) & bg
y:
	dA = *I(p.Add(a, u(d)))
	dB = dA + R<<2
	fL = *I(p.Add(a, base.MemoryEA(m, v(u(dB)), 0, 4)))
	T = fL
bE:
	dC = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if dC != z {
		T = dC
		goto bE
	}
	if T == d+12 {
		goto bF
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	if 1 < u(bi) {
		goto bG
	}
	ci = bj & (w + -1)
z:
	if ci == R {
		ck = bh
		goto bH
	}
bF:
	if bh == 0 {
		goto bI
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 4, 4)))
	if 1 < u(bi) {
		goto bJ
	}
	cj = bk & (w + -1)
A:
	if cj == R {
		cl = bh
		goto B
	}
bI:
	*I(p.Add(a, u(dB))) = 0
	fO = *I(p.Add(a, u(z)))
	ck = fO
bH:
	if ck != 0 {
		cl = ck
		goto B
	}
	cm = 0
C:
	*I(p.Add(a, u(T))) = cm
	*I(p.Add(a, u(z))) = 0
	fR = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+20)) = fR + -1
	Fn9758(m, z+8)
	a = m.M
	Fn9058(m, z)
	a = m.M
	fS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 1))) = b(fS)
	U = 0
b:
	fT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < fT {
		goto bK
	}
	fU = *I(p.Add(a, v(u(c))+4))
	fV = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, fU, fV&2147483647)
	a = m.M
bK:
	m.G0 = c + 16
	return U
i:
	return 0
c:
	U = 1
	goto b
a:
	fG = i(m.ExcTag)
	fW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	fH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < fH {
		goto bL
	}
	fI = *I(p.Add(a, v(u(c))+4))
	fJ = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, fI, fJ&2147483647)
	a = m.M
bL:
	{
		m.ExcTag = u(fG)
		m.ExcVals[0] = v(fW)
		m.ExcPending = 1
	}
	goto i
ak:
	ab = dG
	goto al
am:
	co = dI
	goto an
aw:
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	dN = Fn22952(m, dM, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(e))+4))
	ae = *I(p.Add(a, u(e)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	af = base.I32_popcnt(l)
	if 1 < u(af) {
		goto bM
	}
	A = (l + -1) & ad
D:
	cx = *I(p.Add(a, u(Z)))
	cy = cx + A<<2
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 0, 4)))
	C = dQ
bN:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if cz != e {
		C = cz
		goto bN
	}
	if C == d+152 {
		goto bO
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	if 1 < u(af) {
		goto bP
	}
	br = ag & (l + -1)
E:
	if br == A {
		bt = ae
		goto bQ
	}
bO:
	if ae == 0 {
		goto bR
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if 1 < u(af) {
		goto bS
	}
	bs = ah & (l + -1)
F:
	if bs == A {
		bu = ae
		goto G
	}
bR:
	*I(p.Add(a, u(cy))) = 0
	dT = *I(p.Add(a, u(e)))
	bt = dT
bQ:
	if bt != 0 {
		bu = bt
		goto G
	}
	bv = 0
H:
	*I(p.Add(a, u(C))) = bv
	*I(p.Add(a, u(e))) = 0
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	*I(p.Add(a, v(u(Z))+20)) = dW + -1
	Fn9757(m, e+8)
	a = m.M
	Fn9058(m, e)
	a = m.M
	dX = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(dX)
	goto d
ap:
	cp = dJ
	goto aq
as:
	cq = dL
	goto at
av:
	bq = cs - ct
	goto j
bM:
	if u(ad) < u(l) {
		A = ad
		goto D
	}
	dP = base.I32_rem_u_s(ad, l)
	A = dP
	goto D
G:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	if 1 < u(af) {
		goto bT
	}
	aj = ai & (l + -1)
I:
	if aj == A {
		bv = bu
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cx+aj<<2)), 0, 4))) = C
	dV = *I(p.Add(a, u(e)))
	bv = dV
	goto H
bP:
	if u(ag) < u(l) {
		br = ag
		goto E
	}
	dR = base.I32_rem_u_s(ag, l)
	br = dR
	goto E
bS:
	if u(ah) < u(l) {
		bs = ah
		goto F
	}
	dS = base.I32_rem_u_s(ah, l)
	bs = dS
	goto F
bT:
	if u(ai) < u(l) {
		aj = ai
		goto I
	}
	dU = base.I32_rem_u_s(ai, l)
	aj = dU
	goto I
ax:
	am = dZ
	goto ay
az:
	cB = d1
	goto aA
aJ:
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	d6 = Fn22952(m, d5, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 0 {
		goto c
	}
	ao = *I(p.Add(a, v(u(f))+4))
	ap = *I(p.Add(a, u(f)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	aq = base.I32_popcnt(n)
	if 1 < u(aq) {
		goto bU
	}
	D = (n + -1) & ao
J:
	cK = *I(p.Add(a, u(ak)))
	cL = cK + D<<2
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 4)))
	E = d9
bV:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if cM != f {
		E = cM
		goto bV
	}
	if E == d+96 {
		goto bW
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if 1 < u(aq) {
		goto bX
	}
	bA = ar & (n + -1)
K:
	if bA == D {
		bC = ap
		goto bY
	}
bW:
	if ap == 0 {
		goto bZ
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 4, 4)))
	if 1 < u(aq) {
		goto b0
	}
	bB = as & (n + -1)
L:
	if bB == D {
		bD = ap
		goto M
	}
bZ:
	*I(p.Add(a, u(cL))) = 0
	ec = *I(p.Add(a, u(f)))
	bC = ec
bY:
	if bC != 0 {
		bD = bC
		goto M
	}
	bE = 0
N:
	*I(p.Add(a, u(E))) = bE
	*I(p.Add(a, u(f))) = 0
	ef = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	*I(p.Add(a, v(u(ak))+20)) = ef + -1
	Fn9757(m, f+8)
	a = m.M
	Fn9058(m, f)
	a = m.M
	eg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(eg)
	goto e
aC:
	cC = d2
	goto aD
aF:
	cD = d4
	goto aG
aI:
	bz = cF - cG
	goto k
bU:
	if u(ao) < u(n) {
		D = ao
		goto J
	}
	d8 = base.I32_rem_u_s(ao, n)
	D = d8
	goto J
M:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	if 1 < u(aq) {
		goto b1
	}
	au = at & (n + -1)
O:
	if au == D {
		bE = bD
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cK+au<<2)), 0, 4))) = E
	ee = *I(p.Add(a, u(f)))
	bE = ee
	goto N
bX:
	if u(ar) < u(n) {
		bA = ar
		goto K
	}
	ea = base.I32_rem_u_s(ar, n)
	bA = ea
	goto K
b0:
	if u(as) < u(n) {
		bB = as
		goto L
	}
	eb = base.I32_rem_u_s(as, n)
	bB = eb
	goto L
b1:
	if u(at) < u(n) {
		au = at
		goto O
	}
	ed = base.I32_rem_u_s(at, n)
	au = ed
	goto O
aK:
	ax = ei
	goto aL
aM:
	cO = ek
	goto aN
aW:
	eo = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	ep = Fn22952(m, eo, 0)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep != 0 {
		goto c
	}
	az = *I(p.Add(a, v(u(g))+4))
	aA = *I(p.Add(a, u(g)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aB = base.I32_popcnt(o)
	if 1 < u(aB) {
		goto b2
	}
	F = (o + -1) & az
P:
	cX = *I(p.Add(a, u(av)))
	cY = cX + F<<2
	es = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 0, 4)))
	G = es
b3:
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if cZ != g {
		G = cZ
		goto b3
	}
	if G == d+208 {
		goto b4
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if 1 < u(aB) {
		goto b5
	}
	bJ = aC & (o + -1)
Q:
	if bJ == F {
		bL = aA
		goto b6
	}
b4:
	if aA == 0 {
		goto b7
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 4, 4)))
	if 1 < u(aB) {
		goto b8
	}
	bK = aD & (o + -1)
R:
	if bK == F {
		bM = aA
		goto S
	}
b7:
	*I(p.Add(a, u(cY))) = 0
	ev = *I(p.Add(a, u(g)))
	bL = ev
b6:
	if bL != 0 {
		bM = bL
		goto S
	}
	bN = 0
T:
	*I(p.Add(a, u(G))) = bN
	*I(p.Add(a, u(g))) = 0
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	*I(p.Add(a, v(u(av))+20)) = ey + -1
	Fn9757(m, g+8)
	a = m.M
	Fn9058(m, g)
	a = m.M
	ez = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(ez)
	goto f
aP:
	cP = el
	goto aQ
aS:
	cQ = en
	goto aT
aV:
	bI = cS - cT
	goto l
b2:
	if u(az) < u(o) {
		F = az
		goto P
	}
	er = base.I32_rem_u_s(az, o)
	F = er
	goto P
S:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 4, 4)))
	if 1 < u(aB) {
		goto b9
	}
	aF = aE & (o + -1)
U:
	if aF == F {
		bN = bM
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(cX+aF<<2)), 0, 4))) = G
	ex = *I(p.Add(a, u(g)))
	bN = ex
	goto T
b5:
	if u(aC) < u(o) {
		bJ = aC
		goto Q
	}
	et = base.I32_rem_u_s(aC, o)
	bJ = et
	goto Q
b8:
	if u(aD) < u(o) {
		bK = aD
		goto R
	}
	eu = base.I32_rem_u_s(aD, o)
	bK = eu
	goto R
b9:
	if u(aE) < u(o) {
		aF = aE
		goto U
	}
	ew = base.I32_rem_u_s(aE, o)
	aF = ew
	goto U
aX:
	aI = eB
	goto aY
aZ:
	c1 = eD
	goto a0
a9:
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	eI = Fn22952(m, eH, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI != 0 {
		goto c
	}
	aK = *I(p.Add(a, v(u(h))+4))
	aL = *I(p.Add(a, u(h)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4)))
	aM = base.I32_popcnt(q)
	if 1 < u(aM) {
		goto ca
	}
	H = (q + -1) & aK
V:
	da = *I(p.Add(a, u(aG)))
	db = da + H<<2
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(db)), 0, 4)))
	J = eL
cb:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if dc != h {
		J = dc
		goto cb
	}
	if J == d+124 {
		goto cc
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if 1 < u(aM) {
		goto cd
	}
	bS = aN & (q + -1)
W:
	if bS == H {
		bU = aL
		goto ce
	}
cc:
	if aL == 0 {
		goto cf
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 4, 4)))
	if 1 < u(aM) {
		goto cg
	}
	bT = aO & (q + -1)
X:
	if bT == H {
		bV = aL
		goto Y
	}
cf:
	*I(p.Add(a, u(db))) = 0
	eO = *I(p.Add(a, u(h)))
	bU = eO
ce:
	if bU != 0 {
		bV = bU
		goto Y
	}
	bW = 0
Z:
	*I(p.Add(a, u(J))) = bW
	*I(p.Add(a, u(h))) = 0
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 20, 4)))
	*I(p.Add(a, v(u(aG))+20)) = eR + -1
	Fn9757(m, h+8)
	a = m.M
	Fn9058(m, h)
	a = m.M
	eS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(eS)
	goto g
a2:
	c2 = eE
	goto a3
a5:
	c3 = eG
	goto a6
a8:
	bR = c5 - c6
	goto m
ca:
	if u(aK) < u(q) {
		H = aK
		goto V
	}
	eK = base.I32_rem_u_s(aK, q)
	H = eK
	goto V
Y:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 4, 4)))
	if 1 < u(aM) {
		goto ch
	}
	aQ = aP & (q + -1)
aa:
	if aQ == H {
		bW = bV
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(da+aQ<<2)), 0, 4))) = J
	eQ = *I(p.Add(a, u(h)))
	bW = eQ
	goto Z
cd:
	if u(aN) < u(q) {
		bS = aN
		goto W
	}
	eM = base.I32_rem_u_s(aN, q)
	bS = eM
	goto W
cg:
	if u(aO) < u(q) {
		bT = aO
		goto X
	}
	eN = base.I32_rem_u_s(aO, q)
	bT = eN
	goto X
ch:
	if u(aP) < u(q) {
		aQ = aP
		goto aa
	}
	eP = base.I32_rem_u_s(aP, q)
	aQ = eP
	goto aa
ba:
	aT = eU
	goto bb
bc:
	de = eW
	goto bd
bm:
	e0 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	e1 = Fn22952(m, e0, 0)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if e1 != 0 {
		goto c
	}
	aV = *I(p.Add(a, v(u(k))+4))
	aW = *I(p.Add(a, u(k)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	aX = base.I32_popcnt(r)
	if 1 < u(aX) {
		goto ci
	}
	K = (r + -1) & aV
ab:
	dn = *I(p.Add(a, u(aR)))
	do = dn + K<<2
	e4 = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 0, 4)))
	L = e4
cj:
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if dp != k {
		L = dp
		goto cj
	}
	if L == d+180 {
		goto ck
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if 1 < u(aX) {
		goto cl
	}
	b1 = aY & (r + -1)
ac:
	if b1 == K {
		b3 = aW
		goto cm
	}
ck:
	if aW == 0 {
		goto cn
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	if 1 < u(aX) {
		goto co
	}
	b2 = aZ & (r + -1)
ad:
	if b2 == K {
		b4 = aW
		goto ae
	}
cn:
	*I(p.Add(a, u(do))) = 0
	e7 = *I(p.Add(a, u(k)))
	b3 = e7
cm:
	if b3 != 0 {
		b4 = b3
		goto ae
	}
	b5 = 0
af:
	*I(p.Add(a, u(L))) = b5
	*I(p.Add(a, u(k))) = 0
	fa = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 20, 4)))
	*I(p.Add(a, v(u(aR))+20)) = fa + -1
	Fn9757(m, k+8)
	a = m.M
	Fn9058(m, k)
	a = m.M
	fb = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(fb)
	goto h
bf:
	df = eX
	goto bg
bi:
	dg = eZ
	goto bj
bl:
	b0 = di - dj
	goto n
ci:
	if u(aV) < u(r) {
		K = aV
		goto ab
	}
	e3 = base.I32_rem_u_s(aV, r)
	K = e3
	goto ab
ae:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b4)), 4, 4)))
	if 1 < u(aX) {
		goto cp
	}
	a1 = a0 & (r + -1)
ag:
	if a1 == K {
		b5 = b4
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dn+a1<<2)), 0, 4))) = L
	e9 = *I(p.Add(a, u(k)))
	b5 = e9
	goto af
cl:
	if u(aY) < u(r) {
		b1 = aY
		goto ac
	}
	e5 = base.I32_rem_u_s(aY, r)
	b1 = e5
	goto ac
co:
	if u(aZ) < u(r) {
		b2 = aZ
		goto ad
	}
	e6 = base.I32_rem_u_s(aZ, r)
	b2 = e6
	goto ad
cp:
	if u(a0) < u(r) {
		a1 = a0
		goto ag
	}
	e8 = base.I32_rem_u_s(a0, r)
	a1 = e8
	goto ag
bo:
	if u(a2) < u(s) {
		N = a2
		goto o
	}
	fg = base.I32_rem_u_s(a2, s)
	N = fg
	goto o
r:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	if 1 < u(a4) {
		goto cq
	}
	a8 = a7 & (s + -1)
ah:
	if a8 == N {
		cc = cb
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dr+a8<<2)), 0, 4))) = O
	fm = *I(p.Add(a, u(x)))
	cc = fm
	goto s
br:
	if u(a5) < u(s) {
		b8 = a5
		goto p
	}
	fi = base.I32_rem_u_s(a5, s)
	b8 = fi
	goto p
bu:
	if u(a6) < u(s) {
		b9 = a6
		goto q
	}
	fj = base.I32_rem_u_s(a6, s)
	b9 = fj
	goto q
cq:
	if u(a7) < u(s) {
		a8 = a7
		goto ah
	}
	fl = base.I32_rem_u_s(a7, s)
	a8 = fl
	goto ah
bw:
	if u(a9) < u(t) {
		P = a9
		goto t
	}
	ft = base.I32_rem_u_s(a9, t)
	P = ft
	goto t
w:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 4, 4)))
	if 1 < u(bb) {
		goto cr
	}
	bf = be & (t + -1)
ai:
	if bf == P {
		ch = cg
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dv+bf<<2)), 0, 4))) = Q
	fz = *I(p.Add(a, u(y)))
	ch = fz
	goto x
bz:
	if u(bc) < u(t) {
		cd = bc
		goto u
	}
	fv = base.I32_rem_u_s(bc, t)
	cd = fv
	goto u
bC:
	if u(bd) < u(t) {
		ce = bd
		goto v
	}
	fw = base.I32_rem_u_s(bd, t)
	ce = fw
	goto v
cr:
	if u(be) < u(t) {
		bf = be
		goto ai
	}
	fy = base.I32_rem_u_s(be, t)
	bf = fy
	goto ai
bD:
	if u(bg) < u(w) {
		R = bg
		goto y
	}
	fK = base.I32_rem_u_s(bg, w)
	R = fK
	goto y
B:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(cl)), 4, 4)))
	if 1 < u(bi) {
		goto cs
	}
	bm = bl & (w + -1)
aj:
	if bm == R {
		cm = cl
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(dA+bm<<2)), 0, 4))) = T
	fQ = *I(p.Add(a, u(z)))
	cm = fQ
	goto C
bG:
	if u(bj) < u(w) {
		ci = bj
		goto z
	}
	fM = base.I32_rem_u_s(bj, w)
	ci = fM
	goto z
bJ:
	if u(bk) < u(w) {
		cj = bk
		goto A
	}
	fN = base.I32_rem_u_s(bk, w)
	cj = fN
	goto A
cs:
	if u(bl) < u(w) {
		bm = bl
		goto aj
	}
	fP = base.I32_rem_u_s(bl, w)
	bm = fP
	goto aj
}
func Fn22343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aJ, c, y, f, aK, ag, n, ah, aL, t, aM, ai, aj, r, s i
	var aN, z, aO, ak, b, A, aP, al, aQ, aR, aS, aT, am, aU, aV, an i
	var aW, aX, aY, aZ, a0, ao, a1, a2, a3, a4, ap, a5, a6, aq, a7, a8 i
	var a9, ba, d, bb, bc, C, ar, bd, D, as, g, at, E, be, bf, bg i
	var au, o, bh, F, G, bi, bj, H, av, w, aw, K, ax, L, bk, N i
	var O, bl, P, Q, R, bm, bn, ay, bo, bp, bq, br, bs, bt, bu, bv i
	var az, bw, bx, aA, by, bz, bA, bB, e, bC, bD, T, aB, bE, U, aC i
	var h, aD, V, bF, bG, bH, aE, q, bI, W, X, bJ, bK, Y, aF, x i
	var aG, Z, aH, aa, bL, ab, ac, bM, ad, ae, af, bN, bO, aI, bP, bQ i
	var bR, bS, bT, bU, bV i
	var bW, bX, bY j
	_, _, _, _, _, _, _ = aY, bo, br, bt, bP, bS, bU
	l = 0
	aJ = m.G0
	c = aJ - 48
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == l {
		b = l
		goto b
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 11, 1))))
	if ag < 0 {
		goto o
	}
	n = ag
p:
	ah = base.I32_popcnt(f)
	if 1 < u(ah) {
		goto q
	}
	t = (f + -1) & n
f:
	aM = *I(p.Add(a, u(l1)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(aM+t<<2)), 0, 4)))
	if ai == 0 {
		b = l
		goto b
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if aj == 0 {
		b = l
		goto b
	}
	r = aj
r:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == n {
		goto s
	}
	if 1 < u(ah) {
		goto t
	}
	z = s & (f + -1)
g:
	if z != t {
		b = l
		goto b
	}
u:
	ak = *I(p.Add(a, u(r)))
	if ak != 0 {
		r = ak
		goto r
	}
	b = l
b:
	if b == 0 {
		goto c
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aP = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 52, 4)))
	m.T0[aR].(func(*base.Module, i, i))(m, al, 9)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, v(u(l0))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 336, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 347, 1))))
	if aV < 0 {
		goto v
	}
	an = A + 336
w:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 56, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, am, an)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, v(u(l0))+4))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4)))
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 88, 4)))
	m.T0[a2].(func(*base.Module, i, j))(m, ao, bW)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if a6 < 0 {
		goto x
	}
	aq = b + 40
y:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 60, 4)))
	a9 = m.T0[a8].(func(*base.Module, i, i) i)(m, ap, aq)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto h
	}
	d = Fn9626(m, c+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = 0
	ar = Fn64572(m, bc, 65536, C, C)
	a = m.M
	if ar == C {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = 2
z:
	bd = *I(p.Add(a, u(d)))
	D = 0
	as = Fn64572(m, bd, 2, D, D)
	a = m.M
	if as == D {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 13415
A:
	g = 38
B:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[1]))), 0, 1))))
	if at == 47 {
		goto i
	}
	if at == 92 {
		goto i
	}
	g = g + -1
	goto B
c:
	m.G0 = c + 48
	return base.B2i32(b == 0)
o:
	n = aK
	goto p
q:
	if u(n) < u(f) {
		t = n
		goto f
	}
	aL = base.I32_rem_u_s(n, f)
	t = aL
	goto f
s:
	aO = Fn22321(m, r+8, y)
	a = m.M
	if aO == 0 {
		goto u
	}
	b = r
	goto b
t:
	if u(s) < u(f) {
		z = s
		goto g
	}
	aN = base.I32_rem_u_s(s, f)
	z = aN
	goto g
a:
	return 0
v:
	an = aU
	goto w
h:
	bv = *I(p.Add(a, v(u(l0))+4))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if bx < 0 {
		goto C
	}
	aA = b + 52
D:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 72, 4)))
	bA = m.T0[bz].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto c
	}
	e = Fn9626(m, c+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	T = 0
	aB = Fn64572(m, bD, 65536, T, T)
	a = m.M
	if aB == T {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = 2
E:
	bE = *I(p.Add(a, u(e)))
	U = 0
	aC = Fn64572(m, bE, 2, U, U)
	a = m.M
	if aC == U {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 13416
F:
	h = 38
G:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 1))))
	if aD == 47 {
		goto j
	}
	if aD == 92 {
		goto j
	}
	h = h + -1
	goto G
x:
	aq = a5
	goto y
i:
	E = 0
	if g == 28 {
		goto H
	}
	if g != 18 {
		o = E
		goto d
	}
H:
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[2]))), 0, 1))))
	if be != 112 {
		o = E
		goto d
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if bf != 108 {
		o = E
		goto d
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 1))))
	if bg == 95 {
		goto I
	}
	au = 0
J:
	o = au
d:
	if o == 0 {
		goto k
	}
	bh = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, bh, 512, F, F)
	a = m.M
	if G == F {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = o
	bi = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = bi
k:
	bj = *I(p.Add(a, u(d)))
	H = 0
	av = Fn64572(m, bj, 128, H, H)
	a = m.M
	if av == H {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8))) = 1192
K:
	w = 38
L:
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[1]))), 0, 1))))
	if aw == 47 {
		goto l
	}
	if aw == 92 {
		goto l
	}
	K = -1
	ax = w + K
	if ax != K {
		w = ax
		goto L
	}
	L = K
M:
	bk = *I(p.Add(a, u(d)))
	N = 0
	O = Fn64572(m, bk, 64, N, N)
	a = m.M
	if O == N {
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 37 - L
	*I(p.Add(a, u(O))) = L + 515360
N:
	bl = *I(p.Add(a, u(d)))
	P = 0
	Q = Fn64572(m, bl, 256, P, P)
	a = m.M
	if Q == P {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = 10
	*I(p.Add(a, u(Q))) = 1466707
O:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(R)), 11, 1))))
	if bn < 0 {
		goto P
	}
	ay = R
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = ay
	bo = Fn9627(m, d, 13415, c+16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto R
	}
	bt = Fn9629(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto h
I:
	au = 305676
	goto J
R:
	bq = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = Fn9629(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
l:
	L = w
	goto M
P:
	ay = bm
	goto Q
C:
	aA = bw
	goto D
j:
	V = 0
	if h == 28 {
		goto S
	}
	if h != 18 {
		q = V
		goto e
	}
S:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if bF != 112 {
		q = V
		goto e
	}
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if bG != 108 {
		q = V
		goto e
	}
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 1))))
	if bH == 95 {
		goto T
	}
	aE = 0
U:
	q = aE
e:
	if q == 0 {
		goto m
	}
	bI = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bI, 512, W, W)
	a = m.M
	if X == W {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = q
	bJ = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = bJ
m:
	bK = *I(p.Add(a, u(e)))
	Y = 0
	aF = Fn64572(m, bK, 128, Y, Y)
	a = m.M
	if aF == Y {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = 1195
V:
	x = 38
W:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[1]))), 0, 1))))
	if aG == 47 {
		goto n
	}
	if aG == 92 {
		goto n
	}
	Z = -1
	aH = x + Z
	if aH != Z {
		x = aH
		goto W
	}
	aa = Z
X:
	bL = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, bL, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 37 - aa
	*I(p.Add(a, u(ac))) = aa + 515360
Y:
	bM = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, bM, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 10
	*I(p.Add(a, u(ae))) = 1466707
Z:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bO = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 11, 1))))
	if bO < 0 {
		goto aa
	}
	aI = af
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aI
	bP = Fn9627(m, e, 13416, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto ac
	}
	bU = Fn9629(m, e)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
T:
	aE = 305676
	goto U
ac:
	bR = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bS = Fn9629(m, e)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
n:
	aa = x
	goto X
aa:
	aI = bN
	goto ab
}
func Fn22480(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, z, c, d, q, e, r, A, C, D i
	var E, F, s, G, t, H, J, w, K, L, N, O, P, f, x, y i
	var g i
	_, _ = K, N
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = h
	b = 1
	l = h
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		y = b
		goto d
	}
	z = *I(p.Add(a, v(u(n))+4))
	c = b
	d = z
	q = o << 2
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 380, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		w = 0
		goto f
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch F + -12 {
	case 0:
		s = 116
		goto b
	default:
		t = 64
	case 4, 5:
		goto g
	}
h:
	H = *I(p.Add(a, u(j)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 444, 4)))
	w = base.B2i32(t == J)
f:
	if w != l {
		f = c
		goto i
	}
	if c&1 != 0 {
		goto j
	}
	K = Fn9813(m, l1, 44)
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
j:
	Fn21475(m, e, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
i:
	x = q + -4
	if x != 0 {
		c = f
		d = d + 4
		q = x
		goto e
	}
	y = f
d:
	g = 1
	if k&g == 0 {
		k = g
		b = y
		l = g
		goto c
	}
	return
a:
	return
b:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e+s)), 0, 4)))
	t = G
	goto h
g:
	s = 100
	goto b
}
func Fn22621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, h, b, e, f, j, k, l, n, o, q, g i
	_, _ = k, n
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d == 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(c))+4))
	b = h
	e = d << 2
	f = 1
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f&1 != 0 {
		goto d
	}
	k = Fn9813(m, l2, 44)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9813(m, l1, 44)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	Fn21475(m, j, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = e + -4
	if g != 0 {
		b = b + 4
		e = g
		f = 0
		goto c
	}
b:
	return
a:
	return
}
func Fn22887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, c, V, e, W, X, Y, t, w, x, Z, y, aa, z, ab, A i
	var ac, C, ad, D, ae, E, af, F, ag, ah, ai, G, K, aj, ak, al i
	var am, L, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, l, aU, aV, aW, aX, aY, q, aZ, a0, N, a1, a2, O i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, g, n i
	var P, r, Q, bh, bi, f, bj, bk, bl, R, bm, bn, bo, bp, bq, s i
	var br i
	var bs, S, T, o, d, bt, bu, bv j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ak, ap, at, av, ay, aB, aE, aG, aK, aM, aP, aR, aV, aX, aZ, a1
	_, _, _, _, _, _ = a3, a5, a7, ba, bc, bf
	U = m.G0
	c = U - 144
	m.G0 = c
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	if V&1 == 0 {
		goto k
	}
	e = Fn22387(m, l2, 11, 1024)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	X = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(X)
	Y = 2309
	*H(p.Add(a, u(e))) = h(Y)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if t&2 != 0 {
		goto l
	}
	w = 95
m:
	if t&1 != 0 {
		goto n
	}
	x = w
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(x)
	Z = *I(p.Add(a, v(u(l0))+12))
	if Z&8 != 0 {
		goto p
	}
	y = 95
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(y)
	aa = *I(p.Add(a, v(u(l0))+12))
	if aa&260 != 0 {
		goto r
	}
	z = 95
s:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))) = b(z)
	ab = *I(p.Add(a, v(u(l0))+12))
	if ab&32 != 0 {
		goto t
	}
	A = 95
u:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(A)
	ac = *I(p.Add(a, v(u(l0))+12))
	if ac&16 != 0 {
		goto v
	}
	C = 95
w:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))) = b(C)
	ad = *I(p.Add(a, v(u(l0))+12))
	if ad&64 != 0 {
		goto x
	}
	D = 95
y:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 1))) = b(D)
	ae = *I(p.Add(a, v(u(l0))+12))
	if ae&128 != 0 {
		goto z
	}
	E = 95
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9, 1))) = b(E)
	af = *I(p.Add(a, v(u(l0))+12))
	if af&512 != 0 {
		goto B
	}
	F = 95
C:
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(F)
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1880, 4)))
	if ag != 2 {
		goto c
	}
	ah = i(*B(p.Add(a, v(u(l0))+8)))
	if ah&2 == 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 204, 4)))
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(K)
	*I(p.Add(a, v(u(c))+24)) = 110
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = K
	*I(p.Add(a, v(u(c))+12)) = c + 32
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if aj == 0 {
		goto D
	}
	ak = Fn28764(m, c+12, 1533407, 32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+24))
	L = am << 3
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[5]))), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(k[6]))), 0, 4)))
	ap = Fn28764(m, c+12, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
D:
	if G != 0 {
		goto g
	}
	ar = *I(p.Add(a, v(u(l0))+12))
	if ar&1 == 0 {
		goto g
	}
	as = *I(p.Add(a, v(u(c))+16))
	if as == 0 {
		goto E
	}
	at = Fn28764(m, c+12, 1536772, 2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
E:
	av = Fn28764(m, c+12, 850847, 17)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, v(u(l0))+13)))
	if ax&1 == 0 {
		goto h
	}
	ay = Fn28764(m, c+12, 773636, 25)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+20))
	if aA == 0 {
		goto h
	}
	aB = Fn28764(m, c+12, 1409934, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
h:
	aD = *I(p.Add(a, v(u(l0))+20))
	switch aD {
	case 0:
		goto b
	case 1:
		goto F
	default:
	}
	aG = Fn28764(m, c+12, 914911, 11)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	S = 1
	be = *I(p.Add(a, v(u(c))+16))
	if be != 0 {
		goto G
	}
	n = 0
	o = S
d:
	d = o + base.I64_extend_i32_u(n)
	if 251 <= v(d) {
		goto H
	}
	r = 2
i:
	Q = Fn22387(m, l2, r, 1024)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(bi)
	f = Q + 1
	if 250 < v(d) {
		goto I
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
e:
	R = *I(p.Add(a, v(u(c))+12))
	Fn22884(m, l2, R, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bq = i(*B(p.Add(a, v(u(c))+28)))
	if bq != 1 {
		goto c
	}
	Fn9058(m, R)
	a = m.M
c:
	s = 0
	*B(p.Add(a, v(u(l0))+5)) = b(s)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = s
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = br
	m.G0 = c + 144
	return s
f:
	return 0
l:
	w = 73
	goto m
n:
	x = 84
	goto o
p:
	y = 114
	goto q
r:
	z = 82
	goto s
t:
	A = 119
	goto u
v:
	C = 87
	goto w
x:
	D = 115
	goto y
z:
	E = 83
	goto A
B:
	F = 76
	goto C
a:
	bn = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bo != 1 {
		goto J
	}
	bp = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bp)
	a = m.M
J:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto f
g:
	aI = *I(p.Add(a, v(u(l0))+20))
	if aI == 0 {
		goto j
	}
	aJ = *I(p.Add(a, v(u(c))+16))
	if aJ == 0 {
		goto K
	}
	aK = Fn28764(m, c+12, 1536772, 2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
K:
	aM = Fn28764(m, c+12, 1531777, 16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l0))+20))
	if aO != 1 {
		goto L
	}
	aP = Fn28764(m, c+12, 753952, 9)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	if G == 0 {
		goto b
	}
	aT = *I(p.Add(a, v(u(l0))+12))
	if aT&1 == 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l1))+v(k[7])))
	aU = *I(p.Add(a, v(u(c))+16))
	if aU == 0 {
		goto M
	}
	aV = Fn28764(m, c+12, 1536772, 2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
M:
	aX = Fn28764(m, c+12, 772564, 8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 44, 4)))
	if q < 1 {
		goto b
	}
	aZ = Fn28764(m, c+12, 1498851, 2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	N = l + 52
	a1 = Fn28764(m, c+12, N, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	if O < 1 {
		goto N
	}
	a3 = Fn28764(m, c+12, 1494439, 3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn28764(m, c+12, N+q, O)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
N:
	a7 = Fn28764(m, c+12, 1498852, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l))+40))
	if a9 == 1 {
		goto b
	}
	ba = Fn28764(m, c+12, 1409934, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bs = j(*I(p.Add(a, v(u(l))+40)))
	bc = Fn28765(m, c+12, bs)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
F:
	aE = Fn28764(m, c+12, 753951, 10)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
L:
	aR = Fn28764(m, c+12, 914912, 10)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
G:
	bf = Fn28764(m, c+12, 1026634, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(c))+16))
	if u(g) < 251 {
		n = g
		o = S
		goto d
	}
	if !(65536 <= u(g)) {
		n = g
		o = 3
		goto d
	}
	if u(g) < 16777216 {
		goto O
	}
	T = 9
P:
	n = g
	o = T
	goto d
O:
	T = 4
	goto P
H:
	if !(65536 <= v(d)) {
		r = 4
		goto i
	}
	if v(d) < 16777216 {
		goto Q
	}
	P = 10
R:
	r = P
	goto i
Q:
	P = 5
	goto R
I:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 2))) = h(d)
		bj = 252
		*B(p.Add(a, u(f))) = b(bj)
		goto e
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(d)
		bk = 253
		*B(p.Add(a, u(f))) = b(bk)
		bt = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(bt)
		bu = j(v(d) >> 8)
		*B(p.Add(a, v(u(f))+2)) = b(bu)
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 8))) = d
	bl = 254
	*B(p.Add(a, u(f))) = b(bl)
	goto e
}
func Fn23217(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, V, c, l, f, k, t, w, W, x, X, Y, n, e, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, an, ao, ap i
	var aq, ar, as, at, au, z, av, aw, ax, ay, A, C, az, D, o, E i
	var aA, aB, aC, aD, aE, aF, F, G, aG, K, q, L, N, O, P, Q i
	var aH, R, r, S i
	var d, T, U, g, aI j
	_, _, _, _, _, _ = ak, ao, as, aw, aA, aE
	s = 0
	V = m.G0
	c = V - 2432
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 1))) = b(s)
	*I(p.Add(a, v(u(c))+688)) = s
	*J(p.Add(a, v(u(c))+680)) = 0
	base.MemoryFill(m, c+592, i(0), i(84))
	base.MemoryFill(m, c+696, i(0), i(84))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2316, 4))) = l
	*H(p.Add(a, v(u(c))+796)) = h(l)
	*I(p.Add(a, v(u(c))+792)) = l
	*J(p.Add(a, v(u(c))+784)) = -1
	base.MemoryFill(m, c+800, i(0), i(1514))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2344)), 0, 1))) = b(f)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2364)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2372)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2384)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2389)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2408)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2416)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2424)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2336, 8))) = d
	T = 2199023256064
	*J(p.Add(a, v(u(c))+2328)) = T
	k = 18399584
	*I(p.Add(a, v(u(c))+2324)) = k
	*I(p.Add(a, v(u(c))+2320)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2352, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2356, 8))) = d
	t = 4192
	*I(p.Add(a, v(u(c))+2348)) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2376, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2400, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+28)) = d
	*J(p.Add(a, v(u(c))+20)) = T
	*I(p.Add(a, v(u(c))+16)) = k
	*I(p.Add(a, v(u(c))+12)) = k
	*I(p.Add(a, v(u(c))+8)) = f
	*J(p.Add(a, u(c))) = d
	*I(p.Add(a, v(u(c))+44)) = f
	*J(p.Add(a, v(u(c))+48)) = d
	*I(p.Add(a, v(u(c))+40)) = t
	base.MemoryFill(m, c+96, i(0), i(69))
	base.MemoryFill(m, c+168, i(0), i(68))
	U = *J(p.Add(a, base.MemoryEA(m, 0, 10275256, 8)))
	*J(p.Add(a, v(u(c))+244)) = U
	*J(p.Add(a, v(u(c))+236)) = U
	base.MemoryFill(m, c+256, i(0), i(137))
	base.MemoryFill(m, c+396, i(0), i(65))
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+480)), 0, 1))) = b(w)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+472)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 1))) = b(w)
	*J(p.Add(a, v(u(c))+464)) = g
	*J(p.Add(a, v(u(c))+488)) = g
	base.MemoryFill(m, c+516, i(0), i(69))
	*I(p.Add(a, v(u(c))+636)) = l1
	*I(p.Add(a, v(u(c))+592)) = c
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	x = l0 + 12
	X = Fn16374(m, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	n = 0
	e = Fn11099(m, x, c, W, X, n, n, n)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 336, 4)))
	m.T0[ab].(func(*base.Module, i, i))(m, e, c+592)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, u(e)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 216, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, e, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, u(e)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 316, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn28764(m, l2, 1529737, 9)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+72))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 16, 4)))
	an = Fn9478(m, y)
	a = m.M
	ao = Fn28764(m, l2, y, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, v(u(l0))+72))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 12, 1))))
	if ar&32 != 0 {
		goto b
	}
	as = Fn28764(m, l2, 1534288, 9)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, v(u(l0))+72))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	av = Fn9478(m, z)
	a = m.M
	aw = Fn28764(m, l2, z, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	aC = *I(p.Add(a, u(e)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	F = *I(p.Add(a, v(u(c))+8))
	if F == 0 {
		goto d
	}
	G = 0
	*I(p.Add(a, v(u(c))+8)) = G
	aG = *I(p.Add(a, v(u(c))+24))
	*I(p.Add(a, v(u(c))+20)) = aG
	*I(p.Add(a, v(u(c))+32)) = G
	K = 18399584
	*I(p.Add(a, v(u(c))+16)) = K
	*I(p.Add(a, v(u(c))+12)) = K
	q = F
e:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	a = m.M
	if L != 0 {
		q = L
		goto e
	}
d:
	N = *I(p.Add(a, v(u(c))+2376))
	O = 0
	*I(p.Add(a, v(u(c))+2376)) = O
	if N == O {
		goto f
	}
	Fn9058(m, N)
	a = m.M
f:
	P = *I(p.Add(a, v(u(c))+2316))
	if P == 0 {
		goto g
	}
	Q = 0
	*I(p.Add(a, v(u(c))+2316)) = Q
	aH = *I(p.Add(a, v(u(c))+2332))
	*I(p.Add(a, v(u(c))+2328)) = aH
	*I(p.Add(a, v(u(c))+2340)) = Q
	R = 18399584
	*I(p.Add(a, v(u(c))+2324)) = R
	*I(p.Add(a, v(u(c))+2320)) = R
	r = P
h:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if S != 0 {
		r = S
		goto h
	}
g:
	m.G0 = c + 2432
	return
a:
	ay = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if A == 0 {
		goto i
	}
	C = 0
	*I(p.Add(a, v(u(c))+8)) = C
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	*I(p.Add(a, v(u(c))+20)) = az
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = C
	D = 18399584
	*I(p.Add(a, v(u(c))+16)) = D
	*I(p.Add(a, v(u(c))+12)) = D
	o = A
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, o)
	a = m.M
	if E != 0 {
		o = E
		goto j
	}
i:
	aA = Fn14699(m, c+592)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
c:
	return
}
func Fn25225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ai, c, E, f, aj, F, ak, s, al, am, an, ao, ap, t, aq i
	var G, d, ar, as, K, at, au, av, aw, w, ax, ay, az, aA, aB, aC i
	var aD, L, x, aE, g, aF, aG, aH, N, aI, o, l, y, O, aJ, aK i
	var aL, aM, aN, P, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, Q, ba, bb, R, bc, S i
	var T, bd, be, bf, bg, V, W, q, X, Y, bh, bi, bj, bk, bl, Z i
	var aa, bm, ab, z, ac, ad, ae, bn, af, A, ag i
	var n, C, ah, bo, D, r, bp, bq, br, bs j
	_, _, _, _, _, _, _, _, _, _ = am, ao, av, ay, aA, aG, aT, aX, a4, bj
	e = 0
	n = 0
	ai = m.G0
	c = ai - 704
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = n
	*J(p.Add(a, v(u(c))+56)) = 8796093024256
	E = 18399584
	*I(p.Add(a, v(u(c))+52)) = E
	*I(p.Add(a, v(u(c))+48)) = E
	*J(p.Add(a, v(u(c))+40)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4))) = e
	*I(p.Add(a, v(u(c))+76)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 8))) = n
	*I(p.Add(a, v(u(c))+640)) = e
	*I(p.Add(a, v(u(c))+112)) = e
	*B(p.Add(a, v(u(c))+110)) = b(e)
	*H(p.Add(a, v(u(c))+108)) = h(e)
	*I(p.Add(a, v(u(c))+96)) = 14814388
	*I(p.Add(a, v(u(c))+100)) = c + 96
	*I(p.Add(a, base.MemoryEA(m, v(u(c+680)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 692, 4))) = e
	*J(p.Add(a, v(u(c))+684)) = 1
	*I(p.Add(a, v(u(c))+92)) = e
	*I(p.Add(a, v(u(c))+84)) = e
	*I(p.Add(a, v(u(c))+88)) = c + 92
	*J(p.Add(a, v(u(c))+672)) = n
	*I(p.Add(a, v(u(c))+628)) = e
	*B(p.Add(a, v(u(c))+116)) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	Fn25221(m, f, l0, c+40, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = 0
	*I(p.Add(a, v(u(c))+668)) = F
	*I(p.Add(a, v(u(l0))+v(k[8]))) = c + 40
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = C
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(F)
	*J(p.Add(a, v(u(c))+8)) = C
	ak = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+36)) = ak
	s = Fn9798(m, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s == 0 {
		goto e
	}
	am = Fn14813(m, s, 311043, 7, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 696, 4))) = s
	ao = Fn12334(m, c+8, c+696)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = Fn9798(m, 128)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	G = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 700, 4))) = G
	*I(p.Add(a, v(u(c))+696)) = 433923
	ah = 0
	d = Fn12990(m, t)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = ah
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = ah
	*I(p.Add(a, u(d))) = 9948728
	ar = 8
	*B(p.Add(a, v(u(d))+98)) = b(ar)
	*I(p.Add(a, v(u(d))+80)) = G
	as = i(*B(p.Add(a, v(u(d))+107)))
	if as&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+80)) = 5
g:
	bo = *J(p.Add(a, base.MemoryEA(m, v(u(c+696)), 0, 8)))
	K = 1
	*B(p.Add(a, v(u(d))+103)) = b(K)
	*B(p.Add(a, v(u(d))+64)) = b(K)
	*J(p.Add(a, v(u(d))+56)) = bo
	at = 1
	*B(p.Add(a, v(u(d))+107)) = b(at)
	au = 3
	*B(p.Add(a, v(u(d))+98)) = b(au)
	*I(p.Add(a, u(d))) = 10284176
f:
	*I(p.Add(a, v(u(c))+696)) = t
	av = Fn12334(m, c+8, c+696)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	w = Fn9798(m, 128)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	ay = Fn14813(m, w, 426314, 512, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(c))+696)) = w
	aA = Fn12334(m, c+8, c+696)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn24164(m, l0, c+8, 5)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+1024))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 64, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 68, 4)))
	g = Fn24176(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn25543(m, x, l0, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = c + 116
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	o = aC
	l = aI
	D = 0
b:
	if o&1 != 0 {
		goto i
	}
	if l == 0 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 236, 4)))
	O = 0
	aJ = *I(p.Add(a, v(u(l))+232))
	if i(u(l1)>>(uint(aJ)%32))&1 == O {
		o = O
		l = y
		goto b
	}
	r = D + 1
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 104, 8)))
	if v(r) <= v(bp) {
		o = 0
		l = y
		D = r
		goto b
	}
	bq = *J(p.Add(a, v(u(x))+96))
	if v(bq) < v(r) {
		goto d
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 88, 4)))
	m.T0[aL].(func(*base.Module, i))(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l))+232))
	P = aN << 3
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 10754816, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 10754820, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	aR = *I(p.Add(a, u(g)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 48, 4)))
	aT = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, g, aO, aP, aQ)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	br = j(*U(p.Add(a, v(u(l))+220)))
	aV = *I(p.Add(a, u(g)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 36, 4)))
	aX = m.T0[aW].(func(*base.Module, i, j, i) i)(m, g, br, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l))+200))
	a0 = *I(p.Add(a, v(u(l))+204))
	a1 = *I(p.Add(a, k[0]))
	a2 = *I(p.Add(a, u(g)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 48, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i, i, i) i)(m, g, aZ, a0, a1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(g)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 92, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = a8
	l = y
	D = r
	goto b
c:
	ad = *I(p.Add(a, v(u(c))+44))
	if ad == 0 {
		goto j
	}
	ae = 0
	*I(p.Add(a, v(u(c))+44)) = ae
	bn = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+56)) = bn
	*I(p.Add(a, v(u(c))+68)) = ae
	af = 18399584
	*I(p.Add(a, v(u(c))+52)) = af
	*I(p.Add(a, v(u(c))+48)) = af
	A = ad
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, A)
	a = m.M
	if ag != 0 {
		A = ag
		goto k
	}
j:
	m.G0 = c + 704
	return o & 1
a:
	bl = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if Z == 0 {
		goto l
	}
	aa = 0
	*I(p.Add(a, v(u(c))+44)) = aa
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	*I(p.Add(a, v(u(c))+56)) = bm
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = aa
	ab = 18399584
	*I(p.Add(a, v(u(c))+52)) = ab
	*I(p.Add(a, v(u(c))+48)) = ab
	z = Z
m:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, z)
	a = m.M
	if ac != 0 {
		z = ac
		goto m
	}
l:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
	return 0
i:
	R = *I(p.Add(a, v(u(l0))+v(k[8])))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = 0
	*I(p.Add(a, v(u(l0))+v(k[8]))) = bc
	S = c + 632
	T = *I(p.Add(a, v(u(c))+640))
	bd = i(*B(p.Add(a, v(u(l0))+v(k[9]))))
	if bd != 1 {
		goto n
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if be == 4 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 600, 4))) = T
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, v(u(f))+592)) = bf
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+596)), 0, 1))) = b(bg)
	V = 0
	*B(p.Add(a, v(u(f))+597)) = b(V)
	W = f + 76
	q = V
p:
	X = W + q
	if q == 511 {
		goto q
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(Y)
	if Y != 0 {
		q = q + 1
		goto p
	}
r:
	bi = Fn9478(m, W)
	a = m.M
	*I(p.Add(a, v(u(f))+72)) = 3
	*I(p.Add(a, v(u(f))+588)) = bi
o:
	goto c
s:
	Q = *I(p.Add(a, v(u(l0))+v(k[8])))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = 0
	*I(p.Add(a, v(u(l0))+v(k[8]))) = ba
	Fn24192(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
d:
	goto s
n:
	bj = Fn25216(m, f, l0, T, S, 2, N)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
q:
	bh = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(bh)
	goto r
}
func Fn25235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ap, aq, l, s, ar, as, at, au, K, t, av, aw, ax, ay, az, aA i
	var f, aB, w, aC, aD, aE, aF, aG, L, c, d, x, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, N, aX, O, P i
	var Q, R, aY, g, aZ, a0, a1, e, a2, y, a3, S, a4, a5, a6, a7 i
	var T, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, n, V i
	var bl, bm, bn, bo, bp, bq, W, br, bs, X, bt, bu, bv, bw, Y, bx i
	var Z, z, aa, o, A, ab, by, ac, bz, bA, bB, bC, ad, bD, ae, bE i
	var C, D, bF, bG, bH, bI, bJ, af, bK, bL, bM, ag, bN, ah, E, ai i
	var q, F, aj, bO, ak, bP, bQ, bR, bS, al, bT, am, bU, G, H, bV i
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb i
	var cc i
	var cd, r, ce, h, cf, cg, ch, ci, cj, an, ao j
	ap = 0
	aq = m.G0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cd = *J(p.Add(a, base.MemoryEA(m, 0, 14768932, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 4316, 8))) = cd
	s = *I(p.Add(a, v(u(l))+v(k[10])))
	if s == ap {
		goto i
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 108, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(3300), 4))), u(at))
i:
	K = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 6096, 4))) = K
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 520, 4)))
	r = -1
	av = *I(p.Add(a, v(u(l0))+432))
	if av == K {
		goto j
	}
	aw = i(*B(p.Add(a, v(u(l0))+396)))
	if aw&1 == 0 {
		h = r
		goto d
	}
j:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if ax != 0 {
		h = r
		goto d
	}
	if t != 0 {
		h = r
		goto d
	}
	ay = *I(p.Add(a, u(l0)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 496, 1))))
	if az != 0 {
		h = r
		goto d
	}
	ce = *J(p.Add(a, v(u(l0))+160))
	h = ce
d:
	aA = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	w = *I(p.Add(a, v(u(f))+4))
	if u(aB-w) < 104 {
		goto k
	}
	*I(p.Add(a, v(u(f))+4)) = w + 104
	L = f
	c = w
l:
	d = l0 + 272
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = cf
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 8))) = cg
	*J(p.Add(a, v(u(c))+4)) = 0
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ch
	x = 0
	*I(p.Add(a, v(u(c))+12)) = x
	*I(p.Add(a, u(c))) = L
	aH = *I(p.Add(a, v(u(d))+16))
	*I(p.Add(a, v(u(c))+16)) = aH
	ci = *J(p.Add(a, v(u(d))+32))
	*J(p.Add(a, v(u(c))+32)) = ci
	aI = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, v(u(c))+40)) = aI
	aJ = *I(p.Add(a, v(u(d))+52))
	*I(p.Add(a, v(u(c))+52)) = aJ
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(aK)
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = aL
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(aM)
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = aN
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(aO)
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 81, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 81, 1))) = b(aP)
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 82, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))) = b(aQ)
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 83, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 83, 1))) = b(aR)
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 1))) = b(aS)
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 85, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 85, 1))) = b(aT)
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 86, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 86, 1))) = b(aU)
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 87, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(x)
	*I(p.Add(a, v(u(c))+88)) = x
	*B(p.Add(a, v(u(c))+87)) = b(aV)
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = aW
	N = 1
	*B(p.Add(a, v(u(c))+83)) = b(N)
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = c
	aX = i(*B(p.Add(a, v(u(l0))+385)))
	if aX != N {
		g = 0
		goto e
	}
	O = *I(p.Add(a, v(u(l0))+448))
	P = base.B2i32(O == 0)
	if O != 0 {
		g = P
		goto e
	}
	if t == 0 {
		g = P
		goto e
	}
	Q = 0
	R = *I(p.Add(a, v(u(c))+96))
	if R == Q {
		g = Q
		goto e
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 42, 1))))
	g = aY
e:
	aZ = *I(p.Add(a, v(u(l0))+4))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	a1 = *I(p.Add(a, u(l0)))
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 552, 8)))
	e = Fn27307(m, aZ, c, l2, a0, g&1, l4, cj, h, 9359917)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	y = l0 + 432
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1712, 4))) = l1
	a3 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 4))) = e
	S = *I(p.Add(a, v(u(l1))+48))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 72, 1))))
	*B(p.Add(a, v(u(l0))+344)) = b(a4)
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 96, 4)))
	if a5 != 0 {
		goto f
	}
	a6 = *I(p.Add(a, v(u(e))+228))
	if a6 == 0 {
		goto n
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	T = l0 + a7
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 526, 1))))
	a9 = a8 | 9
	*B(p.Add(a, v(u(T))+526)) = b(a9)
f:
	n = l0 + 448
	V = *I(p.Add(a, v(u(l0))+448))
	if V == 0 {
		goto g
	}
	bl = i(*B(p.Add(a, v(u(l0))+388)))
	if bl&1 == 0 {
		goto g
	}
	bm = *I(p.Add(a, v(u(l0))+392))
	if bm == 1 {
		W = V
		goto o
	}
	bn = *I(p.Add(a, v(u(l0))+76))
	bo = Fn26756(m, l0, bn, n, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto b
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	W = bq
o:
	br = Fn25237(m, l0, W)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto b
	}
	X = 1
	bt = *I(p.Add(a, v(u(l0))+224))
	bu = Fn26750(m, l0, bt, X, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
	bw = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 144, 4)))
	if Y == 0 {
		Z = X
		goto p
	}
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	Z = base.B2i32(bx != 17)
p:
	z = *I(p.Add(a, v(u(l0))+264))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if aa == 0 {
		ae = z
		goto q
	}
	o = aa
	A = z + 4
r:
	ab = 0
	if Z == ab {
		ac = ab
		goto s
	}
	by = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 170, 1))))
	ac = by
s:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 772, 4)))
	bB = m.T0[bA].(func(*base.Module, i, i) i)(m, o, ac)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ad != 0 {
		o = ad
		A = A + 4
		goto r
	}
	bD = *I(p.Add(a, v(u(l0))+264))
	ae = bD
q:
	bE = *I(p.Add(a, v(u(l0))+4))
	C = ae
t:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if D == 0 {
		goto u
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 768, 4)))
	bH = m.T0[bG].(func(*base.Module, i, i) i)(m, D, bE)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		C = C + 4
		goto t
	}
b:
	Fn27324(m, e)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn27325(m, e)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 4))) = 0
m:
	return 1
a:
	return 0
k:
	aC = Fn52150(m, f, 104)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		aF = *I(p.Add(a, v(u(l0))+4))
		aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 12, 4)))
		L = aG
		c = aC
		goto l
	}
	m.ExcPending = 0
	m.G0 = aq
	Fn8954(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ba = *I(p.Add(a, u(e)))
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 392, 1))))
	if bb != 0 {
		goto v
	}
	bc = i(*B(p.Add(a, v(u(l0))+385)))
	if bc&1 == 0 {
		goto w
	}
v:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 529, 1))))
	be = bd | 9
	*B(p.Add(a, v(u(l0))+529)) = b(be)
	goto f
w:
	bf = *I(p.Add(a, v(u(l0))+448))
	if bf != 0 {
		goto x
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if bg == 0 {
		goto h
	}
	if t != 0 {
		goto h
	}
x:
	bh = *I(p.Add(a, u(l0)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 552, 4)))
	if bi&131088 == 0 {
		goto f
	}
h:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 530, 1))))
	bk = bj | 9
	*B(p.Add(a, v(u(l0))+530)) = b(bk)
	goto f
c:
	return 0
g:
	bJ = *I(p.Add(a, v(u(l0))+224))
	af = 0
	bK = Fn26750(m, l0, bJ, af, af)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		goto b
	}
	bM = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 144, 4)))
	if ag != 0 {
		goto y
	}
	ah = 1
z:
	E = *I(p.Add(a, v(u(l0))+264))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if ai == 0 {
		am = E
		goto A
	}
	q = ai
	F = E + 4
B:
	aj = 0
	if ah == aj {
		ak = aj
		goto C
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 170, 1))))
	ak = bO
C:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 772, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, i) i)(m, q, ak)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto b
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if al != 0 {
		q = al
		F = F + 4
		goto B
	}
	bT = *I(p.Add(a, v(u(l0))+264))
	am = bT
A:
	bU = *I(p.Add(a, v(u(l0))+4))
	G = am
D:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if H == 0 {
		goto E
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 768, 4)))
	bX = m.T0[bW].(func(*base.Module, i, i) i)(m, H, bU)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto b
	}
	G = G + 4
	goto D
u:
	an = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = an
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+453)), 0, 8))) = an
	goto c
y:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	ah = base.B2i32(bN != 17)
	goto z
E:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if bZ != 0 {
		goto c
	}
	b0 = *I(p.Add(a, u(e)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b0)), 392, 1))))
	if b1 != 0 {
		goto c
	}
	b2 = *I(p.Add(a, v(u(l0))+432))
	if b2 == 0 {
		goto c
	}
	b3 = i(*B(p.Add(a, v(u(l0))+387)))
	if b3&1 == 0 {
		goto c
	}
	b4 = *I(p.Add(a, v(u(l0))+380))
	if b4 != 0 {
		goto c
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 524, 1))))
	if b5&1 != 0 {
		goto c
	}
	b6 = *I(p.Add(a, v(u(l0))+392))
	if b6 == 2 {
		goto F
	}
	b7 = *I(p.Add(a, v(u(l0))+76))
	b8 = Fn26756(m, l0, b7, y, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto b
	}
F:
	ao = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ao
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+437)), 0, 8))) = ao
	goto c
}
func Fn25795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var aC, aD, f, n, aE, Z, aF, aa, aG, aH, A, aI, ab, aJ, aK, aL i
	var ac, r, aM, s, aN, C, aO, ad, ae, E, F, aP, G, aQ, aR, K i
	var aS, L, aT, N, aU, aV, aW, aX, t, O, aY, w, aZ, P, a0, a1 i
	var a2, e, af, a3, a4, ag, a5, a6, a7, a8, a9, ba, bb, k, ah, bc i
	var x, bd, Q, be, bf, bg, c, bh, ai, bi, bj, aj, ak, bk, R, bl i
	var bm, bn, bo, l, al, am, bp, bq, br, bs, bt, an i
	var ao, y, ap, S, o, aq, T, ar, q, U, as, V, bu, bv, bw, bx j
	var by, bz j
	var z, at, au, av, W, g, bA, X, aw, ax, ay, bB, az, aA, aB, bC d
	var Y d
	_, _, _ = aJ, aN, bp
	aC = l7
	aD = m.G0
	f = aD - 32
	m.G0 = f
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 300, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 8, 4)))
	Z = l8 + 8
	aF = *I(p.Add(a, v(u(l8))+4))
	if aF < 0 {
		goto i
	}
	aa = Z
j:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	Fn13920(m, f+16, l1, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if A == 0 {
		goto c
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if aI == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 244, 4)))
	if ab == 0 {
		goto c
	}
	aJ = Fn9639(m, ab+56, 1573702, 27)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
c:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 524, 4)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 104, 8)))
	y = *J(p.Add(a, v(u(ac))+96))
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = r
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ap
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ap
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4)))
	s = *I(p.Add(a, v(u(l8))+4))
	aN = base.B2i32(s < r)
	if s < r {
		goto k
	}
	C = s
l:
	if C == 0 {
		goto m
	}
	aO = *I(p.Add(a, v(u(l8))+8))
	if s < r {
		goto n
	}
	ad = Z
o:
	ae = C << 2
	E = ad
p:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	G = Fn25818(m, l3, aP, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if G|base.B2i32(y == -1) != 0 {
		K = 1
		goto q
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 601, 1))))
	K = aR
q:
	if G == 0 {
		goto r
	}
	k = F
	ah = 1
s:
	if ao != 0 {
		goto e
	}
	if base.B2i32(y != -1)&ah != 0 {
		goto e
	}
	al = k
t:
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 0
	by = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(f))) = by
	if G != 0 {
		goto u
	}
	am = 9359917
v:
	bp = Fn25784(m, l2, al, l0, f, am)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	an = ae + -4
	if an != 0 {
		ae = an
		E = E + 4
		goto p
	}
m:
	m.G0 = f + 32
	return
i:
	aa = aE
	goto j
b:
	return
k:
	C = aM
	goto l
n:
	ad = aO
	goto o
a:
	br = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if -1 < bs {
		goto w
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn9058(m, bt)
	a = m.M
w:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto b
r:
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 480, 1))))
	if aS != 0 {
		t = 1
		goto d
	}
	L = 0
	aT = *I(p.Add(a, v(u(l5))+156))
	if aT == L {
		t = L
		goto d
	}
	N = *I(p.Add(a, v(u(l5))+300))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 264, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	if aV != 0 {
		goto f
	}
	if l6 != 0 {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 380, 4)))
	if aW == 0 {
		t = L
		goto d
	}
f:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 512, 4)))
	t = base.B2i32(aX == 14814388)
d:
	O = Fn25820(m, l1, n, F, l6, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l1))+12))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	P = *I(p.Add(a, v(u(w))+4))
	if u(aZ-P) < 136 {
		goto x
	}
	*I(p.Add(a, v(u(w))+4)) = P + 136
	e = P
y:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(af)
	S = -4436860832214679552
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 8))) = S
	o = 0
	*J(p.Add(a, v(u(e))+80)) = o
	*J(p.Add(a, v(u(e))+72)) = S
	*J(p.Add(a, v(u(e))+64)) = S
	aq = -4616189618054758400
	*J(p.Add(a, v(u(e))+56)) = aq
	*I(p.Add(a, v(u(e))+48)) = af
	*J(p.Add(a, v(u(e))+40)) = o
	T = 1
	*J(p.Add(a, v(u(e))+32)) = T
	*J(p.Add(a, v(u(e))+24)) = T
	*J(p.Add(a, v(u(e))+16)) = aq
	*J(p.Add(a, v(u(e))+4)) = o
	a3 = 255
	*B(p.Add(a, v(u(e))+3)) = b(a3)
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(e+102)), 0, 8))) = o
	a4 = i(*B(p.Add(a, v(u(e))+2)))
	ag = a4 & -4
	*B(p.Add(a, v(u(e))+2)) = b(ag)
	a5 = 30
	*B(p.Add(a, u(e))) = b(a5)
	*I(p.Add(a, v(u(e))+96)) = O
	if K&1 != 0 {
		goto z
	}
	ar = y
A:
	*J(p.Add(a, v(u(e))+120)) = ar
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 3, 1))))
	a7 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 2))) = h(a7)
	*B(p.Add(a, v(u(e))+3)) = b(a6)
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 432, 4)))
	*I(p.Add(a, v(u(e))+112)) = a8
	a9 = i(*B(p.Add(a, v(u(O))+2)))
	ba = a9&2 | ag
	*B(p.Add(a, v(u(e))+2)) = b(ba)
	Fn18662(m, l1, e, d(-1))
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 130, 1))) = b(aC)
	k = e
	ah = K
	goto s
x:
	a0 = Fn52150(m, w, 136)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		e = a0
		goto y
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ar = -1
	goto A
e:
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 601, 1))))
	x = *I(p.Add(a, v(u(l1))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Q = *I(p.Add(a, v(u(x))+4))
	if u(bd-Q) < 136 {
		goto B
	}
	*I(p.Add(a, v(u(x))+4)) = Q + 136
	c = Q
C:
	if c != 0 {
		goto D
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, 0, 2, 1))))
	ak = bh & -3
E:
	bk = 33
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(bk)
	R = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = R
	*B(p.Add(a, v(u(c))+121)) = b(R)
	*B(p.Add(a, v(u(c))+120)) = b(bc)
	*J(p.Add(a, v(u(c))+112)) = ao
	*J(p.Add(a, v(u(c))+104)) = y
	*I(p.Add(a, v(u(c))+96)) = k
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 3, 1))))
	*B(p.Add(a, v(u(c))+3)) = b(bl)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	*I(p.Add(a, v(u(c))+4)) = bm
	bn = i(*B(p.Add(a, v(u(k))+2)))
	bo = bn&2 | ak
	*B(p.Add(a, v(u(c))+2)) = b(bo)
	l = *I(p.Add(a, v(u(c))+96))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8)))
	if base.F64_ge(z, d(0)) == R {
		W = d(-1)
		goto g
	}
	bu = *J(p.Add(a, v(u(c))+112))
	at = base.F64_convert_i64_u(bu)
	if base.F64_le(z, at) != 0 {
		W = d(0)
		goto g
	}
	bv = *J(p.Add(a, v(u(c))+104))
	au = base.F64_convert_i64_u(bv)
	if base.F64_gt(z, au) != 0 {
		goto F
	}
	av = z
G:
	W = base.F64_sub(av, at)
g:
	*D(p.Add(a, v(u(c))+56)) = W
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 72, 8)))
	if base.F64_lt(g, d(0)) == 0 {
		goto H
	}
	bA = *D(p.Add(a, v(u(l))+64))
	*D(p.Add(a, v(u(c))+64)) = bA
	Y = d(-1e+12)
h:
	*D(p.Add(a, v(u(c))+72)) = Y
	al = c
	goto t
B:
	be = Fn52150(m, x, 136)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		c = be
		goto C
	}
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(ai)
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = q
	U = -4436860832214679552
	*J(p.Add(a, v(u(c))+88)) = U
	*J(p.Add(a, v(u(c))+80)) = q
	*J(p.Add(a, v(u(c))+72)) = U
	*J(p.Add(a, v(u(c))+64)) = U
	as = -4616189618054758400
	*J(p.Add(a, v(u(c))+56)) = as
	*I(p.Add(a, v(u(c))+48)) = ai
	*J(p.Add(a, v(u(c))+40)) = q
	V = 1
	*J(p.Add(a, v(u(c))+32)) = V
	*J(p.Add(a, v(u(c))+24)) = V
	*J(p.Add(a, v(u(c))+16)) = as
	*J(p.Add(a, v(u(c))+4)) = q
	bi = 255
	*B(p.Add(a, v(u(c))+3)) = b(bi)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+102)), 0, 8))) = q
	bj = i(*B(p.Add(a, v(u(c))+2)))
	aj = bj & -4
	*B(p.Add(a, v(u(c))+2)) = b(aj)
	ak = aj
	goto E
F:
	av = au
	goto G
H:
	X = *D(p.Add(a, v(u(l))+56))
	if base.F64_lt(X, d(1e-06)) != 0 {
		*D(p.Add(a, v(u(c))+64)) = g
		Y = g
		goto h
	}
	bw = *J(p.Add(a, v(u(c))+104))
	aw = base.F64_div(base.F64_convert_i64_u(bw), X)
	ax = d(1)
	if base.F64_lt(aw, ax) != 0 {
		goto I
	}
	ay = ax
J:
	bB = *D(p.Add(a, v(u(l))+64))
	*D(p.Add(a, v(u(c))+64)) = base.F64_add(base.F64_mul(ay, base.F64_sub(bB, g)), g)
	bx = *J(p.Add(a, v(u(c))+112))
	az = base.F64_div(base.F64_convert_i64_u(bx), X)
	aA = d(1)
	if base.F64_lt(az, aA) != 0 {
		goto K
	}
	aB = aA
L:
	bC = *D(p.Add(a, v(u(l))+64))
	Y = base.F64_add(base.F64_mul(aB, base.F64_sub(bC, g)), g)
	goto h
I:
	ay = aw
	goto J
K:
	aB = az
	goto L
u:
	am = 485797
	goto v
}
func Fn28264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, c, e, r, Z, aa, z, ab, ac, A, ad, ae, af, ag, ah, ai i
	var aj, ak, al, C, am, an, ao, ap, h, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, l, aC, aD, aE, aF, aG, aH, aI, aJ, f, D i
	var aK, s, aL, E, aM, t, F, aN, G, aO, aP, aQ, aR, H, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, w, x, o, K, y i
	var a5, L, a6, N, O, a7, a8, a9, ba, bb, bc, bd, P, be, Q, bf i
	var bg, R, bh, bi, bj, bk, bl, bm, T, q, bn, bo, bp, bq, g, br i
	var bs, bt, bu, V, bv, bw, W, bx, by, bz, X, bA, bB, bC, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, d, bS, bT i
	var n, bU, bV i
	var bW, bX, bY, bZ j
	_, _ = bQ, bU
	Y = m.G0
	c = Y - 128
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = r
	base.MemoryFill(m, c+84, i(0), i(40))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = Z
	*I(p.Add(a, v(u(r))+184)) = c + 80
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if aa != 1 {
		goto h
	}
	z = 0
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(14844664), 4)))))
	m.T0[ab].(func(*base.Module, i, i, i))(m, 1064, l0+45, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	n = 1
d:
	bU = Fn46843(m, c+80)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto e
	}
	m.G0 = c + 128
	return n
b:
	bS = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < bS {
		n = d
		goto d
	}
	bT = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bT)
	a = m.M
	n = d
	goto d
c:
	bP = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bQ = Fn46843(m, c+80)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto e
	}
	{
		m.ExcTag = u(bP)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
e:
	return 0
h:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	ad = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 196, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1088, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 32, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i, i) i)(m, A, af, ah)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto i
	}
	C = 0
	Fn52178(m, 1435, C, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	n = 1
	goto d
i:
	*I(p.Add(a, v(u(c))+76)) = 0
	an = *I(p.Add(a, v(u(l1))+1028))
	ao = *I(p.Add(a, v(u(e))+1088))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	h = Fn11138(m, c+64, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	ar = Fn46840(m, an, h, c+76)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto j
	}
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aw {
		goto k
	}
	ax = *I(p.Add(a, u(h)))
	Fn9058(m, ax)
	a = m.M
k:
	if ar != 0 {
		n = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+64)) = 0
	ay = *I(p.Add(a, v(u(l1))+1028))
	az = *I(p.Add(a, v(u(c))+76))
	aA = *I(p.Add(a, v(u(e))+1088))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 4)))
	l = Fn11138(m, c+52, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn47102(m, ay, az, l, c+64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto l
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aI {
		goto m
	}
	aJ = *I(p.Add(a, u(l)))
	Fn9058(m, aJ)
	a = m.M
m:
	f = 1
	if aD != 0 {
		d = f
		goto b
	}
	D = *I(p.Add(a, v(u(e))+328))
	if D != 0 {
		E = D
		goto n
	}
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if aK != 0 {
		goto o
	}
	s = Fn26130(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+328)) = s
	if s == 0 {
		d = f
		goto b
	}
	E = s
n:
	aM = *I(p.Add(a, v(u(c))+68))
	t = i(*S(p.Add(a, v(u(c))+75)))
	if t < 0 {
		goto p
	}
	F = t
q:
	if F == 0 {
		goto r
	}
	if l3 == 0 {
		goto s
	}
	aN = 0
	G = *I(p.Add(a, k[11]))
	aO = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 204, 4)))
	aR = *I(p.Add(a, v(u(c))+64))
	if t < aN {
		goto t
	}
	H = c + 64
u:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 32, 4)))
	aU = m.T0[aT].(func(*base.Module, i, i, i) i)(m, G, aQ, H)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto v
	}
	aW = *I(p.Add(a, v(u(l0))+4))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 196, 4)))
	aZ = *I(p.Add(a, v(u(e))+1088))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 4)))
	*I(p.Add(a, v(u(c))+36)) = a0
	*I(p.Add(a, v(u(c))+32)) = aY
	Fn52178(m, 4100, 0, c+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = f
	goto b
j:
	at = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < au {
		goto w
	}
	av = *I(p.Add(a, u(h)))
	Fn9058(m, av)
	a = m.M
w:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
x:
	d = f
	goto b
a:
	bM = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bN {
		goto y
	}
	bO = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, bO)
	a = m.M
y:
	{
		m.ExcTag = u(bM)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto c
l:
	aF = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aG {
		goto z
	}
	aH = *I(p.Add(a, u(l)))
	Fn9058(m, aH)
	a = m.M
z:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
o:
	bG = *I(p.Add(a, v(u(l0))+4))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 196, 4)))
	bJ = *I(p.Add(a, v(u(e))+1088))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	*I(p.Add(a, v(u(c))+4)) = bK
	*I(p.Add(a, u(c))) = bI
	Fn52178(m, 1454, 0, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto x
r:
	bi = Fn15298(m, l1, E)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		d = f
		goto b
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 72, 4)))
	if bl == 3 {
		d = f
		goto b
	}
	bm = *I(p.Add(a, v(u(l0))+4))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 48, 4)))
	*I(p.Add(a, v(u(l0))+40)) = T
	*I(p.Add(a, v(u(l0))+36)) = T
	q = 1
	bn = *I(p.Add(a, v(u(e))+1084))
	bo = Fn23213(m, bn, l1, l0, 0, q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		d = q
		goto b
	}
	*J(p.Add(a, v(u(l0))+36)) = 0
	bq = *I(p.Add(a, v(u(l0))+4))
	g = Fn28327(m, l1, bq, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if g == 0 {
		d = q
		goto b
	}
	bs = *I(p.Add(a, v(u(l0))+4))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	V = Fn28265(m, l0, bs+1724, bt, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if V == 0 {
		goto f
	}
	bw = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, v(u(e))+1084))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 1284, 4)))
	by = Fn28343(m, V, bw+1724, g, bx, W+1288)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto f
	}
	X = *I(p.Add(a, v(u(e))+1084))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 1284, 4)))
	bB = Fn46392(m, l1, g, bA, X+1288)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = bB
	goto b
p:
	F = aM
	goto q
s:
	R = 0
	Fn52178(m, 1359, R, R)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = f
	goto b
t:
	H = aR
	goto u
v:
	a2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(a2)
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	w = 4099
	x = 0
	o = -40
A:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[12]))), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[13]))), 0, 4)))
	if w < y {
		goto g
	}
	if K+y <= w {
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	L = 2
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+(w-y)<<(uint(L)%32)+x<<(uint(L)%32))), 0, 4)))
	O = a6
B:
	a7 = *I(p.Add(a, v(u(e))+1088))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 196, 4)))
	bc = *I(p.Add(a, v(u(c))+64))
	bd = i(*S(p.Add(a, v(u(c))+75)))
	if bd < 0 {
		goto C
	}
	P = c + 64
D:
	*I(p.Add(a, v(u(c))+24)) = P
	*I(p.Add(a, v(u(c))+20)) = bb
	*I(p.Add(a, v(u(c))+16)) = a8
	Fn25222(m, l1, 0, 4099, O, c+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(e))+328))
	bf = Fn28326(m, l1, l2, Q, Q+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = bf
	goto b
E:
	O = 433701
	goto B
g:
	N = o + 4
	if N != 0 {
		x = K + x
		o = N
		goto A
	}
	goto E
C:
	P = bc
	goto D
f:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 172, 4)))
	Fn23201(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE == 0 {
		d = q
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn28497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, c, E, an, ao, ap, w, n, x, aq, ar, F, as, G, at, au i
	var o, av, aw, K, ax, ay, az, aA, aB, g, aC, y, aD, aE, L, aF i
	var aG, z, aH, aI, aJ, aK, aL, aM, N, aN, O, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, P, q, Q, aY, aZ, e, a0, f, R, S, a1 i
	var r, l, T, V, W, a2, a3, a4, a5, a6, a7, X, a8, a9, ba, A i
	var C, bb, bc, Y, Z, bd, aa, be, bf, bg, ab, bh, bi, ac, ad, bj i
	var bk, s, bl, ae, bm, af, bn, bo, bp, bq, br, bs, bt, bu, ag, bv i
	var bw, D, bx, by, t, bz, bA, bB, bC, ah, ai, aj, bD, bE, bF, d i
	var bG, ak, bH i
	var bI, bJ, bK, bL, bM, al j
	_, _, _, _, _, _, _ = aT, aW, bq, bs, bv, bx, bB
	am = m.G0
	c = am - 464
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	Fn23829(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6588, 4)))
	*I(p.Add(a, v(u(l1))+v(k[14]))) = ao | 1
	*I(p.Add(a, v(u(c))+12)) = l1
	ap = 0
	*B(p.Add(a, v(u(c))+8)) = b(ap)
	w = E + 40
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = 0
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if aq != ar {
		o = x
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if F != as {
		o = x
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if G != at {
		o = x
		goto e
	}
	au = Fn9463(m, n+12, E+52, G+F)
	a = m.M
	o = base.B2i32(au == 0)
e:
	if o != 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = 10833744
	*I(p.Add(a, v(u(c))+52)) = 15945
	*I(p.Add(a, v(u(c))+44)) = l0
	*I(p.Add(a, v(u(c))+40)) = 10831568
	av = Fn28460(m, l0, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	K = 1
	if av != 0 {
		D = K
		goto h
	}
	ax = Fn28462(m, l0, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	if ax != 0 {
		D = K
		goto h
	}
	*I(p.Add(a, v(u(c))+36)) = 10833836
	*I(p.Add(a, v(u(c))+32)) = 15946
	*I(p.Add(a, v(u(c))+24)) = l0
	*I(p.Add(a, v(u(c))+20)) = 10831568
	Fn28464(m, l0, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = Fn28465(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	if aA != 0 {
		ag = 1
		goto l
	}
	g = *I(p.Add(a, v(u(l1))+v(k[7])))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 204, 4))) = 3
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 216, 1))))
	y = *I(p.Add(a, v(u(l0))+16))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	L = aD + aE + 12
	if L == 0 {
		goto m
	}
	base.MemoryCopy(m, g+40, y, L)
m:
	*B(p.Add(a, v(u(g))+216)) = b(aC)
	*I(p.Add(a, v(u(g))+212)) = 0
	aF = 1
	*B(p.Add(a, v(u(g))+208)) = b(aF)
	Fn28466(m, l0, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18365616, 4)))
	if z != 0 {
		goto n
	}
	aH = Fn28280(m, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	N = aH
o:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 38, 1))))
	O = (N | aN) & 1
	*B(p.Add(a, v(u(l0))+38)) = b(O)
	Fn45884(m, l1, O)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *I(p.Add(a, v(u(l0))+28))
	Fn28323(m, aP, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	Fn28471(m, l0, l1, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	bu = i(*B(p.Add(a, v(u(l0))+38)))
	ag = bu
l:
	bv = Fn28279(m, c+20)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	D = ag
h:
	bx = Fn28279(m, c+40)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	t = D
f:
	Fn28456(m, l1, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto p
	}
	bB = Fn23830(m, c+16)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	ah = t & 1
	if ah != 0 {
		goto i
	}
	ai = l1 + 776
	aj = 0
	Fn15023(m, ai, aj, aj)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	Fn15023(m, ai, 1, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	Fn28309(m, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l1))+v(k[15]))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if u(bG+-3) < 2 {
		goto i
	}
	al = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = al
	ak = 0
	*I(p.Add(a, v(u(d))+588)) = ak
	*B(p.Add(a, v(u(d))+76)) = b(ak)
	*I(p.Add(a, v(u(d))+72)) = 1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 4)))
	*I(p.Add(a, v(u(d))+624)) = bH
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = al
i:
	m.G0 = c + 464
	return ah
b:
	return 0
a:
	bp = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bq = Fn28500(m, c+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	bs = Fn23830(m, c+16)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
k:
	P = 1
	q = *I(p.Add(a, v(u(l1))+v(k[7])))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 204, 4)))
	if u(P) < u(Q) {
		goto q
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(Q<<2)), 14841520, 4)))
	*I(p.Add(a, u(c))) = aY
	Fn52178(m, 1399, 0, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	t = P
	goto f
d:
	aV = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn28279(m, c+40)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
c:
	aS = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = Fn28279(m, c+20)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto d
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i) i)(m, z, l1, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	N = base.B2i32(aL != 0)
	goto o
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8))) = 0
	base.MemoryFill(m, c+40, i(0), i(413))
	e = c + 60
	a0 = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))) = b(a0)
	f = 0
r:
	R = e + f
	if f == 192 {
		goto s
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(S)
	if S != 0 {
		f = f + 1
		goto r
	}
t:
	*H(p.Add(a, v(u(e))+2)) = h(f)
	r = 0
	l = f + 8
u:
	T = e + l
	if r == 192 {
		goto v
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[16]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(V)
	W = 1
	if V != 0 {
		r = r + W
		l = l + W
		goto u
	}
w:
	a3 = l + -5
	*H(p.Add(a, u(e))) = h(a3)
	a4 = i(*H(p.Add(a, v(u(e))+2)))
	a5 = l - a4 + -8
	*H(p.Add(a, v(u(e))+4)) = h(a5)
	*I(p.Add(a, v(u(c))+460)) = 95
	*I(p.Add(a, v(u(c))+456)) = 512870
	*I(p.Add(a, v(u(c))+56)) = 0
	*J(p.Add(a, v(u(c))+40)) = 0
	bK = j(*U(p.Add(a, v(u(l1))+1500)))
	a6 = Fn15017(m, l1+776, c+40, bK)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto x
	}
	X = 0
	Fn52178(m, 1401, X, X)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	t = 1
	goto f
s:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(R+7)), 0, 1))) = b(a1)
	goto t
v:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(a2)
	goto w
x:
	a9 = *I(p.Add(a, v(u(q))+204))
	Fn14681(m, c+20, l1, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+24)))
	C = *I(p.Add(a, v(u(c))+20))
	if a9 != 3 {
		goto y
	}
	if C == 0 {
		goto z
	}
y:
	bb = Fn28435(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Y = 0
	Z = base.B2i32(C != Y) | bb
	if A&1 == Y {
		s = Z
		goto g
	}
	bd = 0
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	if C == bd {
		ac = aa
		ad = Z
		goto j
	}
	Fn44975(m, aa, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	s = 1
g:
	bL = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = bL & -1048577
	bl = *I(p.Add(a, v(u(l1))+v(k[17])))
	*I(p.Add(a, v(u(l1))+v(k[17]))) = bl & -8194
	ae = *I(p.Add(a, v(u(l1))+v(k[7])))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+36)), 0, 4))) = 0
	Fn28517(m, ae)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 216, 1))) = b(af)
	*I(p.Add(a, v(u(q))+204)) = af
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	Fn22889(m, bn, l1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	t = s
	goto f
j:
	Fn28456(m, l1, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn44974(m, ac, l1, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	s = ad
	goto g
z:
	bf = *I(p.Add(a, v(u(l1))+v(k[7])))
	Fn28469(m, l0, l1, bf, A&1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ab = Fn28435(m, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if A&1 == 0 {
		s = ab
		goto g
	}
	bi = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	ac = bi
	ad = ab
	goto j
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29145(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, b, Y, Z, f, o, aa, aA, ab, ac, aB, c, aC, aD, q, ad i
	var aE, r, ae, aF, s, af, g, ag, t, ah, w, aG, x, y, aH, z i
	var A, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, C, ai, aR, D, aj i
	var aS, E, ak, h, al, F, am, G, aT, H, K, aU, L, N, aV, aW i
	var aX, aY, aZ, a0, an, a1, a2, a3, a4, ao, ap, a5, aq, a6, a7, l i
	var a8, a9, ar, ba, e, bb, bc, O, as, bd, P, at, be, Q, au, n i
	var av, R, aw, S, bf, T, V, bg, W, X, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, ax, ay i
	var bt, bu, bv j
	_, _, _, _, _, _, _, _, _, _, _ = aJ, aM, aW, aZ, a7, ba, bi, bl, bn, bp, br
	az = m.G0
	b = az - 64
	m.G0 = b
	Y = 12
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	o = Y
	aa = 0
f:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 4)))
	ab = aA | aa
	ac = o + 4
	if ac != 64 {
		o = ac
		aa = ab
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	if aB == 0 {
		goto g
	}
	c = Fn9626(m, b+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	q = 0
	ad = Fn64572(m, aD, 65536, q, q)
	a = m.M
	if ad == q {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 1
h:
	aE = *I(p.Add(a, u(c)))
	r = 0
	ae = Fn64572(m, aE, 2, r, r)
	a = m.M
	if ae == r {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 10354
i:
	aF = *I(p.Add(a, u(c)))
	s = 0
	af = Fn64572(m, aF, 128, s, s)
	a = m.M
	if af == s {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8))) = 719
j:
	g = 29
k:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[18]))), 0, 1))))
	if ag == 47 {
		goto b
	}
	if ag == 92 {
		goto b
	}
	t = -1
	ah = g + t
	if ah != t {
		g = ah
		goto k
	}
	w = t
l:
	aG = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aG, 64, x, x)
	a = m.M
	if y == x {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 28 - w
	*I(p.Add(a, u(y))) = w + 505343
m:
	aH = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, aH, 256, z, z)
	a = m.M
	if A == z {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 23
	*I(p.Add(a, u(A))) = 287967
n:
	aI = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = aI
	aJ = Fn9627(m, c, 10354, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto o
	}
	br = Fn9629(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	ax = 1
p:
	m.G0 = b + 64
	return ax
g:
	aO = *I(p.Add(a, v(u(f))+8))
	if aO == 0 {
		goto q
	}
	if ab != 0 {
		goto r
	}
q:
	d = Fn9626(m, b+48)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	C = 0
	ai = Fn64572(m, aQ, 65536, C, C)
	a = m.M
	if ai == C {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 1
s:
	aR = *I(p.Add(a, u(d)))
	D = 0
	aj = Fn64572(m, aR, 2, D, D)
	a = m.M
	if aj == D {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10355
t:
	aS = *I(p.Add(a, u(d)))
	E = 0
	ak = Fn64572(m, aS, 128, E, E)
	a = m.M
	if ak == E {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 724
u:
	h = 29
v:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[18]))), 0, 1))))
	if al == 47 {
		goto d
	}
	if al == 92 {
		goto d
	}
	F = -1
	am = h + F
	if am != F {
		h = am
		goto v
	}
	G = F
w:
	aT = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, aT, 64, H, H)
	a = m.M
	if K == H {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 28 - G
	*I(p.Add(a, u(K))) = G + 505343
x:
	aU = *I(p.Add(a, u(d)))
	L = 0
	N = Fn64572(m, aU, 256, L, L)
	a = m.M
	if N == L {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = 23
	*I(p.Add(a, u(N))) = 287967
y:
	aV = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = aV
	aW = Fn9627(m, d, 10355, b+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	bp = Fn9629(m, d)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		goto c
	}
a:
	return 0
b:
	w = g
	goto l
o:
	aL = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = Fn9629(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto a
r:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 24, 4)))
	if an == 0 {
		ao = f
		goto A
	}
	a1 = m.T0[an].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto B
	}
	a3 = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	ao = a4
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = ao
	ap = 18367284
	a5 = i(*B(p.Add(a, base.MemoryEA(m, 18367284, 0, 1))))
	if a5&15 != 0 {
		goto C
	}
	aq = 0
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ap, i(4), 4))), base.Ui32(aq), base.Ui32(i(10))))
	if a6 == aq {
		goto D
	}
C:
	a7 = Fn9547(m, ap, 0)
	a = m.M
D:
	l = 0
E:
	ay = l + i(k[19])
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(f+Y+l)), 0, 4)))
	*I(p.Add(a, u(ay))) = a8 | a9
	ar = l + 4
	if ar != 52 {
		l = ar
		goto E
	}
	ba = Fn9550(m, 18367284)
	a = m.M
	ax = 0
	goto p
d:
	G = h
	goto w
z:
	aY = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = Fn9629(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
B:
	e = Fn9626(m, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = 0
	as = Fn64572(m, bc, 65536, O, O)
	a = m.M
	if as == O {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 1
F:
	bd = *I(p.Add(a, u(e)))
	P = 0
	at = Fn64572(m, bd, 2, P, P)
	a = m.M
	if at == P {
		goto G
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 10202
G:
	be = *I(p.Add(a, u(e)))
	Q = 0
	au = Fn64572(m, be, 128, Q, Q)
	a = m.M
	if au == Q {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = 729
H:
	n = 29
I:
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[18]))), 0, 1))))
	if av == 47 {
		goto e
	}
	if av == 92 {
		goto e
	}
	R = -1
	aw = n + R
	if aw != R {
		n = aw
		goto I
	}
	S = R
J:
	bf = *I(p.Add(a, u(e)))
	T = 0
	V = Fn64572(m, bf, 64, T, T)
	a = m.M
	if V == T {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 28 - S
	*I(p.Add(a, u(V))) = S + 505343
K:
	bg = *I(p.Add(a, u(e)))
	W = 0
	X = Fn64572(m, bg, 256, W, W)
	a = m.M
	if X == W {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 23
	*I(p.Add(a, u(X))) = 287967
L:
	bh = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = bh
	bi = Fn9627(m, e, 10202, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto M
	}
	bn = Fn9629(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
e:
	S = n
	goto J
M:
	bk = i(m.ExcTag)
	bv = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bl = Fn9629(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bv)
		m.ExcPending = 1
	}
	goto a
}
func Fn30874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cV, c, e, cW, aD, q, C, cX, cY, cZ, c0, a1, c1, g, K, c2 i
	var E, F, a2, a3, a4, L, af, a5, c3, aE, a6, ag, c4, c5, c6, a7 i
	var ah, a8, a9, aF, ba, bb, bc, h, N, ai, r, X, aG, aH, bd, be i
	var bf, c7, c8, y, Y, Z, bg, c9, aI, bh, bi, bj, da, aj, db, dc i
	var dd, bk, ak, bl, bm, aJ, bn, bo, bp, al, aa, de, df, bq, aK, dg i
	var dh, br, di, bs, bt, dj, bu, dk, dl, am, s, bv, dm, dn, do, dp i
	var dq, bw, bx, by, dr, ds, dt, du, dv, bz, bA, ab, an, aL, ao, dw i
	var bB, ap, aM, bC, bD, bE, aN, bF, dx, dy, dz, bG, o, aO, dA, aq i
	var ac, dB, aP, dC, ar, dD, dE, bH, bI, dF, bJ, dG, dH, dI, dJ, O i
	var bK, dK, dL, dM, dN, dO, bL, dP, dQ, dR, dS, bM, dT, dU, dV, dW i
	var aQ, dX, as, dY, dZ, bN, bO, d0, bP, d1, d2, d3, d4, P, bQ, aR i
	var d5, at, d6, d7, bR, bS, d8, bT, d9, ea, eb, ec, Q, ed, ee, ef i
	var eg, eh, ei, bU, aS, ej, ek, bV, el, bW, bX, em, bY, bZ, en, eo i
	var au, t, b0, ep, eq, er, es, et, b1, b2, b3, eu, ev, ew, ex, ey i
	var b4, b5, ad, av, b6, aT, b7, aw, R, ez, eA, eB, eC, eD, eE, eF i
	var b8, k, aU, ax, b9, ca, cb, cc, S, cd, eG, eH, w, z, ay, eI i
	var eJ, az, eK, ce, cf, cg, eL, ch, ci, eM, cj, ck, G, aV, eN, eO i
	var eP, eQ, cl, eR, eS, eT, eU, eV, eW, eX, T, U, eY, l, cm, cn i
	var co, cp, V, cq, eZ, e0, x, A, aA, e1, e2, aB, e3, cr, cs, ct i
	var e4, cu, cv, e5, cw, cx, n, cy, cz, cA, W, cB, cC, e6, aW, cD i
	var cE, cF, ae, e7, cG, cH, cI, cJ, e8, e9, aX, fa, fb, aY, aZ, cK i
	var H, a0, fc, fd, fe, ff, cL, fg, fh, fi, fj, fk, fl, fm, f, aC i
	var fn, fo, fp, fq, fr, cM i
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH j
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX j
	var fY, fZ, f0 j
	var cN, f1, cO, cP, f2, cQ, f3, f4, cR, cS, f5, cT, f6, cU d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cX, da, dg, ej, eI, eK, eL, eM, e1, e3, e4, e5, e7, fj, fq, fr
	cV = m.G0
	c = cV - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l5
	e = Fn30877(m, c+200, l0, l1, l3, l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 1))))
	fs = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = fs
	*I(p.Add(a, v(u(c))+32)) = 10841320
	ft = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+40)) = ft
	q = c + 56
	base.MemoryCopy(m, q, l2+24, i(144))
	C = e + 200
	switch aD + -97 {
	case 0, 5, 18:
		goto L
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto u
	case 2:
		goto M
	case 3:
		f = l5
		goto b
	case 4:
		goto N
	case 8:
		goto O
	case 12:
		goto P
	case 19:
		goto Q
	default:
	}
	if aD != 48 {
		goto u
	}
	f = l5
b:
	m.G0 = c + 464
	return f
a:
	return 0
u:
	aC = Fn29535(m, c+16, base.I32_extend8_s(aD))
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841924
	*I(p.Add(a, v(u(c))+4)) = 643950
	*I(p.Add(a, u(c))) = 247352
	Fn29536(m, aC, c)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eU = Fn30878(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU != 0 {
		f = l5
		goto b
	}
	eW = 1
	*B(p.Add(a, v(u(c))+132)) = b(eW)
	eX = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if eX != 0 {
		goto S
	}
	T = e + 8
	U = e + 32
	eY = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 236, 4)))
	if eY != 0 {
		goto T
	}
	l = c + 32
	cm = 0
	cn = Fn30922(m, U)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 6
	co = 24
	cp = U + cn*co
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(cp+co)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = fK
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(cp+16)), 0, 8)))
	*J(p.Add(a, v(u(l))+8)) = fL
	V = U + cn*56
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = fM
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(V+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fN
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(V+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = fO
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8))) = fP
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(V+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fQ
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(V+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = fR
	cq = Fn30901(m, l0)
	a = m.M
	if cq != 0 {
		x = cm
		A = cm
		goto U
	}
	eZ = Fn30891(m, T)
	a = m.M
	e0 = Fn30916(m, T)
	a = m.M
	x = eZ
	A = e0
U:
	aA = Fn30888(m, T)
	a = m.M
	e1 = base.B2i32(A != aA)
	if A != aA {
		goto m
	}
	if cq^1 == 0 {
		goto m
	}
	e2 = Fn30919(m, T)
	a = m.M
	if e2*x != -1 {
		goto m
	}
	aB = 1
	e3 = base.B2i32(x == aB)
	if x == aB {
		goto V
	}
	cr = aB
W:
	*I(p.Add(a, v(u(l))+104)) = cr
	if x == aB {
		goto X
	}
	cs = 2
Y:
	*I(p.Add(a, v(u(l))+40)) = cs
n:
	aZ = 3
	cK = 0
Z:
	*I(p.Add(a, v(u(c))+16)) = aZ
	H = c + 32
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	if u(a0+-1) < 2 {
		goto aa
	}
	fc = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 104, 4)))
	if 1 < u(fc+-1) {
		goto ab
	}
aa:
	fd = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(H))+24)) = fd
ab:
	fe = base.B2i32(a0 != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 100, 1))) = b(fe)
	if a0 != 3 {
		goto ac
	}
	*I(p.Add(a, v(u(H))+40)) = 4
ac:
	ff = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 104, 4)))
	switch ff + -2 {
	case 0:
		goto ad
	case 1:
		cL = 4
		goto v
	default:
	}
ae:
	fg = Fn30895(m, c+32, e, aZ, cK, l5)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		f = l5
		goto b
	}
	Fn30884(m, l5, c+32)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	f = l5
	goto b
N:
	eC = Fn30878(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		f = l5
		goto b
	}
	eE = 1
	*B(p.Add(a, v(u(c))+132)) = b(eE)
	eF = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 201, 1))))
	if eF != 0 {
		f = l5
		goto b
	}
	b8 = 32
	k = c + b8
	aU = e + b8
	ax = e + 8
	b9 = 0
	ca = Fn30922(m, aU)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 6
	cb = 24
	cc = aU + ca*cb
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(cc+cb)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = fC
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(cc+16)), 0, 8)))
	*J(p.Add(a, v(u(k))+8)) = fD
	S = aU + ca*56
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 64, 8))) = fE
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(S+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fF
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(S+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = fG
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 128, 8))) = fH
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(S+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fI
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(S+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = fJ
	cd = Fn30901(m, l0)
	a = m.M
	if cd != 0 {
		w = b9
		z = b9
		goto af
	}
	eG = Fn30891(m, ax)
	a = m.M
	eH = Fn30916(m, ax)
	a = m.M
	w = eG
	z = eH
af:
	ay = Fn30888(m, ax)
	a = m.M
	eI = base.B2i32(z != ay)
	if z != ay {
		goto o
	}
	if cd^1 == 0 {
		goto o
	}
	eJ = Fn30919(m, ax)
	a = m.M
	if eJ*w != -1 {
		goto o
	}
	az = 1
	eK = base.B2i32(w == az)
	if w == az {
		goto ag
	}
	ce = az
ah:
	*I(p.Add(a, v(u(k))+104)) = ce
	if w == az {
		goto ai
	}
	cf = 2
aj:
	*I(p.Add(a, v(u(k))+40)) = cf
p:
	*I(p.Add(a, v(u(c))+16)) = 3
	G = c + 32
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4)))
	if u(aV+-1) < 2 {
		goto ak
	}
	eN = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	if 1 < u(eN+-1) {
		goto al
	}
ak:
	eO = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(G))+24)) = eO
al:
	eP = base.B2i32(aV != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 100, 1))) = b(eP)
	if aV != 3 {
		goto am
	}
	*I(p.Add(a, v(u(G))+40)) = 4
am:
	eQ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 104, 4)))
	switch eQ + -2 {
	case 0:
		goto an
	case 1:
		cl = 4
		goto w
	default:
	}
ao:
	eR = Fn30895(m, c+32, e, 3, 0, l5)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR != 0 {
		f = l5
		goto b
	}
	Fn30884(m, l5, c+32)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	dy = Fn30879(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 0 {
		f = l5
		goto b
	}
	bG = 32
	o = e + 8
	Fn30886(m, l0, l1, c+bG, e+bG, C, o, l3)
	a = m.M
	aO = *I(p.Add(a, v(u(c))+136))
	if aO != 3 {
		goto ap
	}
	dA = 1
	*B(p.Add(a, v(u(c))+132)) = b(dA)
ap:
	aq = c + 136
	ac = c + 72
	dB = *I(p.Add(a, v(u(c))+72))
	switch dB {
	case 0:
		goto aq
	default:
	case 3:
		goto ar
	case 4:
		goto as
	}
c:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ej = base.B2i32(aS != 3)
	if aS != 3 {
		goto x
	}
	if bU != 3 {
		goto x
	}
	ek = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if ek == 3 {
		goto at
	}
	bV = 5
au:
	*I(p.Add(a, u(q))) = bV
av:
	*I(p.Add(a, u(ac))) = 4
	el = *I(p.Add(a, u(aq)))
	bW = el
aw:
	switch bW + -2 {
	case 0:
		goto ax
	case 1:
		bX = 4
		goto y
	default:
	}
ay:
	em = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if em != 8 {
		goto az
	}
	bY = 1
	*I(p.Add(a, u(ac))) = bY
	*I(p.Add(a, u(q))) = 4
	*I(p.Add(a, u(aq))) = bY
az:
	bZ = 0
	en = *I(p.Add(a, u(ac)))
	if 1 < u(en+-1) {
		R = bZ
		goto f
	}
	eo = Fn30887(m, e)
	a = m.M
	if eo == 0 {
		R = bZ
		goto f
	}
	au = e + 8
	t = Fn30889(m, au)
	a = m.M
	b0 = Fn30890(m, au)
	a = m.M
	if -1 < b0 {
		goto aA
	}
	if 0 < t {
		goto z
	}
	ep = *I(p.Add(a, v(u(e))+12))
	eq = *I(p.Add(a, base.MemoryEA(m, v(u(ep)), 12, 4)))
	er = *I(p.Add(a, v(u(e))+16))
	es = *I(p.Add(a, base.MemoryEA(m, v(u(er)), 12, 4)))
	et = Fn29294(m, eq, es)
	a = m.M
	if et == 0 {
		goto aB
	}
	b1 = Fn30891(m, au)
	a = m.M
	ad = b1 & t
	av = base.B2i32(0 < b1)
q:
	b6 = 0
	if ad < b6 {
		goto aC
	}
	aT = 1
aD:
	if av != 0 {
		aw = aT
		goto k
	}
	if ad < 0 {
		aw = aT
		goto k
	}
	R = b6
f:
	if R != 0 {
		goto aE
	}
	ez = Fn30892(m, c+32, e, l5)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez != 0 {
		f = l5
		goto b
	}
aE:
	Fn30884(m, l5, c+32)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	f = l5
	goto b
O:
	bB = 32
	ap = c + bB
	aM = e + bB
	bC = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4))) = bC
	fu = *J(p.Add(a, base.MemoryEA(m, v(u(e+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = fu
	fv = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 8)))
	*J(p.Add(a, v(u(ap))+8)) = fv
	cM = 104
	fw = *J(p.Add(a, base.MemoryEA(m, v(u(e+cM)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = fw
	fx = *J(p.Add(a, base.MemoryEA(m, v(u(e+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+cM)), 0, 8))) = fx
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 64, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = fz
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(e+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fA
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 128, 8))) = fB
	bD = c + 72
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	aN = 1
	bF = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bD+base.B2i32(bE != aN)<<(uint(bF)%32))), 0, 4))) = aN
	*I(p.Add(a, base.MemoryEA(m, v(u(bD+base.B2i32(bE == aN)<<(uint(bF)%32))), 0, 4))) = bC
	*I(p.Add(a, v(u(c))+136)) = 1
	Fn30884(m, l5, c+32)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	f = l5
	goto b
P:
	cZ = Fn30879(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ != 0 {
		f = l5
		goto b
	}
	a1 = e + 32
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4)))
	if c1 != 1 {
		goto aF
	}
	g = c + 32
	K = e + 8
	Fn30905(m, g, 4, a1, C)
	a = m.M
	c2 = Fn30901(m, l0)
	a = m.M
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 28, 4)))
	F = Fn30888(m, K)
	a = m.M
	if E != 0-F {
		goto aG
	}
	a2 = c + 72
	a3 = -1
	a4 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+base.B2i32(F == a3)<<(uint(a4)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+base.B2i32(F != a3)<<(uint(a4)%32))), 0, 4))) = 1
d:
	al = c + 136
	aa = c + 72
	de = *I(p.Add(a, v(u(c))+136))
	if de != 3 {
		goto aH
	}
	df = 1
	*B(p.Add(a, v(u(c))+132)) = b(df)
aH:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	dg = base.B2i32(aK != 3)
	if aK != 3 {
		goto A
	}
	if bq != 3 {
		goto A
	}
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if dh == 3 {
		goto aI
	}
	br = 5
aJ:
	*I(p.Add(a, u(q))) = br
aK:
	*I(p.Add(a, u(aa))) = 4
	di = *I(p.Add(a, u(al)))
	bs = di
aL:
	switch bs + -2 {
	case 0:
		goto aM
	case 1:
		bt = 4
		goto B
	default:
	}
aN:
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if dj != 8 {
		goto aO
	}
	bu = 1
	*I(p.Add(a, u(aa))) = bu
	*I(p.Add(a, u(q))) = 4
	*I(p.Add(a, u(al))) = bu
aO:
	dk = *I(p.Add(a, u(aa)))
	if 1 < u(dk+-1) {
		goto g
	}
	dl = Fn30887(m, e)
	a = m.M
	if dl == 0 {
		goto g
	}
	am = e + 8
	s = Fn30889(m, am)
	a = m.M
	bv = Fn30890(m, am)
	a = m.M
	if -1 < bv {
		goto aP
	}
	if 0 < s {
		goto C
	}
	dm = *I(p.Add(a, v(u(e))+12))
	dn = *I(p.Add(a, base.MemoryEA(m, v(u(dm)), 12, 4)))
	do = *I(p.Add(a, v(u(e))+16))
	dp = *I(p.Add(a, base.MemoryEA(m, v(u(do)), 12, 4)))
	dq = Fn29294(m, dn, dp)
	a = m.M
	if dq == 0 {
		goto aQ
	}
	bw = Fn30891(m, am)
	a = m.M
	ab = bw & s
	an = base.B2i32(0 < bw)
r:
	if ab < 0 {
		goto aR
	}
	aL = 1
aS:
	if an != 0 {
		ao = aL
		goto l
	}
	if ab < 0 {
		ao = aL
		goto l
	}
g:
	Fn30884(m, l5, c+32)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f = l5
	goto b
L:
	cX = Fn30878(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	f = l5
	goto b
aF:
	h = c + 32
	N = e + 20
	Fn30905(m, h, 4, a1, C)
	a = m.M
	ai = Fn30901(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 20, 4)))
	if ai == 0 {
		goto aT
	}
	X = 0
	if r == X {
		aH = X
		goto D
	}
	y = X
	Y = X
	Z = X
aU:
	if y != 1 {
		goto E
	}
	if Y&r != -1 {
		goto E
	}
	bg = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = bg
	*I(p.Add(a, v(u(h))+40)) = bg
	c9 = 1
	*B(p.Add(a, v(u(h))+28)) = b(c9)
e:
	goto d
aG:
	L = Fn30890(m, K)
	a = m.M
	af = Fn30906(m, K)
	a = m.M
	if F&E != -1 {
		goto aV
	}
	if L == 1 {
		a5 = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4))) = a5
		*I(p.Add(a, v(u(g))+40)) = a5
		c3 = 1
		*B(p.Add(a, v(u(g))+28)) = b(c3)
		goto d
	}
aV:
	if E != 1 {
		goto s
	}
	if F != 1 {
		goto s
	}
	if L != -1 {
		goto s
	}
	aE = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4))) = aE
	*B(p.Add(a, v(u(g))+28)) = b(aE)
	if af == -1 {
		goto aW
	}
	a6 = 3
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4))) = a6
	goto d
s:
	if E != F {
		goto F
	}
	if E != L {
		goto F
	}
	ag = base.B2i32(L == 1) ^ base.B2i32(af == 0)
	if c2|base.B2i32(af*E != -1) != 0 {
		ah = ag
		goto G
	}
	c4 = Fn30907(m, K)
	a = m.M
	c5 = Fn30908(m, K)
	a = m.M
	if c4*c5 != 1 {
		ah = ag
		goto G
	}
	c6 = Fn30909(m, K)
	a = m.M
	if c6*af == -1 {
		goto aY
	}
	a7 = ag
aZ:
	ah = a7
G:
	a8 = c + 72
	a9 = 6
	aF = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+ah<<(uint(a9)%32))), 0, 4))) = aF
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 1))) = b(aF)
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+(ah^aF)<<(uint(a9)%32))), 0, 4))) = 2
	goto d
aW:
	a6 = aE
	goto aX
F:
	if F != 0 {
		goto a0
	}
	if E != L {
		goto a1
	}
	ba = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4))) = ba
	*I(p.Add(a, v(u(g))+40)) = ba
	goto d
aY:
	a7 = ag ^ 1
	goto aZ
a0:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4))) = 8
	goto d
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 104, 4))) = 3
	bb = 1
	if L == bb {
		goto a2
	}
	bc = bb
a3:
	*I(p.Add(a, v(u(g))+40)) = bc
	goto d
a2:
	bc = 2
	goto a3
a4:
	c7 = Fn30911(m, N)
	a = m.M
	c8 = Fn30912(m, N)
	a = m.M
	y = c7
	Y = aG
	Z = c8
	goto aU
D:
	bd = c + 72
	be = -1
	bf = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+base.B2i32(aH != be)<<(uint(bf)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+base.B2i32(aH == be)<<(uint(bf)%32))), 0, 4))) = 1
	goto e
aT:
	aG = Fn30910(m, N)
	a = m.M
	if r != 0-aG {
		goto a4
	}
	aH = aG
	goto D
E:
	if y != -1 {
		goto t
	}
	if r != 1 {
		goto t
	}
	if Y != 1 {
		goto t
	}
	aI = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = aI
	*B(p.Add(a, v(u(h))+28)) = b(aI)
	bh = 3
	if Z != -1 {
		goto a5
	}
	bi = aI
a6:
	if ai != 0 {
		goto a7
	}
	bj = bi
a8:
	*I(p.Add(a, v(u(h))+40)) = bj
	goto e
t:
	da = base.B2i32(r != y)
	if r != y {
		goto H
	}
	if r != Y {
		goto H
	}
	aj = base.B2i32(y == 1) ^ (ai | base.B2i32(Z != 0))
	if ai|base.B2i32(Z*r != -1) != 0 {
		ak = aj
		goto I
	}
	db = Fn30913(m, N)
	a = m.M
	dc = Fn30914(m, N)
	a = m.M
	if db*dc != 1 {
		ak = aj
		goto I
	}
	dd = Fn30915(m, N)
	a = m.M
	if dd*Z == -1 {
		goto a9
	}
	bk = aj
ba:
	ak = bk
I:
	bl = c + 72
	bm = 6
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+ak<<(uint(bm)%32))), 0, 4))) = aJ
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(aJ)
	*I(p.Add(a, base.MemoryEA(m, v(u(bl+(ak^aJ)<<(uint(bm)%32))), 0, 4))) = 2
	goto e
a5:
	bi = bh
	goto a6
a7:
	bj = bh
	goto a8
H:
	if Y != 0 {
		goto bb
	}
	if r != y {
		goto bc
	}
	bn = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = bn
	*I(p.Add(a, v(u(h))+40)) = bn
	goto e
a9:
	bk = aj ^ 1
	goto ba
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto e
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = 3
	bo = 1
	if y == bo {
		goto bd
	}
	bp = bo
be:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = bp
	goto e
bd:
	bp = 2
	goto be
A:
	if aK != 3 {
		bs = bq
		goto aL
	}
	goto aK
aI:
	br = 6
	goto aJ
B:
	*I(p.Add(a, u(al))) = bt
	goto aN
aM:
	bt = 1
	goto B
l:
	*I(p.Add(a, u(aa))) = ao
	goto g
C:
	ao = 1
	goto l
aQ:
	if -1 < s {
		goto g
	}
	ao = 2
	goto l
bf:
	if 0 < s {
		goto C
	}
	goto g
aP:
	bx = 0
	by = base.B2i32(bx < s)
	if s < bx {
		ab = s
		an = by
		goto r
	}
	if bv == 0 {
		ab = s
		an = by
		goto r
	}
	dr = *I(p.Add(a, v(u(e))+12))
	ds = *I(p.Add(a, base.MemoryEA(m, v(u(dr)), 12, 4)))
	dt = *I(p.Add(a, v(u(e))+16))
	du = *I(p.Add(a, base.MemoryEA(m, v(u(dt)), 12, 4)))
	dv = Fn29294(m, ds, du)
	a = m.M
	if dv == 0 {
		goto bf
	}
	bz = 0
	bA = Fn30891(m, am)
	a = m.M
	ab = bA
	an = base.B2i32(bz < s) & base.B2i32(bz < bA)
	goto r
aR:
	aL = 2
	goto aS
aq:
	if aO != 0 {
		goto c
	}
	aR = 0
	d5 = Fn30917(m, e)
	a = m.M
	if d5 != 0 {
		Q = aR
		goto h
	}
	at = e + 8
	d6 = Fn30916(m, at)
	a = m.M
	if d6 != 0 {
		Q = aR
		goto h
	}
	d7 = Fn30918(m, e)
	a = m.M
	if d7 == 0 {
		Q = aR
		goto h
	}
	bR = 0
	bS = Fn30888(m, at)
	a = m.M
	d8 = Fn30919(m, at)
	a = m.M
	if bS != bR-d8 {
		Q = bR
		goto h
	}
	if bS != 0 {
		Q = 1
		goto h
	}
	bT = *I(p.Add(a, v(u(e))+12))
	d9 = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 8, 4)))
	ea = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 12, 4)))
	eb = Fn30920(m, at)
	a = m.M
	ec = Fn29555(m, d9, ea, eb)
	a = m.M
	Q = base.B2i32(ec == -1)
h:
	if Q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+136)) = 1
	*I(p.Add(a, v(u(c))+72)) = 2
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	ee = *I(p.Add(a, base.MemoryEA(m, v(u(ed)), 12, 4)))
	ef = Fn30921(m, o)
	a = m.M
	eg = Fn30920(m, o)
	a = m.M
	eh = Fn29558(m, ee, ef, eg)
	a = m.M
	if eh != 0 {
		goto c
	}
	ei = 1
	*B(p.Add(a, v(u(c))+132)) = b(ei)
	*I(p.Add(a, v(u(c))+72)) = 4
	goto c
as:
	if aO != 4 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	dR = Fn30920(m, o)
	a = m.M
	dS = Fn29558(m, dP, dQ, dR)
	a = m.M
	bM = *I(p.Add(a, v(u(o))+8))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	dV = Fn30921(m, o)
	a = m.M
	dW = Fn29558(m, dT, dU, dV)
	a = m.M
	if dS != 0-dW {
		goto c
	}
	aQ = 0
	dX = Fn30917(m, e)
	a = m.M
	if dX != 0 {
		P = aQ
		goto i
	}
	as = e + 8
	dY = Fn30916(m, as)
	a = m.M
	if dY != 0 {
		P = aQ
		goto i
	}
	dZ = Fn30918(m, e)
	a = m.M
	if dZ == 0 {
		P = aQ
		goto i
	}
	bN = 0
	bO = Fn30888(m, as)
	a = m.M
	d0 = Fn30919(m, as)
	a = m.M
	if bO != bN-d0 {
		P = bN
		goto i
	}
	if bO != 0 {
		P = 1
		goto i
	}
	bP = *I(p.Add(a, v(u(e))+12))
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 8, 4)))
	d2 = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 12, 4)))
	d3 = Fn30920(m, as)
	a = m.M
	d4 = Fn29555(m, d1, d2, d3)
	a = m.M
	P = base.B2i32(d4 == -1)
i:
	if P == 0 {
		goto c
	}
	bQ = 1
	*I(p.Add(a, v(u(c))+136)) = bQ
	*I(p.Add(a, v(u(c))+72)) = bQ
	goto c
ar:
	aP = 0
	dC = Fn30917(m, e)
	a = m.M
	if dC != 0 {
		O = aP
		goto j
	}
	ar = e + 8
	dD = Fn30916(m, ar)
	a = m.M
	if dD != 0 {
		O = aP
		goto j
	}
	dE = Fn30918(m, e)
	a = m.M
	if dE == 0 {
		O = aP
		goto j
	}
	bH = 0
	bI = Fn30888(m, ar)
	a = m.M
	dF = Fn30919(m, ar)
	a = m.M
	if bI != bH-dF {
		O = bH
		goto j
	}
	if bI != 0 {
		O = 1
		goto j
	}
	bJ = *I(p.Add(a, v(u(e))+12))
	dG = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 8, 4)))
	dH = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 12, 4)))
	dI = Fn30920(m, ar)
	a = m.M
	dJ = Fn29555(m, dG, dH, dI)
	a = m.M
	O = base.B2i32(dJ == -1)
j:
	if O == 0 {
		goto c
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	dL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	dM = Fn30921(m, o)
	a = m.M
	dN = Fn29558(m, dK, dL, dM)
	a = m.M
	if dN == 0 {
		dO = 1
		*B(p.Add(a, v(u(c))+132)) = b(dO)
		goto c
	}
	*I(p.Add(a, v(u(c))+72)) = 1
	goto c
x:
	if aS != 3 {
		bW = bU
		goto aw
	}
	goto av
at:
	bV = 6
	goto au
y:
	*I(p.Add(a, u(aq))) = bX
	goto ay
ax:
	bX = 1
	goto y
k:
	*I(p.Add(a, u(ac))) = aw
	R = 1
	goto f
z:
	aw = 1
	goto k
aB:
	if -1 < t {
		R = 0
		goto f
	}
	aw = 2
	goto k
bg:
	b7 = 0
	if b7 < t {
		goto z
	}
	R = b7
	goto f
aA:
	b2 = 0
	b3 = base.B2i32(b2 < t)
	if t < b2 {
		ad = t
		av = b3
		goto q
	}
	if b0 == 0 {
		ad = t
		av = b3
		goto q
	}
	eu = *I(p.Add(a, v(u(e))+12))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 12, 4)))
	ew = *I(p.Add(a, v(u(e))+16))
	ex = *I(p.Add(a, base.MemoryEA(m, v(u(ew)), 12, 4)))
	ey = Fn29294(m, ev, ex)
	a = m.M
	if ey == 0 {
		goto bg
	}
	b4 = 0
	b5 = Fn30891(m, au)
	a = m.M
	ad = b5
	av = base.B2i32(b4 < t) & base.B2i32(b4 < b5)
	goto q
aC:
	aT = 2
	goto aD
o:
	if w != 0 {
		goto J
	}
	if z != ay {
		goto J
	}
	cg = 4
	*I(p.Add(a, v(u(k))+104)) = cg
	*I(p.Add(a, v(u(k))+40)) = cg
	goto p
ag:
	ce = 2
	goto ah
ai:
	cf = 1
	goto aj
J:
	if ay*z == -1 {
		goto bh
	}
	eL = base.B2i32(w == -1)
	if w == -1 {
		goto bi
	}
	ch = 2
bj:
	*I(p.Add(a, v(u(k))+104)) = ch
	if w == -1 {
		goto bk
	}
	ci = 1
bl:
	*I(p.Add(a, v(u(k))+40)) = ci
	goto p
bh:
	eM = base.B2i32(z == -1)
	if z == -1 {
		goto bm
	}
	cj = 2
bn:
	*I(p.Add(a, v(u(k))+104)) = cj
	if z == -1 {
		goto bo
	}
	ck = 1
bp:
	*I(p.Add(a, v(u(k))+40)) = ck
	goto p
bi:
	ch = 1
	goto bj
bk:
	ci = 2
	goto bl
bm:
	cj = 1
	goto bn
bo:
	ck = 2
	goto bp
w:
	*I(p.Add(a, v(u(G))+104)) = cl
	goto ao
an:
	cl = 1
	goto w
S:
	fj = Fn30897(m, c+32, e, l5)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	Fn30898(m, l0, l1, c+32, c+460, e, e+8, 4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *I(p.Add(a, v(u(c))+460))
	f = fm
	goto b
T:
	n = c + 32
	cy = Fn30922(m, U)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 5
	cz = 24
	cA = U + cy*cz
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(cA+cz)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = fS
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(cA+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = fT
	W = U + cy*56
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(W+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = fU
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(W+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fV
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = fW
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(W+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fX
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(W+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = fZ
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 36, 4)))
	cC = Fn30901(m, l0)
	a = m.M
	if cC != 0 {
		aW = 0
		goto bq
	}
	e6 = Fn30916(m, T)
	a = m.M
	aW = e6
bq:
	cD = 1
	cE = Fn30890(m, T)
	a = m.M
	if cB == cD {
		goto br
	}
	cF = cE
bs:
	ae = cF * cB
	e7 = base.B2i32(ae == 1)
	if ae == 1 {
		goto bt
	}
	cG = cD
bu:
	if ae != 0 {
		goto bv
	}
	cH = 4
bw:
	*I(p.Add(a, v(u(n))+104)) = cH
	if ae == 1 {
		goto bx
	}
	cI = 2
by:
	if ae != 0 {
		goto bz
	}
	cJ = 4
bA:
	*I(p.Add(a, v(u(n))+40)) = cJ
	if cC|base.B2i32(aW != 0) != 0 {
		goto bB
	}
	e8 = Fn30923(m, l0)
	a = m.M
	aX = e8
bC:
	cN = *D(p.Add(a, v(u(n))+8))
	f1 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 8)))
	cO = base.F64_sub(cN, f1)
	cP = *D(p.Add(a, v(u(n))+16))
	f2 = *D(p.Add(a, base.MemoryEA(m, v(u(aX)), 16, 8)))
	cQ = base.F64_sub(cP, f2)
	*D(p.Add(a, v(u(n))+88)) = base.F64_add(base.F64_mul(cO, cO), base.F64_mul(cQ, cQ))
	if cE != 0 {
		goto bD
	}
	fa = Fn30903(m, l1)
	a = m.M
	f3 = *D(p.Add(a, v(u(n))+16))
	f4 = *D(p.Add(a, v(u(n))+8))
	aY = fa
	cR = f4
	cS = f3
bE:
	f5 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	cT = base.F64_sub(cR, f5)
	f6 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	cU = base.F64_sub(cS, f6)
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 8))) = base.F64_add(base.F64_mul(cT, cT), base.F64_mul(cU, cU))
	aZ = 4
	cK = 1
	goto Z
m:
	if x != 0 {
		goto K
	}
	if A != aA {
		goto K
	}
	ct = 4
	*I(p.Add(a, v(u(l))+104)) = ct
	*I(p.Add(a, v(u(l))+40)) = ct
	goto n
V:
	cr = 2
	goto W
X:
	cs = 1
	goto Y
K:
	if aA*A == -1 {
		goto bF
	}
	e4 = base.B2i32(x == -1)
	if x == -1 {
		goto bG
	}
	cu = 2
bH:
	*I(p.Add(a, v(u(l))+104)) = cu
	if x == -1 {
		goto bI
	}
	cv = 1
bJ:
	*I(p.Add(a, v(u(l))+40)) = cv
	goto n
bF:
	e5 = base.B2i32(A == -1)
	if A == -1 {
		goto bK
	}
	cw = 2
bL:
	*I(p.Add(a, v(u(l))+104)) = cw
	if A == -1 {
		goto bM
	}
	cx = 1
bN:
	*I(p.Add(a, v(u(l))+40)) = cx
	goto n
bG:
	cu = 1
	goto bH
bI:
	cv = 2
	goto bJ
bK:
	cw = 1
	goto bL
bM:
	cx = 2
	goto bN
br:
	cF = aW
	goto bs
bt:
	cG = 2
	goto bu
bv:
	cH = cG
	goto bw
bx:
	cI = 1
	goto by
bz:
	cJ = cI
	goto bA
bB:
	e9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aX = e9
	goto bC
bD:
	fb = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aY = fb
	cR = cN
	cS = cP
	goto bE
v:
	*I(p.Add(a, v(u(H))+104)) = cL
	goto ae
ad:
	cL = 1
	goto v
R:
	fp = i(m.ExcTag)
	f0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = 10840972
	fq = Fn7946(m, aC+4)
	a = m.M
	fr = Fn8959(m, aC)
	a = m.M
	{
		m.ExcTag = u(fp)
		m.ExcVals[0] = v(f0)
		m.ExcPending = 1
	}
	goto a
}
func Fn32924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cd, c, e, ce, am, q, z, cf, cg, ch, ci, aG, cj, h, G, ck i
	var A, C, aH, aI, aJ, H, V, aK, cl, an, aL, W, cm, cn, co, aM i
	var X, aN, aO, ao, aP, aQ, aR, k, K, Y, r, R, ap, aq, aS, aT i
	var aU, cp, cq, w, S, T, aV, cr, ar, aW, aX, aY, cs, Z, ct, cu i
	var cv, aZ, aa, a0, a1, as, a2, a3, a4, ab, ac, cw, cx, a5, at, cy i
	var cz, a6, cA, a7, a8, cB, a9, cC, cD, cE, ad, ba, au, bb, bc, bd i
	var av, be, cF, cG, cH, g, aw, cI, ae, af, cJ, cK, cL, bf, cM, cN i
	var cO, cP, cQ, bg, cR, cS, cT, cU, bh, cV, cW, cX, cY, cZ, c0, bi i
	var c1, c2, c3, c4, c5, c6, c7, c8, bj, ax, c9, da, bk, db, bl, bm i
	var dc, bn, dd, de, df, dg, dh, di, dj, dk, dl, l, ay, az, ag, bo i
	var bp, bq, br, L, bs, dm, dn, s, x, ah, do, dp, ai, dq, bt, bu i
	var bv, dr, bw, bx, ds, by, bz, E, aA, dt, du, dv, dw, bA, dx, dy i
	var dz, dA, dB, dC, dD, N, O, dE, n, bB, bC, bD, bE, P, bF, dF i
	var dG, t, y, aj, dH, dI, ak, dJ, bG, bH, bI, dK, bJ, bK, dL, bL i
	var bM, o, bN, bO, bP, Q, bQ, bR, dM, aB, bS, bT, bU, U, dN, bV i
	var bW, bX, bY, dO, dP, aC, dQ, dR, aD, aE, bZ, F, aF, dS, dT, dU i
	var dV, b0, dW, dX, dY, dZ, d0, d1, d2, f, al, d3, d4, d5, d6, d7 i
	var b1, b2, b3, b4 i
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en j
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD j
	var eE, eF, eG j
	var b5, eH, b6, b7, eI, b8, eJ, eK, b9, ca, eL, cb, eM, cc d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cf, cs, cy, cC, c9, do, dq, dr, ds, dH, dJ, dK, dL, dN, dZ, d6
	_ = d7
	cd = m.G0
	c = cd - 496
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4))) = l5
	e = Fn32927(m, c+208, l0, l1, l3, l4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 1))))
	d8 = *J(p.Add(a, base.MemoryEA(m, v(u(l2+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = d8
	*I(p.Add(a, v(u(c))+40)) = 10841392
	d9 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, v(u(c))+48)) = d9
	q = c + 64
	base.MemoryCopy(m, q, l2+24, i(144))
	z = e + 224
	switch am + -97 {
	case 0, 5, 18:
		goto A
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto l
	case 2:
		goto B
	case 3:
		f = l5
		goto b
	case 4:
		goto C
	case 8:
		goto D
	case 12:
		goto E
	case 19:
		goto F
	default:
	}
	if am != 48 {
		goto l
	}
	f = l5
b:
	m.G0 = c + 496
	return f
a:
	return 0
l:
	al = Fn29535(m, c+24, base.I32_extend8_s(am))
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+16)) = 283467841924
	*I(p.Add(a, v(u(c))+12)) = 647786
	*I(p.Add(a, v(u(c))+8)) = 247352
	Fn29536(m, al, c+8)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dA = Fn32928(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		f = l5
		goto b
	}
	dC = 1
	*B(p.Add(a, v(u(c))+140)) = b(dC)
	dD = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if dD != 0 {
		goto H
	}
	N = e + 8
	O = e + 56
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 260, 4)))
	if dE != 0 {
		goto I
	}
	n = c + 40
	bB = 0
	bC = Fn32972(m, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4))) = 6
	b4 = 56
	bD = 24
	bE = O + bC*bD
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(bE+bD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b4)), 0, 8))) = eq
	er = *J(p.Add(a, base.MemoryEA(m, v(u(bE+16)), 0, 8)))
	*J(p.Add(a, v(u(n))+8)) = er
	P = O + bC*b4
	es = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = es
	et = *J(p.Add(a, base.MemoryEA(m, v(u(P+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = et
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(P+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eu
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 8))) = ev
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(P+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = ew
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(P+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ex
	bF = Fn32951(m, l0)
	a = m.M
	if bF != 0 {
		t = bB
		y = bB
		goto J
	}
	dF = Fn32940(m, N)
	a = m.M
	dG = Fn32966(m, N)
	a = m.M
	t = dF
	y = dG
J:
	aj = Fn32937(m, N)
	a = m.M
	dH = base.B2i32(y != aj)
	if y != aj {
		goto f
	}
	if bF^1 == 0 {
		goto f
	}
	dI = Fn32969(m, N)
	a = m.M
	if dI*t != -1 {
		goto f
	}
	ak = 1
	dJ = base.B2i32(t == ak)
	if t == ak {
		goto K
	}
	bG = ak
L:
	*I(p.Add(a, v(u(n))+104)) = bG
	if t == ak {
		goto M
	}
	bH = 2
N:
	*I(p.Add(a, v(u(n))+40)) = bH
g:
	aE = 3
	bZ = 0
O:
	*I(p.Add(a, v(u(c))+24)) = aE
	F = c + 40
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	if u(aF+-1) < 2 {
		goto P
	}
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 4)))
	if 1 < u(dS+-1) {
		goto Q
	}
P:
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(F))+24)) = dT
Q:
	dU = base.B2i32(aF != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 100, 1))) = b(dU)
	if aF != 3 {
		goto R
	}
	*I(p.Add(a, v(u(F))+40)) = 4
R:
	dV = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 104, 4)))
	switch dV + -2 {
	case 0:
		goto S
	case 1:
		b0 = 4
		goto m
	default:
	}
T:
	dW = Fn32944(m, c+40, e, aE, bZ, l5)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 0 {
		f = l5
		goto b
	}
	Fn32933(m, l5, c+40)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	f = l5
	goto b
C:
	di = Fn32928(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		f = l5
		goto b
	}
	dk = 1
	*B(p.Add(a, v(u(c))+140)) = b(dk)
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 225, 1))))
	if dl != 0 {
		f = l5
		goto b
	}
	l = c + 40
	ay = 56
	az = e + ay
	ag = e + 8
	bo = 0
	bp = Fn32972(m, az)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4))) = 6
	bq = 24
	br = az + bp*bq
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(br+bq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ay)), 0, 8))) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(br+16)), 0, 8)))
	*J(p.Add(a, v(u(l))+8)) = ej
	L = az + bp*ay
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = ek
	el = *J(p.Add(a, base.MemoryEA(m, v(u(L+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = el
	em = *J(p.Add(a, base.MemoryEA(m, v(u(L+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = em
	en = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 8))) = en
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(L+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = eo
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(L+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ep
	bs = Fn32951(m, l0)
	a = m.M
	if bs != 0 {
		s = bo
		x = bo
		goto U
	}
	dm = Fn32940(m, ag)
	a = m.M
	dn = Fn32966(m, ag)
	a = m.M
	s = dm
	x = dn
U:
	ah = Fn32937(m, ag)
	a = m.M
	do = base.B2i32(x != ah)
	if x != ah {
		goto h
	}
	if bs^1 == 0 {
		goto h
	}
	dp = Fn32969(m, ag)
	a = m.M
	if dp*s != -1 {
		goto h
	}
	ai = 1
	dq = base.B2i32(s == ai)
	if s == ai {
		goto V
	}
	bt = ai
W:
	*I(p.Add(a, v(u(l))+104)) = bt
	if s == ai {
		goto X
	}
	bu = 2
Y:
	*I(p.Add(a, v(u(l))+40)) = bu
i:
	*I(p.Add(a, v(u(c))+24)) = 3
	E = c + 40
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	if u(aA+-1) < 2 {
		goto Z
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 4)))
	if 1 < u(dt+-1) {
		goto aa
	}
Z:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4)))
	*I(p.Add(a, v(u(E))+24)) = du
aa:
	dv = base.B2i32(aA != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 1))) = b(dv)
	if aA != 3 {
		goto ab
	}
	*I(p.Add(a, v(u(E))+40)) = 4
ab:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 104, 4)))
	switch dw + -2 {
	case 0:
		goto ac
	case 1:
		bA = 4
		goto n
	default:
	}
ad:
	dx = Fn32944(m, c+40, e, 3, 0, l5)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		f = l5
		goto b
	}
	Fn32933(m, l5, c+40)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f = l5
	goto b
F:
	cG = Fn32929(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn32935(m, l0, l1, c+40, e+56, z, g, l3)
	a = m.M
	aw = *I(p.Add(a, v(u(c))+144))
	if aw != 3 {
		goto ae
	}
	cI = 1
	*B(p.Add(a, v(u(c))+140)) = b(cI)
ae:
	ae = c + 144
	af = c + 80
	cJ = *I(p.Add(a, v(u(c))+80))
	switch cJ {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	case 4:
		goto ah
	}
c:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	c9 = base.B2i32(ax != 3)
	if ax != 3 {
		goto o
	}
	if bj != 3 {
		goto o
	}
	da = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if da == 3 {
		goto ai
	}
	bk = 5
aj:
	*I(p.Add(a, u(q))) = bk
ak:
	*I(p.Add(a, u(af))) = 4
	db = *I(p.Add(a, u(ae)))
	bl = db
al:
	switch bl + -2 {
	case 0:
		goto am
	case 1:
		bm = 4
		goto p
	default:
	}
an:
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if dc != 8 {
		goto ao
	}
	bn = 1
	*I(p.Add(a, u(af))) = bn
	*I(p.Add(a, u(q))) = 4
	*I(p.Add(a, u(ae))) = bn
ao:
	dd = Fn32932(m, af, e, l3)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 0 {
		goto ap
	}
	df = Fn32941(m, c+40, e, l5)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df != 0 {
		f = l5
		goto b
	}
ap:
	Fn32933(m, l5, c+40)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = l5
	goto b
D:
	ad = c + 40
	ba = 56
	au = e + ba
	bb = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4))) = bb
	b1 = 80
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(e+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ba)), 0, 8))) = ea
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 8)))
	*J(p.Add(a, v(u(ad))+8)) = eb
	b2 = 120
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b2)), 0, 8))) = ec
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(e+b2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = ed
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 64, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(e+144)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = eg
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 128, 8))) = eh
	bc = c + b1
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	av = 1
	be = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bc+base.B2i32(bd != av)<<(uint(be)%32))), 0, 4))) = av
	*I(p.Add(a, base.MemoryEA(m, v(u(bc+base.B2i32(bd == av)<<(uint(be)%32))), 0, 4))) = bb
	*I(p.Add(a, v(u(c))+144)) = 1
	Fn32933(m, l5, c+40)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	f = l5
	goto b
E:
	ch = Fn32929(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		f = l5
		goto b
	}
	aG = e + 56
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if cj != 1 {
		goto aq
	}
	h = c + 40
	G = e + 8
	Fn32955(m, h, 4, aG, z)
	a = m.M
	ck = Fn32951(m, l0)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 28, 4)))
	C = Fn32937(m, G)
	a = m.M
	if A != 0-C {
		goto ar
	}
	aH = c + 80
	aI = -1
	aJ = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+base.B2i32(C == aI)<<(uint(aJ)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aH+base.B2i32(C != aI)<<(uint(aJ)%32))), 0, 4))) = 1
d:
	ab = c + 144
	ac = c + 80
	cw = *I(p.Add(a, v(u(c))+144))
	if cw != 3 {
		goto as
	}
	cx = 1
	*B(p.Add(a, v(u(c))+140)) = b(cx)
as:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	cy = base.B2i32(at != 3)
	if at != 3 {
		goto q
	}
	if a5 != 3 {
		goto q
	}
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if cz == 3 {
		goto at
	}
	a6 = 5
au:
	*I(p.Add(a, u(q))) = a6
av:
	*I(p.Add(a, u(ac))) = 4
	cA = *I(p.Add(a, u(ab)))
	a7 = cA
aw:
	switch a7 + -2 {
	case 0:
		goto ax
	case 1:
		a8 = 4
		goto r
	default:
	}
ay:
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if cB != 8 {
		goto az
	}
	a9 = 1
	*I(p.Add(a, u(ac))) = a9
	*I(p.Add(a, u(q))) = 4
	*I(p.Add(a, u(ab))) = a9
az:
	cC = Fn32932(m, ac, e, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn32933(m, l5, c+40)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	f = l5
	goto b
A:
	cf = Fn32928(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	f = l5
	goto b
aq:
	k = c + 40
	K = e + 32
	Fn32955(m, k, 4, aG, z)
	a = m.M
	Y = Fn32951(m, l0)
	a = m.M
	r = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if Y == 0 {
		goto aA
	}
	R = 0
	if r == R {
		aq = R
		goto s
	}
	w = R
	S = R
	T = R
aB:
	if w != 1 {
		goto t
	}
	if S&r != -1 {
		goto t
	}
	aV = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4))) = aV
	*I(p.Add(a, v(u(k))+40)) = aV
	cr = 1
	*B(p.Add(a, v(u(k))+28)) = b(cr)
e:
	goto d
ar:
	H = Fn32939(m, G)
	a = m.M
	V = Fn32956(m, G)
	a = m.M
	if C&A != -1 {
		goto aC
	}
	if H == 1 {
		aK = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = aK
		*I(p.Add(a, v(u(h))+40)) = aK
		cl = 1
		*B(p.Add(a, v(u(h))+28)) = b(cl)
		goto d
	}
aC:
	if A != 1 {
		goto j
	}
	if C != 1 {
		goto j
	}
	if H != -1 {
		goto j
	}
	an = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4))) = an
	*B(p.Add(a, v(u(h))+28)) = b(an)
	if V == -1 {
		goto aD
	}
	aL = 3
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = aL
	goto d
j:
	if A != C {
		goto u
	}
	if A != H {
		goto u
	}
	W = base.B2i32(H == 1) ^ base.B2i32(V == 0)
	if ck|base.B2i32(V*A != -1) != 0 {
		X = W
		goto v
	}
	cm = Fn32957(m, G)
	a = m.M
	cn = Fn32958(m, G)
	a = m.M
	if cm*cn != 1 {
		X = W
		goto v
	}
	co = Fn32959(m, G)
	a = m.M
	if co*V == -1 {
		goto aF
	}
	aM = W
aG:
	X = aM
v:
	aN = c + 80
	aO = 6
	ao = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+X<<(uint(aO)%32))), 0, 4))) = ao
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 28, 1))) = b(ao)
	*I(p.Add(a, base.MemoryEA(m, v(u(aN+(X^ao)<<(uint(aO)%32))), 0, 4))) = 2
	goto d
aD:
	aL = an
	goto aE
u:
	if C != 0 {
		goto aH
	}
	if A != H {
		goto aI
	}
	aP = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = aP
	*I(p.Add(a, v(u(h))+40)) = aP
	goto d
aF:
	aM = W ^ 1
	goto aG
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4))) = 8
	goto d
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 104, 4))) = 3
	aQ = 1
	if H == aQ {
		goto aJ
	}
	aR = aQ
aK:
	*I(p.Add(a, v(u(h))+40)) = aR
	goto d
aJ:
	aR = 2
	goto aK
aL:
	cp = Fn32961(m, K)
	a = m.M
	cq = Fn32962(m, K)
	a = m.M
	w = cp
	S = ap
	T = cq
	goto aB
s:
	aS = c + 80
	aT = -1
	aU = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+base.B2i32(aq != aT)<<(uint(aU)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+base.B2i32(aq == aT)<<(uint(aU)%32))), 0, 4))) = 1
	goto e
aA:
	ap = Fn32960(m, K)
	a = m.M
	if r != 0-ap {
		goto aL
	}
	aq = ap
	goto s
t:
	if w != -1 {
		goto k
	}
	if r != 1 {
		goto k
	}
	if S != 1 {
		goto k
	}
	ar = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4))) = ar
	*B(p.Add(a, v(u(k))+28)) = b(ar)
	aW = 3
	if T != -1 {
		goto aM
	}
	aX = ar
aN:
	if Y != 0 {
		goto aO
	}
	aY = aX
aP:
	*I(p.Add(a, v(u(k))+40)) = aY
	goto e
k:
	cs = base.B2i32(r != w)
	if r != w {
		goto w
	}
	if r != S {
		goto w
	}
	Z = base.B2i32(w == 1) ^ (Y | base.B2i32(T != 0))
	if Y|base.B2i32(T*r != -1) != 0 {
		aa = Z
		goto x
	}
	ct = Fn32963(m, K)
	a = m.M
	cu = Fn32964(m, K)
	a = m.M
	if ct*cu != 1 {
		aa = Z
		goto x
	}
	cv = Fn32965(m, K)
	a = m.M
	if cv*T == -1 {
		goto aQ
	}
	aZ = Z
aR:
	aa = aZ
x:
	a0 = c + 80
	a1 = 6
	as = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(a0+aa<<(uint(a1)%32))), 0, 4))) = as
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 28, 1))) = b(as)
	*I(p.Add(a, base.MemoryEA(m, v(u(a0+(aa^as)<<(uint(a1)%32))), 0, 4))) = 2
	goto e
aM:
	aX = aW
	goto aN
aO:
	aY = aW
	goto aP
w:
	if S != 0 {
		goto aS
	}
	if r != w {
		goto aT
	}
	a2 = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4))) = a2
	*I(p.Add(a, v(u(k))+40)) = a2
	goto e
aQ:
	aZ = Z ^ 1
	goto aR
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 4))) = 8
	goto e
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = 3
	a3 = 1
	if w == a3 {
		goto aU
	}
	a4 = a3
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4))) = a4
	goto e
aU:
	a4 = 2
	goto aV
q:
	if at != 3 {
		a7 = a5
		goto aw
	}
	goto av
at:
	a6 = 6
	goto au
r:
	*I(p.Add(a, u(ab))) = a8
	goto ay
ax:
	a8 = 1
	goto r
af:
	if aw != 0 {
		goto c
	}
	c1 = Fn32936(m, e)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+144)) = 1
	*I(p.Add(a, v(u(c))+80)) = 2
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c3)), 12, 4)))
	c5 = Fn32971(m, g)
	a = m.M
	c6 = Fn32970(m, g)
	a = m.M
	c7 = Fn30039(m, g, c4, c5, c6)
	a = m.M
	if c7 != 0 {
		goto c
	}
	c8 = 1
	*B(p.Add(a, v(u(c))+140)) = b(c8)
	*I(p.Add(a, v(u(c))+80)) = 4
	goto c
ah:
	if aw != 4 {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 12, 4)))
	cT = Fn32970(m, g)
	a = m.M
	cU = Fn30039(m, g, cR, cS, cT)
	a = m.M
	bh = *I(p.Add(a, v(u(g))+20))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	cX = Fn32971(m, g)
	a = m.M
	cY = Fn30039(m, g, cV, cW, cX)
	a = m.M
	if cU != 0-cY {
		goto c
	}
	cZ = Fn32936(m, e)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto c
	}
	bi = 1
	*I(p.Add(a, v(u(c))+144)) = bi
	*I(p.Add(a, v(u(c))+80)) = bi
	goto c
ag:
	cK = Fn32936(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 8, 4)))
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 12, 4)))
	cO = Fn32971(m, g)
	a = m.M
	cP = Fn30039(m, g, cM, cN, cO)
	a = m.M
	if cP == 0 {
		cQ = 1
		*B(p.Add(a, v(u(c))+140)) = b(cQ)
		goto c
	}
	*I(p.Add(a, v(u(c))+80)) = 1
	goto c
o:
	if ax != 3 {
		bl = bj
		goto al
	}
	goto ak
ai:
	bk = 6
	goto aj
p:
	*I(p.Add(a, u(ae))) = bm
	goto an
am:
	bm = 1
	goto p
h:
	if s != 0 {
		goto y
	}
	if x != ah {
		goto y
	}
	bv = 4
	*I(p.Add(a, v(u(l))+104)) = bv
	*I(p.Add(a, v(u(l))+40)) = bv
	goto i
V:
	bt = 2
	goto W
X:
	bu = 1
	goto Y
y:
	if ah*x == -1 {
		goto aW
	}
	dr = base.B2i32(s == -1)
	if s == -1 {
		goto aX
	}
	bw = 2
aY:
	*I(p.Add(a, v(u(l))+104)) = bw
	if s == -1 {
		goto aZ
	}
	bx = 1
a0:
	*I(p.Add(a, v(u(l))+40)) = bx
	goto i
aW:
	ds = base.B2i32(x == -1)
	if x == -1 {
		goto a1
	}
	by = 2
a2:
	*I(p.Add(a, v(u(l))+104)) = by
	if x == -1 {
		goto a3
	}
	bz = 1
a4:
	*I(p.Add(a, v(u(l))+40)) = bz
	goto i
aX:
	bw = 1
	goto aY
aZ:
	bx = 2
	goto a0
a1:
	by = 1
	goto a2
a3:
	bz = 2
	goto a4
n:
	*I(p.Add(a, v(u(E))+104)) = bA
	goto ad
ac:
	bA = 1
	goto n
H:
	dZ = Fn32946(m, c+40, e, l5)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn32947(m, l0, l1, c+40, c+492, e, e+8, 4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = *I(p.Add(a, v(u(c))+492))
	f = d2
	goto b
I:
	o = c + 40
	bN = Fn32972(m, O)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4))) = 5
	b3 = 56
	bO = 24
	bP = O + bN*bO
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bP+bO)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b3)), 0, 8))) = ey
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(bP+16)), 0, 8)))
	*J(p.Add(a, v(u(o))+8)) = ez
	Q = O + bN*b3
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(Q+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = eA
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(Q+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = eB
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 8))) = eC
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(Q+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = eD
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 80, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 128, 8))) = eE
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(Q+96)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = eF
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 36, 4)))
	bR = Fn32951(m, l0)
	a = m.M
	if bR != 0 {
		aB = 0
		goto a5
	}
	dM = Fn32966(m, N)
	a = m.M
	aB = dM
a5:
	bS = 1
	bT = Fn32939(m, N)
	a = m.M
	if bQ == bS {
		goto a6
	}
	bU = bT
a7:
	U = bU * bQ
	dN = base.B2i32(U == 1)
	if U == 1 {
		goto a8
	}
	bV = bS
a9:
	if U != 0 {
		goto ba
	}
	bW = 4
bb:
	*I(p.Add(a, v(u(o))+104)) = bW
	if U == 1 {
		goto bc
	}
	bX = 2
bd:
	if U != 0 {
		goto be
	}
	bY = 4
bf:
	*I(p.Add(a, v(u(o))+40)) = bY
	if bR|base.B2i32(aB != 0) != 0 {
		goto bg
	}
	dO = Fn32973(m, l0)
	a = m.M
	aC = dO
bh:
	b5 = *D(p.Add(a, v(u(o))+8))
	eH = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 8)))
	b6 = base.F64_sub(b5, eH)
	b7 = *D(p.Add(a, v(u(o))+16))
	eI = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 8)))
	b8 = base.F64_sub(b7, eI)
	*D(p.Add(a, v(u(o))+88)) = base.F64_add(base.F64_mul(b6, b6), base.F64_mul(b8, b8))
	if bT != 0 {
		goto bi
	}
	dQ = Fn32953(m, l1)
	a = m.M
	eJ = *D(p.Add(a, v(u(o))+16))
	eK = *D(p.Add(a, v(u(o))+8))
	aD = dQ
	b9 = eK
	ca = eJ
bj:
	eL = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 8)))
	cb = base.F64_sub(b9, eL)
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 8)))
	cc = base.F64_sub(ca, eM)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 152, 8))) = base.F64_add(base.F64_mul(cb, cb), base.F64_mul(cc, cc))
	aE = 4
	bZ = 1
	goto O
f:
	if t != 0 {
		goto z
	}
	if y != aj {
		goto z
	}
	bI = 4
	*I(p.Add(a, v(u(n))+104)) = bI
	*I(p.Add(a, v(u(n))+40)) = bI
	goto g
K:
	bG = 2
	goto L
M:
	bH = 1
	goto N
z:
	if aj*y == -1 {
		goto bk
	}
	dK = base.B2i32(t == -1)
	if t == -1 {
		goto bl
	}
	bJ = 2
bm:
	*I(p.Add(a, v(u(n))+104)) = bJ
	if t == -1 {
		goto bn
	}
	bK = 1
bo:
	*I(p.Add(a, v(u(n))+40)) = bK
	goto g
bk:
	dL = base.B2i32(y == -1)
	if y == -1 {
		goto bp
	}
	bL = 2
bq:
	*I(p.Add(a, v(u(n))+104)) = bL
	if y == -1 {
		goto br
	}
	bM = 1
bs:
	*I(p.Add(a, v(u(n))+40)) = bM
	goto g
bl:
	bJ = 1
	goto bm
bn:
	bK = 2
	goto bo
bp:
	bL = 1
	goto bq
br:
	bM = 2
	goto bs
a6:
	bU = aB
	goto a7
a8:
	bV = 2
	goto a9
ba:
	bW = bV
	goto bb
bc:
	bX = 1
	goto bd
be:
	bY = bX
	goto bf
bg:
	dP = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aC = dP
	goto bh
bi:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aD = dR
	b9 = b5
	ca = b7
	goto bj
m:
	*I(p.Add(a, v(u(F))+104)) = b0
	goto T
S:
	b0 = 1
	goto m
G:
	d5 = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4))) = 10840972
	d6 = Fn7946(m, al+4)
	a = m.M
	d7 = Fn8959(m, al)
	a = m.M
	{
		m.ExcTag = u(d5)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto a
}
func Fn33061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ao, c, ap, aq, ar, as, at, au, n, o, av, aw, E, q, r, F i
	var G, ax, ay, s, K, d, t, L, N, O, f, w, az, aA, aB, aC i
	var x, P, Q, aD, aE, aF, R, y, aG, S, aH, T, aI, U, V, z i
	var aJ, aK, aL, aM, W, l, aN, aO, aP, aQ, aR, aS, aT, X, e, A i
	var Y, Z, aa, aU, aV, g, aW, aX, C, ab, ac, aY, aZ, a0, ad, D i
	var a1, ae, a2, af, a3, ag, a4, a5, a6, a7, a8, a9, ba, bb, ah, ai i
	var bc, bd, k, be, bf, bg, bh, bi, aj, bj, bk, bl, bm, bn, ak, bo i
	var bp, al, bq, br, am, bs, bt, an, bu i
	var bv, bw, bx, by, bz, bA j
	_, _ = bi, bl
	ao = m.G0
	c = ao - 384
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ap != 1 {
		goto f
	}
	aq = *I(p.Add(a, v(u(l2))+64))
	ar = *I(p.Add(a, v(u(l2))+68))
	if u(aq+1) < u(ar) {
		goto b
	}
f:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if as != 1 {
		goto g
	}
	at = *I(p.Add(a, v(u(l5))+64))
	au = *I(p.Add(a, v(u(l5))+68))
	if u(at+1) < u(au) {
		goto b
	}
g:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+376)) = o
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aw = *I(p.Add(a, v(u(l5))+12))
	E = av + aw*20
	q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = r
	*I(p.Add(a, v(u(c))+368)) = q
	F = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+364)) = ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = ay
	s = 0
	*I(p.Add(a, v(u(c))+356)) = s
	*I(p.Add(a, v(u(c))+352)) = s
	*I(p.Add(a, v(u(c))+348)) = s
	K = c + 376
	d = c + 356
	t = c + 352
	L = c + 348
	N = c + 364
	O = c + 360
	f = 24
	w = l5 + f
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aA = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = az + aA*f
	aB = *I(p.Add(a, u(K)))
	aC = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aB + aC*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	P = x
h:
	Q = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, u(L)))
	if Q == aD {
		R = P
		goto i
	}
	aE = Fn29994(m, G, Q, l2+f, w, l9)
	a = m.M
	if aE != 0 {
		goto j
	}
	aF = *I(p.Add(a, u(t)))
	R = aF
i:
	*I(p.Add(a, u(d))) = R
	T = 1
	*B(p.Add(a, v(u(c))+344)) = b(T)
	*I(p.Add(a, v(u(c))+340)) = n
	*I(p.Add(a, v(u(c))+336)) = o
	aI = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = aI
	Fn30113(m, c+332, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = U
	V = 24
	*I(p.Add(a, v(u(c))+352)) = U + V
	z = l2 + V
	Fn30113(m, c+332, 1)
	a = m.M
k:
	aJ = *I(p.Add(a, v(u(c))+352))
	aK = *I(p.Add(a, v(u(c))+348))
	if aJ == aK {
		goto b
	}
	aL = *I(p.Add(a, v(u(c))+356))
	aM = Fn29994(m, 0-G, aL, z, w, l9)
	a = m.M
	if aM != 0 {
		goto b
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bv
	W = l8 + 8
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = bw
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	aN = 1
	*B(p.Add(a, v(u(c))+292)) = b(aN)
	*I(p.Add(a, v(u(c))+288)) = n
	*I(p.Add(a, v(u(c))+284)) = o
	aO = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = aO
	aP = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = aP
	aQ = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = aQ
	aR = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = aR
	*I(p.Add(a, v(u(c))+264)) = l2
	aS = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = aT
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	X = c + 368
	e = c + 252
	A = c + 248
	Y = c + 244
	Z = c + 260
	aa = c + 256
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aV = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aU + aV*g
	aW = *I(p.Add(a, u(X)))
	aX = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aW + aX*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	ab = C
l:
	ac = *I(p.Add(a, u(e)))
	aY = *I(p.Add(a, u(Y)))
	if ac == aY {
		ad = ab
		goto m
	}
	aZ = Fn29994(m, F, ac, l5+g, z, l9)
	a = m.M
	if aZ != 0 {
		goto n
	}
	a0 = *I(p.Add(a, u(A)))
	ad = a0
m:
	*I(p.Add(a, u(e))) = ad
	af = 1
	*B(p.Add(a, v(u(c))+240)) = b(af)
	*I(p.Add(a, v(u(c))+236)) = r
	*I(p.Add(a, v(u(c))+232)) = q
	a3 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = a3
	Fn30113(m, c+228, af)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ag
	*I(p.Add(a, v(u(c))+248)) = ag + 24
	Fn30113(m, c+228, 1)
	a = m.M
o:
	a4 = *I(p.Add(a, v(u(c))+248))
	a5 = *I(p.Add(a, v(u(c))+244))
	if a4 == a5 {
		goto c
	}
	a6 = *I(p.Add(a, v(u(c))+252))
	a7 = Fn29994(m, 0-F, a6, w, z, l9)
	a = m.M
	if a7 != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(l2))+12))
	a9 = *I(p.Add(a, v(u(l5))+12))
	if a8 != a9 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l2))+16))
	bb = *I(p.Add(a, v(u(l5))+16))
	if ba != bb {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ah = *I(p.Add(a, v(u(c))+260))
	ai = *I(p.Add(a, v(u(c))+364))
	if l7 == 0 {
		goto q
	}
	if ai < ah {
		goto d
	}
q:
	if ai < ah {
		goto a
	}
e:
	bn = *I(p.Add(a, v(u(c))+252))
	ak = 24
	*I(p.Add(a, v(u(c))+252)) = bn + ak
	bo = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bo + ak
	bp = *I(p.Add(a, v(u(c))+260))
	al = 1
	*I(p.Add(a, v(u(c))+260)) = bp + al
	Fn30113(m, c+228, al)
	a = m.M
	bq = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bq + 1
	goto o
b:
	m.G0 = c + 384
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	S = 1
	*I(p.Add(a, u(N))) = aG + S
	*I(p.Add(a, u(t))) = y
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = aH + S
	P = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = a1 + ae
	*I(p.Add(a, u(A))) = D
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = a2 + ae
	ab = D
	goto l
c:
	br = *I(p.Add(a, v(u(c))+356))
	am = 24
	*I(p.Add(a, v(u(c))+356)) = br + am
	bs = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bs + am
	bt = *I(p.Add(a, v(u(c))+364))
	an = 1
	*I(p.Add(a, v(u(c))+364)) = bt + an
	Fn30113(m, c+332, an)
	a = m.M
	bu = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = bu + 1
	goto k
a:
	bx = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = bx
	by = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = by
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = r
	*I(p.Add(a, v(u(c))+180)) = q
	be = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = be
	bf = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bf
	bg = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bg
	bh = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bh
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bi = Fn29995(m, c+32)
	a = m.M
	aj = -1
	*I(p.Add(a, v(u(c))+52)) = aj
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = aj
	*I(p.Add(a, v(u(c))+100)) = l3
	bj = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bj
	bz = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = bz
	bk = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bk
	bA = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bA
	bl = Fn33065(m, c+264, c+160, c, l8, l9, l10)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto r
	}
	goto e
d:
	bc = *I(p.Add(a, v(u(c))+256))
	bd = *I(p.Add(a, v(u(c))+360))
	if bc == bd+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn34345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ao, c, ap, aq, ar, as, at, au, av, aw, E, n, o, q, r, F i
	var G, ax, ay, s, K, d, t, L, N, O, f, w, az, aA, aB, aC i
	var x, P, Q, aD, aE, aF, R, y, aG, S, aH, T, aI, U, V, z i
	var aJ, aK, aL, aM, W, l, aN, aO, aP, aQ, aR, aS, aT, X, e, A i
	var Y, Z, aa, aU, aV, g, aW, aX, C, ab, ac, aY, aZ, a0, ad, D i
	var a1, ae, a2, af, a3, ag, a4, a5, a6, a7, a8, a9, ba, bb, ah, ai i
	var bc, bd, k, be, bf, bg, bh, bi, aj, bj, bk, bl, bm, bn, ak, bo i
	var bp, al, bq, br, am, bs, bt, an, bu i
	var bv, bw, bx, by, bz, bA j
	_, _ = bi, bl
	ao = m.G0
	c = ao - 384
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if ap != 1 {
		goto f
	}
	aq = *I(p.Add(a, v(u(l2))+64))
	ar = *I(p.Add(a, v(u(l2))+68))
	if u(aq+1) < u(ar) {
		goto b
	}
f:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if as != 1 {
		goto g
	}
	at = *I(p.Add(a, v(u(l5))+64))
	au = *I(p.Add(a, v(u(l5))+68))
	if u(at+1) < u(au) {
		goto b
	}
g:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aw = *I(p.Add(a, v(u(l2))+12))
	E = av + aw*20
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = o
	*I(p.Add(a, v(u(c))+376)) = n
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = q
	r = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(c))+368)) = r
	F = *I(p.Add(a, u(l5)))
	G = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+364)) = ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = ay
	s = 0
	*I(p.Add(a, v(u(c))+356)) = s
	*I(p.Add(a, v(u(c))+352)) = s
	*I(p.Add(a, v(u(c))+348)) = s
	K = c + 376
	d = c + 356
	t = c + 352
	L = c + 348
	N = c + 364
	O = c + 360
	f = 24
	w = l5 + f
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aA = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = az + aA*f
	aB = *I(p.Add(a, u(K)))
	aC = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = aB + aC*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	P = x
h:
	Q = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, u(L)))
	if Q == aD {
		R = P
		goto i
	}
	aE = Fn29994(m, G, Q, l2+f, w, l9)
	a = m.M
	if aE != 0 {
		goto j
	}
	aF = *I(p.Add(a, u(t)))
	R = aF
i:
	*I(p.Add(a, u(d))) = R
	T = 1
	*B(p.Add(a, v(u(c))+344)) = b(T)
	*I(p.Add(a, v(u(c))+340)) = o
	*I(p.Add(a, v(u(c))+336)) = n
	aI = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = aI
	Fn30113(m, c+332, T)
	a = m.M
	U = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = U
	V = 24
	*I(p.Add(a, v(u(c))+352)) = U + V
	z = l2 + V
	Fn30113(m, c+332, 1)
	a = m.M
k:
	aJ = *I(p.Add(a, v(u(c))+352))
	aK = *I(p.Add(a, v(u(c))+348))
	if aJ == aK {
		goto b
	}
	aL = *I(p.Add(a, v(u(c))+356))
	aM = Fn29994(m, 0-G, aL, z, w, l9)
	a = m.M
	if aM != 0 {
		goto b
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bv
	W = l8 + 8
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = bw
	l = 0
	*B(p.Add(a, v(u(c))+296)) = b(l)
	aN = 1
	*B(p.Add(a, v(u(c))+292)) = b(aN)
	*I(p.Add(a, v(u(c))+288)) = o
	*I(p.Add(a, v(u(c))+284)) = n
	aO = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = aO
	aP = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = aP
	aQ = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = aQ
	aR = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = aR
	*I(p.Add(a, v(u(c))+264)) = l2
	aS = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = aT
	*I(p.Add(a, v(u(c))+252)) = l
	*I(p.Add(a, v(u(c))+248)) = l
	*I(p.Add(a, v(u(c))+244)) = l
	X = c + 368
	e = c + 252
	A = c + 248
	Y = c + 244
	Z = c + 260
	aa = c + 256
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aV = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aU + aV*g
	aW = *I(p.Add(a, u(X)))
	aX = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aW + aX*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	ab = C
l:
	ac = *I(p.Add(a, u(e)))
	aY = *I(p.Add(a, u(Y)))
	if ac == aY {
		ad = ab
		goto m
	}
	aZ = Fn29994(m, F, ac, l5+g, z, l9)
	a = m.M
	if aZ != 0 {
		goto n
	}
	a0 = *I(p.Add(a, u(A)))
	ad = a0
m:
	*I(p.Add(a, u(e))) = ad
	af = 1
	*B(p.Add(a, v(u(c))+240)) = b(af)
	*I(p.Add(a, v(u(c))+236)) = q
	*I(p.Add(a, v(u(c))+232)) = r
	a3 = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = a3
	Fn30113(m, c+228, af)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ag
	*I(p.Add(a, v(u(c))+248)) = ag + 24
	Fn30113(m, c+228, 1)
	a = m.M
o:
	a4 = *I(p.Add(a, v(u(c))+248))
	a5 = *I(p.Add(a, v(u(c))+244))
	if a4 == a5 {
		goto c
	}
	a6 = *I(p.Add(a, v(u(c))+252))
	a7 = Fn29994(m, 0-F, a6, w, z, l9)
	a = m.M
	if a7 != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(l2))+12))
	a9 = *I(p.Add(a, v(u(l5))+12))
	if a8 != a9 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l2))+16))
	bb = *I(p.Add(a, v(u(l5))+16))
	if ba != bb {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ah = *I(p.Add(a, v(u(c))+260))
	ai = *I(p.Add(a, v(u(c))+364))
	if l7 == 0 {
		goto q
	}
	if ai < ah {
		goto d
	}
q:
	if ai < ah {
		goto a
	}
e:
	bn = *I(p.Add(a, v(u(c))+252))
	ak = 24
	*I(p.Add(a, v(u(c))+252)) = bn + ak
	bo = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bo + ak
	bp = *I(p.Add(a, v(u(c))+260))
	al = 1
	*I(p.Add(a, v(u(c))+260)) = bp + al
	Fn30113(m, c+228, al)
	a = m.M
	bq = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bq + 1
	goto o
b:
	m.G0 = c + 384
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	S = 1
	*I(p.Add(a, u(N))) = aG + S
	*I(p.Add(a, u(t))) = y
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = aH + S
	P = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = a1 + ae
	*I(p.Add(a, u(A))) = D
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = a2 + ae
	ab = D
	goto l
c:
	br = *I(p.Add(a, v(u(c))+356))
	am = 24
	*I(p.Add(a, v(u(c))+356)) = br + am
	bs = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bs + am
	bt = *I(p.Add(a, v(u(c))+364))
	an = 1
	*I(p.Add(a, v(u(c))+364)) = bt + an
	Fn30113(m, c+332, an)
	a = m.M
	bu = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = bu + 1
	goto k
a:
	bx = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = bx
	by = *J(p.Add(a, u(W)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = by
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = q
	*I(p.Add(a, v(u(c))+180)) = r
	be = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = be
	bf = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = bf
	bg = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bg
	bh = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bh
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bi = Fn29995(m, c+32)
	a = m.M
	aj = -1
	*I(p.Add(a, v(u(c))+52)) = aj
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = aj
	*I(p.Add(a, v(u(c))+100)) = l3
	bj = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bj
	bz = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = bz
	bk = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bk
	bA = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bA
	bl = Fn34349(m, c+264, c+160, c, l8, l9, l10)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto r
	}
	goto e
d:
	bc = *I(p.Add(a, v(u(c))+256))
	bd = *I(p.Add(a, v(u(c))+360))
	if bc == bd+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn35335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aA, c, L, aB, aC, aD, aE, N, aF, aG, s, t, w, x, O, P i
	var aH, aI, y, Q, d, z, R, S, T, f, A, aJ, aK, aL, aM, C i
	var U, V, aN, aO, aP, W, D, aQ, X, aR, o, aS, Y, Z, E, aT i
	var aU, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, aa, e, F, ab, ac i
	var ad, a4, a5, g, a6, a7, G, ae, af, a8, a9, ba, ag, K, bb, ah i
	var bc, ai, bd, aj, be, bf, bg, bh, bi, bj, bk, bl, ak, al, bm, bn i
	var k, bo, bp, bq, br, l, bs, am, bt, bu, bv, bw, bx, an, ao, by i
	var ap, r, bz, aq, bA, bB, ar, as, at, bC, bD, au, av, bE, bF, aw i
	var bG, bH, ax, bI, bJ, ay, bK, bL, az, bM, n i
	var bN, bO, bP, bQ, bR j
	_, _, _ = bs, bw, bz
	aA = m.G0
	c = aA - 352
	m.G0 = c
	L = 1
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aB != L {
		goto f
	}
	aC = *I(p.Add(a, v(u(l2))+64))
	aD = *I(p.Add(a, v(u(l2))+68))
	if u(aC+1) < u(aD) {
		n = L
		goto b
	}
f:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aE != 1 {
		goto g
	}
	N = 1
	aF = *I(p.Add(a, v(u(l5))+64))
	aG = *I(p.Add(a, v(u(l5))+68))
	if u(aF+N) < u(aG) {
		n = N
		goto b
	}
g:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+344)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	*I(p.Add(a, v(u(c))+340)) = w
	x = *I(p.Add(a, v(u(l4))+4))
	*I(p.Add(a, v(u(c))+336)) = x
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aH = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+332)) = aH
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+328)) = aI
	y = 0
	*I(p.Add(a, v(u(c))+324)) = y
	*I(p.Add(a, v(u(c))+320)) = y
	*I(p.Add(a, v(u(c))+316)) = y
	Q = c + 344
	d = c + 324
	z = c + 320
	R = c + 316
	S = c + 332
	T = c + 328
	f = 24
	A = l5 + f
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aK = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aJ + aK*f
	aL = *I(p.Add(a, u(Q)))
	aM = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aL + aM*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	U = C
h:
	V = *I(p.Add(a, u(d)))
	aN = *I(p.Add(a, u(R)))
	if V == aN {
		W = U
		goto i
	}
	aO = Fn29510(m, P, V, l2+f, A, l9)
	a = m.M
	if aO != 0 {
		goto j
	}
	aP = *I(p.Add(a, u(z)))
	W = aP
i:
	*I(p.Add(a, u(d))) = W
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = s
	*I(p.Add(a, v(u(c))+304)) = t
	aS = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = aS
	Fn29670(m, c+300, o)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = Y
	Z = 24
	*I(p.Add(a, v(u(c))+320)) = Y + Z
	E = l2 + Z
	Fn29670(m, c+300, 1)
	a = m.M
k:
	aT = *I(p.Add(a, v(u(c))+320))
	aU = *I(p.Add(a, v(u(c))+316))
	if aT == aU {
		n = o
		goto b
	}
	aV = *I(p.Add(a, v(u(c))+324))
	aW = Fn29510(m, 0-P, aV, E, A, l9)
	a = m.M
	if aW != 0 {
		n = o
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(c))+296)) = b(q)
	aX = 1
	*B(p.Add(a, v(u(c))+292)) = b(aX)
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = t
	aY = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = aY
	aZ = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = aZ
	a0 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a0
	a1 = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = a1
	*I(p.Add(a, v(u(c))+264)) = l2
	a2 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+260)) = a2
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = a3
	*I(p.Add(a, v(u(c))+252)) = q
	*I(p.Add(a, v(u(c))+248)) = q
	*I(p.Add(a, v(u(c))+244)) = q
	aa = c + 336
	e = c + 252
	F = c + 248
	ab = c + 244
	ac = c + 260
	ad = c + 256
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	a5 = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a4 + a5*g
	a6 = *I(p.Add(a, u(aa)))
	a7 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = a6 + a7*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ae = G
l:
	af = *I(p.Add(a, u(e)))
	a8 = *I(p.Add(a, u(ab)))
	if af == a8 {
		ag = ae
		goto m
	}
	a9 = Fn29510(m, O, af, l5+g, E, l9)
	a = m.M
	if a9 != 0 {
		goto n
	}
	ba = *I(p.Add(a, u(F)))
	ag = ba
m:
	*I(p.Add(a, u(e))) = ag
	ai = 1
	*B(p.Add(a, v(u(c))+240)) = b(ai)
	*I(p.Add(a, v(u(c))+236)) = w
	*I(p.Add(a, v(u(c))+232)) = x
	bd = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bd
	Fn29670(m, c+228, ai)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = aj
	*I(p.Add(a, v(u(c))+248)) = aj + 24
	Fn29670(m, c+228, 1)
	a = m.M
o:
	be = *I(p.Add(a, v(u(c))+248))
	bf = *I(p.Add(a, v(u(c))+244))
	if be == bf {
		goto c
	}
	bg = *I(p.Add(a, v(u(c))+252))
	bh = Fn29510(m, 0-O, bg, A, E, l9)
	a = m.M
	if bh != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bi = *I(p.Add(a, v(u(l2))+12))
	bj = *I(p.Add(a, v(u(l5))+12))
	if bi != bj {
		goto a
	}
	bk = *I(p.Add(a, v(u(l2))+16))
	bl = *I(p.Add(a, v(u(l5))+16))
	if bk != bl {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ak = *I(p.Add(a, v(u(c))+260))
	al = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto q
	}
	if al < ak {
		goto d
	}
q:
	if al < ak {
		goto a
	}
e:
	bF = *I(p.Add(a, v(u(c))+252))
	aw = 24
	*I(p.Add(a, v(u(c))+252)) = bF + aw
	bG = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bG + aw
	bH = *I(p.Add(a, v(u(c))+260))
	ax = 1
	*I(p.Add(a, v(u(c))+260)) = bH + ax
	Fn29670(m, c+228, ax)
	a = m.M
	bI = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bI + 1
	goto o
b:
	m.G0 = c + 352
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = 1
	*I(p.Add(a, u(S))) = aQ + X
	*I(p.Add(a, u(z))) = D
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aR + X
	U = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = bb + ah
	*I(p.Add(a, u(F))) = K
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = bc + ah
	ae = K
	goto l
c:
	bJ = *I(p.Add(a, v(u(c))+324))
	ay = 24
	*I(p.Add(a, v(u(c))+324)) = bJ + ay
	bK = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bK + ay
	bL = *I(p.Add(a, v(u(c))+332))
	az = 1
	*I(p.Add(a, v(u(c))+332)) = bL + az
	Fn29670(m, c+300, az)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bM + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bo = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bo
	bp = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+204)) = bp
	bq = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bq
	br = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = br
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bs = Fn29511(m, c+64)
	a = m.M
	am = -1
	*I(p.Add(a, v(u(c))+84)) = am
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = am
	*I(p.Add(a, v(u(c))+132)) = l3
	bt = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+80)) = bt
	bN = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bN
	bu = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+144)) = bu
	bO = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bO
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bw = Fn35339(m, c+264, c+192, l, l8, l9, l10)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto s
	}
	an = 8
	ao = c + an
	by = m.G0
	ap = 16
	r = by - ap
	m.G0 = r
	Fn35353(m, r+an, l10)
	a = m.M
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = bP
	bz = Fn35354(m, ao, bv)
	a = m.M
	m.G0 = r + ap
	aq = *I(p.Add(a, v(u(l10))+4))
	bA = *I(p.Add(a, v(u(l10))+16))
	bB = *I(p.Add(a, v(u(l10))+20))
	ar = bA + bB
	as = base.I32_div_u_s(ar, i(25))
	at = aq + as<<2
	bC = *I(p.Add(a, v(u(l10))+8))
	if bC != aq {
		goto t
	}
	au = 0
u:
	*I(p.Add(a, v(u(c))+4)) = au
	*I(p.Add(a, u(c))) = at
	bQ = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bQ
	bR = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bR
	av = Fn35352(m, c+16)
	a = m.M
	if av == 0 {
		goto v
	}
	bE = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bE)
v:
	if av != 0 {
		goto r
	}
	goto e
d:
	bm = *I(p.Add(a, v(u(c))+256))
	bn = *I(p.Add(a, v(u(c))+328))
	if bm == bn+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
s:
	return 0
t:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	au = bD + (ar-as*25)*160
	goto u
}
func Fn36808(m *base.Module, l0 int32) float64 {
	a := m.M
	var s, ah, c, G, ai, H, aj, ak, K, al, am, L, an, ao, N, ap i
	var O, aq, ar, as, P, h, k, at, au, av, t, aw, ax, ay, az, aA i
	var f, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, x, aN, aO i
	var Q, aP, aQ, aR, y, aS, aT, R, aU, aV, aW, S, T, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, z, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, U, bg, bh, bi, e, bj, bk, bl, bm, l, bn, V, bo, bp, bq i
	var A, W, br, bs, bt, bu, n, bv, X, bw, o, bx, Y, by, bz, bA i
	var bB, bC, bD, C, Z, bE, bF, bG, E, aa, bH, bI, bJ, q, bK, ab i
	var bL, r, bM, ac, bN i
	var ad, ae, bO, af, bP, ag, bQ, bR, bS j
	var F, bT, g, w d
	_, _ = bk, bC
	s = 0
	ad = 0
	ah = m.G0
	c = ah - 96
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))) = b(s)
	*I(p.Add(a, v(u(c))+88)) = s
	G = 15060140
	*I(p.Add(a, v(u(c))+84)) = G
	*J(p.Add(a, v(u(c))+76)) = ad
	*B(p.Add(a, v(u(c))+72)) = b(s)
	*I(p.Add(a, v(u(c))+68)) = s
	*I(p.Add(a, v(u(c))+64)) = G
	*J(p.Add(a, v(u(c))+56)) = ad
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 144, 4)))
	K = m.T0[ak].(func(*base.Module, i, i) i)(m, H, c+76)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	am = *I(p.Add(a, v(u(l0))+116))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 144, 4)))
	N = m.T0[ao].(func(*base.Module, i, i) i)(m, L, c+56)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto d
	}
	if K == 0 {
		goto e
	}
	if N == 0 {
		goto e
	}
	O = *I(p.Add(a, v(u(l0))+116))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 106, 1))))
	if ar&1 != 0 {
		goto e
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(P)
	if P != 0 {
		w = d(0)
		goto f
	}
	h = 0
	*I(p.Add(a, v(u(c))+52)) = h
	*I(p.Add(a, v(u(c))+48)) = h
	*I(p.Add(a, v(u(c))+44)) = h
	*I(p.Add(a, v(u(c))+40)) = h
	k = Fn9012(m, 48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		l = h
		goto g
	}
	au = m.G1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = t
	base.MemoryFill(m, k+4, i(0), i(40))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4))) = aw
	*I(p.Add(a, v(u(t))+184)) = k
	*I(p.Add(a, v(u(c))+36)) = k
	ax = m.G1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 664, 4)))
	f = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		e = t
		goto a
	}
	aC = Fn36553(m, ay, f, K, c+52, c+44, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		e = f
		goto a
	}
	if aC != 0 {
		goto i
	}
	aE = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 664, 4)))
	aI = m.T0[aH].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = f
		goto a
	}
	aK = Fn36553(m, aF, aI, N, c+48, c+40, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		e = f
		goto a
	}
	if aK == 0 {
		goto j
	}
i:
	aM = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aM)
	g = d(0)
b:
	bC = Fn35208(m, c+36)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(c))+40))
	Z = 0
	*I(p.Add(a, v(u(c))+40)) = Z
	if C == Z {
		goto k
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 4, 4)))
	m.T0[bF].(func(*base.Module, i))(m, C)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto c
	}
k:
	E = *I(p.Add(a, v(u(c))+44))
	aa = 0
	*I(p.Add(a, v(u(c))+44)) = aa
	if E == aa {
		w = g
		goto f
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4)))
	m.T0[bI].(func(*base.Module, i))(m, E)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	w = g
f:
	q = c + 56
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bK != 1 {
		goto l
	}
	ab = 0
	*I(p.Add(a, v(u(q))+12)) = ab
	*B(p.Add(a, v(u(q))+16)) = b(ab)
	bL = *I(p.Add(a, u(q)))
	Fn9058(m, bL)
	a = m.M
	*J(p.Add(a, u(q))) = 0
l:
	r = c + 76
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 1))))
	if bM != 1 {
		goto m
	}
	ac = 0
	*I(p.Add(a, v(u(r))+12)) = ac
	*B(p.Add(a, v(u(r))+16)) = b(ac)
	bN = *I(p.Add(a, u(r)))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, u(r))) = 0
m:
	m.G0 = c + 96
	return w
h:
	bT = *D(p.Add(a, v(u(c))+24))
	g = bT
	goto b
n:
	switch bh {
	default:
	case 1:
		goto o
	case 2:
		goto h
	}
	bA = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bA)
	g = F
	goto b
e:
	bz = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bz)
	w = d(0)
	goto f
d:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 56
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bv != 1 {
		goto p
	}
	X = 0
	*I(p.Add(a, v(u(n))+12)) = X
	*B(p.Add(a, v(u(n))+16)) = b(X)
	bw = *I(p.Add(a, u(n)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(n))) = 0
p:
	o = c + 76
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bx != 1 {
		goto q
	}
	Y = 0
	*I(p.Add(a, v(u(o))+12)) = Y
	*B(p.Add(a, v(u(o))+16)) = b(Y)
	by = *I(p.Add(a, u(o)))
	Fn9058(m, by)
	a = m.M
	*J(p.Add(a, u(o))) = 0
q:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
c:
	return d(0)
g:
	bn = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = V
	if l == V {
		goto r
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	m.T0[bp].(func(*base.Module, i))(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
r:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	W = 0
	*I(p.Add(a, v(u(c))+44)) = W
	if A == W {
		goto s
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 4, 4)))
	m.T0[bs].(func(*base.Module, i))(m, A)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
s:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto d
a:
	bj = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn35208(m, c+36)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		l = e
		goto g
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	l = bm
	goto g
j:
	ae = 0
	x = *I(p.Add(a, v(u(c))+52))
	if x == 0 {
		af = ae
		goto t
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-48)), 0, 4)))
	Q = x + aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	bO = m.T0[aQ].(func(*base.Module, i) j)(m, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		e = f
		goto a
	}
	af = bO
t:
	y = *I(p.Add(a, v(u(c))+48))
	if y == 0 {
		ag = ae
		goto u
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+-48)), 0, 4)))
	R = y + aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 12, 4)))
	bP = m.T0[aV].(func(*base.Module, i) j)(m, R)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		e = f
		goto a
	}
	ag = bP
u:
	S = base.I32_wrap_i64(af)
	T = base.I32_wrap_i64(ag)
	if S == T {
		goto v
	}
	aX = *I(p.Add(a, u(l0)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 664, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		e = f
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = T
	*I(p.Add(a, v(u(c))+4)) = S
	*I(p.Add(a, u(c))) = aZ
	Fn52178(m, 3033, 0, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		e = f
		goto a
	}
	a2 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a2)
	g = d(0)
	goto b
v:
	a3 = *I(p.Add(a, v(u(c))+52))
	a4 = *I(p.Add(a, v(u(c))+44))
	a5 = *I(p.Add(a, v(u(c))+40))
	z = l0 + 106
	a6 = Fn40357(m, a3, a4, a5, c+24, z)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		e = f
		goto a
	}
	if a6 != 0 {
		a8 = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(a8)
		g = d(0)
		goto b
	}
	F = d(0)
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if a9 != 0 {
		g = F
		goto b
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if ba != 3 {
		goto h
	}
	bb = *I(p.Add(a, v(u(l0))+116))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 8, 4)))
	bd = *I(p.Add(a, v(u(c))+52))
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 664, 4)))
	U = m.T0[bf].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		e = f
		goto a
	}
	bh = Fn36801(m, bc, bd, U, c+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		e = U
		goto a
	}
	goto n
o:
	bB = 1
	*B(p.Add(a, u(z))) = b(bB)
	g = F
	goto b
}
func Fn38639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var av, c, L, aw, ax, ay, az, N, aA, aB, s, t, aC, aD, O, w i
	var x, P, Q, aE, aF, y, R, d, z, S, T, U, g, A, aG, aH i
	var aI, aJ, C, V, W, aK, aL, aM, X, D, aN, Y, aO, q, aP, Z i
	var aa, E, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, a0, ab, e i
	var F, ac, ad, ae, a1, a2, k, a3, a4, G, af, ag, a5, a6, a7, ah i
	var K, a8, ai, a9, aj, ba, ak, bb, bc, bd, be, bf, bg, bh, bi, al i
	var am, bj, bk, l, bl, bm, bn, bo, n, bp, an, bq, br, bs, bt, bu i
	var bv, bw, bx, ao, by, f, bz, ap, aq, bA, bB, bC, bD, bE, bF, bG i
	var ar, bH, bI, as, bJ, bK, at, bL, bM, au, bN, o i
	var bO, bP j
	_, _ = bp, bu
	av = m.G0
	c = av - 336
	m.G0 = c
	L = 1
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aw != L {
		goto g
	}
	ax = *I(p.Add(a, v(u(l2))+64))
	ay = *I(p.Add(a, v(u(l2))+68))
	if u(ax+1) < u(ay) {
		o = L
		goto b
	}
g:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if az != 1 {
		goto h
	}
	N = 1
	aA = *I(p.Add(a, v(u(l5))+64))
	aB = *I(p.Add(a, v(u(l5))+68))
	if u(aA+N) < u(aB) {
		o = N
		goto b
	}
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = s
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+328)) = t
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aD = *I(p.Add(a, v(u(l5))+12))
	O = aC + aD*20
	w = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	*I(p.Add(a, v(u(c))+324)) = x
	*I(p.Add(a, v(u(c))+320)) = w
	P = *I(p.Add(a, u(l5)))
	Q = *I(p.Add(a, u(l2)))
	aE = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+316)) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aF
	y = 0
	*I(p.Add(a, v(u(c))+308)) = y
	*I(p.Add(a, v(u(c))+304)) = y
	*I(p.Add(a, v(u(c))+300)) = y
	R = c + 328
	d = c + 308
	z = c + 304
	S = c + 300
	T = c + 316
	U = c + 312
	g = 24
	A = l5 + g
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aH = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aG + aH*g
	aI = *I(p.Add(a, u(R)))
	aJ = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aI + aJ*g + g
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	V = C
i:
	W = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, u(S)))
	if W == aK {
		X = V
		goto j
	}
	aL = Fn29510(m, Q, W, l2+g, A, l9)
	a = m.M
	if aL != 0 {
		goto k
	}
	aM = *I(p.Add(a, u(z)))
	X = aM
j:
	*I(p.Add(a, u(d))) = X
	q = 1
	*B(p.Add(a, v(u(c))+296)) = b(q)
	*I(p.Add(a, v(u(c))+292)) = s
	*I(p.Add(a, v(u(c))+288)) = t
	aP = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aP
	Fn29670(m, c+284, q)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = Z
	aa = 24
	*I(p.Add(a, v(u(c))+304)) = Z + aa
	E = l2 + aa
	Fn29670(m, c+284, 1)
	a = m.M
l:
	aQ = *I(p.Add(a, v(u(c))+304))
	aR = *I(p.Add(a, v(u(c))+300))
	if aQ == aR {
		o = q
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+308))
	aT = Fn29510(m, 0-Q, aS, E, A, l9)
	a = m.M
	if aT != 0 {
		o = q
		goto b
	}
	r = 0
	*B(p.Add(a, v(u(c))+280)) = b(r)
	aU = 1
	*B(p.Add(a, v(u(c))+276)) = b(aU)
	*I(p.Add(a, v(u(c))+272)) = s
	*I(p.Add(a, v(u(c))+268)) = t
	aV = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = aV
	aW = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = aW
	aX = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = aX
	aY = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = aY
	*I(p.Add(a, v(u(c))+248)) = l2
	aZ = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+244)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = a0
	*I(p.Add(a, v(u(c))+236)) = r
	*I(p.Add(a, v(u(c))+232)) = r
	*I(p.Add(a, v(u(c))+228)) = r
	ab = c + 320
	e = c + 236
	F = c + 232
	ac = c + 228
	ad = c + 244
	ae = c + 240
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l5))+56))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a1 + a2*k
	a3 = *I(p.Add(a, u(ab)))
	a4 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a3 + a4*k + k
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	af = G
m:
	ag = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, u(ac)))
	if ag == a5 {
		ah = af
		goto n
	}
	a6 = Fn29510(m, P, ag, l5+k, E, l9)
	a = m.M
	if a6 != 0 {
		goto o
	}
	a7 = *I(p.Add(a, u(F)))
	ah = a7
n:
	*I(p.Add(a, u(e))) = ah
	aj = 1
	*B(p.Add(a, v(u(c))+224)) = b(aj)
	*I(p.Add(a, v(u(c))+220)) = x
	*I(p.Add(a, v(u(c))+216)) = w
	ba = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = ba
	Fn29670(m, c+212, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = ak
	*I(p.Add(a, v(u(c))+232)) = ak + 24
	Fn29670(m, c+212, 1)
	a = m.M
p:
	bb = *I(p.Add(a, v(u(c))+232))
	bc = *I(p.Add(a, v(u(c))+228))
	if bb == bc {
		goto d
	}
	bd = *I(p.Add(a, v(u(c))+236))
	be = Fn29510(m, 0-P, bd, A, E, l9)
	a = m.M
	if be != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+12))
	bg = *I(p.Add(a, v(u(l5))+12))
	if bf != bg {
		goto a
	}
	bh = *I(p.Add(a, v(u(l2))+16))
	bi = *I(p.Add(a, v(u(l5))+16))
	if bh != bi {
		goto a
	}
	if l6 == 0 {
		goto q
	}
	al = *I(p.Add(a, v(u(c))+244))
	am = *I(p.Add(a, v(u(c))+316))
	if l7 == 0 {
		goto r
	}
	if am < al {
		goto e
	}
r:
	if am < al {
		goto a
	}
f:
	bG = *I(p.Add(a, v(u(c))+236))
	ar = 24
	*I(p.Add(a, v(u(c))+236)) = bG + ar
	bH = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bH + ar
	bI = *I(p.Add(a, v(u(c))+244))
	as = 1
	*I(p.Add(a, v(u(c))+244)) = bI + as
	Fn29670(m, c+212, as)
	a = m.M
	bJ = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bJ + 1
	goto p
b:
	m.G0 = c + 336
	return o
k:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(T))) = aN + Y
	*I(p.Add(a, u(z))) = D
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = aO + Y
	V = D
	goto i
s:
	o = 0
	goto b
o:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = a8 + ai
	*I(p.Add(a, u(F))) = K
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a9 + ai
	af = K
	goto m
d:
	bK = *I(p.Add(a, v(u(c))+308))
	at = 24
	*I(p.Add(a, v(u(c))+308)) = bK + at
	bL = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bL + at
	bM = *I(p.Add(a, v(u(c))+316))
	au = 1
	*I(p.Add(a, v(u(c))+316)) = bM + au
	Fn29670(m, c+284, au)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bN + 1
	goto l
a:
	l = 0
	*B(p.Add(a, v(u(c))+208)) = b(l)
	*B(p.Add(a, v(u(c))+204)) = b(l)
	*I(p.Add(a, v(u(c))+200)) = x
	*I(p.Add(a, v(u(c))+196)) = w
	bl = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bl
	bm = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+188)) = bm
	bn = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bn
	bo = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bo
	*I(p.Add(a, v(u(c))+176)) = l5
	n = c + 16
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 28, 2))) = h(l)
	*I(p.Add(a, v(u(n))+24)) = -1
	*B(p.Add(a, v(u(n))+20)) = b(l)
	*I(p.Add(a, v(u(n))+16)) = l
	bp = Fn29511(m, c+48)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+132)) = an
	*I(p.Add(a, v(u(c))+116)) = l3
	bq = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+64)) = bq
	bO = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bO
	br = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+128)) = br
	bP = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+120)) = bP
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bt = *I(p.Add(a, u(l10)))
	bu = Fn29491(m, c+248, c+176, n, l8, l9, l10)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto t
	}
	bw = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+12)) = bw
	bx = *I(p.Add(a, u(l10)))
	*I(p.Add(a, v(u(c))+8)) = bx + (bs - bt)
	ao = c + 8
	by = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	f = by
u:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	if f == bz {
		goto v
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 4)))
	if ap == 2 {
		goto w
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f+96)), 0, 4)))
	if aq != 2 {
		goto x
	}
w:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37903(m, bA)
	a = m.M
c:
	f = f + 160
	goto u
e:
	bj = *I(p.Add(a, v(u(c))+240))
	bk = *I(p.Add(a, v(u(c))+312))
	if bj == bk+1 {
		goto f
	}
	goto a
q:
	if l7 == 0 {
		goto a
	}
	goto e
t:
	return 0
y:
	if bF != 0 {
		goto s
	}
	goto f
v:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(bE)), 9, 1))))
	goto y
x:
	switch ap + -1 {
	case 0, 2:
		goto z
	default:
	}
	switch aq + -1 {
	case 0, 2:
	default:
		goto c
	}
z:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(f+88)), 0, 4)))
	if bB != 0 {
		goto c
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(f+152)), 0, 4)))
	if bC != 0 {
		goto c
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37978(m, bD)
	a = m.M
	goto c
}
func Fn40586(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var bM, b, bN, bO, g, bP, C, ax, ay, Z, bQ, az, E, bR, bS, aA i
	var bT, bU, aB, aC, bV, bW, aD, aE, q, aF, bX, bY, bZ, aG, b0, aH i
	var b1, aI, b2, F, h, aJ, aa, r, aK, G, k, aL, aM, ab, ac, b3 i
	var b4, ad, aN, b5, s, aO, H, K, t, ae, l, af, n, aP, b6, b7 i
	var aQ, b8, L, b9, aR, w, ca, cb, cc, aS, cd, N, O, ce, ag, x i
	var P, cf, ah, aT, ai, aU, aV, aW, cg, aX, c, aY, aZ, a0, ch, aj i
	var ak, al, y, am, an, z, ci, ao, ap, aq, o, A, cj, ar, a1, a2 i
	var a3, ck, a4, e, a5, a6, a7, cl, a8, as, cm, Q, R, cn, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, co, S, T, cp, bi, bj, bk, bl, U i
	var V, bm, bn, bo, cq, bp, bq, br, bs, bt, bu, bv, bw, cr, at, bx i
	var by, bz, cs, bA, f, bB, bC, bD, ct, cu, cv, cw, cx i
	var cy, cz, cA, cB, W, cC, cD, au, cE, bE, bF, X, cF, cG, cH, cI d
	var bG, bH, cJ, cK, cL, cM, cN, Y, cO, cP, cQ, cR, cS, av, bI, aw d
	var bJ, cT, cU, cV, cW, cX, bK, bL d
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6 j
	_, _, _, _, _, _, _, _, _, _, _, _ = bZ, b3, b4, ce, cf, cj, cn, cp, cq, cr, cu, cw
	bM = m.G0
	b = bM - 320
	m.G0 = b
	bN = Fn40632(m, l0, l1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		bL = d(0)
		goto c
	}
	g = Fn40509(m, b+136)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cy = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = cy
	cz = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8))) = cz
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cA = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 8))) = cA
	cB = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 8))) = cB
	Z = b + 104
	bQ = m.G0
	az = 32
	E = bQ - az
	m.G0 = E
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aA = Fn31807(m, E+4, bR, bS)
	a = m.M
	bT = *I(p.Add(a, v(u(l1))+28))
	bU = *I(p.Add(a, v(u(l1))+32))
	aB = Fn31807(m, E+16, bT, bU)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = cY
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8))) = cZ
	aC = 8
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aA+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 4))) = bV
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 8))) = c0
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aC)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+132)), 0, 4))) = bW
	m.G0 = E + az
	aD = *I(p.Add(a, u(g)))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(b+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+288)), 0, 8))) = c1
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(b+120)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+280)), 0, 8))) = c2
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+272)), 0, 8))) = c3
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8))) = c4
	aE = 1
	W = d(0)
f:
	q = b + 200
	aF = *I(p.Add(a, v(u(l1))+12))
	bX = *I(p.Add(a, v(u(l1))+28))
	bY = *I(p.Add(a, v(u(l1))+32))
	bZ = Fn31807(m, b+208, bX, bY)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4))) = 0
	*I(p.Add(a, v(u(q))+4)) = aF
	*I(p.Add(a, u(q))) = aF
	aG = *I(p.Add(a, v(u(l1))+32))
	*I(p.Add(a, v(u(q))+24)) = aG
	*I(p.Add(a, v(u(q))+20)) = aG
	b0 = Fn31800(m, b+264, b+200)
	a = m.M
	if b0^1 == 0 {
		goto g
	}
	aH = b + 152
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 292, 4)))
	aI = *I(p.Add(a, v(u(b))+264))
	b2 = *I(p.Add(a, v(u(b))+268))
	if aI == b2 {
		goto h
	}
	F = aI
i:
	h = *I(p.Add(a, u(g)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aa = b + 151
	r = b + 200
	aK = h + 24
	if aK != aJ {
		goto j
	}
	cC = Fn37541(m, aa, F, h, h)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = cC
	ab = h
	ac = h
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4))) = ac
	*I(p.Add(a, u(aH))) = ab
	bE = *D(p.Add(a, v(u(b))+200))
	if (aE|base.F64_lt(bE, W))&1 == 0 {
		bF = W
		goto k
	}
	c5 = *J(p.Add(a, base.MemoryEA(m, v(u(b+264)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 8))) = c5
	b3 = Fn32115(m, b+112, b+272)
	a = m.M
	b4 = Fn32115(m, b+124, b+284)
	a = m.M
	bF = bE
k:
	ad = b + 264
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if aN != b5 {
		goto l
	}
	Fn31810(m, b+284)
	a = m.M
m:
	aE = 0
	W = bF
	goto f
c:
	m.G0 = b + 320
	return bL
a:
	return d(0)
e:
	cw = Fn29799(m, g)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bL = bK
	goto c
b:
	ct = i(m.ExcTag)
	c6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cu = Fn29799(m, g)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	{
		m.ExcTag = u(ct)
		m.ExcVals[0] = v(c6)
		m.ExcPending = 1
	}
	goto a
g:
	s = 0
	aO = *I(p.Add(a, u(g)))
	X = d(0)
	H = s
	K = s
	t = s
	ae = s
	l = s
	af = aO
	n = aO
	aP = 1
n:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if n != b6 {
		goto o
	}
	if base.F64_lt(W, X) == 0 {
		goto p
	}
	b7 = *I(p.Add(a, v(u(b))+132))
	aQ = *I(p.Add(a, v(u(b))+104))
	b8 = *I(p.Add(a, v(u(b))+108))
	if aQ == b8 {
		goto q
	}
	L = aQ
r:
	b9 = m.G0
	aR = 16
	w = b9 - aR
	m.G0 = w
	Fn37549(m, w, L, aD, aD+24)
	a = m.M
	cF = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	cG = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	cH = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 8)))
	cI = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	m.G0 = w + aR
	bG = base.F64_sub(cH, cI)
	bH = base.F64_sub(cF, cG)
	bK = base.F64_sqrt(base.F64_add(base.F64_mul(bG, bG), base.F64_add(base.F64_mul(bH, bH), d(0))))
	goto e
h:
	F = b1
	goto i
j:
	cD = Fn37541(m, aa, F, h, aK)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = cD
	G = h
	k = h + 48
s:
	if k == aJ {
		goto t
	}
	aL = k + -24
	au = Fn37541(m, aa, F, aL, k)
	a = m.M
	if base.F64_eq(au, d(0)) != 0 {
		goto u
	}
	cE = *D(p.Add(a, u(r)))
	if base.F64_lt(au, cE) == 0 {
		aM = G
		goto v
	}
	*D(p.Add(a, u(r))) = au
	aM = aL
v:
	G = aM
	k = k + 24
	goto s
u:
	*J(p.Add(a, u(r))) = 0
	ab = k + -24
	ac = k
	goto d
t:
	ab = G
	ac = G + 24
	goto d
l:
	*I(p.Add(a, u(ad))) = aN + 24
	goto m
p:
	cr = base.B2i32(l == t)
	if l == t {
		goto w
	}
	at = l
x:
	*I(p.Add(a, v(u(b))+264)) = at
	if l == t {
		goto y
	}
	bx = ae
z:
	if bx&1 != 0 {
		goto A
	}
	by = 24
B:
	*I(p.Add(a, v(u(b))+268)) = at + by
	bz = b + 264
	cs = m.G0
	bA = 48
	f = cs - bA
	m.G0 = f
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4)))
	cT = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = cT
	cU = *D(p.Add(a, base.MemoryEA(m, v(u(bB)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = cU
	bC = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = bC
	*I(p.Add(a, u(f))) = bC
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	cV = *D(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8))) = cV
	cW = *D(p.Add(a, base.MemoryEA(m, v(u(bD)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = cW
	cX = Fn40483(m, af, f, f+24)
	a = m.M
	m.G0 = f + bA
	bK = cX
	goto e
o:
	Fn40479(m, b+56, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	Fn40480(m, b+8, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	base.MemoryCopy(m, b+200, b+8, i(48))
	base.MemoryCopy(m, b+152, b+56, i(48))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 312, 8))) = 0
	cc = i(*B(p.Add(a, v(u(b))+196)))
	aS = i(*B(p.Add(a, v(u(b))+156)))
	cd = *I(p.Add(a, v(u(b))+192))
	N = *I(p.Add(a, v(u(b))+184))
	O = *I(p.Add(a, v(u(b))+188))
	ce = base.B2i32(N == O)
	if N == O {
		goto C
	}
	ag = cd
D:
	x = *I(p.Add(a, v(u(b))+152))
	P = *I(p.Add(a, v(u(b))+160))
	cf = base.B2i32(x == P)
	if x == P {
		goto E
	}
	ah = x
F:
	*I(p.Add(a, v(u(b))+264)) = ah
	aT = 0
	if N == O {
		goto G
	}
	ai = cc
H:
	if x == P {
		goto I
	}
	aU = aS
J:
	if aU&1 != 0 {
		goto K
	}
	aV = 24
L:
	*I(p.Add(a, v(u(b))+268)) = ah + aV
	aW = b + 264
	cg = m.G0
	aX = 48
	c = cg - aX
	m.G0 = c
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	cJ = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = cJ
	cK = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = cK
	aZ = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = aZ
	*I(p.Add(a, u(c))) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 4, 4)))
	cL = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = cL
	cM = *D(p.Add(a, base.MemoryEA(m, v(u(a0)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = cM
	cN = Fn37541(m, b+151, n, c, c+24)
	a = m.M
	m.G0 = c + aX
	Fn40498(m, b+152)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	base.MemoryCopy(m, b+264, b+152, i(48))
	aj = aS
	ak = N
	al = O
	y = ag
	am = x
	an = P
	z = ai
	Y = cN
M:
	ci = Fn40499(m, b+264, b+200)
	a = m.M
	if ci^1 != 0 {
		goto N
	}
	bk = aj
	aw = Y
	bl = am
	U = ak
	V = al
	bm = y
	bn = z
	bo = an
O:
	if (aP|base.F64_lt(aw, X))&1 == 0 {
		bJ = X
		br = H
		bs = K
		bt = t
		bu = ae
		bv = l
		bw = af
		goto P
	}
	cq = base.B2i32(U == V)
	if U == V {
		goto Q
	}
	bp = bn
R:
	if U == V {
		goto S
	}
	bq = bm
T:
	bJ = aw
	br = bq
	bs = bp
	bt = bo
	bu = bk
	bv = bl
	bw = n
P:
	X = bJ
	H = br
	K = bs
	t = bt
	ae = bu
	l = bv
	af = bw
	n = n + 24
	aP = 0
	goto n
q:
	L = b7
	goto r
C:
	ag = 0
	goto D
E:
	ah = ag
	goto F
G:
	ai = aT
	goto H
I:
	aU = ai
	goto J
K:
	aV = aT
	goto L
U:
	S = *I(p.Add(a, v(u(b))+296))
	T = *I(p.Add(a, v(u(b))+300))
	cp = base.B2i32(S == T)
	if S == T {
		goto V
	}
	bi = ap
W:
	if S == T {
		goto X
	}
	bj = aq
Y:
	bk = ao
	aw = av
	bl = o
	U = S
	V = T
	bm = bj
	bn = bi
	bo = A
	goto O
N:
	ao = i(*B(p.Add(a, v(u(b))+268)))
	ap = i(*B(p.Add(a, v(u(b))+308)))
	aq = *I(p.Add(a, v(u(b))+304))
	o = *I(p.Add(a, v(u(b))+264))
	A = *I(p.Add(a, v(u(b))+272))
	cj = base.B2i32(o == A)
	if o == A {
		goto Z
	}
	ar = o
aa:
	*I(p.Add(a, v(u(b))+248)) = ar
	if o == A {
		goto ab
	}
	a1 = ao
ac:
	if a1&1 != 0 {
		goto ad
	}
	a2 = 24
ae:
	*I(p.Add(a, v(u(b))+252)) = ar + a2
	a3 = b + 248
	ck = m.G0
	a4 = 48
	e = ck - a4
	m.G0 = e
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	cO = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = cO
	cP = *D(p.Add(a, base.MemoryEA(m, v(u(a5)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = cP
	a6 = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = a6
	*I(p.Add(a, u(e))) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	cQ = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = cQ
	cR = *D(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = cR
	cS = Fn37541(m, b+151, n, e, e+24)
	a = m.M
	m.G0 = e + a4
	*D(p.Add(a, v(u(b))+256)) = cS
	cl = m.G0
	a8 = 16
	as = cl - a8
	m.G0 = as
	cm = Fn29441(m, b+256, b+312, as+15)
	a = m.M
	m.G0 = as + a8
	av = *D(p.Add(a, v(u(b))+256))
	if cm != 0 {
		goto U
	}
	if base.F64_lt(av, Y) == 0 {
		bb = aj
		bc = ak
		bd = al
		be = y
		bf = am
		bg = an
		bh = z
		bI = Y
		goto af
	}
	Q = *I(p.Add(a, v(u(b))+296))
	R = *I(p.Add(a, v(u(b))+300))
	cn = base.B2i32(Q == R)
	if Q == R {
		goto ag
	}
	a9 = ap
ah:
	if Q == R {
		goto ai
	}
	ba = aq
aj:
	bb = ao
	bc = Q
	bd = R
	be = ba
	bf = o
	bg = A
	bh = a9
	bI = av
af:
	Fn40498(m, b+264)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	aj = bb
	ak = bc
	al = bd
	y = be
	am = bf
	an = bg
	z = bh
	Y = bI
	goto M
Z:
	ar = aq
	goto aa
ab:
	a1 = ap
	goto ac
ad:
	a2 = 0
	goto ae
ag:
	a9 = z
	goto ah
ai:
	ba = y
	goto aj
V:
	bi = z
	goto W
X:
	bj = y
	goto Y
Q:
	bp = K
	goto R
S:
	bq = H
	goto T
w:
	at = H
	goto x
y:
	bx = K
	goto z
A:
	by = 0
	goto B
}
func Fn40679(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var aH, c, aI, aJ, s, aK, aL, g, aM, t, U, V, aN, aO, aP, W i
	var X, Y, aQ, Z, aR, aa, aS, w, h, ab, H, o, ac, x, k, ad i
	var ae, K, L, af, ag, aT, aU, ah, y, aV, z, ai, aW, aX, aY, aj i
	var ak, q, N, al, aZ, a0, am, a1, A, a2, an, r, a3, ao, ap, aq i
	var l, a4, ar, O, a5, as, a6, a7, at, C, P, a8, au, a9, ba, Q i
	var av, aw, bb, ax, e, ay, az, aA, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, E, bl, bm, R, bn, S, T, F, bo, bp, bq, br d
	var aB, aC, aD, aE, bs, bt, bu, bv, bw, aF, aG d
	var G, bx, n, f, by, bz, bA, bB, bC j
	_, _, _, _, _, _, _ = aP, aT, aU, a7, a8, bd, bf
	aH = m.G0
	c = aH - 432
	m.G0 = c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aJ = *I(p.Add(a, v(u(l1))+4))
	s = aJ
f:
	if s == aI {
		goto g
	}
	aK = Fn40632(m, l0, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		s = s + 44
		goto f
	}
	aG = d(0)
h:
	m.G0 = c + 432
	return aG
g:
	g = Fn40509(m, c+328)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = bh
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = bi
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bj = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 8))) = bj
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 8))) = bk
	aN = *I(p.Add(a, v(u(l1))+4))
	aO = *I(p.Add(a, v(u(l1))+8))
	aP = Fn32111(m, c+288, aN, aO)
	a = m.M
	W = *I(p.Add(a, u(g)))
	base.MemoryCopy(m, c+376, c+288, i(40))
	X = 1
	E = d(0)
i:
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+264)), 0, 8))) = G
	Y = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = Y
	*I(p.Add(a, v(u(c))+232)) = Y
	aQ = Fn32108(m, c+376, c+232)
	a = m.M
	if aQ^1 == 0 {
		goto j
	}
	Z = c + 176
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4)))
	aa = *I(p.Add(a, v(u(c))+384))
	aS = *I(p.Add(a, v(u(c))+388))
	if aa == aS {
		goto k
	}
	w = aa
l:
	h = *I(p.Add(a, u(g)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	H = c + 343
	o = c + 232
	ac = h + 24
	if ac != ab {
		goto m
	}
	bl = Fn37541(m, H, w, h, h)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bl
	K = h
	L = h
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = L
	*I(p.Add(a, u(Z))) = K
	S = *D(p.Add(a, v(u(c))+232))
	if (X|base.F64_lt(S, E))&1 == 0 {
		T = E
		goto c
	}
	af = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+288)) = af
	ag = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+292)) = ag
	if af != ag {
		goto n
	}
	T = S
c:
	ah = 0
	y = c + 376
	aV = m.G0
	z = aV - 32
	m.G0 = z
	ai = c + 384
	Fn31801(m, ai)
	a = m.M
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn31798(m, z, aW)
	a = m.M
	aX = Fn31800(m, ai, z)
	a = m.M
	if aX == ah {
		goto o
	}
	aY = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(y))) = aY + 44
	Fn32112(m, y)
	a = m.M
o:
	m.G0 = z + 32
	X = ah
	E = T
	goto i
a:
	return d(0)
d:
	bf = Fn29799(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aG = aF
	goto h
e:
	bc = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bd = Fn29799(m, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
j:
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+261)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c+277)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = n
	aj = 0
	*B(p.Add(a, v(u(c))+252)) = b(aj)
	*I(p.Add(a, v(u(c))+248)) = aj
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8))) = n
	*J(p.Add(a, v(u(c))+232)) = n
	*J(p.Add(a, v(u(c))+237)) = n
	ak = *I(p.Add(a, u(g)))
	q = ak
	F = d(0)
	N = ak
	al = 1
p:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if q != aZ {
		goto q
	}
	if base.F64_lt(E, F) == 0 {
		goto r
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 324, 4)))
	am = *I(p.Add(a, v(u(c))+296))
	a1 = *I(p.Add(a, v(u(c))+300))
	if am == a1 {
		goto s
	}
	A = am
t:
	a2 = m.G0
	an = 16
	r = a2 - an
	m.G0 = r
	Fn37549(m, r, A, W, W+24)
	a = m.M
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	m.G0 = r + an
	aB = base.F64_sub(bq, br)
	aC = base.F64_sub(bo, bp)
	aF = base.F64_sqrt(base.F64_add(base.F64_mul(aB, aB), base.F64_add(base.F64_mul(aC, aC), d(0))))
	goto d
k:
	w = aR
	goto l
m:
	bm = Fn37541(m, H, w, h, ac)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = bm
	x = h
	k = h + 48
u:
	if k == ab {
		goto v
	}
	ad = k + -24
	R = Fn37541(m, H, w, ad, k)
	a = m.M
	if base.F64_eq(R, d(0)) != 0 {
		goto w
	}
	bn = *D(p.Add(a, u(o)))
	if base.F64_lt(R, bn) == 0 {
		ae = x
		goto x
	}
	*D(p.Add(a, u(o))) = R
	ae = ad
x:
	x = ae
	k = k + 24
	goto u
w:
	*J(p.Add(a, u(o))) = 0
	K = k + -24
	L = k
	goto b
v:
	K = x
	L = x + 24
	goto b
n:
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bx
	aT = Fn32115(m, c+304, c+392)
	a = m.M
	aU = Fn32115(m, c+316, c+404)
	a = m.M
	T = S
	goto c
r:
	C = *I(p.Add(a, v(u(c))+240))
	P = *I(p.Add(a, v(u(c))+248))
	a8 = base.B2i32(C == P)
	if C == P {
		goto y
	}
	au = c + 244
z:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4)))
	if C == P {
		goto A
	}
	Q = C
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4))) = Q
	if a9&1 != 0 {
		goto C
	}
	av = 24
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = Q + av
	aw = c + 376
	bb = m.G0
	ax = 48
	e = bb - ax
	m.G0 = e
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bs
	bt = *D(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bt
	az = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = az
	*I(p.Add(a, u(e))) = az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 4, 4)))
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bu
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = bv
	bw = Fn40483(m, N, e, e+24)
	a = m.M
	m.G0 = e + ax
	aF = bw
	goto d
q:
	Fn40452(m, c+120, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+363)), 0, 8))) = f
	ao = c + 368
	*J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+347)), 0, 8))) = f
	ap = c + 352
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = f
	aq = *I(p.Add(a, v(u(l1))+8))
	by = *J(p.Add(a, u(ao)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+405)), 0, 8))) = by
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 360, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+397)), 0, 8))) = bz
	bA = *J(p.Add(a, v(u(c))+344))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+413)), 0, 8))) = bA
	bB = *J(p.Add(a, u(ap)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+421)), 0, 8))) = bB
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+205)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+221)), 0, 8))) = f
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 1))) = b(l)
	*I(p.Add(a, v(u(c))+392)) = l
	*B(p.Add(a, v(u(c))+388)) = b(l)
	*I(p.Add(a, v(u(c))+384)) = l
	*I(p.Add(a, v(u(c))+380)) = aq
	*I(p.Add(a, v(u(c))+376)) = aq
	*B(p.Add(a, v(u(c))+196)) = b(l)
	*I(p.Add(a, v(u(c))+192)) = l
	*J(p.Add(a, v(u(c))+181)) = f
	*J(p.Add(a, v(u(c))+176)) = f
	base.MemoryCopy(m, c+64, c+120, i(56))
	base.MemoryCopy(m, c+8, c+376, i(56))
	Fn40490(m, q, c+64, c+8, c+343, c+176, c+360)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	aD = *D(p.Add(a, v(u(c))+360))
	if (al|base.F64_lt(aD, F))&1 == 0 {
		aE = F
		at = N
		goto E
	}
	ar = c + 232
	O = c + 176
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = a5
	as = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 4, 4))) = as
	a6 = *I(p.Add(a, u(O)))
	if as == a6 {
		goto F
	}
	a7 = Fn40497(m, c+240, c+184)
	a = m.M
F:
	aE = aD
	at = q
E:
	q = q + 24
	F = aE
	N = at
	al = 0
	goto p
s:
	A = a0
	goto t
y:
	au = c + 284
	goto z
A:
	Q = ba
	goto B
C:
	av = 0
	goto D
}
func Fn41597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, c, al, am, z, an, ao, A, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, C, aA, D, aB, aC, aD, aE, aF, E, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, r, s, F, G, aQ, H, aR, K, t, L i
	var aS, N, aT, O, P, Q, f, g, aU, aV, aW, R, aX, aY, aZ, S i
	var a0, T, a1, h, a2, a3, k, a4, a5, d, a6, e, a7, a8, a9, U i
	var l, ba, V, W, X, Y, Z, bb, aa, n, bc, bd, ab, be, ac, bf i
	var bg, bh, ad, bi, bj, bk, bl, bm, ae, bn, af, bo, bp, o, bq, br i
	var q, bs, bt, bu, bv, ag, bw, ah, bx i
	var ai, w, by, bz, x, aj, y, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK j
	_, _, _, _, _, _, _, _, _, _ = au, ax, aG, aK, aV, aY, a5, bk, bt, bu
	ak = m.G0
	c = ak - 192
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = Fn33894(m, al, am)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = Fn33894(m, an, ao)
	a = m.M
	if z == 0 {
		goto k
	}
	if A != 0 {
		goto c
	}
k:
	if z|A != 1 {
		goto l
	}
	ap = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, v(u(l0))+8))
	ar = Fn33894(m, ap, aq)
	a = m.M
	if ar != 0 {
		goto c
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = ai
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, v(u(c))+112)) = c + 116
	*J(p.Add(a, v(u(c))+116)) = ai
	Fn30576(m, l0, l1, c+168, c+112, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
	*J(p.Add(a, v(u(c))+8)) = w
	Fn30577(m, l0, l1, c+8, c+112, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	au = Fn41792(m, c+112, l0, l1, c+8, l3, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	bu = Fn30560(m, c+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto h
	}
	ag = c + 112
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	Fn33717(m, ag, bw)
	a = m.M
	ah = c + 168
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31924(m, ah, bx)
	a = m.M
c:
	m.G0 = c + 192
	return l3
l:
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = x
	Fn30579(m, l0, l1, l4, l2, c+168, c+167)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if aD == 0 {
		goto i
	}
	aE = Fn30564(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto m
	}
	E = 0
	aG = Fn30565(m, l0, l4, l2, c+168, c+167, E, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
m:
	aI = Fn30564(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto i
	}
	aK = Fn30580(m, l1, l4, l2, c+168, c+167, 1, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
i:
	aj = 0
	*J(p.Add(a, v(u(c))+156)) = aj
	*I(p.Add(a, v(u(c))+152)) = c + 156
	*I(p.Add(a, v(u(c))+140)) = c + 144
	*J(p.Add(a, v(u(c))+144)) = aj
	Fn30581(m, c+168, c+152, l0, l1, l2, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+112)) = y
	Fn30582(m, l0, l1, l4, l2, c+168, c+112, c+140, c+152, c+7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	Fn30569(m, c+140, c+168, c+152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	*J(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+100)) = c + 104
	Fn30576(m, l0, l1, c+140, c+100, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = -1
	*J(p.Add(a, v(u(c))+88)) = 2
	r = *I(p.Add(a, v(u(c))+116))
	s = *I(p.Add(a, v(u(c))+128))
	F = base.I32_div_u_s(s, i(170))
	G = r + F<<2
	aQ = *I(p.Add(a, v(u(c))+120))
	if aQ != r {
		goto n
	}
	H = 0
	O = H
	P = H
o:
	Q = c + 72
	f = O
	g = G
j:
	if f != P {
		goto p
	}
	Fn30577(m, l0, l1, c+112, c+100, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn41792(m, c+100, l0, l1, c+112, l3, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = c + 100
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	Fn33717(m, R, aX)
	a = m.M
	aY = Fn30560(m, c+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = c + 140
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Fn31924(m, S, a0)
	a = m.M
	T = c + 152
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	Fn31925(m, T, a1)
	a = m.M
	h = c + 168
	Fn33135(m, h)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	a3 = *I(p.Add(a, v(u(h))+4))
	k = a3
q:
	if k == a2 {
		goto r
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, a4, 3968)
	a = m.M
	k = k + 4
	goto q
d:
	az = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = c + 112
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn33717(m, C, aA)
	a = m.M
	D = c + 168
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31924(m, D, aB)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
h:
	return 0
g:
	aw = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn30560(m, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
b:
	bp = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 168
	Fn33135(m, o)
	a = m.M
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	br = *I(p.Add(a, v(u(o))+4))
	q = br
s:
	if q == bq {
		goto t
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, bs, 3968)
	a = m.M
	q = q + 4
	goto s
e:
	bm = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = c + 140
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	Fn31924(m, ae, bn)
	a = m.M
	af = c + 152
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn31925(m, af, bo)
	a = m.M
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto b
f:
	bj = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn30560(m, c+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto e
a:
	bh = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = c + 100
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	Fn33717(m, ad, bi)
	a = m.M
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto f
n:
	aR = *I(p.Add(a, v(u(c))+132))
	K = aR + s
	t = 170
	L = base.I32_div_u_s(K, t)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r+L<<2)), 0, 4)))
	N = 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = aT + (s-F*t)*N
	P = aS + (K-L*t)*N
	goto o
p:
	d = Fn30572(m, c+8, f, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = Fn30573(m, c+100, c+88)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto u
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ba)
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bB
	V = 24
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bD
	W = 40
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = bE
	X = 48
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = bF
	Y = 56
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 8))) = bG
	Z = 64
	Fn31092(m, e+Z, d+Z)
	a = m.M
	bb = m.G0
	aa = 16
	n = bb - aa
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = Q
	Fn31816(m, n+12)
	a = m.M
	m.G0 = n + aa
	bc = Fn30573(m, c+100, c+88)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 1))) = b(ab)
	be = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = be + ab
	ac = f + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ac-bf != 4080 {
		f = ac
		goto j
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	f = bg
	g = g + 4
	goto j
r:
	a5 = Fn33136(m, h)
	a = m.M
	goto c
u:
	a8 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = m.G0
	U = 16
	l = a9 - U
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = Q
	Fn31816(m, l+12)
	a = m.M
	m.G0 = l + U
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
v:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto h
t:
	bt = Fn33136(m, o)
	a = m.M
	goto v
}
func Fn41602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, c, am, an, ao, r, ap, aq, ar, s, as, at, au, C, av, aw i
	var ax, ay, az, aA, aB, aC, D, aD, E, aE, aF, aG, aH, aI, F, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, w, G, H, aT, K, aU i
	var L, x, N, aV, O, aW, P, Q, R, f, g, aX, aY, aZ, S, a0 i
	var a1, a2, T, a3, U, a4, h, a5, a6, k, a7, a8, d, a9, e, ba i
	var bb, bc, V, l, bd, W, X, Y, Z, aa, be, ab, n, bf, bg, ac i
	var bh, ad, bi, bj, bk, ae, bl, bm, bn, bo, bp, af, bq, ag, br, bs i
	var o, bt, bu, q, bv, bw, bx, by, ah, bz, ai, bA i
	var aj, y, bB, bC, z, ak, A, bD, bE, bF, bG, bH, bI, bJ, bK, bL j
	var bM, bN j
	_, _, _, _, _, _, _, _, _, _ = ax, aA, aJ, aN, aY, a1, a8, bn, bw, bx
	al = m.G0
	c = al - 192
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if am != an {
		r = 0
		goto k
	}
	ao = Fn33137(m, l0+28)
	a = m.M
	r = ao
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ap != aq {
		s = 0
		goto l
	}
	ar = Fn33137(m, l1+28)
	a = m.M
	s = ar
l:
	if r == 0 {
		goto m
	}
	if s != 0 {
		goto c
	}
m:
	if r|s != 1 {
		goto n
	}
	as = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+12))
	if as != at {
		C = 0
		goto o
	}
	au = Fn33137(m, l0+28)
	a = m.M
	C = au
o:
	if C != 0 {
		goto c
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = aj
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, v(u(c))+112)) = c + 116
	*J(p.Add(a, v(u(c))+116)) = aj
	Fn30595(m, l0, l1, c+168, c+112, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+8)) = y
	Fn30596(m, l0, l1, c+8, c+112, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	ax = Fn41725(m, c+112, l0, l1, c+8, l3, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	bx = Fn30560(m, c+8)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto h
	}
	ah = c + 112
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn33717(m, ah, bz)
	a = m.M
	ai = c + 168
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	Fn31924(m, ai, bA)
	a = m.M
c:
	m.G0 = c + 192
	return l3
n:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = z
	Fn30598(m, l0, l1, l4, l2, c+168, c+167)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if aG == 0 {
		goto i
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aI = *I(p.Add(a, v(u(l0))+28))
	if aH == aI {
		goto p
	}
	F = 0
	aJ = Fn30599(m, l0, l4, l2, c+168, c+167, F, F)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
p:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aM = *I(p.Add(a, v(u(l1))+28))
	if aL == aM {
		goto i
	}
	aN = Fn30566(m, l1, l4, l2, c+168, c+167, 1, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
i:
	ak = 0
	*J(p.Add(a, v(u(c))+156)) = ak
	*I(p.Add(a, v(u(c))+152)) = c + 156
	*I(p.Add(a, v(u(c))+140)) = c + 144
	*J(p.Add(a, v(u(c))+144)) = ak
	Fn30600(m, c+168, c+152, l0, l1, l2, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = A
	*J(p.Add(a, v(u(c))+112)) = A
	Fn30601(m, l0, l1, l4, l2, c+168, c+112, c+140, c+152, c+7)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	Fn30569(m, c+140, c+168, c+152)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	*J(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+100)) = c + 104
	Fn30595(m, l0, l1, c+140, c+100, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = -1
	*J(p.Add(a, v(u(c))+88)) = 2
	t = *I(p.Add(a, v(u(c))+116))
	w = *I(p.Add(a, v(u(c))+128))
	G = base.I32_div_u_s(w, i(170))
	H = t + G<<2
	aT = *I(p.Add(a, v(u(c))+120))
	if aT != t {
		goto q
	}
	K = 0
	P = K
	Q = K
r:
	R = c + 72
	f = P
	g = H
j:
	if f != Q {
		goto s
	}
	Fn30596(m, l0, l1, c+112, c+100, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn41725(m, c+100, l0, l1, c+112, l3, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = c + 100
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Fn33717(m, S, a0)
	a = m.M
	a1 = Fn30560(m, c+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = c + 140
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	Fn31924(m, T, a3)
	a = m.M
	U = c + 152
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	Fn31925(m, U, a4)
	a = m.M
	h = c + 168
	Fn33135(m, h)
	a = m.M
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	a6 = *I(p.Add(a, v(u(h))+4))
	k = a6
t:
	if k == a5 {
		goto u
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, a7, 3968)
	a = m.M
	k = k + 4
	goto t
d:
	aC = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 112
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn33717(m, D, aD)
	a = m.M
	E = c + 168
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn31924(m, E, aE)
	a = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
h:
	return 0
g:
	az = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn30560(m, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto d
b:
	bs = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 168
	Fn33135(m, o)
	a = m.M
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bu = *I(p.Add(a, v(u(o))+4))
	q = bu
v:
	if q == bt {
		goto w
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, bv, 3968)
	a = m.M
	q = q + 4
	goto v
e:
	bp = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = c + 140
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn31924(m, af, bq)
	a = m.M
	ag = c + 152
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	Fn31925(m, ag, br)
	a = m.M
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
f:
	bm = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = Fn30560(m, c+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto e
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto e
a:
	bk = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = c + 100
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	Fn33717(m, ae, bl)
	a = m.M
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto f
q:
	aU = *I(p.Add(a, v(u(c))+132))
	L = aU + w
	x = 170
	N = base.I32_div_u_s(L, x)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t+N<<2)), 0, 4)))
	O = 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	P = aW + (w-G*x)*O
	Q = aV + (L-N*x)*O
	goto r
s:
	d = Fn30572(m, c+8, f, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = Fn30573(m, c+100, c+88)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto x
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(bd)
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bE
	W = 24
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bG
	X = 40
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = bH
	Y = 48
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 8))) = bI
	Z = 56
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 8))) = bJ
	aa = 64
	Fn31092(m, e+aa, d+aa)
	a = m.M
	be = m.G0
	ab = 16
	n = be - ab
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = R
	Fn31816(m, n+12)
	a = m.M
	m.G0 = n + ab
	bf = Fn30573(m, c+100, c+88)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 1))) = b(ac)
	bh = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = bh + ac
	ad = f + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ad-bi != 4080 {
		f = ad
		goto j
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	f = bj
	g = g + 4
	goto j
u:
	a8 = Fn33136(m, h)
	a = m.M
	goto c
x:
	bb = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = m.G0
	V = 16
	l = bc - V
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = R
	Fn31816(m, l+12)
	a = m.M
	m.G0 = l + V
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
y:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto h
w:
	bw = Fn33136(m, o)
	a = m.M
	goto y
}
func Fn41607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, c, al, am, z, an, ao, A, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, C, aA, D, aB, aC, aD, aE, aF, E, aG, aH, aI, aJ i
	var aK, aL, aM, aN, aO, aP, r, s, F, G, aQ, H, aR, K, t, L i
	var aS, N, aT, O, P, Q, f, g, aU, aV, aW, R, aX, aY, aZ, S i
	var a0, T, a1, h, a2, a3, k, a4, a5, d, a6, e, a7, a8, a9, U i
	var l, ba, V, W, X, Y, Z, bb, aa, n, bc, bd, ab, be, ac, bf i
	var bg, bh, ad, bi, bj, bk, bl, bm, ae, bn, af, bo, bp, o, bq, br i
	var q, bs, bt, bu, bv, ag, bw, ah, bx i
	var ai, w, by, bz, x, aj, y, bA, bB, bC, bD, bE, bF, bG, bH, bI j
	var bJ, bK j
	_, _, _, _, _, _, _, _, _, _ = au, ax, aG, aK, aV, aY, a5, bk, bt, bu
	ak = m.G0
	c = ak - 192
	m.G0 = c
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = Fn31944(m, al, am)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	A = Fn31944(m, an, ao)
	a = m.M
	if z == 0 {
		goto k
	}
	if A != 0 {
		goto c
	}
k:
	if z|A != 1 {
		goto l
	}
	ap = *I(p.Add(a, v(u(l0))+4))
	aq = *I(p.Add(a, v(u(l0))+8))
	ar = Fn31944(m, ap, aq)
	a = m.M
	if ar != 0 {
		goto c
	}
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = ai
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, v(u(c))+112)) = c + 116
	*J(p.Add(a, v(u(c))+116)) = ai
	Fn30635(m, l0, l1, c+168, c+112, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = w
	*J(p.Add(a, v(u(c))+8)) = w
	Fn30636(m, l0, l1, c+8, c+112, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
	au = Fn41703(m, c+112, l0, l1, c+8, l3, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	bu = Fn30622(m, c+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto h
	}
	ag = c + 112
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	Fn31805(m, ag, bw)
	a = m.M
	ah = c + 168
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31924(m, ah, bx)
	a = m.M
c:
	m.G0 = c + 192
	return l3
l:
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = x
	Fn30638(m, l0, l1, l4, l2, c+168, c+167)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if aD == 0 {
		goto i
	}
	aE = Fn30625(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto m
	}
	E = 0
	aG = Fn30626(m, l0, l4, l2, c+168, c+167, E, E)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
m:
	aI = Fn30625(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		goto i
	}
	aK = Fn30639(m, l1, l4, l2, c+168, c+167, 1, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
i:
	aj = 0
	*J(p.Add(a, v(u(c))+156)) = aj
	*I(p.Add(a, v(u(c))+152)) = c + 156
	*I(p.Add(a, v(u(c))+140)) = c + 144
	*J(p.Add(a, v(u(c))+144)) = aj
	Fn30640(m, c+168, c+152, l0, l1, l2, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+112)) = y
	Fn30641(m, l0, l1, l4, l2, c+168, c+112, c+140, c+152, c+7)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	Fn30630(m, c+140, c+168, c+152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	*J(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+100)) = c + 104
	Fn30635(m, l0, l1, c+140, c+100, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = -1
	*J(p.Add(a, v(u(c))+88)) = 2
	r = *I(p.Add(a, v(u(c))+116))
	s = *I(p.Add(a, v(u(c))+128))
	F = base.I32_div_u_s(s, i(170))
	G = r + F<<2
	aQ = *I(p.Add(a, v(u(c))+120))
	if aQ != r {
		goto n
	}
	H = 0
	O = H
	P = H
o:
	Q = c + 72
	f = O
	g = G
j:
	if f != P {
		goto p
	}
	Fn30636(m, l0, l1, c+112, c+100, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn41703(m, c+100, l0, l1, c+112, l3, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	R = c + 100
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	Fn31805(m, R, aX)
	a = m.M
	aY = Fn30622(m, c+112)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = c + 140
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Fn31924(m, S, a0)
	a = m.M
	T = c + 152
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	Fn31925(m, T, a1)
	a = m.M
	h = c + 168
	Fn31104(m, h)
	a = m.M
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	a3 = *I(p.Add(a, v(u(h))+4))
	k = a3
q:
	if k == a2 {
		goto r
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, a4, 3968)
	a = m.M
	k = k + 4
	goto q
d:
	az = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = c + 112
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	Fn31805(m, C, aA)
	a = m.M
	D = c + 168
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31924(m, D, aB)
	a = m.M
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
h:
	return 0
g:
	aw = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn30622(m, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto d
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto d
b:
	bp = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 168
	Fn31104(m, o)
	a = m.M
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	br = *I(p.Add(a, v(u(o))+4))
	q = br
s:
	if q == bq {
		goto t
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, bs, 3968)
	a = m.M
	q = q + 4
	goto s
e:
	bm = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = c + 140
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	Fn31924(m, ae, bn)
	a = m.M
	af = c + 152
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn31925(m, af, bo)
	a = m.M
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto b
f:
	bj = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bk = Fn30622(m, c+112)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto e
	}
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto e
a:
	bh = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = c + 100
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	Fn31805(m, ad, bi)
	a = m.M
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto f
n:
	aR = *I(p.Add(a, v(u(c))+132))
	K = aR + s
	t = 170
	L = base.I32_div_u_s(K, t)
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(r+L<<2)), 0, 4)))
	N = 24
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = aT + (s-F*t)*N
	P = aS + (K-L*t)*N
	goto o
p:
	d = Fn30632(m, c+8, f, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = Fn30633(m, c+100, c+88)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto u
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(ba)
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bB
	V = 24
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+V)), 0, 8))) = bC
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bD
	W = 40
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = bE
	X = 48
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = bF
	Y = 56
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 8))) = bG
	Z = 64
	Fn31092(m, e+Z, d+Z)
	a = m.M
	bb = m.G0
	aa = 16
	n = bb - aa
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = Q
	Fn31816(m, n+12)
	a = m.M
	m.G0 = n + aa
	bc = Fn30633(m, c+100, c+88)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 40, 1))) = b(ab)
	be = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = be + ab
	ac = f + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ac-bf != 4080 {
		f = ac
		goto j
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	f = bg
	g = g + 4
	goto j
r:
	a5 = Fn31105(m, h)
	a = m.M
	goto c
u:
	a8 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = m.G0
	U = 16
	l = a9 - U
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = Q
	Fn31816(m, l+12)
	a = m.M
	m.G0 = l + U
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
v:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto h
t:
	bt = Fn31105(m, o)
	a = m.M
	goto v
}
func Fn41611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var al, c, am, an, ao, r, ap, aq, ar, s, as, at, au, C, av, aw i
	var ax, ay, az, aA, aB, aC, D, aD, E, aE, aF, aG, aH, aI, F, aJ i
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, t, w, G, H, aT, K, aU i
	var L, x, N, aV, O, aW, P, Q, R, f, g, aX, aY, aZ, S, a0 i
	var a1, a2, T, a3, U, a4, h, a5, a6, k, a7, a8, d, a9, e, ba i
	var bb, bc, V, l, bd, W, X, Y, Z, aa, be, ab, n, bf, bg, ac i
	var bh, ad, bi, bj, bk, ae, bl, bm, bn, bo, bp, af, bq, ag, br, bs i
	var o, bt, bu, q, bv, bw, bx, by, ah, bz, ai, bA i
	var aj, y, bB, bC, z, ak, A, bD, bE, bF, bG, bH, bI, bJ, bK, bL j
	var bM, bN j
	_, _, _, _, _, _, _, _, _, _ = ax, aA, aJ, aN, aY, a1, a8, bn, bw, bx
	al = m.G0
	c = al - 192
	m.G0 = c
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if am != an {
		r = 0
		goto k
	}
	ao = Fn31106(m, l0+28)
	a = m.M
	r = ao
k:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ap != aq {
		s = 0
		goto l
	}
	ar = Fn31106(m, l1+28)
	a = m.M
	s = ar
l:
	if r == 0 {
		goto m
	}
	if s != 0 {
		goto c
	}
m:
	if r|s != 1 {
		goto n
	}
	as = *I(p.Add(a, v(u(l0))+8))
	at = *I(p.Add(a, v(u(l0))+12))
	if as != at {
		C = 0
		goto o
	}
	au = Fn31106(m, l0+28)
	a = m.M
	C = au
o:
	if C != 0 {
		goto c
	}
	aj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 8))) = aj
	*I(p.Add(a, v(u(c))+168)) = c + 172
	*I(p.Add(a, v(u(c))+112)) = c + 116
	*J(p.Add(a, v(u(c))+116)) = aj
	Fn30656(m, l0, l1, c+168, c+112, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = y
	*J(p.Add(a, v(u(c))+8)) = y
	Fn30657(m, l0, l1, c+8, c+112, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	ax = Fn41636(m, c+112, l0, l1, c+8, l3, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	bx = Fn30622(m, c+8)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto h
	}
	ah = c + 112
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	Fn31805(m, ah, bz)
	a = m.M
	ai = c + 168
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	Fn31924(m, ai, bA)
	a = m.M
c:
	m.G0 = c + 192
	return l3
n:
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c+176)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = z
	Fn30659(m, l0, l1, l4, l2, c+168, c+167)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if aG == 0 {
		goto i
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	aI = *I(p.Add(a, v(u(l0))+28))
	if aH == aI {
		goto p
	}
	F = 0
	aJ = Fn30660(m, l0, l4, l2, c+168, c+167, F, F)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
p:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	aM = *I(p.Add(a, v(u(l1))+28))
	if aL == aM {
		goto i
	}
	aN = Fn30627(m, l1, l4, l2, c+168, c+167, 1, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
i:
	ak = 0
	*J(p.Add(a, v(u(c))+156)) = ak
	*I(p.Add(a, v(u(c))+152)) = c + 156
	*I(p.Add(a, v(u(c))+140)) = c + 144
	*J(p.Add(a, v(u(c))+144)) = ak
	Fn30661(m, c+168, c+152, l0, l1, l2, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = A
	*J(p.Add(a, v(u(c))+112)) = A
	Fn30662(m, l0, l1, l4, l2, c+168, c+112, c+140, c+152, c+7)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto f
	}
	Fn30630(m, c+140, c+168, c+152)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	*J(p.Add(a, v(u(c))+104)) = 0
	*I(p.Add(a, v(u(c))+100)) = c + 104
	Fn30656(m, l0, l1, c+140, c+100, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = -1
	*J(p.Add(a, v(u(c))+88)) = 2
	t = *I(p.Add(a, v(u(c))+116))
	w = *I(p.Add(a, v(u(c))+128))
	G = base.I32_div_u_s(w, i(170))
	H = t + G<<2
	aT = *I(p.Add(a, v(u(c))+120))
	if aT != t {
		goto q
	}
	K = 0
	P = K
	Q = K
r:
	R = c + 72
	f = P
	g = H
j:
	if f != Q {
		goto s
	}
	Fn30657(m, l0, l1, c+112, c+100, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn41636(m, c+100, l0, l1, c+112, l3, l4)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	S = c + 100
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	Fn31805(m, S, a0)
	a = m.M
	a1 = Fn30622(m, c+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	T = c + 140
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	Fn31924(m, T, a3)
	a = m.M
	U = c + 152
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	Fn31925(m, U, a4)
	a = m.M
	h = c + 168
	Fn31104(m, h)
	a = m.M
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	a6 = *I(p.Add(a, v(u(h))+4))
	k = a6
t:
	if k == a5 {
		goto u
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, a7, 3968)
	a = m.M
	k = k + 4
	goto t
d:
	aC = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = c + 112
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	Fn31805(m, D, aD)
	a = m.M
	E = c + 168
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	Fn31924(m, E, aE)
	a = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
h:
	return 0
g:
	az = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn30622(m, c+8)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto d
b:
	bs = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 168
	Fn31104(m, o)
	a = m.M
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	bu = *I(p.Add(a, v(u(o))+4))
	q = bu
v:
	if q == bt {
		goto w
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9018(m, bv, 3968)
	a = m.M
	q = q + 4
	goto v
e:
	bp = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = c + 140
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	Fn31924(m, af, bq)
	a = m.M
	ag = c + 152
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	Fn31925(m, ag, br)
	a = m.M
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto b
f:
	bm = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bn = Fn30622(m, c+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto e
	}
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto e
a:
	bk = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ae = c + 100
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	Fn31805(m, ae, bl)
	a = m.M
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto f
q:
	aU = *I(p.Add(a, v(u(c))+132))
	L = aU + w
	x = 170
	N = base.I32_div_u_s(L, x)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t+N<<2)), 0, 4)))
	O = 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	P = aW + (w-G*x)*O
	Q = aV + (L-N*x)*O
	goto r
s:
	d = Fn30632(m, c+8, f, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = Fn30633(m, c+100, c+88)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto x
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(bd)
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = bE
	W = 24
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(d+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = bF
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = bG
	X = 40
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(d+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 8))) = bH
	Y = 48
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(d+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 8))) = bI
	Z = 56
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(d+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+Z)), 0, 8))) = bJ
	aa = 64
	Fn31092(m, e+aa, d+aa)
	a = m.M
	be = m.G0
	ab = 16
	n = be - ab
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = R
	Fn31816(m, n+12)
	a = m.M
	m.G0 = n + ab
	bf = Fn30633(m, c+100, c+88)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 1))) = b(ac)
	bh = *I(p.Add(a, v(u(c))+92))
	*I(p.Add(a, v(u(c))+92)) = bh + ac
	ad = f + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ad-bi != 4080 {
		f = ad
		goto j
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	f = bj
	g = g + 4
	goto j
u:
	a8 = Fn31105(m, h)
	a = m.M
	goto c
x:
	bb = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bc = m.G0
	V = 16
	l = bc - V
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = R
	Fn31816(m, l+12)
	a = m.M
	m.G0 = l + V
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
y:
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto h
w:
	bw = Fn31105(m, o)
	a = m.M
	goto y
}
func Fn43045(m *base.Module, l0 int32) int64 {
	a := m.M
	var D, ae, c, af, E, ag, ah, F, ai, aj, ak, al, am, an, G, ao i
	var H, K, L, ap, aq, N, ar, as, at, au, av, aw, t, ax, ay, O i
	var g, h, az, aA, aB, r, aC, aD, aE, aF, aG, d, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, w, aT, aU, P, aV, aW, aX, x i
	var aY, aZ, Q, a0, a1, a2, R, S, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, e, bg, bh, bi, bj, k, bk, T, bl, bm, bn i
	var y, U, bo, bp, bq, br, l, bs, V, bt, bu, n, bv, W, bw, bx i
	var by, bz, bA, bB, bC, z, X, bD, bE, bF, A, Y, bG, bH, bI, o i
	var bJ, Z, bK, q, bL, aa, bM i
	var ab, bN, ac, bO, ad, bP, bQ, bR, bS, bT, f, s, C j
	_, _ = bh, bB
	D = 0
	ae = m.G0
	c = ae - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(D)
	*I(p.Add(a, v(u(c))+72)) = D
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 144, 4)))
	F = m.T0[ah].(func(*base.Module, i, i) i)(m, E, c+60)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+384)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8964, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 72, 4)))
	if am != 3 {
		goto j
	}
	an = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(an)
k:
	C = 0
g:
	q = c + 60
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if bL != 1 {
		goto l
	}
	aa = 0
	*I(p.Add(a, v(u(q))+12)) = aa
	*B(p.Add(a, v(u(q))+16)) = b(aa)
	bM = *I(p.Add(a, u(q)))
	Fn9058(m, bM)
	a = m.M
	*J(p.Add(a, u(q))) = 0
l:
	m.G0 = c + 80
	return C
d:
	o = c + 40
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if bJ != 1 {
		goto m
	}
	Z = 0
	*I(p.Add(a, v(u(o))+12)) = Z
	*B(p.Add(a, v(u(o))+16)) = b(Z)
	bK = *I(p.Add(a, u(o)))
	Fn9058(m, bK)
	a = m.M
	*J(p.Add(a, u(o))) = 0
m:
	C = s
	goto g
b:
	bB = Fn35208(m, c+20)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	z = *I(p.Add(a, v(u(c))+24))
	X = 0
	*I(p.Add(a, v(u(c))+24)) = X
	if z == X {
		goto n
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 4, 4)))
	m.T0[bE].(func(*base.Module, i))(m, z)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
n:
	A = *I(p.Add(a, v(u(c))+28))
	Y = 0
	*I(p.Add(a, v(u(c))+28)) = Y
	if A == Y {
		s = f
		goto d
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 4, 4)))
	m.T0[bH].(func(*base.Module, i))(m, A)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	s = f
	goto d
o:
	if be == 0 {
		goto p
	}
	bz = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(bz)
	f = 0
	goto b
h:
	s = 0
	goto d
q:
	by = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(by)
	goto h
r:
	bx = 1
	*B(p.Add(a, v(u(l0))+106)) = b(bx)
	goto k
f:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	n = c + 60
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 1))))
	if bv != 1 {
		goto s
	}
	W = 0
	*I(p.Add(a, v(u(n))+12)) = W
	*B(p.Add(a, v(u(n))+16)) = b(W)
	bw = *I(p.Add(a, u(n)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(n))) = 0
s:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
c:
	return 0
j:
	if F == 0 {
		goto r
	}
	G = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	if H != 0 {
		C = 0
		goto g
	}
	K = 0
	*B(p.Add(a, v(u(c))+56)) = b(K)
	*I(p.Add(a, v(u(c))+52)) = K
	*I(p.Add(a, v(u(c))+48)) = 15060140
	*J(p.Add(a, v(u(c))+40)) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 144, 4)))
	N = m.T0[aq].(func(*base.Module, i, i) i)(m, L, c+40)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	as = m.G1
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+384)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 8964, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 72, 4)))
	if av != 3 {
		goto t
	}
	aw = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aw)
	goto h
i:
	br = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = c + 40
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 1))))
	if bs != 1 {
		goto u
	}
	V = 0
	*I(p.Add(a, v(u(l))+12)) = V
	*B(p.Add(a, v(u(l))+16)) = b(V)
	bt = *I(p.Add(a, u(l)))
	Fn9058(m, bt)
	a = m.M
	*J(p.Add(a, u(l))) = 0
u:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto f
t:
	t = l0 + 106
	if N == 0 {
		goto q
	}
	ax = *I(p.Add(a, v(u(l0))+116))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		s = 0
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = g
	*I(p.Add(a, v(u(c))+28)) = g
	*I(p.Add(a, v(u(c))+24)) = g
	h = Fn9012(m, 48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		k = g
		goto e
	}
	aA = m.G1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = r
	base.MemoryFill(m, h+4, i(0), i(40))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4))) = aC
	*I(p.Add(a, v(u(r))+184)) = h
	*I(p.Add(a, v(u(c))+20)) = h
	aD = m.G1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 664, 4)))
	d = m.T0[aG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		e = r
		goto a
	}
	aI = Fn36553(m, aE, d, F, c+36, c+28, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		e = d
		goto a
	}
	if aI != 0 {
		goto v
	}
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 664, 4)))
	aO = m.T0[aN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		e = d
		goto a
	}
	aQ = Fn36553(m, aL, aO, N, c+32, c+24, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		e = d
		goto a
	}
	if aQ == 0 {
		goto w
	}
v:
	aS = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aS)
	f = 0
	goto b
e:
	bk = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = T
	if k == T {
		goto x
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	m.T0[bm].(func(*base.Module, i))(m, k)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
x:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	U = 0
	*I(p.Add(a, v(u(c))+28)) = U
	if y == U {
		goto y
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 4, 4)))
	m.T0[bp].(func(*base.Module, i))(m, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
y:
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto i
a:
	bg = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn35208(m, c+20)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		k = e
		goto e
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	k = bj
	goto e
w:
	ab = 0
	w = *I(p.Add(a, v(u(c))+36))
	if w == 0 {
		ac = ab
		goto z
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	P = w + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	bN = m.T0[aW].(func(*base.Module, i) j)(m, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		e = d
		goto a
	}
	ac = bN
z:
	x = *I(p.Add(a, v(u(c))+32))
	if x == 0 {
		ad = ab
		goto A
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	Q = x + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bO = m.T0[a1].(func(*base.Module, i) j)(m, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		e = d
		goto a
	}
	ad = bO
A:
	R = base.I32_wrap_i64(ac)
	S = base.I32_wrap_i64(ad)
	if R == S {
		goto B
	}
	a3 = *I(p.Add(a, u(l0)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 664, 4)))
	a5 = m.T0[a4].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		e = d
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = S
	*I(p.Add(a, v(u(c))+4)) = R
	*I(p.Add(a, u(c))) = a5
	Fn52178(m, 3033, 0, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		e = d
		goto a
	}
	a8 = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(a8)
	f = 0
	goto b
B:
	a9 = *I(p.Add(a, v(u(c))+36))
	ba = *I(p.Add(a, v(u(c))+28))
	bb = *I(p.Add(a, v(u(c))+24))
	bc = *I(p.Add(a, u(l0)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 740, 4)))
	be = m.T0[bd].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, a9, ba, bb, c+19, t)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		e = d
		goto a
	}
	goto o
p:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bA != 0 {
		f = 0
		goto b
	}
	bT = j(*B(p.Add(a, v(u(c))+19)))
	f = bT
	goto b
}
func Fn52391(m *base.Module, l0 int32) int32 {
	var a i
	switch l0 {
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
	case 13:
		goto n
	case 14:
		goto o
	case 15:
		goto p
	case 16:
		goto q
	case 17:
		goto r
	default:
		a = 0
	}
s:
	return a
r:
	a = 9486336
	goto s
o:
	return 9486492
l:
	return 9486804
i:
	return 9486648
f:
	return 9486024
c:
	return 9486180
q:
	return 9485244
n:
	return 9485400
k:
	return 9485712
h:
	return 9485556
e:
	return 9484932
b:
	return 9485088
p:
	return 9484152
m:
	return 9484308
j:
	return 9484620
g:
	return 9484464
d:
	return 9483840
a:
	return 9483996
}
func Fn52908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, ak, al, am, an, ao, ap, aq, ar, f, as, at, au, av, z i
	var aw, ax, ay, az, A, g, aA, aB, aC, aD, aE, q, aF, C, l, D i
	var r, E, F, G, K, aG, aH, L, aI, aJ, aK, aL, N, aM, O, d i
	var P, Q, aN, aO, R, aP, aQ, aR, S, T, aS, V, aT, W, aU, aV i
	var X, aW, aX, aY, aZ, a0, a1, Y, a2, n, a3, a4, a5, o, a6, Z i
	var aa, ab, a7, a8, a9, ba, bb, ac, ad, ae, bc, bd, s, t, be, af i
	var ag, ah, bf, bg, w, x, bh, bi, bj, bk, y, bl, ai, bm, bn, bo i
	var bp, bq, e, br, bs i
	var bt j
	_, _ = ay, aG
	aj = m.G0
	c = aj - 800
	m.G0 = c
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	an = Fn52798(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if al != aq {
		goto i
	}
	ar = *I(p.Add(a, v(u(l0))+504))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	Fn52818(m, f, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *I(p.Add(a, v(u(l0))+504))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(au)), 49, 1))))
	if av&128 != 0 {
		goto e
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(64), 4)))))
	if z == 0 {
		goto e
	}
	if z == 1 {
		goto j
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 1))))
	if aw&1 == 0 {
		goto e
	}
j:
	ax = *I(p.Add(a, v(u(l0))+508))
	ay = Fn52900(m, l0, ax, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	A = 149
	g = *I(p.Add(a, v(u(l0))+508))
	if g == 0 {
		e = A
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4584, 4)))
	if aA == 0 {
		goto k
	}
	aB = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6325, 1))) = b(aB)
k:
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6324, 1))) = b(aC)
	e = A
c:
	Fn52819(m, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto l
	}
	m.G0 = c + 800
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1439588, 518332, 10695)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	bn = i(m.ExcTag)
	bt = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto m
	}
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bt)
		m.ExcPending = 1
	}
	goto b
e:
	*I(p.Add(a, v(u(l0))+276)) = l1
	aD = *I(p.Add(a, u(l0)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 640, 4)))
	q = m.T0[aE].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+504))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = q
	if q != 0 {
		goto n
	}
	l = 50
o:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[20]))), 0, 1))))
	if D == 47 {
		goto g
	}
	if D == 92 {
		goto g
	}
	r = -1
	E = l + r
	if E != r {
		l = E
		goto o
	}
	F = r
p:
	G = 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c+G)), 0, 4))) = l1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = 11045
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = F + 518333
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 10710
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = 128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = 11149128
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 512
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 2
	*I(p.Add(a, u(c))) = 65536
	K = 1
	aG = Fn16056(m, K, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+504))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 16, 4)))
	*I(p.Add(a, v(u(L))+16)) = aI & -5
	e = K
	goto c
n:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	aK = Fn54278(m, q, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+504))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 16, 4)))
	if aK != 0 {
		goto q
	}
	O = 0
r:
	*I(p.Add(a, v(u(N))+16)) = aM&-5 | O
	d = *I(p.Add(a, v(u(l0))+504))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if P&4 != 0 {
		goto s
	}
	Q = *I(p.Add(a, v(u(d))+8))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 33, 1))))
	if aN&4 == 0 {
		goto t
	}
	aO = *I(p.Add(a, v(u(Q))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	aP = Fn9478(m, R)
	a = m.M
	aQ = Fn52823(m, c+144, 655, R, aP, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 1))) = b(S)
	T = *I(p.Add(a, v(u(l0))+508))
	aS = *I(p.Add(a, v(u(l0))+504))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 32, 1))))
	if aT&64 == S {
		goto u
	}
	W = 195
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = c + 144
	Fn25222(m, T, 1, W, 1316066, c+128)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = W
	goto c
g:
	F = l
	goto p
q:
	O = 4
	goto r
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if n != 0 {
		goto v
	}
	Fn58989(m, 206589, 518332, 10750)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto f
t:
	a1 = *I(p.Add(a, v(u(l0))+508))
	Y = 159
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = l1
	Fn25222(m, a1, 1, Y, 51199, c+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = Y
	goto c
u:
	aV = *I(p.Add(a, v(u(V))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = aV
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = c + 144
	X = 180
	Fn25222(m, T, 1, X, 466585, c+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, v(u(l0))+504))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 8, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 12, 4)))
	*I(p.Add(a, v(u(c))+96)) = aZ
	Fn52178(m, 1712, 0, c+96)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = X
	goto c
v:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if a4 != 0 {
		goto w
	}
	Fn58989(m, 206553, 518332, 10751)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
w:
	o = *I(p.Add(a, v(u(d))+8))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 33, 1))))
	if a6&8 == 0 {
		goto x
	}
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 212, 4)))
	if aa == 0 {
		goto d
	}
	if P&8 == 0 {
		goto d
	}
	ab = i(*H(p.Add(a, base.MemoryEA(m, v(u(aa)), 104, 2))))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 340, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8+i(u(ab)>>3))), 0, 1))))
	if i(1)<<(uint(ab&7)%32)&a9 == 0 {
		goto d
	}
	ba = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 198, 1))) = b(ba)
d:
	ai = 0
	Fn52891(m, l0, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = ai
	goto c
x:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	ac = 10
	ad = 1023
	ae = i(u(bb)>>(uint(ac)%32)) & ad
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(ae)
	*H(p.Add(a, v(u(n))+2)) = h(ae)
	bc = *I(p.Add(a, v(u(o))+40))
	Fn53946(m, n, o, i(u(bc)>>(uint(ac)%32))&ad)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(d))+88))
	t = *I(p.Add(a, v(u(d))+8))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	af = 10
	ag = 1023
	ah = i(u(be)>>(uint(af)%32)) & ag
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 2))) = h(ah)
	*H(p.Add(a, v(u(s))+2)) = h(ah)
	bf = *I(p.Add(a, v(u(t))+40))
	Fn53946(m, s, t, i(u(bf)>>(uint(af)%32))&ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	w = 0
	x = *I(p.Add(a, v(u(l0))+504))
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if bh&8 == w {
		y = w
		goto h
	}
	bi = *I(p.Add(a, v(u(l0))+8))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 212, 4)))
	if bj == 0 {
		y = w
		goto h
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 197, 1))))
	y = bk
h:
	bl = y & 1
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 198, 1))) = b(bl)
	goto d
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, c, W, X, A, Y, Z, g, aa, C, h, e, ab, ac, ad, l i
	var ae, af, ag, D, E, ah, ai, d, aj, ak, al, am, an, F, ao, x i
	var ap, aq, G, ar, as, at, au, n, av, aw, ax, ay, az, H, K, aA i
	var L, aB, aC, aD, aE, aF, aG, aH, f, aI, aJ, aK, aL, aM, o, aN i
	var aO, aP, aQ, aR, aS, N, y, z, O, aT, aU, q, P, aV, aW, aX i
	var aY, aZ, a0, a1, a2, r, Q, a3, a4, a5, a6, a7, a8, a9, ba, R i
	var bb, bc, bd, s, be, bf, bg, bh, bi, bj, S, bk, bl, t, T, bm i
	var bn, bo, bp, bq, br, bs, w i
	var bt, bu, bv, bw, bx j
	_, _, _, _, _, _ = aR, aX, aZ, a1, bi, bk
	V = m.G0
	c = V - 592
	m.G0 = c
	W = Fn52861(m, c+80, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		w = 207
		goto d
	}
	A = Fn52798(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	g = Fn52869(m, Z, c+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if g == 0 {
		goto l
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 4)))
	if C == 0 {
		goto i
	}
	h = C
m:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 380, 4)))
	if e == 0 {
		goto n
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1112, 4)))
	if ab != 12231 {
		goto o
	}
	Fn57561(m, e+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
o:
	ad = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1145, 1))) = b(ad)
	*J(p.Add(a, u(e))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 384, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1112, 4)))
	if ae != 12231 {
		goto p
	}
	Fn57561(m, l+8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
p:
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1145, 1))) = b(ag)
	*J(p.Add(a, u(l))) = 0
n:
	D = *I(p.Add(a, v(u(h))+348))
	if D != 0 {
		h = D
		goto m
	}
i:
	d = Fn52812(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	Fn52818(m, d, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	al = Fn9478(m, l1)
	a = m.M
	if u(al) < 1000 {
		goto q
	}
	Fn58989(m, 1081370, 518332, 14526)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 592
	return w
b:
	return 0
l:
	E = 165
	ah = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ah != 0 {
		w = E
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	if 4 < u(ai) {
		w = E
		goto d
	}
	goto i
s:
	Fn52819(m, d)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto t
	}
	w = bm
	goto d
a:
	bo = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto u
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto b
q:
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 428, 4)))
	if u(an) < 2 {
		goto j
	}
	if F != 0 {
		goto j
	}
	Fn58989(m, 1083563, 518332, 14531)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
j:
	*I(p.Add(a, v(u(d))+428)) = F + 1
	x = 0
	if l2 == x {
		r = x
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+-48)), 0, 4)))
	G = l2 + aq
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, G)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		r = x
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	base.MemoryFill(m, c+32, i(0), i(40))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 184, 4)))
	*I(p.Add(a, v(u(n))+184)) = c + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = av
	aw = *I(p.Add(a, u(l2)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 232, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		goto v
	}
	H = 0
w:
	K = Fn54106(m, l0, n, l2, H, c+80, c+76, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if K != 0 {
		goto k
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if L == 0 {
		goto k
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 62, 1))))
	if aB&16 == 0 {
		goto f
	}
	aC = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 232, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	if aE == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+24)) = 14552
	*I(p.Add(a, v(u(c))+20)) = 518332
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	bt = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = bt
	Fn52839(m, aG, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(c))+76))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 62, 1))))
	if aI&16 == 0 {
		goto x
	}
	Fn53913(m, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	aK = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(aK)
	aL = *I(p.Add(a, v(u(f))+60))
	*I(p.Add(a, v(u(f))+60)) = aL | 2097152
x:
	aM = 0
	o = *I(p.Add(a, k[21]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aM))
	aN = base.AtomicLoad32_8u(m, o, i(28))
	if aN != 1 {
		goto f
	}
	aO = 0
	base.AtomicStore32_8(m, o, i(28), aO)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Fn57688(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aS + 1
f:
	N = 0
	y = *I(p.Add(a, v(u(c))+76))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	if z == N {
		q = N
		goto g
	}
	O = 0
	if u(z+51200015) < 399999 {
		q = O
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if z == aT {
		q = O
		goto g
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 1))))
	q = base.B2i32(aU&128 == 0)
g:
	P = 0
	Fn53890(m, y, P, P)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	a1 = Fn46843(m, c+28)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	r = q
e:
	Q = Fn58115(m, c+80, d, 1, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if Q != 10 {
		t = Q
		goto h
	}
	if g == 0 {
		goto y
	}
	a4 = *I(p.Add(a, u(A)))
	Fn52962(m, a4, c+80)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
y:
	if r != 0 {
		goto z
	}
	t = 10
h:
	T = 0
	bm = Fn52799(m, t, T, T)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto s
k:
	aZ = Fn46843(m, c+28)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if K != 4 {
		r = 0
		goto e
	}
	t = 11
	goto h
c:
	aW = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn46843(m, c+28)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto a
v:
	H = l2
	goto w
z:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 304, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 100, 4)))
	bv = m.T0[bc].(func(*base.Module, i) j)(m, R+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = s
	base.MemoryFill(m, c+32, i(0), i(40))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = be
	*I(p.Add(a, v(u(s))+184)) = c + 28
	bf = Fn54174(m, s, bv)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto A
	}
	if bf != 0 {
		goto B
	}
	S = 10
C:
	bk = Fn46843(m, c+28)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = S
	goto h
A:
	bh = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn46843(m, c+28)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
B:
	S = 11
	goto C
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn52991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, b, l, z, f, X, Y, Z, aa, ab, A, ac, ad, ae, af, ag i
	var B, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, C, as, at, au i
	var av, aw, ax, ay, az, D, aA, aB, n, aC, E, F, c, G, aD, aE i
	var aF, aG, o, aH, aI, aJ, aK, aL, aM, aN, aO, aP, H, g, aQ, K i
	var L, aR, aS, q, aT, N, O, d, P, r, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, e, a4, s, a5, a6, Q, a7, a8, a9, ba, bb, bc i
	var bd, t, be, bf, bg, R, bh, bi, bj, bk, bl, bm, bn, w, bo, bp i
	var bq, br, bs, bt, bu, bv, x, bw, bx, by, bz, bA, bB, bC, bD, y i
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, T, h, bN, U, V i
	var bO, bP, bQ, bR, bS, bT j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = Z, aq, aJ, aQ, a0, a6, a7, bf, bh, bp, bx, bG, bN
	W = m.G0
	b = W - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 14845628, 4))) = 4
	*I(p.Add(a, base.MemoryEA(m, 0, 18403176, 4))) = l
	*I(p.Add(a, k[23])) = l
	z = 18406844
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if f == l {
		goto d
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn18597(m, z, X)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn18597(m, z, Y)
	a = m.M
	Fn9018(m, f, 24)
	a = m.M
d:
	Z = 0
	*I(p.Add(a, k[24])) = 18406848
	*J(p.Add(a, base.MemoryEA(m, 0, 18406848, 8))) = 0
c:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-148)), 0, 4)))
	A = l1 + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 112, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 32, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 92, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, B+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto e
	}
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 196, 4)))
	an = m.T0[am].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn54136(m, an, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18403172, 4)))
	C = ar + 1
	*I(p.Add(a, k[23])) = C
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 212, 4)))
	m.T0[at].(func(*base.Module, i, j))(m, l1, base.I64_extend_i32_u(C))
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(l1)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 152, 4)))
	m.T0[aw].(func(*base.Module, i, j))(m, l1, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+-148)), 0, 4)))
	D = l1 + az
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 116, 4)))
	n = m.T0[aB].(func(*base.Module, i) i)(m, D)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if E == F {
		goto f
	}
	c = E
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 280, 4)))
	aF = m.T0[aE].(func(*base.Module, i) i)(m, G+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	o = Fn11138(m, b+4, 456402)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = *I(p.Add(a, k[23]))
	aJ = Fn46345(m, aF, o, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto h
	}
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aO {
		goto i
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aP)
	a = m.M
i:
	H = c + 4
	g = *I(p.Add(a, v(u(n))+4))
	aQ = base.B2i32(c == g)
	if c == g {
		goto j
	}
	K = H
k:
	if c == g {
		goto l
	}
	L = H
m:
	if L != F {
		c = K
		goto g
	}
f:
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 308, 4)))
	q = m.T0[aS].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if N == O {
		goto n
	}
	d = N
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	r = P + 32
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 32, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 104, 4)))
	m.T0[aV].(func(*base.Module, i, j))(m, r, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, k[25]))
	aY = Fn52992(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto p
	}
	a0 = 0
	a1 = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = a1 + 1
p:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 88, 4)))
	e = m.T0[a3].(func(*base.Module, i) i)(m, r)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	s = Fn11138(m, b+4, 71126)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 0
	Q = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = Q + 1
	a7 = Fn46345(m, e, s, Q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto q
	}
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bc {
		goto r
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bd)
	a = m.M
r:
	t = Fn11138(m, b+4, 459957)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18403176, 4)))
	R = bg + 1
	*I(p.Add(a, k[26])) = R
	bh = Fn46345(m, e, t, R)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto s
	}
	bm = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bm {
		goto t
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, bn)
	a = m.M
t:
	w = Fn11138(m, b+4, 454064)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn27152(m, e, w, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto u
	}
	bu = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bu {
		goto v
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, bv)
	a = m.M
v:
	x = Fn11138(m, b+4, 456897)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn46345(m, e, x, -2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto w
	}
	bC = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bC {
		goto x
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bD)
	a = m.M
x:
	y = Fn11138(m, b+4, 456402)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, k[23]))
	bG = Fn46345(m, e, y, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto y
	}
	bL = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bL {
		goto z
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bM)
	a = m.M
z:
	T = d + 4
	h = *I(p.Add(a, v(u(q))+4))
	bN = base.B2i32(d == h)
	if d == h {
		goto A
	}
	U = T
B:
	if d == h {
		goto C
	}
	V = T
D:
	if V != O {
		d = U
		goto o
	}
n:
	m.G0 = b + 16
	return 0
a:
	return 0
h:
	aL = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < aM {
		goto E
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aN)
	a = m.M
E:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
b:
	goto a
j:
	K = c
	goto k
l:
	L = g
	goto m
q:
	a9 = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < ba {
		goto F
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, bb)
	a = m.M
F:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
s:
	bj = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bk {
		goto G
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, bl)
	a = m.M
G:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto a
u:
	br = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bs = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bs {
		goto H
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, bt)
	a = m.M
H:
	{
		m.ExcTag = u(br)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
w:
	bz = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bA {
		goto I
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bB)
	a = m.M
I:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto a
y:
	bI = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bJ {
		goto J
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bK)
	a = m.M
J:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
A:
	U = d
	goto B
C:
	V = h
	goto D
}
func Fn54640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, ad, ae, af, D, ag, ah, ai, aj, ak, E, al, am, an, ao, ap i
	var F, aq, ar, as, at, au, G, av, aw, ax, ay, az, J, aA, aB, K i
	var j, L, aC, aD, aE, l, aF, aG, N, O, d, P, n, o, q, Q i
	var e, R, r, s, k, T, U, V, f, W, t, w, X, Y, g, Z i
	var x, y, aa, aH, aI, aJ, z, aK, aL, aM, aN, aO, ab, aP, aQ, A i
	var aR, aS, aT, aU, aV, aW, aX, C, aY, aZ, ac i
	if l1 == l2 {
		ac = l1
		goto c
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if 109 < c {
		goto k
	}
	switch c + -99 {
	case 0:
		goto l
	case 1, 2:
		goto d
	case 3:
		goto m
	default:
	}
	if c == 48 {
		goto n
	}
	if c == 95 {
		goto a
	}
d:
	A = base.I32_extend8_s(c)
	if A < 0 {
		goto e
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS+c<<2)), 0, 1))))
	if aT&96 == 0 {
		goto e
	}
a:
	Fn17824(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return ac
e:
	if l3 == 0 {
		goto o
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aV {
		goto p
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aW = *I(p.Add(a, u(l3)))
	C = aW
q:
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))) = b(aY)
	*B(p.Add(a, u(C))) = b(A)
r:
	ac = l1 + 1
	goto c
n:
	if l3 == 0 {
		goto s
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aM {
		goto t
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aN = *I(p.Add(a, u(l3)))
	ab = aN
u:
	aP = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))) = h(aP)
v:
	return l1 + 1
f:
	U = k + 1
	if U == l2 {
		goto a
	}
	V = 65488
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if f&248 == 48 {
		t = f
		w = V
		goto g
	}
	if f&254 == 56 {
		t = f
		w = V
		goto g
	}
	W = f | 32
	if 6 <= u((W+-97)&255) {
		goto a
	}
	t = W
	w = 65449
g:
	X = k + 2
	if X == l2 {
		goto a
	}
	Y = 65488
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if g&248 == 48 {
		x = g
		y = Y
		goto h
	}
	if g&254 == 56 {
		x = g
		y = Y
		goto h
	}
	Z = g | 32
	if 6 <= u((Z+-97)&255) {
		goto a
	}
	x = Z
	y = 65449
h:
	aa = (T+t+w)<<4 + x + y
	if l3 == 0 {
		goto w
	}
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aH {
		goto x
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aI = *I(p.Add(a, u(l3)))
	z = aI
y:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 1))) = b(aK)
	*B(p.Add(a, u(z))) = b(aa)
z:
	return k + 3
A:
	N = l1 + 1
	if N == l2 {
		goto a
	}
	O = 65488
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if d&248 == 48 {
		n = d
		o = O
		goto i
	}
	if d&254 == 56 {
		n = d
		o = O
		goto i
	}
	P = d | 32
	if 6 <= u((P+-97)&255) {
		goto a
	}
	n = P
	o = 65449
i:
	q = l1 + 2
	if q == l2 {
		goto a
	}
	Q = 65488
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if e&248 == 48 {
		r = e
		s = Q
		goto j
	}
	if e&254 == 56 {
		r = e
		s = Q
		goto j
	}
	R = e | 32
	if 6 <= u((R+-97)&255) {
		goto a
	}
	r = R
	s = 65449
j:
	k = q
	T = (s+r)<<4 + (o+n)<<8
	goto f
l:
	K = l1 + 1
	if K == l2 {
		goto a
	}
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if j < 65 {
		goto a
	}
	if u(j) < 91 {
		goto B
	}
	if 25 < u((j+-97)&255) {
		goto a
	}
B:
	L = j & 31
	if l3 == 0 {
		goto C
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < aC {
		goto D
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aD = *I(p.Add(a, u(l3)))
	l = aD
E:
	aF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))) = b(aF)
	*B(p.Add(a, u(l))) = b(L)
F:
	return l1 + 2
G:
	if l3 == 0 {
		goto H
	}
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ax {
		goto I
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ay = *I(p.Add(a, u(l3)))
	J = ay
J:
	aA = 11
	*H(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 2))) = h(aA)
K:
	return l1 + 1
L:
	if l3 == 0 {
		goto M
	}
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < as {
		goto N
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	at = *I(p.Add(a, u(l3)))
	G = at
O:
	av = 9
	*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))) = h(av)
P:
	return l1 + 1
Q:
	if l3 == 0 {
		goto R
	}
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < an {
		goto S
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ao = *I(p.Add(a, u(l3)))
	F = ao
T:
	aq = 13
	*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))) = h(aq)
U:
	return l1 + 1
V:
	if l3 == 0 {
		goto W
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ai {
		goto X
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	aj = *I(p.Add(a, u(l3)))
	E = aj
Y:
	al = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))) = h(al)
Z:
	return l1 + 1
m:
	if l3 == 0 {
		goto aa
	}
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	if -1 < ad {
		goto ab
	}
	*I(p.Add(a, v(u(l3))+4)) = 1
	ae = *I(p.Add(a, u(l3)))
	D = ae
ac:
	ag = 12
	*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))) = h(ag)
ad:
	return l1 + 1
k:
	switch c + -110 {
	case 0:
		goto V
	default:
		goto d
	case 4:
		goto Q
	case 6:
		goto L
	case 7:
		goto A
	case 8:
		goto G
	case 10:
		k = l1
		T = 0
		goto f
	}
aa:
	Fn17829(m, l0, 12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto ad
ab:
	af = 1
	*B(p.Add(a, v(u(l3))+11)) = b(af)
	D = l3
	goto ac
b:
	return 0
W:
	Fn17829(m, l0, 10)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	goto Z
X:
	ak = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ak)
	E = l3
	goto Y
R:
	Fn17829(m, l0, 13)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto U
S:
	ap = 1
	*B(p.Add(a, v(u(l3))+11)) = b(ap)
	F = l3
	goto T
M:
	Fn17829(m, l0, 9)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto P
N:
	au = 1
	*B(p.Add(a, v(u(l3))+11)) = b(au)
	G = l3
	goto O
H:
	Fn17829(m, l0, 11)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto K
I:
	az = 1
	*B(p.Add(a, v(u(l3))+11)) = b(az)
	J = l3
	goto J
C:
	Fn17829(m, l0, L)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto F
D:
	aE = 1
	*B(p.Add(a, v(u(l3))+11)) = b(aE)
	l = l3
	goto E
w:
	Fn17829(m, l0, base.I32_extend8_s(aa))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	goto z
x:
	aJ = 1
	*B(p.Add(a, v(u(l3))+11)) = b(aJ)
	z = l3
	goto y
s:
	Fn17829(m, l0, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	goto v
t:
	aO = 1
	*B(p.Add(a, v(u(l3))+11)) = b(aO)
	ab = l3
	goto u
o:
	Fn17829(m, l0, A)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto r
p:
	aX = 1
	*B(p.Add(a, v(u(l3))+11)) = b(aX)
	C = l3
	goto q
}
func Fn54870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, c, at, r, au, av, aw, ax, f, ay, az, aA, K, L, N, s i
	var n, aB, aC, aD, o, O, t, aE, aF, aG, P, w, aH, aI, aJ, x i
	var aK, Q, aL, aM, aN, C, aO, aP, aQ, R, aR, aS, aT, aU, aV, aW i
	var aX, aY, q, y, S, T, U, V, aZ, W, X, Y, Z, a0, aa, D i
	var ab, a1, z, ac, ad, ae, A, a2, af, a3, a4, a5, e, a6, a7, a8 i
	var ag, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, ah, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, E, bv, bw, bx, by, bz, bA, bB i
	var ai i
	var g, F, aj, l, G, d, ak, al, am, an, ao, ap, aq, bC, bD, ar j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aI, aL, aP, aS, aU, aX, a3, a7, ba, bc, bf, bh, bk, bm, bp
	_, _ = bt, bA
	as = m.G0
	c = as - 496
	m.G0 = c
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if at == -1 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4))) = l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(c))+488)) = r
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 168, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	f = Fn54588(m, ax, c+488)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *I(p.Add(a, k[27]))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 168, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	if L == N {
		goto j
	}
	s = au
	n = L
	g = 0
k:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if r != aB {
		o = s
		l = g
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(n+4)), 0, 4)))
	if l1 != aC {
		o = s
		l = g
		goto f
	}
	F = *J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	aD = base.B2i32(v(g) < v(F))
	if v(g) < v(F) {
		goto l
	}
	aj = g
m:
	o = aD | s
	l = aj
f:
	O = n + 16
	if O != N {
		s = o
		n = O
		g = l
		goto k
	}
	if f != 0 {
		P = o
		G = l
		goto g
	}
	if o&1 == 0 {
		goto d
	}
	if l == 0 {
		goto d
	}
	if l == 9223372036854775807 {
		goto d
	}
	*I(p.Add(a, v(u(c))+176)) = r
	*I(p.Add(a, v(u(c))+168)) = l1
	t = Fn54590(m, c+328, 1, 14048, l0+56, c+176, c+168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 156, 4))) = 883
	*I(p.Add(a, v(u(t))+152)) = 515053
	*I(p.Add(a, u(t))) = 11200404
	aF = Fn59017(m, t)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = c + 496
	return ai
n:
	bA = Fn59015(m, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ai = 39
	goto h
o:
	bt = Fn59015(m, A)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	E = 0
	*I(p.Add(a, v(u(c))+212)) = E
	ar = 0
	*J(p.Add(a, v(u(c))+204)) = ar
	*I(p.Add(a, v(u(c))+188)) = E
	*B(p.Add(a, v(u(c))+184)) = b(E)
	*J(p.Add(a, v(u(c))+176)) = 2207613190656
	bv = *I(p.Add(a, v(u(l0))+56))
	bw = *I(p.Add(a, v(u(l0))+8))
	bx = *I(p.Add(a, u(q)))
	by = Fn57613(m, c+176, bv, bw, f, ar, bx&131071)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ai = by
	goto h
i:
	Fn58989(m, 1467718, 515053, 867)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	q = c + 168
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f+54)), 0, 4)))
	S = 24
	T = 65280
	U = 8
	V = y<<(uint(S)%32) | y&T<<(uint(U)%32) | (i(u(y)>>(uint(U)%32))&T | i(u(y)>>(uint(S)%32)))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	W = i(u(V)>>6) & 15
	if W != 0 {
		goto p
	}
	X = 16384
q:
	Y = X & 130560
	Z = aZ<<16&-131072 | Y
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aa = i(u(V)>>1) & 15
	if aa != 0 {
		goto r
	}
	D = Z & 16645632
	ab = Y
s:
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 2))) = h(D)
	a1 = i(u(D) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))) = b(a1)
	*I(p.Add(a, u(q))) = ab | a0&-131072
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ac = 24
	ad = 65280
	ae = 8
	if z<<(uint(ac)%32)|z&ad<<(uint(ae)%32)|(i(u(z)>>(uint(ae)%32))&ad|i(u(z)>>(uint(ac)%32))) != l1 {
		goto t
	}
	A = Fn52838(m, c+176, 3, 12238)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 11150376
	af = A + 4
	a3 = Fn9639(m, af, 1525635, 15)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+4)) = l1
	a5 = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, u(c))) = a5
	e = Fn59032(m, af, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = Fn9639(m, e, 1497247, 14)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	a9 = Fn9478(m, ag)
	a = m.M
	ba = Fn9639(m, e, ag, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = Fn9639(m, e, 1519949, 39)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *I(p.Add(a, u(q)))
	bf = Fn8123(m, e, be&131071)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = Fn9639(m, e, 1497348, 18)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(l0))+56))
	bj = Fn9478(m, ah)
	a = m.M
	bk = Fn9639(m, e, ah, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = Fn9639(m, e, 1498852, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	goto o
d:
	x = Fn52838(m, c+176, 1, 12237)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	Q = x + 4
	aL = Fn9639(m, Q, 1525897, 15)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+172)) = l1
	aN = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, v(u(c))+168)) = aN
	C = Fn59032(m, Q, c+168)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = Fn9639(m, C, 1497247, 14)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	aR = Fn9478(m, R)
	a = m.M
	aS = Fn9639(m, C, R, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = Fn9639(m, C, 1192288, 47)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	goto n
g:
	if P&1 == 0 {
		goto e
	}
	if G == 9223372036854775807 {
		goto e
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	ak = 56
	al = 65280
	am = 40
	an = 16711680
	ao = 24
	ap = 4278190080
	aq = 8
	if v(G) <= v(d<<(uint(ak)%64)|d&al<<(uint(am)%64)|(d&an<<(uint(ao)%64)|d&ap<<(uint(aq)%64))|(j(v(d)>>(uint(aq)%64))&ap|j(v(d)>>(uint(ao)%64))&an|(j(v(d)>>(uint(am)%64))&al|j(v(d)>>(uint(ak)%64))))) {
		goto e
	}
	*I(p.Add(a, v(u(c))+176)) = r
	*I(p.Add(a, v(u(c))+168)) = l1
	w = Fn54590(m, c+8, 1, 14048, l0+56, c+176, c+168)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 156, 4))) = 897
	*I(p.Add(a, v(u(w))+152)) = 515053
	*I(p.Add(a, u(w))) = 11200404
	aI = Fn59017(m, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if f == 0 {
		goto d
	}
	P = 0
	G = 0
	goto g
l:
	aj = F
	goto m
c:
	aW = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aX = Fn59015(m, x)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	{
		m.ExcTag = u(aW)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
p:
	X = i(512) << (uint(W) % 32)
	goto q
r:
	D = Z | 131072
	ab = i(512) << (uint(aa) % 32) & 130048
	goto s
t:
	Fn58989(m, 254540, 515053, 905)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bo = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn59015(m, A)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
}
func Fn56207(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, b, at, au, av, aw, n, ax, ay, az, aA, aB, aC, E, aD, e i
	var aE, aF, aG, F, aH, aI, aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR i
	var aS, G, aT, aU, s, aV, H, J, c, K, t, aW, aX, aY, aZ, a0 i
	var a1, L, a2, f, a3, a4, a5, N, a6, a7, a8, a9, O, o, ba, P i
	var Q, bb, bc, g, bd, be, R, bf, h, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, k, bu, bv, T, bw, bx, by, bz, bA i
	var bB, bC, bD, U, V, W, X, l, Y, bE, Z, bF, aa, w, x, ab i
	var bG, ac, ad, y, bH, bI, ae, bJ, bK, z, bL, af, ag, d, bM, ah i
	var A, ai, aj, bN, bO, ak, bP, bQ, B, bR, bS, bT, al, bU, bV, bW i
	var bX, am, q, bY, an, ao, ap, bZ, b0, b1, C, D, aq, ar i
	var b2, b3, b4, b5 j
	_, _, _ = ba, bx, bY
	as = m.G0
	b = as - 16
	m.G0 = b
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 132, 4)))
	av = m.T0[au].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto c
	}
	n = 0
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 132, 4)))
	az = m.T0[ay].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		r = n
		goto d
	}
	aB = *I(p.Add(a, u(l1)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 192, 4)))
	E = m.T0[aC].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto e
	}
	e = Fn11138(m, b+4, 307376)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 40, 4)))
	F = m.T0[aG].(func(*base.Module, i, i) i)(m, E, e)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto k
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aL {
		r = F
		goto d
	}
	aM = *I(p.Add(a, u(e)))
	Fn9058(m, aM)
	a = m.M
	r = F
d:
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 132, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		g = n
		goto b
	}
	aR = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR+-148)), 0, 4)))
	G = l1 + aS
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 112, 4)))
	s = m.T0[aU].(func(*base.Module, i) i)(m, G)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if H == J {
		g = n
		goto b
	}
	c = H
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = K + 32
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 32, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 200, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto m
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 276, 4)))
	L = m.T0[a1].(func(*base.Module, i) i)(m, t)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto f
	}
	f = Fn11138(m, b+4, 124234)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto f
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 40, 4)))
	N = m.T0[a5].(func(*base.Module, i, i) i)(m, L, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto n
	}
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bb {
		g = N
		goto b
	}
	bc = *I(p.Add(a, u(f)))
	Fn9058(m, bc)
	a = m.M
	g = N
b:
	if r|g != 1 {
		goto c
	}
	bd = *I(p.Add(a, u(l1)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 192, 4)))
	R = m.T0[be].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto g
	}
	h = Fn11138(m, b+4, 307376)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto g
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 40, 4)))
	bj = m.T0[bi].(func(*base.Module, i, i) i)(m, R, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto o
	}
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bo {
		goto p
	}
	bp = *I(p.Add(a, u(h)))
	Fn9058(m, bp)
	a = m.M
p:
	if bj == 0 {
		goto h
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 196, 4)))
	bs = m.T0[br].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto i
	}
	k = Fn11138(m, b+4, 307376)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if bv&32768 != 0 {
		goto q
	}
	T = -3
r:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	bx = Fn46384(m, bs, k, (T+i(u(bw)>>20)&1023)&65535)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto s
	}
	bC = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bC {
		goto h
	}
	bD = *I(p.Add(a, u(k)))
	Fn9058(m, bD)
	a = m.M
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if U&32768 != 0 {
		goto t
	}
	V = -3
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if V == 0-i(u(W)>>10)&1023 {
		goto c
	}
	X = W
	l = 0
	Y = U
v:
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	Z = bE + l*24
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if bF == 0 {
		C = X
		D = Y
		goto w
	}
	aa = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if w == aa {
		y = aa
		goto j
	}
	if l != 0 {
		goto x
	}
	y = w
j:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH+-148)), 0, 4)))
	ae = l2 + bI
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 112, 4)))
	z = m.T0[bK].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if af == ag {
		goto y
	}
	d = af
z:
	bM = 0
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = A + 32
	if A != 0 {
		goto A
	}
	aj = bM
B:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN+-48)), 0, 4)))
	ak = aj + bO
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 20, 4)))
	B = m.T0[bQ].(func(*base.Module, i) i)(m, ak)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(B)), 11, 1))))
	if bT < 0 {
		goto C
	}
	al = B
D:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 112, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 32, 4)))
	bW = m.T0[bV].(func(*base.Module, i, i, i) i)(m, ah, al, y)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		ap = ai
		goto E
	}
	am = d + 4
	q = *I(p.Add(a, v(u(z))+4))
	bY = base.B2i32(d == q)
	if d == q {
		goto F
	}
	an = am
G:
	if d == q {
		goto H
	}
	ao = am
I:
	if ao != ag {
		d = an
		goto z
	}
y:
	ap = 0
E:
	Fn54155(m, Z, ap)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *I(p.Add(a, v(u(l0))+48))
	b1 = *I(p.Add(a, v(u(l0))+52))
	C = b1
	D = b0
w:
	aq = l + 1
	if D&32768 != 0 {
		goto J
	}
	ar = 65533
K:
	if u(aq) < u((ar+i(u(C)>>10)&1023)&65535) {
		X = C
		l = aq
		Y = D
		goto v
	}
c:
	m.G0 = b + 16
	return
a:
	return
k:
	aI = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aJ {
		goto L
	}
	aK = *I(p.Add(a, u(e)))
	Fn9058(m, aK)
	a = m.M
L:
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
e:
	goto a
m:
	O = c + 4
	o = *I(p.Add(a, v(u(s))+4))
	ba = base.B2i32(c == o)
	if c == o {
		goto M
	}
	P = O
N:
	if c == o {
		goto O
	}
	Q = O
P:
	if Q != J {
		c = P
		goto l
	}
	g = n
	goto b
n:
	a7 = i(m.ExcTag)
	b3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a8 {
		goto Q
	}
	a9 = *I(p.Add(a, u(f)))
	Fn9058(m, a9)
	a = m.M
Q:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(b3)
		m.ExcPending = 1
	}
	goto a
f:
	goto a
M:
	P = c
	goto N
O:
	Q = o
	goto P
o:
	bl = i(m.ExcTag)
	b4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bm {
		goto R
	}
	bn = *I(p.Add(a, u(h)))
	Fn9058(m, bn)
	a = m.M
R:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(b4)
		m.ExcPending = 1
	}
	goto a
g:
	goto a
s:
	bz = i(m.ExcTag)
	b5 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bA {
		goto S
	}
	bB = *I(p.Add(a, u(k)))
	Fn9058(m, bB)
	a = m.M
S:
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(b5)
		m.ExcPending = 1
	}
	goto a
i:
	goto a
q:
	T = -2
	goto r
t:
	V = -2
	goto u
x:
	x = w
	ab = l
T:
	bG = Fn9478(m, x)
	a = m.M
	ac = x + bG + 1
	ad = ab + -1
	if ad != 0 {
		x = ac
		ab = ad
		goto T
	}
	y = ac
	goto j
A:
	aj = ai
	goto B
C:
	al = bS
	goto D
F:
	an = d
	goto G
H:
	ao = q
	goto I
J:
	ar = 65534
	goto K
}
func Fn56988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, c, h, ae, af, ag, d, ah, F, o, G, ai, aj, H, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, K i
	var aB, aC, aD, t, L, l, aE, aF, aG, N, e, aH, aI, f, w, aJ i
	var x, aK, O, P, aL, q, Q, aM, aN, r, aO, y, aP, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, a5, a6, S i
	var a7, a8, n, a9, ba, z, bb, A, bc, T, W, bd, s, X, be, Y i
	var bf, bg, Z, bh, bi, bj, bk, C, bl, D, bm, bn, E, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, g i
	var bG, bH, bI, bJ, aa, bK, bL, ab, ac, bM, bN j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap, aw, aP, aR, aT, aW, aY, a1, a4, a9, bh, bu, bz, bB
	ad = m.G0
	c = ad - 208
	m.G0 = c
	h = 10
	if l0&2 != 0 {
		g = h
		goto c
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if ae&1 != 0 {
		g = h
		goto c
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 49, 1))))
	if af&1 != 0 {
		g = h
		goto c
	}
	if l0 != 0 {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = 155
	*I(p.Add(a, v(u(c))+56)) = 500476
	bG = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+24)) = bG
	Fn52839(m, d, c+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto r
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 4)))
	if F == 0 {
		goto l
	}
	o = F
s:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 4)))
	if G&240 != 16 {
		goto l
	}
	ai = *I(p.Add(a, v(u(o))+20))
	if l1 != ai {
		goto t
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(G&15*5+l2)), 11176416, 1))))
	if aj != 0 {
		goto u
	}
t:
	H = *I(p.Add(a, v(u(o))+8))
	if H != 0 {
		o = H
		goto s
	}
l:
	ak = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, d, i(28))
	if al != 1 {
		goto v
	}
	am = 0
	base.AtomicStore32_8(m, d, i(28), am)
	an = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aq + 1
v:
	switch l2 + -1 {
	case 0, 2:
		goto w
	default:
	}
e:
	*I(p.Add(a, v(u(c))+44)) = 3615
	*I(p.Add(a, v(u(c))+40)) = 512797
	bH = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = bH
	K = Fn56888(m, c+48, c+16, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if 1 < u(l2) {
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 364, 4)))
	if aC != 0 {
		goto f
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 368, 4)))
	if aD != 0 {
		goto f
	}
	e = 0
g:
	*I(p.Add(a, v(u(c))+36)) = 3622
	*I(p.Add(a, v(u(c))+32)) = 512797
	bI = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+8)) = bI
	Fn52839(m, d, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	aI = *I(p.Add(a, v(u(l3))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	w = *I(p.Add(a, v(u(l3))+44))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
	if aJ != 2 {
		goto y
	}
	q = 5
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4))) = q
	Q = 1
z:
	if Q == 0 {
		goto A
	}
	Fn58989(m, 0, 512797, 3468)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 208
	return g
m:
	bB = Fn56864(m, K+4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *I(p.Add(a, k[28]))
	Fn56866(m, bD+64)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto C
	}
	g = E
	goto c
D:
	bz = 0
	bA = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = bA + 1
	goto m
a:
	bt = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bu = Fn56864(m, K+4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	bw = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	Fn56866(m, bw+64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto E
	}
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
b:
	return 0
i:
	bo = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(bo))
	bp = base.AtomicLoad32_8u(m, d, i(28))
	if bp != 1 {
		goto m
	}
	bq = 0
	base.AtomicStore32_8(m, d, i(28), bq)
	br = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto D
n:
	a6 = *I(p.Add(a, v(u(f))+36))
	if -1 < a6 {
		goto F
	}
	E = 17
	goto i
G:
	a1 = Fn59015(m, r)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	R = Fn52838(m, c+56, 1, 15117)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 11150416
	a4 = Fn59015(m, R)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto n
q:
	Fn58989(m, 1085184, 512797, 3568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto b
w:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 1))))
	if ay != 0 {
		goto e
	}
	az = *I(p.Add(a, v(u(d))+384))
	if az != 0 {
		goto e
	}
	Fn58919(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto e
u:
	ar = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(ar))
	as = base.AtomicLoad32_8u(m, d, i(28))
	if as != 1 {
		g = h
		goto c
	}
	at = 0
	base.AtomicStore32_8(m, d, i(28), at)
	au = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = ax + 1
	g = h
	goto c
f:
	t = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 348, 4)))
	if L == t {
		e = t
		goto g
	}
	l = L
H:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if aE == d {
		goto o
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 48, 4)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aF&15*5+l2)), 11176384, 1))))
	if aG != 0 {
		goto o
	}
	e = l
	goto g
I:
	e = t
	goto g
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 4)))
	if N != 0 {
		l = N
		goto H
	}
	goto I
x:
	aY = Fn56989(m, l1, l2, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	E = 10
	goto i
A:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 232, 4)))
	if 1 < u(aN+-1) {
		goto n
	}
	r = Fn52838(m, c+56, 1, 12467)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150416
	y = r + 4
	aP = Fn9639(m, y, 1525139, 59)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto j
	}
	aR = Fn54262(m, y, l1+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto j
	}
	aT = Fn9639(m, y, 1409169, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto j
	}
	goto G
y:
	x = *I(p.Add(a, v(u(w))+48))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 100, 4)))
	if aK == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(x)), 136, 4))) = l3
		q = 4
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 296, 4)))
	if O == 16 {
		goto J
	}
	if O != 10 {
		q = 2
		goto h
	}
J:
	P = 5
	aL = *I(p.Add(a, v(u(w))+40))
	if aL != P {
		Q = 0
		goto z
	}
	q = P
	goto h
j:
	aV = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aW = Fn59015(m, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
F:
	S = Fn56989(m, l1, l2|256, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*I(p.Add(a, v(u(f))+100)) = 1
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = 0
	aa = 1000000000
	a9 = Fn9115(m, 0, aa, n+8)
	a = m.M
	bK = *J(p.Add(a, v(u(n))+8))
	bL = base.I64_div_u_s(bK, aa)
	m.G0 = n + 16
	ba = 0
	*B(p.Add(a, v(u(f))+124)) = b(ba)
	*J(p.Add(a, v(u(f))+128)) = bL * 1000000
	z = *I(p.Add(a, v(u(l3))+44))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	if bb != 2 {
		goto K
	}
	s = 5
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 48, 4))) = s
	X = 1
L:
	if X != 0 {
		goto M
	}
	Fn58989(m, 473124, 512797, 3497)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto B
M:
	Y = 16
	bf = 0
	bg = i(*B(p.Add(a, k[29])))
	if bg&Y == bf {
		goto p
	}
	Z = 0
	bh = 18428248
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, Z, i(18428248), 8)))))
	ac = ab + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, Z, i(18428248), 8))), v(ac))
	bM = *J(p.Add(a, k[30]))
	if ab < bM {
		goto p
	}
	*J(p.Add(a, k[30])) = ac
p:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, bi, i(112), 4))), u(bj))
	bk = *I(p.Add(a, u(S)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 264, 4)))
	if C == 0 {
		goto d
	}
	bl = *I(p.Add(a, u(e)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 264, 4)))
	if D == 0 {
		goto d
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 6224, 4)))
	if bm != 64 {
		goto d
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 6224, 4)))
	if bn != 64 {
		goto d
	}
	Fn45882(m, C, D)
	a = m.M
d:
	E = Y
	goto i
K:
	A = *I(p.Add(a, v(u(z))+48))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 100, 4)))
	if bc == 1 {
		*I(p.Add(a, base.MemoryEA(m, v(u(A)), 136, 4))) = l3
		s = 4
		goto k
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 296, 4)))
	if T == 16 {
		goto N
	}
	if T != 10 {
		s = 2
		goto k
	}
N:
	W = 5
	bd = *I(p.Add(a, v(u(z))+40))
	if bd != W {
		X = 0
		goto L
	}
	s = W
	goto k
E:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, az, f, V, aA, G, aB, aC, aD, aE, aF, H, aG, C, K, aH i
	var W, aI, q, t, b, w, r, D, aJ, aK, aL, x, X, y, Y, Z i
	var c, aa, o, L, ab, aM, ac, aN, ad, ae, aO, N, af, aP, O, ag i
	var aQ, aR, E, ah, ai, aj, ak, al, aS, aT, P, am, aU, an, aV, z i
	var F, Q, g, h, R, aW, ao, A, S, s, ap, T, aX, aq, aY, ar i
	var as, at, k, l, n, d, e, B, aZ, a0, au, av, aw, a1, a2, ax i
	var a3 i
	var ay, a4, a5 j
	_, _, _ = aE, aJ, a1
	U = 0
	az = m.G0
	f = az - 32
	m.G0 = f
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if U < aA {
		ax = U
		goto e
	}
	ay = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = ay
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = ay
	*I(p.Add(a, v(u(f))+12)) = 11535592
	G = l2 + 2
	Fn60644(m, f+12, G, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	Fn60649(m, f+12, G)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto n
	}
	H = l2 + 1
	if H < l1 {
		goto o
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	C = l1
	K = aG + l1<<2
p:
	if C < 0 {
		goto f
	}
	aH = *I(p.Add(a, v(u(f))+16))
	if aH <= C {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 2147483647
f:
	W = C + 1
	if G != W {
		C = W
		K = K + 4
		goto p
	}
o:
	if l2 < l1 {
		B = 0
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	b = l1
	w = 0
q:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	D = 0
	aJ = base.B2i32(b < D)
	if b < D {
		x = D
		goto h
	}
	if r <= b {
		x = 0
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+b<<3)), 0, 4)))
	x = aL
h:
	X = i(u(x) >> 24)
	y = *I(p.Add(a, v(u(f))+16))
	if b < D {
		goto i
	}
	if y <= b {
		goto i
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t+b<<2)), 0, 4)))
	if Y < w {
		goto r
	}
	Z = w
s:
	c = Z
t:
	switch X {
	case 0, 2, 5, 7, 8, 9, 15, 16, 17, 18, 20, 23, 24, 28, 29, 30, 31, 32, 33, 34, 35, 38, 41, 42, 43, 45, 46, 47, 48, 50, 51, 52, 53, 54, 55:
		d = b
		e = c
		goto a
	case 1:
		goto u
	case 3, 10, 11, 12, 19, 21, 22, 27, 39, 49, 56, 57, 58:
		goto v
	case 4:
		goto w
	case 6:
		goto x
	case 13:
		o = b
		goto j
	default:
	case 25, 26:
		goto y
	case 36:
		goto z
	case 37, 44:
		goto A
	case 40:
		goto B
	}
	Fn9185(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = f + 32
	return ax
c:
	return 0
n:
	aD = i(m.ExcTag)
	a4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	aE = Fn60645(m, f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(a4)
		m.ExcPending = 1
	}
	goto c
g:
	if l2 < -1 {
		goto k
	}
	aZ = *I(p.Add(a, v(u(f))+16))
	if aZ <= H {
		goto k
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(a0+H<<2)), 0, 4)))
	if au < B {
		goto C
	}
	av = B
D:
	aw = av
E:
	a1 = Fn60645(m, f+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	ax = aw
	goto e
F:
	B = e
	goto g
i:
	c = w >> 31 & w
	goto t
r:
	Z = Y
	goto s
a:
	if d < l2 {
		b = d + 1
		w = e
		goto q
	}
	goto F
A:
	if X == 37 {
		goto G
	}
	an = 1
H:
	aV = *I(p.Add(a, v(u(f))+28))
	z = an
	F = b
	Q = b<<3 + 8
	g = r
	h = r
I:
	R = F + 1
	if F < -1 {
		k = z
		l = g
		n = h
		goto b
	}
	if h <= R {
		k = z
		l = g
		n = h
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aW+Q)), 0, 4)))
	A = i(u(ao) >> 24)
	if A == 37 {
		goto J
	}
	S = z
K:
	s = S + base.B2i32(A == 44)
	if A == 6 {
		goto L
	}
	if A == 48 {
		goto M
	}
	if A != 38 {
		k = s
		l = g
		n = h
		goto b
	}
	ap = S + -1
	if ap != 0 {
		k = ap
		l = g
		n = h
		goto b
	}
N:
	d = F + 1
	e = c
	goto a
y:
	ak = 0
	if b < -1 {
		P = ak
		goto l
	}
	al = b + 1
	if r <= al {
		P = ak
		goto l
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+al<<3)), 0, 4)))
	P = aT & 16777215
l:
	if b < -2 {
		goto d
	}
	am = b + 2
	if r <= am {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(aU+am<<3)), 0, 8)))
	if base.I32_wrap_i64(a5) == 0 {
		goto d
	}
	d = b + 3
	e = c
	goto a
B:
	if c&-2 == 2147483646 {
		goto O
	}
	aj = c + 1
P:
	d = b + 1
	e = aj
	goto a
w:
	O = b + 1
	ag = 0
	if b < -1 {
		E = ag
		goto m
	}
	if r <= O {
		E = ag
		goto m
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+O<<3)), 0, 4)))
	E = aR & 16777215
m:
	ah = 2147483647
	if u(E) < u(c^ah) {
		goto Q
	}
	ai = ah
R:
	d = O
	e = ai
	goto a
x:
	N = x & 16777215
	if N <= b {
		d = b
		e = c
		goto a
	}
	if y <= N {
		d = b
		e = c
		goto a
	}
	af = t + N<<2
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if aP <= c {
		d = b
		e = c
		goto a
	}
	*I(p.Add(a, u(af))) = c
	d = b
	e = c
	goto a
u:
	ad = 0
	if b < -1 {
		d = b
		e = ad
		goto a
	}
	ae = b + 1
	if y <= ae {
		d = b
		e = ad
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(t+ae<<2)), 0, 4)))
	d = b
	e = aO
	goto a
j:
	L = x & 16777215
	if o <= L {
		goto S
	}
	ab = o + 1
	if y <= ab {
		d = o
		e = 0
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(t+ab<<2)), 0, 4)))
	d = o
	e = aM
	goto a
z:
	o = b + 1
	goto j
v:
	if c&-2 == 2147483646 {
		goto T
	}
	aa = c + 1
U:
	d = b
	e = aa
	goto a
T:
	aa = 2147483647
	goto U
S:
	if y <= L {
		d = o
		e = c
		goto a
	}
	ac = t + L<<2
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if aN <= c {
		d = o
		e = c
		goto a
	}
	*I(p.Add(a, u(ac))) = c
	d = o
	e = c
	goto a
Q:
	ai = E + c
	goto R
O:
	aj = 2147483647
	goto P
d:
	d = P
	e = c
	goto a
G:
	an = 2
	goto H
b:
	z = k
	F = R
	Q = Q + 8
	g = l
	h = n
	goto I
J:
	S = z + 2
	goto K
M:
	at = s + -1
	if at != 0 {
		k = at
		l = g
		n = h
		goto b
	}
	goto N
L:
	T = ao & 16777215
	if u(T) <= u(R) {
		k = s
		l = g
		n = h
		goto b
	}
	aX = *I(p.Add(a, v(u(f))+16))
	if aX <= T {
		goto V
	}
	aq = aV + T<<2
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if aY <= c {
		k = s
		l = g
		n = h
		goto b
	}
	*I(p.Add(a, u(aq))) = c
	ar = *I(p.Add(a, v(u(q))+4))
	k = s
	l = ar
	n = ar
	goto b
V:
	if c < 0 {
		goto W
	}
	as = h
X:
	k = s
	l = g
	n = as
	goto b
W:
	as = g
	goto X
k:
	aw = B >> 31 & B
	goto E
C:
	av = au
	goto D
}
func Fn62570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, n, U, V, o, W, z, X, Y, Z, d, A, q, P, aa, ab i
	var r, ac, C, ad, ae, af, e, D, s, Q, ag, ah, t, ai, E, aj i
	var ak, al, f, F, G, R, am, an, w, ao, K, ap, aq, ar, c, L i
	var l, x, S, g, k i
	var T, N, y j
	O = 0
	n = m.G0
	switch l1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		g = O
		k = O
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4))) = g
	*I(p.Add(a, v(u(l0))+232)) = k
	*I(p.Add(a, v(u(l0))+224)) = g
	*I(p.Add(a, v(u(l0))+16)) = g
	return 0
g:
	g = d
	k = d
	goto a
f:
	am = m.G1
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+380)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	K = *I(p.Add(a, v(u(w))+4))
	if u(ao-K) < 1400 {
		goto h
	}
	*I(p.Add(a, v(u(w))+4)) = K + 1400
	c = K
i:
	L = 0
	if c == L {
		g = L
		k = L
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = l
	*I(p.Add(a, v(u(c))+12)) = l
	*J(p.Add(a, v(u(c))+4)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4))) = l
	*I(p.Add(a, v(u(c))+40)) = 1011325
	*I(p.Add(a, u(c))) = 11550056
	x = 1
	*H(p.Add(a, v(u(c))+48)) = h(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 712, 4))) = l
	*I(p.Add(a, v(u(c))+380)) = 928456
	*I(p.Add(a, v(u(c))+36)) = 11550144
	*H(p.Add(a, v(u(c))+388)) = h(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1052, 4))) = l
	*B(p.Add(a, v(u(c))+728)) = b(x)
	*I(p.Add(a, v(u(c))+720)) = 929161
	*I(p.Add(a, v(u(c))+376)) = 11550236
	*I(p.Add(a, v(u(c))+28)) = c + 1056
	*I(p.Add(a, v(u(c))+24)) = c + 716
	*I(p.Add(a, v(u(c))+20)) = c + 376
	*I(p.Add(a, v(u(c))+16)) = c + 36
	S = 11550292
	*I(p.Add(a, v(u(c))+716)) = S
	*B(p.Add(a, v(u(c))+729)) = b(l)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1060, 4))) = 929158
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1392, 4))) = l
	*H(p.Add(a, v(u(c))+1068)) = h(x)
	*I(p.Add(a, v(u(c))+1056)) = S
	g = c
	k = l
	goto a
e:
	ag = m.G1
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+380)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	E = *I(p.Add(a, v(u(t))+4))
	if u(ai-E) < 88 {
		goto j
	}
	*I(p.Add(a, v(u(t))+4)) = E + 88
	f = E
k:
	F = 0
	if f == F {
		g = F
		k = F
		goto a
	}
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4))) = G
	y = 0
	*J(p.Add(a, v(u(f))+24)) = y
	*I(p.Add(a, v(u(f))+12)) = G
	*J(p.Add(a, v(u(f))+4)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 8))) = y
	R = 1
	*B(p.Add(a, v(u(f))+52)) = b(R)
	*I(p.Add(a, v(u(f))+44)) = 967186
	*I(p.Add(a, u(f))) = 11549968
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 80, 8))) = y
	*B(p.Add(a, v(u(f))+76)) = b(R)
	*I(p.Add(a, v(u(f))+68)) = 964893
	*I(p.Add(a, v(u(f))+40)) = 11549156
	*I(p.Add(a, v(u(f))+64)) = 11549208
	*I(p.Add(a, v(u(f))+20)) = f + 64
	*I(p.Add(a, v(u(f))+16)) = f + 40
	g = f
	k = G
	goto a
d:
	aa = m.G1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+380)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	C = *I(p.Add(a, v(u(r))+4))
	if u(ac-C) < 248 {
		goto l
	}
	*I(p.Add(a, v(u(r))+4)) = C + 248
	e = C
m:
	D = 0
	if e == D {
		g = D
		k = D
		goto a
	}
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4))) = s
	N = 0
	*J(p.Add(a, v(u(e))+24)) = N
	*I(p.Add(a, v(u(e))+12)) = s
	*J(p.Add(a, v(u(e))+4)) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = N
	Q = 1
	*B(p.Add(a, v(u(e))+52)) = b(Q)
	*I(p.Add(a, v(u(e))+44)) = 965527
	*I(p.Add(a, u(e))) = 11549872
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 240, 4))) = s
	*I(p.Add(a, v(u(e))+68)) = 927126
	*I(p.Add(a, v(u(e))+40)) = 11548832
	*H(p.Add(a, v(u(e))+76)) = h(Q)
	*I(p.Add(a, v(u(e))+64)) = 11548400
	*I(p.Add(a, v(u(e))+20)) = e + 64
	*I(p.Add(a, v(u(e))+16)) = e + 40
	g = e
	k = s
	goto a
c:
	U = m.G1
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	z = *I(p.Add(a, v(u(o))+4))
	if u(W-z) < 1008 {
		goto n
	}
	*I(p.Add(a, v(u(o))+4)) = z + 1008
	d = z
o:
	A = 0
	if d == A {
		g = A
		k = A
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = q
	T = 0
	*J(p.Add(a, v(u(d))+24)) = T
	*I(p.Add(a, v(u(d))+12)) = q
	*J(p.Add(a, v(u(d))+4)) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 692, 4))) = q
	*I(p.Add(a, v(u(d))+40)) = 966598
	*I(p.Add(a, u(d))) = 11549764
	P = 1
	*H(p.Add(a, v(u(d))+48)) = h(P)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 872, 4))) = q
	*I(p.Add(a, v(u(d))+700)) = 927126
	*I(p.Add(a, v(u(d))+36)) = 11548300
	*H(p.Add(a, v(u(d))+708)) = h(P)
	*I(p.Add(a, v(u(d))+696)) = 11548400
	*I(p.Add(a, v(u(d))+20)) = d + 696
	*I(p.Add(a, v(u(d))+16)) = d + 36
	base.MemoryFill(m, d+876, i(0), i(132))
	goto g
n:
	X = Fn52150(m, o, 1008)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		d = X
		goto o
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
l:
	ad = Fn52150(m, r, 248)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		e = ad
		goto m
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = Fn52150(m, t, 88)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		f = aj
		goto k
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = Fn52150(m, w, 1400)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		c = ap
		goto i
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn63770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, R, q, F, c, s, T, V, W, t, X, G, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, w i
	var ar, as, at, au, av, x, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, by, bz, z, bA, bB, bC, bD, bE, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, K, L, N, bP, bQ, bR, bS i
	var bT, bU, bV, bW, bX, r, bY, O, bZ, P, b0, b1, b2, b3, b4, b5 i
	var b6, A, b7, b8, b9, ca, cb, C, cc, cd, Q i
	var ce, e, cf, cg, f, ch, ci, g, cj, ck, cl, cm, l, cn, co, cp j
	var n, cq, cr, o, cs, ct j
	var cu, cv d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Z, ac, ag, aj, am, aB, aG, aL, aQ, aV, a5, ba, be, bi, bk, bq
	_, _, _, _, _, _ = bv, bF, bI, bM, bY, b2
	E = 0
	R = m.G0
	q = R - 16
	m.G0 = q
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if F == E {
		goto i
	}
	c = F
	s = l3 + 4
j:
	if l4 == 0 {
		goto k
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	G = T
l:
	switch G & 65535 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	case 18:
		goto E
	case 19:
		goto F
	case 20:
		goto G
	case 21:
		goto H
	case 22:
		goto I
	case 23:
		goto J
	case 24:
		goto K
	case 25:
		goto L
	case 26:
		goto M
	default:
	}
a:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Q != 0 {
		c = Q
		s = s + 4
		goto j
	}
i:
	m.G0 = q + 16
	return 0
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+i(u(t)>>3))), 0, 1))))
	if i(u(X)>>(uint(t&7)%32))&1 == 0 {
		goto a
	}
	G = t
	goto l
M:
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 5848, 4))))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch b9 + -1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	case 7:
		goto R
	}
c:
	goto a
L:
	n = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4))))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch b4 + -1 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
	case 7:
		goto W
	}
d:
	goto a
K:
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5828, 1))))
	if bO != 1 {
		goto X
	}
	K = 0
	L = *I(p.Add(a, v(u(c))+12))
	if L == K {
		goto Y
	}
	N = L + K
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	bR = bP | bQ
	*B(p.Add(a, u(N))) = b(bR)
Z:
	goto a
J:
	cp = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 5824, 4))))
	bK = *I(p.Add(a, u(c)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 32, 4)))
	bM = m.T0[bL].(func(*base.Module, i, j, i) i)(m, c, cp, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	goto a
I:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	bI = Fn10906(m, c, l0+5720, bH, 16044356)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	goto a
H:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5716, 4)))
	bD = *I(p.Add(a, u(c)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 24, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i, i) i)(m, c, l0+5524, bC, 16044356)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	goto a
G:
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 5520, 4))))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch bx + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
	case 7:
		goto ae
	}
e:
	goto a
F:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5516, 4)))
	bt = *I(p.Add(a, u(c)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 24, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i, i, i) i)(m, c, l0+5004, bs, 16044356)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto a
E:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5000, 4)))
	bo = *I(p.Add(a, u(c)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 24, 4)))
	bq = m.T0[bp].(func(*base.Module, i, i, i, i) i)(m, c, l0+4488, bn, 16044356)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	goto a
D:
	cu = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 4480, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = cu
	bk = Fn10754(m, c, q+8, d(1.7976931348623157e+308))
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *I(p.Add(a, v(u(c))+4))
	cv = *D(p.Add(a, v(u(q))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = cv
	goto a
C:
	cm = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4472, 4))))
	bg = *I(p.Add(a, u(c)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 32, 4)))
	bi = m.T0[bh].(func(*base.Module, i, j, i) i)(m, c, cm, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto a
B:
	cl = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 4468, 4))))
	bc = *I(p.Add(a, u(c)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 32, 4)))
	be = m.T0[bd].(func(*base.Module, i, j, i) i)(m, c, cl, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto a
A:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4464, 4)))
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 24, 4)))
	ba = m.T0[a9].(func(*base.Module, i, i, i, i) i)(m, c, l0+3952, a7, 16044356)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto a
z:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3948, 4)))
	a3 = *I(p.Add(a, u(c)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i, i) i)(m, c, l0+3436, a2, 16044356)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
y:
	g = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 3432, 4))))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aX + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	default:
	case 7:
		goto aj
	}
f:
	goto a
x:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3428, 4)))
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 24, 4)))
	aV = m.T0[aU].(func(*base.Module, i, i, i, i) i)(m, c, l0+2916, aS, 16044356)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
w:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2912, 4)))
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 24, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i) i)(m, c, l0+2400, aN, 16044356)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto a
v:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2396, 4)))
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 24, 4)))
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, c, l0+1884, aI, 16044356)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto a
u:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i, i) i)(m, c, l0+1368, aD, 16044356)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	goto a
t:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1364, 4)))
	az = *I(p.Add(a, u(c)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 24, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i, i, i) i)(m, c, l0+852, ay, 16044356)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
s:
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4))))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch at + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	default:
	case 7:
		goto ao
	}
g:
	goto a
r:
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 844, 4))))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch ao + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	default:
	case 7:
		goto at
	}
h:
	goto a
q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 840, 4)))
	am = Fn10906(m, c, l0+584, al, 16044356)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
p:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 580, 4)))
	aj = Fn10906(m, c, l0+484, ai, 16044356)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
o:
	ce = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 480, 4))))
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, j, i) i)(m, c, ce, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto a
n:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4)))
	ac = Fn10906(m, c, l0+220, ab, 16044356)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	goto a
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	Z = Fn10906(m, c, l0+24, Y, 16044356)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto a
	}
b:
	return 0
at:
	as = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = e
	goto h
as:
	ar = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = u(e)
	goto h
ar:
	w = *I(p.Add(a, v(u(c))+4))
	cf = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 2, 1))) = b(cf)
	cg = j(v(e) >> 8)
	*B(p.Add(a, v(u(w))+1)) = b(cg)
	*B(p.Add(a, u(w))) = b(e)
	goto h
aq:
	aq = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 2))) = h(e)
	goto h
ap:
	ap = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(e)
	goto h
ao:
	ax = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8))) = f
	goto g
an:
	aw = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = u(f)
	goto g
am:
	x = *I(p.Add(a, v(u(c))+4))
	ch = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 2, 1))) = b(ch)
	ci = j(v(f) >> 8)
	*B(p.Add(a, v(u(x))+1)) = b(ci)
	*B(p.Add(a, u(x))) = b(f)
	goto g
al:
	av = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))) = h(f)
	goto g
ak:
	au = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 1))) = b(f)
	goto g
aj:
	a1 = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8))) = g
	goto f
ai:
	a0 = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 4))) = u(g)
	goto f
ah:
	y = *I(p.Add(a, v(u(c))+4))
	cj = j(v(g) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))) = b(cj)
	ck = j(v(g) >> 8)
	*B(p.Add(a, v(u(y))+1)) = b(ck)
	*B(p.Add(a, u(y))) = b(g)
	goto f
ag:
	aZ = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 2))) = h(g)
	goto f
af:
	aY = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(g)
	goto f
ae:
	bB = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = l
	goto e
ad:
	bA = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(bA)), 0, 4))) = u(l)
	goto e
ac:
	z = *I(p.Add(a, v(u(c))+4))
	cn = j(v(l) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 2, 1))) = b(cn)
	co = j(v(l) >> 8)
	*B(p.Add(a, v(u(z))+1)) = b(co)
	*B(p.Add(a, u(z))) = b(l)
	goto e
ab:
	bz = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 2))) = h(l)
	goto e
aa:
	by = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 1))) = b(l)
	goto e
X:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5832, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 5843, 1))))
	bY = base.B2i32(r < 0)
	if r < 0 {
		goto au
	}
	O = l0 + 5832
av:
	bZ = *I(p.Add(a, v(u(l0))+v(k[31])))
	if r < 0 {
		goto aw
	}
	P = r
ax:
	b0 = *I(p.Add(a, u(c)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(b0)), 24, 4)))
	b2 = m.T0[b1].(func(*base.Module, i, i, i, i) i)(m, c, O, P, 16044356)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	goto a
Y:
	bS = i(*B(p.Add(a, v(u(c))+16)))
	if bS != 1 {
		goto ay
	}
	bT = 1
	*B(p.Add(a, v(u(c))+17)) = b(bT)
	bU = m.G1
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+384)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = bW
ay:
	goto Z
au:
	O = bX
	goto av
aw:
	P = bZ
	goto ax
W:
	b8 = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b8)), 0, 8))) = n
	goto d
V:
	b7 = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(b7)), 0, 4))) = u(n)
	goto d
U:
	A = *I(p.Add(a, v(u(c))+4))
	cq = j(v(n) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))) = b(cq)
	cr = j(v(n) >> 8)
	*B(p.Add(a, v(u(A))+1)) = b(cr)
	*B(p.Add(a, u(A))) = b(n)
	goto d
T:
	b6 = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(b6)), 0, 2))) = h(n)
	goto d
S:
	b5 = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(b5)), 0, 1))) = b(n)
	goto d
R:
	cd = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(cd)), 0, 8))) = o
	goto c
Q:
	cc = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(cc)), 0, 4))) = u(o)
	goto c
P:
	C = *I(p.Add(a, v(u(c))+4))
	cs = j(v(o) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 2, 1))) = b(cs)
	ct = j(v(o) >> 8)
	*B(p.Add(a, v(u(C))+1)) = b(ct)
	*B(p.Add(a, u(C))) = b(o)
	goto c
O:
	cb = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(cb)), 0, 2))) = h(o)
	goto c
N:
	ca = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ca)), 0, 1))) = b(o)
	goto c
}
func Fn65205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var g, E, b, F, c, G, n, o, H, K, L, N, O, P, Q, R i
	var T, q, U, V, r, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, s, am, an, ao, ap, aq, t, ar, as, at, au i
	var w, av, aw, x, ax, ay, h, y, e, az, aA, z, aB, A, f, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS i
	var aT, aU, aV, aW, B, aX, aY, aZ, a0, d, a1, a2, a3, C, a4, a5 i
	var a6, a7, a8, a9, ba, l, bb, bc, bd, be, bf, bg i
	var D, bh, bi, bj j
	_, _, _, _, _, _, _, _, _, _ = L, O, W, Y, aa, ac, ae, ah, aP, aS
	g = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 4))) = g
	D = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = g
	*J(p.Add(a, v(u(b))+48)) = D
	if -1 < l10 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 9
	Fn65206(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = g
e:
	bb = i(*S(p.Add(a, v(u(b))+59)))
	if -1 < bb {
		goto l
	}
	bc = *I(p.Add(a, v(u(b))+48))
	bd = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
l:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < be {
		goto m
	}
	bf = *I(p.Add(a, v(u(b))+64))
	bg = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
m:
	m.G0 = b + 96
	return l
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < a5 {
		goto n
	}
	a6 = *I(p.Add(a, v(u(b))+48))
	a7 = *I(p.Add(a, v(u(b))+56))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
n:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if -1 < a8 {
		goto o
	}
	a9 = *I(p.Add(a, v(u(b))+64))
	ba = *I(p.Add(a, v(u(b))+72))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
k:
	c = Fn52206(m, 4, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	n = 9360792
r:
	o = Fn329(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = o
	if o != 0 {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 6
	Fn65206(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
t:
	Fn9058(m, c)
	a = m.M
p:
	l = 0
	goto e
c:
	C = *I(p.Add(a, u(c)))
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 192, 8)))
	*J(p.Add(a, v(u(C))+192)) = bi | base.I64_extend_i32_u(l10&671105024|369098752)
	l = c
	goto e
q:
	n = 9360112
	goto r
s:
	if l5 == 0 {
		goto u
	}
	L = Fn7951(m, b+48, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
v:
	Q = *I(p.Add(a, u(c)))
	R = *I(p.Add(a, v(u(b))+48))
	T = i(*S(p.Add(a, v(u(b))+59)))
	if T < 0 {
		goto w
	}
	q = b + 48
x:
	U = Fn233(m, Q, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 5
	if U == 0 {
		d = r
		goto b
	}
	W = Fn7953(m, b+64, 11582448, 62)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn7953(m, b+64, 1028868, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l4 != 0 {
		goto y
	}
	aa = Fn7953(m, b+64, 11582512, 335)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l6 == 0 {
		goto f
	}
	ac = Fn7953(m, b+64, 1028868, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn7953(m, b+64, 11582848, 1049)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	aj = *I(p.Add(a, u(c)))
	ak = *I(p.Add(a, v(u(b))+64))
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 75, 1))))
	if al < 0 {
		goto z
	}
	s = b + 64
A:
	am = Fn317(m, aj, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		d = r
		goto b
	}
	ao = *I(p.Add(a, u(c)))
	ap = Fn352(m, ao, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < ap {
		goto B
	}
	t = 4
	if l2|l3 != 0 {
		d = t
		goto b
	}
	ar = *I(p.Add(a, u(c)))
	as = Fn349(m, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = t
		goto b
	}
B:
	if l8|l9 == 0 {
		goto C
	}
	au = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	av = Fn5361(m, w, l8, l9)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = 4
	if av == 0 {
		d = x
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	ay = Fn5531(m, ax, 12)
	a = m.M
	if ay == 0 {
		d = x
		goto b
	}
C:
	h = *I(p.Add(a, u(c)))
	if l1 != 0 {
		goto D
	}
	y = l0
E:
	if l0 != 0 {
		goto F
	}
	e = l1
G:
	if e == 0 {
		goto g
	}
	az = Fn435(m, h, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < az {
		goto g
	}
	z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = z
	*I(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, u(b))) = 378716
	Fn52183(m, z, 59, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	Fn65206(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(c)))
	Fn259(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto t
u:
	O = Fn7950(m, b+48, 11582336, 97)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto v
w:
	q = R
	goto x
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = d
	goto d
y:
	ag = Fn9478(m, l4)
	a = m.M
	ah = Fn7953(m, b+64, l4, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
z:
	s = ak
	goto A
g:
	if e != 0 {
		goto H
	}
	A = l0
I:
	if l0 != 0 {
		goto J
	}
	f = A
K:
	if f == 0 {
		goto h
	}
	aC = Fn434(m, h, f, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if 0 < aC {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 2
	*I(p.Add(a, v(u(b))+36)) = f
	*I(p.Add(a, v(u(b))+32)) = 28885
	Fn52183(m, 1, 59, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto d
D:
	y = l1
	goto E
F:
	e = y
	goto G
h:
	if e == 0 {
		goto i
	}
	aF = Fn291(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 3
	*I(p.Add(a, v(u(b))+16)) = 29611
	Fn52183(m, 1, 60, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto d
H:
	A = l1
	goto I
J:
	f = l0
	goto K
i:
	if l0 != 0 {
		goto j
	}
	if l1 != 0 {
		goto j
	}
	if l6 == 0 {
		d = 7
		goto b
	}
j:
	aI = *I(p.Add(a, u(c)))
	aJ = Fn65207(m, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto L
	}
	aL = Fn2553(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = Fn2563(m, aL, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn9419(m, aN)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = 8
	goto b
L:
	aR = *I(p.Add(a, u(c)))
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 11583920, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = aT
	bh = *J(p.Add(a, k[32]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = bh
	aU = Fn311(m, aR, 91, 3, b+80)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		d = 12
		goto b
	}
	if l11 == 0 {
		goto c
	}
	aW = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 284, 4)))
	aX = Fn5536(m, B, l11)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 1 {
		goto c
	}
	aZ = Fn5533(m, B, l11, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 1 {
		goto c
	}
	d = 13
	goto b
}
func Fn66337(m *base.Module, l0 int32) {
	a := m.M
	var dk, c, ad, bh, dl, bi, dm, l, dn, do, bj, dp, C, bk, bl, ae i
	var af, bm, dq, dr, ds, dt, du, D, dv, bn, dw, bo, bp, dx, n, dy i
	var dz, bq, dA, E, br, bs, ag, ah, bt, dB, dC, bu, dD, o, dE, dF i
	var bv, dG, F, bw, bx, ai, aj, by, dH, dI, dJ, ak, dK, bz, dL, q i
	var dM, dN, bA, dO, G, bB, bC, al, am, bD, dP, dQ, dR, dS, dT, dU i
	var dV, dW, dX, bE, dY, k, an, bF, dZ, d0, bG, d1, ao, d2, d3, d4 i
	var bH, d5, d6, d7, d8, d9, bI, s, d, bJ, K, bK, bL, bM, ap, aq i
	var ar, ea, bN, L, eb, ec, N, bO, bP, bQ, bR, as, at, au, av, ed i
	var bS, bT, bU, aw, bV, t, e, bW, O, bX, bY, bZ, ax, ay, az, ee i
	var b0, P, ef, eg, Q, b1, b2, b3, b4, aA, aB, aC, aD, eh, b5, b6 i
	var b7, aE, z, aF, A, ei, ej, ek, el, b8, aG, w, f, b9, R, ca i
	var cb, cc, aH, aI, aJ, em, cd, T, en, eo, U, ce, cf, cg, ch, aK i
	var aL, aM, aN, ep, ci, cj, ck, aO, x, g, cl, V, cm, cn, co, aP i
	var aQ, aR, eq, cp, W, er, es, X, cq, cr, cs, ct, aS, aT, aU, aV i
	var et, cu, cv, cw, aW, cx, eu, cy, cz, cA, Y, cB, ev, r, ew, ex i
	var cC, cD, ey, cE, ez, eA, eB, eC, eD, eE, eF, eG, y, cF, cG, eH i
	var cH, eI, eJ, eK, eL, eM i
	var eN, eO, cI, aX, aY, cJ, eP, eQ, eR, eS, cK, aZ, a0, cL, eT, eU j
	var eV, eW, cM, a1, a2, cN, eX, eY, eZ, e0, cO, a3, a4, cP, e1, e2 j
	var e3, cQ, e4, cR, a5, e5, cS, a6, Z, e6, cT, cU, cV, a7, cW, cX j
	var e7, e8, e9, cY, a8, fa, cZ, a9, aa, fb, c0, c1, c2, ba, c3, c4 j
	var c5, fc, c6, bb, fd, c7, bc, ab, fe, c8, c9, da, bd, db, dc, dd j
	var be, ff, de, bf, ac, fg, df, dg, dh, bg, di, dj, fh, fi, fj j
	_, _ = dv, eC
	dk = m.G0
	c = dk - 176
	m.G0 = c
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 24, 4)))
	if bh < 0 {
		goto o
	}
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 82, 1))))
	if dl != 1 {
		k = ad
		an = bh
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = 2
	*I(p.Add(a, v(u(c))+144)) = 1550077
	eN = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+72)) = eN
	bi = c + 72
	dm = m.G0
	l = dm - 32
	m.G0 = l
	dn = *I(p.Add(a, v(u(l0))+4))
	eO = *J(p.Add(a, base.MemoryEA(m, v(u(dn)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 8))) = eO
	do = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	bj = l + 16
	Fn66351(m, l+8, 7, base.I64_extend_i32_u(do+20), bj)
	a = m.M
	cI = *J(p.Add(a, u(bi)))
	*J(p.Add(a, u(l))) = cI
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = cI
	dp = Fn66350(m, 6, l, bj)
	a = m.M
	if dp == 0 {
		goto q
	}
	aX = *J(p.Add(a, v(u(l))+8))
	C = base.I32_wrap_i64(aX)
	if C == 0 {
		goto g
	}
	bk = *I(p.Add(a, v(u(l))+16))
	if u(bk) < u(C) {
		goto g
	}
	if v(aX) < 4294967296 {
		goto g
	}
	bl = base.I32_wrap_i64(j(v(aX) >> 32))
	ae = C
	aY = base.I64_extend_i32_s(bk - (C + bl))
	af = bl
r:
	if af == 1 {
		goto s
	}
	cJ = 128
t:
	eP = cJ | aY&127
	*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))) = b(eP)
	bm = af + -1
	if bm != 0 {
		ae = ae + 1
		aY = j(v(aY) >> 7)
		af = bm
		goto r
	}
g:
	dq = *I(p.Add(a, v(u(l0))+4))
	eQ = *J(p.Add(a, v(u(l))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(dq)), 15244, 8))) = eQ
u:
	m.G0 = l + 32
	ds = *I(p.Add(a, u(l0)))
	Fn66437(m, c+144, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *I(p.Add(a, v(u(c))+148))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	dv = base.B2i32(D < 0)
	if D < 0 {
		goto v
	}
	bn = D
w:
	*I(p.Add(a, v(u(c))+84)) = bn
	dw = *I(p.Add(a, v(u(c))+144))
	if D < 0 {
		goto x
	}
	bo = c + 144
y:
	*I(p.Add(a, v(u(c))+80)) = bo
	eR = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+64)) = eR
	bp = c + 64
	dx = m.G0
	n = dx - 32
	m.G0 = n
	dy = *I(p.Add(a, v(u(l0))+4))
	eS = *J(p.Add(a, base.MemoryEA(m, v(u(dy)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 8))) = eS
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	bq = n + 16
	Fn66351(m, n+8, 7, base.I64_extend_i32_u(dz+20), bq)
	a = m.M
	cK = *J(p.Add(a, u(bp)))
	*J(p.Add(a, u(n))) = cK
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8))) = cK
	dA = Fn66350(m, 1, n, bq)
	a = m.M
	if dA == 0 {
		goto z
	}
	aZ = *J(p.Add(a, v(u(n))+8))
	E = base.I32_wrap_i64(aZ)
	if E == 0 {
		goto h
	}
	br = *I(p.Add(a, v(u(n))+16))
	if u(br) < u(E) {
		goto h
	}
	if v(aZ) < 4294967296 {
		goto h
	}
	bs = base.I32_wrap_i64(j(v(aZ) >> 32))
	ag = E
	a0 = base.I64_extend_i32_s(br - (E + bs))
	ah = bs
A:
	if ah == 1 {
		goto B
	}
	cL = 128
C:
	eT = cL | a0&127
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(eT)
	bt = ah + -1
	if bt != 0 {
		ag = ag + 1
		a0 = j(v(a0) >> 7)
		ah = bt
		goto A
	}
h:
	dB = *I(p.Add(a, v(u(l0))+4))
	eU = *J(p.Add(a, v(u(n))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(dB)), 15244, 8))) = eU
D:
	m.G0 = n + 32
	*I(p.Add(a, v(u(c))+84)) = 2
	*I(p.Add(a, v(u(c))+80)) = 747483
	eV = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+56)) = eV
	bu = c + 56
	dD = m.G0
	o = dD - 32
	m.G0 = o
	dE = *I(p.Add(a, v(u(l0))+4))
	eW = *J(p.Add(a, base.MemoryEA(m, v(u(dE)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 8))) = eW
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	bv = o + 16
	Fn66351(m, o+8, 7, base.I64_extend_i32_u(dF+20), bv)
	a = m.M
	cM = *J(p.Add(a, u(bu)))
	*J(p.Add(a, u(o))) = cM
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = cM
	dG = Fn66350(m, 6, o, bv)
	a = m.M
	if dG == 0 {
		goto E
	}
	a1 = *J(p.Add(a, v(u(o))+8))
	F = base.I32_wrap_i64(a1)
	if F == 0 {
		goto i
	}
	bw = *I(p.Add(a, v(u(o))+16))
	if u(bw) < u(F) {
		goto i
	}
	if v(a1) < 4294967296 {
		goto i
	}
	bx = base.I32_wrap_i64(j(v(a1) >> 32))
	ai = F
	a2 = base.I64_extend_i32_s(bw - (F + bx))
	aj = bx
F:
	if aj == 1 {
		goto G
	}
	cN = 128
H:
	eX = cN | a2&127
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))) = b(eX)
	by = aj + -1
	if by != 0 {
		ai = ai + 1
		a2 = j(v(a2) >> 7)
		aj = by
		goto F
	}
i:
	dH = *I(p.Add(a, v(u(l0))+4))
	eY = *J(p.Add(a, v(u(o))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(dH)), 15244, 8))) = eY
I:
	m.G0 = o + 32
	dJ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+80)) = dJ
	ak = Fn66327(m, l0, c+80)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto J
	}
	*I(p.Add(a, v(u(c))+84)) = 1
	*I(p.Add(a, v(u(c))+80)) = 747386
	eZ = *J(p.Add(a, v(u(c))+80))
	*J(p.Add(a, v(u(c))+48)) = eZ
	bz = c + 48
	dL = m.G0
	q = dL - 32
	m.G0 = q
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	e0 = *J(p.Add(a, base.MemoryEA(m, v(u(dM)), 15244, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8))) = e0
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	bA = q + 16
	Fn66351(m, q+8, 7, base.I64_extend_i32_u(dN+20), bA)
	a = m.M
	cO = *J(p.Add(a, u(bz)))
	*J(p.Add(a, u(q))) = cO
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 24, 8))) = cO
	dO = Fn66350(m, 6, q, bA)
	a = m.M
	if dO == 0 {
		goto K
	}
	a3 = *J(p.Add(a, v(u(q))+8))
	G = base.I32_wrap_i64(a3)
	if G == 0 {
		goto j
	}
	bB = *I(p.Add(a, v(u(q))+16))
	if u(bB) < u(G) {
		goto j
	}
	if v(a3) < 4294967296 {
		goto j
	}
	bC = base.I32_wrap_i64(j(v(a3) >> 32))
	al = G
	a4 = base.I64_extend_i32_s(bB - (G + bC))
	am = bC
L:
	if am == 1 {
		goto M
	}
	cP = 128
N:
	e1 = cP | a4&127
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(e1)
	bD = am + -1
	if bD != 0 {
		al = al + 1
		a4 = j(v(a4) >> 7)
		am = bD
		goto L
	}
j:
	dP = *I(p.Add(a, v(u(ak))+4))
	e2 = *J(p.Add(a, v(u(q))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(dP)), 15244, 8))) = e2
O:
	m.G0 = q + 32
	dV = i(*S(p.Add(a, v(u(c))+155)))
	if -1 < dV {
		goto P
	}
	dW = *I(p.Add(a, v(u(c))+144))
	dX = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, dW, dX&2147483647)
	a = m.M
P:
	bE = *I(p.Add(a, v(u(l0))+4))
	dY = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 24, 4)))
	k = bE
	an = dY
p:
	if an != 3 {
		goto k
	}
	bF = 0
	dZ = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, bF, i(23988344), 1)), 255, base.Ui32(bF), base.Ui32(i(1))))
	if dZ != 0 {
		goto k
	}
	d0 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 80, 1))) = b(d0)
k:
	bG = k + 244
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = bG
	d1 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 15244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = d1 - bG
	*I(p.Add(a, v(u(c))+124)) = 14998
	ao = k + 15252
	*I(p.Add(a, v(u(c))+120)) = ao
	d2 = i(*B(p.Add(a, v(u(k))+20)))
	if d2 != 1 {
		bI = 0
		goto Q
	}
	cQ = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, v(u(c))+112)) = cQ
	d3 = *I(p.Add(a, v(u(k))+16))
	d4 = *I(p.Add(a, v(u(k))+44))
	bH = 40
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(k+bH)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+bH)), 0, 4))) = d5
	e4 = *J(p.Add(a, v(u(k))+32))
	*J(p.Add(a, v(u(c))+24)) = cQ
	*J(p.Add(a, v(u(c))+32)) = e4
	d6 = m.G1
	d7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d6+640)), 0, 1))))
	d8 = Fn66347(m, an, c+32, d4, c+24, d3, d7, c+120)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bI = d8
Q:
	*I(p.Add(a, v(u(k))+56)) = bI
	*J(p.Add(a, v(u(c))+104)) = 0
	s = c + 80
	d = c + 128
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bJ == 0 {
		goto b
	}
	cR = Fn66353(m, d)
	a = m.M
	a5 = cR & 7
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = a5
	*J(p.Add(a, u(s))) = j(v(cR) >> 3)
	if 5 < v(a5) {
		goto b
	}
	switch base.I32_wrap_i64(a5) {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3, 4:
		goto b
	case 5:
		goto T
	}
	e5 = Fn66353(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = e5
b:
	if base.B2i32(bJ != 0) == 0 {
		goto f
	}
	e7 = *J(p.Add(a, v(u(c))+80))
	if e7 != 7 {
		goto f
	}
U:
	e8 = *J(p.Add(a, v(u(c))+88))
	if e8 != 2 {
		goto l
	}
	e9 = *J(p.Add(a, v(u(c))+104))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8))) = e9
	bV = *I(p.Add(a, v(u(c))+124))
	if u(bV) < 2 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 0
	t = c + 144
	e = c + 136
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if bW == 0 {
		goto c
	}
	cY = Fn66353(m, e)
	a = m.M
	a8 = cY & 7
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = a8
	*J(p.Add(a, u(t))) = j(v(cY) >> 3)
	if 5 < v(a8) {
		goto c
	}
	switch base.I32_wrap_i64(a8) {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3, 4:
		goto c
	case 5:
		goto X
	}
	fa = Fn66353(m, e)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = fa
c:
	if base.B2i32(bW != 0) == 0 {
		goto l
	}
	z = bV
Y:
	c5 = *J(p.Add(a, v(u(c))+144))
	if c5 == 6 {
		goto Z
	}
	if c5 != 1 {
		aG = z
		goto m
	}
Z:
	fc = *J(p.Add(a, v(u(c))+152))
	if fc != 2 {
		aG = z
		goto m
	}
	aF = *I(p.Add(a, v(u(c))+172))
	if u(aF) < u(z) {
		goto aa
	}
	A = z
ab:
	if A == 0 {
		goto ac
	}
	ei = *I(p.Add(a, v(u(c))+120))
	ej = *I(p.Add(a, v(u(c))+168))
	base.MemoryCopy(m, ei, ej, A)
ac:
	ek = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+120)) = ek + A
	el = *I(p.Add(a, v(u(c))+124))
	b8 = el - A
	*I(p.Add(a, v(u(c))+124)) = b8
	if base.B2i32(u(aF) <= u(z)) == 0 {
		goto f
	}
	aG = b8
m:
	w = c + 144
	f = c + 136
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if b9 == 0 {
		goto d
	}
	c6 = Fn66353(m, f)
	a = m.M
	bb = c6 & 7
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = bb
	*J(p.Add(a, u(w))) = j(v(c6) >> 3)
	if 5 < v(bb) {
		goto d
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3, 4:
		goto d
	case 5:
		goto af
	}
	fd = Fn66353(m, f)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8))) = fd
d:
	if b9 != 0 {
		z = aG
		goto Y
	}
l:
	x = c + 80
	g = c + 128
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if cl == 0 {
		goto e
	}
	dd = Fn66353(m, g)
	a = m.M
	be = dd & 7
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = be
	*J(p.Add(a, u(x))) = j(v(dd) >> 3)
	if 5 < v(be) {
		goto e
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3, 4:
		goto e
	case 5:
		goto ai
	}
	ff = Fn66353(m, g)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = ff
e:
	if base.B2i32(cl != 0) == 0 {
		goto f
	}
	fh = *J(p.Add(a, v(u(c))+80))
	if fh == 7 {
		goto U
	}
f:
	*I(p.Add(a, v(u(k))+48)) = ao
	cx = *I(p.Add(a, v(u(c))+120))
	eu = 10
	*H(p.Add(a, base.MemoryEA(m, v(u(cx)), 0, 2))) = h(eu)
	cy = cx - ao + 2
	cz = 15000
	if u(cy) < u(cz) {
		goto aj
	}
	cA = cz
ak:
	*I(p.Add(a, v(u(k))+52)) = cA
	Y = *I(p.Add(a, v(u(l0))+4))
	cB = Y + 244
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 60, 4))) = cB
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 15244, 4)))
	*I(p.Add(a, v(u(Y))+64)) = ev - cB
	r = *I(p.Add(a, v(u(l0))+4))
	ew = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if ew != 3 {
		y = r
		goto n
	}
	ex = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 81, 1))))
	if ex != 0 {
		y = r
		goto n
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 84, 4)))
	cD = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = i(u(cC) >> (uint(cD) % 32))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 88, 4)))
	if cC&cD != 0 {
		goto al
	}
	cE = r + 88
am:
	*I(p.Add(a, v(u(c))+144)) = cE
	ez = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 152, 1))))
	fi = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+16)) = fi
	Fn66354(m, r, c+16, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *I(p.Add(a, v(u(l0))+4))
	eC = Fn7950(m, eB+68, 9330615, 35)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *I(p.Add(a, v(u(l0))+4))
	Fn66346(m, 0, 64, 1, 28852, eE+68)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *I(p.Add(a, v(u(l0))+4))
	y = eG
n:
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4)))
	cG = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 4))) = i(u(cF) >> (uint(cG) % 32))
	eH = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 88, 4)))
	if cF&cG != 0 {
		goto an
	}
	cH = y + 88
ao:
	*I(p.Add(a, v(u(c))+144)) = cH
	eI = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 152, 1))))
	fj = *J(p.Add(a, v(u(c))+144))
	*J(p.Add(a, v(u(c))+8)) = fj
	Fn66354(m, y, c+8, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *I(p.Add(a, v(u(l0))+4))
	eL = *I(p.Add(a, base.MemoryEA(m, v(u(eK)), 24, 4)))
	if eL == 3 {
		goto ap
	}
o:
	m.G0 = c + 176
	return
ap:
	Fn66340(m, l0)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dr = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(dr)), 15248, 4))) = 0
	goto u
s:
	cJ = 0
	goto t
a:
	return
v:
	bn = du
	goto w
x:
	bo = dw
	goto y
J:
	dR = i(m.ExcTag)
	e3 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	dS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 155, 1))))
	if -1 < dS {
		goto aq
	}
	dT = *I(p.Add(a, v(u(c))+144))
	dU = *I(p.Add(a, v(u(c))+152))
	Fn9018(m, dT, dU&2147483647)
	a = m.M
aq:
	{
		m.ExcTag = u(dR)
		m.ExcVals[0] = v(e3)
		m.ExcPending = 1
	}
	goto a
z:
	dC = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(dC)), 15248, 4))) = 0
	goto D
B:
	cL = 0
	goto C
E:
	dI = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(dI)), 15248, 4))) = 0
	goto I
G:
	cN = 0
	goto H
K:
	dQ = *I(p.Add(a, v(u(ak))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(dQ)), 15248, 4))) = 0
	goto O
M:
	cP = 0
	goto N
T:
	N = *I(p.Add(a, v(u(d))+4))
	bO = 3
	if u(N) < u(bO) {
		goto ar
	}
	bP = bO
as:
	bQ = 0
	bR = *I(p.Add(a, u(d)))
	as = bQ
	at = bR
	au = bQ
	av = N
at:
	if av == 0 {
		bU = au
		aw = bP
		goto au
	}
	ed = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	bS = i(j(ed<<(uint(as)%32)) | j(au))
	bT = as + 8
	if bT != 32 {
		as = bT
		at = at + 1
		au = bS
		av = av + -1
		goto at
	}
	bU = bS
	aw = 4
au:
	*I(p.Add(a, v(u(d))+4)) = N - aw
	*I(p.Add(a, u(d))) = bR + aw
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = base.I64_extend_i32_u(bU)
	goto b
S:
	a7 = Fn66353(m, d)
	a = m.M
	ar = *I(p.Add(a, v(u(d))+4))
	ea = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4))) = ea
	cW = base.I64_extend_i32_u(ar)
	if v(a7) < v(cW) {
		goto av
	}
	cX = cW
aw:
	bN = base.I32_wrap_i64(cX)
	if u(bN) < u(ar) {
		goto ax
	}
	L = ar
ay:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4))) = L
	*J(p.Add(a, v(u(s))+16)) = a7
	eb = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = eb + L
	ec = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(d))+4)) = ec - L
	goto b
R:
	K = *I(p.Add(a, v(u(d))+4))
	bK = 7
	if u(K) < u(bK) {
		goto az
	}
	bL = bK
aA:
	cS = 0
	bM = *I(p.Add(a, u(d)))
	a6 = cS
	Z = cS
	ap = bM
aB:
	if base.I64_extend_i32_u(K)<<3 == Z {
		cV = a6
		aq = bL
		goto aC
	}
	e6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))))
	cT = e6<<(uint(Z)%64) | a6
	cU = Z + 8
	if cU != 64 {
		a6 = cT
		Z = cU
		ap = ap + 1
		goto aB
	}
	cV = cT
	aq = 8
aC:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8))) = cV
	*I(p.Add(a, v(u(d))+4)) = K - aq
	*I(p.Add(a, u(d))) = bM + aq
	goto b
az:
	bL = K
	goto aA
av:
	cX = a7
	goto aw
ax:
	L = bN
	goto ay
ar:
	bP = N
	goto as
X:
	Q = *I(p.Add(a, v(u(e))+4))
	b1 = 3
	if u(Q) < u(b1) {
		goto aD
	}
	b2 = b1
aE:
	b3 = 0
	b4 = *I(p.Add(a, u(e)))
	aA = b3
	aB = b4
	aC = b3
	aD = Q
aF:
	if aD == 0 {
		b7 = aC
		aE = b2
		goto aG
	}
	eh = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))))
	b5 = i(j(eh<<(uint(aA)%32)) | j(aC))
	b6 = aA + 8
	if b6 != 32 {
		aA = b6
		aB = aB + 1
		aC = b5
		aD = aD + -1
		goto aF
	}
	b7 = b5
	aE = 4
aG:
	*I(p.Add(a, v(u(e))+4)) = Q - aE
	*I(p.Add(a, u(e))) = b4 + aE
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = base.I64_extend_i32_u(b7)
	goto c
W:
	ba = Fn66353(m, e)
	a = m.M
	az = *I(p.Add(a, v(u(e))+4))
	ee = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 4))) = ee
	c3 = base.I64_extend_i32_u(az)
	if v(ba) < v(c3) {
		goto aH
	}
	c4 = c3
aI:
	b0 = base.I32_wrap_i64(c4)
	if u(b0) < u(az) {
		goto aJ
	}
	P = az
aK:
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4))) = P
	*J(p.Add(a, v(u(t))+16)) = ba
	ef = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ef + P
	eg = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(e))+4)) = eg - P
	goto c
V:
	O = *I(p.Add(a, v(u(e))+4))
	bX = 7
	if u(O) < u(bX) {
		goto aL
	}
	bY = bX
aM:
	cZ = 0
	bZ = *I(p.Add(a, u(e)))
	a9 = cZ
	aa = cZ
	ax = bZ
aN:
	if base.I64_extend_i32_u(O)<<3 == aa {
		c2 = a9
		ay = bY
		goto aO
	}
	fb = j(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	c0 = fb<<(uint(aa)%64) | a9
	c1 = aa + 8
	if c1 != 64 {
		a9 = c0
		aa = c1
		ax = ax + 1
		goto aN
	}
	c2 = c0
	ay = 8
aO:
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8))) = c2
	*I(p.Add(a, v(u(e))+4)) = O - ay
	*I(p.Add(a, u(e))) = bZ + ay
	goto c
aL:
	bY = O
	goto aM
aH:
	c4 = ba
	goto aI
aJ:
	P = b0
	goto aK
aD:
	b2 = Q
	goto aE
aa:
	A = aF
	goto ab
af:
	U = *I(p.Add(a, v(u(f))+4))
	ce = 3
	if u(U) < u(ce) {
		goto aP
	}
	cf = ce
aQ:
	cg = 0
	ch = *I(p.Add(a, u(f)))
	aK = cg
	aL = ch
	aM = cg
	aN = U
aR:
	if aN == 0 {
		ck = aM
		aO = cf
		goto aS
	}
	ep = i(*B(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 1))))
	ci = i(j(ep<<(uint(aK)%32)) | j(aM))
	cj = aK + 8
	if cj != 32 {
		aK = cj
		aL = aL + 1
		aM = ci
		aN = aN + -1
		goto aR
	}
	ck = ci
	aO = 4
aS:
	*I(p.Add(a, v(u(f))+4)) = U - aO
	*I(p.Add(a, u(f))) = ch + aO
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8))) = base.I64_extend_i32_u(ck)
	goto d
ae:
	bd = Fn66353(m, f)
	a = m.M
	aJ = *I(p.Add(a, v(u(f))+4))
	em = *I(p.Add(a, u(f)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4))) = em
	db = base.I64_extend_i32_u(aJ)
	if v(bd) < v(db) {
		goto aT
	}
	dc = db
aU:
	cd = base.I32_wrap_i64(dc)
	if u(cd) < u(aJ) {
		goto aV
	}
	T = aJ
aW:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4))) = T
	*J(p.Add(a, v(u(w))+16)) = bd
	en = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = en + T
	eo = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(f))+4)) = eo - T
	goto d
ad:
	R = *I(p.Add(a, v(u(f))+4))
	ca = 7
	if u(R) < u(ca) {
		goto aX
	}
	cb = ca
aY:
	c7 = 0
	cc = *I(p.Add(a, u(f)))
	bc = c7
	ab = c7
	aH = cc
aZ:
	if base.I64_extend_i32_u(R)<<3 == ab {
		da = bc
		aI = cb
		goto a0
	}
	fe = j(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	c8 = fe<<(uint(ab)%64) | bc
	c9 = ab + 8
	if c9 != 64 {
		bc = c8
		ab = c9
		aH = aH + 1
		goto aZ
	}
	da = c8
	aI = 8
a0:
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8))) = da
	*I(p.Add(a, v(u(f))+4)) = R - aI
	*I(p.Add(a, u(f))) = cc + aI
	goto d
aX:
	cb = R
	goto aY
aT:
	dc = bd
	goto aU
aV:
	T = cd
	goto aW
aP:
	cf = U
	goto aQ
ai:
	X = *I(p.Add(a, v(u(g))+4))
	cq = 3
	if u(X) < u(cq) {
		goto a1
	}
	cr = cq
a2:
	cs = 0
	ct = *I(p.Add(a, u(g)))
	aS = cs
	aT = ct
	aU = cs
	aV = X
a3:
	if aV == 0 {
		cw = aU
		aW = cr
		goto a4
	}
	et = i(*B(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 1))))
	cu = i(j(et<<(uint(aS)%32)) | j(aU))
	cv = aS + 8
	if cv != 32 {
		aS = cv
		aT = aT + 1
		aU = cu
		aV = aV + -1
		goto a3
	}
	cw = cu
	aW = 4
a4:
	*I(p.Add(a, v(u(g))+4)) = X - aW
	*I(p.Add(a, u(g))) = ct + aW
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = base.I64_extend_i32_u(cw)
	goto e
ah:
	bg = Fn66353(m, g)
	a = m.M
	aR = *I(p.Add(a, v(u(g))+4))
	eq = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4))) = eq
	di = base.I64_extend_i32_u(aR)
	if v(bg) < v(di) {
		goto a5
	}
	dj = di
a6:
	cp = base.I32_wrap_i64(dj)
	if u(cp) < u(aR) {
		goto a7
	}
	W = aR
a8:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 28, 4))) = W
	*J(p.Add(a, v(u(x))+16)) = bg
	er = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = er + W
	es = *I(p.Add(a, v(u(g))+4))
	*I(p.Add(a, v(u(g))+4)) = es - W
	goto e
ag:
	V = *I(p.Add(a, v(u(g))+4))
	cm = 7
	if u(V) < u(cm) {
		goto a9
	}
	cn = cm
ba:
	de = 0
	co = *I(p.Add(a, u(g)))
	bf = de
	ac = de
	aP = co
bb:
	if base.I64_extend_i32_u(V)<<3 == ac {
		dh = bf
		aQ = cn
		goto bc
	}
	fg = j(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))))
	df = fg<<(uint(ac)%64) | bf
	dg = ac + 8
	if dg != 64 {
		bf = df
		ac = dg
		aP = aP + 1
		goto bb
	}
	dh = df
	aQ = 8
bc:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8))) = dh
	*I(p.Add(a, v(u(g))+4)) = V - aQ
	*I(p.Add(a, u(g))) = co + aQ
	goto e
a9:
	cn = V
	goto ba
a5:
	dj = bg
	goto a6
a7:
	W = cp
	goto a8
a1:
	cr = X
	goto a2
aj:
	cA = cy
	goto ak
al:
	cE = ey
	goto am
an:
	cH = eH
	goto ao
}
func Fn66368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, R, T, U, aL, G, V, W, X, Y, Z, aa, H, ab, ac, ad i
	var ae, af, ag, aM, J, K, L, w, ah, x, N, aN, aO, ai, aj, ak i
	var al, am, an, aP, d, e, f, b, g, h, aQ, ao, aR, aS, aT, aU i
	var ap, aq, ar, as, k, aV, j, l, n, at, o, q, r, aW, aX, aY i
	var aZ, a0, c, au, av, aw, ax, s, a1, y, O, P, a2, ay, az, z i
	var Q, a3, aA, aB, aC, A, B, C, aD, aE, D, aF, aG, aH, t, E i
	var aI, aJ, aK i
	if 24 < u(l1) {
		k = l0 + l1
		aV = *I(p.Add(a, base.MemoryEA(m, v(u(k+-20)), 0, 4)))
		j = -862048943
		l = 15
		n = 461845907
		at = l1 * j
		o = 13
		q = 5
		r = -430675100
		aW = *I(p.Add(a, base.MemoryEA(m, v(u(k+-8)), 0, 4)))
		aX = *I(p.Add(a, base.MemoryEA(m, v(u(k+-12)), 0, 4)))
		aY = *I(p.Add(a, base.MemoryEA(m, v(u(k+-4)), 0, 4)))
		aZ = *I(p.Add(a, base.MemoryEA(m, v(u(k+-16)), 0, 4)))
		a0 = base.I32_div_u_s(l1+-1, i(20))
		c = l0
		au = base.I32_rotl(base.I32_rotl(base.I32_rotl(aW*j, l)*n^at, o)*q+r^base.I32_rotl(aX*j, l)*n, o)*q + r
		av = base.I32_rotl(base.I32_rotl(base.I32_rotl(aY*j, l)*n^l1, o)*q+r^base.I32_rotl(aZ*j, l)*n, o)*q + r
		aw = base.I32_rotl(base.I32_rotl(aV*j, l)*n+at, o)*q + r
		ax = a0
		for {
			s = 8
			a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 4)))
			y = -862048943
			O = 15
			P = 461845907
			a2 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			ay = base.I32_rotl(a2*y, O) * P
			az = 14
			z = 5
			Q = -430675100
			a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4)))
			aA = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
			aB = 13
			aC = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
			A = (base.I32_rotl(base.I32_rotl(ay^av, az)*z+Q^(base.I32_rotl(a3*y, O)*P+aA), aB)+aC)*z + Q
			B = 24
			C = 65280
			aD = A<<(uint(B)%32) | A&C<<(uint(s)%32) | (i(u(A)>>(uint(s)%32))&C | i(u(A)>>(uint(B)%32)))
			aE = base.I32_rotl(aA+aw, aB)*y + ay
			D = base.I32_rotl(base.I32_rotl(a1*y, O)*P+au, az)*z + Q ^ aC
			aF = (D<<(uint(B)%32) | D&C<<(uint(s)%32) | (i(u(D)>>(uint(s)%32))&C | i(u(D)>>(uint(B)%32)))) * z
			aG = ax + -1
			if aG != 0 {
				c = c + 20
				au = aD
				av = aE
				aw = aF
				ax = aG
				continue
			}
			break
			break
		}
		aH = 21
		t = -862048943
		E = 15
		aI = 13
		aJ = 5
		aK = -430675100
		return base.I32_rotl(base.I32_rotl((base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(aD, aH)*t, E)*t+aE, aI)*aJ+aK, E)+base.I32_rotl(base.I32_rotl(aF, aH)*t, E))*t, aI)*aJ+aK, E) * t
	}
	if 12 < u(l1) {
		am = l0 + i(u(l1)>>1)
		an = -4
		aP = *I(p.Add(a, base.MemoryEA(m, v(u(am+an)), 0, 4)))
		d = -862048943
		e = 15
		f = 461845907
		b = 13
		g = 5
		h = -430675100
		aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		ao = l0 + l1
		aR = *I(p.Add(a, base.MemoryEA(m, v(u(ao+-8)), 0, 4)))
		aS = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
		aT = *I(p.Add(a, u(l0)))
		aU = *I(p.Add(a, base.MemoryEA(m, v(u(ao+an)), 0, 4)))
		ap = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl(aP*d, e)*f^l1, b)*g+h^base.I32_rotl(aQ*d, e)*f, b)*g+h^base.I32_rotl(aR*d, e)*f, b)*g+h^base.I32_rotl(aS*d, e)*f, b)*g+h^base.I32_rotl(aT*d, e)*f, b)*g+h^base.I32_rotl(aU*d, e)*f, b)*g + h
		aq = 16
		ar = (i(u(ap)>>(uint(aq)%32)) ^ ap) * -2048144789
		as = (i(u(ar)>>(uint(b)%32)) ^ ar) * -1028477387
		return i(u(as)>>(uint(aq)%32)) ^ as
	}
	if 4 < u(l1) {
		aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		J = -862048943
		K = 15
		L = 461845907
		w = 5
		ah = l1 * w
		x = 13
		N = -430675100
		aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0+l1+-4)), 0, 4)))
		aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(u(l1)>>1)&4)), 0, 4)))
		ai = base.I32_rotl(base.I32_rotl(base.I32_rotl(base.I32_rotl((aM+l1)*J, K)*L^ah, x)*w+N^base.I32_rotl((aN+ah)*J, K)*L, x)*w+N^base.I32_rotl(aO*J+831494105, K)*L, x)*w + N
		aj = 16
		ak = (i(u(ai)>>(uint(aj)%32)) ^ ai) * -2048144789
		al = (i(u(ak)>>(uint(x)%32)) ^ ak) * -1028477387
		return i(u(al)>>(uint(aj)%32)) ^ al
	}
	if l1 != 0 {
		F = l0
		R = 9
		T = 0
		U = l1
		for {
			aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
			G = T*-862048943 + aL
			V = G ^ R
			W = U + -1
			if W != 0 {
				F = F + 1
				R = V
				T = G
				U = W
				continue
			}
			break
			break
		}
		X = G * -862048943
		Y = V
	} else {
		X = 0
		Y = 9
	}
	Z = 15
	aa = 461845907
	H = 13
	ab = 5
	ac = -430675100
	ad = base.I32_rotl(base.I32_rotl(Y^base.I32_rotl(l1*-862048943, Z)*aa, H)*ab+ac^base.I32_rotl(X, Z)*aa, H)*ab + ac
	ae = 16
	af = (i(u(ad)>>(uint(ae)%32)) ^ ad) * -2048144789
	ag = (i(u(af)>>(uint(H)%32)) ^ af) * -1028477387
	return i(u(ag)>>(uint(ae)%32)) ^ ag
}
