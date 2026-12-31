package p203

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p202"
	"sync/atomic"
	p "unsafe"
)

func Fn483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var am, an, y, ao, z, A, e, b, ap, c, C, aq, f, g, D, E i
	var F, G, K, L, k, l, N, O, P, Q, R, S, n, o, T, U i
	var V, W, X, Y, q, r, Z, aa, ab, ac, ad, ae, s, t, af, ag i
	var ah, ai, aj, ak, d, al, ar, as, at, au, av, w, aw, x, ax i
	var ay, az, aA, aB, aC, aD, aE, aF j
	if u(l6) < 65536 {
		goto e
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 530851, 447, 313918)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 20, 524550, y, y)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return 0
e:
	z = 0
	if l7 != 0 {
		goto f
	}
	A = z
g:
	e = l4 + A + 64
	b = Fn3730(m, e, 530851, 461)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if b == 0 {
		x = z
		goto d
	}
	if l4 == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l3, l4)
h:
	c = b + l4
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l0+280)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ay
	az = *J(p.Add(a, base.MemoryEA(m, v(u(l0+272)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = az
	aA = *J(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = aA
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aB
	aC = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = aC
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = aD
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l0+240)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = aE
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = aF
	if l7 == 0 {
		goto c
	}
	C = 8
	aq = l6<<(uint(C)%32) | i(u(l6&65280)>>(uint(C)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 2))) = h(aq)
	if l5 != 0 {
		goto i
	}
	if l6 == 0 {
		goto c
	}
i:
	if l6 == 0 {
		goto c
	}
	base.MemoryCopy(m, c+66, l5, l6)
c:
	f = b
	g = 483292
	D = 15
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if E != F {
		goto k
	}
	G = 1
	K = D + -1
	if K != 0 {
		f = f + G
		g = g + G
		D = K
		goto j
	}
	L = 0
l:
	if L == 0 {
		goto b
	}
	k = b
	l = 483308
	N = 15
m:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if O != P {
		goto n
	}
	Q = 1
	R = N + -1
	if R != 0 {
		k = k + Q
		l = l + Q
		N = R
		goto m
	}
	S = 0
o:
	if S == 0 {
		goto b
	}
	n = b
	o = 93139
	T = 13
p:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if U != V {
		goto q
	}
	W = 1
	X = T + -1
	if X != 0 {
		n = n + W
		o = o + W
		T = X
		goto p
	}
	Y = 0
r:
	if Y == 0 {
		goto b
	}
	q = b
	r = 93130
	Z = 22
s:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aa != ab {
		goto t
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		q = q + ac
		r = r + ac
		Z = ad
		goto s
	}
	ae = 0
u:
	if ae == 0 {
		goto b
	}
	s = b
	t = 285540
	af = 13
v:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if ag != ah {
		goto w
	}
	ai = 1
	aj = af + -1
	if aj != 0 {
		s = s + ai
		t = t + ai
		af = aj
		goto v
	}
	ak = 0
x:
	if ak == 0 {
		goto b
	}
	d = 0
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	as = Fn480(m, l0, b, e, d, d, d, d, d, d, al+72, ar, l1, l2, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = as
d:
	Fn3736(m, b, e, 530851, 521)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		return x
	}
a:
	return 0
f:
	A = l6 + 2
	goto g
b:
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 530851, 519, 313918)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 20, 367, w, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = w
	goto d
k:
	L = E - F
	goto l
n:
	S = O - P
	goto o
q:
	Y = U - V
	goto r
t:
	ae = aa - ab
	goto u
w:
	ak = ag - ah
	goto x
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, G, d, l, H, J, n, K, L, o, N, q, x, O, P, Q i
	var r, R, S, y, T, U, s, h, V, W, z, X, Y, e, j, t i
	var Z, f, aa, ab, ac, ad, g, ae, A, C, D, af, ag, ah, E, ai i
	var aj, ak, F, al, c i
	w = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = w
	l = l2 & 32768
	H = Fn3774(m, l1, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	if l2&384 == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if n != 0 {
		goto i
	}
j:
	if n != 0 {
		goto e
	}
h:
	if l != 0 {
		c = w
		goto b
	}
	Fn2571(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn2573(m, 523407, 821, 129999)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 80, 786691, o, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = o
b:
	m.G0 = d + 16
	return c
e:
	q = 0
	if l2&128 == q {
		z = q
		goto f
	}
	x = Fn933(m, l0, d+12, d+8, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x == 0 {
		goto k
	}
	if l != 0 {
		c = 0
		goto b
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 523407, 829, 129999)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, x, r, r)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = r
		goto b
	}
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 2
	goto j
f:
	X = Fn797(m, l0, l2, l1, l3, l4, z)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		c = q
		goto b
	}
	e = 0
	j = l0 + 2028
l:
	if e == 928 {
		goto m
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[0]))), 0, 4)))
	Z = *I(p.Add(a, v(u(d))+8))
	f = 0
	if l2&t == f {
		g = f
		goto c
	}
	aa = Fn714(m, l0, t, l2)
	a = m.M
	if aa == 0 {
		g = f
		goto c
	}
	if t&32 == 0 {
		goto g
	}
	if l2&128 == 0 {
		goto g
	}
	if Z < 772 {
		g = f
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 116, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 40, 4)))
	if ad&8 != 0 {
		g = f
		goto c
	}
g:
	g = 1
c:
	if g == 0 {
		goto d
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if ae != 0 {
		goto n
	}
	A = 24
o:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A+e+i(k[1]))), 0, 4)))
	if C == 0 {
		goto d
	}
	D = m.T0[C].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	switch D {
	case 0:
		c = D
		goto b
	case 1:
		goto p
	default:
	}
d:
	e = e + 32
	j = j + 1
	goto l
k:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	y = S + 68
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	s = U
	h = T + 12
q:
	if s != 0 {
		V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		*I(p.Add(a, u(h))) = V & -4
		s = s + -1
		h = h + 36
		goto q
	}
	W = *I(p.Add(a, v(u(d))+8))
	z = W
	goto f
m:
	E = Fn3775(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if E|l == 0 {
		goto r
	}
	c = base.B2i32(E != 0)
	goto b
n:
	A = 20
	goto o
p:
	if l2&24704 == 0 {
		goto d
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	ah = ag | 2
	*B(p.Add(a, u(j))) = b(ah)
	goto d
r:
	Fn2571(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn2573(m, 523407, 872, 129999)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	F = 0
	Fn863(m, l0, 80, 786691, F, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, o, q, r, s, t, w, x, y, z, g, h, A, j, C i
	var D, E, F, G, k, H, d, J, K, L, N, O, P, Q, R, S i
	var T, l, U, V, n, e, W, X, Y, Z, aa, ab, ac, ad, ae, af i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, b i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4))) = c
	f = *I(p.Add(a, v(u(l0))+116))
	switch f + -13 {
	case 0:
		goto i
	case 1, 2, 4, 6:
		goto a
	case 3:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	default:
	}
	if f != 47 {
		goto a
	}
	ak = Fn872(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 1 {
		goto e
	}
	am = Fn585(m, l0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		b = c
		goto c
	}
a:
	b = 2
c:
	return b
d:
	ao = *I(p.Add(a, v(u(l0))+12))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 116, 4)))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 1))))
	if aq&8 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2008, 4))) = 1
	goto a
e:
	return 4
l:
	S = Fn872(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 1 {
		goto m
	}
	return 5
k:
	g = *I(p.Add(a, v(u(l0))+12))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 116, 4)))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 1))))
	if A&8 != 0 {
		goto f
	}
	j = *I(p.Add(a, u(g)))
	if j < 772 {
		goto f
	}
	if j != 65536 {
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1840, 4)))
	if C == 1 {
		goto a
	}
	D = *I(p.Add(a, v(u(l0))+164))
	if D != 2 {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if E == 0 {
		goto g
	}
	F = Fn583(m, l0, 82)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto a
	}
	return 0
j:
	y = Fn880(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto a
	}
	b = c
	goto c
i:
	o = *I(p.Add(a, v(u(l0))+164))
	if o != 2 {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3708, 4)))
	if q == 0 {
		goto h
	}
	r = i(*B(p.Add(a, v(u(l0))+1986)))
	if r&16 != 0 {
		goto d
	}
	s = Fn583(m, l0, 82)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = c
		goto c
	}
	goto d
h:
	w = Fn872(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto d
	}
	goto e
b:
	return 0
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1880, 4)))
	H = *I(p.Add(a, v(u(l0))+604))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 708, 4))) = H
	d = 0
	*I(p.Add(a, v(u(k))+704)) = d
	J = *I(p.Add(a, u(h)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		b = d
		goto c
	}
	N = *I(p.Add(a, v(u(l0))+12))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	Q = m.T0[P].(func(*base.Module, i, i) i)(m, l0, 18)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q != 0 {
		goto a
	}
	b = d
	goto c
m:
	l = *I(p.Add(a, v(u(l0))+12))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 116, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 1))))
	if V&8 != 0 {
		goto a
	}
	n = *I(p.Add(a, u(l)))
	if n < 772 {
		goto a
	}
	if n == 65536 {
		goto a
	}
	e = 0
	W = Fn947(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		b = e
		goto c
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2284, 4)))
	if Y == 4 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+12))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 116, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, 274)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		b = e
		goto c
	}
	ae = i(*B(p.Add(a, v(u(l0))+221)))
	if ae&32 == 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+12))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 116, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, l0, 273)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		goto a
	}
	b = e
	goto c
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, O, t, aO, aP, aQ, P, Q, R, S, T, U, V, w, k, W i
	var aR, aS, aT, X, Y, Z, aa, ab, A, aU, ac, C, aV, aW, aX, aY i
	var aZ, ad, ae, a0, a1, a2, a3, a4, d, af, D, a5, ag, ah, e, a6 i
	var ai, aj, f, ak, a7, l, al, am, n, a8, o, an, ao, q, a9, r i
	var ap, aq, ar, s, ba, as, g, b, c, bb, x, E, bc, at, au, av i
	var F, G, y, h, j, z, aw, bd, ax, ay, az, aA, aB, aC, be, aD i
	var aE, bf, bg, bh, bi, aF, aG, aH, bj, aI, aJ, bk, J, K, bl, bm i
	var L, bn, aK, aL, aM, bo, bp, N i
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	if O != 65536 {
		goto p
	}
	V = 9375136
q:
	w = V
r:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if k != 0 {
		goto s
	}
	return 0
p:
	if O == 131071 {
		goto t
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if l1 == t {
		T = 0
		goto j
	}
	aO = *I(p.Add(a, v(u(l0))+12))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 116, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aP)), 40, 1))))
	if aQ&8 != 0 {
		goto u
	}
	if l1 < t {
		goto v
	}
	P = 1
w:
	U = P
x:
	return base.B2i32(U == 0)
t:
	V = 9375216
	goto q
j:
	U = T
	goto x
u:
	if l1 == 256 {
		goto y
	}
	Q = l1
z:
	if t == 256 {
		goto A
	}
	R = t
B:
	if R < Q {
		goto C
	}
	S = 1
D:
	T = S
	goto j
v:
	P = -1
	goto w
y:
	Q = 65280
	goto z
A:
	R = 65280
	goto B
C:
	S = -1
	goto D
s:
	W = 0
	if l1 == k {
		ab = W
		goto k
	}
	aR = *I(p.Add(a, v(u(l0))+12))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 116, 4)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(aS)), 40, 1))))
	if aT&8 != 0 {
		goto E
	}
	if l1 < k {
		goto F
	}
	X = 1
G:
	A = X
H:
	if 0 < A {
		N = W
		goto g
	}
	if A != 0 {
		goto c
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if aU != 0 {
		goto I
	}
	ac = 4
J:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(w+ac)), 0, 4)))
	if C == 0 {
		goto c
	}
	aV = m.T0[C].(func(*base.Module) i)(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	aX = Fn935(m, l0, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	if aX != 0 {
		goto c
	}
	if l1 != 772 {
		goto a
	}
	aZ = *I(p.Add(a, v(u(l0))+60))
	if aZ == 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+4))
	if ad == 0 {
		goto c
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2264, 4)))
	if ae == 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 328, 4)))
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 328, 4)))
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, v(u(l0))+1956))
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, v(u(l0))+1768))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 52, 4)))
	if a4 != 0 {
		goto a
	}
	d = 0
l:
	af = *I(p.Add(a, v(u(l0))+184))
	if u(af) <= u(d) {
		goto c
	}
	D = d + -2
	if 4 < u(D) {
		goto m
	}
	if i(base.Ui32(i(29))>>(uint(D&255)%32))&1 == 0 {
		goto m
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(D<<2)), 9375348, 4)))
	d = a5
	goto l
c:
	w = w + 12
	goto r
g:
	return N
k:
	A = ab
	goto H
E:
	if l1 == 256 {
		goto K
	}
	Y = l1
L:
	if k == 256 {
		goto M
	}
	Z = k
N:
	if Z < Y {
		goto O
	}
	aa = 1
P:
	ab = aa
	goto k
F:
	X = -1
	goto G
K:
	Y = 65280
	goto L
M:
	Z = 65280
	goto N
O:
	aa = -1
	goto P
I:
	ac = 8
	goto J
e:
	return 0
a:
	aM = 1
	if l2 == 0 {
		N = aM
		goto g
	}
	bo = m.T0[C].(func(*base.Module) i)(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = bo
	N = aM
	goto g
m:
	if d < 0 {
		goto f
	}
	if af <= d {
		goto f
	}
	ag = *I(p.Add(a, v(u(l0))+60))
	if ag != 0 {
		goto Q
	}
	ah = 3760
R:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0+ah)), 0, 4)))
	if e != 0 {
		goto S
	}
	a6 = *I(p.Add(a, v(u(l0))+1768))
	aA = a6
T:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	aC = aB + d*20
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 4)))
	if be == 0 {
		goto f
	}
	aD = aC + 4
	aE = aB
U:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	if bf == 0 {
		goto f
	}
	if d != 3 {
		goto a
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 64, 4)))
	bh = Fn526(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto e
	}
	aF = *I(p.Add(a, v(u(l0))+1768))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 36, 4)))
	if aG == 0 {
		goto V
	}
	aI = aF + 40
	aJ = aG
W:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	J = bk
	K = aJ
X:
	if J != 0 {
		goto Y
	}
	aL = 0
Z:
	if aL != 0 {
		goto a
	}
f:
	d = d + 1
	goto l
S:
	ai = *I(p.Add(a, v(u(l0))+1768))
	if ag != 0 {
		goto aa
	}
	aj = 3764
ab:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aj)), 0, 4)))
	ak = 0
	if e&3 == ak {
		goto n
	}
	if f == 0 {
		goto n
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a7 != 2 {
		goto ac
	}
	h = e
	j = f
d:
	z = h
	aw = j
ad:
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	if bd != 2 {
		goto ae
	}
	ay = z
af:
	if ay == 0 {
		aA = ai
		goto T
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 20, 4)))
	aD = az + d*20 + 4
	aE = az
	goto U
Q:
	ah = 3768
	goto R
aa:
	aj = 3772
	goto ab
h:
	ay = 0
	goto af
b:
	if g == 0 {
		goto h
	}
	bb = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if bb == 2 {
		G = b
		y = c
		goto o
	}
	if u(c) < 4 {
		G = b
		y = c
		goto o
	}
	x = b
	E = c
ag:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	at = bc ^ 33686018
	au = -2139062144
	if (16843008-at|at)&au != au {
		h = x
		j = E
		goto d
	}
	av = x + 4
	F = E + -4
	if 3 < u(F) {
		x = av
		E = F
		goto ag
	}
	G = av
	y = F
o:
	if y == 0 {
		goto h
	}
	h = G
	j = y
	goto d
n:
	g = base.B2i32(f != ak)
	b = e
	c = f
	goto b
ac:
	l = f + -1
	al = 0
	am = base.B2i32(l != al)
	n = e + 1
	if n&3 == al {
		g = am
		b = n
		c = l
		goto b
	}
	if l == 0 {
		g = am
		b = n
		c = l
		goto b
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if a8 == 2 {
		h = n
		j = l
		goto d
	}
	o = f + -2
	an = 0
	ao = base.B2i32(o != an)
	q = e + 2
	if q&3 == an {
		g = ao
		b = q
		c = o
		goto b
	}
	if o == 0 {
		g = ao
		b = q
		c = o
		goto b
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if a9 == 2 {
		h = q
		j = o
		goto d
	}
	r = f + -3
	ap = 0
	aq = base.B2i32(r != ap)
	ar = 3
	s = e + ar
	if s&ar == ap {
		g = aq
		b = s
		c = r
		goto b
	}
	if r == 0 {
		g = aq
		b = s
		c = r
		goto b
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if ba == 2 {
		h = s
		j = r
		goto d
	}
	as = f + -4
	g = base.B2i32(as != 0)
	b = e + 4
	c = as
	goto b
ae:
	ax = aw + -1
	if ax != 0 {
		z = z + 1
		aw = ax
		goto ad
	}
	goto h
V:
	aH = *I(p.Add(a, v(u(l0))+4))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 840, 4)))
	aI = aH + 832
	aJ = bj
	goto W
Y:
	bl = *I(p.Add(a, v(u(l0))+4))
	bm = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	L = Fn520(m, bl, bm)
	a = m.M
	if L == 0 {
		goto i
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	if bn != 408 {
		goto i
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	if aK == 0 {
		goto i
	}
	if bh == aK {
		aL = 1
		goto Z
	}
i:
	J = J + -1
	K = K + 2
	goto X
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, c, w, d, n, x, y, z, h, A, B, C, D, b, E, F i
	var G, H, o, J, K, L, q, r, N, O, P, j, Q, R, k, S i
	var T, U, e, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var f, ai, aj, ak, al, am, s, an, l, ao, ap, g i
	_, _, _, _, _, _, _ = C, K, T, X, aa, ag, aj
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = w
	if l1 == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if d != 0 {
		goto g
	}
f:
	n = Fn3230(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto d
	}
	Fn2571(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn2573(m, 524138, 110, 31875)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 13, 524294, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 16
	return g
d:
	E = Fn3224(m, b, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 524138, 122, 31875)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 13, 163, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	l = b
i:
	if l1 == 0 {
		goto j
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if ao == l {
		goto k
	}
j:
	Fn3229(m, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	g = 0
	goto b
g:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	C = Fn2430(m, B)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*I(p.Add(a, v(u(d))+12)) = 0
		b = d
		goto d
	}
a:
	return 0
h:
	K = Fn2576(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 96, 4)))
	if r == 0 {
		j = q
		goto l
	}
	N = m.T0[r].(func(*base.Module, i, i, i) i)(m, b, c+12, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
	P = *I(p.Add(a, v(u(b))+8))
	j = P
l:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 36, 4)))
	if Q != 0 {
		goto n
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	if R == 0 {
		goto o
	}
n:
	k = Fn1085(m, 0, c+12, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if k != 0 {
		goto p
	}
	T = Fn2580(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
o:
	aj = Fn2580(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 524138, 152, 31875)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 13, 524301, s, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
e:
	ai = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l2))) = ai
	if l1 == 0 {
		g = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	g = f
	goto b
m:
	ag = Fn2580(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = b
	goto e
p:
	e = Fn2904(m, k, l4, l5)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn1088(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
	X = Fn2580(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
q:
	Fn3229(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if l1 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
r:
	aa = Fn2578(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn3239(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn3247(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ac == ae {
		f = e
		goto e
	}
	l = e
	goto i
}
func Fn2207(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var ad, b, K, c, ae, h, z, L, N, k, af, l, A, O, P, ag i
	var n, B, Q, R, d, ah, e, C, S, o, ai, q, D, T, U, r i
	var aj, s, E, V, W, t, ak, w, F, X, G, f, al, x, H, Y i
	var Z, aa, am, g, y i
	var I, an, ab, ac j
	ad = m.G0
	b = ad - 192
	m.G0 = b
	K = 64
	c = b + K
	Fn2198(m, c, l1)
	a = m.M
	Fn2196(m, b, l1, c)
	a = m.M
	Fn2198(m, c, b)
	a = m.M
	Fn2196(m, b, l1, c)
	a = m.M
	ae = m.G0
	h = ae - K
	m.G0 = h
	Fn2198(m, c, b)
	a = m.M
	z = 2
	for {
		if z == 0 {
			break
		}
		Fn2198(m, h, c)
		a = m.M
		Fn2198(m, c, h)
		a = m.M
		z = z + -2
		continue
		break
	}
	m.G0 = h + 64
	L = b + 128
	N = 64
	k = b + N
	Fn2196(m, L, b, k)
	a = m.M
	af = m.G0
	l = af - N
	m.G0 = l
	Fn2198(m, k, L)
	a = m.M
	A = 2
	for {
		if A == 0 {
			break
		}
		Fn2198(m, l, k)
		a = m.M
		Fn2198(m, k, l)
		a = m.M
		A = A + -2
		continue
		break
	}
	m.G0 = l + 64
	O = b + 128
	P = 64
	Fn2196(m, O, b, b+P)
	a = m.M
	ag = m.G0
	n = ag - P
	m.G0 = n
	Fn2198(m, b, O)
	a = m.M
	B = 8
	for {
		if B == 0 {
			break
		}
		Fn2198(m, n, b)
		a = m.M
		Fn2198(m, b, n)
		a = m.M
		B = B + -2
		continue
		break
	}
	m.G0 = n + 64
	Q = 64
	R = b + Q
	d = b + 128
	Fn2196(m, R, d, b)
	a = m.M
	Fn2198(m, d, R)
	a = m.M
	Fn2196(m, b, l1, d)
	a = m.M
	ah = m.G0
	e = ah - Q
	m.G0 = e
	Fn2198(m, e, b)
	a = m.M
	Fn2198(m, d, e)
	a = m.M
	C = 16
	for {
		if C == 0 {
			break
		}
		Fn2198(m, e, d)
		a = m.M
		Fn2198(m, d, e)
		a = m.M
		C = C + -2
		continue
		break
	}
	m.G0 = e + 64
	S = 64
	o = b + 128
	Fn2196(m, b, b+S, o)
	a = m.M
	ai = m.G0
	q = ai - S
	m.G0 = q
	Fn2198(m, o, b)
	a = m.M
	D = 36
	for {
		if D == 0 {
			break
		}
		Fn2198(m, q, o)
		a = m.M
		Fn2198(m, o, q)
		a = m.M
		D = D + -2
		continue
		break
	}
	m.G0 = q + 64
	T = 64
	U = b + T
	r = b + 128
	Fn2196(m, U, b, r)
	a = m.M
	aj = m.G0
	s = aj - T
	m.G0 = s
	Fn2198(m, r, U)
	a = m.M
	E = 36
	for {
		if E == 0 {
			break
		}
		Fn2198(m, s, r)
		a = m.M
		Fn2198(m, r, s)
		a = m.M
		E = E + -2
		continue
		break
	}
	m.G0 = s + 64
	V = 64
	W = b + V
	t = b + 128
	Fn2196(m, W, b, t)
	a = m.M
	ak = m.G0
	w = ak - V
	m.G0 = w
	Fn2198(m, t, W)
	a = m.M
	F = 110
	for {
		if F == 0 {
			break
		}
		Fn2198(m, w, t)
		a = m.M
		Fn2198(m, t, w)
		a = m.M
		F = F + -2
		continue
		break
	}
	m.G0 = w + 64
	X = 64
	G = b + X
	f = b + 128
	Fn2196(m, b, G, f)
	a = m.M
	Fn2198(m, f, b)
	a = m.M
	Fn2196(m, G, l1, f)
	a = m.M
	al = m.G0
	x = al - X
	m.G0 = x
	Fn2198(m, f, G)
	a = m.M
	H = 222
	for {
		if H == 0 {
			break
		}
		Fn2198(m, x, f)
		a = m.M
		Fn2198(m, f, x)
		a = m.M
		H = H + -2
		continue
		break
	}
	m.G0 = x + 64
	Y = b + 64
	Z = b + 128
	Fn2196(m, Y, b, Z)
	a = m.M
	Fn2198(m, b, Y)
	a = m.M
	Fn2196(m, Z, b, l1)
	a = m.M
	aa = 64
	base.MemoryCopy(m, l0, b+aa, aa)
	am = m.G0
	g = am - 64
	m.G0 = g
	Fn2205(m, g, b+128, 9451568)
	a = m.M
	Fn2200(m, g)
	a = m.M
	y = 0
	I = 0
	for {
		if y == 64 {
			break
		}
		an = *J(p.Add(a, base.MemoryEA(m, v(u(g+y)), 0, 8)))
		y = y + 8
		I = an | I
		continue
		break
	}
	m.G0 = g + 64
	ab = 0
	if I == ab {
		ac = -1
	} else {
		ac = ab
	}
	m.G0 = b + 192
	return ac
}
func Fn3075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, b, k, t, w, e, x, y, z, A, f, B, l, C, D, E i
	var g, F, G, H, h, K, d, L, N, n, O, P, Q, R, S, o i
	var T, U, V, W, q, X, Y, c i
	var r, Z, aa j
	s = m.G0
	b = s - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	if l0 == 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if k != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 531621, 150, 313685)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 218, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 80
	return c
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	if y != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 531621, 154, 313685)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 188, f, f)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = f
		goto b
	}
a:
	return 0
f:
	l = Fn3070(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l2 != 0 {
		goto g
	}
	if l3 != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn2573(m, 531621, 161, 313685)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 786690, g, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = g
	goto b
g:
	if u(l) <= u(l4) {
		goto i
	}
	Fn2571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn2573(m, 531621, 168, 313685)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 155, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = h
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l
	c = 1
	goto b
i:
	if l1 == 0 {
		goto c
	}
	d = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(d))+8)) = b + 76
	*I(p.Add(a, v(u(d))+4)) = 1
	*I(p.Add(a, u(d))) = 357103
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = r
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = L
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = Z
	aa = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = aa
	N = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 64, 4)))
	if n == 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	P = m.T0[n].(func(*base.Module, i, i) i)(m, O, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto c
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531621, 176, 313685)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 227, o, o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = 0
	goto b
c:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	V = *I(p.Add(a, u(l0)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 4)))
	q = m.T0[W].(func(*base.Module, i, i, i, i) i)(m, U, l2, b+12, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if l3 == 0 {
		c = q
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Y
	c = q
	goto b
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, s, b, t, w, f, x, y, z, A, B, C, E, F i
	var g, G, H, K, L, N, O, h, P, Q, R, k, S, T, V, l i
	var W i
	var X, Y, Z, n, o j
	var c d
	if l0 == 0 {
		goto c
	}
	if l1 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 523578, 707, 1054295)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 15, 786690, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
d:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		goto e
	}
	Fn2571(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn2573(m, 523578, 712, 1054295)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 15, 786690, f, f)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return 0
	}
a:
	return 0
e:
	y = *I(p.Add(a, v(u(l0))+4))
	switch y + -1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn2571(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn2573(m, 523578, 772, 1054295)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 15, 129, l, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if L != 8 {
		goto i
	}
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if base.F64_ge(c, d(-9.223372036854776e+18)) == 0 {
		goto b
	}
	if base.F64_lt(c, d(9.223372036854776e+18)) == 0 {
		goto b
	}
	o = base.I64_trunc_sat_f64_s(c)
	if base.F64_ne(c, base.F64_convert_i64_s(o)) != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = o
	return 1
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch C + -4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	H = Fn3824(m, l0, l1, 8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return H
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	switch z + -4 {
	case 0:
		goto l
	default:
	case 4:
		goto m
	}
	A = Fn3824(m, l0, l1, 8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return A
m:
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = Y
	return 1
l:
	X = j(*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = X
	return 1
k:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	if n < 0 {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	return 1
j:
	Z = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = Z
	return 1
n:
	Fn2571(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn2573(m, 523578, 742, 1054295)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 15, 126, g, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
i:
	Fn2571(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn2573(m, 523578, 768, 1054295)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 15, 130, k, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
b:
	Fn2571(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn2573(m, 523578, 765, 1054295)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 15, 123, h, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
}
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, N, r, O, P, Q, R, s, S, T, t, U, V, h, g, W i
	var c, X, d, Y, Z, aa, w, x, ab, j, ac, y, ad, k, z, l i
	var ae, A, af, e, ag, ah, ai, f, aj, ak, al, B, am, an, ao, C i
	var ap, D, aq, b, ar, as, at, au, av, aw, ax, E, ay, F, az, n i
	var G, H, J, o, q, aA, aB, K i
	if 2047 < l2 {
		goto f
	}
	Fn2571(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn2573(m, 525410, 89, 150020)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 4, 120, r, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
f:
	P = Fn1406(m, l3)
	a = m.M
	if P != 0 {
		goto g
	}
	s = 0
h:
	if s != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn2573(m, 525410, 94, 150020)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 4, 178, t, t)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return 0
	}
a:
	return 0
i:
	Fn1421(m, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = 0
	g = Fn1423(m, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = Fn1423(m, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = Fn1423(m, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if g == 0 {
		b = h
		goto b
	}
	if c == 0 {
		b = h
		goto b
	}
	if d == 0 {
		b = h
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, v(u(c))+16)) = Z | 4
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = aa | 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if w != 0 {
		j = w
		goto j
	}
	x = Fn1366(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = x
	j = x
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if ac != 0 {
		goto k
	}
	y = Fn1366(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = y
	k = 0
	z = *I(p.Add(a, v(u(l0))+32))
	if z == k {
		b = k
		goto b
	}
	if y == 0 {
		b = k
		goto b
	}
	l = z
l:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(l))+16)) = ae | 4
	A = *I(p.Add(a, v(u(l0))+36))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	*I(p.Add(a, v(u(A))+16)) = af | 4
	e = 0
	ag = *I(p.Add(a, v(u(l0))+32))
	ah = Fn4723(m, ag, c, e, e, e, e, e, l2, l3, l4, l5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = e
		goto b
	}
c:
	f = 0
	aj = *I(p.Add(a, v(u(l0))+36))
	ak = Fn4723(m, aj, d, f, f, f, f, f, l2, l3, l4, l5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		b = f
		goto b
	}
	B = Fn4728(m, g, c, d, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if B < 0 {
		b = 0
		goto b
	}
	if B == 0 {
		goto c
	}
	an = *I(p.Add(a, v(u(l0))+32))
	ao = *I(p.Add(a, v(u(l0))+36))
	C = Fn4728(m, g, an, ao, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if C < 0 {
		b = 0
		goto b
	}
	if C == 0 {
		goto c
	}
	D = 1
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	*I(p.Add(a, v(u(l0))+120)) = aq + D
	b = D
b:
	Fn1371(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn1371(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn1371(m, g)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn1360(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+32)) = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn1360(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
m:
	if l4 == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if E == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l4))+36)) = E + -1
o:
	return b
g:
	Q = Fn1356(m)
	a = m.M
	R = Fn1390(m, l3, Q)
	a = m.M
	s = base.B2i32(0 < R)
	goto h
k:
	if j != 0 {
		l = j
		goto l
	}
	b = 0
	goto b
d:
	goto o
n:
	ay = *I(p.Add(a, v(u(l4))+24))
	F = ay + -1
	*I(p.Add(a, v(u(l4))+24)) = F
	az = *I(p.Add(a, v(u(l4))+20))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(az+F<<2)), 0, 4)))
	G = *I(p.Add(a, v(u(l4))+32))
	if u(G) <= u(n) {
		goto e
	}
	H = *I(p.Add(a, v(u(l4))+12))
	J = n - G
	*I(p.Add(a, v(u(l4))+12)) = H + J
	o = J
	q = (H + -1) & 15
p:
	if o == 0 {
		goto e
	}
	if q != 0 {
		goto q
	}
	aA = *I(p.Add(a, v(u(l4))+4))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = aB
	K = 15
r:
	o = o + 1
	q = K
	goto p
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = n
	goto d
q:
	K = q + -1
	goto r
}
func Fn4843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, j, k, l, f, n, o, c, q, r, s, t, w, x, y i
	var d, z, A, C, D, E, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, g, ag i
	var ah, ai i
	if l1 != 0 {
		goto e
	}
	e = 0
f:
	j = Fn3537(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn3544(m, j, 0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if f == 0 {
		goto d
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn3731(m, 108, 527599, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if c == 0 {
		goto g
	}
	r = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(64), 4))), u(r))
	s = Fn3937(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		goto h
	}
g:
	Fn3734(m, c, 527599, 55)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
d:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))))
	ai = ah | 1
	*B(p.Add(a, v(u(l2))+20)) = b(ai)
	return 0
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	e = h
	goto f
b:
	return 0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = f
	*I(p.Add(a, v(u(c))+48)) = l1
	x = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = y
	d = o
i:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch z {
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
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	default:
	}
a:
	d = d + 8
	goto i
j:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if Y != 0 {
		goto u
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if Z == 0 {
		goto c
	}
u:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if aa == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if ab == 0 {
		goto c
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if ac == 0 {
		goto c
	}
	return c
t:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+104)) = X
	goto a
s:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+100)) = V
	goto a
r:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+96)) = S
	goto a
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+92)) = Q
	goto a
p:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+88)) = O
	goto a
o:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+84)) = L
	goto a
n:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+80)) = J
	goto a
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+76)) = G
	goto a
l:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+72)) = E
	goto a
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if A != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+68)) = C
	goto a
c:
	Fn4828(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	Fn2573(m, 527599, 241, 300480)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	g = 0
	Fn2574(m, 44, 116, g, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn5162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, f, g, ag, c, ah, G, t, ai, aj, ak, h, b, H, J, w i
	var d, x, j, K, L, N, O, o, q, P, Q, al, am, R, S, y i
	var e, z, k, T, U, V, W, r, s, X, Y, an, ao, Z, A, ap i
	var l, aq, ar, as, C, at, au, av, aw, ax, ay, aa, az, ab, D, aA i
	var ac, aB, aC, aD, aE, ad, aF, aG, aH, E, aI, aJ, aK, F, aL, n i
	var aM, aN, ae i
	af = m.G0
	f = af - 16
	m.G0 = f
	g = Fn5163(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	c = 0
i:
	if l2 != 0 {
		goto j
	}
	G = -1
k:
	if G <= c {
		ae = g
		goto l
	}
	t = 0
	if l2 == t {
		h = t
		goto c
	}
	if c < 0 {
		h = t
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if ai <= c {
		h = 0
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj+c<<2)), 0, 4)))
	h = ak
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	H = 462575
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if J != 0 {
		goto m
	}
	P = H
	Q = 0
n:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	if Q-al != 0 {
		goto f
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	if am == 0 {
		goto f
	}
	Z = 10
	A = g
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = b + Z
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ap
	l = Fn5164(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if l != 0 {
		goto p
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 523480, 177, 792823)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 34, 524301, C, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = C
b:
	Fn5165(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn5166(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	ae = 0
l:
	m.G0 = f + 16
	return ae
g:
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 523480, 171, 792823)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 34, 143, F, F)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = F
	goto b
h:
	Fn2571(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn2573(m, 523480, 159, 792823)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 34, 524301, E, E)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		n = E
		goto b
	}
a:
	return 0
q:
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 523480, 187, 792823)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	ad = 0
	Fn2574(m, 34, 524303, ad, ad)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = l
	goto b
j:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = ah
	goto k
f:
	R = 484765
	S = i(*B(p.Add(a, u(b))))
	if S != 0 {
		goto r
	}
	X = R
	Y = 0
s:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	if Y-an != 0 {
		goto g
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if ao == 0 {
		goto g
	}
	Z = 9
	A = g + 4
	goto o
m:
	w = b + 1
	d = H
	x = 8
	j = J
t:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if j&255 != K {
		o = d
		q = j
		goto d
	}
	if K == 0 {
		o = d
		q = j
		goto d
	}
	if x == 0 {
		o = d
		q = j
		goto d
	}
	L = 1
	N = d + L
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if O != 0 {
		w = w + L
		d = N
		x = x + -1
		j = O
		goto t
	}
	o = N
	q = 0
d:
	P = o
	Q = q & 255
	goto n
r:
	y = b + 1
	e = R
	z = 7
	k = S
u:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if k&255 != T {
		r = e
		s = k
		goto e
	}
	if T == 0 {
		r = e
		s = k
		goto e
	}
	if z == 0 {
		r = e
		s = k
		goto e
	}
	U = 1
	V = e + U
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if W != 0 {
		y = y + U
		e = V
		z = z + -1
		k = W
		goto u
	}
	r = V
	s = 0
e:
	X = r
	Y = s & 255
	goto s
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	av = Fn5243(m, au, l0, l1, f+4, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto v
	}
	Fn2571(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn2573(m, 523480, 181, 792823)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aa = 0
	Fn2574(m, 34, 524322, aa, aa)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = l
	goto b
v:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if ab != 0 {
		ac = ab
		goto w
	}
	D = Fn4780(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, u(A))) = D
	if D == 0 {
		goto x
	}
	ac = D
w:
	aB = Fn4792(m, ac, l)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = c + 1
		goto i
	}
x:
	goto q
}
func Fn5508(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, S, T, U, F, V, k, t, e, w, W, X, Y, c, Z i
	var aa, ab, ac, ad, h, x, y, ae, af, ag, l, G, ah, ai, n, o i
	var q, H, z, b, A, d, C, aj, f, ak, al, am, J, an, ao, K i
	var ap, aq, ar, r, as, at, L, au, N, av, aw, ax, ay, az, aA, aB i
	var O, aC, aD, aE, aF, aG, P, g, D, E, aH, aI, aJ, s, j i
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if Q == 0 {
		goto m
	}
	R = *I(p.Add(a, v(u(l0))+96))
	S = *I(p.Add(a, v(u(l0))+28))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, base.B2i32(R == 0), l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	j = base.B2i32(T != 0)
c:
	return j
m:
	F = *I(p.Add(a, v(u(l0))+80))
	if F != 0 {
		goto n
	}
	k = -1
o:
	t = *I(p.Add(a, v(u(l0))+80))
	e = k + -1
	w = 0
	if t == w {
		c = w
		goto e
	}
	if e < 0 {
		c = w
		goto e
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if W <= e {
		c = 0
		goto e
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X+e<<2)), 0, 4)))
	c = Y
e:
	*I(p.Add(a, v(u(l0))+92)) = e
	Z = *I(p.Add(a, v(u(l0))+136))
	if Z == 0 {
		goto p
	}
	n = e
	o = 0
	q = c
f:
	z = n
	A = o
	C = q
	H = z
	b = A
	d = C
q:
	aj = base.B2i32(d != b)
	f = H
r:
	if 0 <= f {
		goto s
	}
	return 1
a:
	return 0
n:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	k = V
	goto o
p:
	aa = Fn5216(m, c, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		goto i
	}
	ac = *I(p.Add(a, v(u(l0))+16))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 22, 1))))
	if ad&8 != 0 {
		goto i
	}
	if k < 2 {
		goto t
	}
	h = k + -2
	*I(p.Add(a, v(u(l0))+92)) = h
	x = *I(p.Add(a, v(u(l0))+80))
	y = 0
	if x == y {
		l = y
		goto g
	}
	if h < 0 {
		l = y
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if ae <= h {
		l = 0
		goto g
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+h<<2)), 0, 4)))
	l = ag
g:
	n = h
	o = c
	q = l
	goto f
i:
	n = e
	o = c
	q = c
	goto f
t:
	G = 0
	ah = Fn5474(m, l0, c, G, 21)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		j = G
		goto c
	}
	n = e
	o = c
	q = c
	goto f
u:
	return 0
j:
	goto u
v:
	D = *I(p.Add(a, v(u(l0))+80))
	E = 0
	if D == E {
		s = E
		goto h
	}
	if g < 0 {
		s = E
		goto h
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if aH <= g {
		s = 0
		goto h
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+g<<2)), 0, 4)))
	s = aJ
h:
	z = g
	A = d
	C = s
	H = z
	b = A
	d = C
	goto q
s:
	if b == 0 {
		goto b
	}
	if d != b {
		goto w
	}
	ak = *I(p.Add(a, v(u(l0))+16))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 21, 1))))
	if al&64 == 0 {
		goto b
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 133, 1))))
	if am&32 == 0 {
		goto b
	}
w:
	J = aj + f
	if d != b {
		goto x
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 1))))
	if an&16 == 0 {
		goto k
	}
x:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	K = ao & 2
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 133, 1))))
	if ap&4 == 0 {
		goto y
	}
	if K == 0 {
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 1))))
	if aq&128 != 0 {
		goto d
	}
	r = 39
l:
	if r == 0 {
		goto k
	}
	as = Fn5474(m, l0, b, J, r)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto j
	}
k:
	L = Fn5349(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		goto z
	}
	*I(p.Add(a, v(u(l0))+100)) = b
	*I(p.Add(a, v(u(l0))+92)) = J
	*I(p.Add(a, v(u(l0))+96)) = 6
	N = 0
	av = *I(p.Add(a, v(u(l0))+28))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, N, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		j = N
		goto c
	}
b:
	O = 0
	aC = Fn5485(m, l0, d, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		j = O
		goto c
	}
	*I(p.Add(a, v(u(l0))+100)) = d
	*I(p.Add(a, v(u(l0))+104)) = b
	*I(p.Add(a, v(u(l0))+92)) = f
	aE = *I(p.Add(a, v(u(l0))+28))
	aF = m.T0[aE].(func(*base.Module, i, i) i)(m, 1, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		j = O
		goto c
	}
	P = -1
	g = f + P
	if g == P {
		f = g
		goto r
	}
	goto v
d:
	r = 0
	goto l
y:
	if K == 0 {
		goto d
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 1))))
	if ar&4 != 0 {
		goto d
	}
	r = 32
	goto l
z:
	ay = Fn5564(m, d, L)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if 0 < ay {
		goto b
	}
	aA = Fn5474(m, l0, d, f, 7)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto j
	}
	goto b
	goto b
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, N, c, w, O, P, x, d, Q, R, S, T, j, U, V, W i
	var X, Y, Z, y, z, aa, f, ab, ac, ad, ae, g, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, A, ap, aq, r, ar, as, at, C, s, k i
	var au, l, D, E, n, F, G, av, J, aw, K, o, t, e, ax, ay i
	var az, q i
	L = 0
	N = m.G0
	c = N - 176
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(L)
	w = -2
	O = Fn2005(m, l0)
	a = m.M
	P = Fn2047(m, O)
	a = m.M
	x = Fn1923(m, P)
	a = m.M
	if x == 0 {
		q = w
		goto d
	}
	d = Fn7008(m, x)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d == 0 {
		q = w
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	j = Fn7014(m, 905907, R, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto h
	}
	q = 0
d:
	m.G0 = c + 176
	return q
a:
	return 0
h:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if u(V) <= u(l3) {
		goto i
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 525656, 410, 374272)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(d))+28))
	*I(p.Add(a, v(u(c))+4)) = Y
	*I(p.Add(a, u(c))) = l3
	Fn2574(m, 57, 230, 44837, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
b:
	Fn3737(m, c+96, 64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn3737(m, c+16, 66)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2927(m, j)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	q = e
	goto d
i:
	y = i(*H(p.Add(a, u(d))))
	z = 8
	aa = y<<(uint(z)%32) | i(u(y)>>(uint(z)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 174, 2))) = h(aa)
	f = 0
	ab = *I(p.Add(a, v(u(d))+16))
	ac = Fn7012(m, j, c+96, ab, f, f, 9658260, c+174, 2, 315455, l2, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		e = f
		goto b
	}
	ae = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4)))
f:
	af = *I(p.Add(a, v(u(d))+28))
	ag = *I(p.Add(a, v(u(d))+16))
	ah = Fn7013(m, j, c+16, af, c+96, ag, 9658260, c+174, 2, 378067, c+15, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		e = f
		goto b
	}
	aj = i(*B(p.Add(a, v(u(c))+16)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	al = aj & ak
	*B(p.Add(a, v(u(c))+16)) = b(al)
	am = *I(p.Add(a, v(u(d))+28))
	an = Fn1374(m, c+16, am, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		e = f
		goto b
	}
	A = i(*B(p.Add(a, v(u(c))+15)))
	if A != 255 {
		goto j
	}
	Fn2571(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn2573(m, 525656, 436, 374272)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = 0
	Fn2574(m, 57, 121, r, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = r
	goto b
k:
	e = 1
	goto b
j:
	as = A + 1
	*B(p.Add(a, v(u(c))+15)) = b(as)
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if at == 0 {
		goto f
	}
	if l1 == 0 {
		goto l
	}
	if g != 0 {
		goto m
	}
l:
	if l1 != 0 {
		goto n
	}
	C = base.B2i32(g != 0)
o:
	t = C
g:
	if -1 < t {
		goto f
	}
	goto k
m:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if s != 0 {
		goto p
	}
	k = 1
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if s != au {
		o = k
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+4))
	D = *I(p.Add(a, v(u(g))+4))
	if D < l {
		o = k
		goto c
	}
	if s != 0 {
		goto r
	}
	E = -1
s:
	if l < D {
		goto e
	}
	n = l<<2 + -4
	F = l + 1
t:
	G = F + -1
	if 1 <= G {
		goto u
	}
	t = 0
	goto g
n:
	C = -1
	goto o
p:
	k = -1
	goto q
c:
	t = o
	goto g
r:
	E = 1
	goto s
e:
	o = E
	goto c
u:
	av = *I(p.Add(a, u(l1)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(av+n)), 0, 4)))
	aw = *I(p.Add(a, u(g)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aw+n)), 0, 4)))
	if u(K) < u(J) {
		o = k
		goto c
	}
	if u(K) <= u(J) {
		n = n + -4
		F = G
		goto t
	}
	goto e
	goto e
}
func Fn7092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, w, j, x, y, k, z, A, l, B, C, d, D, e, n i
	var E, F, G, o, H, q, K, L, f, N, O, P, Q, r, R, g i
	var S, T, U, V, s, W, X, Y, Z, h, aa, b i
	c = 0
	t = Fn7070(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		b = c
		goto b
	}
	j = Fn3819(m, l1, 35251)
	a = m.M
	if j == 0 {
		goto d
	}
	x = Fn3822(m, j, l0+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = c
		goto b
	}
d:
	k = Fn3819(m, l1, 226495)
	a = m.M
	if k == 0 {
		goto e
	}
	z = Fn3822(m, k, l0+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = c
		goto b
	}
e:
	l = Fn3819(m, l1, 35244)
	a = m.M
	if l == 0 {
		goto f
	}
	B = Fn3822(m, l, l0+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		b = c
		goto b
	}
f:
	d = Fn3819(m, l1, 484675)
	a = m.M
	if d == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if D != 5 {
		b = c
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	n = *I(p.Add(a, v(u(d))+8))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	Fn3736(m, E, F, 522599, 514)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+24)) = 0
	if n == 0 {
		goto c
	}
	if e == 0 {
		goto c
	}
	o = Fn3750(m, n, e, 522599, 518)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = o
	if o == 0 {
		b = c
		goto b
	}
	*I(p.Add(a, v(u(l0))+28)) = e
c:
	q = Fn3819(m, l1, 111935)
	a = m.M
	if q == 0 {
		goto g
	}
	K = Fn3847(m, q, l0+20)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		b = c
		goto b
	}
g:
	f = Fn3819(m, l1, 66308)
	a = m.M
	if f == 0 {
		goto h
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if N != 4 {
		b = c
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn3734(m, O, 522599, 632)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = Fn3747(m, Q, 522599, 633)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+56)) = r
	if r == 0 {
		b = c
		goto b
	}
h:
	g = Fn3819(m, l1, 155499)
	a = m.M
	if g == 0 {
		goto i
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if S != 4 {
		b = c
		goto b
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn3734(m, T, 522599, 641)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	s = Fn3747(m, V, 522599, 642)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = s
	if s == 0 {
		b = c
		goto b
	}
i:
	X = Fn3819(m, l1, 208884)
	a = m.M
	if X != 0 {
		goto j
	}
	return 1
b:
	return b
a:
	return 0
j:
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 522599, 650, 133309)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 57, 524556, h, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = h
	goto b
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var z, V, f, g, A, C, h, W, X, q, Y, D, E, k, F, G i
	var l, d, r, j, H, s, e, t, w, J, K, L, x, Z, aa, ab i
	var n, ac, ad, ae, af, o, ag, ah, ai, y, N, O, aj, P, Q, R i
	var ak, al, S, T, U, c i
	z = 0
	V = m.G0
	f = V - 192
	m.G0 = f
	if u(l1) < u(l6) {
		c = z
		goto a
	}
	if 64 < u(l6) {
		c = z
		goto a
	}
	if l6 != 0 {
		goto c
	}
	c = base.B2i32(l7 != 0)
a:
	m.G0 = f + 192
	return c
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	A = g - l6
	*I(p.Add(a, u(l0))) = A
	if l5 != 1 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l2 + A
e:
	C = 1
	if l4 == 0 {
		c = C
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	c = C
	goto a
d:
	h = 0
	W = Fn4483(m, l8, f, l6, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W < 1 {
		c = h
		goto a
	}
	if l3 == 0 {
		c = h
		goto a
	}
	if l4 == 0 {
		c = h
		goto a
	}
	q = Fn3730(m, l6, 530571, 245)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = q
	if q == 0 {
		c = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	D = f + 64
	E = 0
	k = D + (E-D)&48
	if l6 == E {
		goto f
	}
	base.MemoryFill(m, k, i(0), l6)
f:
	F = l1 - (l6 | 256)
	if u(l1) < u(F) {
		goto g
	}
	G = F
h:
	l = 0
	d = G
	r = l
	j = l
	H = l
i:
	if u(d) < u(l1) {
		goto j
	}
	s = l6
	e = r
	t = f
	w = q
k:
	if s == 0 {
		c = 1
		goto a
	}
	J = 255
	K = l7 & J
	L = e & -33
	if L == e {
		goto l
	}
	x = 0
m:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+L)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+(e|32))), 0, 1))))
	ab = m.G0
	n = ab - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = x
	ac = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = x ^ -1
	ad = *I(p.Add(a, v(u(n))+12))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	af = m.G0
	o = af - 16
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = K
	ag = *I(p.Add(a, v(u(o))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = K ^ -1
	ah = *I(p.Add(a, v(u(o))+12))
	ai = ah&ae | ag&(ad&aa|ac&Z)
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ai)
	y = 1
	N = e + y
	s = s + -1
	e = (N - l6) & (-2 - e) >> 31 & N
	t = t + y
	w = w + y
	goto k
b:
	return 0
g:
	G = 0
	goto h
j:
	O = k + j
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+d)), 0, 1))))
	P = l6 - g + d
	if P != 0 {
		goto n
	}
	Q = -1
o:
	R = (l - g + d ^ g | (d ^ g) ^ d) >> 31 & Q
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	al = aj&R | ak
	*B(p.Add(a, u(O))) = b(al)
	if P != 0 {
		goto p
	}
	S = j
q:
	T = 1
	U = j + T
	d = d + T
	r = r | S
	j = (U - l6) & (-2 - j) >> 31 & U
	H = R
	goto i
l:
	x = J
	goto m
n:
	Q = H
	goto o
p:
	S = 0
	goto q
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var A, l, C, d, o, a, D, q, E, e, r, g, x, F, h, j i
	var n, k, z, s, f, t, w, y, G, H, J, K, L, N, O i
	_ = C
	A = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))))
	C = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	d = l
i:
	if u(d) < u(l1) {
		goto j
	}
	o = d - l1
	if u(o) < u(l2) {
		goto k
	}
	a = l2
l:
	D = *I(p.Add(c, v(u(l0))+8))
	if l < 0 {
		goto m
	}
	q = 10
n:
	if u(a-d+q) < u(l4) {
		goto o
	}
	E = *I(p.Add(c, u(l0)))
	if l < 0 {
		goto p
	}
	e = l0
q:
	if l4 != a {
		goto r
	}
	s = l1
	f = l4
	t = l3
	w = l4
a:
	if f == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, e+s, t, f)
c:
	y = f - w + d
	G = i(*S(p.Add(c, v(u(l0))+11)))
	if -1 < G {
		goto s
	}
	*I(p.Add(c, v(u(l0))+4)) = y
t:
	L = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+y)), 0, 1))) = b(L)
	return l0
j:
	Fn15192(m)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = A
	goto i
o:
	Fn7944(m, l0, q, d+l4-(a+q), d, l1, a, l4, l3)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	return l0
k:
	a = o
	goto l
m:
	q = D&2147483647 + -1
	goto n
p:
	e = E
	goto q
s:
	K = y & 127
	*B(p.Add(c, v(u(l0))+11)) = b(K)
	goto t
e:
	J = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(e+x)), 0, 1))) = b(J)
	return l0
u:
	H = x & 127
	*B(p.Add(c, v(u(l0))+11)) = b(H)
	goto e
r:
	if !(u(l2) < u(o)) {
		s = l1
		f = l4
		t = l3
		w = a
		goto a
	}
	r = o - a
	g = e + l1
	if u(a) <= u(l4) {
		goto v
	}
	if l4 == 0 {
		goto f
	}
	if l4 == 0 {
		goto f
	}
	base.MemoryCopy(m, g, l3, l4)
f:
	if r == 0 {
		goto w
	}
	base.MemoryCopy(m, g+l4, g+a, r)
w:
	x = l4 - a + d
	F = i(*S(p.Add(c, v(u(l0))+11)))
	if -1 < F {
		goto u
	}
	*I(p.Add(c, v(u(l0))+4)) = x
	goto e
v:
	if u(l3) < u(e+d) {
		goto x
	}
	h = l1
	j = l4
	n = l3
	k = a
b:
	if r == 0 {
		s = h
		f = j
		t = n
		w = k
		goto a
	}
	z = e + h
	base.MemoryCopy(m, z+j, z+k, r)
	s = h
	f = j
	t = n
	w = k
	goto a
x:
	if !(u(g+1) <= u(l3)) {
		h = l1
		j = l4
		n = l3
		k = a
		goto b
	}
	if !(u(l3) < u(g+a)) {
		h = l1
		j = l4
		n = l3 + (l4 - a)
		k = a
		goto b
	}
	if l2 == 0 {
		goto g
	}
	if a == 0 {
		goto g
	}
	base.MemoryCopy(m, g, l3, a)
g:
	h = a + l1
	j = l4 - a
	n = l3 + l4
	k = 0
	goto b
d:
	return 0
}
func Fn8603(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, d, c, P, y, e, Q, G, h, R, j, T, r, H, s, z i
	var U, V, A, f, W, J, k, X, l, Y, t, K, n, C, Z, D i
	var g, aa, L, o, ab, q, ac, w, N, x, E, ad, O, b i
	F = 1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == c {
		b = F
		goto a
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if P != 104 {
		goto g
	}
	y = 1
	e = d + y
	*I(p.Add(a, u(l0))) = e
	if e == c {
		h = e
		goto b
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if Q != 110 {
		h = e
		goto b
	}
	G = d + 2
	*I(p.Add(a, u(l0))) = G
	h = G
b:
	if c == h {
		b = y
		goto a
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if 9 < u(R+-48) {
		b = y
		goto a
	}
	j = h
h:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if u(T+-48) <= 9 {
		goto i
	}
	H = j
	s = j
j:
	z = 1
	if H == e {
		b = z
		goto a
	}
	if s == c {
		b = z
		goto a
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if U == 95 {
		O = s
		goto c
	}
	b = z
a:
	return b
c:
	*I(p.Add(a, u(l0))) = O + 1
	b = 0
	goto a
g:
	V = i(*B(p.Add(a, u(d))))
	if V != 118 {
		b = F
		goto a
	}
	A = 1
	f = d + A
	*I(p.Add(a, u(l0))) = f
	if f == c {
		k = f
		goto d
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if W != 110 {
		k = f
		goto d
	}
	J = d + 2
	*I(p.Add(a, u(l0))) = J
	k = J
d:
	if c == k {
		b = A
		goto a
	}
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if 9 < u(X+-48) {
		b = A
		goto a
	}
	l = k
k:
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if u(Y+-48) <= 9 {
		goto l
	}
	K = l
	n = l
m:
	C = 1
	if K == f {
		b = C
		goto a
	}
	if n == c {
		b = C
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if Z != 95 {
		b = C
		goto a
	}
	D = 1
	g = n + D
	*I(p.Add(a, u(l0))) = g
	if g == c {
		o = g
		goto e
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aa != 110 {
		o = g
		goto e
	}
	L = n + 2
	*I(p.Add(a, u(l0))) = L
	o = L
e:
	if c == o {
		b = D
		goto a
	}
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if 9 < u(ab+-48) {
		b = D
		goto a
	}
	q = o
n:
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if u(ac+-48) <= 9 {
		goto o
	}
	N = q
	x = q
p:
	E = 1
	if N == g {
		b = E
		goto a
	}
	if x == c {
		b = E
		goto a
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if ad != 95 {
		b = E
		goto a
	}
	O = x
	goto c
q:
	H = c
	s = r
	goto j
i:
	r = j + 1
	*I(p.Add(a, u(l0))) = r
	if r != c {
		j = r
		goto h
	}
	goto q
r:
	K = c
	n = t
	goto m
l:
	t = l + 1
	*I(p.Add(a, u(l0))) = t
	if t != c {
		l = t
		goto k
	}
	goto r
f:
	N = c
	x = w
	goto p
o:
	w = q + 1
	*I(p.Add(a, u(l0))) = w
	if w != c {
		q = w
		goto n
	}
	goto f
	goto f
}
func Fn8803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, q, r, P, c, Q, R, S, T, U, V, W, s, t, f, w i
	var x, y, g, k, X, Y, z, A, C, Z, aa, ab, ac, D, e, E i
	var l, F, G, K, n, o, ad, ae, L, N, af, ag, d, ah, ai, aj i
	var ak, al, am, an, ao, ap i
	var aq j
	_ = Z
	O = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	r = *I(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(l1))+12)) = -1
	P = *I(p.Add(a, v(u(l1))+4))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	m.T0[R].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if T&192 == 64 {
		goto e
	}
	U = *I(p.Add(a, u(c)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	m.T0[V].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	s = *I(p.Add(a, v(u(l1))+16))
	switch s + 1 {
	case 0:
		goto f
	case 1:
		D = P
		goto b
	default:
	}
	e = 1
g:
	if u(s) <= u(e) {
		goto c
	}
	E = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, v(u(l1))+4))
	F = *I(p.Add(a, v(u(l1))+8))
	if u(l+2) <= u(F) {
		L = E
		N = l
		goto h
	}
	G = F << 1
	K = l + 994
	if u(K) < u(G) {
		goto i
	}
	n = K
j:
	*I(p.Add(a, v(u(l1))+8)) = n
	o = Fn9061(m, E, n)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = o
	if o == 0 {
		goto d
	}
	ae = *I(p.Add(a, v(u(l1))+4))
	L = o
	N = ae
h:
	af = 8236
	*H(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 2))) = h(af)
	*I(p.Add(a, v(u(l1))+12)) = e
	ag = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ag + 2
	d = *I(p.Add(a, v(u(l0))+8))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 16, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	if ak&192 == 64 {
		goto k
	}
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, d, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
k:
	e = e + 1
	goto g
c:
	*I(p.Add(a, v(u(l1))+12)) = r
	*I(p.Add(a, v(u(l1))+16)) = q
	return
a:
	ap = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = O
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = q
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	return
d:
	Fn9185(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*I(p.Add(a, v(u(l1))+4)) = D
	goto c
f:
	t = *I(p.Add(a, u(l1)))
	f = *I(p.Add(a, v(u(l1))+4))
	w = *I(p.Add(a, v(u(l1))+8))
	if u(f+3) <= u(w) {
		z = f
		A = t
		goto l
	}
	x = w << 1
	y = f + 995
	if u(y) < u(x) {
		goto m
	}
	g = y
n:
	*I(p.Add(a, v(u(l1))+8)) = g
	k = Fn9061(m, t, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = k
	if k == 0 {
		goto d
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	z = Y
	A = k
l:
	C = A + z
	Z = 0
	aa = i(*H(p.Add(a, base.MemoryEA(m, 0, 1378229, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 2))) = h(aa)
	ab = i(*B(p.Add(a, base.MemoryEA(m, 0, 1378231, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C+2)), 0, 1))) = b(ab)
	ac = *I(p.Add(a, v(u(l1))+4))
	D = ac + 3
	goto b
m:
	g = x
	goto n
i:
	n = G
	goto j
}
func Fn8928(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, c, d, f, R, s, t, w, h, j, S, T, x, y, U, V i
	var z, W, g, k, A, C, D, l, n, X, Y, E, F, Z, aa, e i
	var ab, ac, ad, ae, af, ag, ah, G, o, J, K, L, q, r, ai, aj i
	var N, O, ak, al, P, am, an, ao, ap, aq i
	Q = m.G0
	c = Q - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d == 0 {
		goto d
	}
	f = *I(p.Add(a, u(l1)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+d+-1)), 0, 1))))
	if R == 93 {
		g = d
		k = f
		goto e
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(d+1) <= u(s) {
		x = d
		y = f
		goto f
	}
	t = s << 1
	w = d + 993
	if u(w) < u(t) {
		goto g
	}
	h = w
h:
	*I(p.Add(a, v(u(l1))+8)) = h
	j = Fn9061(m, f, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	T = *I(p.Add(a, v(u(l1))+4))
	x = T
	y = j
f:
	U = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(y+x)), 0, 1))) = b(U)
	V = *I(p.Add(a, v(u(l1))+4))
	z = V + 1
	*I(p.Add(a, v(u(l1))+4)) = z
	W = *I(p.Add(a, u(l1)))
	g = z
	k = W
e:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(g+1) <= u(A) {
		E = g
		F = k
		goto i
	}
	C = A << 1
	D = g + 993
	if u(D) < u(C) {
		goto j
	}
	l = D
k:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, k, l)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	E = Y
	F = n
i:
	Z = 91
	*B(p.Add(a, base.MemoryEA(m, v(u(F+E)), 0, 1))) = b(Z)
	aa = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aa + 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	m.T0[ac].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 2))))
	if ae&192 == 64 {
		goto c
	}
	af = *I(p.Add(a, u(e)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, e, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	G = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	J = *I(p.Add(a, v(u(l1))+8))
	if u(o+1) <= u(J) {
		N = G
		O = o
		goto l
	}
	K = J << 1
	L = o + 993
	if u(L) < u(K) {
		goto m
	}
	q = L
n:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, G, q)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(l1))+4))
	N = r
	O = aj
l:
	ak = 93
	*B(p.Add(a, base.MemoryEA(m, v(u(N+O)), 0, 1))) = b(ak)
	al = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = al + 1
	P = *I(p.Add(a, v(u(l0))+8))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, P, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	m.G0 = c + 16
	return
b:
	Fn9185(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 9359917
	*I(p.Add(a, v(u(c))+4)) = 174
	*I(p.Add(a, u(c))) = 337466
	Fn8984(m, 196563, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = t
	goto h
a:
	return
j:
	l = C
	goto k
m:
	q = K
	goto n
}
func Fn9604(m *base.Module, l0 int64, l1 int64) float64 {
	b := m.M
	var I, a, f, K, L, s, c, z, g, N i
	var h, k, q, A, l, B, C, d, D, t, w, E, x, y, F, O j
	var r, P, Q, G, e, H, n, o j
	_ = L
	I = m.G0
	a = I - 32
	m.G0 = a
	h = l1 & 281474976710655
	k = j(v(l1)>>48) & 32767
	f = base.I32_wrap_i64(k)
	if 2045 < u(f+-15361) {
		goto g
	}
	q = j(v(l0)>>60) | h<<4
	A = l0 & 1152921504606846975
	if v(A) < 576460752303423489 {
		goto h
	}
	l = q + 1
b:
	K = base.B2i32(4503599627370495 < v(l))
	if 4503599627370495 < v(l) {
		goto i
	}
	B = l
j:
	n = B
	o = base.I64_extend_i32_u(K) + base.I64_extend_i32_u(f+-15360)
a:
	m.G0 = a + 32
	return base.F64_reinterpret_i64(o<<52 | l1&j(-9223372036854775807-1) | n)
g:
	if l0|h == 0 {
		goto c
	}
	if k != 32767 {
		goto c
	}
	n = j(v(l0)>>60) | h<<4 | 2251799813685248
	o = 2047
	goto a
h:
	if A != 576460752303423488 {
		l = q
		goto b
	}
	l = q&1 + q
	goto b
i:
	B = 0
	goto j
c:
	if !(u(f) <= 17406) {
		n = 0
		o = 2047
		goto a
	}
	L = base.B2i32(k == 0)
	if k == 0 {
		goto k
	}
	s = 15361
l:
	c = s - f
	if !(c <= 112) {
		C = 0
		n = C
		o = C
		goto a
	}
	z = a + 16
	if k == 0 {
		goto m
	}
	d = h | 281474976710656
n:
	g = 128 - c
	if g&64 == 0 {
		goto o
	}
	t = 0
	w = l0 << (uint(base.I64_extend_i32_u(g+-64)) % 64)
d:
	*J(p.Add(b, base.MemoryEA(m, v(u(z)), 0, 8))) = t
	*J(p.Add(b, base.MemoryEA(m, v(u(z)), 8, 8))) = w
	if c&64 == 0 {
		goto p
	}
	x = j(v(d) >> (uint(base.I64_extend_i32_u(c+-64)) % 64))
	y = 0
e:
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = x
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = y
	F = *J(p.Add(b, u(a)))
	O = *J(p.Add(b, v(u(a))+8))
	r = j(v(F)>>60) | O<<4
	P = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8)))
	Q = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8)))
	G = F&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(s != f)&base.B2i32(P|Q != 0))
	if v(G) < 576460752303423489 {
		goto q
	}
	e = r + 1
f:
	N = base.B2i32(4503599627370495 < v(e))
	if 4503599627370495 < v(e) {
		goto r
	}
	H = e
s:
	n = H
	o = base.I64_extend_i32_u(N)
	goto a
k:
	s = 15360
	goto l
m:
	d = h
	goto n
o:
	if g == 0 {
		t = l0
		w = d
		goto d
	}
	D = base.I64_extend_i32_u(g)
	t = l0 << (uint(D) % 64)
	w = j(v(l0)>>(uint(base.I64_extend_i32_u(64-g))%64)) | d<<(uint(D)%64)
	goto d
p:
	if c == 0 {
		x = l0
		y = d
		goto e
	}
	E = base.I64_extend_i32_u(c)
	x = d<<(uint(base.I64_extend_i32_u(64-c))%64) | j(v(l0)>>(uint(E)%64))
	y = j(v(d) >> (uint(E) % 64))
	goto e
q:
	if G != 576460752303423488 {
		e = r
		goto f
	}
	e = r&1 + r
	goto f
r:
	H = e ^ 4503599627370496
	goto s
}
func Fn10092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, q, y, r, z, f, A, s, C, g, D, n, E, F i
	var G, d, H, K, L, N, O, t, P, Q, h, R, o, S, T, V i
	var e, W, X, Y i
	var w, Z, x, aa j
	k = 0
	l = m.G0
	w = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = w
	q = 1
	*I(p.Add(a, v(u(c))+136)) = q
	*B(p.Add(a, v(u(c))+132)) = b(q)
	*I(p.Add(a, v(u(c))+128)) = k
	*I(p.Add(a, v(u(c))+112)) = k
	y = 8
	*B(p.Add(a, v(u(c))+98)) = b(y)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = w
	Z = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	x = Z * 21
	if base.I32_wrap_i64(j(v(x)>>32)) != 0 {
		goto a
	}
	r = base.I32_wrap_i64(x)
b:
	*I(p.Add(a, v(u(c))+80)) = r
	z = 8
	*B(p.Add(a, v(u(c))+98)) = b(z)
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(f)
	*B(p.Add(a, v(u(c))+104)) = b(f)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = f
	*I(p.Add(a, u(c))) = 9762024
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(f)
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	A = m.G1
	s = A + 380
	C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	n = *I(p.Add(a, v(u(g))+4))
	if u(D-n) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = n + 8
	d = n
d:
	if d != 0 {
		goto e
	}
	H = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = 0
f:
	Q = *I(p.Add(a, u(s)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	o = *I(p.Add(a, v(u(h))+4))
	if u(R-o) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(h))+4)) = o + 8
	e = o
h:
	if e != 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = 0
	return c
a:
	r = -1
	goto b
j:
	N = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 1))))
	if O != 1 {
		goto k
	}
	t = 0
	*I(p.Add(a, v(u(c))+36)) = t
	*B(p.Add(a, v(u(c))+40)) = b(t)
	P = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
k:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
l:
	return 0
c:
	E = Fn52150(m, g, 8)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		d = E
		goto d
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = l1
	K = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = d
	L = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = L + 1
	goto f
g:
	S = Fn52150(m, h, 8)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		e = S
		goto h
	}
	m.ExcPending = 0
	m.G0 = l
	Fn8954(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l2
	X = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4))) = e
	Y = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = Y + 1
	return c
}
func Fn10799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, c, ae, af, ag, ah, w, ai, aj, ak, al, s, am, x, an, ao i
	var l, t, y, ap, h, n, aq, z, ar, A, C, e, f, o, D, E i
	var q, as, at, au, av, aw, F, G, ax, ay, az, H, d, aA, g, aB i
	var K, L, aC, aD, N, O, P, Q, R, S, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, r, aN, T, aO, aP, U, aQ, V, W, aR, aS, aT, aU i
	var aV, X, Y i
	var aW, Z, aa, ab, ac, aX j
	_, _ = au, aJ
	ad = m.G0
	c = ad - 528
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 524, 4))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	switch ae {
	case 0, 1, 3:
		goto f
	case 2:
		goto g
	default:
	}
	*I(p.Add(a, v(u(c))+524)) = 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 136, 4)))
	aJ = m.T0[aI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	T = 4
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 208, 4)))
	U = m.T0[aP].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	V = 6
	if u(U) < u(V) {
		goto i
	}
	W = V
j:
	aR = Fn65686(m, l1, c+8, W)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+520)) = aR
	aT = *I(p.Add(a, v(u(c))+524))
	aU = Fn10785(m, l0, c+8, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto k
	}
	X = T
l:
	Y = X
m:
	m.G0 = c + 528
	return Y
d:
	aN = *I(p.Add(a, v(u(c))+524))
	if aN == 0 {
		Y = r
		goto m
	}
	T = r
	goto h
n:
	aL = Fn10800(m, l0, l1, c+524)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	r = aL
	goto d
g:
	aw = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 1764, 4)))
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 4528, 8)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	m.T0[ay].(func(*base.Module, i, i, j))(m, G, c+8, aW)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = Z
	*J(p.Add(a, v(u(c))+20)) = Z
	H = 0
	*I(p.Add(a, v(u(c))+40)) = H
	d = c + 8
	aA = m.G0
	g = aA - 16
	m.G0 = g
	aB = i(*B(p.Add(a, v(u(l1))+28)))
	if aB == H {
		goto o
	}
	L = 1
p:
	aC = Fn65711(m, d, l1, L, g+8, g+4)
	a = m.M
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 1))) = b(aC)
	*I(p.Add(a, v(u(d))+8)) = 0
	*J(p.Add(a, u(d))) = 0
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, v(u(d))+24)) = aD
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	ab = 86400
	ac = base.I64_div_s(aa, ab)
	N = base.I32_wrap_i64(aa - ac*ab)
	O = 3600
	P = base.I32_div_s(N, O)
	*I(p.Add(a, v(u(d))+12)) = P
	Q = N - P*O
	R = 60
	S = base.I32_div_s(base.I32_extend16_s(Q), R)
	*I(p.Add(a, v(u(d))+16)) = base.I32_extend16_s(S)
	*I(p.Add(a, v(u(d))+20)) = base.I32_extend16_s(Q - S*R)
	Fn65706(m, base.I64_extend32_s(ac), d, c+12, c+16)
	a = m.M
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = 1
	m.G0 = g + 16
	aF = Fn10800(m, l0, c+8, c+524)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	r = aF
	goto d
f:
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, v(u(l1))+4))
	if af|ag != 0 {
		w = 1
		goto r
	}
	ah = *I(p.Add(a, v(u(l1))+8))
	w = base.B2i32(ah != 0)
r:
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 408, 4)))
	s = m.T0[al].(func(*base.Module, i, i) i)(m, l0, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if w == 0 {
		goto s
	}
	if s&17 == 1 {
		goto t
	}
	x = 32
	an = *I(p.Add(a, v(u(l1))+4))
	if an == 0 {
		e = x
		goto b
	}
	ao = *I(p.Add(a, v(u(l1))+8))
	if ao == 0 {
		e = x
		goto b
	}
t:
	l = 0
	if s&64 != 0 {
		f = l
		goto c
	}
	t = *I(p.Add(a, v(u(l1))+4))
	if t == 0 {
		f = l
		goto c
	}
	y = *I(p.Add(a, v(u(l1))+8))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[2]))), 0, 1))))
	if u(y) <= u(ap) {
		f = l
		goto c
	}
	h = 2
	if t != h {
		e = h
		goto b
	}
	n = *I(p.Add(a, u(l1)))
	if n&3 != 0 {
		e = h
		goto b
	}
	aq = base.I32_rem_u_s(n, i(100))
	if aq != 0 {
		A = 1
		goto u
	}
	z = 0
	ar = base.I32_rem_u_s(n, i(400))
	A = base.B2i32(n != z) & base.B2i32(ar == z)
u:
	if y != 29 {
		e = h
		goto b
	}
	if A == 0 {
		e = h
		goto b
	}
	f = l
c:
	if f == 0 {
		goto n
	}
	o = *I(p.Add(a, v(u(c))+524))
	if o&16 == 0 {
		goto v
	}
	q = 1
e:
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 136, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l0)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		r = q
		goto d
	}
a:
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+524)), 0, 4))) = e
	f = 1
	goto c
s:
	C = 0
	if s&32 == C {
		f = C
		goto c
	}
	e = 8
	goto b
v:
	D = 2
	if o&D != 0 {
		q = 3
		goto e
	}
	if o&1 != 0 {
		q = D
		goto e
	}
	if o&40 != 0 {
		goto w
	}
	E = 0
x:
	q = E
	goto e
w:
	E = 7
	goto x
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = K
	aE = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aE
	aX = *J(p.Add(a, v(u(l1))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = aX
	goto q
o:
	K = *I(p.Add(a, v(u(l1))+12))
	if u(K) <= 23 {
		goto y
	}
	L = -1
	goto p
i:
	W = U
	goto j
k:
	X = 7
	goto l
}
func Fn11027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, s, t, w, x, y, z, A, g, C, D, E, F, h i
	var G, H, J, K, L, N, d, O, P, Q, R, k, S, T, U, V i
	var l, W, X, Y, n, o, q, Z, aa, e, ab, ac, ad i
	var ae, af j
	r = m.G0
	c = r - 64
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(f)
	*B(p.Add(a, v(u(c))+36)) = b(f)
	*I(p.Add(a, v(u(c))+32)) = 0
	s = Fn11016(m, l0, c+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	x = Fn28922(m, c+32, c+16, c, l1, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	R = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	if k == 0 {
		goto g
	}
	S = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto h
	}
g:
	V = *I(p.Add(a, v(u(c))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	if l == 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(c))+16))
	m.T0[l].(func(*base.Module, i))(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto j
	}
i:
	n = 0
	if x == n {
		q = n
		goto k
	}
e:
	base.MemoryFill(m, l1, i(0), i(40))
	o = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = o
	q = o
k:
	Z = i(*B(p.Add(a, v(u(c))+56)))
	if Z != 1 {
		goto c
	}
	aa = i(*B(p.Add(a, v(u(c))+36)))
	if aa&1 != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+32))
	if e == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	m.T0[ac].(func(*base.Module, i))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return q
a:
	K = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if L != 1 {
		goto d
	}
	N = i(*B(p.Add(a, v(u(c))+36)))
	if N&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return 0
f:
	z = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if g == 0 {
		goto l
	}
	C = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto m
	}
l:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if h == 0 {
		goto n
	}
	G = *I(p.Add(a, v(u(c))+16))
	m.T0[h].(func(*base.Module, i))(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, f, r, s, t, w, x, y, z, g, A, C, D, E, h i
	var F, G, H, J, K, L, d, N, O, P, Q, k, R, S, T, U i
	var l, V, W, X, n, o, Y, Z, e, aa, ab, ac i
	var ad, ae j
	q = m.G0
	c = q - 64
	m.G0 = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(f)
	*B(p.Add(a, v(u(c))+36)) = b(f)
	*I(p.Add(a, v(u(c))+32)) = 0
	r = Fn11016(m, l0, c+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+28)) = 9780968
	*I(p.Add(a, v(u(c))+24)) = 5071
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(c))+16)) = t
	*I(p.Add(a, v(u(c))+12)) = 9781020
	*I(p.Add(a, v(u(c))+8)) = 5072
	w = Fn28923(m, c+32, c+16, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(c))+12))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if k == 0 {
		goto g
	}
	R = *I(p.Add(a, u(c)))
	m.T0[k].(func(*base.Module, i))(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto h
	}
g:
	U = *I(p.Add(a, v(u(c))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if l == 0 {
		goto i
	}
	V = *I(p.Add(a, v(u(c))+16))
	m.T0[l].(func(*base.Module, i))(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto j
	}
i:
	n = 0
	if w == n {
		o = n
		goto k
	}
e:
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	o = 1
k:
	Y = i(*B(p.Add(a, v(u(c))+56)))
	if Y != 1 {
		goto c
	}
	Z = i(*B(p.Add(a, v(u(c))+36)))
	if Z&1 != 0 {
		goto c
	}
	e = *I(p.Add(a, v(u(c))+32))
	if e == 0 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i))(m, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
c:
	m.G0 = c + 64
	return o
a:
	J = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if K != 1 {
		goto d
	}
	L = i(*B(p.Add(a, v(u(c))+36)))
	if L&1 != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(c))+32))
	if d == 0 {
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	m.T0[O].(func(*base.Module, i))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
d:
	{
		m.ExcTag = u(J)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
b:
	return 0
f:
	y = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if g == 0 {
		goto l
	}
	A = *I(p.Add(a, u(c)))
	m.T0[g].(func(*base.Module, i))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if h == 0 {
		goto n
	}
	F = *I(p.Add(a, v(u(c))+16))
	m.T0[h].(func(*base.Module, i))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto a
m:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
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
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11973(m *base.Module, l0 float64, l1 float64) float64 {
	var b, h, a, z, A, B, C, k, D, E, F, l, n, o, G, H j
	var q, r, c, s, I, t, J j
	var K, u, L, M, N, O, w, e, P, Q, R, x, f, S, T, y i
	var U, V, g i
	var W, X d
	b = base.I64_reinterpret_f64(l1)
	h = b << 1
	if h == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	K = 2047
	u = base.I32_wrap_i64(j(v(a)>>52)) & K
	if u != K {
		goto e
	}
a:
	W = base.F64_mul(l0, l1)
	return base.F64_div(W, W)
e:
	z = a << 1
	if v(h) < v(z) {
		goto f
	}
	if z == h {
		goto g
	}
	X = l0
h:
	return X
f:
	L = base.I32_wrap_i64(j(v(b)>>52)) & 2047
	if u != 0 {
		goto i
	}
	M = 0
	A = a << 12
	if A < 0 {
		w = M
		goto j
	}
	B = A
	N = M
k:
	O = N + -1
	C = B << 1
	if -1 < C {
		B = C
		N = O
		goto k
	}
	w = O
j:
	k = a << (uint(base.I64_extend_i32_u(1-w)) % 64)
	e = w
l:
	if L != 0 {
		goto m
	}
	P = 0
	D = b << 12
	if D < 0 {
		x = P
		goto n
	}
	E = D
	Q = P
o:
	R = Q + -1
	F = E << 1
	if -1 < F {
		E = F
		Q = R
		goto o
	}
	x = R
n:
	l = b << (uint(base.I64_extend_i32_u(1-x)) % 64)
	f = x
p:
	if e <= f {
		q = k
		y = e
		goto b
	}
	n = k
	S = e
q:
	o = n - l
	if o < 0 {
		G = n
		goto c
	}
	if o != 0 {
		G = o
		goto c
	}
	return base.F64_mul(l0, d(0))
g:
	X = base.F64_mul(l0, d(0))
	goto h
i:
	k = a&4503599627370495 | 4503599627370496
	e = u
	goto l
m:
	l = b&4503599627370495 | 4503599627370496
	f = L
	goto p
b:
	r = q - l
	if r < 0 {
		c = q
		goto d
	}
	if r != 0 {
		c = r
		goto d
	}
	return base.F64_mul(l0, d(0))
r:
	q = H
	y = f
	goto b
c:
	H = G << 1
	T = S + -1
	if f < T {
		n = H
		S = T
		goto q
	}
	goto r
d:
	if v(c) <= 4503599627370495 {
		goto s
	}
	g = y
	t = c
t:
	if g < 1 {
		goto u
	}
	J = t + -4503599627370496 | base.I64_extend_i32_u(g)<<52
v:
	return base.F64_reinterpret_i64(J | a&j(-9223372036854775807-1))
s:
	s = c
	U = y
w:
	V = U + -1
	I = s << 1
	if v(s) < 2251799813685248 {
		s = I
		U = V
		goto w
	}
	g = V
	t = I
	goto t
u:
	J = j(v(t) >> (uint(base.I64_extend_i32_u(1-g)) % 64))
	goto v
}
func Fn13368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, c, Y, Z, x, aa, ab, e, ac, ad, ae, af, ag, ah, ai, aj i
	var y, ak, al, am, an, ao, l, n, f, z, o, ap, A, aq, C, D i
	var E, F, G, ar, as, at, q, r, g, H, s, au, K, av, L, N i
	var aw, ax, ay, O, P, az, h, Q, t, R, aA, aB, S, aC, aD, aE i
	var T, aF, aG, U, aH, w, V, W, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, d i
	var aT j
	X = m.G0
	c = X - 32
	m.G0 = c
	Y = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if Z != 0 {
		goto h
	}
	x = Y + 384
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 101, 1))))
	if aa&16 == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	if ab != 0 {
		goto c
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	ac = *I(p.Add(a, u(l1)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 172, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 247 {
		goto c
	}
	ag = *I(p.Add(a, u(l1)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 136, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto i
	}
	y = 0
	Fn52178(m, 1416, y, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = 7
b:
	m.G0 = c + 32
	return d
h:
	aR = Fn13271(m, l0, l1, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aR
	goto b
c:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	if ay&8 == 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(l1))+24))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 364, 4)))
	if az == 0 {
		goto d
	}
	h = 0
	Q = P
	t = O
j:
	R = i(1) << (uint(h&7) % 32)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 20, 4)))
	S = i(u(h) >> 3)
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+S)), 0, 1))))
	if R&aC == 0 {
		w = Q
		V = t
		goto k
	}
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 340, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	T = aE + S
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aG = i(j(aF) | j(R))
	*B(p.Add(a, u(T))) = b(aG)
	U = *I(p.Add(a, v(u(l1))+24))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	w = aH
	V = U
k:
	W = h + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	if u(W) < u(aI) {
		h = W
		Q = w
		t = V
		goto j
	}
d:
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 148, 4)))
	m.T0[aK].(func(*base.Module, i))(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	aN = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 356, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i) i)(m, l1, aM)
	a = m.M
	aQ = m.ExcPending
	if aQ == 0 {
		d = aP
		goto b
	}
a:
	return 0
i:
	al = *I(p.Add(a, v(u(l0))+128))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 24, 1))))
	if am != 1 {
		goto l
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 52, 4)))
	l = 1423
	n = 0
	f = -40
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[3]))), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[4]))), 0, 4)))
	if l < o {
		goto e
	}
	if z+o <= l {
		goto e
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	A = 2
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap+(l-o)<<(uint(A)%32)+n<<(uint(A)%32))), 0, 4)))
	D = aq
n:
	E = *I(p.Add(a, v(u(l0))+144))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 192, 4)))
	if F != 0 {
		goto o
	}
	G = E
p:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aT
	Fn25222(m, e, 1, 1423, D, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	d = 7
	goto b
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1756, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 52, 4)))
	q = 1364
	r = 0
	g = -40
q:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	if q < s {
		goto f
	}
	if H+s <= q {
		goto f
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	K = 2
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+(q-s)<<(uint(K)%32)+r<<(uint(K)%32))), 0, 4)))
	N = av
r:
	aw = *I(p.Add(a, v(u(l1))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = aw
	Fn25222(m, e, 1, 1364, N, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	d = 7
	goto b
s:
	D = 433701
	goto n
e:
	C = f + 4
	if C != 0 {
		n = z + n
		f = C
		goto m
	}
	goto s
o:
	G = F
	goto p
g:
	N = 433701
	goto r
f:
	L = g + 4
	if L != 0 {
		r = H + r
		g = L
		goto q
	}
	goto g
	goto g
}
func Fn13958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, F, G, H, J, K, L, N, O, P, Q, R, S, T, U, V i
	var h, W, X, Y, Z, j, k, aa, c, l, n, ab, ac, o, q, r i
	var ad, d, s, ae, af, t, w, x, ag, e, y, ah, ai, z, A, C i
	var aj, f, D, ak, al, E, g, am i
	b = l0
e:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn13952(m, F, b, l1, G, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	switch K + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto k
	case 15:
		goto l
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		g = 96
		goto d
	case 19:
		goto m
	case 21:
		goto n
	case 22:
		goto o
	case 29:
		goto c
	}
b:
	return
a:
	return
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4)))
	b = am
	goto e
c:
	g = 100
	goto d
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == 0 {
		goto b
	}
	aj = *I(p.Add(a, v(u(A))+4))
	f = aj
	D = C << 2
p:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn13958(m, ak, l1, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	E = D + -4
	if E != 0 {
		f = f + 4
		D = E
		goto p
	}
	goto b
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if x == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(w))+4))
	e = ag
	y = x << 2
q:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn13958(m, ah, l1, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	z = y + -4
	if z != 0 {
		e = e + 4
		y = z
		goto q
	}
	goto b
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	if r == 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(q))+4))
	d = ad
	s = r << 2
r:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13958(m, ae, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = s + -4
	if t != 0 {
		d = d + 4
		s = t
		goto r
	}
	goto b
o:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, Y, l1, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if k == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(j))+4))
	c = aa
	l = k * 36
s:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	if n != l1 {
		goto t
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn13959(m, ab, n, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
t:
	o = l + -36
	if o != 0 {
		c = c + 36
		l = o
		goto s
	}
	goto b
n:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if h != l1 {
		goto b
	}
	W = *I(p.Add(a, v(u(b))+96))
	Fn13959(m, W, h, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
m:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, U, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 108
	goto d
l:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, S, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, Q, l1, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, O, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 4)))
	Fn13958(m, L, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, J, K, L, N, k, O, P, Q, R, S, T, U, V, W i
	var X, Y, l, Z, aa, n, o, ab, d, q, r, ac, ad, s, t, w i
	var ae, g, x, af, ag, y, z, A, ah, h, C, ai, aj, D, E, F i
	var ak, j, G, al, am, H, e, f, an i
	c = l0
	b = l1
e:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	Fn13952(m, J, c, b, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 96
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	switch O + -13 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	case 12:
		goto i
	case 13:
		goto j
	case 14:
		goto k
	case 15:
		goto l
	case 16, 17, 18, 20, 23, 25, 26, 27, 28, 30, 31, 32:
		e = b
		f = k
		goto d
	case 19:
		goto m
	case 21:
		goto n
	case 22:
		goto o
	case 29:
		goto c
	}
b:
	return
a:
	return
d:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 4)))
	c = an
	b = e
	goto e
c:
	e = b
	f = 100
	goto d
h:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if F == 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(E))+4))
	j = ak
	G = F << 2
p:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	Fn13959(m, al, b, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	H = G + -4
	if H != 0 {
		j = j + 4
		G = H
		goto p
	}
	goto b
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	if A == 0 {
		goto b
	}
	ah = *I(p.Add(a, v(u(z))+4))
	h = ah
	C = A << 2
q:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Fn13959(m, ai, b, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = C + -4
	if D != 0 {
		h = h + 4
		C = D
		goto q
	}
	goto b
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	if w == 0 {
		goto b
	}
	ae = *I(p.Add(a, v(u(t))+4))
	g = ae
	x = w << 2
r:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn13959(m, af, b, l2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = x + -4
	if y != 0 {
		g = g + 4
		x = y
		goto r
	}
	goto b
o:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, Z, b, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if o == 0 {
		goto b
	}
	ab = *I(p.Add(a, v(u(n))+4))
	d = ab
	q = o * 36
s:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if r != b {
		goto t
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn13959(m, ac, r, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
t:
	s = q + -36
	if s != 0 {
		d = d + 36
		q = s
		goto s
	}
	goto b
n:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if l == b {
		e = l
		f = k
		goto d
	}
	goto b
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, X, b, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = b
	f = 108
	goto d
l:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, V, b, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
k:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, T, b, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
j:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, R, b, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	Fn13959(m, P, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn15150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, l, n, d, x, y, z, A, C, D, E, F, o, G, J i
	var K, g, q, L, N, O, h, r, P, Q, s, R, T, t, U, V i
	var W, X, Y, Z, aa, f, ab, ac, ad, ae, e i
	var af, ag j
	w = m.G0
	c = w - 32
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l1 != 0 {
		goto e
	}
	n = 9359917
f:
	d = Fn9646(m, c+16, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn15645(m, l, 25427968, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto g
	}
	if y != 25427968 {
		o = 0
		goto h
	}
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 826, 2))))
	o = base.B2i32(F&388 != 0)
h:
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < G {
		goto i
	}
	J = *I(p.Add(a, u(d)))
	K = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, J, K&2147483647)
	a = m.M
i:
	if o != 0 {
		e = 1
		goto b
	}
	g = 1
	q = 0
	L = Fn15060(m, l0, 25427968, l1, c+12, q, q, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = g
		goto b
	}
	O = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 2))))
	if O&388 != 0 {
		e = g
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+v(k[5])))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(r)
	*I(p.Add(a, v(u(c))+20)) = 1
	*I(p.Add(a, v(u(c))+16)) = l0
	P = Fn15792(m, c+16, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	if P == 0 {
		f = r
		goto d
	}
	if l3 != 0 {
		goto j
	}
	s = 17822436
k:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	t = Fn15147(m, R, h+564, T, l1, h+100, l2, 0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	if t == 0 {
		f = 0
		goto d
	}
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 38, 2))))
	f = base.B2i32(aa&388 != 0)
d:
	ab = i(*B(p.Add(a, v(u(c))+24)))
	if ab != 1 {
		e = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	ac = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, ac+776, c+28)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto l
	}
	e = f
b:
	m.G0 = c + 32
	return e
g:
	A = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < C {
		goto m
	}
	D = *I(p.Add(a, u(d)))
	E = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, D, E&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
a:
	return 0
e:
	n = l1
	goto f
c:
	V = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if W != 1 {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	X = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, X+776, c+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto o
	}
n:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
j:
	s = 17822432
	goto k
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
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
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn15694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var Z, f, c, aa, d, ab, e, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA i
	var aB, aC, aD, aE, aF, z, aG, aH, aI, aJ, A, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, C i
	var D, h, a4, l, E, a5, a6, F, a7, G, n, o, q, H, J, K i
	var L, N, r, O, P, k, a8, s, Q, a9, ba, R, bb, T, t, w i
	var x, U, V, W, X, Y, y, g i
	var bc, bd, be, bf j
	_ = aH
	Z = m.G0
	f = Z - 48
	m.G0 = f
	c = Fn15512(m, f+12, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968756
	d = Fn15512(m, l0+4, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	e = Fn15512(m, l0+40, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 4
	*I(p.Add(a, v(u(l0))+84)) = l7
	*I(p.Add(a, v(u(l0))+80)) = l4
	*I(p.Add(a, v(u(l0))+76)) = l3
	ax = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ax {
		goto i
	}
	ay = *I(p.Add(a, v(u(c))+24))
	az = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ay, az&2147483647)
	a = m.M
i:
	aA = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aA {
		goto j
	}
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
j:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		goto k
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = 0
	*I(p.Add(a, u(l0))) = 9968780
	z = Fn15670(m, l0+96, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	aH = Fn15670(m, l0+104, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = l8
	if l8 != 0 {
		goto m
	}
	g = 0
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(g)
	m.G0 = f + 48
	return l0
a:
	return 0
c:
	an = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ao {
		goto n
	}
	ap = *I(p.Add(a, v(u(c))+24))
	aq = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
n:
	ar = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ar {
		goto o
	}
	as = *I(p.Add(a, v(u(c))+12))
	at = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, as, at&2147483647)
	a = m.M
o:
	au = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < au {
		goto p
	}
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, av, aw&2147483647)
	a = m.M
p:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
h:
	ad = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < ae {
		goto q
	}
	af = *I(p.Add(a, v(u(d))+24))
	ag = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, af, ag&2147483647)
	a = m.M
q:
	ah = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < ah {
		goto r
	}
	ai = *I(p.Add(a, v(u(d))+12))
	aj = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
r:
	ak = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < ak {
		goto s
	}
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, al, am&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
d:
	aL = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968756
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 35, 1))))
	if -1 < aM {
		goto t
	}
	aN = *I(p.Add(a, v(u(e))+24))
	aO = *I(p.Add(a, v(u(e))+32))
	Fn9018(m, aN, aO&2147483647)
	a = m.M
t:
	aP = i(*S(p.Add(a, v(u(e))+23)))
	if -1 < aP {
		goto u
	}
	aQ = *I(p.Add(a, v(u(e))+12))
	aR = *I(p.Add(a, v(u(e))+20))
	Fn9018(m, aQ, aR&2147483647)
	a = m.M
u:
	aS = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < aS {
		goto v
	}
	aT = *I(p.Add(a, u(e)))
	aU = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aT, aU&2147483647)
	a = m.M
v:
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	if -1 < aV {
		goto w
	}
	aW = *I(p.Add(a, v(u(d))+24))
	aX = *I(p.Add(a, v(u(d))+32))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
w:
	aY = i(*S(p.Add(a, v(u(d))+23)))
	if -1 < aY {
		goto x
	}
	aZ = *I(p.Add(a, v(u(d))+12))
	a0 = *I(p.Add(a, v(u(d))+20))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
x:
	a1 = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < a1 {
		goto y
	}
	a2 = *I(p.Add(a, u(d)))
	a3 = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(aL)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
l:
	aJ = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if A == 0 {
		goto z
	}
	aK = Fn15674(m, A)
	a = m.M
	Fn9018(m, aK, 20)
	a = m.M
z:
	*I(p.Add(a, v(u(z))+4)) = 0
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto d
e:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	C = 0
	D = l8 + 100
	h = Fn9478(m, D)
	a = m.M
	a4 = *I(p.Add(a, v(u(l0))+44))
	l = i(*S(p.Add(a, v(u(l0))+51)))
	if l < C {
		goto A
	}
	E = l
B:
	if h != E {
		g = C
		goto b
	}
	if h != -1 {
		goto C
	}
	Fn15192(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto D
	}
	goto e
A:
	E = a4
	goto B
C:
	F = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l < F {
		goto E
	}
	G = e
F:
	n = 0
	if h == n {
		r = n
		goto f
	}
	o = G
	q = D
	H = h
G:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if J != K {
		goto H
	}
	L = 1
	N = H + -1
	if N != 0 {
		o = o + L
		q = q + L
		H = N
		goto G
	}
	r = n
f:
	if r != 0 {
		g = F
		goto b
	}
	O = 0
	P = l8 + 564
	k = Fn9478(m, P)
	a = m.M
	a8 = *I(p.Add(a, v(u(l0))+56))
	s = i(*S(p.Add(a, v(u(l0))+63)))
	if s < O {
		goto I
	}
	Q = s
J:
	if k != Q {
		g = O
		goto b
	}
	if k != -1 {
		goto K
	}
	Fn15192(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto L
	}
	goto e
D:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	G = a7
	goto F
H:
	r = J - K
	goto f
I:
	Q = a8
	goto J
K:
	R = l0 + 52
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if s < 0 {
		goto M
	}
	T = R
N:
	t = 0
	if k == t {
		y = t
		goto g
	}
	w = T
	x = P
	U = k
O:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if V != W {
		goto P
	}
	X = 1
	Y = U + -1
	if Y != 0 {
		w = w + X
		x = x + X
		U = Y
		goto O
	}
	y = t
g:
	g = base.B2i32(y == 0)
	goto b
L:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	T = bb
	goto N
P:
	y = V - W
	goto g
}
func Fn16346(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, c, d, g, N, e, O, l, P, n, Q, R, f, S, o, T i
	var q, r, U, V, W, X, Y, Z, s, aa, t, h, ab, ac, w, ad i
	var ae, x, af, ag, ah, y, z, ai, A, C, aj, ak, al, am, an, D i
	var E, ao, F, G, ap, aq, ar, as, at, H, k, au, av, aw, ax, ay i
	var az, aA, aB, aC, aD, aE i
	var K, aF, aG j
	_ = af
	L = m.G0
	c = L - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 836, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 840, 4)))
	if g == N {
		f = g
		goto d
	}
	e = g
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, O)
	a = m.M
	K = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = K
	l = e + 8
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn9058(m, P)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = K
	n = e + 16
	Q = *I(p.Add(a, v(u(d))+840))
	if n != Q {
		e = n
		goto e
	}
	R = *I(p.Add(a, v(u(d))+836))
	f = R
d:
	*J(p.Add(a, v(u(d))+836)) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 844, 4)))
	o = 0
	*I(p.Add(a, v(u(d))+844)) = o
	if f == o {
		goto f
	}
	Fn9018(m, f, S-f)
	a = m.M
f:
	T = *I(p.Add(a, v(u(l0))+4))
	q = T + 860
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if r == 0 {
		goto g
	}
	U = Fn15674(m, r)
	a = m.M
	Fn9018(m, U, 20)
	a = m.M
g:
	*I(p.Add(a, v(u(q))+4)) = 0
	V = *I(p.Add(a, v(u(l0))+4))
	Fn15648(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(X)
	*I(p.Add(a, v(u(c))+20)) = 1
	Y = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+16)) = Y
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	s = Fn15792(m, c+16, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	t = *I(p.Add(a, v(u(l0))+4))
	h = Fn15790(m, t+564, t+100, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	w = *I(p.Add(a, v(u(l0))+4))
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 17822376, 4)))
	Fn15809(m, c+8, ad, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 824, 4))) = ac
	x = w + 860
	if x == c+8 {
		goto j
	}
	af = Fn15676(m, x, c+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto k
	}
j:
	D = c + 8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if E == 0 {
		goto l
	}
	ao = Fn15674(m, E)
	a = m.M
	Fn9018(m, ao, 20)
	a = m.M
l:
	*I(p.Add(a, v(u(D))+4)) = 0
	F = c + 8
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if G == 0 {
		goto m
	}
	ap = Fn15674(m, G)
	a = m.M
	Fn9018(m, ap, 20)
	a = m.M
m:
	*I(p.Add(a, v(u(F))+4)) = 0
i:
	aq = i(*B(p.Add(a, v(u(c))+24)))
	if aq != 1 {
		goto n
	}
	*I(p.Add(a, v(u(c))+8)) = 9969724
	ar = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, ar+776, c+8)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 0
	*B(p.Add(a, v(u(c))+24)) = b(at)
n:
	H = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 1072, 4)))
	ax = Fn15796(m, H, au, av, k+100, aw, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 828, 4))) = ax
c:
	m.G0 = c + 32
	return s ^ 1
b:
	return 0
a:
	az = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if aA != 1 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 9969724
	aB = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, aB+776, c+28)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto p
	}
o:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
h:
	ak = i(*B(p.Add(a, v(u(c))+24)))
	if ak != 1 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 9969724
	al = *I(p.Add(a, v(u(c))+16))
	Fn15035(m, al+776, c+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto q
	}
	goto c
k:
	ah = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = c + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == 0 {
		goto r
	}
	ai = Fn15674(m, z)
	a = m.M
	Fn9018(m, ai, 20)
	a = m.M
r:
	*I(p.Add(a, v(u(y))+4)) = 0
	A = c + 8
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if C == 0 {
		goto s
	}
	aj = Fn15674(m, C)
	a = m.M
	Fn9018(m, aj, 20)
	a = m.M
s:
	*I(p.Add(a, v(u(A))+4)) = 0
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
q:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn18077(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var K, n, o, L, q, N, O, e, P, f, g, d, Q, r, R, S i
	var s, T, t, U, V, W, w, X, x, Y, c, y, Z, aa, ab, h i
	var ac, ad, ae, af, ag, k, ah, ai, aj, ak, z, al, l, A i
	var C, D, am, E, F, an, ao, G, H, ap j
	_, _, _ = Z, ae, aj
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if K != 1 {
		A = 0
		goto e
	}
	n = base.I32_wrap_i64(l2)
	o = n << 1
	L = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < L-q {
		e = q
		goto f
	}
	Fn17613(m, l0+52, o|1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+64))
	e = O
f:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	P = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(P)
	if l2 == 0 {
		goto g
	}
	f = l1
	C = l2
h:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	d = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = d + 1
	if g == 47 {
		goto i
	}
	if g != 126 {
		goto j
	}
	Q = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	r = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = r + 1
	R = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(R)
b:
	D = C + -1
	if D != 0 {
		f = f + 1
		C = D
		goto h
	}
g:
	t = *I(p.Add(a, v(u(l0))+40))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t+-96)), 0, 4)))
	V = Fn18093(m, U, t+-104, l1, l2, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto k
	}
	w = 0
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if X&1 == w {
		l = w
		goto l
	}
k:
	x = *I(p.Add(a, v(u(l0))+36))
	Y = *I(p.Add(a, v(u(l0))+40))
	if x == Y {
		goto m
	}
	c = x
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if y == 0 {
		goto o
	}
	Z = Fn18091(m, y, 5, l1, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if ab == 0 {
		goto c
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if am == 0 {
		goto c
	}
	h = 0
	E = 0
p:
	ac = *I(p.Add(a, v(u(c))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+h)), 0, 4)))
	ae = Fn18077(m, ad+-4, l1, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = E + 1
	an = *J(p.Add(a, v(u(c))+40))
	if v(F) < v(an) {
		h = h + 4
		E = F
		goto p
	}
c:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ag == 0 {
		goto d
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ao == 0 {
		goto d
	}
	k = 0
	G = 0
q:
	ah = *I(p.Add(a, v(u(c))+48))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 4)))
	aj = Fn18077(m, ai+-4, l1, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = G + 1
	ap = *J(p.Add(a, v(u(c))+56))
	if v(H) < v(ap) {
		k = k + 4
		G = H
		goto q
	}
d:
	z = c + 104
	al = *I(p.Add(a, v(u(l0))+40))
	if z != al {
		c = z
		goto n
	}
m:
	l = 1
l:
	*B(p.Add(a, v(u(l0))+152)) = b(l)
	A = l
e:
	return A
a:
	return 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	goto b
i:
	S = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(S)
	s = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = s + 1
	T = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(T)
	goto b
}
func Fn18275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, c, Y, Z, z, aa, ab, e, ac, ad, ae, af, A, ag, C, h i
	var ah, ai, aj, d, ak, l, n, D, al, E, F, o, G, f, q, am i
	var H, an, ao, ap, r, J, K, s, L, aq, N, ar, as, O, at, P i
	var au, av, aw, ax, Q, ay, az, t, w, g, R, x, aA, S, aB, T i
	var U, aC, aD, aE, aF, aG, V, aH, aI, W, aJ, y i
	var aK j
	X = m.G0
	c = X - 288
	m.G0 = c
	Y = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 144, 4)))
	e = m.T0[ab].(func(*base.Module, i, i) i)(m, z, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 106, 1))))
	if af != 0 {
		y = 0
		goto e
	}
	if e == 0 {
		goto b
	}
	A = l0 + 160
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = 1
	h = i(u(ag+C) >> (uint(C) % 32))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if u(h) < u(ah) {
		goto h
	}
	ai = Fn28750(m, A, h)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
h:
	*I(p.Add(a, v(u(l0))+164)) = h
	d = *I(p.Add(a, u(e)))
	ak = *I(p.Add(a, v(u(e))+4))
	l = d + ak
	n = *I(p.Add(a, v(u(l0))+160))
	D = 1
	if (l-d)&D == 0 {
		o = d
		G = n
		goto i
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(al<<2)), 11141584, 4)))
	if 255 < E {
		s = D
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(E)
	F = 1
	o = d + F
	G = n + F
i:
	if o != l {
		goto j
	}
	L = 0
k:
	if L != 0 {
		goto b
	}
	aq = 0
	*B(p.Add(a, v(u(l0))+106)) = b(aq)
	y = A
e:
	m.G0 = c + 288
	return y
a:
	return 0
b:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(N)
	*I(p.Add(a, v(u(c))+24)) = 256
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = ar
	*I(p.Add(a, v(u(c))+16)) = N
	*I(p.Add(a, v(u(c))+12)) = c + 32
	as = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	at = m.G1
	P = at + 384
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 220, 4)))
	m.T0[aw].(func(*base.Module, i, i, i, i))(m, O, au, c+12, 1024)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	Q = *I(p.Add(a, u(P)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 1756, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 52, 4)))
	t = 1411
	w = 0
	g = -40
l:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4)))
	if t < x {
		goto f
	}
	if R+x <= t {
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4)))
	S = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA+(t-x)<<(uint(S)%32)+w<<(uint(S)%32))), 0, 4)))
	U = aB
m:
	aC = Fn11009(m, c+12)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	*I(p.Add(a, v(u(c))+8)) = 35151
	*I(p.Add(a, v(u(c))+4)) = aC
	*I(p.Add(a, u(c))) = 349238
	Fn25222(m, Q, 1, 1411, U, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	aI = i(*B(p.Add(a, v(u(c))+28)))
	if aI != 1 {
		goto n
	}
	W = 0
	*I(p.Add(a, v(u(c))+24)) = W
	*B(p.Add(a, v(u(c))+28)) = b(W)
	aJ = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aJ)
	a = m.M
n:
	y = 0
	goto e
c:
	L = s
	goto k
j:
	f = o
	q = G
o:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	H = 2
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am<<(uint(H)%32))), 11141584, 4)))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao<<(uint(H)%32))), 11142608, 4)))
	r = an | ap
	J = base.B2i32(255 < r)
	if 255 < r {
		s = J
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(r)
	K = f + 2
	if K != l {
		f = K
		q = q + 1
		goto o
	}
	s = J
	goto c
d:
	aF = i(m.ExcTag)
	aK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aG != 1 {
		goto p
	}
	V = 0
	*I(p.Add(a, v(u(c))+24)) = V
	*B(p.Add(a, v(u(c))+28)) = b(V)
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aH)
	a = m.M
p:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aK)
		m.ExcPending = 1
	}
	goto a
g:
	U = 433701
	goto m
f:
	T = g + 4
	if T != 0 {
		w = R + w
		g = T
		goto l
	}
	goto g
	goto g
}
func Fn19353(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var V, W, b, k, w, X, Y, l, x, Z, y, aa, z, c, n, d i
	var o, ab, A, e, q, B, C, ac, D, ad, E, ae, af, ag, F, ah i
	var G, H, ai, aj, ak, K, L, al, am, an, N, O, P, ao, ap, aq i
	var ar, as, r, at, f i
	var s, t, g, h, Q, R, S, T j
	_, _ = Y, ab
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if V == 0 {
		goto f
	}
	Fn24151(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 1
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 8))) = l2
	b = *I(p.Add(a, v(u(l1))+168))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if l2 != -1 {
		goto g
	}
	w = *I(p.Add(a, v(u(l1))+204))
	if w == 0 {
		goto h
	}
	X = *I(p.Add(a, v(u(l1))+200))
	base.MemoryCopy(m, k, X, w)
h:
	*J(p.Add(a, v(u(l1))+192)) = 0
i:
	as = *I(p.Add(a, v(u(l1))+160))
	r = Fn25301(m, as, l0, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if l2 < 1 {
		f = r
		goto b
	}
	if r != 0 {
		f = r
		goto b
	}
	*J(p.Add(a, v(u(l1))+192)) = l2
	f = 0
b:
	return f
a:
	return 0
g:
	s = *J(p.Add(a, v(u(l1))+192))
	Y = base.B2i32(s == l2)
	if s == l2 {
		goto c
	}
	l = *I(p.Add(a, v(u(l1))+132))
	x = -1
	if x < l+x {
		goto j
	}
	Z = *I(p.Add(a, v(u(l1))+128))
	B = Z
	C = 0
k:
	ac = *I(p.Add(a, v(u(b))+4))
	D = B + C<<4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = Fn14705(m, ac, k, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E != 0 {
		G = E
		goto d
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 8)))
	if l2 <= R {
		goto c
	}
	S = l2 - R
l:
	af = *I(p.Add(a, v(u(b))+4))
	ag = *I(p.Add(a, v(u(b))+56))
	F = Fn14704(m, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if F != 0 {
		G = F
		goto d
	}
	T = S + -1
	if T != 0 {
		S = T
		goto l
	}
c:
	K = *I(p.Add(a, v(u(l1))+168))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 248, 4)))
	m.T0[am].(func(*base.Module, i, i))(m, L, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	N = (l4 + l3) << 4
	O = *I(p.Add(a, v(u(K))+4))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 280, 4)))
	if P == 0 {
		goto m
	}
	ao = *I(p.Add(a, v(u(l1))+128))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+N)), 0, 4)))
	aq = *I(p.Add(a, v(u(O))+36))
	base.MemoryCopy(m, ap, aq, P)
m:
	ar = *I(p.Add(a, v(u(l1))+128))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar+N)), 8, 8))) = l2
	if s == l2 {
		f = 0
		goto b
	}
	goto i
j:
	y = *I(p.Add(a, v(u(l1))+128))
	aa = *I(p.Add(a, v(u(l1))+216))
	z = l
	c = 0
	n = l<<4 + y + -8
	d = aa
n:
	o = z + -1
	t = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	if t == -1 {
		e = c
		q = d
		goto e
	}
	if l2 < t {
		e = c
		q = d
		goto e
	}
	g = l2 - t
	h = base.I64_extend_i32_s(d)
	ab = base.B2i32(g < h)
	if g < h {
		goto o
	}
	Q = h
p:
	if g < h {
		goto q
	}
	A = c
r:
	e = A
	q = base.I32_wrap_i64(Q)
e:
	if 0 < o {
		z = o
		c = e
		n = n + -16
		d = q
		goto n
	}
	B = y
	C = e
	goto k
o:
	Q = g
	goto p
q:
	A = o
	goto r
d:
	H = *I(p.Add(a, v(u(b))+4))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	m.T0[aj].(func(*base.Module, i, i, i))(m, H, G, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 1
}
func Fn19549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, y, z, A, C, l, D, E, g, F, n, o, c, k, G, K i
	var L, N, q, O, P, r, Q, R, s, S, T, t, U, V, W, X i
	var w i
	var Y, Z, e, x, d, aa j
	_ = G
	f = 0
	y = m.G0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9941168
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = Y
	C = 12
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+C)), 0, 8))) = Z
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
	D = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(D)
	E = 256
	*H(p.Add(a, v(u(l0))+96)) = h(E)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = e
	g = 1
	*B(p.Add(a, v(u(l0))+76)) = b(g)
	*J(p.Add(a, v(u(l0))+68)) = e
	*B(p.Add(a, v(u(l0))+64)) = b(g)
	*J(p.Add(a, v(u(l0))+56)) = e
	F = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if F&4096 != 0 {
		n = g
	} else {
		n = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = n
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = x
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = d
	o = 1
	*I(p.Add(a, v(u(l0))+136)) = o
	*B(p.Add(a, v(u(l0))+132)) = b(o)
	*I(p.Add(a, v(u(l0))+128)) = 2
	c = 0
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+124)) = A
	*I(p.Add(a, v(u(l0))+120)) = z
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+212)) = c
	k = 15060140
	*I(p.Add(a, v(u(l0))+208)) = k
	*J(p.Add(a, v(u(l0))+200)) = d
	*B(p.Add(a, v(u(l0))+196)) = b(c)
	*I(p.Add(a, v(u(l0))+192)) = c
	*I(p.Add(a, v(u(l0))+188)) = k
	*J(p.Add(a, v(u(l0))+180)) = d
	*B(p.Add(a, v(u(l0))+176)) = b(c)
	*I(p.Add(a, v(u(l0))+172)) = c
	*I(p.Add(a, v(u(l0))+168)) = k
	*J(p.Add(a, v(u(l0))+160)) = d
	*I(p.Add(a, u(l0))) = 10035672
	*I(p.Add(a, v(u(l0))+116)) = l0 + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = d
	G = Fn17274(m, l0+220, l1, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		L = i(m.ExcTag)
		aa = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = y
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))))
		if N != 1 {
		} else {
			q = 0
			*I(p.Add(a, v(u(l0))+212)) = q
			*B(p.Add(a, v(u(l0))+216)) = b(q)
			O = *I(p.Add(a, v(u(l0))+200))
			Fn9058(m, O)
			a = m.M
			*J(p.Add(a, v(u(l0))+200)) = 0
		}
		P = i(*B(p.Add(a, v(u(l0))+196)))
		if P != 1 {
		} else {
			r = 0
			*I(p.Add(a, v(u(l0))+192)) = r
			*B(p.Add(a, v(u(l0))+196)) = b(r)
			Q = *I(p.Add(a, v(u(l0))+180))
			Fn9058(m, Q)
			a = m.M
			*J(p.Add(a, v(u(l0))+180)) = 0
		}
		R = i(*B(p.Add(a, v(u(l0))+176)))
		if R != 1 {
		} else {
			s = 0
			*I(p.Add(a, v(u(l0))+172)) = s
			*B(p.Add(a, v(u(l0))+176)) = b(s)
			S = *I(p.Add(a, v(u(l0))+160))
			Fn9058(m, S)
			a = m.M
			*J(p.Add(a, v(u(l0))+160)) = 0
		}
		*I(p.Add(a, u(l0))) = 9948048
		T = i(*B(p.Add(a, v(u(l0))+40)))
		if T != 1 {
		} else {
			t = 0
			*I(p.Add(a, v(u(l0))+36)) = t
			*B(p.Add(a, v(u(l0))+40)) = b(t)
			U = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, U)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(L)
			m.ExcVals[0] = v(aa)
			m.ExcPending = 1
		}
		return 0
	}
	V = 245
	*B(p.Add(a, v(u(l0))+98)) = b(V)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 936, 4))) = 0
	*I(p.Add(a, v(u(l0))+48)) = 2
	*I(p.Add(a, v(u(l0))+44)) = 16044356
	W = 31
	*B(p.Add(a, v(u(l0))+104)) = b(W)
	*I(p.Add(a, v(u(l0))+80)) = -1
	X = *I(p.Add(a, base.MemoryEA(m, 12, 16044356, 4)))
	if X&4096 != 0 {
		w = 1
	} else {
		w = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = w
	return l0
}
func Fn20714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, B, C, l, D, g, n, h, d, s, E, F, G, H i
	var t, e, j, J, o, K, L, N, c, w, x, O, P, k, Q, q i
	var R, S, T, f, y, U, V, W, r i
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	B = Fn16390(m, A, 20000, b+15)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17710128, 4)))
	if l != 0 {
		goto e
	}
	g = D
f:
	n = *I(p.Add(a, v(u(l1))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1024, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if d == 0 {
		goto g
	}
	if g == d {
		e = d
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	F = Fn9471(m, s, E)
	a = m.M
	if F == 0 {
		e = d
		goto b
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = s
	*I(p.Add(a, u(b))) = G
	Fn52178(m, 1253, 0, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	r = 1
d:
	m.G0 = b + 16
	return r
a:
	return 0
e:
	g = l
	goto f
b:
	j = *I(p.Add(a, v(u(n))+12))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	o = *I(p.Add(a, v(u(j))+4))
	if u(J-o) < 24 {
		goto h
	}
	*I(p.Add(a, v(u(j))+4)) = o + 24
	c = o
i:
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = e
	*I(p.Add(a, v(u(c))+12)) = e
	*I(p.Add(a, v(u(c))+8)) = e
	if d != 0 {
		goto j
	}
	w = 0
k:
	if l != 0 {
		goto l
	}
	x = 3
m:
	*I(p.Add(a, v(u(c))+4)) = w | x
	*I(p.Add(a, u(c))) = 10273108
	O = m.G1
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+380)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	q = *I(p.Add(a, v(u(k))+4))
	if u(Q-q) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(k))+4)) = q + 8
	f = q
o:
	if f != 0 {
		goto p
	}
	y = 0
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 412, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = y
	r = y
	goto d
g:
	if g != 16005200 {
		goto q
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 1908, 4)))
	if t != 16005200 {
		e = t
		goto b
	}
q:
	e = g
	goto b
h:
	K = Fn52150(m, j, 24)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto i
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
j:
	w = 4
	goto k
l:
	x = 1
	goto m
n:
	R = Fn52150(m, k, 8)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = R
		goto o
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 412, 4)))
	*I(p.Add(a, v(u(h))+412)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = f
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 416, 4)))
	*I(p.Add(a, v(u(h))+416)) = W + 1
	r = 0
	goto d
}
func Fn20852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, S, T, U, d, t, V, w, f, W, X, x, g, Y, c i
	var Z, y, z, aa, A, C, ab, h, D, ac, ad, ae, af, ag, ah, E i
	var ai, k, l, F, aj, ak, n, o, G, al, q, am, H, K, L, N i
	var O, an, P, ao, r i
	var ap, s, Q, aq j
	_ = ag
	R = m.G0
	e = R - 80
	m.G0 = e
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	T = Fn16390(m, S, 20000, e+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		r = 1
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 4))) = t
	V = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, v(u(d))+148)) = V
	w = *I(p.Add(a, v(u(l1))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1024, 4)))
	W = i(*B(p.Add(a, v(u(l0))+32)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1029, 1))) = b(W)
	ap = *J(p.Add(a, v(u(d))+136))
	s = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(d))+136)) = ap | s
	X = *I(p.Add(a, v(u(l0))+40))
	if t != 0 {
		goto f
	}
	x = d + 148
g:
	*I(p.Add(a, v(u(d))+152)) = x
	g = 0
	Y = *I(p.Add(a, v(u(f))+76))
	c = Fn20689(m, e+4, w, Y, g, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = Q
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4))) = y
	z = l0 + 56
	*I(p.Add(a, v(u(c))+48)) = z
	aa = base.B2i32(s == 2048) | base.B2i32(s == 16384)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 1))) = b(aa)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	if C == y {
		goto c
	}
	ab = *I(p.Add(a, v(u(A))+4))
	h = ab
	D = C << 2
h:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ad = Fn20850(m, ac, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto i
	}
	if ad != 0 {
		goto d
	}
	E = D + -4
	if E == 0 {
		goto c
	}
	h = h + 4
	D = E
	goto h
b:
	m.G0 = e + 80
	return r
a:
	return 0
f:
	x = X
	goto g
e:
	l = *I(p.Add(a, v(u(c))+20))
	F = *I(p.Add(a, v(u(c))+24))
	if l == F {
		goto j
	}
	aj = *I(p.Add(a, v(u(c))+16))
	ak = *I(p.Add(a, v(u(c))+36))
	n = l
	o = l * 40
k:
	G = base.I32_div_u_s(n, i(25))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(aj+ak<<2+G<<2)), 0, 4)))
	q = al + (o - G*1000)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4)))
	H = 1
	K = i(u(am) >> (uint(H) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(q+12)), 0, 4))) = K
	*I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4))) = K
	L = n + H
	if F != L {
		n = L
		o = o + 40
		goto k
	}
j:
	N = *I(p.Add(a, u(c)))
	O = 0
	*I(p.Add(a, u(c))) = O
	an = *I(p.Add(a, v(u(c))+28))
	P = i(u(an) >> 1)
	*I(p.Add(a, v(u(c))+24)) = P
	*I(p.Add(a, v(u(c))+20)) = P
	if N == O {
		r = k
		goto b
	}
	Fn20692(m, c, N)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = k
	goto b
c:
	*I(p.Add(a, v(u(f))+324)) = z
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4))) = ai
	k = g
	goto e
d:
	k = 1
	goto e
i:
	af = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ag = Fn20728(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
	goto d
}
func Fn22377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, s, V, l, W, X, Y, Z, aa, y, z, ab, ac, ad, q, n i
	var A, C, ae, af, ag, ah, D, ai, c, aj, ak, al, t, E, am, F i
	var w, G, K, an, ao, ap, aq, L, ar, d, N, O, as, at, au, av i
	var P, aw, o, Q, R, ax, ay, az, aA, S, aB, e, aC, aD, aE, x i
	var T, aF, r i
	var f, aG, aH, g, aI, aJ, k, aK, aL j
	U = m.G0
	s = U - 16
	m.G0 = s
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = V + 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if l == 0 {
		goto a
	}
	if l3 == l {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Y = Fn9471(m, W, X)
	a = m.M
	if l == 15060140 {
		goto a
	}
	if l3 == 15060140 {
		goto a
	}
	if Y == 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 88, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	y = base.I32_div_u_s(Z*l2, aa)
	if u(y) < 251 {
		goto j
	}
	z = 1
	ab = Fn28755(m, l0+20, l1, l2, l3, l, s+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		r = z
		goto c
	}
	ad = *I(p.Add(a, v(u(l0))+20))
	q = *I(p.Add(a, v(u(l0))+24))
	n = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	C = q + A + 9
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	if u(C) <= u(ae) {
		D = A
		goto k
	}
	af = Fn28751(m, n, C, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		r = z
		goto c
	}
	ah = *I(p.Add(a, v(u(n))+4))
	D = ah
k:
	ai = *I(p.Add(a, u(n)))
	c = ai + D
	f = base.I64_extend_i32_u(q)
	if 250 < v(f) {
		goto l
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(f)
	t = 1
d:
	E = c + t
	if q == 0 {
		goto g
	}
	if q == 0 {
		goto g
	}
	base.MemoryCopy(m, E, ad, q)
g:
	am = *I(p.Add(a, u(n)))
	*I(p.Add(a, v(u(n))+4)) = E + q - am
h:
	r = 0
c:
	m.G0 = s + 16
	return r
a:
	o = *I(p.Add(a, v(u(l0))+16))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	R = l2 + Q + 9
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	if u(R) <= u(ax) {
		S = Q
		goto m
	}
	ay = Fn28751(m, o, R, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay != 0 {
		r = 1
		goto c
	}
	aA = *I(p.Add(a, v(u(o))+4))
	S = aA
m:
	aB = *I(p.Add(a, u(o)))
	e = aB + S
	k = base.I64_extend_i32_u(l2)
	if 250 < v(k) {
		goto n
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(k)
	x = 1
e:
	T = e + x
	if l2 == 0 {
		goto i
	}
	if l2 == 0 {
		goto i
	}
	base.MemoryCopy(m, T, l1, l2)
i:
	aF = *I(p.Add(a, u(o)))
	*I(p.Add(a, v(u(o))+4)) = T + l2 - aF
	goto h
j:
	F = 1
	w = *I(p.Add(a, v(u(l0))+16))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	K = y + G + F
	an = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if u(K) <= u(an) {
		L = w
		goto o
	}
	ao = Fn28751(m, w, K, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if ao != 0 {
		r = F
		goto c
	}
	aq = *I(p.Add(a, v(u(l0))+16))
	L = aq
o:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	d = ar + G
	N = d + 1
	O = Fn65624(m, N, y, l, l1, l2, l3, s+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	g = base.I64_extend_i32_s(O)
	if 250 < v(g) {
		goto p
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
f:
	P = *I(p.Add(a, v(u(l0))+16))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4))) = N + O - aw
	goto h
b:
	return 0
l:
	if !(65535 < v(f)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(f)
		aj = 252
		*B(p.Add(a, u(c))) = b(aj)
		t = 3
		goto d
	}
	if !(16777215 < v(f)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(f)
		ak = 253
		*B(p.Add(a, u(c))) = b(ak)
		aG = j(v(f) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(aG)
		aH = j(v(f) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(aH)
		t = 4
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = f
	al = 254
	*B(p.Add(a, u(c))) = b(al)
	t = 9
	goto d
p:
	if !(65535 < v(g)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 2))) = h(g)
		at = 252
		*B(p.Add(a, u(d))) = b(at)
		goto f
	}
	if !(16777215 < v(g)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(g)
		au = 253
		*B(p.Add(a, u(d))) = b(au)
		aI = j(v(g) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(aI)
		aJ = j(v(g) >> 8)
		*B(p.Add(a, v(u(d))+2)) = b(aJ)
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 8))) = g
	av = 254
	*B(p.Add(a, u(d))) = b(av)
	goto f
n:
	if !(65535 < v(k)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 2))) = h(k)
		aC = 252
		*B(p.Add(a, u(e))) = b(aC)
		x = 3
		goto e
	}
	if !(16777215 < v(k)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(k)
		aD = 253
		*B(p.Add(a, u(e))) = b(aD)
		aK = j(v(k) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(aK)
		aL = j(v(k) >> 8)
		*B(p.Add(a, v(u(e))+2)) = b(aL)
		x = 4
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 8))) = k
	aE = 254
	*B(p.Add(a, u(e))) = b(aE)
	x = 9
	goto e
}
func Fn22535(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, N, O, q, P, Q, r, R, S, T, s, V, t, W, X i
	var w, Y, Z, aa, ab, d, ac, x, y, ad, e, z, c, ae, af, ag i
	var f, ah, g, ai, A, h, k, l, C, aj, D, E, ak, al, n, am i
	var an, ao, F, ap, o, aq, G, ar, as, at, au, av, aw i
	var ax, ay, az j
	K = m.G0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if L != 0 {
		goto b
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	O = *I(p.Add(a, v(u(l0))+64))
	q = Fn11118(m, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = q
	if q != 0 {
		goto e
	}
	Q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	m.T0[S].(func(*base.Module, i, i, i))(m, r, 128, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 1
b:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))) = b(ab)
	d = *I(p.Add(a, v(u(l0))+8))
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1698, 1))))
	if ac != 0 {
		goto f
	}
	x = 1
	ax = *J(p.Add(a, v(u(d))+104))
	ay = j(*U(p.Add(a, v(u(l0))+12)))
	if base.I32_wrap_i64(j(v(ax)>>(uint(ay)%64)))&x != 0 {
		y = x
		goto g
	}
f:
	y = 0
g:
	Fn28122(m, d, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 340, 4)))
	*I(p.Add(a, v(u(e))+340)) = l0 + 20
	c = *I(p.Add(a, v(u(e))+4))
	ae = *I(p.Add(a, v(u(l0))+12))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 468, 4)))
	f = m.T0[ag].(func(*base.Module, i, i, i) i)(m, c, ae, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if f != 0 {
		goto h
	}
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = g
	*B(p.Add(a, v(u(c))+177)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4))) = 1
	ai = *I(p.Add(a, v(u(l0))+40))
	if ai == g {
		goto c
	}
	A = 0
	h = A
	k = 14
	l = 8
	C = A
i:
	aj = *I(p.Add(a, v(u(l0))+44))
	D = aj + l
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = E
	ak = *I(p.Add(a, v(u(l0))+16))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(al+k)), 0, 2))))
	if n == E {
		goto j
	}
	am = *I(p.Add(a, v(u(l0))+48))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(D+-8)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	base.MemoryCopy(m, am+h, ao, n)
j:
	F = C + 1
	ap = *I(p.Add(a, v(u(l0))+40))
	if u(F) < u(ap) {
		h = h + n
		k = k + 24
		l = l + 12
		C = F
		goto i
	}
c:
	aw = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 340, 4))) = z
	return base.B2i32(f != 0)
a:
	return 0
e:
	s = *I(p.Add(a, v(u(l0))+36))
	if s == 0 {
		goto k
	}
	V = *I(p.Add(a, v(u(l0))+72))
	t = Fn11118(m, V, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+48)) = t
	if t != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+8))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	m.T0[Z].(func(*base.Module, i, i, i))(m, w, 128, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 1
k:
	*I(p.Add(a, v(u(l0))+48)) = 0
	goto b
d:
	au = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = K
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 340, 4))) = z
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
h:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 260, 4))) = o
	*B(p.Add(a, v(u(c))+177)) = b(o)
	aq = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	m.T0[as].(func(*base.Module, i, i, i))(m, G, f, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	goto c
	goto c
}
func Fn22831(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, c, P, h, Q, e, s, x, q, y, R, z, k, A, T i
	var f, U, V, W, X, Y, Z, aa, ab, ac, ad, B, ae, af, ag, ah i
	var t, C, w, l, d, n, D, ai, E, aj, F, G, r, o, ak, g i
	var al, am, an, ao, ap, aq, ar, as, at, H, K, au, av, L, aw, ax i
	var ay, az, aA, aB, aC, aD i
	var aE, aF, aG, aH, aI, N j
	_ = X
	O = m.G0
	b = O - 32
	m.G0 = b
	c = Fn9646(m, b+16, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	h = Fn9646(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = l0 + 20
	s = l0 + 24
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if x == 0 {
		goto d
	}
	q = x
	y = s
f:
	R = Fn15126(m, q+16, h)
	a = m.M
	z = base.I32_extend8_s(R)
	if z < 0 {
		goto g
	}
	k = q
h:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(z)>>29)&4)), 0, 4)))
	if A != 0 {
		q = A
		y = k
		goto f
	}
	if k == s {
		goto d
	}
	T = Fn15126(m, h, k+16)
	a = m.M
	if -1 < base.I32_extend8_s(T) {
		f = k
		goto i
	}
d:
	f = s
i:
	U = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < U {
		goto j
	}
	V = *I(p.Add(a, u(h)))
	W = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
j:
	if f == l0+24 {
		goto k
	}
	X = Fn22846(m, e, f)
	a = m.M
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 27, 1))))
	if -1 < Y {
		goto l
	}
	Z = *I(p.Add(a, v(u(f))+16))
	aa = *I(p.Add(a, v(u(f))+24))
	Fn9018(m, Z, aa&2147483647)
	a = m.M
l:
	Fn9018(m, f, 32)
	a = m.M
k:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if ad < 0 {
		goto m
	}
	B = 8
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c+B)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 4))) = ae
	aE = *J(p.Add(a, u(c)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = aE
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = (ac - ab) >> 3
	t = l0 + 24
	C = *I(p.Add(a, v(u(e))+4))
	if C != 0 {
		goto o
	}
	r = t
	o = t
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = r
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if ak != 0 {
		goto p
	}
	g = Fn9012(m, 32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto q
	}
	aH = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 8))) = aH
	H = b + 8
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = aI
	K = 0
	*I(p.Add(a, u(H))) = K
	N = 0
	*J(p.Add(a, u(b))) = N
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*J(p.Add(a, u(g))) = N
	*I(p.Add(a, v(u(g))+8)) = au
	*I(p.Add(a, u(o))) = g
	av = *I(p.Add(a, u(e)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if L == K {
		goto r
	}
	*I(p.Add(a, u(e))) = L
r:
	aw = *I(p.Add(a, v(u(e))+4))
	Fn13373(m, aw, g)
	a = m.M
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	*I(p.Add(a, v(u(e))+8)) = ax + 1
p:
	ay = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ay {
		goto s
	}
	az = *I(p.Add(a, u(b)))
	aA = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, az, aA&2147483647)
	a = m.M
s:
	aB = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aB {
		goto t
	}
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aC, aD&2147483647)
	a = m.M
t:
	m.G0 = b + 32
	return
c:
	return
a:
	aq = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ar {
		goto u
	}
	as = *I(p.Add(a, u(c)))
	at = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
u:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto c
g:
	k = y
	goto h
m:
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, v(u(c))+4))
	Fn7948(m, b, af, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
o:
	l = t
	n = C
	w = l
	d = n
e:
	D = d + 16
	ai = Fn15126(m, b, D)
	a = m.M
	if -1 < base.I32_extend8_s(ai) {
		goto v
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if E != 0 {
		l = d
		n = E
		w = l
		d = n
		goto e
	}
	r = d
	o = d
	goto b
w:
	r = d
	o = F
	goto b
v:
	aj = Fn15126(m, D, b)
	a = m.M
	if -1 < base.I32_extend8_s(aj) {
		r = d
		o = w
		goto b
	}
	F = d + 4
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if G != 0 {
		l = F
		n = G
		w = l
		d = n
		goto e
	}
	goto w
q:
	am = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < an {
		goto x
	}
	ao = *I(p.Add(a, u(b)))
	ap = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
x:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
}
func Fn23950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, z, O, P, x, j, b, A, Q, B, R i
	var k, C, l, n, D, S, o, E, d, q, r, s, T, g, t, U i
	var V, W, X, Y, w, y, G, H, J i
	var Z f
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
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Z = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), Z)))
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
	A = Fn24036(m, l0+8, b, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if B == 0 {
		k = A
		goto p
	}
	Fn9058(m, B)
	a = m.M
	R = *I(p.Add(a, u(l0)))
	k = R
p:
	*I(p.Add(a, v(u(l0))+4)) = b
	C = b << 2
	if C == 0 {
		goto q
	}
	base.MemoryFill(m, k, i(0), C)
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto r
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto t
	}
	g = s & (b + -1)
f:
	if g != r {
		goto u
	}
	w = d
	y = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = y
		goto s
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto b
	}
d:
	return
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto v
	}
	Fn9058(m, H)
	a = m.M
v:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
c:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	x = O
	goto l
j:
	z = h
	goto k
m:
	j = c
	goto n
r:
	if u(n) < u(b) {
		o = n
		goto e
	}
	S = base.I32_rem_u_s(n, b)
	o = S
	goto e
t:
	if u(s) < u(b) {
		g = s
		goto f
	}
	T = base.I32_rem_u_s(s, b)
	g = T
	goto f
u:
	t = k + g<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		y = g
		goto g
	}
	V = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = V
	W = *I(p.Add(a, u(t)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(d))) = X
	Y = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = d
	w = q
	y = r
	goto g
}
func Fn24292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, q, g, r, s, t, c, d, w, x, y, z, A, C, f, l i
	var k i
	var e, n j
	o = m.G0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	if u(q-g) < 336 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = g + 336
	c = g
b:
	if c == 0 {
		goto c
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = d
	*B(p.Add(a, v(u(c))+40)) = b(d)
	*I(p.Add(a, v(u(c))+36)) = d
	*I(p.Add(a, v(u(c))+12)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(d)
	*B(p.Add(a, v(u(c))+104)) = b(d)
	*I(p.Add(a, v(u(c))+96)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	*B(p.Add(a, v(u(c))+64)) = b(d)
	*I(p.Add(a, v(u(c))+48)) = 14814388
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 2))))
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 2))))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*B(p.Add(a, v(u(c))+100)) = b(d)
	*I(p.Add(a, v(u(c))+52)) = c + 48
	e = 0
	*J(p.Add(a, v(u(c))+80)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+85)), 0, 8))) = e
	n = *J(p.Add(a, base.MemoryEA(m, 0, 10703688, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = n
	*J(p.Add(a, v(u(c))+112)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 228, 4))) = C
	*I(p.Add(a, v(u(c))+224)) = d
	f = 1
	*B(p.Add(a, v(u(c))+216)) = b(f)
	*B(p.Add(a, v(u(c))+196)) = b(f)
	*I(p.Add(a, v(u(c))+192)) = d
	*I(p.Add(a, v(u(c))+184)) = A
	*B(p.Add(a, v(u(c))+176)) = b(f)
	*B(p.Add(a, v(u(c))+156)) = b(f)
	*I(p.Add(a, v(u(c))+152)) = d
	*I(p.Add(a, v(u(c))+144)) = z
	*H(p.Add(a, v(u(c))+142)) = h(y)
	*H(p.Add(a, v(u(c))+140)) = h(x)
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 4))) = d
	l = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 276, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 284, 8))) = 1099511628032
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c+300)), 0, 1))) = b(d)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4))) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+324)), 0, 8))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = -1
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+232)) = k
	*I(p.Add(a, v(u(c))+308)) = k
	*I(p.Add(a, v(u(c))+312)) = k
c:
	return c
a:
	r = Fn52150(m, l0, 336)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = r
		goto b
	}
	m.ExcPending = 0
	m.G0 = o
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
func Fn24855(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var K, n, o, L, q, N, O, e, P, f, g, d, Q, r, R, S i
	var s, T, t, U, V, W, w, X, x, Y, c, y, Z, aa, ab, h i
	var ac, ad, ae, af, ag, k, ah, ai, aj, ak, z, al, l, A i
	var C, D, am, E, F, an, ao, G, H, ap j
	_, _, _ = Z, ae, aj
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 1))))
	if K != 1 {
		A = 0
		goto e
	}
	n = base.I32_wrap_i64(l2)
	o = n << 1
	L = *I(p.Add(a, v(u(l0))+68))
	q = *I(p.Add(a, v(u(l0))+64))
	if o < L-q {
		e = q
		goto f
	}
	Fn17613(m, l0+52, o|1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+64))
	e = O
f:
	*I(p.Add(a, v(u(l0))+64)) = e + 1
	P = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(P)
	if l2 == 0 {
		goto g
	}
	f = l1
	C = l2
h:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	d = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = d + 1
	if g == 47 {
		goto i
	}
	if g != 126 {
		goto j
	}
	Q = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Q)
	r = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = r + 1
	R = 48
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(R)
b:
	D = C + -1
	if D != 0 {
		f = f + 1
		C = D
		goto h
	}
g:
	t = *I(p.Add(a, v(u(l0))+40))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t+-96)), 0, 4)))
	V = Fn18093(m, U, t+-104, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto k
	}
	w = 0
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))))
	if X&1 == w {
		l = w
		goto l
	}
k:
	x = *I(p.Add(a, v(u(l0))+36))
	Y = *I(p.Add(a, v(u(l0))+40))
	if x == Y {
		goto m
	}
	c = x
n:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if y == 0 {
		goto o
	}
	Z = Fn18091(m, y, 5, l1, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
o:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if ab == 0 {
		goto c
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	if am == 0 {
		goto c
	}
	h = 0
	E = 0
p:
	ac = *I(p.Add(a, v(u(c))+36))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+h)), 0, 4)))
	ae = Fn24855(m, ad+-4, l1, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	F = E + 1
	an = *J(p.Add(a, v(u(c))+40))
	if v(F) < v(an) {
		h = h + 4
		E = F
		goto p
	}
c:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if ag == 0 {
		goto d
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	if ao == 0 {
		goto d
	}
	k = 0
	G = 0
q:
	ah = *I(p.Add(a, v(u(c))+48))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah+k)), 0, 4)))
	aj = Fn24855(m, ai+-4, l1, l2, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	H = G + 1
	ap = *J(p.Add(a, v(u(c))+56))
	if v(H) < v(ap) {
		k = k + 4
		G = H
		goto q
	}
d:
	z = c + 104
	al = *I(p.Add(a, v(u(l0))+40))
	if z != al {
		c = z
		goto n
	}
m:
	l = 1
l:
	*B(p.Add(a, v(u(l0))+152)) = b(l)
	A = l
e:
	return A
a:
	return 0
j:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(g)
	goto b
i:
	S = 126
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(S)
	s = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = s + 1
	T = 49
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(T)
	goto b
}
func Fn25496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, P, e, o, c, Q, q, R, S, r, s, T, U, f, g, d i
	var t, h, V, w, W, x, y, X, Y, Z, z, aa, ab, ac, A, C i
	var D, j, ad, E, ae, af, F, ag, ah, ai, G, aj, ak, al, H, J i
	var K, am, l, an, L, ao, ap, N, aq, O, ar i
	_ = X
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(P) <= u(n) {
		goto b
	}
	e = n
g:
	o = 1
	*I(p.Add(a, v(u(l0))+32)) = e + o
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 1))))
	if Q != o {
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = q + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(c)
h:
	if l1 == 0 {
		goto c
	}
	if c != 47 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+32))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if S != 42 {
		goto a
	}
	r = *I(p.Add(a, u(l0)))
	s = 0
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1756, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	f = 3779
	g = s
	d = -40
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[4]))), 0, 4)))
	if f < h {
		goto d
	}
	if t+h <= f {
		goto d
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	w = 2
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V+(f-h)<<(uint(w)%32)+g<<(uint(w)%32))), 0, 4)))
	y = W
j:
	X = Fn24115(m, r, 1681, s, 1, y, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	Z = *I(p.Add(a, v(u(l0))+32))
	z = Z + -1
	*I(p.Add(a, v(u(l0))+32)) = z
	aa = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(aa)
	ab = i(*B(p.Add(a, v(u(l0))+56)))
	if ab != 0 {
		goto k
	}
	ac = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = ac + 2
f:
	ag = Fn25496(m, l0, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	if ag != 0 {
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+32))
	G = ai + -1
	*I(p.Add(a, v(u(l0))+32)) = G
	aj = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(aj)
	ak = i(*B(p.Add(a, v(u(l0))+56)))
	if ak != 0 {
		goto l
	}
	al = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = al + 1
a:
	O = *I(p.Add(a, v(u(l0))+32))
	ar = *I(p.Add(a, v(u(l0))+44))
	if u(O) < u(ar) {
		e = O
		goto g
	}
b:
	return 1
c:
	if c == 10 {
		goto m
	}
	if c != 42 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+32))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if an != 47 {
		goto a
	}
	L = 1
	*I(p.Add(a, v(u(l0))+32)) = l + L
	ao = i(*B(p.Add(a, v(u(l0))+56)))
	if ao != L {
		goto n
	}
	ap = i(*B(p.Add(a, u(l))))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	*I(p.Add(a, v(u(l0))+64)) = N + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))) = b(ap)
n:
	return 0
o:
	y = 433701
	goto j
d:
	x = d + 4
	if x != 0 {
		g = t + g
		d = x
		goto i
	}
	goto o
e:
	return 0
k:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	C = A + -1
	*I(p.Add(a, v(u(l0))+64)) = C
	D = *I(p.Add(a, v(u(l0))+32))
	j = 1
	*I(p.Add(a, v(u(l0))+32)) = D + j
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*I(p.Add(a, v(u(l0))+64)) = A
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ad)
	E = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = E + j
	ae = i(*B(p.Add(a, v(u(l0))+56)))
	if ae != j {
		goto f
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	F = *I(p.Add(a, v(u(l0))+64))
	*I(p.Add(a, v(u(l0))+64)) = F + 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))) = b(af)
	goto f
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	J = H + -1
	*I(p.Add(a, v(u(l0))+64)) = J
	K = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = K + 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	*I(p.Add(a, v(u(l0))+64)) = H
	*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))) = b(am)
	goto a
m:
	aq = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = aq + 1
	goto a
}
func Fn26441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, f, A, g, C, h, l, D, E, n, o, e, q, d i
	var r, c, F, G, H, s, K, L, N, O, P, t, Q, R, T, U i
	var V, w, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, x, ah, ai i
	var aj i
	var ak, al j
	_, _, _, _ = G, K, O, aa
	y = m.G0
	b = y - 112
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if z == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+104)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if f == 0 {
		goto f
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if A == 0 {
		goto f
	}
	g = l1 + 6936
	Fn20658(m, b+96, g, 1, 0, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[6]))), 0, 4)))
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = l
	*J(p.Add(a, v(u(b))+80)) = 0
	if h == l {
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if D == 0 {
		goto d
	}
	Fn20658(m, b+80, g, 0, 119150, 128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	n = *I(p.Add(a, v(u(l0))+36))
	if n == 0 {
		goto g
	}
	o = *I(p.Add(a, v(u(l0))+24))
	e = o
h:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 98, 1))))
	switch d {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	case 7:
		goto p
	case 8:
		goto q
	case 9:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 13:
		goto v
	case 14:
		goto w
	case 15:
		goto x
	case 16:
		r = 782577
		goto y
	default:
	}
	switch d + -243 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	default:
	}
	r = 1016445
y:
	c = r
a:
	if u(d+-11) < 2 {
		goto M
	}
	if d != 246 {
		s = c
		goto N
	}
M:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 1))))
	*I(p.Add(a, v(u(b))+4)) = F
	*I(p.Add(a, u(b))) = c
	G = Fn9423(m, b+16, 50, 493442, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = b + 16
N:
	K = Fn20660(m, b+80, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto O
	}
	t = e + 4
	if u(t) < u(o+n<<2) {
		e = t
		goto h
	}
g:
	Q = i(*B(p.Add(a, v(u(b))+80)))
	if Q&1 == 0 {
		goto P
	}
	R = *I(p.Add(a, v(u(b))+84))
	T = *I(p.Add(a, v(u(b))+88))
	U = i(*B(p.Add(a, v(u(b))+82)))
	V = i(*B(p.Add(a, v(u(b))+81)))
	if V != 0 {
		goto Q
	}
	w = 2
R:
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 10214465, 1))))
	Fn20663(m, R, T, U, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto S
	}
P:
	ac = i(*B(p.Add(a, v(u(b))+96)))
	if ac&1 == 0 {
		goto e
	}
	ad = *I(p.Add(a, v(u(b))+100))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	af = i(*B(p.Add(a, v(u(b))+98)))
	ag = i(*B(p.Add(a, v(u(b))+97)))
	if ag != 0 {
		goto T
	}
	x = 2
U:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 10214465, 1))))
	Fn20663(m, ad, ae, af, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto V
	}
e:
	m.G0 = b + 112
	return
b:
	Z = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn10058(m, b+96)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
c:
	return
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+80)) = 0
	goto d
z:
	c = 1016457
	goto a
v:
	c = 833244
	goto a
J:
	c = 898938
	goto a
x:
	c = 833170
	goto a
F:
	c = 1006222
	goto a
j:
	c = 752759
	goto a
p:
	c = 836674
	goto a
t:
	c = 927860
	goto a
K:
	c = 899512
	goto a
k:
	c = 770952
	goto a
E:
	c = 785449
	goto a
o:
	c = 878768
	goto a
w:
	c = 916940
	goto a
G:
	c = 1006232
	goto a
H:
	c = 1006262
	goto a
q:
	c = 896594
	goto a
l:
	c = 896598
	goto a
B:
	c = 845431
	goto a
r:
	c = 1055306
	goto a
L:
	c = 750210
	goto a
m:
	c = 788572
	goto a
D:
	c = 863237
	goto a
n:
	c = 936065
	goto a
i:
	c = 882979
	goto a
C:
	c = 882976
	goto a
u:
	c = 927802
	goto a
s:
	c = 917621
	goto a
A:
	c = 862577
	goto a
I:
	c = 1006576
	goto a
O:
	N = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	O = Fn10058(m, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto b
S:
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
Q:
	w = 3
	goto R
V:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	x = 3
	goto U
}
func Fn26493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, e, N, h, z, O, P, x, j, b, A, Q, B, R i
	var k, C, l, n, D, S, o, E, d, q, r, s, T, g, t, U i
	var V, W, X, Y, w, y, G, H, J i
	var Z f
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
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Z = *F(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	h = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(N), Z)))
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
	A = Fn24036(m, l0+8, b, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	B = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = A
	if B == 0 {
		k = A
		goto p
	}
	Fn9058(m, B)
	a = m.M
	R = *I(p.Add(a, u(l0)))
	k = R
p:
	*I(p.Add(a, v(u(l0))+4)) = b
	C = b << 2
	if C == 0 {
		goto q
	}
	base.MemoryFill(m, k, i(0), C)
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if l == 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	D = base.I32_popcnt(b)
	if 1 < u(D) {
		goto r
	}
	o = n & (b + -1)
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(k+o<<2)), 0, 4))) = l0 + 12
	E = *I(p.Add(a, u(l)))
	if E == 0 {
		goto a
	}
	d = E
	q = l
	r = o
s:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if 1 < u(D) {
		goto t
	}
	g = s & (b + -1)
f:
	if g != r {
		goto u
	}
	w = d
	y = r
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if G != 0 {
		d = G
		q = w
		r = y
		goto s
	}
a:
	return
h:
	K = Fn7927(m, l1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto b
	}
d:
	return
o:
	H = *I(p.Add(a, u(l0)))
	J = 0
	*I(p.Add(a, u(l0))) = J
	if H == J {
		goto v
	}
	Fn9058(m, H)
	a = m.M
v:
	*I(p.Add(a, v(u(l0))+4)) = 0
	goto a
c:
	O = Fn7927(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	x = O
	goto l
j:
	z = h
	goto k
m:
	j = c
	goto n
r:
	if u(n) < u(b) {
		o = n
		goto e
	}
	S = base.I32_rem_u_s(n, b)
	o = S
	goto e
t:
	if u(s) < u(b) {
		g = s
		goto f
	}
	T = base.I32_rem_u_s(s, b)
	g = T
	goto f
u:
	t = k + g<<2
	U = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if U == 0 {
		*I(p.Add(a, u(t))) = q
		w = d
		y = g
		goto g
	}
	V = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = V
	W = *I(p.Add(a, u(t)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(d))) = X
	Y = *I(p.Add(a, u(t)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = d
	w = q
	y = r
	goto g
}
func Fn26585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, d, n, f, o, g, q, h, C, r, D, E, F, G, H, K i
	var s, L, t, N, O, P, Q, R, S, T, U, V, W, c, X, Y i
	var k, Z, aa, ab, ac, w, ad, ae, af, x, l, y, z i
	var e, ag j
	_ = ae
	A = m.G0
	d = A - 16
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = n
	f = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4))) = f
	*I(p.Add(a, v(u(l2))+4)) = f
	o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if o == 0 {
		goto c
	}
	g = o
d:
	q = l0 + 160
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if h == 0 {
		goto f
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
	F = m.T0[E].(func(*base.Module, i, i, i) i)(m, r, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		q = h
		goto e
	}
g:
	x = *I(p.Add(a, v(u(l2))+4))
	*I(p.Add(a, v(u(l2))+8)) = x
	l = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, v(u(l2))+12)) = l
	*I(p.Add(a, v(u(l2))+4)) = l
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if y != 0 {
		g = y
		goto d
	}
c:
	z = 0
h:
	m.G0 = d + 16
	return z
i:
	z = 1
	goto h
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = g
	if l3 == 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 280, 4)))
	s = m.T0[K].(func(*base.Module, i) i)(m, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(d))+12))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 280, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 80, 4)))
	T = m.T0[S].(func(*base.Module, i, i, i) i)(m, s, P, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(V)
	*I(p.Add(a, v(u(d))+12)) = l3
b:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = Fn13828(m, 88, W, 9685386)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 8))) = e
	*I(p.Add(a, u(c))) = 10229032
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+60)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+73)), 0, 8))) = e
	Y = 1
	*B(p.Add(a, v(u(c))+48)) = b(Y)
	k = *I(p.Add(a, v(u(d))+12))
	*I(p.Add(a, v(u(c))+32)) = k
	*J(p.Add(a, v(u(c))+40)) = 4294967296
	*J(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+36)) = c + 32
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 188, 4)))
	ag = m.T0[aa].(func(*base.Module, i) j)(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	w = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = ag
	*I(p.Add(a, v(u(l0))+164)) = w
	ad = *I(p.Add(a, v(u(l0))+156))
	*I(p.Add(a, v(u(l0))+156)) = ad + 1
	*I(p.Add(a, v(u(c))+24)) = 0
	ae = Fn12335(m, l5, d+12)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto g
	}
a:
	return 0
}
func Fn26707(m *base.Module, l0 int32) {
	a := m.M
	var P, q, d, Q, R, S, T, e, f, U, V, g, r, W, X, s i
	var c, h, t, Y, Z, aa, ab, ac, w, ad, ae, x, y, z, af, ag i
	var ah, A, C, D, ai, aj, ak, al, am, an, E, ao, k, F, ap, aq i
	var G, l, H, n, o, ar, as, at, K, L, au, av, aw, ax, ay i
	var az, N, O j
	_, _, _ = ab, am, ax
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 605, 1))))
	if P != 1 {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 356, 4)))
	if d != 0 {
		goto g
	}
	e = q
	N = 0
h:
	f = 0
	*B(p.Add(a, v(u(l0))+600)) = b(f)
	*B(p.Add(a, v(u(l0))+605)) = b(f)
	*I(p.Add(a, v(u(l0))+564)) = f
	U = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 524, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 104, 8))) = N
	V = *I(p.Add(a, v(u(e))+64))
	g = V
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if r == 0 {
		goto j
	}
	Fn13860(m, r, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, u(g)))
	g = X
	goto i
b:
	return
g:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 132, 4)))
	az = m.T0[R].(func(*base.Module, i) j)(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		T = *I(p.Add(a, u(l0)))
		e = T
		N = az
		goto h
	}
a:
	return
j:
	s = *I(p.Add(a, v(u(l0))+80))
	if s == 0 {
		goto c
	}
	c = *I(p.Add(a, v(u(l0))+72))
	if u(c+s) <= u(c) {
		goto c
	}
	h = c * 88
	t = c
k:
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+h)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	ab = Fn28206(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = t + 1
	ad = *I(p.Add(a, v(u(l0))+80))
	ae = *I(p.Add(a, v(u(l0))+72))
	if u(w) < u(ad+ae) {
		h = h + 88
		t = w
		goto k
	}
c:
	x = l0 + 576
l:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if z == 0 {
		goto m
	}
	af = Fn28206(m, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		x = y
		goto l
	}
m:
	ah = *I(p.Add(a, v(u(l0))+560))
	if ah == 3 {
		goto n
	}
	A = *I(p.Add(a, v(u(l0))+556))
	O = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	C = base.I32_wrap_i64(O)
	if C == 0 {
		goto d
	}
	D = base.I32_wrap_i64(j(v(O)>>30)) & -4
	if D == 0 {
		goto d
	}
	ai = *I(p.Add(a, u(A)))
	base.MemoryCopy(m, ai, C, D)
d:
	*I(p.Add(a, v(u(l0))+560)) = 3
n:
	aj = *I(p.Add(a, v(u(l0))+12))
	if aj == 0 {
		goto e
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 460, 4)))
	if al == 0 {
		goto o
	}
	am = Fn26706(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
o:
	E = *I(p.Add(a, v(u(l0))+68))
	if E == 0 {
		goto e
	}
	ao = *I(p.Add(a, v(u(l0))+12))
	k = ao
	F = E
p:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	aq = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 1))) = b(aq)
	G = F + -1
	if G != 0 {
		k = k + 88
		F = G
		goto p
	}
e:
	l = *I(p.Add(a, v(u(l0))+264))
	if l == 0 {
		goto f
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if H == 0 {
		goto f
	}
	n = H
	o = l + 4
q:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 776, 4)))
	m.T0[as].(func(*base.Module, i))(m, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if K != 0 {
		n = K
		o = o + 4
		goto q
	}
f:
	L = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 76, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if av == 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(l0))+4))
	ax = Fn24006(m, aw, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, d, L, N, O, P, Q, R, S, e, s, T, t, w, l, g i
	var U, V, x, W, X, Y, Z, c, aa, k, ab, y, ac, n, ad, z i
	var ae, A, af, ag, ah, o, ai, aj, ak, al, am, C, D, E, an, ao i
	var ap, F, q, aq, ar, as, at, au, av, aw, ax, ay, az i
	var r, aA, f, G j
	_, _, _ = ag, aj, al
	K = m.G0
	d = K - 48
	m.G0 = d
	L = Fn23978(m, l0, l1, 1024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 4)))
	if O == 0 {
		goto e
	}
	P = Fn25173(m, l1, l0, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	R = Fn25179(m, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
e:
	e = *I(p.Add(a, v(u(l1))+100))
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = r
	s = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 2))) = h(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = r
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = T
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if w == s {
		goto f
	}
	l = t + 4
	g = w
g:
	if l2 == 0 {
		goto c
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if U == 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	W = Fn9478(m, x)
	a = m.M
	X = Fn9478(m, l2)
	a = m.M
	Y = Fn15754(m, V, x, W, l2, X)
	a = m.M
	if Y != 0 {
		goto h
	}
c:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 172, 4)))
	if Z == 0 {
		goto i
	}
	c = Fn9798(m, 124)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aA = *J(p.Add(a, v(u(l1))+12))
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = f
	ab = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ab)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = 4
	y = 15060140
	*I(p.Add(a, v(u(c))+44)) = y
	*B(p.Add(a, v(u(c))+40)) = b(k)
	*I(p.Add(a, v(u(c))+36)) = k
	*I(p.Add(a, v(u(c))+32)) = y
	*I(p.Add(a, v(u(c))+28)) = k
	*J(p.Add(a, v(u(c))+20)) = f
	*I(p.Add(a, u(c))) = 9948048
	ac = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(ac)
	*H(p.Add(a, v(u(c))+96)) = h(k)
	*J(p.Add(a, v(u(c))+88)) = 4294967295
	*J(p.Add(a, v(u(c))+80)) = f
	n = 1
	*B(p.Add(a, v(u(c))+76)) = b(n)
	*J(p.Add(a, v(u(c))+68)) = f
	*B(p.Add(a, v(u(c))+64)) = b(n)
	*J(p.Add(a, v(u(c))+56)) = f
	ad = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if ad&4096 != 0 {
		goto j
	}
	z = 3
k:
	*I(p.Add(a, v(u(c))+52)) = z
	G = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 99, 8))) = G
	ae = m.G1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ae+384)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+20)) = af
	*I(p.Add(a, v(u(A))+8)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = aA
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, u(c))) = 9941256
	*I(p.Add(a, v(u(d))+12)) = c
	ag = Fn13121(m, c, l0, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	al = Fn12335(m, d+16, d+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if C != 0 {
		l = l + 4
		g = C
		goto g
	}
f:
	D = *I(p.Add(a, u(e)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 304, 4)))
	if E == 0 {
		goto m
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	ao = *I(p.Add(a, v(u(D))+128))
	base.MemoryCopy(m, an, ao, E)
m:
	ap = *I(p.Add(a, u(e)))
	F = ap + 172
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 344, 4))) = F
	*I(p.Add(a, v(u(e))+340)) = F
	q = *I(p.Add(a, v(u(e))+4))
	if q == 0 {
		goto d
	}
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1706, 1))))
	if aq&1 == 0 {
		goto d
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 152, 4)))
	m.T0[as].(func(*base.Module, i))(m, q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = Fn24164(m, l0, d+16, 2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	aw = *I(p.Add(a, v(u(l1))+144))
	if aw == 0 {
		goto n
	}
	Fn27324(m, e)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn27325(m, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+100)) = 0
n:
	Fn24192(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	m.G0 = d + 48
	return
a:
	return
i:
	o = Fn9798(m, 212)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o == 0 {
		goto o
	}
	aj = Fn13131(m, o, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
o:
	*I(p.Add(a, v(u(d))+12)) = o
	goto l
j:
	z = n
	goto k
}
func Fn27085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var z, W, q, A, t, e, X, C, Y, Z, aa, ab, ac, D, ad, ae i
	var af, ag, ah, ai, c, aj, f, ak, al, am, g, E, F, an, r, n i
	var G, K, L, ao, ap, aq, ar, w, x, N, as, at, d, au, j, av i
	var aw, l, O, P, ax, s, o, Q, R, S, ay, az, aA, aB, T, y i
	var aC, aD, aE, aF, U, V i
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	if z == 0 {
		goto c
	}
	W = *I(p.Add(a, v(u(l3))+36))
	q = l6 + 4
	A = z << 2
	t = W
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if X != 5 {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, C, Y, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto f
	}
	D = *I(p.Add(a, k[7]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 112, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 32, 4)))
	ag = m.T0[af].(func(*base.Module, i, i, i) i)(m, D, ad, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = Fn16235(m, 424, ai, 9685386)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	return 1
d:
	return V
c:
	V = 0
	goto d
b:
	U = A + -4
	if U != 0 {
		A = U
		t = t + 4
		goto e
	}
	goto c
a:
	return 0
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 416, 8))) = 0
	base.MemoryFill(m, c, i(0), i(413))
	f = c + 20
	ak = 4
	al = *I(p.Add(a, v(u(e))+84))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(ak)
	g = 0
h:
	E = f + g
	if g == 192 {
		goto i
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(al+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(F)
	if F != 0 {
		g = g + 1
		goto h
	}
j:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	r = 0
	n = g + 8
k:
	G = f + n
	if r == 192 {
		goto l
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(am+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(K)
	L = 1
	if K != 0 {
		r = r + L
		n = n + L
		goto k
	}
m:
	ap = n + -5
	*H(p.Add(a, u(f))) = h(ap)
	aq = i(*H(p.Add(a, v(u(f))+2)))
	ar = n - aq + -8
	*H(p.Add(a, v(u(f))+4)) = h(ar)
	*I(p.Add(a, v(u(c))+420)) = 10148
	*I(p.Add(a, v(u(c))+416)) = 515174
	w = 0
	*I(p.Add(a, v(u(c))+16)) = w
	*I(p.Add(a, v(u(c))+4)) = w
	*I(p.Add(a, u(c))) = l4
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, v(u(c))+8)) = x
	if x == w {
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = c + 8
n:
	*I(p.Add(a, v(u(c))+12)) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4))) = c
	N = 1
	as = *I(p.Add(a, u(l6)))
	*I(p.Add(a, u(l6))) = as + N
	at = *I(p.Add(a, v(u(l0))+12))
	d = Fn16235(m, 424, at, 9685386)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d == 0 {
		V = N
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	j = d + 20
	av = 3
	aw = *I(p.Add(a, v(u(e))+84))
	*B(p.Add(a, base.MemoryEA(m, v(u(j)), 6, 1))) = b(av)
	l = 0
o:
	O = j + l
	if l == 192 {
		goto p
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(P)
	if P != 0 {
		l = l + 1
		goto o
	}
q:
	*H(p.Add(a, v(u(j))+2)) = h(l)
	s = 0
	o = l + 8
r:
	Q = j + o
	if s == 192 {
		goto s
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[8]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(R)
	S = 1
	if R != 0 {
		s = s + S
		o = o + S
		goto r
	}
t:
	az = o + -5
	*H(p.Add(a, u(j))) = h(az)
	aA = i(*H(p.Add(a, v(u(j))+2)))
	aB = o - aA + -8
	*H(p.Add(a, v(u(j))+4)) = h(aB)
	*I(p.Add(a, v(u(d))+420)) = 10156
	*I(p.Add(a, v(u(d))+416)) = 515174
	T = 0
	*I(p.Add(a, v(u(d))+16)) = T
	*J(p.Add(a, u(d))) = 0
	y = *I(p.Add(a, u(q)))
	*I(p.Add(a, v(u(d))+8)) = y
	if y == T {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4))) = d + 8
u:
	*I(p.Add(a, v(u(d))+12)) = q
	*I(p.Add(a, v(u(l6))+4)) = d
	aC = *I(p.Add(a, u(l6)))
	*I(p.Add(a, u(l6))) = aC + 1
	if l7 == 0 {
		goto b
	}
	aD = *I(p.Add(a, v(u(e))+84))
	aE = *I(p.Add(a, v(u(e))+100))
	Fn26999(m, l7, aD, aE, l5, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
i:
	an = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(E+7)), 0, 1))) = b(an)
	goto j
l:
	ao = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))) = b(ao)
	goto m
p:
	ax = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O+7)), 0, 1))) = b(ax)
	goto q
s:
	ay = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(ay)
	goto t
}
func Fn27313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, c, r, s, t, f, k, g, K, L, N, O, P, Q, R, S i
	var T, l, w, n, h, U, V, W, X, Y, Z, aa, x, ab, ac, y i
	var o, z, A, C, e, D, ad, E, F, d, q, ae, af, ag, G i
	var ah, ai, aj, ak j
	_ = ae
	H = m.G0
	c = H - 48
	m.G0 = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l0
	if s == 0 {
		goto b
	}
	t = s << 4
	f = r
	k = t
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 616, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = N ^ 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(P)
	*I(p.Add(a, v(u(c))+32)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 0
	*I(p.Add(a, v(u(c))+40)) = 15266
	Q = *I(p.Add(a, u(g)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 300, 4)))
	ah = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = ah
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, g, c+16, 5, c+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto e
	}
	l = k
	w = r + t
f:
	if l == 16 {
		goto b
	}
	n = w + -16
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 616, 4)))
	W = m.T0[V].(func(*base.Module, i) i)(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = W ^ 1
	*B(p.Add(a, v(u(c))+36)) = b(Y)
	*I(p.Add(a, v(u(c))+32)) = l0
	*I(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+40)) = 15266
	Z = *I(p.Add(a, u(h)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 300, 4)))
	ai = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = ai
	x = l + -16
	ab = m.T0[aa].(func(*base.Module, i, i, i, i) i)(m, h, c+8, 5, c+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		l = x
		w = n
		goto f
	}
	y = x >> 4
	o = y + 1
	z = 0
	if y < 3 {
		d = z
		q = z
		goto c
	}
	A = 134217727
	if u(o) < u(A) {
		goto g
	}
	C = A
h:
	e = C
i:
	D = Fn9013(m, e<<4, 9685386)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if D == 0 {
		goto j
	}
	d = D
	q = e
c:
	*I(p.Add(a, v(u(c))+44)) = q
	*I(p.Add(a, v(u(c))+40)) = d
	aj = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, u(c))) = aj
	ae = Fn27320(m, f, n, c+28, o, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto k
	}
	if d != 0 {
		Fn9058(m, d)
		a = m.M
	}
b:
	m.G0 = c + 48
	return
a:
	return
e:
	G = k + -16
	if G != 0 {
		f = f + 16
		k = G
		goto d
	}
	goto b
g:
	C = o
	goto h
l:
	d = 0
	q = F
	goto c
j:
	E = 1
	F = i(u(e) >> (uint(E) % 32))
	if u(E) < u(e) {
		e = F
		goto i
	}
	goto l
k:
	ag = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if d != 0 {
		Fn9058(m, d)
		a = m.M
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
}
func Fn28322(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, t, l, d, n, w, c, x, y, z, o, q, r, A, k, s i
	var C, D, E i
	var e, F, f j
	_, _ = x, C
	g = 0
	t = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 1))) = b(g)
	*I(p.Add(a, v(u(l0))+212)) = g
	*I(p.Add(a, v(u(l0))+4)) = g
	*I(p.Add(a, u(l0))) = 10831632
	base.MemoryFill(m, l0+44, i(0), i(165))
	*I(p.Add(a, v(u(l0))+40)) = -1
	l = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4))) = l
	*I(p.Add(a, v(u(l0))+224)) = l
	d = 0
	*I(p.Add(a, v(u(l0))+220)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4))) = 4192
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = 10271780
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 308, 4))) = d
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 312, 8))) = e
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17710020, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+280)), 0, 8))) = e
	*J(p.Add(a, v(u(l0))+272)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+264)), 0, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+260)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+248)), 0, 1))) = b(d)
	*J(p.Add(a, v(u(l0))+240)) = e
	*I(p.Add(a, v(u(l0))+236)) = n
	*I(p.Add(a, v(u(l0))+232)) = n
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901752, 4)))
	*I(p.Add(a, v(u(l0))+256)) = w
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+304)), 0, 2))) = h(d)
	*J(p.Add(a, v(u(l0))+296)) = e
	c = l0 + 220
	x = Fn22821(m, l0+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		z = i(m.ExcTag)
		F = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = t
		o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if o == 0 {
		} else {
			q = 0
			*I(p.Add(a, u(c))) = q
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = q
			r = 18399584
			*I(p.Add(a, v(u(c))+8)) = r
			*I(p.Add(a, v(u(c))+4)) = r
			A = *I(p.Add(a, v(u(c))+16))
			*I(p.Add(a, v(u(c))+12)) = A
			k = o
			for {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
				Fn9058(m, k)
				a = m.M
				if s != 0 {
					k = s
					continue
				}
				break
				break
			}
		}
		C = Fn8038(m, l0+180)
		a = m.M
		D = m.ExcPending
		if D != 0 {
		} else {
			{
				m.ExcTag = u(z)
				m.ExcVals[0] = v(F)
				m.ExcPending = 1
			}
		}
		return 0
	}
	f = 0
	*J(p.Add(a, v(u(l0))+8)) = f
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 1))) = b(E)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = f
	return l0
}
func Fn28815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, K, c, q, L, r, N, O, P, s, h, t, w, e, k, f i
	var x, Q, l, y, R, S, z, A, d, n, T, U, V, W, X, Y i
	var C, o, D, Z, E, aa, F, G, ab, H, ac, ad, g, ae, af, ag i
	var ah j
	_ = N
	J = 0
	K = m.G0
	c = K - 128
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(J)
	q = 80
	*I(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*I(p.Add(a, v(u(c))+16)) = q
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 84, 4)))
	r = c + 32
	*I(p.Add(a, v(u(c))+12)) = r
	if u(L) < 2 {
		h = l1
		t = l2
		w = r
		goto d
	}
	N = Fn28755(m, c+12, l1, l2, l3, 15078284, c+124)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	P = *I(p.Add(a, v(u(c))+16))
	s = *I(p.Add(a, v(u(c))+12))
	h = s
	t = P
	w = s
d:
	e = h + t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = e
	k = Fn52023(m, h, l4, c+124)
	a = m.M
	if k != 0 {
		d = k
		goto a
	}
	f = *I(p.Add(a, v(u(c))+124))
	if f == e {
		d = k
		goto a
	}
	x = 0
	if u(e) <= u(f) {
		d = x
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, 36, 15078284, 4)))
	l = f
	y = e - f
e:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+1+R)), 0, 1))))
	if S&8 != 0 {
		goto f
	}
	d = 1
a:
	n = Fn28811(m, l4, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	if n&2 == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 65
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))))
	Y = 0
	*B(p.Add(a, v(u(l4))+12)) = b(Y)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = 99
	o = 4
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(C+o)), 0, 4))) = 999999999
	D = o + 4
	if D != 32 {
		o = D
		goto h
	}
	*B(p.Add(a, v(u(l4))+12)) = b(X)
	*I(p.Add(a, v(u(l4))+4)) = 0
g:
	if n == 4 {
		goto b
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 1))))
	if Z != 1 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 16, 4)))
	aa = *I(p.Add(a, u(l4)))
	F = 8
	G = 9
	ab = base.I32_div_s(aa+F, G)
	H = 2
	ac = *I(p.Add(a, v(u(l4))+4))
	ad = base.I32_div_s(ac+F, G)
	g = E
i:
	if u(E+ab<<(uint(H)%32)+ad<<(uint(H)%32)) <= u(g) {
		goto j
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if ae == 0 {
		g = g + 4
		goto i
	}
b:
	ag = i(*B(p.Add(a, v(u(c))+28)))
	if ag != 1 {
		goto k
	}
	Fn9058(m, w)
	a = m.M
k:
	m.G0 = c + 128
	return n
c:
	U = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if V != 1 {
		goto l
	}
	W = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, W)
	a = m.M
l:
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
m:
	d = x
	goto a
f:
	z = l + 1
	*I(p.Add(a, v(u(c))+124)) = z
	A = y + -1
	if A != 0 {
		l = z
		y = A
		goto e
	}
	goto m
j:
	af = 0
	*B(p.Add(a, v(u(l4))+12)) = b(af)
	goto b
}
func Fn30092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn30004(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn30004(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn30093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn30003(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn30003(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn30098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn30004(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn30004(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn30099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn30003(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn30111(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn30003(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn30234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bs, c, e, bt, q, g, r, bu, bv, af, s, ag, bw, t, k, l i
	var ah, ai, aj, w, K, ak, bx, T, al, L, by, bz, bA, am, N, an i
	var ao, U, ap, aq, bB, bC, bD, ar, x, as, bE, y, n, o, at, au i
	var av, z, O, aw, bF, V, ax, P, bG, bH, bI, ay, Q, az, aA, W i
	var aB, aC, bJ, bK, X, Y, aD, aE, aF, aG, Z, bL, bM, aH, bN, A i
	var aI, bO, C, bP, aJ, bQ, aK, aL, bR, aa, aM, aN, aO, aP, aQ, aR i
	var E, aS, aT, aU, aV, aW, G, bS, aX, aY, aZ, a0, bT, bU, ab, bV i
	var bW, ac, bX, bY, bZ, b0, b1, ad, ae, a1, R, a2, a3, F, a4, h i
	var H, a5, b2, S, b3, a6, a7, a8, b4, a9, ba, b5, bb, bc, b6, b7 i
	var b8, b9, f, bd i
	var ca, cb, be, cc, cd, bf, ce, cf, bg, cg, ch, bh, ci, cj, bi, ck d
	var cl, bj, bk, cm, bl, bm, cn, bn, co, cp, bo, bp, cq, bq, cr, br d
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH j
	var cI, cJ, cK, cL, cM, cN, cO, cP j
	_, _, _, _, _, _, _, _, _, _ = bB, bJ, bL, bS, bX, b3, b4, b5, b6, b8
	bs = m.G0
	c = bs - 416
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = l5
	e = Fn30237(m, c+144, l0, l1, l3, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	if q == 100 {
		f = l5
		goto a
	}
	base.MemoryCopy(m, c, l2, i(144))
	g = e + 208
	switch q + -105 {
	case 0:
		goto p
	case 1, 2, 3:
		goto q
	case 4:
		goto r
	default:
	}
	if q == 116 {
		goto e
	}
q:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if q != 99 {
		goto s
	}
	if aH&1 != 0 {
		goto t
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if bN == 0 {
		goto f
	}
	A = e + 56
	aI = 0
	bO = m.G0
	C = bO - 16
	m.G0 = C
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	aJ = *I(p.Add(a, v(u(g))+36))
	if bP*aJ != -1 {
		aa = aI
		goto j
	}
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bQ != 2 {
		aa = aI
		goto j
	}
	ci = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 24, 8)))
	if aJ == 1 {
		goto u
	}
	aK = l0
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 12, 4)))
	cj = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 8)))
	bi = base.F64_sub(ci, cj)
	ck = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 32, 8)))
	cl = *D(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 8)))
	bj = base.F64_sub(ck, cl)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8))) = base.F64_add(base.F64_mul(bi, bi), base.F64_mul(bj, bj))
	*J(p.Add(a, u(C))) = 0
	bR = Fn29370(m, C+8, C)
	a = m.M
	aa = bR
j:
	m.G0 = C + 16
	if aa != 0 {
		goto w
	}
	aM = 8
	aN = e + aM
	aO = Fn30040(m, A)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 5
	aP = A + aO<<4
	cA = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 8)))
	*J(p.Add(a, u(c))) = cA
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(aP+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aM)), 0, 8))) = cB
	aQ = 72
	aR = 56
	E = A + aO*aR
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(E+aR)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aQ)), 0, 8))) = cC
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(E+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cD
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cE
	cF = *J(p.Add(a, base.MemoryEA(m, v(u(E+aQ)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cF
	cG = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cG
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(E+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = cH
	aS = 1
	aT = *I(p.Add(a, v(u(g))+36))
	aU = Fn30261(m, aN)
	a = m.M
	aV = Fn30251(m, aN)
	a = m.M
	if aT == aS {
		goto x
	}
	aW = aV
y:
	G = aT * aW
	bS = base.B2i32(G == 1)
	if G == 1 {
		goto z
	}
	aX = aS
A:
	if G != 0 {
		goto B
	}
	aY = 4
C:
	*I(p.Add(a, v(u(c))+88)) = aY
	if G == 1 {
		goto D
	}
	aZ = 2
E:
	if G != 0 {
		goto F
	}
	a0 = 4
G:
	*I(p.Add(a, v(u(c))+32)) = a0
	if aU != 0 {
		goto H
	}
	bT = Fn30263(m, l0)
	a = m.M
	ab = bT
I:
	bk = *D(p.Add(a, u(c)))
	cm = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 8, 8)))
	bl = base.F64_sub(bk, cm)
	bm = *D(p.Add(a, v(u(c))+8))
	cn = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 8)))
	bn = base.F64_sub(bm, cn)
	*D(p.Add(a, v(u(c))+80)) = base.F64_add(base.F64_mul(bl, bl), base.F64_mul(bn, bn))
	if aV != 0 {
		goto J
	}
	bV = Fn30263(m, l1)
	a = m.M
	co = *D(p.Add(a, v(u(c))+8))
	cp = *D(p.Add(a, u(c)))
	ac = bV
	bo = cp
	bp = co
K:
	cq = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 8)))
	bq = base.F64_sub(bo, cq)
	cr = *D(p.Add(a, base.MemoryEA(m, v(u(ac)), 16, 8)))
	br = base.F64_sub(bp, cr)
	*D(p.Add(a, v(u(c))+136)) = base.F64_add(base.F64_mul(bq, bq), base.F64_mul(br, br))
	bX = Fn30240(m, l5, c)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	f = l5
a:
	m.G0 = c + 416
	return f
b:
	return 0
e:
	Fn30247(m, l0, l1, c, e+56, g, e+8, l3)
	a = m.M
	b8 = Fn30240(m, l5, c)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	f = l5
	goto a
p:
	X = 56
	Y = e + X
	aD = 2
	*I(p.Add(a, v(u(c))+16)) = aD
	bd = 72
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(e+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = cs
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 8)))
	*J(p.Add(a, u(c))) = ct
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bd)), 0, 8))) = cu
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(e+104)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cv
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cw
	aE = 128
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+aE)), 0, 8))) = cx
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(e+aE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cy
	cz = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cz
	aF = c + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	Z = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(aG != Z)*X)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+base.B2i32(aG == Z)*X)), 0, 4))) = aD
	bL = Fn30240(m, l5, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	f = l5
	goto a
r:
	r = e + 56
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if bu != 1 {
		goto L
	}
	bv = m.G0
	af = 16
	s = bv - af
	m.G0 = s
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cb = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 8)))
	be = base.F64_sub(ca, cb)
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 16, 8)))
	bf = base.F64_sub(cc, cd)
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.F64_add(base.F64_mul(be, be), base.F64_mul(bf, bf))
	*J(p.Add(a, u(s))) = 0
	bw = Fn29370(m, s+8, s)
	a = m.M
	m.G0 = s + af
	if bw != 0 {
		goto e
	}
	t = e + 8
	Fn30249(m, c, 4, r, g)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	l = Fn30250(m, t)
	a = m.M
	if k != 0-l {
		goto M
	}
	ah = c + 32
	ai = -1
	aj = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+base.B2i32(l == ai)*aj)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ah+base.B2i32(l != ai)*aj)), 0, 4))) = 1
c:
	bB = Fn30240(m, l5, c)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	f = l5
	goto a
L:
	bD = m.G0
	ar = 16
	x = bD - ar
	m.G0 = x
	ce = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 8)))
	bg = base.F64_sub(ce, cf)
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	ch = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 16, 8)))
	bh = base.F64_sub(cg, ch)
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = base.F64_add(base.F64_mul(bg, bg), base.F64_mul(bh, bh))
	*J(p.Add(a, u(x))) = 0
	bE = Fn29370(m, x+8, x)
	a = m.M
	m.G0 = x + ar
	if bE != 0 {
		goto e
	}
	y = e + 32
	Fn30249(m, c, 4, r, g)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	o = Fn30250(m, y)
	a = m.M
	if n != 0-o {
		goto N
	}
	at = c + 32
	au = -1
	av = 56
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(o != au)*av)), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(at+base.B2i32(o == au)*av)), 0, 4))) = 1
d:
	bJ = Fn30240(m, l5, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	f = l5
	goto a
M:
	w = Fn30251(m, t)
	a = m.M
	K = Fn30252(m, t)
	a = m.M
	if l&k != -1 {
		goto O
	}
	if w == 1 {
		ak = 2
		*I(p.Add(a, v(u(c))+88)) = ak
		*I(p.Add(a, v(u(c))+32)) = ak
		bx = 1
		*B(p.Add(a, v(u(c))+20)) = b(bx)
		goto c
	}
O:
	if k != 1 {
		goto g
	}
	if l != 1 {
		goto g
	}
	if w != -1 {
		goto g
	}
	T = 1
	*I(p.Add(a, v(u(c))+32)) = T
	*B(p.Add(a, v(u(c))+20)) = b(T)
	if K == -1 {
		goto P
	}
	al = 3
Q:
	*I(p.Add(a, v(u(c))+88)) = al
	goto c
g:
	if k != l {
		goto k
	}
	if k != w {
		goto k
	}
	L = base.B2i32(w == 1) ^ base.B2i32(K == 0)
	if K*k != -1 {
		N = L
		goto l
	}
	by = Fn30253(m, t)
	a = m.M
	bz = Fn30254(m, t)
	a = m.M
	if by*bz != 1 {
		N = L
		goto l
	}
	bA = Fn30255(m, t)
	a = m.M
	if bA*K == -1 {
		goto R
	}
	am = L
S:
	N = am
l:
	an = c + 32
	ao = 56
	U = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(an+N*ao)), 0, 4))) = U
	*B(p.Add(a, v(u(c))+20)) = b(U)
	*I(p.Add(a, base.MemoryEA(m, v(u(an+(N^U)*ao)), 0, 4))) = 2
	goto c
P:
	al = T
	goto Q
k:
	if l != 0 {
		goto T
	}
	if k != w {
		goto U
	}
	Fn30256(m, l0, l1, l3, 1, 2, c)
	a = m.M
	goto c
R:
	am = L ^ 1
	goto S
T:
	*I(p.Add(a, v(u(c))+16)) = 8
	goto c
U:
	*I(p.Add(a, v(u(c))+88)) = 3
	ap = 1
	if w == ap {
		goto V
	}
	aq = ap
W:
	*I(p.Add(a, v(u(c))+32)) = aq
	goto c
V:
	aq = 2
	goto W
N:
	z = Fn30251(m, y)
	a = m.M
	O = Fn30252(m, y)
	a = m.M
	if o&n != -1 {
		goto X
	}
	if z == 1 {
		aw = 2
		*I(p.Add(a, v(u(c))+88)) = aw
		*I(p.Add(a, v(u(c))+32)) = aw
		bF = 1
		*B(p.Add(a, v(u(c))+20)) = b(bF)
		goto d
	}
X:
	if n != 1 {
		goto h
	}
	if o != 1 {
		goto h
	}
	if z != -1 {
		goto h
	}
	V = 1
	*I(p.Add(a, v(u(c))+88)) = V
	*B(p.Add(a, v(u(c))+20)) = b(V)
	if O == -1 {
		goto Y
	}
	ax = 3
Z:
	*I(p.Add(a, v(u(c))+32)) = ax
	goto d
h:
	if n != o {
		goto m
	}
	if n != z {
		goto m
	}
	P = base.B2i32(z == 1) ^ base.B2i32(O != 0)
	if O*n != -1 {
		Q = P
		goto n
	}
	bG = Fn30253(m, y)
	a = m.M
	bH = Fn30254(m, y)
	a = m.M
	if bG*bH != 1 {
		Q = P
		goto n
	}
	bI = Fn30255(m, y)
	a = m.M
	if bI*O == -1 {
		goto aa
	}
	ay = P
ab:
	Q = ay
n:
	az = c + 32
	aA = 56
	W = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(az+Q*aA)), 0, 4))) = W
	*B(p.Add(a, v(u(c))+20)) = b(W)
	*I(p.Add(a, base.MemoryEA(m, v(u(az+(Q^W)*aA)), 0, 4))) = 2
	goto d
Y:
	ax = V
	goto Z
m:
	if o != 0 {
		goto ac
	}
	if n != z {
		goto ad
	}
	Fn30257(m, l1, l0, l3, 1, 2, c)
	a = m.M
	goto d
aa:
	ay = P ^ 1
	goto ab
ac:
	*I(p.Add(a, v(u(c))+16)) = 8
	goto d
ad:
	*I(p.Add(a, v(u(c))+32)) = 3
	aB = 1
	if z == aB {
		goto ae
	}
	aC = aB
af:
	*I(p.Add(a, v(u(c))+88)) = aC
	goto d
ae:
	aC = 2
	goto af
f:
	ad = 56
	ae = e + ad
	a1 = 8
	R = e + a1
	a2 = Fn30040(m, ae)
	a = m.M
	*I(p.Add(a, v(u(c))+16)) = 6
	a3 = ae + a2<<4
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(a3)), 8, 8)))
	*J(p.Add(a, u(c))) = cI
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(a3+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a1)), 0, 8))) = cJ
	F = ae + a2*ad
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 8)))
	*J(p.Add(a, v(u(c))+56)) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(F+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = cL
	a4 = 72
	cM = *J(p.Add(a, base.MemoryEA(m, v(u(F+ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+a4)), 0, 8))) = cM
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 64, 8)))
	*J(p.Add(a, v(u(c))+112)) = cN
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(F+a4)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(F+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+128)), 0, 8))) = cP
	h = Fn30260(m, R)
	a = m.M
	H = Fn30261(m, R)
	a = m.M
	a5 = Fn30250(m, R)
	a = m.M
	if H != a5 {
		goto o
	}
	b2 = Fn30266(m, R)
	a = m.M
	if b2*h != -1 {
		goto ag
	}
	S = 1
	b3 = base.B2i32(h == S)
	if h == S {
		goto ah
	}
	a6 = S
ai:
	*I(p.Add(a, v(u(c))+88)) = a6
	if h == S {
		goto aj
	}
	a7 = 2
ak:
	*I(p.Add(a, v(u(c))+32)) = a7
i:
	if q != 99 {
		goto al
	}
	*I(p.Add(a, v(u(c))+16)) = 5
al:
	b6 = Fn30240(m, l5, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	f = l5
	goto a
w:
	b1 = i(*B(p.Add(a, v(u(e))+209)))
	if b1 != 0 {
		f = l5
		goto a
	}
	goto f
s:
	if q != 101 {
		f = l5
		goto a
	}
	if aH&1 == 0 {
		goto f
	}
	f = l5
	goto a
t:
	Fn30245(m, l0, l1, c, c+412, e, e+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = *I(p.Add(a, v(u(c))+412))
	f = b0
	goto a
u:
	aK = l1
	goto v
x:
	aW = aU
	goto y
z:
	aX = 2
	goto A
B:
	aY = aX
	goto C
D:
	aZ = 1
	goto E
F:
	a0 = aZ
	goto G
H:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ab = bU
	goto I
J:
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ac = bW
	bo = bk
	bp = bm
	goto K
o:
	if a5*H == -1 {
		goto am
	}
	b4 = base.B2i32(h == -1)
	if h == -1 {
		goto an
	}
	a9 = 2
ao:
	*I(p.Add(a, v(u(c))+88)) = a9
	if h == -1 {
		goto ap
	}
	ba = 1
aq:
	*I(p.Add(a, v(u(c))+32)) = ba
	goto i
ag:
	if h != 0 {
		goto o
	}
	a8 = 2
	Fn30256(m, l0, l1, l3, a8, a8, c)
	a = m.M
	goto i
ah:
	a6 = 2
	goto ai
aj:
	a7 = 1
	goto ak
am:
	b5 = base.B2i32(H == -1)
	if H == -1 {
		goto ar
	}
	bb = 2
as:
	*I(p.Add(a, v(u(c))+88)) = bb
	if H == -1 {
		goto at
	}
	bc = 1
au:
	*I(p.Add(a, v(u(c))+32)) = bc
	goto i
an:
	a9 = 1
	goto ao
ap:
	ba = 2
	goto aq
ar:
	bb = 1
	goto as
at:
	bc = 2
	goto au
}
func Fn31531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, f, ab, ac, k, ad, ae, l, af, ag, z, ah, ai i
	var A, aj, ak, al, am, an, ao, ap, aq, w, ar, as, B, at, c, C i
	var D, n, E, F, au, g, av, aw, o, ax, ay, q, az, aA, G, aB i
	var aC, H, aD, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, K, aN, d i
	var L, N, O, r, P, aO, h, aP, aQ, s, aR, aS, t, aT, aU, Q i
	var aV, aW, R, aX, aY, aZ, a0, a1, a2, a3, a4, y, a5, a6, S, a7 i
	var e, T, U, V, W, X i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, bp j
	_ = Z
	Y = m.G0
	b = Y - 80
	m.G0 = b
	Z = Fn31530(m, l0, l1, l2, l4)
	a = m.M
	aa = m.G0
	f = aa - 16
	m.G0 = f
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	k = Fn29558(m, ab, ac, l3)
	a = m.M
	ad = *I(p.Add(a, u(l4)))
	ae = *I(p.Add(a, v(u(l4))+4))
	l = Fn29558(m, ad, ae, l2)
	a = m.M
	if k|l != 0 {
		goto h
	}
	af = *I(p.Add(a, u(l4)))
	ag = *I(p.Add(a, v(u(l4))+4))
	z = Fn29555(m, af, ag, l3)
	a = m.M
	ah = *I(p.Add(a, u(l4)))
	ai = *I(p.Add(a, v(u(l4))+4))
	A = Fn29555(m, ah, ai, l2)
	a = m.M
	if z == A {
		goto i
	}
	c = base.B2i32(z < A)
a:
	m.G0 = f + 16
	if c == 0 {
		goto d
	}
	C = b + 72
	D = l2 + 16
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = a9
	n = l2 + 24
	base.MemoryCopy(m, b+8, n, i(52))
	E = l3 + 16
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(D))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bb
	F = l3 + 24
	base.MemoryCopy(m, n, F, i(52))
	bc = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(E))) = bc
	bd = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l3))+8)) = bd
	base.MemoryCopy(m, F, b+8, i(52))
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *I(p.Add(a, u(l4)))
	aw = *I(p.Add(a, v(u(l4))+4))
	o = Fn29558(m, av, aw, l2)
	a = m.M
	ax = *I(p.Add(a, u(l4)))
	ay = *I(p.Add(a, v(u(l4))+4))
	q = Fn29558(m, ax, ay, l1)
	a = m.M
	if o|q != 0 {
		goto j
	}
	az = *I(p.Add(a, u(l4)))
	aA = *I(p.Add(a, v(u(l4))+4))
	G = Fn29555(m, az, aA, l2)
	a = m.M
	aB = *I(p.Add(a, u(l4)))
	aC = *I(p.Add(a, v(u(l4))+4))
	H = Fn29555(m, aB, aC, l1)
	a = m.M
	if G == H {
		goto k
	}
	d = base.B2i32(G < H)
b:
	m.G0 = g + 16
	if d == 0 {
		goto d
	}
	L = l2 + 8
	N = b + 72
	O = l1 + 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bf
	r = l1 + 24
	base.MemoryCopy(m, b+8, r, i(52))
	P = l2 + 16
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bh
	base.MemoryCopy(m, r, n, i(52))
	bi = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(P))) = bi
	bj = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(L))) = bj
	base.MemoryCopy(m, n, b+8, i(52))
	aO = m.G0
	h = aO - 16
	m.G0 = h
	aP = *I(p.Add(a, u(l4)))
	aQ = *I(p.Add(a, v(u(l4))+4))
	s = Fn29558(m, aP, aQ, l1)
	a = m.M
	aR = *I(p.Add(a, u(l4)))
	aS = *I(p.Add(a, v(u(l4))+4))
	t = Fn29558(m, aR, aS, l0)
	a = m.M
	if s|t != 0 {
		goto l
	}
	aT = *I(p.Add(a, u(l4)))
	aU = *I(p.Add(a, v(u(l4))+4))
	Q = Fn29555(m, aT, aU, l1)
	a = m.M
	aV = *I(p.Add(a, u(l4)))
	aW = *I(p.Add(a, v(u(l4))+4))
	R = Fn29555(m, aV, aW, l0)
	a = m.M
	if Q == R {
		goto m
	}
	e = base.B2i32(Q < R)
c:
	m.G0 = h + 16
	if e == 0 {
		goto d
	}
	T = l1 + 8
	U = b + 72
	V = l0 + 16
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bk
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bl
	W = l0 + 24
	base.MemoryCopy(m, b+8, W, i(52))
	X = l1 + 16
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(V))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bn
	base.MemoryCopy(m, W, r, i(52))
	bo = *J(p.Add(a, u(U)))
	*J(p.Add(a, u(X))) = bo
	bp = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(T))) = bp
	base.MemoryCopy(m, r, b+8, i(52))
d:
	m.G0 = b + 80
	return
h:
	if k != 0 {
		goto e
	}
	ak = *I(p.Add(a, u(l4)))
	al = *I(p.Add(a, v(u(l4))+4))
	am = Fn29555(m, ak, al, l3)
	a = m.M
	if am != -1 {
		goto e
	}
	c = 1
	goto a
i:
	aj = Fn31539(m, f+15, l3, l2)
	a = m.M
	c = aj
	goto a
e:
	if l != 0 {
		goto n
	}
	an = *I(p.Add(a, u(l4)))
	ao = *I(p.Add(a, v(u(l4))+4))
	ap = Fn29555(m, an, ao, l2)
	a = m.M
	if ap == -1 {
		c = 0
		goto a
	}
n:
	if k != l {
		c = base.B2i32(k < l)
		goto a
	}
	aq = *I(p.Add(a, v(u(l4))+4))
	w = Fn29558(m, aq, l3, l2)
	a = m.M
	if w == 0 {
		ar = Fn31539(m, f+15, l3, l2)
		a = m.M
		c = ar
		goto a
	}
	as = *I(p.Add(a, v(u(l4))+4))
	B = Fn29558(m, as, l2, l3)
	a = m.M
	if w != 0-B {
		at = Fn31539(m, f+15, l3, l2)
		a = m.M
		c = at
		goto a
	}
	c = base.B2i32(B < w)
	goto a
j:
	if o != 0 {
		goto f
	}
	aE = *I(p.Add(a, u(l4)))
	aF = *I(p.Add(a, v(u(l4))+4))
	aG = Fn29555(m, aE, aF, l2)
	a = m.M
	if aG != -1 {
		goto f
	}
	d = 1
	goto b
k:
	aD = Fn31539(m, g+15, l2, l1)
	a = m.M
	d = aD
	goto b
f:
	if q != 0 {
		goto o
	}
	aH = *I(p.Add(a, u(l4)))
	aI = *I(p.Add(a, v(u(l4))+4))
	aJ = Fn29555(m, aH, aI, l1)
	a = m.M
	if aJ == -1 {
		d = 0
		goto b
	}
o:
	if o != q {
		d = base.B2i32(o < q)
		goto b
	}
	aK = *I(p.Add(a, v(u(l4))+4))
	x = Fn29558(m, aK, l2, l1)
	a = m.M
	if x == 0 {
		aL = Fn31539(m, g+15, l2, l1)
		a = m.M
		d = aL
		goto b
	}
	aM = *I(p.Add(a, v(u(l4))+4))
	K = Fn29558(m, aM, l1, l2)
	a = m.M
	if x != 0-K {
		aN = Fn31539(m, g+15, l2, l1)
		a = m.M
		d = aN
		goto b
	}
	d = base.B2i32(K < x)
	goto b
l:
	if s != 0 {
		goto g
	}
	aY = *I(p.Add(a, u(l4)))
	aZ = *I(p.Add(a, v(u(l4))+4))
	a0 = Fn29555(m, aY, aZ, l1)
	a = m.M
	if a0 != -1 {
		goto g
	}
	e = 1
	goto c
m:
	aX = Fn31539(m, h+15, l1, l0)
	a = m.M
	e = aX
	goto c
g:
	if t != 0 {
		goto p
	}
	a1 = *I(p.Add(a, u(l4)))
	a2 = *I(p.Add(a, v(u(l4))+4))
	a3 = Fn29555(m, a1, a2, l0)
	a = m.M
	if a3 == -1 {
		e = 0
		goto c
	}
p:
	if s != t {
		e = base.B2i32(s < t)
		goto c
	}
	a4 = *I(p.Add(a, v(u(l4))+4))
	y = Fn29558(m, a4, l1, l0)
	a = m.M
	if y == 0 {
		a5 = Fn31539(m, h+15, l1, l0)
		a = m.M
		e = a5
		goto c
	}
	a6 = *I(p.Add(a, v(u(l4))+4))
	S = Fn29558(m, a6, l0, l1)
	a = m.M
	if y != 0-S {
		a7 = Fn31539(m, h+15, l1, l0)
		a = m.M
		e = a7
		goto c
	}
	e = base.B2i32(S < y)
	goto c
}
func Fn33471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, B, e, f, c, g, h, C, D, k, l, n i
	var d, o, E, F, q, r, s, t, w i
	var G, H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X j
	var Y, Z j
	_ = y
	x = m.G0
	b = x - 80
	m.G0 = b
	y = Fn33470(m, l0, l1, l2, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn33469(m, l4, l3, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	e = b + 72
	f = l2 + 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = H
	c = l2 + 24
	base.MemoryCopy(m, b+8, c, i(52))
	g = l3 + 16
	I = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = I
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = K
	h = l3 + 24
	base.MemoryCopy(m, c, h, i(52))
	L = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(g))) = L
	N = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l3))+8)) = N
	base.MemoryCopy(m, h, b+8, i(52))
	C = Fn33469(m, l4, l2, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	k = l2 + 8
	l = b + 72
	n = l1 + 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = P
	d = l1 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	o = l2 + 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = R
	base.MemoryCopy(m, d, c, i(52))
	S = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(o))) = S
	T = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(k))) = T
	base.MemoryCopy(m, c, b+8, i(52))
	E = Fn33469(m, l4, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	q = l1 + 8
	r = b + 72
	s = l0 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = V
	t = l0 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	w = l1 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(s))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = X
	base.MemoryCopy(m, t, d, i(52))
	Y = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(w))) = Y
	Z = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(q))) = Z
	base.MemoryCopy(m, d, b+8, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn36248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, f, ab, ac, k, ad, ae, l, af, ag, z, ah, ai i
	var A, aj, ak, al, am, an, ao, ap, aq, w, ar, as, B, at, c, C i
	var D, n, E, F, au, g, av, aw, o, ax, ay, q, az, aA, G, aB i
	var aC, H, aD, aE, aF, aG, aH, aI, aJ, aK, x, aL, aM, K, aN, d i
	var L, N, O, r, P, aO, h, aP, aQ, s, aR, aS, t, aT, aU, Q i
	var aV, aW, R, aX, aY, aZ, a0, a1, a2, a3, a4, y, a5, a6, S, a7 i
	var e, T, U, V, W, X i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn j
	var bo, bp j
	_ = Z
	Y = m.G0
	b = Y - 80
	m.G0 = b
	Z = Fn36247(m, l0, l1, l2, l4)
	a = m.M
	aa = m.G0
	f = aa - 16
	m.G0 = f
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	k = Fn29558(m, ab, ac, l3)
	a = m.M
	ad = *I(p.Add(a, u(l4)))
	ae = *I(p.Add(a, v(u(l4))+4))
	l = Fn29558(m, ad, ae, l2)
	a = m.M
	if k|l != 0 {
		goto h
	}
	af = *I(p.Add(a, u(l4)))
	ag = *I(p.Add(a, v(u(l4))+4))
	z = Fn29555(m, af, ag, l3)
	a = m.M
	ah = *I(p.Add(a, u(l4)))
	ai = *I(p.Add(a, v(u(l4))+4))
	A = Fn29555(m, ah, ai, l2)
	a = m.M
	if z == A {
		goto i
	}
	c = base.B2i32(z < A)
a:
	m.G0 = f + 16
	if c == 0 {
		goto d
	}
	C = b + 72
	D = l2 + 16
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = a8
	a9 = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = a9
	n = l2 + 24
	base.MemoryCopy(m, b+8, n, i(52))
	E = l3 + 16
	ba = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(D))) = ba
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = bb
	F = l3 + 24
	base.MemoryCopy(m, n, F, i(52))
	bc = *J(p.Add(a, u(C)))
	*J(p.Add(a, u(E))) = bc
	bd = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l3))+8)) = bd
	base.MemoryCopy(m, F, b+8, i(52))
	au = m.G0
	g = au - 16
	m.G0 = g
	av = *I(p.Add(a, u(l4)))
	aw = *I(p.Add(a, v(u(l4))+4))
	o = Fn29558(m, av, aw, l2)
	a = m.M
	ax = *I(p.Add(a, u(l4)))
	ay = *I(p.Add(a, v(u(l4))+4))
	q = Fn29558(m, ax, ay, l1)
	a = m.M
	if o|q != 0 {
		goto j
	}
	az = *I(p.Add(a, u(l4)))
	aA = *I(p.Add(a, v(u(l4))+4))
	G = Fn29555(m, az, aA, l2)
	a = m.M
	aB = *I(p.Add(a, u(l4)))
	aC = *I(p.Add(a, v(u(l4))+4))
	H = Fn29555(m, aB, aC, l1)
	a = m.M
	if G == H {
		goto k
	}
	d = base.B2i32(G < H)
b:
	m.G0 = g + 16
	if d == 0 {
		goto d
	}
	L = l2 + 8
	N = b + 72
	O = l1 + 16
	be = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = be
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bf
	r = l1 + 24
	base.MemoryCopy(m, b+8, r, i(52))
	P = l2 + 16
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	*J(p.Add(a, u(O))) = bg
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = bh
	base.MemoryCopy(m, r, n, i(52))
	bi = *J(p.Add(a, u(N)))
	*J(p.Add(a, u(P))) = bi
	bj = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(L))) = bj
	base.MemoryCopy(m, n, b+8, i(52))
	aO = m.G0
	h = aO - 16
	m.G0 = h
	aP = *I(p.Add(a, u(l4)))
	aQ = *I(p.Add(a, v(u(l4))+4))
	s = Fn29558(m, aP, aQ, l1)
	a = m.M
	aR = *I(p.Add(a, u(l4)))
	aS = *I(p.Add(a, v(u(l4))+4))
	t = Fn29558(m, aR, aS, l0)
	a = m.M
	if s|t != 0 {
		goto l
	}
	aT = *I(p.Add(a, u(l4)))
	aU = *I(p.Add(a, v(u(l4))+4))
	Q = Fn29555(m, aT, aU, l1)
	a = m.M
	aV = *I(p.Add(a, u(l4)))
	aW = *I(p.Add(a, v(u(l4))+4))
	R = Fn29555(m, aV, aW, l0)
	a = m.M
	if Q == R {
		goto m
	}
	e = base.B2i32(Q < R)
c:
	m.G0 = h + 16
	if e == 0 {
		goto d
	}
	T = l1 + 8
	U = b + 72
	V = l0 + 16
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8))) = bk
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = bl
	W = l0 + 24
	base.MemoryCopy(m, b+8, W, i(52))
	X = l1 + 16
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
	*J(p.Add(a, u(V))) = bm
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = bn
	base.MemoryCopy(m, W, r, i(52))
	bo = *J(p.Add(a, u(U)))
	*J(p.Add(a, u(X))) = bo
	bp = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(T))) = bp
	base.MemoryCopy(m, r, b+8, i(52))
d:
	m.G0 = b + 80
	return
h:
	if k != 0 {
		goto e
	}
	ak = *I(p.Add(a, u(l4)))
	al = *I(p.Add(a, v(u(l4))+4))
	am = Fn29555(m, ak, al, l3)
	a = m.M
	if am != -1 {
		goto e
	}
	c = 1
	goto a
i:
	aj = Fn31539(m, f+15, l3, l2)
	a = m.M
	c = aj
	goto a
e:
	if l != 0 {
		goto n
	}
	an = *I(p.Add(a, u(l4)))
	ao = *I(p.Add(a, v(u(l4))+4))
	ap = Fn29555(m, an, ao, l2)
	a = m.M
	if ap == -1 {
		c = 0
		goto a
	}
n:
	if k != l {
		c = base.B2i32(l < k)
		goto a
	}
	aq = *I(p.Add(a, v(u(l4))+4))
	w = Fn29558(m, aq, l3, l2)
	a = m.M
	if w == 0 {
		ar = Fn31539(m, f+15, l3, l2)
		a = m.M
		c = ar
		goto a
	}
	as = *I(p.Add(a, v(u(l4))+4))
	B = Fn29558(m, as, l2, l3)
	a = m.M
	if w != 0-B {
		at = Fn31539(m, f+15, l3, l2)
		a = m.M
		c = at
		goto a
	}
	c = base.B2i32(w < B)
	goto a
j:
	if o != 0 {
		goto f
	}
	aE = *I(p.Add(a, u(l4)))
	aF = *I(p.Add(a, v(u(l4))+4))
	aG = Fn29555(m, aE, aF, l2)
	a = m.M
	if aG != -1 {
		goto f
	}
	d = 1
	goto b
k:
	aD = Fn31539(m, g+15, l2, l1)
	a = m.M
	d = aD
	goto b
f:
	if q != 0 {
		goto o
	}
	aH = *I(p.Add(a, u(l4)))
	aI = *I(p.Add(a, v(u(l4))+4))
	aJ = Fn29555(m, aH, aI, l1)
	a = m.M
	if aJ == -1 {
		d = 0
		goto b
	}
o:
	if o != q {
		d = base.B2i32(q < o)
		goto b
	}
	aK = *I(p.Add(a, v(u(l4))+4))
	x = Fn29558(m, aK, l2, l1)
	a = m.M
	if x == 0 {
		aL = Fn31539(m, g+15, l2, l1)
		a = m.M
		d = aL
		goto b
	}
	aM = *I(p.Add(a, v(u(l4))+4))
	K = Fn29558(m, aM, l1, l2)
	a = m.M
	if x != 0-K {
		aN = Fn31539(m, g+15, l2, l1)
		a = m.M
		d = aN
		goto b
	}
	d = base.B2i32(x < K)
	goto b
l:
	if s != 0 {
		goto g
	}
	aY = *I(p.Add(a, u(l4)))
	aZ = *I(p.Add(a, v(u(l4))+4))
	a0 = Fn29555(m, aY, aZ, l1)
	a = m.M
	if a0 != -1 {
		goto g
	}
	e = 1
	goto c
m:
	aX = Fn31539(m, h+15, l1, l0)
	a = m.M
	e = aX
	goto c
g:
	if t != 0 {
		goto p
	}
	a1 = *I(p.Add(a, u(l4)))
	a2 = *I(p.Add(a, v(u(l4))+4))
	a3 = Fn29555(m, a1, a2, l0)
	a = m.M
	if a3 == -1 {
		e = 0
		goto c
	}
p:
	if s != t {
		e = base.B2i32(t < s)
		goto c
	}
	a4 = *I(p.Add(a, v(u(l4))+4))
	y = Fn29558(m, a4, l1, l0)
	a = m.M
	if y == 0 {
		a5 = Fn31539(m, h+15, l1, l0)
		a = m.M
		e = a5
		goto c
	}
	a6 = *I(p.Add(a, v(u(l4))+4))
	S = Fn29558(m, a6, l0, l1)
	a = m.M
	if y != 0-S {
		a7 = Fn31539(m, h+15, l1, l0)
		a = m.M
		e = a7
		goto c
	}
	e = base.B2i32(y < S)
	goto c
}
func Fn36422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, B, e, f, c, g, h, C, D, k, l, n i
	var d, o, E, F, q, r, s, t, w i
	var G, H, I, K, L, N, O, P, Q, R, S, T, U, V, W, X j
	var Y, Z j
	_ = y
	x = m.G0
	b = x - 80
	m.G0 = b
	y = Fn36421(m, l0, l1, l2, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn36420(m, l4, l3, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	e = b + 72
	f = l2 + 16
	G = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = H
	c = l2 + 24
	base.MemoryCopy(m, b+8, c, i(52))
	g = l3 + 16
	I = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(f))) = I
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*J(p.Add(a, v(u(l2))+8)) = K
	h = l3 + 24
	base.MemoryCopy(m, c, h, i(52))
	L = *J(p.Add(a, u(e)))
	*J(p.Add(a, u(g))) = L
	N = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, v(u(l3))+8)) = N
	base.MemoryCopy(m, h, b+8, i(52))
	C = Fn36420(m, l4, l2, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	k = l2 + 8
	l = b + 72
	n = l1 + 16
	O = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = P
	d = l1 + 24
	base.MemoryCopy(m, b+8, d, i(52))
	o = l2 + 16
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	*J(p.Add(a, u(n))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, v(u(l1))+8)) = R
	base.MemoryCopy(m, d, c, i(52))
	S = *J(p.Add(a, u(l)))
	*J(p.Add(a, u(o))) = S
	T = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(k))) = T
	base.MemoryCopy(m, c, b+8, i(52))
	E = Fn36420(m, l4, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	q = l1 + 8
	r = b + 72
	s = l0 + 16
	U = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = U
	V = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+64)) = V
	t = l0 + 24
	base.MemoryCopy(m, b+8, t, i(52))
	w = l1 + 16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, u(s))) = W
	X = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = X
	base.MemoryCopy(m, t, d, i(52))
	Y = *J(p.Add(a, u(r)))
	*J(p.Add(a, u(w))) = Y
	Z = *J(p.Add(a, v(u(b))+64))
	*J(p.Add(a, u(q))) = Z
	base.MemoryCopy(m, d, b+8, i(52))
b:
	m.G0 = b + 80
	return
a:
	return
}
func Fn37071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, e, Y, Z, r, E, F, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var G, H, x, K, y, o, aj, L, s, N, ak, b, t, c, al, f i
	var am, q, an, g, ao, z, O, A, h, B, C, D, P, ap, aq, ar i
	var k, as, Q, at, R, w, S, au, av, l, T, aw, U, ax, n, ay i
	var V, W, az, aA, d i
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL j
	_ = az
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	r = Y
d:
	if r == Z {
		goto e
	}
	E = 0
	aB = *J(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 8)))
	if 9218868437227405311 < aB&9223372036854775807 {
		d = E
		goto a
	}
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(r+16)), 0, 8)))
	if aC&9223372036854775807 <= 9218868437227405311 {
		r = r + 24
		goto d
	}
	d = E
a:
	m.G0 = e + 16
	return d
e:
	F = 0
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 44, 4)))
	ac = m.T0[ab].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if u(ac) < 2 {
		d = F
		goto a
	}
	ae = *I(p.Add(a, u(l0)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 44, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if u(ag) < 2 {
		d = F
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+4))
	H = G
	x = 0
	K = G
f:
	y = x + 1
	o = H
g:
	if o == ai {
		goto h
	}
	aj = m.G0
	L = 32
	s = aj - L
	m.G0 = s
	N = s + 16
	Fn29839(m, o, N)
	a = m.M
	Fn29839(m, K, s)
	a = m.M
	ak = Fn29840(m, N, s)
	a = m.M
	m.G0 = s + L
	if ak == 0 {
		goto i
	}
	o = o + 24
	goto g
b:
	return 0
j:
	b = *I(p.Add(a, v(u(l0))+8))
	t = 1
	c = *I(p.Add(a, v(u(l0))+4))
	al = m.G0
	f = al - 16
	m.G0 = f
	if c == b {
		q = b
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l1
	*I(p.Add(a, v(u(f))+8)) = c
	aD = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, u(f))) = aD
	am = Fn37364(m, c+24, b, f)
	a = m.M
	q = am
k:
	m.G0 = f + 16
	if b == q {
		d = t
		goto a
	}
	an = m.G0
	g = an - 16
	m.G0 = g
	if q == b {
		z = b
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = l1
	*I(p.Add(a, v(u(g))+8)) = q
	aE = *J(p.Add(a, v(u(g))+8))
	*J(p.Add(a, u(g))) = aE
	ao = Fn37364(m, q+24, b, g)
	a = m.M
	z = ao
l:
	m.G0 = g + 16
	if z == b {
		d = t
		goto a
	}
	A = c
	B = z
	D = q
	O = A
	h = B
	C = D
m:
	if h == b {
		goto n
	}
	P = 8
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(l1+P)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+P)), 0, 8))) = aF
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aG
	ap = Fn33583(m, O, h, C, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap != 0 {
		d = t
		goto a
	}
	ar = m.G0
	k = ar - 16
	m.G0 = k
	if h == b {
		Q = b
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l1
	*I(p.Add(a, v(u(k))+8)) = h
	aH = *J(p.Add(a, v(u(k))+8))
	*J(p.Add(a, u(k))) = aH
	as = Fn37364(m, h+24, b, k)
	a = m.M
	Q = as
o:
	m.G0 = k + 16
	A = C
	B = Q
	D = h
	O = A
	h = B
	C = D
	goto m
c:
	goto j
i:
	if y != 4 {
		H = o
		x = y
		K = o
		goto f
	}
	goto c
h:
	if x == 0 {
		d = 0
		goto a
	}
	if y != 2 {
		goto c
	}
	d = 1
	goto a
n:
	at = m.G0
	R = 32
	w = at - R
	m.G0 = w
	S = w + 16
	Fn29839(m, c, S)
	a = m.M
	Fn29839(m, b+-24, w)
	a = m.M
	au = Fn29840(m, S, w)
	a = m.M
	m.G0 = w + R
	if au == 0 {
		d = t
		goto a
	}
	av = m.G0
	l = av - 16
	m.G0 = l
	if b == c {
		U = c
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l1
	T = b + -24
	*I(p.Add(a, v(u(l))+8)) = T
	aI = *J(p.Add(a, v(u(l))+8))
	*J(p.Add(a, u(l))) = aI
	aw = Fn37366(m, T, c, l)
	a = m.M
	U = aw
p:
	m.G0 = l + 16
	ax = m.G0
	n = ax - 16
	m.G0 = n
	if c == b {
		V = b
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = l1
	*I(p.Add(a, v(u(n))+8)) = c
	aJ = *J(p.Add(a, v(u(n))+8))
	*J(p.Add(a, u(n))) = aJ
	ay = Fn37364(m, c+24, b, n)
	a = m.M
	V = ay
q:
	m.G0 = n + 16
	W = 8
	aK = *J(p.Add(a, base.MemoryEA(m, v(u(l1+W)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e+W)), 0, 8))) = aK
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aL
	az = Fn33583(m, U+-24, V, c, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	d = t
	goto a
}
func Fn37513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, c, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, d, ad, ae, af i
	var ag, e, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as j
	_, _, _, _, _, _, _ = P, R, T, V, X, Z, ab
	b = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	e = Fn9036(m, 20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn30681(m, e, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9040(m, c, 10755152, 16196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, d, 10755152, 16196)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = Fn37521(m, l1, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
c:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	switch N + -1 {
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
	}
	d = Fn9036(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn30681(m, d, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto o
	}
	goto f
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch o + -1 {
	case 0:
		goto g
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	default:
	}
	c = Fn9036(m, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn30681(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto v
	}
	goto e
a:
	return 0
t:
	D = Fn37519(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
s:
	B = Fn37518(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
r:
	z = Fn37517(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
u:
	x = Fn37516(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
q:
	t = Fn37515(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
p:
	r = Fn37514(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
v:
	H = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
m:
	ab = Fn37520(m, l1, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = Fn37520(m, l1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = Fn37520(m, l1, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = Fn37520(m, l1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = Fn37520(m, l1, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = Fn37520(m, l1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = Fn37520(m, l1, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	af = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
d:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn39692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn39660(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn39660(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn39693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn39659(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn39659(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn39694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn39660(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn39660(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn39695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var r, au, c, A, ae, af, ag, s, C, av, aw, ax, L, N, O, ay i
	var e, az, aA, aB, aC, t, ah, ai, E, P, Q, R, aD, f, aE, aF i
	var aG, aH, g, aj, F, S, aI, aJ, aK, T, U, aL, h, aM, aN, aO i
	var aP, w, aQ, aR, aS, aT, aU, aV, ak, aW, al, am, an, ao, x, G i
	var aX, aY, aZ, V, W, X, a0, k, a1, a2, a3, a4, y, ap, aq, H i
	var Y, Z, aa, a5, l, a6, a7, a8, a9, n, ar, K, ab, ba, bb, bc i
	var ac, ad, bd, o, be, bf, bg, bh, z, bi, bj, bk, bl, bm, bn, as i
	var bo, at, q i
	var bp, bq, br, bs j
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE d
	r = 0
	au = m.G0
	c = au - 32
	m.G0 = c
	if l4 != 0 {
		q = r
		goto b
	}
	if l5 != 0 {
		q = r
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l9)), 256, 4)))
	if l2 == 0 {
		goto p
	}
	if l6 == 0 {
		goto q
	}
	ae = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = ae
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = ae
a:
	q = 1
b:
	m.G0 = c + 32
	return q
p:
	if l3 == 0 {
		q = r
		goto b
	}
	if l6 == 0 {
		goto r
	}
	am = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = am
	goto a
q:
	if l7 == 0 {
		q = r
		goto b
	}
	af = c + 16
	ag = 8
	bp = *J(p.Add(a, base.MemoryEA(m, v(u(A+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = bp
	bq = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bq
	s = c + ag
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if av != 0 {
		goto s
	}
	aw = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aw, l1+16)
	a = m.M
	ax = 1
	*B(p.Add(a, v(u(l1))+32)) = b(ax)
s:
	L = *I(p.Add(a, v(u(l1))+16))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	O = 0
	ay = m.G0
	e = ay - 16
	m.G0 = e
	az = Fn29296(m, N, C)
	a = m.M
	if az != 0 {
		t = O
		goto e
	}
	aA = Fn29296(m, N, L)
	a = m.M
	if aA != 0 {
		t = O
		goto e
	}
	aB = Fn29296(m, C, L)
	a = m.M
	if aB != 0 {
		t = O
		goto e
	}
	bt = Fn30095(m, C, N, af)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = bt
	bu = Fn30095(m, C, L, af)
	a = m.M
	*D(p.Add(a, u(e))) = bu
	aC = Fn30049(m, e+8, e)
	a = m.M
	t = aC
e:
	m.G0 = e + 16
	ah = 16
	ai = c + ah
	E = *I(p.Add(a, v(u(l1))+8))
	P = *I(p.Add(a, v(u(l1))+12))
	Q = *I(p.Add(a, v(u(l0))+12))
	R = 0
	aD = m.G0
	f = aD - ah
	m.G0 = f
	aE = Fn29296(m, Q, E)
	a = m.M
	if aE != 0 {
		g = R
		goto f
	}
	aF = Fn29296(m, Q, P)
	a = m.M
	if aF != 0 {
		g = R
		goto f
	}
	aG = Fn29296(m, E, P)
	a = m.M
	if aG != 0 {
		g = R
		goto f
	}
	bv = Fn30095(m, E, Q, ai)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = bv
	bw = Fn30095(m, E, P, ai)
	a = m.M
	*D(p.Add(a, u(f))) = bw
	aH = Fn30049(m, f+8, f)
	a = m.M
	g = aH
f:
	m.G0 = f + 16
	aj = c + 16
	F = *I(p.Add(a, v(u(l1))+8))
	S = *I(p.Add(a, v(u(l1))+12))
	aI = i(*B(p.Add(a, v(u(l1))+32)))
	if aI != 0 {
		goto t
	}
	aJ = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aJ, l1+16)
	a = m.M
	aK = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aK)
t:
	T = *I(p.Add(a, v(u(l1))+16))
	U = 0
	aL = m.G0
	h = aL - 16
	m.G0 = h
	aM = Fn29296(m, T, F)
	a = m.M
	if aM != 0 {
		w = U
		goto g
	}
	aN = Fn29296(m, T, S)
	a = m.M
	if aN != 0 {
		w = U
		goto g
	}
	aO = Fn29296(m, F, S)
	a = m.M
	if aO != 0 {
		w = U
		goto g
	}
	bx = Fn30095(m, F, T, aj)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = bx
	by = Fn30095(m, F, S, aj)
	a = m.M
	*D(p.Add(a, u(h))) = by
	aP = Fn30049(m, h+8, h)
	a = m.M
	w = aP
g:
	m.G0 = h + 16
	if t != 0 {
		goto k
	}
	if g != w {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 17179869188
c:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ != 4 {
		goto a
	}
	aR = *I(p.Add(a, v(u(c))+12))
	if aR != 4 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if aS != 1 {
		goto l
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if aT != 1 {
		goto l
	}
	aU = Fn39659(m, l9)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto m
	}
	if aU != 0 {
		goto a
	}
l:
	ak = 2
	*I(p.Add(a, u(l11))) = ak
	aW = i(*B(p.Add(a, v(u(l9))+209)))
	if aW != 0 {
		goto u
	}
	al = ak
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = al
	goto a
k:
	if w*g == -1 {
		goto w
	}
	if t == -1 {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
w:
	if g == -1 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 8589934593
	goto c
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = 4294967298
	goto c
m:
	return 0
u:
	al = 1
	goto v
r:
	if l7 == 0 {
		q = r
		goto b
	}
	an = c + 16
	ao = 8
	br = *J(p.Add(a, base.MemoryEA(m, v(u(A+ao)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = br
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = bs
	x = c + ao
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if aX != 0 {
		goto z
	}
	aY = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, aY, l1+16)
	a = m.M
	aZ = 1
	*B(p.Add(a, v(u(l1))+32)) = b(aZ)
z:
	V = *I(p.Add(a, v(u(l1))+16))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	X = 0
	a0 = m.G0
	k = a0 - 16
	m.G0 = k
	a1 = Fn29296(m, W, G)
	a = m.M
	if a1 != 0 {
		y = X
		goto h
	}
	a2 = Fn29296(m, W, V)
	a = m.M
	if a2 != 0 {
		y = X
		goto h
	}
	a3 = Fn29296(m, G, V)
	a = m.M
	if a3 != 0 {
		y = X
		goto h
	}
	bz = Fn30095(m, G, W, an)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = bz
	bA = Fn30095(m, G, V, an)
	a = m.M
	*D(p.Add(a, u(k))) = bA
	a4 = Fn30049(m, k+8, k)
	a = m.M
	y = a4
h:
	m.G0 = k + 16
	ap = 16
	aq = c + ap
	H = *I(p.Add(a, v(u(l1))+8))
	Y = *I(p.Add(a, v(u(l1))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	aa = 0
	a5 = m.G0
	l = a5 - ap
	m.G0 = l
	a6 = Fn29296(m, Z, H)
	a = m.M
	if a6 != 0 {
		n = aa
		goto i
	}
	a7 = Fn29296(m, Z, Y)
	a = m.M
	if a7 != 0 {
		n = aa
		goto i
	}
	a8 = Fn29296(m, H, Y)
	a = m.M
	if a8 != 0 {
		n = aa
		goto i
	}
	bB = Fn30095(m, H, Z, aq)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = bB
	bC = Fn30095(m, H, Y, aq)
	a = m.M
	*D(p.Add(a, u(l))) = bC
	a9 = Fn30049(m, l+8, l)
	a = m.M
	n = a9
i:
	m.G0 = l + 16
	ar = c + 16
	K = *I(p.Add(a, v(u(l1))+8))
	ab = *I(p.Add(a, v(u(l1))+12))
	ba = i(*B(p.Add(a, v(u(l1))+32)))
	if ba != 0 {
		goto A
	}
	bb = *I(p.Add(a, v(u(l1))+12))
	Fn39696(m, l1, bb, l1+16)
	a = m.M
	bc = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bc)
A:
	ac = *I(p.Add(a, v(u(l1))+16))
	ad = 0
	bd = m.G0
	o = bd - 16
	m.G0 = o
	be = Fn29296(m, ac, K)
	a = m.M
	if be != 0 {
		z = ad
		goto j
	}
	bf = Fn29296(m, ac, ab)
	a = m.M
	if bf != 0 {
		z = ad
		goto j
	}
	bg = Fn29296(m, K, ab)
	a = m.M
	if bg != 0 {
		z = ad
		goto j
	}
	bD = Fn30095(m, K, ac, ar)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = bD
	bE = Fn30095(m, K, ab, ar)
	a = m.M
	*D(p.Add(a, u(o))) = bE
	bh = Fn30049(m, o+8, o)
	a = m.M
	z = bh
j:
	m.G0 = o + 16
	if y != 0 {
		goto n
	}
	if n != z {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 17179869188
d:
	bi = *I(p.Add(a, v(u(c))+8))
	if bi != 4 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+12))
	if bj != 4 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	if bk != 3 {
		goto o
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4)))
	if bl != 1 {
		goto o
	}
	bm = Fn39659(m, l9)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto m
	}
	if bm != 0 {
		goto a
	}
o:
	*I(p.Add(a, u(l11))) = 3
	as = 1
	bo = *I(p.Add(a, v(u(l9))+56))
	if u(as) < u(bo) {
		goto B
	}
	at = 2
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(l12)), 0, 4))) = at
	goto a
n:
	if z*n == -1 {
		goto D
	}
	if y == -1 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
D:
	if n == -1 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 8589934593
	goto d
E:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
F:
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = 4294967298
	goto d
B:
	at = as
	goto C
}
func Fn39755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, B, C, D, E, c, F, G, H, J, K, L, N, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, d, ad, ae, af i
	var ag, e, ah, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as j
	_, _, _, _, _, _ = R, T, V, X, Z, ab
	b = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	switch h {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	e = Fn9036(m, 20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn30681(m, e, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	Fn9040(m, e, 10755152, 16196)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9040(m, c, 10755152, 16196)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9040(m, d, 10755152, 16196)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = Fn39764(m, l0, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
c:
	K = *I(p.Add(a, u(l1)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	switch N + -1 {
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
	}
	d = Fn9036(m, 20)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn30681(m, d, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto o
	}
	goto f
b:
	l = *I(p.Add(a, u(l1)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.T0[n].(func(*base.Module, i) i)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	switch o + -1 {
	case 0:
		goto g
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	default:
	}
	c = Fn9036(m, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn30681(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto v
	}
	goto e
a:
	return 0
t:
	D = Fn39761(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
s:
	B = Fn39760(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return B
r:
	z = Fn39759(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
u:
	x = Fn39758(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return x
q:
	t = Fn39757(m, l0, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return t
p:
	r = Fn39756(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
v:
	H = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
m:
	ab = Fn39763(m, l1, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = Fn39763(m, l1, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	X = Fn39763(m, l1, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	V = Fn39763(m, l1, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	T = Fn39763(m, l1, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = Fn39763(m, l1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = Fn39762(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
o:
	af = i(m.ExcTag)
	ar = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(ar)
		m.ExcPending = 1
	}
	goto a
d:
	aj = i(m.ExcTag)
	as = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9037(m, e)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(as)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn39978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, X, s, aZ, Y, a0, Z, aa, ab, g, ac, h, t, a1, ad, a2 i
	var a3, A, ae, a4, a5, B, af, ag, a6, a7, ah, ai, aj, k, l, n i
	var w, a8, ak, a9, ba, C, al, bb, bc, E, am, an, bd, be, F, ao i
	var ap, bf, bg, aq, ar, as, e, b, bh, bi, G, at, bj, bk, au, av i
	var aw, x, bl, bm, ax, ay, az, bn, aA, H, bo, aB, aC, aD, aE, aF i
	var K, o, L, N, O, P, Q, bp, y, r, bq, aG, aH, R, aI, aJ i
	var aK, f, c, br, bs, S, aL, bt, bu, aM, aN, aO, z, bv, bw, aP i
	var aQ, aR, bx, aS, T, by, aT, aU, aV, q i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO d
	var aW, U, bP, bQ, bR, bS, bT, V, bU, bV, aX, W, bW, bX, bY, bZ d
	var b0 d
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM j
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 j
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd j
	aY = m.G0
	X = aY - 32
	m.G0 = X
	s = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		q = s
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	e = l0 + 32
	b = l0 + 64
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(U, bP) != 0 {
		goto m
	}
	if base.F64_gt(aW, U) == 0 {
		goto b
	}
	bh = *I(p.Add(a, u(e)))
	bi = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bi
	G = l0 + 56
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	at = l0 + 88
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(G))) = cy
	cz = *J(p.Add(a, v(u(e))+16))
	cA = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(e))+16)) = cA
	*J(p.Add(a, u(at))) = cx
	*I(p.Add(a, u(b))) = bh
	*J(p.Add(a, v(u(b))+16)) = cz
	bQ = *D(p.Add(a, u(G)))
	bR = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bQ, bR) == 0 {
		goto b
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bk
	au = l0 + 24
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	av = l0 + 48
	aw = l0 + 56
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = cC
	cD = *J(p.Add(a, v(u(l0))+16))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cE
	*I(p.Add(a, u(e))) = bj
	*J(p.Add(a, u(aw))) = cB
	*J(p.Add(a, u(av))) = cD
f:
	aE = 0
	K = b
	L = l0 + 96
	O = aE
	Q = aE
	aF = K
	o = L
	N = O
	P = Q
n:
	if o == l1 {
		q = 1
		goto a
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 8)))
	if base.F64_gt(V, bU) == 0 {
		aJ = P
		goto g
	}
	cR = *J(p.Add(a, v(u(o))+16))
	bp = *I(p.Add(a, u(o)))
	y = N
o:
	r = l0 + y
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 4))) = bq
	aG = r + 80
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+112)), 0, 8))) = cS
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+120)), 0, 8))) = cT
	if y != -64 {
		goto p
	}
	R = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bp
	*J(p.Add(a, u(aG))) = cR
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8))) = V
	aI = P + 1
	if aI != 8 {
		aJ = aI
		goto g
	}
	q = base.B2i32(o+32 == l1)
a:
	m.G0 = X + 32
	return q
j:
	f = l0 + 32
	c = l1 + -32
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(W, bW) != 0 {
		goto r
	}
	if base.F64_gt(aX, W) == 0 {
		goto c
	}
	br = *I(p.Add(a, u(f)))
	bs = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bs
	S = l0 + 56
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aL = l1 + -8
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(S))) = cV
	cW = *J(p.Add(a, v(u(f))+16))
	cX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(f))+16)) = cX
	*J(p.Add(a, u(aL))) = cU
	*I(p.Add(a, u(c))) = br
	*J(p.Add(a, v(u(c))+16)) = cW
	bX = *D(p.Add(a, u(S)))
	bY = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bX, bY) == 0 {
		goto c
	}
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bu
	aM = l0 + 24
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aN = l0 + 48
	aO = l0 + 56
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(aM))) = cZ
	c0 = *J(p.Add(a, v(u(l0))+16))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = c1
	*I(p.Add(a, u(f))) = bt
	*J(p.Add(a, u(aO))) = cY
	*J(p.Add(a, u(aN))) = c0
h:
	q = s
	goto a
l:
	k = l0 + 32
	l = l0 + 64
	n = l0 + 96
	w = l1 + -32
	a8 = m.G0
	ak = a8 - 80
	m.G0 = ak
	Fn39974(m, l0, k, l, n)
	a = m.M
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	if base.F64_gt(bH, bI) == 0 {
		goto d
	}
	a9 = *I(p.Add(a, u(n)))
	ba = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(n))) = ba
	C = l0 + 120
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	al = l1 + -8
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(C))) = ci
	cj = *J(p.Add(a, v(u(n))+16))
	ck = *J(p.Add(a, v(u(w))+16))
	*J(p.Add(a, v(u(n))+16)) = ck
	*J(p.Add(a, u(al))) = ch
	*I(p.Add(a, u(w))) = a9
	*J(p.Add(a, v(u(w))+16)) = cj
	bJ = *D(p.Add(a, u(C)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	if base.F64_gt(bJ, bK) == 0 {
		goto d
	}
	bb = *I(p.Add(a, u(l)))
	bc = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(l))) = bc
	E = l0 + 88
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	am = l0 + 112
	an = l0 + 120
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(E))) = cm
	cn = *J(p.Add(a, v(u(l))+16))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(l))+16)) = co
	*I(p.Add(a, u(n))) = bb
	*J(p.Add(a, u(an))) = cl
	*J(p.Add(a, u(am))) = cn
	bL = *D(p.Add(a, u(E)))
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	if base.F64_gt(bL, bM) == 0 {
		goto d
	}
	bd = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(k))) = be
	F = l0 + 56
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ao = l0 + 80
	ap = l0 + 88
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(F))) = cq
	cr = *J(p.Add(a, v(u(k))+16))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, v(u(k))+16)) = cs
	*I(p.Add(a, u(l))) = bd
	*J(p.Add(a, u(ap))) = cp
	*J(p.Add(a, u(ao))) = cr
	bN = *D(p.Add(a, u(F)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bN, bO) == 0 {
		goto d
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = bg
	aq = l0 + 24
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + 48
	as = l0 + 56
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cu
	cv = *J(p.Add(a, v(u(l0))+16))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cw
	*I(p.Add(a, u(k))) = bf
	*J(p.Add(a, u(as))) = ct
	*J(p.Add(a, u(ar))) = cv
d:
	m.G0 = ak + 80
	q = s
	goto a
k:
	g = l0 + 32
	ac = 64
	h = l0 + ac
	t = l1 + -32
	a1 = m.G0
	ad = a1 - ac
	m.G0 = ad
	Fn39977(m, l0, g, h)
	a = m.M
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(bB, bC) == 0 {
		goto e
	}
	a2 = *I(p.Add(a, u(h)))
	a3 = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(h))) = a3
	A = l0 + 88
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ae = l1 + -8
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(A))) = b6
	b7 = *J(p.Add(a, v(u(h))+16))
	b8 = *J(p.Add(a, v(u(t))+16))
	*J(p.Add(a, v(u(h))+16)) = b8
	*J(p.Add(a, u(ae))) = b5
	*I(p.Add(a, u(t))) = a2
	*J(p.Add(a, v(u(t))+16)) = b7
	bD = *D(p.Add(a, u(A)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(bD, bE) == 0 {
		goto e
	}
	a4 = *I(p.Add(a, u(g)))
	a5 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(g))) = a5
	B = l0 + 56
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	af = l0 + 80
	ag = l0 + 88
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(B))) = ca
	cb = *J(p.Add(a, v(u(g))+16))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, v(u(g))+16)) = cc
	*I(p.Add(a, u(h))) = a4
	*J(p.Add(a, u(ag))) = b9
	*J(p.Add(a, u(af))) = cb
	bF = *D(p.Add(a, u(B)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bF, bG) == 0 {
		goto e
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = a7
	ah = l0 + 24
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 48
	aj = l0 + 56
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(ah))) = ce
	cf = *J(p.Add(a, v(u(l0))+16))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cg
	*I(p.Add(a, u(g))) = a6
	*J(p.Add(a, u(aj))) = cd
	*J(p.Add(a, u(ai))) = cf
e:
	m.G0 = ad + 64
	q = s
	goto a
i:
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bz, bA) == 0 {
		q = s
		goto a
	}
	aZ = *I(p.Add(a, u(l0)))
	Y = l1 + -32
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(l0))) = a0
	Z = l0 + 24
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = l1 + -16
	ab = l1 + -8
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = b2
	b3 = *J(p.Add(a, v(u(l0))+16))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b4
	*I(p.Add(a, u(Y))) = aZ
	*J(p.Add(a, u(ab))) = b1
	*J(p.Add(a, u(aa))) = b3
	q = s
	goto a
b:
	goto f
m:
	x = l0 + 16
	if base.F64_gt(aW, U) != 0 {
		bl = *I(p.Add(a, u(l0)))
		bm = *I(p.Add(a, u(b)))
		*I(p.Add(a, u(l0))) = bm
		ax = l0 + 24
		cF = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l0 + 88
		cG = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cG
		cH = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		cI = *J(p.Add(a, v(u(b))+16))
		*J(p.Add(a, u(x))) = cI
		*J(p.Add(a, u(ay))) = cF
		*I(p.Add(a, u(b))) = bl
		*J(p.Add(a, v(u(b))+16)) = cH
		goto f
	}
	az = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bn
	aA = l0 + 24
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	H = l0 + 56
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(aA))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	cM = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(x))) = cM
	*J(p.Add(a, u(H))) = cJ
	*I(p.Add(a, u(e))) = az
	*J(p.Add(a, v(u(e))+16)) = cL
	bS = *D(p.Add(a, v(u(b))+24))
	bT = *D(p.Add(a, u(H)))
	if base.F64_gt(bS, bT) == 0 {
		goto b
	}
	bo = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bo
	aB = l0 + 48
	aC = l0 + 56
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 88
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cQ = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(aB))) = cQ
	*J(p.Add(a, v(u(b))+16)) = cP
	*J(p.Add(a, u(aD))) = cN
	*I(p.Add(a, u(b))) = az
	goto b
g:
	aK = 32
	K = o
	L = o + aK
	O = N + aK
	Q = aJ
	aF = K
	o = L
	N = O
	P = Q
	goto n
s:
	R = l0 + aH + 96
	goto q
p:
	aH = y + -32
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8)))
	if base.F64_gt(V, bV) != 0 {
		y = aH
		goto o
	}
	goto s
c:
	goto h
r:
	z = l0 + 16
	if base.F64_gt(aX, W) != 0 {
		bv = *I(p.Add(a, u(l0)))
		bw = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(l0))) = bw
		aP = l0 + 24
		c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
		aQ = l1 + -8
		c3 = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
		*J(p.Add(a, u(aP))) = c3
		c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		c5 = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, u(z))) = c5
		*J(p.Add(a, u(aQ))) = c2
		*I(p.Add(a, u(c))) = bv
		*J(p.Add(a, v(u(c))+16)) = c4
		goto h
	}
	aR = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bx
	aS = l0 + 24
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	T = l0 + 56
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(aS))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c9 = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, u(z))) = c9
	*J(p.Add(a, u(T))) = c6
	*I(p.Add(a, u(f))) = aR
	*J(p.Add(a, v(u(f))+16)) = c8
	bZ = *D(p.Add(a, v(u(c))+24))
	b0 = *D(p.Add(a, u(T)))
	if base.F64_gt(bZ, b0) == 0 {
		goto c
	}
	by = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = by
	aT = l0 + 48
	aU = l0 + 56
	da = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l1 + -8
	db = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dd = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(aT))) = dd
	*J(p.Add(a, v(u(c))+16)) = dc
	*J(p.Add(a, u(aV))) = da
	*I(p.Add(a, u(c))) = aR
	goto c
}
func Fn40032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var G, b, H, g, e, k, l, n, o, f, K, c, w, L, q, N i
	var O, P, Q, x, h, y, z, A, r, B, R, S, T, C, U, V i
	var E, s, t i
	var F, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag j
	var ah d
	_, _ = S, U
	G = m.G0
	b = G - 48
	m.G0 = b
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = F
	*J(p.Add(a, v(u(b))+32)) = F
	*I(p.Add(a, v(u(b))+24)) = 10841320
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	Fn37562(m, b+12, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 8
	e = l1
	k = l1 + -24
	l = 2
	n = 1
b:
	o = e + -24
	f = k
d:
	if f != l2 {
		goto e
	}
	C = l
f:
	U = Fn29799(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.G0 = b + 48
	return C
a:
	R = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn29799(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return 0
g:
	q = n & 1
	if q != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, v(u(b))+16))
	Fn40034(m, l0, b+24, o, l8, l9, c, N, O+-24, 1, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, o, c, b+12, q, base.F64_eq(ah, d(0)))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = W
	E = -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = X
	s = 16
	h = *I(p.Add(a, v(u(b))+12))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+s)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = Z
	y = *I(p.Add(a, v(u(b))+16))
	z = y + x
	A = y + E
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+s)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+g)), 0, 8))) = ab
	r = 0
	if q == r {
		e = f
		k = c
		l = r
		n = r
		goto b
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+g)), 0, 8))) = ac
	t = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+t)), 0, 8))) = ad
	ae = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+t)), 0, 8))) = ae
	af = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+g)), 0, 8))) = af
	B = 0
	e = f
	k = c
	l = B
	n = B
	goto b
e:
	Fn29814(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = f + -24
	w = Fn40028(m, o, c, l3, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		C = w
		goto f
	case 1:
		f = c
		goto d
	default:
	}
	goto g
}
func Fn40049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var G, b, H, g, e, k, l, n, o, f, K, c, w, L, q, N i
	var O, P, Q, x, h, y, z, A, r, B, R, S, T, C, U, V i
	var E, s, t i
	var F, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag j
	var ah d
	_, _ = S, U
	G = m.G0
	b = G - 48
	m.G0 = b
	F = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = F
	*J(p.Add(a, v(u(b))+32)) = F
	*I(p.Add(a, v(u(b))+24)) = 10841320
	*I(p.Add(a, v(u(b))+20)) = 0
	*J(p.Add(a, v(u(b))+12)) = 0
	Fn37562(m, b+12, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 8
	e = l1
	k = l1 + -24
	l = 2
	n = 1
b:
	o = e + -24
	f = k
d:
	if f != l2 {
		goto e
	}
	C = l
f:
	U = Fn29799(m, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	m.G0 = b + 48
	return C
a:
	R = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	S = Fn29799(m, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
c:
	return 0
g:
	q = n & 1
	if q != 0 {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, v(u(b))+16))
	Fn40050(m, l0, b+24, o, l8, l9, c, N, O+-24, 1, l3, l4, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
h:
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn40035(m, l0, o, c, b+12, q, base.F64_eq(ah, d(0)))
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = -16
	W = *J(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = W
	E = -8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = X
	s = 16
	h = *I(p.Add(a, v(u(b))+12))
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(h+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+s)), 0, 8))) = Y
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l8+g)), 0, 8))) = Z
	y = *I(p.Add(a, v(u(b))+16))
	z = y + x
	A = y + E
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+s)), 0, 8))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l9+g)), 0, 8))) = ab
	r = 0
	if q == r {
		e = f
		k = c
		l = r
		n = r
		goto b
	}
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+g)), 0, 8))) = ac
	t = 16
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l6+t)), 0, 8))) = ad
	ae = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+t)), 0, 8))) = ae
	af = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l7+g)), 0, 8))) = af
	B = 0
	e = f
	k = c
	l = B
	n = B
	goto b
e:
	Fn29814(m, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = f + -24
	w = Fn40028(m, o, c, l3, b+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	switch w + -1 {
	case 0:
		C = w
		goto f
	case 1:
		f = c
		goto d
	default:
	}
	goto g
}
func Fn40124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, W, c, x, h, o, y, X, z, g, Y, k, Z, aa, ab, A i
	var q, ac, ad, C, r, ae, af, e, E, F, ag, ah, l, G, ai, aj i
	var H, ak, f, K, L, al, am, n, N, an, ao, O i
	var ap, aq, ar, as, P, Q, R, s, t j
	var S, T, at, au, av, aw, ax, ay, az, aA, aB, aC, U, aD, aE, aF d
	var aG, w, aH d
	V = 0
	W = m.G0
	c = W - 80
	m.G0 = c
	x = l2 + 8
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = aq
	ar = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ar
	as = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = as
	*B(p.Add(a, v(u(c))+15)) = b(V)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != o {
		goto e
	}
	P = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = P
	Q = 9218868437227405311
	*J(p.Add(a, v(u(l1))+8)) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = P
	*J(p.Add(a, v(u(l1))+16)) = Q
a:
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	au = *D(p.Add(a, v(u(l1))+8))
	if base.F64_ge(base.F64_sub(at, au), d(6.283185307179586)) == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = 4609753056924675352
	av = Fn29898(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*D(p.Add(a, v(u(c))+64)) = av
	aw = *D(p.Add(a, v(u(l1))+16))
	*D(p.Add(a, v(u(c))+56)) = aw
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	*D(p.Add(a, v(u(c))+48)) = ax
	ab = m.G0
	A = 16
	q = ab - A
	m.G0 = q
	ac = Fn29441(m, c+56, c+64, q+15)
	a = m.M
	m.G0 = q + A
	if ac == 0 {
		goto g
	}
	ay = *D(p.Add(a, v(u(c))+64))
	*D(p.Add(a, v(u(c))+56)) = ay
g:
	ad = m.G0
	C = 16
	r = ad - C
	m.G0 = r
	ae = Fn29441(m, c+48, c+72, r+15)
	a = m.M
	m.G0 = r + C
	if ae != 0 {
		goto h
	}
	az = *D(p.Add(a, v(u(c))+48))
	aA = *D(p.Add(a, v(u(c))+72))
	if base.F64_lt(az, aA) == 0 {
		goto c
	}
	af = m.G0
	e = af - 48
	m.G0 = e
	E = *I(p.Add(a, v(u(l0))+8))
	F = *I(p.Add(a, v(u(l0))+4))
	ag = base.I32_div_s(E-F, i(24))
	if u(ag) < 4 {
		H = 0
		goto i
	}
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = s
	*I(p.Add(a, u(e))) = 10841392
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aB
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 1))) = b(ah)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = s
	l = E + -48
j:
	G = l + 24
	if G == F {
		goto k
	}
	ai = Fn33804(m, c+15, e, G, l, e+24)
	a = m.M
	if ai != 0 {
		l = l + -24
		goto j
	}
k:
	aj = Fn33805(m, e+24)
	a = m.M
	H = base.B2i32(0 < aj)
i:
	m.G0 = e + 48
	if H == 0 {
		goto c
	}
h:
	aC = *D(p.Add(a, v(u(c))+72))
	*D(p.Add(a, v(u(c))+48)) = aC
c:
	U = *D(p.Add(a, v(u(c))+56))
	aD = *D(p.Add(a, v(u(c))+64))
	if base.F64_gt(U, aD) == 0 {
		w = U
		goto d
	}
	ak = m.G0
	f = ak - 48
	m.G0 = f
	K = *I(p.Add(a, v(u(l0))+8))
	L = *I(p.Add(a, v(u(l0))+4))
	al = base.I32_div_s(K-L, i(24))
	if u(al) < 4 {
		O = 0
		goto l
	}
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = t
	*I(p.Add(a, u(f))) = 10841392
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8))) = aE
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f+40)), 0, 1))) = b(am)
	*J(p.Add(a, base.MemoryEA(m, v(u(f+32)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8))) = t
	n = K + -48
m:
	N = n + 24
	if N == L {
		goto n
	}
	an = Fn33804(m, c+15, f, N, n, f+24)
	a = m.M
	if an != 0 {
		n = n + -24
		goto m
	}
n:
	ao = Fn33805(m, f+24)
	a = m.M
	O = base.B2i32(0 < ao)
l:
	m.G0 = f + 48
	if O != 0 {
		goto o
	}
	aF = *D(p.Add(a, v(u(c))+56))
	w = aF
d:
	*D(p.Add(a, v(u(l1))+16)) = w
	aH = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, v(u(l1))+40)) = aH
f:
	m.G0 = c + 80
	return
e:
	y = h + 24
	if y == o {
		X = m.G0
		z = 32
		g = X - z
		m.G0 = g
		R = 9221120237041090560
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8))) = R
		*J(p.Add(a, v(u(g))+16)) = R
		*I(p.Add(a, v(u(g))+8)) = 10841392
		Fn32869(m, h, g+8)
		a = m.M
		S = *D(p.Add(a, v(u(g))+24))
		*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8))) = S
		T = *D(p.Add(a, v(u(g))+16))
		*D(p.Add(a, v(u(l1))+32)) = T
		*D(p.Add(a, v(u(l1))+16)) = S
		*D(p.Add(a, v(u(l1))+8)) = T
		m.G0 = g + z
		goto a
	}
	Fn32868(m, c+32, h, y, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	k = h + 48
p:
	if k == o {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = k
	*I(p.Add(a, v(u(c))+72)) = k + -24
	Fn32871(m, l1, c+72, c+16)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		k = k + 24
		goto p
	}
b:
	return
o:
	aG = *D(p.Add(a, v(u(c))+64))
	w = aG
	goto d
}
func Fn40233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, X, s, aZ, Y, a0, Z, aa, ab, g, ac, h, t, a1, ad, a2 i
	var a3, A, ae, a4, a5, B, af, ag, a6, a7, ah, ai, aj, k, l, n i
	var w, a8, ak, a9, ba, C, al, bb, bc, E, am, an, bd, be, F, ao i
	var ap, bf, bg, aq, ar, as, e, b, bh, bi, G, at, bj, bk, au, av i
	var aw, x, bl, bm, ax, ay, az, bn, aA, H, bo, aB, aC, aD, aE, aF i
	var K, o, L, N, O, P, Q, bp, y, r, bq, aG, aH, R, aI, aJ i
	var aK, f, c, br, bs, S, aL, bt, bu, aM, aN, aO, z, bv, bw, aP i
	var aQ, aR, bx, aS, T, by, aT, aU, aV, q i
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO d
	var aW, U, bP, bQ, bR, bS, bT, V, bU, bV, aX, W, bW, bX, bY, bZ d
	var b0 d
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg j
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw j
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM j
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 j
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd j
	aY = m.G0
	X = aY - 32
	m.G0 = X
	s = 1
	switch (l1 - l0) >> 5 {
	case 0, 1:
		q = s
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	e = l0 + 32
	b = l0 + 64
	aW = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	U = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(U, bP) != 0 {
		goto m
	}
	if base.F64_gt(aW, U) == 0 {
		goto b
	}
	bh = *I(p.Add(a, u(e)))
	bi = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bi
	G = l0 + 56
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	at = l0 + 88
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8)))
	*J(p.Add(a, u(G))) = cy
	cz = *J(p.Add(a, v(u(e))+16))
	cA = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(e))+16)) = cA
	*J(p.Add(a, u(at))) = cx
	*I(p.Add(a, u(b))) = bh
	*J(p.Add(a, v(u(b))+16)) = cz
	bQ = *D(p.Add(a, u(G)))
	bR = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bQ, bR) == 0 {
		goto b
	}
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bk
	au = l0 + 24
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
	av = l0 + 48
	aw = l0 + 56
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
	*J(p.Add(a, u(au))) = cC
	cD = *J(p.Add(a, v(u(l0))+16))
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cE
	*I(p.Add(a, u(e))) = bj
	*J(p.Add(a, u(aw))) = cB
	*J(p.Add(a, u(av))) = cD
f:
	aE = 0
	K = b
	L = l0 + 96
	O = aE
	Q = aE
	aF = K
	o = L
	N = O
	P = Q
n:
	if o == l1 {
		q = 1
		goto a
	}
	V = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 24, 8)))
	if base.F64_gt(V, bU) == 0 {
		aJ = P
		goto g
	}
	cR = *J(p.Add(a, v(u(o))+16))
	bp = *I(p.Add(a, u(o)))
	y = N
o:
	r = l0 + y
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(r+64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+96)), 0, 4))) = bq
	aG = r + 80
	cS = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+112)), 0, 8))) = cS
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(r+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+120)), 0, 8))) = cT
	if y != -64 {
		goto p
	}
	R = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bp
	*J(p.Add(a, u(aG))) = cR
	*D(p.Add(a, base.MemoryEA(m, v(u(R)), 24, 8))) = V
	aI = P + 1
	if aI != 8 {
		aJ = aI
		goto g
	}
	q = base.B2i32(o+32 == l1)
a:
	m.G0 = X + 32
	return q
j:
	f = l0 + 32
	c = l1 + -32
	aX = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	W = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(W, bW) != 0 {
		goto r
	}
	if base.F64_gt(aX, W) == 0 {
		goto c
	}
	br = *I(p.Add(a, u(f)))
	bs = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = bs
	S = l0 + 56
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	aL = l1 + -8
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 8)))
	*J(p.Add(a, u(S))) = cV
	cW = *J(p.Add(a, v(u(f))+16))
	cX = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(f))+16)) = cX
	*J(p.Add(a, u(aL))) = cU
	*I(p.Add(a, u(c))) = br
	*J(p.Add(a, v(u(c))+16)) = cW
	bX = *D(p.Add(a, u(S)))
	bY = *D(p.Add(a, v(u(l0))+24))
	if base.F64_gt(bX, bY) == 0 {
		goto c
	}
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bu
	aM = l0 + 24
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 8)))
	aN = l0 + 48
	aO = l0 + 56
	cZ = *J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8)))
	*J(p.Add(a, u(aM))) = cZ
	c0 = *J(p.Add(a, v(u(l0))+16))
	c1 = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = c1
	*I(p.Add(a, u(f))) = bt
	*J(p.Add(a, u(aO))) = cY
	*J(p.Add(a, u(aN))) = c0
h:
	q = s
	goto a
l:
	k = l0 + 32
	l = l0 + 64
	n = l0 + 96
	w = l1 + -32
	a8 = m.G0
	ak = a8 - 80
	m.G0 = ak
	Fn40229(m, l0, k, l, n)
	a = m.M
	bH = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	bI = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 8)))
	if base.F64_gt(bH, bI) == 0 {
		goto d
	}
	a9 = *I(p.Add(a, u(n)))
	ba = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(n))) = ba
	C = l0 + 120
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	al = l1 + -8
	ci = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
	*J(p.Add(a, u(C))) = ci
	cj = *J(p.Add(a, v(u(n))+16))
	ck = *J(p.Add(a, v(u(w))+16))
	*J(p.Add(a, v(u(n))+16)) = ck
	*J(p.Add(a, u(al))) = ch
	*I(p.Add(a, u(w))) = a9
	*J(p.Add(a, v(u(w))+16)) = cj
	bJ = *D(p.Add(a, u(C)))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	if base.F64_gt(bJ, bK) == 0 {
		goto d
	}
	bb = *I(p.Add(a, u(l)))
	bc = *I(p.Add(a, u(n)))
	*I(p.Add(a, u(l))) = bc
	E = l0 + 88
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	am = l0 + 112
	an = l0 + 120
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8)))
	*J(p.Add(a, u(E))) = cm
	cn = *J(p.Add(a, v(u(l))+16))
	co = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, v(u(l))+16)) = co
	*I(p.Add(a, u(n))) = bb
	*J(p.Add(a, u(an))) = cl
	*J(p.Add(a, u(am))) = cn
	bL = *D(p.Add(a, u(E)))
	bM = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 24, 8)))
	if base.F64_gt(bL, bM) == 0 {
		goto d
	}
	bd = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(k))) = be
	F = l0 + 56
	cp = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	ao = l0 + 80
	ap = l0 + 88
	cq = *J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
	*J(p.Add(a, u(F))) = cq
	cr = *J(p.Add(a, v(u(k))+16))
	cs = *J(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	*J(p.Add(a, v(u(k))+16)) = cs
	*I(p.Add(a, u(l))) = bd
	*J(p.Add(a, u(ap))) = cp
	*J(p.Add(a, u(ao))) = cr
	bN = *D(p.Add(a, u(F)))
	bO = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bN, bO) == 0 {
		goto d
	}
	bf = *I(p.Add(a, u(l0)))
	bg = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(l0))) = bg
	aq = l0 + 24
	ct = *J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8)))
	ar = l0 + 48
	as = l0 + 56
	cu = *J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
	*J(p.Add(a, u(aq))) = cu
	cv = *J(p.Add(a, v(u(l0))+16))
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cw
	*I(p.Add(a, u(k))) = bf
	*J(p.Add(a, u(as))) = ct
	*J(p.Add(a, u(ar))) = cv
d:
	m.G0 = ak + 80
	q = s
	goto a
k:
	g = l0 + 32
	ac = 64
	h = l0 + ac
	t = l1 + -32
	a1 = m.G0
	ad = a1 - ac
	m.G0 = ad
	Fn40232(m, l0, g, h)
	a = m.M
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 24, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 8)))
	if base.F64_gt(bB, bC) == 0 {
		goto e
	}
	a2 = *I(p.Add(a, u(h)))
	a3 = *I(p.Add(a, u(t)))
	*I(p.Add(a, u(h))) = a3
	A = l0 + 88
	b5 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	ae = l1 + -8
	b6 = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	*J(p.Add(a, u(A))) = b6
	b7 = *J(p.Add(a, v(u(h))+16))
	b8 = *J(p.Add(a, v(u(t))+16))
	*J(p.Add(a, v(u(h))+16)) = b8
	*J(p.Add(a, u(ae))) = b5
	*I(p.Add(a, u(t))) = a2
	*J(p.Add(a, v(u(t))+16)) = b7
	bD = *D(p.Add(a, u(A)))
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 8)))
	if base.F64_gt(bD, bE) == 0 {
		goto e
	}
	a4 = *I(p.Add(a, u(g)))
	a5 = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(g))) = a5
	B = l0 + 56
	b9 = *J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8)))
	af = l0 + 80
	ag = l0 + 88
	ca = *J(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
	*J(p.Add(a, u(B))) = ca
	cb = *J(p.Add(a, v(u(g))+16))
	cc = *J(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
	*J(p.Add(a, v(u(g))+16)) = cc
	*I(p.Add(a, u(h))) = a4
	*J(p.Add(a, u(ag))) = b9
	*J(p.Add(a, u(af))) = cb
	bF = *D(p.Add(a, u(B)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bF, bG) == 0 {
		goto e
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(l0))) = a7
	ah = l0 + 24
	cd = *J(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 8)))
	ai = l0 + 48
	aj = l0 + 56
	ce = *J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
	*J(p.Add(a, u(ah))) = ce
	cf = *J(p.Add(a, v(u(l0))+16))
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = cg
	*I(p.Add(a, u(g))) = a6
	*J(p.Add(a, u(aj))) = cd
	*J(p.Add(a, u(ai))) = cf
e:
	m.G0 = ad + 64
	q = s
	goto a
i:
	bz = *D(p.Add(a, base.MemoryEA(m, v(u(l1+-8)), 0, 8)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if base.F64_gt(bz, bA) == 0 {
		q = s
		goto a
	}
	aZ = *I(p.Add(a, u(l0)))
	Y = l1 + -32
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(l0))) = a0
	Z = l0 + 24
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
	aa = l1 + -16
	ab = l1 + -8
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, u(Z))) = b2
	b3 = *J(p.Add(a, v(u(l0))+16))
	b4 = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b4
	*I(p.Add(a, u(Y))) = aZ
	*J(p.Add(a, u(ab))) = b1
	*J(p.Add(a, u(aa))) = b3
	q = s
	goto a
b:
	goto f
m:
	x = l0 + 16
	if base.F64_gt(aW, U) != 0 {
		bl = *I(p.Add(a, u(l0)))
		bm = *I(p.Add(a, u(b)))
		*I(p.Add(a, u(l0))) = bm
		ax = l0 + 24
		cF = *J(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 8)))
		ay = l0 + 88
		cG = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
		*J(p.Add(a, u(ax))) = cG
		cH = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
		cI = *J(p.Add(a, v(u(b))+16))
		*J(p.Add(a, u(x))) = cI
		*J(p.Add(a, u(ay))) = cF
		*I(p.Add(a, u(b))) = bl
		*J(p.Add(a, v(u(b))+16)) = cH
		goto f
	}
	az = *I(p.Add(a, u(l0)))
	bn = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(l0))) = bn
	aA = l0 + 24
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
	H = l0 + 56
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(a, u(aA))) = cK
	cL = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	cM = *J(p.Add(a, v(u(e))+16))
	*J(p.Add(a, u(x))) = cM
	*J(p.Add(a, u(H))) = cJ
	*I(p.Add(a, u(e))) = az
	*J(p.Add(a, v(u(e))+16)) = cL
	bS = *D(p.Add(a, v(u(b))+24))
	bT = *D(p.Add(a, u(H)))
	if base.F64_gt(bS, bT) == 0 {
		goto b
	}
	bo = *I(p.Add(a, u(b)))
	*I(p.Add(a, u(e))) = bo
	aB = l0 + 48
	aC = l0 + 56
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 8)))
	aD = l0 + 88
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, u(aC))) = cO
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
	cQ = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(aB))) = cQ
	*J(p.Add(a, v(u(b))+16)) = cP
	*J(p.Add(a, u(aD))) = cN
	*I(p.Add(a, u(b))) = az
	goto b
g:
	aK = 32
	K = o
	L = o + aK
	O = N + aK
	Q = aJ
	aF = K
	o = L
	N = O
	P = Q
	goto n
s:
	R = l0 + aH + 96
	goto q
p:
	aH = y + -32
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8)))
	if base.F64_gt(V, bV) != 0 {
		y = aH
		goto o
	}
	goto s
c:
	goto h
r:
	z = l0 + 16
	if base.F64_gt(aX, W) != 0 {
		bv = *I(p.Add(a, u(l0)))
		bw = *I(p.Add(a, u(c)))
		*I(p.Add(a, u(l0))) = bw
		aP = l0 + 24
		c2 = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8)))
		aQ = l1 + -8
		c3 = *J(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 8)))
		*J(p.Add(a, u(aP))) = c3
		c4 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
		c5 = *J(p.Add(a, v(u(c))+16))
		*J(p.Add(a, u(z))) = c5
		*J(p.Add(a, u(aQ))) = c2
		*I(p.Add(a, u(c))) = bv
		*J(p.Add(a, v(u(c))+16)) = c4
		goto h
	}
	aR = *I(p.Add(a, u(l0)))
	bx = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(l0))) = bx
	aS = l0 + 24
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 8)))
	T = l0 + 56
	c7 = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, u(aS))) = c7
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	c9 = *J(p.Add(a, v(u(f))+16))
	*J(p.Add(a, u(z))) = c9
	*J(p.Add(a, u(T))) = c6
	*I(p.Add(a, u(f))) = aR
	*J(p.Add(a, v(u(f))+16)) = c8
	bZ = *D(p.Add(a, v(u(c))+24))
	b0 = *D(p.Add(a, u(T)))
	if base.F64_gt(bZ, b0) == 0 {
		goto c
	}
	by = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(f))) = by
	aT = l0 + 48
	aU = l0 + 56
	da = *J(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 8)))
	aV = l1 + -8
	db = *J(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 8)))
	*J(p.Add(a, u(aU))) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(aT)), 0, 8)))
	dd = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, u(aT))) = dd
	*J(p.Add(a, v(u(c))+16)) = dc
	*J(p.Add(a, u(aV))) = da
	*I(p.Add(a, u(c))) = aR
	goto c
}
func Fn40292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, x, k, y, g, z, A, C, E, F, G, H, K, L i
	var N, O, P, Q, R, S, h, T, U, V, W, X, Y, Z, aa, ab i
	var ac, l, ad, ae, e i
	var n, af, ag, o, q, ah d
	var ai, aj, r, f, s j
	_, _, _ = W, Y, ac
	t = m.G0
	c = t - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 4)))
	k = m.T0[x].(func(*base.Module, i) i)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(k)
	g = 0
	if k != 0 {
		e = g
		goto c
	}
	z = *I(p.Add(a, u(l1)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C == 2 {
		goto d
	}
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 12, 4)))
	H = m.T0[G].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 5 {
		goto d
	}
	L = 1
	*B(p.Add(a, u(l3))) = b(L)
	e = g
c:
	m.G0 = c + 16
	return e
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 10890184
	ac = Fn40294(m, c+12)
	a = m.M
	r = *J(p.Add(a, u(l2)))
	f = r & 9223372036854775807
	l = base.B2i32(r < 0)
	s = 9218868437227405312
	if base.B2i32(v(f+-1) < 4503599627370495)&l|base.B2i32(f == s)|base.B2i32(s < f)|base.B2i32(v(f+-4503599627370496) < 9214364837600034816)&l == 0 {
		e = g
		goto c
	}
	*I(p.Add(a, v(u(c))+4)) = 329835
	*I(p.Add(a, u(c))) = 331616
	Fn52178(m, 1690, 0, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	e = 1
	goto c
a:
	X = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto g
	}
	m.ExcPending = 1
	goto b
d:
	if l0 != 0 {
		goto h
	}
	n = d(0)
	o = n
	q = n
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 10890184
	h = Fn9012(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8))) = q
	*D(p.Add(a, u(h))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = h
	ah = Fn40282(m, c+8, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	goto f
h:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 116, 4)))
	af = m.T0[O].(func(*base.Module, i) d)(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, u(l0)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 120, 4)))
	ag = m.T0[R].(func(*base.Module, i) d)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = af
	q = ag
	goto i
j:
	V = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4))) = 10890184
	W = Fn40294(m, c+12)
	a = m.M
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto a
g:
	m.G0 = c
	Y = Fn9042(m, i(aj))
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn25233(m, 329835)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	e = 1
	goto c
e:
	return 0
}
func Fn41828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, o, Z, aa, ab, ac, ad, ae, af, l, s, ag, k, n, y i
	var ah, ai, aj, ak, al, am, an, ao, ap i
	var z, f, A, C, aq, ar, as, at, au, q, g, h, c, t, e, E d
	var F, av, aw, G, H, w, x, K, ax, r, L, N, O, P, Q, R d
	var ay, az, S, T, aA, aB, U, V d
	var aC, W, X j
	_, _ = ac, ad
	Y = m.G0
	b = Y - 48
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	if base.F64_gt(base.F64_abs(z), d(10)) != 0 {
		goto f
	}
	A = base.F64_add(base.F64_abs(f), d(-1.5707963267948966))
	if base.F64_gt(A, d(1e-12)) == 0 {
		goto g
	}
f:
	o = Fn41819(m, b+24, -14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 360777252936
	*I(p.Add(a, v(u(b))+12)) = 584694
	*I(p.Add(a, v(u(b))+8)) = 245934
	Fn41820(m, o, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_le(base.F64_abs(A), d(1e-12)) == 0 {
		goto i
	}
	if base.F64_lt(f, d(0)) != 0 {
		goto j
	}
	C = d(1.5707963267948966)
k:
	K = C
l:
	*D(p.Add(a, v(u(b))+40)) = K
m:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	r = base.F64_sub(z, ax)
	*D(p.Add(a, v(u(b))+24)) = r
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 233, 1))))
	if ah != 0 {
		goto n
	}
	if base.F64_le(base.F64_abs(r), d(3.141592653589793)) != 0 {
		N = r
		goto o
	}
	L = base.F64_add(r, d(3.141592653589793))
	N = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(L, d(6.283185307179586))), d(-6.283185307179586)), L), d(-3.141592653589793))
o:
	*D(p.Add(a, v(u(b))+24)) = N
n:
	X = 0
	*J(p.Add(a, v(u(b))+8)) = X
	*J(p.Add(a, u(b))) = X
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	m.T0[aj].(func(*base.Module, i, i, i, i, i, i))(m, l0, l1, b+24, b+40, b+8, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+88))
	P = *D(p.Add(a, u(b)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	if al != 0 {
		goto p
	}
	Q = *D(p.Add(a, v(u(l1))+112))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	R = *D(p.Add(a, u(l1)))
	an = *I(p.Add(a, v(u(l1))+260))
	ay = *D(p.Add(a, v(u(b))+8))
	az = *D(p.Add(a, v(u(l1))+80))
	U = base.F64_mul(base.F64_mul(Q, base.F64_convert_i32_s(am)), base.F64_add(base.F64_mul(R, P), O))
	V = base.F64_mul(base.F64_mul(Q, base.F64_convert_i32_s(an)), base.F64_add(base.F64_mul(R, ay), az))
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8))) = U
	*D(p.Add(a, v(u(l3))+8)) = V
	m.G0 = b + 48
	return
b:
	return
h:
	ab = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	ac = Fn8971(m, o+8)
	a = m.M
	ad = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
i:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 234, 1))))
	if ae != 1 {
		goto m
	}
	aq = *D(p.Add(a, v(u(l1))+40))
	af = m.G0
	l = af - 16
	m.G0 = l
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto r
	}
	if u(s) < 1044381696 {
		q = f
		goto c
	}
	ar = Fn11988(m, f, d(0), 0)
	a = m.M
	q = ar
c:
	m.G0 = l + 16
	g = base.F64_mul(aq, q)
	W = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(j(v(W)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto s
	}
	if base.F64_ne(g, g) != 0 {
		w = g
		goto d
	}
	x = base.F64_copysign(d(1.5707963267948966), g)
e:
	K = x
	goto l
j:
	C = d(-1.5707963267948966)
	goto k
r:
	if !(u(s) < 2146435072) {
		q = base.F64_sub(f, f)
		goto c
	}
	ag = Fn11984(m, f, l)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	au = Fn11988(m, as, at, ag&1)
	a = m.M
	q = au
	goto c
d:
	x = w
	goto e
s:
	if 1071382527 < u(k) {
		goto t
	}
	if 1044381696 <= u(k) {
		c = g
		n = -1
		goto a
	}
	w = g
	goto d
a:
	t = base.F64_mul(c, c)
	e = base.F64_mul(t, t)
	E = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	F = base.F64_mul(t, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto u
	}
	x = base.F64_sub(c, base.F64_mul(c, base.F64_add(E, F)))
	goto e
t:
	h = base.F64_abs(g)
	if 1072889855 < u(k) {
		goto v
	}
	if 1072037887 < u(k) {
		goto w
	}
	c = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	n = 0
	goto a
v:
	if 1073971199 < u(k) {
		goto x
	}
	c = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	n = 2
	goto a
w:
	c = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	n = 1
	goto a
x:
	c = base.F64_div(d(-1), h)
	n = 3
	goto a
u:
	y = n << 3
	av = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 9826080, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 9826112, 8)))
	G = base.F64_sub(av, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(E, F)), aw), c))
	if W < 0 {
		goto y
	}
	H = G
z:
	w = H
	goto d
y:
	H = base.F64_neg(G)
	goto z
p:
	S = *D(p.Add(a, v(u(l1))+112))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	T = *D(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	aA = *D(p.Add(a, v(u(b))+8))
	aB = *D(p.Add(a, v(u(l1))+80))
	U = base.F64_mul(base.F64_mul(S, base.F64_convert_i32_s(ap)), base.F64_add(base.F64_mul(T, aA), aB))
	V = base.F64_mul(base.F64_mul(S, base.F64_convert_i32_s(ao)), base.F64_add(base.F64_mul(T, P), O))
	goto q
}
func Fn41848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b, o, Z, aa, ab, ac, ad, ae, af, l, s, ag, k, n, y i
	var ah, ai, aj, ak, al, am, an, ao, ap i
	var z, f, A, C, aq, ar, as, at, au, q, g, h, c, t, e, E d
	var F, av, aw, G, H, w, x, K, ax, r, L, N, O, P, Q, R d
	var ay, az, S, T, aA, aB, U, V d
	var aC, W, X j
	_, _ = ac, ad
	Y = m.G0
	b = Y - 48
	m.G0 = b
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = f
	if base.F64_gt(base.F64_abs(z), d(10)) != 0 {
		goto f
	}
	A = base.F64_add(base.F64_abs(f), d(-1.5707963267948966))
	if base.F64_gt(A, d(1e-12)) == 0 {
		goto g
	}
f:
	o = Fn41819(m, b+24, -14)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*J(p.Add(a, v(u(b))+16)) = 360777252936
	*I(p.Add(a, v(u(b))+12)) = 585016
	*I(p.Add(a, v(u(b))+8)) = 245934
	Fn41820(m, o, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.F64_le(base.F64_abs(A), d(1e-12)) == 0 {
		goto i
	}
	if base.F64_lt(f, d(0)) != 0 {
		goto j
	}
	C = d(1.5707963267948966)
k:
	K = C
l:
	*D(p.Add(a, v(u(b))+40)) = K
m:
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	r = base.F64_sub(z, ax)
	*D(p.Add(a, v(u(b))+24)) = r
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 233, 1))))
	if ah != 0 {
		goto n
	}
	if base.F64_le(base.F64_abs(r), d(3.141592653589793)) != 0 {
		N = r
		goto o
	}
	L = base.F64_add(r, d(3.141592653589793))
	N = base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(L, d(6.283185307179586))), d(-6.283185307179586)), L), d(-3.141592653589793))
o:
	*D(p.Add(a, v(u(b))+24)) = N
n:
	X = 0
	*J(p.Add(a, v(u(b))+8)) = X
	*J(p.Add(a, u(b))) = X
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 8, 4)))
	m.T0[aj].(func(*base.Module, i, i, i, i, i, i))(m, l0, l1, b+24, b+40, b+8, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	O = *D(p.Add(a, v(u(l1))+88))
	P = *D(p.Add(a, u(b)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 4)))
	if al != 0 {
		goto p
	}
	Q = *D(p.Add(a, v(u(l1))+112))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	R = *D(p.Add(a, u(l1)))
	an = *I(p.Add(a, v(u(l1))+260))
	ay = *D(p.Add(a, v(u(b))+8))
	az = *D(p.Add(a, v(u(l1))+80))
	U = base.F64_mul(base.F64_mul(Q, base.F64_convert_i32_s(am)), base.F64_add(base.F64_mul(R, P), O))
	V = base.F64_mul(base.F64_mul(Q, base.F64_convert_i32_s(an)), base.F64_add(base.F64_mul(R, ay), az))
q:
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8))) = U
	*D(p.Add(a, v(u(l3))+8)) = V
	m.G0 = b + 48
	return
b:
	return
h:
	ab = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 10891920
	ac = Fn8971(m, o+8)
	a = m.M
	ad = Fn8959(m, o)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
i:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 234, 1))))
	if ae != 1 {
		goto m
	}
	aq = *D(p.Add(a, v(u(l1))+40))
	af = m.G0
	l = af - 16
	m.G0 = l
	s = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(s) {
		goto r
	}
	if u(s) < 1044381696 {
		q = f
		goto c
	}
	ar = Fn11988(m, f, d(0), 0)
	a = m.M
	q = ar
c:
	m.G0 = l + 16
	g = base.F64_mul(aq, q)
	W = base.I64_reinterpret_f64(g)
	k = base.I32_wrap_i64(j(v(W)>>32)) & 2147483647
	if u(k) < 1141899264 {
		goto s
	}
	if base.F64_ne(g, g) != 0 {
		w = g
		goto d
	}
	x = base.F64_copysign(d(1.5707963267948966), g)
e:
	K = x
	goto l
j:
	C = d(-1.5707963267948966)
	goto k
r:
	if !(u(s) < 2146435072) {
		q = base.F64_sub(f, f)
		goto c
	}
	ag = Fn11984(m, f, l)
	a = m.M
	as = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	au = Fn11988(m, as, at, ag&1)
	a = m.M
	q = au
	goto c
d:
	x = w
	goto e
s:
	if 1071382527 < u(k) {
		goto t
	}
	if 1044381696 <= u(k) {
		c = g
		n = -1
		goto a
	}
	w = g
	goto d
a:
	t = base.F64_mul(c, c)
	e = base.F64_mul(t, t)
	E = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	F = base.F64_mul(t, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(k) {
		goto u
	}
	x = base.F64_sub(c, base.F64_mul(c, base.F64_add(E, F)))
	goto e
t:
	h = base.F64_abs(g)
	if 1072889855 < u(k) {
		goto v
	}
	if 1072037887 < u(k) {
		goto w
	}
	c = base.F64_div(base.F64_add(base.F64_add(h, h), d(-1)), base.F64_add(h, d(2)))
	n = 0
	goto a
v:
	if 1073971199 < u(k) {
		goto x
	}
	c = base.F64_div(base.F64_add(h, d(-1.5)), base.F64_add(base.F64_mul(h, d(1.5)), d(1)))
	n = 2
	goto a
w:
	c = base.F64_div(base.F64_add(h, d(-1)), base.F64_add(h, d(1)))
	n = 1
	goto a
x:
	c = base.F64_div(d(-1), h)
	n = 3
	goto a
u:
	y = n << 3
	av = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 9826080, 8)))
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 9826112, 8)))
	G = base.F64_sub(av, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(E, F)), aw), c))
	if W < 0 {
		goto y
	}
	H = G
z:
	w = H
	goto d
y:
	H = base.F64_neg(G)
	goto z
p:
	S = *D(p.Add(a, v(u(l1))+112))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 260, 4)))
	T = *D(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 264, 4)))
	aA = *D(p.Add(a, v(u(b))+8))
	aB = *D(p.Add(a, v(u(l1))+80))
	U = base.F64_mul(base.F64_mul(S, base.F64_convert_i32_s(ap)), base.F64_add(base.F64_mul(T, aA), aB))
	V = base.F64_mul(base.F64_mul(S, base.F64_convert_i32_s(ao)), base.F64_add(base.F64_mul(T, P), O))
	goto q
}
func Fn42085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, h, y, aa i
	var ab, k, z, ac, l, ad, n, A, ae, af, ag i
	var b, ah, q, r, ai, aj, ak, al, c, am, s, t, an, ao, ap, aq d
	var e, ar, as, C, at, au, av, aw, ax, E, F, G, I, w, x, f d
	var ay, az, aA, aB, g, H, aC, K, L, aD, aE, aF, aG, o, aH d
	_ = af
	N = base.AtomicLoad32_8u(m, i(0), i(18372736))
	if N&1 != 0 {
		goto e
	}
	O = Fn8947(m, 18372736)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372728, 8))) = 4595172819793696085
	Fn8949(m, 18372736)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	R = base.AtomicLoad32_8u(m, i(0), i(18372752))
	if R&1 != 0 {
		goto f
	}
	S = Fn8947(m, 18372752)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372744, 8))) = 4575957461383581969
	Fn8949(m, 18372752)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	V = base.AtomicLoad32_8u(m, i(0), i(18372768))
	if V&1 != 0 {
		goto g
	}
	W = Fn8947(m, 18372768)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18372760, 8))) = 4586165620538955093
	Fn8949(m, 18372768)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
g:
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Z = m.G0
	h = Z - 16
	m.G0 = h
	y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(y) {
		goto h
	}
	if u(y) < 1045430272 {
		c = b
		goto b
	}
	ah = Fn11985(m, b, d(0), 0)
	a = m.M
	c = ah
b:
	m.G0 = h + 16
	ab = m.G0
	k = ab - 16
	m.G0 = k
	z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(z) {
		goto i
	}
	if u(z) < 1044816030 {
		e = d(1)
		goto c
	}
	am = Fn11982(m, b, d(0))
	a = m.M
	e = am
c:
	m.G0 = k + 16
	l = l0 + 8
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	as = *D(p.Add(a, u(l3)))
	C = base.F64_mul(c, c)
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 8)))
	au = *D(p.Add(a, v(u(l))+24))
	av = *D(p.Add(a, v(u(l))+16))
	aw = *D(p.Add(a, v(u(l))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(base.F64_mul(ar, as), base.F64_mul(base.F64_mul(c, e), base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, at), au)), av)), aw)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	E = base.F64_mul(e, ax)
	F = d(1)
	G = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	I = base.F64_div(F, base.F64_sub(F, base.F64_mul(c, base.F64_mul(c, G))))
	w = base.F64_sqrt(I)
	x = base.F64_mul(E, E)
	f = *D(p.Add(a, u(l3)))
	ad = m.G0
	n = ad - 16
	m.G0 = n
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto j
	}
	if u(A) < 1044381696 {
		g = f
		goto d
	}
	ay = Fn11988(m, f, d(0), 0)
	a = m.M
	g = ay
d:
	m.G0 = n + 16
	H = base.F64_mul(g, g)
	af = 0
	aC = *D(p.Add(a, base.MemoryEA(m, 0, 18372728, 8)))
	K = base.F64_mul(e, base.F64_div(base.F64_mul(e, G), base.F64_sub(d(1), G)))
	L = d(8)
	aD = *D(p.Add(a, base.MemoryEA(m, 0, 18372744, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(E, w), base.F64_sub(F, base.F64_mul(base.F64_mul(x, H), base.F64_sub(aC, base.F64_mul(base.F64_mul(base.F64_add(base.F64_mul(K, L), base.F64_sub(L, H)), x), aD)))))
	aE = *D(p.Add(a, u(l5)))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aG = *D(p.Add(a, base.MemoryEA(m, 0, 18372760, 8)))
	o = base.F64_sub(aE, base.F64_sub(aF, base.F64_mul(base.F64_mul(base.F64_mul(g, w), x), base.F64_add(base.F64_mul(base.F64_mul(x, base.F64_add(base.F64_mul(K, d(6)), base.F64_sub(d(5), H))), aG), d(0.5)))))
	*D(p.Add(a, u(l5))) = o
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))))
	if ag != 1 {
		goto k
	}
	aH = *D(p.Add(a, v(u(l1))+24))
	*D(p.Add(a, u(l5))) = base.F64_add(o, base.F64_div(base.F64_mul(o, base.F64_mul(o, o)), base.F64_mul(w, base.F64_mul(base.F64_mul(w, base.F64_mul(I, base.F64_sub(d(1), aH))), d(-6)))))
k:
	return
a:
	return
h:
	if !(u(y) < 2146435072) {
		c = base.F64_sub(b, b)
		goto b
	}
	aa = Fn11984(m, b, h)
	a = m.M
	q = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	r = *D(p.Add(a, u(h)))
	switch aa & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ai = Fn11985(m, r, q, 1)
	a = m.M
	c = ai
	goto b
n:
	al = Fn11982(m, r, q)
	a = m.M
	c = base.F64_neg(al)
	goto b
m:
	ak = Fn11985(m, r, q, 1)
	a = m.M
	c = base.F64_neg(ak)
	goto b
l:
	aj = Fn11982(m, r, q)
	a = m.M
	c = aj
	goto b
i:
	if !(u(z) < 2146435072) {
		e = base.F64_sub(b, b)
		goto c
	}
	ac = Fn11984(m, b, k)
	a = m.M
	s = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	t = *D(p.Add(a, u(k)))
	switch ac & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	an = Fn11982(m, t, s)
	a = m.M
	e = an
	goto c
q:
	aq = Fn11985(m, t, s, 1)
	a = m.M
	e = aq
	goto c
p:
	ap = Fn11982(m, t, s)
	a = m.M
	e = base.F64_neg(ap)
	goto c
o:
	ao = Fn11985(m, t, s, 1)
	a = m.M
	e = base.F64_neg(ao)
	goto c
j:
	if !(u(A) < 2146435072) {
		g = base.F64_sub(f, f)
		goto d
	}
	ae = Fn11984(m, f, n)
	a = m.M
	az = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	aB = Fn11988(m, az, aA, ae&1)
	a = m.M
	g = aB
	goto d
}
func Fn43715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var G, c, H, q, d, K, L, r, N, O, P, Q, R, T, U, f i
	var V, g, e, W, h, X, s, y, t, l, Y, z, A, C, n, D i
	var E, w, Z, aa, x, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, av, F, aw, ax, ay, az, aA i
	var o, aB, aC j
	_, _, _, _, _, _, _, _ = P, T, X, ah, aj, ao, ar, ax
	G = m.G0
	c = G - 128
	m.G0 = c
	Fn43713(m, c+112, l0, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	q = c + 116
	d = Fn43714(m, c+100, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 8))) = o
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(c))+32)) = r
	*I(p.Add(a, v(u(c))+4)) = r
	*J(p.Add(a, v(u(c))+44)) = o
	N = *I(p.Add(a, base.MemoryEA(m, 0, 18380688, 4)))
	*I(p.Add(a, v(u(c))+40)) = N
	*J(p.Add(a, v(u(c))+92)) = o
	*J(p.Add(a, v(u(c))+80)) = o
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	*I(p.Add(a, v(u(c))+36)) = O
	if L == -1 {
		goto e
	}
	P = Fn7950(m, l4, 92876, 137)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	F = 1
f:
	Fn43557(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = Fn44910(m, c+4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	Fn43557(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	Fn43557(m, q)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		m.G0 = c + 128
		return F
	}
b:
	return 0
d:
	au = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn43557(m, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto b
a:
	aq = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = Fn44910(m, c+4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	Fn43557(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto d
e:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if R == 0 {
		goto g
	}
	f = d
h:
	V = *I(p.Add(a, v(u(d))+4))
	if f == V {
		goto i
	}
	g = c + 4
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4))) = e
	*B(p.Add(a, v(u(g))+84)) = b(e)
	W = *I(p.Add(a, v(u(g))+48))
	h = *I(p.Add(a, v(u(g))+40))
	X = base.B2i32(h < e)
	if h < e {
		goto j
	}
	s = h
k:
	if s < 1 {
		goto l
	}
	y = c + 48
	t = c + 80
	l = 1
m:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if h < e {
		goto n
	}
	z = y
o:
	A = z + l<<2 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if C == 0 {
		E = t
		goto p
	}
	n = t
q:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if D != 0 {
		n = D + 16
		goto q
	}
	*I(p.Add(a, u(n))) = C
	*I(p.Add(a, u(A))) = 0
	E = n
p:
	if l != s {
		t = E
		l = l + 1
		goto m
	}
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 19, 1))))
	if aa < 0 {
		goto r
	}
	x = w + 8
s:
	ab = 0
	ac = *I(p.Add(a, v(u(c))+36))
	ad = i(*B(p.Add(a, k[9])))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	af = Fn43716(m, x, ab, c+4, l3, ac, ad, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	switch af {
	case 0, 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
w:
	an = *I(p.Add(a, u(f)))
	f = an
	goto h
g:
	T = Fn7950(m, l4, 92719, 156)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
i:
	Fn43717(m, c, c+4, l2, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
x:
	ao = Fn9465(m, l1, x)
	a = m.M
	F = 0
	goto f
j:
	s = W
	goto k
n:
	z = Y
	goto o
r:
	x = Z
	goto s
t:
	al = Fn44930(m, c+4, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto x
	}
	goto w
u:
	aj = Fn7950(m, l4, 92455, 131)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
v:
	ah = Fn7950(m, l4, 92587, 131)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn43768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, b, x, y, z, k, A, C, D, E, c, F, l, G, H, n i
	var o, K, f, q, L, N, O, P, r, Q, d, R, s, S, T, U i
	var V, W, X, Y, Z, aa, ab, ac, g, ad, t, ae, e, af, h i
	var ag, ah, ai j
	_ = N
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	y = *I(p.Add(a, v(u(l1))+340))
	Fn43769(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 0
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1672, 8)))
	k = Fn43765(m, l1, l3, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = Fn43765(m, l1, l4, ag)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn43766(m, b+16, l1, k+C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(b))+20))
	if c != 0 {
		goto g
	}
	h = 128
c:
	m.G0 = b + 32
	return h
b:
	return 0
g:
	F = *I(p.Add(a, v(u(l1))+340))
	l = Fn45040(m, l1, F, c, l3, 1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, v(u(l1))+344))
	n = c + k
	ah = *J(p.Add(a, v(u(l0))+1672))
	o = Fn45040(m, l1, H, n, l4, 2, ah)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1800, 4)))
	q = 2147483647
	*I(p.Add(a, v(u(b))+12)) = q
	if f == 0 {
		r = q
		goto h
	}
	*I(p.Add(a, v(u(b))+8)) = 2147483647
	*J(p.Add(a, u(b))) = 0
	L = *I(p.Add(a, v(u(l1))+56))
	N = Fn26181(m, l3, l4, L, f, b+12, b+8, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(b))+12))
	r = P
h:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	d = Fn43770(m, l0, l1, Q, o+l, l2, l5, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	e = 128
d:
	af = i(*B(p.Add(a, v(u(b))+16)))
	if af != 1 {
		h = e
		goto c
	}
	Fn9058(m, c)
	a = m.M
	h = e
	goto c
e:
	*I(p.Add(a, v(u(l1))+344)) = x
	*I(p.Add(a, v(u(l1))+340)) = y
	ad = *I(p.Add(a, v(u(l1))+280))
	t = i(u(ad+31)>>3) & 536870908
	if t == 0 {
		e = g
		goto d
	}
	ae = *I(p.Add(a, v(u(l1))+276))
	base.MemoryFill(m, ae, i(0), t)
	e = g
	goto d
f:
	g = base.B2i32(Z != 0)
	goto e
a:
	ab = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if ac != 1 {
		goto j
	}
	Fn9058(m, c)
	a = m.M
j:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if f == 0 {
		goto k
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(s+-12)), 0, 4)))
	T = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+S)), 160, 4))) = T
k:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 92, 4)))
	V = m.T0[U].(func(*base.Module, i, i, i) i)(m, d, c, l)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		g = 1
		goto e
	}
	X = *I(p.Add(a, u(d)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 92, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, d, n, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn43790(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b3, H, K, b, aD, aE, aF, aG, z, aH, T, b4, U, b5, aI, aJ i
	var b6, c, aK, V, b7, l, e, b8, f, aL, b9, ca, aM, cb, cc, aN i
	var cd, ce, aO, cf, cg, aP, ch, ci, aQ, cj, ck, aR, aS, cl, cm, W i
	var aT, L, X, aU, Y, cn, co, aV, aW, aX, aY, aZ, cp, cq, cr, cs i
	var a0, a1, ct, cu, cv, cw, cx, cy, a2, cz, q, Z, aa, ab, ac, ad i
	var cA, cB, ae, a3, af, ag, A, N, O, ah, a4, P, Q, a5, a6, a7 i
	var a8, a9, ba, r, cC, bb, C, D, cD, cE, bc, cF, cG, bd, cH, cI i
	var be, cJ, cK, bf, cL, s, t, bg, bh, bi, bj, bk, E, F, cM, ai i
	var cN, aj, cO, ak, cP, al, cQ, am, bl, bm, w, bn, bo, bp, bq, br i
	var cR, an, bs, cS, bt, bu, cT, ao, bv, cU, bw, bx, cV, ap, by, cW i
	var bz, bA, cX, aq, bB, cY, bC, bD, cZ, bE, ar, c0, bF, bG, as, R i
	var at, d, bH, au, c1, n, g, c2, h, bI, c3, c4, bJ, c5, c6, bK i
	var c7, c8, bL, c9, da, bM, db, dc, bN, dd, de, bO, bP, df, dg, bQ i
	var bR, av, bS, aw, ax, ay, bT, az, dh, di, bU, bV, bW, aA, bX, aB i
	var dj, bY, dk, dl, dm, dn, do, dp, dq, x, S i
	var G, dr, aC, bZ, ds, b0, b1, o, y, b2 j
	b3 = m.G0
	H = b3 - 16
	m.G0 = H
	if l2 == 0 {
		goto d
	}
	K = l0 + 24
	b = l1
	G = l2
f:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if aD != 0 {
		goto g
	}
	aE = *I(p.Add(a, v(u(l0))+48))
	aF = 19 - aE
	aG = base.I32_wrap_i64(G)
	if u(aF) < u(aG) {
		goto h
	}
	z = aG
i:
	if z == 0 {
		goto j
	}
	base.MemoryCopy(m, K+aE, b, z)
j:
	dr = *J(p.Add(a, v(u(l0))+48))
	aC = base.I64_extend_i32_u(z)
	bZ = dr + aC
	*J(p.Add(a, v(u(l0))+48)) = bZ
	aH = b + z
	if bZ != 19 {
		x = aH
		y = aC
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+33))
	*I(p.Add(a, v(u(l0))+56)) = T
	b4 = *I(p.Add(a, v(u(l0))+20))
	U = T + b4
	*I(p.Add(a, v(u(l0))+20)) = U
	b5 = i(*B(p.Add(a, v(u(l0))+8)))
	if b5 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+37)) = U
	b0 = 19
l:
	aZ = *I(p.Add(a, v(u(l0))+4))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 0, 4)))
	cr = m.T0[cq].(func(*base.Module, i, i, j) i)(m, aZ, K, b0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if cr == 0 {
		goto m
	}
	S = 1
c:
	m.G0 = H + 16
	return S
d:
	S = 0
	goto c
a:
	b2 = G - y
	if b2 != 0 {
		b = x
		G = b2
		goto f
	}
	goto d
m:
	dp = *I(p.Add(a, v(u(l0))+48))
	*J(p.Add(a, v(u(l0))+48)) = 0
	dq = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = dq - dp
	x = aH
	y = aC
	goto a
g:
	a0 = 1
	a1 = *I(p.Add(a, v(u(l0))+4))
	b1 = base.I64_extend_i32_u(aD)
	if v(G) < v(b1) {
		goto n
	}
	o = b1
o:
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 0, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, j) i)(m, a1, b, o)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		S = a0
		goto c
	}
	cx = i(*B(p.Add(a, v(u(l0))+8)))
	if cx != 0 {
		goto p
	}
	cy = *I(p.Add(a, v(u(l0))+56))
	a2 = base.I32_wrap_i64(o)
	*I(p.Add(a, v(u(l0))+56)) = cy - a2
	x = b + a2
	y = o
	goto a
h:
	z = aF
	goto i
k:
	aI = 4
	aJ = U + aI
	*I(p.Add(a, v(u(l0))+37)) = aJ
	*I(p.Add(a, v(u(l0))+20)) = aJ
	*I(p.Add(a, v(u(l0))+33)) = T + aI
	b6 = *I(p.Add(a, v(u(l0))+16))
	if K != 0 {
		goto q
	}
	aY = 0
r:
	*I(p.Add(a, v(u(l0))+16)) = aY
	ds = *J(p.Add(a, v(u(l0))+48))
	b0 = ds
	goto l
q:
	c = K
	aK = 19
	V = b6 ^ -1
s:
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	l = 255
	e = 2
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u((b7^V)&l<<(uint(e)%32))), 14736624, 4)))
	f = 8
	aL = b8 ^ i(u(V)>>(uint(f)%32))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 1))))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u((b9^aL)&l<<(uint(e)%32))), 14736624, 4)))
	aM = i(u(aL)>>(uint(f)%32)) ^ ca
	cb = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u((cb^aM)&l<<(uint(e)%32))), 14736624, 4)))
	aN = i(u(aM)>>(uint(f)%32)) ^ cc
	cd = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+3)), 0, 1))))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u((cd^aN)&l<<(uint(e)%32))), 14736624, 4)))
	aO = i(u(aN)>>(uint(f)%32)) ^ ce
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u((cf^aO)&l<<(uint(e)%32))), 14736624, 4)))
	aP = i(u(aO)>>(uint(f)%32)) ^ cg
	ch = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+5)), 0, 1))))
	ci = *I(p.Add(a, base.MemoryEA(m, v(u((ch^aP)&l<<(uint(e)%32))), 14736624, 4)))
	aQ = i(u(aP)>>(uint(f)%32)) ^ ci
	cj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+6)), 0, 1))))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u((cj^aQ)&l<<(uint(e)%32))), 14736624, 4)))
	aR = i(u(aQ)>>(uint(f)%32)) ^ ck
	aS = 7
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+aS)), 0, 1))))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u((cl^aR)&l<<(uint(e)%32))), 14736624, 4)))
	W = i(u(aR)>>(uint(f)%32)) ^ cm
	aT = c + f
	L = aK + -8
	if u(aS) < u(L) {
		c = aT
		aK = L
		V = W
		goto s
	}
	if L == 0 {
		aX = W
		goto t
	}
	X = aT
	aU = L
	Y = W
u:
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	co = *I(p.Add(a, base.MemoryEA(m, v(u((cn^Y)&255<<2)), 14736624, 4)))
	aV = co ^ i(u(Y)>>8)
	aW = aU + -1
	if aW != 0 {
		X = X + 1
		aU = aW
		Y = aV
		goto u
	}
	aX = aV
t:
	aY = aX ^ -1
	goto r
b:
	return 0
n:
	o = G
	goto o
p:
	cz = *I(p.Add(a, v(u(l0))+16))
	q = base.I32_wrap_i64(o)
	if b != 0 {
		goto v
	}
	aA = 0
w:
	*I(p.Add(a, v(u(l0))+16)) = aA
	bX = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, v(u(l0))+56)) = bX - q
	aB = b + q
	dj = i(*B(p.Add(a, v(u(l0))+8)))
	if dj != 1 {
		x = aB
		y = o
		goto a
	}
	if bX != q {
		x = aB
		y = o
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 12, 4))) = aA
	bY = *I(p.Add(a, v(u(l0))+4))
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	dl = *I(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 4)))
	dm = m.T0[dl].(func(*base.Module, i, i, j) i)(m, bY, H+12, 4)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	if dm != 0 {
		S = a0
		goto c
	}
	do = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+16)) = do
	x = aB
	y = o
	goto a
v:
	Z = cz ^ -1
	if u(q) < 23 {
		as = b
		R = q
		at = Z
		goto x
	}
	if b&3 != 0 {
		goto y
	}
	A = b
	N = Z
	O = q
e:
	ah = base.I32_div_u_s(O, i(20))
	a4 = ah + -1
	if a4 != 0 {
		goto z
	}
	P = 0
	w = A
	bn = N
	bo = P
	bp = P
	bq = P
	br = P
A:
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	an = cR ^ bn
	bs = 4
B:
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(an&255<<2)), 14736624, 4)))
	bt = cS ^ i(u(an)>>8)
	bu = bs + -1
	if bu != 0 {
		an = bt
		bs = bu
		goto B
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	ao = bp ^ cT ^ bt
	bv = 4
C:
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(ao&255<<2)), 14736624, 4)))
	bw = cU ^ i(u(ao)>>8)
	bx = bv + -1
	if bx != 0 {
		ao = bw
		bv = bx
		goto C
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	ap = bo ^ cV ^ bw
	by = 4
D:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(ap&255<<2)), 14736624, 4)))
	bz = cW ^ i(u(ap)>>8)
	bA = by + -1
	if bA != 0 {
		ap = bz
		by = bA
		goto D
	}
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	aq = bq ^ cX ^ bz
	bB = 4
E:
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aq&255<<2)), 14736624, 4)))
	bC = cY ^ i(u(aq)>>8)
	bD = bB + -1
	if bD != 0 {
		aq = bC
		bB = bD
		goto E
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bE = 4
	ar = br ^ cZ ^ bC
F:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(ar&255<<2)), 14736624, 4)))
	bF = c0 ^ i(u(ar)>>8)
	bG = bE + -1
	if bG != 0 {
		bE = bG
		ar = bF
		goto F
	}
	as = w + 20
	R = ah*-20 + O
	at = bF
x:
	if u(R) < 8 {
		bS = as
		aw = R
		ax = at
		goto G
	}
	d = as
	bH = R
	au = at
H:
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	n = 255
	g = 2
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u((c1^au)&n<<(uint(g)%32))), 14736624, 4)))
	h = 8
	bI = c2 ^ i(u(au)>>(uint(h)%32))
	c3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u((c3^bI)&n<<(uint(g)%32))), 14736624, 4)))
	bJ = i(u(bI)>>(uint(h)%32)) ^ c4
	c5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))))
	c6 = *I(p.Add(a, base.MemoryEA(m, v(u((c5^bJ)&n<<(uint(g)%32))), 14736624, 4)))
	bK = i(u(bJ)>>(uint(h)%32)) ^ c6
	c7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	c8 = *I(p.Add(a, base.MemoryEA(m, v(u((c7^bK)&n<<(uint(g)%32))), 14736624, 4)))
	bL = i(u(bK)>>(uint(h)%32)) ^ c8
	c9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))))
	da = *I(p.Add(a, base.MemoryEA(m, v(u((c9^bL)&n<<(uint(g)%32))), 14736624, 4)))
	bM = i(u(bL)>>(uint(h)%32)) ^ da
	db = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))))
	dc = *I(p.Add(a, base.MemoryEA(m, v(u((db^bM)&n<<(uint(g)%32))), 14736624, 4)))
	bN = i(u(bM)>>(uint(h)%32)) ^ dc
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6)), 0, 1))))
	de = *I(p.Add(a, base.MemoryEA(m, v(u((dd^bN)&n<<(uint(g)%32))), 14736624, 4)))
	bO = i(u(bN)>>(uint(h)%32)) ^ de
	bP = 7
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+bP)), 0, 1))))
	dg = *I(p.Add(a, base.MemoryEA(m, v(u((df^bO)&n<<(uint(g)%32))), 14736624, 4)))
	bQ = i(u(bO)>>(uint(h)%32)) ^ dg
	bR = d + h
	av = bH + -8
	if u(bP) < u(av) {
		d = bR
		bH = av
		au = bQ
		goto H
	}
	bS = bR
	aw = av
	ax = bQ
G:
	if aw == 0 {
		bW = ax
		goto I
	}
	ay = bS
	bT = aw
	az = ax
J:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))))
	di = *I(p.Add(a, base.MemoryEA(m, v(u((dh^az)&255<<2)), 14736624, 4)))
	bU = di ^ i(u(az)>>8)
	bV = bT + -1
	if bV != 0 {
		ay = ay + 1
		bT = bV
		az = bU
		goto J
	}
	bW = bU
I:
	aA = bW ^ -1
	goto w
y:
	aa = b + 1
	ab = b
	ac = q
	ad = Z
K:
	cA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 1))))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u((cA^ad)&255<<2)), 14736624, 4)))
	ae = cB ^ i(u(ad)>>8)
	a3 = 1
	af = ab + a3
	ag = ac + -1
	if ac == a3 {
		A = af
		N = ae
		O = ag
		goto e
	}
	if aa&3 != 0 {
		aa = aa + 1
		ab = af
		ac = ag
		ad = ae
		goto K
	}
	A = af
	N = ae
	O = ag
	goto e
z:
	Q = 0
	a5 = N
	a6 = Q
	a7 = a4
	a8 = Q
	a9 = Q
	ba = Q
	r = A
L:
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	bb = cC ^ ba
	C = 255
	D = 2
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(bb&C<<(uint(D)%32))), 14737648, 4)))
	cE = *I(p.Add(a, v(u(r))+12))
	bc = cE ^ a9
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(bc&C<<(uint(D)%32))), 14737648, 4)))
	cG = *I(p.Add(a, v(u(r))+8))
	bd = cG ^ a6
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(bd&C<<(uint(D)%32))), 14737648, 4)))
	cI = *I(p.Add(a, v(u(r))+4))
	be = cI ^ a8
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(be&C<<(uint(D)%32))), 14737648, 4)))
	cK = *I(p.Add(a, u(r)))
	bf = cK ^ a5
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bf&C<<(uint(D)%32))), 14737648, 4)))
	s = 0
	t = 8
	bg = cL
	bh = cH
	bi = cJ
	bj = cF
	bk = cD
M:
	E = 255
	F = 2
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(bb)>>(uint(t)%32))&E<<(uint(F)%32)+i(k[10]))), 0, 4)))
	ai = cM ^ bk
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(bc)>>(uint(t)%32))&E<<(uint(F)%32)+i(k[10]))), 0, 4)))
	aj = cN ^ bj
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(bd)>>(uint(t)%32))&E<<(uint(F)%32)+i(k[10]))), 0, 4)))
	ak = cO ^ bh
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(be)>>(uint(t)%32))&E<<(uint(F)%32)+i(k[10]))), 0, 4)))
	al = cP ^ bi
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(u(bf)>>(uint(t)%32))&E<<(uint(F)%32)+i(k[10]))), 0, 4)))
	am = cQ ^ bg
	bl = s + 1024
	if bl != 3072 {
		s = bl
		t = t + 8
		bg = am
		bh = ak
		bi = al
		bj = aj
		bk = ai
		goto M
	}
	bm = a7 + -1
	if bm != 0 {
		a5 = am
		a6 = ak
		a7 = bm
		a8 = al
		a9 = aj
		ba = ai
		r = r + 20
		goto L
	}
	w = A + ah*20 + -20
	bn = am
	bo = ak
	bp = al
	bq = aj
	br = ai
	goto A
}
func Fn44074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, q, G, H, K, L, N, r, O, P, Q, R, S, T, U i
	var e, V, W, X, s, Y, d, Z, f, aa, h, t, ab, ac, ad, w i
	var x, l, ae, y, g, z, af, ag, ah, ai, aj, ak, al, n, A, am i
	var C, o, D, an, ao, ap, aq, E i
	var ar, as j
	_, _, _ = ac, ah, aj
	F = m.G0
	c = F - 608
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1180, 4)))
	if G != 0 {
		goto b
	}
	H = *I(p.Add(a, v(u(l0))+216))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 1))))
	if K&32 != 0 {
		goto b
	}
	ar = *J(p.Add(a, v(u(l0))+96))
	if ar == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 5844, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+32)), 0, 4)))
	if N == 0 {
		goto b
	}
	r = 0
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	m.T0[P].(func(*base.Module, i, i, i, i, i))(m, l1, 3, r, 1201433, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, v(u(l0))+240))
	Fn45648(m, l1, R, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = *I(p.Add(a, v(u(l0))+192))
	U = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	if T == U {
		goto c
	}
	e = *I(p.Add(a, v(u(l0))+240))
	as = *J(p.Add(a, v(u(l0))+96))
	if as == 0 {
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1952, 1))))
	if V != 0 {
		goto d
	}
	W = Fn23926(m, e)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = 0
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 18385200, 4)))
	d = Fn52201(m, Y, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	f = s
f:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[11]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16+f)), 0, 1))) = b(aa)
	h = f + 1
	if h != 9 {
		f = h
		goto f
	}
	t = c + 16 + h
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(ab)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 17711136
	ac = Fn9424(m, t, 1409181, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if w == 0 {
		goto g
	}
	x = w
	l = 0
h:
	ae = *I(p.Add(a, u(d)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(ae+l<<3)), 0, 4)))
	g = 0
i:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+16+g)), 0, 1))))
	if z == 0 {
		goto j
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(y+g)), 0, 1))))
	if af == z {
		g = g + 1
		goto i
	}
	n = x
k:
	A = l + 1
	if u(A) < u(n) {
		x = n
		l = A
		goto h
	}
g:
	Fn52200(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	if W == 0 {
		goto c
	}
	E = 1
l:
	m.G0 = c + 608
	return E
a:
	return 0
c:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 44, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = ap
	goto l
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	if C == 0 {
		goto c
	}
	o = C
m:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 44, 4))) = e
	D = *I(p.Add(a, v(u(o))+8))
	if D != 0 {
		o = D
		goto m
	}
	goto c
j:
	ag = *I(p.Add(a, k[12]))
	ah = Fn52070(m, c+96, y, ag, 9359917, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn52175(m, c+96, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *I(p.Add(a, v(u(d))+4))
	n = al
	goto k
}
func Fn45534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, d, K, L, N, O, e, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai i
	var aj, ak, al, am, an j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<2)), 0, 4)))
	q = *I(p.Add(a, u(l0)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if r < 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = s
	aj = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aj
c:
	y = Fn45981(m, q, o, c+32, 15060140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, v(u(c))+32))
	H = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	if y == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, u(l1)))
	e = N + O*12
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if P < 0 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = Q
	al = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = al
h:
	Fn45987(m, c+20, K, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	an = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = an
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ad
	f = 0
	*B(p.Add(a, v(u(c))+31)) = b(f)
	*B(p.Add(a, v(u(c))+20)) = b(f)
	ae = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, v(u(c))+8))
	ag = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, af, ag&2147483647)
	a = m.M
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ai)
f:
	m.G0 = c + 48
	return
b:
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, t, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
d:
	A = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto l
	}
	D = *I(p.Add(a, v(u(c))+32))
	E = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, D, E&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
g:
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
i:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, v(u(c))+8))
	Z = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn45535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, k, l, n, o, q, r, s, t, w, x, y, z, A i
	var C, D, E, F, G, H, d, K, L, N, O, e, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai i
	var aj, ak, al, am, an j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l+n<<2)), 0, 4)))
	q = *I(p.Add(a, u(l0)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if r < 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = s
	aj = *J(p.Add(a, u(l2)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = aj
c:
	y = Fn45981(m, q, o, c+32, 15060140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	F = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < F {
		goto e
	}
	G = *I(p.Add(a, v(u(c))+32))
	H = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, G, H&2147483647)
	a = m.M
e:
	if y == 0 {
		goto f
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	K = *I(p.Add(a, u(l0)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	O = *I(p.Add(a, u(l1)))
	e = N + O*12
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if P < 0 {
		goto g
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = Q
	al = *J(p.Add(a, u(e)))
	*J(p.Add(a, v(u(c))+8)) = al
h:
	Fn45987(m, c+20, K, c+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aa {
		goto j
	}
	ab = *I(p.Add(a, u(d)))
	ac = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
j:
	an = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, u(d))) = an
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4))) = ad
	f = 0
	*B(p.Add(a, v(u(c))+31)) = b(f)
	*B(p.Add(a, v(u(c))+20)) = b(f)
	ae = i(*S(p.Add(a, v(u(c))+19)))
	if -1 < ae {
		goto k
	}
	af = *I(p.Add(a, v(u(c))+8))
	ag = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, af, ag&2147483647)
	a = m.M
k:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ai = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(ai)
f:
	m.G0 = c + 48
	return
b:
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, v(u(l2))+4))
	Fn7948(m, c+32, t, w)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto c
	}
a:
	return
d:
	A = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < C {
		goto l
	}
	D = *I(p.Add(a, v(u(c))+32))
	E = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, D, E&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto a
g:
	R = *I(p.Add(a, u(e)))
	T = *I(p.Add(a, v(u(e))+4))
	Fn7948(m, c+8, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
i:
	W = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, v(u(c))+8))
	Z = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
}
func Fn46033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, d, L, N, q, x, c, O, P, Q, R, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, n, ag, ah, ai, aj, ak, al, am, an i
	var ao, ap, f, r, aq, y, o, z, A, h, C, ar, l, e, as, at i
	var D, au, av, aw, ax, E, ay, az, aA, aB, aC, F, s, G, t, w i
	var aD, aE, H, aF, J, g i
	var aG j
	_, _, _, _, _, _ = ao, au, aw, ay, aC, aF
	K = m.G0
	d = K - 32
	m.G0 = d
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if L == 0 {
		goto i
	}
	base.MemoryCopy(m, l2, i(1142542), i(50))
c:
	g = 1
a:
	m.G0 = d + 32
	return g
i:
	N = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(N+384)), 0, 4)))
	if q == 0 {
		base.MemoryCopy(m, l2, i(1185512), i(90))
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4260, 4)))
	c = Fn9646(m, d+20, 9359917)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 825, 1))))
	if P&128 != 0 {
		goto j
	}
	Fn15659(m, d+18, x, 859448, 23)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto k
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 18, 1))))
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < ab {
		goto l
	}
	ac = *I(p.Add(a, u(c)))
	ad = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
l:
	if aa&1 != 0 {
		goto d
	}
	base.MemoryCopy(m, l2, i(275474), i(108))
	*I(p.Add(a, u(d))) = 859439
	Fn52178(m, 1227, 0, d)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto c
	}
b:
	return 0
d:
	af = *I(p.Add(a, v(u(q))+64))
	if af == 0 {
		goto m
	}
	base.MemoryCopy(m, l2, i(1162721), i(73))
	goto c
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < X {
		goto d
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
	goto d
k:
	R = i(m.ExcTag)
	aG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < T {
		goto n
	}
	V = *I(p.Add(a, u(c)))
	W = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, V, W&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(aG)
		m.ExcPending = 1
	}
	goto b
m:
	n = 1
	ag = Fn46041(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if ag != 0 {
		g = n
		goto a
	}
	ai = Fn46042(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		g = n
		goto a
	}
	ak = Fn23811(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 0 {
		base.MemoryCopy(m, l2, i(1252712), i(70))
		g = n
		goto a
	}
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 18381864, 4)))
	ao = Fn9558(m, an+4)
	a = m.M
	ap = Fn27665(m, 18381844, am)
	a = m.M
	f = ap
h:
	r = 18382896
	aq = 0
	y = *I(p.Add(a, k[13]))
	if y == aq {
		l = r
		goto e
	}
	o = y
	z = 18381848
o:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if A < 0 {
		goto p
	}
	h = o
q:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(A)>>29)&4)), 0, 4)))
	if C != 0 {
		o = C
		z = h
		goto o
	}
	if h == 18381848 {
		l = r
		goto e
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if 0 < ar {
		l = r
		goto e
	}
	l = h + 24
e:
	if f == l {
		goto f
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	if e == 0 {
		goto g
	}
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1710, 1))))
	if as == 0 {
		goto g
	}
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 9677, 1))))
	if at != 1 {
		goto g
	}
	D = e + 1168
	au = Fn9546(m, D)
	a = m.M
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(1500), 4)))))
	aw = Fn9550(m, D)
	a = m.M
	if av != 0 {
		goto f
	}
	ax = *I(p.Add(a, v(u(e))+v(k[14])))
	E = 1168
	ay = Fn9546(m, ax+E)
	a = m.M
	az = *I(p.Add(a, v(u(e))+v(k[14])))
	aA = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, az, i(1500), 4)))))
	aB = *I(p.Add(a, v(u(e))+v(k[14])))
	aC = Fn9550(m, aB+E)
	a = m.M
	if aA != 0 {
		goto f
	}
g:
	F = *I(p.Add(a, v(u(f))+4))
	if F == 0 {
		goto r
	}
	s = F
s:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if G != 0 {
		s = G
		goto s
	}
	f = s
	goto h
t:
	J = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(J)
	g = J
	goto a
u:
	if base.B2i32(f != l) == 0 {
		goto t
	}
	base.MemoryCopy(m, l2, i(1252910), i(122))
	g = n
	goto a
v:
	aE = 0
	H = *I(p.Add(a, k[15]))
	*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))) = b(aE)
	aF = Fn9562(m, H+4)
	a = m.M
	goto u
p:
	h = z
	goto q
f:
	goto v
r:
	t = f
w:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if base.B2i32(t == aD) == 0 {
		t = w
		goto w
	}
	f = w
	goto h
}
func Fn46040(m *base.Module) int32 {
	a := m.M
	var N, O, e, z, P, A, Q, R, S, b, T, U, h, C, f, V i
	var D, c, E, l, W, X, Y, F, d, Z, n, o, aa, ab, q, G i
	var g, H, r, K, s, ac, t, w, ad, x, y, ae, af, ag, ah, ai i
	var aj, ak, L i
	var al j
	_, _, _ = ae, ah, aj
	N = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	if z == N {
		goto b
	}
	P = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18385264, 4)))
	if A == P {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4)))
	R = m.T0[Q].(func(*base.Module, i) i)(m, A)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto b
	}
	L = 0
g:
	m.G0 = e + 16
	return L
b:
	b = Fn9626(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = 0
	C = Fn64572(m, U, 65536, h, h)
	a = m.M
	if C == h {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 1
h:
	f = 0
	V = *I(p.Add(a, u(b)))
	D = Fn64572(m, V, 2, f, f)
	a = m.M
	if D == f {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 13663
i:
	c = f
j:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[16]))), 0, 1))))
	if E == 47 {
		goto d
	}
	if E == 92 {
		goto d
	}
	c = c + -1
	goto j
a:
	return 0
d:
	l = 0
	if c != -14 {
		d = l
		goto c
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[17]))), 0, 1))))
	if W != 112 {
		d = l
		goto c
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 1))))
	if X != 108 {
		d = l
		goto c
	}
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[19]))), 0, 1))))
	if Y == 95 {
		goto k
	}
	F = 0
l:
	d = F
c:
	if d == 0 {
		goto e
	}
	Z = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, Z, 512, n, n)
	a = m.M
	if o == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = d
	aa = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = aa
e:
	ab = *I(p.Add(a, u(b)))
	q = 0
	G = Fn64572(m, ab, 128, q, q)
	a = m.M
	if G == q {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 64
m:
	g = 36
n:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[20]))), 0, 1))))
	if H == 47 {
		goto f
	}
	if H == 92 {
		goto f
	}
	r = -1
	K = g + r
	if K != r {
		g = K
		goto n
	}
	s = r
o:
	ac = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, ac, 64, t, t)
	a = m.M
	if w == t {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 35 - s
	*I(p.Add(a, u(w))) = s + 512203
p:
	ad = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, ad, 256, x, x)
	a = m.M
	if y == x {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 6
	*I(p.Add(a, u(y))) = 85265
q:
	ae = Fn9627(m, b, 13663, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto r
	}
	aj = Fn9629(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = 1
	goto g
k:
	F = 305676
	goto l
r:
	ag = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ah = Fn9629(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto a
f:
	s = g
	goto o
}
func Fn46279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, c, x, y, d, z, A, B, C, D, E, F, e, G, H i
	var J, K, L, N, O, f, g, P, Q, h, R, S, T, U, V, W i
	var X, j, Y, Z, aa, ab, ac, ad, ae, k, l, af, ag, n, ah, ai i
	var aj, ak, al, am, an, o, ao, ap, aq, ar, as, at, au, q, r, av i
	var aw, s, ax, ay, az, aA, aB, aC, aD, t, aE, aF, aG, aH, aI, aJ i
	var aK i
	Fn46278(m, l0, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	d = m.T0[y].(func(*base.Module, i) i)(m, c+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 176, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	e = m.T0[F].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 176, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u(K) <= u(C) {
		goto b
	}
	N = *I(p.Add(a, u(l3)))
	O = *I(p.Add(a, u(l4)))
	*I(p.Add(a, u(l3))) = O
	*I(p.Add(a, u(l4))) = N
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = *I(p.Add(a, u(l3)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 20, 4)))
	h = m.T0[Q].(func(*base.Module, i) i)(m, g+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 176, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, h)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	j = m.T0[X].(func(*base.Module, i) i)(m, f+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 176, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if u(ab) <= u(U) {
		goto b
	}
	ad = *I(p.Add(a, u(l2)))
	ae = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = ae
	*I(p.Add(a, u(l3))) = ad
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	n = m.T0[ag].(func(*base.Module, i) i)(m, l+4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 176, 4)))
	ak = m.T0[aj].(func(*base.Module, i) i)(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 20, 4)))
	o = m.T0[an].(func(*base.Module, i) i)(m, k+4)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 176, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if u(ar) <= u(ak) {
		goto b
	}
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = au
	*I(p.Add(a, u(l2))) = at
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	r = *I(p.Add(a, u(l1)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	s = m.T0[aw].(func(*base.Module, i) i)(m, r+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 176, 4)))
	aA = m.T0[az].(func(*base.Module, i) i)(m, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 20, 4)))
	t = m.T0[aD].(func(*base.Module, i) i)(m, q+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 176, 4)))
	aH = m.T0[aG].(func(*base.Module, i) i)(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if u(aH) <= u(aA) {
		goto b
	}
	aJ = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aK
	*I(p.Add(a, u(l1))) = aJ
b:
	return
a:
	return
}
func Fn46747(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var F, c, q, G, K, L, N, d, r, e, O, P, Q, s, R, T i
	var o, V, f, W, X, Y, t, Z, aa, w, g, x, y, ab, n, l i
	var z, A, C, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var D, ap, k, aq, ar, as, at, au, E, av, aw, ax i
	var ay, az, aA j
	F = m.G0
	c = F - 448
	m.G0 = c
	if l2 != -1 {
		goto f
	}
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(q)
	*I(p.Add(a, u(l0))) = q
b:
	m.G0 = c + 448
	return
f:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	K = Fn46978(m, G, l2, c+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		k = 0
		goto a
	}
	if K == 0 {
		goto g
	}
	N = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(N)
	*I(p.Add(a, u(l0))) = 0
	goto b
c:
	av = *I(p.Add(a, u(d)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 4)))
	m.T0[aw].(func(*base.Module, i))(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	goto b
h:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(D)
	au = *I(p.Add(a, v(u(c))+24))
	if D != 0 {
		goto i
	}
	E = au
j:
	*I(p.Add(a, u(l0))) = E
	goto c
a:
	aq = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if k == 0 {
		goto k
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 8, 4)))
	m.T0[as].(func(*base.Module, i))(m, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
k:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
d:
	return
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if d == 0 {
		r = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(r)
		*I(p.Add(a, u(l0))) = r
		goto b
	}
	e = Fn11138(m, c+12, 9359917)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		k = d
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+-48)), 0, 4)))
	s = d + Q
	R = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	o = m.T0[T].(func(*base.Module, i) i)(m, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 8))) = 0
	base.MemoryFill(m, c+24, i(0), i(413))
	f = c + 44
	W = 2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if Y < 0 {
		goto l
	}
	t = e
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aa = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if aa < 0 {
		goto n
	}
	w = o
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(W)
	g = 0
p:
	x = f + g
	if g == 192 {
		goto q
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x+7)), 0, 1))) = b(y)
	if y != 0 {
		g = g + 1
		goto p
	}
r:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	n = 0
	l = g + 8
s:
	z = f + l
	if n == 192 {
		goto t
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(A)
	C = 1
	if A != 0 {
		n = n + C
		l = l + C
		goto s
	}
u:
	ad = l + -5
	*H(p.Add(a, u(f))) = h(ad)
	ae = i(*H(p.Add(a, v(u(f))+2)))
	af = l - ae + -8
	*H(p.Add(a, v(u(f))+4)) = h(af)
	*I(p.Add(a, v(u(c))+444)) = 86
	*I(p.Add(a, v(u(c))+440)) = 338345
	*I(p.Add(a, v(u(c))+40)) = 0
	*J(p.Add(a, v(u(c))+24)) = 4294967296
	ay = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	ag = Fn15017(m, l1+776, c+24, ay)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	al = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < al {
		goto v
	}
	am = *I(p.Add(a, u(e)))
	Fn9058(m, am)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	an = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(an)
	*I(p.Add(a, u(l0))) = 0
	goto c
e:
	ai = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aj {
		goto x
	}
	ak = *I(p.Add(a, u(e)))
	Fn9058(m, ak)
	a = m.M
x:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	k = d
	goto a
l:
	t = X
	goto m
n:
	w = Z
	goto o
q:
	ab = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x+7)), 0, 1))) = b(ab)
	goto r
t:
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))) = b(ac)
	goto u
w:
	*I(p.Add(a, v(u(c))+24)) = 0
	ao = *I(p.Add(a, v(u(l1))+1028))
	D = Fn46975(m, ao, l2, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		k = d
		goto a
	}
	goto h
i:
	E = 0
	goto j
}
func Fn53117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, z, A, j, C, D, e, E, k, F, f, l, G, H, n i
	var J, K, L, o, N, O, P, Q, q, R, S, T, U, r, s, V i
	var W, X, t, w, Y, Z, aa, ab, g, h, x, ac, d i
	_ = G
	y = m.G0
	c = y - 4688
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 684, 4))) = 4000
	z = Fn15245(m, l0, 512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	j = 1
	Fn25222(m, l0, j, 1210, 472014, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = j
b:
	m.G0 = c + 4688
	return d
f:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	e = m.T0[D].(func(*base.Module, i, i, i) i)(m, l3, c+688, c+684)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	d = k
	goto b
a:
	return 0
g:
	F = Fn9478(m, e)
	a = m.M
	if 512 < u(F) {
		goto h
	}
	f = e
i:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if l == 92 {
		goto j
	}
	if l != 0 {
		goto c
	}
	G = Fn52236(m, c+160, e, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = c + 160
	J = Fn9478(m, n)
	a = m.M
	K = Fn9211(m, n, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	o = 1
	Fn25222(m, l0, o, 1210, 1118049, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = o
	goto b
h:
	*I(p.Add(a, u(c))) = 512
	x = 1
	Fn25222(m, l0, x, 1210, 143238, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = x
	goto b
k:
	P = Fn9211(m, c+160, 6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto l
	}
	q = 1
	Fn25222(m, l0, q, 1210, 1219365, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	d = q
	goto b
c:
	f = f + 1
	goto i
j:
	O = 47
	*B(p.Add(a, u(f))) = b(O)
	goto c
l:
	S = Fn52202(m, c+160, c+16, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	U = i(*B(p.Add(a, v(u(c))+41)))
	if U&64 != 0 {
		goto d
	}
	r = 0
	s = 1
	Fn25222(m, l0, s, 1210, 1550382, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = s
	h = r
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	d = g
	goto b
d:
	W = Fn27268(m, c+160)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto m
	}
	t = 0
	w = 1
	Fn25222(m, l0, w, 1210, 1218892, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = w
	h = t
	goto e
m:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = Fn52157(m, Z, c+160, J+1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 0
	h = aa
	goto e
}
func Fn54336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, c, k, l, e, r, s, t, N, O, w, n, P, Q, x i
	var d, o, q, R, f, y, T, U, g, z, A, C, V, W, X, Y i
	var Z, h, D, E, F, aa, ab, ac, ad, ae, G, af, H, ag, ah i
	var ai j
	K = 0
	L = m.G0
	c = L - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(K)
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 184, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	r = 24
	s = 65280
	t = 8
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 20, 4)))
	w = *I(p.Add(a, v(u(l0))+88))
	switch w + -33 {
	case 0:
		goto d
	default:
		n = w
	case 4:
		goto e
	}
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e<<(uint(r)%32) | e&s<<(uint(t)%32) | (i(u(e)>>(uint(t)%32))&s | i(u(e)>>(uint(r)%32)))
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, v(u(c))+16)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 331
	*I(p.Add(a, v(u(c))+24)) = 507154
	ai = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = ai
	x = 8
	if P&32768 != 0 {
		goto f
	}
	d = n
g:
	o = 0
	q = Fn53750(m, c+16, k+x, d, o, o, c+8, l1, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 184, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if y != 0 {
		goto h
	}
	T = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	z = 24
	A = 65280
	C = 8
	if U != g<<(uint(z)%32)|g&A<<(uint(C)%32)|(i(u(g)>>(uint(C)%32))&A|i(u(g)>>(uint(z)%32))) {
		goto i
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if -1 < base.I32_extend8_s(V^W) {
		goto b
	}
	Fn58989(m, 1435266, 507154, 340)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = 2
	goto c
e:
	n = 1
	goto c
f:
	d = x
	goto g
a:
	return
j:
	Fn58989(m, 0, 500924, 227)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 56521, 507154, 339)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if u(d+-1) < 2 {
		goto k
	}
	if d != 8 {
		goto j
	}
k:
	ad = *I(p.Add(a, v(u(l0))+16))
	Fn57566(m, l1, ad, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+16)) = q
	G = *I(p.Add(a, v(u(q))+184))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 42, 1))))
	if af < 0 {
		goto l
	}
	H = 101
m:
	*I(p.Add(a, v(u(l0))+8)) = G + H
	m.G0 = c + 32
	return
h:
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 42, 1))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 42, 1))))
	if base.I32_extend8_s(Y^Z) < 0 {
		goto n
	}
	h = *I(p.Add(a, v(u(f))+8))
	D = 24
	E = 65280
	F = 8
	aa = *I(p.Add(a, v(u(l0))+16))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if h<<(uint(D)%32)|h&E<<(uint(F)%32)|(i(u(h)>>(uint(F)%32))&E|i(u(h)>>(uint(D)%32))) == ab {
		goto b
	}
n:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(ac)
	goto b
l:
	H = 99
	goto m
}
func Fn54462(m *base.Module, l0 int32) {
	a := m.M
	var Z, c, aa, ab, t, o, ac, n, w, ad, x, y, z, A, ae, C i
	var q, D, af, E, g, F, ag, ah, G, ai, K, L, aj, ak, al, d i
	var r, k, N, O, am, an, ao, P, Q, ap, aq, ar, s, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC i
	var l, e, aD, f, R, S, T, V, W, X, Y, aE j
	_, _, _, _, _, _ = ag, aj, am, ap, az, aB
	Z = m.G0
	c = Z - 1168
	m.G0 = c
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	t = *I(p.Add(a, v(u(l0))+24))
	o = Fn53429(m, ab, t, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	n = c + 1152
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+1158)), 0, 1))))
	x = i(u(w)>>6) & 15
	if x != 0 {
		goto d
	}
	y = 16384
e:
	z = y & 130560
	A = ad<<16&-131072 | z
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = i(u(w)>>1) & 15
	if C != 0 {
		goto f
	}
	q = A & 16645632
	D = z
g:
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(q)
	af = i(u(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1158)), 0, 1))) = b(af)
	*I(p.Add(a, u(n))) = D | ae&-131072
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1148, 4))) = aa
	*I(p.Add(a, v(u(c))+1144)) = t
	E = c + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = l
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	F = c + 28
	*I(p.Add(a, u(E))) = F
	*J(p.Add(a, v(u(c))+8)) = l
	*I(p.Add(a, v(u(c))+548)) = g
	*J(p.Add(a, v(u(c))+540)) = l
	*I(p.Add(a, v(u(c))+12)) = F
	ag = 20
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
	G = 1
	ai = ah + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(ai))
	K = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = g
	L = c + 572
	*I(p.Add(a, u(K))) = L
	*J(p.Add(a, v(u(c))+552)) = l
	*I(p.Add(a, v(u(c))+1092)) = g
	*J(p.Add(a, v(u(c))+1084)) = l
	*I(p.Add(a, v(u(c))+556)) = L
	aj = 564
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4)))))
	al = ak + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(564), 4))), u(al))
	*I(p.Add(a, v(u(c))+1100)) = g
	*B(p.Add(a, v(u(c))+1098)) = b(g)
	*I(p.Add(a, v(u(c))+1112)) = g
	d = c + 8
	r = 1
	k = 0
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = e
	N = c + 560
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(r)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = e
	O = c + 572
	*I(p.Add(a, v(u(d))+548)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 4))) = k
	*I(p.Add(a, u(N))) = O
	am = 556
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	ao = an + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(ao))
	*J(p.Add(a, u(d))) = e
	P = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8))) = e
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	Q = c + 28
	*I(p.Add(a, v(u(d))+4)) = Q
	*I(p.Add(a, u(P))) = Q
	ap = 12
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	ar = aq + r
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(ar))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = e
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = 1148
	*I(p.Add(a, v(u(c))+1160)) = 507366
	aD = *J(p.Add(a, v(u(c))+1160))
	*J(p.Add(a, u(c))) = aD
	s = 0
	as = Fn53750(m, c+1144, n, 2, s, s, c, c+8, s)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 184, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 56, 8)))
	Fn57561(m, c+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	Fn53430(m, o)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	R = 56
	S = 65280
	T = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	if f<<(uint(R)%64)|f&S<<(uint(T)%64)|(f&V<<(uint(W)%64)|f&X<<(uint(Y)%64))|(j(v(f)>>(uint(Y)%64))&X|j(v(f)>>(uint(W)%64))&V|(j(v(f)>>(uint(T)%64))&S|j(v(f)>>(uint(R)%64)))) != -1 {
		goto h
	}
	Fn54461(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
h:
	aB = Fn53157(m, c+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
c:
	m.G0 = c + 1168
	return
a:
	return
d:
	y = i(512) << (uint(x) % 32)
	goto e
f:
	q = A | 131072
	D = i(512) << (uint(C) % 32) & 130048
	goto g
b:
	ay = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	az = Fn53157(m, c+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto a
}
func Fn54474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ae, b, e, y, c, d, af, ag, z, r, A, C, D, E, ah i
	var f, F, s, G, t, h, J, K, L, N, j, ai, g, O, w, P i
	var Q, l, R, T, U, n, V, W, X, aj, ak, al, am, o, Y, Z i
	var aa, q, ab, ac, ad, an, ao, ap, aq i
	_, _ = ak, ao
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	y = x - e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = y & c
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 1))))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	z = af<<8 | ag
	if z != 0 {
		goto d
	}
	r = x
e:
	if r != c {
		goto f
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	C = 8
	D = A<<(uint(C)%32) | i(u(A)>>(uint(C)%32))
	E = D & 65535
	ah = i(*S(p.Add(a, v(u(d))+42)))
	if -1 < ah {
		f = E
		goto b
	}
	if D&65535 != 0 {
		goto g
	}
	f = 0
b:
	if u(e) <= u(f) {
		goto h
	}
	F = 0
	s = e + -1
	G = s & -5
	t = d + f
	if f != 0 {
		goto i
	}
	h = F
j:
	if G&h == 112 {
		Q = F
		goto k
	}
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(t+-2)), 0, 2))))
	K = 8
	L = J<<(uint(K)%32) | i(u(J)>>(uint(K)%32))
	N = L & 65535
	j = h & y
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 42, 1))))
	if -1 < ai {
		g = N
		goto c
	}
	if L&65535 != 0 {
		goto l
	}
	g = 0
c:
	if u(e) <= u(g) {
		goto m
	}
	O = 0
	if g != 0 {
		goto n
	}
	w = O
o:
	if G&w == 112 {
		goto p
	}
	P = w
q:
	Q = P
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = Q
f:
	m.G0 = b + 64
	return base.B2i32(r == c)
m:
	o = *I(p.Add(a, v(u(j))+34))
	Y = 24
	Z = 65280
	aa = 8
	q = *I(p.Add(a, v(u(j))+4))
	ab = 24
	ac = 65280
	ad = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = q<<(uint(ab)%32) | q&ac<<(uint(ad)%32) | (i(u(q)>>(uint(ad)%32))&ac | i(u(q)>>(uint(ab)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = o<<(uint(Y)%32) | o&Z<<(uint(aa)%32) | (i(u(o)>>(uint(aa)%32))&Z | i(u(o)>>(uint(Y)%32)))
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+4)) = s & h
	*I(p.Add(a, u(b))) = g
	an = *I(p.Add(a, k[21]))
	ao = Fn9386(m, an, 1557723, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *I(p.Add(a, v(u(d))+34))
	R = 24
	T = 65280
	U = 8
	n = *I(p.Add(a, v(u(d))+4))
	V = 24
	W = 65280
	X = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = n<<(uint(V)%32) | n&W<<(uint(X)%32) | (i(u(n)>>(uint(X)%32))&W | i(u(n)>>(uint(V)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = l<<(uint(R)%32) | l&T<<(uint(U)%32) | (i(u(l)>>(uint(U)%32))&T | i(u(l)>>(uint(R)%32)))
	*I(p.Add(a, v(u(b))+32)) = f
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = (e + -1) & c
	aj = *I(p.Add(a, k[21]))
	ak = Fn9386(m, aj, 1557723, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = d + z
	goto e
g:
	f = (e + -1) & (c + E)
	goto b
i:
	h = t
	goto j
l:
	g = s & (h + N)
	goto c
n:
	w = j + g
	goto o
p:
	P = O
	goto q
a:
	return 0
}
func Fn54722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, n, e, d, D, b, f, o, E, q, F, r, s, G, t i
	var H, K, w, x, g, L, h, y, N, O, l, z, P, A, Q, R i
	var S, T, V, W, X, B, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak i
	var al j
	_, _, _, _, _ = Q, ab, ae, ai, aj
	C = m.G0
	c = C - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 320, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 625
	*I(p.Add(a, v(u(c))+24)) = 505868
	al = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = al
	d = e + 72
	Fn58611(m, d, 0, c+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(o) <= u(f) {
		goto c
	}
	E = *I(p.Add(a, v(u(b))+4))
	w = f
	x = E
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if g == 0 {
		goto e
	}
	base.MemoryCopy(m, x+g*w, c+20, g)
e:
	L = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+8)) = L + 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if y == 0 {
		goto f
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	O = *I(p.Add(a, v(u(h))+4))
	l = O
	z = y
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if P == l0 {
		goto h
	}
	A = z + -1
	if A != 0 {
		l = l + N
		z = A
		goto g
	}
f:
	Q = Fn54723(m, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if S != 0 {
		goto i
	}
	T = 0
	base.AtomicStore32_8(m, e, i(77), T)
i:
	V = 0
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if W == V {
		goto j
	}
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if X != -268435456 {
		goto k
	}
j:
	B = 536870912
	Y = 0
	Z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(B)))
	if Z+B <= Y {
		goto l
	}
	aa = base.AtomicLoad32_8u(m, e, i(76))
	if aa != 1 {
		goto b
	}
	ab = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, e, i(76), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ac = *I(p.Add(a, v(u(e))+96))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = af + 1
b:
	m.G0 = c + 32
	return
a:
	return
c:
	q = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+4))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	s = o << 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	t = m.T0[G].(func(*base.Module, i, i, i, i) i)(m, q, F, r*f, r*s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = s
	*I(p.Add(a, v(u(b))+4)) = t
	K = *I(p.Add(a, v(u(b))+8))
	w = K
	x = t
	goto d
l:
	Fn58989(m, 0, 500378, 399)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ag == -536870912 {
		goto m
	}
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4)))))
	if ah != -805306368 {
		goto n
	}
m:
	ai = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(536870912))))
	goto b
n:
	aj = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(i(1))))
	goto b
}
func Fn54723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, d, b, e, R, S, h, x, T, y, V, z, W, A, X, B i
	var C, Y, D, Z, aa, E, k, ab, c, F, ac, ad, ae, G, l, H i
	var K, af, ag, n, o, f, ah, L, q, N, O, ai, aj, r, s, g i
	var ak, al, am, an, ao i
	var P, ap, t, aq, w j
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 44, 4)))
	if d == 0 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if e == 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	S = *I(p.Add(a, v(u(b))+4))
	h = S
	x = e
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if T == l1 {
		goto e
	}
	y = x + -1
	if y == 0 {
		goto b
	}
	h = h + R
	x = y
	goto d
c:
	Fn58989(m, 206819, 505868, 868)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if u(z) <= u(e) {
		goto f
	}
	W = *I(p.Add(a, v(u(b))+4))
	E = W
	k = e
g:
	*I(p.Add(a, v(u(b))+8)) = k + 1
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	c = E + ab*k
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8))) = P
	*I(p.Add(a, u(c))) = l1
	F = c + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = P
	ac = Fn54724(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, u(F))) = ac
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 272, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	ap = j(*U(p.Add(a, v(u(l))+28)))
	if v(base.I64_extend_i32_u(H)+24) <= v(ap) {
		n = H
		o = l
		goto h
	}
	K = Fn59052(m, G, 24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 4)))
	n = ag
	o = K
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4))) = n + 24
	f = o + n
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	ah = *I(p.Add(a, v(u(d))+272))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 12, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	aq = j(*U(p.Add(a, v(u(q))+28)))
	if v(base.I64_extend_i32_u(N)+24) <= v(aq) {
		r = N
		s = q
		goto i
	}
	O = Fn59052(m, L, 24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	r = aj
	s = O
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4))) = r + 24
	g = s + r
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = g
	ak = *I(p.Add(a, v(u(d))+268))
	Fn54716(m, ak, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *I(p.Add(a, v(u(d))+248))
	if am == 0 {
		goto j
	}
	Fn54725(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
j:
	return c
e:
	Fn58989(m, 204863, 505868, 873)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	A = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, v(u(b))+4))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	C = z << 1
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	D = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, A, X, B*e, B*C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = C
	*I(p.Add(a, v(u(b))+4)) = D
	aa = *I(p.Add(a, v(u(b))+8))
	E = D
	k = aa
	goto g
}
func Fn55127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, e, d, y, n, z, A, C, D, E, F, G, H, o, q i
	var K, r, L, N, O, P, Q, R, s, S, T, W, X, Y, Z, l i
	var aa, t, g, ab, h, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, f i
	var aq, w, ar, as, at, au, av, aw, ax j
	_, _, _, _, _, _, _, _ = F, ac, af, ah, aj, am, ao, av
	x = m.G0
	c = x - 176
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 1416
	*I(p.Add(a, v(u(c))+24)) = 339915
	aq = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+16)) = aq
	Fn52839(m, d, c+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(z))
	A = base.AtomicLoad32_8u(m, d, i(28))
	if A != 1 {
		goto d
	}
	C = 0
	base.AtomicStore32_8(m, d, i(28), C)
	D = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = G + 1
d:
	if n == 5 {
		goto e
	}
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if H < 5 {
		goto f
	}
e:
	o = 1317
	q = 0
	Fn52178(m, o, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = o
b:
	m.G0 = c + 176
	return f
a:
	return 0
f:
	if n&-2 != 2 {
		goto g
	}
	*I(p.Add(a, u(c))) = 477143
	r = 1815
	Fn52178(m, r, 0, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = r
	goto b
g:
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, d, i(40), 8)))))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(v(w) < v(ar)))
	O = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	as = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, P, i(576), 8)))))
	Q = i(*B(p.Add(a, u(l2))))
	if Q != 1 {
		f = O
		goto b
	}
	R = *I(p.Add(a, v(u(e))+4))
	at = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	s = 0
	S = *I(p.Add(a, k[23]))
	Fn57688(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if v(at) <= v(as) {
		goto h
	}
	W = 0
	X = *I(p.Add(a, k[24]))
	Y = *I(p.Add(a, v(u(e))+4))
	au = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	av = Fn57512(m, X, au, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
h:
	if l1 == 0 {
		f = s
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = aa + 1
	*I(p.Add(a, u(l))) = t
	if t != 12 {
		f = s
		goto b
	}
	*I(p.Add(a, u(l))) = 0
	g = Fn52838(m, c+24, 3, 11843)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 11150376
	h = g + 4
	ac = Fn9639(m, h, 1547312, 79)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	ae = *I(p.Add(a, v(u(e))+4))
	aw = *J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8)))
	af = Fn8127(m, h, aw)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = Fn9639(m, h, 1547392, 15)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = Fn8127(m, h, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	ao = Fn59015(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	goto b
c:
	al = i(m.ExcTag)
	ax = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn59015(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ax)
		m.ExcPending = 1
	}
	goto a
}
func Fn55129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, w, x, d, y, z, A, C, e, D, E, F, f, G, g i
	var h, H, K, L, N, l, O, P, Q, R, S, T, W, X, Y, Z i
	var aa, ab i
	var ac, n, ad, ae, af, o, q, r, ag, s j
	_, _, _ = E, L, aa
	t = m.G0
	c = t - 176
	m.G0 = c
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if w == 8 {
		d = 1
		goto f
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	d = base.B2i32(x == 9)
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 1416
	*I(p.Add(a, v(u(c))+168)) = 339915
	ac = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = ac
	Fn52839(m, l0, c+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch z {
	case 0, 3:
		goto c
	case 1:
		goto g
	case 2:
		goto d
	default:
	}
b:
	S = *I(p.Add(a, v(u(l0))+32))
	T = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(T))
	W = base.AtomicLoad32_8u(m, l0, i(28))
	if W != 1 {
		goto h
	}
	X = 0
	base.AtomicStore32_8(m, l0, i(28), X)
	Y = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = ab + 1
h:
	m.G0 = c + 176
	return S
a:
	return 0
c:
	if d == 0 {
		goto b
	}
	Fn55120(m, l0, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(G)
	g = l0 + 60
	if s == 9223372036854775807 {
		goto i
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8))) = s
i:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if H|K != 0 {
		goto e
	}
	L = Fn54974(m, l0+48, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+60))
	if l == 0 {
		goto e
	}
	O = Fn54975(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn9058(m, O)
	a = m.M
e:
	*I(p.Add(a, v(u(l0))+60)) = 0
	Fn55120(m, l0, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if n == 9223372036854775807 {
		goto j
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8))), v(n))
k:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	ae = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, A, i(576), 8)))))
	af = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	o = (ae - af) & -512
	q = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))))
	if v(o) < v(q) {
		goto l
	}
	r = q
m:
	*U(p.Add(a, u(l3))) = u(r)
	if l1|d == 0 {
		goto b
	}
	if d != 0 {
		goto d
	}
	Fn55120(m, l0, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *J(p.Add(a, u(l2)))
	*J(p.Add(a, v(u(c))+168)) = ag
	e = Fn53203(m, c+16, 1, 14085, c+168)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150416
	E = Fn59015(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
j:
	ad = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(40), 8)))))
	*J(p.Add(a, u(l2))) = ad
	goto k
l:
	r = o
	goto m
}
func Fn55368(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, x, y, z, d, A, C, D, E, F, e, G, c, H, K i
	var b, f, L, N, O, g, P, Q, h, k, l, R, n, S, T, U i
	var o, V, q, r, W, X, Y, s i
	var Z, aa j
	t = m.G0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if w == 0 {
		goto d
	}
	Fn58989(m, 203884, 509530, 40)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = Fn9055(m, 32784)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 32768
	q = o + 16
	base.MemoryFill(m, q, i(0), i(32768))
	*I(p.Add(a, v(u(l0))+52)) = q
	r = Fn55370(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if r != 10 {
		s = r
		goto f
	}
	X = Fn55371(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	s = X
f:
	return s
a:
	m.ExcPending = 0
	m.G0 = t
	Fn8954(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *I(p.Add(a, v(u(l0))+4))
	if y == 0 {
		goto g
	}
	Fn58989(m, 204728, 509530, 41)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if d != 0 {
		goto h
	}
	Fn58989(m, 1083715, 509530, 42)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = *I(p.Add(a, v(u(l0))+44))
	D = *I(p.Add(a, v(u(l0))+48))
	if C|D == 0 {
		goto i
	}
	Fn58989(m, 204626, 509530, 43)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	Z = *J(p.Add(a, v(u(l0))+24))
	aa = *J(p.Add(a, v(u(l0))+32))
	if Z == aa {
		return 1502
	}
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18516956, 4)))
	e = Fn55187(m, F, 512, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	*I(p.Add(a, v(u(l0))+60)) = e
	if c == 0 {
		b = e
		goto j
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c+-4)), 0, 4)))
	Fn9058(m, c-H)
	a = m.M
	K = *I(p.Add(a, v(u(l0))+60))
	b = K
j:
	if b == 0 {
		return 13
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = b
	*I(p.Add(a, v(u(l0))+44)) = b
	*I(p.Add(a, v(u(l0))+4)) = b
	*I(p.Add(a, v(u(l0))+40)) = b
	f = *I(p.Add(a, v(u(l0))+56))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = base.I64_extend_i32_u(f)
	*I(p.Add(a, v(u(l0))+48)) = b + f
	L = *I(p.Add(a, v(u(l0))+8))
	N = *I(p.Add(a, v(u(l0))+12))
	if L == N {
		goto k
	}
	Fn58989(m, 1464409, 509530, 67)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
k:
	g = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 47, 1))))
	if Q&4 != 0 {
		goto l
	}
	h = 10
m:
	k = i(u(P)>>(uint(h)%32)) & 1023
	l = k + 3
	Fn55369(m, l0+8, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = k
	*I(p.Add(a, u(n))) = l
	S = *I(p.Add(a, v(u(l0))+52))
	if S == 0 {
		goto e
	}
	Fn58989(m, 204465, 509530, 74)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	h = 20
	goto m
c:
	return 0
}
func Fn55506(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, c, t, w, x, y, z, A, B, C, D, E, F, f, G i
	var H, K, g, h, l, L, n, o, N, e, O, P, d, Q, q, R i
	var r, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj i
	var ak j
	_, _, _, _, _, _ = x, E, Q, T, X, ai
	s = m.G0
	b = s - 176
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 2596
	*I(p.Add(a, v(u(b))+8)) = 513028
	ak = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = ak
	Fn52839(m, c+32, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch w + -1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	ac = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(ac))
	ad = base.AtomicLoad32_8u(m, c, i(60))
	if ad != 1 {
		goto h
	}
	ae = 0
	base.AtomicStore32_8(m, c, i(60), ae)
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn57688(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto i
	}
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[22])) = aj + 1
h:
	m.G0 = b + 176
	return l0
j:
	X = Fn59015(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	Z = i(*S(p.Add(a, v(u(b))+171)))
	if -1 < Z {
		goto c
	}
	aa = *I(p.Add(a, v(u(b))+160))
	ab = *I(p.Add(a, v(u(b))+168))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
	goto c
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = 0
	K = *I(p.Add(a, k[25]))
	g = H
	h = 1
k:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K+g<<2)), 0, 4)))
	if l == 0 {
		goto l
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if L == 1 {
		goto m
	}
l:
	n = 1
	if h&n != 0 {
		g = n
		h = 0
		goto k
	}
	goto c
g:
	E = 0
	F = *I(p.Add(a, k[26]))
	f = F + -1
	*I(p.Add(a, k[26])) = f
	if f != 0 {
		goto b
	}
	G = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18409552), 4))), u(G))
	goto b
f:
	z = *I(p.Add(a, k[25]))
	A = *I(p.Add(a, v(u(l0))+4))
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn55552(m, z, A, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
e:
	x = 0
	y = *I(p.Add(a, k[27]))
	*I(p.Add(a, k[27])) = y + -1
	goto b
m:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+168)), 0, 4))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8))) = 0
	Fn55505(m, l0, o, b+160)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = Fn52838(m, b+8, 3, 13792)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	P = *I(p.Add(a, v(u(b))+160))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 171, 1))))
	Q = base.B2i32(d < 0)
	if d < 0 {
		goto n
	}
	q = b + 160
o:
	R = *I(p.Add(a, v(u(b))+164))
	if d < 0 {
		goto p
	}
	r = d
q:
	T = Fn9639(m, e+4, q, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto j
n:
	q = P
	goto o
p:
	r = R
	goto q
d:
	return 0
i:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, D, d, E, g, h, j, k, F, b, G, H, J, o, K, L i
	var N, O, P, q, Q, R, S, T, U, V, W, X, Y, Z, aa, ab i
	var ac, ad, ae, af, ag, r, f, ah, s, ai, t, w, e, l, x, aj i
	var y, z, A, C, ak, c i
	n = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = n
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 364, 4)))
	if g == n {
		goto d
	}
	h = 0
	j = h
	k = h
h:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(F+j)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if G == 0 {
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 1))))
	if H != 0 {
		goto e
	}
	J = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = J + 1
e:
	o = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	K = *I(p.Add(a, v(u(b))+40))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 112, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 32, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i) i)(m, o, K, 967292)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto i
	}
	q = *I(p.Add(a, v(u(b))+40))
	Q = Fn9471(m, q, 967292)
	a = m.M
	if Q == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = q
	Fn52178(m, 1166, 0, d+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	c = 1
a:
	m.G0 = d + 32
	return c
d:
	f = 0
	if l0 == f {
		c = f
		goto a
	}
	ah = *I(p.Add(a, u(l3)))
	s = g - ah
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	t = i(u(ai)>>10) & 1023
	if u(t) <= u(s+3) {
		c = f
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	e = s
k:
	if e == 0 {
		C = w
		goto l
	}
	l = w
	x = 0
m:
	aj = Fn9478(m, l)
	a = m.M
	y = 1
	z = l + aj + y
	A = x + y
	if e != A {
		l = z
		x = A
		goto m
	}
	C = z
l:
	ak = Fn9471(m, C, 967292)
	a = m.M
	if ak != 0 {
		goto n
	}
	*I(p.Add(a, u(l2))) = e
	c = 1
	goto a
i:
	r = k + -1
	if h-g != r {
		j = j + 4
		k = r
		goto h
	}
	goto d
b:
	return 0
j:
	S = *I(p.Add(a, u(b)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 168, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 8 {
		goto c
	}
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 108, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y != 8 {
		goto c
	}
	aa = *I(p.Add(a, v(u(b))+12))
	if aa != 0 {
		goto c
	}
	ab = i(*B(p.Add(a, v(u(b))+100)))
	if ab&32 == 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(b))+132))
	if ac == 0 {
		goto f
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 1))))
	if ad != 0 {
		goto f
	}
c:
	ae = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = ae
	Fn52178(m, 1797, 0, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	c = 1
	goto a
f:
	ag = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l2))) = 0 - (ag + k)
	c = 1
	goto a
g:
	c = f
	goto a
n:
	if u(e+4) < u(t) {
		e = e + 1
		goto k
	}
	goto g
	goto g
}
func Fn56637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, at, c, y, z, au, av, A, aw, C, D, ax, ay, az, aA, aB i
	var aC, d, q, k, E, F, aD, aE, aF, G, K, aG, aH, aI, aJ, n i
	var aK, aL, L, N, aM, aN, O, e, aO, o, aP, r, aQ, P, Q, R i
	var aR, T, aS, aT, aU, aV, aW, V, W, X, Y, aX, aY, Z, aZ, a0 i
	var aa, ab, a1, a2, s, a3, a4, ac, a5, ad, ae, af, t, a6, a7, ag i
	var ah, w, ai, aj, a8, x, ak, al, am, an, ao, a9, ba, bb, ap, aq i
	var ar, as, bc, bd, be, bf, bg, bh, bi, bj i
	var l, f, bk, bl j
	_, _, _, _, _, _, _ = au, ax, aD, aG, aQ, bg, bi
	g = 0
	at = m.G0
	c = at - 1168
	m.G0 = c
	y = c + 24
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = g
	z = c + 36
	*I(p.Add(a, u(y))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 556, 4))) = g
	*J(p.Add(a, v(u(c))+548)) = l
	*I(p.Add(a, v(u(c))+20)) = z
	au = 28
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	A = 1
	aw = av + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aw))
	C = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = g
	D = c + 580
	*I(p.Add(a, u(C))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 560, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1100, 4))) = g
	*J(p.Add(a, v(u(c))+1092)) = l
	*I(p.Add(a, v(u(c))+564)) = D
	ax = 572
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	az = ay + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(az))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1108, 4))) = g
	*B(p.Add(a, v(u(c))+1106)) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1120, 4))) = g
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(aA)), 64, 2))))
	if aB == 0 {
		goto c
	}
	Fn58989(m, 1455776, 513745, 4536)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bi = Fn53157(m, c+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	m.G0 = c + 1168
	return
a:
	bf = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn53157(m, c+16)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
b:
	return
c:
	d = c + 16
	q = 1
	k = 0
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = f
	E = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(d))+1084)) = k
	*J(p.Add(a, v(u(d))+1076)) = f
	F = c + 580
	*I(p.Add(a, v(u(d))+548)) = F
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = k
	*I(p.Add(a, u(E))) = F
	aD = 556
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aF = aE + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aF))
	*J(p.Add(a, u(d))) = f
	G = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = f
	*I(p.Add(a, v(u(d))+540)) = k
	*J(p.Add(a, v(u(d))+532)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = k
	K = c + 36
	*I(p.Add(a, v(u(d))+4)) = K
	*I(p.Add(a, u(G))) = K
	aG = 12
	aH = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aI = aH + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aI))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = f
	*H(p.Add(a, v(u(d))+1088)) = h(k)
	*B(p.Add(a, v(u(d))+1090)) = b(k)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1156, 4))) = 4543
	*I(p.Add(a, v(u(c))+1152)) = 513745
	aJ = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1160, 4))) = aJ
	n = 0
	aK = *I(p.Add(a, v(u(l0))+4))
	aL = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1164, 4))) = aK&(n-aL&131071) + 1
	bk = *J(p.Add(a, v(u(c))+1152))
	*J(p.Add(a, v(u(c))+8)) = bk
	L = 8
	N = l0 + L
	aM = Fn53750(m, c+1160, N, 2, n, n, c+L, c+16, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 184, 4)))
	if l1 != 0 {
		ao = n
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+184))
	aO = i(*B(p.Add(a, v(u(l0))+14)))
	if aO&2 != 0 {
		goto f
	}
	o = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	aQ = base.B2i32(r < o)
	if r < o {
		goto g
	}
	P = -137
h:
	Q = aP + P
	if r < o {
		goto i
	}
	R = -125
j:
	aR = i(*B(p.Add(a, v(u(e))+40)))
	T = 8
	aS = i(*B(p.Add(a, v(u(e))+41)))
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 46, 1))))
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 47, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 55, 1))))
	aW = i(*B(p.Add(a, v(u(e))+54)))
	V = Q - (R + (aR<<(uint(T)%32) | aS) - (aT<<(uint(T)%32) | aU) + i(u(aV<<1|aW<<9+5)>>2))
	if u(Q) < u(V) {
		goto k
	}
	W = V
l:
	aj = W
m:
	a8 = *I(p.Add(a, v(u(l0))+8))
	x = base.I32_div_u_s(aj, i(u(a8)>>5)&4095)
	ak = 3
	if u(x) < u(ak) {
		goto n
	}
	al = ak
o:
	if x == 3 {
		goto p
	}
	am = al
q:
	an = am
r:
	ao = an
e:
	Fn56593(m, O, l0, N, 0, ao, c+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(l0))+4))
	bb = *I(p.Add(a, v(u(l0))+8))
	ap = base.I32_rem_u_s(ba, bb&131071)
	aq = 1
	ar = O + i(u(ap)>>(uint(aq)%32))
	as = 4
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 94, 1))))
	Fn57541(m, ar+94, i(j(as<<(uint(ap<<2&as)%32))^j(i(-1)))&bc, aq, c+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn57561(m, c+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
f:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 1))))
	Y = X & 255
	aX = i(*B(p.Add(a, v(u(e))+40)))
	aY = i(*B(p.Add(a, v(u(e))+41)))
	Z = aX<<8 | aY
	if -1 < X {
		goto s
	}
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	aa = Z + i(u(Y<<8&32512|aZ)>>1) + -120
	ab = -132
t:
	a1 = i(*H(p.Add(a, v(u(l0))+70)))
	a2 = i(*H(p.Add(a, v(u(l0))+68)))
	s = *I(p.Add(a, v(u(l0))+64))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 43, 1))))
	a4 = i(*B(p.Add(a, v(u(s))+42)))
	ac = -2
	a5 = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 2))))
	if a5 != 0 {
		goto u
	}
	ad = ac
v:
	ae = i(*B(p.Add(a, v(u(l0))+73)))
	if ae != 0 {
		goto w
	}
	af = 0
x:
	t = a1*-20 - a2 + (a3|a4<<8&32512+ac)*ad + af + -5
	if t < 0 {
		an = 0
		goto r
	}
	a6 = 0
	a7 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	ag = ab + a7
	ah = ag - aa
	if u(ag) < u(ah) {
		goto y
	}
	w = ah
z:
	if u(w) < u(t) {
		goto A
	}
	ai = t
B:
	aj = ai
	goto m
g:
	P = -132
	goto h
i:
	R = -120
	goto j
k:
	W = o
	goto l
s:
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 43, 1))))
	aa = Z + i(u(a0<<1|Y<<9)>>2) + -125
	ab = -137
	goto t
u:
	ad = -6
	goto v
w:
	af = i(512) << (uint(ae) % 32)
	goto x
y:
	w = a6
	goto z
A:
	ai = w
	goto B
n:
	al = x
	goto o
p:
	am = 2
	goto q
}
func Fn57100(m *base.Module, l0 int32) {
	a := m.M
	var r, s, c, h, k, t, w, l, x, y, z, A, C, D, E, F i
	var G, n, H, K, L, N, O, P i
	var Q, f, R, S, b, d, T, o, W, X, e, g, Y, q, Z, aa j
	_ = L
	r = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	Q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = Q
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870588, 4)))
	*I(p.Add(a, v(u(c))+12)) = h
	if h == r {
		goto f
	}
	f = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	R = *J(p.Add(a, v(u(c))+16))
	if v(f) < v(R) {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 12
	*I(p.Add(a, v(u(c))+24)) = c + 16
	S = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	b = S
	k = 1
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4)))
	w = *I(p.Add(a, v(u(l0))+192))
	l = t + (w+-1)&base.I32_wrap_i64(b)<<3
	d = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8)))))
	T = j(*U(p.Add(a, v(u(l0))+192)))
	if v(d) < v(b+T) {
		goto h
	}
	o = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if o != b {
		b = o
		goto c
	}
h:
	if v(d) <= v(b) {
		goto b
	}
	x = Fn57101(m, c+24, b, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	W = j(base.AtomicRmwCmpxchgU64(V(p.Add(a, base.AtomicEA(m, l, i(0), 8))), base.Ui64(d), base.Ui64(b)))
	if W != d {
		goto d
	}
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if X != b {
		goto d
	}
	e = d
i:
	z = *I(p.Add(a, v(u(l0))+196))
	A = *I(p.Add(a, v(u(l0))+192))
	g = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, z+(A+-1)&base.I32_wrap_i64(e)<<3, i(0), 8)))))
	if v(g) <= v(e) {
		goto j
	}
	C = Fn57101(m, c+24, e, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = g
		goto i
	}
j:
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if b == Y {
		goto k
	}
	Fn58989(m, 1430748, 340055, 389)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 260205, 513793, 1322)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 260703, 513793, 1306)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 1083696, 513793, 1290)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	return
k:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8))), v(e))
	if e == b {
		goto b
	}
	Fn57089(m, 377196)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18416404, 4)))
	if n == G {
		goto e
	}
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 112, 1))))
	if H&2 == 0 {
		goto e
	}
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	Fn57102(m, l0+192, f, Z)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	aa = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if v(aa) <= v(f) {
		goto l
	}
	L = base.AtomicFence(m)
	goto b
a:
	return
d:
	if k&1 == 0 {
		goto b
	}
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if q != b {
		b = q
		k = 0
		goto c
	}
	goto b
	goto b
}
func Fn57631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, q, N, O, P, r, s, Q, R, e, S, t, T, w, g, h i
	var x, y, b, U, z, V, A, C, l, D, E, n, F, G, H, c i
	var W, X, Y, K, Z, o, aa, ab, ac, L, ad, d, ae, af i
	var ag j
	_ = X
	f = -520
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[28]))), 0, 4))) = 90251
	q = f + 4
	if q != 0 {
		f = q
		goto c
	}
	N = 0
	O = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if O != 0 {
		goto d
	}
	P = 0
	r = 1
	s = Fn57628(m, 90, l0, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, k[29])) = s
	if s == 0 {
		d = P
		goto b
	}
	*I(p.Add(a, k[30])) = 490577
	e = r
e:
	S = 0
	t = Fn57628(m, 88, l1*l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, k[31])) = t
	if t == 0 {
		d = S
		goto b
	}
	if l1 == 0 {
		b = e
		goto f
	}
	w = l1
	g = e
	h = e<<2 + 18469360
g:
	if g == 130 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 490776
	x = g + 1
	y = w + -1
	if y != 0 {
		w = y
		g = x
		h = h + 4
		goto g
	}
	b = x
f:
	U = 0
	z = Fn57628(m, 89, l2*l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, k[32])) = z
	if z == 0 {
		d = U
		goto b
	}
	if l2 == 0 {
		c = b
		goto i
	}
	A = 130
	if u(b) < u(A) {
		goto j
	}
	C = A
k:
	l = b<<2 + 18469360
	D = l2
	E = b
	n = C + -130
l:
	if n == 0 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 490688
	F = 1
	G = E + F
	H = D + -1
	if H != 0 {
		l = l + 4
		D = H
		E = G
		n = n + F
		goto l
	}
	c = G
i:
	W = 0
	*I(p.Add(a, k[33])) = c
	X = Fn57632(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	K = Fn9060(m, 1, c<<2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, k[34])) = K
	if K == 0 {
		d = W
		goto b
	}
	if c == 0 {
		goto n
	}
	o = 0
o:
	aa = Fn57687(m, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, k[34]))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac+o)), 0, 4))) = aa
	L = o + 4
	if c<<2 != L {
		o = L
		goto o
	}
n:
	ag = Fn7923(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*J(p.Add(a, k[35])) = ag
	d = 1
b:
	return d
m:
	Fn58989(m, 808970, 515009, 6167)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 808970, 515009, 6155)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	R = 0
	*I(p.Add(a, k[29])) = R
	e = N
	goto e
a:
	return 0
j:
	C = b
	goto k
}
func Fn57705(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, ab, b, g, s, ac, ad, y, c, z, A, C, D, h, ae, d i
	var E, t, af, j, F, G, J, l, K, L, N, ag, ah, ai, aj, ak i
	var O, e, P, Q, R, T, n, al, f, U, w, am, o, q, V, W i
	var X, r, Y, Z, aa, an, ao, ap, aq i
	_, _ = ah, ao
	x = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	s = x - g
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(s&l0)), 42, 1))))
	if ac < x {
		goto e
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-6)), 0, 1))))
	if ad&15 != 0 {
		o = l0
		goto b
	}
	y = g + -1
	c = l0
f:
	z = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+-2)), 0, 2))))
	A = 8
	C = z<<(uint(A)%32) | i(u(z)>>(uint(A)%32))
	D = C & 65535
	h = c & s
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 42, 1))))
	if -1 < ae {
		d = D
		goto c
	}
	if C&65535 != 0 {
		goto g
	}
	d = 0
c:
	if u(g) <= u(d) {
		goto h
	}
	E = h + d
	if d != 0 {
		goto i
	}
	t = 0
j:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+-6)), 0, 1))))
	if af&15 == 0 {
		c = t
		goto f
	}
	o = t
b:
	m.G0 = b + 64
	return o
k:
	q = *I(p.Add(a, v(u(n))+34))
	V = 24
	W = 65280
	X = 8
	r = *I(p.Add(a, v(u(n))+4))
	Y = 24
	Z = 65280
	aa = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = r<<(uint(Y)%32) | r&Z<<(uint(aa)%32) | (i(u(r)>>(uint(aa)%32))&Z | i(u(r)>>(uint(Y)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = q<<(uint(V)%32) | q&W<<(uint(X)%32) | (i(u(q)>>(uint(X)%32))&W | i(u(q)>>(uint(V)%32)))
	*I(p.Add(a, u(b))) = f
	*I(p.Add(a, v(u(b))+8)) = e
	*I(p.Add(a, v(u(b))+4)) = O & e
	an = *I(p.Add(a, k[21]))
	ao = Fn9386(m, an, 1557723, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if ak&15 != 0 {
		o = l0
		goto b
	}
	O = g + -1
	e = l0
l:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	Q = 8
	R = P<<(uint(Q)%32) | i(u(P)>>(uint(Q)%32))
	T = R & 65535
	n = e & s
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 42, 1))))
	if -1 < al {
		f = T
		goto d
	}
	if R&65535 != 0 {
		goto m
	}
	f = 0
d:
	if u(g) <= u(f) {
		goto k
	}
	U = n + f
	if f != 0 {
		goto n
	}
	w = 0
o:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+-5)), 0, 1))))
	if am&15 == 0 {
		e = w
		goto l
	}
	o = w
	goto b
h:
	j = *I(p.Add(a, v(u(h))+34))
	F = 24
	G = 65280
	J = 8
	l = *I(p.Add(a, v(u(h))+4))
	K = 24
	L = 65280
	N = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = l<<(uint(K)%32) | l&L<<(uint(N)%32) | (i(u(l)>>(uint(N)%32))&L | i(u(l)>>(uint(K)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = j<<(uint(F)%32) | j&G<<(uint(J)%32) | (i(u(j)>>(uint(J)%32))&G | i(u(j)>>(uint(F)%32)))
	*I(p.Add(a, v(u(b))+32)) = d
	*I(p.Add(a, v(u(b))+40)) = c
	*I(p.Add(a, v(u(b))+36)) = y & c
	ag = *I(p.Add(a, k[21]))
	ah = Fn9386(m, ag, 1557723, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = y & (c + D)
	goto c
i:
	t = E
	goto j
a:
	return 0
m:
	f = O & (e + T)
	goto d
n:
	w = U
	goto o
}
func Fn57938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, G, d, h, j, k, J, e, K, l, L, N, n, O, P, f i
	var Q, R, S, o, T, q, g, U, V, r, W, X, Y, Z, aa, ab i
	var ac, ad, ae, s, af, t, w, x, ag, ah, y, z, ai, aj, ak, al i
	var A, am, C, D, E, an, ao, ap, aq, F, ar i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 13, 1))))
	if G&1 != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h&255 != 0 {
		e = h
		goto h
	}
	j = 1
	*I(p.Add(a, u(d))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, u(k))) = J + -1
	e = j
h:
	if c != -1 {
		goto i
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	N = L | e
	*B(p.Add(a, u(l))) = b(N)
	n = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, u(n))) = O << 1
	return
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 47, 1))))
	if Q&4 == 0 {
		o = l2
		goto j
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 64, 4)))
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(R+l2<<1)), 0, 2))))
	o = S
j:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 60, 4)))
	q = 12
	g = T + o*q
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 2))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+10)), 0, 1))))
	r = i(u(U|V<<16)>>(uint(q)%32)) & 1023
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 1))))
	if X != 1 {
		goto c
	}
	if r == 0 {
		goto c
	}
	Y = *I(p.Add(a, u(g)))
	Z = Fn53940(m, Y, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto k
	}
	if Z == 0 {
		goto d
	}
e:
	if c == 0 {
		goto f
	}
l:
	if c == 0 {
		goto f
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	aq = *I(p.Add(a, u(l1)))
	base.MemoryCopy(m, ap, aq, c)
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, u(F))) = ar + c
	return
i:
	*I(p.Add(a, u(d))) = e << 1
	goto b
a:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = i(u(c)>>8) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))) = b(al)
	A = *I(p.Add(a, v(u(l0))+16))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = -1
	D = am + C
	*I(p.Add(a, u(A))) = D
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(c)
	E = *I(p.Add(a, v(u(l0))+16))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, u(E))) = an + C
	goto l
d:
	ab = i(*B(p.Add(a, v(u(l1))+4)))
	if ab != 1 {
		goto m
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ae = i(u(c)>>8) | 192
	*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))) = b(ae)
	s = *I(p.Add(a, v(u(l0))+16))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	t = af + -1
	*I(p.Add(a, u(s))) = t
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(c)
	y = l0 + 16
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, u(z))) = ai + -1
	goto e
c:
	if r != 0 {
		goto e
	}
	goto d
k:
	return
m:
	if u(c) < 128 {
		goto g
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if w&16711680 != 0 {
		goto a
	}
	x = w & 255
	switch x + -14 {
	case 0, 2:
		goto a
	case 1:
		goto g
	default:
	}
	if x == 5 {
		goto a
	}
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))) = b(c)
	y = l0 + 16
	goto n
}
func Fn58168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, S, c, o, T, U, h, e, V, w, k, W, X, q, r, Y i
	var Z, s, x, aa, y, z, f, A, l, ab, ac, ad, C, D, E, d i
	var F, G, ae, K, af, L, t, ag, N, ah, O, ai, aj, ak, al, P i
	var am, g i
	var an, ao, Q, R j
	_ = ab
	n = 0
	S = m.G0
	c = S - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 348, 4)))
	if T == n {
		f = n
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = 0
	e = Fn58296(m, 1, o, U, l2, h, h, h, h, c+12, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l1 == 0 {
		f = e
		goto c
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 2))))
	if w == 0 {
		f = e
		goto c
	}
	k = 0
e:
	W = *I(p.Add(a, v(u(e))+8))
	X = i(*H(p.Add(a, v(u(e))+2)))
	q = 20
	r = W + X*q + k
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Z = i(*H(p.Add(a, v(u(l1))+2)))
	s = Y + Z*q + k
	an = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = an
	x = 16
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(s+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r+x)), 0, 4))) = aa
	y = 8
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(s+y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r+y)), 0, 8))) = ao
	z = k + q
	if w*20 != z {
		k = z
		goto e
	}
	f = e
c:
	A = 16
	l = 0
	Q = 0
	ab = Fn54390(m, c+A, l, l0, A, l, Q, Q, l, l4, l0, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn57561(m, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if C != 10 {
		g = C
		goto b
	}
	D = *I(p.Add(a, v(u(o))+348))
	if D == 0 {
		g = 10
		goto b
	}
	E = *I(p.Add(a, v(u(c))+12))
	d = D
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if F&2048 != 0 {
		goto d
	}
	if F&32768 == 0 {
		goto g
	}
	R = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = R
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(G)
	*I(p.Add(a, v(u(c))+24)) = d
	ae = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))) = b(ae)
	*I(p.Add(a, v(u(c))+56)) = l3
	*I(p.Add(a, v(u(c))+52)) = E
	*I(p.Add(a, v(u(c))+48)) = f
	*I(p.Add(a, v(u(c))+20)) = 11196936
	K = Fn58059(m, c+20, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
	L = K
i:
	t = Fn58175(m, d, L, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 10 {
		goto j
	}
	N = Fn58060(m, c+20)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto i
	}
h:
	*I(p.Add(a, v(u(c))+16)) = 10
d:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 348, 4)))
	if P != 0 {
		d = P
		goto f
	}
	am = *I(p.Add(a, v(u(c))+16))
	g = am
b:
	m.G0 = c + 64
	return g
a:
	return 0
g:
	ai = Fn58294(m, f, E, d, l3, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn58175(m, d, ai, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 55 {
		g = 55
		goto b
	}
	goto d
j:
	*I(p.Add(a, v(u(c))+16)) = t
	O = 55
	if t != O {
		goto d
	}
	g = O
	goto b
}
func Fn58436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, c, w, W, x, X, Y, Z, y, r, aa, z, ab, A, C, D i
	var f, g, n, ac, E, o, ad, F, ae, af, k, G, ag, ah, K, L i
	var ai, N, aj, q, s, ak, al, O, t, P, am, l, Q, an, ao, R i
	var S, ap, aq, ar, as, d, e, T, U i
	var at j
	_ = X
	V = m.G0
	c = V - 16
	m.G0 = c
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 4)))
	x = i(u(W)>>1) & 15
	if x != 0 {
		goto e
	}
	at = *J(p.Add(a, base.MemoryEA(m, 0, 18514668, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = at
f:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 100, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))) = h(ab)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if A&67108864 != 0 {
		goto g
	}
	C = 1047552
h:
	D = *I(p.Add(a, v(u(l1))+40))
	if C&D == 0 {
		goto i
	}
	f = A
	g = D
	n = 0
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	E = ac + n*12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 5, 1))))
	if ad&32 == 0 {
		goto k
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if F == 0 {
		d = f
		e = g
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	k = af
	G = F
l:
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+41)), 0, 1))))
	if ag&32 == 0 {
		goto m
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	if ah == ae {
		S = k
		goto b
	}
m:
	K = G + -1
	if K != 0 {
		k = k + 96
		G = K
		goto l
	}
	d = f
	e = g
a:
	T = n + 1
	if d&67108864 != 0 {
		goto n
	}
	U = 10
o:
	if u(T) < u(i(u(e)>>(uint(U)%32))&1023) {
		f = d
		g = e
		n = T
		goto j
	}
i:
	m.G0 = c + 16
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = i(512) << (uint(x) % 32) & 130048
	X = 0
	Y = i(*H(p.Add(a, base.MemoryEA(m, 0, 18514672, 2))))
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514674, 1))))
	y = (Y | Z<<16) & 131071
	if y != 0 {
		goto p
	}
	r = 147456
q:
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(r)
	aa = i(u(r) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(aa)
	goto f
p:
	r = y | 131072
	goto q
g:
	C = 1072693248
	goto h
b:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn58435(m, l1, ap+n*20, E, o, S, l3, c+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto r
	}
	ar = *I(p.Add(a, v(u(l1))+40))
	as = *I(p.Add(a, v(u(l1))+44))
	d = as
	e = ar
	goto a
k:
	L = -1
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 40, 4)))
	N = ai & 1023
	if N == 0 {
		t = L
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 60, 4)))
	q = aj
	s = 0
s:
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 2))))
	if ak&4095 != 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if al != o {
		goto d
	}
	t = s
c:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	if P == 0 {
		d = f
		e = g
		goto a
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	l = am
	Q = P
t:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+41)), 0, 1))))
	if an&32 != 0 {
		goto u
	}
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	if ao == t {
		S = l
		goto b
	}
u:
	R = Q + -1
	if R != 0 {
		l = l + 96
		Q = R
		goto t
	}
	d = f
	e = g
	goto a
v:
	t = L
	goto c
d:
	O = s + 1
	if N != O {
		q = q + 12
		s = O
		goto s
	}
	goto v
r:
	return
n:
	U = 20
	goto o
}
func Fn58500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, s, t, w, f, x, g, y, z, A, B, d, C, D i
	var E, F, G, H, k, l, h, J, K, L, N, O, P, Q, R, T i
	var V, W, e, X, n, Y, o, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, q, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw j
	_, _, _, _, _, _, _, _, _, _, _, _ = y, A, G, J, K, N, P, R, X, ag, aq, as
	r = m.G0
	b = r - 160
	m.G0 = b
	c = Fn15420(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+-12)), 0, 4)))
	f = Fn8417(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = c + w
	y = Fn8422(m, b+12, g+28)
	a = m.M
	Fn8064(m, b, g, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn8423(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	if d == 0 {
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	m.T0[D].(func(*base.Module, i, i))(m, d, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	k = b + 156
	l = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = h
	if h == 17640232 {
		goto e
	}
	J = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(1))))
e:
	K = Fn8424(m, l, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn8423(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = Fn8423(m, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn8123(m, c, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15195(m, b, c+4, b+156)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto f
	}
	n = b
g:
	Y = *I(p.Add(a, v(u(b))+4))
	if e < 0 {
		goto h
	}
	o = e
i:
	Z = Fn9639(m, l0, n, o)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	ai = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < ai {
		goto k
	}
	aj = *I(p.Add(a, u(b)))
	ak = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
k:
	q = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	*I(p.Add(a, u(c))) = q
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q+-12)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+al)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 9686584
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if -1 < an {
		goto l
	}
	ao = *I(p.Add(a, v(u(c))+36))
	ap = *I(p.Add(a, v(u(c))+44))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
l:
	*I(p.Add(a, v(u(c))+4)) = 9686480
	aq = Fn8423(m, c+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	as = Fn8075(m, c+56)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 160
		return Z
	}
b:
	return 0
a:
	af = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ag = Fn15421(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto b
c:
	F = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	G = Fn8423(m, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	{
		m.ExcTag = u(F)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
j:
	ab = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ac {
		goto m
	}
	ad = *I(p.Add(a, u(b)))
	ae = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, ad, ae&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
f:
	n = W
	goto g
h:
	o = Y
	goto i
}
func Fn58953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var R, b, c, r, s, t, w, S, T, d, x, y, z, g, U, V i
	var W, X, h, Y, Z, k, aa, ab, A, e, f, C, D, E, l, ac i
	var n, ad, F, G, K, L, N, O, P, o, Q, q, ae, af i
	var ag, ah j
	R = m.G0
	b = R - 32
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	r = 24
	s = 65280
	t = 8
	if l3 != c<<(uint(r)%32)|c&s<<(uint(t)%32)|(i(u(c)>>(uint(t)%32))&s|i(u(c)>>(uint(r)%32))) {
		goto c
	}
	w = l2 + l4
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 31, 1))))
	T = i(*B(p.Add(a, v(u(w))+30)))
	if S|T != 0 {
		q = 0
		goto b
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 50, 4)))
	x = 24
	y = 65280
	z = 8
	g = d<<(uint(x)%32) | d&y<<(uint(z)%32) | (i(u(d)>>(uint(z)%32))&y | i(u(d)>>(uint(x)%32)))
	if g == -1 {
		goto d
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 54, 1))))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 55, 1))))
	if u(U<<8|V) <= 37 {
		goto e
	}
d:
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u((X+-1)&(l2+50)) <= 37 {
		goto f
	}
	if g == -1 {
		q = W
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
	*I(p.Add(a, v(u(b))+16)) = l0
	if l5 != 1 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 142
	*I(p.Add(a, v(u(b))+24)) = 501171
	ag = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = ag
	h = 0
	Y = Fn53750(m, b+16, l1, 1, h, h, b, l6, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	A = Y
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 184, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	C = 24
	D = 65280
	E = 8
	if l3 != f<<(uint(C)%32)|f&D<<(uint(E)%32)|(i(u(f)>>(uint(E)%32))&D|i(u(f)>>(uint(C)%32))) {
		L = 56
		goto i
	}
	l = e + l4
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 18, 1))))
	n = 8
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 19, 1))))
	F = ac<<(uint(n)%32) | ad
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 30, 2))))
	K = G<<(uint(n)%32) | i(u(G)>>(uint(n)%32))
	if K&65535 != 0 {
		P = K
		o = F
		goto j
	}
	L = F
i:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 42, 2))))
	O = 8
	P = N<<(uint(O)%32) | i(u(N)>>(uint(O)%32))
	o = L
j:
	if o == P&65535 {
		goto k
	}
	Q = e + o
l:
	q = Q
b:
	m.G0 = b + 32
	return q
f:
	Fn58989(m, 1009765, 500625, 83)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn58989(m, 1009710, 500625, 82)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 127
	*I(p.Add(a, v(u(b))+24)) = 501171
	ah = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = ah
	k = 0
	aa = Fn53750(m, b+16, l1, 2, k, k, b+8, l6, k)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		A = aa
		goto h
	}
a:
	return 0
k:
	Q = 0
	goto l
}
func Fn59242(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, z, c, A, C, D, e, q, E, F, G, K, L, N, O, P i
	var Q, R, d, S, r, T, U, s, t, w, V, W, X, Y, g, Z i
	var aa, ab, ac, ad, f, ae, x, af, ag, ah, ai, aj, k, ak, al, y i
	var am, an, ao, l, ap, aq, ar, as, n, at, au j
	_, _, _ = V, ai, ak
	o = 0
	z = m.G0
	c = z - 64
	m.G0 = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if o < C {
		y = o
		goto f
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	D = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	E = *I(p.Add(a, v(u(e))+28))
	if E < q {
		goto g
	}
	an = *J(p.Add(a, v(u(e))+32))
	l = an + base.I64_extend_i32_s(q)
h:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8)))
	L = *I(p.Add(a, v(u(l0))+52))
	N = *I(p.Add(a, v(u(l0))+48))
	aq = *J(p.Add(a, v(u(l0))+40))
	ar = *J(p.Add(a, v(u(l0))+32))
	O = i(*B(p.Add(a, v(u(l0))+26)))
	P = i(*B(p.Add(a, v(u(l0))+25)))
	Q = i(*B(p.Add(a, v(u(l0))+24)))
	R = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(R)
	*I(p.Add(a, u(c))) = 11515044
	d = l0 + 56
	Fn59214(m, l0, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if r != 94 {
		s = r
		t = 0
		goto i
	}
	Fn59214(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *I(p.Add(a, u(d)))
	s = U
	t = 1
i:
	w = s
j:
	V = Fn60361(m, c, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn59214(m, l0, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = i(*B(p.Add(a, v(u(l0))+60)))
	if Y != 0 {
		goto b
	}
	g = *I(p.Add(a, u(d)))
	if g == -1 {
		goto b
	}
	if g != 58 {
		w = g
		goto j
	}
	Fn59214(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(d)))
	if aa != 93 {
		goto b
	}
	ab = Fn59244(m, l0, c, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
d:
	ak = Fn60353(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	y = k
f:
	m.G0 = c + 64
	return y
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 40, 4)))
	ao = m.T0[G].(func(*base.Module, i) j)(m, e)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		l = ao
		goto h
	}
c:
	return 0
a:
	ah = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = Fn60353(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto c
b:
	*J(p.Add(a, v(u(l0))+56)) = ap
	*I(p.Add(a, v(u(l0))+52)) = L
	*I(p.Add(a, v(u(l0))+48)) = N
	*J(p.Add(a, v(u(l0))+40)) = aq
	*J(p.Add(a, v(u(l0))+32)) = ar
	*B(p.Add(a, v(u(l0))+26)) = b(O)
	*B(p.Add(a, v(u(l0))+25)) = b(P)
	*B(p.Add(a, v(u(l0))+24)) = b(Q)
	*J(p.Add(a, v(u(l0))+16)) = am
	ad = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	as = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	n = l - as
	if n < 0 {
		goto e
	}
	at = j(*I(p.Add(a, v(u(f))+28)))
	if at <= n {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	x = base.I32_wrap_i64(n)
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(ae+x<<1)), 0, 2))))
	if !(56319 < u(af)) {
		*I(p.Add(a, v(u(f))+40)) = x
		k = 0
		goto d
	}
e:
	Fn60583(m, f, l)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	k = 0
	goto d
}
func Fn59300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, r, c, s, J, t, K, L, N, O, P, d, w, x, f i
	var g, Q, R, h, S, y, T, U, z, A, V, C, W, X, Y, Z i
	var aa, e, D, E, j, l, ab, ac, n, ad, F, ae, af, G, o i
	q = 0
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if q < H {
		o = q
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 <= r {
		o = 1
		goto b
	}
	if l2 != 0 {
		goto i
	}
	c = r + l1
j:
	if c <= l1 {
		goto c
	}
	if c < 1 {
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	J = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if t == J {
		goto k
	}
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	L = m.T0[t].(func(*base.Module, i, i) i)(m, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = L
l:
	if d == 0 {
		goto c
	}
	if s < 0 {
		goto f
	}
	w = s + 1
	x = *I(p.Add(a, v(u(l0))+4))
	if w < x {
		goto m
	}
	f = x
n:
	if f < c {
		goto o
	}
	g = c
p:
	if g == 0 {
		goto f
	}
	Q = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, d, Q, g)
f:
	R = i(*B(p.Add(a, v(u(l0))+8)))
	if R == 0 {
		goto d
	}
	h = *I(p.Add(a, u(l0)))
	if h == 11206224 {
		goto d
	}
	S = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if y == S {
		goto q
	}
	T = *I(p.Add(a, k[36]))
	m.T0[y].(func(*base.Module, i, i))(m, T, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	z = 1
	*B(p.Add(a, v(u(l0))+8)) = b(z)
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, u(l0))) = d
	return z
b:
	return o
c:
	if l1 < 1 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	V = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if C == V {
		goto r
	}
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	X = m.T0[C].(func(*base.Module, i, i) i)(m, W, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
s:
	if e == 0 {
		goto g
	}
	if A < 0 {
		goto h
	}
	D = A + 1
	E = *I(p.Add(a, v(u(l0))+4))
	if D < E {
		goto t
	}
	j = E
u:
	if j < l1 {
		goto v
	}
	l = l1
w:
	if l == 0 {
		goto h
	}
	ab = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, e, ab, l)
h:
	ac = i(*B(p.Add(a, v(u(l0))+8)))
	if ac == 0 {
		goto e
	}
	n = *I(p.Add(a, u(l0)))
	if n == 11206224 {
		goto e
	}
	ad = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if F == ad {
		goto x
	}
	ae = *I(p.Add(a, k[36]))
	m.T0[F].(func(*base.Module, i, i))(m, ae, n)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
e:
	G = 1
	*B(p.Add(a, v(u(l0))+8)) = b(G)
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = e
	return G
i:
	c = l2
	goto j
k:
	O = Fn9055(m, c)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		d = O
		goto l
	}
a:
	return 0
m:
	f = w
	goto n
o:
	g = f
	goto p
q:
	Fn9058(m, h)
	a = m.M
	goto d
g:
	*I(p.Add(a, u(l3))) = 7
	o = 0
	goto b
r:
	Z = Fn9055(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
	goto s
t:
	j = D
	goto u
v:
	l = j
	goto w
x:
	Fn9058(m, n)
	a = m.M
	goto e
}
func Fn60237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, n, w, b, o, Y, f, d, Z, g, x, y, q, aa, h, j i
	var z, c, ab, ac, ad, A, r, ae, af, ag, ah, C, D, e, E, F i
	var ai, G, s, H, K, L, N, O, P, aj, Q, R, ak, al, am, an i
	var S, T, ao, U, ap, V, aq, W, ar, l, as, X, at, au i
	_ = aa
	t = 0
	if t < l1 {
		goto g
	}
	n = t
h:
	w = 1114111
	if n < w {
		goto i
	}
	b = w
j:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b < Y {
		c = 0
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = f + -1
	if f < 2 {
		c = d
		goto b
	}
	if f == 2 {
		c = d
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(o+f<<2+-8)), 0, 4)))
	if Z <= b {
		c = d
		goto b
	}
	g = i(u(d) >> 1)
	x = d
	y = 0
k:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+g<<2)), 0, 4)))
	aa = base.B2i32(b < q)
	if b < q {
		goto l
	}
	h = g
m:
	if b < q {
		goto n
	}
	j = x
o:
	z = i(u(h+j) >> 1)
	if h != z {
		g = z
		x = j
		y = h
		goto k
	}
	c = j
b:
	if c&1 != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if ab|ac != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, v(u(l0))+20)))
	if ad&1 != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+8))
	r = A + c<<2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if b != ae+-1 {
		goto p
	}
	*I(p.Add(a, u(r))) = b
	if l1 < 1114111 {
		e = A
		goto q
	}
	af = *I(p.Add(a, v(u(l0))+16))
	ag = Fn60235(m, l0, af+1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag == 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = C + 1
	D = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+C<<2)), 0, 4))) = 1114112
	e = D
q:
	if c < 1 {
		goto c
	}
	E = e + c<<2
	F = E + -4
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if b != ai {
		goto c
	}
	G = E + 4
	s = *I(p.Add(a, v(u(l0))+16))
	if u(e+s<<2) <= u(G) {
		Q = s
		goto r
	}
	H = 2
	K = c<<(uint(H)%32) + e
	L = K + 8
	N = s<<(uint(H)%32) + e
	if u(N) < u(L) {
		goto s
	}
	O = N
t:
	P = (O-K+-5)&-4 + 4
	if P == 0 {
		goto u
	}
	base.MemoryCopy(m, F, G, P)
u:
	aj = *I(p.Add(a, v(u(l0))+16))
	Q = aj
r:
	*I(p.Add(a, v(u(l0))+16)) = Q + -2
c:
	l = *I(p.Add(a, v(u(l0))+36))
	if l == 0 {
		goto a
	}
	if l == 11206224 {
		goto e
	}
	as = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if X == as {
		goto v
	}
	at = *I(p.Add(a, k[36]))
	m.T0[X].(func(*base.Module, i, i))(m, at, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
e:
	*J(p.Add(a, v(u(l0))+36)) = 0
a:
	return l0
g:
	n = l1
	goto h
i:
	b = n
	goto j
l:
	h = y
	goto m
n:
	j = g
	goto o
p:
	if c < 1 {
		goto f
	}
	R = r + -4
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if b != ak {
		goto f
	}
	*I(p.Add(a, u(R))) = b + 1
	goto c
d:
	return 0
s:
	O = L
	goto t
f:
	al = *I(p.Add(a, v(u(l0))+16))
	am = Fn60235(m, l0, al+2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto d
	}
	if am == 0 {
		goto a
	}
	S = 2
	T = c << (uint(S) % 32)
	ao = *I(p.Add(a, v(u(l0))+16))
	U = (ao - c) << (uint(S) % 32)
	if U == 0 {
		goto w
	}
	ap = *I(p.Add(a, v(u(l0))+8))
	V = ap + T
	base.MemoryCopy(m, V+8, V, U)
w:
	aq = *I(p.Add(a, v(u(l0))+8))
	W = aq + T
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(W+4)), 0, 4))) = b + 1
	ar = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, v(u(l0))+16)) = ar + 2
	goto c
v:
	Fn9058(m, l)
	a = m.M
	goto e
}
func Fn61872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, n, o, t, w, x, q, y, e, z, f, c, A, B, C, D i
	var E, F, G, r, H, g, K, h, d, L, N, O, P, Q, R, af i
	var S, T, s, ag, k, U, ah i
	var V, ai, W, X, Y, aj, ak, al, Z, aa, am, ab, ac, an, ao, ap j
	var ad, ae, aq, l j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		V = 0
		o = n
		t = b
		for {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
			W = ai + V
			w = t + -1
			if w != 0 {
				V = W
				o = o + 32
				t = w
				continue
			}
			break
			break
		}
		if W == 0 {
		} else {
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
			if x == 0 {
			} else {
				q = *I(p.Add(a, u(l1)))
				if q == 0 {
				} else {
					if u(b) < u(q) {
						y = b
					} else {
						y = q
					}
					e = 0
					z = y
					for {
						f = n + e
						X = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
						Y = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
						if X|Y == 0 {
						} else {
							c = x + e
							aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
							*J(p.Add(a, u(c))) = aj + X
							A = c + 8
							ak = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
							*J(p.Add(a, u(A))) = ak + Y
							B = 16
							C = c + B
							al = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
							Z = *J(p.Add(a, base.MemoryEA(m, v(u(f+B)), 0, 8)))
							if v(al+-1) < v(Z) {
							} else {
								*J(p.Add(a, u(C))) = Z
							}
							D = 24
							aa = *J(p.Add(a, base.MemoryEA(m, v(u(f+D)), 0, 8)))
							E = c + D
							am = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
							if v(aa) <= v(am) {
							} else {
								*J(p.Add(a, u(E))) = aa
							}
						}
						F = z + -1
						if F != 0 {
							e = e + 32
							z = F
							continue
						}
						break
						break
					}
				}
			}
			G = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
			if G == 0 {
			} else {
				r = *I(p.Add(a, u(l2)))
				if r == 0 {
				} else {
					if u(b) < u(r) {
						H = b
					} else {
						H = r
					}
					g = 0
					K = H
					for {
						h = n + g
						ab = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
						ac = *J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8)))
						if ab|ac == 0 {
						} else {
							d = G + g
							an = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
							*J(p.Add(a, u(d))) = an + ab
							L = d + 8
							ao = *J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8)))
							*J(p.Add(a, u(L))) = ao + ac
							N = 16
							O = d + N
							ap = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
							ad = *J(p.Add(a, base.MemoryEA(m, v(u(h+N)), 0, 8)))
							if v(ap+-1) < v(ad) {
							} else {
								*J(p.Add(a, u(O))) = ad
							}
							P = 24
							ae = *J(p.Add(a, base.MemoryEA(m, v(u(h+P)), 0, 8)))
							Q = d + P
							aq = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
							if v(ae) <= v(aq) {
							} else {
								*J(p.Add(a, u(Q))) = ae
							}
						}
						R = K + -1
						if R != 0 {
							g = g + 32
							K = R
							continue
						}
						break
						break
					}
				}
			}
			af = *I(p.Add(a, u(l0)))
			if af == 0 {
			} else {
				S = 0
				T = S
				s = S
				for {
					ag = *I(p.Add(a, v(u(l0))+4))
					k = ag + s
					l = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = l
					U = T + 1
					ah = *I(p.Add(a, u(l0)))
					if u(U) < u(ah) {
						T = U
						s = s + 32
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn62195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, H, c, h, K, L, N, O, P, o, q, f, r, Q, R, S i
	var T, U, V, W, e, s, X, Y, Z, t, aa, ab, ac, ad, w, x i
	var g, l, ae, y, af, ag, ah, ai, d, n, aj, ak, z, A, C, al i
	var am, D, E, an, ao, ap i
	var aq, ar, F, as j
	_, _, _, _, _ = G, N, P, ak, an
	G = 0
	H = m.G0
	c = H - 80
	m.G0 = c
	h = l0 + 211244
	K = *I(p.Add(a, base.MemoryEA(m, 0, 17906804, 4)))
	L = *I(p.Add(a, k[37]))
	N = Fn62196(m, h, (K-L)>>4+1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296072, 4))) = l1
	P = 0
	o = *I(p.Add(a, k[37]))
	q = *I(p.Add(a, k[38]))
	if o == q {
		goto c
	}
	f = o
d:
	r = 8
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = aq
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ar
	Q = Fn62194(m, l0, c, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if S != 7 {
		goto e
	}
	T = *I(p.Add(a, v(u(c))+4))
	U = *I(p.Add(a, u(c)))
	Fn62197(m, l0, T, U, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	w = f + 16
	if w != q {
		f = w
		goto d
	}
c:
	x = *I(p.Add(a, v(u(l0))+v(k[39])))
	g = *I(p.Add(a, v(u(l0))+v(k[40])))
	if g < 0 {
		goto f
	}
	l = g
g:
	ae = *I(p.Add(a, v(u(l0))+v(k[41])))
	if -1 < g {
		goto h
	}
	y = ae
i:
	if l != y {
		d = g
		n = x
		goto j
	}
	af = Fn62196(m, h, l<<1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto k
	}
	ah = *I(p.Add(a, v(u(l0))+v(k[39])))
	ai = *I(p.Add(a, v(u(l0))+v(k[40])))
	d = ai
	n = ah
j:
	aj = *I(p.Add(a, v(u(l0))+v(k[42])))
	ak = base.B2i32(d < 0)
	if d < 0 {
		goto l
	}
	z = l0 + 211252
m:
	if d < 0 {
		goto n
	}
	A = d
o:
	C = z + A<<4
	if d < 0 {
		goto p
	}
	*I(p.Add(a, v(u(l0))+v(k[40]))) = d + 1
q:
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(C+8)), 0, 8))) = F
k:
	al = 0
	as = *J(p.Add(a, base.MemoryEA(m, 0, 17906816, 8)))
	*J(p.Add(a, v(u(l0))+v(k[43]))) = as
	am = *I(p.Add(a, v(u(l0))+v(k[39])))
	D = *I(p.Add(a, v(u(l0))+v(k[40])))
	if D < al {
		goto r
	}
	E = D
s:
	an = Fn62199(m, l0+32, E)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		ap = 1
		*B(p.Add(a, v(u(l0))+v(k[44]))) = b(ap)
		m.G0 = c + 80
		return
	}
a:
	return
e:
	W = *I(p.Add(a, u(c)))
	e = 0
t:
	if e == 64 {
		goto u
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(W+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+16+e)), 0, 1))) = b(s)
	if s != 0 {
		e = e + 1
		goto t
	}
u:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 79, 1))) = b(X)
	Y = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 12, 4)))
	t = c + 16
	aa = Fn9478(m, t)
	a = m.M
	ab = Fn52155(m, Z, t, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = ab
	Fn62198(m, h, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
f:
	l = x
	goto g
h:
	y = 200
	goto i
l:
	z = aj
	goto m
n:
	A = n
	goto o
p:
	*I(p.Add(a, v(u(l0))+v(k[39]))) = n + 1
	goto q
r:
	E = am
	goto s
}
func Fn63743(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, s, P, t, Q, d, w, e, R, x, f, S, y, T, V i
	var g, W, X, z, A, Y, Z, o, aa, ab, ac, h, c, ad, C, ae i
	var q, D, af, E, F, G, r, H, ag, l, ah, J, ai, aj, ak, al i
	var am, an, ao, ap, n, K, aq, ar, L, as, N, at, au i
	var av j
	_, _, _, _, _, _ = V, ak, am, ao, as, at
	O = m.G0
	b = O - 32
	m.G0 = b
	s = Fn63744(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3640, 4)))
	*I(p.Add(a, v(u(l0))+3632)) = t
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3644, 4)))
	d = t
	w = Q
g:
	*I(p.Add(a, v(u(l0))+3636)) = w
	if u(d) <= 255 {
		goto h
	}
	N = 137
i:
	at = Fn28279(m, s)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		m.G0 = b + 32
		return N
	}
a:
	return 0
d:
	*I(p.Add(a, v(u(l0))+3644)) = L
	as = Fn9550(m, f)
	a = m.M
	N = 0
	goto i
j:
	aq = *I(p.Add(a, v(u(l0))+3632))
	*I(p.Add(a, v(u(l0))+3640)) = aq
	ar = *I(p.Add(a, v(u(l0))+3636))
	L = ar + 1
	goto d
h:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d<<2)), 18381868, 4)))
	if e == 0 {
		n = d
		goto b
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1710, 1))))
	if R == 0 {
		n = d
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 7988, 4)))
	if x == 0 {
		n = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 268
	*I(p.Add(a, v(u(b))+4)) = 508796
	f = x + 1140
	*I(p.Add(a, u(b))) = f
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if S&15 != 0 {
		goto k
	}
	y = 0
	T = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(y), base.Ui32(i(10))))
	if T == y {
		goto l
	}
k:
	V = Fn9547(m, f, 0)
	a = m.M
l:
	g = *I(p.Add(a, v(u(e))+v(k[14])))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 8412, 1))))
	if W != 1 {
		goto m
	}
	X = *I(p.Add(a, v(u(g))+v(k[45])))
	z = *I(p.Add(a, v(u(g))+v(k[46])))
	if z < 0 {
		goto n
	}
	A = z
o:
	o = A
p:
	if o == 0 {
		goto q
	}
	aa = *I(p.Add(a, v(u(l0))+3636))
	h = aa
r:
	if u(o) <= u(h) {
		goto s
	}
	c = *I(p.Add(a, v(u(e))+v(k[14])))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8412, 1))))
	if ad != 1 {
		goto t
	}
	C = 0
	ae = *I(p.Add(a, v(u(c))+v(k[45])))
	q = *I(p.Add(a, v(u(c))+v(k[46])))
	if q < C {
		goto u
	}
	D = q
v:
	if u(D) <= u(h) {
		l = C
		goto c
	}
	af = *I(p.Add(a, v(u(c))+v(k[47])))
	if q < 0 {
		goto w
	}
	E = c + 8272
x:
	H = E
y:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(H+h<<2)), 0, 4)))
	l = ag
c:
	if l != 0 {
		goto e
	}
	ah = *I(p.Add(a, v(u(l0))+3636))
	J = ah + 1
	*I(p.Add(a, v(u(l0))+3636)) = J
	h = J
	goto r
b:
	K = n + 1
	*I(p.Add(a, v(u(l0))+3632)) = K
	d = K
	w = 0
	goto g
m:
	Y = *I(p.Add(a, v(u(g))+v(k[48])))
	Z = *I(p.Add(a, v(u(g))+v(k[49])))
	o = (Y - Z) >> 2
	goto p
n:
	A = X
	goto o
s:
	ao = Fn9550(m, f)
	a = m.M
	ap = *I(p.Add(a, v(u(l0))+3632))
	n = ap
	goto b
f:
	aj = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = Fn12971(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn28279(m, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
q:
	Fn63745(m, l0, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto f
	}
	ac = *I(p.Add(a, v(u(l0))+3632))
	*I(p.Add(a, v(u(l0))+3640)) = ac + 1
	L = 0
	goto d
e:
	Fn63746(m, l0, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto f
	}
	goto j
t:
	F = 0
	G = *I(p.Add(a, v(u(c))+v(k[48])))
	r = *I(p.Add(a, v(u(c))+v(k[49])))
	if G == r {
		l = F
		goto c
	}
	if u((G-r)>>2) <= u(h) {
		l = F
		goto c
	}
	H = r
	goto y
u:
	D = ae
	goto v
w:
	E = af
	goto x
	goto e
}
func Fn64097(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, R, S, y, n, o, z, T, V, c, W, A, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, C, ak, f, al, D, am, q i
	var d, E, an, ao, ap, aq, F, ar, G, e, H, r, K, as, at, L i
	var N, au, g, av, O, s, aw, ax, ay, t, az, h, aA, P, aB, w i
	var Q, aC, x, aD, aE i
	var aF j
	_, _ = al, aA
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297232, 4)))
	*I(p.Add(a, v(u(l0))+v(k[50]))) = l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297236, 4)))
	*I(p.Add(a, v(u(l0))+v(k[51]))) = R
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(S) <= u(l) {
		goto b
	}
	y = l0 + 64
	n = l
g:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>6)&67108860, i(18574988), 4)))))
	if o == 0 {
		goto b
	}
	z = n & 255
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(T) <= u(z) {
		goto b
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = V + z*3904
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if W&3 != 2 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297240, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, A, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+40))
	if c != ab {
		goto h
	}
	ac = i(*B(p.Add(a, v(u(l0))+v(k[52]))))
	if ac&1 != 0 {
		goto i
	}
h:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if ad&3 != 2 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3752, 4)))
	if ae == 0 {
		goto a
	}
	af = 0
	*B(p.Add(a, v(u(l0))+v(k[53]))) = b(af)
	ag = *I(p.Add(a, v(u(l0))+24))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, l0+24, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		goto a
	}
i:
	C = *I(p.Add(a, v(u(l0))+v(k[51])))
	ak = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	al = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	D = f
k:
	if u(D) <= u(C) {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto l
	}
	q = y
m:
	if q == 0 {
		goto a
	}
	d = q + C*1056
n:
	E = *I(p.Add(a, v(u(l0))+v(k[54])))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, E, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		goto d
	}
	F = 134
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1052, 1))))
	if ar != 1 {
		s = F
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[55]))) = aF
	e = *I(p.Add(a, v(u(d))+4))
	H = 64
	if u(e) < u(H) {
		goto o
	}
	r = H
p:
	*I(p.Add(a, v(u(l0))+v(k[56]))) = r
	K = l0 + 296120
	if e == 0 {
		L = r
		goto q
	}
	if e == 0 {
		goto r
	}
	as = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, K, as, e)
r:
	at = *I(p.Add(a, v(u(l0))+v(k[56])))
	L = at
q:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))) = b(N)
	au = *I(p.Add(a, v(u(d))+1048))
	g = *I(p.Add(a, v(u(d))+1036))
	if g == N {
		goto f
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+296192, d+8, g)
f:
	*I(p.Add(a, v(u(l0))+v(k[57]))) = au
	*I(p.Add(a, v(u(l0))+v(k[58]))) = g
	if G&3 != 2 {
		s = F
		goto e
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if G == av {
		goto s
	}
	O = 134
t:
	s = O
e:
	if s != 0 {
		goto d
	}
	aw = *I(p.Add(a, v(u(l0))+v(k[50])))
	*I(p.Add(a, v(u(l0))+v(k[59]))) = aw
	ax = *I(p.Add(a, v(u(l0))+v(k[51])))
	*I(p.Add(a, v(u(l0))+v(k[60]))) = ax + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[51]))) = 0
	aE = *I(p.Add(a, v(u(l0))+v(k[50])))
	*I(p.Add(a, v(u(l0))+v(k[50]))) = aE + 1
	return 137
a:
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[51]))) = Q
	aC = *I(p.Add(a, v(u(l0))+v(k[50])))
	x = aC + 1
	*I(p.Add(a, v(u(l0))+v(k[50]))) = x
	aD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18574848), 4)))))
	if u(x) < u(aD) {
		n = x
		goto g
	}
	goto b
c:
	return 0
j:
	D = ak
	goto k
l:
	q = am
	goto m
d:
	ay = *I(p.Add(a, v(u(l0))+v(k[51])))
	t = ay + 1
	*I(p.Add(a, v(u(l0))+v(k[51]))) = t
	az = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	aA = base.B2i32(h < 0)
	if h < 0 {
		goto u
	}
	P = h
v:
	if u(P) <= u(t) {
		goto a
	}
	aB = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto w
	}
	w = y
x:
	if w != 0 {
		d = w + t*1056
		goto n
	}
	goto a
o:
	r = e
	goto p
s:
	O = 0
	goto t
u:
	P = az
	goto v
w:
	w = aB
	goto x
}
func Fn64341(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, R, S, y, n, o, z, T, V, c, W, A, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, C, ak, f, al, D, am, q i
	var d, E, an, ao, ap, aq, F, ar, G, e, H, r, K, as, L, N i
	var at, g, au, O, s, av, aw, ax, t, ay, h, az, P, aA, w, Q i
	var aB, x, aC, aD i
	var aE j
	_, _ = al, az
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004480, 4)))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = l
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004484, 4)))
	*I(p.Add(a, v(u(l0))+v(k[62]))) = R
	S = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574848), 4)))))
	if u(S) <= u(l) {
		goto b
	}
	y = l0 + 64
	n = l
g:
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(u(n)>>6)&67108860, i(18574988), 4)))))
	if o == 0 {
		goto b
	}
	z = n & 255
	T = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(72), 4)))))
	if u(T) <= u(z) {
		goto b
	}
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(68), 4)))))
	c = V + z*3904
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if W&3 != 2 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004488, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i) i)(m, A, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	if Z == 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+40))
	if c != ab {
		goto h
	}
	ac = i(*B(p.Add(a, v(u(l0))+v(k[63]))))
	if ac&1 != 0 {
		goto i
	}
h:
	ad = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if ad&3 != 2 {
		goto a
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 3752, 4)))
	if ae == 0 {
		goto a
	}
	af = 1
	*B(p.Add(a, v(u(l0))+v(k[64]))) = b(af)
	ag = *I(p.Add(a, v(u(l0))+24))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 28, 4)))
	ai = m.T0[ah].(func(*base.Module, i, i) i)(m, l0+24, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai != 0 {
		goto a
	}
i:
	C = *I(p.Add(a, v(u(l0))+v(k[62])))
	ak = *I(p.Add(a, v(u(l0))+68))
	f = *I(p.Add(a, v(u(l0))+60))
	al = base.B2i32(f < 0)
	if f < 0 {
		goto j
	}
	D = f
k:
	if u(D) <= u(C) {
		goto a
	}
	am = *I(p.Add(a, v(u(l0))+64))
	if f < 0 {
		goto l
	}
	q = y
m:
	if q == 0 {
		goto a
	}
	d = q + C*4592
n:
	E = *I(p.Add(a, v(u(l0))+v(k[65])))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i) i)(m, E, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if ap == 0 {
		goto d
	}
	F = 134
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4584, 1))))
	if ar != 1 {
		s = F
		goto e
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 504, 8)))
	*J(p.Add(a, v(u(l0))+v(k[66]))) = aE
	e = *I(p.Add(a, v(u(d))+68))
	H = 64
	if u(e) < u(H) {
		goto o
	}
	r = H
p:
	*I(p.Add(a, v(u(l0))+v(k[67]))) = r
	K = l0 + 1003368
	if e == 0 {
		L = r
		goto q
	}
	if e == 0 {
		goto r
	}
	base.MemoryCopy(m, K, d, e)
r:
	as = *I(p.Add(a, v(u(l0))+v(k[67])))
	L = as
q:
	N = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K+L)), 0, 1))) = b(N)
	at = *I(p.Add(a, v(u(d))+1112))
	g = *I(p.Add(a, v(u(d))+1100))
	if g == N {
		goto f
	}
	if g == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+1003440, d+72, g)
f:
	*I(p.Add(a, v(u(l0))+v(k[68]))) = at
	*I(p.Add(a, v(u(l0))+v(k[69]))) = g
	if G&3 != 2 {
		s = F
		goto e
	}
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if G == au {
		goto s
	}
	O = 134
t:
	s = O
e:
	if s != 0 {
		goto d
	}
	av = *I(p.Add(a, v(u(l0))+v(k[61])))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = av
	aw = *I(p.Add(a, v(u(l0))+v(k[62])))
	*I(p.Add(a, v(u(l0))+v(k[71]))) = aw + 1
	return 0
b:
	*I(p.Add(a, v(u(l0))+v(k[62]))) = 0
	aD = *I(p.Add(a, v(u(l0))+v(k[61])))
	*I(p.Add(a, v(u(l0))+v(k[61]))) = aD + 1
	return 137
a:
	Q = 0
	*I(p.Add(a, v(u(l0))+v(k[62]))) = Q
	aB = *I(p.Add(a, v(u(l0))+v(k[61])))
	x = aB + 1
	*I(p.Add(a, v(u(l0))+v(k[61]))) = x
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(18574848), 4)))))
	if u(x) < u(aC) {
		n = x
		goto g
	}
	goto b
c:
	return 0
j:
	D = ak
	goto k
l:
	q = am
	goto m
d:
	ax = *I(p.Add(a, v(u(l0))+v(k[62])))
	t = ax + 1
	*I(p.Add(a, v(u(l0))+v(k[62]))) = t
	ay = *I(p.Add(a, v(u(l0))+68))
	h = *I(p.Add(a, v(u(l0))+60))
	az = base.B2i32(h < 0)
	if h < 0 {
		goto u
	}
	P = h
v:
	if u(P) <= u(t) {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+64))
	if h < 0 {
		goto w
	}
	w = y
x:
	if w != 0 {
		d = w + t*4592
		goto n
	}
	goto a
o:
	r = e
	goto p
s:
	O = 0
	goto t
u:
	P = ay
	goto v
w:
	w = aA
	goto x
}
func Fn64694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aK, b, aL, aM, ab, aN, ac, e, f, A, B, ad, C, ae, af, l i
	var ag, ah, D, ai, n, E, aj, aO, aP, aQ, o, aR, aS, F, ak, x i
	var al, am, aT, q, an, ao, c, aU, ap, aq, G, H, aV, aW, aX, ar i
	var aY, aZ, g, h, K, L, as, N, at, au, r, av, aw, O, ax, ay i
	var P, az, Q, R, a0, s, S, t, a1, a2, T, aA, y, aB, aC, a3 i
	var U, z, a4, w, aD, aE, d, a5, aF, aG, V, W, a6, a7, a8, aH i
	var a9, ba, aI, X, aJ, Y, Z, bb, aa i
	var bc, bd j
	_, _, _ = aO, aV, a6
	aK = m.G0
	b = aK - 16
	m.G0 = b
	aL = *I(p.Add(a, base.MemoryEA(m, 0, 23988040, 4)))
	if aL != 0 {
		goto k
	}
	U = l0
l:
	if U == l1 {
		goto m
	}
	z = U
n:
	Fn64693(m, b+4, 23988032, z+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto o
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	aD = *I(p.Add(a, k[72]))
	if aD != 0 {
		goto p
	}
	aE = 23988036
	V = aE
	W = aE
c:
	*I(p.Add(a, u(b))) = V
	a6 = 23988032
	a7 = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4))) = a7
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = w
	a8 = *I(p.Add(a, base.MemoryEA(m, 23988032, 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	if aH == 0 {
		goto q
	}
	*I(p.Add(a, k[73])) = aH
q:
	a9 = *I(p.Add(a, base.MemoryEA(m, 23988032, 4, 4)))
	Fn13373(m, a9, w)
	a = m.M
	ba = *I(p.Add(a, base.MemoryEA(m, 23988032, 8, 4)))
	*I(p.Add(a, k[74])) = ba + 1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	if aI == 0 {
		goto r
	}
	X = aI
s:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if aJ != 0 {
		X = aJ
		goto s
	}
	aa = X
t:
	if aa != l1 {
		z = aa
		goto n
	}
m:
	m.G0 = b + 16
	return
k:
	aM = 0
	ab = *I(p.Add(a, k[73]))
	*I(p.Add(a, k[73])) = 23988036
	aN = *I(p.Add(a, k[72]))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 4))) = aM
	*J(p.Add(a, k[72])) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 23988032
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	if ac != 0 {
		goto u
	}
	e = ab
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
	ai = 0
x:
	*I(p.Add(a, v(u(b))+8)) = ai
	if l0 == l1 {
		goto d
	}
	n = l0
	E = e
y:
	aj = 16
	aO = Fn9696(m, E+aj, n+aj)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto z
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 8))) = bd
	q = *I(p.Add(a, v(u(b))+12))
	an = *I(p.Add(a, k[72]))
	if an != 0 {
		goto A
	}
	ao = 23988036
	G = ao
	H = ao
e:
	*I(p.Add(a, u(b))) = G
	aV = 23988032
	aW = *I(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4))) = aW
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = q
	aX = *I(p.Add(a, base.MemoryEA(m, 23988032, 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 0, 4)))
	if ar == 0 {
		goto B
	}
	*I(p.Add(a, k[73])) = ar
B:
	aY = *I(p.Add(a, base.MemoryEA(m, 23988032, 4, 4)))
	Fn13373(m, aY, q)
	a = m.M
	aZ = *I(p.Add(a, base.MemoryEA(m, 23988032, 8, 4)))
	*I(p.Add(a, k[74])) = aZ + 1
	g = *I(p.Add(a, v(u(b))+8))
	*I(p.Add(a, v(u(b))+12)) = g
	if g == 0 {
		goto C
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if h != 0 {
		goto D
	}
	ax = 0
E:
	*I(p.Add(a, v(u(b))+8)) = ax
C:
	ay = *I(p.Add(a, v(u(n))+4))
	if ay == 0 {
		goto F
	}
	P = ay
G:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if az != 0 {
		P = az
		goto G
	}
	s = P
H:
	if g == 0 {
		S = s
		goto f
	}
	if s != l1 {
		n = s
		E = g
		goto y
	}
	S = s
f:
	t = b + 4
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn64686(m, a1, a2)
	a = m.M
	T = *I(p.Add(a, v(u(t))+4))
	if T == 0 {
		goto I
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	if aA == 0 {
		aC = T
		goto J
	}
	y = aA
K:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if aB != 0 {
		y = aB
		goto K
	}
	*I(p.Add(a, v(u(t))+4)) = y
	aC = y
J:
	a3 = *I(p.Add(a, u(t)))
	Fn64686(m, a3, aC)
	a = m.M
I:
	U = S
	goto l
u:
	e = ac
	goto v
d:
	S = l0
	goto f
w:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if e != A {
		goto L
	}
	*I(p.Add(a, u(f))) = 0
	B = f
M:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	if ad == 0 {
		D = B
		goto a
	}
	C = ad
N:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	if ae != 0 {
		C = ae
		goto N
	}
	B = C
	goto M
a:
	ai = D
	goto x
L:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = af
	if A == af {
		D = f
		goto a
	}
	l = A
g:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if ag != 0 {
		l = ag
		goto g
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if ah != 0 {
		l = ah
		goto g
	}
	D = l
	goto a
z:
	aQ = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = b + 4
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	Fn64686(m, aR, aS)
	a = m.M
	F = *I(p.Add(a, v(u(o))+4))
	if F == 0 {
		goto O
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	if ak == 0 {
		am = F
		goto P
	}
	x = ak
Q:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if al != 0 {
		x = al
		goto Q
	}
	*I(p.Add(a, v(u(o))+4)) = x
	am = x
P:
	aT = *I(p.Add(a, u(o)))
	Fn64686(m, aT, am)
	a = m.M
O:
	{
		m.ExcTag = u(aQ)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
o:
	return
A:
	c = an
h:
	aU = Fn15126(m, q+16, c+16)
	a = m.M
	if -1 < base.I32_extend8_s(aU) {
		goto R
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if ap != 0 {
		c = ap
		goto h
	}
	G = c
	H = c
	goto e
S:
	G = c
	H = c + 4
	goto e
R:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if aq != 0 {
		c = aq
		goto h
	}
	goto S
D:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if g != K {
		goto T
	}
	*I(p.Add(a, u(h))) = 0
	L = h
U:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	if as == 0 {
		O = L
		goto b
	}
	N = as
V:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if at != 0 {
		N = at
		goto V
	}
	L = N
	goto U
b:
	ax = O
	goto E
T:
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = au
	if K == au {
		O = h
		goto b
	}
	r = K
i:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if av != 0 {
		r = av
		goto i
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if aw != 0 {
		r = aw
		goto i
	}
	O = r
	goto b
F:
	Q = n
W:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if Q != a0 {
		Q = R
		goto W
	}
	s = R
	goto H
p:
	d = aD
j:
	a5 = Fn15126(m, w+16, d+16)
	a = m.M
	if -1 < base.I32_extend8_s(a5) {
		goto X
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if aF != 0 {
		d = aF
		goto j
	}
	V = d
	W = d
	goto c
Y:
	V = d
	W = d + 4
	goto c
X:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if aG != 0 {
		d = aG
		goto j
	}
	goto Y
r:
	Y = z
Z:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	if Y != bb {
		Y = Z
		goto Z
	}
	aa = Z
	goto t
}
func Fn65142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, e, t, w, x, y, f, z, A, C, k, D, E, l, F i
	var G, c, H, K, L, N, O, P, n, g, Q, o, R, T, V, W i
	var X, q, Y, Z, aa, ab, ac, h i
	var ad, ae, r, af j
	_ = N
	s = m.G0
	d = s - 208
	m.G0 = d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if e == 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		h = 1
		goto b
	}
	f = *I(p.Add(a, v(u(l1))+24))
	if f == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 16, 4)))
	m.T0[A].(func(*base.Module, i))(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
f:
	*I(p.Add(a, v(u(l1))+24)) = 0
e:
	k = Fn9012(m, 280)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	E = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn22747(m, k, l, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 8))) = r
	*I(p.Add(a, u(c))) = 10271400
	n = 18399584
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4))) = n
	*I(p.Add(a, v(u(c))+232)) = n
	g = 0
	*I(p.Add(a, v(u(c))+228)) = g
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 272, 1))) = b(Q)
	*I(p.Add(a, v(u(c))+268)) = g
	*I(p.Add(a, v(u(c))+260)) = 4192
	*I(p.Add(a, v(u(l1))+24)) = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 1620, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+256)), 0, 1))) = b(g)
	*J(p.Add(a, v(u(c))+248)) = r
	*I(p.Add(a, v(u(c))+244)) = o
	*I(p.Add(a, v(u(c))+240)) = o
	R = *I(p.Add(a, base.MemoryEA(m, 0, 17901704, 4)))
	*I(p.Add(a, v(u(c))+264)) = R
	af = j(*U(p.Add(a, u(l1))))
	*J(p.Add(a, v(u(c))+200)) = af
	T = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+92)) = T
	V = i(*B(p.Add(a, v(u(l1))+8)))
	*B(p.Add(a, v(u(c))+88)) = b(V)
	W = *I(p.Add(a, v(u(l1))+12))
	X = i(*S(p.Add(a, v(u(l1))+23)))
	base.MemoryFill(m, d+12, i(0), i(196))
	if X < 0 {
		goto h
	}
	q = l1 + 12
i:
	Y = Fn52009(m, q, 32, 0, d+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+96)) = Y
	aa = Fn22754(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	h = aa
b:
	m.G0 = d + 208
	return h
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
d:
	L = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	if L == 0 {
		goto j
	}
	m.ExcPending = 1
	goto a
g:
	K = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, k, 280)
	a = m.M
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto d
j:
	m.G0 = d
	N = Fn9042(m, i(ae))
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
	h = 1
	goto b
h:
	q = W
	goto i
}
func Fn65251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var af, N, ag, ah, j, d, z, e, O, k, t, P, Q, R, T, A i
	var ai, aj, l, C, D, f, U, n, o, w, q, x, r, b, V, ak i
	var W, al, E, F, X, Y, Z, g, h, s, aa, ab, G, am, H, J i
	var ac, K, y, an, ad, L, ae, ao, c i
	af = 0
	N = *I(p.Add(a, base.MemoryEA(m, 0, 23988280, 4)))
	if N == af {
		goto h
	}
	ag = m.T0[N].(func(*base.Module, i) i)(m, l7)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if ag != 0 {
		goto b
	}
h:
	j = l0
	d = l2
	z = -1
i:
	if d == l3 {
		W = j
		goto e
	}
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	O = base.B2i32(l5 == e)
	if l6 == e {
		n = j
		o = d
		w = e
		q = z
		x = O
		goto c
	}
	if l5 == e {
		n = j
		o = d
		w = e
		q = z
		x = O
		goto c
	}
	k = j
	t = d
	P = e
j:
	Q = 1
	if k == l1 {
		c = Q
		goto a
	}
	R = t + 1
	if R == l3 {
		goto k
	}
	T = R
l:
	if l4 == P {
		goto m
	}
	A = t
n:
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if ai != aj {
		c = Q
		goto a
	}
	l = A + 1
	if l == l3 {
		goto o
	}
	C = 1
	D = k + C
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	U = base.B2i32(l5 == f)
	if l6 == f {
		n = D
		o = l
		w = f
		q = C
		x = U
		goto c
	}
	if l5 == f {
		n = D
		o = l
		w = f
		q = C
		x = U
		goto c
	}
	k = D
	t = l
	P = f
	goto j
b:
	return -1
d:
	return 0
a:
	return c
p:
	Y = 0
	Z = F + 1
	if Z == l3 {
		c = Y
		goto a
	}
	g = E
	h = Z
q:
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if l6 == s {
		aa = g
		goto r
	}
	if l5 != s {
		goto s
	}
	if g == l1 {
		goto b
	}
	aa = g + 1
r:
	ab = h + 1
	if ab == l3 {
		c = Y
		goto a
	}
	g = aa
	h = ab
	goto q
f:
	if l6 != base.I32_extend8_s(X) {
		j = E
		d = F
		z = q
		goto i
	}
	goto p
t:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	E = r + 1
	F = b
	X = al
	goto f
e:
	return base.B2i32(W != l1)
c:
	if x == 0 {
		E = n
		F = o
		X = w
		goto f
	}
	r = n
	b = o + 1
u:
	if r == l1 {
		c = q
		goto a
	}
	if u(l3) <= u(b) {
		goto v
	}
	V = 1
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if l5 == ak {
		r = r + V
		b = b + V
		goto u
	}
v:
	if b != l3 {
		goto t
	}
	W = r + 1
	goto e
o:
	c = base.B2i32(k+1 != l1)
	goto a
k:
	T = t
	goto l
m:
	A = T
	goto n
s:
	if g == l1 {
		goto b
	}
	if l4 != s&255 {
		H = h
		J = s
		goto g
	}
	G = h + 1
	if G == l3 {
		H = h
		J = s
		goto g
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	H = G
	J = am
g:
	ac = 1
	K = g
w:
	if K == l1 {
		goto b
	}
	y = K
x:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if an == J&255 {
		goto y
	}
	ad = y + 1
	if ad == l1 {
		goto b
	}
	y = ad
	goto x
y:
	L = y + 1
	ae = Fn65251(m, L, l1, H+ac, l3, l4, l5, l6, l7+ac)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	if ae < 1 {
		c = ae
		goto a
	}
	if L == l1 {
		goto b
	}
	K = L
	goto w
}
func Fn65600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, g, d, e, O, y, n, z, o, A, C, h, q, D, P i
	var E, Q, f, k, R, F, r, G, s, J, K, j, t, L, S, N i
	var T, l, w, c, U i
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	b = l1
	g = l2
g:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if e == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if base.I32_extend8_s(e) < 0 {
		goto h
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(e*12)), 14661348, 4)))
	f = b + 1
	k = O
c:
	if base.I32_extend8_s(d) < 0 {
		goto i
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d*12)), 14661348, 4)))
	l = R
	w = g + 1
d:
	if k == l {
		b = f
		g = w
		goto g
	}
	return k - l
b:
	return e - d
a:
	U = Fn9471(m, c, g)
	a = m.M
	return U
h:
	if 223 < u(e) {
		goto j
	}
	if u(e) < 194 {
		c = b
		goto a
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	if y&192 != 128 {
		c = b
		goto a
	}
	h = y&63 | e<<6&1984
	q = 2
e:
	D = b + q
	P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(u(h)>>6)&1020)), 0, 4)))
	if E == 0 {
		f = D
		k = h
		goto c
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(E+h&255*12)), 4, 4)))
	f = D
	k = Q
	goto c
j:
	if 239 < u(e) {
		c = b
		goto a
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 2))))
	if n&49344 != 32896 {
		c = b
		goto a
	}
	z = e << 12 & 61440
	o = z | n<<6&4032
	if u(o) < 2048 {
		c = b
		goto a
	}
	A = o | i(u(n)>>8)&63
	C = 3
	if u(o) < 55296 {
		h = A
		q = C
		goto e
	}
	if u(z) < 57344 {
		c = b
		goto a
	}
	h = A
	q = C
	goto e
i:
	if 223 < u(d) {
		goto k
	}
	if u(d) < 194 {
		c = f
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	if F&192 != 128 {
		c = f
		goto a
	}
	j = F&63 | d<<6&1984
	t = 2
f:
	L = g + t
	S = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(S+i(u(j)>>6)&1020)), 0, 4)))
	if N == 0 {
		l = j
		w = L
		goto d
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(N+j&255*12)), 4, 4)))
	l = T
	w = L
	goto d
k:
	if 239 < u(d) {
		c = f
		goto a
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 2))))
	if r&49344 != 32896 {
		c = f
		goto a
	}
	G = d << 12 & 61440
	s = G | r<<6&4032
	if u(s) < 2048 {
		c = f
		goto a
	}
	J = s | i(u(r)>>8)&63
	K = 3
	if u(s) < 55296 {
		j = J
		t = K
		goto f
	}
	if u(G) < 57344 {
		c = f
		goto a
	}
	j = J
	t = K
	goto f
}
func Fn66399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, c, a2, K, a3, a4, L, t, N, w, O, a5, P, Q, x, R i
	var y, S, a6, T, f, e, U, z, V, a7, W, X, Y, Z, aa, ab i
	var ac, ad, o, ae, af, A, ag, a8, ah, ai, aj, ak, l, a9, C, ba i
	var d, g, al, D, am, bb, an, ao, ap, aq, ar, as, at, au, q, av i
	var aw, E, ax, bc, ay, az, aA, aB, n, bd, be, bf, aC, aD, F, aE i
	var G, r, s, aF, bg, bh, bi, bj, bk, aG i
	var bl, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV j
	var aW, aX, aY, aZ, a0, bm, bn j
	a1 = m.G0
	c = a1 - 96
	m.G0 = c
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	switch a2 {
	default:
	case 1, 16, 17:
		goto g
	case 2, 3, 18:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8, 9, 10, 11, 12, 13, 14, 15:
		goto m
	}
	K = 8
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+K)), 0, 4))) = a3
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bl
	Fn66400(m, l0, c, l2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	aG = 1
n:
	m.G0 = c + 96
	return aG
b:
	aF = r - s
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = aF
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if bg != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+40)) = aF
	bh = *I(p.Add(a, v(u(c))+44))
	*I(p.Add(a, v(u(c))+36)) = bh
	bm = *J(p.Add(a, v(u(c))+36))
	*J(p.Add(a, v(u(c))+16)) = bm
	Fn66401(m, l2, c+16)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = G
	r = aE
	s = G
	goto b
k:
	aC = 255
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0&aC<<1)), 14735952, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 94, 2))) = h(aD)
	if aD&aC == 48 {
		goto p
	}
	F = c + 94
q:
	*I(p.Add(a, v(u(c))+44)) = F
	r = c + 96
	s = F
	goto b
g:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = Fn66414(m, base.F64_convert_i32_s(l0), l1, l2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	aG = be
	goto n
h:
	C = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = C
	if -1 < l0 {
		d = l0
		g = C
		goto r
	}
	ba = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(ba)
	d = 0 - l0
	g = c + 53
r:
	if 99 < u(d) {
		goto s
	}
	al = i(u(d*103) >> 10)
	D = 8
	am = (d + -10) >> (uint(D) % 32)
	bb = i(u((al*16777206+d)<<(uint(D)%32)+al+12336) >> (uint(am&D) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(bb)
	n = g + am + 2
d:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(bd)
	r = n
	s = C
	goto b
j:
	f = c + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = f
	e = l0 & 255
	if 99 < u(e) {
		goto t
	}
	U = i(u(e*103) >> 10)
	z = 8
	V = (e + -10) >> (uint(z) % 32)
	a7 = i(u((U*16777206+e)<<(uint(z)%32)+U+12336) >> (uint(V&z) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a7)
	l = f + V + 2
e:
	a9 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(a9)
	r = l
	s = f
	goto b
l:
	Q = c + 96
	x = l0
	R = Q
u:
	y = R + -1
	S = 15
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(x&S+i(k[75]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))) = b(a6)
	T = x & 255
	if u(S) < u(T) {
		x = i(u(T) >> 4)
		R = y
		goto u
	}
	aE = Q
	G = y
	goto f
i:
	L = c + 96
	t = l0
	N = L
v:
	w = N + -1
	O = 7
	a5 = t&O | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(a5)
	P = t & 255
	if u(O) < u(P) {
		t = i(u(P) >> 3)
		N = w
		goto v
	}
	aE = L
	G = w
	goto f
a:
	return 0
t:
	if !(9999 < u(e)) {
		W = i(u(e*10486) >> 20)
		X = (W*-100+e)<<16 | W
		Y = i(u(X*103)>>10) & 983055
		Z = (Y*16777206+X)<<8 + Y
		aa = base.I32_ctz(Z)
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = i(u(Z+808464432) >> (uint(aa&24) % 32))
		l = f - i(u(aa)>>3) + 4
		goto e
	}
	if !(99999999 < u(e)) {
		ab = 10000
		ac = base.I32_div_u_s(e, ab)
		aH = base.I64_extend_i32_u(e-ac*ab)<<32 | base.I64_extend_i32_u(ac)
		aI = j(v(aH*10486)>>20) & 545460846719
		aJ = (aI*281474976710556+aH)<<16 + aI
		aK = j(v(aJ*103)>>10) & 4222189076152335
		aL = (aK*72057594037927926+aJ)<<8 + aK
		aM = base.I64_ctz(aL)
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = j(v(aL+3472328296227680304) >> (uint(aM&56) % 64))
		l = f - i(u(base.I32_wrap_i64(aM))>>3) + 8
		goto e
	}
	ad = 100000000
	o = base.I32_div_u_s(e, ad)
	ae = 10
	af = i(u(o*103) >> (uint(ae) % 32))
	A = 8
	ag = (o + -10) >> (uint(A) % 32)
	a8 = i(u((af*16777206+o)<<(uint(A)%32)|af+12336) >> (uint(ag&A) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 2))) = h(a8)
	ah = f + ag
	ai = e - o*ad
	aj = 10000
	ak = base.I32_div_u_s(ai, aj)
	aN = base.I64_extend_i32_u(ai-ak*aj)<<32 | base.I64_extend_i32_u(ak)
	aO = j(v(aN*10486)>>20) & 545460846719
	aP = (aO*281474976710556+aN)<<16 + aO
	aQ = j(v(aP*103)>>10) & 4222189076152335
	*J(p.Add(a, base.MemoryEA(m, v(u(ah+2)), 0, 8))) = (aQ*72057594037927926+aP)<<8 + aQ + 3472328296227680304
	l = ah + ae
	goto e
s:
	if !(9999 < u(d)) {
		an = i(u(d*10486) >> 20)
		ao = (an*-100+d)<<16 | an
		ap = i(u(ao*103)>>10) & 983055
		aq = (ap*16777206+ao)<<8 + ap
		ar = base.I32_ctz(aq)
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = i(u(aq+808464432) >> (uint(ar&24) % 32))
		n = g - i(u(ar)>>3) + 4
		goto d
	}
	if !(99999999 < u(d)) {
		as = 10000
		at = base.I32_div_u_s(d, as)
		aR = base.I64_extend_i32_u(d-at*as)<<32 | base.I64_extend_i32_u(at)
		aS = j(v(aR*10486)>>20) & 545460846719
		aT = (aS*281474976710556+aR)<<16 + aS
		aU = j(v(aT*103)>>10) & 4222189076152335
		aV = (aU*72057594037927926+aT)<<8 + aU
		aW = base.I64_ctz(aV)
		*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = j(v(aV+3472328296227680304) >> (uint(aW&56) % 64))
		n = g - i(u(base.I32_wrap_i64(aW))>>3) + 8
		goto d
	}
	au = 100000000
	q = base.I32_div_u_s(d, au)
	av = 10
	aw = i(u(q*103) >> (uint(av) % 32))
	E = 8
	ax = (q + -10) >> (uint(E) % 32)
	bc = i(u((aw*16777206+q)<<(uint(E)%32)|aw+12336) >> (uint(ax&E) % 32))
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))) = h(bc)
	ay = g + ax
	az = d - q*au
	aA = 10000
	aB = base.I32_div_u_s(az, aA)
	aX = base.I64_extend_i32_u(az-aB*aA)<<32 | base.I64_extend_i32_u(aB)
	aY = j(v(aX*10486)>>20) & 545460846719
	aZ = (aY*281474976710556+aX)<<16 + aY
	a0 = j(v(aZ*103)>>10) & 4222189076152335
	*J(p.Add(a, base.MemoryEA(m, v(u(ay+2)), 0, 8))) = (a0*72057594037927926+aZ)<<8 + a0 + 3472328296227680304
	n = ay + av
	goto d
p:
	F = c + 95
	goto q
o:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = bj
	bn = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, v(u(c))+24)) = bn
	Fn66402(m, c+44, c+24, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
	goto c
}
