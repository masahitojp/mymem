package p209

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p208"
	"sync/atomic"
	p "unsafe"
)

func Fn331(m *base.Module, l0 int32) {
	a := m.M
	var h, c, af, ag, ah, k, s, ai, t, l, f, aj, w, x, y, z i
	var ak, al, am, an, ao, ap, aq, A, ar, as, n, C, at, au, av, j i
	var D, E, F, G, o, aw, ax, ay, H, az, aA, e, aB, aC, aD, aE i
	var J, aF, K, d, L, aG, N, O, P, Q, aH, aI, aJ, aK, aL, aM i
	var aN, R, aO, aP, q, S, aQ, aR, T, U, b, V, W, aS, X, Y i
	var Z, aa, aT, aU, aV, aW, aX, aY, aZ, ab, a0, a1, r, ac, a2, a3 i
	var ad, ae, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	if h == 0 {
		goto l
	}
	c = *I(p.Add(a, v(u(l0))+732))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if af != 0 {
		k = 1
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ag != 0 {
		k = 1
		goto h
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = base.B2i32(ah != 0)
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ai = *I(p.Add(a, v(u(c))+8))
	t = *I(p.Add(a, u(c)))
	l = t & 1
	if l != 0 {
		goto m
	}
	f = 0
	aj = *I(p.Add(a, v(u(l0))+184))
	if aj <= 1 {
		n = f
		goto d
	}
	w = *I(p.Add(a, v(u(l0))+60))
	if w != 0 {
		goto n
	}
	x = 3760
o:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	if y == 0 {
		goto i
	}
	if w != 0 {
		goto p
	}
	z = 3764
q:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 4)))
	al = Fn9462(m, y, 2, ak)
	a = m.M
	if al == 0 {
		goto i
	}
	am = *I(p.Add(a, v(u(l0))+1768))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+20)), 4, 4)))
	C = base.B2i32(ao != 0)
r:
	if C == 0 {
		j = f
		goto c
	}
	at = i(*B(p.Add(a, v(u(c))+5)))
	if at&1 == 0 {
		j = f
		goto c
	}
	au = *I(p.Add(a, u(l0)))
	if au != 0 {
		j = f
		goto c
	}
	av = *I(p.Add(a, v(u(l0))+36))
	if av != 771 {
		j = f
		goto c
	}
m:
	j = 1
c:
	D = 1
	E = ai << (uint(D) % 32) & 2
	F = t & 4096
	if F != 0 {
		goto s
	}
	G = E | j | 4
t:
	o = G | i(u(s)>>9)&8
	aw = *I(p.Add(a, u(l0)))
	if aw != 0 {
		e = o
		goto e
	}
	ax = *I(p.Add(a, v(u(l0))+36))
	if ax != 771 {
		e = o
		goto e
	}
	ay = *I(p.Add(a, v(u(c))+4))
	H = i(u(ay)>>12)&1 | o
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))))
	if az&16 != 0 {
		goto u
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if aA&16 == 0 {
		e = H
		goto e
	}
u:
	e = H | 8
e:
	if s&D == 0 {
		d = e
		goto v
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 60, 4)))
	aD = Fn5219(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto w
	}
	if aD&128 != 0 {
		goto x
	}
	J = e
y:
	aF = i(*B(p.Add(a, v(u(c))+12)))
	if aF&2 != 0 {
		goto z
	}
	K = e
A:
	d = K
v:
	if d&8 != 0 {
		b = d
		goto a
	}
	L = 0
	aG = *I(p.Add(a, v(u(l0))+184))
	if aG <= 7 {
		q = L
		goto f
	}
	N = *I(p.Add(a, v(u(l0))+60))
	if N != 0 {
		goto B
	}
	O = 3760
C:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+O)), 0, 4)))
	if P == 0 {
		goto j
	}
	if N != 0 {
		goto D
	}
	Q = 3764
E:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Q)), 0, 4)))
	aI = Fn9462(m, P, 2, aH)
	a = m.M
	if aI == 0 {
		goto j
	}
	aJ = *I(p.Add(a, v(u(l0))+1768))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 20, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+140)), 4, 4)))
	S = base.B2i32(aL != 0)
F:
	if S == 0 {
		b = d
		goto a
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))))
	if aQ&1 == 0 {
		b = d
		goto a
	}
	aR = *I(p.Add(a, u(l0)))
	if aR != 0 {
		b = d
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+36))
	if T&-256 != 768 {
		b = d
		goto a
	}
	if T == 771 {
		goto G
	}
	U = d
H:
	b = U
a:
	if k != 0 {
		goto I
	}
	V = l
J:
	if b&8 != 0 {
		g = b
		goto b
	}
	W = 0
	aS = *I(p.Add(a, v(u(l0))+184))
	if aS <= 8 {
		r = W
		goto g
	}
	X = *I(p.Add(a, v(u(l0))+60))
	if X != 0 {
		goto K
	}
	Y = 3760
L:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0+Y)), 0, 4)))
	if Z == 0 {
		goto k
	}
	if X != 0 {
		goto M
	}
	aa = 3764
N:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 4)))
	aU = Fn9462(m, Z, 2, aT)
	a = m.M
	if aU == 0 {
		goto k
	}
	aV = *I(p.Add(a, v(u(l0))+1768))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+160)), 4, 4)))
	ac = base.B2i32(aX != 0)
O:
	if ac == 0 {
		g = b
		goto b
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 33, 1))))
	if a2&1 == 0 {
		g = b
		goto b
	}
	a3 = *I(p.Add(a, u(l0)))
	if a3 != 0 {
		g = b
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+36))
	if ad&-256 != 768 {
		g = b
		goto b
	}
	if ad == 771 {
		goto P
	}
	ae = b
Q:
	g = ae
b:
	*I(p.Add(a, v(u(l0))+740)) = g
	*I(p.Add(a, v(u(l0))+736)) = i(u(F)>>12) | V | 4
l:
	return
d:
	C = n
	goto r
i:
	ap = *I(p.Add(a, v(u(l0))+1768))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	A = aq + 20
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ar == 0 {
		n = f
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	n = base.B2i32(as != 0)
	goto d
n:
	x = 3768
	goto o
p:
	z = 3772
	goto q
s:
	G = E | 5
	goto t
w:
	return
x:
	J = e | 8
	goto y
z:
	K = J
	goto A
f:
	S = q
	goto F
j:
	aM = *I(p.Add(a, v(u(l0))+1768))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 20, 4)))
	R = aN + 140
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if aO == 0 {
		q = L
		goto f
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	q = base.B2i32(aP != 0)
	goto f
B:
	O = 3768
	goto C
D:
	Q = 3772
	goto E
G:
	U = d | 8
	goto H
I:
	V = l | 2
	goto J
g:
	ac = r
	goto O
k:
	aY = *I(p.Add(a, v(u(l0))+1768))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	ab = aZ + 160
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	if a0 == 0 {
		r = W
		goto g
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	r = base.B2i32(a1 != 0)
	goto g
K:
	Y = 3768
	goto L
M:
	aa = 3772
	goto N
P:
	ae = b | 8
	goto Q
}
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, g, b, j, o, D, q, E, F, G, k, H, c, r, s, t i
	var l, d, J, w, x, y, K, L, n, z, N, O, P, Q, A, R i
	var e, S, T, U, h, V, W, X, Y, B, Z, aa, ab, ac, ad, f i
	_, _, _ = E, T, ab
	C = m.G0
	g = C - 16
	m.G0 = g
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if j == 0 {
		goto f
	}
	o = Fn1701(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	if j < 4 {
		goto g
	}
	q = 28
h:
	E = Fn3238(m, l1, q, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = 1
c:
	m.G0 = g + 16
	return f
b:
	f = 0
	goto c
f:
	G = *I(p.Add(a, v(u(l0))+48))
	if G != 0 {
		goto i
	}
	c = 0
j:
	r = *I(p.Add(a, v(u(b))+8))
	if r < 1 {
		goto k
	}
	s = 0
	if 2 < u(r) {
		e = s
		goto d
	}
	t = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, u(b)))
	d = Fn1719(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		e = 0
		goto d
	}
	if 2047 < l {
		goto l
	}
	w = 160
m:
	x = *I(p.Add(a, v(u(b))+20))
	if x == 0 {
		goto n
	}
	y = d + 8
	K = Fn2817(m, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 48, 4))) = 0
	*I(p.Add(a, v(u(y))+44)) = K
n:
	if t == -1 {
		goto o
	}
	n = t
p:
	z = *I(p.Add(a, v(u(b))+8))
	if z != 1 {
		goto q
	}
	N = Fn3434(m, 0, d+8, 1, l, n, g+12, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = N
r:
	if A <= 0 {
		goto e
	}
	e = d
d:
	Fn1411(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		f = s
		goto c
	}
	T = Fn3238(m, l1, 920, e)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		f = 1
		goto c
	}
a:
	return 0
g:
	q = 920
	goto h
i:
	k = Fn1410(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	Fn1413(m, k, 988, l0)
	a = m.M
	c = k
	goto j
k:
	h = Fn1719(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h != 0 {
		goto s
	}
	Fn1411(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
l:
	w = 256
	goto m
o:
	n = w
	goto p
e:
	Fn1721(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	goto d
q:
	if z < 1 {
		goto e
	}
	P = Fn3433(m, 0, d+8, 1, l, n, g+12, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	A = P
	goto r
s:
	X = *I(p.Add(a, u(b)))
	Y = *I(p.Add(a, v(u(b))+4))
	B = Fn3298(m, h, X, Y, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn1411(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if B == 0 {
		goto t
	}
	ab = Fn3238(m, l1, 28, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = B
	goto c
t:
	Fn1721(m, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, j, k, l, f, n, d, o, q, r, s, t, w, x, y i
	var z, A, C, D, E, e, F, G, H, J, K, L, N, b, g i
	h = m.G0
	c = h - 32
	m.G0 = c
	if l1 != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	Fn2573(m, 528539, 280, 346925)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	Fn2574(m, 15, 105, 371901, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
g:
	g = 0
h:
	m.G0 = c + 32
	return g
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	g = 1
	goto h
f:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f != 49 {
		goto d
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if n != 0 {
		goto d
	}
	b = 1
	goto a
c:
	return 0
d:
	d = 1
	o = Fn9471(m, l1, 141149)
	a = m.M
	if o == 0 {
		b = d
		goto a
	}
	q = Fn9471(m, l1, 801962)
	a = m.M
	if q == 0 {
		b = d
		goto a
	}
	r = Fn9471(m, l1, 369366)
	a = m.M
	if r == 0 {
		b = d
		goto a
	}
	s = Fn9471(m, l1, 912091)
	a = m.M
	if s == 0 {
		b = d
		goto a
	}
	switch f + -78 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	switch f + -110 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if f != 48 {
		goto b
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if E != 0 {
		goto b
	}
e:
	b = 0
	goto a
b:
	e = 0
	F = Fn9471(m, l1, 383293)
	a = m.M
	if F == e {
		b = e
		goto a
	}
	G = Fn9471(m, l1, 919137)
	a = m.M
	if G == 0 {
		b = e
		goto a
	}
	H = Fn9471(m, l1, 358247)
	a = m.M
	if H == 0 {
		b = e
		goto a
	}
	J = Fn9471(m, l1, 905298)
	a = m.M
	if J == 0 {
		b = e
		goto a
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	Fn2573(m, 528539, 302, 346925)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0
	Fn2574(m, 15, 105, 371901, c+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto g
i:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if C != 79 {
		goto b
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if D == 0 {
		goto e
	}
	goto b
k:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if z != 111 {
		goto b
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if A == 0 {
		goto e
	}
	goto b
j:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if x != 78 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if y != 0 {
		goto b
	}
	b = d
	goto a
l:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if t != 110 {
		goto b
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if w == 0 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn4477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, r, s, E, F, G, H, h, J, t, w, K, j, L, x i
	var d, N, O, b, P, Q, k, l, n, R, S, y, T, U, e, V i
	var W, z, c, f, X, Y, Z, aa, ab, A, ac, ad, o, g, ae, af i
	var B, ag, ah, ai, aj, ak, al, q i
	_, _, _, _, _ = F, G, V, ah, al
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	D = Fn9558(m, C)
	a = m.M
	if base.B2i32(D == 0) == 0 {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, u(l1)))
	F = Fn9562(m, E)
	a = m.M
	if s != 0 {
		q = s
		goto b
	}
	if r != 0 {
		z = r
		c = 0
		goto f
	}
	G = Fn2576(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = Fn4476(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	e = 0
d:
	V = Fn2578(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = e
	c = e
f:
	f = Fn4481(m, l0, z, 256, 3600)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	Y = Fn4443(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		g = f
		goto i
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 531579, 797, 23146)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 6, 212, A, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn4450(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
h:
	o = 0
	if c == o {
		q = o
		goto b
	}
	g = o
i:
	ae = *I(p.Add(a, u(l1)))
	af = Fn9564(m, ae)
	a = m.M
	if base.B2i32(af == 0) == 0 {
		goto c
	}
	B = *I(p.Add(a, v(u(l1))+8))
	if B == 0 {
		goto j
	}
	ag = *I(p.Add(a, u(l1)))
	ah = Fn9562(m, ag)
	a = m.M
	Fn4450(m, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn4450(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return B
c:
	return 0
b:
	return q
a:
	return 0
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if t != 0 {
		goto k
	}
	w = 1002786
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	j = Fn4444(m, l0, w, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if j != 0 {
		goto m
	}
	k = 144
	l = 631
	n = 0
e:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531579, l, 484551)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 36, k, y, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn4450(m, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = 0
	goto d
m:
	x = 0
	d = Fn4449(m, j, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn4448(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	k = 143
	l = 637
	n = x
	goto e
k:
	w = t
	goto l
n:
	b = 0
	P = Fn4453(m, d, b, b, b, b, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = d
		goto d
	}
	k = 108
	l = 641
	n = d
	goto e
j:
	if c == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l1))+4)) = c
o:
	*I(p.Add(a, v(u(l1))+8)) = g
	ak = *I(p.Add(a, u(l1)))
	al = Fn9562(m, ak)
	a = m.M
	q = g
	goto b
}
func Fn4634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, T, b, g, U, V, W, n, G, X, Y, Z, o, aa, ab, q i
	var ac, ad, r, ae, af, ag, H, ah, J, h, ai, aj, ak, s, K, al i
	var am, an, t, w, ao, ap, aq, x, ar, as, y, at, au, z, av, aw i
	var A, ax, ay, B, L, j, az, C, D, N, aA, e, E, O, aB, k i
	var F, P, aC, l, d, aD, aE, Q, aF, R, aG, aH, aI, aJ, aK, aL i
	var aM, S, aN, c i
	_, _, _, _, _, _ = ad, af, au, aw, ay, aH
	f = 0
	if l1 == f {
		c = f
		goto a
	}
	if l2 == 0 {
		c = f
		goto a
	}
	if l3 == 0 {
		c = f
		goto a
	}
	if l1 != 0 {
		goto r
	}
	b = -1
s:
	if b < 2 {
		c = f
		goto a
	}
	g = 0
	if l1 == g {
		n = g
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if U <= g {
		n = 0
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+0)), 0, 4)))
	n = W
e:
	G = 0
	if l1 == G {
		o = G
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if X <= 1 {
		o = 0
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+4)), 0, 4)))
	o = Z
f:
	aa = Fn4611(m, l0, n, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		c = g
		goto a
	}
	q = 0
	if l1 == q {
		goto g
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ac <= q {
		goto g
	}
	ad = Fn4787(m, l1, q)
	a = m.M
g:
	r = 0
	if l1 == r {
		goto h
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ae <= r {
		goto h
	}
	af = Fn4787(m, l1, r)
	a = m.M
h:
	if l2 != 0 {
		goto t
	}
	H = -1
u:
	if b != H {
		goto d
	}
	if l3 != 0 {
		goto v
	}
	J = -1
w:
	if b != J+1 {
		goto d
	}
	h = 0
	if l2 == h {
		s = h
		goto i
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ai <= h {
		s = 0
		goto i
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+0)), 0, 4)))
	s = ak
i:
	K = 0
	if l2 == K {
		t = K
		goto j
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if al <= 1 {
		t = 0
		goto j
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am+4)), 0, 4)))
	t = an
j:
	w = 0
	if l3 == w {
		x = w
		goto k
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if ao <= w {
		x = 0
		goto k
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+0)), 0, 4)))
	x = aq
k:
	ar = Fn4612(m, l0, s, t, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		c = h
		goto a
	}
	y = 0
	if l2 == y {
		goto l
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if at <= y {
		goto l
	}
	au = Fn4787(m, l2, y)
	a = m.M
l:
	z = 0
	if l2 == z {
		goto m
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if av <= z {
		goto m
	}
	aw = Fn4787(m, l2, z)
	a = m.M
m:
	A = 0
	if l3 == A {
		goto d
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if ax <= A {
		goto d
	}
	ay = Fn4787(m, l3, A)
	a = m.M
d:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 2 {
		goto n
	}
	L = 0
	j = Fn4781(m, L, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if j == 0 {
		c = L
		goto a
	}
	C = b + -2
x:
	if C == 0 {
		goto y
	}
	D = 0
	if l1 == D {
		e = D
		goto o
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if N == 0 {
		e = D
		goto o
	}
	aA = Fn4787(m, l1, N+-1)
	a = m.M
	e = aA
o:
	E = 0
	if l2 == E {
		k = E
		goto p
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if O == 0 {
		k = E
		goto p
	}
	aB = Fn4787(m, l2, O+-1)
	a = m.M
	k = aB
p:
	F = 0
	if l3 == F {
		l = F
		goto q
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if P == 0 {
		l = F
		goto q
	}
	aC = Fn4787(m, l3, P+-1)
	a = m.M
	l = aC
q:
	if e == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	d = Fn3731(m, 20, 531642, 823)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l
	*I(p.Add(a, v(u(d))+4)) = k
	*I(p.Add(a, u(d))) = e
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	*I(p.Add(a, v(u(e))+16)) = aE | 4
	Q = *I(p.Add(a, v(u(d))+4))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	*I(p.Add(a, v(u(Q))+16)) = aF | 4
	R = *I(p.Add(a, v(u(d))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	*I(p.Add(a, v(u(R))+16)) = aG | 4
	aH = Fn4792(m, j, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	C = C + -1
	goto x
a:
	return c
r:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = T
	goto s
b:
	return 0
t:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	H = ag
	goto u
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	J = ah
	goto w
n:
	if B == 0 {
		goto z
	}
	Fn4796(m, B, 1345)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
z:
	*I(p.Add(a, v(u(l0))+8)) = base.B2i32(b != 2)
	S = 1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = aN + S
	c = S
	goto a
c:
	Fn4796(m, j, 1347)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	return 0
y:
	*I(p.Add(a, v(u(l0))+76)) = j
	aJ = Fn4651(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+76)) = B
	goto c
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, j, A, d, e, C, D, E, k, F, f, l, b, n i
	var o, g, q, G, H, r, I, J, K, s, L, N, O, t, P, c i
	var Q, R, w, S, h i
	if l4 < 11 {
		h = -1
		goto b
	}
	if l4 != l3 {
		d = l2
		e = l3
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if x == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 532353, 78, 1071369)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 4, 138, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return -1
b:
	return h
c:
	if l4 != e+1 {
		goto e
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if C == 1 {
		goto f
	}
e:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 532353, 85, 1071369)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 4, 106, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return -1
d:
	d = l2 + 1
	e = l4 + -1
	goto c
a:
	return 0
f:
	f = e + -1
	l = 1
	b = l
g:
	if e != b {
		goto h
	}
	g = f
	q = d + f + l
i:
	if g != f {
		goto j
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 532353, 105, 1071369)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 113, r, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return -1
j:
	if 7 < u(g) {
		goto k
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 532353, 110, 1071369)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 103, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return -1
l:
	b = b + 1
	goto g
m:
	Fn2571(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn2573(m, 532353, 97, 1071369)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 4, 102, s, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return -1
h:
	n = d + b
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if o == 255 {
		goto l
	}
	if o != 0 {
		goto m
	}
	g = b + -1
	q = n + 1
	goto i
k:
	c = f + (g ^ -1)
	if c <= l1 {
		goto n
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 532353, 116, 1071369)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 4, 109, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return -1
n:
	if c == 0 {
		h = c
		goto b
	}
	base.MemoryCopy(m, l0, q, c)
	h = c
	goto b
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, A, f, g, C, o, q, c, k, D, E, F, d, h, G i
	var H, J, r, K, L, N, O, s, t, P, j, Q, R, w, S, T i
	var U, V, W, x, e, X, y, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var l, ah, n i
	_ = L
	z = m.G0
	b = z - 16
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	f = -1
f:
	g = Fn4781(m, 0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	o = 0
	if o < f {
		goto h
	}
	q = o
i:
	c = 0
j:
	if q == c {
		n = g
		goto d
	}
	k = 0
	if l2 == k {
		d = k
		goto c
	}
	if c < 0 {
		d = k
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if D <= c {
		d = 0
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+c<<2)), 0, 4)))
	d = F
c:
	h = Fn5036(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 524861, 120, 795468)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 34, 524301, r, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn4796(m, g, 1474)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
d:
	m.G0 = b + 16
	return n
g:
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 524861, 114, 795468)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 34, 524303, l, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = l
	goto d
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	f = A
	goto f
a:
	return 0
h:
	q = f
	goto i
l:
	Fn3734(m, e, 524861, 142)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = c + 1
	goto j
k:
	L = Fn4792(m, g, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	s = 59
	t = Fn9470(m, O, s)
	a = m.M
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if P == s {
		goto m
	}
	j = 0
n:
	if j != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 524861, 126, 795468)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 34, 143, w, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = j + 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	V = Fn5243(m, U, l0, l1, b+4, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(d))+4))
	e = Fn3748(m, x, j-x, 524861, 133)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	y = Fn4142(m, e, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, u(h))) = y
	if y != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 524861, 137, 795468)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = e
	Fn2574(m, 34, 119, 173497, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn3734(m, e, 524861, 139)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	j = t
	goto n
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, b, c, G, g, H, r, d, k, s, t, J, w, l, n, K i
	var L, N, e, O, h, P, Q, R, S, T, x, o, U, V, y, q i
	var W, X, Y, Z, aa, ab, z, ac, ad, ae, af, A, ag, ah, ai, aj i
	var B, ak, al, C, f, am, an, ao, ap, aq, D, ar, E, as, j i
	_ = ag
	F = m.G0
	b = F - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if G == 0 {
		goto b
	}
	g = Fn4780(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	if g == 0 {
		goto c
	}
	r = 0
	d = r
	k = -1
	s = r
g:
	t = *I(p.Add(a, u(c)))
	if t != 0 {
		goto h
	}
	w = -1
i:
	if w <= d {
		goto j
	}
	l = *I(p.Add(a, u(c)))
	n = 0
	if l == n {
		e = n
		goto d
	}
	if d < 0 {
		e = n
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if K <= d {
		e = 0
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+d<<2)), 0, 4)))
	e = N
d:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if O == k {
		x = k
		o = s
		goto f
	}
	h = Fn4780(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	Q = Fn4792(m, g, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto k
	}
	Fn4778(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
c:
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 529626, 282, 432957)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	D = 0
	Fn2574(m, 13, 524303, D, D)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	E = g
l:
	Fn4796(m, E, 1668)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
m:
	j = -1
e:
	m.G0 = b + 16
	return j
b:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if l1 == 0 {
		j = f
		goto e
	}
	if f == 0 {
		goto n
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	base.MemoryCopy(m, am, an, f)
n:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = ao + f
	j = f
	goto e
a:
	return 0
j:
	y = -1
	q = Fn1123(m, b+12, 0, 9603944, y, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Y = Fn1491(m, X, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	Fn2571(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn2573(m, 529626, 271, 432957)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 13, 524295, z, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(b))+12))
	E = ad
	goto l
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = J
	goto i
f:
	U = Fn4792(m, o, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		d = d + 1
		k = x
		s = o
		goto g
	}
	goto c
k:
	T = *I(p.Add(a, v(u(e))+8))
	x = T
	o = h
	goto f
o:
	ae = *I(p.Add(a, v(u(c))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	*I(p.Add(a, v(u(b))+8)) = af
	A = -1
	ag = Fn1123(m, b+12, b+8, 9603944, A, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, v(u(b))+12))
	Fn4796(m, ai, 1668)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	B = 0
	*I(p.Add(a, v(u(c))+4)) = B
	if q < B {
		j = q
		goto e
	}
	ak = Fn5611(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto m
	}
	goto b
	goto b
}
func Fn6933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, k, A, l, d, B, C, n, D, E, o, F, q, r, G i
	var H, e, K, s, L, N, O, t, P, Q, f, R, S, T, U, g i
	var V, W, X, w, Y, Z, aa, ab, ac, h, ad, b i
	var x, y j
	z = m.G0
	c = z - 16
	m.G0 = c
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != 0 {
		goto g
	}
	l = 0
h:
	d = 1
	if l1 == 0 {
		b = d
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if B == 0 {
		b = d
		goto b
	}
	C = Fn3819(m, l1, 66308)
	a = m.M
	if C == 0 {
		goto d
	}
	n = l0 + 32
	D = Fn5717(m, n, l1, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o != 0 {
		goto i
	}
	r = 0
j:
	if r == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 532211, 270, 132897)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 183, e, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = e
b:
	m.G0 = c + 16
	return b
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	l = A
	goto h
c:
	b = 0
	goto b
d:
	s = Fn3819(m, l1, 1047353)
	a = m.M
	if s == 0 {
		goto k
	}
	L = Fn3822(m, s, c+12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = base.B2i32(O == 0)
k:
	t = Fn3819(m, l1, 116464)
	a = m.M
	if t == 0 {
		goto l
	}
	P = Fn6935(m, l0+4, l0+8, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
l:
	f = Fn3819(m, l1, 84770)
	a = m.M
	if f == 0 {
		goto e
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if R == 0 {
		goto f
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if 15 < u(S) {
		goto f
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 532211, 293, 132897)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 57, 112, g, g)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		b = g
		goto b
	}
a:
	return 0
i:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	q = 1
	r = i(u(F)>>(uint(q)%32)) & q
	goto j
e:
	w = Fn3819(m, l1, 227442)
	a = m.M
	if w == 0 {
		b = d
		goto b
	}
	Y = Fn3845(m, w, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto c
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if aa != 0 {
		goto m
	}
	y = 1
n:
	if v(y) <= v(x) {
		goto o
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 532211, 305, 132897)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 123, h, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = h
	goto b
f:
	W = Fn6935(m, l0+12, l0+16, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto c
	}
	goto e
o:
	*J(p.Add(a, v(u(l0))+24)) = x
	b = d
	goto b
m:
	y = 1000
	goto n
}
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, b, x, f, y, z, A, B, C, l, D, E, F, G, n, H i
	var K, d, L, N, O, P, Q, c, R, k, S, T, U, o, q, V i
	var r, W, X, Y, Z, g, h, aa, ab, ac, s, ad, e i
	var t, ae, af j
	w = m.G0
	b = w - 80
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if x != 1 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = y
	e = 1
b:
	m.G0 = b + 80
	return e
d:
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 525616, 682, 375897)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 57, 125, s, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = -2
	goto b
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if u(A) <= u(z) {
		goto f
	}
	Fn2571(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn2573(m, 525616, 629, 252418)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 57, 142, 309219, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = l
	goto b
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if l4 == E {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 525616, 633, 252418)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 57, 158, 29728, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		e = n
		goto b
	}
a:
	return 0
g:
	K = *I(p.Add(a, u(l0)))
	d = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = -1
	*I(p.Add(a, v(u(d))+12)) = l4
	*I(p.Add(a, v(u(d))+8)) = l3
	*I(p.Add(a, v(u(d))+4)) = 5
	*I(p.Add(a, u(d))) = 532576
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = t
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = L
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = af
	N = *I(p.Add(a, v(u(l0))+8))
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 76, 4)))
	Q = *I(p.Add(a, v(u(l0))+12))
	c = Fn2254(m, N, P, 1, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	k = 0
	S = Fn2261(m, c, b+32, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto i
	}
	Fn2255(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
h:
	o = 0
	g = o
	h = o
c:
	Fn2255(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = g
	goto b
i:
	q = Fn7040(m, K)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if q == 0 {
		g = k
		h = c
		goto c
	}
	r = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn7041(m, l0, l1, r, c, r, W, l3, q)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		g = k
		h = c
		goto c
	}
	Z = *I(p.Add(a, v(u(f))+16))
	*I(p.Add(a, u(l2))) = Z
	g = 1
	h = c
	goto c
}
func Fn7356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, aj, j, c, x, E, F, ak, G, H, f, al, am, J, K, L i
	var k, l, y, N, O, an, P, Q, z, R, S, ao, T, U, n, ap i
	var aq, o, q, d, ar, as, at, r, V, W, X, A, Y, s, C, D i
	var Z, aa, au, ab, ac, ad, ae, g, h, af, ag, ah, av, aw, ax, ay i
	var ai, t, az, aA, e i
	w = 0
	aj = m.G0
	j = aj - 16
	m.G0 = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if l3 == w {
		k = l3
		l = w
		goto c
	}
	if l4 == 0 {
		k = l3
		l = w
		goto c
	}
	x = 0
	E = 1
d:
	F = c + 75 + x
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	G = E + ak
	*B(p.Add(a, u(F))) = b(G)
	H = x + -1
	if H != -16 {
		x = H
		E = i(u(G) >> 8)
		goto d
	}
	f = 0
	al = Fn7369(m, l0, l3, l4, f, f, f, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = f
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if J != 0 {
		goto e
	}
	K = l4
f:
	if J != 0 {
		goto g
	}
	L = l3
h:
	k = L
	l = K
c:
	y = 0
	N = 1
i:
	O = c + 75 + y
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	P = N + an
	*B(p.Add(a, u(O))) = b(P)
	Q = y + -1
	if Q != -16 {
		y = Q
		N = i(u(P) >> 8)
		goto i
	}
	if l2 != 0 {
		goto j
	}
	z = 0
	R = 1
k:
	S = c + 75 + z
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	T = R + ao
	*B(p.Add(a, u(S))) = b(T)
	U = z + -1
	if U != -16 {
		z = U
		R = i(u(T) >> 8)
		goto k
	}
	n = 0
	ap = Fn7369(m, l0, k, l, n, n, n, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = ap
b:
	m.G0 = j + 16
	return e
a:
	return 0
e:
	K = 1
	goto f
g:
	L = 0
	goto h
j:
	if l2 == 0 {
		goto l
	}
	base.MemoryFill(m, l1, i(0), l2)
l:
	o = l1
	q = l2
m:
	d = 0
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	as = Fn2723(m, ar, d, d, d, c+60, -1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		e = d
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	V = 24
	W = 65280
	X = 8
	A = r<<(uint(V)%32) | r&W<<(uint(X)%32) | (i(u(r)>>(uint(X)%32))&W | i(u(r)>>(uint(V)%32)))
	Y = 1073741824
	if u(q) < u(Y) {
		goto n
	}
	s = Y
o:
	C = A + i(u(s+15)>>4)
	if u(C) < u(A) {
		goto p
	}
	g = C
	h = s
q:
	af = 24
	ag = 65280
	ah = 8
	*I(p.Add(a, v(u(c))+72)) = g<<(uint(af)%32) | g&ag<<(uint(ah)%32) | (i(u(g)>>(uint(ah)%32))&ag | i(u(g)>>(uint(af)%32)))
	av = *I(p.Add(a, v(u(c))+4))
	aw = Fn2724(m, av, o, j+12, o, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = d
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	if ay != h {
		e = d
		goto b
	}
	ai = q - h
	if ai != 0 {
		o = o + h
		q = ai
		goto m
	}
	t = 0
	az = Fn7369(m, l0, k, l, t, t, t, t)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = az
	goto b
p:
	D = 0
	Z = 1
r:
	aa = c + 71 + D
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	ab = Z + au
	*B(p.Add(a, u(aa))) = b(ab)
	ac = D + -1
	if ac != -12 {
		D = ac
		Z = i(u(ab) >> 8)
		goto r
	}
	ad = 0
	if C != 0 {
		goto s
	}
	ae = s
t:
	g = ad
	h = ae
	goto q
n:
	s = q
	goto o
s:
	ae = ad - A<<4
	goto t
}
func Fn7760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var F, b, f, r, G, s, d, g, t, H, w, K, e, L, h, n i
	var x, N, y, O, c, l, k, o, P, q, Q, R, S, z, T, U i
	var V, W, A, C, D i
	var X, Y, Z, aa, ab, ac, ad, ae, E, af, ag j
	F = m.G0
	b = F - 160
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = l1
	if l4 != 0 {
		goto b
	}
	A = 1
c:
	m.G0 = b + 160
	return A
b:
	if l3 != 0 {
		goto d
	}
	d = b + 32
e:
	if l2 == 0 {
		e = d
		goto f
	}
	g = b + 12
	t = 0
	if l2 == t {
		w = t
		goto g
	}
	H = Fn9478(m, l2)
	a = m.M
	w = H
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = -1
	*I(p.Add(a, v(u(g))+12)) = w
	*I(p.Add(a, v(u(g))+8)) = l2
	*I(p.Add(a, v(u(g))+4)) = 4
	*I(p.Add(a, u(g))) = 389963
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 4))) = K
	C = 20
	X = *J(p.Add(a, base.MemoryEA(m, v(u(b+C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = X
	Y = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Y
	e = d + C
f:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if L == 0 {
		c = e
		goto h
	}
	h = b + 12
	n = l0 + 4
	x = 0
	if n == x {
		y = x
		goto i
	}
	N = Fn9478(m, n)
	a = m.M
	y = N
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = y
	*I(p.Add(a, v(u(h))+8)) = n
	*I(p.Add(a, v(u(h))+4)) = 4
	*I(p.Add(a, u(h))) = 384686
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = O
	D = 20
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aa
	c = e + D
h:
	l = b + 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l))+8)) = b + 156
	*I(p.Add(a, v(u(l))+4)) = 1
	*I(p.Add(a, u(l))) = 392301
	k = b + 12
	o = b + 28
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = P
	q = b + 20
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ab
	ac = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ac
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	R = *I(p.Add(a, u(l4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = -1
	*I(p.Add(a, v(u(k))+12)) = R
	*I(p.Add(a, v(u(k))+8)) = Q
	*I(p.Add(a, v(u(k))+4)) = 5
	*I(p.Add(a, u(k))) = 538467
	S = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = S
	z = 28
	ad = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = ad
	ae = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = ae
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(b+z)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = E
	T = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = T
	af = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = af
	ag = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = ag
	U = m.T0[l5].(func(*base.Module, i, i) i)(m, b+32, l6)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn1490(m, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	A = U
	goto c
d:
	f = b + 32
	r = 0
	if l3 == r {
		s = r
		goto j
	}
	G = Fn9478(m, l3)
	a = m.M
	s = G
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = -1
	*I(p.Add(a, v(u(f))+12)) = s
	*I(p.Add(a, v(u(f))+8)) = l3
	*I(p.Add(a, v(u(f))+4)) = 4
	*I(p.Add(a, u(f))) = 390063
	d = b + 52
	goto e
a:
	return 0
}
func Fn7763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, b, y, e, z, j, g, c, A, B, C, D, E, k, F, G i
	var H, J, K, L, N, O, P, Q, R, l, S, T, U, V, n, W i
	var o, f, q, d, X, Y, Z, aa, r, ab, h, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, s, ar, t, as, at, w i
	_, _, _, _, _, _, _, _, _ = G, N, P, U, ac, af, ak, am, ao
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = Fn5701(m, y, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = j
	*I(p.Add(a, v(u(b))+12)) = j
	g = 0
	if e == g {
		h = g
		goto d
	}
	c = Fn1489(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	B = Fn1491(m, c, 16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
g:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 526880, 174, 433350)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 9, 524295, k, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = c
d:
	ac = Fn1260(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn1490(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = g
i:
	m.G0 = b + 32
	return w
a:
	return 0
e:
	ar = *I(p.Add(a, v(u(b))+16))
	if ar != 0 {
		goto j
	}
	t = 1010958
k:
	as = Fn7760(m, l0, 2, 532860, t, s, l3, l4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	w = as
	goto i
f:
	Fn1490(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	s = 0
	goto e
b:
	ao = Fn1260(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
l:
	af = Fn2576(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, v(u(c))+4))
	ai = Fn1271(m, e, ah+16, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn2578(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn1260(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if ai != d {
		goto f
	}
	s = c
	goto e
h:
	G = Fn2576(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	K = Fn1271(m, e, J, 16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn2578(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if K != 16 {
		goto b
	}
	P = Fn2576(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = R
	l = 16
	S = Fn6309(m, b+28, l, b+20, b+24, b+l, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn2578(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if S < 1 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+24))
	W = *I(p.Add(a, v(u(b))+16))
	o = *I(p.Add(a, v(u(b))+12))
	f = i(u(n+7) >> 3)
	if W == 0 {
		goto m
	}
	if o == 0 {
		goto n
	}
	d = f*3 + 44
c:
	if 102400 < u(d) {
		goto b
	}
	X = Fn1491(m, c, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn2573(m, 526880, 199, 433350)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 9, 524295, r, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = c
	goto d
m:
	if o == 0 {
		goto o
	}
	d = f + 4
	goto c
n:
	d = f<<1 + 64
	goto c
o:
	q = 4
	d = f<<1 + i(u(n+15)>>(uint(q)%32))*5 + q
	goto c
j:
	t = 1010989
	goto k
}
func Fn8114(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 12, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8116(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8118(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8120(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8122(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8124(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8126(m *base.Module, l0 int32, l1 int64) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, j) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8128(m *base.Module, l0 int32, l1 int64) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 28, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, j) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8129(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var n, c, o, q, r, s, t, w, f, x, y, z, A, C, D, E i
	var F, e, G, H, J, K, g, L, N, O, h, P, Q, R, S, T i
	var U, V, k, W, X, Y, Z, aa, ab, l, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax j
	_, _, _, _, _, _, _, _, _, _ = o, w, z, C, K, R, T, af, ai, ar
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn8111(m, c+4, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if r != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	w = Fn8422(m, c+12, l0+t+28)
	a = m.M
	f = Fn8427(m, c+12, 17640096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	C = Fn8423(m, c+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, u(l0)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-12)), 0, 4)))
	e = l0 + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))))
	if H != 1 {
		goto g
	}
	J = *I(p.Add(a, v(u(e))+76))
	k = J
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i, d) i)(m, f, G, e, base.I32_extend8_s(k), l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+-12)), 0, 4)))
	l = l0 + ab
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Fn8069(m, l, ac|5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ar = Fn8112(m, c+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
i:
	m.G0 = c + 16
	return l0
c:
	ah = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	if ah == 0 {
		goto j
	}
	m.ExcPending = 1
b:
	return 0
a:
	ae = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	af = Fn8112(m, c+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto c
f:
	y = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = Fn8423(m, c+12)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
g:
	K = Fn8422(m, c+12, e+28)
	a = m.M
	g = Fn8427(m, c+12, 17640416)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto e
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 28, 4)))
	h = m.T0[O].(func(*base.Module, i, i) i)(m, g, 32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	T = Fn8423(m, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+76)) = h
	V = 1
	*B(p.Add(a, v(u(e))+80)) = b(V)
	k = h
	goto h
e:
	Q = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn8423(m, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
j:
	m.G0 = c
	ai = Fn9042(m, i(aw))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+-12)), 0, 4)))
	Fn8073(m, l0+al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto k
	}
	Fn9043(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto i
k:
	an = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		{
			m.ExcTag = u(an)
			m.ExcVals[0] = v(ax)
			m.ExcPending = 1
		}
		goto b
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8134(m *base.Module, l0 int32, l1 int32) int32 {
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
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	X = m.T0[W].(func(*base.Module, i, i, i, i, i) i)(m, e, F, d, base.I32_extend8_s(h), l1)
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
func Fn8148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, H, J, K, l, w, L, x, N, y, O, f, P, Q, z, c i
	var R, g, T, n, U, V, W, X, Y, Z, aa, ab, A, ac, ad, h i
	var ae, d, af, C, D, E, F, o, k, G, q, r, ag, ah, ai, s i
	var aj, ak, al, am, t i
	var an j
	_, _, _, _ = R, U, X, ae
	e = l1
	H = m.G0
	if e == -1 {
		return 0
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if l == w {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	o = L
	k = l
	G = w
e:
	q = k + 1
	if u(q) < u(o) {
		goto f
	}
	r = q
g:
	*I(p.Add(a, v(u(l0))+44)) = r
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if ag&8 == 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+16)) = r
	ah = *I(p.Add(a, v(u(l0))+32))
	ai = i(*S(p.Add(a, v(u(l0))+43)))
	if ai < 0 {
		goto i
	}
	s = l0 + 32
j:
	*I(p.Add(a, v(u(l0))+8)) = s
	*I(p.Add(a, v(u(l0))+12)) = s + (K - J)
h:
	if k != G {
		goto k
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 52, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, l0, e&255)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
b:
	return t
d:
	x = -1
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if N&16 == 0 {
		t = x
		goto b
	}
	y = *I(p.Add(a, v(u(l0))+20))
	O = *I(p.Add(a, v(u(l0))+44))
	f = l0 + 32
	Fn7959(m, f, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+40))
	z = Q&2147483647 + -1
	c = i(*S(p.Add(a, v(u(l0))+43)))
	R = base.B2i32(c < 0)
	if c < 0 {
		goto l
	}
	g = 10
m:
	T = *I(p.Add(a, v(u(l0))+36))
	if c < 0 {
		goto n
	}
	n = c
o:
	if u(g) <= u(n) {
		goto p
	}
	U = Fn7960(m, f, g-n, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
q:
	ad = *I(p.Add(a, v(u(l0))+32))
	h = i(*S(p.Add(a, v(u(l0))+43)))
	ae = base.B2i32(h < 0)
	if h < 0 {
		goto r
	}
	d = f
s:
	*I(p.Add(a, v(u(l0))+20)) = d
	af = *I(p.Add(a, v(u(l0))+36))
	if h < 0 {
		goto t
	}
	C = h
u:
	D = d + C
	*I(p.Add(a, v(u(l0))+28)) = D
	E = d + (O - y)
	*I(p.Add(a, v(u(l0))+44)) = E
	F = d + (l - y)
	*I(p.Add(a, v(u(l0))+24)) = F
	o = E
	k = F
	G = D
	goto e
p:
	if -1 < c {
		goto v
	}
	*I(p.Add(a, v(u(l0))+36)) = z
	aa = *I(p.Add(a, v(u(l0))+32))
	A = aa
w:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A+g)), 0, 1))) = b(ac)
	goto q
c:
	W = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	if W == 0 {
		goto x
	}
	m.ExcPending = 1
a:
	return 0
l:
	g = z
	goto m
n:
	n = T
	goto o
x:
	m.G0 = H
	X = Fn9042(m, i(an))
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	t = x
	goto b
v:
	ab = 10
	*B(p.Add(a, v(u(l0))+43)) = b(ab)
	A = f
	goto w
r:
	d = ad
	goto s
t:
	C = af
	goto u
f:
	r = o
	goto g
i:
	s = ah
	goto j
k:
	*I(p.Add(a, v(u(l0))+24)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	t = e & 255
	goto b
}
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, J, K, k, L, N, O, P, Q, l, d, n, o, q, R, r i
	var S, T, U, V, s, e, f, t, w, x, W, X, Y, c, g, y i
	var z, Z, A, aa, ab, ac, ad, C, h, j, D, E, F, ae, af, ag i
	var ah, G i
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	if H != K {
		goto f
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if k != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	*I(p.Add(a, v(u(l1))+16)) = l2
	*I(p.Add(a, v(u(l1))+36)) = 1
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	*I(p.Add(a, v(u(l1))+20)) = L
	return
a:
	return
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	n = 1
	o = d & n
	q = *I(p.Add(a, v(u(l0))+12))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 55, 1))))
	if R != n {
		goto h
	}
	r = d >> 8
	if o != 0 {
		goto i
	}
	e = l2
	f = r
b:
	t = *I(p.Add(a, v(u(l0))+16))
	w = 2
	if d&w != 0 {
		goto j
	}
	x = w
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	m.T0[X].(func(*base.Module, i, i, i, i))(m, t, l1, f+e, x)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if u(q) < 2 {
		goto a
	}
	c = l0 + 24
l:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	y = 1
	z = g & y
	Z = i(*B(p.Add(a, v(u(l1))+55)))
	if Z != y {
		goto m
	}
	A = g >> 8
	if z != 0 {
		goto n
	}
	h = A
	j = l2
c:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	E = 2
	if g&E != 0 {
		goto o
	}
	F = E
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 28, 4)))
	m.T0[af].(func(*base.Module, i, i, i, i))(m, D, l1, h+j, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	ah = i(*B(p.Add(a, v(u(l1))+54)))
	if ah != 0 {
		goto a
	}
	G = c + 8
	if u(G) < u(l0+q<<3+16) {
		c = G
		goto l
	}
	goto a
g:
	N = *I(p.Add(a, v(u(l1))+20))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if N != O {
		goto e
	}
	P = *I(p.Add(a, v(u(l1))+16))
	if P != l2 {
		goto e
	}
	Q = *I(p.Add(a, v(u(l1))+24))
	if Q != 2 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+24)) = l3
	return
e:
	l = 1
	*B(p.Add(a, v(u(l1))+54)) = b(l)
	*I(p.Add(a, v(u(l1))+24)) = 2
	*I(p.Add(a, v(u(l1))+36)) = k + l
	return
h:
	if o != 0 {
		goto q
	}
	e = l2
	f = d >> 8
	goto b
i:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S+r)), 0, 4)))
	e = l2
	f = T
	goto b
q:
	U = *I(p.Add(a, v(u(l0))+16))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = V
	s = 0
	e = s
	f = s
	goto b
j:
	x = l3
	goto k
d:
	return
m:
	if z != 0 {
		goto r
	}
	h = g >> 8
	j = l2
	goto c
n:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa+A)), 0, 4)))
	h = ab
	j = l2
	goto c
r:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4))) = ad
	C = 0
	h = C
	j = C
	goto c
o:
	F = l3
	goto p
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, e, f, t, w, x, g, y, h, z, d, A, k, B, l i
	var C, n, D, E, F, o, b i
	var q, r j
	s = m.G0
	c = s - 32
	m.G0 = c
	e = -1
	switch l1 + e {
	case 0:
		f = Fn9162(m, l0, c+8)
		a = m.M
		if f == 0 {
			w = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))))
			b = w & 1
		} else {
			t = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(t+28)), 0, 4))) = f
			b = -1
		}
	case 1:
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2 + 4
		x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		g = Fn9163(m, l0, x&1)
		a = m.M
		if g != 0 {
			y = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(y+28)), 0, 4))) = g
			b = -1
		} else {
			b = 0
		}
	case 2:
		h = Fn9120(m, l0, c+8)
		a = m.M
		if h == 0 {
			q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			r = q & 64
			d = i(*H(p.Add(a, v(u(c))+10)))
			if q&16386 == 0 {
				if r == 0 {
					b = d | 134217728
				} else {
					b = d | 268435456
				}
			} else {
				if r == 0 {
					b = d | 67108864
				} else {
					b = d | 335544320
				}
			}
		} else {
			z = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(z+28)), 0, 4))) = h
			b = -1
		}
	case 3:
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2 + 4
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		k = Fn9121(m, l0, A&4095)
		a = m.M
		if k != 0 {
			B = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(B+28)), 0, 4))) = k
			b = -1
		} else {
			b = 0
		}
	case 4, 5:
		l = 4
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l2 + l
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		n = Fn9149(m, l0, C, base.B2i32(l1 == 6), c+l)
		a = m.M
		if n == 0 {
			E = *I(p.Add(a, v(u(c))+4))
			b = E
		} else {
			D = m.G1
			*I(p.Add(a, base.MemoryEA(m, v(u(D+28)), 0, 4))) = n
			b = -1
		}
	default:
		F = m.G1
		o = 28
		*I(p.Add(a, base.MemoryEA(m, v(u(F+o)), 0, 4))) = o
		b = e
	}
	m.G0 = c + 32
	return b
}
func Fn9263(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, W, c, q, X, n, Y, l, z, Z, aa, o, ab, A, C, ac i
	var ad, ae, af, ag, d, D, r, ah, s, ai, aj, E, F, ak, al, am i
	var an, ao, G, ap, e, t, aq, H, ar, f, K, L, as, N, O, P i
	var at, Q, au, g, R, w, av, x, aw, ax, S, T, ay, az, aA, aB i
	var aC, U, aD, V i
	var h, aE, aF, aG, aH, aI, aJ, aK j
	_, _, _, _ = al, an, az, aB
	y = 0
	W = m.G0
	c = W - 128
	m.G0 = c
	q = Fn9209(m, 289648, 1140850688, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if q < 0 {
		V = y
		goto e
	}
	n = c + 4
	Y = m.G0
	l = Y - 32
	m.G0 = l
	z = Fn9150(m, l+8)
	a = m.M
	if z == 0 {
		goto f
	}
	Z = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+28)), 0, 4))) = z
b:
	m.G0 = l + 32
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 4))) = ad
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+112)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 8))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aI
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = aK
	ae = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+16)) = ae&-12 | 2
	af = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = af&-449 | 256
	ag = m.G0
	d = ag - 32
	m.G0 = d
	D = Fn9150(m, d+8)
	a = m.M
	if D != 0 {
		F = D
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 12, 4)))
	ah = i(u(r&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 29, 1))) = b(ah)
	s = 1
	ai = i(u(r)>>(uint(s)%32)) & s
	*B(p.Add(a, v(u(d))+28)) = b(ai)
	aj = i(u(r)>>3) & s
	*B(p.Add(a, v(u(d))+27)) = b(aj)
	E = Fn9151(m, d+8)
	a = m.M
	if E != 0 {
		F = E
		goto c
	}
g:
	m.G0 = d + 32
	al = Fn9391(m, l0, 14761856)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9376(m, 14761856)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = 0
	ap = m.G0
	e = ap - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 128
	*I(p.Add(a, v(u(e))+8)) = 17643504
	t = Fn9128(m, q, e+8, 1, e+4)
	a = m.M
	if t == G {
		goto h
	}
	aq = m.G1
	if t == 76 {
		goto i
	}
	H = t
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = H
	f = -1
k:
	m.G0 = e + 16
	if f < 0 {
		Q = G
		goto l
	}
	K = 0
	if f == K {
		P = K
		goto m
	}
	L = f + -1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[0]))), 0, 1))))
	if as == 10 {
		goto n
	}
	N = f
o:
	if f == 128 {
		goto p
	}
	O = N
q:
	P = O
m:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(P+i(k[1]))), 0, 1))) = b(at)
	Q = 17643504
l:
	au = m.G0
	g = au - 32
	m.G0 = g
	R = Fn9150(m, g+8)
	a = m.M
	if R != 0 {
		T = R
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 12, 4)))
	av = i(u(w&128) >> 7)
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 29, 1))) = b(av)
	x = 1
	aw = i(u(w)>>(uint(x)%32)) & x
	*B(p.Add(a, v(u(g))+28)) = b(aw)
	ax = i(u(w)>>3) & x
	*B(p.Add(a, v(u(g))+27)) = b(ax)
	S = Fn9151(m, g+8)
	a = m.M
	if S != 0 {
		T = S
		goto d
	}
r:
	m.G0 = g + 32
	az = Fn9391(m, l0, 14761856)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9376(m, 14761856)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	U = Fn9118(m, q)
	a = m.M
	if U != 0 {
		goto s
	}
t:
	V = Q
e:
	m.G0 = c + 128
	return V
a:
	return 0
f:
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = h
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 27, 1))))
	if aa == 1 {
		goto u
	}
	o = 32769
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = o
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 1))))
	if ab != 1 {
		C = o
		goto w
	}
	A = o | 2
	*I(p.Add(a, v(u(n))+12)) = A
	C = A
w:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 29, 1))))
	if ac != 1 {
		goto b
	}
	*I(p.Add(a, v(u(n))+12)) = C | 128
	goto b
u:
	o = 32841
	goto v
c:
	ak = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ak+28)), 0, 4))) = F
	goto g
h:
	ar = *I(p.Add(a, v(u(e))+4))
	f = ar
	goto k
i:
	H = 8
	goto j
n:
	N = L
	goto o
p:
	O = L
	goto q
d:
	ay = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+28)), 0, 4))) = T
	goto r
s:
	aD = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aD+28)), 0, 4))) = U
	goto t
}
func Fn9578(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var y, z, d, A, ab, e, l, B, ac, f, n, C, ad, g, D, b i
	var o, E, F, G, q, H, c, J, ae, r, K, L, N, O, h, af i
	var P, Q, ag, R, s i
	var T, U, V, t, W, w, X, Y, x, Z, aa j
	y = -1
	if v(l0+-67908586878892801) < 18310926899920143615 {
		s = y
	} else {
		T = l0 + -951868800
		U = 86400
		V = base.I64_div_s(T, U)
		t = T - V*U
		W = 63
		w = t>>(uint(W)%64) + V
		X = 146097
		Y = base.I64_div_s(w, X)
		x = w - Y*X
		z = base.I32_wrap_i64(x)
		if x < 0 {
			d = z + 146097
		} else {
			d = z
		}
		A = 36524
		ab = base.I32_div_u_s(d, A)
		if u(d+-146096) < u(A) {
			e = 3
		} else {
			e = ab
		}
		l = e*-36524 + d
		B = 1461
		ac = base.I32_div_s(l, B)
		if u(l+-36525) < u(B) {
			f = 24
		} else {
			f = ac
		}
		n = f*-1461 + l
		C = 365
		ad = base.I32_div_s(n, C)
		if u(n+-1460) < u(C) {
			g = 3
		} else {
			g = ad
		}
		D = 31
		Z = base.I64_rem_s(w+3, j(7))
		b = g*-365 + n
		if b < D {
			c = 0
			J = b
		} else {
			o = 0
			E = D
			F = b
			for {
				G = o + 1
				q = F - E
				H = i(*S(p.Add(a, base.MemoryEA(m, v(u(o+i(k[2]))), 0, 1))))
				if H <= q {
					o = G
					E = H
					F = q
					continue
				}
				break
				break
			}
			c = G
			J = q
		}
		ae = base.B2i32(9 < u(c))
		aa = (x>>(uint(W)%64)+Y)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ae)
		if v(aa+-2147483548) < 18446744069414584320 {
			s = y
		} else {
			r = 0
			if b < 306 {
				K = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
			} else {
				K = b + -306
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4))) = K
			L = base.I32_wrap_i64(Z)
			if Z < 0 {
				N = L + 7
			} else {
				N = L
			}
			*I(p.Add(a, v(u(l1))+24)) = N
			*I(p.Add(a, v(u(l1))+12)) = J + 1
			O = base.I32_wrap_i64(t)
			if t < 0 {
				h = O + 86400
			} else {
				h = O
			}
			af = base.I32_div_u_s(h, i(3600))
			*I(p.Add(a, v(u(l1))+8)) = af
			*I(p.Add(a, v(u(l1))+20)) = base.I32_wrap_i64(aa) + 100
			P = 60
			Q = base.I32_div_u_s(h, P)
			ag = base.I32_rem_u_s(Q, P)
			*I(p.Add(a, v(u(l1))+4)) = ag
			if 9 < u(c) {
				R = c + -12
			} else {
				R = c
			}
			*I(p.Add(a, v(u(l1))+16)) = R + 2
			*I(p.Add(a, u(l1))) = h - Q*60
			s = 0
		}
	}
	return s
}
func Fn11035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, R, c, x, y, d, S, T, V, z, W, X, A, C, l, Y i
	var Z, e, aa, ab, ac, ad, D, g, E, F, n, ae, af, k, ag, ah i
	var ai, G, aj, ak, al, K, am, an, ao, ap, aq, o, L, ar, as, N i
	var O, at, au, av, P, q, Q, aw, ax, ay, az, aA, r, s, aB, aC i
	var aD, t, aE, aF, aG i
	var aH, f, aI, aJ j
	_, _, _ = aa, ar, aw
	w = 0
	R = m.G0
	c = R - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = w
	*B(p.Add(a, v(u(c))+28)) = b(w)
	x = 80
	*I(p.Add(a, v(u(c))+24)) = x
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = x
	y = c + 32
	*I(p.Add(a, v(u(c))+12)) = y
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if l3 == d {
		goto d
	}
	if d == 0 {
		goto d
	}
	if d == 15060140 {
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	V = Fn9471(m, S, T)
	a = m.M
	if V == 0 {
		goto d
	}
	z = 1
	if l3 != 15060140 {
		e = z
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	X = base.I32_rem_u_s(l2, W)
	if X != 0 {
		e = z
		goto a
	}
d:
	A = 0
	if l3 != 15060140 {
		e = A
		goto a
	}
	if d == 15060140 {
		e = A
		goto a
	}
	C = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	if 2 < u(l) {
		e = C
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4)))
	if l != Y {
		e = C
		goto a
	}
	Z = base.I32_rem_u_s(l2, l)
	e = base.B2i32(Z != 0)
a:
	if e == 0 {
		g = l1
		E = l2
		F = y
		n = d
		goto g
	}
	aa = Fn28755(m, c+12, l1, l2, l3, d, c+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *I(p.Add(a, v(u(c))+16))
	ad = *I(p.Add(a, v(u(l0))+144))
	D = *I(p.Add(a, v(u(c))+12))
	g = D
	E = ac
	F = D
	n = ad
g:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	k = m.T0[af].(func(*base.Module, i, i, i) i)(m, n, g, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	ai = *I(p.Add(a, v(u(l0))+144))
	G = Fn27604(m, ah, g, k, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if G != 0 {
		r = G
		s = 0
		goto f
	}
	if 5 < u(k) {
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 108, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 80, 4)))
	K = m.T0[al].(func(*base.Module, i, i, i, i, i, i) i)(m, l3, g, k, 10, c+8, c+124)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, v(u(c))+124))
	if an != 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(c))+8))
	if ao != g+k {
		goto e
	}
	ap = *I(p.Add(a, v(u(l0))+160))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	if u(aq) < u(K) {
		goto e
	}
	N = 0
	O = K
i:
	at = m.G1
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at+384)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 6244, 4)))
	if av != 0 {
		goto j
	}
	P = 0
k:
	r = O
	s = P
f:
	f = base.I64_extend_i32_u(r)
	aB = *I(p.Add(a, v(u(l0))+156))
	switch aB + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	case 7:
		goto p
	}
c:
	aG = i(*B(p.Add(a, v(u(c))+28)))
	if aG != 1 {
		goto q
	}
	Fn9058(m, F)
	a = m.M
q:
	m.G0 = c + 128
	return s
b:
	ay = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if az != 1 {
		goto r
	}
	aA = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aA)
	a = m.M
r:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	return 0
h:
	q = 0
	Q = 1
	aw = Fn10626(m, l0, Q, 1265, Q, q, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	r = 0
	s = q
	goto f
e:
	o = 0
	L = 1
	ar = Fn10626(m, l0, L, 1265, L, o, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	N = 4
	O = o
	goto i
j:
	P = N
	goto k
p:
	aF = *I(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8))) = f
	goto c
o:
	aE = *I(p.Add(a, v(u(l0))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4))) = u(f)
	goto c
n:
	t = *I(p.Add(a, v(u(l0))+4))
	aI = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 2, 1))) = b(aI)
	aJ = j(v(f) >> 8)
	*B(p.Add(a, v(u(t))+1)) = b(aJ)
	*B(p.Add(a, u(t))) = b(f)
	goto c
m:
	aD = *I(p.Add(a, v(u(l0))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 2))) = h(f)
	goto c
l:
	aC = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(f)
	goto c
}
func Fn12177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, aF, c, Y, Z, aG, aH, aa, aI, ab, aJ, aK, aL, aM, ac, aN i
	var ad, aO, aP, ae, aQ, aR, L, y, e, N, aS, af, ag, aT, aU, h i
	var aV, aW, aX, ah, ai, aj, aY, z, A, aZ, a0, a1, ak, al, am, q i
	var r, an, ao, O, a2, k, a3, C, f, P, Q, a4, l, a5, D, R i
	var g, S, n, ap, a6, T, o, aq, a7, E, U, a8, ar, as, s, at i
	var t, au, F, G, H, w, a9, av, aw, ba, V, ax, bb, ay, az, aA i
	var aB, bc, W, aC, bd, d, be, bf, aD, K, bg, aE, x i
	var bh, bi j
	X = 0
	aF = m.G0
	c = aF - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(X)
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	if Y == X {
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 98, 1))))
	if 12 < u(Z) {
		goto b
	}
	if i(1)<<(uint(Z)%32)&5248 == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	aG = Fn12171(m, l0, c+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG == 0 {
		goto j
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		x = 0
		goto a
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = ab
	*B(p.Add(a, v(u(l1))+12)) = b(ab)
	*J(p.Add(a, u(l1))) = 1
e:
	x = l1
a:
	m.G0 = c + 64
	return x
b:
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ac
	*I(p.Add(a, v(u(c))+16)) = 9
	*B(p.Add(a, v(u(c))+20)) = b(ac)
	*J(p.Add(a, v(u(c))+8)) = 1
	*I(p.Add(a, v(u(c))+24)) = c + 28
	aN = *I(p.Add(a, v(u(l0))+116))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 152, 4)))
	ae = m.T0[aP].(func(*base.Module, i, i) i)(m, ad, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	aR = *I(p.Add(a, v(u(l0))+128))
	if aR == 0 {
		d = ae
		goto k
	}
	L = 0
	y = L
	e = ae
	N = L
l:
	aS = *I(p.Add(a, v(u(l0))+116))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aS+y)), 0, 4)))
	if e == l1 {
		goto m
	}
	ag = l1
n:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 152, 4)))
	h = m.T0[aU].(func(*base.Module, i, i) i)(m, af, ag)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = *I(p.Add(a, v(u(l0))+116))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW+y)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(aX)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	if ah != 0 {
		x = L
		goto a
	}
	if N == 0 {
		goto o
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))))
	if ai != aj {
		goto p
	}
	aY = *I(p.Add(a, v(u(e))+4))
	z = 8
	A = 9
	aZ = base.I32_div_s(aY+z, A)
	a0 = *I(p.Add(a, v(u(h))+4))
	a1 = base.I32_div_s(a0+z, A)
	ak = *I(p.Add(a, u(e)))
	al = base.I32_div_s(ak+z, A)
	am = 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	an = *I(p.Add(a, u(h)))
	ao = base.I32_div_s(an+z, A)
	O = r + ao<<(uint(am)%32)
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if a2 != 0 {
		f = r
		P = ao
		goto q
	}
	if an < 1 {
		C = r
		goto f
	}
	k = r + 4
r:
	if u(O) <= u(k) {
		C = k
		goto f
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if a3 == 0 {
		k = k + 4
		goto r
	}
	C = k
f:
	f = C
	P = (O - C) >> 2
q:
	Q = q + al<<(uint(am)%32)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if a4 != 0 {
		R = al
		g = q
		goto s
	}
	if ak < 1 {
		D = q
		goto g
	}
	l = q + 4
t:
	if u(Q) <= u(l) {
		D = l
		goto g
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if a5 == 0 {
		l = l + 4
		goto t
	}
	D = l
g:
	R = (Q - D) >> 2
	g = D
s:
	if R <= P {
		goto u
	}
	V = 1
h:
	ax = V
v:
	bb = i(*B(p.Add(a, v(u(h))+12)))
	if bb == ax {
		goto w
	}
	ay = -1
x:
	az = ay
y:
	aB = az
z:
	bc = i(*B(p.Add(a, v(u(l0))+164)))
	if i(u(aB)>>31) != bc {
		W = e
		goto A
	}
o:
	W = h
A:
	aC = N + 1
	bd = *I(p.Add(a, v(u(l0))+128))
	if u(aC) < u(bd) {
		y = y + 4
		e = W
		N = aC
		goto l
	}
	d = W
k:
	if d == c+8 {
		goto B
	}
	x = d
	goto a
j:
	aJ = *I(p.Add(a, v(u(l0))+188))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(aJ)), 98, 1))))
	bh = *J(p.Add(a, v(u(c))+8))
	aL = Fn27295(m, l1, aK, bh)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		x = aL
		goto a
	}
c:
	return 0
m:
	ag = c + 8
	goto n
p:
	if u(aj) < u(ai) {
		goto C
	}
	aA = 1
D:
	aB = aA
	goto z
u:
	if R != P {
		goto i
	}
	S = a1<<2 + -4
E:
	n = O + S
	ap = base.B2i32(u(n) < u(f))
	if u(n) < u(f) {
		goto F
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if a6 == 0 {
		S = S + -4
		goto E
	}
F:
	T = aZ<<2 + -4
G:
	o = Q + T
	aq = base.B2i32(u(o) < u(g))
	if u(o) < u(g) {
		goto H
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if a7 == 0 {
		T = T + -4
		goto G
	}
H:
	if u(f) <= u(n) {
		goto I
	}
	F = f
	G = g
	H = ap
	w = aq
d:
	if H != 0 {
		goto J
	}
	if w != 0 {
		goto i
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	av = F
	aw = a9
K:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	V = base.B2i32(ba < aw)
	goto h
i:
	ax = 0
	goto v
J:
	if w != 0 {
		goto L
	}
	V = 1
	goto h
I:
	if u(o) < u(g) {
		F = f
		G = g
		H = ap
		w = aq
		goto d
	}
	E = f
	U = g
M:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if a8 != ar {
		av = E
		aw = ar
		goto K
	}
	as = 4
	s = U + as
	at = base.B2i32(u(o) < u(s))
	t = E + as
	au = base.B2i32(u(n) < u(t))
	if u(n) < u(t) {
		F = t
		G = s
		H = au
		w = at
		goto d
	}
	if u(s) <= u(o) {
		E = t
		U = s
		goto M
	}
	F = t
	G = s
	H = au
	w = at
	goto d
L:
	az = 0
	goto y
w:
	ay = 1
	goto x
C:
	aA = -1
	goto D
B:
	if l1 == d {
		goto N
	}
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = bi
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = be
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(bf)
	aD = 20
	K = aD
O:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+K)), 0, 4))) = bg
	aE = K + 4
	if aE != 56 {
		K = aE
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + aD
N:
	goto e
	goto e
}
func Fn14702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, c, z, A, b, C, n, o, D, E, q, F, d, G, f, H i
	var K, L, N, O, P, Q, r, R, g, S, h, T, U, e, s, V i
	var W, X, Y, Z, aa, ab, k, t, w, x, l, ac, ad, ae i
	var af j
	_, _ = P, Y
	*I(p.Add(a, base.MemoryEA32(m, u(l0), 8, 12))) = l1
	if l4&4 == 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	c = y + 8
f:
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA32(m, u(z), 460, 464)))
	b = m.T0[A].(func(*base.Module, i, i, i, i, i) i)(m, l0, l2, l3, l4, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if l3 != 335544320 {
		d = b
		goto b
	}
	if base.B2i32(b == 2)|base.B2i32(b == 69) == 0 {
		d = b
		goto b
	}
	n = *I(p.Add(a, v(u(l0))+8))
	o = *I(p.Add(a, base.MemoryEA32(m, u(n), 1676, 1680)))
	if o&32 == 0 {
		d = b
		goto b
	}
	*I(p.Add(a, v(u(n))+1676)) = o | 16
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA32(m, u(D), 460, 464)))
	q = m.T0[E].(func(*base.Module, i, i, i, i, i) i)(m, l0, l2, 67108864, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	d = q
b:
	G = m.G1
	*I(p.Add(a, base.MemoryEA32(m, u(G+496), 0, 4))) = d
	return d
e:
	c = l1 + 1724
	goto f
c:
	f = *I(p.Add(a, v(u(l0))+8))
	H = *I(p.Add(a, base.MemoryEA32(m, u(f), 0, 4)))
	K = i(*B(p.Add(a, base.MemoryEA32(m, u(H), 437, 438))))
	if K&128 == 0 {
		goto g
	}
	L = *I(p.Add(a, base.MemoryEA32(m, u(f), 1676, 1680)))
	*I(p.Add(a, v(u(f))+1676)) = L | 16
g:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA32(m, u(N), 260, 264)))
	P = m.T0[O].(func(*base.Module, i, i) i)(m, l0, 5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA32(m, u(l0), 36, 40)))
	if r != 0 {
		k = r
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA32(m, u(c), 8, 12)))
	g = *I(p.Add(a, v(u(c))+4))
	S = *I(p.Add(a, base.MemoryEA32(m, u(l0), 280, 284)))
	h = (S<<1 + 14) & -16
	if u(R-g) < u(h) {
		goto h
	}
	*I(p.Add(a, v(u(c))+4)) = g + h
	e = g
i:
	*I(p.Add(a, v(u(l0))+36)) = e
	if e != 0 {
		k = e
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA32(m, u(l0), 468, 472)))
	if s == 0 {
		goto j
	}
	Fn28420(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+468)) = 0
j:
	W = *I(p.Add(a, u(l0)))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 464, 468)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, v(u(l0))+280))
	ab = *I(p.Add(a, v(u(l0))+36))
	w = ab
	x = 128
	l = aa
k:
	if l == 0 {
		goto l
	}
	base.MemoryFill(m, w, i(0), l)
l:
	ac = *I(p.Add(a, u(l0)))
	ad = *I(p.Add(a, base.MemoryEA32(m, u(ac), 500, 504)))
	af = m.T0[ad].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		*J(p.Add(a, v(u(l0))+16)) = af
		return x
	}
a:
	return 0
d:
	t = *I(p.Add(a, base.MemoryEA32(m, u(l0), 280, 284)))
	*I(p.Add(a, v(u(l0))+40)) = k + (t+7)&-8
	w = k
	x = 0
	l = t
	goto k
h:
	T = Fn52150(m, c, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	e = T
	goto i
}
func Fn15388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ab, C, ac, e, D, f, g, E, ad, h, F, c, j, k, b i
	var l, ae, d, G, H, af, J, n, s, K, o, L, ag, t, w, ah i
	var x, N, ai, O, aj, P, ak, Q, q, R, T, U, al, y, V, W i
	var X, am, an, ao, z, r, A, Y, Z, aa i
	if l1 == 0 {
		goto f
	}
	B = Fn15389(m, l0+8, l1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		e = B
		goto h
	}
	Fn9058(m, C)
	a = m.M
	ac = *I(p.Add(a, u(l0)))
	e = ac
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	D = l1 << 2
	if D == 0 {
		goto i
	}
	base.MemoryFill(m, e, i(0), D)
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	E = base.I32_popcnt(l1)
	if 1 < u(E) {
		goto j
	}
	h = g & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+h<<2)), 0, 4))) = l0 + 12
	F = *I(p.Add(a, u(f)))
	if F == 0 {
		goto a
	}
	c = e
	j = f
	k = h
	b = F
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(E) {
		goto l
	}
	d = l & (l1 + -1)
c:
	if d != k {
		goto m
	}
	z = c
	r = b
	A = k
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Y != 0 {
		c = z
		j = r
		k = A
		b = Y
		goto k
	}
a:
	return
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = 0
	*I(p.Add(a, u(l0))) = aa
	if Z == aa {
		goto n
	}
	Fn9058(m, Z)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
g:
	return
j:
	if u(g) < u(l1) {
		h = g
		goto b
	}
	ad = base.I32_rem_u_s(g, l1)
	h = ad
	goto b
l:
	if u(l) < u(l1) {
		d = l
		goto c
	}
	ae = base.I32_rem_u_s(l, l1)
	d = ae
	goto c
m:
	G = d << 2
	H = c + G
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if af == 0 {
		goto o
	}
	J = *I(p.Add(a, u(b)))
	if J != 0 {
		goto p
	}
	y = c
	V = b
	W = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = W
	X = y + G
	am = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = an
	ao = *I(p.Add(a, u(X)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = b
	z = y
	r = j
	A = k
	goto d
p:
	n = b + 8
	s = b
	K = J
r:
	o = K + 8
	L = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if t < L {
		goto s
	}
	w = t
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if x < 0 {
		goto u
	}
	N = x
v:
	if w != N {
		Q = L
		goto w
	}
	ai = *I(p.Add(a, u(n)))
	if t < 0 {
		goto x
	}
	O = n
y:
	aj = *I(p.Add(a, u(o)))
	if x < 0 {
		goto z
	}
	P = o
A:
	ak = Fn9463(m, O, P, w)
	a = m.M
	Q = base.B2i32(ak == 0)
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Q != 0 {
		goto B
	}
	T = s
	U = q
C:
	al = *I(p.Add(a, u(l0)))
	y = al
	V = T
	W = U
	goto q
o:
	*I(p.Add(a, u(H))) = j
	z = c
	r = b
	A = d
	goto d
e:
	T = q
	U = 0
	goto C
s:
	w = ag
	goto t
u:
	N = ah
	goto v
x:
	O = ai
	goto y
z:
	P = aj
	goto A
B:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if R != 0 {
		s = q
		K = R
		goto r
	}
	goto e
	goto e
}
func Fn15398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, ab, C, ac, e, D, f, g, E, ad, h, F, c, j, k, b i
	var l, ae, d, G, H, af, J, n, s, K, o, L, ag, t, w, ah i
	var x, N, ai, O, aj, P, ak, Q, q, R, T, U, al, y, V, W i
	var X, am, an, ao, z, r, A, Y, Z, aa i
	if l1 == 0 {
		goto f
	}
	B = Fn15399(m, l0+8, l1, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto g
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = B
	if C == 0 {
		e = B
		goto h
	}
	Fn9058(m, C)
	a = m.M
	ac = *I(p.Add(a, u(l0)))
	e = ac
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	D = l1 << 2
	if D == 0 {
		goto i
	}
	base.MemoryFill(m, e, i(0), D)
i:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	E = base.I32_popcnt(l1)
	if 1 < u(E) {
		goto j
	}
	h = g & (l1 + -1)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+h<<2)), 0, 4))) = l0 + 12
	F = *I(p.Add(a, u(f)))
	if F == 0 {
		goto a
	}
	c = e
	j = f
	k = h
	b = F
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(E) {
		goto l
	}
	d = l & (l1 + -1)
c:
	if d != k {
		goto m
	}
	z = c
	r = b
	A = k
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if Y != 0 {
		c = z
		j = r
		k = A
		b = Y
		goto k
	}
a:
	return
f:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aa = 0
	*I(p.Add(a, u(l0))) = aa
	if Z == aa {
		goto n
	}
	Fn9058(m, Z)
	a = m.M
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto a
g:
	return
j:
	if u(g) < u(l1) {
		h = g
		goto b
	}
	ad = base.I32_rem_u_s(g, l1)
	h = ad
	goto b
l:
	if u(l) < u(l1) {
		d = l
		goto c
	}
	ae = base.I32_rem_u_s(l, l1)
	d = ae
	goto c
m:
	G = d << 2
	H = c + G
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if af == 0 {
		goto o
	}
	J = *I(p.Add(a, u(b)))
	if J != 0 {
		goto p
	}
	y = c
	V = b
	W = 0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4))) = W
	X = y + G
	am = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = an
	ao = *I(p.Add(a, u(X)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = b
	z = y
	r = j
	A = k
	goto d
p:
	n = b + 8
	s = b
	K = J
r:
	o = K + 8
	L = 0
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if t < L {
		goto s
	}
	w = t
t:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if x < 0 {
		goto u
	}
	N = x
v:
	if w != N {
		Q = L
		goto w
	}
	ai = *I(p.Add(a, u(n)))
	if t < 0 {
		goto x
	}
	O = n
y:
	aj = *I(p.Add(a, u(o)))
	if x < 0 {
		goto z
	}
	P = o
A:
	ak = Fn9463(m, O, P, w)
	a = m.M
	Q = base.B2i32(ak == 0)
w:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Q != 0 {
		goto B
	}
	T = s
	U = q
C:
	al = *I(p.Add(a, u(l0)))
	y = al
	V = T
	W = U
	goto q
o:
	*I(p.Add(a, u(H))) = j
	z = c
	r = b
	A = d
	goto d
e:
	T = q
	U = 0
	goto C
s:
	w = ag
	goto t
u:
	N = ah
	goto v
x:
	O = ai
	goto y
z:
	P = aj
	goto A
B:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if R != 0 {
		s = q
		K = R
		goto r
	}
	goto e
	goto e
}
func Fn15708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, ba, ax, ay, c, P, bb, az, aA, aB, bc, bd, aC, Q, be, bf i
	var aD, aE, R, aF, T, U, bg, V, x, bh, bi, W, aG, aH, X, aI i
	var y, aJ, bj, Y, Z, aK, f, z, A, aL, aM, bk, C, aa, bl, E i
	var bm, aN, ab, bn, aO, ac, o, h, aP, d, q, bo, aQ, r, ad, F i
	var bp, aR, aS, bq, ae, e, j, br, af, bs, bt, G, bu, bv, ag, bw i
	var aT, bx, aU, ah, H, by, aV, ai, l, bz, aW, s, aj, J, bA, bB i
	var aX, ak, K, bC, aY, aZ, bD, al, g, D, bE, k, bF, bG, L, bH i
	var bI, bJ, bK, a0, am, N, bL, a1, an, a2, bM, a3, bN, bO, a4, ao i
	var n, bP, a5, t, ap, O, bQ, bR, bS, bT, a6, aq, a7, ar, as, bU i
	var a8, at, a9, au, av, bV, w, bW, bX, bY i
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if aw == 0 {
		goto c
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 12, 4)))
	if ba == 0 {
		goto c
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if ay == ax+4 {
		goto c
	}
	c = ay
p:
	P = *I(p.Add(a, v(u(l0))+108))
	if P == 0 {
		goto d
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	if bb == 0 {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aA = c + 16
	aB = Fn15680(m, P, aA)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	if aB == 0 {
		goto d
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 20, 4)))
	aC = *I(p.Add(a, v(u(l0))+108))
	if aC == 0 {
		goto g
	}
	Q = Fn15680(m, aC, aA)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto e
	}
	if Q == 0 {
		goto g
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 20, 4)))
	*I(p.Add(a, v(u(Q))+20)) = bf & (az ^ -1)
g:
	aD = az & (bd ^ -1)
	if aD != 0 {
		goto q
	}
	aE = *I(p.Add(a, v(u(c))+4))
	if aE == 0 {
		goto r
	}
	R = aE
s:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if aF != 0 {
		R = aF
		goto s
	}
	V = R
t:
	x = *I(p.Add(a, v(u(l0))+120))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bh != c {
		goto u
	}
	*I(p.Add(a, u(x))) = V
u:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(x))+8)) = bi + -1
	W = *I(p.Add(a, v(u(x))+4))
	aG = *I(p.Add(a, u(c)))
	if aG == 0 {
		y = c
		goto v
	}
	aH = *I(p.Add(a, v(u(c))+4))
	if aH == 0 {
		Y = c
		Z = aG
		goto h
	}
	X = aH
w:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aI != 0 {
		X = aI
		goto w
	}
	y = X
v:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if aJ != 0 {
		Y = y
		Z = aJ
		goto h
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	f = y
	z = 0
	A = bj
	aL = 1
x:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f != aM {
		goto y
	}
	*I(p.Add(a, u(A))) = z
	if f != W {
		goto z
	}
	C = z
	aa = 0
i:
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	if f == c {
		ac = C
		goto A
	}
	E = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(f))+8)) = E
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if c != bm {
		goto B
	}
	*I(p.Add(a, u(E))) = f
C:
	aN = *I(p.Add(a, u(c)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4))) = f
	*I(p.Add(a, u(f))) = aN
	ab = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(f))+4)) = ab
	if ab == 0 {
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 4))) = f
D:
	bn = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, v(u(f))+12)) = b(bn)
	if C == c {
		goto E
	}
	aO = C
F:
	ac = aO
A:
	if ac == 0 {
		goto f
	}
	if bl&1 == 0 {
		goto f
	}
	if aL == 0 {
		goto G
	}
	o = ac
	h = aa
H:
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	d = *I(p.Add(a, v(u(h))+8))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == q {
		goto I
	}
	if aP&1 != 0 {
		ae = o
		e = h
		goto J
	}
	bo = 1
	*B(p.Add(a, v(u(h))+12)) = b(bo)
	aQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aQ)
	r = *I(p.Add(a, v(u(d))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, v(u(d))+4)) = ad
	if ad == aQ {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4))) = d
K:
	F = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4))) = F
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if d != bp {
		goto L
	}
	*I(p.Add(a, u(F))) = r
M:
	*I(p.Add(a, u(r))) = d
	*I(p.Add(a, v(u(d))+8)) = r
	aR = *I(p.Add(a, u(h)))
	if o == aR {
		goto N
	}
	aS = o
O:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 4, 4)))
	ae = aS
	e = bq
J:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if j == 0 {
		goto P
	}
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 1))))
	if br != 1 {
		goto Q
	}
P:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if af == 0 {
		goto R
	}
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 12, 1))))
	if bs != 1 {
		aT = af
		goto j
	}
R:
	bt = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(bt)
	G = *I(p.Add(a, v(u(e))+8))
	if G == ae {
		goto S
	}
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 1))))
	if bu != 0 {
		a1 = ae
		an = G
		goto k
	}
S:
	bv = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 1))) = b(bv)
a:
	bR = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bR {
		goto T
	}
	bS = *I(p.Add(a, v(u(c))+16))
	bT = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, bS, bT&2147483647)
	a = m.M
T:
	Fn9018(m, c, 32)
	a = m.M
	w = V
b:
	bW = *I(p.Add(a, v(u(l0))+120))
	if w != bW+4 {
		c = w
		goto p
	}
c:
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Fn15704(m, l0, 0, bX, l1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+88)) = 3
	return
d:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if a8 == 0 {
		goto U
	}
	at = a8
V:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	if a9 != 0 {
		at = a9
		goto V
	}
	w = at
	goto b
e:
	return
q:
	*I(p.Add(a, v(u(c))+28)) = aD
	a6 = *I(p.Add(a, v(u(c))+4))
	if a6 == 0 {
		goto W
	}
	aq = a6
X:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	if a7 != 0 {
		aq = a7
		goto X
	}
	w = aq
	goto b
r:
	T = c
Y:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if T != bg {
		T = U
		goto Y
	}
	V = U
	goto t
h:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4))) = aK
	f = Y
	z = Z
	A = aK
	aL = 0
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = z
	C = W
	aa = aM
	goto i
z:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = W
	aa = bk
	goto i
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = f
	goto C
E:
	aO = f
	goto F
l:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 12, 1))) = b(bP)
	a5 = 1
	*B(p.Add(a, v(u(n))+12)) = b(a5)
	t = *I(p.Add(a, u(n)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, u(n))) = ap
	*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 12, 1))) = b(a5)
	if ap == 0 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4))) = n
Z:
	O = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4))) = O
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if n != bQ {
		goto aa
	}
	*I(p.Add(a, u(O))) = t
ab:
	*I(p.Add(a, v(u(n))+8)) = t
	*I(p.Add(a, v(u(t))+4)) = n
	goto a
m:
	a4 = D
	ao = g
	goto l
f:
	goto a
G:
	bO = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 1))) = b(bO)
	goto f
k:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 4)))
	if an == bM {
		goto ac
	}
	a3 = 0
ad:
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(a2+a3)), 0, 4)))
	o = a1
	h = bN
	goto H
I:
	if aP&1 != 0 {
		al = o
		g = h
		goto ae
	}
	bB = 1
	*B(p.Add(a, v(u(h))+12)) = b(bB)
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))) = b(aX)
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, u(d))) = ak
	if ak == aX {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 8, 4))) = d
af:
	K = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = K
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if d != bC {
		goto ag
	}
	*I(p.Add(a, u(K))) = q
ah:
	*I(p.Add(a, v(u(q))+4)) = d
	*I(p.Add(a, v(u(d))+8)) = q
	aY = *I(p.Add(a, v(u(h))+4))
	if o == aY {
		goto ai
	}
	aZ = o
aj:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	al = aZ
	g = bD
ae:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if D == 0 {
		goto ak
	}
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bE != 1 {
		goto m
	}
ak:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if k == 0 {
		goto al
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if bF != 1 {
		goto am
	}
al:
	bG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(bG)
	L = *I(p.Add(a, v(u(g))+8))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 1))))
	if bH != 1 {
		goto an
	}
	if L != al {
		a1 = al
		an = L
		goto k
	}
an:
	bI = 1
	*B(p.Add(a, v(u(L))+12)) = b(bI)
	goto a
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = r
	goto M
N:
	aS = h
	goto O
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 12, 1))) = b(bz)
	aW = 1
	*B(p.Add(a, v(u(l))+12)) = b(aW)
	s = *I(p.Add(a, v(u(l))+4))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, v(u(l))+4)) = aj
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 1))) = b(aW)
	if aj == 0 {
		goto ao
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4))) = l
ao:
	J = *I(p.Add(a, v(u(l))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = J
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if l != bA {
		goto ap
	}
	*I(p.Add(a, u(J))) = s
aq:
	*I(p.Add(a, v(u(l))+8)) = s
	*I(p.Add(a, u(s))) = l
	goto a
o:
	bx = 1
	*B(p.Add(a, v(u(j))+12)) = b(bx)
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(aU)
	ah = *I(p.Add(a, v(u(j))+4))
	*I(p.Add(a, u(e))) = ah
	if ah == aU {
		goto ar
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4))) = e
ar:
	H = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(j))+8)) = H
	by = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if e != by {
		goto as
	}
	*I(p.Add(a, u(H))) = j
at:
	*I(p.Add(a, v(u(e))+8)) = j
	*I(p.Add(a, v(u(j))+4)) = e
	aV = e
	ai = j
	goto n
j:
	aV = aT
	ai = e
	goto n
Q:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if ag == 0 {
		goto o
	}
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 12, 1))))
	if bw == 1 {
		goto o
	}
	aT = ag
	goto j
as:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = j
	goto at
ap:
	*I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4))) = s
	goto aq
ag:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = q
	goto ah
ai:
	aZ = h
	goto aj
am:
	if D == 0 {
		goto au
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 1))))
	if bJ != 1 {
		goto m
	}
au:
	bK = 1
	*B(p.Add(a, v(u(k))+12)) = b(bK)
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))) = b(a0)
	am = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(g))+4)) = am
	if am == a0 {
		goto av
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4))) = g
av:
	N = *I(p.Add(a, v(u(g))+8))
	*I(p.Add(a, v(u(k))+8)) = N
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if g != bL {
		goto aw
	}
	*I(p.Add(a, u(N))) = k
ax:
	*I(p.Add(a, v(u(g))+8)) = k
	*I(p.Add(a, u(k))) = g
	a4 = g
	ao = k
	goto l
aw:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = k
	goto ax
ac:
	a3 = 4
	goto ad
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = t
	goto ab
W:
	ar = c
ay:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	if base.B2i32(ar == bU) == 0 {
		ar = as
		goto ay
	}
	w = as
	goto b
U:
	au = c
az:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if au != bV {
		au = av
		goto az
	}
	w = av
	goto b
}
func Fn16611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, e, l, r, n, s, t, w, x, y, f, z, A, C, g i
	var h, o, D, E, F, G, H, K, L, N, O, P, Q, R i
	var d, k, S j
	_, _, _, _, _, _, _ = s, w, D, G, K, N, P
	q = m.G0
	c = q - 1120
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 == e {
		goto b
	}
	if u(e) < u(l1) {
		goto c
	}
	l = e
d:
	r = *I(p.Add(a, v(u(l0))+4))
	n = r + l*1120
	s = Fn18643(m, n+-560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn18643(m, n+-1120)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+8))
	f = y + -1
	*I(p.Add(a, v(u(l0))+8)) = f
	if l1 != f {
		l = f
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = l1
b:
	m.G0 = c + 1120
	return
c:
	z = Fn16613(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	if l1 == C {
		goto b
	}
	g = c + 560
e:
	base.MemoryFill(m, c, i(0), i(1120))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+504)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = d
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 1))) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+524)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+532)), 0, 1))) = b(h)
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c+888)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+894)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 492, 4))) = -1
	base.MemoryFill(m, c+1000, i(0), i(52))
	base.MemoryFill(m, c+904, i(0), i(72))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1064)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1072)), 0, 8))) = k
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1080)), 0, 1))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1084)), 0, 8))) = k
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1092)), 0, 1))) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1052, 4))) = -1
	D = Fn16614(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	N = Fn18643(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn18643(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+8))
	if l1 != R {
		goto e
	}
	goto b
a:
	return
f:
	F = i(m.ExcTag)
	S = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	G = Fn18643(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = Fn18643(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(S)
		m.ExcPending = 1
	}
	goto a
}
func Fn18074(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var E, e, F, G, H, K, l, L, N, O, P, n, Q, o, R, S i
	var g, T, U, q, V, c, r, W, X, Y, h, Z, aa, ab, ac, ad i
	var k, ae, af, ag, ah, s, ai, aj, ak, t, al, f, w i
	var x, am, y, z, an, ao, A, C, ap j
	_, _, _ = W, ab, ag
	E = m.G0
	e = E - 16
	m.G0 = e
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		w = 0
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
	l = *I(p.Add(a, v(u(l0))+40))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	N = Fn18127(m, L, l+-104, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if P&1 != 0 {
		goto b
	}
h:
	n = 0
	Q = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < Q-o {
		g = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+64))
	g = S
i:
	*I(p.Add(a, v(u(l0))+64)) = g + 1
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(T)
	U = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = U + -1
	f = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(f)
	w = f
f:
	m.G0 = e + 16
	return w
b:
	q = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	if q == V {
		goto j
	}
	if base.F64_lt(l1, d(0)) != 0 {
		goto k
	}
	x = base.I64_trunc_sat_f64_u(l1)
l:
	c = q
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if r == 0 {
		goto n
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l1
	*J(p.Add(a, u(e))) = x
	W = Fn18091(m, r, 6, e, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Y == 0 {
		goto d
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if am == 0 {
		goto d
	}
	h = 0
	y = 0
o:
	Z = *I(p.Add(a, v(u(c))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h)), 0, 4)))
	ab = Fn18074(m, aa+-4, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y + 1
	an = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(an) {
		h = h + 4
		y = z
		goto o
	}
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ad == 0 {
		goto e
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ao == 0 {
		goto e
	}
	k = 0
	A = 0
p:
	ae = *I(p.Add(a, v(u(c))+48))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+k)), 0, 4)))
	ag = Fn18074(m, af+-4, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = A + 1
	ap = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(ap) {
		k = k + 4
		A = C
		goto p
	}
e:
	s = c + 104
	ai = *I(p.Add(a, v(u(l0))+40))
	if s != ai {
		c = s
		goto m
	}
j:
	aj = Fn18083(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto q
	}
	t = 0
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if al&1 == t {
		f = t
		goto c
	}
q:
	f = 1
	goto c
a:
	return 0
k:
	x = base.I64_trunc_sat_f64_s(l1)
	goto l
}
func Fn18096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var F, c, n, G, H, J, o, K, d, q, L, r, N, s, e, f i
	var g, O, P, Q, R, S, T, h, t, j, w, U, x, V, W, X i
	var k, y, Y, Z, z, aa, A, ab, ac, ad, C, ae, l, D, af, E i
	var ag, ah i
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l4&128 != 0 {
		goto d
	}
	c = l4
e:
	n = c & 2048
	Fn17793(m, l3, F+1, l1, l2, i(u(n)>>11))
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn18097(m, l0, l1, l2, l3, c, base.B2i32(n == 0))
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if o == K {
		goto g
	}
	d = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4))) = q
	L = *I(p.Add(a, v(u(l3))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))) = b(base.B2i32(q != L))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4))) = r
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 1))) = b(base.B2i32(r != N))
	return 1
d:
	c = l4 & 4090
	goto e
a:
	return 0
f:
	if l1 == l2 {
		goto b
	}
	if c&64 != 0 {
		goto b
	}
	s = c | 128
	e = l1 + 1
	if e == l2 {
		y = e
		goto c
	}
	f = l3 + 12
	g = e
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	P = *I(p.Add(a, u(l3)))
	Q = base.I32_div_s(O-P, i(12))
	Fn17791(m, l3, Q, f)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn18097(m, l0, g, l2, l3, s, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l3)))
	t = *I(p.Add(a, v(u(l3))+4))
	if S == 0 {
		goto j
	}
	if t == h {
		goto k
	}
	j = h
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4))) = w
	U = *I(p.Add(a, v(u(l3))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))) = b(base.B2i32(w != U))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4))) = x
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 1))) = b(base.B2i32(x != V))
	return 1
g:
	d = l3 + 12
	goto h
b:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4))) = ah
	return 0
c:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Z = *I(p.Add(a, u(l3)))
	z = 12
	aa = base.I32_div_s(Y-Z, z)
	A = l3 + z
	Fn17791(m, l3, aa, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn18097(m, l0, y, l2, l3, s, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		goto b
	}
	C = *I(p.Add(a, u(l3)))
	ae = *I(p.Add(a, v(u(l3))+4))
	if C == ae {
		goto m
	}
	l = C
n:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4))) = D
	af = *I(p.Add(a, v(u(l3))+24))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))) = b(base.B2i32(D != af))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 36, 4))) = E
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 44, 1))) = b(base.B2i32(E != ag))
	return 1
o:
	y = k
	goto c
j:
	W = base.I32_div_s(t-h, i(12))
	Fn17791(m, l3, W, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = g + 1
	if k != l2 {
		g = k
		goto i
	}
	goto o
k:
	j = f
	goto l
m:
	l = A
	goto n
}
func Fn18296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, e, L, t, N, O, d, P, Q, R, c, w, l, x, g, S i
	var T, U, V, W, X, y, n, Y, z, Z, A, aa, C, h, o, ab i
	var ac, q, j, D, r, ad, E, ae, F, G, af, ag, ah, s, ai, aj i
	var H, ak, al, J, f i
	_ = af
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 144, 4)))
	d = m.T0[O].(func(*base.Module, i, i) i)(m, t, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	Q = 1
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	f = 0
b:
	m.G0 = e + 16
	return f
e:
	R = 0
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if c != 0 {
		goto f
	}
	f = d
	goto b
a:
	return 0
f:
	w = c + i(u(c)>>12) + i(u(c)>>14) + i(u(c)>>25) + 13
	if u(w) < u(c) {
		goto g
	}
	l = w
h:
	x = l + 5
	if u(x) <= u(c) {
		goto i
	}
	g = l0 + 160
	S = Fn28751(m, g, x, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto j
	}
i:
	U = 1
	*B(p.Add(a, v(u(l0))+106)) = b(U)
	f = 0
	goto b
j:
	V = *I(p.Add(a, v(u(d))+4))
	W = *I(p.Add(a, u(d)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l
	y = X + 4
	n = Fn66509(m, y, e+12, W, V, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	z = 1257
	Z = base.B2i32(n == -4)
	if n == -4 {
		goto l
	}
	A = 1258
m:
	aa = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	if Z == 0 {
		goto n
	}
	h = z
o:
	o = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 1756, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	q = o
	j = -40
p:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[3]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(j+i(k[4]))), 0, 4)))
	if h < r {
		goto c
	}
	if D+r <= h {
		goto c
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	E = 2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+(h-r)<<(uint(E)%32)+q<<(uint(E)%32))), 0, 4)))
	G = ae
q:
	af = Fn24115(m, C, A, o, 1, G, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ah)
	f = o
	goto b
g:
	l = -1
	goto h
k:
	s = *I(p.Add(a, v(u(e))+12))
	ai = *I(p.Add(a, u(g)))
	aj = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = aj & 1073741823
	H = y + s
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(H+-1)), 0, 1))))
	if ak != 32 {
		J = s
		goto r
	}
	al = 46
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(al)
	J = s + 1
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = J + 4
	f = g
	goto b
l:
	A = z
	goto m
n:
	h = 1258
	goto o
d:
	G = 433701
	goto q
c:
	F = j + 4
	if F != 0 {
		q = D + q
		j = F
		goto p
	}
	goto d
	goto d
}
func Fn19334(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, e, y, h, z, k, l, A, f, n, C, D, E, F, o i
	var g, G, H, q, K, L, N, O, P, Q, R, S, T, U, V, W i
	var X, Y, Z, r, s, aa, ab, t, c i
	var ac, ad, ae, af, ag, ah, ai, w, aj, ak, al j
	_ = aa
	x = m.G0
	d = x - 16
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1424, 4)))
	if e == -1 {
		goto d
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1432, 8)))
	y = *I(p.Add(a, v(u(l0))+1412))
	h = y + e*1120
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 912, 8)))
	if v(ad) <= v(ac) {
		goto d
	}
	ae = *J(p.Add(a, v(u(h))+352))
	if ae != 0 {
		l = e
		goto g
	}
d:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1493, 1))) = b(z)
	*J(p.Add(a, v(u(l0))+1432)) = 0
	k = e + 1
	*I(p.Add(a, v(u(l0))+1424)) = k
	l = k
g:
	A = *I(p.Add(a, v(u(l0))+1416))
	if l != A {
		goto h
	}
	*I(p.Add(a, v(u(l0))+8)) = 6
	c = 0
a:
	m.G0 = d + 16
	return c
h:
	f = 1
	n = l0 + 752
	C = Fn18655(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		c = f
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	E = *I(p.Add(a, v(u(l0))+1412))
	F = *I(p.Add(a, v(u(l0))+1424))
	o = E + F*1120
	g = o + 560
	af = *J(p.Add(a, v(u(l0))+1432))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 912, 8)))
	if v(ag) <= v(af) {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1488, 4)))
	H = *I(p.Add(a, v(u(l0))+1484))
i:
	q = 0
	K = Fn18649(m, g, l0+1456, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		c = f
		goto a
	}
	N = *I(p.Add(a, v(u(l0))+4))
	O = Fn18657(m, n, N, base.B2i32(G == 0)&base.B2i32(H&-2 == 2))
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	switch O + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	ai = *J(p.Add(a, v(u(l0))+1432))
	w = ai + 1
	*J(p.Add(a, v(u(l0))+1432)) = w
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 352, 8)))
	if v(w) < v(aj) {
		goto i
	}
e:
	T = *I(p.Add(a, v(u(l0))+1412))
	U = *I(p.Add(a, v(u(l0))+1424))
	V = Fn18645(m, T+U*1120)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		c = f
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1440, 8))) = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch X {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
c:
	ak = *J(p.Add(a, v(u(l0))+1432))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 352, 8)))
	if v(al) <= v(ak) {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+1484))
	if r == 0 {
		goto f
	}
	s = 1
	*B(p.Add(a, v(u(l0))+1492)) = b(s)
	aa = Fn18644(m, l0+1496, l0+40, base.B2i32(r == s))
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		c = 0
		goto a
	}
b:
	return 0
j:
	ah = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = ah + 1
	goto e
k:
	Q = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1496, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = R
	Fn52178(m, 1037, 1024, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = f
	goto a
m:
	Z = i(*B(p.Add(a, v(u(l0))+1493)))
	if Z != 1 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto c
n:
	Y = *I(p.Add(a, v(u(l0))+1484))
	if Y != 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto c
l:
	*I(p.Add(a, v(u(l0))+8)) = 0
	goto c
p:
	*I(p.Add(a, v(u(l0))+8)) = 2
	goto c
o:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto c
f:
	t = 0
	*B(p.Add(a, v(u(l0))+1492)) = b(t)
	c = t
	goto a
}
func Fn19460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, f, V, W, X, y, Y, Z, o, aa, ab, ac, z, A, ad, ae i
	var d, q, C, af, D, ag, r, ah, ai, aj, E, ak, k, F, al, am i
	var e, G, an, K, ao, c, ap, L, aq, N, s, ar, as, t, at, O i
	var w, x i
	var l, au, P, n, av, Q, g, aw, ax, R, S j
	T = m.G0
	f = T - 32
	m.G0 = f
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	X = *I(p.Add(a, v(u(l3))+24))
	if W-X == 2 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = V
	y = 0
	Fn52178(m, 1582, y, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = y
b:
	m.G0 = f + 32
	return x
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	o = Fn9693(m, 160, Z, 9685386)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = l
	ab = *I(p.Add(a, v(u(l3))+20))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	z = 2
	A = *I(p.Add(a, v(u(l3))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab+ac<<(uint(z)%32)+i(u(A)>>6)&67108860)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+A&255<<(uint(z)%32))), 0, 4)))
	d = Fn12992(m, o, f+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = l
	q = 1
	*I(p.Add(a, v(u(d))+136)) = q
	*B(p.Add(a, v(u(d))+132)) = b(q)
	*I(p.Add(a, v(u(d))+128)) = q
	C = 0
	*I(p.Add(a, v(u(d))+112)) = C
	*I(p.Add(a, v(u(d))+120)) = ae
	af = 8
	*B(p.Add(a, v(u(d))+98)) = b(af)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(C)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = l
	au = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	P = au * 21
	if base.I32_wrap_i64(j(v(P)>>32)) != 0 {
		goto f
	}
	D = base.I32_wrap_i64(P)
g:
	*I(p.Add(a, v(u(d))+80)) = D
	*I(p.Add(a, u(d))) = 9782952
e:
	ag = *I(p.Add(a, v(u(l1))+12))
	r = Fn9693(m, 160, ag, 9685386)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = n
	ai = *I(p.Add(a, v(u(l3))+20))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	E = 2
	ak = *I(p.Add(a, v(u(l3))+24))
	k = 1
	F = ak + k
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ai+aj<<(uint(E)%32)+i(u(F)>>6)&67108860)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+F&255<<(uint(E)%32))), 0, 4)))
	e = Fn12992(m, r, f+16)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 144, 8))) = n
	*I(p.Add(a, v(u(e))+136)) = k
	*B(p.Add(a, v(u(e))+132)) = b(k)
	*I(p.Add(a, v(u(e))+128)) = k
	G = 0
	*I(p.Add(a, v(u(e))+112)) = G
	*I(p.Add(a, v(u(e))+120)) = am
	an = 8
	*B(p.Add(a, v(u(e))+98)) = b(an)
	*I(p.Add(a, u(e))) = 9918340
	*B(p.Add(a, v(u(e))+104)) = b(G)
	*J(p.Add(a, v(u(e))+48)) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*I(p.Add(a, v(u(e))+116)) = e + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(e+152)), 0, 8))) = n
	av = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Q = av * 21
	if base.I32_wrap_i64(j(v(Q)>>32)) != 0 {
		goto i
	}
	K = base.I32_wrap_i64(Q)
j:
	*I(p.Add(a, v(u(e))+80)) = K
	*I(p.Add(a, u(e))) = 9782952
h:
	ao = *I(p.Add(a, v(u(l1))+12))
	c = Fn9693(m, 168, ao, 9685386)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if c == 0 {
		x = c
		goto b
	}
	L = f + 24
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9941168
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = aw
	aq = 12
	ax = *J(p.Add(a, u(L)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aq)), 0, 8))) = ax
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	N = 15060140
	*I(p.Add(a, v(u(c))+44)) = N
	s = 0
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*I(p.Add(a, v(u(c))+36)) = s
	*I(p.Add(a, v(u(c))+32)) = N
	*I(p.Add(a, v(u(c))+28)) = s
	*J(p.Add(a, v(u(c))+20)) = g
	*I(p.Add(a, u(c))) = 9948048
	ar = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ar)
	as = 256
	*H(p.Add(a, v(u(c))+96)) = h(as)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = g
	t = 1
	*B(p.Add(a, v(u(c))+76)) = b(t)
	*J(p.Add(a, v(u(c))+68)) = g
	*B(p.Add(a, v(u(c))+64)) = b(t)
	*J(p.Add(a, v(u(c))+56)) = g
	at = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if at&4096 != 0 {
		goto k
	}
	O = 3
l:
	*I(p.Add(a, v(u(c))+52)) = O
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = R
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = S
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = 2
	*I(p.Add(a, v(u(c))+112)) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = w
	*I(p.Add(a, v(u(c))+124)) = r
	*I(p.Add(a, v(u(c))+120)) = o
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, u(c))) = 9836780
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = S
	x = c
	goto b
a:
	return 0
f:
	D = -1
	goto g
i:
	K = -1
	goto j
k:
	O = t
	goto l
}
func Fn20896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, h, f, k, w, g, l, x, y, z, n, o, d, A i
	var C, D, e, E, F, G, H, K, L, N, O, P, Q, R, T, U i
	var V, W, X, q, Y, Z, aa, ab, ac, r, ad i
	var ae, af, ag j
	_, _, _ = H, L, P
	s = m.G0
	c = s - 32
	m.G0 = c
	Fn20892(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if h == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if f == 14814388 {
		goto b
	}
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(k)
	*I(p.Add(a, v(u(c))+24)) = k
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	g = w
	l = f
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Fn26874(m, c+12, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o != 0 {
		goto f
	}
	d = Fn9646(m, c, 164921)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(c))+16))
	D = *I(p.Add(a, v(u(c))+12))
	e = Fn52206(m, 20, 16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	if e == 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 9823728
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = 0
	L = Fn9782(m, e+8, D, C)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
h:
	P = Fn28845(m, l1, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto j
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
j:
	ac = i(*B(p.Add(a, v(u(c))+28)))
	if ac != 1 {
		goto b
	}
	r = 0
	*I(p.Add(a, v(u(c))+24)) = r
	*B(p.Add(a, v(u(c))+28)) = b(r)
	ad = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, ad)
	a = m.M
b:
	m.G0 = c + 32
	return
c:
	return
a:
	W = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if X != 1 {
		goto k
	}
	q = 0
	*I(p.Add(a, v(u(c))+24)) = q
	*B(p.Add(a, v(u(c))+28)) = b(q)
	Y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, Y)
	a = m.M
k:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto c
f:
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	H = Fn28767(m, c+12, 1409934, 1, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = o
	l = n
	goto e
g:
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
d:
	R = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < T {
		goto l
	}
	U = *I(p.Add(a, u(d)))
	V = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
i:
	O = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, e)
	a = m.M
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto d
}
func Fn22149(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, e, d, f, j, k, g, r, s, t, l, w, x, y, z i
	var A, h, C, D, n, E, o, F, c i
	q = m.G0
	b = q - 32
	m.G0 = b
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 200, 4)))
	if f != 0 {
		goto e
	}
	j = 16
f:
	if u(j) <= u(e) {
		goto g
	}
	k = 1
	*I(p.Add(a, v(u(l0))+16)) = e + k
	g = *I(p.Add(a, v(u(l0))+12))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	*I(p.Add(a, v(u(g))+8)) = r + k
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	c = s + e*20
a:
	m.G0 = b + 32
	return c
h:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 308, 1))))
	if A != 1 {
		goto i
	}
	h = 0
	Fn52178(m, 1653, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = h
	goto a
g:
	if f != 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	if t != 3 {
		goto c
	}
	l = 0
	w = Fn22150(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		c = l
		goto a
	}
	y = Fn22151(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		goto d
	}
	c = l
	goto a
e:
	j = f
	goto f
c:
	goto h
b:
	return 0
i:
	D = *I(p.Add(a, v(u(d))+244))
	if D != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 945106
	n = 0
	Fn52178(m, 1657, n, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = n
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 769997
	o = 0
	Fn52178(m, 1657, o, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = o
	goto a
}
func Fn22150(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, k, s, e, l, n, t, w, f, o, x, q, y, z, c i
	var A, d, B, C, D, r, g i
	var E, F j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 200, 4)))
	if k != 0 {
		e = k
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	e = s
c:
	l = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l
	*I(p.Add(a, v(u(h))+200)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn22152(m, l0, n, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if u(e) < 2 {
		goto d
	}
	f = 24
	o = e + -1
e:
	x = *I(p.Add(a, v(u(b))+16))
	q = 1
	y = Fn22151(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		g = q
		goto b
	}
	c = Fn22149(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		g = q
		goto b
	}
	d = x + f
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = E
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = B
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = F
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn22152(m, l0, c, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = o + -1
	if r != 0 {
		f = f + 20
		o = r
		goto e
	}
d:
	*I(p.Add(a, v(u(l0))+12)) = b
	g = 0
b:
	return g
a:
	return 0
}
func Fn22398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, b, F, G, q, K, L, N, O, d, r, s, t, f, P, Q i
	var R, w, x, S, T, g, U, V, W, l, X, Y, n, Z, y, aa i
	var ab, ac, ad, z, ae, af, ag, ah, e, A, C, ai, aj, ak, al, am i
	var an, ao, c i
	var o, D j
	_ = Q
	E = m.G0
	b = E - 48
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	F = Fn22399(m, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = F
a:
	m.G0 = b + 48
	return c
d:
	q = 0
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10, 1))))
	if K&4 == q {
		c = q
		goto a
	}
	L = m.G1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+384)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = o
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = O
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if s == d {
		c = d
		goto a
	}
	t = r
	f = s
e:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 272, 4)))
	if P == 0 {
		goto f
	}
	*I(p.Add(a, v(u(b))+12)) = f
	Q = Fn12334(m, b+16, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != 0 {
		t = w
		f = x
		goto e
	}
	S = *I(p.Add(a, v(u(b))+24))
	T = *I(p.Add(a, v(u(b))+20))
	if S == T {
		c = d
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 6216, 4)))
	*I(p.Add(a, v(u(g))+v(k[5]))) = U | 4104
	V = Fn24164(m, g, b+16, 5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		c = 1
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if X != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 0
c:
	*I(p.Add(a, v(u(l0))+40)) = 0
	y = 1
	aa = *I(p.Add(a, v(u(l0))+12))
	ab = Fn24165(m, aa, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		c = y
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	ag = Fn28736(m, ad+5216, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		c = y
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+12))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6216, 4)))
	C = A & -4105
	*I(p.Add(a, v(u(e))+v(k[5]))) = C
	ai = i(*B(p.Add(a, v(u(l0))+11)))
	if ai&1 == 0 {
		goto h
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8964, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 628, 4)))
	D = 0
	al = Fn22354(m, e, A|4104, ak, D, D, 0, 1)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		c = al
		goto a
	}
b:
	return 0
g:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	n = Y + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n
	if n == 0 {
		goto c
	}
	Z = *I(p.Add(a, u(l)))
	base.MemoryFill(m, Z, i(0), n)
	goto c
h:
	an = Fn22356(m, l0, C, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = an
	goto a
}
func Fn22445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, d, o, k, l, e, S, T, w, x, U, V, W, f, y, X i
	var Y, Z, q, z, A, C, g, r, aa, D, ab, ac, E, ad, ae, n i
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, ay, az, F, c, s, h, aA, aB, aC, aD, aE, aF, aG i
	var aH, aI, G, H, aJ, aK, K, aL, L i
	var N, O, P, Q, t, aM j
	R = m.G0
	d = R - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = l2
	o = d + 32
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+28)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	N = 32
	O = base.I64_extend_i32_u(k)
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = base.I64_extend_i32_u(l)<<(uint(N)%64) | O
	e = *I(p.Add(a, v(u(k))+4))
	*J(p.Add(a, u(o))) = base.I64_extend_i32_u(e)<<(uint(N)%64) | O
	if e == l {
		goto e
	}
	S = *I(p.Add(a, u(k)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	w = 2
	x = S + T<<(uint(w)%32)
	U = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(e)>>6)&67108860)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+e&255<<(uint(w)%32))), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 109, 1))))
	if W != 1 {
		q = e
		goto b
	}
	f = e + 1
g:
	if l == f {
		goto h
	}
	y = 1
	X = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(u(f)>>6)&67108860)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+f&255<<2)), 0, 4)))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 109, 1))))
	if Z != y {
		goto i
	}
	f = f + y
	goto g
j:
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, v(u(l0))+24)) = P + 1
	if P != 0 {
		goto k
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A == 0 {
		goto c
	}
	C = z
	g = A
l:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if r == aa {
		goto c
	}
	D = *I(p.Add(a, v(u(d))+32))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	E = ab + ac<<2
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
m:
	ae = *I(p.Add(a, v(u(d))+36))
	n = ae + 1
	*I(p.Add(a, v(u(d))+36)) = n
	if n == ad {
		goto n
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(n)>>6)&67108860)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+n&255<<2)), 0, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 109, 1))))
	if ah != 0 {
		goto m
	}
n:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(E+i(u(r)>>6)&67108860)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+r&255<<2)), 0, 4)))
	*I(p.Add(a, v(u(d))+28)) = aj
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 20, 4)))
	am = m.T0[al].(func(*base.Module, i) i)(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	ap = *I(p.Add(a, u(g)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 24, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+ar<<2)), 0, 4)))
	aw = Fn23120(m, l1, 0, av, d+28)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
d:
	L = 1
p:
	m.G0 = d + 48
	return L
e:
	goto j
b:
	*I(p.Add(a, v(u(o))+4)) = q
	goto e
i:
	q = f + 0
	goto b
h:
	q = l
	goto b
k:
	K = 0
	Fn52178(m, 1172, K, K)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
c:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 72, 4)))
	L = base.B2i32(aK == 3)
	goto p
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if H != 0 {
		C = G
		g = H
		goto l
	}
	goto c
o:
	ay = Fn9798(m, 264)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 8)))
	*J(p.Add(a, v(u(d))+20)) = Q
	*J(p.Add(a, v(u(d))+8)) = Q
	F = *I(p.Add(a, v(u(d))+28))
	c = Fn12990(m, ay)
	a = m.M
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = t
	s = 1
	*I(p.Add(a, v(u(c))+136)) = s
	*B(p.Add(a, v(u(c))+132)) = b(s)
	*I(p.Add(a, v(u(c))+128)) = s
	h = 0
	*I(p.Add(a, v(u(c))+112)) = h
	*I(p.Add(a, v(u(c))+120)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4))) = h
	*I(p.Add(a, v(u(c))+196)) = 9
	*B(p.Add(a, v(u(c))+184)) = b(h)
	*I(p.Add(a, v(u(c))+180)) = h
	*I(p.Add(a, v(u(c))+176)) = 15060140
	*I(p.Add(a, v(u(c))+172)) = h
	*J(p.Add(a, v(u(c))+164)) = t
	*I(p.Add(a, u(c))) = 9916812
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*I(p.Add(a, v(u(c))+204)) = c + 208
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(aA)
	*J(p.Add(a, v(u(c))+188)) = 1
	*B(p.Add(a, v(u(c))+200)) = b(h)
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 8))) = aM
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 44, 4)))
	aD = m.T0[aC].(func(*base.Module, i, i, i) i)(m, c, l1, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto d
	}
	aF = *I(p.Add(a, v(u(d))+28))
	Fn12284(m, c, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn12285(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto d
	}
	goto f
a:
	return 0
}
func Fn22541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, V, s, W, X, Y, Z, aa, f, ab, ac, t, k, l, w i
	var x, y, z, A, n, C, d, ad, ae, D, E, F, g, G, af, J i
	var ag, ah, K, o, L, ai, N, O, q, aj, b, r, h, ak, P, al i
	var Q, am, an, ao, R, S, ap, T, U, aq, ar, c i
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4))) = j
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e&1 != 0 {
		d = j
		goto c
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if V&2 != 0 {
		d = j
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	W = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	if X == 0 {
		goto d
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if Y == 0 {
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aa != 0 {
		d = 64
		goto c
	}
d:
	f = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ac = *I(p.Add(a, v(u(l2))+16))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 14, 2))))
	if t == f {
		n = f
		goto e
	}
	k = s
	l = ab
	w = t
f:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if x != y {
		goto g
	}
	z = 1
	A = w + -1
	if A != 0 {
		k = k + z
		l = l + z
		w = A
		goto f
	}
	n = f
e:
	if n != 0 {
		goto h
	}
	C = 32
i:
	d = C
c:
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if ad != 1 {
		goto j
	}
	ae = i(*B(p.Add(a, v(u(l0))+1)))
	F = 16
	g = d | (ae | e)
	G = 12
k:
	*I(p.Add(a, v(u(l2))+52)) = g
	af = *I(p.Add(a, v(u(l2))+16))
	J = *I(p.Add(a, v(u(l2))+20))
	if J != 0 {
		goto l
	}
	q = 0
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+F)), 0, 4)))
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(af)), 14, 2))))
	r = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if g&r != 0 {
		R = g
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0+G)), 0, 4)))
	P = Fn11118(m, h, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+36)) = P
	if P == 0 {
		c = r
		goto a
	}
	Q = Fn11118(m, h, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+44)) = Q
	if Q == 0 {
		c = r
		goto a
	}
	if b == 0 {
		goto o
	}
	an = *I(p.Add(a, v(u(l2))+36))
	base.MemoryCopy(m, an, ak, b)
o:
	ao = *I(p.Add(a, v(u(l2))+52))
	R = ao
n:
	if R&2 != 0 {
		c = 0
		goto a
	}
	S = Fn11118(m, h, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+40)) = S
	T = 1
	if S == 0 {
		c = T
		goto a
	}
	U = Fn11118(m, h, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+48)) = U
	if U == 0 {
		c = T
		goto a
	}
	if b == 0 {
		goto p
	}
	ar = *I(p.Add(a, v(u(l2))+40))
	base.MemoryCopy(m, ar, aj, b)
p:
	c = 0
a:
	return c
g:
	n = x - y
	goto e
h:
	C = f
	goto i
j:
	D = 1
	E = i(*B(p.Add(a, v(u(l0))+1)))
	F = 12
	g = e<<(uint(D)%32)&10 | e&250 | E&245 | i(u(E)>>(uint(D)%32))&5 | d
	G = 16
	goto k
l:
	ag = *I(p.Add(a, u(l2)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	K = 0
	o = ah + 14
	L = J
q:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 2))))
	N = K + ai
	O = L + -1
	if O != 0 {
		K = N
		o = o + 24
		L = O
		goto q
	}
	q = N
	goto m
b:
	return 0
}
func Fn22829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, d, c, l, n, o, e, q, r, s, t, b, D, w, E, F i
	var x, f, y, g, z, G, H, A, h, k, K, B, L i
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
	Fn22827(m)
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
	b = Fn22825(m, d+12, t, o, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = O
	*I(p.Add(a, v(u(b))+8)) = w + 8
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
	g = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+4)) = g
	*I(p.Add(a, u(l0))) = y
	z = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = g
	*I(p.Add(a, v(u(l0))+4)) = z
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
func Fn24813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, e, o, h, F, G, k, H, K, r, L, c, N, O, P, Q i
	var s, R, l, S, q, T, U, V, g, n, t, W, X, Y, Z, aa i
	var d, ab, ac, ad, w, x, ae, af, ag, y, z, ah, ai, A, aj, ak i
	var f i
	var al, C, D j
	E = m.G0
	e = E - 32
	m.G0 = e
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1024, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 1084, 4)))
	if F == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 829202
	Fn52178(m, 1314, 0, e+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	f = 1
b:
	m.G0 = e + 32
	return f
e:
	c = Fn12990(m, r)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(1))
	*I(p.Add(a, u(c))) = 9948728
	N = 8
	*B(p.Add(a, v(u(c))+98)) = b(N)
	*I(p.Add(a, v(u(c))+80)) = 11
	O = i(*B(p.Add(a, v(u(c))+107)))
	if O&1 != 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+80)) = 12
f:
	P = 1
	*B(p.Add(a, v(u(c))+103)) = b(P)
	Q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 356, 4))) = Q
	*I(p.Add(a, v(u(k))+352)) = c
	s = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	R = Fn9478(m, s)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	q = *I(p.Add(a, v(u(l))+4))
	if u(S-q) < 24 {
		goto g
	}
	*I(p.Add(a, v(u(l))+4)) = q + 24
	g = q
h:
	n = 1
	if g == 0 {
		f = n
		goto b
	}
	t = Fn24176(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = al
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = C
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 80, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, t, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto i
	}
	D = base.I64_extend_i32_u(R)<<32 | base.I64_extend_i32_u(s)
j:
	*J(p.Add(a, u(g))) = D
	d = 0
	ab = *I(p.Add(a, v(u(l1))+4))
	ac = Fn26118(m, k, ab, g, d, d, d, 3, d, d, d, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		f = n
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if w == 0 {
		y = d
		goto k
	}
	x = l0 + 28
	ae = Fn10068(m, w, l1, x)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		f = n
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = ag
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 568, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if z == 0 {
		goto l
	}
	ah = Fn10178(m, z, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		f = n
		goto b
	}
l:
	A = 1
	*B(p.Add(a, v(u(h))+936)) = b(A)
	aj = *I(p.Add(a, v(u(h))+24))
	if aj != 0 {
		goto m
	}
	f = 0
	goto b
c:
	k = *I(p.Add(a, v(u(h))+76))
	H = 0
	*B(p.Add(a, v(u(h))+936)) = b(H)
	K = *I(p.Add(a, v(u(o))+12))
	r = Fn9693(m, 128, K, 9685386)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	goto d
a:
	return 0
g:
	T = Fn52150(m, l, 24)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		g = T
		goto h
	}
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	D = C
	goto j
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 1002262
	Fn52178(m, 1235, 0, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = A
	goto b
}
func Fn24860(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var E, e, F, G, H, K, l, L, N, O, P, n, Q, o, R, S i
	var g, T, U, q, V, c, r, W, X, Y, h, Z, aa, ab, ac, ad i
	var k, ae, af, ag, ah, s, ai, aj, ak, t, al, f, w i
	var x, am, y, z, an, ao, A, C, ap j
	_, _, _ = W, ab, ag
	E = m.G0
	e = E - 16
	m.G0 = e
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if F != 1 {
		w = 0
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
	l = *I(p.Add(a, v(u(l0))+40))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l+-96)), 0, 4)))
	N = Fn18127(m, L, l+-104, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if P&1 != 0 {
		goto b
	}
h:
	n = 0
	Q = *I(p.Add(a, v(u(l0))+68))
	o = *I(p.Add(a, v(u(l0))+64))
	if n < Q-o {
		g = o
		goto i
	}
	Fn17613(m, l0+52, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+64))
	g = S
i:
	*I(p.Add(a, v(u(l0))+64)) = g + 1
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(T)
	U = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = U + -1
	f = n
c:
	*B(p.Add(a, v(u(l0))+152)) = b(f)
	w = f
f:
	m.G0 = e + 16
	return w
b:
	q = *I(p.Add(a, v(u(l0))+36))
	V = *I(p.Add(a, v(u(l0))+40))
	if q == V {
		goto j
	}
	if base.F64_lt(l1, d(0)) != 0 {
		goto k
	}
	x = base.I64_trunc_sat_f64_u(l1)
l:
	c = q
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if r == 0 {
		goto n
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l1
	*J(p.Add(a, u(e))) = x
	W = Fn18091(m, r, 6, e, 16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
n:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if Y == 0 {
		goto d
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if am == 0 {
		goto d
	}
	h = 0
	y = 0
o:
	Z = *I(p.Add(a, v(u(c))+36))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+h)), 0, 4)))
	ab = Fn24860(m, aa+-4, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	z = y + 1
	an = *J(p.Add(a, v(u(c))+40))
	if v(z) < v(an) {
		h = h + 4
		y = z
		goto o
	}
d:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ad == 0 {
		goto e
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ao == 0 {
		goto e
	}
	k = 0
	A = 0
p:
	ae = *I(p.Add(a, v(u(c))+48))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+k)), 0, 4)))
	ag = Fn24860(m, af+-4, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	C = A + 1
	ap = *J(p.Add(a, v(u(c))+56))
	if v(C) < v(ap) {
		k = k + 4
		A = C
		goto p
	}
e:
	s = c + 104
	ai = *I(p.Add(a, v(u(l0))+40))
	if s != ai {
		c = s
		goto m
	}
j:
	aj = Fn24986(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto q
	}
	t = 0
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if al&1 == t {
		f = t
		goto c
	}
q:
	f = 1
	goto c
a:
	return 0
k:
	x = base.I64_trunc_sat_f64_s(l1)
	goto l
}
func Fn25298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, B, C, D, E, F, G, H, K, n, f, L, N, O, P i
	var Q, R, S, T, U, V, W, X, o, Y, Z, q, aa, r, g, s i
	var h, c, d, t, k, ab, w, b, l, ac, ad, ae, af, x, ag, ah i
	var ai, y i
	var aj, ak, al, am, an, e, ao j
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	aj = m.T0[A].(func(*base.Module, i) j)(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 8)))
	if aj&ak == 0 {
		goto b
	}
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 116, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 12 {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	n = l1 + 164
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if f == K {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	N = Fn25298(m, l0, L, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		n = f
		goto g
	}
h:
	return 1
b:
	return 0
a:
	return 0
f:
	P = *I(p.Add(a, u(l1)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 116, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 2 {
		goto b
	}
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 672, 4)))
	V = m.T0[U].(func(*base.Module, i) i)(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 19 {
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	o = Fn10140(m, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto c
	}
	if o != 0 {
		goto c
	}
	Z = *I(p.Add(a, v(u(l1))+176))
	if Z == 0 {
		goto c
	}
	q = *I(p.Add(a, v(u(l1))+164))
	aa = *I(p.Add(a, v(u(l1))+168))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if q == r {
		goto c
	}
	g = q
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1708, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
	am = *J(p.Add(a, v(u(c))+136))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	e = am & an
	*J(p.Add(a, v(u(d))+32)) = al | e
	t = *I(p.Add(a, u(d)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 128, 8)))
	*J(p.Add(a, v(u(t))+128)) = ao | e
	if e == 0 {
		goto d
	}
	k = *I(p.Add(a, v(u(d))+8))
	if k == 0 {
		goto d
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	w = *I(p.Add(a, v(u(s))+152))
	if ab != w {
		goto d
	}
	b = k + 72
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b+-56)), 0, 4)))
	if j(v(e)>>(uint(base.I64_extend_i32_u(l))%64))&1 == 0 {
		goto e
	}
	ac = *I(p.Add(a, v(u(c))+160))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+l*112)), 52, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ad+ae*24)), 0, 4)))
	if af != h {
		goto e
	}
	x = c + 888 + l<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b+-44)), 0, 4)))
	*I(p.Add(a, u(x))) = ag | ah
e:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if ai == w {
		b = b + 72
		goto j
	}
d:
	y = *I(p.Add(a, u(g)))
	if y != r {
		g = y
		goto i
	}
c:
	if o != 0 {
		goto h
	}
	goto b
	goto b
}
func Fn26406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b9, c, ca, aK, cb, K, cc, t, aL, L, aM, cd, N, aN, O, ce i
	var cf, cg, P, ch, w, aO, Q, aP, ci, R, aQ, S, cj, ck, cl, T i
	var aR, V, aS, cm, W, aT, X, cn, co, cp, Y, aU, Z, aV, cq, aa i
	var aW, ab, cr, cs, ct, ac, aX, ad, aY, cu, ae, aZ, af, cv, cw, a0 i
	var cx, cy, a1, cz, cA, cB, ag, cC, x, a2, ah, a3, cD, ai, a4, aj i
	var cE, cF, cG, ak, cH, y, a5, al, a6, cI, am, a7, an, cJ, cK, cL i
	var ao, cM, z, a8, ap, a9, cN, aq, ba, ar, cO, cP, cQ, as, bb, at i
	var bc, cR, au, bd, av, cS, cT, cU, aw, be, ax, bf, cV, ay, bg, az i
	var cW, cX, bh, cY, cZ, bi, c0, c1 i
	var A, n, bj, bk, bl, aA, bm, bn, C, o, bo, bp, bq, aB, br, bs j
	var e, bt, bu, bv, aC, bw, bx, f, by, bz, bA, aD, bB, bC, g, bD j
	var bE, bF, aE, bG, bH, E, q, bI, bJ, bK, aF, bL, bM, F, r, bN j
	var bO, bP, aG, bQ, bR, G, s, bS, bT, bU, aH, bV, bW, k, bX, bY j
	var bZ, aI, b0, b1, l, b2, b3, b4, aJ, b5, b6 j
	var b7, b8 d
	_, _, _, _ = cx, cz, cY, c0
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if b9 != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aK = ca & 383
	switch aK + -1 {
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
		goto a
	case 7:
		goto i
	default:
	}
	switch aK + -257 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	case 7:
		goto p
	}
a:
	return
p:
	b8 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = b8
	bi = 0
	c0 = Fn65636(m, b8, 6, bi, l3, bi)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	goto a
n:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if bh == 0 {
		goto q
	}
	cY = Fn9465(m, l3, bh)
	a = m.M
	return
j:
	l = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = l
	cU = m.G0
	aw = cU - 16
	m.G0 = aw
	if !(-1 < l) {
	}
	be = Fn65655(m, aw+15, l)
	a = m.M
	ax = l3 + be
	if be&1 != 0 {
		goto r
	}
	ay = ax
	b4 = l
s:
	if u(ay) <= u(l3) {
		goto t
	}
	bg = ay
	aJ = b4
u:
	az = bg + -2
	b5 = 100
	b6 = base.I64_div_u_s(aJ, b5)
	cW = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aJ-b6*b5)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))) = h(cW)
	if u(l3) < u(az) {
		bg = az
		aJ = b6
		goto u
	}
t:
	cX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))) = b(cX)
	m.G0 = aw + 16
	return
o:
	k = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = k
	cQ = m.G0
	as = cQ - 16
	m.G0 = as
	if !(-1 < k) {
	}
	bb = Fn65655(m, as+15, k)
	a = m.M
	at = l3 + bb
	if bb&1 != 0 {
		goto v
	}
	au = at
	bZ = k
w:
	if u(au) <= u(l3) {
		goto x
	}
	bd = au
	aI = bZ
y:
	av = bd + -2
	b0 = 100
	b1 = base.I64_div_u_s(aI, b0)
	cS = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aI-b1*b0)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 2))) = h(cS)
	if u(l3) < u(av) {
		bd = av
		aI = b1
		goto y
	}
x:
	cT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(cT)
	m.G0 = as + 16
	return
m:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = G
	cL = m.G0
	ao = cL - 16
	m.G0 = ao
	if -1 < G {
		s = G
		z = l3
		goto z
	}
	cM = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cM)
	s = 0 - G
	z = l3 + 1
z:
	a8 = Fn65655(m, ao+15, s)
	a = m.M
	ap = z + a8
	if a8&1 != 0 {
		goto A
	}
	aq = ap
	bU = s
B:
	if u(aq) <= u(z) {
		goto C
	}
	ba = aq
	aH = bU
D:
	ar = ba + -2
	bV = 100
	bW = base.I64_div_u_s(aH, bV)
	cO = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aH-bW*bV)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 2))) = h(cO)
	if u(z) < u(ar) {
		ba = ar
		aH = bW
		goto D
	}
C:
	cP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 1))) = b(cP)
	m.G0 = ao + 16
	return
l:
	F = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = F
	cG = m.G0
	ak = cG - 16
	m.G0 = ak
	if -1 < F {
		r = F
		y = l3
		goto E
	}
	cH = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cH)
	r = 0 - F
	y = l3 + 1
E:
	a5 = Fn65655(m, ak+15, r)
	a = m.M
	al = y + a5
	if a5&1 != 0 {
		goto F
	}
	am = al
	bP = r
G:
	if u(am) <= u(y) {
		goto H
	}
	a7 = am
	aG = bP
I:
	an = a7 + -2
	bQ = 100
	bR = base.I64_div_u_s(aG, bQ)
	cJ = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aG-bR*bQ)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))) = h(cJ)
	if u(y) < u(an) {
		a7 = an
		aG = bR
		goto I
	}
H:
	cK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))) = b(cK)
	m.G0 = ak + 16
	return
k:
	E = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = E
	cB = m.G0
	ag = cB - 16
	m.G0 = ag
	if -1 < E {
		q = E
		x = l3
		goto J
	}
	cC = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cC)
	q = 0 - E
	x = l3 + 1
J:
	a2 = Fn65655(m, ag+15, q)
	a = m.M
	ah = x + a2
	if a2&1 != 0 {
		goto K
	}
	ai = ah
	bK = q
L:
	if u(ai) <= u(x) {
		goto M
	}
	a4 = ai
	aF = bK
N:
	aj = a4 + -2
	bL = 100
	bM = base.I64_div_u_s(aF, bL)
	cE = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aF-bM*bL)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))) = h(cE)
	if u(x) < u(aj) {
		a4 = aj
		aF = bM
		goto N
	}
M:
	cF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(cF)
	m.G0 = ag + 16
	return
i:
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = b7
	a1 = 0
	cz = Fn65636(m, b7, 6, a1, l3, a1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	return
g:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if a0 == 0 {
		goto O
	}
	cx = Fn9465(m, l3, a0)
	a = m.M
	return
c:
	g = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = g
	ct = m.G0
	ac = ct - 16
	m.G0 = ac
	if !(-1 < g) {
	}
	aX = Fn65655(m, ac+15, g)
	a = m.M
	ad = l3 + aX
	if aX&1 != 0 {
		goto P
	}
	ae = ad
	bF = g
Q:
	if u(ae) <= u(l3) {
		goto R
	}
	aZ = ae
	aE = bF
S:
	af = aZ + -2
	bG = 100
	bH = base.I64_div_u_s(aE, bG)
	cv = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aE-bH*bG)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 2))) = h(cv)
	if u(l3) < u(af) {
		aZ = af
		aE = bH
		goto S
	}
R:
	cw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(cw)
	m.G0 = ac + 16
	return
h:
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = f
	cp = m.G0
	Y = cp - 16
	m.G0 = Y
	if !(-1 < f) {
	}
	aU = Fn65655(m, Y+15, f)
	a = m.M
	Z = l3 + aU
	if aU&1 != 0 {
		goto T
	}
	aa = Z
	bA = f
U:
	if u(aa) <= u(l3) {
		goto V
	}
	aW = aa
	aD = bA
W:
	ab = aW + -2
	bB = 100
	bC = base.I64_div_u_s(aD, bB)
	cr = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aD-bC*bB)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 2))) = h(cr)
	if u(l3) < u(ab) {
		aW = ab
		aD = bC
		goto W
	}
V:
	cs = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(cs)
	m.G0 = Y + 16
	return
f:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = e
	cl = m.G0
	T = cl - 16
	m.G0 = T
	if !(-1 < e) {
	}
	aR = Fn65655(m, T+15, e)
	a = m.M
	V = l3 + aR
	if aR&1 != 0 {
		goto X
	}
	W = V
	bv = e
Y:
	if u(W) <= u(l3) {
		goto Z
	}
	aT = W
	aC = bv
aa:
	X = aT + -2
	bw = 100
	bx = base.I64_div_u_s(aC, bw)
	cn = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aC-bx*bw)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 2))) = h(cn)
	if u(l3) < u(X) {
		aT = X
		aC = bx
		goto aa
	}
Z:
	co = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(co)
	m.G0 = T + 16
	return
e:
	C = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = C
	cg = m.G0
	P = cg - 16
	m.G0 = P
	if -1 < C {
		o = C
		w = l3
		goto ab
	}
	ch = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(ch)
	o = 0 - C
	w = l3 + 1
ab:
	aO = Fn65655(m, P+15, o)
	a = m.M
	Q = w + aO
	if aO&1 != 0 {
		goto ac
	}
	R = Q
	bq = o
ad:
	if u(R) <= u(w) {
		goto ae
	}
	aQ = R
	aB = bq
af:
	S = aQ + -2
	br = 100
	bs = base.I64_div_u_s(aB, br)
	cj = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aB-bs*br)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 2))) = h(cj)
	if u(w) < u(S) {
		aQ = S
		aB = bs
		goto af
	}
ae:
	ck = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ck)
	m.G0 = P + 16
	return
d:
	A = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = A
	cb = m.G0
	K = cb - 16
	m.G0 = K
	if -1 < A {
		n = A
		t = l3
		goto ag
	}
	cc = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cc)
	n = 0 - A
	t = l3 + 1
ag:
	aL = Fn65655(m, K+15, n)
	a = m.M
	L = t + aL
	if aL&1 != 0 {
		goto ah
	}
	N = L
	bl = n
ai:
	if u(N) <= u(t) {
		goto aj
	}
	aN = N
	aA = bl
ak:
	O = aN + -2
	bm = 100
	bn = base.I64_div_u_s(aA, bm)
	ce = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(aA-bn*bm)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))) = h(ce)
	if u(t) < u(O) {
		aN = O
		aA = bn
		goto ak
	}
aj:
	cf = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(cf)
	m.G0 = K + 16
	return
ah:
	aM = L + -1
	bj = 10
	bk = base.I64_div_u_s(n, bj)
	cd = base.I32_wrap_i64(n-bk*bj) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 1))) = b(cd)
	N = aM
	bl = bk
	goto ai
ac:
	aP = Q + -1
	bo = 10
	bp = base.I64_div_u_s(o, bo)
	ci = base.I32_wrap_i64(o-bp*bo) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 1))) = b(ci)
	R = aP
	bq = bp
	goto ad
X:
	aS = V + -1
	bt = 10
	bu = base.I64_div_u_s(e, bt)
	cm = base.I32_wrap_i64(e-bu*bt) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 1))) = b(cm)
	W = aS
	bv = bu
	goto Y
T:
	aV = Z + -1
	by = 10
	bz = base.I64_div_u_s(f, by)
	cq = base.I32_wrap_i64(f-bz*by) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 1))) = b(cq)
	aa = aV
	bA = bz
	goto U
P:
	aY = ad + -1
	bD = 10
	bE = base.I64_div_u_s(g, bD)
	cu = base.I32_wrap_i64(g-bE*bD) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(cu)
	ae = aY
	bF = bE
	goto Q
O:
	cy = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cy)
	return
b:
	return
K:
	a3 = ah + -1
	bI = 10
	bJ = base.I64_div_u_s(q, bI)
	cD = base.I32_wrap_i64(q-bJ*bI) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(cD)
	ai = a3
	bK = bJ
	goto L
F:
	a6 = al + -1
	bN = 10
	bO = base.I64_div_u_s(r, bN)
	cI = base.I32_wrap_i64(r-bO*bN) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(cI)
	am = a6
	bP = bO
	goto G
A:
	a9 = ap + -1
	bS = 10
	bT = base.I64_div_u_s(s, bS)
	cN = base.I32_wrap_i64(s-bT*bS) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 1))) = b(cN)
	aq = a9
	bU = bT
	goto B
v:
	bc = at + -1
	bX = 10
	bY = base.I64_div_u_s(k, bX)
	cR = base.I32_wrap_i64(k-bY*bX) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 1))) = b(cR)
	au = bc
	bZ = bY
	goto w
r:
	bf = ax + -1
	b2 = 10
	b3 = base.I64_div_u_s(l, b2)
	cV = base.I32_wrap_i64(l-b3*b2) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 1))) = b(cV)
	ay = bf
	b4 = b3
	goto s
q:
	cZ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(cZ)
	return
}
func Fn26526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, d, l, n, f, C, D, o, E, b, q, F, G, c, g, H i
	var K, L, N, O, k, P, Q, R, S, T, r, U, V, W, X, Y i
	var s, Z, aa, ab, ac, t, ad, ae, w, x, e, af, ag, ah, ai, aj i
	var y, h i
	var ak, z j
	A = m.G0
	d = A - 16
	m.G0 = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if l == n {
		goto f
	}
	f = l
g:
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	o = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<(uint(o)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(E+f&255<<(uint(o)%32))), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	if q == 0 {
		goto h
	}
	F = Fn26526(m, l0, l1, q, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
h:
	c = *I(p.Add(a, v(u(b))+56))
	if c == 0 {
		goto i
	}
	g = b + 56
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 4))) = b
	*I(p.Add(a, v(u(l0))+396)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4324, 4))) = 381033
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 103, 1))))
	if H != 0 {
		goto j
	}
	K = *I(p.Add(a, u(c)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 44, 4)))
	N = m.T0[L].(func(*base.Module, i, i, i) i)(m, c, l1, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
j:
	k = 1
	P = *I(p.Add(a, u(c)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 544, 4)))
	R = m.T0[Q].(func(*base.Module, i, i) i)(m, c, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		h = k
		goto c
	}
	T = *I(p.Add(a, v(u(l0))+412))
	*I(p.Add(a, v(u(l0))+412)) = T + 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 188, 4)))
	ak = m.T0[V].(func(*base.Module, i) j)(m, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if ak != 0 {
		goto d
	}
	X = *I(p.Add(a, v(u(l1))+1024))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 1022, 1))))
	if Y&2 != 0 {
		goto d
	}
	s = *I(p.Add(a, u(g)))
	z = 4294967656
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 300, 4)))
	*J(p.Add(a, u(d))) = z
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, s, d, 2, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto d
	}
	t = 0
	ad = Fn26510(m, l1, g, t, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		h = k
		goto c
	}
d:
	w = 0
	*I(p.Add(a, v(u(l0))+564)) = w
	*I(p.Add(a, v(u(l0))+396)) = w
i:
	if l3 == 0 {
		goto e
	}
	x = *I(p.Add(a, v(u(b))+192))
	if x != 0 {
		goto k
	}
	e = b
l:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 172, 4)))
	if af == 0 {
		goto e
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 432, 4)))
	if ag != 2 {
		goto e
	}
	ah = Fn28135(m, e, l1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(e))+220))
	*I(p.Add(a, v(u(b))+220)) = aj
e:
	y = f + 1
	if n != y {
		f = y
		goto g
	}
f:
	h = 0
c:
	m.G0 = d + 16
	return h
b:
	h = 1
	goto c
a:
	return 0
k:
	e = x
	goto l
}
func Fn26649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, c, z, A, C, D, E, F, G, H, e, K, L, g, N, O i
	var P, Q, R, S, f, T, U, V, W, X, Y, h, Z, aa, ab, ac i
	var ad, l, n, d, o, ae, af, q, r, ag, ah, ai, aj, ak, al, s i
	var t, am, an, ao, w, x i
	var ap, aq j
	_, _, _, _, _, _, _, _, _, _ = A, O, R, T, X, aa, ae, ah, ak, an
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l2 == 0 {
		goto f
	}
	A = Fn9813(m, l3, 44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	Fn15767(m, z, D, E, F, G, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = 0
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	if K == e {
		f = e
		goto c
	}
	L = *I(p.Add(a, v(u(l1))+128))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 1))))
	if N != 1 {
		f = e
		goto c
	}
	O = Fn28764(m, l3, 997320, 11)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn26631(m, l0, g, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn28764(m, l3, 853674, 23)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = 1
c:
	T = Fn28764(m, l3, 997320, 11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn26630(m, l0, l1, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l1))+84))
	if W == 0 {
		goto b
	}
	X = Fn28764(m, l3, 1529939, 4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h == 0 {
		goto d
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 1))))
	if Z != 1 {
		goto d
	}
	aa = Fn28764(m, l3, 1017055, 8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ad = *I(p.Add(a, v(u(l1))+136))
	if f|base.B2i32(ad == 0) != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l1))+128))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == 0 {
		goto e
	}
	d = n
	o = l
g:
	ae = Fn28764(m, l3, 1533564, 21)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(q)
	*I(p.Add(a, v(u(c))+40)) = q
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = r
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(c))+28)) = ap
	ag = *I(p.Add(a, v(u(l0))+4))
	ah = Fn44023(m, ag, r, c+28, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if aj == 0 {
		goto h
	}
	ak = Fn28764(m, l3, 1529939, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, v(u(c))+24)) = b(s)
	*I(p.Add(a, v(u(c))+20)) = s
	t = *I(p.Add(a, k[6]))
	*I(p.Add(a, v(u(c))+16)) = t
	aq = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, v(u(c))+8)) = aq
	am = *I(p.Add(a, v(u(l0))+4))
	an = Fn44023(m, am, t, c+8, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if x != 0 {
		d = x
		o = w
		goto g
	}
e:
	m.G0 = c + 48
	return
a:
	return
d:
	Fn26646(m, l0, l1, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn28679(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, o, q, r, s, t, w, c, x, y, z, A, C, D, f, E i
	var F, G, K, L, N, O, g, P, Q, R, d, S, T, U, V, W i
	var X, Y, Z, l, aa, ab i
	var n j
	_, _, _, _ = r, z, G, Y
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 704, 4)))
	if e == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 848, 4)))
	if o == 1 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+80)) = 2014
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	r = Fn9465(m, l0+85, q)
	a = m.M
	s = 0
	t = i(*H(p.Add(a, k[7])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(t)
	w = *I(p.Add(a, k[8]))
	*I(p.Add(a, v(u(l0))+597)) = w
	return s
b:
	return 0
c:
	*I(p.Add(a, v(u(l0))+848)) = 0
	c = Fn52206(m, e<<2+64, 48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		*I(p.Add(a, v(u(l0))+80)) = 2008
		y = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
		z = Fn9465(m, l0+85, y)
		a = m.M
		A = 0
		C = i(*H(p.Add(a, k[7])))
		*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(C)
		D = *I(p.Add(a, k[8]))
		*I(p.Add(a, v(u(l0))+597)) = D
		return A
	}
	f = Fn52206(m, 40, 48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = f
	if f != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+80)) = 2008
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14841856, 4)))
	G = Fn9465(m, l0+85, F)
	a = m.M
	K = 0
	L = i(*H(p.Add(a, k[7])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(L)
	N = *I(p.Add(a, k[8]))
	*I(p.Add(a, v(u(l0))+597)) = N
	Fn9058(m, c)
	a = m.M
	return K
a:
	return 0
d:
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(O)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	*I(p.Add(a, v(u(c))+28)) = g
	*I(p.Add(a, v(u(c))+20)) = c + 64
	P = *I(p.Add(a, v(u(l0))+648))
	Q = *I(p.Add(a, v(u(l0))+704))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	d = m.T0[R].(func(*base.Module, i, i, i) i)(m, l0, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = d
	if d == 0 {
		T = *I(p.Add(a, v(u(c))+40))
		Fn9058(m, T)
		a = m.M
		Fn9058(m, c)
		a = m.M
		goto b
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, u(c))) = n
	*J(p.Add(a, v(u(l0))+656)) = n
	U = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(c))+16)) = U
	V = *I(p.Add(a, v(u(l0))+648))
	*I(p.Add(a, v(u(c))+8)) = V
	W = *I(p.Add(a, v(u(c))+40))
	X = *I(p.Add(a, v(u(l0))+652))
	Y = Fn15824(m, W, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 892, 4))) = l
	*I(p.Add(a, v(u(l0))+648)) = l
	aa = *I(p.Add(a, v(u(l0))+704))
	*I(p.Add(a, v(u(c))+44)) = aa
	ab = *I(p.Add(a, v(u(l0))+852))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = ab
	return c
}
func Fn28957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, c, aq, L, ar, N, x, as, g, at, au, av, aw, y, ax, ay i
	var O, P, h, d, az, q, aA, Q, R, S, l, aB, T, U, V, W i
	var X, z, A, C, Y, Z, aC, aD, aa, ab, aE, aF, r, D, s, aG i
	var e, ac, aH, ad, n, t, ae, af, aI, ag, ah, w, E, ai, aJ, aj i
	var aK, o, ak, aL, aM, aN, aO, aP, aQ, al, aR, aS, aT, am, F, G i
	var J, aU, K, an, ao, aV, aW, aX, f i
	var aY j
	ap = m.G0
	c = ap - 64
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if aq == 1 {
		goto i
	}
	L = 0
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	if ar != 1 {
		f = L
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	as = m.G0
	g = as - 16
	m.G0 = g
	at = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	switch at + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		y = 0
	}
d:
	m.G0 = g + 16
	if y == 0 {
		f = L
		goto a
	}
	ax = Fn28956(m, l1, N+4, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	f = ax
a:
	m.G0 = c + 64
	return f
i:
	O = c + 56
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	d = *I(p.Add(a, v(u(l1))+8))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if az == 4 {
		W = d
		X = 0
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 1))))
	if aA != 1 {
		goto m
	}
	if u(q) < u(d) {
		goto n
	}
	Q = 0
o:
	S = Q
p:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if aB != 1 {
		goto q
	}
	if u(l) < u(d) {
		goto r
	}
	T = 0
s:
	V = T
t:
	W = V + base.B2i32(u(l) < u(d))
	X = S
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = W
	*I(p.Add(a, u(O))) = X
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if z == A {
		f = 0
		goto a
	}
	C = P + 4
	*I(p.Add(a, v(u(c))+52)) = C
	Y = 10838892
	Z = 16046
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if C == aC {
		r = Y
		D = Z
		goto e
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if 5 < u(aa) {
		r = Y
		D = Z
		goto e
	}
	ab = aa << 2
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 10839152, 4)))
	aF = *I(p.Add(a, v(u(ab))+v(k[9])))
	r = aE
	D = aF
e:
	*I(p.Add(a, v(u(c))+48)) = r
	*I(p.Add(a, v(u(c))+44)) = D
	if u(A) <= u(z) {
		K = 0
		an = r
		goto u
	}
	s = z
v:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 10, 1))))
	if aG == 0 {
		goto w
	}
	G = 0
	J = 1
f:
	aU = *I(p.Add(a, v(u(c))+48))
	K = J & G
	an = aU
u:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4)))
	if ao == 0 {
		f = K
		goto a
	}
	aV = *I(p.Add(a, v(u(c))+36))
	m.T0[ao].(func(*base.Module, i))(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto x
	}
	f = K
	goto a
k:
	Fn28990(m, g+8, x, 1)
	a = m.M
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	y = base.B2i32(u(av) < u(aw))
	goto d
j:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	y = base.B2i32(au == 0)
	goto d
b:
	return 0
m:
	if u(d) < u(q) {
		goto y
	}
	R = q
z:
	S = R
	goto p
n:
	Q = d + (q ^ -1)
	goto o
y:
	R = d
	goto z
q:
	if u(d) < u(l) {
		goto A
	}
	U = l
B:
	V = U
	goto t
r:
	T = d + (l ^ -1)
	goto s
A:
	U = d
	goto B
C:
	G = F
	J = 0
	goto f
w:
	e = c + 8
	ac = *I(p.Add(a, v(u(l1))+8))
	if u(s) < u(ac) {
		goto D
	}
	aH = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(aH)
	*I(p.Add(a, u(e))) = 0
c:
	aM = *I(p.Add(a, v(u(c))+44))
	aN = m.T0[aM].(func(*base.Module, i, i, i, i) i)(m, c+36, c+8, c+52, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto E
	}
	if aN == 0 {
		goto F
	}
	am = 1
	G = am
	J = am
	goto f
D:
	ad = *I(p.Add(a, u(l1)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if n != 0 {
		goto G
	}
	t = 3
H:
	if n != 0 {
		goto I
	}
	ae = 4
J:
	if n != 0 {
		goto K
	}
	af = 4
L:
	aI = i(*B(p.Add(a, v(u(l1))+20)))
	if aI != 0 {
		goto M
	}
	ag = af * ac
N:
	ah = t*s + ae + ag
	w = ad + ah
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	switch E + -4 {
	case 0, 1, 2:
		goto g
	case 3, 4:
		goto O
	default:
	}
	ai = w + 1
	if n == 0 {
		aj = ai
		goto h
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	o = aJ
P:
	ak = *I(p.Add(a, v(u(l1))+12))
	if u(ak) < u(o) {
		goto Q
	}
	if u(ah+t) <= u(o) {
		goto R
	}
Q:
	aL = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 1))) = b(aL)
	*I(p.Add(a, u(e))) = 0
	goto c
h:
	aK = i(*H(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 2))))
	o = aK
	goto P
g:
	Fn28795(m, e, E, w+1, t+-1)
	a = m.M
	goto c
O:
	if n != 0 {
		goto g
	}
	aj = w + 1
	goto h
G:
	t = 5
	goto H
I:
	ae = 8
	goto J
K:
	af = 6
	goto L
M:
	ag = 0
	goto N
R:
	Fn28796(m, e, E, ad+o, ak-o)
	a = m.M
	goto c
E:
	aP = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 4, 4)))
	if al == 0 {
		goto S
	}
	aR = *I(p.Add(a, v(u(c))+36))
	m.T0[al].(func(*base.Module, i))(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto T
	}
S:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto b
T:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	F = s + 1
	if A != F {
		s = F
		goto v
	}
	goto C
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn29768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, o, x, z, aL, g, aM, aN, V, W, X, q, r, K, aO, Y i
	var aP, aQ, A, Z, aR, aa, aS, ab, ac, s, t, w, L, aT, ad, aU i
	var B, ae, aV, af, aW, C, ag, aX, ah, b, e, aY, ai, aZ, aj, E i
	var ak, a0, al, am, an, ao, F, a1, ap, aq, f, N, O, P, Q, R i
	var S, T, a2, h, a3, a4, ar, as, at, G, y, au, av, aw, a5, k i
	var a6, a7, ax, U, ay, az, aA, aB, c, l, a8, aC, a9, aD, H, aE i
	var ba, aF, aG, aH, aI, I, bb, aJ, n i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn d
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD j
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT j
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 j
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp j
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD j
	_ = aP
	aK = m.G0
	o = aK - 32
	m.G0 = o
	x = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		n = x
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	b = l0 + 16
	e = l0 + 32
	aY = m.G0
	ai = aY - 80
	m.G0 = ai
	aZ = Fn29759(m, b, l0)
	a = m.M
	aj = Fn29759(m, e, b)
	a = m.M
	if aZ != 0 {
		goto k
	}
	if aj == 0 {
		goto b
	}
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = bV
	E = l0 + 24
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	ak = l0 + 40
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, u(E))) = bX
	*J(p.Add(a, u(e))) = bU
	*J(p.Add(a, u(ak))) = bW
	a0 = Fn29759(m, b, l0)
	a = m.M
	if a0 == 0 {
		goto b
	}
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bZ = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = bZ
	al = l0 + 8
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	b1 = *J(p.Add(a, u(E)))
	*J(p.Add(a, u(al))) = b1
	*J(p.Add(a, u(b))) = bY
	*J(p.Add(a, u(E))) = b0
b:
	m.G0 = ai + 80
	aq = 0
	N = l0 + 48
	P = e
	R = aq
	T = aq
	f = N
	O = P
	Q = R
	S = T
l:
	if f == l1 {
		n = 1
		goto a
	}
	a2 = m.G0
	h = a2 - 16
	m.G0 = h
	bg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bg
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*D(p.Add(a, u(h))) = bh
	a3 = Fn29370(m, h+8, h)
	a = m.M
	if a3 == 0 {
		goto m
	}
	a4 = Fn29770(m, f, O)
	a = m.M
	ar = a4
n:
	m.G0 = h + 16
	if ar == 0 {
		aA = S
		goto f
	}
	as = 8
	at = o + as
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(f+as)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = ce
	cf = *J(p.Add(a, u(f)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = cf
	G = Q
o:
	y = l0 + G
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(y+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+56)), 0, 8))) = cg
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y+48)), 0, 8))) = ch
	if G != -32 {
		goto p
	}
	U = l0
q:
	ci = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = ci
	ay = 8
	cj = *J(p.Add(a, u(at)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U+ay)), 0, 8))) = cj
	az = S + 1
	if az != ay {
		aA = az
		goto f
	}
	n = base.B2i32(f+16 == l1)
a:
	m.G0 = o + 32
	return n
h:
	c = l0 + 16
	l = l1 + -16
	a8 = m.G0
	aC = a8 - 80
	m.G0 = aC
	a9 = Fn29759(m, c, l0)
	a = m.M
	aD = Fn29759(m, l, c)
	a = m.M
	if a9 != 0 {
		goto r
	}
	if aD == 0 {
		goto c
	}
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(c))) = cl
	H = l0 + 24
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	aE = l1 + -8
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
	*J(p.Add(a, u(H))) = cn
	*J(p.Add(a, u(l))) = ck
	*J(p.Add(a, u(aE))) = cm
	ba = Fn29759(m, c, l0)
	a = m.M
	if ba == 0 {
		goto c
	}
	co = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cp = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l0))) = cp
	aF = l0 + 8
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
	cr = *J(p.Add(a, u(H)))
	*J(p.Add(a, u(aF))) = cr
	*J(p.Add(a, u(c))) = co
	*J(p.Add(a, u(H))) = cq
c:
	m.G0 = aC + 80
	n = x
	goto a
j:
	s = l0 + 16
	t = l0 + 32
	w = l0 + 48
	L = l1 + -16
	aT = m.G0
	ad = aT - 64
	m.G0 = ad
	Fn29761(m, l0, s, t, w, l2)
	a = m.M
	aU = Fn29759(m, L, w)
	a = m.M
	if aU == 0 {
		goto d
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, u(w))) = bF
	B = l0 + 56
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	ae = l1 + -8
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(B))) = bH
	*J(p.Add(a, u(L))) = bE
	*J(p.Add(a, u(ae))) = bG
	aV = Fn29759(m, w, t)
	a = m.M
	if aV == 0 {
		goto d
	}
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	bJ = *J(p.Add(a, u(w)))
	*J(p.Add(a, u(t))) = bJ
	af = l0 + 40
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	bL = *J(p.Add(a, u(B)))
	*J(p.Add(a, u(af))) = bL
	*J(p.Add(a, u(w))) = bI
	*J(p.Add(a, u(B))) = bK
	aW = Fn29759(m, t, s)
	a = m.M
	if aW == 0 {
		goto d
	}
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	bN = *J(p.Add(a, u(t)))
	*J(p.Add(a, u(s))) = bN
	C = l0 + 24
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	ag = l0 + 40
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(C))) = bP
	*J(p.Add(a, u(t))) = bM
	*J(p.Add(a, u(ag))) = bO
	aX = Fn29759(m, s, l0)
	a = m.M
	if aX == 0 {
		goto d
	}
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bR = *J(p.Add(a, u(s)))
	*J(p.Add(a, u(l0))) = bR
	ah = l0 + 8
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	bT = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(ah))) = bT
	*J(p.Add(a, u(s))) = bQ
	*J(p.Add(a, u(C))) = bS
d:
	m.G0 = ad + 64
	n = x
	goto a
i:
	q = l0 + 16
	r = l0 + 32
	K = l1 + -16
	aO = m.G0
	Y = aO - 48
	m.G0 = Y
	aP = Fn29760(m, l0, q, r, l2)
	a = m.M
	aQ = Fn29759(m, K, r)
	a = m.M
	if aQ == 0 {
		goto e
	}
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	*J(p.Add(a, u(r))) = bt
	A = l0 + 40
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	Z = l1 + -8
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(A))) = bv
	*J(p.Add(a, u(K))) = bs
	*J(p.Add(a, u(Z))) = bu
	aR = Fn29759(m, r, q)
	a = m.M
	if aR == 0 {
		goto e
	}
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	bx = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(q))) = bx
	aa = l0 + 24
	by = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	bz = *J(p.Add(a, u(A)))
	*J(p.Add(a, u(aa))) = bz
	*J(p.Add(a, u(r))) = bw
	*J(p.Add(a, u(A))) = by
	aS = Fn29759(m, q, l0)
	a = m.M
	if aS == 0 {
		goto e
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bB = *J(p.Add(a, u(q)))
	*J(p.Add(a, u(l0))) = bB
	ab = l0 + 8
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = l0 + 24
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = bD
	*J(p.Add(a, u(q))) = bA
	*J(p.Add(a, u(ac))) = bC
e:
	m.G0 = Y + 48
	n = x
	goto a
g:
	z = l1 + -16
	aL = m.G0
	g = aL - 16
	m.G0 = g
	bc = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bc
	bd = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, u(g))) = bd
	aM = Fn29370(m, g+8, g)
	a = m.M
	if aM == 0 {
		goto s
	}
	aN = Fn29770(m, z, l0)
	a = m.M
	V = aN
t:
	m.G0 = g + 16
	if V == 0 {
		n = x
		goto a
	}
	bo = *J(p.Add(a, u(l0)))
	bp = *J(p.Add(a, u(z)))
	*J(p.Add(a, u(l0))) = bp
	W = l0 + 8
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	X = l1 + -8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(W))) = br
	*J(p.Add(a, u(z))) = bo
	*J(p.Add(a, u(X))) = bq
	n = x
	goto a
s:
	be = *D(p.Add(a, v(u(g))+8))
	bf = *D(p.Add(a, u(g)))
	V = base.F64_lt(be, bf)
	goto t
k:
	if aj != 0 {
		b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		b3 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(l0))) = b3
		am = l0 + 8
		b4 = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
		an = l0 + 40
		b5 = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
		*J(p.Add(a, u(am))) = b5
		*J(p.Add(a, u(e))) = b2
		*J(p.Add(a, u(an))) = b4
		goto b
	}
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = b7
	ao = l0 + 8
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	F = l0 + 24
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*J(p.Add(a, u(ao))) = b9
	*J(p.Add(a, u(b))) = b6
	*J(p.Add(a, u(F))) = b8
	a1 = Fn29759(m, e, b)
	a = m.M
	if a1 == 0 {
		goto b
	}
	ca = *J(p.Add(a, u(b)))
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, u(b))) = cb
	cc = *J(p.Add(a, u(F)))
	ap = l0 + 40
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(F))) = cd
	*J(p.Add(a, u(e))) = ca
	*J(p.Add(a, u(ap))) = cc
	goto b
f:
	aB = 16
	N = f + aB
	P = f
	R = Q + aB
	T = aA
	f = N
	O = P
	Q = R
	S = T
	goto l
m:
	bi = *D(p.Add(a, v(u(h))+8))
	bj = *D(p.Add(a, u(h)))
	ar = base.F64_lt(bi, bj)
	goto n
u:
	U = l0 + au + 48
	goto q
p:
	au = G + -16
	av = 16
	aw = y + av
	a5 = m.G0
	k = a5 - av
	m.G0 = k
	bk = *D(p.Add(a, u(o)))
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bk
	bl = *D(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*D(p.Add(a, u(k))) = bl
	a6 = Fn29370(m, k+8, k)
	a = m.M
	if a6 == 0 {
		goto v
	}
	a7 = Fn29770(m, o, aw)
	a = m.M
	ax = a7
w:
	m.G0 = k + 16
	if ax != 0 {
		G = au
		goto o
	}
	goto u
v:
	bm = *D(p.Add(a, v(u(k))+8))
	bn = *D(p.Add(a, u(k)))
	ax = base.F64_lt(bm, bn)
	goto w
r:
	if aD != 0 {
		cs = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		ct = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
		*J(p.Add(a, u(l0))) = ct
		aG = l0 + 8
		cu = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
		aH = l1 + -8
		cv = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
		*J(p.Add(a, u(aG))) = cv
		*J(p.Add(a, u(l))) = cs
		*J(p.Add(a, u(aH))) = cu
		goto c
	}
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(l0))) = cx
	aI = l0 + 8
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	I = l0 + 24
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
	*J(p.Add(a, u(aI))) = cz
	*J(p.Add(a, u(c))) = cw
	*J(p.Add(a, u(I))) = cy
	bb = Fn29759(m, l, c)
	a = m.M
	if bb == 0 {
		goto c
	}
	cA = *J(p.Add(a, u(c)))
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, u(c))) = cB
	cC = *J(p.Add(a, u(I)))
	aJ = l1 + -8
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8)))
	*J(p.Add(a, u(I))) = cD
	*J(p.Add(a, u(l))) = cA
	*J(p.Add(a, u(aJ))) = cC
	goto c
}
func Fn29825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a4, o, q, a5, P, a6, e, a7, a8, Q, R, S, T, r, s, C i
	var a9, U, ba, bb, V, W, bc, X, Y, Z, bd, aa, ab, ac, t, w i
	var x, E, be, ad, bf, ae, af, bg, ag, ah, ai, bh, aj, ak, al, bi i
	var am, an, ao, ap, f, b, bj, aq, bk, ar, as, at, bl, au, av, aw i
	var y, ax, ay, az, aA, bm, aB, aC, aD, aE, c, F, G, H, K, L i
	var N, O, bn, g, bo, bp, aF, aG, z, A, aH, aI, aJ, aK, bq, h i
	var br, bs, aL, aM, aN, aO, k, l, bt, aP, bu, aQ, aR, aS, bv, aT i
	var aU, aV, B, aW, aX, aY, aZ, bw, a0, a1, a2, n, a3 i
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY j
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce j
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu j
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK j
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY j
	_ = ba
	a4 = m.G0
	o = a4 - 48
	m.G0 = o
	q = 1
	a5 = base.I32_div_s(l1-l0, i(24))
	switch a5 {
	case 0, 1:
		n = q
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
	ap = 48
	f = l0 + 24
	b = l0 + ap
	bj = m.G0
	aq = bj - 112
	m.G0 = aq
	bk = Fn29593(m, f, l0)
	a = m.M
	ar = Fn29593(m, b, f)
	a = m.M
	if bk != 0 {
		goto k
	}
	if ar == 0 {
		goto b
	}
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, v(u(f))+8)) = cg
	as = l0 + 40
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	at = l0 + 64
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(as))) = ci
	*J(p.Add(a, v(u(b))+8)) = cf
	*J(p.Add(a, u(at))) = ch
	bl = Fn29593(m, f, l0)
	a = m.M
	if bl == 0 {
		goto b
	}
	cj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	au = l0 + 32
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = ck
	av = l0 + 16
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	aw = l0 + 40
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(av))) = cm
	*J(p.Add(a, u(au))) = cj
	*J(p.Add(a, u(aw))) = cl
b:
	m.G0 = aq + 112
	aE = o + 8
	F = l0 + 72
	H = b
	L = ap
	O = 0
	c = F
	G = H
	K = L
	N = O
l:
	if c == l1 {
		n = 1
		goto a
	}
	bn = m.G0
	g = bn - 16
	m.G0 = g
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = bB
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 8)))
	*D(p.Add(a, u(g))) = bC
	bo = Fn29370(m, g+8, g)
	a = m.M
	if bo == 0 {
		goto m
	}
	bp = Fn29595(m, c, G)
	a = m.M
	aF = bp
n:
	m.G0 = g + 16
	if aF == 0 {
		aN = N
		goto f
	}
	cz = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8))) = cz
	a3 = 16
	aG = o + a3
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(c+a3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8))) = cA
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10841320
	z = K
o:
	A = l0 + z
	aH = A + 16
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+40)), 0, 8))) = cB
	aI = A + 8
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A+32)), 0, 8))) = cC
	if z == 0 {
		goto p
	}
	aJ = z + -24
	aK = aJ + l0
	bq = m.G0
	h = bq - 16
	m.G0 = h
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bF
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	*D(p.Add(a, u(h))) = bG
	br = Fn29370(m, h+8, h)
	a = m.M
	if br == 0 {
		goto q
	}
	bs = Fn29595(m, o, aK)
	a = m.M
	aL = bs
r:
	m.G0 = h + 16
	if aL != 0 {
		z = aJ
		goto o
	}
p:
	cD = *J(p.Add(a, u(aG)))
	*J(p.Add(a, u(aH))) = cD
	cE = *J(p.Add(a, u(aE)))
	*J(p.Add(a, u(aI))) = cE
	aM = N + 1
	if aM != 8 {
		aN = aM
		goto f
	}
	n = base.B2i32(c+24 == l1)
a:
	m.G0 = o + 48
	return n
h:
	k = l0 + 24
	l = l1 + -24
	bt = m.G0
	aP = bt - 112
	m.G0 = aP
	bu = Fn29593(m, k, l0)
	a = m.M
	aQ = Fn29593(m, l, k)
	a = m.M
	if bu != 0 {
		goto s
	}
	if aQ == 0 {
		goto c
	}
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = cG
	aR = l0 + 40
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 8)))
	aS = l1 + -8
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	*J(p.Add(a, u(aR))) = cI
	*J(p.Add(a, v(u(l))+8)) = cF
	*J(p.Add(a, u(aS))) = cH
	bv = Fn29593(m, k, l0)
	a = m.M
	if bv == 0 {
		goto c
	}
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	aT = l0 + 32
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cK
	aU = l0 + 16
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l0 + 40
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = cM
	*J(p.Add(a, u(aT))) = cJ
	*J(p.Add(a, u(aV))) = cL
c:
	m.G0 = aP + 112
	n = q
	goto a
j:
	t = l0 + 24
	w = l0 + 48
	x = l0 + 72
	E = l1 + -24
	be = m.G0
	ad = be - 80
	m.G0 = ad
	Fn29818(m, l0, t, w, x, l2)
	a = m.M
	bf = Fn29593(m, E, x)
	a = m.M
	if bf == 0 {
		goto d
	}
	bZ = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	*J(p.Add(a, v(u(x))+8)) = b0
	ae = l0 + 88
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	af = l1 + -8
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, u(ae))) = b2
	*J(p.Add(a, v(u(E))+8)) = bZ
	*J(p.Add(a, u(af))) = b1
	bg = Fn29593(m, x, w)
	a = m.M
	if bg == 0 {
		goto d
	}
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	ag = l0 + 80
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, v(u(w))+8)) = b4
	ah = l0 + 64
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 88
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, u(ah))) = b6
	*J(p.Add(a, u(ag))) = b3
	*J(p.Add(a, u(ai))) = b5
	bh = Fn29593(m, w, t)
	a = m.M
	if bh == 0 {
		goto d
	}
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	aj = l0 + 56
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, v(u(t))+8)) = b8
	ak = l0 + 40
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	al = l0 + 64
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(ak))) = ca
	*J(p.Add(a, u(aj))) = b7
	*J(p.Add(a, u(al))) = b9
	bi = Fn29593(m, t, l0)
	a = m.M
	if bi == 0 {
		goto d
	}
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	am = l0 + 32
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cc
	an = l0 + 16
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	ao = l0 + 40
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, u(an))) = ce
	*J(p.Add(a, u(am))) = cb
	*J(p.Add(a, u(ao))) = cd
d:
	m.G0 = ad + 80
	n = q
	goto a
i:
	r = l0 + 24
	s = l0 + 48
	C = l1 + -24
	a9 = m.G0
	U = a9 - 64
	m.G0 = U
	ba = Fn29817(m, l0, r, s, l2)
	a = m.M
	bb = Fn29593(m, C, s)
	a = m.M
	if bb == 0 {
		goto e
	}
	bN = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	bO = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, v(u(s))+8)) = bO
	V = l0 + 64
	bP = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	W = l1 + -8
	bQ = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	*J(p.Add(a, u(V))) = bQ
	*J(p.Add(a, v(u(C))+8)) = bN
	*J(p.Add(a, u(W))) = bP
	bc = Fn29593(m, s, r)
	a = m.M
	if bc == 0 {
		goto e
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	X = l0 + 56
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, v(u(r))+8)) = bS
	Y = l0 + 40
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	Z = l0 + 64
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	*J(p.Add(a, u(Y))) = bU
	*J(p.Add(a, u(X))) = bR
	*J(p.Add(a, u(Z))) = bT
	bd = Fn29593(m, r, l0)
	a = m.M
	if bd == 0 {
		goto e
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	aa = l0 + 32
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bW
	ab = l0 + 16
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	ac = l0 + 40
	bY = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 8)))
	*J(p.Add(a, u(ab))) = bY
	*J(p.Add(a, u(aa))) = bV
	*J(p.Add(a, u(ac))) = bX
e:
	m.G0 = U + 64
	n = q
	goto a
g:
	P = l1 + -24
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	bx = *D(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bx
	by = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, u(e))) = by
	a7 = Fn29370(m, e+8, e)
	a = m.M
	if a7 == 0 {
		goto t
	}
	a8 = Fn29595(m, P, l0)
	a = m.M
	Q = a8
u:
	m.G0 = e + 16
	if Q == 0 {
		n = q
		goto a
	}
	bJ = *J(p.Add(a, v(u(l0))+8))
	R = l1 + -16
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bK
	S = l0 + 16
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	T = l1 + -8
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(S))) = bM
	*J(p.Add(a, u(R))) = bJ
	*J(p.Add(a, u(T))) = bL
	n = q
	goto a
t:
	bz = *D(p.Add(a, v(u(e))+8))
	bA = *D(p.Add(a, u(e)))
	Q = base.F64_lt(bz, bA)
	goto u
k:
	y = l0 + 8
	if ar != 0 {
		cn = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		co = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		*J(p.Add(a, u(y))) = co
		ax = l0 + 16
		cp = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l0 + 64
		cq = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cq
		*J(p.Add(a, v(u(b))+8)) = cn
		*J(p.Add(a, u(ay))) = cp
		goto b
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*J(p.Add(a, u(y))) = cs
	az = l0 + 16
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8)))
	aA = l0 + 40
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	*J(p.Add(a, u(az))) = cu
	*J(p.Add(a, v(u(f))+8)) = cr
	*J(p.Add(a, u(aA))) = ct
	bm = Fn29593(m, b, f)
	a = m.M
	if bm == 0 {
		goto b
	}
	aB = l0 + 32
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, u(aB))) = cw
	aC = l0 + 40
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 64
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cy
	*J(p.Add(a, v(u(b))+8)) = cv
	*J(p.Add(a, u(aD))) = cx
	goto b
f:
	aO = 24
	F = c + aO
	H = c
	L = K + aO
	O = aN
	c = F
	G = H
	K = L
	N = O
	goto l
m:
	bD = *D(p.Add(a, v(u(g))+8))
	bE = *D(p.Add(a, u(g)))
	aF = base.F64_lt(bD, bE)
	goto n
q:
	bH = *D(p.Add(a, v(u(h))+8))
	bI = *D(p.Add(a, u(h)))
	aL = base.F64_lt(bH, bI)
	goto r
s:
	B = l0 + 8
	if aQ != 0 {
		cN = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
		cO = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
		*J(p.Add(a, u(B))) = cO
		aW = l0 + 16
		cP = *J(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 8)))
		aX = l1 + -8
		cQ = *J(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 8)))
		*J(p.Add(a, u(aW))) = cQ
		*J(p.Add(a, v(u(l))+8)) = cN
		*J(p.Add(a, u(aX))) = cP
		goto c
	}
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*J(p.Add(a, u(B))) = cS
	aY = l0 + 16
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 8)))
	aZ = l0 + 40
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 8)))
	*J(p.Add(a, u(aY))) = cU
	*J(p.Add(a, v(u(k))+8)) = cR
	*J(p.Add(a, u(aZ))) = cT
	bw = Fn29593(m, l, k)
	a = m.M
	if bw == 0 {
		goto c
	}
	a0 = l0 + 32
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 8)))
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, u(a0))) = cW
	a1 = l0 + 40
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 8)))
	a2 = l1 + -8
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 8)))
	*J(p.Add(a, u(a1))) = cY
	*J(p.Add(a, v(u(l))+8)) = cV
	*J(p.Add(a, u(a2))) = cX
	goto c
}
func Fn30206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, d, e, h, I, K, t, w, L, N, x, O, P, y, b, k i
	var z, l, n, o, q, r, Q, R, A, B, g, f, C, S, T, s i
	var D, E, F, G, U, V, c i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af j
	_, _ = O, U
	H = m.G0
	d = H - 32
	m.G0 = d
	e = 1
	switch (l1 - l0) >> 4 {
	case 0, 1:
		c = e
		goto a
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
	x = l0 + 32
	O = Fn30198(m, l0, l0+16, x, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	y = 0
	k = l0 + 48
	l = x
	o = y
	r = y
	b = k
	z = l
	n = o
	q = r
i:
	if b == l1 {
		c = 1
		goto a
	}
	Q = Fn30197(m, b, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q == 0 {
		F = q
		goto c
	}
	A = 8
	B = d + A
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(b+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ab
	g = n
j:
	f = l0 + g
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+56)), 0, 8))) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+48)), 0, 8))) = ad
	if g != -32 {
		goto k
	}
	s = l0
l:
	ae = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = ae
	D = 8
	af = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s+D)), 0, 8))) = af
	E = q + 1
	if E != D {
		F = E
		goto c
	}
	c = base.B2i32(b+16 == l1)
a:
	m.G0 = d + 32
	return c
f:
	U = Fn30198(m, l0, l0+16, l1+-16, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = e
	goto a
h:
	Fn30200(m, l0, l0+16, l0+32, l0+48, l1+-16, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	c = e
	goto a
g:
	Fn30199(m, l0, l0+16, l0+32, l1+-16, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = e
	goto a
e:
	h = l1 + -16
	I = Fn30197(m, h, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if I == 0 {
		c = e
		goto a
	}
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l0))) = X
	t = l0 + 8
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	w = l1 + -8
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(t))) = Z
	*J(p.Add(a, u(h))) = W
	*J(p.Add(a, u(w))) = Y
	c = e
	goto a
b:
	return 0
c:
	G = 16
	k = b + G
	l = b
	o = n + G
	r = F
	b = k
	z = l
	n = o
	q = r
	goto i
d:
	s = l0 + C + 48
	goto l
k:
	C = g + -16
	S = Fn30197(m, d, f+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S != 0 {
		g = C
		goto j
	}
	goto d
	goto d
}
func Fn30404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, e, L, N, O, r, s, t, P, Q, w, x, R, S, y i
	var b, h, z, k, l, n, o, q, T, U, A, f, g, B, C, D i
	var V, W, E, F, G, X, Y, c, H i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai j
	_, _ = R, X
	K = m.G0
	d = K - 48
	m.G0 = d
	e = 1
	L = base.I32_div_s(l1-l0, i(24))
	switch L {
	case 0, 1:
		c = e
		goto a
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	default:
	}
	w = 48
	x = l0 + w
	R = Fn30396(m, l0, l0+24, x, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	y = d + 8
	h = l0 + 72
	k = x
	n = w
	q = 0
	b = h
	z = k
	l = n
	o = q
h:
	if b == l1 {
		c = 1
		goto a
	}
	T = Fn30381(m, b, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T == 0 {
		F = o
		goto c
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = ad
	H = 16
	A = d + H
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10841392
	f = l
i:
	g = l0 + f
	B = g + 16
	af = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+40)), 0, 8))) = af
	C = g + 8
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+32)), 0, 8))) = ag
	if f == 0 {
		goto j
	}
	D = f + -24
	V = Fn30381(m, d, D+l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		f = D
		goto i
	}
j:
	ah = *J(p.Add(a, u(A)))
	*J(p.Add(a, u(B))) = ah
	ai = *J(p.Add(a, u(y)))
	*J(p.Add(a, u(C))) = ai
	E = o + 1
	if E != 8 {
		F = E
		goto c
	}
	c = base.B2i32(b+24 == l1)
a:
	m.G0 = d + 48
	return c
e:
	X = Fn30396(m, l0, l0+24, l1+-24, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = e
	goto a
g:
	Fn30398(m, l0, l0+24, l0+48, l0+72, l1+-24, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	c = e
	goto a
f:
	Fn30397(m, l0, l0+24, l0+48, l1+-24, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = e
	goto a
d:
	N = Fn30381(m, l1+-24, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		c = e
		goto a
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	r = l1 + -16
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = aa
	s = l0 + 16
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	t = l1 + -8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, u(s))) = ac
	*J(p.Add(a, u(r))) = Z
	*J(p.Add(a, u(t))) = ab
	c = e
	goto a
b:
	return 0
c:
	G = 24
	h = b + G
	k = b
	n = l + G
	q = F
	b = h
	z = k
	l = n
	o = q
	goto h
}
func Fn30994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, d, t, w, x, f, y, z, A, B, C, D, E, F, G, b i
	var e, H, ae, k, K, L, N, O, af, ag, ah, l, P, g, n, c i
	var o, h, q, Q, R, ai, aj, S, ak, r, T, U, V, W, al, am i
	var an, s, X, Y, Z, aa, ab, ac, ao i
	var ap, aq, ar, as, at, au j
	ad = m.G0
	d = ad - 176
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t == w {
		goto a
	}
	x = t + 168
	f = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if x-y == 4032 {
		goto d
	}
	A = y
	B = x
	C = f
e:
	D = d + 32
	E = d + 16
	F = A
	G = w
	b = B
	e = C
f:
	if b == G {
		goto a
	}
	if b != F {
		k = b
		K = e
		goto g
	}
	H = e + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	k = ae + 4032
	K = H
g:
	L = k + -168
	N = b + 44
	O = k + -124
	af = Fn29683(m, N, O)
	a = m.M
	if af == 0 {
		goto h
	}
	l = 1
b:
	if l == 0 {
		goto i
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ap
	P = d + 24
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 10841320
	base.MemoryCopy(m, D, b+24, i(144))
	n = b
	o = L
	q = K
	g = n
	c = o
	h = q
j:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ar
	Q = 16
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8))) = as
	R = c + 24
	base.MemoryCopy(m, g+24, R, i(144))
	ai = *I(p.Add(a, v(u(l0))+4))
	if c == ai {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == aj {
		goto l
	}
	r = c
	T = h
m:
	U = r + -168
	V = d + 52
	W = r + -124
	al = Fn29683(m, V, W)
	a = m.M
	if al == 0 {
		goto n
	}
	s = 1
c:
	if s != 0 {
		n = c
		o = U
		q = T
		g = n
		c = o
		h = q
		goto j
	}
k:
	at = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = at
	au = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = au
	base.MemoryCopy(m, R, D, i(144))
i:
	X = b + 168
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if X-Y != 4032 {
		aa = Y
		ab = X
		ac = e
		goto o
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aa = Z
	ab = Z
	ac = e + 4
o:
	ao = *I(p.Add(a, v(u(l1))+4))
	F = aa
	G = ao
	b = ab
	e = ac
	goto f
a:
	m.G0 = d + 176
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = z
	B = z
	C = f + 4
	goto e
h:
	ag = Fn29684(m, N, O)
	a = m.M
	if ag == 0 {
		l = 0
		goto b
	}
	ah = Fn31003(m, b, L)
	a = m.M
	l = ah
	goto b
l:
	S = h + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	r = ak + 4032
	T = S
	goto m
n:
	am = Fn29684(m, V, W)
	a = m.M
	if am == 0 {
		s = 0
		goto c
	}
	an = Fn31003(m, d+8, U)
	a = m.M
	s = an
	goto c
}
func Fn31076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, k, q, V, r, s, W, X, Y, Z, c, aa, ab, t, w i
	var ac, x, ad, o, l, ae, af, y, z, ag, ah, f, g, A, ai, B i
	var aj, ak, C, al, E, am, an, h, n, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, j, ay, e, F, az, aA, aB, aC, aD, G, aE, aF, H i
	var aG, J, K, aH, L, aI, aJ, N, O, aK, aL, P, Q, aM, aN, R i
	var S, T d
	U = m.G0
	b = U - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == q {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = k
	V = base.I32_div_s(q-k, i(20))
	*I(p.Add(a, v(u(b))+8)) = V
	r = *I(p.Add(a, v(u(b))+12))
	s = r + 1
	*I(p.Add(a, v(u(b))+12)) = s
	if r < -1 {
		goto e
	}
	W = *I(p.Add(a, v(u(b))+8))
	if W <= s {
		goto e
	}
	X = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = X + 20
k:
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, u(l0)))
	c = Z
l:
	if c == Y {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = ab + t
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(w)>>2)&1073741820)), 0, 4)))
	x = ac + w&15*248
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = x + ad*104
	l = o + 40
	if l2 == 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(b))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if t != af {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = y + 1
	*I(p.Add(a, v(u(b))+12)) = z
	if y < -1 {
		goto f
	}
	ag = *I(p.Add(a, v(u(b))+8))
	if ag <= z {
		goto f
	}
	ah = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ah + 20
b:
	f = o + 44
m:
	g = *I(p.Add(a, v(u(b))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if A < 1 {
		e = g
		goto c
	}
	ai = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ai == B {
		e = g
		goto c
	}
	aj = *I(p.Add(a, v(u(l1))+4))
	ak = *I(p.Add(a, v(u(l1))+16))
	C = ak + B
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(C)>>2)&1073741820)), 0, 4)))
	E = al + C&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	if A != am {
		e = g
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = E + an*104 + 44
	n = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ao != ap {
		j = n
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if aq != ar {
		j = n
		goto a
	}
	as = *I(p.Add(a, v(u(f))+8))
	at = *I(p.Add(a, v(u(h))+8))
	if as != at {
		j = n
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if au != av {
		j = n
		goto a
	}
	aw = *I(p.Add(a, v(u(f))+4))
	ax = *I(p.Add(a, v(u(h))+4))
	j = base.B2i32(aw == ax)
a:
	if j != 0 {
		goto n
	}
	ay = *I(p.Add(a, v(u(b))+4))
	e = ay
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4))) = F
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	*I(p.Add(a, v(u(l))+56)) = aA
	aB = *I(p.Add(a, v(u(l))+16))
	aC = *I(p.Add(a, v(u(l1))+4))
	aD = *I(p.Add(a, v(u(l1))+16))
	G = F + aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(G)>>2)&1073741820)), 0, 4)))
	aF = *I(p.Add(a, v(u(e))+4))
	H = aE + G&15*248 + aF*104
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 4)))
	if aB != aG {
		goto g
	}
	R = 64
	J = o + R
	K = H + R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(S, T)), d(50)) == 0 {
		goto o
	}
	aH = Fn29607(m, J, K)
	a = m.M
	L = aH
p:
	if L == 0 {
		goto g
	}
	aI = *I(p.Add(a, v(u(b))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4))) = aJ
g:
	if l2 != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = N + 1
	*I(p.Add(a, v(u(b))+12)) = O
	if N < -1 {
		goto i
	}
	aK = *I(p.Add(a, v(u(b))+8))
	if aK <= O {
		goto i
	}
	aL = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = aL + 20
h:
	c = c + 20
	goto l
d:
	m.G0 = b + 16
	return
e:
	Fn31553(m, b)
	a = m.M
	goto k
f:
	Fn31553(m, b)
	a = m.M
	goto b
n:
	P = *I(p.Add(a, v(u(b))+12))
	Q = P + 1
	*I(p.Add(a, v(u(b))+12)) = Q
	if P < -1 {
		goto j
	}
	aM = *I(p.Add(a, v(u(b))+8))
	if aM <= Q {
		goto j
	}
	aN = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = aN + 20
q:
	goto m
o:
	L = base.F64_lt(S, T)
	goto p
i:
	Fn31553(m, b)
	a = m.M
	goto h
j:
	Fn31553(m, b)
	a = m.M
	goto q
}
func Fn33026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, d, t, w, x, f, y, z, A, B, C, D, E, F, G, b i
	var e, H, ae, k, K, L, N, O, af, ag, ah, l, P, g, n, c i
	var o, h, q, Q, R, ai, aj, S, ak, r, T, U, V, W, al, am i
	var an, s, X, Y, Z, aa, ab, ac, ao i
	var ap, aq, ar, as, at, au j
	ad = m.G0
	d = ad - 176
	m.G0 = d
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if t == w {
		goto a
	}
	x = t + 168
	f = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if x-y == 4032 {
		goto d
	}
	A = y
	B = x
	C = f
e:
	D = d + 32
	E = d + 16
	F = A
	G = w
	b = B
	e = C
f:
	if b == G {
		goto a
	}
	if b != F {
		k = b
		K = e
		goto g
	}
	H = e + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	k = ae + 4032
	K = H
g:
	L = k + -168
	N = b + 44
	O = k + -124
	af = Fn29683(m, N, O)
	a = m.M
	if af == 0 {
		goto h
	}
	l = 1
b:
	if l == 0 {
		goto i
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = ap
	P = d + 24
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 10841392
	base.MemoryCopy(m, D, b+24, i(144))
	n = b
	o = L
	q = K
	g = n
	c = o
	h = q
j:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ar
	Q = 16
	as = *J(p.Add(a, base.MemoryEA(m, v(u(c+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+Q)), 0, 8))) = as
	R = c + 24
	base.MemoryCopy(m, g+24, R, i(144))
	ai = *I(p.Add(a, v(u(l0))+4))
	if c == ai {
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if c == aj {
		goto l
	}
	r = c
	T = h
m:
	U = r + -168
	V = d + 52
	W = r + -124
	al = Fn29683(m, V, W)
	a = m.M
	if al == 0 {
		goto n
	}
	s = 1
c:
	if s != 0 {
		n = c
		o = U
		q = T
		g = n
		c = o
		h = q
		goto j
	}
k:
	at = *J(p.Add(a, u(E)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = at
	au = *J(p.Add(a, u(P)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = au
	base.MemoryCopy(m, R, D, i(144))
i:
	X = b + 168
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if X-Y != 4032 {
		aa = Y
		ab = X
		ac = e
		goto o
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	aa = Z
	ab = Z
	ac = e + 4
o:
	ao = *I(p.Add(a, v(u(l1))+4))
	F = aa
	G = ao
	b = ab
	e = ac
	goto f
a:
	m.G0 = d + 176
	return
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	A = z
	B = z
	C = f + 4
	goto e
h:
	ag = Fn29684(m, N, O)
	a = m.M
	if ag == 0 {
		l = 0
		goto b
	}
	ah = Fn33035(m, b, L)
	a = m.M
	l = ah
	goto b
l:
	S = h + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	r = ak + 4032
	T = S
	goto m
n:
	am = Fn29684(m, V, W)
	a = m.M
	if am == 0 {
		s = 0
		goto c
	}
	an = Fn33035(m, d+8, U)
	a = m.M
	s = an
	goto c
}
func Fn33110(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var U, b, k, q, V, r, s, W, X, Y, Z, c, aa, ab, t, w i
	var ac, x, ad, o, l, ae, af, y, z, ag, ah, f, g, A, ai, B i
	var aj, ak, C, al, E, am, an, h, n, ao, ap, aq, ar, as, at, au i
	var av, aw, ax, j, ay, e, F, az, aA, aB, aC, aD, G, aE, aF, H i
	var aG, J, K, aH, L, aI, aJ, N, O, aK, aL, P, Q, aM, aN, R i
	var S, T d
	U = m.G0
	b = U - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if k == q {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+4)) = k
	*I(p.Add(a, u(b))) = k
	V = base.I32_div_s(q-k, i(20))
	*I(p.Add(a, v(u(b))+8)) = V
	r = *I(p.Add(a, v(u(b))+12))
	s = r + 1
	*I(p.Add(a, v(u(b))+12)) = s
	if r < -1 {
		goto e
	}
	W = *I(p.Add(a, v(u(b))+8))
	if W <= s {
		goto e
	}
	X = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = X + 20
k:
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = *I(p.Add(a, u(l0)))
	c = Z
l:
	if c == Y {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = ab + t
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+i(u(w)>>2)&1073741820)), 0, 4)))
	x = ac + w&15*248
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	o = x + ad*104
	l = o + 40
	if l2 == 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(b))+4))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if t != af {
		goto b
	}
	y = *I(p.Add(a, v(u(b))+12))
	z = y + 1
	*I(p.Add(a, v(u(b))+12)) = z
	if y < -1 {
		goto f
	}
	ag = *I(p.Add(a, v(u(b))+8))
	if ag <= z {
		goto f
	}
	ah = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = ah + 20
b:
	f = o + 44
m:
	g = *I(p.Add(a, v(u(b))+4))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 32, 4)))
	if A < 1 {
		e = g
		goto c
	}
	ai = *I(p.Add(a, u(c)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ai == B {
		e = g
		goto c
	}
	aj = *I(p.Add(a, v(u(l1))+4))
	ak = *I(p.Add(a, v(u(l1))+16))
	C = ak + B
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(C)>>2)&1073741820)), 0, 4)))
	E = al + C&15*248
	am = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	if A != am {
		e = g
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	h = E + an*104 + 44
	n = 0
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ao != ap {
		j = n
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if aq != ar {
		j = n
		goto a
	}
	as = *I(p.Add(a, v(u(f))+8))
	at = *I(p.Add(a, v(u(h))+8))
	if as != at {
		j = n
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if au != av {
		j = n
		goto a
	}
	aw = *I(p.Add(a, v(u(f))+4))
	ax = *I(p.Add(a, v(u(h))+4))
	j = base.B2i32(aw == ax)
a:
	if j != 0 {
		goto n
	}
	ay = *I(p.Add(a, v(u(b))+4))
	e = ay
c:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 60, 4))) = F
	az = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 4)))
	*I(p.Add(a, v(u(l))+56)) = aA
	aB = *I(p.Add(a, v(u(l))+16))
	aC = *I(p.Add(a, v(u(l1))+4))
	aD = *I(p.Add(a, v(u(l1))+16))
	G = F + aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aC+i(u(G)>>2)&1073741820)), 0, 4)))
	aF = *I(p.Add(a, v(u(e))+4))
	H = aE + G&15*248 + aF*104
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 56, 4)))
	if aB != aG {
		goto g
	}
	R = 64
	J = o + R
	K = H + R
	S = *D(p.Add(a, base.MemoryEA(m, v(u(J)), 16, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 8)))
	if base.F64_lt(base.F64_abs(base.F64_sub(S, T)), d(50)) == 0 {
		goto o
	}
	aH = Fn29607(m, J, K)
	a = m.M
	L = aH
p:
	if L == 0 {
		goto g
	}
	aI = *I(p.Add(a, v(u(b))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 4))) = aJ
g:
	if l2 != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = N + 1
	*I(p.Add(a, v(u(b))+12)) = O
	if N < -1 {
		goto i
	}
	aK = *I(p.Add(a, v(u(b))+8))
	if aK <= O {
		goto i
	}
	aL = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = aL + 20
h:
	c = c + 20
	goto l
d:
	m.G0 = b + 16
	return
e:
	Fn33491(m, b)
	a = m.M
	goto k
f:
	Fn33491(m, b)
	a = m.M
	goto b
n:
	P = *I(p.Add(a, v(u(b))+12))
	Q = P + 1
	*I(p.Add(a, v(u(b))+12)) = Q
	if P < -1 {
		goto j
	}
	aM = *I(p.Add(a, v(u(b))+8))
	if aM <= Q {
		goto j
	}
	aN = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, v(u(b))+4)) = aN + 20
q:
	goto m
o:
	L = base.F64_lt(S, T)
	goto p
i:
	Fn33491(m, b)
	a = m.M
	goto h
j:
	Fn33491(m, b)
	a = m.M
	goto q
}
func Fn35351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aa, c, l, n, ab, E, ac, ad, ae, af, g, o, F, G, ag, ah i
	var H, e, K, q, r, L, s, t, ai, N, aj, ak, al, O, am, an i
	var ao, ap, h, w, P, Q, aq, ar, R, f, S, x, y, T, z, A i
	var as, U, at, au, V, k, C, d, av, D, aw, ax, W, X, Y, Z i
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN j
	var aO, aP, aQ, aR, aS, aT, aU, aV j
	aa = m.G0
	c = aa - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 224, 4)))
	n = *I(p.Add(a, v(u(l4))+220))
	if n != 1 {
		goto c
	}
	ab = Fn29563(m, l0)
	a = m.M
	if ab == 2 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	ae = Fn29554(m, l5)
	a = m.M
	af = Fn29558(m, ac, ad, ae)
	a = m.M
	g = c + 8
	o = l4 + 32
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
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l4+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	*J(p.Add(a, u(g))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8)))
	*J(p.Add(a, v(u(g))+56)) = aA
	W = 136
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l4+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aB
	X = 144
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l4+X)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+W)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+X)), 0, 8))) = aF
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
	Fn35345(m, aj, c+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
c:
	if l != 1 {
		goto o
	}
	al = Fn29563(m, l1)
	a = m.M
	if al == 2 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	ao = Fn29557(m, l5)
	a = m.M
	ap = Fn29558(m, am, an, ao)
	a = m.M
	h = c + 8
	w = l4 + 32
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
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l4+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	*J(p.Add(a, u(h))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aI
	Y = 80
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(l4+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aJ
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+Y)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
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
	Fn35345(m, at, c+8)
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
	k = l4 + 40
	C = 0
	d = l4 + 96
y:
	av = *I(p.Add(a, v(u(l4))+32))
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
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = aQ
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
	Fn35345(m, aw, c+D)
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
func Fn35816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var Q, c, l, n, R, x, S, T, U, V, g, o, y, z, W, X i
	var A, e, q, Y, Z, aa, ab, C, ac, ad, D, ae, af, ag, ah, h i
	var r, E, F, ai, aj, G, f, s, ak, al, am, an, H, ao, ap, K i
	var L, t, k, d, aq, w, ar, as, N, O, P i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI j
	var aJ, aK, aL, aM, aN, aO, aP, aQ j
	Q = m.G0
	c = Q - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = l6
	base.MemoryCopy(m, c+8, l2, i(160))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 248, 4)))
	n = *I(p.Add(a, v(u(l4))+244))
	if n != 1 {
		goto c
	}
	R = Fn30044(m, l0)
	a = m.M
	if R == 2 {
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
	U = Fn35833(m, l5)
	a = m.M
	V = Fn30039(m, l5, S, T, U)
	a = m.M
	g = c + 8
	o = l4 + 56
	y = V + 1
	if 2 < u(y) {
		A = 3
		goto f
	}
	z = y << 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = W
	X = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 10845148, 4)))
	A = X
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = A
	at = *J(p.Add(a, base.MemoryEA(m, v(u(l4+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = at
	au = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	*J(p.Add(a, u(g))) = au
	av = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 96, 8)))
	*J(p.Add(a, v(u(g))+56)) = av
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(l4+160)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aw
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l4+168)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = ax
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 120, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l4+184)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l4+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aA
	e = c + 8
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if u(q+-1) < 2 {
		goto g
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if 1 < u(Y+-1) {
		goto h
	}
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(e))+16)) = Z
h:
	aa = base.B2i32(q != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 92, 1))) = b(aa)
	if q != 3 {
		goto i
	}
	*I(p.Add(a, v(u(e))+32)) = 4
i:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	switch ab + -2 {
	case 0:
		goto j
	case 1:
		C = 4
		goto d
	default:
	}
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, ac, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	if l != 1 {
		goto l
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 20, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	ag = Fn35834(m, l5)
	a = m.M
	ah = Fn30039(m, l5, ae, af, ag)
	a = m.M
	h = c + 8
	r = l4 + 56
	E = ah + 1
	if 2 < u(E) {
		G = 3
		goto m
	}
	F = E << 2
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 10845136, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = ai
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 10845148, 4)))
	G = aj
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 5
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = G
	N = 72
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l4+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = aB
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, u(h))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l4+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+N)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l4+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 8))) = aG
	O = 136
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l4+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+O)), 0, 8))) = aH
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(l4+O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aI
	f = c + 8
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if u(s+-1) < 2 {
		goto n
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	if 1 < u(ak+-1) {
		goto o
	}
n:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(c+172)), 0, 4)))
	*I(p.Add(a, v(u(f))+16)) = al
o:
	am = base.B2i32(s != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 92, 1))) = b(am)
	if s != 3 {
		goto p
	}
	*I(p.Add(a, v(u(f))+32)) = 4
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 96, 4)))
	switch an + -2 {
	case 0:
		goto q
	case 1:
		H = 4
		goto e
	default:
	}
r:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, ao, c+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = c + 176
	return
d:
	*I(p.Add(a, v(u(e))+96)) = C
	goto k
j:
	C = 1
	goto d
a:
	return
l:
	if n != 0 {
		goto s
	}
	if l == -1 {
		goto t
	}
s:
	if n != -1 {
		goto b
	}
	if l != 0 {
		goto b
	}
t:
	K = 5
	*I(p.Add(a, v(u(c))+104)) = K
	*I(p.Add(a, v(u(c))+40)) = K
	L = 64
	t = 0
	k = l4 + L
	d = l4 + 120
u:
	aq = *I(p.Add(a, v(u(l4))+56))
	if u(aq) <= u(t) {
		goto b
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = aJ
	w = 8
	P = 16
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(k+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+P)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(d+-24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+L)), 0, 8))) = aL
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(d+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+136)), 0, 8))) = aM
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(d+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+144)), 0, 8))) = aN
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = aO
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = aP
	*I(p.Add(a, v(u(c))+24)) = 5
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(c))+8)) = aQ
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	Fn35744(m, ar, c+w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	t = t + 1
	k = k + 16
	d = d + 56
	goto u
e:
	*I(p.Add(a, v(u(f))+96)) = H
	goto r
q:
	H = 1
	goto e
}
func Fn36698(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 int32, l6 int32) int32 {
	a := m.M
	var R, ao, ap, H, r, T, U, aq, ar, e, V, W, s, J, t, X i
	var Y, K, Z, aa, L, ab, ac i
	var w, f, g, b, c, ad, l, n, h, k, x, y, z, A, C, E d
	var ae, af, N, F, ag, ah, ai, aj, ak, O, G, al, am, an d
	var P, o, Q, q j
	R = 0
	w = d(0.5)
	ao = *I(p.Add(a, base.MemoryEA(m, 40, 15078284, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = base.F64_mul(base.F64_sub(l1, l2), w)
	g = base.F64_mul(base.F64_sub(l3, l4), w)
	b = base.F64_mul(base.F64_add(l3, l4), w)
	c = base.F64_mul(base.F64_add(l1, l2), w)
	H = R
	r = R
l:
	ad = d(0)
	T = base.F64_gt(f, ad) & base.F64_gt(g, ad) & base.B2i32(u(r) < u(ap))
	if T != 1 {
		goto m
	}
	U = -48
	aq = *I(p.Add(a, u(l0)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(aq+r)), 0, 1))))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(ao+ar)), 0, 1))))
	if u((e+U)&255) < 10 {
		s = U
		goto a
	}
	if 24 < u((e+-98)&255) {
		goto b
	}
	V = e&255 + -105
	if 6 < u(V) {
		goto n
	}
	if i(1)<<(uint(V)%32)&73 != 0 {
		goto b
	}
n:
	if u(e) <= 111 {
		goto o
	}
	s = -91
a:
	l = f
	n = g
	h = b
	k = c
	J = H
	t = 4
p:
	if t == -1 {
		goto q
	}
	X = 1
	Y = X << (uint(t) % 32) & (s + e)
	if J&X != 0 {
		goto r
	}
	x = base.F64_mul(n, d(0.5))
	if Y == 0 {
		goto s
	}
	z = l
	A = x
	C = base.F64_add(x, h)
	E = k
c:
	l = z
	n = A
	h = C
	k = E
	J = J + 1
	t = t + -1
	goto p
b:
	return T
m:
	ae = base.F64_add(f, f)
	af = base.F64_add(c, f)
	if base.F64_eq(ae, d(0)) != 0 {
		ai = c
		goto d
	}
	N = ae
	K = 0
	P = 0
t:
	if base.F64_le(N, d(0.1)) == 0 {
		goto e
	}
	if 16 <= u(K) {
		goto e
	}
	N = base.F64_mul(N, d(10))
	K = K + 1
	P = P + 1
	goto t
o:
	if !(u(e) <= 108) {
		s = -90
		goto a
	}
	if 105 < u(e) {
		goto u
	}
	W = -88
v:
	s = W
	goto a
u:
	W = -89
	goto v
q:
	f = l
	g = n
	b = h
	c = k
	H = H + 5
	r = r + 1
	goto l
r:
	y = base.F64_mul(l, d(0.5))
	if Y == 0 {
		goto w
	}
	z = y
	A = n
	C = h
	E = base.F64_add(k, y)
	goto c
s:
	z = l
	A = x
	C = base.F64_sub(h, x)
	E = k
	goto c
w:
	z = y
	A = n
	C = h
	E = base.F64_sub(k, y)
	goto c
x:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ai
	aj = base.F64_add(g, g)
	ak = base.F64_add(g, b)
	if base.F64_eq(aj, d(0)) != 0 {
		an = b
		goto f
	}
	O = aj
	L = 0
	Q = 0
y:
	if base.F64_le(O, d(0.1)) == 0 {
		goto g
	}
	if 16 <= u(L) {
		goto g
	}
	O = base.F64_mul(O, d(10))
	L = L + 1
	Q = Q + 1
	goto y
d:
	goto x
e:
	o = P
z:
	Z = 0
	F = Fn12156(m, c, o, Z, Z)
	a = m.M
	aa = base.F64_gt(base.F64_sub(c, f), F)
	if aa != 0 {
		goto A
	}
	if 14 < v(o) {
		goto h
	}
	if base.F64_gt(F, af) != 0 {
		goto i
	}
h:
	if base.F64_gt(F, af) != 0 {
		goto B
	}
	ag = F
C:
	if aa != 0 {
		goto D
	}
	ah = ag
E:
	ai = base.F64_add(ah, d(0))
	goto d
i:
	o = o + 1
	goto z
A:
	if 14 < v(o) {
		goto h
	}
	goto i
B:
	ag = c
	goto C
D:
	ah = c
	goto E
F:
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = an
	goto b
f:
	goto F
g:
	q = Q
G:
	ab = 0
	G = Fn12156(m, b, q, ab, ab)
	a = m.M
	ac = base.F64_gt(base.F64_sub(b, g), G)
	if ac != 0 {
		goto H
	}
	if 14 < v(q) {
		goto j
	}
	if base.F64_gt(G, ak) != 0 {
		goto k
	}
j:
	if base.F64_gt(G, ak) != 0 {
		goto I
	}
	al = G
J:
	if ac != 0 {
		goto K
	}
	am = al
L:
	an = base.F64_add(am, d(0))
	goto f
k:
	q = q + 1
	goto G
H:
	if 14 < v(q) {
		goto j
	}
	goto k
I:
	al = b
	goto J
K:
	am = b
	goto L
}
func Fn36700(m *base.Module, l0 int32) float64 {
	a := m.M
	var O, ai, c, aj, P, ak, al, h, am, an, ao, Q, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, R, az, aA, L, x, T, U, aB, aC, e i
	var V, W, y, N, z, X, Y, aD, aE, aF, aG, aH, aI, aJ, aK, o i
	var aL, Z, aM, aN, aO, aP, q, aQ, aa, aR i
	var ab, ac, ad, ae, af, A, f, g, r, s, ag, t, w, k, l, C d
	var E, F, G, H, K, aS, aT, aU, aV, n d
	var ah, aW j
	O = 0
	ai = m.G0
	c = ai - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(O)
	*I(p.Add(a, v(u(c))+72)) = O
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 148, 4)))
	h = m.T0[al].(func(*base.Module, i, i) i)(m, P, c+60)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	an = *I(p.Add(a, v(u(l0))+116))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	ab = d(0)
	if Q != 0 {
		n = ab
		goto b
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if ap != 0 {
		goto g
	}
	aq = Fn11009(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 664, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+8)) = au
	*I(p.Add(a, v(u(c))+4)) = aq
	*I(p.Add(a, u(c))) = 333499
	Fn52178(m, 1411, 0, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ax)
	n = ab
b:
	q = c + 60
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 1))))
	if aQ != 1 {
		goto h
	}
	aa = 0
	*I(p.Add(a, v(u(q))+12)) = aa
	*B(p.Add(a, v(u(q))+16)) = b(aa)
	aR = *I(p.Add(a, u(q)))
	Fn9058(m, aR)
	a = m.M
	*J(p.Add(a, u(q))) = 0
h:
	m.G0 = c + 80
	return n
i:
	aP = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aP)
	n = d(0)
	goto b
j:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if aO != 1 {
		goto k
	}
	aU = *D(p.Add(a, v(u(c))+40))
	n = aU
	goto b
f:
	aN = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aN)
	n = d(0)
	goto b
a:
	aK = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = c + 60
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 1))))
	if aL != 1 {
		goto l
	}
	Z = 0
	*I(p.Add(a, v(u(o))+12)) = Z
	*B(p.Add(a, v(u(o))+16)) = b(Z)
	aM = *I(p.Add(a, u(o)))
	Fn9058(m, aM)
	a = m.M
	*J(p.Add(a, u(o))) = 0
l:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	return d(0)
g:
	ah = 0
	*J(p.Add(a, v(u(c))+48)) = ah
	*J(p.Add(a, v(u(c))+40)) = ah
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 8)))
	ad = *D(p.Add(a, v(u(l0))+160))
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 8)))
	af = *D(p.Add(a, v(u(l0))+176))
	ay = 40
	R = 0
	A = d(0.5)
	az = *I(p.Add(a, base.MemoryEA(m, 40, 15078284, 4)))
	aA = *I(p.Add(a, v(u(h))+4))
	f = base.F64_mul(base.F64_sub(ac, ad), A)
	g = base.F64_mul(base.F64_sub(ae, af), A)
	r = base.F64_mul(base.F64_add(ae, af), A)
	s = base.F64_mul(base.F64_add(ac, ad), A)
	L = R
	x = R
m:
	ag = d(0)
	T = base.F64_gt(f, ag) & base.F64_gt(g, ag) & base.B2i32(u(x) < u(aA))
	if T != 1 {
		goto n
	}
	U = -48
	aB = *I(p.Add(a, u(h)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+x)), 0, 1))))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(az+aC)), 0, 1))))
	if u((e+U)&255) < 10 {
		y = U
		goto c
	}
	if 24 < u((e+-98)&255) {
		goto d
	}
	V = e&255 + -105
	if 6 < u(V) {
		goto o
	}
	if i(1)<<(uint(V)%32)&73 != 0 {
		goto d
	}
o:
	if u(e) <= 111 {
		goto p
	}
	y = -91
c:
	t = f
	w = g
	k = r
	l = s
	N = L
	z = 4
q:
	if z == -1 {
		goto r
	}
	X = 1
	Y = X << (uint(z) % 32) & (y + e)
	if N&X != 0 {
		goto s
	}
	C = base.F64_mul(w, d(0.5))
	if Y == 0 {
		goto t
	}
	F = t
	G = C
	H = base.F64_add(C, k)
	K = l
e:
	t = F
	w = G
	k = H
	l = K
	N = N + 1
	z = z + -1
	goto q
u:
	if T == 0 {
		goto j
	}
	aD = Fn11009(m, h)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(l0)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 664, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+24)) = aH
	*I(p.Add(a, v(u(c))+20)) = aD
	*I(p.Add(a, v(u(c))+16)) = 333499
	Fn52178(m, 1411, 0, c+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto i
d:
	goto u
n:
	aS = Fn36699(m, s, base.F64_add(f, f), base.F64_sub(s, f), base.F64_add(s, f))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aS
	aT = Fn36699(m, r, base.F64_add(g, g), base.F64_sub(r, g), base.F64_add(g, r))
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(c+ay)), 0, 8))) = aT
	goto d
p:
	if !(u(e) <= 108) {
		y = -90
		goto c
	}
	if 105 < u(e) {
		goto v
	}
	W = -88
w:
	y = W
	goto c
v:
	W = -89
	goto w
r:
	f = t
	g = w
	r = k
	s = l
	L = L + 5
	x = x + 1
	goto m
s:
	E = base.F64_mul(t, d(0.5))
	if Y == 0 {
		goto x
	}
	F = E
	G = w
	H = k
	K = base.F64_add(l, E)
	goto e
t:
	F = t
	G = C
	H = base.F64_sub(k, C)
	K = l
	goto e
x:
	F = E
	G = w
	H = k
	K = base.F64_sub(l, E)
	goto e
k:
	aV = *D(p.Add(a, v(u(c))+48))
	n = aV
	goto b
}
func Fn36709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, E, c, F, l, G, H, g, K, L, N, n, h, O, P, o i
	var Q, R, S, q, T, r, U, V, W, X, s, Y, t, Z, aa, ab i
	var ac, w, ad, x, ae, af, ag, y, ah, ai, aj, ak, al, am, z, an i
	var A, ao, e, ap, C, aq, ar, d, f, as, D, at i
	var au j
	k = 0
	E = m.G0
	c = E - 80
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(k)
	*I(p.Add(a, v(u(c))+72)) = k
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*J(p.Add(a, v(u(c))+60)) = 0
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 144, 4)))
	g = m.T0[H].(func(*base.Module, i, i) i)(m, l, c+60)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	L = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		d = 0
		goto b
	}
	h = Fn36690(m, c+24, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 664, 4)))
	if h != 0 {
		goto d
	}
	Q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = Q
	Fn52178(m, 3037, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(q)
	if q != 0 {
		r = 0
		goto e
	}
	T = Fn9923(m, l0)
	a = m.M
	r = T
e:
	d = r
b:
	f = c + 60
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if as != 1 {
		goto f
	}
	D = 0
	*I(p.Add(a, v(u(f))+12)) = D
	*B(p.Add(a, v(u(f))+16)) = b(D)
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
	*J(p.Add(a, u(f))) = 0
f:
	m.G0 = c + 80
	return d
c:
	ar = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ar)
	d = 0
	goto b
a:
	ao = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 60
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if ap != 1 {
		goto g
	}
	C = 0
	*I(p.Add(a, v(u(e))+12)) = C
	*B(p.Add(a, v(u(e))+16)) = b(C)
	aq = *I(p.Add(a, u(e)))
	Fn9058(m, aq)
	a = m.M
	*J(p.Add(a, u(e))) = 0
g:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	return 0
d:
	U = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn36710(m, h, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto h
	}
	s = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(s)
	if s != 0 {
		t = 0
		goto i
	}
	Y = Fn9923(m, l0)
	a = m.M
	t = Y
i:
	d = t
	goto b
h:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	*I(p.Add(a, v(u(l1))+4)) = 0
	ab = Fn28774(m, l1, 4, 512)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto j
	}
	w = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(w)
	if w != 0 {
		x = 0
		goto k
	}
	ad = Fn9923(m, l0)
	a = m.M
	x = ad
k:
	d = x
	goto b
j:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae+af)), 0, 4))) = aa
	ag = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ag + 4
	y = Fn23502(m, h, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(y)
	if y == 0 {
		d = l1
		goto b
	}
	ai = *I(p.Add(a, u(l0)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 664, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = ak
	Fn52178(m, 3037, 0, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	if z != 0 {
		A = 0
		goto l
	}
	an = Fn9923(m, l0)
	a = m.M
	A = an
l:
	d = A
	goto b
}
func Fn36767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, x, c, y, l, z, A, h, C, D, E, n, d, F, G, H i
	var K, L, N, o, O, q, P, Q, R, r, S, s, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var f, an, t, ao, ap, aq, e, g, ar, w, as i
	var at j
	k = 0
	x = m.G0
	c = x - 64
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(k)
	*I(p.Add(a, v(u(c))+56)) = k
	*I(p.Add(a, v(u(c))+52)) = 15060140
	*J(p.Add(a, v(u(c))+44)) = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 144, 4)))
	h = m.T0[A].(func(*base.Module, i, i) i)(m, l, c+44)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	D = *I(p.Add(a, v(u(l0))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(n)
	if n != 0 {
		goto d
	}
	d = Fn36690(m, c+8, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 664, 4)))
	K = m.T0[H].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = K
	Fn52178(m, 3037, 0, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o != 0 {
		q = 0
		goto g
	}
	O = Fn9923(m, l0)
	a = m.M
	q = O
g:
	e = q
b:
	g = c + 44
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if ar != 1 {
		goto h
	}
	w = 0
	*I(p.Add(a, v(u(g))+12)) = w
	*B(p.Add(a, v(u(g))+16)) = b(w)
	as = *I(p.Add(a, u(g)))
	Fn9058(m, as)
	a = m.M
	*J(p.Add(a, u(g))) = 0
h:
	m.G0 = c + 64
	return e
d:
	e = 0
	goto b
c:
	aq = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	goto d
i:
	if ak == 0 {
		e = l1
		goto b
	}
	goto c
e:
	ap = 1
	*B(p.Add(a, v(u(l0))+106)) = b(ap)
	goto d
a:
	am = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	f = c + 44
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if an != 1 {
		goto j
	}
	t = 0
	*I(p.Add(a, v(u(f))+12)) = t
	*B(p.Add(a, v(u(f))+16)) = b(t)
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
	*J(p.Add(a, u(f))) = 0
j:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	return 0
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Q = Fn36655(m, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto k
	}
	r = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(r)
	if r != 0 {
		s = 0
		goto l
	}
	S = Fn9923(m, l0)
	a = m.M
	s = S
l:
	e = s
	goto b
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15060140
	V = Fn28774(m, l1, 4, 512)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l1))+4)) = 0
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = U
	Y = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = Y + 4
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	switch Z + -33 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
	default:
		goto c
	}
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 80, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
n:
	ae = *I(p.Add(a, u(d)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 76, 4)))
	ag = m.T0[af].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto c
	}
	e = l1
	goto b
m:
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 72, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto c
	}
	e = l1
	goto b
}
func Fn37528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var K, c, L, N, O, P, Q, R, S, T, U, V, t, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, e, ai, w, x, g, r, y i
	var z, h, k, f, A, aj, ak, al, am, C, E, an, l, ao, ap, aq i
	var ar, as, at, au, F, n, av, aw, ax, ay, az, G, o i
	var aA, s, q, aB, H, J d
	var aC j
	_, _, _ = S, W, ae
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 44, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(O) < 3 {
		goto d
	}
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(aA, d(0)) == 0 {
		goto e
	}
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	S = Fn37535(m, Q, R, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	av = Fn37536(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto f
	}
	Fn31621(m, l1+4, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
g:
	ay = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = m.G0
	G = 16
	o = az - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = e
	Fn37542(m, o+12)
	a = m.M
	m.G0 = o + G
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
a:
	return
e:
	U = Fn37536(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto h
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	W = Fn37535(m, t, t+24, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 44, 4)))
	aa = m.T0[Z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if u(aa) < 3 {
		goto i
	}
	s = *D(p.Add(a, u(l2)))
	if base.F64_lt(s, d(0)) == 0 {
		goto j
	}
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ae = Fn37535(m, ac, ad, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = base.F64_mul(s, s)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn37537(m, c+20, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 1))) = b(x)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 1))) = b(x)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = 2
	r = c + 16
	y = c + 15
	z = g + -8
	h = w
k:
	if u(g-h) < 17 {
		goto c
	}
	k = h + 8
	q = d(-1)
	f = g
l:
	if k != z {
		goto m
	}
	aB = *D(p.Add(a, u(c)))
	if base.F64_lt(aB, q) == 0 {
		goto c
	}
	if f == g {
		goto c
	}
	A = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(A)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = aj + A
	Fn37538(m, h, f+8, c, r, y)
	a = m.M
	h = f
	goto k
n:
	an = *I(p.Add(a, u(e)))
	l = an
o:
	ao = *I(p.Add(a, v(u(e))+4))
	if l == ao {
		goto p
	}
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 1))))
	if ap != 1 {
		goto q
	}
	aq = *I(p.Add(a, u(l)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 28, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, l1, aq)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto g
	}
q:
	l = l + 8
	goto o
c:
	goto n
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	H = Fn37541(m, y, ak, al, am)
	a = m.M
	C = base.F64_lt(q, H)
	if C != 0 {
		goto r
	}
	J = q
s:
	if C != 0 {
		goto t
	}
	E = f
u:
	k = k + 8
	q = J
	f = E
	goto l
r:
	J = H
	goto s
t:
	E = k
	goto u
p:
	au = m.G0
	F = 16
	n = au - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = e
	Fn37542(m, n+12)
	a = m.M
	m.G0 = n + F
	goto b
	goto a
}
func Fn37776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn30372(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn30373(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn30373(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+3)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+3)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn37777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn30372(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+1)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn30373(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn30373(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+1)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+1)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn37799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn29356(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+1)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn29357(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn29357(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+1)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+1)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn37814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn35519(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+3)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+3)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn30711(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn30711(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+3)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+3)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn37815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn35519(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+1)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn30711(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn30711(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+1)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+1)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn37836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, f, A, C, E, F, G, g, H, J, K, L, N, O i
	var P, h, j, Q, q, r, R, S, T, U, V, W, s, X, Y, Z i
	var aa, k, l, ab, t, w, ac, ad, ae, af, ag, n, ah, ai, aj, ak i
	var x, al, o, am, an, e i
	var ao, ap d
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
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ao
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ap
	C = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l0))+4))
	F = Fn35449(m, c, C, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 1 {
		goto h
	}
	g = *I(p.Add(a, u(l0)))
	H = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 9, 1))) = b(H)
	J = i(*B(p.Add(a, v(u(g))+1)))
	if 246 < u((J+-58)&255) {
		goto i
	}
	K = 49
	*B(p.Add(a, v(u(g))+1)) = b(K)
i:
	L = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = L | 1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	O = *I(p.Add(a, v(u(l1))+28))
	P = base.I32_div_s(N-O, i(24))
	h = P
	j = 8
j:
	if h == 0 {
		goto c
	}
	Q = *I(p.Add(a, v(u(l1))+28))
	q = Q + j
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-4)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if r == R {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	T = *I(p.Add(a, v(u(l0))+4))
	U = Fn30703(m, r, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if -1 < U {
		goto d
	}
	W = *I(p.Add(a, v(u(l0))+12))
	s = W | 2
	*I(p.Add(a, v(u(l0))+12)) = s
	o = s
e:
	if o != 3 {
		goto k
	}
	e = 0
	goto a
c:
	al = *I(p.Add(a, v(u(l0))+12))
	o = al
	goto e
h:
	X = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = X | 2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	Z = *I(p.Add(a, v(u(l1))+28))
	aa = base.I32_div_s(Y-Z, i(24))
	k = aa
	l = 8
l:
	if k == 0 {
		goto c
	}
	ab = *I(p.Add(a, v(u(l1))+28))
	t = ab + l
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == ac {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+8))
	ae = *I(p.Add(a, v(u(l0))+4))
	af = Fn30703(m, w, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af < 1 {
		goto f
	}
	n = *I(p.Add(a, u(l0)))
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 9, 1))) = b(ah)
	ai = i(*B(p.Add(a, v(u(n))+1)))
	if 246 < u((ai+-58)&255) {
		goto m
	}
	aj = 49
	*B(p.Add(a, v(u(n))+1)) = b(aj)
m:
	ak = *I(p.Add(a, v(u(l0))+12))
	x = ak | 1
	*I(p.Add(a, v(u(l0))+12)) = x
	o = x
	goto e
b:
	return 0
d:
	h = h + -1
	j = j + 24
	goto j
f:
	k = k + -1
	l = l + 24
	goto l
k:
	am = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 9, 1))))
	e = an ^ 1
	goto a
}
func Fn38837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, s, c, t, w, x, y, z, d, A, B, C, Q, R, l, D i
	var E, f, S, T, F, o, q, g, b, h, n, j, G, H, J, e i
	var K, L, N, U, V, k, r, O, W i
	P = m.G0
	s = 160
	c = P - s
	m.G0 = c
	t = base.I32_div_s(l2-l0, s)
	if l1 < 2 {
		goto a
	}
	w = i(u(l1+-2) >> 1)
	if w < t {
		goto a
	}
	x = 1
	y = t << (uint(x) % 32)
	z = y | x
	d = l0 + z*160
	A = y + 2
	if l1 <= A {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if B < C {
		goto f
	}
	if B != C {
		goto b
	}
	Q = *I(p.Add(a, v(u(d))+108))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4)))
	if R <= Q {
		goto b
	}
f:
	l = d + 160
	D = A
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if E < f {
		goto a
	}
	if E == f {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	o = S
i:
	base.MemoryCopy(m, c+56, l2, i(104))
	base.MemoryCopy(m, c+8, l2+112, i(48))
	g = l2
	h = l
	j = D
	q = g
	b = h
	n = j
d:
	base.MemoryCopy(m, q, b, i(160))
	if w < n {
		goto e
	}
	G = 1
	H = n << (uint(G) % 32)
	J = H | G
	e = l0 + J*160
	K = H + 2
	if l1 <= K {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if L < N {
		goto j
	}
	if L != N {
		goto c
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 268, 4)))
	if V <= U {
		goto c
	}
j:
	k = e + 160
	r = K
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if O < f {
		goto e
	}
	if O != f {
		g = b
		h = k
		j = r
		q = g
		b = h
		n = j
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if o <= W {
		g = b
		h = k
		j = r
		q = g
		b = h
		n = j
		goto d
	}
e:
	base.MemoryCopy(m, b, c+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = o
	*I(p.Add(a, v(u(b))+104)) = f
	base.MemoryCopy(m, b+112, c+8, i(48))
a:
	m.G0 = c + 160
	return
b:
	l = d
	D = z
	goto g
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if T < F {
		goto a
	}
	o = F
	goto i
c:
	k = e
	r = J
	goto k
}
func Fn39087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, s, c, t, w, x, y, z, d, A, B, C, Q, R, l, D i
	var E, f, S, T, F, o, q, g, b, h, n, j, G, H, J, e i
	var K, L, N, U, V, k, r, O, W i
	P = m.G0
	s = 160
	c = P - s
	m.G0 = c
	t = base.I32_div_s(l2-l0, s)
	if l1 < 2 {
		goto a
	}
	w = i(u(l1+-2) >> 1)
	if w < t {
		goto a
	}
	x = 1
	y = t << (uint(x) % 32)
	z = y | x
	d = l0 + z*160
	A = y + 2
	if l1 <= A {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 4)))
	if B < C {
		goto f
	}
	if B != C {
		goto b
	}
	Q = *I(p.Add(a, v(u(d))+108))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 268, 4)))
	if R <= Q {
		goto b
	}
f:
	l = d + 160
	D = A
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 104, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if E < f {
		goto a
	}
	if E == f {
		goto h
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	o = S
i:
	base.MemoryCopy(m, c+56, l2, i(104))
	base.MemoryCopy(m, c+8, l2+112, i(48))
	g = l2
	h = l
	j = D
	q = g
	b = h
	n = j
d:
	base.MemoryCopy(m, q, b, i(160))
	if w < n {
		goto e
	}
	G = 1
	H = n << (uint(G) % 32)
	J = H | G
	e = l0 + J*160
	K = H + 2
	if l1 <= K {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 264, 4)))
	if L < N {
		goto j
	}
	if L != N {
		goto c
	}
	U = *I(p.Add(a, v(u(e))+108))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 268, 4)))
	if V <= U {
		goto c
	}
j:
	k = e + 160
	r = K
k:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 104, 4)))
	if O < f {
		goto e
	}
	if O != f {
		g = b
		h = k
		j = r
		q = g
		b = h
		n = j
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 108, 4)))
	if o <= W {
		g = b
		h = k
		j = r
		q = g
		b = h
		n = j
		goto d
	}
e:
	base.MemoryCopy(m, b, c+56, i(104))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = o
	*I(p.Add(a, v(u(b))+104)) = f
	base.MemoryCopy(m, b+112, c+8, i(48))
a:
	m.G0 = c + 160
	return
b:
	l = d
	D = z
	goto g
h:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if T < F {
		goto a
	}
	o = F
	goto i
c:
	k = e
	r = J
	goto k
}
func Fn40356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, B, k, C, f, E, F, G, H, g i
	var J, K, L, N, l, O, P, Q, R, n, S, T, U, V, W, X i
	var o, Y, Z, aa, ab, ac, ad, ae, af, q, h, ag, ah, ai, r i
	var s, aj, ak, c, e d
	var al j
	_ = ab
	t = m.G0
	b = t - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	s = d(0)
	c = s
	e = s
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*D(p.Add(a, v(u(b))+48)) = c
	*D(p.Add(a, v(u(b))+40)) = e
	*D(p.Add(a, v(u(b))+32)) = c
	*D(p.Add(a, v(u(b))+24)) = e
	*D(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = 10841664
	k = Fn30548(m, b+8, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = k
	if f == 0 {
		g = k
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, u(l4)))
	g = H
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 7 {
		goto b
	}
	l = *I(p.Add(a, u(l4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto i
	}
	W = Fn30678(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = W
	if o != 0 {
		h = o
		goto e
	}
b:
	r = 0
j:
	m.G0 = b + 64
	return r
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto b
k:
	q = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = Y
	if q == 0 {
		goto b
	}
	h = q
	goto e
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto m
	}
	m.ExcPending = 1
	goto c
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	aj = m.T0[x].(func(*base.Module, i) d)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 4)))
	ak = m.T0[A].(func(*base.Module, i) d)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = aj
	e = ak
	goto g
d:
	return 0
i:
	Y = Fn30682(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	m.G0 = b
	ab = Fn9042(m, i(al))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	Fn25233(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	r = 1
	goto j
}
func Fn40372(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var E, c, F, G, H, n, o, q, f, r, K, h, k, L, s, N i
	var O, l, t, w, P, x, e, y, z, A i
	var g, Q, R, S, T j
	var U, V, W, X, Y, C d
	_ = L
	E = m.G0
	c = E - 336
	m.G0 = c
	F = Fn40489(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		C = d(0)
		goto b
	}
	Fn40452(m, c+128, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = c + 328
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = g
	o = c + 312
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 323, 8))) = g
	*J(p.Add(a, v(u(c))+307)) = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Q = *J(p.Add(a, u(n)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+277)), 0, 8))) = Q
	R = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+293)), 0, 8))) = R
	f = 0
	*B(p.Add(a, v(u(c))+268)) = b(f)
	*I(p.Add(a, v(u(c))+264)) = f
	*B(p.Add(a, v(u(c))+260)) = b(f)
	*I(p.Add(a, v(u(c))+256)) = f
	*I(p.Add(a, v(u(c))+252)) = q
	*I(p.Add(a, v(u(c))+248)) = q
	S = *J(p.Add(a, v(u(c))+320))
	*J(p.Add(a, v(u(c))+269)) = S
	T = *J(p.Add(a, v(u(c))+304))
	*J(p.Add(a, v(u(c))+285)) = T
	*B(p.Add(a, v(u(c))+204)) = b(f)
	*I(p.Add(a, v(u(c))+200)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+213)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+208)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+229)), 0, 8))) = g
	*J(p.Add(a, v(u(c))+224)) = g
	r = c + 196
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(f)
	*I(p.Add(a, v(u(c))+192)) = f
	base.MemoryCopy(m, c+68, c+128, i(56))
	base.MemoryCopy(m, c+12, c+248, i(56))
	Fn40490(m, l0, c+68, c+12, c+127, c+184, c+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(c))+192))
	k = *I(p.Add(a, v(u(c))+200))
	L = base.B2i32(h == k)
	if h == k {
		goto c
	}
	s = r
d:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	O = *I(p.Add(a, v(u(c))+232))
	if h == k {
		goto e
	}
	l = h
f:
	*I(p.Add(a, v(u(c))+248)) = l
	if N&1 != 0 {
		goto g
	}
	t = 24
h:
	*I(p.Add(a, v(u(c))+252)) = l + t
	w = c + 248
	P = m.G0
	x = 48
	e = P - x
	m.G0 = e
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = U
	V = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = V
	z = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = z
	*I(p.Add(a, u(e))) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8))) = W
	X = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8))) = X
	Y = Fn40483(m, l0, e, e+24)
	a = m.M
	m.G0 = e + x
	C = Y
b:
	m.G0 = c + 336
	return C
a:
	return d(0)
c:
	s = c + 236
	goto d
e:
	l = O
	goto f
g:
	t = 0
	goto h
}
func Fn41007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, B, k, C, f, E, F, G, H, g i
	var J, K, L, N, l, O, P, Q, R, n, S, T, U, V, W, X i
	var o, Y, Z, aa, ab, ac, ad, ae, af, q, h, ag, ah, ai, r i
	var s, aj, ak, c, e d
	var al j
	_ = ab
	t = m.G0
	b = t - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	s = d(0)
	c = s
	e = s
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*D(p.Add(a, v(u(b))+48)) = c
	*D(p.Add(a, v(u(b))+40)) = e
	*D(p.Add(a, v(u(b))+32)) = c
	*D(p.Add(a, v(u(b))+24)) = e
	*D(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = 10891104
	k = Fn41008(m, b+8, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = k
	if f == 0 {
		g = k
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, u(l4)))
	g = H
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 7 {
		goto b
	}
	l = *I(p.Add(a, u(l4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto i
	}
	W = Fn30678(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = W
	if o != 0 {
		h = o
		goto e
	}
b:
	r = 0
j:
	m.G0 = b + 64
	return r
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto b
k:
	q = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = Y
	if q == 0 {
		goto b
	}
	h = q
	goto e
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto m
	}
	m.ExcPending = 1
	goto c
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	aj = m.T0[x].(func(*base.Module, i) d)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 4)))
	ak = m.T0[A].(func(*base.Module, i) d)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = aj
	e = ak
	goto g
d:
	return 0
i:
	Y = Fn30682(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	m.G0 = b
	ab = Fn9042(m, i(al))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	Fn25233(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	r = 1
	goto j
}
func Fn41585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, b, w, x, y, z, A, B, k, C, f, E, F, G, H, g i
	var J, K, L, N, l, O, P, Q, R, n, S, T, U, V, W, X i
	var o, Y, Z, aa, ab, ac, ad, ae, af, q, h, ag, ah, ai, r i
	var s, aj, ak, c, e d
	var al j
	_ = ab
	t = m.G0
	b = t - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	s = d(0)
	c = s
	e = s
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = e
	*D(p.Add(a, v(u(b))+48)) = c
	*D(p.Add(a, v(u(b))+40)) = e
	*D(p.Add(a, v(u(b))+32)) = c
	*D(p.Add(a, v(u(b))+24)) = e
	*D(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+8)) = 10891236
	k = Fn41586(m, b+8, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, u(l4))) = k
	if f == 0 {
		g = k
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto d
	}
	H = *I(p.Add(a, u(l4)))
	g = H
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i) i)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 7 {
		goto b
	}
	l = *I(p.Add(a, u(l4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	Q = m.T0[P].(func(*base.Module, i) i)(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	n = *I(p.Add(a, u(l4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto i
	}
	W = Fn30678(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = W
	if o != 0 {
		h = o
		goto e
	}
b:
	r = 0
j:
	m.G0 = b + 64
	return r
e:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	m.T0[ah].(func(*base.Module, i))(m, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	goto b
k:
	q = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l4))) = Y
	if q == 0 {
		goto b
	}
	h = q
	goto e
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	aa = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	if aa == 0 {
		goto m
	}
	m.ExcPending = 1
	goto c
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 116, 4)))
	aj = m.T0[x].(func(*base.Module, i) d)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 4)))
	ak = m.T0[A].(func(*base.Module, i) d)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = aj
	e = ak
	goto g
d:
	return 0
i:
	Y = Fn30682(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto l
m:
	m.G0 = b
	ab = Fn9042(m, i(al))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	Fn25233(m, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	r = 1
	goto j
}
func Fn41827(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ah, ai, aj, ak, x, P, Q, r, l, s, y, h, n, R i
	var S, z, A, al, am, an, ao, ap, aq, ar, o, as, B, b, k, C d
	var t, T, U, E, q, V, at, w, W, F, X, Y, G, Z, H, I d
	var aa, f, g, c, K, e, ab, ac, au, av, ad, ae, L, N d
	var af, O, ag j
	ah = base.AtomicLoad32_8u(m, i(0), i(18369968))
	if ah&1 != 0 {
		goto d
	}
	ai = Fn8947(m, 18369968)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	if ai == 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18369960, 8))) = 4609753056924675352
	Fn8949(m, 18369968)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
d:
	S = base.F64_add(base.F64_mul(l1, l1), base.F64_mul(l2, l2))
	z = base.F64_sqrt(base.F64_add(base.F64_mul(l3, l3), S))
	A = base.F64_sqrt(S)
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(base.F64_div(A, al), d(1e-12)) == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	am = *D(p.Add(a, u(l0)))
	if base.F64_lt(base.F64_div(z, am), d(1e-12)) == 0 {
		goto f
	}
	an = *D(p.Add(a, base.MemoryEA(m, 0, 18369960, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = an
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = base.F64_neg(ao)
	return
e:
	return
f:
	k = base.F64_div(A, z)
	C = d(1)
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	T = base.F64_div(C, base.F64_sqrt(base.F64_sub(C, base.F64_mul(base.F64_mul(base.F64_mul(t, base.F64_sub(d(2), t)), k), k))))
	U = base.F64_div(l3, z)
	E = base.F64_mul(base.F64_mul(k, base.F64_sub(C, t)), T)
	q = base.F64_mul(U, T)
	y = 0
	V = t
j:
	at = *D(p.Add(a, u(l0)))
	w = d(1)
	W = base.F64_sub(w, base.F64_mul(base.F64_mul(V, q), q))
	F = base.F64_div(at, base.F64_sqrt(W))
	X = base.F64_sub(base.F64_add(base.F64_mul(A, E), base.F64_mul(l3, q)), base.F64_mul(F, W))
	*D(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 8))) = X
	Y = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_div(base.F64_mul(F, Y), base.F64_add(F, X))
	Z = base.F64_div(w, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(base.F64_mul(G, base.F64_sub(d(2), G)), base.F64_neg(k)), k), w)))
	H = base.F64_mul(base.F64_mul(k, base.F64_sub(w, G)), Z)
	I = base.F64_mul(U, Z)
	aa = base.F64_sub(base.F64_mul(I, E), base.F64_mul(H, q))
	if base.F64_gt(base.F64_mul(aa, aa), d(1e-24)) == 0 {
		goto k
	}
	if u(y) < 29 {
		E = H
		q = I
		y = y + 1
		V = Y
		goto j
	}
k:
	f = base.F64_div(I, base.F64_abs(H))
	ag = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(j(v(ag)>>32)) & 2147483647
	if u(h) < 1141899264 {
		goto l
	}
	if base.F64_ne(f, f) != 0 {
		L = f
		goto c
	}
	N = base.F64_copysign(d(1.5707963267948966), f)
g:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = N
	return
i:
	if base.F64_eq(l1, l1)&base.F64_eq(l2, l2) != 0 {
		goto m
	}
	b = base.F64_add(l2, l1)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	goto f
m:
	af = base.I64_reinterpret_f64(l1)
	x = base.I32_wrap_i64(j(v(af) >> 32))
	P = base.I32_wrap_i64(af)
	if x+-1072693248|P == 0 {
		ap = Fn11980(m, l2)
		a = m.M
		b = ap
		goto a
	}
	Q = i(u(x)>>30) & 2
	O = base.I64_reinterpret_f64(l2)
	r = Q | base.I32_wrap_i64(j(v(O)>>63))
	l = base.I32_wrap_i64(j(v(O)>>32)) & 2147483647
	if l|base.I32_wrap_i64(O) != 0 {
		goto n
	}
	switch r {
	default:
		B = l2
	case 2:
		goto o
	case 3:
		goto p
	}
h:
	b = B
	goto a
n:
	s = x & 2147483647
	if s|P != 0 {
		goto q
	}
	b = base.F64_copysign(d(1.5707963267948966), l2)
	goto a
p:
	b = d(-3.141592653589793)
	goto a
o:
	b = d(3.141592653589793)
	goto a
q:
	if s != 2146435072 {
		goto r
	}
	if l == 2146435072 {
		aq = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826144, 8)))
		b = aq
		goto a
	}
	as = *D(p.Add(a, base.MemoryEA(m, v(u(r<<3)), 9826176, 8)))
	B = as
	goto h
r:
	if l == 2146435072 {
		goto s
	}
	if u(l) <= u(s+67108864) {
		goto t
	}
s:
	b = base.F64_copysign(d(1.5707963267948966), l2)
	goto a
t:
	if Q == 0 {
		goto u
	}
	if u(l+67108864) < u(s) {
		o = d(0)
		goto v
	}
u:
	ar = Fn11980(m, base.F64_abs(base.F64_div(l2, l1)))
	a = m.M
	o = ar
v:
	switch r {
	default:
		B = o
		goto h
	case 1:
		goto w
	case 2:
		goto x
	case 3:
	}
	b = base.F64_add(base.F64_add(o, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
x:
	b = base.F64_sub(d(3.141592653589793), base.F64_add(o, d(-1.2246467991473532e-16)))
	goto a
w:
	b = base.F64_neg(o)
	goto a
c:
	N = L
	goto g
l:
	if 1071382527 < u(h) {
		goto y
	}
	if 1044381696 <= u(h) {
		c = f
		n = -1
		goto b
	}
	L = f
	goto c
b:
	K = base.F64_mul(c, c)
	e = base.F64_mul(K, K)
	ab = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	ac = base.F64_mul(K, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(h) {
		goto z
	}
	N = base.F64_sub(c, base.F64_mul(c, base.F64_add(ab, ac)))
	goto g
y:
	g = base.F64_abs(f)
	if 1072889855 < u(h) {
		goto A
	}
	if 1072037887 < u(h) {
		goto B
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), d(-1)), base.F64_add(g, d(2)))
	n = 0
	goto b
A:
	if 1073971199 < u(h) {
		goto C
	}
	c = base.F64_div(base.F64_add(g, d(-1.5)), base.F64_add(base.F64_mul(g, d(1.5)), d(1)))
	n = 2
	goto b
B:
	c = base.F64_div(base.F64_add(g, d(-1)), base.F64_add(g, d(1)))
	n = 1
	goto b
C:
	c = base.F64_div(d(-1), g)
	n = 3
	goto b
z:
	R = n << 3
	au = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 9826080, 8)))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 9826112, 8)))
	ad = base.F64_sub(au, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(ab, ac)), av), c))
	if ag < 0 {
		goto D
	}
	ae = ad
E:
	L = ae
	goto c
D:
	ae = base.F64_neg(ad)
	goto E
}
func Fn41995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, c, s, l, t, w, x, y, z, A, B, C, n, o, E i
	var e, F, q, G, H, J, K, h, L, f, N, O, P, Q, R, g i
	var T, U, V, W, X, k i
	var Y, Z, aa, ab, ac, ad, ae j
	var af d
	_, _, _ = J, Q, W
	r = m.G0
	b = r - 16
	m.G0 = b
	c = Fn9646(m, b+4, 303511)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = Fn41898(m, l1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto f
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < A {
		goto g
	}
	B = *I(p.Add(a, u(c)))
	C = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, B, C&2147483647)
	a = m.M
g:
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
	n = base.F64_eq(af, d(0))
	if l|n != 0 {
		goto h
	}
	o = Fn9012(m, 384)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = Fn41958(m, o, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10895340
	q = 0
	Fn41996(m, l1, e+8, e+296, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	*I(p.Add(a, u(e))) = 10894908
	k = e
c:
	m.G0 = b + 16
	return k
f:
	w = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < x {
		goto j
	}
	y = *I(p.Add(a, u(c)))
	z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, y, z&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
a:
	return 0
h:
	h = Fn9012(m, 384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if l^1|n != 0 {
		goto k
	}
	f = Fn41958(m, h, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10895816
	Fn41996(m, l1, f+8, f+296, 0, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto l
	}
	*I(p.Add(a, u(f))) = 10895364
	k = f
	goto c
b:
	K = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, o, 384)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
i:
	H = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 10893948
	J = Fn41872(m, e+8)
	a = m.M
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto b
k:
	g = Fn41958(m, h, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10896272
	Fn41996(m, l1, g+8, g+296, 1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
	*I(p.Add(a, u(g))) = 10895840
	k = g
	goto c
d:
	R = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 384)
	a = m.M
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
l:
	P = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 10893948
	Q = Fn41872(m, f+8)
	a = m.M
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto d
e:
	X = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, h, 384)
	a = m.M
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
m:
	V = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 10893948
	W = Fn41872(m, g+8)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto e
}
func Fn42069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, e, N, O, P, Q, h, R, T, U, V, W, X, Y, Z, aa i
	var r, ab, ac, ad, ae, af, k, l, E, ag, n, z, ah, ai, o, A i
	var aj, ak, al, q, B, am i
	var an, b, F, ao, f, G, H, K, ap, s, t, aq, ar, as, at, c d
	var au, w, x, av, aw, ax, ay, g, az, aA, C, aB, aC, aD, aE, aF d
	var aG, aH, aI, aJ, aK, y d
	var aL, aM j
	_, _ = ae, af
	L = m.G0
	e = L - 64
	m.G0 = e
	N = base.AtomicLoad32_8u(m, i(0), i(18372688))
	if N&1 != 0 {
		goto e
	}
	O = Fn8947(m, 18372688)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372680, 8))) = 4609753056924675352
	Fn8949(m, 18372688)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	h = Fn9646(m, e+8, 1071258)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	an = Fn41900(m, l0, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = an
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < Y {
		goto h
	}
	Z = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
h:
	b = *D(p.Add(a, u(l2)))
	F = base.F64_abs(b)
	if base.F64_lt(F, d(1e-10)) == 0 {
		goto i
	}
	r = Fn41819(m, e+8, -23)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = 365072220334
	*I(p.Add(a, v(u(e))+52)) = 565992
	*I(p.Add(a, v(u(e))+48)) = 245850
	Fn41820(m, r, e+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	U = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < V {
		goto k
	}
	W = *I(p.Add(a, u(h)))
	X = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, W, X&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto a
i:
	ao = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(ao, d(0)) != 0 {
		goto l
	}
	k = l2 + 32
	l = e + 8
	E = l1 + 24
	f = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	G = base.F64_mul(f, f)
	H = base.F64_mul(f, G)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8))) = base.F64_mul(base.F64_add(base.F64_mul(f, d(-0.005696614583333333)), d(0.3645833333333333)), H)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8))) = base.F64_mul(base.F64_mul(f, H), d(0.3076171875))
	*D(p.Add(a, v(u(l))+16)) = base.F64_mul(G, base.F64_sub(d(0.46875), base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.007120768229166667)), d(0.013020833333333334)))))
	K = base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.01068115234375)), d(0.01953125))), d(0.046875)))
	*D(p.Add(a, v(u(l))+8)) = base.F64_mul(f, base.F64_sub(d(0.75), K))
	*D(p.Add(a, u(l))) = base.F64_sub(d(1), base.F64_mul(f, base.F64_add(K, d(0.25))))
	base.MemoryCopy(m, k, e+8, i(40))
	ag = m.G0
	n = ag - 16
	m.G0 = n
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto m
	}
	if u(z) < 1045430272 {
		c = b
		goto b
	}
	ap = Fn11985(m, b, d(0), 0)
	a = m.M
	c = ap
b:
	m.G0 = n + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	ai = m.G0
	o = ai - 16
	m.G0 = o
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto n
	}
	if u(A) < 1044816030 {
		g = d(1)
		goto c
	}
	au = Fn11982(m, b, d(0))
	a = m.M
	g = au
c:
	m.G0 = o + 16
	az = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	aA = *D(p.Add(a, u(l2)))
	C = base.F64_mul(c, c)
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 8)))
	aC = *D(p.Add(a, v(u(k))+24))
	aD = *D(p.Add(a, v(u(k))+16))
	aE = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8))) = base.F64_sub(base.F64_mul(az, aA), base.F64_mul(base.F64_mul(c, g), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, aB), aC)), aD)), aE)))
	aF = *D(p.Add(a, u(E)))
	*D(p.Add(a, v(u(l2))+16)) = base.F64_div(g, base.F64_mul(c, base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, base.F64_mul(c, aF))))))
f:
	m.G0 = e + 64
	return
j:
	ad = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 10891920
	ae = Fn8971(m, r+8)
	a = m.M
	af = Fn8959(m, r)
	a = m.M
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto a
l:
	ak = 0
	aG = *D(p.Add(a, base.MemoryEA(m, 0, 18372680, 8)))
	if base.F64_ge(base.F64_add(F, d(1e-10)), aG) == ak {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = 0
	goto f
m:
	if !(u(z) < 2146435072) {
		c = base.F64_sub(b, b)
		goto b
	}
	ah = Fn11984(m, b, n)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	t = *D(p.Add(a, u(n)))
	switch ah & 3 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	aq = Fn11985(m, t, s, 1)
	a = m.M
	c = aq
	goto b
r:
	at = Fn11982(m, t, s)
	a = m.M
	c = base.F64_neg(at)
	goto b
q:
	as = Fn11985(m, t, s, 1)
	a = m.M
	c = base.F64_neg(as)
	goto b
p:
	ar = Fn11982(m, t, s)
	a = m.M
	c = ar
	goto b
n:
	if !(u(A) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	aj = Fn11984(m, b, o)
	a = m.M
	w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	x = *D(p.Add(a, u(o)))
	switch aj & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	av = Fn11982(m, x, w)
	a = m.M
	g = av
	goto c
u:
	ay = Fn11985(m, x, w, 1)
	a = m.M
	g = ay
	goto c
t:
	ax = Fn11982(m, x, w)
	a = m.M
	g = base.F64_neg(ax)
	goto c
s:
	aw = Fn11985(m, x, w, 1)
	a = m.M
	g = base.F64_neg(aw)
	goto c
o:
	al = m.G0
	q = al - 16
	m.G0 = q
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto v
	}
	if u(B) < 1044381696 {
		y = b
		goto d
	}
	aH = Fn11988(m, b, d(0), 0)
	a = m.M
	y = aH
d:
	m.G0 = q + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = base.F64_div(d(1), y)
	goto f
v:
	if !(u(B) < 2146435072) {
		y = base.F64_sub(b, b)
		goto d
	}
	am = Fn11984(m, b, q)
	a = m.M
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	aK = Fn11988(m, aI, aJ, am&1)
	a = m.M
	y = aK
	goto d
}
func Fn42302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, B, b, w, o, Z, q, al, am, aO, aP, an, ao, aa, l, aQ d
	var R, S, aR, aS, aT, aU, e, aV, ab, aW, aX, f, ap, aq, r, ar d
	var g, as, C, at, au, F, av, ac, aw, ax, T, x, aY, aZ, a0, U d
	var V, a1, a2, a3, a4, y, h, ay, az, s, aA, k, aB, E, aC, aD d
	var G, aE, ad, aF, aG, W, aH, a5, a6, t, c, a7, a8, a9, H, ba d
	var ae, n, aI d
	var bb, bc, bd, be, bf, z, K, aJ, bg, L, af, bh, bi, N, bj, O i
	var ag, bk, P, ah, aK, aL, X, Q, Y i
	var aM, ai, aj, aN, ak j
	A = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	bb = base.AtomicLoad32_8u(m, i(0), i(18373120))
	if bb&1 != 0 {
		goto j
	}
	bc = Fn8947(m, 18373120)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	if bc == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18373112, 8))) = 4609753056924675352
	Fn8949(m, 18373120)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto f
	}
j:
	b = Fn33775(m, B, A)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	aM = base.I64_reinterpret_f64(b)
	z = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if u(z) < 1141899264 {
		goto o
	}
	if base.F64_ne(b, b) != 0 {
		aa = b
		goto g
	}
	l = base.F64_copysign(d(1.5707963267948966), b)
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = l
	bg = m.G0
	L = bg - 16
	m.G0 = L
	af = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(af) {
		goto p
	}
	if u(af) < 1045430272 {
		e = l
		goto b
	}
	aQ = Fn11985(m, l, d(0), 0)
	a = m.M
	e = aQ
b:
	m.G0 = L + 16
	if base.F64_le(base.F64_abs(b), d(1e-10)) == 0 {
		goto q
	}
	aV = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, u(l5))) = aV
	aI = d(0)
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aI
	return
f:
	return
g:
	l = aa
	goto k
o:
	if 1071382527 < u(z) {
		goto s
	}
	if 1044381696 <= u(z) {
		o = b
		K = -1
		goto d
	}
	aa = b
	goto g
d:
	Z = base.F64_mul(o, o)
	q = base.F64_mul(Z, Z)
	al = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	am = base.F64_mul(Z, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(z) {
		goto t
	}
	l = base.F64_sub(o, base.F64_mul(o, base.F64_add(al, am)))
	goto k
s:
	w = base.F64_abs(b)
	if 1072889855 < u(z) {
		goto u
	}
	if 1072037887 < u(z) {
		goto v
	}
	o = base.F64_div(base.F64_add(base.F64_add(w, w), d(-1)), base.F64_add(w, d(2)))
	K = 0
	goto d
u:
	if 1073971199 < u(z) {
		goto w
	}
	o = base.F64_div(base.F64_add(w, d(-1.5)), base.F64_add(base.F64_mul(w, d(1.5)), d(1)))
	K = 2
	goto d
v:
	o = base.F64_div(base.F64_add(w, d(-1)), base.F64_add(w, d(1)))
	K = 1
	goto d
w:
	o = base.F64_div(d(-1), w)
	K = 3
	goto d
t:
	aJ = K << 3
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826080, 8)))
	aP = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 9826112, 8)))
	an = base.F64_sub(aO, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(al, am)), aP), o))
	if aM < 0 {
		goto x
	}
	ao = an
y:
	aa = ao
	goto g
x:
	ao = base.F64_neg(an)
	goto y
p:
	if !(u(af) < 2146435072) {
		e = base.F64_sub(l, l)
		goto b
	}
	bh = Fn11984(m, l, L)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 8)))
	S = *D(p.Add(a, u(L)))
	switch bh & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	aR = Fn11985(m, S, R, 1)
	a = m.M
	e = aR
	goto b
B:
	aU = Fn11982(m, S, R)
	a = m.M
	e = base.F64_neg(aU)
	goto b
A:
	aT = Fn11985(m, S, R, 1)
	a = m.M
	e = base.F64_neg(aT)
	goto b
z:
	aS = Fn11982(m, S, R)
	a = m.M
	e = aS
	goto b
q:
	ab = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(e, e)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 4)))
	switch bi {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
		t = A
		c = B
	}
e:
	if base.F64_eq(t, t)&base.F64_eq(c, c) != 0 {
		goto G
	}
	n = base.F64_add(c, t)
a:
	aI = n
	goto r
C:
	a6 = *D(p.Add(a, base.MemoryEA(m, 0, 18373112, 8)))
	*D(p.Add(a, u(l5))) = base.F64_sub(a6, l)
	t = base.F64_neg(A)
	c = B
	goto e
D:
	a5 = *D(p.Add(a, base.MemoryEA(m, 0, 18373112, 8)))
	*D(p.Add(a, u(l5))) = base.F64_sub(l, a5)
	t = A
	c = B
	goto e
E:
	h = base.F64_div(base.F64_mul(A, e), b)
	if base.F64_ge(base.F64_abs(h), d(1)) == 0 {
		goto H
	}
	ay = *D(p.Add(a, base.MemoryEA(m, 0, 18373112, 8)))
	if base.F64_gt(h, d(0)) != 0 {
		goto I
	}
	az = base.F64_neg(ay)
J:
	aH = az
K:
	*D(p.Add(a, u(l5))) = aH
	t = base.F64_mul(b, ab)
	c = base.F64_mul(B, e)
	goto e
F:
	aW = *D(p.Add(a, v(u(l0))+296))
	aX = *D(p.Add(a, v(u(l0))+304))
	f = base.F64_add(base.F64_mul(ab, aW), base.F64_div(base.F64_mul(base.F64_mul(A, e), aX), b))
	if base.F64_ge(base.F64_abs(f), d(1)) == 0 {
		goto L
	}
	ap = *D(p.Add(a, base.MemoryEA(m, 0, 18373112, 8)))
	if base.F64_gt(f, d(0)) != 0 {
		goto M
	}
	aq = base.F64_neg(ap)
N:
	x = aq
O:
	*D(p.Add(a, u(l5))) = x
	aY = *D(p.Add(a, v(u(l0))+304))
	aZ = *D(p.Add(a, v(u(l0))+296))
	bj = m.G0
	O = bj - 16
	m.G0 = O
	ag = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(x))>>32)) & 2147483647
	if 1072243195 < u(ag) {
		goto P
	}
	if u(ag) < 1045430272 {
		y = x
		goto c
	}
	a0 = Fn11985(m, x, d(0), 0)
	a = m.M
	y = a0
c:
	m.G0 = O + 16
	t = base.F64_mul(b, base.F64_sub(ab, base.F64_mul(aZ, y)))
	c = base.F64_mul(B, base.F64_mul(e, aY))
	goto e
L:
	ai = base.I64_reinterpret_f64(f)
	N = base.I32_wrap_i64(j(v(ai)>>32)) & 2147483647
	if u(N) < 1072693248 {
		goto Q
	}
	if N+-1072693248|base.I32_wrap_i64(ai) != 0 {
		goto R
	}
	T = base.F64_add(base.F64_mul(f, d(1.5707963267948966)), d(7.52316384526264e-37))
h:
	x = T
	goto O
M:
	aq = ap
	goto N
Q:
	if 1071644671 < u(N) {
		goto S
	}
	if u(N+-1048576) < 1044381696 {
		ax = f
		goto l
	}
	r = base.F64_mul(f, f)
	T = base.F64_add(base.F64_mul(f, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), f)
	goto h
R:
	T = base.F64_div(d(0), base.F64_sub(f, f))
	goto h
l:
	T = ax
	goto h
S:
	ar = d(1)
	g = base.F64_mul(base.F64_sub(ar, base.F64_abs(f)), d(0.5))
	as = base.F64_div(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), ar))
	C = base.F64_sqrt(g)
	if u(N) < 1072640819 {
		goto T
	}
	at = base.F64_add(base.F64_mul(C, as), C)
	ac = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(at, at), d(-6.123233995736766e-17)))
U:
	if ai < 0 {
		goto V
	}
	aw = ac
W:
	ax = aw
	goto l
T:
	au = d(0.7853981633974483)
	F = base.F64_reinterpret_i64(base.I64_reinterpret_f64(C) & -4294967296)
	av = base.F64_div(base.F64_sub(g, base.F64_mul(F, F)), base.F64_add(C, F))
	ac = base.F64_add(base.F64_sub(base.F64_sub(au, base.F64_add(F, F)), base.F64_sub(base.F64_mul(base.F64_add(C, C), as), base.F64_sub(d(6.123233995736766e-17), base.F64_add(av, av)))), au)
	goto U
V:
	aw = base.F64_neg(ac)
	goto W
P:
	if !(u(ag) < 2146435072) {
		y = base.F64_sub(x, x)
		goto c
	}
	bk = Fn11984(m, x, O)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 8)))
	V = *D(p.Add(a, u(O)))
	switch bk & 3 {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	}
	a1 = Fn11985(m, V, U, 1)
	a = m.M
	y = a1
	goto c
Z:
	a4 = Fn11982(m, V, U)
	a = m.M
	y = base.F64_neg(a4)
	goto c
Y:
	a3 = Fn11985(m, V, U, 1)
	a = m.M
	y = base.F64_neg(a3)
	goto c
X:
	a2 = Fn11982(m, V, U)
	a = m.M
	y = a2
	goto c
H:
	aj = base.I64_reinterpret_f64(h)
	P = base.I32_wrap_i64(j(v(aj)>>32)) & 2147483647
	if u(P) < 1072693248 {
		goto aa
	}
	if P+-1072693248|base.I32_wrap_i64(aj) != 0 {
		goto ab
	}
	W = base.F64_add(base.F64_mul(h, d(1.5707963267948966)), d(7.52316384526264e-37))
i:
	aH = W
	goto K
I:
	az = ay
	goto J
aa:
	if 1071644671 < u(P) {
		goto ac
	}
	if u(P+-1048576) < 1044381696 {
		aG = h
		goto m
	}
	s = base.F64_mul(h, h)
	W = base.F64_add(base.F64_mul(h, base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), h)
	goto i
ab:
	W = base.F64_div(d(0), base.F64_sub(h, h))
	goto i
m:
	W = aG
	goto i
ac:
	aA = d(1)
	k = base.F64_mul(base.F64_sub(aA, base.F64_abs(h)), d(0.5))
	aB = base.F64_div(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aA))
	E = base.F64_sqrt(k)
	if u(P) < 1072640819 {
		goto ad
	}
	aC = base.F64_add(base.F64_mul(E, aB), E)
	ad = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aC, aC), d(-6.123233995736766e-17)))
ae:
	if aj < 0 {
		goto af
	}
	aF = ad
ag:
	aG = aF
	goto m
ad:
	aD = d(0.7853981633974483)
	G = base.F64_reinterpret_i64(base.I64_reinterpret_f64(E) & -4294967296)
	aE = base.F64_div(base.F64_sub(k, base.F64_mul(G, G)), base.F64_add(E, G))
	ad = base.F64_add(base.F64_sub(base.F64_sub(aD, base.F64_add(G, G)), base.F64_sub(base.F64_mul(base.F64_add(E, E), aB), base.F64_sub(d(6.123233995736766e-17), base.F64_add(aE, aE)))), aD)
	goto ae
af:
	aF = base.F64_neg(ad)
	goto ag
G:
	aN = base.I64_reinterpret_f64(t)
	ah = base.I32_wrap_i64(j(v(aN) >> 32))
	aK = base.I32_wrap_i64(aN)
	if ah+-1072693248|aK == 0 {
		a7 = Fn11980(m, c)
		a = m.M
		n = a7
		goto a
	}
	aL = i(u(ah)>>30) & 2
	ak = base.I64_reinterpret_f64(c)
	X = aL | base.I32_wrap_i64(j(v(ak)>>63))
	Q = base.I32_wrap_i64(j(v(ak)>>32)) & 2147483647
	if Q|base.I32_wrap_i64(ak) != 0 {
		goto ah
	}
	switch X {
	default:
		ae = c
	case 2:
		goto ai
	case 3:
		goto aj
	}
n:
	n = ae
	goto a
ah:
	Y = ah & 2147483647
	if Y|aK != 0 {
		goto ak
	}
	n = base.F64_copysign(d(1.5707963267948966), c)
	goto a
aj:
	n = d(-3.141592653589793)
	goto a
ai:
	n = d(3.141592653589793)
	goto a
ak:
	if Y != 2146435072 {
		goto al
	}
	if Q == 2146435072 {
		a8 = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826144, 8)))
		n = a8
		goto a
	}
	ba = *D(p.Add(a, base.MemoryEA(m, v(u(X<<3)), 9826176, 8)))
	ae = ba
	goto n
al:
	if Q == 2146435072 {
		goto am
	}
	if u(Q) <= u(Y+67108864) {
		goto an
	}
am:
	n = base.F64_copysign(d(1.5707963267948966), c)
	goto a
an:
	if aL == 0 {
		goto ao
	}
	if u(Q+67108864) < u(Y) {
		H = d(0)
		goto ap
	}
ao:
	a9 = Fn11980(m, base.F64_abs(base.F64_div(c, t)))
	a = m.M
	H = a9
ap:
	switch X {
	default:
		ae = H
		goto n
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
	}
	n = base.F64_add(base.F64_add(H, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ar:
	n = base.F64_sub(d(3.141592653589793), base.F64_add(H, d(-1.2246467991473532e-16)))
	goto a
aq:
	n = base.F64_neg(H)
	goto a
}
func Fn42830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var bB, C, bC, E, F, o, ay, q, aT, aU, bD, bE, aV, aW, az, ai d
	var h, bF, aj, ak, bG, bH, bI, bJ, b, bK, al, am, bL, bM, bN, bO d
	var r, s, t, aX, c, aY, N, aZ, a0, Q, a1, aA, a2, a3, an, a4 d
	var a5, A, R, bP, bQ, bR, S, bS, aB, k, bT, bU, bV, w, x, a6 d
	var e, a7, O, a8, a9, T, ba, aC, bb, bc, ao, G, bW, bX, ap, aq d
	var bY, bZ, b0, b1, H, bd, be, b2, B, U, b3, b4, b5, V, b6, aD d
	var l, K, b7, n, y, bf, f, bg, P, bh, bi, W, bj, aE, bk, bl d
	var ar, bm, z, b8, b9, ca, X, cb, aF, g, bn, bo, aG d
	var cc, bp, L, Y, bq, cd, Z, aH, ce, cf, aa, aI, cg, ab, aJ, br i
	var bs, as, ac, at, ad, ch, ae, aK, ci, aL, bt, bu, au, af, av, ag i
	var aM, bv, bw, aw, ah, ax i
	var bx, aN, by, aO, aP, bz, aQ, aR, bA, aS j
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	C = Fn33775(m, bB, l3)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto v
	}
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = 0
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	E = base.F64_div(C, bC)
	bx = base.I64_reinterpret_f64(E)
	L = base.I32_wrap_i64(j(v(bx)>>32)) & 2147483647
	if u(L) < 1141899264 {
		goto w
	}
	if base.F64_ne(E, E) != 0 {
		az = E
		goto h
	}
	ai = base.F64_copysign(d(1.5707963267948966), E)
n:
	h = base.F64_add(ai, ai)
	cd = m.G0
	Z = cd - 16
	m.G0 = Z
	aH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aH) {
		goto x
	}
	if u(aH) < 1044816030 {
		b = d(1)
		goto d
	}
	bF = Fn11982(m, h, d(0))
	a = m.M
	b = bF
d:
	m.G0 = Z + 16
	cf = m.G0
	aa = cf - 16
	m.G0 = aa
	aI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(aI) {
		goto y
	}
	if u(aI) < 1045430272 {
		r = h
		goto e
	}
	bK = Fn11985(m, h, d(0), 0)
	a = m.M
	r = bK
e:
	m.G0 = aa + 16
	switch bp {
	case 0:
		K = l3
		goto o
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
i:
	return
v:
	return
h:
	ai = az
	goto n
w:
	if 1071382527 < u(L) {
		goto C
	}
	if 1044381696 <= u(L) {
		o = E
		Y = -1
		goto g
	}
	az = E
	goto h
g:
	ay = base.F64_mul(o, o)
	q = base.F64_mul(ay, ay)
	aT = base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aU = base.F64_mul(ay, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(L) {
		goto D
	}
	ai = base.F64_sub(o, base.F64_mul(o, base.F64_add(aT, aU)))
	goto n
C:
	F = base.F64_abs(E)
	if 1072889855 < u(L) {
		goto E
	}
	if 1072037887 < u(L) {
		goto F
	}
	o = base.F64_div(base.F64_add(base.F64_add(F, F), d(-1)), base.F64_add(F, d(2)))
	Y = 0
	goto g
E:
	if 1073971199 < u(L) {
		goto G
	}
	o = base.F64_div(base.F64_add(F, d(-1.5)), base.F64_add(base.F64_mul(F, d(1.5)), d(1)))
	Y = 2
	goto g
F:
	o = base.F64_div(base.F64_add(F, d(-1)), base.F64_add(F, d(1)))
	Y = 1
	goto g
G:
	o = base.F64_div(d(-1), F)
	Y = 3
	goto g
D:
	bq = Y << 3
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(bq)), 9826080, 8)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(bq)), 9826112, 8)))
	aV = base.F64_sub(bD, base.F64_sub(base.F64_sub(base.F64_mul(o, base.F64_add(aT, aU)), bE), o))
	if bx < 0 {
		goto H
	}
	aW = aV
I:
	az = aW
	goto h
H:
	aW = base.F64_neg(aV)
	goto I
x:
	if !(u(aH) < 2146435072) {
		b = base.F64_sub(h, h)
		goto d
	}
	ce = Fn11984(m, h, Z)
	a = m.M
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	ak = *D(p.Add(a, u(Z)))
	switch ce & 3 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	}
	bG = Fn11982(m, ak, aj)
	a = m.M
	b = bG
	goto d
L:
	bJ = Fn11985(m, ak, aj, 1)
	a = m.M
	b = bJ
	goto d
K:
	bI = Fn11982(m, ak, aj)
	a = m.M
	b = base.F64_neg(bI)
	goto d
J:
	bH = Fn11985(m, ak, aj, 1)
	a = m.M
	b = base.F64_neg(bH)
	goto d
y:
	if !(u(aI) < 2146435072) {
		r = base.F64_sub(h, h)
		goto e
	}
	cg = Fn11984(m, h, aa)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 8)))
	am = *D(p.Add(a, u(aa)))
	switch cg & 3 {
	default:
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	}
	bL = Fn11985(m, am, al, 1)
	a = m.M
	r = bL
	goto e
O:
	bO = Fn11982(m, am, al)
	a = m.M
	r = base.F64_neg(bO)
	goto e
N:
	bN = Fn11985(m, am, al, 1)
	a = m.M
	r = base.F64_neg(bN)
	goto e
M:
	bM = Fn11982(m, am, al)
	a = m.M
	r = bM
	goto e
j:
	*D(p.Add(a, u(l4))) = aG
	goto i
o:
	if base.F64_le(base.F64_abs(C), d(1e-10)) == 0 {
		goto P
	}
	b7 = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	bm = b7
Q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = bm
	z = *D(p.Add(a, u(l2)))
	if base.F64_eq(K, K)&base.F64_eq(z, z) != 0 {
		goto R
	}
	g = base.F64_add(z, K)
a:
	if base.F64_eq(z, d(0)) != 0 {
		goto S
	}
	bn = g
T:
	if base.F64_eq(K, d(0)) != 0 {
		goto U
	}
	bo = g
V:
	aG = bo
	goto j
z:
	K = base.F64_neg(l3)
	goto o
A:
	if base.F64_le(base.F64_abs(C), d(1e-10)) == 0 {
		goto W
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	G = bT
X:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = G
	bW = *D(p.Add(a, v(u(l0))+8))
	ch = m.G0
	ae = ch - 16
	m.G0 = ae
	aK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(G))>>32)) & 2147483647
	if 1072243195 < u(aK) {
		goto Y
	}
	if u(aK) < 1045430272 {
		H = G
		goto f
	}
	bX = Fn11985(m, G, d(0), 0)
	a = m.M
	H = bX
f:
	m.G0 = ae + 16
	bd = *D(p.Add(a, u(l2)))
	be = base.F64_sub(b, base.F64_mul(bW, H))
	if base.F64_ne(be, d(0)) != 0 {
		goto Z
	}
	if base.F64_eq(bd, d(0)) != 0 {
		goto i
	}
Z:
	b2 = *D(p.Add(a, v(u(l0))+16))
	B = base.F64_mul(base.F64_mul(r, bd), b2)
	U = base.F64_mul(C, be)
	if base.F64_eq(U, U)&base.F64_eq(B, B) != 0 {
		goto aa
	}
	l = base.F64_add(B, U)
b:
	aG = l
	goto j
B:
	if base.F64_le(base.F64_abs(C), d(1e-10)) != 0 {
		a4 = d(0)
		goto ab
	}
	s = base.F64_div(base.F64_mul(l3, r), C)
	aN = base.I64_reinterpret_f64(s)
	ab = base.I32_wrap_i64(j(v(aN)>>32)) & 2147483647
	if u(ab) < 1072693248 {
		goto ac
	}
	if ab+-1072693248|base.I32_wrap_i64(aN) != 0 {
		goto ad
	}
	an = base.F64_add(base.F64_mul(s, d(1.5707963267948966)), d(7.52316384526264e-37))
k:
	a4 = an
ab:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = a4
	a5 = *D(p.Add(a, u(l2)))
	if base.F64_ne(b, d(0)) != 0 {
		goto ae
	}
	if base.F64_eq(a5, d(0)) != 0 {
		goto i
	}
ae:
	A = base.F64_mul(r, a5)
	R = base.F64_mul(C, b)
	if base.F64_eq(R, R)&base.F64_eq(A, A) != 0 {
		goto af
	}
	k = base.F64_add(A, R)
c:
	aG = k
	goto j
ac:
	if 1071644671 < u(ab) {
		goto ag
	}
	if u(ab+-1048576) < 1044381696 {
		a3 = s
		goto p
	}
	t = base.F64_mul(s, s)
	an = base.F64_add(base.F64_mul(s, base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), s)
	goto k
ad:
	an = base.F64_div(d(0), base.F64_sub(s, s))
	goto k
p:
	an = a3
	goto k
ag:
	aX = d(1)
	c = base.F64_mul(base.F64_sub(aX, base.F64_abs(s)), d(0.5))
	aY = base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), aX))
	N = base.F64_sqrt(c)
	if u(ab) < 1072640819 {
		goto ah
	}
	aZ = base.F64_add(base.F64_mul(N, aY), N)
	aA = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(aZ, aZ), d(-6.123233995736766e-17)))
ai:
	if aN < 0 {
		goto aj
	}
	a2 = aA
ak:
	a3 = a2
	goto p
ah:
	a0 = d(0.7853981633974483)
	Q = base.F64_reinterpret_i64(base.I64_reinterpret_f64(N) & -4294967296)
	a1 = base.F64_div(base.F64_sub(c, base.F64_mul(Q, Q)), base.F64_add(N, Q))
	aA = base.F64_add(base.F64_sub(base.F64_sub(a0, base.F64_add(Q, Q)), base.F64_sub(base.F64_mul(base.F64_add(N, N), aY), base.F64_sub(d(6.123233995736766e-17), base.F64_add(a1, a1)))), a0)
	goto ai
aj:
	a2 = base.F64_neg(aA)
	goto ak
af:
	by = base.I64_reinterpret_f64(R)
	aJ = base.I32_wrap_i64(j(v(by) >> 32))
	br = base.I32_wrap_i64(by)
	if aJ+-1072693248|br == 0 {
		bP = Fn11980(m, A)
		a = m.M
		k = bP
		goto c
	}
	bs = i(u(aJ)>>30) & 2
	aO = base.I64_reinterpret_f64(A)
	as = bs | base.I32_wrap_i64(j(v(aO)>>63))
	ac = base.I32_wrap_i64(j(v(aO)>>32)) & 2147483647
	if ac|base.I32_wrap_i64(aO) != 0 {
		goto al
	}
	switch as {
	default:
		aB = A
	case 2:
		goto am
	case 3:
		goto an
	}
q:
	k = aB
	goto c
al:
	at = aJ & 2147483647
	if at|br != 0 {
		goto ao
	}
	k = base.F64_copysign(d(1.5707963267948966), A)
	goto c
an:
	k = d(-3.141592653589793)
	goto c
am:
	k = d(3.141592653589793)
	goto c
ao:
	if at != 2146435072 {
		goto ap
	}
	if ac == 2146435072 {
		bQ = *D(p.Add(a, base.MemoryEA(m, v(u(as<<3)), 9826144, 8)))
		k = bQ
		goto c
	}
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(as<<3)), 9826176, 8)))
	aB = bS
	goto q
ap:
	if ac == 2146435072 {
		goto aq
	}
	if u(ac) <= u(at+67108864) {
		goto ar
	}
aq:
	k = base.F64_copysign(d(1.5707963267948966), A)
	goto c
ar:
	if bs == 0 {
		goto as
	}
	if u(ac+67108864) < u(at) {
		S = d(0)
		goto at
	}
as:
	bR = Fn11980(m, base.F64_abs(base.F64_div(A, R)))
	a = m.M
	S = bR
at:
	switch as {
	default:
		aB = S
		goto q
	case 1:
		goto au
	case 2:
		goto av
	case 3:
	}
	k = base.F64_add(base.F64_add(S, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto c
av:
	k = base.F64_sub(d(3.141592653589793), base.F64_add(S, d(-1.2246467991473532e-16)))
	goto c
au:
	k = base.F64_neg(S)
	goto c
W:
	bU = *D(p.Add(a, v(u(l0))+8))
	bV = *D(p.Add(a, v(u(l0))+16))
	w = base.F64_add(base.F64_mul(b, bU), base.F64_div(base.F64_mul(base.F64_mul(l3, r), bV), C))
	aP = base.I64_reinterpret_f64(w)
	ad = base.I32_wrap_i64(j(v(aP)>>32)) & 2147483647
	if u(ad) < 1072693248 {
		goto aw
	}
	if ad+-1072693248|base.I32_wrap_i64(aP) != 0 {
		goto ax
	}
	ao = base.F64_add(base.F64_mul(w, d(1.5707963267948966)), d(7.52316384526264e-37))
l:
	G = ao
	goto X
aw:
	if 1071644671 < u(ad) {
		goto ay
	}
	if u(ad+-1048576) < 1044381696 {
		bc = w
		goto r
	}
	x = base.F64_mul(w, w)
	ao = base.F64_add(base.F64_mul(w, base.F64_div(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), w)
	goto l
ax:
	ao = base.F64_div(d(0), base.F64_sub(w, w))
	goto l
r:
	ao = bc
	goto l
ay:
	a6 = d(1)
	e = base.F64_mul(base.F64_sub(a6, base.F64_abs(w)), d(0.5))
	a7 = base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), a6))
	O = base.F64_sqrt(e)
	if u(ad) < 1072640819 {
		goto az
	}
	a8 = base.F64_add(base.F64_mul(O, a7), O)
	aC = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(a8, a8), d(-6.123233995736766e-17)))
aA:
	if aP < 0 {
		goto aB
	}
	bb = aC
aC:
	bc = bb
	goto r
az:
	a9 = d(0.7853981633974483)
	T = base.F64_reinterpret_i64(base.I64_reinterpret_f64(O) & -4294967296)
	ba = base.F64_div(base.F64_sub(e, base.F64_mul(T, T)), base.F64_add(O, T))
	aC = base.F64_add(base.F64_sub(base.F64_sub(a9, base.F64_add(T, T)), base.F64_sub(base.F64_mul(base.F64_add(O, O), a7), base.F64_sub(d(6.123233995736766e-17), base.F64_add(ba, ba)))), a9)
	goto aA
aB:
	bb = base.F64_neg(aC)
	goto aC
Y:
	if !(u(aK) < 2146435072) {
		H = base.F64_sub(G, G)
		goto f
	}
	ci = Fn11984(m, G, ae)
	a = m.M
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8)))
	aq = *D(p.Add(a, u(ae)))
	switch ci & 3 {
	default:
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	}
	bY = Fn11985(m, aq, ap, 1)
	a = m.M
	H = bY
	goto f
aF:
	b1 = Fn11982(m, aq, ap)
	a = m.M
	H = base.F64_neg(b1)
	goto f
aE:
	b0 = Fn11985(m, aq, ap, 1)
	a = m.M
	H = base.F64_neg(b0)
	goto f
aD:
	bZ = Fn11982(m, aq, ap)
	a = m.M
	H = bZ
	goto f
aa:
	bz = base.I64_reinterpret_f64(U)
	aL = base.I32_wrap_i64(j(v(bz) >> 32))
	bt = base.I32_wrap_i64(bz)
	if aL+-1072693248|bt == 0 {
		b3 = Fn11980(m, B)
		a = m.M
		l = b3
		goto b
	}
	bu = i(u(aL)>>30) & 2
	aQ = base.I64_reinterpret_f64(B)
	au = bu | base.I32_wrap_i64(j(v(aQ)>>63))
	af = base.I32_wrap_i64(j(v(aQ)>>32)) & 2147483647
	if af|base.I32_wrap_i64(aQ) != 0 {
		goto aG
	}
	switch au {
	default:
		aD = B
	case 2:
		goto aH
	case 3:
		goto aI
	}
s:
	l = aD
	goto b
aG:
	av = aL & 2147483647
	if av|bt != 0 {
		goto aJ
	}
	l = base.F64_copysign(d(1.5707963267948966), B)
	goto b
aI:
	l = d(-3.141592653589793)
	goto b
aH:
	l = d(3.141592653589793)
	goto b
aJ:
	if av != 2146435072 {
		goto aK
	}
	if af == 2146435072 {
		b4 = *D(p.Add(a, base.MemoryEA(m, v(u(au<<3)), 9826144, 8)))
		l = b4
		goto b
	}
	b6 = *D(p.Add(a, base.MemoryEA(m, v(u(au<<3)), 9826176, 8)))
	aD = b6
	goto s
aK:
	if af == 2146435072 {
		goto aL
	}
	if u(af) <= u(av+67108864) {
		goto aM
	}
aL:
	l = base.F64_copysign(d(1.5707963267948966), B)
	goto b
aM:
	if bu == 0 {
		goto aN
	}
	if u(af+67108864) < u(av) {
		V = d(0)
		goto aO
	}
aN:
	b5 = Fn11980(m, base.F64_abs(base.F64_div(B, U)))
	a = m.M
	V = b5
aO:
	switch au {
	default:
		aD = V
		goto s
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
	}
	l = base.F64_add(base.F64_add(V, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto b
aQ:
	l = base.F64_sub(d(3.141592653589793), base.F64_add(V, d(-1.2246467991473532e-16)))
	goto b
aP:
	l = base.F64_neg(V)
	goto b
P:
	if bp != 0 {
		goto aR
	}
	n = base.F64_neg(b)
aS:
	aR = base.I64_reinterpret_f64(n)
	ag = base.I32_wrap_i64(j(v(aR)>>32)) & 2147483647
	if u(ag) < 1072693248 {
		goto aT
	}
	if ag+-1072693248|base.I32_wrap_i64(aR) != 0 {
		goto aU
	}
	ar = base.F64_add(base.F64_mul(n, d(1.5707963267948966)), d(7.52316384526264e-37))
m:
	bm = ar
	goto Q
aR:
	n = b
	goto aS
aT:
	if 1071644671 < u(ag) {
		goto aV
	}
	if u(ag+-1048576) < 1044381696 {
		bl = n
		goto t
	}
	y = base.F64_mul(n, n)
	ar = base.F64_add(base.F64_mul(n, base.F64_div(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), n)
	goto m
aU:
	ar = base.F64_div(d(0), base.F64_sub(n, n))
	goto m
t:
	ar = bl
	goto m
aV:
	bf = d(1)
	f = base.F64_mul(base.F64_sub(bf, base.F64_abs(n)), d(0.5))
	bg = base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), bf))
	P = base.F64_sqrt(f)
	if u(ag) < 1072640819 {
		goto aW
	}
	bh = base.F64_add(base.F64_mul(P, bg), P)
	aE = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(bh, bh), d(-6.123233995736766e-17)))
aX:
	if aR < 0 {
		goto aY
	}
	bk = aE
aZ:
	bl = bk
	goto t
aW:
	bi = d(0.7853981633974483)
	W = base.F64_reinterpret_i64(base.I64_reinterpret_f64(P) & -4294967296)
	bj = base.F64_div(base.F64_sub(f, base.F64_mul(W, W)), base.F64_add(P, W))
	aE = base.F64_add(base.F64_sub(base.F64_sub(bi, base.F64_add(W, W)), base.F64_sub(base.F64_mul(base.F64_add(P, P), bg), base.F64_sub(d(6.123233995736766e-17), base.F64_add(bj, bj)))), bi)
	goto aX
aY:
	bk = base.F64_neg(aE)
	goto aZ
R:
	bA = base.I64_reinterpret_f64(K)
	aM = base.I32_wrap_i64(j(v(bA) >> 32))
	bv = base.I32_wrap_i64(bA)
	if aM+-1072693248|bv == 0 {
		b8 = Fn11980(m, z)
		a = m.M
		g = b8
		goto a
	}
	bw = i(u(aM)>>30) & 2
	aS = base.I64_reinterpret_f64(z)
	aw = bw | base.I32_wrap_i64(j(v(aS)>>63))
	ah = base.I32_wrap_i64(j(v(aS)>>32)) & 2147483647
	if ah|base.I32_wrap_i64(aS) != 0 {
		goto a0
	}
	switch aw {
	default:
		aF = z
	case 2:
		goto a1
	case 3:
		goto a2
	}
u:
	g = aF
	goto a
a0:
	ax = aM & 2147483647
	if ax|bv != 0 {
		goto a3
	}
	g = base.F64_copysign(d(1.5707963267948966), z)
	goto a
a2:
	g = d(-3.141592653589793)
	goto a
a1:
	g = d(3.141592653589793)
	goto a
a3:
	if ax != 2146435072 {
		goto a4
	}
	if ah == 2146435072 {
		b9 = *D(p.Add(a, base.MemoryEA(m, v(u(aw<<3)), 9826144, 8)))
		g = b9
		goto a
	}
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(aw<<3)), 9826176, 8)))
	aF = cb
	goto u
a4:
	if ah == 2146435072 {
		goto a5
	}
	if u(ah) <= u(ax+67108864) {
		goto a6
	}
a5:
	g = base.F64_copysign(d(1.5707963267948966), z)
	goto a
a6:
	if bw == 0 {
		goto a7
	}
	if u(ah+67108864) < u(ax) {
		X = d(0)
		goto a8
	}
a7:
	ca = Fn11980(m, base.F64_abs(base.F64_div(z, K)))
	a = m.M
	X = ca
a8:
	switch aw {
	default:
		aF = X
		goto u
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
	}
	g = base.F64_add(base.F64_add(X, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
ba:
	g = base.F64_sub(d(3.141592653589793), base.F64_add(X, d(-1.2246467991473532e-16)))
	goto a
a9:
	g = base.F64_neg(X)
	goto a
S:
	bn = d(0)
	goto T
U:
	bo = bn
	goto V
}
func Fn43613(m *base.Module, l0 int32) {
	a := m.M
	var N, O, b, y, P, Q, f, g, d, z, h, R, A, S, C, D i
	var T, c, V, W, l, E, X, n, F, Y, o, G, e, H, q, K i
	var r, Z, s, t, aa, w, x, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak i
	var L, al, am, an j
	_, _, _, _, _, _ = N, ab, ad, ag, ai, ak
	N = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	L = *J(p.Add(a, base.MemoryEA(m, 0, 17708560, 8)))
	y = *I(p.Add(a, k[10]))
	if v(base.I64_extend_i32_u(y)) <= v(L) {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	f = 1738
	g = 0
	d = -40
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if f < h {
		goto b
	}
	if z+h <= f {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	A = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+(f-h)<<(uint(A)%32)+g<<(uint(A)%32))), 0, 4)))
	D = S
g:
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = u(L)
	*I(p.Add(a, v(u(b))+16)) = y
	Fn25222(m, l0, 1, 1738, D, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	ak = 0
	an = *J(p.Add(a, k[11]))
	*U(p.Add(a, k[10])) = u(an)
d:
	m.G0 = b + 48
	return
e:
	c = Fn9626(m, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	E = Fn64572(m, W, 65536, l, l)
	a = m.M
	if E == l {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 2
i:
	X = *I(p.Add(a, u(c)))
	n = 0
	F = Fn64572(m, X, 2, n, n)
	a = m.M
	if F == n {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10903
j:
	Y = *I(p.Add(a, u(c)))
	o = 0
	G = Fn64572(m, Y, 128, o, o)
	a = m.M
	if G == o {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1343
k:
	e = 26
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 1))))
	if H == 47 {
		goto c
	}
	if H == 92 {
		goto c
	}
	q = -1
	K = e + q
	if K != q {
		e = K
		goto l
	}
	r = q
m:
	Z = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, Z, 64, s, s)
	a = m.M
	if t == s {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 25 - r
	*I(p.Add(a, u(t))) = r + 513228
n:
	aa = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aa, 256, w, w)
	a = m.M
	if x == w {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 23
	*I(p.Add(a, u(x))) = 362573
o:
	ab = 0
	ac = *I(p.Add(a, k[10]))
	al = *J(p.Add(a, k[11]))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = u(al)
	*I(p.Add(a, u(b))) = ac
	ad = Fn9627(m, c, 10903, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
	ai = Fn9629(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
q:
	D = 433701
	goto g
b:
	C = d + 4
	if C != 0 {
		g = z + g
		d = C
		goto f
	}
	goto q
a:
	return
c:
	r = e
	goto m
p:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn9629(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn43614(m *base.Module, l0 int32) {
	a := m.M
	var N, O, b, y, P, Q, f, g, d, z, h, R, A, S, C, D i
	var T, c, V, W, l, E, X, n, F, Y, o, G, e, H, q, K i
	var r, Z, s, t, aa, w, x, ab, ac, ad, ae, af, ag, ah, ai, aj i
	var ak i
	var L, al, am, an j
	_, _, _, _, _, _ = N, ab, ad, ag, ai, ak
	N = 0
	O = m.G0
	b = O - 48
	m.G0 = b
	L = *J(p.Add(a, base.MemoryEA(m, 0, 17708576, 8)))
	y = *I(p.Add(a, k[13]))
	if v(base.I64_extend_i32_u(y)) <= v(L) {
		goto d
	}
	if l0 == 0 {
		goto e
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	f = 1745
	g = 0
	d = -40
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if f < h {
		goto b
	}
	if z+h <= f {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	A = 2
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R+(f-h)<<(uint(A)%32)+g<<(uint(A)%32))), 0, 4)))
	D = S
g:
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = u(L)
	*I(p.Add(a, v(u(b))+16)) = y
	Fn25222(m, l0, 1, 1745, D, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
h:
	ak = 0
	an = *J(p.Add(a, k[14]))
	*U(p.Add(a, k[13])) = u(an)
d:
	m.G0 = b + 48
	return
e:
	c = Fn9626(m, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	E = Fn64572(m, W, 65536, l, l)
	a = m.M
	if E == l {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 2
i:
	X = *I(p.Add(a, u(c)))
	n = 0
	F = Fn64572(m, X, 2, n, n)
	a = m.M
	if F == n {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10904
j:
	Y = *I(p.Add(a, u(c)))
	o = 0
	G = Fn64572(m, Y, 128, o, o)
	a = m.M
	if G == o {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 1364
k:
	e = 26
l:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[12]))), 0, 1))))
	if H == 47 {
		goto c
	}
	if H == 92 {
		goto c
	}
	q = -1
	K = e + q
	if K != q {
		e = K
		goto l
	}
	r = q
m:
	Z = *I(p.Add(a, u(c)))
	s = 0
	t = Fn64572(m, Z, 64, s, s)
	a = m.M
	if t == s {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 25 - r
	*I(p.Add(a, u(t))) = r + 513228
n:
	aa = *I(p.Add(a, u(c)))
	w = 0
	x = Fn64572(m, aa, 256, w, w)
	a = m.M
	if x == w {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4))) = 28
	*I(p.Add(a, u(x))) = 362465
o:
	ab = 0
	ac = *I(p.Add(a, k[13]))
	al = *J(p.Add(a, k[14]))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = u(al)
	*I(p.Add(a, u(b))) = ac
	ad = Fn9627(m, c, 10904, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto p
	}
	ai = Fn9629(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
q:
	D = 433701
	goto g
b:
	C = d + 4
	if C != 0 {
		g = z + g
		d = C
		goto f
	}
	goto q
a:
	return
c:
	r = e
	goto m
p:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn9629(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn44030(m *base.Module, l0 int32) {
	a := m.M
	var D, c, g, E, F, G, H, K, h, L, q, d, N, r, O, P i
	var Q, R, k, S, T, U, V, W, l, X, s, e, Y, t, Z, aa i
	var ab, ac, n, ad, w, x, f, ae, y, af, ag, ah, ai, o, aj, ak i
	var al, am, an i
	var z, ao, A, ap, C, aq j
	_, _, _, _, _, _, _, _, _ = F, H, Q, T, V, ab, ah, ak, am
	D = m.G0
	c = D - 16
	m.G0 = c
	g = Fn9798(m, 128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	F = Fn14813(m, g, 404305, 20, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = g
	H = Fn12334(m, l0, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	h = Fn9798(m, 128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 3
	*I(p.Add(a, v(u(c))+8)) = 124498
	q = 8
	z = 0
	d = Fn12990(m, h)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8))) = z
	*I(p.Add(a, u(d))) = 9948728
	*B(p.Add(a, v(u(d))+98)) = b(q)
	*I(p.Add(a, v(u(d))+80)) = 11
	N = i(*B(p.Add(a, v(u(d))+107)))
	if N&1 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(d))+80)) = 12
d:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8)))
	r = 1
	*B(p.Add(a, v(u(d))+103)) = b(r)
	*B(p.Add(a, v(u(d))+64)) = b(r)
	*J(p.Add(a, v(u(d))+56)) = ao
	O = 1
	*B(p.Add(a, v(u(d))+107)) = b(O)
	P = 8
	*B(p.Add(a, v(u(d))+98)) = b(P)
	*I(p.Add(a, u(d))) = 10284176
c:
	*I(p.Add(a, v(u(c))+8)) = h
	Q = Fn12334(m, l0, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = Fn9798(m, 128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	T = Fn14813(m, k, 389212, 20, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(c))+8)) = k
	V = Fn12334(m, l0, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = Fn9798(m, 128)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 9
	*I(p.Add(a, v(u(c))+8)) = 454607
	s = 8
	A = 0
	e = Fn12990(m, l)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = A
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = A
	*I(p.Add(a, u(e))) = 9948728
	*B(p.Add(a, v(u(e))+98)) = b(s)
	*I(p.Add(a, v(u(e))+80)) = 10
	Y = i(*B(p.Add(a, v(u(e))+107)))
	if Y&1 != 0 {
		goto g
	}
	*I(p.Add(a, v(u(e))+80)) = 11
g:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c+s)), 0, 8)))
	t = 1
	*B(p.Add(a, v(u(e))+103)) = b(t)
	*B(p.Add(a, v(u(e))+64)) = b(t)
	*J(p.Add(a, v(u(e))+56)) = ap
	Z = 1
	*B(p.Add(a, v(u(e))+107)) = b(Z)
	aa = 3
	*B(p.Add(a, v(u(e))+98)) = b(aa)
	*I(p.Add(a, u(e))) = 10284176
f:
	*I(p.Add(a, v(u(c))+8)) = l
	ab = Fn12334(m, l0, c+8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	n = Fn9798(m, 128)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	w = 11
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = w
	*I(p.Add(a, v(u(c))+8)) = 124247
	x = 8
	C = 0
	f = Fn12990(m, n)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(f))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 120, 8))) = C
	*I(p.Add(a, u(f))) = 9948728
	*B(p.Add(a, v(u(f))+98)) = b(x)
	*I(p.Add(a, v(u(f))+80)) = w
	ae = i(*B(p.Add(a, v(u(f))+107)))
	if ae&1 != 0 {
		goto i
	}
	*I(p.Add(a, v(u(f))+80)) = 12
i:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 8)))
	y = 1
	*B(p.Add(a, v(u(f))+103)) = b(y)
	*B(p.Add(a, v(u(f))+64)) = b(y)
	*J(p.Add(a, v(u(f))+56)) = aq
	af = 1
	*B(p.Add(a, v(u(f))+107)) = b(af)
	ag = 8
	*B(p.Add(a, v(u(f))+98)) = b(ag)
	*I(p.Add(a, u(f))) = 10284176
h:
	*I(p.Add(a, v(u(c))+8)) = n
	ah = Fn12334(m, l0, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	o = Fn9798(m, 128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	ak = Fn14813(m, o, 257789, 20, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
j:
	*I(p.Add(a, v(u(c))+8)) = o
	am = Fn12334(m, l0, c+8)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
}
func Fn44217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, c, x, L, y, z, N, O, P, A, Q, C, b, R, S, e i
	var D, T, f, E, U, g, h, V, l, F, d, G, n, H, o, W i
	var q, r, X, s, t, Y, Z, aa, ab, ac, ad, ae, w i
	var af j
	_, _, _ = Y, ab, ad
	K = m.G0
	c = K - 32
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 72, 4)))
	if L != 3 {
		goto d
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 600, 4)))
	if y != 0 {
		w = y
		goto b
	}
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	m.T0[O].(func(*base.Module, i, i, i))(m, z, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l1))+v(k[15])))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 72, 4)))
	if Q != 3 {
		goto e
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 600, 4)))
	if C != 1105 {
		w = C
		goto b
	}
e:
	b = Fn9626(m, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = 0
	D = Fn64572(m, S, 65536, e, e)
	a = m.M
	if D == e {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 2
f:
	T = *I(p.Add(a, u(b)))
	f = 0
	E = Fn64572(m, T, 2, f, f)
	a = m.M
	if E == f {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 11020
g:
	U = *I(p.Add(a, u(b)))
	g = 0
	h = Fn64572(m, U, 512, g, g)
	a = m.M
	if h == g {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = 4
	*I(p.Add(a, u(h))) = 305676
h:
	V = *I(p.Add(a, u(b)))
	l = 0
	F = Fn64572(m, V, 128, l, l)
	a = m.M
	if F == l {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 626
i:
	d = 29
j:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[16]))), 0, 1))))
	if G == 47 {
		goto c
	}
	if G == 92 {
		goto c
	}
	n = -1
	H = d + n
	if H != n {
		d = H
		goto j
	}
	o = n
k:
	W = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, W, 64, q, q)
	a = m.M
	if r == q {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 28 - o
	*I(p.Add(a, u(r))) = o + 505023
l:
	X = *I(p.Add(a, u(b)))
	s = 0
	t = Fn64572(m, X, 256, s, s)
	a = m.M
	if t == s {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = 21
	*I(p.Add(a, u(t))) = 210745
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l0
	Y = Fn9627(m, b, 11020, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto n
	}
	ad = Fn9629(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 1105
b:
	m.G0 = c + 32
	return w
a:
	return 0
c:
	o = d
	goto k
n:
	aa = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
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
}
func Fn44247(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, Q, c, k, R, S, T, U, V, W, l, o, s, t, X, Y i
	var w, Z, aa, ab, ac, ad, x, q, ae, af, d, ag, ah, ai, n, aj i
	var ak, al, am, an, y, ao, z, ap, aq, ar, A, C, D, as, at, E i
	var F, g, G, K, L, au, N, f, O, av, aw, ax, ay, az, P, aA i
	var e, aB, aC, aD j
	_, _, _, _ = ab, ae, aj, as
	r = 0
	Q = m.G0
	c = Q - 208
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))) = b(r)
	*I(p.Add(a, v(u(c))+72)) = 128
	*I(p.Add(a, v(u(c))+68)) = 15060140
	*I(p.Add(a, v(u(c))+64)) = r
	*I(p.Add(a, v(u(c))+60)) = c + 77
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1372, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	m.T0[S].(func(*base.Module, i, i))(m, c+32, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(k)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c+12, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = 128
	o = 0
d:
	s = *I(p.Add(a, v(u(c))+36))
	t = *I(p.Add(a, v(u(c))+40))
	X = *I(p.Add(a, v(u(c))+20))
	if t == X {
		goto e
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	z = Y
f:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+t<<2)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	if ar == 4 {
		goto g
	}
	A = l
h:
	C = base.I32_extend8_s(A | o)
	D = l & 255
	if u(D) <= 1 {
		goto i
	}
	E = i(u(D) >> 1)
	F = C
j:
	g = c + 32
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if K == 0 {
		goto c
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 364, 4)))
	if L == N {
		goto c
	}
	f = L + 1
k:
	*I(p.Add(a, v(u(g))+8)) = f
	if N == f {
		goto l
	}
	O = 1
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 44, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(f)>>3)+av)), 0, 1))))
	if i(u(aw)>>(uint(f&7)%32))&O != 0 {
		f = f + O
		goto k
	}
l:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	*I(p.Add(a, v(u(g))+12)) = ax + 1
c:
	l = E
	o = F
	goto d
a:
	ay = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if az != 1 {
		goto m
	}
	P = 0
	*I(p.Add(a, v(u(c))+72)) = P
	*B(p.Add(a, v(u(c))+76)) = b(P)
	aA = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, aA)
	a = m.M
m:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	return 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	Z = *I(p.Add(a, v(u(c))+16))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if w != aa {
		z = w
		goto f
	}
	if l&255 == 128 {
		goto n
	}
	ab = Fn9813(m, c+60, base.I32_extend8_s(o))
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
n:
	ad = *I(p.Add(a, v(u(c))+60))
	x = *I(p.Add(a, v(u(c))+64))
	q = l0 + 328
	ae = Fn9813(m, q, 12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = c + 32
	e = base.I64_extend_i32_u(x)
	if 250 < v(e) {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	n = 1
b:
	aj = Fn28764(m, q, d, d+n-(c+32))
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn28764(m, q, ad, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = i(*B(p.Add(a, v(u(c))+76)))
	if an != 1 {
		goto p
	}
	y = 0
	*I(p.Add(a, v(u(c))+72)) = y
	*B(p.Add(a, v(u(c))+76)) = b(y)
	ao = *I(p.Add(a, v(u(c))+60))
	Fn9058(m, ao)
	a = m.M
p:
	m.G0 = c + 208
	return al
o:
	if !(65535 < v(e)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(e)
		ag = 252
		*B(p.Add(a, u(d))) = b(ag)
		n = 3
		goto b
	}
	if !(16777215 < v(e)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		ah = 253
		*B(p.Add(a, u(d))) = b(ah)
		aB = j(v(e) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(aB)
		aC = j(v(e) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aC)
		n = 4
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = e
	ai = 254
	*B(p.Add(a, u(d))) = b(ai)
	n = 9
	goto b
g:
	A = 0
	goto h
i:
	as = Fn9813(m, c+60, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	E = 128
	F = 0
	goto j
}
func Fn44342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, d, x, h, k, y, z, A, l, C, n, f, o, e, g, q i
	var D, E, c, F, G, H, K, L, N, O, P, Q, r, R, s, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, t i
	var af, ag, ah j
	_, _, _, _ = G, L, ab, ad
	w = m.G0
	d = w - 176
	m.G0 = d
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))))
	if x != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = *I(p.Add(a, v(u(l0))+188))
	if u(z) < u(h+i(u((32-base.I32_clz(y))&255*575)>>12)+1) {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+184))
	l = A + h
	C = m.G0
	n = C - 16
	f = i(*B(p.Add(a, u(k))))
	o = base.I32_clz(f)
	e = i(u((32-o)&255*575) >> 12)
	g = e + 1
	q = -1
	D = i(j(f<<(uint(g)%32)) | j(i(j(q<<(uint(e)%32))^j(q))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(D)
	if o != 24 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = j(v(base.I64_extend_i32_u(f)) >> 6)
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l+1, n+8, e)
c:
	E = *I(p.Add(a, v(u(l0))+192))
	*I(p.Add(a, v(u(l0))+192)) = g + E
	if g != 0 {
		goto b
	}
d:
	c = Fn43633(m, d, 273571, 244823, 46, 304192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = 1
	G = Fn8150(m, l0+8, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	O = i(*S(p.Add(a, v(u(l0))+167)))
	if -1 < O {
		goto f
	}
	P = *I(p.Add(a, v(u(l0))+156))
	Q = *I(p.Add(a, v(u(l0))+164))
	Fn9018(m, P, Q&2147483647)
	a = m.M
f:
	ag = *J(p.Add(a, v(u(c))+148))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+156)), 0, 8))) = ag
	r = 0
	*B(p.Add(a, v(u(c))+148)) = b(r)
	R = *I(p.Add(a, v(u(c))+160))
	*I(p.Add(a, v(u(l0))+168)) = R
	ah = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(l0))+176)) = ah
	s = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(c))) = s
	t = 164
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 4))) = T
	*B(p.Add(a, v(u(c))+159)) = b(r)
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+172)), 0, 1))) = b(U)
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 4))) = W
	*I(p.Add(a, v(u(c))+12)) = 9686584
	X = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(c))+8)) = X
	Y = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < Y {
		goto g
	}
	Z = *I(p.Add(a, v(u(c))+44))
	aa = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
g:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	ab = Fn8423(m, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn8075(m, c+64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = d + 176
	return l0
a:
	return 0
e:
	K = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	L = Fn43635(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn44874(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, F, x, G, d, e, f, y, H, g, z, b, h, k, l i
	var K, c, n, L, t, o, N, O, P, q, w, A, B, C, D, Q i
	var R, E, S, T i
	var U, V j
	if l1 == 0 {
		goto f
	}
	if 1073741824 <= u(l1) {
		goto g
	}
	r = l1 << 2
	s = Fn52206(m, r, 1040)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = s
	if x == 0 {
		d = s
		goto i
	}
	Fn9058(m, x)
	a = m.M
	G = *I(p.Add(a, u(l0)))
	d = G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	if r == 0 {
		goto j
	}
	base.MemoryFill(m, d, i(0), r)
j:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	y = base.I32_popcnt(l1)
	if 1 < u(y) {
		goto k
	}
	g = f & (l1 + -1)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d+g<<2)), 0, 4))) = l0 + 12
	z = *I(p.Add(a, u(e)))
	if z == 0 {
		goto b
	}
	b = z
	h = e
	k = g
l:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if 1 < u(y) {
		goto m
	}
	c = l & (l1 + -1)
d:
	if c != k {
		goto n
	}
	q = b
	w = k
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if A != 0 {
		b = A
		h = q
		k = w
		goto l
	}
b:
	return
h:
	E = Fn9036(m, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 9706628
	Fn9040(m, E, 9706744, 3542)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = Fn9036(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = 9706628
	Fn9040(m, D, 9706744, 3542)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = 0
	*I(p.Add(a, u(l0))) = C
	if B == C {
		goto o
	}
	Fn9058(m, B)
	a = m.M
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	goto b
a:
	return
k:
	if u(f) < u(l1) {
		g = f
		goto c
	}
	H = base.I32_rem_u_s(f, l1)
	g = H
	goto c
m:
	if u(l) < u(l1) {
		c = l
		goto d
	}
	K = base.I32_rem_u_s(l, l1)
	c = K
	goto d
n:
	n = d + c<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if L == 0 {
		*I(p.Add(a, u(n))) = h
		q = b
		w = c
		goto e
	}
	t = b
p:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if o == 0 {
		goto q
	}
	U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if U == V {
		t = o
		goto p
	}
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = o
	N = *I(p.Add(a, u(n)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, u(t))) = O
	P = *I(p.Add(a, u(n)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = b
	q = h
	w = k
	goto e
}
func Fn45739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, L, N, O, P, Q, d, R, S, r, T, V, W, e, X, Y i
	var Z, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, t, ak, h, w i
	var f, al, g, am, l, an, x, y, n, o, z, ao, A, ap, aq, ar i
	var as, at, au, av, aw, ax, ay, az i
	var aA, aB, C, q, aC, aD, D, aE, E, F, G, H, aF, K, aG, aH j
	var aI, aJ j
	_, _ = X, am
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1492, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4512, 4))) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	*I(p.Add(a, v(u(c))+v(k[17]))) = O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	Q = m.G0
	d = Q - 16
	m.G0 = d
c:
	R = Fn9091(m, d, 0)
	a = m.M
	if R != 0 {
		goto c
	}
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	aB = *J(p.Add(a, u(d)))
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4568, 8))) = C
	q = aA + aB*1000000
	*J(p.Add(a, v(u(c))+v(k[18]))) = q
	aC = *J(p.Add(a, v(u(c))+v(k[19])))
	aD = *J(p.Add(a, v(u(c))+v(k[20])))
	if aC|aD == C {
		goto d
	}
	D = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[21]))), 0, 8))) = D
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[20]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[22]))), 0, 8))) = aE
	H = D
e:
	S = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S+544)), 0, 4)))
	if r == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 2192, 8))) = H
f:
	m.G0 = d + 16
	T = *I(p.Add(a, v(u(c))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 76, 4))) = 0
	V = *I(p.Add(a, v(u(l1))+40))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	if aF != 0 {
		goto g
	}
	W = m.G0
	e = W - 16
	m.G0 = e
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = 0
	K = 1000000000
	X = Fn9115(m, 0, K, e+8)
	a = m.M
	aG = *J(p.Add(a, v(u(e))+8))
	aH = base.I64_div_u_s(aG, K)
	m.G0 = e + 16
	Y = *I(p.Add(a, v(u(l1))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = base.I64_extend32_s(aH)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 4))) = c
	Z = *I(p.Add(a, u(l1)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = ab + -33
	if 9 < u(s) {
		goto h
	}
	if i(1)<<(uint(s)%32)&515 != 0 {
		goto b
	}
h:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 14164, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	if ae != 0 {
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14972, 1))))
	ag = Fn44034(m, l1, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 56, 4)))
	t = m.T0[aj].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if t == 254 {
		goto i
	}
	h = t
j:
	if h == 0 {
		goto k
	}
	w = l1 + 68
	f = 0
l:
	al = *I(p.Add(a, v(u(l0))+v(k[23])))
	g = *I(p.Add(a, v(u(l0))+v(k[24])))
	am = base.B2i32(g < 0)
	if g < 0 {
		goto m
	}
	l = g
n:
	if l == 0 {
		goto o
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[25]))), 0, 4)))
	if g < 0 {
		goto p
	}
	x = l0 + 14916
q:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(w+f<<2)), 0, 4)))
	n = x
	o = 1
r:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if u(l) <= u(o) {
		goto s
	}
	if z != y {
		n = n + 4
		o = o + 1
		goto r
	}
s:
	if z == y {
		goto t
	}
o:
	Fn45722(m, l0+14908, w+f<<2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
t:
	A = f + 1
	if A != h {
		f = A
		goto l
	}
k:
	ap = 0
	*B(p.Add(a, v(u(l0))+v(k[26]))) = b(ap)
b:
	aI = *J(p.Add(a, v(u(l1))+56))
	*J(p.Add(a, v(u(l0))+v(k[27]))) = aI
	aq = *I(p.Add(a, v(u(l1))+40))
	aJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(aq)), 32, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16096, 8))) = aJ
	ar = *I(p.Add(a, v(u(l0))+v(k[28])))
	as = *I(p.Add(a, v(u(l0))+v(k[29])))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8560, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 144, 4)))
	if ar != au {
		goto u
	}
	av = *I(p.Add(a, v(u(l1))+36))
	*I(p.Add(a, v(u(l0))+v(k[28]))) = av
u:
	aw = *I(p.Add(a, u(l1)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return ay
d:
	E = 1000000
	F = base.I64_div_u_s(q, E)
	G = base.I64_extend32_s(F)
	*J(p.Add(a, v(u(c))+v(k[21]))) = G
	*J(p.Add(a, v(u(c))+v(k[22]))) = q - F*E
	H = G
	goto e
a:
	return 0
i:
	h = 1
	goto j
m:
	l = al
	goto n
p:
	x = an
	goto q
}
func Fn51198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, c, H, d, Z, J, l, aa, K, n, L, ab, ac, N, ad, g i
	var ae, O, P, af, o, ag, h, j, q, r, ah, Q, ai, s, aj, ak i
	var R, al, t, am, an, ao, w, ap, x, aq, ar, as, y, at, z, T i
	var au, A, e, k, C, f, U, D, E, F, V, W, X, av, aw, ax i
	var ay, G i
	_ = ae
	Y = m.G0
	c = Y - 48
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	J = c + 12
	*I(p.Add(a, v(u(c))+16)) = J
g:
	l = 11089750
	aa = Fn51155(m, l4, J, l2, l, l, l)
	a = m.M
	if aa != 0 {
		goto g
	}
	K = 12
	n = d + K
	L = c + K
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if ac < 0 {
		goto h
	}
	N = n
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ae = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	O = d
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	af = *I(p.Add(a, v(u(d))+4))
	if g < 0 {
		goto l
	}
	o = g
m:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = o
	j = P
	q = N
	r = O
n:
	if h == 0 {
		goto o
	}
	if j == ag {
		goto b
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if ah == Q {
		goto p
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ai != Q {
		goto b
	}
p:
	s = 1
	h = h + -1
	j = j + s
	q = q + s
	r = r + s
	goto n
c:
	m.G0 = c + 48
	return G
a:
	G = 0
	goto c
q:
	if base.B2i32(h == 0) == 0 {
		goto a
	}
	aj = Fn51199(m, c+16, d+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	if al == 0 {
		goto a
	}
r:
	t = 11089750
	am = Fn51155(m, l4, c+12, l2, t, t, t)
	a = m.M
	if am != 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = H
	an = Fn51157(m, R+16, c+12, l2, c+36, c+35)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	if an == 0 {
		goto a
	}
s:
	w = 11089750
	ap = Fn51155(m, l4, c+12, l2, w, w, w)
	a = m.M
	if ap != 0 {
		goto s
	}
	x = *I(p.Add(a, v(u(c))+12))
	aq = *I(p.Add(a, u(l2)))
	if x == aq {
		goto a
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ar != as {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = x + 1
t:
	y = 11089750
	at = Fn51155(m, l4, c+12, l2, y, y, y)
	a = m.M
	if at != 0 {
		goto t
	}
	z = *I(p.Add(a, v(u(c))+12))
	T = *I(p.Add(a, u(l2)))
	if z == T {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	A = au
	e = z
	k = 0
	C = z
e:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if f == 0 {
		goto f
	}
	if e == T {
		goto f
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(D+-65) < 26 {
		goto u
	}
	E = D
v:
	if U != E&255 {
		goto w
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if F != 0 {
		goto x
	}
	V = C
y:
	if F != 0 {
		goto z
	}
	W = k
A:
	A = f + 12
	e = e + 1
	k = W
	C = V
	goto e
h:
	N = ab
	goto i
j:
	O = ad
	goto k
l:
	o = af
	goto m
b:
	goto q
o:
	*I(p.Add(a, u(L))) = P + o
	goto b
d:
	return 0
f:
	if k == 0 {
		goto a
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 1))) = b(av)
	*I(p.Add(a, v(u(c))+12)) = C + 1
	aw = Fn51199(m, c+16, d+68)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	if aw != 0 {
		G = 0
		goto c
	}
	ay = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = ay
	G = 1
	goto c
w:
	if base.I32_extend8_s(E) < base.I32_extend8_s(U) {
		goto B
	}
	X = 16
C:
	A = f + X
	goto e
u:
	E = D | 32
	goto v
x:
	V = e
	goto y
z:
	W = F
	goto A
B:
	X = 8
	goto C
}
func Fn51628(m *base.Module) {
	a := m.M
	var t, b, w, x, y, z, A, B, C, g, D, h, E, F, d, G i
	var c, H, K, L, N, O, e, l, n, P, Q, o, f, q, r, R i
	var T, s, U, V i
	var W, X, Y, Z j
	_, _, _, _, _, _ = w, y, B, E, L, U
	t = m.G0
	b = t - 80
	m.G0 = b
	base.MemoryCopy(m, b+24, i(11105532), i(44))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = 11
	*I(p.Add(a, v(u(b))+72)) = b + 24
	W = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+16)) = W
	w = Fn46662(m, 18389856, b+16, b+71)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9255(m, 22174, 0, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18389872, 8))) = 0
	*I(p.Add(a, k[30])) = 18389872
	B = Fn9255(m, 22175, A, 1024)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = Fn11138(m, b+24, 263085)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		d = b + 24
		goto b
	}
	h = g + 12
	E = Fn11138(m, h, 362799)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		d = h
		goto b
	}
	*I(p.Add(a, v(u(b))+76)) = 2
	*I(p.Add(a, v(u(b))+72)) = g
	Y = *J(p.Add(a, v(u(b))+72))
	*J(p.Add(a, v(u(b))+8)) = Y
	L = Fn48750(m, 18389880, b+8, b+71)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	f = 24
d:
	q = b + 24 + f
	r = -1
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))))
	if r < R {
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	Fn9058(m, T)
	a = m.M
e:
	s = f + -12
	if s != 0 {
		f = s
		goto d
	}
	U = Fn9255(m, 22176, 0, 1024)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
b:
	G = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if b+24 == d {
		goto f
	}
	c = d + -12
g:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+11)), 0, 1))))
	if -1 < H {
		goto h
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, K)
	a = m.M
h:
	if c != b+24 {
		c = c + -12
		goto g
	}
f:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
c:
	O = i(m.ExcTag)
	Z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	e = 24
i:
	l = b + 24 + e
	n = -1
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l+n)), 0, 1))))
	if n < P {
		goto j
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 4)))
	Fn9058(m, Q)
	a = m.M
j:
	o = e + -12
	if o != 0 {
		e = o
		goto i
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(Z)
		m.ExcPending = 1
	}
	goto a
}
func Fn52844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var E, b, l, F, n, o, q, G, H, e, d, r, f, s, t, w i
	var K, x, g, L, N, O, P, Q, R, T, h, y, U, V, W, X i
	var Y, Z, aa, ab, ac, ad, c, z, A, ae, C, D, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq i
	var ar, as, at, au j
	_, _, _, _ = V, ae, af, am
	E = m.G0
	b = E - 8240
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11200428
	l = Fn15420(m, l0+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4))) = 3
	*I(p.Add(a, v(u(l0))+144)) = l1
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17708184, 4)))
	if o == n {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if G == 0 {
		goto b
	}
	H = Fn11504(m, q, l1)
	a = m.M
	g = H
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4))) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = ar
	*I(p.Add(a, u(b))) = L
	R = Fn9423(m, b+48, 8192, g, b)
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
	h = 0
	c = h
	z = h
	A = h
f:
	ae = base.B2i32(base.I32_extend8_s(c) < 0)
	if base.I32_extend8_s(c) < 0 {
		goto g
	}
	C = b + 32
h:
	if base.I32_extend8_s(c) < 0 {
		goto i
	}
	D = c & 255
j:
	af = Fn9639(m, l, C, D)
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
	e = n
	d = -40
m:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if l1 < f {
		goto n
	}
	if l1 < r+f {
		goto o
	}
n:
	s = d + 4
	if s != 0 {
		e = r + e
		d = s
		goto m
	}
	g = 0
	goto c
o:
	t = 0
	w = e + l1 - f
	if w < t {
		x = t
		goto p
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(w*24+i(k[31]))), 0, 4)))
	x = K
p:
	g = x
	goto c
d:
	al = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn15421(m, l)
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
	y = b + 48
	U = Fn9478(m, y)
	a = m.M
	V = Fn7953(m, b+32, y, U)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		ab = *I(p.Add(a, v(u(b))+36))
		ac = *I(p.Add(a, v(u(b))+32))
		ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
		c = ad
		z = ab
		A = ac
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
	C = A
	goto h
i:
	D = z
	goto j
}
func Fn52955(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, b, N, O, P, Q, q, R, S, r, c, T, W, s, X, Y i
	var Z, aa, ab, t, ac, e, ad, ae, af, ag, ah, ai, aj, l, ak, f i
	var al, am, an, ao, ap, aq i
	var ar, g, n, w, d, x, y, h, z, A, C, D, E, o, as, F j
	var G, H, K, at, au j
	_, _, _, _ = ac, ai, ap, au
	L = m.G0
	b = L - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 182
	*I(p.Add(a, v(u(b))+32)) = 501622
	ar = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+24)) = ar
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, N, b+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = Fn52870(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, k[32]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 40, 4)))
	Fn52871(m, b+40, q+16, b+63)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	w = 0
	d = 32
	x = j(v(g) >> (uint(d) % 64))
	y = j(v(n) >> (uint(d) % 64))
	h = 4294967295
	z = g & h
	A = n & h
	C = z * A
	D = j(v(C)>>(uint(d)%64)) + z*y
	E = D&h + x*A
	*J(p.Add(a, v(u(b))+8)) = w*n + w*g + x*y + j(v(D)>>(uint(d)%64)) + j(v(E)>>(uint(d)%64))
	*J(p.Add(a, u(b))) = E<<(uint(d)%64) | C&h
	S = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	o = *J(p.Add(a, v(u(b))+40))
	as = *J(p.Add(a, v(u(b))+8))
	F = g - o*as
	if v(F) < v(o) {
		goto d
	}
	G = o
e:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(S+base.I32_wrap_i64(F-G)<<2)), 0, 4)))
	if r == 0 {
		l = 0
		goto b
	}
	c = r
f:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	W = Fn9471(m, T, l0)
	a = m.M
	if W == 0 {
		goto g
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if s != 0 {
		c = s
		goto f
	}
	l = 0
b:
	ak = 0
	f = *I(p.Add(a, k[32]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(ak))
	al = base.AtomicLoad32_8u(m, f, i(28))
	if al != 1 {
		goto h
	}
	am = 0
	base.AtomicStore32_8(m, f, i(28), am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = aq + 1
h:
	m.G0 = b + 64
	return l
a:
	return 0
d:
	G = 0
	goto e
g:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 62, 1))))
	if X&16 == 0 {
		goto i
	}
	Fn53909(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
i:
	Fn52872(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427020, 1))))
	if ab&16 == aa {
		goto c
	}
	t = 0
	ac = 18427480
	H = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, t, i(18427480), 8)))))
	K = H + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, t, i(18427480), 8))), v(K))
	at = *J(p.Add(a, base.MemoryEA(m, 0, 18427488, 8)))
	if H < at {
		goto c
	}
	*J(p.Add(a, k[34])) = K
c:
	au = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, c, i(336), 8))), base.Ui64(j(1))))
	e = *I(p.Add(a, u(c)))
	ad = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(ad))
	ae = base.AtomicLoad32_8u(m, e, i(28))
	if ae != 1 {
		goto j
	}
	af = 0
	base.AtomicStore32_8(m, e, i(28), af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = aj + 1
j:
	l = c
	goto b
}
func Fn53474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, W, l, r, X, B, Y, n, Z, s, t, C, D, aa, E, F i
	var G, H, J, w, ab, ac, o, K, e, b, f, L, ad, q, ae, N i
	var O, h, j, af, x, ag, P, c, ah, d, g, Q, ai, y, R, aj i
	var ak, S, T, al, z, V, am, an, ao, ap, aq, ar, as, at, au i
	_ = as
	A = 0
	W = m.G0
	l = W - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = A
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = A
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto f
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(X+l0&3<<2)), 256, 4)))
	Fn53366(m, B, 5971)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = B
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l0
	K = o + 4
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if b == e {
		c = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4)))
	L = base.I32_popcnt(b)
	if 1 < u(L) {
		goto h
	}
	q = (b + -1) & f
c:
	ae = *I(p.Add(a, u(K)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ae+q<<2)), 0, 4)))
	if N == 0 {
		c = e
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if O == 0 {
		c = e
		goto b
	}
	h = O
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if f == j {
		goto j
	}
	if 1 < u(L) {
		goto k
	}
	x = j & (b + -1)
d:
	if x != q {
		c = e
		goto b
	}
l:
	P = *I(p.Add(a, u(h)))
	if P != 0 {
		h = P
		goto i
	}
	c = e
b:
	if c != 0 {
		goto m
	}
	d = 0
	g = o
e:
	if d == 0 {
		goto n
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	ai = Fn9478(m, Q)
	a = m.M
	y = ai + 1
	R = Fn9055(m, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	base.MemoryCopy(m, R, Q, y)
o:
	*I(p.Add(a, u(l1))) = R
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 4)))
	S = *I(p.Add(a, v(u(d))+76))
	if ak-S != 96 {
		goto p
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	al = Fn9478(m, T)
	a = m.M
	z = al + 1
	V = Fn9055(m, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if z == 0 {
		goto q
	}
	base.MemoryCopy(m, V, T, z)
q:
	*I(p.Add(a, u(l2))) = V
n:
	an = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(88), 4))), u(an))
	ao = base.AtomicLoad32_8u(m, g, i(116))
	if ao != 1 {
		goto r
	}
	ap = 0
	base.AtomicStore32_8(m, g, i(116), ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 92, 4)))
	Fn57688(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 0
	at = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[33])) = at + 1
r:
	m.G0 = l + 16
	return base.B2i32(d != 0)
f:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if n != 0 {
		goto s
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	J = Z + l0&63<<2
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	Fn53366(m, w, 5971)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l0 != 0 {
		o = w
		goto g
	}
	ac = *I(p.Add(a, k[35]))
	d = ac
	g = w
	goto e
a:
	return 0
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	t = *I(p.Add(a, u(n)))
	if s != t {
		goto u
	}
	E = 0
v:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	G = 2
	if E != 0 {
		goto w
	}
	H = F + l0&63<<(uint(G)%32)
x:
	J = H
	goto t
u:
	C = Fn9494(m, t, l0, (s-t)>>2)
	a = m.M
	if C != 0 {
		goto y
	}
	D = s
z:
	aa = *I(p.Add(a, v(u(n))+4))
	E = base.B2i32(D != aa)
	goto v
y:
	D = C
	goto z
w:
	H = F + l0&3<<(uint(G)%32) + 256
	goto x
m:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = ah
	g = o
	goto e
h:
	if u(f) < u(b) {
		q = f
		goto c
	}
	ad = base.I32_rem_u_s(f, b)
	q = ad
	goto c
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if ag != f {
		goto l
	}
	c = h
	goto b
k:
	if u(j) < u(b) {
		x = j
		goto d
	}
	af = base.I32_rem_u_s(j, b)
	x = af
	goto d
p:
	Fn58989(m, 1076812, 512239, 5978)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, c, h, l, e, d, F, G, H, K, L, N, O, n, P, Q i
	var R, S, f, T, o, U, q, V, W, g, X, r, Y, Z, aa, ab i
	var ac i
	var s, b, t, w, x, y, z, A, C, D, ad, ae j
	_, _ = H, Q
	E = m.G0
	c = E - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if h&16384 != 0 {
		goto e
	}
	l = 17855
f:
	if h&4096 != 0 {
		goto g
	}
	e = l
h:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	if l1 != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(l2))+20))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = Fn57721(m, l0, l4, G&1, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn57541(m, d+64, l3, 2, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = i(*B(p.Add(a, v(u(l2))+33)))
	if N&16 == 0 {
		goto b
	}
	O = *I(p.Add(a, v(u(l0))+184))
	n = O + 26
	if l4 == 0 {
		goto j
	}
	Fn57542(m, n, 0, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	ad = *J(p.Add(a, u(l2)))
	Fn57542(m, d+66, ad, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	if l3 != 0 {
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18406536, 4)))
	ae = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ae
	ab = *I(p.Add(a, v(u(l2))+24))
	*I(p.Add(a, u(c))) = ab
	Fn53766(m, aa, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
k:
	m.G0 = c + 16
	return
e:
	l = 17853
	goto f
g:
	e = 17854
	goto h
j:
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = 0
	goto b
i:
	Q = Fn57722(m, l0, l2, l3, 0, l4, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	T = i(*B(p.Add(a, v(u(l2))+33)))
	if T&16 == S {
		g = f
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+184))
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 26, 8))) = s
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = o + 26
	*J(p.Add(a, base.MemoryEA(m, v(u(U+(f+-1)&q)), 0, 8))) = s
	if l4 == 0 {
		g = f
		goto d
	}
	Fn57774(m, q, 8, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, k[36]))
	g = W
d:
	b = *J(p.Add(a, u(l2)))
	t = 56
	w = 65280
	x = 40
	y = 16711680
	z = 24
	A = 4278190080
	C = 8
	D = b<<(uint(t)%64) | b&w<<(uint(x)%64) | (b&y<<(uint(z)%64) | b&A<<(uint(C)%64)) | (j(v(b)>>(uint(C)%64))&A | j(v(b)>>(uint(z)%64))&y | (j(v(b)>>(uint(x)%64))&w | j(v(b)>>(uint(t)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 66, 8))) = D
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = d + 66
	*J(p.Add(a, base.MemoryEA(m, v(u(X+(g+-1)&r)), 0, 8))) = D
	if l4 == 0 {
		goto c
	}
	Fn57774(m, r, 8, l4)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto c
	}
a:
	return
}
func Fn54528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, B, k, C, l, D, n, Z, aa, o, q, b, E, F, G i
	var K, e, ab, r, ac, s, L, ad, N, O, f, ae, af, t, w, ag i
	var ah, x, P, ai, Q, R, S, T, y, V, z, aj, A, W, X, ak i
	var al, am, g, Y i
	var an, ao, ap, aq, ar j
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 2))))
	d = i(*H(p.Add(a, v(u(l0))+2)))
	B = (c + d) * 20
	k = B + 28
	C = (B + 35) & 8388600
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	an = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(C)+base.I64_extend_i32_u(D)) <= v(an) {
		o = l
		q = D
		goto a
	}
	n = Fn59052(m, l1, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if n != 0 {
		goto d
	}
	b = 0
e:
	if k == 0 {
		goto f
	}
	base.MemoryFill(m, b, i(0), k)
f:
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 2))) = h(c)
	*H(p.Add(a, v(u(b))+2)) = h(d)
	E = 0
	*H(p.Add(a, u(b))) = h(E)
	F = b + 28
	*I(p.Add(a, v(u(b))+8)) = F
	*H(p.Add(a, v(u(b))+4)) = h(d)
	G = d * 20
	if c != 0 {
		goto g
	}
	K = E
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = K
	if d == 0 {
		goto i
	}
	e = 0
j:
	ab = *I(p.Add(a, v(u(b))+8))
	r = ab + e
	ac = *I(p.Add(a, v(u(l0))+8))
	s = ac + e
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = ao
	L = 16
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(s+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+L)), 0, 4))) = ad
	N = 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(s+N)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+N)), 0, 8))) = ap
	O = e + 20
	if G != O {
		e = O
		goto j
	}
i:
	if c == 0 {
		goto k
	}
	f = 0
l:
	ae = *I(p.Add(a, v(u(b))+8))
	af = i(*H(p.Add(a, v(u(b))+2)))
	t = 20
	w = ae + af*t + f
	ag = *I(p.Add(a, v(u(l0))+8))
	ah = i(*H(p.Add(a, v(u(l0))+2)))
	x = ag + ah*t + f
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = aq
	P = 16
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(x+P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(w+P)), 0, 4))) = ai
	Q = 8
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(x+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+Q)), 0, 8))) = ar
	R = f + t
	if c*20 != R {
		f = R
		goto l
	}
k:
	S = i(*H(p.Add(a, v(u(l0))+2)))
	if S == 0 {
		goto m
	}
	T = 0
	y = T
	V = T
	z = S
n:
	aj = *I(p.Add(a, v(u(b))+8))
	A = aj + y
	W = *I(p.Add(a, base.MemoryEA(m, v(u(A+8)), 0, 4)))
	if W == -1 {
		g = z
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if X == 0 {
		g = z
		goto c
	}
	ak = Fn59051(m, l1, X, W)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*I(p.Add(a, u(A))) = ak
	am = i(*H(p.Add(a, v(u(l0))+2)))
	g = am
c:
	Y = V + 1
	if u(Y) < u(g&65535) {
		y = y + 20
		V = Y
		z = g
		goto n
	}
m:
	return b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = q + C
	b = o + q
	goto e
d:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	o = n
	q = aa
	goto a
b:
	return 0
g:
	K = F + G
	goto h
}
func Fn54567(m *base.Module, l0 int32, l1 int32) {
	var c u
	a := m.M
	var C, b, e, D, f, E, F, j, g, l, q, G, H, J, K, r i
	var L, s, n, N, O, P, t, w, Q, R, S, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, x, ae, af, h, ag, d, ah, ai, o, y, z i
	var A, aj, B, ak, al, am i
	_, _ = W, ak
	C = m.G0
	b = C - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
f:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18407752, 4)))
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(204), 4)))))
	f = D
d:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 68, 4)))
	j = E + F&f<<3
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4)))))
	l = f + 1
	if g != l {
		goto g
	}
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(204), 4))), base.Ui32(f), base.Ui32(g)))
	if q == f {
		goto h
	}
	f = q
	goto d
i:
	s = *I(p.Add(a, v(u(b))+4))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = n
	*I(p.Add(a, v(u(b))+8)) = n
	if l1 == n {
		goto j
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = l1 + 4
	w = (N + 511) & -512
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn54546(m, s, w, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if 4294967293 < u(S+-6) {
		goto l
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	W = Fn57595(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto m
	}
l:
	Z = Fn54566(m, l0, 1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z != 10 {
		goto n
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn53490(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
a:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, k[37]))
o:
	c++
	if c&8191 == 0 {
		base.SpinRelax()
	}
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(136), 4)))))
	d = ag
p:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 64, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	o = ah + ai&d<<3
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	if y != d {
		goto q
	}
	z = d + 1
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(136), 4))), base.Ui32(d), base.Ui32(z)))
	if A == d {
		goto r
	}
	d = A
	goto p
s:
	if g == l {
		goto i
	}
	r = Fn9143(m)
	a = m.M
	if r != 0 {
		goto t
	}
u:
	goto f
e:
	goto s
h:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4))) = H
	J = *I(p.Add(a, v(u(e))+68))
	K = J + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, j, i(0), 4))), u(K))
	goto e
g:
	if g < l {
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(204), 4)))))
	f = G
	goto d
t:
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = r
	goto u
j:
	Fn54556(m, l0, b+8, b+12)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		P = *I(p.Add(a, v(u(b))+8))
		t = b + 12
		w = P
		goto k
	}
b:
	return
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = b + 16
	return
c:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l1 == 0 {
		goto a
	}
	ad = 0
	base.AtomicStore32_8(m, l1, i(72), ad)
	x = *I(p.Add(a, k[38]))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if u(l1) < u(ae) {
		goto w
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if u(l1) <= u(af+-76) {
		goto a
	}
w:
	Fn9058(m, l1)
	a = m.M
	goto a
r:
	aj = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aj
	B = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(z))
	ak = Fn53765(m, l0, 1, B, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto v
q:
	if d <= y {
		goto o
	}
	goto a
	goto a
}
func Fn54761(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var q, b, r, s, t, w, h, k, x, c, e, y, l, z, A, B i
	var C, D, n, E, f, F, G, H, K, d, L, g, N, O, o, P i
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af j
	_, _, _, _, _, _ = H, N, R, T, W, Y
	q = m.G0
	b = q - 896
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18408164, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 848, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 852, 4))) = l0
	*I(p.Add(a, v(u(b))+828)) = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	ae = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(b))+832)) = ae
	if l1 != 0 {
		h = l1
		goto c
	}
	w = *I(p.Add(a, v(u(l0))+20))
	h = w
c:
	*I(p.Add(a, v(u(b))+824)) = h
	if l3 != 0 {
		c = l3
		goto d
	}
	k = Fn58867(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 216, 4))) = 459411
	c = k
d:
	e = Fn57816(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*J(p.Add(a, u(b))) = l2 + 1
	l = b + 864
	z = Fn9423(m, l, 32, 47650, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn57823(m, e, 457196, l, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn54699(m, b+824, b+160, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn57829(m, e, 1, 404565, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = Fn54700(m, b+824, e, 1026351)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = Fn54701(m, c, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn57887(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if l3 != 0 {
		goto e
	}
	if f != 10 {
		goto f
	}
	H = Fn54703(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 288, 8))) = l2
g:
	*I(p.Add(a, v(u(b))+8)) = c
	Fn58874(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn58876(m, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	m.G0 = b + 896
	return f
a:
	return 0
f:
	d = Fn52838(m, b+8, 1, 12297)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	g = d + 4
	N = Fn9639(m, g, 1476967, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	o = Fn59013(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = Fn9478(m, o)
	a = m.M
	R = Fn9639(m, g, o, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = Fn9639(m, g, 1311477, 29)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	Y = Fn59015(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn58913(m, c, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn58777(m, c, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto g
b:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn59015(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn54796(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, c, r, e, s, t, w, x, f, y, l, z, g, A, B i
	var h, C, D, E, F, G, H, d, J, k, K, L, n, N, O, P i
	var Q, R, S, T, U, V, W, X, Y, Z, o, aa, ab, ac, ad, ae i
	var af, ag i
	var ah, ai j
	_, _, _, _, _, _, _, _, _ = D, G, K, P, R, U, W, Y, ab
	q = m.G0
	b = q - 832
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 828, 4))) = 0
	c = Fn58867(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 75616
	e = Fn57816(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn57828(m, e, 498966, 23262, b+828)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn54699(m, l0, b+160, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn57829(m, e, 1, 404565, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = Fn54700(m, l0, e, 1022702)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = Fn54701(m, c, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 10 {
		goto c
	}
	g = l
d:
	Fn58913(m, c, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn58777(m, c, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 35 {
		goto e
	}
	h = Fn52838(m, b+8, 2, 12303)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	D = Fn9639(m, b+12, 1504923, 46)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
	Y = Fn59015(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 4))) = 10
	o = Fn54701(m, c, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o != 10 {
		g = o
		goto d
	}
c:
	ab = Fn54703(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
g:
	Fn57887(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = c
	Fn58874(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn58876(m, b+8)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		ag = *I(p.Add(a, v(u(b))+828))
		m.G0 = b + 832
		return ag
	}
a:
	return 0
e:
	d = Fn52838(m, b+8, 1, 12304)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11150416
	k = d + 4
	K = Fn9639(m, k, 1476967, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	n = Fn59013(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn9478(m, n)
	a = m.M
	P = Fn9639(m, k, n, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = Fn9639(m, k, 1288939, 26)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	W = Fn59015(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
f:
	F = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn59015(m, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
b:
	T = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn59015(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
}
func Fn55025(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, z, f, c, g, A, r, s, C, D, E, F, G, H, k, K i
	var l, t, L, w, n, x i
	var d, o, y, h, q, N j
	e = 0
	z = m.G0
	f = z - 16
	m.G0 = f
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 8))) = d
	*I(p.Add(a, v(u(l0))+32)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(e)
	*I(p.Add(a, v(u(l0))+112)) = e
	o = 9223372036854775807
	*J(p.Add(a, v(u(l0))+80)) = o
	*J(p.Add(a, v(u(l0))+72)) = o
	*J(p.Add(a, v(u(l0))+64)) = o
	*J(p.Add(a, v(u(l0))+88)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4))) = e
	*J(p.Add(a, v(u(l0))+192)) = d
	*I(p.Add(a, v(u(l0))+184)) = e
	*J(p.Add(a, v(u(l0))+176)) = d
	*I(p.Add(a, v(u(l0))+168)) = e
	*J(p.Add(a, v(u(l0))+160)) = d
	c = l0 + 36
	*I(p.Add(a, v(u(l0))+40)) = c
	*I(p.Add(a, v(u(l0))+36)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+101)), 0, 8))) = d
	base.MemoryFill(m, l0+120, i(0), i(36))
	y = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+216)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = y
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = g
	*I(p.Add(a, v(u(l0))+232)) = g
	h = 0
	*J(p.Add(a, v(u(l0))+224)) = h
	*B(p.Add(a, v(u(l0))+28)) = b(g)
	*I(p.Add(a, v(u(l0))+24)) = g
	*J(p.Add(a, u(l0))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+13)), 0, 8))) = h
	Fn53123(m, l0, 48, 515876, 1567)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = 0
	*B(p.Add(a, v(u(l0))+116)) = b(r)
	*I(p.Add(a, v(u(l0))+112)) = r
	s = l0 + 88
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+101)), 0, 8))) = q
	Fn53123(m, s, 49, 515876, 1568)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18516948, 4)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 15, 1))) = b(E)
	F = Fn55026(m, D, f+15)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = F
		m.G0 = f + 16
		return l0
	}
a:
	H = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if k == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = k
	Fn9058(m, k)
	a = m.M
c:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if K == 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+8)) = 0
	l = *I(p.Add(a, v(u(c))+4))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	L = *I(p.Add(a, u(c)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = t
	if l == c {
		goto b
	}
	n = l
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn9058(m, n)
	a = m.M
	if x != c {
		n = x
		goto d
	}
b:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	return 0
}
func Fn55256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var B, b, n, o, g, C, h, D, E, F, q, G, H, K, r, f i
	var L, N, c, e, d, s, O, P, t, w, Q, x, R, S, T, U i
	var V, k, l, y, W, z, A i
	var X, Y, Z, aa j
	B = m.G0
	b = B - 32
	m.G0 = b
	if u(l3) <= u(l2) {
		goto d
	}
	if l2 != l3+-2 {
		goto e
	}
	n = 2
	o = l2 << (uint(n) % 32)
	g = l0 + o
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = l0 + l3<<(uint(n)%32) + -4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = Fn55258(m, l4, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 1 {
		goto b
	}
	q = l1 + o
	G = *I(p.Add(a, u(g)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = G
	H = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(g))) = H
	K = *I(p.Add(a, u(q)))
	*I(p.Add(a, u(h))) = K
b:
	m.G0 = b + 32
	return
f:
	z = (l3 - l2) << 2
	if z == 0 {
		goto b
	}
	A = l2 << 2
	base.MemoryCopy(m, l0+A, l1+A, z)
	goto b
d:
	Fn58989(m, 334055, 509135, 46)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l2 == l3+-1 {
		goto b
	}
	r = l4 + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = Y
	f = i(u(l3+l2) >> 1)
	Fn55256(m, l0, l1, l2, f, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Z = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = Z
	aa = *J(p.Add(a, u(l4)))
	*J(p.Add(a, u(b))) = aa
	Fn55256(m, l0, l1, f, l3, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = l2
	e = l1 + l2<<2
	d = f
	s = l2
g:
	if u(c) < u(f) {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+d<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = O
	k = c
	l = d + 1
c:
	y = s + 1
	if l3 == y {
		goto f
	}
	c = k
	e = e + 4
	d = l
	s = y
	goto g
a:
	return
h:
	if u(d) < u(l3) {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = P
j:
	k = c + 1
	l = d
	goto c
i:
	t = 2
	w = l0 + c<<(uint(t)%32)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	x = l0 + d<<(uint(t)%32)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = Fn55258(m, l4, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if !(S < 1) {
		U = *I(p.Add(a, u(x)))
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = U
		k = c
		l = d + 1
		goto c
	}
	V = *I(p.Add(a, u(w)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = V
	goto j
}
func Fn55527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, l, g, h, k, n, o, H, q, b, c, d, r, s, t, w i
	var x, y i
	var e, z, A, B, C, D, E, F, f j
	G = 0
	if u(l2) < 52 {
		y = G
	} else {
		if u(l2) < 12 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
			g = 24
			h = 65280
			k = 8
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l<<(uint(g)%32) | l&h<<(uint(k)%32) | (i(u(l)>>(uint(k)%32))&h | i(u(l)>>(uint(g)%32)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n<<(uint(g)%32) | n&h<<(uint(k)%32) | (i(u(n)>>(uint(k)%32))&h | i(u(n)>>(uint(g)%32)))
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = o<<(uint(g)%32) | o&h<<(uint(k)%32) | (i(u(o)>>(uint(k)%32))&h | i(u(o)>>(uint(g)%32)))
		}
		if base.B2i32(11 < u(l2)) == 0 {
			y = G
		} else {
			H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
			if H != 5 {
				y = G
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
				b = 24
				c = 65280
				d = 8
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = q<<(uint(b)%32) | q&c<<(uint(d)%32) | (i(u(q)>>(uint(d)%32))&c | i(u(q)>>(uint(b)%32)))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = r<<(uint(b)%32) | r&c<<(uint(d)%32) | (i(u(r)>>(uint(d)%32))&c | i(u(r)>>(uint(b)%32)))
				s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = s<<(uint(b)%32) | s&c<<(uint(d)%32) | (i(u(s)>>(uint(d)%32))&c | i(u(s)>>(uint(b)%32)))
				t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = t<<(uint(b)%32) | t&c<<(uint(d)%32) | (i(u(t)>>(uint(d)%32))&c | i(u(t)>>(uint(b)%32)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = w<<(uint(b)%32) | w&c<<(uint(d)%32) | (i(u(w)>>(uint(d)%32))&c | i(u(w)>>(uint(b)%32)))
				x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = x<<(uint(b)%32) | x&c<<(uint(d)%32) | (i(u(x)>>(uint(d)%32))&c | i(u(x)>>(uint(b)%32)))
				e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 8)))
				z = 56
				A = 65280
				B = 40
				C = 16711680
				D = 24
				E = 4278190080
				F = 8
				*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = e<<(uint(z)%64) | e&A<<(uint(B)%64) | (e&C<<(uint(D)%64) | e&E<<(uint(F)%64)) | (j(v(e)>>(uint(F)%64))&E | j(v(e)>>(uint(D)%64))&C | (j(v(e)>>(uint(B)%64))&A | j(v(e)>>(uint(z)%64))))
				f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 8)))
				*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = f<<(uint(z)%64) | f&A<<(uint(B)%64) | (f&C<<(uint(D)%64) | f&E<<(uint(F)%64)) | (j(v(f)>>(uint(F)%64))&E | j(v(f)>>(uint(D)%64))&C | (j(v(f)>>(uint(B)%64))&A | j(v(f)>>(uint(z)%64))))
				y = 1
			}
		}
	}
	return y
}
func Fn55919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, h, c, L, t, k, N, O, P, l, w, x, Q, R, n, o i
	var f, y, z, e, S, A, T, q, C, V, D, r, E, W, X, d i
	var Y, F, Z, aa, ab, ac, ad, ae, G, af, ag, ah, g, ai i
	var H, aj, K j
	_ = ag
	s = 0
	h = 13
	c = Fn59055(m, s, 96, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		g = h
		goto b
	}
	t = c + 16
	H = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = H
	k = c + 24
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = N
	*I(p.Add(a, u(t))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = c
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4)))))
	P = O + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, k, i(0), 4))), u(P))
	l = *I(p.Add(a, v(u(c))+20))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	aj = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(w)+48) <= v(aj) {
		n = w
		o = l
		goto c
	}
	x = Fn59052(m, c, 48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	n = R
	o = x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = n + 48
	f = o + n
	y = f + 4
	base.MemoryFill(m, y, i(0), i(44))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = c
	z = 0
	e = Fn59055(m, z, 64, z)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 0
	A = *I(p.Add(a, v(u(c))+20))
	Fn59059(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if A == 0 {
		g = h
		goto b
	}
	q = A
e:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, c, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 0 {
		q = C
		goto e
	}
	g = h
b:
	return g
f:
	Fn58989(m, 205146, 512983, 747)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	D = e + 16
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = K
	r = e + 24
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = E
	*I(p.Add(a, u(D))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = e
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4)))))
	X = W + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), u(X))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = e
	d = Fn58086(m, l1, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = d
	F = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4))) = 5
	*I(p.Add(a, v(u(d))+4)) = l1
	*I(p.Add(a, v(u(d))+8)) = l2
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 236, 1))))
	aa = Z | F
	*B(p.Add(a, v(u(d))+236)) = b(aa)
	if l2 == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 280, 4)))
	*I(p.Add(a, v(u(l3))+280)) = ab + 1
	ac = Fn54278(m, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, v(u(d))+16))
	if ac != 0 {
		goto h
	}
	G = 0
i:
	*I(p.Add(a, v(u(d))+16)) = ae&-5 | G
	af = *I(p.Add(a, v(u(d))+12))
	ag = Fn58901(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	g = 10
	goto b
h:
	G = 4
	goto i
}
func Fn56175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, d, C, g, D, h, aa, ab, k, l, b, ac, E, F, c, G i
	var ad, ae, H, J, af, n, o, e, q, ag, ah, r, ai, K, L, N i
	var O, aj, s, ak, t, w, x, P, y, al, Q, R, f, S, am, T i
	var z, A, V, an, W, X, Y, ao i
	var ap j
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	d = Z << 2 & 4092
	C = (d + 7) & 8184
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	ap = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(C)+base.I64_extend_i32_u(D)) <= v(ap) {
		k = g
		l = D
		goto b
	}
	h = Fn59052(m, l3, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	b = 0
f:
	if d == 0 {
		goto g
	}
	base.MemoryFill(m, b, i(0), d)
g:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 112, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if F == 0 {
		goto h
	}
	c = F
	G = E
i:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if ad == 0 {
		goto j
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 1))))
	if ae != 1 {
		goto a
	}
j:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if J == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(c))+72))
	n = 0
	o = H + 4
	e = J
	q = b
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 132, 4)))
	if ag == 0 {
		r = n
		goto l
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 136, 1))))
	r = n + (ah ^ 1)
l:
	if af != e {
		goto m
	}
	ai = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(q-r<<2)), 0, 4))) = ai
a:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	if O != 0 {
		c = O
		G = N
		goto i
	}
h:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 364, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	t = i(u(ak)>>20) & 1023
	w = s - t
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	if x != 0 {
		goto n
	}
	f = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+w<<2)), 0, 4))) = f
	S = w + 1
	am = *I(p.Add(a, v(u(l2))+52))
	if u(am&1023) <= u(S) {
		goto o
	}
	T = 2
	z = s<<(uint(T)%32) - t<<(uint(T)%32) + b + 4
	A = f
	V = S
p:
	an = Fn9478(m, A)
	a = m.M
	W = 1
	X = A + an + W
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = X
	Y = V + W
	ao = *I(p.Add(a, v(u(l2))+52))
	if u(Y) < u(ao&1023) {
		z = z + 4
		A = X
		V = Y
		goto p
	}
o:
	return b
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4))) = l + C
	b = k + l
	goto f
e:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	k = h
	l = ab
	goto b
d:
	return 0
m:
	K = 4
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if L != 0 {
		n = r
		o = o + K
		e = L
		q = q + K
		goto k
	}
	goto a
n:
	if s == t {
		f = x
		goto c
	}
	P = w
	y = x
q:
	al = Fn9478(m, y)
	a = m.M
	Q = y + al + 1
	R = P + -1
	if R != 0 {
		P = R
		y = Q
		goto q
	}
	f = Q
	goto c
}
func Fn56283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, B, C, ap, aq, D, ar, as, at, E, au, av, h, aw, ax, ay i
	var F, az, aA, aB, G, aC, aD, j, aE, aF, k, aG, H, aH, l, aI i
	var J, aJ, b, aK, c, K, L, N, n, O, aL, aM, P, Q, aN, aO i
	var R, aP, aQ, aR, T, aS, aT, o, aU, aV, aW, U, aX, aY, aZ, V i
	var a0, a1, q, a2, a3, r, a4, W, a5, s, a6, X, a7, d, a8, e i
	var Y, Z, aa, t, ab, a9, ba, ac, ad, bb, bc, ae, bd, be, bf, af i
	var bg, bh, w, bi, bj, bk, ag, bl, bm, bn, ah, bo, bp, x, bq, br i
	var y, bs, ai, bt, z, bu, aj, bv, f, bw, g, ak, al, am, A, an i
	var bx, by i
	_, _, _, _, _, _ = aG, aI, a4, a6, bs, bu
	Fn56285(m, l0, l1, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	D = m.T0[aq].(func(*base.Module, i) i)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+-48)), 0, 4)))
	E = D + at
	au = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 20, 4)))
	h = m.T0[av].(func(*base.Module, i) i)(m, E)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 20, 4)))
	F = m.T0[ay].(func(*base.Module, i) i)(m, B)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+-48)), 0, 4)))
	G = F + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	j = m.T0[aD].(func(*base.Module, i) i)(m, G)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	aG = base.B2i32(k < 0)
	if k < 0 {
		goto f
	}
	H = h
g:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 11, 1))))
	aI = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	J = j
i:
	aJ = *I(p.Add(a, v(u(j))+4))
	if l < 0 {
		goto j
	}
	b = l
k:
	aK = *I(p.Add(a, v(u(h))+4))
	if k < 0 {
		goto l
	}
	c = k
m:
	if u(b) < u(c) {
		goto n
	}
	K = c
o:
	L = Fn9463(m, H, J, K)
	a = m.M
	if L != 0 {
		n = L
		goto c
	}
	if c == b {
		n = 0
		goto c
	}
	if u(c) < u(b) {
		goto p
	}
	N = 1
q:
	n = N
c:
	O = 0
	if -1 < base.I32_extend8_s(base.B2i32(O < n)-base.B2i32(n < O)) {
		goto b
	}
	aL = *I(p.Add(a, u(l2)))
	aM = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = aM
	*I(p.Add(a, u(l3))) = aL
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Q = *I(p.Add(a, u(l2)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	R = m.T0[aO].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ+-48)), 0, 4)))
	T = R + aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 20, 4)))
	o = m.T0[aT].(func(*base.Module, i) i)(m, T)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 20, 4)))
	U = m.T0[aW].(func(*base.Module, i) i)(m, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	V = U + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	q = m.T0[a1].(func(*base.Module, i) i)(m, V)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	a4 = base.B2i32(r < 0)
	if r < 0 {
		goto r
	}
	W = o
s:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	a6 = base.B2i32(s < 0)
	if s < 0 {
		goto t
	}
	X = q
u:
	a7 = *I(p.Add(a, v(u(q))+4))
	if s < 0 {
		goto v
	}
	d = s
w:
	a8 = *I(p.Add(a, v(u(o))+4))
	if r < 0 {
		goto x
	}
	e = r
y:
	if u(d) < u(e) {
		goto z
	}
	Y = e
A:
	Z = Fn9463(m, W, X, Y)
	a = m.M
	if Z != 0 {
		t = Z
		goto d
	}
	if e == d {
		t = 0
		goto d
	}
	if u(e) < u(d) {
		goto B
	}
	aa = 1
C:
	t = aa
d:
	ab = 0
	if -1 < base.I32_extend8_s(base.B2i32(ab < t)-base.B2i32(t < ab)) {
		goto b
	}
	a9 = *I(p.Add(a, u(l1)))
	ba = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = ba
	*I(p.Add(a, u(l2))) = a9
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ad = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 20, 4)))
	ae = m.T0[bc].(func(*base.Module, i) i)(m, ad)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+-48)), 0, 4)))
	af = ae + bf
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 20, 4)))
	w = m.T0[bh].(func(*base.Module, i) i)(m, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 20, 4)))
	ag = m.T0[bk].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm+-48)), 0, 4)))
	ah = ag + bn
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 20, 4)))
	x = m.T0[bp].(func(*base.Module, i) i)(m, ah)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	bs = base.B2i32(y < 0)
	if y < 0 {
		goto D
	}
	ai = w
E:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	bu = base.B2i32(z < 0)
	if z < 0 {
		goto F
	}
	aj = x
G:
	bv = *I(p.Add(a, v(u(x))+4))
	if z < 0 {
		goto H
	}
	f = z
I:
	bw = *I(p.Add(a, v(u(w))+4))
	if y < 0 {
		goto J
	}
	g = y
K:
	if u(f) < u(g) {
		goto L
	}
	ak = g
M:
	al = Fn9463(m, ai, aj, ak)
	a = m.M
	if al != 0 {
		A = al
		goto e
	}
	if g == f {
		A = 0
		goto e
	}
	if u(g) < u(f) {
		goto N
	}
	am = 1
O:
	A = am
e:
	an = 0
	if -1 < base.I32_extend8_s(base.B2i32(an < A)-base.B2i32(A < an)) {
		goto b
	}
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = by
	*I(p.Add(a, u(l1))) = bx
b:
	return
a:
	return
f:
	H = aF
	goto g
h:
	J = aH
	goto i
j:
	b = aJ
	goto k
l:
	c = aK
	goto m
n:
	K = b
	goto o
p:
	N = -1
	goto q
r:
	W = a3
	goto s
t:
	X = a5
	goto u
v:
	d = a7
	goto w
x:
	e = a8
	goto y
z:
	Y = d
	goto A
B:
	aa = -1
	goto C
D:
	ai = br
	goto E
F:
	aj = bt
	goto G
H:
	f = bv
	goto I
J:
	g = bw
	goto K
L:
	ak = f
	goto M
N:
	am = -1
	goto O
}
func Fn57909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, o, e, x, y, z, A, C, D, E, F, G, q, H, K i
	var L, r, N, f, O, h, l, P, d, s, n, Q, R, S, T, W i
	var g, X, Y, Z, aa, ab, ac, t, ad, ae i
	var af, ag, ah, ai j
	_, _ = R, ab
	w = m.G0
	c = w - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == 0 {
		goto b
	}
	e = o & -2
	*I(p.Add(a, u(l1))) = e
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 425, 1))))
	if x != 1 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 428, 4)))
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	if z != 0 {
		goto b
	}
	A = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 1))) = b(A)
	af = *J(p.Add(a, u(e)))
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	ag = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, C, i(184), 8)))))
	if af == ag {
		goto c
	}
	D = *I(p.Add(a, u(l1)))
	E = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 48, 1))) = b(E)
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 599
	*I(p.Add(a, v(u(c))+8)) = 338297
	ah = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = ah
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	Fn52839(m, F+440, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l1)))
	if q == 0 {
		goto d
	}
	Fn57908(m, l0+12, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(a, u(l1)))
	l = K
e:
	if l == 0 {
		goto f
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 8)))
	Fn57910(m, l, ai)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = *I(p.Add(a, u(l1)))
	s = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4))) = s
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4))) = n
	if n == s {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4))) = d
g:
	*I(p.Add(a, v(u(l0))+12)) = d
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if Q != 0 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+16)) = d
h:
	R = 20
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
	T = S + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4))), u(T))
f:
	W = 0
	g = *I(p.Add(a, k[39]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, g, i(440), 4))), u(W))
	X = base.AtomicLoad32_8u(m, g, i(468))
	if X != 1 {
		goto c
	}
	Y = 0
	base.AtomicStore32_8(m, g, i(468), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 444, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	ac = *I(p.Add(a, k[33]))
	*I(p.Add(a, k[33])) = ac + 1
c:
	m.G0 = c + 16
	return
i:
	t = Fn9036(m, 4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 9706628
	Fn9040(m, t, 9706744, 3542)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	L = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
	if L == 0 {
		goto j
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn57908(m, l0, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = r
k:
	*I(p.Add(a, u(l1))) = h
	l = h
	goto e
j:
	f = Fn9055(m, 120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = 0
	base.MemoryFill(m, f, i(0), i(36))
	h = f
	goto k
}
func Fn58269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, c, b, C, h, e, D, E, f, F, G, H, K, L i
	var N, O, k, P, Q, g, l, n, o, q, r, R, S, T, U, s i
	var V, W, t, X, Y, Z, aa, ab, ac, w, x i
	var y, ad, ae, af j
	_ = G
	d = m.G0
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if z != 1 {
		x = 10
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	b = Fn9055(m, 24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = y
	*J(p.Add(a, v(u(b))+8)) = 4294967295
	*J(p.Add(a, u(b))) = y
	h = b + 12
	e = Fn58022(m, h, 2097152, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	base.MemoryFill(m, e, i(0), i(2097152))
	g = *I(p.Add(a, v(u(b))+12))
	l = *I(p.Add(a, v(u(b))+16))
	n = e + (g - l)
	o = l - g
	if o == 0 {
		goto e
	}
	base.MemoryCopy(m, n, g, o)
e:
	q = e + 2097152
	*I(p.Add(a, v(u(b))+20)) = q
	*I(p.Add(a, v(u(b))+16)) = q
	r = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = n
	if r == 0 {
		goto f
	}
	Fn9058(m, r)
	a = m.M
f:
	*I(p.Add(a, v(u(l1))+4)) = b
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 19, 1))))
	if R&16 == 0 {
		goto g
	}
	Fn58276(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	U = *I(p.Add(a, u(l1)))
	s = 2
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T+U<<(uint(s)%32))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	t = *I(p.Add(a, v(u(c))+64))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	Y = *I(p.Add(a, v(u(c))+88))
	Z = *I(p.Add(a, v(u(c))+76))
	aa = *I(p.Add(a, v(u(c))+12))
	ab = m.T0[aa].(func(*base.Module, i, i, i, i, i, i, i) i)(m, c+4, V, (W-t)>>(uint(s)%32), X, t, Y, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto h
	}
	w = 10
i:
	x = w
b:
	return x
c:
	k = Fn9036(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 9706628
	Fn9040(m, k, 9706744, 3542)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	E = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if f == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = f
	Fn9058(m, f)
	a = m.M
j:
	{
		m.ExcTag = u(E)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	F = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if F != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = d
	G = Fn9042(m, i(ae))
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9058(m, b)
	a = m.M
	Fn9045(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	L = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9043(m)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		{
			m.ExcTag = u(L)
			m.ExcVals[0] = v(af)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = 12
	goto i
}
func Fn58410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var t, b, w, x, c, y, z, k, l, A, C, D, E, e, F, f i
	var G, H, K, L, N, O, P, Q, R, S, n, T, o, U, V, W i
	var X, Y, Z, q, aa, ab, g, r, ac, h, s, ad, d, ae, af i
	var ag, ah, ai, aj j
	_ = y
	t = m.G0
	b = t - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 117
	*I(p.Add(a, v(u(b))+20)) = 516933
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 44, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	ag = *J(p.Add(a, v(u(b))+20))
	*J(p.Add(a, v(u(b))+8)) = ag
	c = l0 + 88
	y = Fn54335(m, c, l8, l7, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	if l8 == 2 {
		e = k
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 46, 1))))
	if A&192 == 0 {
		e = k
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	D = Fn58149(m, C, l, 0, l5, b+28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = e
	Fn58384(m, c, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	G = *I(p.Add(a, v(u(l0))+248))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = G
	if l8 == 33 {
		goto d
	}
	H = *I(p.Add(a, v(u(l0))+252))
	K = *I(p.Add(a, v(u(l6))+44))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 48, 4)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 48, 8)))
	N = Fn54379(m, 15, c, l1, l2, f, H, l6, ah, l7)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	Fn58989(m, 795263, 516933, 157)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1444423, 516933, 154)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *I(p.Add(a, v(u(b))+28))
	Q = *I(p.Add(a, v(u(l0))+252))
	R = *I(p.Add(a, v(u(l6))+44))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 48, 8)))
	aj = *J(p.Add(a, v(u(l0))+64))
	n = Fn54381(m, 15, c, l1, l2, P, b+16, f, Q, l6, ai, aj, l7, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+16))
	if o == 0 {
		d = n
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+96))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+-5)), 0, 1))))
	if V&64 != 0 {
		goto g
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 44, 4)))
	if X&100663296 == 33554432 {
		goto f
	}
g:
	if n != 10 {
		goto e
	}
	Y = *I(p.Add(a, v(u(l0))+256))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = Fn56649(m, x, c, Y, Z, o, l7, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(b))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r == 0 {
		d = q
		goto b
	}
	h = r
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, g, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto h
	}
	d = q
	goto b
}
func Fn58434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, d, G, K, L, N, n, o, q, e, O, r, s, P, Q, f i
	var k, R, S, t, T, c, w, U, V, x, W, g, X, y, z, Y i
	var Z, aa, A, ab, ac, ad, C, l, ae, D, af, ag, E i
	var ah, ai, aj j
	_ = ab
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(G)
	if l3 == 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	o = i(u(K) >> 13)
c:
	q = o & 1023
	if q == 0 {
		goto d
	}
	e = 0
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	r = O + e*12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 21, 1))))
	if 253 < u((P+-1)&255) {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = Q + e*20
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 1))) = b(k)
	*I(p.Add(a, u(f))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = k
	R = i(*B(p.Add(a, v(u(f))+5)))
	S = R & 252
	*B(p.Add(a, v(u(f))+5)) = b(S)
a:
	E = e + 1
	if E != q {
		e = E
		goto e
	}
d:
	m.G0 = d + 16
	return
b:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if N&4 != 0 {
		goto g
	}
	n = 10
h:
	o = i(u(L) >> (uint(n) % 32))
	goto c
g:
	n = 20
	goto h
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if t == 0 {
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	c = T
	w = t
i:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+41)), 0, 1))))
	if U&32 != 0 {
		goto j
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if V == e {
		goto k
	}
j:
	x = w + -1
	if x != 0 {
		c = c + 96
		w = x
		goto i
	}
	goto a
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = W + e*20
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 1))) = b(X)
	y = 8
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+y)), 0, 8))) = ah
	z = 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(g+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+z)), 0, 8))) = ai
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g+z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = Y
	Z = *I(p.Add(a, v(u(l1))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 48, 4)))
	A = i(u(aa)>>1) & 15
	if A != 0 {
		goto l
	}
	aj = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aj
m:
	Fn58435(m, l1, g, r, s, c, l4, d+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto n
	}
	goto a
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = i(512) << (uint(A) % 32) & 130048
	ab = 0
	ac = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	C = (ac | ad<<16) & 131071
	if C != 0 {
		goto o
	}
	l = 147456
p:
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(l)
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 1))))
	D = 16
	af = i(u(ae<<(uint(D)%32)&16515072|l) >> (uint(D) % 32))
	*B(p.Add(a, v(u(d))+14)) = b(af)
	goto m
o:
	l = C | 131072
	goto p
n:
	return
}
func Fn58620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, x, h, k, e, l, g, y, d, n, o, z, b, A, B i
	var f, C, q, D, r, E, F, G, K, L, N, O, s, P, Q, R i
	var T, U, t, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj i
	var ak, al, am j
	_, _, _, _, _, _ = y, C, N, R, aa, ac
	w = m.G0
	c = w - 160
	m.G0 = c
	Fn53125(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if h == 0 {
		goto c
	}
	k = l1 + 28
	e = h
	l = k
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	y = base.B2i32(u(g) < u(l2))
	if u(g) < u(l2) {
		goto f
	}
	d = e
g:
	if u(g) < u(l2) {
		goto h
	}
	n = 0
i:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e+n)), 0, 4)))
	if o != 0 {
		e = o
		l = d
		goto e
	}
	if d == k {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if u(l2) < u(z) {
		goto c
	}
	b = Fn15420(m, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	C = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	q = d + 20
k:
	D = *I(p.Add(a, v(u(d))+24))
	if f < 0 {
		goto l
	}
	r = f
m:
	E = Fn9639(m, b, q, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn9639(m, E, 1028868, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 2))))
	N = Fn8115(m, G, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	s = 4
	Fn15195(m, c+s, b+s, c+159)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, u(l0))) = al
	aj = 12
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c+aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = U
	t = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = t
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+V)), 0, 4))) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 9686584
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < X {
		goto n
	}
	Y = *I(p.Add(a, v(u(b))+36))
	Z = *I(p.Add(a, v(u(b))+44))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(b))+4)) = 9686480
	aa = Fn8423(m, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn8075(m, b+56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	Fn53127(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = c + 160
	return
d:
	return
a:
	af = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < ag {
		goto o
	}
	ah = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto d
f:
	d = l
	goto g
h:
	n = 4
	goto i
b:
	Q = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn15421(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
j:
	q = B
	goto k
l:
	r = D
	goto m
}
func Fn58838(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32 {
	a := m.M
	var g, W, c, D, E, X, Y, F, Z, G, K, aa, ab, ac, d, z i
	var k, L, N, ad, ae, af, O, P, ag, ah, ai, A, aj, ak, al, C i
	var am, Q, r, R, S, T, e, l, n, o, an, s, t, w, x, y i
	var ao, ap, aq, ar, as, at, au, av, V, aw, ax i
	var q, f, ay, az, aA, aB j
	_, _, _, _, _, _, _ = X, aa, ad, ag, an, au, aw
	g = 0
	W = m.G0
	c = W - 1168
	m.G0 = c
	D = c + 16
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	E = c + 28
	*I(p.Add(a, u(D))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 548, 4))) = g
	*J(p.Add(a, v(u(c))+540)) = q
	*I(p.Add(a, v(u(c))+12)) = E
	X = 20
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	F = 1
	Z = Y + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(Z))
	G = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	K = c + 572
	*I(p.Add(a, u(G))) = K
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1092, 4))) = g
	*J(p.Add(a, v(u(c))+1084)) = q
	*I(p.Add(a, v(u(c))+556)) = K
	aa = 564
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	ac = ab + F
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(ac))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = g
	*B(p.Add(a, v(u(c))+1098)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1112, 4))) = g
	d = c + 8
	z = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	L = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(z)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	N = c + 572
	*I(p.Add(a, v(u(d))+548)) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = k
	*I(p.Add(a, u(L))) = N
	ad = 556
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	af = ae + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(af))
	*J(p.Add(a, u(d))) = f
	O = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	P = c + 28
	*I(p.Add(a, v(u(d))+4)) = P
	*I(p.Add(a, u(O))) = P
	ag = 12
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ai = ah + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ai))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 8))) = 21474836480
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4))) = 78
	*I(p.Add(a, v(u(c))+1156)) = 500776
	ay = *J(p.Add(a, v(u(c))+1156))
	*J(p.Add(a, u(c))) = ay
	A = 0
	aj = Fn53750(m, c+1148, 18514668, 2, A, A, c, c+8, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 184, 4)))
	C = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	Q = al + am
	r = Q + -962
	R = c + 1156
	S = c + 1148
	T = c + 1164
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = C
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	l = 24
	n = 65280
	o = 8
	an = base.B2i32(e<<(uint(l)%32)|e&n<<(uint(o)%32)|(i(u(e)>>(uint(o)%32))&n|i(u(e)>>(uint(l)%32))) != 873422344)
	if e<<(uint(l)%32)|e&n<<(uint(o)%32)|(i(u(e)>>(uint(o)%32))&n|i(u(e)>>(uint(l)%32))) != 873422344 {
		goto e
	}
	*I(p.Add(a, u(R))) = Q + -950
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	t = 24
	w = 65280
	x = 8
	*I(p.Add(a, u(S))) = s<<(uint(t)%32) | s&w<<(uint(x)%32) | (i(u(s)>>(uint(x)%32))&w | i(u(s)>>(uint(t)%32)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	*I(p.Add(a, u(T))) = y<<(uint(t)%32) | y&w<<(uint(x)%32) | (i(u(y)>>(uint(x)%32))&w | i(u(y)>>(uint(t)%32)))
e:
	if e<<(uint(l)%32)|e&n<<(uint(o)%32)|(i(u(e)>>(uint(o)%32))&n|i(u(e)>>(uint(l)%32))) != 873422344 {
		goto b
	}
	ao = *I(p.Add(a, v(u(c))+1156))
	ap = Fn9471(m, ao, l0)
	a = m.M
	if ap != 0 {
		goto f
	}
	az = j(*U(p.Add(a, v(u(c))+1148)))
	aA = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))))
	if l1 == az<<32|aA {
		goto b
	}
f:
	Fn57561(m, c+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	V = 0
g:
	aw = Fn53157(m, c+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	m.G0 = c + 1168
	return V
d:
	V = 1
	goto g
a:
	at = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = Fn53157(m, c+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
c:
	return 0
b:
	Fn58839(m, l2, l3, r, c+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn57561(m, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn59579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, s, l, t, w, x, y, z, n, A, C, D, E, F, G i
	var o, K, d, L, e, N, O, P, Q, R, S, T, U, V, f, W i
	var X, Y, Z, aa, ab, ac, q, ad, ae, g, af, ag i
	var k, ah, ai, aj j
	_, _, _, _, _, _, _, _ = w, y, C, E, R, U, ad, af
	r = m.G0
	c = r - 224
	m.G0 = c
	s = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 2))) = h(s)
	*I(p.Add(a, v(u(c))+160)) = 11515044
	if l0 == 28 {
		goto e
	}
	if l0 != 38 {
		goto f
	}
	l = Fn59580(m, c+8, 11255572)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn60359(m, c+160, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn60353(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = 4785074604081152
	*J(p.Add(a, v(u(c))+32)) = k
	G = 0
	*B(p.Add(a, v(u(c))+28)) = b(G)
	*J(p.Add(a, v(u(c))+20)) = 4294967321
	*I(p.Add(a, v(u(c))+16)) = c + 60
	*I(p.Add(a, v(u(c))+12)) = 11514844
	*I(p.Add(a, v(u(c))+8)) = 11514704
	o = Fn60311(m, c+8, c+160, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	d = Fn60392(m, 164)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if d == 0 {
		goto h
	}
	e = Fn59572(m, d, l1, o, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto i
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if Z < 1 {
		q = e
		goto j
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
k:
	q = 0
j:
	ad = Fn60245(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	g = q
d:
	af = Fn60353(m, c+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	m.G0 = c + 224
	return g
f:
	f = 0
	if l1 == f {
		g = f
		goto d
	}
	W = Fn59561(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Fn60393(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	g = f
	goto d
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 7
	goto k
a:
	T = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	U = Fn60353(m, c+160)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
b:
	return 0
e:
	n = Fn59580(m, c+8, 11255628)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = Fn60359(m, c+160, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn60353(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
c:
	Q = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	R = Fn60245(m, c+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
i:
	O = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn60393(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
}
func Fn61468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, s, t, w, g, d, x, y, h, z, c, A, C, l, n, D i
	var E, F, G, H, K, L, e, f i
	var N, o, O, P, q j
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if r != 1 {
		f = 0
		goto a
	}
	s = 0
	t = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	w = m.G1
	if t != 1 {
		goto c
	}
	g = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w+544)), 0, 4)))
	if d == g {
		f = g
		goto a
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 436, 1))))
	if x != 1 {
		f = g
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = d
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if y != 1 {
		h = 2
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	h = 3
d:
	z = i(*B(p.Add(a, k[40])))
	if z != 1 {
		e = h
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 448, 4)))
	if u(c) < u(d+1360) {
		goto e
	}
	A = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[41])) = C + 1
	return A
a:
	return f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	f = l0
	goto a
c:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if L != 1 {
		e = s
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = 0
	e = 1
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = o
	n = 4
	*I(p.Add(a, v(u(c))+24)) = n
	*I(p.Add(a, v(u(c))+48)) = 18700032
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4))) = D
	*J(p.Add(a, v(u(c))+16)) = o
	*J(p.Add(a, u(c))) = N
	O = *J(p.Add(a, base.MemoryEA(m, v(u(c+-128)), 0, 8)))
	*J(p.Add(a, v(u(c))+32)) = O
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c+-112)), 0, 4)))
	*I(p.Add(a, v(u(c))+40)) = E
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, v(u(c))+112)) = P
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2+i(k[42]))), 0, 4)))
	*I(p.Add(a, v(u(c))+120)) = F
	q = *J(p.Add(a, v(u(d))+456))
	*J(p.Add(a, v(u(c))+8)) = q
	*J(p.Add(a, v(u(d))+456)) = q + 1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))))
	*I(p.Add(a, v(u(c))+88)) = l
	*B(p.Add(a, v(u(c))+84)) = b(G)
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4)))))
	*I(p.Add(a, v(u(c))+128)) = l3
	*I(p.Add(a, v(u(c))+80)) = n
	*I(p.Add(a, v(u(c))+76)) = l5
	*I(p.Add(a, v(u(c))+72)) = l4
	*I(p.Add(a, v(u(c))+104)) = H & -4
	K = *I(p.Add(a, v(u(d))+448))
	*I(p.Add(a, v(u(d))+448)) = K + 136
	e = h | n
	goto b
}
func Fn61473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, r, s, c, t, l, w, x, e, y, b, z, A, C, D, n i
	var E, o, F, G, H, K, d, f i
	var L, N, g, O, P, q j
	h = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, 0, 18691456, 1))))
	if r != 1 {
		goto d
	}
	s = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(s+544)), 0, 4)))
	if c == 0 {
		f = h
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 1))))
	if t != 1 {
		f = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	l = 2
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if w != 1 {
		e = l
		goto c
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 1))))
	if x != 0 {
		e = l
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
	e = 3
c:
	y = i(*B(p.Add(a, k[40])))
	if y != 1 {
		d = e
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 448, 4)))
	if u(b) < u(c+1360) {
		goto e
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18695404, 4)))
	*I(p.Add(a, k[41])) = A + 1
	return z
b:
	return f
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = d
	f = l0
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = g
	o = 4
	*I(p.Add(a, v(u(b))+24)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4))) = l1
	*J(p.Add(a, u(b))) = N
	*I(p.Add(a, v(u(b))+48)) = E
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 8)))
	*J(p.Add(a, v(u(b))+32)) = O
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b+-112)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = F
	P = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = P
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2+i(k[43]))), 0, 4)))
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 4))) = G
	*J(p.Add(a, v(u(b))+16)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4))) = l3
	*I(p.Add(a, v(u(b))+76)) = l5
	*I(p.Add(a, v(u(b))+72)) = l4
	*I(p.Add(a, v(u(b))+80)) = 6
	*I(p.Add(a, v(u(b))+104)) = H & -4
	q = *J(p.Add(a, v(u(c))+456))
	*J(p.Add(a, v(u(b))+8)) = q
	*J(p.Add(a, v(u(c))+456)) = q + 1
	K = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+448)) = K + 136
	d = e | o
	goto a
d:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	if C != 1 {
		goto f
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 84, 1))))
	if D == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
		d = 1
		goto a
	}
f:
	n = 0
	if 14 < u(l2) {
		d = n
		goto a
	}
	if i(1)<<(uint(l2)%32)&31759 == 0 {
		d = n
		goto a
	}
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 8)))
	*J(p.Add(a, v(u(l1))+176)) = L + 1
	return 0
}
func Fn62122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, C, D, E, d, h, F, j, n, G, H, l, J, o, c, K i
	var q, f, r, g, s, L, N, O, P, Q, R, t, w, S, T, V i
	var W, x, X, y, z, e i
	A = l0
	C = l3
	D = l4
	E = m.G0
	d = E - 16
	m.G0 = d
	h = 128
	F = m.G1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(F+544)), 0, 4)))
	if j == 0 {
		e = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 480, 4)))
	if n != 0 {
		o = n
		goto e
	}
	G = 0
	H = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711252, 1))))
	if H == G {
		e = h
		goto a
	}
	l = Fn52043(m, 18711148)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*I(p.Add(a, v(u(j))+480)) = l
	if l == 0 {
		e = h
		goto a
	}
	o = l
e:
	c = Fn62123(m, 18532376, d+8, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = c
	if c != 0 {
		goto f
	}
	e = 135
a:
	m.G0 = d + 16
	return e
b:
	return 0
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(A)
	q = c + 8
	if q == l1 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if 191 < u(f+-1) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = f
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, q, l1, f)
c:
	r = c + 204
	if r == l2 {
		goto d
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 192, 4)))
	if 191 < u(g+-1) {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = g
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, r, l2, g)
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 401, 1))) = b(D)
	*B(p.Add(a, v(u(c))+400)) = b(C)
	s = Fn52057(m, 18711128, o, d+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if s != 0 {
		goto i
	}
	N = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18711124, 4)))
	*I(p.Add(a, k[44])) = O + 1
	P = *I(p.Add(a, v(u(d))+12))
	Q = *I(p.Add(a, v(u(d))+8))
	R = Q&-4 + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, P, i(0), 4))), u(R))
	e = N
	goto a
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4))) = 0
	goto c
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = 0
	goto d
i:
	t = *I(p.Add(a, v(u(d))+12))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 404, 4)))
	S = *I(p.Add(a, v(u(d))+8))
	T = S & -4
	V = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(T))
	W = base.AtomicLoad32_8u(m, w, V)
	if W != 1 {
		goto j
	}
	x = 0
	base.AtomicStore32_8(m, w, x, x)
j:
	X = base.AtomicLoad32_8u(m, i(0), i(18532381))
	if X != 1 {
		goto k
	}
	y = 0
	base.AtomicStore32_8(m, y, i(18532381), y)
k:
	if 0 < s {
		goto l
	}
	z = 128
m:
	e = z
	goto a
l:
	z = 121
	goto m
}
func Fn62184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, C, e, f, D, g, E, F, G, H, h, K, q, L, N i
	var r, O, s, P, Q, l, R, S, T, t, V, w, x, W, y, z i
	var d, X, A, Y, Z, aa, ab i
	var n j
	_, _, _, _, _, _ = E, H, N, Q, Z, aa
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4324, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+v(k[45]))) = b(c)
	*B(p.Add(a, v(u(l0))+3184)) = b(c)
	*B(p.Add(a, v(u(l0))+2152)) = b(c)
	*B(p.Add(a, v(u(l0))+1120)) = b(c)
	*B(p.Add(a, v(u(l0))+72)) = b(c)
	*B(p.Add(a, u(l0))) = b(c)
	n = 0
	*J(p.Add(a, v(u(l0))+1100)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1108)), 0, 8))) = n
	*I(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4584, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+v(k[46]))) = c
	*I(p.Add(a, v(u(l0))+v(k[47]))) = c
	*J(p.Add(a, v(u(l0))+v(k[48]))) = n
	*I(p.Add(a, v(u(l0))+v(k[49]))) = c
	*I(p.Add(a, v(u(l0))+3180)) = c
	*I(p.Add(a, v(u(l0))+2148)) = c
	*I(p.Add(a, v(u(l0))+1116)) = 1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if o == c {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	e = l0 + 72
	f = l0 + 1100
	D = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	E = Fn9466(m, l0, o, 64)
	a = m.M
	F = 0
	*B(p.Add(a, v(u(l0))+64)) = b(F)
	G = Fn9478(m, l0)
	a = m.M
	*I(p.Add(a, v(u(l0))+68)) = G
	H = base.B2i32(l1 == g)
	if l1 == g {
		goto a
	}
	h = l1 + 3184
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if K&15 != 0 {
		goto c
	}
	q = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if L == q {
		goto a
	}
c:
	N = Fn9547(m, h, 0)
	a = m.M
a:
	r = 17820852
	O = i(*B(p.Add(a, base.MemoryEA(m, 17820852, 0, 1))))
	if O&15 != 0 {
		goto d
	}
	s = 0
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(s), base.Ui32(i(10))))
	if P == s {
		goto e
	}
d:
	Q = Fn9547(m, r, 0)
	a = m.M
e:
	l = *I(p.Add(a, v(u(l2))+4))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	*I(p.Add(a, v(u(l0))+1104)) = R
	S = *I(p.Add(a, v(u(l))+28))
	*I(p.Add(a, v(u(l0))+1108)) = S & 1023
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 136, 1))))
	if T != 0 {
		goto f
	}
	t = 17820880
g:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, v(u(l0))+1112)) = V
	w = 0
	x = Fn26889(m, g, l1, l2, l3, C, w, l0+1112, e, f, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto h
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	z = 1024
	if u(y) < u(z) {
		goto i
	}
	d = z
j:
	*I(p.Add(a, u(f))) = d
	if x == e {
		A = d
		goto k
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, e, x, d)
l:
	X = *I(p.Add(a, u(f)))
	A = X
k:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+A)), 0, 1))) = b(Y)
	Z = Fn9550(m, 17820852)
	a = m.M
	if l1 == g {
		goto m
	}
	aa = Fn9550(m, l1+3184)
	a = m.M
m:
	ab = 1
	*B(p.Add(a, v(u(l0))+v(k[50]))) = b(ab)
b:
	return l0
f:
	t = l1 + 1732
	goto g
h:
	return 0
i:
	d = y
	goto j
}
func Fn63126(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, S, n, T, V, o, q, z, W, X, d, Y, A, Z, r, aa i
	var ab, C, b, ac, D, e, E, ad, g, ae, af, ag, s, ah, F, ai i
	var t, aj, ak, G, c, al, H, f, K, am, an, ao, ap, L, aq, w i
	var x, ar, N, as, y, at, au, O i
	var h, P, l, Q j
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
	if S == R {
		O = 137
		goto g
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 992, 4)))
	*I(p.Add(a, v(u(l0))+984)) = n
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 996, 4)))
	*I(p.Add(a, v(u(l0))+988)) = T
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(V) <= u(n) {
		goto d
	}
	o = n
i:
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(o)>>6)&67108860, i(18574988), 4)))))
	if q == 0 {
		goto d
	}
	z = o & 255
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(72), 4)))))
	if u(W) <= u(z) {
		goto d
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, q, i(68), 4)))))
	d = X + z*3904
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	if Y&3 != 2 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1000, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if Z == 0 {
		goto j
	}
	r = A + 40
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	aa = base.B2i32(h == 0)
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 1))))
	if ab != 1 {
		goto k
	}
	b = aa ^ 1
e:
	ac = *I(p.Add(a, v(u(r))+8))
	switch ac {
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
		D = 0
	}
q:
	e = D
b:
	if e == 0 {
		goto a
	}
j:
	E = *I(p.Add(a, v(u(l0))+988))
	ad = *I(p.Add(a, k[51]))
	if u(ad) <= u(E) {
		goto a
	}
	g = E
r:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1360, 1))))
	if ae != 0 {
		goto s
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1364, 4)))
	if u(af) <= u(g) {
		goto a
	}
s:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1368, 4)))
	s = ag + g*136
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 4)))
	if ah == 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+1000))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if u(ai) < 2 {
		goto t
	}
	t = F + 64
	l = *J(p.Add(a, v(u(s))+8))
	aj = base.B2i32(l == 0)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 1))))
	if ak != 1 {
		goto u
	}
	c = aj ^ 1
f:
	al = *I(p.Add(a, v(u(t))+8))
	switch al {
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
		H = 0
	}
A:
	f = H
c:
	if f == 0 {
		w = g
		goto h
	}
t:
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	am = Fn63115(m, l0, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto B
	}
	if am != 0 {
		goto C
	}
	if K&3 == 2 {
		goto D
	}
C:
	ao = *I(p.Add(a, v(u(l0))+988))
	w = ao
h:
	x = w + 1
	*I(p.Add(a, v(u(l0))+988)) = x
	ar = *I(p.Add(a, k[51]))
	if u(x) < u(ar) {
		g = x
		goto r
	}
a:
	N = 0
	*I(p.Add(a, v(u(l0))+988)) = N
	as = *I(p.Add(a, v(u(l0))+984))
	y = as + 1
	*I(p.Add(a, v(u(l0))+984)) = y
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(18574848), 4)))))
	if u(y) < u(at) {
		o = y
		goto i
	}
d:
	*I(p.Add(a, v(u(l0))+988)) = 0
	au = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+984)) = au + 1
	return 137
g:
	return O
k:
	C = -1
	if h == 0 {
		b = C
		goto e
	}
	P = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	if v(h) < v(P) {
		b = C
		goto e
	}
	b = base.B2i32(v(P) < v(h))
	goto e
o:
	D = base.B2i32(0 < b)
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
u:
	G = -1
	if l == 0 {
		c = G
		goto f
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	if v(l) < v(Q) {
		c = G
		goto f
	}
	c = base.B2i32(v(Q) < v(l))
	goto f
y:
	H = base.B2i32(0 < c)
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
	ap = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(464), 4)))))
	L = *I(p.Add(a, v(u(l0))+988))
	if K != ap {
		w = L
		goto h
	}
	*I(p.Add(a, v(u(l0))+996)) = L + 1
	aq = *I(p.Add(a, v(u(l0))+984))
	*I(p.Add(a, v(u(l0))+992)) = aq
	O = 0
	goto g
B:
	return 0
}
func Fn63250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, j, s, c, t, d, w, x, y, k, z, e, A, B, C, l i
	var D, f, E, F, G, n, H, g, J, K, L, o, N, O, P, Q i
	var h, R, S, T, q, V, W, X, Y, Z, b i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if j == 0 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	base.MemoryCopy(m, s, l1, j)
d:
	c = 134
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	switch t + -1 {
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
b:
	b = 0
	goto a
l:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if Y != 1 {
		b = c
		goto a
	}
	Fn63249(m, l0, 18700608)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	goto b
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if W != 1 {
		b = c
		goto a
	}
	Fn63248(m, l0, 18700416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	goto b
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if h == 0 {
		b = c
		goto a
	}
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701420), 4)))))
	if u(R) < u(h) {
		b = c
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
	q = T + h*320 + -320
	if q == S {
		b = c
		goto a
	}
	Fn63247(m, l0, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto b
i:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if O != 1 {
		goto m
	}
	Fn63245(m, l0, 18700032)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	goto b
h:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if g == 0 {
		b = c
		goto a
	}
	J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701396), 4)))))
	if u(J) < u(g) {
		b = c
		goto a
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	o = L + g*320 + -320
	if o == K {
		b = c
		goto a
	}
	Fn63244(m, l0, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	goto b
g:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if f == 0 {
		b = c
		goto a
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701368), 4)))))
	if u(E) < u(f) {
		b = c
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18699172, 4)))
	n = G + f<<8 + -256
	if n == F {
		b = c
		goto a
	}
	Fn63243(m, l0, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	goto b
f:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if e == 0 {
		b = c
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701360), 4)))))
	if u(A) < u(e) {
		b = c
		goto a
	}
	B = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18699168, 4)))
	l = C + e<<8 + -256
	if l == B {
		b = c
		goto a
	}
	Fn63242(m, l0, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto b
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if d == 0 {
		b = c
		goto a
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701352), 4)))))
	if u(w) < u(d) {
		b = c
		goto a
	}
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18699164, 4)))
	k = y + d<<8 + -256
	if k == x {
		b = c
		goto a
	}
	Fn63241(m, l0, k)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
c:
	return 0
m:
	Fn63246(m, l0, 18700224)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn63991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, x, c, k, W, X, Y, l, Z, y, g, z, aa, ab, ac, A i
	var ad, C, ae, n, o, D, af, E, F, ag, ah, G, ai, K, L, N i
	var O, P, aj, ak, al, am, an, ao, ap, aq, ar, as, q, at, au, av i
	var aw, ax, ay, az, r, aA, aB, aC, Q, aD, aE, aF, s, aG, aH, aI i
	var aJ, aK, aL, aM, aN, t, aO, aP, aQ, aR, aS, R, S, T, aT, aU i
	var aV, aW, aX, aY, aZ, a0, V i
	var d, a1, a2, e, a3, a4, f, a5, a6, a7 j
	_, _, _ = am, aL, aR
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(w)
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if x == w {
		goto f
	}
	c = x
	k = l3 + 4
g:
	if l4 == 0 {
		goto h
	}
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	y = W
i:
	switch y & 65535 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	default:
	}
a:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if V != 0 {
		c = V
		k = k + 4
		goto g
	}
f:
	return 0
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+i(u(l)>>3))), 0, 1))))
	if i(u(Z)>>(uint(l&7)%32))&1 == 0 {
		goto a
	}
	y = l
	goto i
o:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 168, 4)))
	if t == 0 {
		goto p
	}
	aO = Fn9478(m, t)
	a = m.M
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, c, t, aO, 16044356)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	goto a
n:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a7 = j(*U(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 4))))
	aJ = *I(p.Add(a, u(c)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 32, 4)))
	aL = m.T0[aK].(func(*base.Module, i, j, i) i)(m, c, a7, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	goto a
m:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	f = base.I64_extend_i32_u(i(u(Q)>>5)&2 | Q&1)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aD + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	case 7:
		goto u
	}
b:
	goto a
l:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 176, 1))))
	if aw != 0 {
		goto v
	}
	e = 2
w:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch ax + -1 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	default:
	case 7:
		goto B
	}
c:
	goto a
k:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 1))))
	if ap != 0 {
		goto C
	}
	d = 2
D:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aq + -1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	case 7:
		goto I
	}
d:
	goto a
j:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	z = g + 24
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	if aa != 0 {
		goto J
	}
	E = z
	F = g + 24
K:
	N = 128
	O = E
	P = F
L:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(P+N)), 0, 4)))
	ak = *I(p.Add(a, u(c)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 24, 4)))
	am = m.T0[al].(func(*base.Module, i, i, i, i) i)(m, c, O, aj, 16044356)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto e
	}
	goto a
M:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 164, 4)))
	ah = m.G1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ah+384)), 0, 4)))
	if G != 0 {
		goto N
	}
	K = 0
O:
	if u(K+-1) < u(ag) {
		goto P
	}
	L = 128
Q:
	N = L
	O = n
	P = D
	goto L
J:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 164, 4)))
	ac = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if A != 0 {
		goto R
	}
	C = 0
S:
	ae = *I(p.Add(a, v(u(g))+156))
	if u(C+-1) < u(ab) {
		goto T
	}
	n = z
U:
	o = *I(p.Add(a, v(u(l0))+20))
	D = o + 24
	af = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 156, 4)))
	if af != 0 {
		goto M
	}
	E = n
	F = D
	goto K
R:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1968, 4)))
	C = ad
	goto S
T:
	n = ae
	goto U
N:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 1968, 4)))
	K = ai
	goto O
P:
	L = 136
	goto Q
e:
	return 0
C:
	d = 1
	goto D
I:
	au = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = d
	goto d
H:
	at = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = u(d)
	goto d
G:
	q = *I(p.Add(a, v(u(c))+4))
	a1 = j(v(d) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))) = b(a1)
	a2 = j(v(d) >> 8)
	*B(p.Add(a, v(u(q))+1)) = b(a2)
	*B(p.Add(a, u(q))) = b(d)
	goto d
F:
	as = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 2))) = h(d)
	goto d
E:
	ar = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))) = b(d)
	goto d
v:
	e = 1
	goto w
B:
	aB = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8))) = e
	goto c
A:
	aA = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = u(e)
	goto c
z:
	r = *I(p.Add(a, v(u(c))+4))
	a3 = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))) = b(a3)
	a4 = j(v(e) >> 8)
	*B(p.Add(a, v(u(r))+1)) = b(a4)
	*B(p.Add(a, u(r))) = b(e)
	goto c
y:
	az = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 2))) = h(e)
	goto c
x:
	ay = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(e)
	goto c
u:
	aH = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = f
	goto b
t:
	aG = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = u(f)
	goto b
s:
	s = *I(p.Add(a, v(u(c))+4))
	a5 = j(v(f) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 2, 1))) = b(a5)
	a6 = j(v(f) >> 8)
	*B(p.Add(a, v(u(s))+1)) = b(a6)
	*B(p.Add(a, u(s))) = b(f)
	goto b
r:
	aF = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 2))) = h(f)
	goto b
q:
	aE = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(f)
	goto b
p:
	R = 0
	S = *I(p.Add(a, v(u(c))+12))
	if S == R {
		goto V
	}
	T = S + R
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	aV = aT | aU
	*B(p.Add(a, u(T))) = b(aV)
W:
	goto a
V:
	aW = i(*B(p.Add(a, v(u(c))+16)))
	if aW != 1 {
		goto X
	}
	aX = 1
	*B(p.Add(a, v(u(c))+17)) = b(aX)
	aY = m.G1
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+384)), 0, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = a0
X:
	goto W
}
func Fn64323(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, C, D, r, g, h, s, E, F, b, G, t, H, K, L, N i
	var O, P, w, Q, c, R, x, S, l, d, y, T, V, W, X, z i
	var Y, Z, aa, ab, n, ac, e, ad, A, ae, o, B, af, q, ag, ah i
	var ai j
	_, _ = R, ad
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8072, 4)))
	*I(p.Add(a, v(u(l0))+v(k[52]))) = f
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8076, 4)))
	*I(p.Add(a, v(u(l0))+v(k[53]))) = C
	D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(D) <= u(f) {
		goto b
	}
	r = l0 + 48
	g = f
e:
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(g)>>6)&67108860, i(18574988), 4)))))
	if h == 0 {
		goto b
	}
	s = g & 255
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(72), 4)))))
	if u(E) <= u(s) {
		goto b
	}
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h, i(68), 4)))))
	b = F + s*3904
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if G&3 != 2 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8080, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4)))
	L = m.T0[K].(func(*base.Module, i, i) i)(m, t, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	if L == 0 {
		goto a
	}
	O = Fn64319(m, l0, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if O != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+v(k[53])))
	Q = *I(p.Add(a, v(u(l0))+52))
	c = *I(p.Add(a, v(u(l0))+44))
	R = base.B2i32(c < 0)
	if c < 0 {
		goto f
	}
	x = c
g:
	if u(x) <= u(w) {
		goto a
	}
	S = *I(p.Add(a, v(u(l0))+48))
	if c < 0 {
		goto h
	}
	l = r
i:
	if l == 0 {
		goto a
	}
	d = l + w*80
j:
	y = *I(p.Add(a, v(u(l0))+v(k[54])))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, y, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W == 0 {
		goto d
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = d + 72
	*I(p.Add(a, v(u(l0))+v(k[56]))) = d
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[57]))) = ai
	if z&3 != 2 {
		goto d
	}
	Y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(464), 4)))))
	if z != Y {
		goto d
	}
	Z = *I(p.Add(a, v(u(l0))+v(k[52])))
	*I(p.Add(a, v(u(l0))+v(k[58]))) = Z
	aa = *I(p.Add(a, v(u(l0))+v(k[53])))
	*I(p.Add(a, v(u(l0))+v(k[59]))) = aa + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[53]))) = 0
	ah = *I(p.Add(a, v(u(l0))+v(k[52])))
	*I(p.Add(a, v(u(l0))+v(k[52]))) = ah + 1
	return 137
a:
	B = 0
	*I(p.Add(a, v(u(l0))+v(k[53]))) = B
	af = *I(p.Add(a, v(u(l0))+v(k[52])))
	q = af + 1
	*I(p.Add(a, v(u(l0))+v(k[52]))) = q
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, B, i(18574848), 4)))))
	if u(q) < u(ag) {
		g = q
		goto e
	}
	goto b
c:
	return 0
f:
	x = Q
	goto g
h:
	l = S
	goto i
d:
	ab = *I(p.Add(a, v(u(l0))+v(k[53])))
	n = ab + 1
	*I(p.Add(a, v(u(l0))+v(k[53]))) = n
	ac = *I(p.Add(a, v(u(l0))+52))
	e = *I(p.Add(a, v(u(l0))+44))
	ad = base.B2i32(e < 0)
	if e < 0 {
		goto k
	}
	A = e
l:
	if u(A) <= u(n) {
		goto a
	}
	ae = *I(p.Add(a, v(u(l0))+48))
	if e < 0 {
		goto m
	}
	o = r
n:
	if o != 0 {
		d = o + n*80
		goto j
	}
	goto a
k:
	A = ac
	goto l
m:
	o = ae
	goto n
}
func Fn64941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, e, h, w, x, y, z, A, B, C, f, E, F, G, l i
	var H, K, L, N, O, P, n, Q, R, S, T, U, V, o, W, X i
	var Y, Z, aa, ab, q, r, ac, ad, ae, af, ag, ah, ai, s, c i
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at j
	var g d
	_ = E
	t = m.G0
	b = t - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	e = 1
	if l1 == 0 {
		c = e
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if h == 0 {
		c = e
		goto a
	}
	w = *I(p.Add(a, u(l1)))
	x = *I(p.Add(a, v(u(l1))+4))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 112, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	A = m.T0[z].(func(*base.Module, i, i, i, i, i) i)(m, h, w, x, 396622, 10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto d
	}
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4560, 8)))
	if aj == 0 {
		c = e
		goto a
	}
	C = m.G0
	f = C - 16
	m.G0 = f
	if b == 0 {
		goto e
	}
	E = Fn9092(m, 0, f)
	a = m.M
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ak
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	G = base.I32_div_s(F, i(1000))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = base.I64_extend_i32_s(G)
e:
	m.G0 = f + 16
	al = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	an = *J(p.Add(a, v(u(l0))+v(k[18])))
	g = base.F64_div(base.F64_convert_i64_u(al*1000000+am-an), d(1e+06))
c:
	*D(p.Add(a, u(l2))) = g
	c = 0
a:
	m.G0 = b + 16
	return c
f:
	if ag != 0 {
		c = e
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3080, 4)))
	if s == 0 {
		c = e
		goto a
	}
	as = *J(p.Add(a, v(u(l0))+2368))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 344, 8)))
	g = base.F64_convert_i64_u(as - at)
	goto c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *I(p.Add(a, v(u(l1))+8))
	H = *I(p.Add(a, u(l1)))
	K = *I(p.Add(a, v(u(l1))+4))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i, i) i)(m, l, H, K, 79633, 9)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O == 0 {
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6072, 8)))
		g = base.F64_convert_i64_u(ao)
		goto c
	}
	n = *I(p.Add(a, v(u(l1))+8))
	Q = *I(p.Add(a, u(l1)))
	R = *I(p.Add(a, v(u(l1))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 12, 4)))
	U = m.T0[T].(func(*base.Module, i, i, i, i, i) i)(m, n, Q, R, 474511, 13)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U == 0 {
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6080, 8)))
		g = base.F64_convert_i64_u(ap)
		goto c
	}
	o = *I(p.Add(a, v(u(l1))+8))
	W = *I(p.Add(a, u(l1)))
	X = *I(p.Add(a, v(u(l1))+4))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i, i, i, i) i)(m, o, W, X, 462091, 14)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3080, 4)))
	if q == 0 {
		c = e
		goto a
	}
	aq = *J(p.Add(a, v(u(l0))+2360))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 336, 8)))
	g = base.F64_convert_i64_u(aq - ar)
	goto c
h:
	r = *I(p.Add(a, v(u(l1))+8))
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, v(u(l1))+4))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i, i, i) i)(m, r, ac, ad, 79643, 10)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	goto f
g:
	return 0
}
func Fn65193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, d, D, ae, e, af, E, ag, F, ah, G, K, t, L, ai, aj i
	var c, w, ak, al, am, an, ao, ap, x, aq, ar, as, at, y, au, N i
	var av, aw, f, ax, O, ay, az, P, o, z, aA, g, Q, R, A, aB i
	var S, aC, aD, aE, T, V, W, X, l, Y, aF, k, aG, Z, aH, aa i
	var aI, ab, ac, q, r, s, C, aJ, n i
	var aK, aL, aM, aN j
	ad = m.G0
	d = ad - 16
	m.G0 = d
	if l3 != 0 {
		goto l
	}
	if l4 < 0 {
		goto f
	}
l:
	D = 0
	ae = m.G0
	e = ae - 32
	m.G0 = e
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = D
	E = Fn9069(m, af, 3, e+16)
	a = m.M
	if D <= E {
		goto m
	}
	K = -1
n:
	m.G0 = e + 32
	if K == 0 {
		goto f
	}
	n = 1
a:
	m.G0 = d + 16
	return n
f:
	t = m.G4
	L = -1
o:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = m.G0
	c = aj - 112
	m.G0 = c
	base.MemoryFill(m, c+2, i(0), i(110))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if u(l2) < 16 {
		goto g
	}
	if w&65535 != 1 {
		goto g
	}
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(ak)
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
	am = Fn9318(m, al)
	a = m.M
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(am)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 4))) = an
h:
	N = Fn9182(m, ai, c+2)
	a = m.M
	if N != 0 {
		goto p
	}
	f = 0
q:
	m.G0 = c + 112
	if -1 < f {
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if ax != 27 {
		goto i
	}
	O = L + 1
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if O < ay {
		L = O
		goto o
	}
i:
	if l5 == 0 {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(base.B2i32(f == 0))
r:
	az = base.B2i32(f == -1)
	if f == -1 {
		goto s
	}
	X = l3 ^ 1
	l = f
t:
	if l4 < 0 {
		q = l
		goto b
	}
	if X == 0 {
		q = l
		goto b
	}
	if l != 0 {
		q = l
		goto b
	}
	Y = 0
	aF = m.G0
	k = aF - 32
	m.G0 = k
	aG = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = Y
	Z = Fn9069(m, aG, 3, k+16)
	a = m.M
	if Y <= Z {
		goto u
	}
	ac = -1
v:
	m.G0 = k + 32
	if ac != 0 {
		n = 1
		goto a
	}
	q = 0
b:
	r = az
	s = q
c:
	if l3 == 0 {
		goto j
	}
	if r == 0 {
		goto j
	}
	C = 0
	if l5 == C {
		n = C
		goto a
	}
	aJ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(aJ)
	n = C
	goto a
m:
	ag = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(e))) = E | 4
	F = -1
	ah = Fn9069(m, ag, 4, e)
	a = m.M
	if ah == F {
		goto w
	}
	G = 0
x:
	K = G
	goto n
w:
	G = F
	goto x
k:
	f = -1
	goto q
d:
	aw = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aw+28)), 0, 4))) = 65535
	goto k
g:
	if u(l2) < 32 {
		goto y
	}
	if w&65535 == 2 {
		ao = 2
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(ao)
		ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 2))))
		x = 16
		aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1+x)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 8))) = aK
		aq = Fn9318(m, ap)
		a = m.M
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(aq)
		aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 8))) = aL
		ar = *I(p.Add(a, v(u(l1))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 4))) = base.I32_rotr(ar, x)
		as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 26, 4))) = base.I32_rotr(as, x)
		goto h
	}
y:
	if u(l2) < 3 {
		goto d
	}
	if w&65535 != 3 {
		goto d
	}
	at = 3
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(at)
	y = l2 + -2
	if 107 < u(y) {
		goto d
	}
	if y == 0 {
		goto z
	}
	base.MemoryCopy(m, c+4, l1+2, y)
z:
	au = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2+l2)), 0, 1))) = b(au)
	goto h
p:
	av = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(av+28)), 0, 4))) = N
	goto k
s:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if P != 26 {
		goto A
	}
	o = 1
B:
	z = -1
	if l3 != 0 {
		r = o
		s = z
		goto c
	}
	if o == 0 {
		r = o
		s = z
		goto c
	}
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = 0
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*U(p.Add(a, v(u(g))+8)) = u(aM)
	aN = j(base.Ui64(j(8590065665)) >> (uint(base.I64_extend_i32_u(i(32))) % 64))
	*H(p.Add(a, v(u(g))+12)) = h(aN)
	Q = m.G4
	R = -1
C:
	A = Fn9072(m, g+8, 1, l4)
	a = m.M
	if -1 < A {
		goto D
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if aB != 27 {
		goto e
	}
	S = R + 1
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if S < aC {
		R = S
		goto C
	}
e:
	m.G0 = g + 16
	if A != 1 {
		r = 1
		s = z
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 4
	if l5 == 0 {
		goto E
	}
	aD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(aD)
E:
	aE = *I(p.Add(a, u(l0)))
	T = Fn9082(m, aE, 2147483647, 11, d+12, d+8)
	a = m.M
	if T != 0 {
		W = T
		goto F
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, u(t))) = V
	W = base.B2i32(V != 0)
F:
	X = 1
	l = W
	goto t
A:
	o = base.B2i32(P == 7)
	goto B
D:
	if A != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 73
	goto e
u:
	aH = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(k))) = Z & 2147483643
	aa = -1
	aI = Fn9069(m, aH, 4, k)
	a = m.M
	if aI == aa {
		goto G
	}
	ab = 0
H:
	ac = ab
	goto v
G:
	ab = aa
	goto H
j:
	n = base.B2i32(s != 0)
	goto a
}
func Fn65372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, d, K, g, L, N, o, b, h, j, q, z, k, r, c, e i
	var A, s, t, C, l, n, D, E, F, G, w, x, f, H, J i
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = y
	d = l1 + l2
	if l2 == y {
		b = l1
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = l1
g:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(K+1+L)), 0, 1))))
	if N&8 == 0 {
		b = g
		goto a
	}
	o = g + 1
	if u(o) < u(d) {
		g = o
		goto g
	}
	b = o
a:
	if b == d {
		goto b
	}
	h = base.I32_div_u_s(i(-1), l3)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	q = b + (base.B2i32(j == 45) | base.B2i32(j == 43))
	if q != d {
		goto h
	}
	w = 1
	x = d
	f = 0
i:
	if x == q {
		goto b
	}
	if l4 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = x
j:
	if j != 45 {
		goto k
	}
	if base.B2i32(u(f) < 2147483649)&w != 0 {
		goto c
	}
	H = -2147483648
l:
	*I(p.Add(a, u(l5))) = 68
	return H
b:
	*I(p.Add(a, u(l5))) = 18
	if l4 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = l1
m:
	return 0
h:
	z = 0
	k = q
	r = z
	c = z
n:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	A = e + -48
	if u(A&255) < 10 {
		s = A
		goto d
	}
	if 25 < u((e+-65)&255) {
		goto o
	}
	s = e + -55
d:
	t = s & 255
	if l3 <= t {
		goto e
	}
	C = 1
	if u(c) <= u(h) {
		goto p
	}
	l = C
	n = c
f:
	D = k + 1
	if D != d {
		k = D
		r = l
		c = n
		goto n
	}
	E = b + (l1 + l2 - b)
	F = n
	G = l
q:
	w = base.B2i32(G == 0)
	x = E
	f = F
	goto i
e:
	E = k
	F = c
	G = r
	goto q
o:
	if 25 < u((e+-97)&255) {
		goto e
	}
	s = e + -87
	goto d
p:
	if c != h {
		goto r
	}
	if u(h*l3^-1) < u(t) {
		l = C
		n = h
		goto f
	}
r:
	l = r
	n = c*l3 + t
	goto f
c:
	if j == 45 {
		goto s
	}
	J = f
t:
	return J
k:
	if base.B2i32(-1 < f)&w != 0 {
		goto c
	}
	H = 2147483647
	goto l
s:
	J = 0 - f
	goto t
}
func Fn65431(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, j, k, t, w, x, y, z, Q, A, C, R, l, b, n i
	var S, D, E, o, e, F, q, T, U, V, W, X, Y, G, Z, f i
	var H, K, aa, L, r, ab, ac, ad, ae, N, af, ag, ah, ai, s, O i
	var c, g, aj, ak, h, al, am i
	P = m.G0
	d = P - 16
	m.G0 = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if j != 0 {
		goto e
	}
	b = 0
c:
	if b == 15691144 {
		goto a
	}
	if b == 15995468 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if b == 15995376 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if n == 0 {
		r = b
		goto d
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	D = *I(p.Add(a, u(n)))
	if S == D {
		r = b
		goto d
	}
	E = 0
	o = b
	e = E
	F = D
	q = E
f:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+q)), 0, 1))))
	if T == 0 {
		f = o
		goto g
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U+e)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 24, 4)))
	m.T0[X].(func(*base.Module, i, i))(m, l1, V)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	G = *I(p.Add(a, v(u(l0))+52))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z+e)), 0, 4))) = 0
	f = G
g:
	H = q + 1
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, u(K)))
	if u(H) < u(aa-L) {
		o = f
		e = e + 4
		F = L
		q = H
		goto f
	}
	r = f
d:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 24, 4)))
	m.T0[ad].(func(*base.Module, i, i))(m, l1, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4))) = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 24, 4)))
	m.T0[ah].(func(*base.Module, i, i))(m, l1, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+52))
	O = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 20, 4))) = O
	c = *I(p.Add(a, v(u(s))+16))
	if c == O {
		h = s
		goto h
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if g == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	Fn9018(m, g, aj-g)
	a = m.M
i:
	Fn9018(m, c, 12)
	a = m.M
	ak = *I(p.Add(a, v(u(l0))+52))
	h = ak
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 0
	al = *I(p.Add(a, v(u(h))+4))
	*I(p.Add(a, v(u(l0))+52)) = al
	Fn9018(m, h, 92)
	a = m.M
	am = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = am & -257
a:
	m.G0 = d + 16
	return
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 28, 4)))
	if k == 0 {
		b = j
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = k
	t = d + 12
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if x == 0 {
		goto j
	}
	Fn65470(m, w, x)
	a = m.M
	y = *I(p.Add(a, u(t)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	Fn9018(m, z, Q-z)
	a = m.M
j:
	Fn9018(m, k, 12)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+52))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 4)))
	if C == 0 {
		l = A
		goto k
	}
	Fn9018(m, C, 4096)
	a = m.M
	R = *I(p.Add(a, v(u(l0))+52))
	l = R
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 8))) = 0
	b = l
	goto c
b:
	return
}
func Fn66191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, f, g, r, s, P, Q, R, T, e, t, V, w, W, x, y i
	var X, n, h, z, d, A, Y, k, Z, c, aa, b, ab, C, ac, D i
	var ad, E, ae, af, ag, ah, F, ai i
	var l, o, aj, ak, al, q, G, H, K, L, am, N j
	_ = Z
	O = m.G0
	f = O - 16
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if g != 1 {
		goto g
	}
	r = 8
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if s != 0 {
		goto h
	}
	P = Fn9012(m, 32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = P
i:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = l
	*I(p.Add(a, v(u(l0))+8)) = i(u(l0) >> 4)
	*I(p.Add(a, v(u(l0))+16)) = e
c:
	m.G0 = f + 16
	return
g:
	*I(p.Add(a, v(u(l0))+4)) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = V
	w = Fn66219(m, f+12, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = l1 << 2
	if x == 0 {
		goto j
	}
	base.MemoryFill(m, w, i(0), x)
j:
	*I(p.Add(a, v(u(l0))+16)) = w
	y = *I(p.Add(a, v(u(l0))+12))
	X = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+12)) = X
	if u(g) <= u(y) {
		goto k
	}
	o = base.I64_extend_i32_u(i(14735408))
	n = y
l:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(t+n<<2)), 0, 4)))
	z = h & 1
	if h == 0 {
		goto d
	}
	if z != 0 {
		goto d
	}
	d = h
m:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 19, 1))))
	Z = base.B2i32(k < 0)
	if k < 0 {
		goto n
	}
	c = d + 8
o:
	aa = *I(p.Add(a, v(u(d))+12))
	if k < 0 {
		goto p
	}
	b = k
q:
	if u(b) < 9 {
		goto r
	}
	if u(b) < 1025 {
		goto s
	}
	aj = Fn66367(m, o, c, b)
	a = m.M
	K = aj
t:
	af = *I(p.Add(a, v(u(l0))+4))
	L = (K + base.I64_extend_i32_u(b)) * 3432918353
	am = j(*U(p.Add(a, v(u(l0))+8)))
	N = 32
	Fn66192(m, l0, (af+-1)&base.I32_wrap_i64(j(v((L&4294967295^am^j(v(L)>>(uint(N)%64)))*-7046029254386353131)>>(uint(N)%64))), d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if A != 0 {
		d = A
		goto m
	}
e:
	F = n + 1
	if F != g {
		n = F
		goto l
	}
k:
	ai = *I(p.Add(a, v(u(l0))+20))
	if ai != 0 {
		goto c
	}
	Fn9018(m, t, g<<2)
	a = m.M
	goto c
h:
	R = Fn66127(m, s, 32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = R
		goto i
	}
a:
	return
d:
	if z == 0 {
		goto e
	}
	Fn66260(m, l0, h+-1, 28825)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
n:
	c = Y
	goto o
p:
	b = aa
	goto q
f:
	K = H
	goto t
b:
	G = (q + o) * 3432918353
	H = j(v(G)>>32) ^ G
	goto f
r:
	if u(b) < 4 {
		goto u
	}
	ak = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+b+-4)), 0, 4))))
	al = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))))
	q = ak<<(uint(base.I64_extend_i32_u(b<<3+-32))%64) | al
	goto b
s:
	ab = Fn66368(m, c, b)
	a = m.M
	q = base.I64_extend_i32_u(ab)
	goto b
u:
	if b == 0 {
		H = o
		goto f
	}
	C = i(u(b) >> 1)
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+C)), 0, 1))))
	D = 3
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	E = b + -1
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+E)), 0, 1))))
	q = base.I64_extend_i32_u(i(j(i(j(ac<<(uint(C<<(uint(D)%32))%32))|j(ad))) | j(ae<<(uint(E<<(uint(D)%32))%32))))
	goto b
}
func Fn66288(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, f, g, b, x, o, y, q, z, r, A, B, C, D, E, e i
	var h, k, F, G, l, H, K, L, s, N, c, d, O, n, t i
	var P, Q, R, S j
	w = m.G0
	f = w - 16
	m.G0 = f
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if g == 0 {
		goto d
	}
	b = l0 + 24
	if g == b {
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = g + x + -16
	*I(p.Add(a, v(u(l0))+4)) = o
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if y != 1 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+56)) = 2
f:
	c = g
	d = o
a:
	O = *I(p.Add(a, v(u(l0))+16))
	n = c - d + O
	*I(p.Add(a, v(u(l0))+16)) = n
	*I(p.Add(a, u(l0))) = d + n>>31&n
	t = c
g:
	m.G0 = f + 16
	return t
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 1
	N = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, u(l0))) = N
	t = 0
	goto g
e:
	q = *I(p.Add(a, v(u(l0))+4))
	P = *J(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 8)))
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = P
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if z < 1 {
		goto b
	}
h:
	r = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	C = m.T0[B].(func(*base.Module, i, i, i) i)(m, r, f+12, l0+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	if C == 0 {
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+64))
	e = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+64)) = E - e
	if e < 17 {
		goto k
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	R = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(l0))+40)) = R
	S = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = l0 + 40
	*I(p.Add(a, v(u(l0))+4)) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = S
	F = *I(p.Add(a, v(u(l0))+56))
	if u(F) < 2 {
		c = b
		d = k
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
	c = b
	d = k
	goto a
b:
	K = *I(p.Add(a, v(u(l0))+56))
	if K != 2 {
		goto l
	}
	L = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+56)) = L - g
l:
	*J(p.Add(a, v(u(l0))+8)) = 0
	s = l0 + 40
	*I(p.Add(a, v(u(l0))+4)) = s
	c = b
	d = s
	goto a
j:
	*I(p.Add(a, v(u(l0))+64)) = 0
	goto b
c:
	if e == 0 {
		goto m
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	base.MemoryCopy(m, l0+40, G, e)
m:
	l = b + e
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, v(u(l0))+8)) = b
	H = *I(p.Add(a, v(u(l0))+56))
	if u(H) < 2 {
		c = b
		d = l
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = 1
	c = b
	d = l
	goto a
i:
	return 0
k:
	if e < 1 {
		goto h
	}
	goto c
	goto c
}
func Fn66320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, c, A, q, R, T, U, r, C, s, g, V, D, E, t, F i
	var h, W, G, d, X, Y, Z, w, x, k, aa, H, K, y, L, f i
	var ab, l, ac, z, ad, ae, e, af, ag, N, n, ah, ai, o, aj, O i
	var ak, P, al, am, an, ao i
	var ap j
	_, _, _ = ac, aj, an
	Q = m.G0
	c = Q - 32
	m.G0 = c
	A = l0 << 3
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	R = *I(p.Add(a, u(l2)))
	if u(q) < u(R) {
		r = q
		goto b
	}
	T = Fn66231(m, l2, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
b:
	C = A | 2
	if 128 <= u(A) {
		goto c
	}
	t = r
	F = C
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(F)
	h = t + 1
	*I(p.Add(a, v(u(l2))+48)) = h
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if G < 0 {
		goto e
	}
	d = G
f:
	if d < 0 {
		goto g
	}
	X = *I(p.Add(a, u(l2)))
	if u(h) < u(X) {
		w = h
		goto h
	}
	Y = Fn66231(m, l2, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	w = Y
h:
	if 128 <= u(d) {
		goto i
	}
	y = w
	L = d
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(L)
	f = y + 1
	*I(p.Add(a, v(u(l2))+48)) = f
	ab = *I(p.Add(a, u(l1)))
	l = i(*S(p.Add(a, v(u(l1))+11)))
	ac = base.B2i32(l < 0)
	if l < 0 {
		goto k
	}
	z = l1
l:
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, v(u(l1))+4))
	if l < 0 {
		goto m
	}
	e = l
n:
	if e <= ad-f {
		goto o
	}
	af = Fn66232(m, l2, z, e, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	N = af
p:
	*I(p.Add(a, v(u(l2))+48)) = N
	m.G0 = c + 32
	return
a:
	return
c:
	s = r
	g = C
q:
	V = g | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(V)
	D = s + 1
	E = i(u(g) >> 7)
	if 16383 < u(g) {
		s = D
		g = E
		goto q
	}
	t = D
	F = E
	goto d
g:
	n = Fn66326(m, base.I64_extend_i32_u(d), 2147483647, 367188)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	aj = base.B2i32(o < 0)
	if o < 0 {
		goto r
	}
	O = o
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = O
	ak = *I(p.Add(a, u(n)))
	if o < 0 {
		goto t
	}
	P = n
u:
	*I(p.Add(a, v(u(c))+16)) = P
	ap = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = ap
	al = Fn66344(m, c+24, 514232, 494, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn66345(m, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = W
	goto f
i:
	x = w
	k = d
v:
	aa = k | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(aa)
	H = x + 1
	K = i(u(k) >> 7)
	if 16383 < u(k) {
		x = H
		k = K
		goto v
	}
	y = H
	L = K
	goto j
k:
	z = ab
	goto l
o:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, f, z, e)
w:
	N = f + e
	goto p
m:
	e = ae
	goto n
r:
	O = ai
	goto s
t:
	P = ak
	goto u
}
