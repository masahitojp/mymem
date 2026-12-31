package p157

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p156"
	"sync/atomic"
	p "unsafe"
)

func Fn875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, d, g, h, z, A, C, D, E, j, F, G, H, J i
	var K, L, k, l, N, n, O, P, o, q, Q, R, r, S, T, s i
	var t, U, e, V, W, c, X, Y, Z, aa, w, ab, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	d = y & 8
	if d != 0 {
		goto e
	}
	g = *I(p.Add(a, u(f)))
	if g < 772 {
		goto e
	}
	if g == 65536 {
		goto e
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch h + -1 {
	case 0:
		goto p
	case 1, 5, 6, 8, 9, 10, 11:
		goto a
	case 2:
		goto q
	case 3, 4:
		goto r
	case 7:
		goto s
	case 12:
		goto t
	default:
	}
	switch h + -42 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
a:
	Fn2571(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	Fn2573(m, 522379, 423, 265867)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	w = 0
	Fn863(m, l0, 10, 244, w, w)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	return 0
c:
	*I(p.Add(a, v(u(l0))+116)) = b
	return 1
i:
	b = 12
	goto c
e:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch j + -1 {
	case 0:
		goto w
	case 1, 8, 11, 13, 14, 15, 16, 17, 18:
		goto b
	case 2:
		goto x
	case 3, 4:
		goto y
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 12:
		goto C
	case 19:
		goto D
	default:
	}
	if j != 50 {
		goto b
	}
	if l1 != 2 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 3
	return 1
p:
	if l1 != 4 {
		goto E
	}
	b = 10
	goto c
v:
	if l1 == 20 {
		goto i
	}
	goto a
r:
	if l1 != 15 {
		goto a
	}
	b = 43
	goto c
j:
	b = 4
	goto c
s:
	if l1 != 11 {
		goto a
	}
	goto j
u:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if z == 0 {
		goto F
	}
	if l1 != 20 {
		goto a
	}
	goto i
q:
	if l1 != 8 {
		goto a
	}
	b = 42
	goto c
t:
	if l1 != 2 {
		goto a
	}
	b = 3
	goto c
F:
	switch l1 + -11 {
	case 0:
		goto j
	default:
		goto a
	case 2:
		b = 8
		goto c
	}
E:
	if l1 == 13 {
		goto G
	}
	if l1 != 24 {
		goto a
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if A&32 != 0 {
		goto a
	}
	b = 49
	goto c
G:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if C != 1 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+2284)) = 4
	D = Fn972(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
	if D == 0 {
		goto a
	}
	b = 8
	goto c
d:
	return 0
b:
	if l1 != 257 {
		goto a
	}
	if d == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+52)) = 3
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = e
	if l0 == e {
		c = e
		goto k
	}
	V = *I(p.Add(a, u(l0)))
	if V != 0 {
		c = e
		goto k
	}
	W = *I(p.Add(a, v(u(l0))+40))
	c = W
k:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, v(u(c))+28)) = X & -16
	Y = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(c))+28)) = Y | 9
	return 0
w:
	if l1 != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 45
	return 1
B:
	if l1 != 20 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 12
	return 1
A:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 11
	return 1
D:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if U == 0 {
		goto H
	}
	if l1 != 4 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 10
	return 1
l:
	*I(p.Add(a, v(u(l0))+116)) = 9
	return 1
z:
	if l1 != 14 {
		goto b
	}
	goto l
I:
	S = *I(p.Add(a, v(u(l0))+36))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	t = 0
	if (base.B2i32(S < 769)|base.B2i32(s&4 == t))&base.B2i32(s&80 == t) == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 8
	return 1
m:
	*I(p.Add(a, v(u(l0))+116)) = 7
	return 1
J:
	if l1 != 12 {
		goto b
	}
	goto m
g:
	switch l1 + -13 {
	case 0:
		goto I
	case 1:
		goto l
	default:
		goto b
	}
f:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	if r&422 != 0 {
		goto J
	}
	if l1 != 12 {
		goto g
	}
	if r&72 != 0 {
		goto m
	}
	goto g
y:
	if l1 != 22 {
		goto f
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2084, 4)))
	if Q == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+116)) = 6
	return 1
x:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if F == 0 {
		goto K
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4)))
	if G == 0 {
		goto L
	}
	if l1 != 4 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 10
	return 1
C:
	if l1 == 2 {
		*I(p.Add(a, v(u(l0))+116)) = 3
		return 1
	}
	if l1 != 3 {
		goto b
	}
	if d == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 2
	return 1
K:
	if l1 != 3 {
		goto n
	}
	if d == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+116)) = 2
	return 1
L:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 11
	return 1
n:
	H = *I(p.Add(a, v(u(l0))+36))
	if H < 769 {
		goto h
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2172, 4)))
	if J == 0 {
		goto h
	}
	if l1 != 257 {
		goto h
	}
	K = *I(p.Add(a, v(u(l0))+1880))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 732, 4)))
	if L != 0 {
		*I(p.Add(a, v(u(l0))+116)) = 11
		k = 1
		*I(p.Add(a, v(u(l0))+936)) = k
		return k
	}
h:
	l = *I(p.Add(a, v(u(l0))+604))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 1))))
	if N&84 != 0 {
		goto M
	}
	if l1 != 11 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 4
	return 1
M:
	n = *I(p.Add(a, v(u(l))+16))
	if n&422 != 0 {
		goto N
	}
	if l1 != 12 {
		goto O
	}
	if n&72 != 0 {
		goto o
	}
O:
	switch l1 + -13 {
	case 0:
		goto P
	case 1:
	default:
		goto b
	}
	*I(p.Add(a, v(u(l0))+116)) = 9
	return 1
P:
	O = *I(p.Add(a, v(u(l0))+36))
	P = *I(p.Add(a, v(u(l0))+604))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	q = 0
	if (base.B2i32(O < 769)|base.B2i32(o&4 == q))&base.B2i32(o&80 == q) == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 8
	return 1
o:
	*I(p.Add(a, v(u(l0))+116)) = 7
	return 1
N:
	if l1 != 12 {
		goto b
	}
	goto o
H:
	if l1 != 257 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 11
	return 1
}
func Fn877(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, A, C, f, g, D, E, h, F, G, H, K, k, l, L, N i
	var O, n, P, Q, R, S, T, U, V, b, W, X, Y, Z, aa, ab i
	var ac, o, ad, d, ae, af, q, ag, ah, ai, aj, r, ak, al, am, s i
	var an, ao, ap, t, w, aq, x, ar, y, as, at, au, av, z, aw, ax i
	var ay, az, c i
	var aA, aB, aC, aD, aE j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 1))))
	if C&8 != 0 {
		goto g
	}
	f = *I(p.Add(a, u(e)))
	if f < 772 {
		goto g
	}
	if f == 65536 {
		goto g
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch g + -1 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 8, 10, 12, 15, 18:
		goto m
	case 7:
		goto n
	case 9, 19:
		goto c
	case 11:
		goto o
	case 13, 14:
		goto p
	case 16:
		goto q
	case 17:
		goto d
	default:
	}
	switch g + -47 {
	case 0, 2:
		goto c
	default:
	case 4:
		goto r
	case 5:
		goto d
	}
m:
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn2573(m, 522379, 451, 265770)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	h = 0
	Fn863(m, l0, 80, 786691, h, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	return 0
e:
	return 2
h:
	*I(p.Add(a, v(u(l0))+116)) = c
	return c
c:
	c = 1
	goto h
a:
	return 1
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	switch d {
	case 0:
		goto i
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4, 5, 6, 7, 8, 10, 11, 15, 19:
		goto v
	case 9:
		goto w
	case 12:
		goto x
	case 13:
		goto y
	case 14:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 20:
		goto D
	default:
	}
	if d == 45 {
		goto E
	}
	if d == 50 {
		goto F
	}
v:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn2573(m, 522379, 556, 265698)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	q = 0
	Fn863(m, l0, 80, 786691, q, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return 0
l:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2280, 4)))
	if ad == -1 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+116)) = 47
	goto a
q:
	*I(p.Add(a, v(u(l0))+116)) = 20
	goto a
p:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if ac == 1 {
		goto G
	}
	o = 20
H:
	*I(p.Add(a, v(u(l0))+116)) = o
	return 1
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if Z != 0 {
		goto I
	}
	*I(p.Add(a, v(u(l0))+116)) = 20
	goto a
r:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2204, 4)))
	if X != 2 {
		goto d
	}
	Y = i(*B(p.Add(a, v(u(l0))+221)))
	if Y&32 != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+116)) = 52
	goto a
o:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	switch Q + -3 {
	case 0, 4:
		b = 51
		goto f
	default:
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if R&16 == 0 {
		goto j
	}
	S = *I(p.Add(a, v(u(l0))+1840))
	if S != 0 {
		goto j
	}
	b = 18
f:
	*I(p.Add(a, v(u(l0))+116)) = b
	aA = Fn4041(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+88)) = aA
	goto a
n:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if G != 4 {
		goto J
	}
	H = i(*B(p.Add(a, v(u(l0))+2252)))
	if H != 0 {
		goto K
	}
	K = *I(p.Add(a, v(u(l0))+2232))
	if K != 0 {
		k = 15
		goto L
	}
K:
	k = 14
L:
	*I(p.Add(a, v(u(l0))+116)) = k
	goto a
b:
	return 0
J:
	l = 1
	L = i(*B(p.Add(a, v(u(l0))+72)))
	if L&l != 0 {
		c = l
		goto h
	}
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	Fn2573(m, 522379, 468, 265770)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	n = 0
	Fn863(m, l0, 80, 786691, n, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	return 0
j:
	T = *I(p.Add(a, v(u(l0))+640))
	if T == 0 {
		b = 20
		goto f
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 1))))
	if U != 0 {
		goto M
	}
	V = *I(p.Add(a, v(u(l0))+2232))
	if V != 0 {
		b = 15
		goto f
	}
M:
	b = 14
	goto f
I:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 1))))
	if aa != 0 {
		goto N
	}
	ab = *I(p.Add(a, v(u(l0))+2232))
	if ab != 0 {
		*I(p.Add(a, v(u(l0))+116)) = 15
		goto a
	}
N:
	*I(p.Add(a, v(u(l0))+116)) = 14
	goto a
G:
	o = 17
	goto H
E:
	z = 1
	aw = Fn162(m, l0, z)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		c = z
		goto h
	}
	ay = Fn932(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		goto O
	}
	return 0
x:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if av == 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+116)) = 18
	goto a
D:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4)))
	if au == 0 {
		goto e
	}
	goto c
C:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if as != 1 {
		goto P
	}
	*I(p.Add(a, v(u(l0))+116)) = 13
	return 1
B:
	*I(p.Add(a, v(u(l0))+116)) = 18
	goto a
A:
	w = 18
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if aq == 1 {
		goto Q
	}
	x = w
R:
	ar = *I(p.Add(a, v(u(l0))+220))
	if ar&16 != 0 {
		goto S
	}
	y = x
T:
	*I(p.Add(a, v(u(l0))+116)) = y
	return 1
z:
	*I(p.Add(a, v(u(l0))+116)) = 16
	goto a
w:
	aE = Fn4041(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+88)) = aE
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4)))
	if ap != 0 {
		goto U
	}
	t = 16
V:
	*I(p.Add(a, v(u(l0))+116)) = t
	goto a
t:
	*I(p.Add(a, v(u(l0))+116)) = 13
	goto a
F:
	aD = Fn4041(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+80)) = aD
	goto e
u:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if al&16 == 0 {
		goto W
	}
	am = *I(p.Add(a, v(u(l0))+164))
	if am != 7 {
		s = 18
		goto X
	}
W:
	s = 13
X:
	*I(p.Add(a, v(u(l0))+116)) = s
	goto a
y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if ai != 2 {
		goto k
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 221, 1))))
	if aj&32 != 0 {
		goto k
	}
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 8)))
	if aB&1048576 == 0 {
		goto Y
	}
	r = 18
Z:
	*I(p.Add(a, v(u(l0))+116)) = r
	goto a
i:
	*I(p.Add(a, v(u(l0))+116)) = 13
	goto a
s:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2276, 4)))
	if ah == 0 {
		goto e
	}
	goto i
k:
	aC = Fn4041(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*J(p.Add(a, v(u(l0))+80)) = aC
	return 2
Y:
	r = 50
	goto Z
U:
	t = 14
	goto V
Q:
	x = 17
	goto R
S:
	y = w
	goto T
P:
	at = *I(p.Add(a, v(u(l0))+164))
	if at == 2 {
		*I(p.Add(a, v(u(l0))+116)) = 50
		goto a
	}
	*I(p.Add(a, v(u(l0))+116)) = 20
	goto a
O:
	*I(p.Add(a, v(u(l0))+116)) = 13
	goto a
}
func Fn1907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var G, H, J, h, K, j, L, N, O, P, Q, q, R, S, T, U i
	var V, W, X, e, Y, Z, r, aa, ab, ac, s, ad, t, ae, l, af i
	var ag, ah, n, o, ai, aj, ak, al, am, an, ao, w, ap, aq, ar, as i
	var at, au, x, y, av, z, aw, ax, ay, az, aA, A, aB, aC, aD, B i
	var C, aE, aF, b, c, aG, aH, D, f, E, aI, aJ, g, aK, aL, aM i
	var aN, d, F, aO i
	if l0 != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 530143, 298, 536431)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 134
c:
	F = 0
	Fn2574(m, 16, d, F, F)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 0
h:
	return 1
p:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	switch J + -2 {
	case 0:
		goto q
	default:
		j = 0
	case 2:
		h = 9400592
		goto e
	case 4:
		goto r
	}
s:
	if j == 0 {
		goto t
	}
	L = Fn3814(m, l1, l2, 99345, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto u
	}
t:
	Fn2571(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn2573(m, 530143, 308, 536431)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = 104
		goto c
	}
a:
	return 0
u:
	Q = *I(p.Add(a, v(u(l0))+20))
	if Q&1 != 0 {
		goto v
	}
	q = 87522
w:
	R = Fn3814(m, l1, l2, 353921, q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 530143, 317, 536431)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = 102
	goto c
e:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = K
	goto s
r:
	h = 9400608
	goto e
q:
	h = 9400600
	goto e
x:
	V = *I(p.Add(a, v(u(l0))+24))
	W = Fn3812(m, l1, l2, 87509, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto y
	}
	return 0
v:
	q = 367676
	goto w
y:
	e = *I(p.Add(a, v(u(l0))+16))
	if l1 == 0 {
		goto z
	}
	if e != 0 {
		goto i
	}
z:
	Y = *I(p.Add(a, u(l0)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	switch Z + -406 {
	case 0:
		r = 449148
		goto j
	case 1:
		goto A
	default:
		b = 103
		c = 180
	}
b:
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 530143, c, 536406)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = b
	goto c
i:
	D = 0
	if e < 1 {
		g = D
		goto k
	}
	f = -664
B:
	E = f + 8
	if E == 0 {
		g = D
		goto k
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[0]))), 0, 4)))
	if aI != e {
		f = E
		goto B
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[1]))), 0, 4)))
	g = aJ
k:
	if g == 0 {
		goto C
	}
	aK = Fn3814(m, l1, l2, 240467, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto h
	}
C:
	Fn2571(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2573(m, 530143, 345, 536431)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = 141
	goto c
d:
	if e == 0 {
		goto h
	}
	goto i
j:
	aa = Fn3819(m, l2, 253066)
	a = m.M
	ab = Fn3819(m, l2, 544487)
	a = m.M
	ac = Fn3819(m, l2, 535591)
	a = m.M
	if l1 != 0 {
		goto f
	}
	if aa != 0 {
		goto f
	}
	if ab != 0 {
		goto f
	}
	if ac == 0 {
		goto l
	}
f:
	s = Fn1423(m, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = Fn1423(m, l5)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	l = Fn1423(m, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if l != 0 {
		goto D
	}
	b = 524291
	c = 193
	goto b
A:
	r = 449123
	goto j
l:
	ao = Fn3819(m, l2, 235213)
	a = m.M
	if l1|ao == 0 {
		goto m
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if w != 0 {
		goto E
	}
	b = 122
	c = 214
	goto b
D:
	ag = Fn2057(m, l0, s, t, l, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		b = 141
		c = 198
		goto b
	}
	n = 524303
	o = 204
	ai = Fn3817(m, l1, l2, 253066, s)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		b = n
		c = o
		goto b
	}
	ak = Fn3817(m, l1, l2, 544487, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = n
		c = o
		goto b
	}
	am = Fn3817(m, l1, l2, 535591, l)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		b = n
		c = o
		goto b
	}
	goto l
m:
	ar = Fn3819(m, l2, 390052)
	a = m.M
	if l1|ar == 0 {
		goto n
	}
	as = Fn3814(m, l1, l2, 390052, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto n
	}
	b = 524303
	c = 229
	goto b
E:
	ap = Fn3817(m, l1, l2, 235213, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto m
	}
	b = 524303
	c = 219
	goto b
n:
	au = Fn3819(m, l2, 209019)
	a = m.M
	if l1|au == 0 {
		goto o
	}
	x = 173
	y = *I(p.Add(a, v(u(l0))+4))
	av = *I(p.Add(a, v(u(l0))+28))
	if y != 0 {
		goto F
	}
	b = x
	c = 241
	goto b
o:
	aA = Fn3819(m, l2, 208482)
	a = m.M
	if l1|aA == 0 {
		goto g
	}
	A = *I(p.Add(a, v(u(l0))+12))
	if A == 0 {
		goto g
	}
	aB = Fn3817(m, l1, l2, 208482, A)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto g
	}
	b = 524303
	c = 264
	goto b
F:
	z = Fn2093(m, l0, y, av, l6, l5)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if z == 0 {
		b = x
		c = 246
		goto b
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ay = Fn3815(m, l1, l2, 209019, ax, z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto o
	}
	b = 524303
	c = 252
	goto b
g:
	aD = Fn3819(m, l2, 484675)
	a = m.M
	if l1|aD == 0 {
		goto d
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if B == 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	aE = Fn3815(m, l1, l2, 484675, B, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto d
	}
	b = 524303
	c = 279
	goto b
}
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, e, R, S, h, T, f, U, V, W, w, X, j, Y, Z, k i
	var aa, ab, l, x, ac, d, ad, y, z, ae, af, n, ag, ah, A, C i
	var ai, D, aj, ak, o, al, c, am, E, an, g, F, G, ao, ap, q i
	var aq, ar, H, as, J, at, au, av, K, L, N, aw, ax, r, ay, az i
	var aA, O, aB, s, aC, aD, aE, aF, aG, P, aH, aI, aJ, t, aK, aL i
	var b i
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if -1 < l4 {
		goto h
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 530709, 1137, 377904)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 221, h, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = h
b:
	m.G0 = e + 16
	return b
h:
	if l2 == 0 {
		goto i
	}
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if U == f {
		goto j
	}
	Fn2571(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn2573(m, 530709, 1150, 377904)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 6, 148, w, w)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		b = f
		goto b
	}
a:
	return 0
k:
	Fn3552(m, 1429015, 530709, 1212)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2571(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn2573(m, 530709, 1144, 377904)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 786690, t, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = t
	goto b
j:
	j = *I(p.Add(a, u(l0)))
	if j != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 530709, 1155, 377904)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 131, k, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = k
	goto b
l:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 68, 4)))
	if ab == 0 {
		goto m
	}
	l = 0
	if l0 == l {
		d = l
		goto c
	}
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		d = l
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	d = ac
c:
	ad = *I(p.Add(a, u(l0)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 88, 4)))
	if y == 0 {
		goto n
	}
	z = 0
	if z < d {
		goto o
	}
n:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 530709, 1164, 377904)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 189, n, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = n
	goto b
m:
	c = *I(p.Add(a, v(u(j))+4))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	E = *I(p.Add(a, u(l0)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 18, 1))))
	if an&16 == 0 {
		goto p
	}
	if c != 1 {
		goto d
	}
	if am&8192 != 0 {
		goto q
	}
	g = l4
r:
	F = 0
	G = l1 - l3
	if base.B2i32(l1 != l3)&base.B2i32(F < g)&(base.B2i32(u(G) < u(g))|base.B2i32(u(F-g) < u(G))) == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn2573(m, 530709, 1191, 377904)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	Fn2574(m, 6, 162, q, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = q
	goto b
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if d == 1 {
		goto s
	}
	A = d
t:
	C = m.T0[y].(func(*base.Module, i, i, i, i, i, i) i)(m, ah, l1, e+12, A+l4, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if C == 0 {
		b = z
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if -1 < D {
		goto u
	}
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 530709, 1173, 377904)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 189, o, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = o
	goto b
s:
	A = 0
	goto t
u:
	*I(p.Add(a, u(l2))) = D
	b = C
	goto b
p:
	if l4 != 0 {
		goto v
	}
	*I(p.Add(a, u(l2))) = 0
	b = 1
	goto b
d:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 28, 4)))
	H = m.T0[ar].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l3, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if -1 < H {
		goto w
	}
	J = 0
	*I(p.Add(a, u(l2))) = J
	b = J
	goto b
q:
	g = i(u(l4+7) >> 3)
	goto r
w:
	*I(p.Add(a, u(l2))) = H
	b = 1
	goto b
v:
	at = i(*B(p.Add(a, v(u(l0))+97)))
	if at&1 == 0 {
		goto x
	}
	au = Fn2727(m, l0, l1, l2, l3, l4)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = au
	goto b
x:
	if 33 <= u(c) {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if K == 0 {
		s = l1
		goto e
	}
	if l1 == l3 {
		goto y
	}
	L = 0
	N = l1 - l3
	if base.B2i32(l1 != l3)&base.B2i32(L < c)&(base.B2i32(u(N) < u(c))|base.B2i32(u(L-c) < u(N))) == 0 {
		goto z
	}
y:
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 530709, 1218, 377904)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 6, 162, r, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b = r
	goto b
e:
	aC = Fn2727(m, l0, s, l2, l3, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = f
		goto b
	}
	if u(c) < 2 {
		goto f
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	if aE != 0 {
		goto f
	}
	aF = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = aF - c
	*I(p.Add(a, v(u(l0))+104)) = 1
	if c == 0 {
		goto g
	}
	aG = *I(p.Add(a, u(l2)))
	base.MemoryCopy(m, l0+112, s+aG, c)
g:
	P = 1
	if K == 0 {
		b = P
		goto b
	}
	aH = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = aH + c
	b = P
	goto b
z:
	if u(l4&(0-c)) <= u(c^2147483647) {
		goto A
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 530709, 1231, 377904)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	O = 0
	Fn2574(m, 6, 202, O, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = 0
	goto b
A:
	if c == 0 {
		goto B
	}
	base.MemoryCopy(m, l1, l0+112, c)
B:
	s = l1 + c
	goto e
f:
	*I(p.Add(a, v(u(l0))+104)) = 0
	goto g
}
func Fn3358(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, c, o, ad, ae, af, ag, f, ah, b, ai, q, r, aj, ak, s i
	var t, al, w, x, am, an, y, ao, ap, d, g, aq, z, A, B, ar i
	var C, as, D, at, au, h, av, E, F, G, aw, H, ax, K, ay, az i
	var k, aA, L, N, O, aB, P, aC, Q, aD, aE, l, aF, R, S, T i
	var aG, V, aH, W, aI, aJ, X, aK, Y, aL, aM, aN, n, Z, aO, aP i
	var aa, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, ab, a2, e i
	var a3 j
	_, _, _, _, _, _ = ao, aq, av, aA, aF, aV
	ac = m.G0
	c = ac - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if o == 0 {
		goto f
	}
	ad = Fn2429(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn2573(m, 531420, 460, 241006)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 524326, f, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = f
e:
	m.G0 = c + 16
	return e
f:
	b = Fn3731(m, 92, 531420, 464)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	e = 0
	goto e
a:
	return 0
g:
	q = 0
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if r == q {
		s = q
		goto h
	}
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, r, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < aj) == 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(l0))+72))
	s = ak
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = s
	t = 0
	*I(p.Add(a, v(u(b))+8)) = t
	a3 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = a3
	al = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(b))+12)) = al
	w = *I(p.Add(a, v(u(l0))+8))
	if w == t {
		goto i
	}
	x = Fn3747(m, w, 531420, 477)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = x
	if x == 0 {
		goto b
	}
i:
	an = *I(p.Add(a, v(u(l0))+60))
	*I(p.Add(a, v(u(b))+60)) = an
	y = *I(p.Add(a, v(u(l0))+16))
	if y == 0 {
		goto j
	}
	ao = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, y, i(24), 4))), base.Ui32(i(1))))
	ap = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(b))+16)) = ap
j:
	d = *I(p.Add(a, u(l0)))
	if d&2048 == 0 {
		goto k
	}
	g = *I(p.Add(a, v(u(l0))+20))
	if g != 0 {
		*I(p.Add(a, v(u(b))+20)) = g
		aq = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(16), 4))), base.Ui32(i(1))))
	}
	z = *I(p.Add(a, v(u(l0))+24))
	if z == 0 {
		goto d
	}
	A = *I(p.Add(a, v(u(l0))+20))
	if A == 0 {
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	if B != 0 {
		goto l
	}
	ar = *I(p.Add(a, v(u(b))+24))
	D = ar
m:
	if D != 0 {
		goto c
	}
	at = *I(p.Add(a, v(u(b))+20))
	Fn2913(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 0
b:
	ab = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = ab
	Fn3351(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = ab
	goto e
c:
	e = b
	goto e
d:
	X = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(b))+64)) = X
	aK = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, v(u(b))+68)) = aK
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if Y != 0 {
		goto n
	}
	n = X
	Z = 0
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = Z
	if n != 0 {
		goto p
	}
	aO = *I(p.Add(a, u(b)))
	if aO != 0 {
		goto b
	}
	aP = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aP
	aa = *I(p.Add(a, v(u(l0))+72))
	if aa == 0 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l0))+4))
	aR = *I(p.Add(a, v(u(l0))+8))
	aS = Fn3228(m, aa, aQ, c+12, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	aU = *I(p.Add(a, v(u(c))+12))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, aU, i(24), 4))), base.Ui32(i(1))))
	aW = *I(p.Add(a, v(u(b))+16))
	Fn2977(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(b))+16)) = aY
	goto c
k:
	if d&49648 == 0 {
		goto q
	}
	h = *I(p.Add(a, v(u(l0))+20))
	if h != 0 {
		*I(p.Add(a, v(u(b))+20)) = h
		av = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(16), 4))), base.Ui32(i(1))))
	}
	E = *I(p.Add(a, v(u(l0))+24))
	if E == 0 {
		goto d
	}
	F = *I(p.Add(a, v(u(l0))+20))
	if F == 0 {
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 108, 4)))
	if G != 0 {
		goto r
	}
	aw = *I(p.Add(a, v(u(b))+24))
	K = aw
s:
	if K != 0 {
		goto c
	}
	ay = *I(p.Add(a, v(u(b))+20))
	Fn3384(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	goto b
l:
	C = m.T0[B].(func(*base.Module, i) i)(m, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = C
	D = C
	goto m
q:
	if d&1536 == 0 {
		goto t
	}
	k = *I(p.Add(a, v(u(l0))+20))
	if k != 0 {
		*I(p.Add(a, v(u(b))+20)) = k
		aA = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, k, i(16), 4))), base.Ui32(i(1))))
	}
	L = *I(p.Add(a, v(u(l0))+24))
	if L == 0 {
		goto d
	}
	N = *I(p.Add(a, v(u(l0))+20))
	if N == 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	if O != 0 {
		goto u
	}
	aB = *I(p.Add(a, v(u(b))+24))
	Q = aB
v:
	if Q != 0 {
		goto c
	}
	aD = *I(p.Add(a, v(u(b))+20))
	Fn2584(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	goto b
r:
	H = m.T0[G].(func(*base.Module, i) i)(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = H
	K = H
	goto s
t:
	if d&12288 == 0 {
		goto w
	}
	l = *I(p.Add(a, v(u(l0))+20))
	if l != 0 {
		*I(p.Add(a, v(u(b))+20)) = l
		aF = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(16), 4))), base.Ui32(i(1))))
	}
	R = *I(p.Add(a, v(u(l0))+24))
	if R == 0 {
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+20))
	if S == 0 {
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	if T != 0 {
		goto x
	}
	aG = *I(p.Add(a, v(u(b))+24))
	W = aG
y:
	if W != 0 {
		goto c
	}
	aI = *I(p.Add(a, v(u(b))+20))
	Fn2943(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+20)) = 0
	goto b
u:
	P = m.T0[O].(func(*base.Module, i) i)(m, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = P
	Q = P
	goto v
w:
	if d&6 != 0 {
		goto b
	}
	goto d
x:
	V = m.T0[T].(func(*base.Module, i) i)(m, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+24)) = V
	W = V
	goto y
n:
	aL = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, Y, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < aL) == 0 {
		goto b
	}
	aM = *I(p.Add(a, v(u(l0))+64))
	aN = *I(p.Add(a, v(u(l0))+76))
	n = aM
	Z = aN
	goto o
p:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, b, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 < a0 {
		goto c
	}
	goto b
	goto b
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var av, c, aw, ax, E, ay, o, Y, Z, aa, az, aA, ab, ac, ad, aB i
	var q, aC, t, F, aD, G, aE, ae, af, aF, ag, aG, H, aH, ah, ai i
	var aj, ak, K, aI, aJ, aK, aL, al, aM, aN, aO, aP, L, aQ, N, w i
	var O, P, f, g, k, Q, R, am, aR, aS, h, aT, aU, aV, an, aW i
	var aX, aY, aZ, a0, a1, a2, e, a3, T, a4, a5, ao, ap, aq, x, a6 i
	var a7, a8, a9, ba, bb, ar, bc, bd, as, y, U, be, z, A, C, D i
	var at, bf, V, d, bg, bh, bi, r, l, n, s, bj, bk, bl, bm, bn i
	var bo, au, bp, W i
	var X, bq, br, bs j
	_, _, _, _, _, _, _, _, _, _ = aA, aH, aI, aR, aU, a1, ba, bh, bj, bl
	av = m.G0
	c = av - 368
	m.G0 = c
	X = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 8))) = X
	if l0 != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn2573(m, 531554, 82, 38016)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 44, 786690, E, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = E
e:
	m.G0 = c + 368
	return W
h:
	*I(p.Add(a, v(u(c))+72)) = 411984
	o = 0
i:
	Y = l0 + o
	Z = c + 80 + o
	if 255 == o {
		goto j
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	if aa != 0 {
		goto k
	}
j:
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(az)
	aA = Fn9478(m, Y)
	a = m.M
	ab = 1
	ac = 58
	ad = Fn9470(m, c+80, ac)
	a = m.M
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	if aB == ac {
		goto l
	}
	q = 0
m:
	if q == 0 {
		K = ab
		goto f
	}
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(aC)
	t = c + 80
	F = 411984
n:
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	G = Fn3556(m, aD)
	a = m.M
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	ae = Fn3556(m, aE)
	a = m.M
	if G != ae {
		ag = ae
		goto o
	}
	af = 1
	aF = i(*B(p.Add(a, u(t))))
	if aF != 0 {
		t = t + af
		F = F + af
		goto n
	}
	ag = G
o:
	if G-ag == 0 {
		K = ab
		goto f
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 1, 1))))
	if aG == 47 {
		goto p
	}
	aj = 4
	ak = 2
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72+aj)), 0, 4))) = c + 80
	K = ak
f:
	aI = Fn2576(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l3 == 0 {
		goto r
	}
	aK = Fn3889(m, c+344, l3, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto s
	}
	al = c + 344
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 12, 1))))
	aN = aM | 1
	*B(p.Add(a, v(u(al))+12)) = b(aN)
r:
	w = 0
	O = w
	P = c + 72
	f = w
	g = w
	k = w
	Q = 1
t:
	if g != 0 {
		goto u
	}
	if u(O) < u(K) {
		goto v
	}
u:
	R = 0
	if g == R {
		r = R
		l = f
		n = g
		s = k
		goto b
	}
	if Q != 0 {
		r = R
		l = f
		n = g
		s = k
		goto b
	}
	if l2 != 0 {
		goto w
	}
	V = 0
x:
	d = Fn3731(m, 64, 531554, 190)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		r = V
		l = f
		n = g
		s = k
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = V
	*I(p.Add(a, v(u(d))+16)) = l7
	*I(p.Add(a, v(u(d))+12)) = l6
	*I(p.Add(a, v(u(d))+8)) = g
	*I(p.Add(a, u(d))) = k
	bq = *J(p.Add(a, v(u(c))+344))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8))) = bq
	br = *J(p.Add(a, base.MemoryEA(m, v(u(c+352)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(c+360)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = bs
	bh = Fn2578(m)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		W = d
		goto e
	}
a:
	return 0
k:
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aa)
	o = o + 1
	goto i
l:
	q = ad
	goto m
p:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 2, 1))))
	aH = base.B2i32(H&255 == 47)
	if H&255 == 47 {
		goto y
	}
	ah = 4
z:
	if H&255 == 47 {
		goto A
	}
	ai = 2
B:
	aj = ah
	ak = ai
	goto q
y:
	ah = 0
	goto z
A:
	ai = 1
	goto B
b:
	bj = Fn2580(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if n == 0 {
		goto C
	}
	base.MemoryFill(m, c+20, i(0), i(52))
	*I(p.Add(a, v(u(c))+16)) = n
	*I(p.Add(a, v(u(c))+8)) = s
	*I(p.Add(a, v(u(c))+12)) = l
	bl = Fn4806(m, c+8)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
C:
	Fn4828(m, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn3734(m, r, 531554, 235)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	au = 0
	Fn3734(m, au, 531554, 236)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	W = au
	goto e
s:
	Fn2571(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2573(m, 531554, 115, 38016)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 44, 524303, L, L)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	N = 0
	r = N
	l = L
	n = N
	s = N
	goto b
w:
	at = Fn3747(m, l2, 531554, 189)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if at != 0 {
		V = at
		goto x
	}
	r = 0
	l = f
	n = g
	s = k
	goto b
v:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aR = Fn2576(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	h = Fn4853(m, am)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if h == 0 {
		goto D
	}
	aU = Fn2580(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if an == 0 {
		goto E
	}
	aW = m.T0[an].(func(*base.Module, i, i, i, i, i, i) i)(m, h, l0, l1, l2, l3, l4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = f
	A = aW
	C = h
	D = 0
d:
	O = O + 1
	P = P + 4
	f = z
	g = A
	k = C
	Q = D
	goto t
D:
	a1 = Fn2578(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = Fn4829(m, l1, am, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if e != 0 {
		goto F
	}
	T = 0
	z = T
	A = T
	C = T
	D = Q
	goto d
E:
	aY = *I(p.Add(a, v(u(h))+8))
	aZ = m.T0[aY].(func(*base.Module, i, i, i, i) i)(m, h, l0, l3, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	z = f
	A = aZ
	C = h
	D = 0
	goto d
F:
	a4 = Fn4837(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ao = Fn3953(m, a4)
	a = m.M
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 4)))
	if ap != 0 {
		goto G
	}
	aq = *I(p.Add(a, v(u(e))+68))
	if aq == 0 {
		goto c
	}
	x = m.T0[aq].(func(*base.Module, i, i) i)(m, ao, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	a7 = Fn4805(m, e, x, l5, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		y = e
		U = x
		goto g
	}
	a9 = *I(p.Add(a, v(u(e))+92))
	ba = m.T0[a9].(func(*base.Module, i) i)(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	Fn4828(m, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	as = 0
	y = as
	U = as
g:
	Fn3885(m, c+344)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	z = y
	A = U
	C = y
	D = 0
	goto d
G:
	ar = m.T0[ap].(func(*base.Module, i, i, i, i, i) i)(m, ao, l0, l5, 720, c+344)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ar != 0 {
		y = e
		U = ar
		goto g
	}
	goto c
	goto c
}
func Fn6910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, b, D, E, ag, F, ah, d, e, ai, aj, G, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, r, aB, f i
	var aC, aD, k, s, t, H, aE, aF, aG, aH, K, L, aI, N, w, aJ i
	var aK, l, x, y, O, aL, aM, aN, aO, P, Q, aP, R, z, T, U i
	var aQ, aR, V, W, aS, aT, aU, aV, aW, aX, X, aY, aZ, Y, A, a0 i
	var a1, Z, aa, a2, a3, g, n, a4, ab, ac, h, a5, a6, a7, a8, a9 i
	var o, q, ad, ba, bb, bc, bd, be, C, bf, c i
	var ae, bg, bh j
	af = m.G0
	b = af - 80
	m.G0 = b
	D = 1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if E != 0 {
		goto k
	}
	F = 0
l:
	if l1 == 0 {
		c = D
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ah == 0 {
		c = D
		goto b
	}
	d = 0
	e = l0 + 8
	ai = Fn5722(m, e, l1, d, d, d, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		c = d
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if G == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	al = Fn3078(m, ak, 1035486)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto m
	}
	an = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ap = Fn3078(m, ao, 1041577)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto n
	}
m:
	*I(p.Add(a, v(u(l0))+52)) = 1
d:
	f = Fn3819(m, l1, 429435)
	a = m.M
	if f == 0 {
		goto h
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	k = 226877
	s = aC
	t = aD
o:
	H = 0
	if t == H {
		w = H
		goto e
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	aF = Fn3556(m, aE)
	a = m.M
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	aH = Fn3556(m, aG)
	a = m.M
	K = aF - aH
	if K != 0 {
		w = K
		goto e
	}
	L = 0
	aI = i(*B(p.Add(a, u(k))))
	if aI == L {
		w = L
		goto e
	}
	N = 1
	k = k + N
	s = s + N
	t = t + -1
	goto o
k:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	F = ag
	goto l
b:
	m.G0 = b + 80
	return c
a:
	return 0
n:
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	at = Fn3078(m, as, 1005045)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto d
	}
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = Fn3078(m, aw, 1005104)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 528911, 393, 132599)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 151, r, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = r
	goto b
c:
	c = 0
	goto b
p:
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 528911, 406, 132599)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 125, C, C)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = C
	goto b
h:
	U = Fn3819(m, l1, 30181)
	a = m.M
	if U == 0 {
		goto q
	}
	aQ = Fn3872(m, U, 30181, l0+16, l0+20)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = d
		goto b
	}
q:
	V = l0 + 24
	W = l0 + 28
	aS = Fn3872(m, l1, 84770, V, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		c = d
		goto b
	}
	aU = Fn3873(m, l1, 256168, l0+32, l0+36, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto c
	}
	aW = Fn3872(m, l1, 484675, l0+40, l0+44)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto c
	}
	X = Fn3819(m, l1, 314462)
	a = m.M
	if X == 0 {
		goto r
	}
	aY = Fn3822(m, X, l0+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto c
	}
r:
	Y = Fn3819(m, l1, 238545)
	a = m.M
	if Y == 0 {
		goto s
	}
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = A
	a0 = Fn3822(m, Y, b+32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		c = A
		goto b
	}
	Z = *I(p.Add(a, v(u(b))+32))
	if 3 < u(base.I32_rotl(Z+-8, i(29))) {
		c = A
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = Z
s:
	aa = Fn3819(m, l1, 209063)
	a = m.M
	if aa == 0 {
		goto t
	}
	a2 = Fn3822(m, aa, l0+56)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto c
	}
t:
	g = *I(p.Add(a, u(e)))
	if g == 0 {
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if n == 0 {
		goto i
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if a4 == 0 {
		o = g
		q = n
		goto f
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	if ab == 0 {
		o = g
		q = n
		goto f
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if ac == 0 {
		o = g
		q = n
		goto f
	}
	h = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = -1
	*I(p.Add(a, v(u(h))+12)) = ac
	*I(p.Add(a, v(u(h))+8)) = ab
	*I(p.Add(a, v(u(h))+4)) = 5
	*I(p.Add(a, u(h))) = 299278
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = ae
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = a5
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 8))) = bh
	a6 = Fn3076(m, g, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 1 {
		c = 0
		goto b
	}
	a8 = *I(p.Add(a, v(u(l0))+20))
	a9 = *I(p.Add(a, v(u(l0))+8))
	o = a9
	q = a8
f:
	ad = 0
	ba = *I(p.Add(a, v(u(l0))+16))
	bb = Fn3072(m, o, ba, q, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = ad
		goto b
	}
i:
	c = 1
	goto b
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = T
	goto h
u:
	aJ = *I(p.Add(a, v(u(f))+8))
	aK = *I(p.Add(a, v(u(f))+12))
	l = 322044
	x = aJ
	y = aK
v:
	O = 0
	if y == O {
		z = O
		goto g
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	aM = Fn3556(m, aL)
	a = m.M
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aO = Fn3556(m, aN)
	a = m.M
	P = aM - aO
	if P != 0 {
		z = P
		goto g
	}
	Q = 0
	aP = i(*B(p.Add(a, u(l))))
	if aP == Q {
		z = Q
		goto g
	}
	R = 1
	l = l + R
	x = x + R
	y = y + -1
	goto v
w:
	if w != 0 {
		goto u
	}
	T = 0
	goto j
e:
	goto w
x:
	if z != 0 {
		goto p
	}
	T = 1
	goto j
g:
	goto x
}
func Fn7137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, as, b, f, at, au, F, av, V, aw, c, ax, ay, G, n, W i
	var az, o, aA, aB, aC, aD, H, q, X, aE, r, aF, aG, aH, aI, J i
	var s, Y, aJ, t, g, aK, aL, h, aM, aN, K, w, Z, aO, x, L i
	var aa, ab, aP, y, aQ, aR, N, z, ac, aS, A, aT, aU, O, B, ad i
	var aV, C, aW, aX, aY, P, D, ae, aZ, j, af, a0, a1, Q, a2, a3 i
	var a4, ag, a5, e, a6, a7, a8, a9, ah, k, ba, ai, aj, l, ak, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, bw, bx, by, al, bz, bA, bB, bC, d, bD, bE, bF i
	var bG, am, bH, an, bI, R, ao, ap, aq, S, T, bJ, bK, ar, bL, U i
	E = 0
	as = m.G0
	b = as - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = E
	*I(p.Add(a, v(u(b))+12)) = E
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != 0 {
		goto t
	}
	Fn2571(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn2573(m, 522644, 632, 133551)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 57, 177, F, F)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	U = F
g:
	m.G0 = b + 32
	return U
t:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	c = Fn1416(m, V)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if c == 0 {
		U = E
		goto g
	}
	Fn1421(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	G = 0
	if l1 == G {
		o = G
		goto h
	}
	n = l1
u:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if W == 0 {
		o = G
		goto h
	}
	az = Fn9471(m, 365876, W)
	a = m.M
	if az != 0 {
		goto v
	}
	o = n
h:
	if o == 0 {
		goto w
	}
	aA = Fn1897(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn3825(m, o, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto c
	}
w:
	H = 0
	if l1 == H {
		r = H
		goto i
	}
	q = l1
x:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if X == 0 {
		r = H
		goto i
	}
	aE = Fn9471(m, 112312, X)
	a = m.M
	if aE != 0 {
		goto y
	}
	r = q
i:
	if r == 0 {
		goto z
	}
	aF = Fn2043(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn3825(m, r, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto c
	}
z:
	J = 0
	if l1 == J {
		t = J
		goto j
	}
	s = l1
A:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if Y == 0 {
		t = J
		goto j
	}
	aJ = Fn9471(m, 112143, Y)
	a = m.M
	if aJ != 0 {
		goto B
	}
	t = s
j:
	if t == 0 {
		goto C
	}
	g = Fn2043(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if g <= 511 {
		goto D
	}
	h = 256
d:
	aM = Fn3825(m, t, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto c
	}
C:
	K = 0
	if l1 == K {
		x = K
		goto k
	}
	w = l1
E:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if Z == 0 {
		x = K
		goto k
	}
	aO = Fn9471(m, 87509, Z)
	a = m.M
	if aO != 0 {
		goto F
	}
	x = w
k:
	if x == 0 {
		goto G
	}
	L = 0
	aa = -1
	if l0 == L {
		y = aa
		goto l
	}
	ab = *I(p.Add(a, v(u(l0))+12))
	if ab == 0 {
		y = aa
		goto l
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	y = aP
l:
	if y < 0 {
		d = L
		goto b
	}
	aQ = Fn3825(m, x, y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		d = L
		goto b
	}
G:
	N = 0
	if l1 == N {
		A = N
		goto m
	}
	z = l1
H:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if ac == 0 {
		A = N
		goto m
	}
	aS = Fn9471(m, 66000, ac)
	a = m.M
	if aS != 0 {
		goto I
	}
	A = z
m:
	if A == 0 {
		goto J
	}
	aT = Fn3859(m, A, 1044931)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto c
	}
J:
	O = 0
	if l1 == O {
		C = O
		goto n
	}
	B = l1
K:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	if ad == 0 {
		C = O
		goto n
	}
	aV = Fn9471(m, 356188, ad)
	a = m.M
	if aV != 0 {
		goto L
	}
	C = B
n:
	if C == 0 {
		goto M
	}
	aW = *I(p.Add(a, v(u(l0))+36))
	aX = Fn3825(m, C, i(u(aW)>>12)&1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto c
	}
M:
	P = 0
	if l1 == P {
		j = P
		goto o
	}
	D = l1
N:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if ae == 0 {
		j = P
		goto o
	}
	aZ = Fn9471(m, 28007, ae)
	a = m.M
	if aZ != 0 {
		goto O
	}
	j = D
o:
	if j == 0 {
		goto p
	}
	af = *I(p.Add(a, v(u(l0))+16))
	if af != 0 {
		goto P
	}
	Fn2571(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn2573(m, 522644, 726, 133551)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 57, 220, Q, Q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = Q
b:
	bD = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, bD, 522644, 742)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *I(p.Add(a, v(u(b))+16))
	Fn3734(m, bF, 522644, 743)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if am == 0 {
		goto Q
	}
	*I(p.Add(a, v(u(c))+36)) = am + -1
R:
	Fn1420(m, c)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		U = d
		goto g
	}
a:
	return 0
c:
	d = 0
	goto b
v:
	n = n + 20
	goto u
y:
	q = q + 20
	goto x
B:
	s = s + 20
	goto A
D:
	if !(g <= 383) {
		h = 192
		goto d
	}
	if !(g <= 255) {
		h = 128
		goto d
	}
	if !(g <= 223) {
		h = 112
		goto d
	}
	if !(g <= 159) {
		h = 80
		goto d
	}
	aL = base.I32_div_s(g, i(2))
	h = aL
	goto d
F:
	w = w + 20
	goto E
I:
	z = z + 20
	goto H
L:
	B = B + 20
	goto K
p:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+20)) = e
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	if a7 != 407 {
		goto e
	}
	a8 = *I(p.Add(a, u(f)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	if a9 != 407 {
		l = 0
		goto f
	}
	ah = 0
	k = ah
S:
	if k == 24 {
		l = ah
		goto f
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(f+44+k)), 0, 4)))
	if ba == 0 {
		goto T
	}
	k = k + 4
	goto S
O:
	D = D + 20
	goto N
P:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	ag = Fn2091(m, f, af, 4, a3, a4, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4))) = ag
	if ag == 0 {
		goto c
	}
	goto p
e:
	bx = Fn1907(m, f, 0, l1, V, aw, c, b+12)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		d = e
		goto b
	}
	al = 0
	bz = Fn7138(m, l0, al, l1, 1, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		d = al
		goto b
	}
	bB = Fn7139(m, l0, 0, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = base.B2i32(bB != 0)
	goto b
r:
	bb = Fn2058(m, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn3812(m, 0, l1, 304303, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		d = e
		goto b
	}
	bf = Fn3814(m, 0, l1, 389982, ak)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		d = e
		goto b
	}
	if l != 682 {
		goto U
	}
	bh = Fn2078(m, f, b+28)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		d = e
		goto b
	}
	bj = *I(p.Add(a, v(u(b))+28))
	bk = Fn3812(m, 0, l1, 241508, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto e
	}
	d = e
	goto b
V:
	if l != 683 {
		d = e
		goto b
	}
	ak = 138628
	goto r
W:
	if l != 682 {
		goto V
	}
	ak = 138618
	goto r
f:
	goto W
T:
	if k == 8 {
		goto X
	}
	ai = 0
Y:
	if k == 16 {
		goto Z
	}
	aj = ai
aa:
	l = aj
	goto f
X:
	ai = 682
	goto Y
Z:
	aj = 683
	goto aa
U:
	bm = Fn2079(m, f, b+28, b+24, b+20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		d = e
		goto b
	}
	bo = *I(p.Add(a, v(u(b))+28))
	bp = Fn3812(m, 0, l1, 1070732, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		d = e
		goto b
	}
	br = *I(p.Add(a, v(u(b))+24))
	bs = Fn3812(m, 0, l1, 1062664, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		d = e
		goto b
	}
	bu = *I(p.Add(a, v(u(b))+20))
	bv = Fn3812(m, 0, l1, 1057593, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		d = e
		goto b
	}
	goto e
q:
	goto R
Q:
	bH = *I(p.Add(a, v(u(c))+24))
	an = bH + -1
	*I(p.Add(a, v(u(c))+24)) = an
	bI = *I(p.Add(a, v(u(c))+20))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(bI+an<<2)), 0, 4)))
	ao = *I(p.Add(a, v(u(c))+32))
	if u(ao) <= u(R) {
		goto s
	}
	ap = *I(p.Add(a, v(u(c))+12))
	aq = R - ao
	*I(p.Add(a, v(u(c))+12)) = ap + aq
	S = aq
	T = (ap + -1) & 15
ab:
	if S == 0 {
		goto s
	}
	if T != 0 {
		goto ac
	}
	bJ = *I(p.Add(a, v(u(c))+4))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 320, 4)))
	*I(p.Add(a, v(u(c))+4)) = bK
	ar = 15
ad:
	S = S + 1
	T = ar
	goto ab
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 0
	*I(p.Add(a, v(u(c))+32)) = R
	goto q
ac:
	ar = T + -1
	goto ad
}
func Fn15235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, o, S, x, y, z, T, U, V, W, X, A, C, D, E i
	var F, Y, Z, f, q, r, g, aa, ab, ac, ad, ae, G, af, ag, ah i
	var ai, aj, d, s, K, ak, L, t, al, am, an, ao, N, O, ap, aq i
	var l, P, ar, as, at, au, av, aw, ax, ay, az, aA, aB, Q, n, aC i
	var aD, aE, aF, w i
	var aG, e, aH, aI j
	_ = S
	R = m.G0
	c = R - 12192
	m.G0 = c
	o = 0
h:
	S = Fn12388(m, c+176+o)
	a = m.M
	x = o + 1200
	if x != 12000 {
		o = x
		goto h
	}
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 1))) = b(y)
	*I(p.Add(a, v(u(c))+164)) = 9960488
	*I(p.Add(a, v(u(c))+168)) = y
	z = Fn16234(m, l0, c+176, c+163)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	w = base.B2i32(z != 1)
e:
	m.G0 = c + 12192
	return w & 1
i:
	U = 0
	*B(p.Add(a, v(u(c))+156)) = b(U)
	*I(p.Add(a, v(u(c))+152)) = 2
	*I(p.Add(a, v(u(c))+148)) = l0
	V = Fn15792(m, c+148, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if V != 0 {
		goto j
	}
	Fn16220(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	n = 1
f:
	aC = i(*B(p.Add(a, v(u(c))+156)))
	if aC != 1 {
		w = n
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = 9969724
	aD = *I(p.Add(a, v(u(c))+148))
	Fn15035(m, aD+776, c+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto k
	}
	w = n
	goto e
a:
	return 0
l:
	*I(p.Add(a, v(u(l0))+1640)) = C
	az = *I(p.Add(a, v(u(l0))+v(k[2])))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[2]))) = aA
	aB = i(*B(p.Add(a, v(u(c))+172)))
	Q = P | (ar | aB)
	if E != 2 {
		n = Q
		goto f
	}
	*I(p.Add(a, v(u(l0))+v(k[3]))) = 2
	n = Q
	goto f
c:
	au = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 1))))
	if av != 1 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12188, 4))) = 9969724
	aw = *I(p.Add(a, v(u(c))+148))
	Fn15035(m, aw+776, c+12188)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
j:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if A == 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+168)) = A
o:
	C = *I(p.Add(a, v(u(l0))+1640))
	D = 1
	*I(p.Add(a, v(u(l0))+1640)) = D
	E = *I(p.Add(a, v(u(l0))+v(k[3])))
	*I(p.Add(a, v(u(l0))+v(k[3]))) = D
	*I(p.Add(a, v(u(l0))+v(k[2]))) = c + 164
	if l3 != 0 {
		goto p
	}
	F = 17822436
q:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aG = *J(p.Add(a, base.MemoryEA(m, 0, 9960232, 8)))
r:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	f = Z
	q = 0
d:
	if f == 0 {
		goto s
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 112, 16044116, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 32, 4)))
	ad = m.T0[ac].(func(*base.Module, i, i, i) i)(m, 16044116, aa, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != 0 {
		f = r
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 112, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 32, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i, i) i)(m, G, af, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		f = r
		goto d
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+23)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 8))) = e
	d = 0
	*H(p.Add(a, v(u(c))+32)) = h(d)
	*I(p.Add(a, v(u(c))+72)) = d
	s = 1
	*B(p.Add(a, v(u(c))+44)) = b(s)
	*B(p.Add(a, v(u(c))+34)) = b(s)
	*I(p.Add(a, v(u(c))+64)) = d
	*I(p.Add(a, v(u(c))+56)) = d
	*I(p.Add(a, v(u(c))+48)) = d
	*J(p.Add(a, v(u(c))+36)) = e
	*J(p.Add(a, v(u(c))+76)) = aG
	*B(p.Add(a, v(u(c))+68)) = b(d)
	*B(p.Add(a, v(u(c))+60)) = b(d)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+116)) = s
	*I(p.Add(a, v(u(c))+140)) = d
	*I(p.Add(a, v(u(c))+132)) = 14814388
	*I(p.Add(a, v(u(c))+136)) = c + 132
	*B(p.Add(a, v(u(c))+144)) = b(d)
	K = *I(p.Add(a, v(u(g))+28))
	*I(p.Add(a, v(u(c))+4)) = K
	ak = Fn9478(m, K)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = ak
	L = *I(p.Add(a, v(u(g))+4))
	if L != 0 {
		goto t
	}
	t = 9359917
u:
	*I(p.Add(a, v(u(c))+12)) = t
	al = Fn9478(m, t)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = al
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5076, 4)))
	an = *I(p.Add(a, v(u(g))+24))
	ao = *I(p.Add(a, v(u(g))+32))
	N = 1
	O = Fn16232(m, l0, g, am, c+4, an, ao, l3, -1, N, N)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if O <= -1 {
		goto g
	}
	f = r
	q = base.B2i32(O == 0) | q
	goto d
p:
	F = 17822432
	goto q
b:
	at = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = C
	if E != 2 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
v:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto c
w:
	aq = i(*B(p.Add(a, v(u(c))+163)))
	l = 0
	P = base.B2i32(f != l)
	ar = Fn16223(m, l0, aq, l, l, P, l, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto l
g:
	goto w
s:
	if q&1 != 0 {
		goto r
	}
	goto g
t:
	t = L
	goto u
n:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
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
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Q, c, z, n, R, S, e, T, U, V, W, X, Y, Z, aa i
	var ab, A, ac, ad, ae, o, C, af, D, E, ag, F, G, ah, K, L i
	var ai, N, aj, ak, q, al, w, am, an, ao, g, ap, aq, l, f, d i
	var r, ar, O, x, as, at, au, av, aw, ax, ay, P, az, aA, aB, aC i
	var aD, s i
	var t, aE j
	y = 0
	Q = m.G0
	c = Q - 1264
	m.G0 = c
	z = Fn12388(m, c+48)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = y
	*I(p.Add(a, v(u(c))+40)) = c + 36
	*I(p.Add(a, v(u(c))+28)) = 9960556
	*I(p.Add(a, v(u(c))+32)) = y
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	*I(p.Add(a, v(u(c))+20)) = n + 100
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 196, 4)))
	*I(p.Add(a, v(u(c))+24)) = R
	*I(p.Add(a, v(u(c))+12)) = n + 564
	S = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 820, 4)))
	*I(p.Add(a, v(u(c))+16)) = S
	e = Fn28189(m, l0, c+20, c+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if e == 0 {
		goto d
	}
	U = 0
	*B(p.Add(a, v(u(c))+8)) = b(U)
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = l0
	V = Fn15792(m, c, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	X = i(*B(p.Add(a, v(u(c))+8)))
	if X == 0 {
		s = 1
		goto c
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = 9969724
	az = *I(p.Add(a, u(c)))
	Fn15035(m, az+776, c+1260)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto g
	}
d:
	s = 1
c:
	m.G0 = c + 1264
	return s
b:
	return 0
h:
	aC = *I(p.Add(a, v(u(l0))+v(k[2])))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[2]))) = aD
	s = as
	goto c
i:
	P = 1
	if A&P == 0 {
		s = P
		goto c
	}
	goto f
a:
	au = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	if av != 1 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1260, 4))) = 9969724
	aw = *I(p.Add(a, u(c)))
	Fn15035(m, aw+776, c+1260)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto k
	}
j:
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto b
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	Z = *I(p.Add(a, u(e)))
	aa = Fn15790(m, Y, Z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(c))+8)))
	if aa == 0 {
		goto i
	}
	if A&1 == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1256, 4))) = 9969724
	ac = *I(p.Add(a, u(c)))
	Fn15035(m, ac+776, c+1256)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	*B(p.Add(a, v(u(c))+8)) = b(ae)
l:
	base.MemoryFill(m, z, i(0), i(1200))
	o = Fn12388(m, z)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4))) = l2
	*I(p.Add(a, v(u(o))+12)) = l1
	*I(p.Add(a, v(u(o))+16)) = l2
	*I(p.Add(a, v(u(c))+36)) = 14814388
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+40)) = c + 36
	C = *I(p.Add(a, u(e)))
	af = *I(p.Add(a, v(u(l0))+12))
	D = Fn9478(m, C)
	a = m.M
	E = Fn52155(m, af, C, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*I(p.Add(a, u(e))) = E
	if E != 0 {
		goto m
	}
	F = 0
n:
	*I(p.Add(a, v(u(e))+4)) = F
	G = *I(p.Add(a, v(u(e))+8))
	ah = *I(p.Add(a, v(u(l0))+12))
	K = Fn9478(m, G)
	a = m.M
	L = Fn52155(m, ah, G, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, v(u(e))+8)) = L
	if L != 0 {
		goto o
	}
	N = 0
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = N
	aj = m.G1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+380)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	w = *I(p.Add(a, v(u(q))+4))
	if u(al-w) < 8 {
		goto q
	}
	*I(p.Add(a, v(u(q))+4)) = w + 8
	g = w
r:
	if g != 0 {
		goto s
	}
	ap = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = 0
	goto d
m:
	F = D
	goto n
o:
	N = K
	goto p
q:
	am = Fn52150(m, q, 8)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		g = am
		goto r
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = e
	aq = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = g
	l = *I(p.Add(a, v(u(l0))+1024))
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 884, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l+892)), 0, 8))) = t
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l+900)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 968, 4))) = -1
	*I(p.Add(a, v(u(l))+124)) = f
	*J(p.Add(a, v(u(l))+116)) = t
	d = *I(p.Add(a, v(u(l0))+1024))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 2))) = h(f)
	r = 1
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 2))) = h(r)
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 2))) = h(r)
	*J(p.Add(a, v(u(d))+160)) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4))) = f
	*I(p.Add(a, v(u(d))+172)) = f
	*I(p.Add(a, v(u(d))+188)) = f
	*I(p.Add(a, v(u(d))+180)) = f
	*B(p.Add(a, v(u(d))+184)) = b(f)
	*B(p.Add(a, v(u(d))+192)) = b(f)
	*B(p.Add(a, v(u(d))+158)) = b(r)
	*I(p.Add(a, v(u(c))+40)) = g
	ar = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+44)) = ar + r
	base.MemoryCopy(m, e+28, d+156, i(44))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if O == 0 {
		goto t
	}
	*I(p.Add(a, v(u(c))+32)) = O
t:
	*I(p.Add(a, v(u(l0))+v(k[2]))) = c + 28
	x = 0
	as = Fn15164(m, l0, o, l3, c+36, 17039360, x, x, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, b, d, aq, ar, o, S, as, q, T, f, V, r, W, s, at i
	var t, w, au, av, aw, ax, ay, az, g, X, Y, aA, c, aB, aC, x i
	var Z, aD, y, aa, aE, z, ab, h, ac, A, ad, C, aF, D, E, aG i
	var F, G, aH, aI, aJ, aK, aL, aM, aN, aO, H, l, ae, K, aP, af i
	var aQ, ag, ah, aR, aS, aT, ai, aU, aV, e, aW, aX, L, aj, aY, N i
	var ak, n, al, O, am, P, aZ, Q, R, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb i
	var bc, bd, be, bf, an, ao, bg j
	_, _, _, _, _, _, _, _, _, _ = av, ay, aH, aK, aS, a1, a4, a6, a8, ba
	ap = m.G0
	b = ap - 544
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l3
	if l1 == 1728 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	d = Fn9626(m, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 0
	S = Fn64572(m, ar, 65536, o, o)
	a = m.M
	if S == o {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8))) = 2
i:
	as = *I(p.Add(a, u(d)))
	q = 0
	T = Fn64572(m, as, 2, q, q)
	a = m.M
	if T == q {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 13141
j:
	f = 41
k:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[4]))), 0, 1))))
	if V == 47 {
		goto b
	}
	if V == 92 {
		goto b
	}
	r = -1
	W = f + r
	if W != r {
		f = W
		goto k
	}
	s = r
l:
	at = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, at, 64, t, t)
	a = m.M
	if w == t {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 40 - s
	*I(p.Add(a, u(w))) = s + 339767
m:
	au = *I(p.Add(a, v(u(b))+28))
	av = Fn15898(m, d, l2, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto n
	}
	ba = Fn9629(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
c:
	m.G0 = b + 544
	return
o:
	a8 = Fn9629(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto c
h:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 1756, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 52, 4)))
	H = 0
	l = -40
p:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[5]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l+i(k[6]))), 0, 4)))
	if l1 < K {
		goto d
	}
	if ae+K <= l1 {
		goto d
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 4, 4)))
	af = 2
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP+(l1-K)<<(uint(af)%32)+H<<(uint(af)%32))), 0, 4)))
	ah = aQ
q:
	aR = *I(p.Add(a, v(u(b))+28))
	aS = Fn9444(m, b+32, 512, ah, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ai = 0
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ai, i(14844664), 4)))))
	m.T0[aU].(func(*base.Module, i, i, i))(m, l1, b+32, ai)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = l3
	e = Fn9626(m, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = 0
	aj = Fn64572(m, aX, 65536, L, L)
	a = m.M
	if aj == L {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = bf
r:
	aY = *I(p.Add(a, u(e)))
	N = 0
	ak = Fn64572(m, aY, 2, N, N)
	a = m.M
	if ak == N {
		goto s
	}
	if l1 == 1805 {
		goto t
	}
	an = 13144
u:
	if l1 == 3009 {
		goto v
	}
	ao = an
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = ao
s:
	n = 41
x:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[4]))), 0, 1))))
	if al == 47 {
		goto e
	}
	if al == 92 {
		goto e
	}
	O = -1
	am = n + O
	if am != O {
		n = am
		goto x
	}
	P = O
y:
	aZ = *I(p.Add(a, u(e)))
	Q = 0
	R = Fn64572(m, aZ, 64, Q, Q)
	a = m.M
	if R == Q {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = 40 - P
	*I(p.Add(a, u(R))) = P + 339767
z:
	a0 = *I(p.Add(a, v(u(b))+28))
	a1 = Fn15898(m, e, l2, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto A
	}
	a6 = Fn9629(m, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto c
g:
	g = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, v(u(b))+28)) = g + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, v(u(b))+28)) = g + 8
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(b))+20)) = Y
	*I(p.Add(a, v(u(b))+16)) = X
	Fn52178(m, 1728, 0, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = Fn9626(m, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = 0
	Z = Fn64572(m, aC, 65536, x, x)
	a = m.M
	if Z == x {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = bd
B:
	aD = *I(p.Add(a, u(c)))
	y = 0
	aa = Fn64572(m, aD, 2, y, y)
	a = m.M
	if aa == y {
		goto C
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 13139
C:
	aE = *I(p.Add(a, u(c)))
	z = 0
	ab = Fn64572(m, aE, 128, z, z)
	a = m.M
	if ab == z {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 65
D:
	h = 41
E:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[4]))), 0, 1))))
	if ac == 47 {
		goto f
	}
	if ac == 92 {
		goto f
	}
	A = -1
	ad = h + A
	if ad != A {
		h = ad
		goto E
	}
	C = A
F:
	aF = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aF, 64, D, D)
	a = m.M
	if E == D {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 40 - C
	*I(p.Add(a, u(E))) = C + 339767
G:
	aG = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, aG, 256, F, F)
	a = m.M
	if G == F {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 12
	*I(p.Add(a, u(G))) = 210609
H:
	*I(p.Add(a, v(u(b))+4)) = Y
	*I(p.Add(a, u(b))) = X
	aH = Fn9627(m, c, 13139, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto I
	}
	goto o
a:
	return
b:
	s = f
	goto l
n:
	ax = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = Fn9629(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto a
f:
	C = h
	goto F
I:
	aJ = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn9629(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
J:
	ah = 433701
	goto q
d:
	ag = l + 4
	if ag != 0 {
		H = ae + H
		l = ag
		goto p
	}
	goto J
t:
	an = 13143
	goto u
v:
	ao = 13142
	goto w
e:
	P = n
	goto y
A:
	a3 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a4 = Fn9629(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a3)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
}
func Fn17310(m *base.Module, l0 int32) int64 {
	a := m.M
	var P, c, Q, R, s, S, t, T, U, w, V, W, X, x, Y, Z i
	var y, aa, ab, ac, ad, ae, af, ag, z, ah, ai, aj, h, ak, al, am i
	var k, an, A, C, ao, ap, aq, ar, g, as, D, at, au, E, F, av i
	var aw, ax, ay, G, az, aA, aB, aC, l, aD, aE, aF, aG, aH, aI, n i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, H, aW, K i
	var aX, aY, aZ, a0, o, a1, a2, a3, a4, a5, q, a6, a7, a8 i
	var L, a9, ba, bb, bc, bd, be, N, bf, O, r, d, e, f j
	_, _, _, _ = as, ax, aN, aX
	P = m.G0
	c = P - 592
	m.G0 = c
	Q = m.G1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q+384)), 0, 4)))
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 1))) = b(s)
	*B(p.Add(a, v(u(c))+564)) = b(s)
	*I(p.Add(a, v(u(c))+560)) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	t = l0 + 160
	T = Fn17311(m, S, 0, t, 131256, c+560)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto i
	}
	if T != 0 {
		goto k
	}
	w = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 106, 1))))
	if W != 1 {
		goto l
	}
k:
	X = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(X)
	e = 0
d:
	a4 = i(*B(p.Add(a, v(u(c))+584)))
	if a4 != 1 {
		f = e
		goto e
	}
	a5 = i(*B(p.Add(a, v(u(c))+564)))
	if a5&1 != 0 {
		f = e
		goto e
	}
	q = *I(p.Add(a, v(u(c))+560))
	if q == 0 {
		f = e
		goto e
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	m.T0[a7].(func(*base.Module, i))(m, q)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	f = e
e:
	m.G0 = c + 592
	return f
b:
	aZ = i(*B(p.Add(a, v(u(c))+552)))
	if aZ != 1 {
		e = d
		goto d
	}
	a0 = i(*B(p.Add(a, v(u(c))+532)))
	if a0&1 != 0 {
		e = d
		goto d
	}
	o = *I(p.Add(a, v(u(c))+528))
	if o == 0 {
		e = d
		goto d
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 4, 4)))
	m.T0[a2].(func(*base.Module, i))(m, o)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = d
	goto d
f:
	aX = Fn17270(m, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = r
	goto b
m:
	aW = i(*B(p.Add(a, v(u(l0))+105)))
	if F != 0 {
		goto n
	}
	K = 0
o:
	*B(p.Add(a, v(u(l0))+106)) = b(K)
	bf = j(*B(p.Add(a, v(u(c))+7)))
	if F != 0 {
		goto p
	}
	O = bf
q:
	r = O
	goto f
r:
	aV = i(*B(p.Add(a, v(u(l0))+105)))
	if G != 0 {
		goto s
	}
	H = 0
t:
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	be = j(*B(p.Add(a, v(u(c))+8)))
	if G != 0 {
		goto u
	}
	N = be
v:
	d = N
	goto b
i:
	aG = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 1))))
	if aH != 1 {
		goto g
	}
	aI = i(*B(p.Add(a, v(u(c))+564)))
	if aI&1 != 0 {
		goto g
	}
	n = *I(p.Add(a, v(u(c))+560))
	if n == 0 {
		goto g
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4)))
	m.T0[aK].(func(*base.Module, i))(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
g:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	aM = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	if aM == 0 {
		goto w
	}
	m.ExcPending = 1
a:
	return 0
l:
	x = 1
	*B(p.Add(a, v(u(c))+552)) = b(x)
	*B(p.Add(a, v(u(c))+532)) = b(x)
	*I(p.Add(a, v(u(c))+528)) = 0
	Y = Fn17311(m, w, 1, t, 131256, c+528)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto x
	}
	y = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 106, 1))))
	if ab != 1 {
		goto y
	}
x:
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	d = 0
	goto b
c:
	aA = i(m.ExcTag)
	ba = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 552, 1))))
	if aB != 1 {
		goto h
	}
	aC = i(*B(p.Add(a, v(u(c))+532)))
	if aC&1 != 0 {
		goto h
	}
	l = *I(p.Add(a, v(u(c))+528))
	if l == 0 {
		goto h
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	m.T0[aE].(func(*base.Module, i))(m, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
h:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(ba)
		m.ExcPending = 1
	}
	goto i
y:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if ad != 3 {
		goto z
	}
	ae = Fn17279(m, l0+180, R, y, 2, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae == 0 {
		goto A
	}
	ag = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ag)
	d = 0
	goto b
z:
	G = Fn28931(m, c+560, c+528, c+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	goto r
A:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 1))))
	if ah != 1 {
		goto B
	}
	ai = *I(p.Add(a, v(u(l0))+208))
	aj = *I(p.Add(a, v(u(l0))+204))
	if aj < 0 {
		goto C
	}
	h = l0 + 208
D:
	if h != 0 {
		goto E
	}
B:
	ak = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ak)
	d = 0
	goto b
E:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = L
	*J(p.Add(a, v(u(c))+12)) = L
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+8)) = am
	k = h + al*84
	an = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	A = *I(p.Add(a, v(u(k))+4))
	if A < 0 {
		goto F
	}
	C = A
G:
	ao = Fn28908(m, c+560, k, C, c+8, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto j
	}
	if ao == 0 {
		goto H
	}
	aq = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	r = 0
	goto f
C:
	h = ai
	goto D
j:
	aw = i(m.ExcTag)
	a9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn17270(m, c+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a9)
		m.ExcPending = 1
	}
	goto c
F:
	C = an
	goto G
H:
	ar = *I(p.Add(a, v(u(c))+20))
	g = *I(p.Add(a, v(u(c))+12))
	as = base.B2i32(g < 0)
	if g < 0 {
		goto I
	}
	D = g
J:
	if D == 0 {
		at = i(*B(p.Add(a, v(u(l0))+105)))
		*B(p.Add(a, v(u(l0))+106)) = b(at)
		r = 0
		goto f
	}
	au = *I(p.Add(a, v(u(c))+16))
	if g < 0 {
		goto K
	}
	E = c + 16
L:
	F = Fn28931(m, E, c+528, c+7)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto j
	}
	goto m
I:
	D = ar
	goto J
K:
	E = au
	goto L
w:
	m.G0 = c
	aN = Fn9042(m, i(bc))
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn25232(m, 131256)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto M
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(aT)
	Fn9043(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = 0
	goto e
M:
	aQ = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		{
			m.ExcTag = u(aQ)
			m.ExcVals[0] = v(bd)
			m.ExcPending = 1
		}
		goto a
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	H = aV
	goto t
u:
	N = 0
	goto v
n:
	K = aW
	goto o
p:
	O = 0
	goto q
}
func Fn18650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var at, s, au, av, aw, C, ax, Y, Z, t, ay, az, aA, aa, ab, D i
	var aB, E, F, aC, aD, G, H, aE, aF, aG, aH, e, aI, K, aJ, ac i
	var L, ad, ae, aK, w, aL, N, aM, O, g, c, d, aN, af, aO, P i
	var aP, aQ, Q, aR, x, aS, R, aT, aU, aV, y, ag, aW, aX, aY, k i
	var S, aZ, a0, ah, a1, a2, a3, T, a4, z, a5, U, a6, ai, V, aj i
	var l, f, ak, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, n, al i
	var h, o, bi, bj, bk, bl, W, bm, bn, bo, bp, bq, am, an, br, bs i
	var bt, q, ao, ap, bu, r i
	var bv, aq, X, A, ar, as j
	_, _, _ = ay, aL, a5
	at = m.G0
	s = at - 16
	m.G0 = s
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 340, 1))))
	if au != 1 {
		C = l4
		goto j
	}
	av = Fn20684(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	C = av
j:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, v(u(l0))+4))
	Z = ax - Y
	t = C + 10
	if u(t) <= u(Z) {
		ab = Y
		D = Z
		goto k
	}
	ay = Fn52151(m, l0, t)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+8))
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = aa
	D = aA - aa
k:
	if u(t) <= u(D) {
		e = ab
		goto g
	}
	if l1 == 0 {
		goto l
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	E = *I(p.Add(a, v(u(l1))+4))
	F = (C + 17) & -8
	if u(aB-E) < u(F) {
		goto m
	}
	*I(p.Add(a, v(u(l1))+4)) = E + F
	G = E
n:
	if G != 0 {
		goto o
	}
	r = 0
b:
	m.G0 = s + 16
	return r
a:
	return 0
g:
	if l3 != 0 {
		goto p
	}
	aI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aI)
	ad = e
q:
	ae = ad + 1
	aK = *I(p.Add(a, v(u(l2))+12))
	w = *I(p.Add(a, v(u(l2))+4))
	aL = base.B2i32(w < 0)
	if w < 0 {
		goto r
	}
	N = w
s:
	if N == 0 {
		ap = ae
		goto t
	}
	aM = *I(p.Add(a, v(u(l2))+8))
	if w < 0 {
		goto u
	}
	O = l2 + 8
v:
	g = ae
	c = O
w:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1688, 1))))
	if aN != 1 {
		k = g
		S = 0
		goto h
	}
	af = 0
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1690, 1))))
	if aO != 1 {
		Q = af
		goto i
	}
	P = 1
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 77, 1))))
	if aP != P {
		Q = P
		goto i
	}
	aQ = i(*B(p.Add(a, v(u(d))+1689)))
	if aQ&2 == 0 {
		goto x
	}
	Q = P
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Q)
	k = g + 1
	S = af
h:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 1))))
	if aZ != 1 {
		T = k
		goto y
	}
	a0 = *I(p.Add(a, u(d)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 356, 4)))
	if ah == 0 {
		goto z
	}
	a1 = *I(p.Add(a, v(u(d))+236))
	base.MemoryCopy(m, k, a1, ah)
z:
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 356, 4)))
	T = k + a3
y:
	a4 = *I(p.Add(a, v(u(c))+16))
	z = *I(p.Add(a, v(u(c))+8))
	a5 = base.B2i32(z < 0)
	if z < 0 {
		goto A
	}
	U = z
B:
	if U == 0 {
		h = T
		goto C
	}
	a6 = *I(p.Add(a, v(u(c))+12))
	if z < 0 {
		goto D
	}
	ai = c + 12
E:
	V = ai
	aj = U << 3
	l = T
F:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if ak == 0 {
		goto G
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if a7&a8 == 0 {
		goto c
	}
	n = l
d:
	al = aj + -8
	if al != 0 {
		V = V + 8
		aj = al
		l = n
		goto F
	}
	h = n
C:
	if S == 0 {
		goto e
	}
	o = *I(p.Add(a, u(c)))
	bi = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1690, 1))) = b(bi)
	bj = i(*B(p.Add(a, v(u(o))+1689)))
	bk = bj | 32
	*B(p.Add(a, v(u(o))+1689)) = b(bk)
	bl = *I(p.Add(a, u(o)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 356, 4)))
	if W == 0 {
		goto e
	}
	if W == 0 {
		goto e
	}
	bm = *I(p.Add(a, v(u(o))+236))
	base.MemoryFill(m, bm, i(255), W)
e:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 341, 1))))
	if bn != 1 {
		q = h
		goto f
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1695, 1))))
	if bo != 0 {
		q = h
		goto f
	}
	bp = i(*B(p.Add(a, v(u(d))+1688)))
	if bp != 1 {
		goto H
	}
	bq = i(*B(p.Add(a, v(u(d))+1690)))
	if bq != 0 {
		q = h
		goto f
	}
H:
	am = *I(p.Add(a, v(u(d))+4))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 280, 4)))
	if an == 0 {
		goto I
	}
	br = *I(p.Add(a, v(u(am))+36))
	base.MemoryCopy(m, h, br, an)
I:
	bs = *I(p.Add(a, v(u(d))+4))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 280, 4)))
	q = h + bt
f:
	ao = c + 80
	if ao != O+N*80 {
		g = q
		c = ao
		goto w
	}
	ap = q
t:
	if u(D) < u(t) {
		r = e
		goto b
	}
	bu = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = bu + (ap - e)
	r = e
	goto b
o:
	aH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 1))) = b(aH)
	e = G
	goto g
l:
	H = 0
	if l5 == H {
		r = H
		goto b
	}
	aE = m.G1
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+384)), 0, 4)))
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 2008, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = bv
	Fn52178(m, 1037, 1024, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = H
	goto b
m:
	aC = Fn52150(m, l1, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	G = aC
	goto n
p:
	aq = base.I64_extend_i32_s(l3 - e)
	X = aq<<1 ^ aq>>63
	if 128 <= v(X) {
		goto J
	}
	L = e
	as = X
K:
	*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))) = b(as)
	ad = L
	goto q
J:
	K = e
	A = X
L:
	aJ = base.I32_wrap_i64(A) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aJ)
	ac = K + 1
	ar = j(v(A) >> 7)
	if 16383 < v(A) {
		K = ac
		A = ar
		goto L
	}
	L = ac
	as = ar
	goto K
r:
	N = aK
	goto s
u:
	O = aM
	goto v
x:
	aR = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(aR)
	x = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 356, 4)))
	if R == 0 {
		y = x
		goto M
	}
	if R == 0 {
		goto N
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 236, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 240, 4)))
	base.MemoryCopy(m, aT, aU, R)
N:
	aV = *I(p.Add(a, u(c)))
	y = aV
M:
	ag = 1
	aW = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1690, 1))) = b(aW)
	aX = i(*B(p.Add(a, v(u(y))+1689)))
	aY = aX & 223
	*B(p.Add(a, v(u(y))+1689)) = b(aY)
	k = g + ag
	S = ag
	goto h
A:
	U = a4
	goto B
D:
	ai = a6
	goto E
c:
	bd = *I(p.Add(a, v(u(f))+4))
	be = *I(p.Add(a, u(f)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 280, 4)))
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, f, l, bd, -1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	n = bg
	goto d
G:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if a9 != 1 {
		goto O
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))))
	if ba == 0 {
		goto c
	}
	n = l
	goto d
O:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(bb)), 1690, 1))))
	if bc != 0 {
		n = l
		goto d
	}
	goto c
	goto c
}
func Fn20720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, E, g, F, G, H, K, t, L, N, O, P, w, Q, R i
	var S, h, d, T, U, V, x, W, X, Y, o, Z, aa, ab, ac, ad i
	var ae, af, ag, ah, ai, aj, k, ak, y, al, z, am, an, ao, ap, q i
	var l, aq, r, ar, as, at, c, A, au, av, aw, ax, n, ay, s, az i
	var aA, aB, e, aC, aD, aE, f i
	var B, C, aF, aG j
	D = m.G0
	b = D - 480
	m.G0 = b
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = B
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(b))+24)) = C
	*J(p.Add(a, v(u(b))+32)) = B
	*J(p.Add(a, v(u(b))+56)) = C
	Fn22975(m, b+72, b+32, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+52)) = 9916788
	*I(p.Add(a, v(u(b))+48)) = 12058
	g = 0
	F = Fn22968(m, b+72, l0, b+40, g, g, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
	P = *I(p.Add(a, v(u(b))+52))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	if w == 0 {
		goto j
	}
	Q = *I(p.Add(a, v(u(b))+40))
	m.T0[w].(func(*base.Module, i))(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
j:
	h = 1
	if F != 0 {
		f = h
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1108, 4)))
	if T == 0 {
		goto e
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if U != 0 {
		goto e
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if V != 18215488 {
		goto e
	}
	x = *I(p.Add(a, v(u(d))+1084))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	*I(p.Add(a, v(u(x))+4)) = W | 64
e:
	X = *I(p.Add(a, v(u(d))+24))
	if X == 0 {
		goto f
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if Y != 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	if base.B2i32(o == 18305704)|base.B2i32(o == 18307632) == 0 {
		goto f
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(b))+16)) = Z
	Fn52178(m, 1769, 0, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = h
b:
	m.G0 = b + 480
	return f
a:
	return 0
i:
	H = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	if t == 0 {
		goto l
	}
	L = *I(p.Add(a, v(u(b))+40))
	m.T0[t].(func(*base.Module, i))(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto m
	}
l:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
f:
	if l4 != 0 {
		goto n
	}
	q = 0
g:
	l = *I(p.Add(a, v(u(l0))+12))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	r = *I(p.Add(a, v(u(l))+4))
	if u(aq-r) < 432 {
		goto o
	}
	*I(p.Add(a, v(u(l))+4)) = r + 432
	c = r
p:
	if c == 0 {
		f = h
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l3
	*I(p.Add(a, v(u(c))+4)) = q
	*I(p.Add(a, u(c))) = 10274300
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = A
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = aG
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b+84)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = au
	switch A {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
c:
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+380)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	s = *I(p.Add(a, v(u(n))+4))
	if u(ay-s) < 8 {
		goto u
	}
	*I(p.Add(a, v(u(n))+4)) = s + 8
	e = s
v:
	if e != 0 {
		goto w
	}
	aC = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4))) = 0
	f = h
	goto b
n:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 1 {
		q = l4
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 136, 4)))
	if af == 0 {
		goto x
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	switch ag {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	default:
	}
	Fn52199(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 140, 4)))
	am = Fn9478(m, z)
	a = m.M
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ao = Fn11994(m, y, z, am, an, 4, 3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = ao
	goto g
h:
	f = 1
	goto b
x:
	y = Fn9798(m, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if y != 0 {
		goto C
	}
	goto h
d:
	*I(p.Add(a, u(b))) = k
	Fn52178(m, 1232, 0, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto h
y:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	k = aj
	goto d
B:
	k = b + 88
	goto d
A:
	k = b + 88
	goto d
z:
	k = b + 88
	goto d
o:
	ar = Fn52150(m, l, 432)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		c = ar
		goto p
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.MemoryCopy(m, c+40, b+88, i(392))
	goto c
s:
	base.MemoryCopy(m, c+40, b+88, i(200))
	goto c
r:
	base.MemoryCopy(m, c+40, b+88, i(228))
	goto c
q:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = av
	goto c
u:
	az = Fn52150(m, n, 8)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		e = az
		goto v
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
	aD = *I(p.Add(a, v(u(d))+412))
	*I(p.Add(a, v(u(d))+412)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = e
	aE = *I(p.Add(a, v(u(d))+416))
	*I(p.Add(a, v(u(d))+416)) = aE + 1
	f = 0
	goto b
}
func Fn21483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, w, ag, e, ah, f, x, y, ai, aj, ak, z, al, am, A, an i
	var ao, C, D, ap, aq, ar, as, at, h, n, au, av, E, aw, ax, ay i
	var az, aA, k, aB, F, aC, aD, aE, aF, aG, o, aH, G, aI, aJ, aK i
	var aL, d, H, aM, aN, g, q, K, aO, aP, aQ, aR, aS, aT, aU, aV i
	var L, aW, aX, N, O, aY, aZ, a0, a1, a2, P, a3, a4, Q, a5, R i
	var S, a6, a7, a8, a9, ba, bb, bc, bd, be, T, bf, bg, bh, bi, bj i
	var U, bk, bl, bm, bn, r, V, s, W, bo, bp, X, Y, bq, br, bs i
	var bt, Z, bu, aa, bv, bw, bx, by, bz, t, bA, ab, bB, bC, bD, bE i
	var bF, ac, bG, ad, bH, bI, bJ, bK, bL, bM, ae, bN, bO, bP, bQ, c i
	var af, bR j
	_, _ = ar, au
	l = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	e = ag + l1*88
	*I(p.Add(a, v(u(l0))+32)) = e
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	*I(p.Add(a, v(u(l0))+48)) = ah
	f = *I(p.Add(a, u(e)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 116, 4)))
	*I(p.Add(a, v(u(l0))+40)) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 144, 4)))
	*I(p.Add(a, v(u(l0))+44)) = y
	ai = i(*B(p.Add(a, v(u(e))+36)))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 69, 1))))
	*B(p.Add(a, v(u(l0))+61)) = b(aj)
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 172, 1))))
	*B(p.Add(a, v(u(l0))+60)) = b(ak)
	z = *I(p.Add(a, v(u(f))+12))
	al = ai & base.B2i32(z != l)
	*B(p.Add(a, v(u(l0))+52)) = b(al)
	am = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, v(u(l0))+56)) = am
	if z == l {
		c = l
		goto b
	}
	af = *J(p.Add(a, v(u(f))+128))
	*J(p.Add(a, v(u(l0))+64)) = af
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = -1
	A = *I(p.Add(a, v(u(f))+8))
	*I(p.Add(a, v(u(l0))+36)) = A
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 128, 8)))
	*J(p.Add(a, v(u(l0))+64)) = af | bR
	switch x + -6 {
	case 0, 4:
		goto g
	default:
	}
h:
	ao = *I(p.Add(a, v(u(e))+8))
	if ao == 0 {
		h = w
		goto i
	}
	C = *I(p.Add(a, v(u(l0))+20))
	D = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, C, 10, D, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+76))
	h = at
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 76, 4)))
	au = base.B2i32(l1 != n)
	if l1 != n {
		goto e
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 527, 1))))
	if av&2 == 0 {
		k = h
		goto j
	}
	E = *I(p.Add(a, v(u(l0))+20))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 20, 4)))
	ay = m.T0[ax].(func(*base.Module, i, i, i, i) i)(m, E, 19, 0, h+526)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto c
	}
	aA = *I(p.Add(a, v(u(l0))+76))
	k = aA
j:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 529, 1))))
	if aB&2 == 0 {
		o = k
		goto k
	}
	F = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	aE = m.T0[aD].(func(*base.Module, i, i, i, i) i)(m, F, 22, 0, k+526)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto c
	}
	aG = *I(p.Add(a, v(u(l0))+76))
	o = aG
k:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 528, 1))))
	if aH&2 == 0 {
		goto e
	}
	G = *I(p.Add(a, v(u(l0))+20))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 20, 4)))
	aK = m.T0[aJ].(func(*base.Module, i, i, i, i) i)(m, G, 20, 0, o+526)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto c
	}
e:
	d = 1
	H = *I(p.Add(a, v(u(l0))+20))
	aM = *I(p.Add(a, v(u(l0))+32))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 16, 4)))
	if g != 0 {
		goto l
	}
	q = 8
m:
	K = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 20, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i, i, i) i)(m, H, q, K, K)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = d
		goto b
	}
	aS = Fn21436(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = d
		goto b
	}
	aU = *I(p.Add(a, v(u(l0))+36))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 220, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 144, 4)))
	if L != 0 {
		goto n
	}
	N = 0
o:
	O = *I(p.Add(a, v(u(l0))+20))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 32, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, O)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(a0)), 268, 4))) = N
	if g == 0 {
		goto p
	}
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 1))))
	P = *I(p.Add(a, v(u(l0))+20))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 32, 4)))
	Q = m.T0[a4].(func(*base.Module, i) i)(m, P)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a2 != 0 {
		R = 1
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 160, 8))) = 1
	R = 0
q:
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 152, 1))) = b(R)
p:
	S = *I(p.Add(a, v(u(l0))+20))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 28, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, S)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		c = d
		goto b
	}
	ba = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 56, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto r
	}
	be = *I(p.Add(a, v(u(l0))+48))
	T = *I(p.Add(a, v(u(l0))+20))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 32, 4)))
	bh = m.T0[bg].(func(*base.Module, i) i)(m, T)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn21437(m, l0, be, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
r:
	if g == 0 {
		goto d
	}
	U = *I(p.Add(a, v(u(l0))+20))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 8, 4)))
	bm = m.T0[bl].(func(*base.Module, i) i)(m, U)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	V = *I(p.Add(a, v(u(g))+8))
	if u(r+V) <= u(r) {
		goto d
	}
	s = r
	W = V
s:
	bo = Fn21483(m, l0, s)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto c
	}
	X = W + -1
	if X != 0 {
		s = s + 1
		W = X
		goto s
	}
d:
	Y = *I(p.Add(a, v(u(l0))+20))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 24, 4)))
	bs = m.T0[br].(func(*base.Module, i, i) i)(m, Y, q)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		c = d
		goto b
	}
	if l1 != n {
		goto f
	}
	Z = *I(p.Add(a, v(u(l0))+76))
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 528, 1))))
	if bu&2 == 0 {
		t = Z
		goto t
	}
	aa = *I(p.Add(a, v(u(l0))+20))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 24, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i) i)(m, aa, 20)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx != 0 {
		c = d
		goto b
	}
	bz = *I(p.Add(a, v(u(l0))+76))
	t = bz
t:
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 529, 1))))
	if bA&2 == 0 {
		ac = t
		goto u
	}
	ab = *I(p.Add(a, v(u(l0))+20))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 24, 4)))
	bD = m.T0[bC].(func(*base.Module, i, i) i)(m, ab, 22)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		c = d
		goto b
	}
	bF = *I(p.Add(a, v(u(l0))+76))
	ac = bF
u:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 527, 1))))
	if bG&2 == 0 {
		goto f
	}
	ad = *I(p.Add(a, v(u(l0))+20))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 24, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, i) i)(m, ad, 19)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		c = d
		goto b
	}
f:
	bL = *I(p.Add(a, v(u(l0))+32))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	if bM == 0 {
		goto v
	}
	ae = *I(p.Add(a, v(u(l0))+20))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 24, 4)))
	bP = m.T0[bO].(func(*base.Module, i, i) i)(m, ae, 10)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		c = d
		goto b
	}
v:
	c = 0
b:
	return c
c:
	return 1
g:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	*I(p.Add(a, v(u(l0))+80)) = an
	goto h
a:
	return 0
l:
	q = 9
	goto m
n:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 12, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 372, 4)))
	N = aX
	goto o
}
func Fn24064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, d, q, am, y, O, P, Q, z, an, ao, R, l, A, S, c i
	var ap, aq, ar, n, r, as, T, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, V, aF, aG, aH, aI, W, aJ, X, aK, C, Y, aL, aM i
	var aN, aO, D, aP, aQ, aR, aS, E, aT, Z, aU, aV, aa, s, aW, F i
	var aX, ab, ac, g, f, t, w, aY, G, ad, aZ, a0, a1, ae, af, a2 i
	var a3, ag, ah, a4, a5, a6, o, ai, aj, a7, a8, a9, ba, e, ak, K i
	var bb i
	var x, L, bc, bd, be, N, bf, bg j
	_, _, _, _, _ = au, av, ax, aV, a5
	al = m.G0
	d = al - 48
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	*I(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = 10283384
	q = Fn9012(m, 60)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	base.MemoryFill(m, q, i(0), i(60))
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 8))) = x
	y = 0
	*I(p.Add(a, v(u(l0))+68)) = y
	*I(p.Add(a, v(u(l0))+20)) = q
	O = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4))) = q + O
	*J(p.Add(a, v(u(l0))+24)) = x
	P = 32
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+P)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = y
	Q = l0 + 100
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 4))) = y
	*I(p.Add(a, v(u(l0))+96)) = 15
	z = P
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	ao = *I(p.Add(a, v(u(l0))+96))
	if ao < 0 {
		goto e
	}
	R = Q
f:
	l = R + z
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = A
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l+-12)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(l+-32)), 0, 8))) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-4)), 0, 1))) = b(A)
	*J(p.Add(a, base.MemoryEA(m, v(u(l+-24)), 0, 8))) = L
	*B(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 1))) = b(A)
	S = z + 36
	if S != 572 {
		z = S
		goto d
	}
	c = *I(p.Add(a, v(u(l0))+4))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5844, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 640, 4))) = ap
	aq = *I(p.Add(a, v(u(c))+1024))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	*I(p.Add(a, v(u(l0))+16)) = ar
	n = l0 + 16
	r = c + 3128
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if as&15 != 0 {
		goto g
	}
	T = 0
	at = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if at == T {
		goto h
	}
g:
	au = Fn9547(m, r, 0)
	a = m.M
h:
	av = Fn24065(m, l0+92, c+4596)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn9550(m, r)
	a = m.M
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6228, 4)))
	*I(p.Add(a, v(u(l0))+88)) = ay
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6232, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 644, 1))) = b(az)
	bc = *J(p.Add(a, v(u(c))+1440))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 648, 8))) = bc
	bd = *J(p.Add(a, v(u(c))+1432))
	*J(p.Add(a, v(u(l0))+80)) = bd
	aA = *I(p.Add(a, v(u(c))+v(k[7])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 656, 4))) = aA
	aB = *I(p.Add(a, v(u(c))+v(k[8])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 660, 4))) = aB
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6329, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 1))) = b(aC)
	aD = i(*B(p.Add(a, v(u(c))+v(k[9]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 665, 1))) = b(aD)
	aE = i(*B(p.Add(a, v(u(c))+v(k[10]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 666, 1))) = b(aE)
	V = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, v(u(l0))+8))
	if aF != 0 {
		X = V
		goto i
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 1024, 4)))
	aH = *I(p.Add(a, v(u(l0))+20))
	Fn25558(m, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 4, 4))) = 0
	X = W
i:
	Fn24066(m, X, l0+O, 2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 5844, 4))) = 0
	Y = Fn9012(m, 376)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn28322(m, Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto j
	}
	D = *I(p.Add(a, v(u(C))+v(k[11])))
	*I(p.Add(a, v(u(C))+v(k[11]))) = aM
	if D == 0 {
		goto k
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 4, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, D)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
k:
	aS = *I(p.Add(a, v(u(l0))+4))
	E = aS + 3128
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if aT&15 != 0 {
		goto l
	}
	Z = 0
	aU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(4), 4))), base.Ui32(Z), base.Ui32(i(10))))
	if aU == Z {
		goto m
	}
l:
	aV = Fn9547(m, E, 0)
	a = m.M
m:
	aa = 0
	s = *I(p.Add(a, v(u(l0))+4))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4600, 4)))
	if aW < aa {
		goto n
	}
	*I(p.Add(a, v(u(s))+v(k[12]))) = 0
	g = 15
	f = s
	t = aa
o:
	w = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))) = b(w)
	N = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = N
	*B(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 1))) = b(w)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = w
	*J(p.Add(a, v(u(d))+8)) = N
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4608, 4)))
	if t < w {
		goto p
	}
	G = t
q:
	if g == G {
		goto b
	}
	if u(g) <= u(G) {
		goto r
	}
	ad = f + 4596
	aZ = Fn24067(m, ad, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto b
	}
	a1 = *I(p.Add(a, v(u(f))+v(k[13])))
	ae = *I(p.Add(a, v(u(f))+v(k[12])))
	if ae < 0 {
		goto s
	}
	af = ae
t:
	if g == af {
		goto b
	}
u:
	Fn24068(m, ad, d+8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(f))+v(k[13])))
	ag = *I(p.Add(a, v(u(f))+v(k[12])))
	if ag < 0 {
		goto v
	}
	ah = ag
w:
	if g != ah {
		goto u
	}
b:
	a4 = *I(p.Add(a, v(u(l0))+4))
	a5 = Fn9550(m, a4+3128)
	a = m.M
	e = *I(p.Add(a, v(u(l0))+4))
	ak = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6232, 1))) = b(ak)
	*I(p.Add(a, v(u(e))+v(k[14]))) = ak
	K = 0
	*I(p.Add(a, v(u(e))+v(k[7]))) = K
	*J(p.Add(a, v(u(e))+1432)) = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 6328, 2))) = h(K)
	*B(p.Add(a, v(u(e))+v(k[10]))) = b(K)
	bb = *I(p.Add(a, v(u(e))+v(k[8])))
	*I(p.Add(a, v(u(e))+v(k[8]))) = bb & -8194
	bg = *J(p.Add(a, v(u(e))+1440))
	*J(p.Add(a, v(u(e))+1440)) = bg&-1835265 | 256
	m.G0 = d + 48
	return l0
c:
	return 0
e:
	R = an
	goto f
a:
	a6 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == 0 {
		goto x
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	aj = 0
	*I(p.Add(a, v(u(o))+16)) = aj
	if ai == aj {
		goto y
	}
	Fn15162(m, o+16, ai)
	a = m.M
y:
	Fn9018(m, o, 60)
	a = m.M
x:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	if -1 < a7 {
		goto z
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 84, 4)))
	Fn9058(m, a8)
	a = m.M
z:
	a9 = *I(p.Add(a, v(u(n))+12))
	if -1 < a9 {
		goto A
	}
	ba = *I(p.Add(a, v(u(n))+16))
	Fn9058(m, ba)
	a = m.M
A:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto c
j:
	aO = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, Y, 376)
	a = m.M
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto a
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4608, 4))) = 0
	F = *I(p.Add(a, v(u(l0))+4))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4612, 4)))
	ab = *I(p.Add(a, v(u(F))+v(k[12])))
	if -1 < ab {
		goto B
	}
	ac = aX
C:
	g = ac
	f = F
	t = ab
	goto o
B:
	ac = 15
	goto C
p:
	G = aY
	goto q
r:
	if t < 0 {
		goto D
	}
	*I(p.Add(a, v(u(f))+v(k[12]))) = g
	goto b
s:
	af = a1
	goto t
v:
	ah = a3
	goto w
D:
	*I(p.Add(a, v(u(f))+v(k[13]))) = g
	goto b
}
func Fn25492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, D, an, E, ao, o, q, F, Q, G, ap, R, aq, ar, as, T i
	var at, au, U, av, r, aw, ax, ay, az, aA, H, aB, V, aC, s, aD i
	var aE, aF, J, W, aG, X, aH, Y, aI, t, Z, aa, ab, aJ, ac, aK i
	var w, aL, aM, aN, k, aO, x, y, h, aP, aQ, aR, c, j, aS, ad i
	var ae, aT, K, af, ag, ah, L, aU, ai, aj, z, aV, aW, d, e, aX i
	var aY, aZ, a0, a1, a2, a3, a4, l, A, f, g, N, ak, al, O, a5 i
	var a6, a7, n, C, a8, am i
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(P)
	D = *I(p.Add(a, v(u(l0))+32))
	an = *I(p.Add(a, v(u(l0))+44))
	if u(an) <= u(D) {
		am = P
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+-1)), 0, 1))))
	ao = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 1736, 4)))
	q = D
	F = 0
g:
	Q = 1
	*I(p.Add(a, v(u(l0))+32)) = q + Q
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ap = i(*B(p.Add(a, v(u(l0))+56)))
	if ap != Q {
		goto l
	}
	R = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = R + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))) = b(G)
l:
	aq = i(*B(p.Add(a, v(u(l0))+96)))
	ar = aq | G
	*B(p.Add(a, v(u(l0))+96)) = b(ar)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 108, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4)))
	if T == 0 {
		goto h
	}
	at = *I(p.Add(a, v(u(l0))+32))
	au = *I(p.Add(a, v(u(l0))+44))
	U = m.T0[T].(func(*base.Module, i, i, i) i)(m, o, at+-1, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	if U == 0 {
		goto h
	}
	r = U + -1
	aw = i(*B(p.Add(a, v(u(l0))+56)))
	if aw != 1 {
		goto m
	}
	if r == 0 {
		goto n
	}
	ax = *I(p.Add(a, v(u(l0))+64))
	ay = *I(p.Add(a, v(u(l0))+32))
	base.MemoryCopy(m, ax, ay, r)
n:
	az = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = az + r
m:
	aA = *I(p.Add(a, v(u(l0))+32))
	H = aA + r
	*I(p.Add(a, v(u(l0))+32)) = H
	aB = *I(p.Add(a, v(u(l0))+44))
	if u(H) < u(aB) {
		q = H
		goto g
	}
i:
	return 0
f:
	return am
h:
	V = G & 255
	if V == 92 {
		goto o
	}
	aC = *I(p.Add(a, v(u(l0))+32))
	t = aC
p:
	if V == E {
		goto q
	}
	n = t
	C = F
d:
	a8 = *I(p.Add(a, v(u(l0))+44))
	if u(n) < u(a8) {
		q = n
		F = C
		goto g
	}
	goto i
c:
	return 0
o:
	s = *I(p.Add(a, v(u(l0))+32))
	aD = *I(p.Add(a, u(l0)))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 1434, 1))))
	if aE&16 != 0 {
		t = s
		goto p
	}
	aF = *I(p.Add(a, v(u(l0))+44))
	if u(aF) <= u(s) {
		goto i
	}
	J = 1
	W = s + J
	*I(p.Add(a, v(u(l0))+32)) = W
	aG = i(*B(p.Add(a, v(u(l0))+56)))
	if aG != J {
		n = W
		C = J
		goto d
	}
	X = 1
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	Y = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = Y + X
	*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))) = b(aH)
	aI = *I(p.Add(a, v(u(l0))+32))
	n = aI
	C = X
	goto d
q:
	Z = 1
	aa = t + Z
	*I(p.Add(a, v(u(l0))+32)) = aa
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	aJ = i(*B(p.Add(a, v(u(l0))+56)))
	if aJ != Z {
		w = aa
		goto r
	}
	ac = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = ac + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))) = b(ab)
	aK = *I(p.Add(a, v(u(l0))+32))
	w = aK
r:
	if E == ab&255 {
		n = w
		C = 1
		goto d
	}
	*I(p.Add(a, v(u(l0))+32)) = w + -1
	aL = i(*B(p.Add(a, v(u(l0))+56)))
	if aL != 1 {
		goto s
	}
	aM = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = aM + -1
s:
	aN = *I(p.Add(a, u(l0)))
	k = w + -2
	aO = *I(p.Add(a, v(u(l0))+36))
	x = aO + l1
	y = k - x
	h = Fn13858(m, aN+4, y+1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	if h == 0 {
		return 9359917
	}
	aQ = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = aQ + l1
	aR = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = aR + -1
	if F == 0 {
		goto t
	}
	if x == k {
		O = h
		goto u
	}
	c = h
	j = x
v:
	aS = *I(p.Add(a, v(u(o))+108))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 4, 4)))
	if ad == 0 {
		goto j
	}
	ae = m.T0[ad].(func(*base.Module, i, i, i) i)(m, o, j, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if ae == 0 {
		goto j
	}
	K = c
	af = ae
	ag = j + -1
w:
	ah = 1
	L = ag + ah
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aU)
	ai = K + ah
	aj = af + -1
	if aj != 0 {
		K = ai
		af = aj
		ag = L
		goto w
	}
	N = ai
	ak = L
x:
	al = ak + 1
	if al != k {
		c = N
		j = al
		goto v
	}
	O = N
u:
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(a5)
	*I(p.Add(a, v(u(l0))+8)) = O - h
	am = h
	goto f
t:
	*I(p.Add(a, v(u(l0))+8)) = y
	if y == 0 {
		goto y
	}
	base.MemoryCopy(m, h, x, y)
y:
	a6 = *I(p.Add(a, v(u(l0))+8))
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+a6)), 0, 1))) = b(a7)
	return h
j:
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	aV = *I(p.Add(a, u(l0)))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 1434, 1))))
	if aW&16 != 0 {
		goto e
	}
	if z != 92 {
		goto e
	}
	d = j + 1
	if d == k {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if 94 < e {
		goto z
	}
	if e == 37 {
		goto k
	}
	if e == 48 {
		goto A
	}
	if e != 90 {
		l = c
		A = e
		goto b
	}
	aX = 26
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aX)
	f = c
	g = d
a:
	N = f + 1
	ak = g
	goto x
e:
	if z != E {
		goto B
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(z)
	f = c
	g = j + 1
	goto a
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(A)
	f = l
	g = d
	goto a
k:
	a3 = 92
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a3)
	a4 = i(*B(p.Add(a, u(d))))
	l = c + 1
	A = a4
	goto b
A:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a2)
	f = c
	g = d
	goto a
z:
	switch e + -110 {
	case 0:
		goto C
	case 1, 2, 3, 5:
		l = c
		A = e
		goto b
	case 4:
		goto D
	case 6:
		goto E
	default:
	}
	switch e + -95 {
	case 0:
		goto k
	default:
		l = c
		A = e
		goto b
	case 3:
	}
	a1 = 8
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a1)
	f = c
	g = d
	goto a
D:
	a0 = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(a0)
	f = c
	g = d
	goto a
E:
	aZ = 9
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aZ)
	f = c
	g = d
	goto a
C:
	aY = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(aY)
	f = c
	g = d
	goto a
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(z)
	f = c
	g = j
	goto a
}
func Fn25680(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var ad, f, ae, e, af, ag, ah, ai, aj, ak, A, al, am, an, ao, ap i
	var aq, q, ar, as, at, au, l, k, r, C, av, aw, ax, ay, az, aA i
	var g, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, s, E, F, G, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, H, K, t, L, N, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, w, O, P, Q i
	var x, n, R, S, o, bo, T, bp, bq, br, y, U, bs, bt, V, bu i
	var bv, c i
	var bw, bx, by, bz, bA, W, bB j
	var X, Y, Z, aa, ab, ac, z d
	_, _, _ = ao, ay, aD
	ad = l3
	f = 0
	ae = m.G0
	e = ae - 80
	m.G0 = e
	if l1 == f {
		c = f
		goto b
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = m.T0[ag].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 2 {
		goto g
	}
	aj = *I(p.Add(a, u(l1)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 672, 4)))
	A = m.T0[ak].(func(*base.Module, i) i)(m, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if A != 9 {
		l = l1
		k = A
		goto h
	}
	am = *I(p.Add(a, u(l1)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 668, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 672, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = q
	k = at
h:
	if k != 8 {
		goto i
	}
	r = l
j:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 196, 4)))
	if C != 0 {
		r = C
		goto j
	}
	x = 1
	n = r
	z = d(0)
d:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 244, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 8))) = z
	*I(p.Add(a, v(u(R))+4)) = x
	S = *I(p.Add(a, v(u(n))+164))
	if S == -1 {
		c = f
		goto b
	}
	o = *I(p.Add(a, v(u(n))+192))
	by = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 48, 8)))
	if by&l2 == 0 {
		c = f
		goto b
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 100, 4)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(bo)), 136, 8)))
	if j(v(bz)>>(uint(base.I64_extend_i32_u(S))%64))&1 == 0 {
		c = f
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 248, 1))) = b(ad)
	T = *I(p.Add(a, v(u(n))+160))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 188, 4)))
	bA = m.T0[bq].(func(*base.Module, i) j)(m, T)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+68)), 0, 8))) = W
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e+76)), 0, 4))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 8))) = W
	*J(p.Add(a, v(u(e))+52)) = -4294967296
	*J(p.Add(a, v(u(e))+28)) = 26
	*B(p.Add(a, v(u(e))+48)) = b(y)
	*J(p.Add(a, v(u(e))+40)) = -1
	*I(p.Add(a, v(u(e))+36)) = y
	*J(p.Add(a, v(u(e))+16)) = bA
	*I(p.Add(a, v(u(e))+12)) = n
	U = *I(p.Add(a, v(u(n))+164))
	*I(p.Add(a, v(u(e))+24)) = U
	*I(p.Add(a, v(u(e))+8)) = o
	bs = *I(p.Add(a, v(u(o))+100))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 1708, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 128, 8)))
	*J(p.Add(a, v(u(V))+128)) = bB | j(1)<<(uint(base.I64_extend_i32_u(U))%64)
	bu = Fn25683(m, l0, e+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = bu
b:
	m.G0 = e + 80
	return c
c:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 188, 4)))
	bx = m.T0[a8].(func(*base.Module, i) j)(m, g)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if bx != 0 {
		c = f
		goto b
	}
	ba = *I(p.Add(a, u(h)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 116, 4)))
	bc = m.T0[bb].(func(*base.Module, i) i)(m, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 2 {
		c = f
		goto b
	}
	be = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 672, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 8 {
		c = f
		goto b
	}
	if k != 5 {
		goto k
	}
	bi = *I(p.Add(a, u(g)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 128, 4)))
	aa = m.T0[bj].(func(*base.Module, i) d)(m, g)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if base.F64_gt(aa, d(0)) != 0 {
		ac = aa
		goto e
	}
	c = f
	goto b
g:
	aX = *I(p.Add(a, u(l1)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 116, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 12 {
		c = f
		goto b
	}
	a1 = *I(p.Add(a, u(l1)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 672, 4)))
	a3 = m.T0[a2].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 14 {
		c = f
		goto b
	}
	H = l1 + 164
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = 0
	N = base.B2i32(t != L)
	if t == L {
		c = N
		goto b
	}
	a5 = Fn25680(m, l0, t, l2, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		H = K
		goto l
	}
	c = N
	goto b
a:
	return 0
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 128, 4)))
	if av != 2 {
		c = f
		goto b
	}
	aw = *I(p.Add(a, u(l)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 668, 4)))
	ay = m.T0[ax].(func(*base.Module, i) i)(m, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	aB = *I(p.Add(a, u(l)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 668, 4)))
	aD = m.T0[aC].(func(*base.Module, i) i)(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, v(u(l))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 188, 4)))
	bw = m.T0[aH].(func(*base.Module, i) j)(m, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if bw != 0 {
		goto c
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 116, 4)))
	aL = m.T0[aK].(func(*base.Module, i) i)(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 2 {
		goto c
	}
	aN = *I(p.Add(a, u(g)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 672, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 8 {
		goto c
	}
	if k != 6 {
		goto m
	}
	aR = *I(p.Add(a, u(h)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 128, 4)))
	X = m.T0[aS].(func(*base.Module, i) d)(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if base.F64_gt(X, d(0)) != 0 {
		Z = X
		goto f
	}
	goto c
f:
	s = g
n:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 196, 4)))
	if E != 0 {
		s = E
		goto n
	}
	if k == 7 {
		goto o
	}
	F = 1
p:
	if k == 6 {
		goto q
	}
	G = F
r:
	x = G
	n = s
	z = Z
	goto d
m:
	if k != 7 {
		goto c
	}
	aU = *I(p.Add(a, u(h)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 128, 4)))
	Y = m.T0[aV].(func(*base.Module, i) d)(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.F64_ge(Y, d(0)) == 0 {
		goto c
	}
	Z = Y
	goto f
o:
	F = 2
	goto p
q:
	G = 3
	goto r
e:
	w = h
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 196, 4)))
	if O != 0 {
		w = O
		goto s
	}
	if k == 4 {
		goto t
	}
	P = 1
u:
	if k == 5 {
		goto v
	}
	Q = P
w:
	x = Q
	n = w
	z = ac
	goto d
k:
	if k != 4 {
		c = f
		goto b
	}
	bl = *I(p.Add(a, u(g)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 128, 4)))
	ab = m.T0[bm].(func(*base.Module, i) d)(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if base.F64_ge(ab, d(0)) == 0 {
		c = f
		goto b
	}
	ac = ab
	goto e
t:
	P = 2
	goto u
v:
	Q = 3
	goto w
}
func Fn25688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, ah, ai, aP, aQ, aj, ak, N, aR, aS, O, h, r, P, k, d i
	var l, al, aT, am, aU, aV, Q, aW, aX, aY, aZ, a0, s, a1, t, w i
	var a2, R, x, S, T, e, U, a3, an, ao, ap, aq, y, ar, a4, a5 i
	var a6, a7, a8, as, a9, ba, bb, z, bc, at, A, au, C, D, bd, E i
	var F, be, V, G, W, X, n, K, Y, o, q, Z, aa, bf, av, aw i
	var ax, L, c, ay, ab, az, aA, ac, aB, aC, ad, aD, aE, bg, bh, aF i
	var bi, aG, aH, ae, aI, bj, bk, bl, bm, aJ, aK, bn, bo, bp, bq, br i
	var bs, aL, bt, bu, af, aM, aN, aO, bv, bw, bx, by, f, g i
	var bz, bA j
	ag = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(ag)
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if ah != 0 {
		goto n
	}
	f = ag
	g = 1
b:
	if l3 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
o:
	return g
a:
	return 0
n:
	ai = l1 + 888
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ai+l2<<2)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	aj = l2 * 112
	ak = aQ + aj
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(N)), 18, 2))))
	aS = *I(p.Add(a, v(u(ak))+12))
	O = 0
	h = N
	r = ah
	P = O
	k = aP
	d = N + aS*24
	l = O
	al = O
p:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 280, 4)))
	Q = m.T0[aV].(func(*base.Module, i) i)(m, am)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 116, 4)))
	aZ = m.T0[aY].(func(*base.Module, i) i)(m, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ != 1 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 156, 4)))
	if k&1 == 0 {
		S = h
		T = k
		goto e
	}
	if u(d) <= u(h) {
		S = h
		T = k
		goto e
	}
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	t = h
	w = k
q:
	if a1&1 != 0 {
		goto r
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if a2 == s {
		S = t
		T = w
		goto e
	}
r:
	R = i(u(w) >> 1)
	x = t + 24
	if w&2 == 0 {
		e = x
		U = R
		goto h
	}
	if u(x) < u(d) {
		t = x
		w = R
		goto q
	}
	e = x
	U = R
h:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1800, 4)))
	if a3 == 0 {
		goto d
	}
	an = *I(p.Add(a, v(u(l1))+160))
	ao = an + aj
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 52, 4)))
	if e == ap {
		goto d
	}
	if e == d {
		goto d
	}
	aq = *I(p.Add(a, v(u(ao))+12))
	if aq == 0 {
		goto d
	}
	y = ap
	ar = aq
s:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if a4 == 0 {
		goto i
	}
	a5 = *I(p.Add(a, v(u(l1))+48))
	a6 = i(*H(p.Add(a, base.MemoryEA(m, v(u(y+16)), 0, 2))))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a5+a6<<2+-4)), 0, 4)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(a7)), 72, 8)))
	if bz == 0 {
		goto i
	}
	a8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 2))))
	if a8&1152 == 0 {
		goto a
	}
i:
	as = ar + -1
	if as != 0 {
		y = y + 24
		ar = as
		goto s
	}
d:
	if e != d {
		o = e
		q = P
		Z = U
		aa = d
		goto f
	}
	if P&1 != 0 {
		goto a
	}
	a9 = *I(p.Add(a, v(u(l1))+4))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(a9)), 17, 1))))
	if ba&128 == 0 {
		goto a
	}
	bb = *I(p.Add(a, u(l1)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 444, 4)))
	if z == 64 {
		goto a
	}
	if z == l2 {
		goto a
	}
	bc = *I(p.Add(a, v(u(l1))+160))
	at = bc + z*112
	A = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 52, 4)))
	au = *I(p.Add(a, v(u(at))+12))
	C = A + au*24
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ai+z<<2)), 0, 4)))
	if D&1 == 0 {
		W = A
		X = D
		goto g
	}
	if au == 0 {
		W = A
		X = D
		goto g
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	E = A
	F = D
t:
	if bd&1 != 0 {
		goto u
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if be == s {
		W = E
		X = F
		goto g
	}
u:
	V = i(u(F) >> 1)
	G = E + 24
	if F&2 == 0 {
		n = G
		K = V
		goto j
	}
	if u(G) < u(C) {
		E = G
		F = V
		goto t
	}
	n = G
	K = V
j:
	Y = 1
	if n != C {
		o = n
		q = Y
		Z = K
		aa = C
		goto f
	}
	if l != 0 {
		o = n
		q = Y
		Z = K
		aa = C
		goto f
	}
	f = 0
	g = Y
	goto b
v:
	if az == 0 {
		goto k
	}
	ac = -1
	if ac < c {
		goto k
	}
	aB = 1
	*B(p.Add(a, u(l4))) = b(aB)
	if q&aB != 0 {
		aD = ac
		goto l
	}
	aL = ac
w:
	bt = *I(p.Add(a, v(u(l1))+160))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt+l2*112)), 52, 4)))
	af = base.I32_div_s(ab-bu, i(24))
	if c == -1 {
		goto x
	}
	aM = af
	aN = aL
y:
	f = aM
	g = aN
	goto b
c:
	return 0
e:
	e = S
	U = T
	goto h
f:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bf != s {
		goto a
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 80, 8)))
	if bA&(j(1)<<(uint(base.I64_extend_i32_u(l2))%64)) == 0 {
		goto a
	}
	av = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 18, 2))))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	if aw == 1 {
		c = l
		goto m
	}
	if av&128 != 0 {
		goto z
	}
	ax = 2
A:
	if aw == ax {
		goto B
	}
	L = -1
C:
	if l != 0 {
		goto D
	}
	c = L
m:
	ay = 1
	ab = o + 24
	az = (i(u(av^aR)>>7) | al) & ay
	aA = *I(p.Add(a, u(r)))
	if aA != 0 {
		h = ab
		r = aA
		P = q
		k = i(u(Z) >> (uint(ay) % 32))
		d = aa
		l = c
		al = az
		goto p
	}
	goto v
g:
	n = W
	K = X
	goto j
z:
	ax = 3
	goto A
B:
	L = 1
	goto C
D:
	if L != l {
		goto a
	}
	c = L
	goto m
x:
	aO = *I(p.Add(a, v(u(l1))+4))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 328, 4)))
	bx = m.T0[bw].(func(*base.Module, i, i, i, i) i)(m, aO, l2, af+-1, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	f = af
	g = bx << 30 >> 31
	goto b
l:
	aE = *I(p.Add(a, v(u(l1))+160))
	bg = *I(p.Add(a, u(l1)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 444, 4)))
	aF = 112
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aE+bh*aF)), 52, 4)))
	aG = base.I32_div_s(ab-bi, i(24))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aE+l2*aF)), 12, 4)))
	ae = aG + aH
	if c != -1 {
		aM = ae
		aN = aD
		goto y
	}
	aI = *I(p.Add(a, v(u(l1))+4))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 328, 4)))
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, aI, l2, aH+-1, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto c
	}
	if bl&2 == 0 {
		goto E
	}
	aJ = -1
	aK = *I(p.Add(a, v(u(l1))+4))
	bn = *I(p.Add(a, u(l1)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 444, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 328, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i, i) i)(m, aK, bo, aG+aJ, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if br&2 != 0 {
		f = ae
		g = aJ
		goto b
	}
E:
	f = ae
	g = 0
	goto b
k:
	aC = 1
	if u(aC) < u(c) {
		goto F
	}
	ad = aC
G:
	if q&1 == 0 {
		aL = ad
		goto w
	}
	aD = ad
	goto l
F:
	ad = c
	goto G
}
func Fn25928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, c, aG, aH, o, ac, aI, aJ, aK, aL, aM, aN, aO, aP, ad, aQ i
	var aR, aS, aT, q, aU, ae, af, H, t, w, x, g, aV, aW, aX, aY i
	var aZ, a0, a1, K, a2, y, z, L, a3, ag, ah, N, ai, e, A, O i
	var aj, r, ak, a4, a5, a6, a7, a8, a9, ba, bb, bc, d, C, P, s i
	var al, bd, be, bf, bg, bh, bi, bj, am, bk, bl, f, an, ao, bm, Q i
	var ap, R, S, aq, bn, T, ar, D, as, at, au, U, E, V, av, aw i
	var h, bo, k, W, ax, X, bp, ay, az, Y, F, Z, bq, aa, br, aA i
	var l, bs, bt, ab, aB, G, bu, aC, n i
	var bv, bw, bx, by, aD, bz, aE j
	_, _, _, _ = aL, aY, a7, bg
	aF = m.G0
	c = aF - 80
	m.G0 = c
	switch l2 + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	if aT < l2 {
		goto i
	}
	q = *I(p.Add(a, u(l3)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = aU
	ae = 4
	af = q + ae
	H = l0 + ae
	if H == l1 {
		goto j
	}
	t = l0
	w = H
	x = af
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 99, 1))))
	if aV != 0 {
		K = g
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = g + 99
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*I(p.Add(a, v(u(c))+72)) = 13417
	aW = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 300, 4)))
	bx = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+32)) = bx
	aY = m.T0[aX].(func(*base.Module, i, i, i, i) i)(m, g, c+32, 2, c+68)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 1
	*B(p.Add(a, v(u(g))+99)) = b(a0)
	a1 = *I(p.Add(a, u(w)))
	K = a1
l:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 100, 1))))
	if a2&1 == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = K
	y = t + 4
	z = x
n:
	L = w + 4
	if L != l1 {
		t = y
		w = L
		x = z
		goto k
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = a3
	ag = y + 4
	if u(z) <= u(q) {
		n = ag
		goto b
	}
	ab = ag
	aB = z
o:
	G = 0
p:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(q+G)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab+G)), 0, 4))) = bu
	aC = G + 4
	if u(q+aC) < u(aB) {
		G = aC
		goto p
	}
	n = ab
b:
	m.G0 = c + 80
	return n
h:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = o + 99
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 99, 1))))
	if aI != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*I(p.Add(a, v(u(c))+72)) = 13417
	aJ = *I(p.Add(a, u(o)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 300, 4)))
	bv = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+40)) = bv
	aL = m.T0[aK].(func(*base.Module, i, i, i, i) i)(m, o, c+40, 2, c+68)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 1
	*B(p.Add(a, v(u(o))+99)) = b(aN)
q:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	if aO&1 == 0 {
		goto r
	}
	aP = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = ad
	*I(p.Add(a, u(l0))) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aQ
	*I(p.Add(a, u(l1))) = ad
	n = l1
	goto b
g:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l0))) = aH
	*I(p.Add(a, u(l1))) = aG
	n = l1
	goto b
a:
	return 0
r:
	aR = *I(p.Add(a, v(u(l0))+4))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aS
	*I(p.Add(a, u(l1))) = aR
	bw = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bw, j(32))
	n = l0 + 4
	goto b
j:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, u(l0))) = bt
	ab = H
	aB = af
	goto o
i:
	ah = 2
	N = base.I32_div_s(l2, ah)
	ai = N << (uint(ah) % 32)
	e = l0 + ai
	A = ai + -4
	O = N
s:
	aj = l0 + A
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	ak = r + 99
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 99, 1))))
	if a4 != 0 {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = ak
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*I(p.Add(a, v(u(c))+72)) = 13417
	a5 = *I(p.Add(a, u(r)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 300, 4)))
	by = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+24)) = by
	a7 = m.T0[a6].(func(*base.Module, i, i, i, i) i)(m, r, c+24, 2, c+68)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 1
	*B(p.Add(a, v(u(r))+99)) = b(a9)
t:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 1, 1))))
	if ba&1 != 0 {
		goto u
	}
	if A == 0 {
		d = l0
		goto d
	}
	A = A + -4
	O = O + -1
	goto s
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = K
	y = t
	z = x + 4
	goto n
d:
	C = e
	P = l2 - N
v:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	al = s + 99
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 99, 1))))
	if bd != 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = al
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c + 64
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 0
	*I(p.Add(a, v(u(c))+72)) = 13417
	be = *I(p.Add(a, u(s)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 300, 4)))
	bz = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = bz
	bg = m.T0[bf].(func(*base.Module, i, i, i, i) i)(m, s, c+8, 2, c+68)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 1
	*B(p.Add(a, v(u(s))+99)) = b(bi)
w:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 1, 1))))
	if bj&1 == 0 {
		goto x
	}
	am = C + 4
	if am == l1 {
		f = l1 + 4
		goto e
	}
	C = am
	P = P + -1
	goto v
u:
	aD = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = aD
	*J(p.Add(a, v(u(c))+16)) = aD
	bb = Fn25928(m, l0, aj, O, c+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto d
e:
	an = c + 72
	if d == e {
		l = f
		goto c
	}
	if e != f {
		goto y
	}
	l = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = f
	*I(p.Add(a, u(an))) = l
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	n = bs
	goto b
x:
	aE = *J(p.Add(a, u(l3)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = aE
	*J(p.Add(a, u(c))) = aE
	bk = Fn25928(m, C, l1, P, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	f = bk
	goto e
y:
	ao = d + 4
	if ao != e {
		goto z
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = f - e
	if Q == 0 {
		goto A
	}
	base.MemoryCopy(m, d, ao, Q)
A:
	ap = d + Q
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = bm
	l = ap
	goto c
z:
	if e+4 != f {
		goto B
	}
	R = f + -4
	S = R - d
	aq = f - S
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if R == d {
		goto f
	}
	if S == 0 {
		goto f
	}
	base.MemoryCopy(m, aq, d, S)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = bn
	l = aq
	goto c
B:
	T = e - d
	ar = 2
	D = T >> (uint(ar) % 32)
	as = f - e
	at = as >> (uint(ar) % 32)
	if D == at {
		goto C
	}
	U = D
	V = at
	au = U
	E = V
D:
	av = base.I32_rem_s(au, E)
	if av != 0 {
		U = E
		V = av
		au = U
		E = V
		goto D
	}
	aw = d + E<<2
E:
	h = aw + -4
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = h + T
	X = h
	k = W
	ax = X
F:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = bp
	ay = 2
	az = (f - k) >> (uint(ay) % 32)
	if D < az {
		goto G
	}
	Y = d + (D-az)<<(uint(ay)%32)
H:
	if Y != h {
		W = Y
		X = k
		k = W
		ax = X
		goto F
	}
	*I(p.Add(a, u(k))) = bo
	if h != d {
		aw = h
		goto E
	}
	l = d + as
	goto c
C:
	F = 0
I:
	Z = d + F
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = e + F
	br = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(Z))) = br
	*I(p.Add(a, u(aa))) = bq
	if Z+4 == e {
		goto J
	}
	aA = 4
	if aa+aA != f {
		F = F + aA
		goto I
	}
J:
	l = e
	goto c
G:
	Y = k + T
	goto H
}
func Fn26003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, K, h, L, l, N i
	var O, P, Q, R, T, e, U, n, V, o, k, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, c, aj, d, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, f, av, q, aw, r, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, g, aK, s, aL, t, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, w i
	var x, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd i
	var be, bf, bg, bh, bi, bj, bk, bl j
	_, _, _, _, _, _, _, _, _, _, _ = A, C, U, al, an, av, ax, aD, aK, aM, a2
	y = m.G0
	b = y - 48
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch z {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	a2 = Fn9646(m, l0, 9359917)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
i:
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = bl
	w = 8
	x = k + w
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+w)), 0, 4))) = a4
	*J(p.Add(a, u(k))) = 0
	*I(p.Add(a, u(x))) = 0
	a5 = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < a5 {
		goto j
	}
	a6 = *I(p.Add(a, v(u(b))+8))
	a7 = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, a6, a7&2147483647)
	a = m.M
j:
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < a8 {
		goto k
	}
	a9 = *I(p.Add(a, v(u(b))+32))
	ba = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, a9, ba&2147483647)
	a = m.M
k:
	bb = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < bb {
		goto c
	}
	bc = *I(p.Add(a, v(u(b))+20))
	bd = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
	goto c
g:
	c = Fn9646(m, l0, 10674)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	d = 0
l:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	if u(d) < u(ak) {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	al = Fn7953(m, c, 1536646, 9)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
o:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aF+aG*12)), 0, 4)))
	Fn13480(m, b+32, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	aK = base.B2i32(g < 0)
	if g < 0 {
		goto p
	}
	s = b + 32
q:
	aL = *I(p.Add(a, v(u(b))+36))
	if g < 0 {
		goto r
	}
	t = g
s:
	aM = Fn7953(m, c, s, t)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto t
	}
	aW = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aW {
		goto c
	}
	aX = *I(p.Add(a, v(u(b))+32))
	aY = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aX, aY&2147483647)
	a = m.M
	goto c
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(E+G*12)), 0, 4)))
	Fn13480(m, b+20, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	h = Fn7953(m, b+20, 1021240, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	l = h + 8
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = N
	be = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = be
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(l))) = 0
	O = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(O+P*12)), 0, 4)))
	Fn13480(m, b+8, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	T = *I(p.Add(a, v(u(b))+8))
	e = i(*S(p.Add(a, v(u(b))+19)))
	U = base.B2i32(e < 0)
	if e < 0 {
		goto u
	}
	n = b + 8
v:
	V = *I(p.Add(a, v(u(b))+12))
	if e < 0 {
		goto w
	}
	o = e
x:
	k = Fn7953(m, b+32, n, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto y
	}
	goto i
f:
	if l3 == 0 {
		goto z
	}
	A = Fn9646(m, l0, 1021361)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto c
z:
	C = Fn9646(m, l0, 123899)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
b:
	return
d:
	af = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < ag {
		goto A
	}
	ah = *I(p.Add(a, v(u(b))+20))
	ai = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto b
e:
	ab = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < ac {
		goto B
	}
	ad = *I(p.Add(a, v(u(b))+32))
	ae = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
y:
	X = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < Y {
		goto C
	}
	Z = *I(p.Add(a, v(u(b))+8))
	aa = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto e
u:
	n = T
	goto v
w:
	o = V
	goto x
D:
	aZ = i(*S(p.Add(a, v(u(b))+43)))
	if -1 < aZ {
		goto E
	}
	a0 = *I(p.Add(a, v(u(b))+32))
	a1 = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
E:
	d = d + 1
	goto l
a:
	aS = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aT {
		goto F
	}
	aU = *I(p.Add(a, u(c)))
	aV = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aU, aV&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto b
n:
	aD = Fn7953(m, c, 1535884, 5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto o
m:
	if d == 0 {
		goto G
	}
	an = Fn7953(m, c, 1553880, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
G:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aq = *I(p.Add(a, v(u(l2))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+d<<2)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ap+ar*12)), 0, 4)))
	Fn13480(m, b+32, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	av = base.B2i32(f < 0)
	if f < 0 {
		goto H
	}
	q = b + 32
I:
	aw = *I(p.Add(a, v(u(b))+36))
	if f < 0 {
		goto J
	}
	r = f
K:
	ax = Fn7953(m, c, q, r)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto D
	}
	az = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aA {
		goto L
	}
	aB = *I(p.Add(a, v(u(b))+32))
	aC = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
H:
	q = au
	goto I
J:
	r = aw
	goto K
t:
	aO = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < aP {
		goto M
	}
	aQ = *I(p.Add(a, v(u(b))+32))
	aR = *I(p.Add(a, v(u(b))+40))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
M:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
p:
	s = aJ
	goto q
r:
	t = aL
	goto s
}
func Fn26721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var aq, d, s, n, ar, t, as, O, at, w, P, au, Q, av, R, aw i
	var ax, g, ay, az, aA, aB, S, aC, aD, aE, aF, h, aG, o, aH, aI i
	var T, aJ, e, U, aK, aL, aM, x, V, q, y, z, A, l, W, C i
	var X, aN, c, Y, aO, aP, aQ, aR, aS, aT, D, aU, aV, aW, aX, aY i
	var aZ, a0, Z, a1, a2, a3, a4, aa, E, ab, a5, r, ac, ad, a6, a7 i
	var a8, a9, F, ba, ae, G, af, ag, ah, bb, bc, bd, be, bf, ai, bg i
	var aj, bh, ak, al, bi, am, an, bj, K, bk, bl, bm, L, bn, bo, bp i
	var f i
	var bq, ao, ap, br, bs, bt, N j
	aq = m.G0
	d = aq - 80
	m.G0 = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 160, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if O != 26 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4))) = 1
	at = *I(p.Add(a, v(u(l2))+4))
	w = at
f:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 196, 4)))
	if P != 0 {
		w = P
		goto f
	}
	au = 1
	*B(p.Add(a, v(u(w))+172)) = b(au)
g:
	R = 1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8964, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 72, 4)))
	if ax == 3 {
		f = R
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	ay = *I(p.Add(a, v(u(d))+72))
	az = *I(p.Add(a, u(l1)))
	aA = Fn26723(m, n, g, ay, s, az+40)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		f = R
		goto b
	}
	if O != 26 {
		goto h
	}
	S = *I(p.Add(a, v(u(l2))+4))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 704, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, S)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	h = *I(p.Add(a, u(l1)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4))) = aE
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4))) = 8
	o = 0
	aH = *I(p.Add(a, v(u(h))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4))) = o
	aI = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 168, 4))) = aI
	T = g << 2
	if T == o {
		f = o
		goto b
	}
	aJ = *I(p.Add(a, v(u(h))+64))
	base.MemoryFill(m, aJ, i(0), T)
	f = o
b:
	m.G0 = d + 80
	return f
e:
	Q = 0
	Fn26722(m, l2, l1, s, l3, d, d+72, d+76, Q, Q)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		goto g
	}
a:
	return 0
h:
	e = as + s*112
	if g != 0 {
		goto i
	}
	U = 1
	G = 0
	af = U
	ag = U
j:
	ah = *I(p.Add(a, u(l1)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 116, 4)))
	if bb != 2 {
		goto k
	}
	bc = *I(p.Add(a, v(u(ah))+8))
	bd = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bc)), 1695, 1))) = b(bd)
c:
	bo = *I(p.Add(a, v(u(n))+v(k[15])))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 72, 4)))
	f = base.B2i32(bp == 3)
	goto b
i:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	aL = *I(p.Add(a, u(l1)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 56, 4)))
	x = 0
	V = 1
	q = aM
	y = x
	z = x
	A = d
	l = x
	W = V
	C = V
	X = aK
l:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+l+21)), 0, 1))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 116, 4)))
	aQ = m.T0[aP].(func(*base.Module, i) i)(m, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 1 {
		goto m
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	ap = bq
n:
	aY = *I(p.Add(a, v(u(c))+4))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	a0 = i(*B(p.Add(a, v(u(c))+40)))
	br = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	Z = aN & 255
	a1 = *I(p.Add(a, v(u(e))+52))
	a2 = *I(p.Add(a, u(l1)))
	a3 = Fn26724(m, n, z, aY, aZ, a0, br, ap, base.B2i32(Z != 0), a1+l, q, a2+40)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto o
	}
	f = 1
	goto b
p:
	G = r
	af = E
	ag = F
	goto j
m:
	aS = *I(p.Add(a, v(u(c))+4))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 548, 4)))
	D = Fn25718(m, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = D
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 188, 4)))
	ao = m.T0[aW].(func(*base.Module, i) j)(m, D)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = ao
	ap = ao
	goto n
o:
	aa = 0
	if W&1 == aa {
		E = aa
		goto q
	}
	bs = *J(p.Add(a, v(u(c))+8))
	E = base.B2i32(bs == 0)
q:
	if Z != 0 {
		goto r
	}
	ab = y
s:
	a5 = i(*B(p.Add(a, v(u(c))+24)))
	if i(u(a5&2)>>1) != 0 {
		goto t
	}
	r = y
u:
	ac = *I(p.Add(a, v(u(e))+52))
	ad = ac + l
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 4)))
	if a7 != 0 {
		goto v
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 1688, 1))))
	if a8 != 1 {
		F = C
		goto w
	}
v:
	a9 = i(*B(p.Add(a, v(u(c))+40)))
	F = a9 & base.B2i32(r == 0) & C
w:
	ba = i(*H(p.Add(a, base.MemoryEA(m, v(u(ad+14)), 0, 2))))
	ae = z + 1
	if g != ae {
		q = q + ba
		y = r
		z = ae
		A = A + 4
		l = l + 24
		W = E
		C = F
		X = ac
		goto l
	}
	goto p
r:
	ab = q
	goto s
t:
	r = ab
	goto u
k:
	be = m.G1
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be+384)), 0, 4)))
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 1392, 8)))
	N = bt & 65536
	if N == 0 {
		goto x
	}
	ai = 8
y:
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+ai)), 0, 1))))
	if bg&1 == 0 {
		goto d
	}
	if N == 0 {
		goto z
	}
	aj = 8
A:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+aj)), 0, 1))))
	ak = 0
	if (base.B2i32(bh&64 == ak)|ag)&1 == ak {
		goto d
	}
	if N == 0 {
		goto B
	}
	al = 16
C:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(e+al)), 0, 4)))
	if g == bi {
		goto D
	}
d:
	am = *I(p.Add(a, u(l1)))
	if G != 0 {
		goto E
	}
	an = 4
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 116, 4))) = an
	*I(p.Add(a, v(u(am))+88)) = G
	goto c
D:
	if af != 0 {
		goto G
	}
	bj = *I(p.Add(a, u(l1)))
	L = bj
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 116, 4))) = 3
	bn = *I(p.Add(a, v(u(L))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = 4607182418800017408
	goto c
x:
	ai = 4
	goto y
z:
	aj = 4
	goto A
B:
	al = 12
	goto C
E:
	an = 9
	goto F
G:
	K = *I(p.Add(a, u(l1)))
	bk = *I(p.Add(a, v(u(t))+4))
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(bk)), 21, 1))))
	if bl&4 != 0 {
		L = K
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 116, 4))) = 2
	bm = *I(p.Add(a, v(u(K))+12))
	*J(p.Add(a, base.MemoryEA(m, v(u(bm)), 0, 8))) = 4607182418800017408
	goto c
}
func Fn27331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, aU, c, aV, O, aW, aX, aY, aZ, P, a0, a1, o, a2, a3, a4 i
	var a5, a6, a7, a8, a9, an, x, Q, ba, bb, R, y, ao, T, bc, ap i
	var bd, aq, ar, be, bf, bg, bh, q, bi, bj, bk, bl, bm, bn, bo, bp i
	var bq, br, as, bs, z, bt, at, A, C, bu, bv, U, D, au, V, bw i
	var av, bx, aw, ax, by, bz, ay, bA, bB, d, bC, r, W, az, X, aA i
	var Y, aB, Z, aC, aa, aD, aE, ab, aF, ac, aG, h, e, f, s, bD i
	var E, ad, F, ae, aH, aI, aJ, aK, af, ag, G, H, aL, aM, aN, ah i
	var ai, K, aO, aP, aQ, aR, aj, l, g, aS, bE, bF, bG, bH, bI, t i
	var aT, L, bJ, ak, bK, bL, bM, N, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, bX, bY, bZ, al, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 i
	var w, ca, cb, n, cc, cd, ce, cf i
	var cg, ch, ci, cj j
	_, _, _, _, _, _, _, _ = be, bt, by, bG, b4, b6, cc, ce
	am = 0
	aU = m.G0
	c = aU - 288
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = am
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 4))) = am
	*I(p.Add(a, v(u(c))+280)) = l0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1028, 4)))
	*I(p.Add(a, v(u(c))+232)) = O
	base.MemoryFill(m, c+236, i(0), i(40))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 184, 4)))
	*I(p.Add(a, v(u(c))+276)) = aW
	*I(p.Add(a, v(u(O))+184)) = c + 232
	*I(p.Add(a, v(u(c))+228)) = 0
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aY = Fn46334(m, l0, aX, 2, c+284)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	P = 1
	if aY != 0 {
		n = P
		goto d
	}
	a0 = *I(p.Add(a, v(u(l0))+1028))
	a1 = *I(p.Add(a, u(l1)))
	o = Fn11138(m, c+16, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	a3 = Fn46840(m, a0, o, c+228)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto m
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a8 {
		goto n
	}
	a9 = *I(p.Add(a, u(o)))
	Fn9058(m, a9)
	a = m.M
n:
	if a3 != 0 {
		n = P
		goto d
	}
	an = *I(p.Add(a, v(u(c))+228))
	if an != 0 {
		goto o
	}
	if l3 == 0 {
		goto p
	}
	x = 1049
	Q = 0
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 52, 4)))
	R = Q
	y = -40
q:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[5]))), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[6]))), 0, 4)))
	if x < T {
		goto i
	}
	if ao+T <= x {
		goto i
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 4, 4)))
	ap = 2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+(x-T)<<(uint(ap)%32)+R<<(uint(ap)%32))), 0, 4)))
	ar = bd
r:
	be = Fn24115(m, l0, x, Q, Q, ar, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	n = 0
d:
	cc = Fn46843(m, c+232)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto e
	}
	ce = Fn46335(m, c+280)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto e
	}
	m.G0 = c + 288
	return n
f:
	ca = i(*S(p.Add(a, v(u(c))+227)))
	if -1 < ca {
		n = w
		goto d
	}
	cb = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, cb)
	a = m.M
	n = w
	goto d
j:
	w = base.B2i32(N == 0)
	goto f
s:
	*I(p.Add(a, u(l4))) = al
	b8 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 532, 1))) = b(b8)
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 76, 4)))
	*I(p.Add(a, v(u(al))+168)) = b9
	goto j
b:
	b3 = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b4 = Fn46843(m, c+232)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	b6 = Fn46335(m, c+280)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	{
		m.ExcTag = u(b3)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
e:
	return 0
m:
	a5 = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < a6 {
		goto t
	}
	a7 = *I(p.Add(a, u(o)))
	Fn9058(m, a7)
	a = m.M
t:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto b
a:
	b0 = i(m.ExcTag)
	ci = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 227, 1))))
	if -1 < b1 {
		goto u
	}
	b2 = *I(p.Add(a, v(u(c))+216))
	Fn9058(m, b2)
	a = m.M
u:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(ci)
		m.ExcPending = 1
	}
	goto b
v:
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bq {
		goto w
	}
	br = *I(p.Add(a, u(q)))
	Fn9058(m, br)
	a = m.M
w:
	as = 1
	if bj != 0 {
		w = as
		goto f
	}
	bs = *I(p.Add(a, v(u(c))+220))
	z = i(*S(p.Add(a, v(u(c))+227)))
	bt = base.B2i32(z < 0)
	if z < 0 {
		goto x
	}
	at = z
y:
	if at != 0 {
		goto z
	}
	if l3 == 0 {
		goto A
	}
	A = 0
	C = 1360
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 52, 4)))
	U = A
	D = -40
B:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[5]))), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(D+i(k[6]))), 0, 4)))
	if C < V {
		goto k
	}
	if au+V <= C {
		goto k
	}
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 4, 4)))
	av = 2
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw+(C-V)<<(uint(av)%32)+U<<(uint(av)%32))), 0, 4)))
	ax = bx
C:
	by = Fn24115(m, l0, C, A, A, ax, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	w = A
	goto f
p:
	bo = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(c))) = bo
	Fn52178(m, 1049, 0, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	n = P
	goto d
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+216)) = 0
	bg = *I(p.Add(a, v(u(l0))+1028))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = Fn11138(m, c+16, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn47102(m, bg, an, q, c+216)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto D
	}
	goto v
E:
	ar = 433701
	goto r
i:
	aq = y + 4
	if aq != 0 {
		R = ao + R
		y = aq
		goto q
	}
	goto E
D:
	bl = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < bm {
		goto F
	}
	bn = *I(p.Add(a, u(q)))
	Fn9058(m, bn)
	a = m.M
F:
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
	goto a
z:
	bB = *I(p.Add(a, v(u(c))+216))
	if z < 0 {
		goto G
	}
	d = c + 216
H:
	bC = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if bC != 2 {
		t = d
		goto I
	}
	r = c + 16
	W = 192
	if (d^r)&3 == 0 {
		goto J
	}
	ag = d
	G = W
	H = r
l:
	if G == 0 {
		aj = H
		goto h
	}
	aL = ag
	aM = G
	aN = H
K:
	ah = aL
	ai = aM
	K = aN
L:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(aO)
	if aO != 0 {
		goto M
	}
	l = K
	g = ai
c:
	if g == 0 {
		goto N
	}
	base.MemoryFill(m, l, i(0), g)
N:
	aS = *I(p.Add(a, k[16]))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 108, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 48, 4)))
	bG = m.T0[bF].(func(*base.Module, i, i) i)(m, aS, c+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 0
	*B(p.Add(a, v(u(c))+208)) = b(bI)
	t = c + 16
I:
	aT = Fn9478(m, t)
	a = m.M
	L = *I(p.Add(a, v(u(l0))+12))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	ak = *I(p.Add(a, v(u(L))+4))
	if u(bJ-ak) < 1200 {
		goto O
	}
	*I(p.Add(a, v(u(L))+4)) = ak + 1200
	N = ak
P:
	if N != 0 {
		goto Q
	}
	*I(p.Add(a, u(l4))) = 0
	goto j
x:
	at = bs
	goto y
A:
	ay = 0
	Fn52178(m, 1360, ay, ay)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = as
	goto f
R:
	ax = 433701
	goto C
k:
	aw = D + 4
	if aw != 0 {
		U = au + U
		D = aw
		goto B
	}
	goto R
G:
	d = bB
	goto H
h:
	l = aj
	g = 0
	goto c
J:
	if d&3 != 0 {
		goto S
	}
	h = d
	e = W
	f = r
	s = 1
g:
	if s == 0 {
		aj = f
		goto h
	}
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bD != 0 {
		goto T
	}
	l = f
	g = e
	goto c
S:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(az)
	if az == 0 {
		l = r
		g = W
		goto c
	}
	X = c + 17
	aA = 191
	Y = d + 1
	if Y&3 == 0 {
		goto U
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))) = b(aB)
	if aB == 0 {
		l = X
		g = aA
		goto c
	}
	Z = c + 18
	aC = 190
	aa = d + 2
	if aa&3 == 0 {
		goto V
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))) = b(aD)
	if aD == 0 {
		l = Z
		g = aC
		goto c
	}
	aE = 3
	ab = c + 19
	aF = 189
	ac = d + aE
	if ac&aE == 0 {
		goto W
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))) = b(aG)
	if aG == 0 {
		l = ab
		g = aF
		goto c
	}
	h = d + 4
	e = 188
	f = c + 20
	s = 1
	goto g
U:
	h = Y
	e = aA
	f = X
	s = 1
	goto g
V:
	h = aa
	e = aC
	f = Z
	s = 1
	goto g
W:
	h = ac
	e = aF
	f = ab
	s = 1
	goto g
T:
	if u(e) < 4 {
		ag = h
		G = e
		H = f
		goto l
	}
	E = h
	ad = e
	F = f
X:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	aH = -2139062144
	if (16843008-ae|ae)&aH != aH {
		aL = E
		aM = ad
		aN = F
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ae
	aI = 4
	aJ = F + aI
	aK = E + aI
	af = ad + -4
	if 3 < u(af) {
		E = aK
		ad = af
		F = aJ
		goto X
	}
	ag = aK
	G = af
	H = aJ
	goto l
Y:
	aj = aQ
	goto h
M:
	aP = 1
	aQ = K + aP
	aR = ai + -1
	if aR != 0 {
		ah = ah + aP
		ai = aR
		K = aQ
		goto L
	}
	goto Y
O:
	bK = Fn52150(m, L, 1200)
	a = m.M
	bL = m.ExcPending
	if bL == 0 {
		N = bK
		goto P
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bN = *I(p.Add(a, v(u(l0))+12))
	bO = *I(p.Add(a, u(l1)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bQ = Fn52155(m, bN, bO, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *I(p.Add(a, v(u(l1))+4))
	bT = *I(p.Add(a, v(u(l0))+12))
	bU = Fn52155(m, bT, t, aT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *I(p.Add(a, v(u(l0))+12))
	bX = Fn9478(m, t)
	a = m.M
	bY = Fn52155(m, bW, t, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	al = Fn23244(m, N, bQ, bS, bU, aT, bY, -1, 8)
	a = m.M
	goto s
}
func Fn27372(m *base.Module, l0 int32, l1 int32) int32 {
	var h u
	a := m.M
	var at, c, au, s, av, aw, ax, G, ay, l, az, aA, H, aB, aC, d i
	var aD, aE, aF, aG, aH, aI, K, aJ, aK, aL, L, aM, aN, aO, N, aP i
	var O, aQ, aR, P, Q, R, aS, aT, aU, aV, e, aW, T, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, V, n, a7, W, t, X, w, a8, a9 i
	var g, ba, Y, o, bb, Z, x, aa, y, bc, bd, ab, be, ac, q, bf i
	var ad, z, ae, A, bg, bh, bi, af, C, bj, bk, bl, bm, bn, ag, bo i
	var bp, bq, br, bs, bt, bu, bv, ah, bw, bx, by, bz, bA, ai, bB, bC i
	var aj, bD, ak, bE, bF, bG, al, bH, bI, bJ, bK, D, E, bL, bM, am i
	var bN, bO, an, F, ao, ap, bP, aq, ar, as, bQ, bR, bS, r, f i
	var bT, bU, bV j
	_, _, _, _, _ = aS, a9, bd, bh, bs
	at = m.G0
	c = at - 1264
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, 0, 17906924, 1))))
	if au != 0 {
		goto l
	}
	s = 1
	av = i(*B(p.Add(a, k[17])))
	if av != s {
		goto m
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = aw
	Fn52178(m, 1128, 0, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	f = s
c:
	m.G0 = c + 1264
	return f
l:
	l = Fn15821(m, c+64, 305464, 499100, 11, 9)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 10282684
	az = Fn23974(m, l0, l, 2048, c+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		f = 1
		goto c
	}
	H = 1
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 100, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 32, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 224, 4)))
	aG = m.T0[aF].(func(*base.Module, i, i, i) i)(m, aB, aC, H)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto n
	}
	aI = *I(p.Add(a, v(u(d))+4))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 32, 4)))
	if K != 0 {
		goto o
	}
	N = 842672
p:
	bT = *J(p.Add(a, v(u(l))+12))
	*J(p.Add(a, v(u(c))+20)) = bT
	*I(p.Add(a, v(u(c))+16)) = N
	Fn52178(m, 1726, 0, c+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	f = 1
	goto c
m:
	G = 0
	Fn52178(m, 1041, G, G)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		f = s
		goto c
	}
b:
	return 0
n:
	O = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = O
	*I(p.Add(a, v(u(c))+56)) = l0
	*I(p.Add(a, v(u(c))+48)) = 10809340
	*B(p.Add(a, v(u(c))+52)) = b(O)
	aQ = Fn28112(m, c+48, l0, d, 10820832)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		f = H
		goto c
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4)))
	Q = 1
	*I(p.Add(a, v(u(l0))+v(k[3]))) = Q
	R = *I(p.Add(a, v(u(l0))+1640))
	*I(p.Add(a, v(u(l0))+1640)) = Q
	aS = Fn9559(m, 17906928, 0)
	a = m.M
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = Fn9782(m, c+36, aU, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	T = Fn27360(m, aT, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto q
	}
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a2 {
		goto r
	}
	a3 = *I(p.Add(a, u(e)))
	a4 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a3, a4&2147483647)
	a = m.M
r:
	if T != 0 {
		goto s
	}
	a5 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(c))) = a5
	Fn52178(m, 1128, 0, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	V = 17906928
t:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	W = 0
	t = n & 2147483647
	if t == 1 {
		goto u
	}
	X = n + -1
v:
	if t == 2147483647 {
		goto w
	}
	w = X
x:
	a8 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, V, i(0), 4))), base.Ui32(n), base.Ui32(w)))
	if n != a8 {
		goto t
	}
	if w != 0 {
		goto d
	}
	if a7 != 0 {
		goto y
	}
	if -1 < n {
		goto d
	}
y:
	a9 = Fn9368(m, V, t)
	a = m.M
d:
	r = 1
e:
	*I(p.Add(a, v(u(l0))+1640)) = R
	if P != 2 {
		f = r
		goto c
	}
	*I(p.Add(a, v(u(l0))+v(k[3]))) = 2
	f = r
	goto c
o:
	aJ = 0
	aK = *I(p.Add(a, k[18]))
	aL = *I(p.Add(a, k[19]))
	if aL < aJ {
		goto z
	}
	L = 17821000
A:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(L+aM<<2)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	N = aO
	goto p
z:
	L = aK
	goto A
B:
	bR = m.G4
	*I(p.Add(a, base.MemoryEA(m, v(u(bR)), 0, 4))) = 52
	bS = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bS+428)), 0, 4))) = 1
	r = E
	goto e
a:
	bQ = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1640, 4))) = R
	if P != 2 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5180, 4))) = 2
C:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto b
q:
	aY = i(m.ExcTag)
	bU = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aZ {
		goto D
	}
	a0 = *I(p.Add(a, u(e)))
	a1 = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bU)
		m.ExcPending = 1
	}
	goto a
s:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 20, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if ba != 0 {
		goto E
	}
	Y = 17906928
F:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	Z = 0
	x = o & 2147483647
	if x == 1 {
		goto G
	}
	aa = o + -1
H:
	if x == 2147483647 {
		goto I
	}
	y = aa
J:
	bc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4))), base.Ui32(o), base.Ui32(y)))
	if o != bc {
		goto F
	}
	if y != 0 {
		goto f
	}
	if bb != 0 {
		goto K
	}
	if -1 < o {
		goto f
	}
K:
	bd = Fn9368(m, Y, x)
	a = m.M
f:
	ab = 0
	Fn52178(m, 3623, ab, ab)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
u:
	X = W
	goto v
w:
	w = W
	goto x
E:
	ac = 17906928
L:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, 17906928, 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, 17906928, 4, 4)))
	ad = 0
	z = q & 2147483647
	if z == 1 {
		goto M
	}
	ae = q + -1
N:
	if z == 2147483647 {
		goto O
	}
	A = ae
P:
	bg = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ac, i(0), 4))), base.Ui32(q), base.Ui32(A)))
	if q != bg {
		goto L
	}
	if A != 0 {
		goto g
	}
	if bf != 0 {
		goto Q
	}
	if -1 < q {
		goto g
	}
Q:
	bh = Fn9368(m, ac, z)
	a = m.M
g:
	bi = *I(p.Add(a, u(d)))
	af = bi + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = af
	*I(p.Add(a, v(u(d))+340)) = af
	C = *I(p.Add(a, v(u(d))+4))
	if C == 0 {
		goto h
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if bj&1 == 0 {
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 152, 4)))
	m.T0[bl].(func(*base.Module, i))(m, C)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
h:
	bn = *I(p.Add(a, v(u(d))+48))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 4)))
	bo = *I(p.Add(a, u(g)))
	bp = *I(p.Add(a, v(u(g))+4))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 24, 4)))
	bs = m.T0[br].(func(*base.Module, i, i, i, i) i)(m, ag, bo, bp, 15060140)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(d))+4))
	bv = *I(p.Add(a, v(u(d))+56))
	ah = 0
	bw = *I(p.Add(a, v(u(d))+48))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 4, 4)))
	bz = Fn14721(m, bu, bv, ah, by, -1, ah)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ai = 1
	if bz != 0 {
		D = ai
		goto i
	}
	bB = *I(p.Add(a, v(u(d))+4))
	bC = *I(p.Add(a, v(u(d))+56))
	aj = Fn14822(m, bB, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aj == 0 {
		goto R
	}
	ak = *I(p.Add(a, v(u(d))+4))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 48, 4)))
	m.T0[bF].(func(*base.Module, i, i, i))(m, ak, aj, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	D = ai
i:
	E = Fn27371(m, l0, D, g, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if bM == 0 {
		r = E
		goto e
	}
	am = *I(p.Add(a, v(u(g))+16))
	if am == 0 {
		goto j
	}
	bN = 0
	bO = *I(p.Add(a, k[20]))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(bO)), 12, 4)))
	if an == bN {
		goto j
	}
	F = an
S:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 16, 4)))
	if ap == 0 {
		goto k
	}
	bP = Fn9471(m, am, ap)
	a = m.M
	if bP != 0 {
		goto k
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 20, 4)))
	if aq != 0 {
		as = aq
		goto T
	}
k:
	ar = *I(p.Add(a, u(F)))
	if ar != 0 {
		F = ar
		goto S
	}
j:
	as = 0
T:
	if as != 0 {
		r = E
		goto e
	}
	goto B
G:
	aa = Z
	goto H
I:
	y = Z
	goto J
M:
	ae = ad
	goto N
O:
	A = ad
	goto P
R:
	al = 1
	bH = *I(p.Add(a, v(u(l0))+1032))
	bI = *I(p.Add(a, v(u(l0))+1036))
	bJ = Fn26993(m, l0, al, bH, bI, al)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	D = base.B2i32(bJ != 0)
	goto i
}
func Fn43630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, o, F, G, H, g, f, K, q, L, N, r, O, P, h i
	var k, Q, e, R, T, V, W, X, Y, s, Z, aa, ab, t, w, l i
	var ac, ad, ae, af, ag, n, ah, ai, aj, ak, al, am, an, ao, ap, aq i
	var ar, as, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, x, aH, y, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT i
	var z, A, aU i
	var aV, C, aW, aX, D, aY, aZ, a0, a1, a2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = N, ac, af, ai, al, aq, au, ax, aA, aC, aQ, aS, aU
	E = m.G0
	c = E - 752
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l0
	*I(p.Add(a, u(l0))) = l0
	base.MemoryFill(m, l0+8, i(0), i(172))
	o = Fn15194(m, l0+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	C = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = C
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 4))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 748, 4))) = g
	*J(p.Add(a, v(u(c))+740)) = C
	base.MemoryFill(m, c+200, i(0), i(537))
	*I(p.Add(a, v(u(c))+196)) = 1992
	*I(p.Add(a, v(u(c))+192)) = 513227
	f = l1 + 844
	*I(p.Add(a, v(u(c))+188)) = f
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if K&15 != 0 {
		goto f
	}
	q = 0
	L = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if L == q {
		goto g
	}
f:
	N = Fn9547(m, f, 0)
	a = m.M
g:
	r = 0
	O = Fn43631(m, l1, c+200, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	h = O
h:
	if h == 0 {
		goto i
	}
	if h == -1 {
		A = f
		goto j
	}
k:
	d = Fn43633(m, c+8, 893989, 513227, 2003, 409404)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn8150(m, o, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto l
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if -1 < aE {
		goto m
	}
	aF = *I(p.Add(a, v(u(l0))+160))
	aG = *I(p.Add(a, v(u(l0))+168))
	Fn9018(m, aF, aG&2147483647)
	a = m.M
m:
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+160)), 0, 8))) = a2
	x = 0
	*B(p.Add(a, v(u(d))+148)) = b(x)
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4))) = aH
	y = *I(p.Add(a, base.MemoryEA(m, 0, 9687200, 4)))
	*I(p.Add(a, u(d))) = y
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(d+156)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 4))) = aI
	*B(p.Add(a, v(u(d))+159)) = b(x)
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+164)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+176)), 0, 1))) = b(aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y+-12)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, 32, 9687200, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+aK)), 0, 4))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, 36, 9687200, 4)))
	*I(p.Add(a, v(u(d))+8)) = aM
	*I(p.Add(a, v(u(d))+12)) = 9686584
	aN = i(*S(p.Add(a, v(u(d))+55)))
	if -1 < aN {
		goto n
	}
	aO = *I(p.Add(a, v(u(d))+44))
	aP = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
n:
	*I(p.Add(a, v(u(d))+12)) = 9686480
	aQ = Fn8423(m, d+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = Fn8075(m, d+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	if z == 0 {
		goto o
	}
	A = z
j:
	aU = Fn9550(m, A)
	a = m.M
o:
	m.G0 = c + 752
	return
e:
	G = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn43557(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
b:
	return
a:
	az = i(m.ExcTag)
	a1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = Fn12971(m, c+188)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn43636(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(a1)
		m.ExcPending = 1
	}
	goto b
c:
	t = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	if t == 0 {
		goto p
	}
	m.ExcPending = 1
	goto a
i:
	k = Fn9646(m, c+176, c+200)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	e = Fn9012(m, 20)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l0
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aX
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = Y
	s = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, u(e))) = s
	Z = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = Z + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4))) = e
	aa = Fn43632(m, l1, c+200, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	h = aa
	goto h
q:
	T = i(m.ExcTag)
	aW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < V {
		goto r
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	X = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, W, X&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(aW)
		m.ExcPending = 1
	}
	goto c
p:
	w = i(D)
	m.G0 = c
	l = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = 10996788
	*I(p.Add(a, u(l))) = 0
	ac = Fn9026(m, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if ae != 1 {
		goto s
	}
	af = Fn9042(m, w)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = Fn43633(m, c+8, 893989, 513227, 1999, 19271)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = Fn43634(m, o, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto t
	}
	aq = Fn43635(m, n)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto k
s:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
d:
	an = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9043(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto u
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto a
t:
	ak = i(m.ExcTag)
	aY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	al = Fn43635(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aY)
		m.ExcPending = 1
	}
	goto d
u:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aw = i(m.ExcTag)
	a0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ax = Fn43635(m, d)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	{
		m.ExcTag = u(aw)
		m.ExcVals[0] = v(a0)
		m.ExcPending = 1
	}
	goto a
}
func Fn45357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, c, Y, e, Z, aa, ab, ac, ad, t, w, ae, af, x, y, ag i
	var ah, n, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av i
	var aw, ax, ay, z, A, az, aA, aB, C, D, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var E, bd, be, F, G, K, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo i
	var L, k, f, N, O, o, P, bp, q, Q, bq, br, bs, bt, bu, bv i
	var R, l, g, T, U, r, V, bw, s, W, bx i
	var by, bz, bA, bB, bC, bD, bE j
	_, _, _, _ = bi, bm, br, bu
	X = m.G0
	c = X - 3280
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3264, 4))) = 0
	*J(p.Add(a, v(u(c))+3256)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = Fn45978(m, c+3172, l1+8, l1+20, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	aa = *I(p.Add(a, v(u(l1))+4))
	ab = Fn45984(m, e, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	ad = 1
	*B(p.Add(a, u(l0))) = b(ad)
	t = *I(p.Add(a, v(u(c))+3256))
	w = *I(p.Add(a, v(u(c))+3260))
	ae = base.I32_div_s(w-t, i(56))
	Fn45358(m, l0+4, t, w, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
d:
	bu = Fn45979(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+72)) = c + 3256
	R = c + 72
	l = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if g == 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if g == T {
		s = g
		W = l
		goto i
	}
	U = T
j:
	r = U + -56
	Fn45325(m, r)
	a = m.M
	if r != g {
		U = r
		goto j
	}
	V = *I(p.Add(a, u(R)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	s = bw
	W = V
i:
	*I(p.Add(a, v(u(l))+4)) = g
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Fn9018(m, s, bx-s)
	a = m.M
h:
	m.G0 = c + 3280
	return
k:
	br = Fn45976(m, c+72)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto l
	}
	goto d
c:
	bo = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = c + 3256
	L = c + 72
	k = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if f == 0 {
		goto m
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if f == N {
		q = f
		Q = k
		goto n
	}
	O = N
o:
	o = O + -56
	Fn45325(m, o)
	a = m.M
	if o != f {
		O = o
		goto o
	}
	P = *I(p.Add(a, u(L)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	q = bp
	Q = P
n:
	*I(p.Add(a, v(u(k))+4)) = f
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	Fn9018(m, q, bq-q)
	a = m.M
m:
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
e:
	return
a:
	bl = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn45979(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto c
g:
	x = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if y == x {
		n = x
		goto p
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(y+ag*1200)), 100, 4)))
	n = ah
p:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if ak < 0 {
		goto q
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+3168)), 0, 4))) = al
	by = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+3160)) = by
r:
	ap = Fn45981(m, e, aj, c+3160, 15060140)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto s
	}
	av = i(*S(p.Add(a, v(u(c))+3171)))
	if -1 < av {
		goto t
	}
	aw = *I(p.Add(a, v(u(c))+3160))
	ax = *I(p.Add(a, v(u(c))+3168))
	Fn9018(m, aw, ax&2147483647)
	a = m.M
t:
	if ap == 0 {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	ay = 1
	*B(p.Add(a, u(l0))) = b(ay)
	z = *I(p.Add(a, v(u(c))+3256))
	A = *I(p.Add(a, v(u(c))+3260))
	az = base.I32_div_s(A-z, i(56))
	Fn45358(m, l0+4, z, A, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
q:
	am = *I(p.Add(a, u(l2)))
	an = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+3160, am, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto r
s:
	ar = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3171, 1))))
	if -1 < as {
		goto v
	}
	at = *I(p.Add(a, v(u(c))+3160))
	au = *I(p.Add(a, v(u(c))+3168))
	Fn9018(m, at, au&2147483647)
	a = m.M
v:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto a
u:
	*I(p.Add(a, v(u(c))+3156)) = 1
	aB = 0
	*H(p.Add(a, v(u(c))+80)) = h(aB)
	*J(p.Add(a, v(u(c))+72)) = 4294967296
	C = 0
	D = 1
	aC = Fn45975(m, c+72, n, C, D, D, C)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		goto w
	}
x:
	base.MemoryFill(m, c+16, i(0), i(56))
	aE = *I(p.Add(a, v(u(e))+12))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aE+aF*1200)), 100, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3268, 4))) = aH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3272, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3276, 4))) = c + 3268
	bA = *J(p.Add(a, v(u(c))+3272))
	*J(p.Add(a, v(u(c))+8)) = bA
	Fn45359(m, c+16, c+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
	Fn45360(m, c+3256, c+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto f
	}
	aX = i(*S(p.Add(a, v(u(c))+71)))
	if -1 < aX {
		goto y
	}
	aY = *I(p.Add(a, v(u(c))+60))
	aZ = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, aY, aZ&2147483647)
	a = m.M
y:
	a0 = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < a0 {
		goto z
	}
	a1 = *I(p.Add(a, v(u(c))+44))
	a2 = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, a1, a2&2147483647)
	a = m.M
z:
	a3 = i(*S(p.Add(a, v(u(c))+39)))
	if -1 < a3 {
		goto A
	}
	a4 = *I(p.Add(a, v(u(c))+28))
	a5 = *I(p.Add(a, v(u(c))+36))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
A:
	a6 = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < a6 {
		goto B
	}
	a7 = *I(p.Add(a, v(u(c))+16))
	a8 = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
B:
	a9 = Fn45977(m, c+72)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 == 0 {
		goto x
	}
w:
	bb = Fn45976(m, c+72)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb != 0 {
		F = 1
		goto C
	}
	E = 0
	bd = Fn45980(m, e, E, E)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	F = bd
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = 0
	*B(p.Add(a, u(l0))) = b(F)
	G = *I(p.Add(a, v(u(c))+3256))
	K = *I(p.Add(a, v(u(c))+3260))
	bf = base.I32_div_s(K-G, i(56))
	Fn45358(m, l0+4, G, K, bf)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		goto k
	}
b:
	bh = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bi = Fn45976(m, c+72)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto D
	}
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
f:
	aK = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	d = c + 16
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 55, 1))))
	if -1 < aL {
		goto E
	}
	aM = *I(p.Add(a, v(u(d))+44))
	aN = *I(p.Add(a, v(u(d))+52))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
E:
	aO = i(*S(p.Add(a, v(u(d))+39)))
	if -1 < aO {
		goto F
	}
	aP = *I(p.Add(a, v(u(d))+28))
	aQ = *I(p.Add(a, v(u(d))+36))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
F:
	aR = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aR {
		goto G
	}
	aS = *I(p.Add(a, v(u(d))+12))
	aT = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
G:
	aU = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < aU {
		goto H
	}
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
H:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto b
D:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, ap, d, aq, ar, Y, Z, as, at, au, av, e, aw, ax, w, aa i
	var ay, x, ab, h, ac, y, az, aA, aB, ad, n, aC, z, A, aD, aE i
	var C, ae, r, af, D, ag, E, aF, F, G, aG, H, K, aH, aI, aJ i
	var aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, f, ah i
	var aX, aY, g, aZ, a0, L, ai, a1, N, aj, l, ak, O, a2, a3, a4 i
	var al, o, a5, P, Q, a6, a7, R, am, s, an, S, ao, T, a8, U i
	var V, a9, W, X, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, q i
	var bl, bm j
	_, _, _, _, _, _, _, _ = aH, aK, aN, aY, ba, bd, bf, bj
	t = 0
	ap = m.G0
	d = ap - 48
	m.G0 = d
	aq = Fn9471(m, l1, 230721)
	a = m.M
	if aq != 0 {
		goto m
	}
	Y = 1
n:
	if Y != 0 {
		q = t
		goto c
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5248, 4)))
	if Z == 0 {
		goto f
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 1710, 1))))
	if as == 0 {
		goto f
	}
	at = *I(p.Add(a, v(u(l0))+1712))
	au = Fn44771(m, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		q = t
		goto c
	}
	e = Fn9626(m, d+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	aa = Fn64572(m, ax, 65536, w, w)
	a = m.M
	if aa == w {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1
o:
	ay = *I(p.Add(a, u(e)))
	x = 0
	ab = Fn64572(m, ay, 2, x, x)
	a = m.M
	if ab == x {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 10963
p:
	h = 36
q:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[21]))), 0, 1))))
	if ac == 47 {
		goto g
	}
	if ac == 92 {
		goto g
	}
	h = h + -1
	goto q
c:
	m.G0 = d + 48
	return q
m:
	ar = Fn9471(m, l1, 20821)
	a = m.M
	Y = base.B2i32(ar == 0)
	goto n
r:
	bj = Fn9629(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	q = 1
	goto c
f:
	c = *I(p.Add(a, v(u(l0))+1712))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 180, 4)))
	aN = Fn9558(m, aM+4)
	a = m.M
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 480, 1))))
	if aO != 0 {
		f = 0
		goto b
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 481, 1))))
	if aP&255 != 0 {
		f = 0
		goto b
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 482, 1))))
	if aQ&255 != 0 {
		f = 0
		goto b
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 483, 1))))
	if aR&255 != 0 {
		f = 0
		goto b
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 484, 1))))
	if aS&255 != 0 {
		f = 0
		goto b
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 485, 1))))
	if aT&255 != 0 {
		f = 0
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 488, 4)))
	if aU != c+492 {
		f = 0
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 500, 4)))
	if aV != c+504 {
		f = 0
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 512, 4)))
	f = base.B2i32(aW == c+516)
b:
	ah = *I(p.Add(a, v(u(c))+180))
	aX = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(aX)
	aY = Fn9562(m, ah+4)
	a = m.M
	if f != 0 {
		q = t
		goto c
	}
	g = Fn9626(m, d+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = 0
	ai = Fn64572(m, a0, 65536, L, L)
	a = m.M
	if ai == L {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 2
s:
	a1 = *I(p.Add(a, u(g)))
	N = 0
	aj = Fn64572(m, a1, 2, N, N)
	a = m.M
	if aj == N {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10964
t:
	l = 36
u:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[21]))), 0, 1))))
	if ak == 47 {
		goto h
	}
	if ak == 92 {
		goto h
	}
	l = l + -1
	goto u
a:
	return 0
g:
	y = 0
	if h == 30 {
		goto v
	}
	if h != 16 {
		n = y
		goto d
	}
v:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[22]))), 0, 1))))
	if az != 112 {
		n = y
		goto d
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if aA != 108 {
		n = y
		goto d
	}
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[24]))), 0, 1))))
	if aB == 95 {
		goto w
	}
	ad = 0
x:
	n = ad
d:
	if n == 0 {
		goto i
	}
	aC = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, aC, 512, z, z)
	a = m.M
	if A == z {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	aD = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = aD
i:
	aE = *I(p.Add(a, u(e)))
	C = 0
	ae = Fn64572(m, aE, 128, C, C)
	a = m.M
	if ae == C {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 525
y:
	r = 36
z:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[21]))), 0, 1))))
	if af == 47 {
		goto j
	}
	if af == 92 {
		goto j
	}
	D = -1
	ag = r + D
	if ag != D {
		r = ag
		goto z
	}
	E = D
A:
	aF = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, aF, 64, F, F)
	a = m.M
	if G == F {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 35 - E
	*I(p.Add(a, u(G))) = E + 503060
B:
	aG = *I(p.Add(a, u(e)))
	H = 0
	K = Fn64572(m, aG, 256, H, H)
	a = m.M
	if K == H {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 37
	*I(p.Add(a, u(K))) = 118876
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = l1
	aH = Fn9627(m, e, 10963, d+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto D
	}
	goto r
w:
	ad = 305676
	goto x
D:
	aJ = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aK = Fn9629(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
j:
	E = r
	goto A
h:
	O = 0
	if l == 30 {
		goto E
	}
	if l != 16 {
		o = O
		goto e
	}
E:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[22]))), 0, 1))))
	if a2 != 112 {
		o = O
		goto e
	}
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[23]))), 0, 1))))
	if a3 != 108 {
		o = O
		goto e
	}
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[24]))), 0, 1))))
	if a4 == 95 {
		goto F
	}
	al = 0
G:
	o = al
e:
	if o == 0 {
		goto k
	}
	a5 = *I(p.Add(a, u(g)))
	P = 0
	Q = Fn64572(m, a5, 512, P, P)
	a = m.M
	if Q == P {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = o
	a6 = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = a6
k:
	a7 = *I(p.Add(a, u(g)))
	R = 0
	am = Fn64572(m, a7, 128, R, R)
	a = m.M
	if am == R {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 535
H:
	s = 36
I:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[21]))), 0, 1))))
	if an == 47 {
		goto l
	}
	if an == 92 {
		goto l
	}
	S = -1
	ao = s + S
	if ao != S {
		s = ao
		goto I
	}
	T = S
J:
	a8 = *I(p.Add(a, u(g)))
	U = 0
	V = Fn64572(m, a8, 64, U, U)
	a = m.M
	if V == U {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4))) = 35 - T
	*I(p.Add(a, u(V))) = T + 503060
K:
	a9 = *I(p.Add(a, u(g)))
	W = 0
	X = Fn64572(m, a9, 256, W, W)
	a = m.M
	if X == W {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 37
	*I(p.Add(a, u(X))) = 118876
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = l1
	ba = Fn9627(m, g, 10964, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto M
	}
	bf = Fn9629(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(l0))+1712))
	Fn44762(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	q = 0
	goto c
F:
	al = 305676
	goto G
M:
	bc = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bd = Fn9629(m, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
l:
	T = s
	goto J
}
func Fn45865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, c, X, d, f, Y, aI, aJ, aK, aL, aM, n, aN, Z, aO, aP i
	var aQ, aa, aR, ab, t, ac, aS, ad, aT, aU, ae, aV, aW, af, aX, l i
	var ag, ah, w, aY, aZ, a0, a1, o, x, ai, a2, a3, a4, a5, e, a6 i
	var a7, y, aj, a8, z, ak, g, al, A, a9, ba, bb, am, h, bc, C i
	var D, bd, be, E, an, q, ao, F, ap, aq, ar, G, bf, H, K, bg i
	var as, L, bh, N, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, at i
	var bt, bu, r, O, au, av, aw, P, Q, ax, ay, R, az, aA, aB, S i
	var T, aC, aD, W, aE, aF, bv, aG, s i
	var bw, bx, by, bz, bA, bB, bC j
	_, _, _, _, _, _ = aP, bj, bm, bp, br, bt
	aH = m.G0
	c = aH - 32
	m.G0 = c
	X = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4)))
	f = l0 + 312
	Y = d + 5284
	aI = Fn43631(m, d+1856, f, Y, X)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 1282610
	s = X
d:
	m.G0 = c + 32
	return s
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 5800, 8)))
	aK = Fn43691(m, l0, f, bw, c+28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+24)) = 112
	*I(p.Add(a, v(u(c))+20)) = 509491
	aM = *I(p.Add(a, v(u(l0))+288))
	n = aM + 1140
	*I(p.Add(a, v(u(c))+16)) = n
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if aN&15 != 0 {
		goto k
	}
	Z = 0
	aO = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, n, i(4), 4))), base.Ui32(Z), base.Ui32(i(10))))
	if aO == Z {
		goto l
	}
k:
	aP = Fn9547(m, n, 0)
	a = m.M
l:
	t = *I(p.Add(a, v(u(c))+28))
	if t != 0 {
		ae = t
		goto m
	}
	ac = Fn52206(m, 312, 24)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	ad = Fn44066(m, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto n
	}
	*I(p.Add(a, v(u(c))+28)) = ad
	ae = ad
m:
	aV = *I(p.Add(a, u(d)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 44, 4)))
	af = m.T0[aW].(func(*base.Module, i, i) i)(m, d, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if af != 0 {
		goto o
	}
	l = 0
p:
	ag = Y + l
	if l == 511 {
		goto q
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(ah)
	if ah != 0 {
		l = l + 1
		goto p
	}
r:
	by = *J(p.Add(a, v(u(d))+v(k[25])))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 6320, 8))) = by
	o = 0
s:
	x = d + o
	if o == 511 {
		goto t
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[26]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[27]))), 0, 1))) = b(ai)
	if ai != 0 {
		o = o + 1
		goto s
	}
u:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 7072, 4)))
	if a3 != 2 {
		goto v
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 14228, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a4)), 8, 4))) = -2
v:
	a5 = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708080, 1))))
	if a5 != 0 {
		goto c
	}
	bz = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(6944), 8)))))
	if bz == 0 {
		goto c
	}
	bA = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, d, i(6944), 8))), v(bA))
	e = Fn9626(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	aj = Fn64572(m, a7, 65536, y, y)
	a = m.M
	if aj == y {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 2
w:
	a8 = *I(p.Add(a, u(e)))
	z = 0
	ak = Fn64572(m, a8, 2, z, z)
	a = m.M
	if ak == z {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8))) = 13204
x:
	g = 42
y:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[28]))), 0, 1))))
	if al == 47 {
		goto f
	}
	if al == 92 {
		goto f
	}
	g = g + -1
	goto y
a:
	return 0
j:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	aa = aQ + -1
	if 16 < u(aa) {
		ab = 0
		goto z
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aa<<2)), 11000264, 4)))
	ab = aR
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = ab
	s = 1
	goto d
c:
	at = *I(p.Add(a, v(u(c))+16))
	if at == 0 {
		goto A
	}
	bt = Fn9550(m, at)
	a = m.M
A:
	if af != 0 {
		s = 1
		goto d
	}
	bu = *I(p.Add(a, v(u(l0))+288))
	r = bu + 1892
	O = 0
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if au == O {
		R = O
		goto B
	}
	av = 0
	aw = au
	P = r
C:
	if aw&255 == 47 {
		goto D
	}
	Q = av
E:
	ax = P + 1
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 1))))
	if ay != 0 {
		av = Q
		aw = ay
		P = ax
		goto C
	}
	R = Q
B:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if az == 0 {
		W = O
		goto F
	}
	aA = 0
	aB = az
	S = f
G:
	if aB&255 == 47 {
		goto H
	}
	T = aA
I:
	aC = S + 1
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))))
	if aD != 0 {
		aA = T
		aB = aD
		S = aC
		goto G
	}
	W = T
F:
	if R != 0 {
		goto J
	}
	aE = 0
K:
	if W != 0 {
		goto L
	}
	aF = 0
M:
	bv = Fn9471(m, r+aE, f+aF)
	a = m.M
	aG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 1))) = b(base.B2i32(bv == aG))
	s = aG
	goto d
N:
	br = Fn9629(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
b:
	bo = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bp = Fn12971(m, c+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	{
		m.ExcTag = u(bo)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
n:
	aU = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9058(m, ac)
	a = m.M
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto b
q:
	a1 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(a1)
	goto r
o:
	if t != 0 {
		goto c
	}
	w = *I(p.Add(a, v(u(c))+28))
	if w == 0 {
		goto c
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 4, 4)))
	m.T0[aZ].(func(*base.Module, i))(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
t:
	a2 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[27]))), 0, 1))) = b(a2)
	goto u
f:
	A = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&17851088896 == 0 {
		h = A
		goto e
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[29]))), 0, 1))))
	if a9 != 112 {
		h = A
		goto e
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[30]))), 0, 1))))
	if ba != 108 {
		h = A
		goto e
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[31]))), 0, 1))))
	if bb == 95 {
		goto O
	}
	am = 0
P:
	h = am
e:
	if h == 0 {
		goto g
	}
	bc = *I(p.Add(a, u(e)))
	C = 0
	D = Fn64572(m, bc, 512, C, C)
	a = m.M
	if D == C {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = h
	bd = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4))) = bd
g:
	be = *I(p.Add(a, u(e)))
	E = 0
	an = Fn64572(m, be, 128, E, E)
	a = m.M
	if an == E {
		goto Q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 133
Q:
	q = 38
R:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(q+i(k[31]))), 0, 1))))
	if ao == 47 {
		goto h
	}
	if ao == 92 {
		goto h
	}
	F = -1
	ap = q + F
	if ap != F {
		q = ap
		goto R
	}
	aq = F
S:
	ar = aq + 509492
	G = 0
	bf = *I(p.Add(a, u(e)))
	H = Fn64572(m, bf, 64, G, G)
	a = m.M
	if H == G {
		goto T
	}
	if ar != 0 {
		goto U
	}
	K = 9359917
V:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = K
	bg = Fn9478(m, K)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = bg
T:
	as = 293941
	L = 0
	bh = *I(p.Add(a, u(e)))
	N = Fn64572(m, bh, 256, L, L)
	a = m.M
	if N == L {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = as
	bi = Fn9478(m, as)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4))) = bi
W:
	bj = Fn9627(m, e, 13204, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto X
	}
	goto N
O:
	am = 305676
	goto P
X:
	bl = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bm = Fn9629(m, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto b
h:
	aq = q
	goto S
U:
	K = ar
	goto V
D:
	Q = P
	goto E
H:
	T = S
	goto I
J:
	aE = R - r + 1
	goto K
L:
	aF = W - f + 1
	goto M
}
func Fn46296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46295(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46295(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46297(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46297(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46299(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46299(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46301(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46301(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46303(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46303(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46305(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46305(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46307(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46307(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46309(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46309(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46311(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46311(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn46314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, d, ae i
	var af, ag, z, ah, ai, aj, ak, al, am, an, ao, l, ap, aq, ar, as i
	var at, au, av, aw, ax, A, g, e, ay, n, az, aA, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, aL, B, aM, aN, aO, aP, C, aQ, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, D, a3, E, a4, a5, a6 i
	var a7, a8, o, a9, ba, bb, bc, bd, be, F, G, H, q, f, r, s i
	var t, w, x, bf, bg, bh, bi, bj, K, h, y, bk, L, bl, bm, bn i
	var bo, N, O, P, Q, R, b i
	var bp, bq, br, bs j
	c = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		b = c
		goto b
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, aV, aW)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a1 = *I(p.Add(a, v(u(l0))+4))
	a2 = *I(p.Add(a, u(l2)))
	D = m.T0[a2].(func(*base.Module, i, i) i)(m, a0, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	if D == 0 {
		goto c
	}
	E = *I(p.Add(a, v(u(l0))+8))
	a4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = a4
	*I(p.Add(a, v(u(l0))+4)) = E
	a5 = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, u(l2)))
	a7 = m.T0[a6].(func(*base.Module, i, i) i)(m, E, a5)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto c
	}
	br = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(br, j(32))
c:
	F = l0 + 12
	if F == l1 {
		b = c
		goto b
	}
	G = 0
	q = l0 + 8
	r = F
	t = G
	x = G
	H = q
	f = r
	s = t
	w = x
k:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	bh = *I(p.Add(a, u(l2)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, bf, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		P = w
		goto d
	}
	K = *I(p.Add(a, u(f)))
	h = s
l:
	y = l0 + h
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = bk
	if h != -8 {
		goto m
	}
	N = l0
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = K
	O = w + 1
	if O != 8 {
		P = O
		goto d
	}
	return base.B2i32(f+4 == l1)
b:
	return b
i:
	A = l0 + 4
	g = l0 + 8
	e = l0 + 12
	Fn46313(m, l0, A, g, e, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	n = l1 + -4
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, az, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		b = c
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aF = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(e))) = aF
	*I(p.Add(a, u(n))) = aE
	aG = *I(p.Add(a, u(e)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aI = *I(p.Add(a, u(l2)))
	aJ = m.T0[aI].(func(*base.Module, i, i) i)(m, aG, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		b = c
		goto b
	}
	aL = *I(p.Add(a, u(g)))
	B = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(g))) = B
	*I(p.Add(a, u(e))) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aN = *I(p.Add(a, u(l2)))
	aO = m.T0[aN].(func(*base.Module, i, i) i)(m, B, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		b = c
		goto b
	}
	C = *I(p.Add(a, v(u(l0))+8))
	aQ = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = aQ
	*I(p.Add(a, v(u(l0))+4)) = C
	aR = *I(p.Add(a, u(l0)))
	aS = *I(p.Add(a, u(l2)))
	aT = m.T0[aS].(func(*base.Module, i, i) i)(m, C, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		b = c
		goto b
	}
	bq = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bq, j(32))
	return 1
h:
	Fn46313(m, l0, l0+4, l0+8, l1+-4, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return 1
g:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, Z, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = l1 + -4
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, v(u(l0))+4))
	ag = *I(p.Add(a, u(l2)))
	z = m.T0[ag].(func(*base.Module, i, i) i)(m, ae, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ac != 0 {
		goto o
	}
	if z == 0 {
		b = c
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aj
	*I(p.Add(a, u(d))) = ai
	ak = *I(p.Add(a, v(u(l0))+4))
	al = *I(p.Add(a, u(l0)))
	am = *I(p.Add(a, u(l2)))
	an = m.T0[am].(func(*base.Module, i, i) i)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		b = c
		goto b
	}
	bp = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = base.I64_rotl(bp, j(32))
	return 1
f:
	k = l1 + -4
	S = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	V = m.T0[U].(func(*base.Module, i, i) i)(m, S, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		b = c
		goto b
	}
	X = *I(p.Add(a, u(l0)))
	Y = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = Y
	*I(p.Add(a, u(k))) = X
	return 1
a:
	return 0
o:
	l = *I(p.Add(a, u(l0)))
	if z != 0 {
		ap = *I(p.Add(a, u(d)))
		*I(p.Add(a, u(l0))) = ap
		*I(p.Add(a, u(d))) = l
		return 1
	}
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(l0))) = aq
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, u(l2)))
	at = m.T0[as].(func(*base.Module, i, i) i)(m, ar, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = c
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+4))
	aw = *I(p.Add(a, u(d)))
	*I(p.Add(a, v(u(l0))+4)) = aw
	*I(p.Add(a, u(d))) = av
	return 1
j:
	o = *I(p.Add(a, u(l0)))
	if D != 0 {
		a9 = *I(p.Add(a, v(u(l0))+8))
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = a9
		goto c
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = ba
	bb = *I(p.Add(a, v(u(l0))+8))
	bc = *I(p.Add(a, u(l2)))
	bd = m.T0[bc].(func(*base.Module, i, i) i)(m, bb, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto c
	}
	bs = *J(p.Add(a, v(u(l0))+4))
	*J(p.Add(a, v(u(l0))+4)) = base.I64_rotl(bs, j(32))
	goto c
p:
	b = 1
	goto b
d:
	Q = 4
	R = f + Q
	if R != l1 {
		q = f
		r = R
		t = s + Q
		x = P
		H = q
		f = r
		s = t
		w = x
		goto k
	}
	goto p
e:
	N = l0 + L + 12
	goto n
m:
	L = h + -4
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	bm = *I(p.Add(a, u(l2)))
	bn = m.T0[bm].(func(*base.Module, i, i) i)(m, K, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		h = L
		goto l
	}
	goto e
	goto e
}
func Fn49033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aW, w, c, aX, aY, x, aZ, a0, a1, y, z, a2, A, C, D, a3 i
	var a4, a5, a6, E, F, a7, a8, a9, ba, G, K, bb, bc, bd, be, L i
	var N, bf, bg, bh, bi, O, P, bj, bk, bl, bm, Q, R, bn, bo, bp i
	var S, bq, br, T, bs, V, d, bt, W, bu, bv, bw, bx, X, by, e i
	var bz, Y, bA, Z, bB, bC, l, aa, n, bD, ab, bE, bF, bG, ac, bH i
	var bI, ad, bJ, bK, bL, ae, bM, bN, af, bO, bP, bQ, bR, ag, ah, bS i
	var bT, bU, ai, bV, bW, aj, bX, bY, bZ, ak, b0, b1, al, b2, b3, b4 i
	var b5, am, an, b6, b7, b8, b9, ao, ca, cb, ap, cc, cd, ce, cf, aq i
	var cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, ar, cA, cB, cC, as, at, cD, au, av, cE, cF, aw i
	var cG, cH, cI, ax, ay, cJ, az, aA, aB, cK, cL, cM, cN, aC, cO, aD i
	var cP, cQ, cR, aE, cS, cT, cU, cV, aF, cW, aG, f, cX, aH, cY, cZ i
	var c0, c1, aI, c2, g, c3, aJ, c4, aK, c5, c6, o, aL, k, c7, aM i
	var c8, q, r, c9, da, aN, db, dc, dd, de, df, aO, dg, dh, di, aP i
	var dj, aQ, dk, dl, dm, dn, aR, do i
	var dp, dq, aS, aT, s, dr, ds, dt, du, dv, aU, aV, t, dw j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aX, ca, cg, ci, ck, cm, co, cq, cs, cu, cw, cy, cE
	aW = m.G0
	w = 16
	c = aW - w
	m.G0 = c
	aX = Fn48773(m, l0+w, l2, 406314)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 0
	x = 392301
	aZ = Fn17637(m, l2, x)
	a = m.M
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	a1 = *I(p.Add(a, u(l2)))
	if aZ != a0+a1*48 {
		goto u
	}
	C = 1
v:
	if C != 0 {
		goto w
	}
	dq = *J(p.Add(a, v(u(c))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(dq)
w:
	D = 418819
	a3 = Fn17637(m, l2, D)
	a = m.M
	a4 = *I(p.Add(a, v(u(l2))+16))
	a5 = *I(p.Add(a, u(l2)))
	if a3 == a4+a5*48 {
		goto c
	}
	a6 = Fn25611(m, l2, D)
	a = m.M
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(a6)), 22, 2))))
	if E&8 == 0 {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 1))) = b(base.B2i32(E == 10))
c:
	F = 308757
	a7 = Fn17637(m, l2, F)
	a = m.M
	a8 = *I(p.Add(a, v(u(l2))+16))
	a9 = *I(p.Add(a, u(l2)))
	if a7 == a8+a9*48 {
		goto d
	}
	ba = Fn25611(m, l2, F)
	a = m.M
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(ba)), 22, 2))))
	if G&8 == 0 {
		goto d
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+41)), 0, 1))) = b(base.B2i32(G == 10))
d:
	K = 475096
	bb = Fn17637(m, l2, K)
	a = m.M
	bc = *I(p.Add(a, v(u(l2))+16))
	bd = *I(p.Add(a, u(l2)))
	if bb == bc+bd*48 {
		goto e
	}
	be = Fn25611(m, l2, K)
	a = m.M
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(be)), 22, 2))))
	if L&8 == 0 {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+42)), 0, 1))) = b(base.B2i32(L == 10))
e:
	N = 82194
	bf = Fn17637(m, l2, N)
	a = m.M
	bg = *I(p.Add(a, v(u(l2))+16))
	bh = *I(p.Add(a, u(l2)))
	if bf == bg+bh*48 {
		goto f
	}
	bi = Fn25611(m, l2, N)
	a = m.M
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(bi)), 22, 2))))
	if O&8 == 0 {
		goto f
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+43)), 0, 1))) = b(base.B2i32(O == 10))
f:
	P = 312411
	bj = Fn17637(m, l2, P)
	a = m.M
	bk = *I(p.Add(a, v(u(l2))+16))
	bl = *I(p.Add(a, u(l2)))
	if bj == bk+bl*48 {
		goto g
	}
	bm = Fn25611(m, l2, P)
	a = m.M
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(bm)), 22, 2))))
	if Q&8 == 0 {
		goto g
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 1))) = b(base.B2i32(Q == 10))
g:
	R = 265285
	bn = Fn17637(m, l2, R)
	a = m.M
	bo = *I(p.Add(a, v(u(l2))+16))
	bp = *I(p.Add(a, u(l2)))
	if bn == bo+bp*48 {
		goto h
	}
	S = Fn25611(m, l2, R)
	a = m.M
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 22, 1))))
	if bq&64 == 0 {
		goto h
	}
	br = *I(p.Add(a, u(S)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = br
h:
	T = 329984
	bs = m.G0
	V = 32
	d = bs - V
	m.G0 = d
	bt = Fn9478(m, T)
	a = m.M
	W = d + 24
	aS = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = aS
	*I(p.Add(a, u(W))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aS
	bu = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 30, 2))) = h(bu)
	*J(p.Add(a, v(u(d))+8)) = base.I64_extend_i32_u(bt)
	Fn17639(m, d+4, l2, d+8)
	a = m.M
	bv = *I(p.Add(a, v(u(d))+4))
	m.G0 = d + V
	bw = *I(p.Add(a, v(u(l2))+16))
	bx = *I(p.Add(a, u(l2)))
	if bv == bw+bx*48 {
		goto i
	}
	X = 329984
	by = m.G0
	e = by - 32
	m.G0 = e
	bz = Fn9478(m, X)
	a = m.M
	Y = e + 16
	aT = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = aT
	*I(p.Add(a, u(Y))) = X
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = aT
	bA = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))) = h(bA)
	*J(p.Add(a, u(e))) = base.I64_extend_i32_u(bz)
	Fn17639(m, e+28, l2, e)
	a = m.M
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	bB = *I(p.Add(a, v(u(l2))+16))
	bC = *I(p.Add(a, u(l2)))
	if Z == bB+bC*48 {
		goto x
	}
	n = Z + 24
y:
	m.G0 = e + 32
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 23, 1))))
	if bD&1 == 0 {
		goto i
	}
	dr = *J(p.Add(a, u(n)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = u(dr)
i:
	ab = 285806
	bE = Fn17637(m, l2, ab)
	a = m.M
	bF = *I(p.Add(a, v(u(l2))+16))
	bG = *I(p.Add(a, u(l2)))
	if bE == bF+bG*48 {
		goto j
	}
	ac = Fn25611(m, l2, ab)
	a = m.M
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 22, 1))))
	if bH&64 == 0 {
		goto j
	}
	bI = *I(p.Add(a, u(ac)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+60)), 0, 4))) = bI
j:
	ad = 420426
	bJ = Fn17637(m, l2, ad)
	a = m.M
	bK = *I(p.Add(a, v(u(l2))+16))
	bL = *I(p.Add(a, u(l2)))
	if bJ == bK+bL*48 {
		goto k
	}
	ae = Fn25611(m, l2, ad)
	a = m.M
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 22, 1))))
	if bM&64 == 0 {
		goto k
	}
	bN = *I(p.Add(a, u(ae)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = bN
k:
	af = 308064
	bO = Fn17637(m, l2, af)
	a = m.M
	bP = *I(p.Add(a, v(u(l2))+16))
	bQ = *I(p.Add(a, u(l2)))
	if bO == bP+bQ*48 {
		goto l
	}
	bR = Fn25611(m, l2, af)
	a = m.M
	ag = i(*H(p.Add(a, base.MemoryEA(m, v(u(bR)), 22, 2))))
	if ag&8 == 0 {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+68)), 0, 1))) = b(base.B2i32(ag == 10))
l:
	ah = 285754
	bS = Fn17637(m, l2, ah)
	a = m.M
	bT = *I(p.Add(a, v(u(l2))+16))
	bU = *I(p.Add(a, u(l2)))
	if bS == bT+bU*48 {
		goto m
	}
	ai = Fn25611(m, l2, ah)
	a = m.M
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 22, 1))))
	if bV&64 == 0 {
		goto m
	}
	bW = *I(p.Add(a, u(ai)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 4))) = bW
m:
	aj = 308021
	bX = Fn17637(m, l2, aj)
	a = m.M
	bY = *I(p.Add(a, v(u(l2))+16))
	bZ = *I(p.Add(a, u(l2)))
	if bX == bY+bZ*48 {
		goto n
	}
	ak = Fn25611(m, l2, aj)
	a = m.M
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 22, 1))))
	if b0&64 == 0 {
		goto n
	}
	b1 = *I(p.Add(a, u(ak)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+76)), 0, 4))) = b1
n:
	al = 84295
	b2 = Fn17637(m, l2, al)
	a = m.M
	b3 = *I(p.Add(a, v(u(l2))+16))
	b4 = *I(p.Add(a, u(l2)))
	if b2 == b3+b4*48 {
		goto o
	}
	b5 = Fn25611(m, l2, al)
	a = m.M
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(b5)), 22, 2))))
	if am&8 == 0 {
		goto o
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 1))) = b(base.B2i32(am == 10))
o:
	an = 308045
	b6 = Fn17637(m, l2, an)
	a = m.M
	b7 = *I(p.Add(a, v(u(l2))+16))
	b8 = *I(p.Add(a, u(l2)))
	if b6 == b7+b8*48 {
		goto p
	}
	b9 = Fn25611(m, l2, an)
	a = m.M
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(b9)), 22, 2))))
	if ao&8 == 0 {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+81)), 0, 1))) = b(base.B2i32(ao == 10))
p:
	ca = Fn48915(m, l1, l0+84, l2, 369728)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ap = 308111
	cc = Fn17637(m, l2, ap)
	a = m.M
	cd = *I(p.Add(a, v(u(l2))+16))
	ce = *I(p.Add(a, u(l2)))
	if cc == cd+ce*48 {
		goto q
	}
	cf = Fn25611(m, l2, ap)
	a = m.M
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(cf)), 22, 2))))
	if aq&8 == 0 {
		goto q
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 1))) = b(base.B2i32(aq == 10))
q:
	cg = Fn48773(m, l0+100, l2, 1031887)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn48773(m, l0+112, l2, 263429)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn48773(m, l0+124, l2, 263511)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn48773(m, l0+136, l2, 81146)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn48773(m, l0+148, l2, 282045)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn48773(m, l0+160, l2, 1031856)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn48776(m, l0+172, l2, 125390)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn48776(m, l0+204, l2, 537621)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn48773(m, l0+236, l2, 373102)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn48773(m, l0+248, l2, 373007)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 0
	ar = 27445
	cA = Fn17637(m, l2, ar)
	a = m.M
	cB = *I(p.Add(a, v(u(l2))+16))
	cC = *I(p.Add(a, u(l2)))
	if cA != cB+cC*48 {
		goto z
	}
	av = 1
A:
	if av != 0 {
		goto B
	}
	dt = *J(p.Add(a, v(u(c))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = u(dt)
B:
	cE = Fn48773(m, l0+288, l2, 1031931)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 0
	aw = 296120
	cG = Fn17637(m, l2, aw)
	a = m.M
	cH = *I(p.Add(a, v(u(l2))+16))
	cI = *I(p.Add(a, u(l2)))
	if cG != cH+cI*48 {
		goto C
	}
	aA = 1
D:
	if aA != 0 {
		goto E
	}
	dv = *J(p.Add(a, v(u(c))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = u(dv)
E:
	aB = 308099
	cK = Fn17637(m, l2, aB)
	a = m.M
	cL = *I(p.Add(a, v(u(l2))+16))
	cM = *I(p.Add(a, u(l2)))
	if cK == cL+cM*48 {
		goto r
	}
	cN = Fn25611(m, l2, aB)
	a = m.M
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(cN)), 22, 2))))
	if aC&8 == 0 {
		goto r
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c+7)), 0, 1))) = b(base.B2i32(aC == 10))
r:
	cO = i(*B(p.Add(a, v(u(c))+7)))
	if cO != 0 {
		goto F
	}
	aD = 454556
	cP = Fn17637(m, l2, aD)
	a = m.M
	cQ = *I(p.Add(a, v(u(l2))+16))
	cR = *I(p.Add(a, u(l2)))
	if cP == cQ+cR*48 {
		goto s
	}
	aE = Fn25611(m, l2, aD)
	a = m.M
	cS = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 22, 1))))
	if cS&64 == 0 {
		goto s
	}
	cT = *I(p.Add(a, u(aE)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = cT
s:
	cU = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 324, 1))) = b(cU)
	cV = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+320)) = cV
F:
	aF = 110997
	cW = m.G0
	aG = 32
	f = cW - aG
	m.G0 = f
	cX = Fn9478(m, aF)
	a = m.M
	aH = f + 24
	aU = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8))) = aU
	*I(p.Add(a, u(aH))) = aF
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aU
	cY = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 2))) = h(cY)
	*J(p.Add(a, v(u(f))+8)) = base.I64_extend_i32_u(cX)
	Fn17639(m, f+4, l2, f+8)
	a = m.M
	cZ = *I(p.Add(a, v(u(f))+4))
	m.G0 = f + aG
	c0 = *I(p.Add(a, v(u(l2))+16))
	c1 = *I(p.Add(a, u(l2)))
	if cZ == c0+c1*48 {
		goto b
	}
	aI = 110997
	c2 = m.G0
	g = c2 - 32
	m.G0 = g
	c3 = Fn9478(m, aI)
	a = m.M
	aJ = g + 16
	aV = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = aV
	*I(p.Add(a, u(aJ))) = aI
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aV
	c4 = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 22, 2))) = h(c4)
	*J(p.Add(a, u(g))) = base.I64_extend_i32_u(c3)
	Fn17639(m, g+28, l2, g)
	a = m.M
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	c5 = *I(p.Add(a, v(u(l2))+16))
	c6 = *I(p.Add(a, u(l2)))
	if aK == c5+c6*48 {
		goto G
	}
	k = aK + 24
H:
	m.G0 = g + 32
	c7 = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 22, 2))))
	if c7 != 4 {
		goto b
	}
	aM = *I(p.Add(a, u(k)))
	if aM == 0 {
		goto b
	}
	c8 = *I(p.Add(a, v(u(k))+16))
	q = c8
	r = aM*24 + -24
I:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	da = *I(p.Add(a, base.MemoryEA(m, v(u(c9)), 372, 4)))
	aN = m.T0[da].(func(*base.Module, i) i)(m, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(dc)), 32, 4)))
	de = m.T0[dd].(func(*base.Module, i, i, i) i)(m, aN, l1, q)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		goto b
	}
	if r != 0 {
		q = q + 24
		r = r + -24
		goto I
	}
b:
	aO = 455581
	dg = Fn17637(m, l2, aO)
	a = m.M
	dh = *I(p.Add(a, v(u(l2))+16))
	di = *I(p.Add(a, u(l2)))
	if dg != dh+di*48 {
		goto J
	}
K:
	aQ = 277740
	dk = Fn17637(m, l2, aQ)
	a = m.M
	dl = *I(p.Add(a, v(u(l2))+16))
	dm = *I(p.Add(a, u(l2)))
	if dk == dl+dm*48 {
		goto t
	}
	dn = Fn25611(m, l2, aQ)
	a = m.M
	aR = i(*H(p.Add(a, base.MemoryEA(m, v(u(dn)), 22, 2))))
	if aR&8 == 0 {
		goto t
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+312)), 0, 1))) = b(base.B2i32(aR == 10))
t:
	Fn46683(m, l1+40, l0+32)
	a = m.M
	do = m.ExcPending
	if do == 0 {
		m.G0 = c + 16
		return 0
	}
a:
	return 0
u:
	y = 1
	z = Fn25611(m, l2, x)
	a = m.M
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 23, 1))))
	if a2&y == 0 {
		A = y
		goto L
	}
	dp = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = dp
	A = 0
L:
	C = A
	goto v
x:
	l = m.G1
	aa = l + 400
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+416)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 8))) = s
	n = aa
	goto y
z:
	as = 1
	at = Fn25611(m, l2, ar)
	a = m.M
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 23, 1))))
	if cD&as == 0 {
		au = as
		goto M
	}
	ds = *J(p.Add(a, u(at)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = ds
	au = 0
M:
	av = au
	goto A
C:
	ax = 1
	ay = Fn25611(m, l2, aw)
	a = m.M
	cJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 23, 1))))
	if cJ&ax == 0 {
		az = ax
		goto N
	}
	du = *J(p.Add(a, u(ay)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = du
	az = 0
N:
	aA = az
	goto D
G:
	o = m.G1
	aL = o + 400
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(o+416)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(o+408)), 0, 8))) = t
	k = aL
	goto H
J:
	aP = Fn25611(m, l2, aO)
	a = m.M
	dj = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 23, 1))))
	if dj&1 == 0 {
		goto O
	}
	dw = *J(p.Add(a, u(aP)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 8))) = dw
O:
	goto K
}
func Fn51981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, e, af, ag, E, ah, ai, aj, ak, c, al, g, h, am, G i
	var an, d, r, ao, H, ap, s, aq, t, w, K, L, ar, as, at, N i
	var O, P, Q, au, x, av, R, aw, y, ax, T, ay, z, az, aA, A i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, k, U, bg, bh, bi, bj, bk i
	var bl, bm, bn, bo, bp, V, bq, br, bs, B i
	var W, bt, C, X, Y, l, n, o, Z, q, aa, ab, ac f
	var ad, bu, D, bv, bw, bx, by, bz, bA, bB, bC j
	ae = m.G0
	b = ae - 48
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 120, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 252, 4)))
	aj = m.T0[ai].(func(*base.Module, i, i) i)(m, E, 212)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		B = 1
		goto d
	}
	c = Fn46431(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	g = ag
	h = 0
l:
	am = *I(p.Add(a, u(e)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 372, 4)))
	if u(G) <= u(h) {
		goto e
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	d = 0
	r = an
m:
	ao = *I(p.Add(a, v(u(g))+12))
	if u(ao) <= u(d) {
		goto n
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if H != 0 {
		goto o
	}
	s = 1016425
p:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 160, 4)))
	t = aq + h*112
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if w == 0 {
		goto q
	}
	W = *F(p.Add(a, base.MemoryEA(m, v(u(w+d<<2)), 0, 4)))
	if base.F32_ne(W, f(-1)) != 0 {
		C = W
		goto r
	}
q:
	ad = -1
	K = *I(p.Add(a, v(u(t))+60))
	if K == 0 {
		D = ad
		goto f
	}
	L = d << 2
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 4)))
	if ar == 0 {
		D = ad
		goto f
	}
	bt = *F(p.Add(a, base.MemoryEA(m, v(u(w+L)), 0, 4)))
	C = bt
r:
	as = *I(p.Add(a, v(u(e))+4))
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 96, 8)))
	if base.F32_ne(C, f(-1)) != 0 {
		Y = C
		goto s
	}
	at = *I(p.Add(a, v(u(t))+60))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(at+d<<2)), 0, 4)))
	if N != 0 {
		goto t
	}
	X = f(-1)
u:
	Y = X
s:
	l = base.F32_div(base.F32_convert_i64_u(bu), Y)
	O = base.I32_reinterpret_f32(l)
	P = i(u(O)>>23) & 255
	if 149 < u(P) {
		ab = l
		goto g
	}
	if 125 < u(P) {
		goto v
	}
	ac = base.F32_mul(l, f(0))
w:
	D = base.I64_trunc_sat_f32_s(ac)
f:
	Q = *I(p.Add(a, v(u(l1))+12))
	au = Fn9478(m, Q)
	a = m.M
	x = Fn18321(m, b+36, Q, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l1))+20))
	aw = Fn9478(m, R)
	a = m.M
	y = Fn18321(m, b+24, R, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto h
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 56, 4)))
	ay = Fn9478(m, T)
	a = m.M
	z = Fn18321(m, b+12, T, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto i
	}
	aA = Fn9478(m, s)
	a = m.M
	A = Fn18321(m, b, s, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto j
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 40, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, c, x)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, u(c)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 48, 4)))
	m.T0[aG].(func(*base.Module, i, i))(m, c, y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(c)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 56, 4)))
	m.T0[aJ].(func(*base.Module, i, i))(m, c, z)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, u(c)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 64, 4)))
	m.T0[aM].(func(*base.Module, i, i))(m, c, A)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, u(c)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 72, 4)))
	m.T0[aP].(func(*base.Module, i, j))(m, c, D)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4528, 8)))
	bw = Fn46674(m, bv)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, u(c)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 80, 4)))
	m.T0[aT].(func(*base.Module, i, j))(m, c, bw)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < a7 {
		goto x
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, a8)
	a = m.M
x:
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < a9 {
		goto y
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, ba)
	a = m.M
y:
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < bb {
		goto z
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, bc)
	a = m.M
z:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < bd {
		goto A
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, be)
	a = m.M
A:
	bf = *I(p.Add(a, v(u(l0))+1028))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 132, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 1764, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(k))+1764)) = bg
	bh = Fn47922(m, k, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto B
	}
	*I(p.Add(a, v(u(k))+1764)) = U
	if bh == 0 {
		goto C
	}
	bk = Fn51980(m, l0, 37170)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if bk != 0 {
		goto e
	}
C:
	d = d + 1
	r = r + 24
	goto m
d:
	m.G0 = b + 48
	return B
b:
	return 0
e:
	V = base.B2i32(u(h) < u(G))
	if c == 0 {
		B = V
		goto d
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 8, 4)))
	m.T0[br].(func(*base.Module, i))(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	B = V
	goto d
c:
	bm = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	if c == 0 {
		goto D
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 8, 4)))
	m.T0[bo].(func(*base.Module, i))(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
D:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto b
n:
	g = g + 112
	h = h + 1
	goto l
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	s = ap
	goto p
t:
	X = base.F32_convert_i32_u(N)
	goto u
g:
	ac = ab
	goto w
v:
	n = base.F32_abs(l)
	o = base.F32_sub(base.F32_add(base.F32_add(n, f(8.388608e+06)), f(-8.388608e+06)), n)
	if base.F32_gt(o, f(0.5)) == 0 {
		goto E
	}
	q = base.F32_add(base.F32_add(n, o), f(-1))
k:
	if O < 0 {
		goto F
	}
	aa = q
G:
	ab = aa
	goto g
E:
	Z = base.F32_add(n, o)
	if base.F32_le(o, f(-0.5)) == 0 {
		q = Z
		goto k
	}
	q = base.F32_add(Z, f(1))
	goto k
F:
	aa = base.F32_neg(q)
	goto G
h:
	a4 = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if -1 < a5 {
		goto H
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, a6)
	a = m.M
H:
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto c
i:
	a1 = i(m.ExcTag)
	bz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < a2 {
		goto I
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, a3)
	a = m.M
I:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bz)
		m.ExcPending = 1
	}
	goto h
j:
	aY = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < aZ {
		goto J
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	Fn9058(m, a0)
	a = m.M
J:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto i
a:
	aV = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aW = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < aW {
		goto K
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, aX)
	a = m.M
K:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto j
B:
	bj = i(m.ExcTag)
	bB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 1764, 4))) = U
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bB)
		m.ExcPending = 1
	}
	goto c
}
func Fn52201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, d, ax, R, n, t, S, ay, az, aA, T, g, aB, c, aC, D i
	var U, V, aD, W, aE, X, E, Y, o, Z, F, aF, aa, aG, ab, aH i
	var G, aI, aJ, h, aK, aL, aM, aN, ac, ad, e, aO, l, aP, ae, w i
	var aQ, aR, H, q, x, af, aS, aT, ag, ah, aU, ai, aV, aW, aj, ak i
	var al, am, K, an, aX, aY, aZ, a0, y, a1, z, a2, r, ao, L, a3 i
	var ap, a4, a5, a6, a7, a8, f, N, a9, aq, ba, A, O, P, ar, as i
	var bb, bc, bd, be, s, at, bf, au, bg, av, bh, C i
	var Q, bi j
	_, _, _, _, _, _, _ = aK, aL, aO, aZ, a1, a7, bc
	aw = m.G0
	d = aw - 672
	m.G0 = d
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if ax != 0 {
		goto h
	}
	R = 1409169
i:
	n = 0
j:
	t = d + 16 + n
	if n == 513 {
		goto k
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(S)
	if S != 0 {
		n = n + 1
		goto j
	}
k:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+-1)), 0, 1))))
	if ay == 47 {
		goto l
	}
	az = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(az)
	aA = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+1)), 0, 1))) = b(aA)
l:
	T = 0
	g = Fn9223(m, d+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if g == 0 {
		L = T
		goto b
	}
	c = Fn52206(m, 856, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if c == 0 {
		L = T
		goto b
	}
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = Q
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 848, 4))) = D
	*J(p.Add(a, v(u(c))+828)) = 140737488388096
	U = 18399584
	*I(p.Add(a, v(u(c))+824)) = U
	*I(p.Add(a, v(u(c))+820)) = U
	*I(p.Add(a, v(u(c))+816)) = D
	*J(p.Add(a, v(u(c))+836)) = Q
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18399612, 4)))
	*I(p.Add(a, v(u(c))+8)) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = Q
	*B(p.Add(a, base.MemoryEA(m, v(u(c+844)), 0, 1))) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 852, 4))) = V
	aD = Fn9478(m, d+16)
	a = m.M
	W = Fn9068(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if W == 0 {
		goto m
	}
	X = c + 816
	E = c + 12
	Y = 16
	o = c + Y
	Z = W
n:
	F = Z + 9
	aF = Fn9478(m, F)
	a = m.M
	aa = Fn52155(m, X, F, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aa == 0 {
		goto c
	}
	ab = 0
	if l1&1024 == ab {
		ac = ab
		goto o
	}
	aH = *I(p.Add(a, v(u(c))+824))
	G = *I(p.Add(a, v(u(c))+820))
	if u(aH-G) < 144 {
		goto p
	}
	*I(p.Add(a, v(u(c))+820)) = G + 144
	h = G
q:
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, h, i(0), i(144))
	aK = Fn9465(m, d+Y+aD, F)
	a = m.M
	aL = Fn52202(m, d+16, h, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 25, 1))))
	if aN&1 == 0 {
		goto r
	}
	ac = h
o:
	ad = *I(p.Add(a, v(u(c))+20))
	e = *I(p.Add(a, v(u(c))+12))
	aO = base.B2i32(e < 0)
	if e < 0 {
		goto s
	}
	l = e
t:
	aP = *I(p.Add(a, v(u(c))+24))
	if -1 < e {
		goto u
	}
	ae = aP
v:
	if l != ae {
		goto e
	}
	if l < 1 {
		goto e
	}
	w = Fn52206(m, l<<4, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	aR = *I(p.Add(a, v(u(c))+20))
	H = *I(p.Add(a, v(u(c))+12))
	if H < 0 {
		goto w
	}
	q = H
x:
	if q == 0 {
		ai = H
		goto y
	}
	x = 0
	af = q
z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if aT < 0 {
		goto A
	}
	ag = o
B:
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(ag+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w+x)), 0, 8))) = bi
	ah = af + -1
	if ah != 0 {
		x = x + 8
		af = ah
		goto z
	}
	aU = *I(p.Add(a, u(E)))
	ai = aU
y:
	if -1 < ai {
		goto C
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	Fn9058(m, aV)
	a = m.M
C:
	*I(p.Add(a, v(u(c))+24)) = l << 1
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+12)) = -1
	al = w + q<<3
	am = q
D:
	*I(p.Add(a, v(u(c))+20)) = am + 1
	K = al
E:
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = ac
	*I(p.Add(a, u(K))) = aa
r:
	an = Fn9068(m, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if an != 0 {
		Z = an
		goto n
	}
m:
	aY = Fn9067(m, g)
	a = m.M
	aZ = Fn9096(m, aY)
	a = m.M
	a0 = *I(p.Add(a, v(u(c))+16))
	y = *I(p.Add(a, v(u(c))+12))
	a1 = base.B2i32(y < 0)
	if y < 0 {
		goto F
	}
	z = c + 16
G:
	*I(p.Add(a, u(c))) = z
	a2 = *I(p.Add(a, v(u(c))+20))
	if y < 0 {
		goto H
	}
	r = y
I:
	*I(p.Add(a, v(u(c))+4)) = r
	if l1&512 != 0 {
		C = c
		goto d
	}
	if r != 0 {
		goto J
	}
	ao = 0
K:
	Fn52203(m, z, z+r<<3, ao, 1)
	a = m.M
	C = c
d:
	m.G0 = d + 672
	return C
h:
	R = l0
	goto i
b:
	a3 = m.G1
	ap = a3 + 496
	a4 = m.G4
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = a5
	if g != 0 {
		a6 = Fn9067(m, g)
		a = m.M
		a7 = Fn9096(m, a6)
		a = m.M
	}
	Fn52200(m, L)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if l1&24 != 0 {
		goto L
	}
	C = 0
	goto d
a:
	return 0
c:
	L = c
	goto b
p:
	aI = Fn52150(m, X, 144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	h = aI
	goto q
e:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e < 0 {
		goto M
	}
	aj = o
N:
	ak = aj + l<<3
	if e < 0 {
		al = ak
		am = ad
		goto D
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = e + 1
	K = ak
	goto E
s:
	l = ad
	goto t
u:
	ae = 100
	goto v
w:
	q = aR
	goto x
A:
	ag = aS
	goto B
M:
	aj = aW
	goto N
F:
	z = a0
	goto G
H:
	r = a2
	goto I
J:
	ao = 62 - base.I32_clz(r)<<1
	goto K
L:
	f = d + 544
	N = *I(p.Add(a, u(ap)))
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(a9)
	aq = N + -120
	if 89 < u(aq) {
		goto O
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(aq<<2)), 11141184, 4)))
	A = f
	O = ba
	P = 127
P:
	if P == 0 {
		goto Q
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(ar)
	as = 1
	if ar != 0 {
		A = A + as
		O = O + as
		P = P + -1
		goto P
	}
f:
	bd = i(*B(p.Add(a, u(f))))
	if bd == 0 {
		goto R
	}
	be = Fn9471(m, f, 276951)
	a = m.M
	if be != 0 {
		goto g
	}
R:
	s = 0
S:
	at = f + s
	if 127 == s {
		goto T
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[32]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bf)
	au = s + 1
	if au != 14 {
		s = au
		goto S
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = f
	*I(p.Add(a, v(u(d))+4)) = N
	*I(p.Add(a, u(d))) = l0
	av = 0
	Fn52178(m, 12, av, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	C = av
	goto d
O:
	bc = Fn9475(m, N, f, 128)
	a = m.M
	goto f
Q:
	bb = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(bb)
	goto f
T:
	bg = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bg)
	goto g
}
func Fn52939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, c, Q, R, A, T, C, U, V, D, W, q, X, Y, Z, aa i
	var n, r, ab, ac, ad, d, ae, af, e, ag, E, l, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, F, G, s, H, J i
	var t, K, L, w, N, b, aw, ax, ay, az, aA, aB, f, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, x, O, aL, g, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, y, aV, aW, aX, aY, aZ, h, a0, a1, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, be, bf, o, bg, bh, bi, bj, bk i
	var bl, z i
	var bm, bn, bo, bp, bq, br j
	_, _ = U, Y
	P = m.G0
	c = P - 48
	m.G0 = c
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	R = i(*B(p.Add(a, v(u(l0))+33)))
	A = Q | R
	if A&1 != 0 {
		goto g
	}
	T = *I(p.Add(a, u(l0)))
	C = 0
	U = Fn24115(m, T, 1478, C, 1, 1284618, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
g:
	D = *I(p.Add(a, v(u(l0))+12))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 156, 1))))
	if W&1 == 0 {
		n = A
		r = D
		goto h
	}
	q = 0
	X = *I(p.Add(a, u(l0)))
	Y = Fn24115(m, X, 1478, q, 1, 1162932, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l0))+12))
	n = q
	r = aa
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 24, 4)))
	if ab != 0 {
		z = n
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 64, 4)))
	d = Fn9646(m, c+12, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *I(p.Add(a, v(u(l0))+16))
	e = Fn9646(m, c+36, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	E = 1
	l = Fn53440(m, d, e, E, (ac^-1)&E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto i
	}
	aq = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aq {
		goto j
	}
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ar, as&2147483647)
	a = m.M
j:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < at {
		goto k
	}
	au = *I(p.Add(a, u(d)))
	av = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, au, av&2147483647)
	a = m.M
k:
	F = 0
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if G == F {
		w = F
		goto l
	}
	s = l
	H = G
	J = 0
m:
	if H&255 == 47 {
		goto n
	}
	t = J
o:
	K = s + 1
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if L != 0 {
		s = K
		H = L
		J = t
		goto m
	}
	w = t
l:
	if w != 0 {
		goto p
	}
	N = 0
q:
	b = Fn53518(m, c+12, l, N, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, 0, 18405972, 1))))
	if ax != 1 {
		x = n
		goto e
	}
	ay = Fn53519(m, 18405976, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto r
	}
	aA = Fn53523(m, 18405976, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		x = n
		goto e
	}
r:
	f = Fn9646(m, c+36, 1094893)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn52937(m, l0, f, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto s
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aI {
		goto t
	}
	aJ = *I(p.Add(a, u(f)))
	aK = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
t:
	x = 0
e:
	O = Fn53519(m, 18405948, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if O == 0 {
		y = x
		goto u
	}
	g = Fn9646(m, c+36, 1184231)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn52937(m, l0, g, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto v
	}
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aS {
		goto w
	}
	aT = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
w:
	y = 0
u:
	aV = Fn53523(m, 18405948, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if O|aV != 0 {
		o = y
		goto f
	}
	aX = *I(p.Add(a, k[33]))
	aY = Fn53539(m, aX+72, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		o = y
		goto f
	}
	h = Fn9646(m, c+36, 1095003)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn52937(m, l0, h, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto x
	}
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bd {
		goto y
	}
	be = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, be, bf&2147483647)
	a = m.M
y:
	o = 0
f:
	Fn9058(m, l)
	a = m.M
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < bg {
		goto z
	}
	bh = *I(p.Add(a, v(u(b))+12))
	bi = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
z:
	bj = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < bj {
		z = o
		goto c
	}
	bk = *I(p.Add(a, u(b)))
	bl = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
	z = o
c:
	m.G0 = c + 48
	return z & 1
b:
	return 0
d:
	am = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < an {
		goto A
	}
	ao = *I(p.Add(a, u(d)))
	ap = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto b
i:
	ai = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aj {
		goto B
	}
	ak = *I(p.Add(a, u(e)))
	al = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, ak, al&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto d
n:
	t = s
	goto o
p:
	N = w - l + 1
	goto q
a:
	a6 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
	if -1 < a7 {
		goto C
	}
	a8 = *I(p.Add(a, v(u(b))+12))
	a9 = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, a8, a9&2147483647)
	a = m.M
C:
	ba = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ba {
		goto D
	}
	bb = *I(p.Add(a, u(b)))
	bc = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
D:
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto b
s:
	aE = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aF {
		goto E
	}
	aG = *I(p.Add(a, u(f)))
	aH = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aG, aH&2147483647)
	a = m.M
E:
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
v:
	aO = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aP {
		goto F
	}
	aQ = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
x:
	a2 = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a3 {
		goto G
	}
	a4 = *I(p.Add(a, u(h)))
	a5 = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, a4, a5&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
}
func Fn53468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var A, aq, c, C, e, D, ar, E, F, G, K, as, L, o, N, at i
	var au, O, av, aw, ax, ay, az, g, aA, f, aB, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, P, aU, aV i
	var k, Q, q, aW, r, R, S, s, T, U, V, d, W, X, aX, aY i
	var Y, Z, t, aa, ab, w, aZ, ac, ad, ae, a0, x, af, ag, ah, a1 i
	var l, a2, a3, ai, aj, a4, a5, a6, a7, a8, a9, ak, al, y, am, z i
	var ba, bb, bc, bd, an, be, bf, ao, bg, n, bh i
	var ap, bi j
	_, _, _, _, _, _, _, _ = aB, aD, aF, aI, aK, aM, aP, aR
	A = 0
	aq = m.G0
	c = aq - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 1))) = b(A)
	*B(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 1))) = b(A)
	C = 15
	e = c + 168
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	E = i(u(D)>>6) & C
	if E != 0 {
		goto e
	}
	F = 16384
f:
	G = F & 130560
	K = ar<<16&-131072 | G
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	L = i(u(D)>>1) & 15
	if L != 0 {
		goto g
	}
	o = K & 16645632
	N = G
h:
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 2))) = h(o)
	at = i(u(o) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))) = b(at)
	*I(p.Add(a, u(e))) = N | as&-131072
	au = *I(p.Add(a, u(e)))
	O = au & 131071 * l3
	ap = base.I64_extend_i32_u(O)
	av = Fn57612(m, l1, l0, 0, ap, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		n = C
		goto c
	}
	ax = *I(p.Add(a, u(e)))
	ay = Fn57623(m, l0, l1, ax&131071, 0, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 10 {
		goto i
	}
	g = Fn52838(m, c+16, 2, 12145)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150336
	f = g + 4
	aB = Fn9639(m, f, 1519928, 20)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = Fn8127(m, f, ap)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = Fn9639(m, f, 1515852, 11)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = Fn9478(m, l1)
	a = m.M
	aI = Fn9639(m, f, l1, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = Fn9639(m, f, 1511983, 20)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = Fn8117(m, f, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aR = Fn59015(m, g)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	aT = 0
	*B(p.Add(a, u(l8))) = b(aT)
	P = 13
	aU = i(*H(p.Add(a, v(u(e))+4)))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	k = (aU | aV<<16) & 131071
	Q = k * 3
	q = Fn9060(m, 1, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if q == 0 {
		n = P
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = q + 1
	*I(p.Add(a, v(u(c))+4)) = Q + -1
	r = k << 1
	R = c + 16
	S = c + 4
	s = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if u(s) < u(r) {
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	U = (T + k + -1) & (0 - k)
	V = U - T
	if u(s-r) < u(V) {
		goto d
	}
	*I(p.Add(a, u(R))) = U
	*I(p.Add(a, u(S))) = s - V
d:
	d = *I(p.Add(a, v(u(c))+16))
	if d == 0 {
		n = P
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = r
	W = d + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = d - q
	X = *I(p.Add(a, u(l6)))
	aX = i(*H(p.Add(a, v(u(e))+4)))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	Y = (aX | aY<<16) & 131071
	if Y == 16384 {
		w = X
		goto j
	}
	Z = 0
	t = 10
k:
	aa = Z + 64
	ab = 1
	if u(ab<<(uint(t)%32)) < u(Y) {
		Z = aa
		t = t + ab
		goto k
	}
	w = aa | X
j:
	*I(p.Add(a, u(l6))) = w
	Fn53280(m, d, l5, w)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 72057594528268544
	ac = 24
	ad = 65280
	ae = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 34, 4))) = l5<<(uint(ac)%32) | l5&ad<<(uint(ae)%32) | (i(u(l5)>>(uint(ae)%32))&ad | i(u(l5)>>(uint(ac)%32)))
	if l4 == 0 {
		goto l
	}
	a0 = *I(p.Add(a, u(e)))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(x) < 32769 {
		goto m
	}
	af = 4194304
n:
	if u(x) < 16385 {
		goto o
	}
	ag = af
p:
	ah = base.I32_div_u_s(ag, x)
	a1 = base.I32_div_u_s(a0&131071, ah)
	base.MemoryCopy(m, d+(i(u(ah<<1+7)>>3)+24)*a1+150, l4, i(111))
l:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = l
	*J(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+28)) = l
	*B(p.Add(a, v(u(c))+24)) = b(l)
	*J(p.Add(a, v(u(c))+16)) = 8589935104
	a2 = i(*H(p.Add(a, v(u(e))+4)))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+174)), 0, 1))))
	ai = a2 | a3<<16
	if ai&131072 != 0 {
		goto q
	}
	aj = 0
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	Fn54931(m, aj, d, aj, 0, base.B2i32(u(l5+51200015) < 399999)|base.B2i32(l5 == a4), 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(e)))
	a7 = Fn57613(m, c+16, l1, l0, d, 0, a6&131071)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ao = a7
r:
	bg = *I(p.Add(a, u(W)))
	Fn9058(m, d-bg)
	a = m.M
	n = ao
c:
	m.G0 = c + 176
	return n
s:
	Fn58989(m, 932179, 512239, 5598)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = i(512) << (uint(E) % 32)
	goto f
g:
	o = K | 131072
	N = i(512) << (uint(L) % 32) & 130048
	goto h
a:
	return 0
b:
	aO = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn59015(m, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
m:
	af = 2097152
	goto n
o:
	ag = 1048576
	goto p
q:
	a9 = *I(p.Add(a, u(e)))
	ak = a9 & 131071
	if ak == 0 {
		am = l
		goto t
	}
	al = 0
u:
	y = al + 1
	if u(i(512)<<(uint(y)%32)) < u(ak) {
		al = y
		goto u
	}
	am = y
t:
	z = 0
	*B(p.Add(a, v(u(c))+12)) = b(z)
	*I(p.Add(a, v(u(c))+8)) = z
	*B(p.Add(a, v(u(c))+13)) = b(am)
	*I(p.Add(a, v(u(c))+4)) = d + ai&131071
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	Fn54931(m, z, d, c+4, 0, base.B2i32(u(l5+51200015) < 399999)|base.B2i32(l5 == ba), 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *I(p.Add(a, v(u(c))+4))
	bd = *I(p.Add(a, u(e)))
	an = Fn57613(m, c+16, l1, l0, bc, 0, bd&131071)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if an == 102 {
		goto s
	}
	bf = 0
	*B(p.Add(a, u(l8))) = b(bf)
	ao = an
	goto r
}
func Fn53475(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, e, c, ad, ae, r, af, C, ag, D, n, E, G, H, ah, d i
	var ai, aj, K, L, f, ak, al, s, am, N, an, O, t, F, P, Q i
	var ao, ap, aq, ar, R, as, at, au, av, aw, ax, T, ay, U, V, g i
	var az, aA, w, aB, W, aC, X, aD, aE, aF, aG, aH, aI, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, x, aV, y, aW, k, aX, o i
	var aY, Y, Z, aZ, a0, a1, z, a2, A, a3, l, a4, q, a5, aa, ab i
	var h, a6, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj j
	_, _, _, _, _, _, _ = af, am, av, aB, aD, aW, a3
	ac = m.G0
	e = ac - 64
	m.G0 = e
	c = Fn9646(m, e+48, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	af = base.B2i32(r < 0)
	if r < 0 {
		goto h
	}
	C = c
i:
	ag = *I(p.Add(a, v(u(c))+4))
	if r < 0 {
		goto j
	}
	D = r
k:
	n = D
l:
	if n == 0 {
		goto d
	}
	E = n + -1
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+-1+n)), 0, 1))))
	if G == 92 {
		goto m
	}
	if G != 47 {
		n = E
		goto l
	}
m:
	if E == -1 {
		goto d
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+D+-1)), 0, 1))))
	if H == 92 {
		goto d
	}
	if H != 47 {
		goto n
	}
d:
	Fn58989(m, 1463323, 512239, 5997)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
h:
	C = ae
	goto i
j:
	D = ag
	goto k
a:
	a6 = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < a6 {
		goto o
	}
	a7 = *I(p.Add(a, u(f)))
	a8 = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, a7, a8&2147483647)
	a = m.M
o:
	a9 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a9 {
		goto p
	}
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
p:
	bc = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < bc {
		goto q
	}
	bd = *I(p.Add(a, u(c)))
	be = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
q:
	m.G0 = e + 64
	return h
r:
	aZ = i(*S(p.Add(a, v(u(g))+11)))
	if -1 < aZ {
		goto s
	}
	a0 = *I(p.Add(a, u(g)))
	a1 = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, a0, a1&2147483647)
	a = m.M
s:
	z = 0
	a2 = *I(p.Add(a, v(u(c))+4))
	A = i(*S(p.Add(a, v(u(c))+11)))
	a3 = base.B2i32(A < z)
	if A < z {
		goto t
	}
	l = A
u:
	if l < 0 {
		h = z
		goto a
	}
	a4 = *I(p.Add(a, u(c)))
	q = Fn9055(m, l+1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	aa = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+l)), 0, 1))) = b(aa)
	if l == aa {
		h = q
		goto a
	}
	if l == 0 {
		h = q
		goto a
	}
	if A < z {
		goto v
	}
	ab = c
w:
	base.MemoryCopy(m, q, ab, l)
	h = q
	goto a
x:
	x = 0
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aW = base.B2i32(y < x)
	if y < x {
		goto y
	}
	k = y
z:
	if k < 0 {
		h = x
		goto a
	}
	aX = *I(p.Add(a, u(f)))
	o = Fn9055(m, k+1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(o+k)), 0, 1))) = b(Y)
	if k == Y {
		h = o
		goto a
	}
	if k == 0 {
		h = o
		goto a
	}
	if y < x {
		goto A
	}
	Z = f
B:
	base.MemoryCopy(m, o, Z, k)
	h = o
	goto a
e:
	aR = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < aS {
		goto C
	}
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto c
n:
	d = Fn7955(m, e+36, c, 0, E, e+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto e
	}
	aj = *I(p.Add(a, v(u(c))+4))
	K = i(*S(p.Add(a, v(u(c))+11)))
	if K < 0 {
		goto D
	}
	L = K
E:
	f = Fn7955(m, e+24, c, n, L, e+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto f
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	am = base.B2i32(s < 0)
	if s < 0 {
		goto F
	}
	N = d
G:
	an = *I(p.Add(a, v(u(d))+4))
	if s < 0 {
		goto H
	}
	O = s
I:
	t = O + 1
J:
	if t == 1 {
		goto g
	}
	F = t + -1
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(N+t+-2)), 0, 1))))
	if P == 92 {
		goto K
	}
	if P != 47 {
		t = F
		goto J
	}
K:
	if F == 0 {
		goto g
	}
	Q = Fn7955(m, e+12, d, F, -1, e+63)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ap {
		goto L
	}
	aq = *I(p.Add(a, u(d)))
	ar = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aq, ar&2147483647)
	a = m.M
L:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	*J(p.Add(a, u(d))) = bf
	R = 8
	as = *I(p.Add(a, base.MemoryEA(m, v(u(Q+R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+R)), 0, 4))) = as
g:
	at = Fn53182(m, 1, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		goto x
	}
	av = Fn9696(m, c, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	Fn7959(m, c, 47)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	T = 0
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if U < T {
		goto M
	}
	V = U
N:
	g = Fn7955(m, e+12, f, T, V+-4, e+63)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	aB = base.B2i32(w < 0)
	if w < 0 {
		goto O
	}
	W = g
P:
	aC = *I(p.Add(a, v(u(g))+4))
	if w < 0 {
		goto Q
	}
	X = w
R:
	aD = Fn7953(m, c, W, X)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto S
	}
	goto r
f:
	aN = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aO {
		goto T
	}
	aP = *I(p.Add(a, u(d)))
	aQ = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
T:
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto e
D:
	L = aj
	goto E
F:
	N = al
	goto G
H:
	O = an
	goto I
b:
	aJ = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aK {
		goto U
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
U:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto f
M:
	V = ay
	goto N
S:
	aF = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aG {
		goto V
	}
	aH = *I(p.Add(a, u(g)))
	aI = *I(p.Add(a, v(u(g))+8))
	Fn9018(m, aH, aI&2147483647)
	a = m.M
V:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto b
O:
	W = aA
	goto P
Q:
	X = aC
	goto R
y:
	k = aV
	goto z
A:
	Z = aX
	goto B
t:
	l = a2
	goto u
v:
	ab = a4
	goto w
}
func Fn54335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, e, C, Y, Z, D, aa, ab, ac, ad, ae, k, af, ag, ah i
	var ai, aj, ak, al, l, am, an, E, F, d, ao, G, n, ap, aq, ar i
	var as, at, h, au, av, K, aw, o, q, L, N, O, ax, ay, az, aA i
	var P, aB, aC, r, Q, aD, aE, aF, aG, aH, aI, g, s, aJ, t, w i
	var aK, R, aL, x, y, z, S, aM, A, T, aN, f, aO, aP, aQ i
	var aR, aS, V, W, aT, aU, aV j
	_ = aj
	X = m.G0
	c = X - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if C&-2 != 4 {
		goto e
	}
	*I(p.Add(a, v(u(c))+36)) = 165
	*I(p.Add(a, v(u(c))+32)) = 507154
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	aR = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, u(c))) = aR
	Fn54360(m, base.B2i32(C == 4), e, l1, l0, Y, c, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+128)) = 3
	*I(p.Add(a, v(u(l0))+88)) = l1 & -360449
	D = 0
	*I(p.Add(a, v(u(l0))+108)) = D
	f = D
b:
	m.G0 = c + 48
	return f
f:
	Fn58989(m, 0, 507154, 253)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 1083108, 507154, 177)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 207128, 507154, 176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = *I(p.Add(a, v(u(l0))+96))
	if aa == 0 {
		goto h
	}
	ab = *I(p.Add(a, v(u(l0))+100))
	if ab == 0 {
		goto g
	}
	if u(l1+-35) < 2 {
		goto i
	}
	if 1 < u(l1+-1) {
		goto c
	}
i:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 49, 1))))
	if ad&128 != 0 {
		goto c
	}
	Fn54342(m, l0+108)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if k == 0 {
		goto c
	}
	aS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ah = Fn54347(m, k, aS, c+40, l0, af, ag, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, k, i(16), 4))), base.Ui32(i(1))))
	if ah == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = 3
	ak = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(l0))+88)) = ak
	al = *I(p.Add(a, v(u(l0))+104))
	if al == 1 {
		f = 1
		goto b
	}
	l = 0
	am = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	an = *I(p.Add(a, v(u(l0))+8))
	E = (am + -1) & an
	switch E + -99 {
	case 0, 2:
		f = l
		goto b
	default:
	}
	if E&-5 == 112 {
		f = l
		goto b
	}
	*I(p.Add(a, v(u(l0))+128)) = 2
	f = l
	goto b
a:
	return 0
c:
	F = 0
	d = Fn59055(m, F, 256, F)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	G = d + 16
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = V
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = V
	n = d + 24
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = ap
	*I(p.Add(a, u(G))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4)))))
	ar = aq + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ar))
j:
	*I(p.Add(a, v(u(c))+28)) = d
	as = *I(p.Add(a, v(u(l0))+96))
	at = *I(p.Add(a, v(u(l0))+100))
	h = Fn53960(m, e, as, at, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l0))+104))
	K = av + -1
	if 3 <= u(K) {
		goto f
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	o = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(l0))+88)) = o & -360449
	q = *I(p.Add(a, base.MemoryEA(m, v(u(K<<2)), 11154640, 4)))
	*I(p.Add(a, v(u(l0))+132)) = q
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	L = base.I32_wrap_i64(j(v(W) >> 32))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	O = base.I32_wrap_i64(W)
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 49, 1))))
	if ay&128 == 0 {
		goto k
	}
	Fn54359(m, e, N, h, q, l0, O, L, l2, i(u(o&2)>>1))
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
l:
	P = 0
	*I(p.Add(a, v(u(l0))+136)) = P
	*B(p.Add(a, v(u(l0))+92)) = b(P)
	*I(p.Add(a, v(u(l0))+128)) = 3
	*I(p.Add(a, v(u(l0))+132)) = aw
	aB = *I(p.Add(a, v(u(l0))+104))
	if aB != 1 {
		g = d
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = *I(p.Add(a, v(u(l0))+8))
	Q = (aC + -1) & r
	switch Q + -99 {
	case 0, 2:
		g = d
		goto d
	default:
	}
	if Q&-5 == 112 {
		g = d
		goto d
	}
	*I(p.Add(a, v(u(c))+24)) = 268
	*I(p.Add(a, v(u(c))+20)) = 507154
	aT = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, v(u(c))+8)) = aT
	aD = Fn59087(m, r, e, 0, -1, c+8, c+28)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 2))))
	aG = Fn57923(m, h, r, e, aD, aF, c+44)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto m
	}
	aI = *I(p.Add(a, v(u(c))+28))
	g = aI
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	Fn59059(m, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if s == 0 {
		R = s
		goto n
	}
	t = s
o:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn59057(m, g, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if w != 0 {
		t = w
		goto o
	}
	R = w
n:
	Fn54330(m, l0, R)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = 0
	goto b
k:
	Fn54348(m, e, N, h, q, o, l0, 0, O, L, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
m:
	x = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+108)) = x
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, v(u(l0))+112)) = aU
	y = 1
	*B(p.Add(a, v(u(l0))+92)) = b(y)
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 232, 8)))
	*J(p.Add(a, v(u(l0))+120)) = aV
	z = *I(p.Add(a, v(u(c))+28))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	Fn59059(m, z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S == 0 {
		f = y
		goto b
	}
	A = S
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	Fn59057(m, z, A)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if T != 0 {
		A = T
		goto p
	}
	f = y
	goto b
}
func Fn54387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, af, ag, K, L, N, O, ah, ai, P, Q, aj, y, g, s, R i
	var w, S, A, j, T, C, e, D, c, t, x, E, l, F, f, U i
	var V, W, X, ak, al, n, G, am, an, ao, ap, aq, Y, ar, as, o i
	var q, d, at, au, av, aw, ax, Z, ay, az, r, aA, z, aB, aa, ab i
	var aC, J, aD, ac, aE, ad i
	ae = l1
	af = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1089, 1))) = b(af)
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 1100, 4)))
	K = -3
	if u(K) < u(ag+K) {
		goto c
	}
	L = *I(p.Add(a, v(u(l2))+552))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 520, 4)))
	if u(N+14) < 513 {
		P = L
		Q = N
		goto d
	}
	O = Fn53450(m, l2+544)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 520, 4)))
	P = O
	Q = ai
d:
	aj = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	g = (aj - y) & l0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 5, 1))))
	R = 16
	w = i(*B(p.Add(a, v(u(g))+4)))
	S = 24
	A = s<<(uint(R)%32) | w<<(uint(S)%32)
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 6, 1))))
	T = 8
	C = A | j<<(uint(T)%32)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 7, 1))))
	D = C | e
	c = P + Q
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 35, 1))))
	x = i(*B(p.Add(a, v(u(g))+34)))
	E = t<<(uint(R)%32) | x<<(uint(S)%32)
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	F = E | l<<(uint(T)%32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 37, 1))))
	U = F | f
	if U != 0 {
		goto f
	}
	if u(y) < 32769 {
		goto g
	}
	V = 4194304
h:
	if u(y) < 16385 {
		goto i
	}
	W = V
j:
	X = base.I32_div_u_s(W, y)
	if u(D) < u(X) {
		goto k
	}
	if u(D) < u(X*3) {
		z = c
		goto l
	}
k:
	ak = 11
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(ak)
	G = c + 1
m:
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(f)
	o = 1
	q = G
a:
	d = q + o
	if 127 < u(D) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(e)
	r = 1
b:
	aA = *I(p.Add(a, v(u(l2))+1096))
	*I(p.Add(a, v(u(l2))+1096)) = aA + 1
	z = d + r
l:
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ae)
	aB = *I(p.Add(a, k[34]))
	aa = (aB + -1) & l0
	ab = 8
	aC = aa<<(uint(ab)%32) | i(u(aa&65280)>>(uint(ab)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(z)), 1, 2))) = h(aC)
	J = *I(p.Add(a, v(u(l2))+552))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 520, 4)))
	ac = z - J + 3
	*I(p.Add(a, v(u(J))+520)) = ac
	aE = *I(p.Add(a, v(u(l2))+560))
	ad = -16777217
	*I(p.Add(a, v(u(l2))+560)) = aE - aD&ad + ac&ad
c:
	return
e:
	return
o:
	if 16383 < u(F) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	am = l | 128
	*B(p.Add(a, v(u(c))+1)) = b(am)
	o = 2
	q = n
	goto a
f:
	al = 11
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(al)
	n = c + 1
	if 127 < u(U) {
		goto o
	}
	G = n
	goto m
g:
	V = 2097152
	goto h
i:
	W = 1048576
	goto j
p:
	if !(2097151 < u(E)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		an = t | 192
		*B(p.Add(a, v(u(c))+1)) = b(an)
		o = 3
		q = n
		goto a
	}
	if !(15 < u(x&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		ao = x | 224
		*B(p.Add(a, v(u(c))+1)) = b(ao)
		o = 4
		q = n
		goto a
	}
	if !(u(F) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
		ap = l & 251
		*B(p.Add(a, v(u(c))+1)) = b(ap)
		o = 2
		q = n
		goto a
	}
	if !(u(E) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(f)
		*B(p.Add(a, v(u(c))+2)) = b(l)
		aq = t & 253
		*B(p.Add(a, v(u(c))+1)) = b(aq)
		o = 3
		q = n
		goto a
	}
	Y = 255
	if x&Y == Y {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(f)
		*B(p.Add(a, v(u(c))+3)) = b(l)
		*B(p.Add(a, v(u(c))+2)) = b(t)
		ar = 254
		*B(p.Add(a, v(u(c))+1)) = b(ar)
		o = 4
		q = n
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(f)
	*B(p.Add(a, v(u(c))+4)) = b(l)
	*B(p.Add(a, v(u(c))+3)) = b(t)
	*B(p.Add(a, v(u(c))+2)) = b(x)
	as = 240
	*B(p.Add(a, v(u(c))+1)) = b(as)
	o = 5
	q = n
	goto a
n:
	if !(16383 < u(C)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		at = j | 128
		*B(p.Add(a, u(d))) = b(at)
		r = 2
		goto b
	}
	if !(2097151 < u(A)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(j)
		au = s | 192
		*B(p.Add(a, u(d))) = b(au)
		r = 3
		goto b
	}
	if !(15 < u(w&255)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(j)
		*B(p.Add(a, v(u(d))+1)) = b(s)
		av = w | 224
		*B(p.Add(a, u(d))) = b(av)
		r = 4
		goto b
	}
	if !(u(C) < 4294966272) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(e)
		aw = j & 251
		*B(p.Add(a, u(d))) = b(aw)
		r = 2
		goto b
	}
	if !(u(A) < 4294836224) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(e)
		*B(p.Add(a, v(u(d))+1)) = b(j)
		ax = s & 253
		*B(p.Add(a, u(d))) = b(ax)
		r = 3
		goto b
	}
	Z = 255
	if w&Z == Z {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(e)
		*B(p.Add(a, v(u(d))+2)) = b(j)
		*B(p.Add(a, v(u(d))+1)) = b(s)
		ay = 254
		*B(p.Add(a, u(d))) = b(ay)
		r = 4
		goto b
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(e)
	*B(p.Add(a, v(u(d))+3)) = b(j)
	*B(p.Add(a, v(u(d))+2)) = b(s)
	*B(p.Add(a, v(u(d))+1)) = b(w)
	az = 240
	*B(p.Add(a, u(d))) = b(az)
	r = 5
	goto b
}
func Fn55399(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, F, G, c, H, l, K, L, n, o, d, N, O, P, Q i
	var R, S, T, V, W, X, q, Y, r, s, Z, aa, ab, ac, t, e i
	var ad, w, ae, af, ag, ah, ai, aj, ak, al, am, an, x, ao, ap, y i
	var f, aq, ar, as, at, au, av, aw, ax, ay, z, A, g, az, C, aA i
	var aB, aC, D, aD, h, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ j
	_, _, _, _ = S, am, av, aM
	E = m.G0
	b = E - 64
	m.G0 = b
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if F != 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if G == 0 {
		goto f
	}
	c = l0 + 36
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 121
	*I(p.Add(a, v(u(b))+56)) = 509443
	aJ = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+32)) = aJ
	Fn52839(m, c, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	l = *I(p.Add(a, v(u(l0))+28))
	if l != 0 {
		goto i
	}
	K = *I(p.Add(a, v(u(l0))+68))
	aK = Fn57690(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	o = n + 1
	*I(p.Add(a, v(u(l0))+76)) = o
	d = *I(p.Add(a, v(u(l0))+72))
	if u(o) < u(d) {
		goto j
	}
	if d == 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+76)) = n
	*I(p.Add(a, v(u(l0))+72)) = d + -1
	f = 10
b:
	aq = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), u(aq))
	ar = base.AtomicLoad32_8u(m, l0, i(64))
	if ar != 1 {
		goto l
	}
	as = 0
	base.AtomicStore32_8(m, l0, i(64), as)
	at = *I(p.Add(a, v(u(l0))+40))
	Fn57688(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = aw + 1
l:
	ax = *I(p.Add(a, v(u(l0))+68))
	Fn57688(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	h = f
c:
	m.G0 = b + 64
	return h
m:
	Fn58989(m, 1083143, 509443, 184)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn58989(m, 1083979, 509443, 154)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1083143, 509443, 151)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1083143, 509443, 129)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1076270, 509443, 76)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
p:
	z = *I(p.Add(a, v(u(l0))+28))
	if z != 0 {
		goto q
	}
	h = 10
	goto c
r:
	*I(p.Add(a, v(u(b))+52)) = 182
	*I(p.Add(a, v(u(b))+48)) = 509443
	aP = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = aP
	Fn52839(m, c, b+8)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+72))
	if y == 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+72)) = y + -1
	f = x
	goto b
a:
	return 0
i:
	t = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>7)&33554428)), 0, 4)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(ad+e&511<<3)), 0, 8)))
	*I(p.Add(a, v(u(l0))+28)) = l + -1
	w = e + 1
	*I(p.Add(a, v(u(l0))+24)) = w
	*J(p.Add(a, v(u(b))+48)) = aO
	if u(w) < 1024 {
		goto s
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, ae)
	a = m.M
	af = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = af + 4
	ag = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = ag + -512
s:
	ah = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), u(ah))
	ai = base.AtomicLoad32_8u(m, l0, i(64))
	if ai != 1 {
		goto t
	}
	aj = 0
	base.AtomicStore32_8(m, l0, i(64), aj)
	ak = *I(p.Add(a, v(u(l0))+40))
	Fn57688(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = an + 1
t:
	x = Fn55355(m, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if x == 10 {
		goto g
	}
	goto r
j:
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(36), 4))), u(N))
	O = base.AtomicLoad32_8u(m, l0, i(64))
	if O != 1 {
		goto u
	}
	P = 0
	base.AtomicStore32_8(m, l0, i(64), P)
	Q = *I(p.Add(a, v(u(l0))+40))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[35])) = T + 1
u:
	V = *I(p.Add(a, v(u(l0))+68))
	Fn57679(m, V, aK)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(l0)))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, X, i(0), 4)))))
	if q == 10 {
		goto v
	}
	*I(p.Add(a, v(u(b))+52)) = 149
	*I(p.Add(a, v(u(b))+48)) = 509443
	aL = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = aL
	Fn52839(m, c, b+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+72))
	if r == 0 {
		goto o
	}
	*I(p.Add(a, v(u(l0))+72)) = r + -1
	s = *I(p.Add(a, v(u(l0))+76))
	if s == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l0))+76)) = s + -1
	f = q
	goto b
v:
	Z = *I(p.Add(a, v(u(l0))+68))
	aM = Fn57690(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+44)) = 166
	*I(p.Add(a, v(u(b))+40)) = 509443
	aN = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = aN
	Fn52839(m, c, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = ac + -1
	goto h
d:
	h = D
	goto c
q:
	A = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, v(u(l0))+24))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(g)>>7)&33554428)), 0, 4)))
	aQ = *J(p.Add(a, base.MemoryEA(m, v(u(az+g&511<<3)), 0, 8)))
	*I(p.Add(a, v(u(l0))+28)) = z + -1
	C = g + 1
	*I(p.Add(a, v(u(l0))+24)) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = aQ
	if u(C) < 1024 {
		goto w
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, aA)
	a = m.M
	aB = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = aB + 4
	aC = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(l0))+24)) = aC + -512
w:
	D = Fn55355(m, b+56)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if D == 10 {
		goto p
	}
	goto d
	goto d
}
func Fn55492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, r, c, C, e, D, f, E, F, G, g, H, s, K, t i
	var L, N, O, P, Q, R, T, U, V, W, X, Y, Z, aa, ab, ac i
	var ad, h, ae, k, af, ag, ah, l, ai, w, aj, x, ak, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, d, ax, y, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, n, aT, o, aU, aV, aW, q, aX, z, aY, A, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, bl, bm, bn, bo, bp j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, H, L, O, Q, U, ab, af, ai, ak, am, ao, ar, ay, aA, aC
	_, _, _, _, _, _, _, _, _, _, _ = aE, aG, aQ, aU, aX, aZ, a1, a3, a6, bc, bh
	B = m.G0
	b = B - 176
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn55486(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 100 < c {
		goto k
	}
	switch c {
	case 0:
		goto b
	case 1:
		goto l
	default:
	}
	switch c + -10 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
m:
	d = Fn52838(m, b, 1, 11976)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = 1233
	*I(p.Add(a, v(u(d))+152)) = 513028
	*I(p.Add(a, u(d))) = 11200404
	y = d + 4
	ay = Fn9639(m, y, 1543790, 49)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto j
	}
	aA = Fn8117(m, y, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto j
	}
	aE = Fn59017(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 176
	return
n:
	bh = Fn59015(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
h:
	if r == 10 {
		goto b
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if aL < 0 {
		goto o
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = aM
	bn = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = bn
p:
	aQ = Fn7953(m, b+160, 11162673, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	Fn55445(m, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	n = Fn52838(m, b, 3, 11976)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 11150376
	o = n + 4
	aU = Fn9639(m, o, 1522576, 47)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	aW = *I(p.Add(a, u(l1)))
	q = i(*S(p.Add(a, v(u(l1))+11)))
	aX = base.B2i32(q < 0)
	if q < 0 {
		goto q
	}
	z = l1
r:
	aY = *I(p.Add(a, v(u(l1))+4))
	if q < 0 {
		goto s
	}
	A = q
t:
	aZ = Fn9639(m, o, z, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	a1 = Fn9639(m, o, 1543645, 8)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	a3 = Fn8117(m, o, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	bc = Fn59015(m, n)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < be {
		goto b
	}
	bf = *I(p.Add(a, v(u(b))+160))
	bg = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
	goto b
u:
	aG = Fn59015(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < aI {
		goto h
	}
	aJ = *I(p.Add(a, v(u(b))+160))
	aK = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, aJ, aK&2147483647)
	a = m.M
	goto h
l:
	if r == 1 {
		goto b
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if W < 0 {
		goto v
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = X
	bk = *J(p.Add(a, u(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = bk
w:
	ab = Fn7953(m, b+160, 11162673, 12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	Fn55487(m, l1, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	h = Fn52838(m, b, 3, 11976)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	k = h + 4
	af = Fn9639(m, k, 1523052, 45)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto f
	}
	ah = *I(p.Add(a, u(l1)))
	l = i(*S(p.Add(a, v(u(l1))+11)))
	ai = base.B2i32(l < 0)
	if l < 0 {
		goto x
	}
	w = l1
y:
	aj = *I(p.Add(a, v(u(l1))+4))
	if l < 0 {
		goto z
	}
	x = l
A:
	ak = Fn9639(m, k, w, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto f
	}
	am = Fn9639(m, k, 1543645, 8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto f
	}
	ao = Fn8117(m, k, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	goto u
i:
	e = Fn52838(m, b, 3, 11976)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	f = e + 4
	E = Fn9639(m, f, 1522760, 49)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	H = base.B2i32(g < 0)
	if g < 0 {
		goto B
	}
	s = l1
C:
	K = *I(p.Add(a, v(u(l1))+4))
	if g < 0 {
		goto D
	}
	t = g
E:
	L = Fn9639(m, f, s, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	O = Fn9639(m, f, 1543645, 8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto g
	}
	Q = Fn8117(m, f, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto g
	}
	goto n
k:
	if c == 110 {
		goto i
	}
	if c != 101 {
		goto m
	}
	goto i
a:
	return
g:
	T = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	U = Fn59015(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	{
		m.ExcTag = u(T)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
B:
	s = G
	goto C
D:
	t = K
	goto E
v:
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+160, Y, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto w
d:
	at = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < au {
		goto F
	}
	av = *I(p.Add(a, v(u(b))+160))
	aw = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, av, aw&2147483647)
	a = m.M
F:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
f:
	aq = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = Fn59015(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto d
x:
	w = ah
	goto y
z:
	x = aj
	goto A
j:
	m.ExcPending = 0
	m.G0 = b
	aC = Fn59017(m, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+4))
	Fn7948(m, b+160, aN, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto p
c:
	a8 = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	if -1 < a9 {
		goto G
	}
	ba = *I(p.Add(a, v(u(b))+160))
	bb = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
G:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
e:
	a5 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a6 = Fn59015(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto c
q:
	z = aW
	goto r
s:
	A = aY
	goto t
}
func Fn56415(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, d, T, V, C, W, X, h, Y, D, Z, aa, ab, c, ac, ad i
	var ae, e, af, ag, ah, ai, aj, ak, l, al, am, an, ao, n, E, ap i
	var o, q, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, F, G, r i
	var H, s, K, aR, L, t, N, w, O, aS, aT, aU, aV, aW, aX, aY i
	var aZ, a0, g, a1, a2, P, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd i
	var be, bf, x, bg, bh, y, bi, f, z, Q, A, R, bj, bk, bl, bm j
	var bn, bo j
	_, _, _, _, _, _, _, _ = aK, aL, aU, aV, ba, bc, bi, bj
	S = m.G0
	d = S - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0
	T = Fn8053(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	W = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	X = m.G1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(X+376)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 68, 4)))
	D = Y + W<<2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if Z == C {
		goto j
	}
	*I(p.Add(a, u(D))) = C
	aa = i(*B(p.Add(a, v(u(h))+38)))
	ab = aa | 1
	*B(p.Add(a, v(u(h))+38)) = b(ab)
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = ac
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18515072, 4)))
	*I(p.Add(a, v(u(d))+16)) = ad
	Fn53263(m, d+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = c + 32828
	Fn8039(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32948, 1))))
	if ag != 0 {
		goto c
	}
k:
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16424), 4)))))
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16428), 4)))))
	if u(ah) < u(ai) {
		goto d
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16424), 4)))))
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16428), 4)))))
	l = *I(p.Add(a, v(u(c))+v(k[36])))
	al = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32820), 4)))))
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32824), 4)))))
	if u(al) < u(am) {
		goto d
	}
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32820), 4)))))
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32824), 4)))))
	n = *I(p.Add(a, v(u(c))+v(k[37])))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32964, 4)))
	Fn8040(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = an - ao
	q = aj - ak
	if u(q) < u(l) {
		goto e
	}
	if u(o) < u(n) {
		goto e
	}
	be = Fn7923(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(ar)
	*I(p.Add(a, v(u(d))+24)) = e
	Fn8039(m, e)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bf = Fn7923(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = bf + 100000000
l:
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16424), 4)))))
	av = *I(p.Add(a, v(u(c))+v(k[36])))
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16428), 4)))))
	if u(au) < u(av+aw) {
		goto b
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32820), 4)))))
	ay = *I(p.Add(a, v(u(c))+v(k[37])))
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32824), 4)))))
	if u(ax) < u(ay+az) {
		goto b
	}
	bg = Fn7923(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x <= bg {
		goto m
	}
	bh = Fn7923(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	y = x - bh
	if y < 1 {
		goto n
	}
	bi = Fn7923(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	f = Fn7920(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if base.B2i32(f == 0) == 0 {
		goto o
	}
	A = 0
f:
	R = A + y
p:
	Fn8008(m, c+32852, d+24, R)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bj = Fn7923(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	bk = Fn7923(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if bk < x {
		goto l
	}
m:
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16424), 4)))))
	aI = *I(p.Add(a, v(u(c))+v(k[36])))
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16428), 4)))))
	if u(aH) < u(aI+aJ) {
		goto b
	}
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32820), 4)))))
	aL = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32824), 4)))))
b:
	aM = i(*B(p.Add(a, v(u(d))+28)))
	if aM != 1 {
		goto q
	}
	aN = *I(p.Add(a, v(u(d))+24))
	Fn8040(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
q:
	bl = Fn7923(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aQ + 1
	bm = base.I64_div_s(bl-be, j(1000))
	bn = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+24)) = bm + bn
g:
	Fn8039(m, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = i(*B(p.Add(a, v(u(c))+v(k[38]))))
	if aZ == 0 {
		goto k
	}
c:
	Fn8040(m, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = 10
h:
	Fn8039(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = i(*B(p.Add(a, v(u(c))+v(k[38]))))
	if a2 != 0 {
		goto r
	}
	if g == 10 {
		goto s
	}
	P = g
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32952, 4))) = P
r:
	Fn8040(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, k[39]))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 92, 4)))
	m.T0[a5].(func(*base.Module))(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(d))+16))
	if a7 == 0 {
		goto u
	}
	Fn61459(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	bc = Fn56416(m, d+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto i
	}
	m.G0 = d + 32
	return 0
a:
	a9 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ba = Fn56416(m, d+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto i
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
i:
	return 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32952, 4))) = 11
	goto c
e:
	F = 0
	G = n - o
	if u(n) < u(G) {
		goto v
	}
	r = G
w:
	H = 128
	if u(r) < u(H) {
		goto x
	}
	s = H
y:
	K = Fn56418(m, c, F, s)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if K != 10 {
		g = K
		goto h
	}
	L = l - q
	if u(l) < u(L) {
		goto z
	}
	t = L
A:
	N = 128
	if u(t) < u(N) {
		goto B
	}
	w = N
C:
	O = Fn56418(m, c, 1, w)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if O != 10 {
		g = O
		goto h
	}
	Fn8039(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(16424), 4))), base.Ui32(w)))
	aV = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(32820), 4))), base.Ui32(s)))
	Fn8040(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if base.B2i32(u(q) < u(E))|base.B2i32(u(o) < u(E)) == 0 {
		goto g
	}
	Fn8006(m, c+32900)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
o:
	if f < 1 {
		goto D
	}
	if 9223372036854775 < v(f) {
		z = 9223372036854775807
		goto E
	}
F:
	z = f * 1000
E:
	Q = 9223372036854775807
	if y^Q < z {
		R = Q
		goto p
	}
	A = z
	goto f
D:
	if 18437520701672696841 <= v(f) {
		goto F
	}
	A = j(-9223372036854775807 - 1)
	goto f
v:
	r = F
	goto w
x:
	s = r
	goto y
z:
	t = 0
	goto A
B:
	w = t
	goto C
s:
	P = 11
	goto t
}
func Fn57546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, e, aB, aC, K, L, aD, N, aE, O, P, Q, R, S, k, s i
	var T, t, l, U, V, W, f, g, aF, aG, X, aH, h, c, d, j i
	var n, Y, Z, b, aI, aJ, aa, w, aK, aL, o, x, y, aM, aN, z i
	var ab, ac, aO, ad, ae, af, ag, ah, ai, aP, aQ, aR, aj, ak, A, aS i
	var aT, al, aU, q, aV, aW, aX, aY, aZ, am, an, a0, C, a1, ao, ap i
	var a2, aq, ar, D, as, a3, at, a4, au, E, av, a5, a6, aw, ax, ay i
	var az, aA, F, G, r, a7, a8, a9 i
	if l2 != 0 {
		goto f
	}
	J = 1
	e = 0
	aB = Fn59044(m, 11178876, e, J, e, e, e, e, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	K = 1
	h = l0
	c = aB
	d = J
	j = K
	n = K
c:
	Y = 11178876
	Z = 0
	b = Fn59045(m, Y, Y, Z, Z, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	*I(p.Add(a, v(u(b))+36)) = aJ&-8380417 | j<<13&8380416
	aa = 65535
	w = j & aa
	if w == n&aa {
		goto g
	}
	if u(d) < u(w+2) {
		goto h
	}
	aK = *I(p.Add(a, v(u(b))+32))
	*I(p.Add(a, v(u(b))+32)) = aK&-65473 | 64
g:
	if l2 != 0 {
		goto i
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	F = aL
	G = h
d:
	*I(p.Add(a, v(u(b))+44)) = F | 1048576
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	r = G
b:
	return r
j:
	Fn58989(m, 295183, 513326, 491)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 295250, 513326, 490)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 298064, 513326, 467)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = l0 + 4
	if u(l1) < u(L) {
		r = 0
		goto b
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	N = aD << 8
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	O = N | aE
	P = 0
	Q = base.I32_extend16_s(N)
	if Q <= -1 {
		goto l
	}
	k = O
	s = l0 + 2
	T = 0
m:
	t = s + 2
	l = k & 65535
	if u(l1) < u(t+l<<1) {
		r = P
		goto b
	}
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	V = 8
	W = U<<(uint(V)%32) | i(u(U)>>(uint(V)%32))
	f = 0
	g = Fn59044(m, 11178876, f, l, f, f, 1, f, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if -1 < Q {
		h = t
		c = g
		d = l
		j = W
		n = k
		goto c
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	if aG&32768 != 0 {
		goto n
	}
	X = 3
o:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	*I(p.Add(a, v(u(g))+52)) = (X+T)<<20&1072693248 | aH&-1072693249
	h = t
	c = g
	d = l
	j = W
	n = k
	goto c
a:
	return 0
l:
	if u(l1) < u(l0+6) {
		r = P
		goto b
	}
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2, 2))))
	S = 8
	k = R<<(uint(S)%32) | i(u(R)>>(uint(S)%32))
	s = L
	T = O
	goto m
n:
	X = 2
	goto o
i:
	if d == 0 {
		A = h
		goto p
	}
	o = h
	x = 0
q:
	y = 1
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+y)), 0, 1))))
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ab = 1023
	*I(p.Add(a, v(u(c))+52)) = (z+y)&ab | z&-1024
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	*I(p.Add(a, v(u(c))+56)) = (ac+1024)&1047552 | ac&-1047553
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	ad = z & ab
	ae = aN << 8
	af = aM | ae
	if (af+y)&32766 != 0 {
		goto r
	}
	ag = 4
s:
	if -1 < base.I32_extend16_s(ae) {
		goto t
	}
	ah = 256
u:
	ai = 255
	Fn59047(m, aO+ad*24, ad, ag, ah, af&32767, 1, -1, ai, ai)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, v(u(c))+64))
	Fn59038(m, b, c, aQ+x, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aj = o + 2
	ak = x + 24
	if d*24 != ak {
		o = aj
		x = ak
		goto q
	}
	A = aj
p:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Fn53914(m, c, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	al = 65535
	if j&al == n&al {
		goto v
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	q = aU + w*12
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aW = i(*H(p.Add(a, base.MemoryEA(m, v(u(aV)), 9, 2))))
	if aW<<8 != 1536 {
		goto k
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	aY = i(*H(p.Add(a, base.MemoryEA(m, v(u(aX)), 9, 2))))
	if aY<<8 != 1792 {
		goto j
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	am = 24
	an = aZ + d*am
	*I(p.Add(a, v(u(q))+12)) = an + 48
	*I(p.Add(a, u(q))) = an + am
v:
	a0 = i(*B(p.Add(a, v(u(b))+32)))
	if a0&64 == 0 {
		goto e
	}
	C = *I(p.Add(a, v(u(b))+20))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 144, 1))))
	if a1 != 0 {
		goto w
	}
	ao = *I(p.Add(a, v(u(C))+52))
	ap = 1023
	if u(i(u(ao)>>10)&ap) <= u(i(u(ao)>>20)&ap) {
		goto e
	}
w:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	aq = a2 | 33554432
	*I(p.Add(a, v(u(b))+44)) = aq
	ar = *I(p.Add(a, v(u(C))+52))
	D = 1023
	as = 10
	a3 = *I(p.Add(a, v(u(b))+40))
	at = i(u(ar)>>20)&D - i(u(ar)>>(uint(as)%32))&D + i(u(a3)>>(uint(as)%32))&D
	if at != 0 {
		goto x
	}
	az = 0
y:
	F = az | aq&-1047553
	G = A
	goto d
r:
	ag = 3
	goto s
t:
	ah = 0
	goto u
e:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	F = aA<<10&1047552 | aA&-34601985
	G = A
	goto d
x:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	au = 0
	E = a4
	av = at
z:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	aw = -1
	ax = i(u(a6^aw)>>8)&1 + au
	ay = av + aw
	if ay != 0 {
		au = ax
		E = E + 12
		av = ay
		goto z
	}
	az = ax << 10 & 1047552
	goto y
}
func Fn58540(m *base.Module) int32 {
	a := m.M
	var g, ae, c, x, y, af, ag, z, ah, A, C, ai, aj, ak, D, E i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, F, G, q, e, aw i
	var s, ax, K, L, N, ay, O, az, aA, aB, aC, P, Q, aD, aE, aF i
	var aG, r, aH, d, t, l, R, S, aI, aJ, aK, T, W, aL, aM, aN i
	var X, aO, aP, Y, aQ, aR, aS, aT, aU, aV, Z, aa, aW, aX, aY, aZ i
	var a0, a1, ab, a2, a3, a4, ac, a5, a6, a7, a8, o, a9, ba i
	var n, ad, bb, w, bc, bd, f, be, bf j
	_, _, _, _, _, _, _, _, _, _, _ = af, ai, at, aA, aE, aI, aL, aX, a3, a7, a9
	g = 0
	n = 0
	ae = m.G0
	c = ae - 1600
	m.G0 = c
	x = c + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = g
	y = c + 332
	*I(p.Add(a, u(x))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 852, 4))) = g
	*J(p.Add(a, v(u(c))+844)) = n
	*I(p.Add(a, v(u(c))+316)) = y
	af = 324
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(324), 4)))))
	z = 1
	ah = ag + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(324), 4))), u(ah))
	A = c + 864
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 4))) = g
	C = c + 876
	*I(p.Add(a, u(A))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 856, 8))) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1396, 4))) = g
	*J(p.Add(a, v(u(c))+1388)) = n
	*I(p.Add(a, v(u(c))+860)) = C
	ai = 868
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(868), 4)))))
	ak = aj + z
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(868), 4))), u(ak))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1404, 4))) = g
	*B(p.Add(a, v(u(c))+1402)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1416, 4))) = g
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18516408, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18516412, 4)))
	if D != E {
		goto h
	}
	o = 10
b:
	a9 = Fn53157(m, c+312)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto d
	}
	m.G0 = c + 1600
	return o
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = i(*B(p.Add(a, k[40])))
	if al != 1 {
		goto i
	}
	Fn58989(m, 427958, 504676, 924)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto e
f:
	o = 11
	goto b
a:
	a6 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = Fn53157(m, c+312)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto d
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
d:
	return 0
i:
	an = 0
	ao = *I(p.Add(a, k[41]))
	if ao == an {
		goto j
	}
	Fn58989(m, 20933, 504676, 925)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto e
j:
	aq = i(*B(p.Add(a, k[42])))
	if aq != 1 {
		F = D
		G = E
		goto k
	}
	ar = Fn57675(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto l
	}
	at = 0
	au = *I(p.Add(a, k[43]))
	av = *I(p.Add(a, k[44]))
	F = av
	G = au
k:
	q = F
m:
	if q == G {
		goto n
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aw = i(*B(p.Add(a, k[42])))
	if aw != 1 {
		goto c
	}
	s = Fn53374(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 112, 4)))
	if K&8192 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(s))+112)) = K | 8192
	L = 0
	N = Fn53471(m, e, 1, L, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if N == 10 {
		goto c
	}
	O = Fn53384(m, c+1448, 1, 12900, s+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 11150416
	aA = Fn59015(m, O)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if 50799999 < u(e+50800016) {
		P = e
		goto o
	}
	aC = base.I32_rem_u_s(-17-e, i(127))
	P = aC + 1
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1448, 4))) = P
	Q = Fn53425(m, c+160, 1, 12916, c+1448)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = 11150416
	aE = Fn59015(m, Q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = N
	goto b
l:
	ac = 0
	Fn52178(m, 3185, ac, ac)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto f
n:
	ab = 10
	a2 = i(*B(p.Add(a, k[42])))
	if a2 != 1 {
		o = ab
		goto b
	}
	a3 = Fn58510(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	o = ab
	goto b
c:
	aG = i(*B(p.Add(a, k[40])))
	if aG != 0 {
		goto g
	}
	r = *I(p.Add(a, k[45]))
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(64), 8)))))
	if -1 < ad {
		w = ad
		goto p
	}
	bb = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(72), 8)))))
	w = bb
p:
	bc = base.I64_div_u_s(w, j(496))
	bd = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, r, i(2752), 8)))))
	if v(w+bc<<4+12) <= v(bd) {
		goto g
	}
	Fn57126(m, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	d = c + 312
	t = 1
	l = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	R = c + 864
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(t)
	*I(p.Add(a, v(u(d))+1084)) = l
	*J(p.Add(a, v(u(d))+1076)) = f
	S = c + 876
	*I(p.Add(a, v(u(d))+548)) = S
	*I(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 4))) = l
	*I(p.Add(a, u(R))) = S
	aI = 556
	aJ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aK = aJ + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aK))
	*J(p.Add(a, u(d))) = f
	T = c + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = l
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = l
	W = c + 332
	*I(p.Add(a, v(u(d))+4)) = W
	*I(p.Add(a, u(T))) = W
	aL = 12
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aN = aM + t
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aN))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(l)
	*B(p.Add(a, v(u(d))+1090)) = b(l)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	X = Fn53375(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1452, 4))) = 948
	*I(p.Add(a, v(u(c))+1448)) = 504676
	be = *J(p.Add(a, v(u(c))+1448))
	*J(p.Add(a, u(c))) = be
	Fn58611(m, X, 0, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Y = Fn53755(m, c+312, 8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 128
	aR = *I(p.Add(a, k[34]))
	aS = base.I32_div_u_s(i(16777216), aR)
	aT = Fn53285(m, e, aS, c+312)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto q
	}
	if 50799999 < u(e+50800016) {
		Z = e
		goto r
	}
	aV = base.I32_rem_u_s(-17-e, i(127))
	Z = aV + 1
r:
	*I(p.Add(a, v(u(c))+1448)) = Z
	aa = Fn53425(m, c+8, 1, 12918, c+1448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = 11150416
	aX = Fn59015(m, aa)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn57561(m, c+312)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto f
q:
	Fn58829(m, e, c+312)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn57561(m, c+312)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	q = q + 4
	goto m
}
func Fn60231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ah, f, ai, N, y, k, z, aj, O, P, Q, R, ak, A, l i
	var C, D, al, S, o, am, an, q, U, ao, ap, E, aq, ar, as, V i
	var at, F, au, W, c, r, d, av, G, aw, e, g, s, ax, X, t i
	var w, ay, az, aA, aB, J, aC, aD, K, Y, Z, aE, aa, ab, aF, ac i
	var ad, ae, af, aG, ag, aH, aI, aJ, aK, L, aL, aM, aN, n i
	var aO, aP j
	_, _, _ = ar, aH, aL
	x = 0
	ah = m.G0
	f = ah - 32
	m.G0 = f
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if x < ai {
		n = x
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if N != 0 {
		F = N
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if k == 0 {
		n = x
		goto b
	}
	z = 0
	if z < k {
		goto o
	}
	aj = *I(p.Add(a, u(l0)))
	A = z
	l = 0
	C = k + -2
	D = aj
g:
	Fn60649(m, y, C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	S = i(*H(p.Add(a, v(u(l0))+28)))
	o = l & 65535
	if o != 0 {
		goto h
	}
	if S&1 == 0 {
		goto h
	}
	am = 2
	*H(p.Add(a, v(u(l0))+28)) = h(am)
d:
	E = D + A<<1
	if 131071 < u(l) {
		goto p
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 30, 2))) = h(aq)
	ar = Fn60342(m, l0+24, f+30, 0, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = E + 2
f:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if -1 < au {
		goto q
	}
	W = l0 + 24
	c = F
i:
	r = c + 2
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	if u(d) < 64 {
		e = r
		g = d
		goto r
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if av == 0 {
		goto s
	}
	if u(d) < 16448 {
		G = r
		goto j
	}
	if 32703 < u(d) {
		goto t
	}
	G = c + 4
j:
	aw = 0
	*B(p.Add(a, v(u(l0))+20)) = b(aw)
	e = G
	g = d & 63
r:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	if s < 1 {
		goto u
	}
	ax = *I(p.Add(a, v(u(l0))+32))
	X = i(*T(p.Add(a, v(u(l0))+28)))
	if X < 0 {
		goto v
	}
	t = X >> 5
w:
	if s != t {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = -1
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	n = 1
b:
	m.G0 = f + 32
	return n
o:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+k<<2+-4)), 0, 4)))
	Q = *I(p.Add(a, u(l0)))
	if k == 1 {
		A = z
		l = P
		C = -1
		D = Q
		goto g
	}
	R = k + -2
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(O+R<<2)), 0, 4)))
	A = ak
	l = P
	C = R
	D = Q
	goto g
a:
	return 0
h:
	an = *I(p.Add(a, v(u(l0))+32))
	q = base.I32_extend16_s(S)
	if q < 0 {
		goto y
	}
	U = q >> 5
z:
	if u(U) <= u(o) {
		goto d
	}
	if 1023 < u(o) {
		goto A
	}
	ao = q&31 | l<<5
	*H(p.Add(a, v(u(l0))+28)) = h(ao)
	goto d
y:
	U = an
	goto z
A:
	*I(p.Add(a, v(u(l0))+32)) = o
	ap = q | 65504
	*H(p.Add(a, v(u(l0))+28)) = h(ap)
	goto d
p:
	V = Fn60232(m, l0, E, i(u(l)>>16), l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	F = V
	goto f
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = -1
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto c
k:
	aL = Fn60342(m, W, e, 0, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = e
	c = e + L<<1
	goto i
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = -1
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto c
l:
	aK = 1
	*B(p.Add(a, v(u(l0))+20)) = b(aK)
	*I(p.Add(a, v(u(l0))+4)) = c
	n = Y
	goto b
D:
	ag = g + -47
	if t+ag <= s {
		L = ag
		goto k
	}
	aH = Fn60342(m, W, e, 0, s-t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto E
	}
	goto C
m:
	if g == 0 {
		goto F
	}
	ac = e
	ad = g
G:
	ae = 1
	af = Fn60232(m, l0, ac, ad+ae, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if af != 0 {
		c = af
		goto i
	}
	n = ae
	goto b
x:
	if 48 <= u(g) {
		goto D
	}
	goto m
u:
	if u(g) < 48 {
		goto m
	}
	L = g + -47
	goto k
s:
	if -1 < base.I32_extend16_s(d) {
		goto H
	}
	w = d & 32767
	if u(w) < 16384 {
		J = w
		goto n
	}
	if w == 32767 {
		goto I
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	J = w<<16 | ay + -1073741824
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = J
J:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto c
t:
	G = c + 6
	goto j
v:
	t = ax
	goto w
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = K
	Y = 1
	Z = *I(p.Add(a, v(u(l0))+88))
	if Z < Y {
		goto l
	}
	aE = *I(p.Add(a, v(u(l0))+32))
	aa = i(*T(p.Add(a, v(u(l0))+28)))
	if aa < 0 {
		goto K
	}
	ab = aa >> 5
L:
	if ab != Z {
		goto l
	}
	goto J
M:
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	K = aC<<16 | aD
	goto e
I:
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 2))))
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
	J = aA<<16 | aB
	goto n
H:
	if !(16447 < u(d)) {
		K = i(u(d)>>6) + -1
		goto e
	}
	if 32703 < u(d) {
		goto M
	}
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 2))))
	K = d<<10&33488896 | az + -16842752
	goto e
K:
	ab = aE
	goto L
F:
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	ac = e + 2
	ad = aF
	goto G
E:
	aJ = i(m.ExcTag)
	aO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4))) = e
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(aO)
		m.ExcPending = 1
	}
	goto a
B:
	aN = i(m.ExcTag)
	aP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = e
	{
		m.ExcTag = u(aN)
		m.ExcVals[0] = v(aP)
		m.ExcPending = 1
	}
	goto a
}
func Fn60790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, b, q, V, f, W, X, d, r, g, E, a2, Y, a3, a4, Z i
	var e, l, aa, F, ab, h, ac, a5, a6, a7, a8, ad, a9, ae, y, ba i
	var bb, bc, bd, be, af, bf, bg, bh, s, t, ag, bi, ah, bj, bk, bl i
	var ai, bm, aj, G, bn, bo, bp, w, ak, bq, al, am, an, K, L, ao i
	var ap, N, aq, ar, as, at, au, av, aw, br, c, k, z, ax, bs, bt i
	var bu, bv, bw, bx, by, bz, ay, bA, bB, n, o, bC, bD, az, aA, O i
	var P, aB, aC, Q, aD, aE, aF, aG, aH, aI, aJ, bE, aK, x, A, bF i
	var aL, bG, aM, bH, C, R i
	var aN, aO, aP, bI, bJ, D, S, bK, aQ, aR, bL, T, aS, aT, aU, aV j
	var aW, aX, aY, aZ, bM, a0 j
	a1 = m.G0
	b = a1 - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 124, 4)))
	if V != 0 {
		goto l
	}
	x = 0
	A = l3
d:
	bF = m.G1
	aL = bF + 496
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4))) = 120
	if A != 2 {
		goto e
	}
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if bG != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = x
	if x == 0 {
		goto f
	}
	aM = x
m:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 4, 4)))
	C = bH
g:
	*I(p.Add(a, v(u(l0))+4)) = C
	R = C
h:
	m.G0 = b + 16
	return R
f:
	C = 0
	goto g
l:
	aN = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aN
	*J(p.Add(a, u(b))) = 4
	f = l1 + 20
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if W == 0 {
		al = V
		T = aN
		goto n
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = X
	r = l2
o:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 2))))
	E = r + g
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 21, 1))))
	if a2 != 0 {
		goto p
	}
	e = r
	l = E
q:
	aa = i(*B(p.Add(a, v(u(d))+20)))
	if aa == 1 {
		goto r
	}
	if aa == 15 {
		goto s
	}
	if u(l) <= u(e) {
		w = l
		goto b
	}
	bI = *J(p.Add(a, v(u(b))+8))
	bJ = *J(p.Add(a, u(b)))
	F = e
	D = bI
	S = bJ
t:
	bK = j(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	aQ = S + 3
	*J(p.Add(a, u(b))) = aQ
	aR = bK*(S+D&63) + D<<8 ^ D
	*J(p.Add(a, v(u(b))+8)) = aR
	ab = F + 1
	if ab != l {
		F = ab
		D = aR
		S = aQ
		goto t
	}
	w = l
b:
	ak = d + 28
	if u(ak) < u(X+W*28) {
		d = ak
		r = w
		goto o
	}
	bq = *I(p.Add(a, v(u(q))+124))
	bL = *J(p.Add(a, v(u(b))+8))
	al = bq
	T = bL
n:
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 128, 4))))
	aT = -1
	aU = (aS + aT) & T
	if v(aU) < v(base.I64_extend_i32_u(al)) {
		goto u
	}
	aV = (j(v(aS)>>1) + aT) & T
v:
	am = base.I32_wrap_i64(aV)
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	if K+-1 < 1 {
		av = am
		aw = an
		goto w
	}
	L = am
	ao = an
	ap = K
	N = K*12 + f + -4
x:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ar = base.I32_div_u_s(L, aq)
	as = L - ar*aq
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ar<<2)), 0, 4)))
	au = ap + -1
	if 1 < u(au) {
		L = as
		ao = at
		ap = au
		N = N + -12
		goto x
	}
	av = as
	aw = at
w:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	c = aw + br*av
	k = 0
	z = l3
	ax = 0
y:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	bt = Fn60791(m, l1, bs, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		n = k
		o = z
		goto c
	}
	switch z {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		n = k
		o = z
	}
c:
	if ax&1 != 0 {
		goto D
	}
	bC = *I(p.Add(a, v(u(c))+4))
	aW = Fn60792(m, l1, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aX = j(*U(p.Add(a, v(u(q))+128)))
	aY = -1
	aZ = aW & (aX + aY)
	bM = j(*U(p.Add(a, v(u(q))+124)))
	if v(aZ) < v(bM) {
		goto E
	}
	a0 = aW & (j(v(aX)>>1) + aY)
F:
	az = base.I32_wrap_i64(a0)
	aA = *I(p.Add(a, u(f)))
	O = *I(p.Add(a, v(u(f))+64))
	if O+-1 < 1 {
		aI = az
		aJ = aA
		goto G
	}
	P = az
	aB = aA
	aC = O
	Q = O*12 + f + -4
H:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aE = base.I32_div_u_s(P, aD)
	aF = P - aE*aD
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aB+aE<<2)), 0, 4)))
	aH = aC + -1
	if 1 < u(aH) {
		P = aF
		aB = aG
		aC = aH
		Q = Q + -12
		goto H
	}
	aI = aF
	aJ = aG
G:
	bE = *I(p.Add(a, v(u(f))+72))
	if aJ+bE*aI != c {
		x = n
		A = o
		goto d
	}
D:
	aK = *I(p.Add(a, u(c)))
	if aK != 0 {
		c = aK
		k = n
		z = o
		ax = 1
		goto y
	}
	x = n
	A = o
	goto d
p:
	Y = E + 1
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if a3 == 0 {
		goto I
	}
	aO = *J(p.Add(a, v(u(b))+8))
	aP = 1
	*J(p.Add(a, v(u(b))+8)) = aO<<(uint(aP)%64) | aP ^ aO
	a4 = i(*B(p.Add(a, v(u(d))+20)))
	if a4 == 15 {
		goto J
	}
	Z = Y
K:
	w = Z
	goto b
I:
	e = r + 1
	l = Y
	goto q
J:
	Z = E + 3
	goto K
s:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	t = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 88, 4)))
	if u(ag) < 2 {
		G = s
		goto i
	}
	bi = i(*B(p.Add(a, v(u(d))+14)))
	if bi&4 == 0 {
		G = s
		goto i
	}
	ah = e + 2
	bj = base.I32_div_u_s(g, ag)
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	ai = m.T0[bl].(func(*base.Module, i, i, i, i) i)(m, t, ah, ah+s, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if u(ai) < u(s) {
		goto L
	}
	aj = s
M:
	G = aj
i:
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 40, 4)))
	m.T0[bo].(func(*base.Module, i, i, i, i, i))(m, t, e+2, G, b+8, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	w = l + 2
	goto b
r:
	h = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 88, 4)))
	if u(ac) < 2 {
		y = g
		goto j
	}
	a5 = i(*B(p.Add(a, v(u(d))+14)))
	if a5&4 == 0 {
		y = g
		goto j
	}
	a6 = base.I32_div_u_s(g, ac)
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 16, 4)))
	ad = m.T0[a8].(func(*base.Module, i, i, i, i) i)(m, h, e, e+g, a6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if u(ad) < u(g) {
		goto N
	}
	ae = g
O:
	y = ae
j:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 116, 4)))
	if ba != 1 {
		af = y
		goto P
	}
	bb = *I(p.Add(a, v(u(h))+108))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 24, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i) i)(m, h, e, y)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = bd
P:
	bf = *I(p.Add(a, v(u(h))+112))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 40, 4)))
	m.T0[bg].(func(*base.Module, i, i, i, i, i))(m, h, e, af, b+8, b)
	a = m.M
	bh = m.ExcPending
	if bh == 0 {
		w = l
		goto b
	}
a:
	return 0
N:
	ae = ad
	goto O
L:
	aj = ai
	goto M
u:
	aV = aU
	goto v
A:
	bA = *I(p.Add(a, v(u(c))+4))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = k
	o = base.B2i32(bA != bB)
	goto c
C:
	bz = *I(p.Add(a, v(u(c))+4))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if bz == ay {
		goto Q
	}
	n = k
	o = 3
	goto c
B:
	bw = *I(p.Add(a, v(u(c))+4))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if bw == bx {
		goto R
	}
	n = c
	o = 2
	goto c
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	bv = *I(p.Add(a, v(u(c))+4))
	C = bv
	goto g
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = k
	by = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(by+496)), 0, 4))) = 120
	if k != 0 {
		aM = k
		goto m
	}
	goto f
Q:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	R = ay
	goto h
E:
	a0 = aZ
	goto F
e:
	if l3 == 0 {
		goto k
	}
	if A == 0 {
		goto k
	}
	*I(p.Add(a, u(aL))) = 123
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	R = 0
	goto h
}
func Fn61022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var av, e, aw, ax, t, c, ay, az, aA, aB, d, g, l, aC, aD, O i
	var aE, P, aF, aG, w, Q, C, aH, aI, aJ, h, R, D, aK, E, aL i
	var aM, aN, aO, aP, S, T, U, V, F, W, aQ, X, aR, Y, Z, aa i
	var G, ab, ac, ad, k, x, ae, y, af, aS, aT, ag, ah, K, aU, ai i
	var aV, aW, aX, aj, ak, al, am, z, an, q, aY, r, ao, aZ, ap, s i
	var A, a0, aq, a1, a2, a3, a4, a5, a6, a7, a8, a9, L, ba, bb, f i
	var ar, as, N i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br j
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, at, n, bE, bF j
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV j
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, au, o j
	_ = aZ
	av = m.G0
	e = av - 16
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = l2
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if aw&46 != 0 {
		goto f
	}
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	t = l1 + ax
	if l1 == 0 {
		f = t
		goto a
	}
	if l5 == 0 {
		f = t
		goto a
	}
	c = l2 + t - l1
	switch l1 + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
		at = -1
	}
n:
	n = at
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = n
	f = t
a:
	ar = l2 + f
	as = l4 - ar
	if as == 0 {
		N = f
		goto d
	}
	base.MemoryCopy(m, l2, ar, as)
	N = f
d:
	m.G0 = e + 16
	return N
f:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	az = m.T0[ay].(func(*base.Module, i, i, i, i) i)(m, l0, l1, e+12, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto o
	}
	if az != 0 {
		goto p
	}
	N = 0
	goto d
g:
	bD = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	at = bD << 10
	goto n
h:
	bB = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	bC = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	n = bB<<18 | bC<<10
	goto b
i:
	by = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	bz = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bA = j(*B(p.Add(a, u(c))))
	n = by<<18 | bz<<10 | bA<<26
	goto b
j:
	bu = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	bv = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bw = j(*B(p.Add(a, v(u(c))+1)))
	bx = j(*B(p.Add(a, u(c))))
	n = bu<<18 | bv<<10 | bw<<26 | bx<<34
	goto b
k:
	bp = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	bq = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	br = j(*B(p.Add(a, v(u(c))+2)))
	bs = j(*B(p.Add(a, v(u(c))+1)))
	bt = j(*B(p.Add(a, u(c))))
	n = bp<<18 | bq<<10 | br<<26 | bs<<34 | bt<<42
	goto b
l:
	bj = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	bk = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	bl = j(*B(p.Add(a, v(u(c))+3)))
	bm = j(*B(p.Add(a, v(u(c))+2)))
	bn = j(*B(p.Add(a, v(u(c))+1)))
	bo = j(*B(p.Add(a, u(c))))
	n = bj<<18 | bk<<10 | bl<<26 | bm<<34 | bn<<42 | bo<<50
	goto b
m:
	bc = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	bd = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	be = j(*B(p.Add(a, v(u(c))+4)))
	bf = j(*B(p.Add(a, v(u(c))+3)))
	bg = j(*B(p.Add(a, v(u(c))+2)))
	bh = j(*B(p.Add(a, v(u(c))+1)))
	bi = j(*B(p.Add(a, u(c))))
	n = bc<<18 | bd<<10 | be<<26 | bf<<34 | bg<<42 | bh<<50 | bi<<58
	goto b
p:
	if l1 == 0 {
		goto e
	}
	if l5 == 0 {
		goto e
	}
	aB = *I(p.Add(a, v(u(e))+12))
	d = aB - l1
	switch l1 + -1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	default:
		au = -1
	}
x:
	o = au
c:
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
e:
	g = *I(p.Add(a, v(u(e))+12))
	l = g - l2
	if g == l4 {
		f = l
		goto a
	}
	aC = i(*B(p.Add(a, v(u(l0))+6)))
	if aC&32 == 0 {
		goto y
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aD == 255 {
		goto z
	}
	O = 1
	*I(p.Add(a, v(u(e))+12)) = g + O
	aE = i(*B(p.Add(a, u(g))))
	w = aE
	Q = O
A:
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	aH = base.B2i32(C == 255)
	if aH == 0 {
		h = C
		goto B
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	h = aI<<8 | aJ
B:
	if u(w) <= u(h) {
		f = l
		goto a
	}
	if C == 255 {
		goto C
	}
	R = -1
D:
	D = w - h
	if D == 0 {
		goto E
	}
	base.MemoryCopy(m, g+Q-w+h, l3+h, D)
E:
	aK = *I(p.Add(a, v(u(e))+12))
	E = aK + (R - D)
	*I(p.Add(a, v(u(e))+12)) = E
	if 254 < u(h) {
		goto F
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(h)
G:
	aP = *I(p.Add(a, v(u(e))+12))
	f = aP - l2
	goto a
o:
	return 0
q:
	b5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	au = b5 << 10
	goto x
r:
	b3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	b4 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	o = b3<<18 | b4<<10
	goto c
s:
	b0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	b1 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	b2 = j(*B(p.Add(a, u(d))))
	o = b0<<18 | b1<<10 | b2<<26
	goto c
t:
	bW = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bY = j(*B(p.Add(a, v(u(d))+1)))
	bZ = j(*B(p.Add(a, u(d))))
	o = bW<<18 | bX<<10 | bY<<26 | bZ<<34
	goto c
u:
	bR = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bS = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bT = j(*B(p.Add(a, v(u(d))+2)))
	bU = j(*B(p.Add(a, v(u(d))+1)))
	bV = j(*B(p.Add(a, u(d))))
	o = bR<<18 | bS<<10 | bT<<26 | bU<<34 | bV<<42
	goto c
v:
	bL = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bM = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bN = j(*B(p.Add(a, v(u(d))+3)))
	bO = j(*B(p.Add(a, v(u(d))+2)))
	bP = j(*B(p.Add(a, v(u(d))+1)))
	bQ = j(*B(p.Add(a, u(d))))
	o = bL<<18 | bM<<10 | bN<<26 | bO<<34 | bP<<42 | bQ<<50
	goto c
w:
	bE = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bF = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	bG = j(*B(p.Add(a, v(u(d))+4)))
	bH = j(*B(p.Add(a, v(u(d))+3)))
	bI = j(*B(p.Add(a, v(u(d))+2)))
	bJ = j(*B(p.Add(a, v(u(d))+1)))
	bK = j(*B(p.Add(a, u(d))))
	o = bE<<18 | bF<<10 | bG<<26 | bH<<34 | bI<<42 | bJ<<50 | bK<<58
	goto c
y:
	S = *I(p.Add(a, v(u(l0))+32))
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 14, 2))))
	if T&2 == 0 {
		f = l
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	V = base.I32_extend8_s(U)
	if -1 < V {
		f = l
		goto a
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(S)), 16, 2))))
	if u(F) < 127 {
		goto H
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	X = W<<8&32512 | aQ
	if X == 0 {
		f = l
		goto a
	}
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	aa = W
	G = U<<8&32512 | aR
	ab = 2
	ac = X
	ad = -2
I:
	k = g + ab
	*I(p.Add(a, v(u(e))+12)) = k
	x = base.I32_extend8_s(aa)
	ae = 1
	y = l3 + i(u(T)>>4)&ae
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if af != 255 {
		ag = af
		ah = ae
		goto J
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
	ag = aS<<8 | aT
	ah = 3
J:
	if -1 < x {
		goto K
	}
	K = ac
L:
	if G != 0 {
		goto M
	}
	am = k
	z = ag
	an = 0
N:
	if u(z) < u(K) {
		f = l
		goto a
	}
	q = z - K
	if q == 0 {
		goto O
	}
	base.MemoryCopy(m, am-q, y+ah+z-q, q)
O:
	aY = *I(p.Add(a, v(u(e))+12))
	r = q + an
	if 254 < u(r) {
		goto P
	}
	ao = -1
Q:
	aZ = base.B2i32(-1 < x)
	if -1 < x {
		goto R
	}
	ap = ao
S:
	s = aY + (ad - q) + ap
	*I(p.Add(a, v(u(e))+12)) = s
	A = s - l2
	if -1 < x {
		goto T
	}
	*I(p.Add(a, v(u(e))+12)) = s + 1
	a0 = i(*B(p.Add(a, u(l2))))
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(a0)
	if u(F) < 127 {
		goto U
	}
	aq = *I(p.Add(a, v(u(e))+12))
	*I(p.Add(a, v(u(e))+12)) = aq + 1
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 1))) = b(a1)
U:
	if 254 < u(r) {
		goto V
	}
	a2 = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(r)
	f = A
	goto a
z:
	P = 3
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 2, 1))))
	aG = i(*B(p.Add(a, v(u(g))+1)))
	*I(p.Add(a, v(u(e))+12)) = g + P
	w = aF | aG<<8
	Q = P
	goto A
C:
	R = -3
	goto D
F:
	aL = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))) = b(aL)
	aM = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(aM)), 2, 1))) = b(h)
	aN = *I(p.Add(a, v(u(e))+12))
	aO = i(u(h) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 1, 1))) = b(aO)
	goto G
H:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	Z = Y & 127
	if Z == 0 {
		f = l
		goto a
	}
	aa = Y
	G = V & 127
	ab = 1
	ac = Z
	ad = -1
	goto I
K:
	K = 0
	goto L
M:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if aU == 255 {
		goto W
	}
	ai = k + 1
	*I(p.Add(a, v(u(e))+12)) = ai
	aV = i(*B(p.Add(a, u(k))))
	ak = ai
	al = aV
X:
	am = ak
	z = G
	an = al
	goto N
W:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))))
	aX = i(*B(p.Add(a, v(u(k))+1)))
	aj = k + 3
	*I(p.Add(a, v(u(e))+12)) = aj
	ak = aj
	al = aW | aX<<8
	goto X
P:
	ao = -3
	goto Q
R:
	ap = 0
	goto S
T:
	a8 = *I(p.Add(a, v(u(l0))+32))
	a9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(a8)), 14, 2))))
	L = r + i(u(a9)>>4)&1
	if u(F) < 127 {
		goto Y
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 1, 1))) = b(L)
	ba = *I(p.Add(a, v(u(e))+12))
	bb = i(u(L) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(ba)), 0, 1))) = b(bb)
	f = A
	goto a
V:
	a3 = *I(p.Add(a, v(u(e))+12))
	a4 = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 1))) = b(a4)
	a5 = *I(p.Add(a, v(u(e))+12))
	*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 2, 1))) = b(r)
	a6 = *I(p.Add(a, v(u(e))+12))
	a7 = i(u(r) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 1, 1))) = b(a7)
	f = A
	goto a
Y:
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(L)
	f = A
	goto a
}
func Fn61043(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aa, c, ab, ac, ad, ae, af, ag, C, ah, t, ai, h, aj, ak i
	var al, am, an, D, d, E, ao, F, G, q, ap, aq, ar, as, at, au i
	var H, k, av, K, L, g, aw, ax, ay, N, az, aA, O, aB, aC, aD i
	var w, r, P, aE, aF, aG, l, aH, aI, aJ, Q, R, S, aK, aL, x i
	var aM, aN, aO, aP, aQ, aR, aS, e, aT, T, n, aU, aV, U, V, aW j
	var aX, aY, W, y, f, aZ, a0, a1, a2, a3, a4, a5, a6, X, a7, a8 j
	var a9, o, ba, s, Y, Z, z j
	A = 0
	aa = m.G0
	c = aa - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l2
	*I(p.Add(a, v(u(c))+156)) = A
	*I(p.Add(a, v(u(c))+144)) = A
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 224, 8)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	aN = *J(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 8)))
	if v(base.I64_extend_i32_u(l3)) <= v(aM-aN) {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	ae = Fn61044(m, c+80, ad, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if u(ae) < 4 {
		goto i
	}
	ag = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ag+496)), 0, 4))) = 127
b:
	x = 1
f:
	m.G0 = c + 176
	return x
e:
	if l3 != 0 {
		goto j
	}
	aS = *J(p.Add(a, v(u(c))+128))
	z = aS
k:
	R = 0
	if z == -1 {
		x = R
		goto f
	}
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(S)
	aK = Fn61047(m, l0, z, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		x = R
		goto f
	}
	goto b
i:
	C = *I(p.Add(a, v(u(c))+100))
	if u(l3) <= u(C) {
		goto g
	}
	ah = *I(p.Add(a, u(l0)))
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 224, 8)))
	t = *I(p.Add(a, v(u(l0))+4))
	aP = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 8)))
	aQ = *J(p.Add(a, v(u(t))+16))
	aR = *J(p.Add(a, v(u(t))+8))
	if v(base.I64_extend_i32_u(l3-C+20)) <= v(aO-aP+aQ+aR*-20) {
		goto g
	}
	ai = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ai+496)), 0, 4))) = 135
	goto b
a:
	return 0
g:
	*I(p.Add(a, v(u(c))+144)) = 0
	goto e
j:
	e = l1
	h = l3
l:
	aj = *I(p.Add(a, u(l0)))
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 88, 8)))
	if e == aT {
		goto m
	}
	*J(p.Add(a, v(u(c))+128)) = -1
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	al = Fn61044(m, c+80, ak, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u(al) < 4 {
		goto n
	}
	an = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(an+496)), 0, 4))) = 127
	goto b
o:
	z = s
	goto k
c:
	ba = *J(p.Add(a, v(u(c))+128))
	aH = Fn61041(m, l0, o, l, ba, c+164, c+160, c+156)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto b
	}
	s = *J(p.Add(a, v(u(c))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8))) = s
	if s != -1 {
		Z = s
		goto p
	}
	aJ = *I(p.Add(a, u(l0)))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 88, 8)))
	*J(p.Add(a, v(u(c))+168)) = Y
	Z = Y
p:
	Q = *I(p.Add(a, v(u(c))+160))
	if Q != 0 {
		e = Z
		h = Q
		goto l
	}
	goto o
d:
	o = e
	l = d
	goto c
m:
	aE = Fn61040(m, l0, h, c+168, c+152)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	aG = *I(p.Add(a, v(u(c))+152))
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
	o = a9
	l = aG
	goto c
n:
	D = *I(p.Add(a, v(u(c))+108))
	T = *J(p.Add(a, v(u(c))+120))
	d = D + base.I32_wrap_i64(T-e)
	*I(p.Add(a, v(u(c))+152)) = d
	if u(h) <= u(d) {
		goto d
	}
	n = T + base.I64_extend_i32_u(D)
	E = *I(p.Add(a, v(u(l0))+4))
	aU = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 8)))
	if n != aU {
		goto h
	}
	ao = *I(p.Add(a, u(l0)))
	aV = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 224, 8)))
	F = (h+base.B2i32(65519 < u(h))-d+6)&-4 + d
	G = 16777212
	if u(F) < u(G) {
		goto q
	}
	q = G
r:
	U = base.I64_extend_i32_u(q - d)
	if v(aV-U) <= v(n) {
		goto h
	}
	V = n + U
	aW = *J(p.Add(a, v(u(l0))+232))
	if aW != n {
		goto s
	}
	*J(p.Add(a, v(u(l0))+232)) = V
s:
	*J(p.Add(a, v(u(E))+40)) = V
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 4)))
	*I(p.Add(a, v(u(l0))+300)) = ap | 2304
	*I(p.Add(a, v(u(c))+152)) = q
	o = e
	l = q
	goto c
h:
	if 16777191 < u(d) {
		goto d
	}
	*I(p.Add(a, v(u(c))+72)) = 0
	aq = *I(p.Add(a, v(u(l0))+292))
	ar = Fn61044(m, c+8, aq, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar&4 == 0 {
		goto d
	}
	at = Fn61045(m, l0, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(c))+36))
	k = H + d
	*I(p.Add(a, v(u(c))+152)) = k
	if u(k) < 16777213 {
		o = e
		l = k
		goto c
	}
	av = *I(p.Add(a, u(l0)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 88, 8)))
	aY = *J(p.Add(a, v(u(c))+48))
	K = k + -16777212
	L = 20
	if u(L) < u(K) {
		goto t
	}
	g = L
u:
	W = base.I64_extend_i32_u(g)
	y = aY + (base.I64_extend_i32_u(H) - W)
	aw = Fn61046(m, l0, aX, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto b
	}
	ay = 0
	*B(p.Add(a, v(u(c))+8)) = b(ay)
	*J(p.Add(a, v(u(c))+20)) = -1
	*B(p.Add(a, v(u(c))+11)) = b(g)
	N = 8
	az = i(u(g) >> (uint(N) % 32))
	*B(p.Add(a, v(u(c))+10)) = b(az)
	aA = i(u(g) >> 16)
	*B(p.Add(a, v(u(c))+9)) = b(aA)
	O = *I(p.Add(a, u(l0)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 8)))
	*B(p.Add(a, v(u(c))+19)) = b(f)
	aZ = j(v(f) >> 32)
	*B(p.Add(a, v(u(c))+15)) = b(aZ)
	a0 = j(v(f) >> 40)
	*B(p.Add(a, v(u(c))+14)) = b(a0)
	a1 = j(v(f) >> 48)
	*B(p.Add(a, v(u(c))+13)) = b(a1)
	a2 = j(v(f) >> 56)
	*B(p.Add(a, v(u(c))+12)) = b(a2)
	a3 = j(v(f) >> 8)
	*B(p.Add(a, v(u(c))+18)) = b(a3)
	a4 = j(v(f) >> 16)
	*B(p.Add(a, v(u(c))+17)) = b(a4)
	a5 = j(v(f) >> 24)
	*B(p.Add(a, v(u(c))+16)) = b(a5)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 512, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i, i, j, i) i)(m, l0, c+N, 20, y, 4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto b
	}
	w = *I(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 88, 8))) = y
	a6 = *J(p.Add(a, v(u(w))+80))
	X = 1
	*J(p.Add(a, v(u(w))+80)) = a6 + X
	r = *I(p.Add(a, v(u(l0))+4))
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, v(u(r))+8)) = a7 + X
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	*J(p.Add(a, v(u(r))+16)) = a8 + W
	P = k - g
	*I(p.Add(a, v(u(c))+152)) = P
	o = e
	l = P
	goto c
q:
	q = F
	goto r
t:
	g = K
	goto u
}
func Fn61057(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var bi, d, x, bj, bk, ar, bl, bm, bn, bo, bp, bq, ae, af, as, y i
	var E, ag, ah, l, ai, br, at, bs, bt, bu, bv, bw, au, av, bx, by i
	var bz, bA, bB, bC, bD, bE, aw, ax, bF, ay, bG, aj, bH, bI, az, bJ i
	var bK, bL, F, G, V, aA, aB, n, bM, aC, aD, W, z, aE, bN, bO i
	var bP, bQ, bR, ak, bS, bT, bU, bV, aF, bW, aG, aH, aI, al, aJ, aK i
	var bX, bY, bZ, b0, b1, X, Y, A, aL, o, b2, aM, aN, aO, aP, aQ i
	var C, f, k, c, K, L, Z, e, r, N, am, b3, b4, aa, aR, ab i
	var an, aS, aT, aU, b5, b6, O, g, aV, aW, aX, D, b7, b8, b9, ca i
	var cb, s, aY, aZ, a0, a1, t, w, a2, a3, cc, ac, ad, P, Q, R i
	var a4, a5, cd, a6, a7, a8, a9, ao, ce, ba, cf, ap, cg, ch, ci, cj i
	var bb, bc, ck, cl, T i
	var q, bd, cm, be, cn, co, cp, bf, cq, aq, bg, cr, cs, ct, cu, cv j
	var bh j
	_, _ = b0, ck
	bi = m.G0
	d = bi - 80
	m.G0 = d
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if bj != 2 {
		ae = 1
		goto h
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 580, 4)))
	if bk != 0 {
		ae = 0
		goto h
	}
	ar = 0
	bl = *I(p.Add(a, v(u(x))+556))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 556, 4)))
	bn = Fn61012(m, bl, ar, bm|32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn == 0 {
		ae = ar
		goto h
	}
	bp = m.G1
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp+496)), 0, 4)))
	T = bq
f:
	m.G0 = d + 80
	return T
h:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4))) = af
	as = l0 + 184
	y = l0 + 368
	q = l2
	E = l3
	ag = ae
	ah = 1
	l = af
	ai = af
s:
	br = *I(p.Add(a, v(u(l0))+4))
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 40, 8)))
	if v(q) < v(bd) {
		au = ag
		goto k
	}
	if ag != 0 {
		be = bd
		goto t
	}
	at = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(at)
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 556, 4)))
	bt = Fn61097(m, bs, x, at)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt != 0 {
		goto d
	}
	bv = *I(p.Add(a, v(u(l0))+4))
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(bv)), 40, 8)))
	be = cm
t:
	if v(q) < v(be) {
		au = 1
		goto k
	}
	bw = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bw+496)), 0, 4))) = 137
c:
	cj = m.G1
	bb = cj + 496
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 4)))
	ck = Fn61078(m, l0, 0)
	a = m.M
	cl = m.ExcPending
	if cl == 0 {
		*I(p.Add(a, u(bb))) = bc
		T = bc
		goto f
	}
b:
	return 0
d:
	ci = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(ci+496)), 0, 4))) = 127
	goto c
u:
	bX = *I(p.Add(a, v(u(l0))+300))
	*I(p.Add(a, v(u(l0))+300)) = bX | 130
	bY = *I(p.Add(a, u(l0)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 580, 4)))
	if bZ != 0 {
		goto v
	}
	b0 = Fn61078(m, l0, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
v:
	X = *I(p.Add(a, v(u(l0))+184))
	Y = *I(p.Add(a, v(u(d))+28))
	A = *I(p.Add(a, u(l0)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 276, 4)))
	if u(Y) < u(aL) {
		goto a
	}
	o = X + Y
	b2 = *I(p.Add(a, v(u(A))+268))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 316, 4)))
	aN = X + aM
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aP = *I(p.Add(a, v(u(A))+288))
	if aP != 0 {
		goto w
	}
	a6 = A
	a7 = l1
	a8 = aN
	a9 = aO
	ao = 1
x:
	if a7 != l1+b2 {
		goto a
	}
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 500, 4)))
	if a8+base.B2i32(ce != 0) != o {
		goto a
	}
	if ao == 1 {
		ap = Y
		goto l
	}
	ba = 0
	if a9&(ba-ao) == ba {
		ap = Y
		goto l
	}
a:
	cf = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(cf+496)), 0, 4))) = 127
	ap = -1
l:
	if ap != -1 {
		T = 0
		goto f
	}
	cg = m.G1
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg+496)), 0, 4)))
	T = ch
	goto f
k:
	av = *I(p.Add(a, v(u(l0))+296))
	if av&2 == 0 {
		goto y
	}
	bx = Fn61009(m, y, d+8, q, 20, base.B2i32(l == 0)&E|2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	if bx == 0 {
		aw = -1
		goto m
	}
	goto d
m:
	ax = Fn61044(m, d+8, aw, q)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if u(ax) < 4 {
		goto z
	}
	ay = ax & 20
	if base.B2i32(ay != 0)&E != 1 {
		goto A
	}
	*I(p.Add(a, v(u(d))+72)) = 0
	co = *J(p.Add(a, v(u(d))+48))
	cp = j(*U(p.Add(a, v(u(d))+36)))
	bh = co + cp
	aI = 1
	al = ah
	aJ = l
	aK = ai
B:
	if al != 0 {
		q = bh
		E = aI
		ag = au
		ah = al
		l = aJ
		ai = aK
		goto s
	}
	goto u
y:
	if av&16 == 0 {
		goto n
	}
	cn = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	if v(q+20) <= v(cn) {
		goto n
	}
	bz = Fn52085(m, y, 1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz != 0 {
		bB = m.G1
		bC = *I(p.Add(a, base.MemoryEA(m, v(u(bB+496)), 0, 4)))
		T = bC
		goto f
	}
n:
	bD = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 1))) = b(bD)
	bE = *I(p.Add(a, v(u(l0))+292))
	aw = bE
	goto m
z:
	if l != 0 {
		F = ah
		G = ai
		goto o
	}
	aj = *I(p.Add(a, v(u(d))+28))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 280, 4)))
	if u(bH) < u(aj) {
		goto d
	}
	*J(p.Add(a, v(u(l0))+224)) = q
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 312, 4)))
	if bI == 0 {
		goto C
	}
	az = Fn61095(m, l0, aj, as)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if az == 0 {
		goto c
	}
	bK = *I(p.Add(a, v(u(d))+28))
	F = bK
	G = az
o:
	V = *I(p.Add(a, v(u(d))+32))
	if u(F) < u(V) {
		goto d
	}
	aq = *J(p.Add(a, v(u(d))+48))
	aA = base.I32_wrap_i64(aq - q)
	aB = 20 - aA
	if u(aB) < u(V) {
		goto D
	}
	n = V
E:
	if n == 0 {
		aD = F
		W = G
		bg = aq
		z = V
		goto F
	}
	if n == 0 {
		goto G
	}
	base.MemoryCopy(m, G, d+8+aA, n)
G:
	bM = *I(p.Add(a, v(u(d))+32))
	aC = bM - n
	*I(p.Add(a, v(u(d))+32)) = aC
	aD = F - n
	W = G + n
	bg = aq + base.I64_extend_i32_u(n)
	z = aC
F:
	if z == 0 {
		goto p
	}
	aE = *I(p.Add(a, v(u(l0))+296))
	if aE&2 == 0 {
		goto H
	}
	bN = Fn61009(m, y, W, bg, z, base.B2i32(l == 0)&E)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if bN != 0 {
		goto d
	}
p:
	if l != 0 {
		aG = E
		goto I
	}
	ct = *J(p.Add(a, v(u(d))+48))
	cu = j(*U(p.Add(a, v(u(d))+36)))
	*J(p.Add(a, v(u(l0))+232)) = ct + cu
	aG = 0
I:
	aH = *I(p.Add(a, v(u(d))+32))
	cv = *J(p.Add(a, v(u(d))+56))
	bh = cv
	aI = aG
	al = aD - aH
	aJ = l + 1
	aK = W + aH
	goto B
A:
	if ay == 0 {
		goto c
	}
	if l != 0 {
		goto d
	}
	bf = *J(p.Add(a, v(u(d))+48))
	*J(p.Add(a, v(u(l0))+224)) = bf
	bG = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bG+496)), 0, 4))) = 134
	cq = j(*U(p.Add(a, v(u(d))+36)))
	*J(p.Add(a, v(u(l0))+232)) = bf + cq
	goto c
C:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	F = aj
	G = bL
	goto o
D:
	n = aB
	goto E
H:
	if aE&16 == 0 {
		ak = z
		goto q
	}
	cr = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	cs = *J(p.Add(a, v(u(d))+48))
	if v(cs+base.I64_extend_i32_u(z)) <= v(cr) {
		ak = z
		goto q
	}
	bP = Fn52085(m, y, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		goto c
	}
	bR = *I(p.Add(a, v(u(d))+32))
	ak = bR
q:
	bS = *I(p.Add(a, v(u(l0))+292))
	bT = Fn52218(m, bS, W, ak, 4)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if bT == 0 {
		goto p
	}
	bV = m.G1
	aF = bV + 496
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	if bW != -1 {
		goto c
	}
	*I(p.Add(a, u(aF))) = 127
	goto c
w:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 424, 4)))
	C = X
	f = l1
	k = aL - aM
	c = aN
	K = aO
	L = 1
	Z = aQ
J:
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z+2)), 0, 2))))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 2))))
	switch r + -8 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	if r != 0 {
		goto M
	}
L:
	if u(o-c) < u(k) {
		goto a
	}
	if e == 0 {
		goto N
	}
	base.MemoryCopy(m, f, c, e)
N:
	ac = C
	ad = k - e
	P = c + e
	Q = K
	R = L
i:
	a4 = f + e
	a5 = Z + 32
	if u(a5) < u(aQ+aP<<5) {
		C = ac
		f = a4
		k = ad
		c = P
		K = Q
		L = R
		Z = a5
		goto J
	}
	cd = *I(p.Add(a, u(l0)))
	a6 = cd
	a7 = a4
	a8 = P
	a9 = Q
	ao = R
	goto x
M:
	if L&K == 0 {
		goto O
	}
	if 1 < u((r+-3)&65535) {
		goto P
	}
	if e == 0 {
		t = k
		w = c
		goto e
	}
	base.MemoryFill(m, f, i(0), e)
	t = k
	w = c
e:
	a2 = L << 1
	if u(a2) < 256 {
		ac = C
		ad = t
		P = w
		Q = K
		R = a2
		goto i
	}
	a3 = 1
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 1, 1))))
	ac = C + a3
	ad = t
	P = w
	Q = cc
	R = a3
	goto i
K:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	am = e + -1
	if 255 < u(am) {
		goto Q
	}
	if u(am) < u(N) {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(N)
	ab = N
	an = c + 1
R:
	aS = an + ab
	if u(o) < u(aS) {
		goto a
	}
	if ab == 0 {
		goto S
	}
	if u(am) < 256 {
		goto T
	}
	aT = 2
U:
	base.MemoryCopy(m, f+aT, an, ab)
S:
	ac = C
	ad = k + -1
	P = aS
	Q = K
	R = L
	goto i
Q:
	if N == 255 {
		goto V
	}
	aa = N
	aR = c + 1
W:
	if u(e+-2) < u(aa) {
		goto a
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(aa)
	ab = aa
	an = aR
	goto R
V:
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aa = b3<<8 | b4
	aR = c + 3
	goto W
T:
	aT = 1
	goto U
O:
	if r != 4 {
		goto X
	}
	D = e + -8
	switch e + -9 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
		s = 0
	}
g:
	aY = o - c
	if u(aY) < u(D) {
		goto a
	}
	aZ = aY - D
	if u(aZ) < u(s) {
		goto a
	}
	if u(aZ-s) < u(k) {
		goto a
	}
	if D == 0 {
		goto ac
	}
	base.MemoryCopy(m, f, c, D)
ac:
	a0 = c + D
	*I(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 4))) = a0
	t = k
	w = a0 + s
	goto e
P:
	if 2 < u(r) {
		t = k
		w = c
		goto e
	}
	if u(e) < 256 {
		goto r
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if -1 < aU {
		goto r
	}
	if u(o) <= u(c+1) {
		goto a
	}
	b5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	O = c + 2
	g = b5<<7 | aU&127
ad:
	if u(e) <= u(g) {
		goto a
	}
	aV = k + -1
	if u(o-O) < u(g+aV) {
		goto a
	}
	if r != 1 {
		goto ae
	}
	if g == 0 {
		goto af
	}
	base.MemoryCopy(m, f, O, g)
af:
	aW = e - g
	if aW == 0 {
		goto j
	}
	base.MemoryFill(m, f+g, i(32), aW)
j:
	t = aV
	w = O + g
	goto e
r:
	if c == o {
		goto a
	}
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	O = c + 1
	g = b6
	goto ad
ae:
	aX = e - g
	if aX == 0 {
		goto ag
	}
	base.MemoryFill(m, f, i(32), aX)
ag:
	if g == 0 {
		goto j
	}
	base.MemoryCopy(m, f+e-g, O, g)
	goto j
X:
	a1 = k - base.B2i32(u(r) < 3)
	if u(o-c) < u(a1+e) {
		goto a
	}
	if e == 0 {
		goto ah
	}
	base.MemoryCopy(m, f, c, e)
ah:
	t = a1
	w = c + e
	goto e
ab:
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = cb
	goto g
aa:
	b9 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	s = b9 | ca<<16
	goto g
Z:
	b8 = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 2))))
	s = b8
	goto g
Y:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	s = b7
	goto g
}
func Fn62322(m *base.Module, l0 int32, l1 int32) {
	var bO u
	a := m.M
	var a5, a6, aB, aC, bP, b, bQ, a7, r, a8, a9, c, bR i
	var af, d, ag, e, f, g, s, h, t, k, w, l, x, n, y, o j
	var z, q, A, C, ba, bb, bc, bd, be, bS, aD, aE, aF, aG, bf, bg j
	var bh, bi, bj, bT, aH, aI, aJ, aK, bk, bl, bm, bn, bo, bU, aL, aM j
	var aN, aO, bp, bq, br, bs, bt, bV, D, E, F, G, H, K, L, N j
	var O, P, Q, R, S, T, V, W, X, Y, ah, Z, ai, aa, aj, ab j
	var ak, ac, al, ad, am, ae, an, ao, bu, bv, bw, bx, by, bW, aP, aQ j
	var aR, aS, bz, bA, bB, bC, bD, bX, aT, aU, aV, aW, bE, bF, bG, bH j
	var bI, bY, aX, aY, aZ, a0, bJ, bK, bL, bM, bN, bZ, ap, aq, ar, as j
	var at, au, av, aw, a1, ax, a2, ay, a3, az, a4, aA, b0, b1, b2, b3 j
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf j
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 404, 4)))
	if u(a5+-1) <= 63 {
		goto h
	}
	af = -1
	d = 0
	a9 = 0
	X = af
	Y = d
	ah = d
	Z = d
	ai = d
	aa = d
	aj = d
	ab = d
	ak = d
	ac = af
	al = d
	ad = af
	am = d
	ae = af
	an = d
	ao = d
i:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(676), 4)))))
	if c == 0 {
		goto c
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 1))))
	if bR != 1 {
		goto c
	}
	bu = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8)))
	if bu == 0 {
		aP = Y
		aQ = ae
		aR = an
		aS = ao
		goto j
	}
	bv = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 232, 8)))
	if v(bv) < v(Y) {
		goto k
	}
	bw = bv
l:
	bx = *J(p.Add(a, v(u(c))+224))
	if v(ae) < v(bx) {
		goto m
	}
	by = bx
n:
	bW = *J(p.Add(a, v(u(c))+216))
	aP = bw
	aQ = by
	aR = bW + an
	aS = bu + ao
j:
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8)))
	if bz == 0 {
		aT = ah
		aU = Z
		aV = ad
		aW = am
		goto o
	}
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8)))
	if v(bA) < v(Z) {
		goto p
	}
	bB = bA
q:
	bC = *J(p.Add(a, v(u(c))+256))
	if v(ad) < v(bC) {
		goto r
	}
	bD = bC
s:
	bX = *J(p.Add(a, v(u(c))+248))
	aT = bz + ah
	aU = bB
	aV = bD
	aW = bX + am
o:
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 8)))
	if bE == 0 {
		aX = ai
		aY = aa
		aZ = ac
		a0 = al
		goto t
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 8)))
	if v(bF) < v(aa) {
		goto u
	}
	bG = bF
v:
	bH = *J(p.Add(a, v(u(c))+288))
	if v(ac) < v(bH) {
		goto w
	}
	bI = bH
x:
	bY = *J(p.Add(a, v(u(c))+280))
	aX = bE + ai
	aY = bG
	aZ = bI
	a0 = bY + al
t:
	bJ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 8)))
	if bJ == 0 {
		ap = X
		aq = aP
		ar = aT
		as = aU
		at = aX
		au = aY
		av = aj
		aw = ab
		a1 = ak
		ax = aZ
		a2 = a0
		ay = aV
		a3 = aW
		az = aQ
		a4 = aR
		aA = aS
		goto d
	}
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 328, 8)))
	if v(bK) < v(ab) {
		goto y
	}
	bL = bK
z:
	bM = *J(p.Add(a, v(u(c))+320))
	if v(X) < v(bM) {
		goto A
	}
	bN = bM
B:
	bZ = *J(p.Add(a, v(u(c))+312))
	ap = bN
	aq = aP
	ar = aT
	as = aU
	at = aX
	au = aY
	av = bJ + aj
	aw = bL
	a1 = bZ + ak
	ax = aZ
	a2 = a0
	ay = aV
	a3 = aW
	az = aQ
	a4 = aR
	aA = aS
d:
	if aA == 0 {
		goto e
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = b0 + aA
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b1 + a4
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(b2) <= v(az) {
		goto C
	}
	*J(p.Add(a, v(u(l0))+24)) = az
C:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(aq) <= v(b3) {
		goto e
	}
	*J(p.Add(a, v(u(l0))+32)) = aq
e:
	if ar == 0 {
		goto f
	}
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = b4 + ar
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b5 + a3
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(b6) <= v(ay) {
		goto D
	}
	*J(p.Add(a, v(u(l0))+24)) = ay
D:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(as) <= v(b7) {
		goto f
	}
	*J(p.Add(a, v(u(l0))+32)) = as
f:
	if at == 0 {
		goto g
	}
	b8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = b8 + at
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b9 + a2
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(ca) <= v(ax) {
		goto E
	}
	*J(p.Add(a, v(u(l0))+24)) = ax
E:
	cb = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(au) <= v(cb) {
		goto g
	}
	*J(p.Add(a, v(u(l0))+32)) = au
g:
	if av == 0 {
		goto a
	}
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cc + av
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cd + a1
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if v(ce) <= v(ap) {
		goto F
	}
	*J(p.Add(a, v(u(l0))+24)) = ap
F:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if v(aw) <= v(cf) {
		goto a
	}
	*J(p.Add(a, v(u(l0))+32)) = aw
a:
	return
h:
	ag = -1
	e = 0
	a6 = a5
	aB = 0
	f = ag
	g = e
	s = e
	h = e
	t = e
	k = e
	w = e
	l = e
	x = e
	n = ag
	y = e
	o = ag
	z = e
	q = ag
	A = e
	C = e
	aC = l1 + 420
G:
	bO++
	if bO&2047 == 0 {
		base.SpinRelax()
	}
	bP = 0
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aC, i(0), 4)))))
	if b == bP {
		r = aB
		D = f
		E = g
		F = s
		G = h
		H = t
		K = k
		L = w
		N = l
		O = x
		P = n
		Q = y
		R = o
		S = z
		T = q
		V = A
		W = C
		goto b
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 1))))
	if bQ != 1 {
		r = aB
		D = f
		E = g
		F = s
		G = h
		H = t
		K = k
		L = w
		N = l
		O = x
		P = n
		Q = y
		R = o
		S = z
		T = q
		V = A
		W = C
		goto b
	}
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	if ba == 0 {
		aD = g
		aE = q
		aF = A
		aG = C
		goto H
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 232, 8)))
	if v(bb) < v(g) {
		goto I
	}
	bc = bb
J:
	bd = *J(p.Add(a, v(u(b))+224))
	if v(q) < v(bd) {
		goto K
	}
	be = bd
L:
	bS = *J(p.Add(a, v(u(b))+216))
	aD = bc
	aE = be
	aF = bS + A
	aG = ba + C
H:
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 8)))
	if bf == 0 {
		aH = s
		aI = h
		aJ = o
		aK = z
		goto M
	}
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 8)))
	if v(bg) < v(h) {
		goto N
	}
	bh = bg
O:
	bi = *J(p.Add(a, v(u(b))+256))
	if v(o) < v(bi) {
		goto P
	}
	bj = bi
Q:
	bT = *J(p.Add(a, v(u(b))+248))
	aH = bf + s
	aI = bh
	aJ = bj
	aK = bT + z
M:
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 8)))
	if bk == 0 {
		aL = t
		aM = k
		aN = n
		aO = y
		goto R
	}
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 8)))
	if v(bl) < v(k) {
		goto S
	}
	bm = bl
T:
	bn = *J(p.Add(a, v(u(b))+288))
	if v(n) < v(bn) {
		goto U
	}
	bo = bn
V:
	bU = *J(p.Add(a, v(u(b))+280))
	aL = bk + t
	aM = bm
	aN = bo
	aO = bU + y
R:
	a7 = 1
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8)))
	if bp == 0 {
		r = a7
		D = f
		E = aD
		F = aH
		G = aI
		H = aL
		K = aM
		L = w
		N = l
		O = x
		P = aN
		Q = aO
		R = aJ
		S = aK
		T = aE
		V = aF
		W = aG
		goto b
	}
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8)))
	if v(bq) < v(l) {
		goto W
	}
	br = bq
X:
	bs = *J(p.Add(a, v(u(b))+320))
	if v(f) < v(bs) {
		goto Y
	}
	bt = bs
Z:
	bV = *J(p.Add(a, v(u(b))+312))
	r = a7
	D = bt
	E = aD
	F = aH
	G = aI
	H = aL
	K = aM
	L = bp + w
	N = br
	O = bV + x
	P = aN
	Q = aO
	R = aJ
	S = aK
	T = aE
	V = aF
	W = aG
b:
	a8 = a6 + -1
	if a8 != 0 {
		a6 = a8
		aB = r
		f = D
		g = E
		s = F
		h = G
		t = H
		k = K
		w = L
		l = N
		x = O
		n = P
		y = Q
		o = R
		z = S
		q = T
		A = V
		C = W
		aC = aC + 4
		goto G
	}
	a9 = r
	X = D
	Y = E
	ah = F
	Z = G
	ai = H
	aa = K
	aj = L
	ab = N
	ak = O
	ac = P
	al = Q
	ad = R
	am = S
	ae = T
	an = V
	ao = W
	goto i
I:
	bc = g
	goto J
K:
	be = q
	goto L
N:
	bh = h
	goto O
P:
	bj = o
	goto Q
S:
	bm = k
	goto T
U:
	bo = n
	goto V
W:
	br = l
	goto X
Y:
	bt = f
	goto Z
c:
	if a9&1 == 0 {
		goto a
	}
	ap = X
	aq = Y
	ar = ah
	as = Z
	at = ai
	au = aa
	av = aj
	aw = ab
	a1 = ak
	ax = ac
	a2 = al
	ay = ad
	a3 = am
	az = ae
	a4 = an
	aA = ao
	goto d
k:
	bw = Y
	goto l
m:
	by = ae
	goto n
p:
	bB = Z
	goto q
r:
	bD = ad
	goto s
u:
	bG = aa
	goto v
w:
	bI = ac
	goto x
y:
	bL = ab
	goto z
A:
	bN = X
	goto B
}
func Fn64668(m *base.Module, l0 int32) int32 {
	var ba u
	a := m.M
	var bb, bc, b, av, aw, ax, d, bd, be, Y, ay, bf, Z, az, n, aA i
	var aa, bg, bh, bi, aB, q, bj, ab, ac, bk, bl, ad, aC, F, aD, ae i
	var aE, af, bm, ag, ah, bn, ai, aj, bo, bp, bq, br, bs, aF, bt, bu i
	var bv, bw, bx, by, bz, bA, ak, bB, bC, bD, bE, al, o, bF, aG, r i
	var bG, bH, bI, bJ, bK, aH, bL, c, am, aI, bM, aJ, G, bN, aK, H i
	var bO, aL, aM, K, bP, y, f, g, bQ, L, an, bR, aN, aO, aP, ao i
	var ap, N, s, t, O, aQ, bS, aR, P, e, bT, aS, bU, aT, Q, bV i
	var aU, R, bW, aV, aW, S, bX, z, h, l, bY, T, aq, bZ, aX, aY i
	var aZ, ar, as, V, w, x, W, a0, b0, a1, a2, b1, a3, b2, a4, b3 i
	var b4, b5, b6, b7, A, a5, b8, C, a6, b9, ca, D, a7, E, cb, a8 i
	var at, a9, au, cc, cd, ce, cf, X i
	var cg j
	_, _, _, _, _, _, _ = bo, br, bz, bA, b9, cd, ce
	bb = 0
	bc = m.G0
	b = bc - 656
	m.G0 = b
	av = *I(p.Add(a, base.MemoryEA(m, 0, 23987748, 4)))
	if av == bb {
		goto v
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 24, 4)))
	if ax&2048 != 0 {
		goto w
	}
v:
	d = Fn9626(m, b+512)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Y = 0
	ay = Fn64572(m, be, 65536, Y, Y)
	a = m.M
	if ay == Y {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8))) = 3
x:
	bf = *I(p.Add(a, u(d)))
	Z = 0
	az = Fn64572(m, bf, 2, Z, Z)
	a = m.M
	if az == Z {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 13668
y:
	n = 60
z:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[46]))), 0, 1))))
	if aA == 47 {
		goto m
	}
	if aA == 92 {
		goto m
	}
	n = n + -1
	goto z
f:
	m.G0 = b + 656
	return X
A:
	ce = Fn9629(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	X = -20
	goto f
w:
	if ax&4 != 0 {
		goto B
	}
	aF = *I(p.Add(a, v(u(aw))+12))
	if aF == 0 {
		goto n
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 4)))
	bu = m.T0[bt].(func(*base.Module, i, i, i) i)(m, 0, b+512, 32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu < 0 {
		goto n
	}
	bw = Fn64625(m, b, b+512)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto o
	}
n:
	X = -40
	goto f
a:
	return 0
m:
	aa = 0
	if j(1)<<(uint(base.I64_extend_i32_u(n+-3))%64)&35184376807424 == 0 {
		q = aa
		goto j
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[47]))), 0, 1))))
	if bg != 112 {
		q = aa
		goto j
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[48]))), 0, 1))))
	if bh != 108 {
		q = aa
		goto j
	}
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[49]))), 0, 1))))
	if bi == 95 {
		goto C
	}
	aB = 0
D:
	q = aB
j:
	if q == 0 {
		goto p
	}
	bj = *I(p.Add(a, u(d)))
	ab = 0
	ac = Fn64572(m, bj, 512, ab, ab)
	a = m.M
	if ac == ab {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = q
	bk = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = bk
p:
	bl = *I(p.Add(a, u(d)))
	ad = 0
	aC = Fn64572(m, bl, 128, ad, ad)
	a = m.M
	if aC == ad {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8))) = 698
E:
	F = 56
F:
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[49]))), 0, 1))))
	if aD == 47 {
		goto q
	}
	if aD == 92 {
		goto q
	}
	ae = -1
	aE = F + ae
	if aE != ae {
		F = aE
		goto F
	}
	af = ae
G:
	bm = *I(p.Add(a, u(d)))
	ag = 0
	ah = Fn64572(m, bm, 64, ag, ag)
	a = m.M
	if ah == ag {
		goto H
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4))) = 55 - af
	*I(p.Add(a, u(ah))) = af + 518719
H:
	bn = *I(p.Add(a, u(d)))
	ai = 0
	aj = Fn64572(m, bn, 256, ai, ai)
	a = m.M
	if aj == ai {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 4, 4))) = 18
	*I(p.Add(a, u(aj))) = 342612
I:
	bo = Fn9627(m, d, 13668, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto J
	}
	goto A
C:
	aB = 305676
	goto D
J:
	bq = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = Fn9629(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto a
q:
	af = F
	goto G
o:
	bA = Fn9563(m, 23987756, 0)
	a = m.M
	ak = -61
	bB = Fn9211(m, b, 4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		D = ak
		goto g
	}
	bD = Fn52202(m, b, b+512, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		D = ak
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
	if al == 0 {
		D = ak
		goto g
	}
	o = Fn9385(m, b, 238545)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if o != 0 {
		goto K
	}
	D = -62
g:
	a7 = 23987756
L:
	ba++
	if ba&16383 == 0 {
		base.SpinRelax()
	}
	E = *I(p.Add(a, base.MemoryEA(m, 23987756, 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, 23987756, 4, 4)))
	a8 = 0
	at = E & 2147483647
	if at == 1 {
		goto M
	}
	a9 = E + -1
N:
	if at == 2147483647 {
		goto O
	}
	au = a9
P:
	cc = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, a7, i(0), 4))), base.Ui32(E), base.Ui32(au)))
	if E != cc {
		goto L
	}
	if au != 0 {
		goto r
	}
	if cb != 0 {
		goto Q
	}
	if -1 < E {
		goto r
	}
Q:
	cd = Fn9368(m, a7, at)
	a = m.M
r:
	X = D
	goto f
B:
	by = Fn9478(m, l0)
	a = m.M
	if !(u(by) <= 511) {
		X = -31
		goto f
	}
	bz = Fn9465(m, b, l0)
	a = m.M
	goto o
K:
	aG = 0
	r = Fn52206(m, 16384, aG)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if r == 0 {
		a6 = aG
		goto R
	}
	if u(al) < 5242881 {
		goto s
	}
	bH = Fn9399(m, o, al+-5242880, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto S
	}
	C = -64
h:
	Fn9058(m, r)
	a = m.M
	a6 = C
R:
	b9 = Fn9373(m, o)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	D = a6
	goto g
s:
	aH = Fn9382(m, r, 16384, o)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aH != 0 {
		goto T
	}
	C = 0
	goto h
S:
	bJ = Fn9382(m, r, 16384, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		goto s
	}
	C = -61
	goto h
T:
	c = aH
	am = 0
U:
	aI = 16384
	if c&3 == 0 {
		goto V
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if bM != 10 {
		goto W
	}
	s = c
	t = aI
b:
	O = s
	aQ = t
X:
	bS = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if bS != 10 {
		goto Y
	}
	P = O
Z:
	if P != 0 {
		goto aa
	}
ab:
	e = Fn9382(m, r, 16384, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if e != 0 {
		goto ac
	}
	C = -32
	goto h
ad:
	C = A
	goto h
i:
	a5 = Fn9382(m, r, 16384, o)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if a5 != 0 {
		c = a5
		am = A
		goto U
	}
	goto ad
aa:
	b1 = *I(p.Add(a, k[50]))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 0, 4)))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a3)), 24, 1))))
	if b2&4 != 0 {
		goto ae
	}
	a4 = *I(p.Add(a, v(u(a3))+12))
	if a4 == 0 {
		A = am
		goto i
	}
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 20, 4)))
	b4 = m.T0[b3].(func(*base.Module, i, i) i)(m, c, P-c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	A = b4
	goto i
k:
	P = 0
	goto Z
c:
	if y == 0 {
		goto k
	}
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if bQ == 10 {
		ap = f
		N = g
		goto t
	}
	if u(g) < 4 {
		ap = f
		N = g
		goto t
	}
	L = f
	an = g
af:
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aN = bR ^ 168430090
	aO = -2139062144
	if (16843008-aN|aN)&aO != aO {
		s = L
		t = an
		goto b
	}
	aP = L + 4
	ao = an + -4
	if 3 < u(ao) {
		L = aP
		an = ao
		goto af
	}
	ap = aP
	N = ao
t:
	if N == 0 {
		goto k
	}
	s = ap
	t = N
	goto b
V:
	y = 1
	f = c
	g = aI
	goto c
W:
	aJ = 16383
	G = c + 1
	if G&3 == 0 {
		y = 1
		f = G
		g = aJ
		goto c
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if bN == 10 {
		s = G
		t = aJ
		goto b
	}
	aK = 16382
	H = c + 2
	if H&3 == 0 {
		y = 1
		f = H
		g = aK
		goto c
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	if bO == 10 {
		s = H
		t = aK
		goto b
	}
	aL = 16381
	aM = 3
	K = c + aM
	if K&aM == 0 {
		y = 1
		f = K
		g = aL
		goto c
	}
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bP == 10 {
		s = K
		t = aL
		goto b
	}
	y = 1
	f = c + 4
	g = 16380
	goto c
Y:
	aR = aQ + -1
	if aR != 0 {
		O = O + 1
		aQ = aR
		goto X
	}
	goto k
ac:
	aS = 16384
	if e&3 == 0 {
		goto ag
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if bU != 10 {
		goto ah
	}
	w = e
	x = aS
d:
	W = w
	a0 = x
ai:
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if b0 != 10 {
		goto aj
	}
	a2 = W
ak:
	if a2 == 0 {
		goto ab
	}
	A = am
	goto i
l:
	a2 = 0
	goto ak
e:
	if z == 0 {
		goto l
	}
	bY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if bY == 10 {
		as = h
		V = l
		goto u
	}
	if u(l) < 4 {
		as = h
		V = l
		goto u
	}
	T = h
	aq = l
al:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aX = bZ ^ 168430090
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		w = T
		x = aq
		goto d
	}
	aZ = T + 4
	ar = aq + -4
	if 3 < u(ar) {
		T = aZ
		aq = ar
		goto al
	}
	as = aZ
	V = ar
u:
	if V == 0 {
		goto l
	}
	w = as
	x = V
	goto d
ag:
	z = 1
	h = e
	l = aS
	goto e
ah:
	aT = 16383
	Q = e + 1
	if Q&3 == 0 {
		z = 1
		h = Q
		l = aT
		goto e
	}
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if bV == 10 {
		w = Q
		x = aT
		goto d
	}
	aU = 16382
	R = e + 2
	if R&3 == 0 {
		z = 1
		h = R
		l = aU
		goto e
	}
	bW = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if bW == 10 {
		w = R
		x = aU
		goto d
	}
	aV = 16381
	aW = 3
	S = e + aW
	if S&aW == 0 {
		z = 1
		h = S
		l = aV
		goto e
	}
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	if bX == 10 {
		w = S
		x = aV
		goto d
	}
	z = 1
	h = e + 4
	l = 16380
	goto e
aj:
	a1 = a0 + -1
	if a1 != 0 {
		W = W + 1
		a0 = a1
		goto ai
	}
	goto l
ae:
	b6 = Fn64673(m, c, P-c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	A = b6
	goto i
M:
	a9 = a8
	goto N
O:
	au = a8
	goto P
}
func Fn64678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, H, l, ai, aj, n, ak, al, am, an, K, ao, d, ap, L i
	var o, aq, ar, as, at, au, q, av, aw, ax, ay, az, r, N, aA, aB i
	var O, P, aC, aD, aE, aF, Q, aG, R, aH, aI, aJ, S, aK, aL, aM i
	var T, U, aN, aO, aP, c, aQ, aR, s, V, aS, t, W, e, X, w i
	var aT, aU, aV, Y, f, aW, x, y, aX, aY, z, Z, h, aa, A, ab i
	var C, aZ, D, E, a0, F, G, ac, a1, ad, a2, a3, a4, ae, a5, a6 i
	var a7, af, ag, a8, a9, ba, bb, bc, bd, be, bf, bg, g i
	var bh j
	_, _, _, _ = ax, ba, bd, bf
	ah = m.G0
	b = ah - 1248
	m.G0 = b
	H = 305464
	l = 80582
	ai = Fn9478(m, H)
	a = m.M
	aj = Fn9478(m, l)
	a = m.M
	n = Fn15140(m, b+48, H, ai, l, aj, l, l1)
	a = m.M
	ak = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988028, 1))))
	if ak != 1 {
		goto d
	}
	al = i(*B(p.Add(a, k[17])))
	if al&1 != 0 {
		goto d
	}
	am = Fn15143(m, l0, l3, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		g = 1
		goto b
	}
d:
	K = Fn23976(m, l0, n, l1, 2048)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = K
	if K == 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 100, 4)))
	*I(p.Add(a, u(l2))) = d
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	L = ap + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 344, 4))) = L
	*I(p.Add(a, v(u(d))+340)) = L
	o = *I(p.Add(a, v(u(d))+4))
	if o == 0 {
		q = d
		goto f
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1706, 1))))
	if aq&1 == 0 {
		q = d
		goto f
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 152, 4)))
	m.T0[as].(func(*base.Module, i))(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l2)))
	q = au
f:
	av = Fn28112(m, 23987992, l0, q, 11579528)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto j
	}
	ax = Fn28317(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn24008(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	g = 1
b:
	m.G0 = b + 1248
	return g
a:
	return 0
j:
	r = 0
	if l1 != 11 {
		g = r
		goto b
	}
	N = *I(p.Add(a, u(l2)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 224, 4)))
	if O == 0 {
		g = r
		goto b
	}
	P = *I(p.Add(a, u(N)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 196, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 204, 4)))
	aE = m.T0[O].(func(*base.Module, i, i, i) i)(m, aC, aD, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		g = r
		goto b
	}
	Q = *I(p.Add(a, u(l2)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 32, 4)))
	if R != 0 {
		goto k
	}
	T = 842672
l:
	U = *I(p.Add(a, u(Q)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 196, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 204, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = aO
	*I(p.Add(a, v(u(b))+20)) = aN
	*I(p.Add(a, v(u(b))+16)) = T
	Fn52178(m, 1726, 0, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = Fn9626(m, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = 0
	V = Fn64572(m, aR, 65536, s, s)
	a = m.M
	if V == s {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = 2
m:
	aS = *I(p.Add(a, u(c)))
	t = 0
	W = Fn64572(m, aS, 2, t, t)
	a = m.M
	if W == t {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = 10929
n:
	e = 66
o:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[51]))), 0, 1))))
	if X == 47 {
		goto g
	}
	if X == 92 {
		goto g
	}
	e = e + -1
	goto o
k:
	aH = 0
	aI = *I(p.Add(a, k[18]))
	aJ = *I(p.Add(a, k[19]))
	if aJ < aH {
		goto p
	}
	S = 17821000
q:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(S+aK<<2)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	T = aM
	goto l
p:
	S = aI
	goto q
g:
	w = 0
	if j(1)<<(uint(base.I64_extend_i32_u(e+-3))%64)&288230444875907072 == 0 {
		f = w
		goto c
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[52]))), 0, 1))))
	if aT != 112 {
		f = w
		goto c
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[53]))), 0, 1))))
	if aU != 108 {
		f = w
		goto c
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[54]))), 0, 1))))
	if aV == 95 {
		goto r
	}
	Y = 0
s:
	f = Y
c:
	if f == 0 {
		goto h
	}
	aW = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, aW, 512, x, x)
	a = m.M
	if y == x {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = f
	aX = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = aX
h:
	aY = *I(p.Add(a, u(c)))
	z = 0
	Z = Fn64572(m, aY, 128, z, z)
	a = m.M
	if Z == z {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 212
t:
	h = 62
u:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[54]))), 0, 1))))
	if aa == 47 {
		goto i
	}
	if aa == 92 {
		goto i
	}
	A = -1
	ab = h + A
	if ab != A {
		h = ab
		goto u
	}
	C = A
v:
	aZ = *I(p.Add(a, u(c)))
	D = 0
	E = Fn64572(m, aZ, 64, D, D)
	a = m.M
	if E == D {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = 61 - C
	*I(p.Add(a, u(E))) = C + 509325
w:
	a0 = *I(p.Add(a, u(c)))
	F = 0
	G = Fn64572(m, a0, 256, F, F)
	a = m.M
	if G == F {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 20
	*I(p.Add(a, u(G))) = 413821
x:
	ac = *I(p.Add(a, u(l2)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 32, 4)))
	if ad != 0 {
		goto y
	}
	af = 842672
z:
	ag = *I(p.Add(a, u(ac)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 196, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 204, 4)))
	*I(p.Add(a, v(u(b))+8)) = a9
	*I(p.Add(a, v(u(b))+4)) = a8
	*I(p.Add(a, u(b))) = af
	ba = Fn9627(m, c, 10929, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto A
	}
	bf = Fn9629(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
r:
	Y = 305676
	goto s
A:
	bc = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bd = Fn9629(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	{
		m.ExcTag = u(bc)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
i:
	C = h
	goto v
y:
	a2 = 0
	a3 = *I(p.Add(a, k[18]))
	a4 = *I(p.Add(a, k[19]))
	if a4 < a2 {
		goto B
	}
	ae = 17821000
C:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae+a5<<2)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	af = a7
	goto z
B:
	ae = a3
	goto C
}
func Fn65605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, G, d, f, e, k, w, aa, ab, ac, J, ad, K, ae, af i
	var ag, x, ah, ai, aj, b, c, l, y, ak, L, al, N, am, an, z i
	var ao, ap, aq, j, n, O, P, Q, R, T, U, ar, as, at, au, av i
	var A, aw, ax, ay, az, aI, aA, aB, aJ, o, aK, aC, aD, aL, C, aE i
	var D, E, q, r, V, s, t, aM, W, X, Y, Z, aF, aG, aH, F i
	_ = aM
	g = l3 + l4
	h = l1 + l2
	if l2 == 0 {
		q = l1
		r = l3
		goto c
	}
	if l4 == 0 {
		q = l1
		r = l3
		goto c
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	d = l1
	f = 0
	e = l3
i:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = k & 255
	if k <= -1 {
		goto j
	}
	b = w
	c = 1
a:
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = l & 255
	if -1 < l {
		j = y
		n = 1
		goto e
	}
	if 4294967263 < u(l) {
		goto k
	}
	if u(l) < 4294967234 {
		goto b
	}
	if u(g) < u(e+2) {
		goto b
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if ak&192 != 128 {
		goto b
	}
	j = ak&63 | y<<6&1984
	n = 2
e:
	if c < 1 {
		goto b
	}
	if n != 0 {
		goto l
	}
b:
	O = g - e
	P = h - d
	if O < P {
		goto m
	}
	Q = P
n:
	R = 0
	if Q == R {
		A = R
		goto f
	}
	T = d
	U = e
	ar = Q
o:
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if as != at {
		goto p
	}
	au = 1
	av = ar + -1
	if av != 0 {
		T = T + au
		U = U + au
		ar = av
		goto o
	}
	A = R
f:
	if A != 0 {
		goto q
	}
	aw = P - O
r:
	return aw
c:
	V = 0
	s = h - q
	t = g - r
	if s == t {
		F = V
		goto d
	}
	aM = base.B2i32(u(s) < u(t))
	if u(s) < u(t) {
		goto s
	}
	W = q
t:
	if u(s) < u(t) {
		goto u
	}
	X = h
v:
	if u(X) <= u(W) {
		F = V
		goto d
	}
	if u(s) < u(t) {
		goto w
	}
	Y = 1
x:
	Z = W
y:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aF != 32 {
		goto z
	}
	aG = Z + 1
	if aG == X {
		F = V
		goto d
	}
	Z = aG
	goto y
A:
	q = E
	r = D
	goto c
j:
	if 4294967263 < u(k) {
		goto B
	}
	aa = 0
	if u(k) < 4294967234 {
		b = f
		c = aa
		goto a
	}
	if u(d+2) <= u(h) {
		goto C
	}
	b = f
	c = -102
	goto a
B:
	if 4294967279 < u(k) {
		goto D
	}
	if u(d+3) <= u(h) {
		goto E
	}
	b = f
	c = -103
	goto a
C:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if ab&192 != 128 {
		b = f
		c = aa
		goto a
	}
	b = ab&63 | w<<6&1984
	c = 2
	goto a
D:
	if u(d+4) <= u(h) {
		goto F
	}
	b = f
	c = -104
	goto a
E:
	ac = 0
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))))
	if J&49344 != 32896 {
		b = f
		c = ac
		goto a
	}
	ad = w << 12 & 61440
	K = ad | J<<6&4032
	ae = K | i(u(J)>>8)&63
	if u(K) < 2048 {
		b = ae
		c = ac
		goto a
	}
	if u(ad) < 57344 {
		goto G
	}
	af = 3
H:
	if 55295 < u(K) {
		goto I
	}
	ag = 3
J:
	b = ae
	c = ag
	goto a
G:
	af = 0
	goto H
I:
	ag = af
	goto J
F:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x&-1061109512 != -2139062032 {
		b = f
		c = 0
		goto a
	}
	ah = 4
	ai = x<<(uint(ah)%32)&258048 | w<<18&1835008
	if u(ai+-1114112) < 4293918720 {
		goto K
	}
	aj = ah
L:
	b = i(u(x)>>10)&4032 | i(u(x)>>24)&63 | ai
	c = aj
	goto a
K:
	aj = 0
	goto L
l:
	ax = *I(p.Add(a, v(u(l0))+12))
	ay = 65533
	az = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if u(az) < u(b) {
		o = ay
		goto g
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(aI+i(u(b)>>6)&67108860)), 0, 4)))
	if aA != 0 {
		goto M
	}
	o = b
g:
	if u(az) < u(j) {
		C = ay
		goto h
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(j)>>6)&32764)), 0, 4)))
	if aC != 0 {
		goto N
	}
	C = j
h:
	if o == C {
		goto O
	}
	if u(C) < u(o) {
		goto P
	}
	aE = -1
Q:
	return aE
k:
	if 4294967279 < u(l) {
		goto R
	}
	if u(g) < u(e+3) {
		goto b
	}
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))))
	if L&49344 != 32896 {
		goto b
	}
	al = y << 12 & 61440
	N = al | L<<6&4032
	if u(N) < 2048 {
		goto b
	}
	if u(al) < 57344 {
		goto S
	}
	am = 3
T:
	if 55295 < u(N) {
		goto U
	}
	an = 3
V:
	j = N | i(u(L)>>8)&63
	n = an
	goto e
R:
	if u(g) < u(e+4) {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z&-1061109512 != -2139062032 {
		goto b
	}
	ao = 4
	ap = z<<(uint(ao)%32)&258048 | y<<18&1835008
	if u(ap+-1114112) < 4293918720 {
		goto W
	}
	aq = ao
X:
	j = i(u(z)>>10)&4032 | i(u(z)>>24)&63 | ap
	n = aq
	goto e
S:
	am = 0
	goto T
U:
	an = am
	goto V
W:
	aq = 0
	goto X
m:
	Q = O
	goto n
p:
	A = as - at
	goto f
q:
	aw = A
	goto r
M:
	if ax&32768 != 0 {
		goto Y
	}
	aB = 8
Z:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aA+b&255*12+aB)), 0, 4)))
	o = aJ
	goto g
Y:
	aB = 4
	goto Z
N:
	if ax&32768 != 0 {
		goto aa
	}
	aD = 8
ab:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aC+j&255*12+aD)), 0, 4)))
	C = aL
	goto h
aa:
	aD = 4
	goto ab
O:
	D = e + n
	E = d + c
	if u(h) <= u(E) {
		q = E
		r = D
		goto c
	}
	if u(D) < u(g) {
		d = E
		f = o
		e = D
		goto i
	}
	goto A
P:
	aE = 1
	goto Q
d:
	return F
s:
	W = r
	goto t
u:
	X = g
	goto v
w:
	Y = -1
	goto x
z:
	if u(aF) < 32 {
		goto ac
	}
	aH = Y
ad:
	F = aH
	goto d
ac:
	aH = 0 - Y
	goto ad
}
func Fn66522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, U, aJ, D, V, aK, W, F, aL, X, aM, aN, g, j, Y, Z i
	var d, aO, aP, aQ, aR, aS, aT, aa, aU, aV, aW, ab, aX, G, J, aY i
	var ac, aZ, a0, l, n, ad, ae, e, a1, a2, a3, a4, a5, a6, af, a7 i
	var a8, a9, K, r, s, y, c, ba, bb, bc, L, N, t, ag, bd, ah i
	var be, ai, bf, aj, bg, ak, bh, al, bi, am, bj, an, bk, w, ao, E i
	var O, x, bl, ap, bm, aq, ar, bn, as, at, bo, au, bp, bq, br, bs i
	var bt, bu, av, bv, bw, z, A, bx, P, aw, ax, ay, C, by, az, aA i
	var bz, aB, bA, aC, bB, bC, bD, bE, aD, bF, bG, aE, Q, R, bH, aF i
	var bI, o, q, aG, aH, f, bJ, bK, bL, bM, bN, bO, aI, bP, bQ, bR i
	var S i
	T = l0 + 148
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if u(U) < 259 {
		goto h
	}
	*I(p.Add(a, v(u(l0))+96)) = 0
	aJ = *I(p.Add(a, v(u(l0))+108))
	K = U
	r = aJ
i:
	s = *I(p.Add(a, v(u(l0))+56))
	if r != 0 {
		goto j
	}
	z = 0
	A = s
b:
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	P = bx
	aw = z
	ax = A
k:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+aw)), 0, 1))))
	C = 1
	*I(p.Add(a, v(u(l0))+v(k[55]))) = P + C
	by = *I(p.Add(a, v(u(l0))+v(k[56])))
	az = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(by+P)), 0, 1))) = b(az)
	aA = *I(p.Add(a, v(u(l0))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = aA + C
	bz = *I(p.Add(a, v(u(l0))+v(k[56])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aA+bz)), 0, 1))) = b(az)
	aB = *I(p.Add(a, v(u(l0))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = aB + C
	bA = *I(p.Add(a, v(u(l0))+v(k[56])))
	*B(p.Add(a, base.MemoryEA(m, v(u(aB+bA)), 0, 1))) = b(ay)
	aC = T + ay<<2
	bB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 2))))
	bC = bB + C
	*H(p.Add(a, u(aC))) = h(bC)
	bD = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(l0))+116)) = bD + -1
	bE = *I(p.Add(a, v(u(l0))+108))
	aD = bE + C
	*I(p.Add(a, v(u(l0))+108)) = aD
	bF = *I(p.Add(a, v(u(l0))+v(k[55])))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5796, 4)))
	if bF != bG {
		goto c
	}
	aE = aD
l:
	Q = 0
	R = *I(p.Add(a, v(u(l0))+92))
	if R < Q {
		aF = Q
		goto m
	}
	bH = *I(p.Add(a, v(u(l0))+56))
	aF = bH + R
m:
	Fn66541(m, l0, aF, aE-R, 0)
	a = m.M
	bI = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = bI
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	Fn66539(m, q)
	a = m.M
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 20, 4)))
	aH = *I(p.Add(a, v(u(o))+16))
	if u(aG) < u(aH) {
		goto n
	}
	f = aH
o:
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto p
	}
	bJ = *I(p.Add(a, v(u(o))+12))
	bK = *I(p.Add(a, v(u(q))+16))
	base.MemoryCopy(m, bJ, bK, f)
p:
	bL = *I(p.Add(a, v(u(o))+12))
	*I(p.Add(a, v(u(o))+12)) = bL + f
	bM = *I(p.Add(a, v(u(q))+16))
	*I(p.Add(a, v(u(q))+16)) = bM + f
	bN = *I(p.Add(a, v(u(o))+20))
	*I(p.Add(a, v(u(o))+20)) = bN + f
	bO = *I(p.Add(a, v(u(o))+16))
	*I(p.Add(a, v(u(o))+16)) = bO - f
	aI = *I(p.Add(a, v(u(q))+20))
	*I(p.Add(a, v(u(q))+20)) = aI - f
	if aI != f {
		goto d
	}
	bP = *I(p.Add(a, v(u(q))+8))
	*I(p.Add(a, v(u(q))+16)) = bP
d:
	bQ = *I(p.Add(a, u(l0)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 16, 4)))
	if bR != 0 {
		goto c
	}
	S = Q
e:
	return S
h:
	Fn66516(m, l0)
	a = m.M
	D = *I(p.Add(a, v(u(l0))+116))
	if l1 != 0 {
		goto q
	}
	if !(259 <= u(D)) {
		return 0
	}
q:
	if D == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l0))+96)) = 0
	V = *I(p.Add(a, v(u(l0))+108))
	if 2 < u(D) {
		K = D
		r = V
		goto i
	}
	aK = *I(p.Add(a, v(u(l0))+56))
	z = V
	A = aK
	goto b
r:
	W = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5812, 4))) = W
	if l1 != 4 {
		goto s
	}
	F = *I(p.Add(a, v(u(l0))+92))
	if F < 0 {
		X = W
		goto t
	}
	aL = *I(p.Add(a, v(u(l0))+56))
	X = aL + F
t:
	aM = *I(p.Add(a, v(u(l0))+108))
	Fn66541(m, l0, X, aM-F, 1)
	a = m.M
	aN = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = aN
	g = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	Fn66539(m, j)
	a = m.M
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 20, 4)))
	Z = *I(p.Add(a, v(u(g))+16))
	if u(Y) < u(Z) {
		goto u
	}
	d = Z
v:
	if d == 0 {
		goto f
	}
	if d == 0 {
		goto w
	}
	aO = *I(p.Add(a, v(u(g))+12))
	aP = *I(p.Add(a, v(u(j))+16))
	base.MemoryCopy(m, aO, aP, d)
w:
	aQ = *I(p.Add(a, v(u(g))+12))
	*I(p.Add(a, v(u(g))+12)) = aQ + d
	aR = *I(p.Add(a, v(u(j))+16))
	*I(p.Add(a, v(u(j))+16)) = aR + d
	aS = *I(p.Add(a, v(u(g))+20))
	*I(p.Add(a, v(u(g))+20)) = aS + d
	aT = *I(p.Add(a, v(u(g))+16))
	*I(p.Add(a, v(u(g))+16)) = aT - d
	aa = *I(p.Add(a, v(u(j))+20))
	*I(p.Add(a, v(u(j))+20)) = aa - d
	if aa != d {
		goto f
	}
	aU = *I(p.Add(a, v(u(j))+8))
	*I(p.Add(a, v(u(j))+16)) = aU
f:
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 16, 4)))
	if aW != 0 {
		goto x
	}
	ab = 2
y:
	return ab
s:
	aX = *I(p.Add(a, v(u(l0))+v(k[55])))
	if aX == 0 {
		goto z
	}
	G = 0
	J = *I(p.Add(a, v(u(l0))+92))
	if J < G {
		ac = G
		goto A
	}
	aY = *I(p.Add(a, v(u(l0))+56))
	ac = aY + J
A:
	aZ = *I(p.Add(a, v(u(l0))+108))
	Fn66541(m, l0, ac, aZ-J, 0)
	a = m.M
	a0 = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+92)) = a0
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	Fn66539(m, n)
	a = m.M
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	ae = *I(p.Add(a, v(u(l))+16))
	if u(ad) < u(ae) {
		goto B
	}
	e = ae
C:
	if e == 0 {
		goto g
	}
	if e == 0 {
		goto D
	}
	a1 = *I(p.Add(a, v(u(l))+12))
	a2 = *I(p.Add(a, v(u(n))+16))
	base.MemoryCopy(m, a1, a2, e)
D:
	a3 = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, v(u(l))+12)) = a3 + e
	a4 = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(n))+16)) = a4 + e
	a5 = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, v(u(l))+20)) = a5 + e
	a6 = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+16)) = a6 - e
	af = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, v(u(n))+20)) = af - e
	if af != e {
		goto g
	}
	a7 = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(n))+16)) = a7
g:
	a8 = *I(p.Add(a, u(l0)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 16, 4)))
	if a9 == 0 {
		S = G
		goto e
	}
z:
	S = 1
	goto e
u:
	d = Y
	goto v
x:
	ab = 3
	goto y
B:
	e = ad
	goto C
j:
	y = s + r
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+-1)), 0, 1))))
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if c != ba {
		z = r
		A = s
		goto b
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 1, 1))))
	if c != bb {
		z = r
		A = s
		goto b
	}
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 2, 1))))
	if c != bc {
		z = r
		A = s
		goto b
	}
	L = 2
	N = r
E:
	t = s + N
	ag = t + 3
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if c != bd {
		w = ag
		goto a
	}
	ah = t + 4
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	if c != be {
		w = ah
		goto a
	}
	ai = t + 5
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if c != bf {
		w = ai
		goto a
	}
	aj = t + 6
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if c != bg {
		w = aj
		goto a
	}
	ak = t + 7
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	if c != bh {
		w = ak
		goto a
	}
	al = t + 8
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if c != bi {
		w = al
		goto a
	}
	am = t + 9
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 1))))
	if c != bj {
		w = am
		goto a
	}
	an = N + 8
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+10)), 0, 1))))
	if c != bk {
		goto F
	}
	if u(L) < 250 {
		L = L + 8
		N = an
		goto E
	}
F:
	w = s + an + 2
a:
	ao = w - (y + 258) + 258
	if u(ao) < u(K) {
		goto G
	}
	E = K
H:
	*I(p.Add(a, v(u(l0))+96)) = E
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5792, 4)))
	if u(E) < 3 {
		P = O
		aw = r
		ax = s
		goto k
	}
	x = 1
	*I(p.Add(a, v(u(l0))+v(k[55]))) = O + x
	bl = *I(p.Add(a, v(u(l0))+v(k[56])))
	*B(p.Add(a, base.MemoryEA(m, v(u(bl+O)), 0, 1))) = b(x)
	ap = *I(p.Add(a, v(u(l0))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = ap + x
	bm = *I(p.Add(a, v(u(l0))+v(k[56])))
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ap+bm)), 0, 1))) = b(aq)
	ar = *I(p.Add(a, v(u(l0))+v(k[55])))
	*I(p.Add(a, v(u(l0))+v(k[55]))) = ar + x
	bn = *I(p.Add(a, v(u(l0))+v(k[56])))
	as = E + -3
	*B(p.Add(a, base.MemoryEA(m, v(u(ar+bn)), 0, 1))) = b(as)
	at = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = aq
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(as&255)), 14744864, 1))))
	au = bo<<2 + T + 1028
	bp = i(*H(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 2))))
	bq = bp + x
	*H(p.Add(a, u(au))) = h(bq)
	br = i(*H(p.Add(a, v(u(l0))+2440)))
	bs = br + x
	*H(p.Add(a, v(u(l0))+2440)) = h(bs)
	bt = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, v(u(l0))+116)) = bt - at
	bu = *I(p.Add(a, v(u(l0))+108))
	av = at + bu
	*I(p.Add(a, v(u(l0))+108)) = av
	bv = *I(p.Add(a, v(u(l0))+v(k[55])))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5796, 4)))
	if bv != bw {
		goto c
	}
	aE = av
	goto l
G:
	E = ao
	goto H
n:
	f = aG
	goto o
}
